package p73

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p63"
	"math"
	"unsafe"
)

func Fn101(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32 {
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
	bp = aL
	H = 0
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
	bp = c6
	H = gN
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
	dA = *(*int32)(unsafe.Add(a, _consts[4]))
	dB = *(*int32)(unsafe.Add(a, _consts[5]))
	aP = dB
	aQ = dA
	goto at
au:
	m.StepsLeft = b - 1
	dD = Fn5881(m, aP, Y, aO, aQ)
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
	eb = Fn7002(m, ae, aS, aT, aU, bA)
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
	et = Fn113(m, j, ai)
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
	bH = 18623596
aH:
	ex = *(*int32)(unsafe.Add(a, uint32(bH)))
	t = ex
	goto b
aG:
	bH = 18623600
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
	bM = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = bM
	eS = *(*int32)(unsafe.Add(a, _consts[3]))
	an = bM
	ao = eS
	aZ = aY
	goto aP
aQ:
	m.StepsLeft = b - 1
	eU = Fn2814(m, an, ao, 4, 20)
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
	Fn6784(m, l)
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
	bW = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = bW
	fy = *(*int32)(unsafe.Add(a, _consts[3]))
	au = bW
	av = fy
	a4 = a3
	goto a5
a6:
	m.StepsLeft = b - 1
	fA = Fn2814(m, au, av, 4, 20)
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
	Fn6784(m, n)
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
	fV = Fn113(m, j, ax)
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
	cc = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = cc
	gh = *(*int32)(unsafe.Add(a, _consts[3]))
	aD = cc
	aE = gh
	bd = bc
	goto bE
bF:
	m.StepsLeft = b - 1
	gj = Fn2814(m, aD, aE, 4, 20)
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
	Fn6784(m, o)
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
func Fn135(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5918(m, c)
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
	aY = base.B2i32(E == 17161264)
	if E == 17161264 {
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
	Fn2371(m, u, 17161264)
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
	if Z == 17161264 {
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
	Fn2371(m, g, 17161264)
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
	Fn2819(m, c, H)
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
	Fn2819(m, c, I)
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
	Fn2819(m, c, J)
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
	Fn2819(m, c, K)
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
	Fn2819(m, c, L)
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
	Fn2819(m, c, N)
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
	Fn2819(m, c, af)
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
	Fn2455(m, c)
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
	Fn2372(m, c, 16852670)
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
	Fn2372(m, y, 16852670)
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
	cw = *(*int32)(unsafe.Add(a, _consts[6]))
	aS = cw
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn2345(m, aS, 16852646, 0)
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
func Fn390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	b1 = Fn4254(m, G)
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
	b6 = Fn4254(m, C)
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
	cb = Fn4254(m, w)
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
	ck = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	dP = *(*float64)(unsafe.Add(a, uint32(aB)+8))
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
	Fn2388(m, f, 16795689)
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
	dR = Fn1650(m, f)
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
	dS = Fn4468(m, f)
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
	Fn2388(m, f, 16795689)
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
	cL = Fn4447(m, f, a4, 16795689, 3505)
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
	c2 = Fn6978(m, d, 60, a6, aj)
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
	aG = 18623912
bc:
	dU = *(*float64)(unsafe.Add(a, uint32(aG)))
	ak = aG
	S = z
	P = dU
	goto e
bb:
	aG = 18623904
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
	dW = *(*float64)(unsafe.Add(a, _consts[7]))
	ba = J
	bb = a9
	bB = dW
	goto L
bd:
	dV = *(*float64)(unsafe.Add(a, _consts[8]))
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
	c8 = Fn391(m, h, x, y, E, q, bf, c+40, c+60, c+32)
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
	Fn348(m, am, an, ao)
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
	dg = *(*int32)(unsafe.Add(a, _consts[9]))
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
	di = Fn6978(m, e, ap, bo, c)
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
	Fn344(m, d, ac, T, U)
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
	Fn344(m, d, ad, ax, ay)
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
	bv = Fn391(m, dv, au, av, aw, ad, c+44, c+40, c+36, c+32)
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
	Fn357(m, K, az, aJ)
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
func Fn702(m *base.Module, l0 int32, l1 int32) {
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
	cg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ab = cg
	g = ch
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
	cm = Fn8174(m, B, a4, g, ad)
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
	ct = Fn5919(m, N, O, L)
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
	dn = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(bg)+64)) = dn
	do = *(*int64)(unsafe.Add(a, _consts[12]))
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
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aC&15)+uint32(_consts[13]))))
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
	Fn694(m, c, R, S)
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
	cJ = Fn8174(m, F, bo, k, ao)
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
	cP = Fn5919(m, U, V, T)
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
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aO&15)+uint32(_consts[13]))))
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
	Fn694(m, c, as, at)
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
	c5 = *(*int32)(unsafe.Add(a, _consts[10]))
	au = c5
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn2345(m, au, 16819389, 0)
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
	da = *(*int32)(unsafe.Add(a, _consts[10]))
	aX = da
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2345(m, aX, 16819389, 0)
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
func Fn712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bI, bJ, bK, bL, bM, g, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, c, q, n, x, ay, az, aA, P, Q, R, bX, bY, bZ, b0, b1 int32
	var b2, b3, S, b4, b5, aB, y, T, z, d, l, b6, b7, r, b8, aC int32
	var b9, aD, ca, cb, A, cc, aE, aF, aG, cd, B, ce, aH, aI, C, s int32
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
	C = Q
	s = R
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
	Q = bV
	R = bU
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
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = bF
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = bE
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
	T = Fn8209(m, aB)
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
	ca = Fn968(m, c)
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
	C = d + 92
	s = d + 88
	goto z
B:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(2 <= uint32(aK-3)) {
		ae = base.B2i32(aK != 3)
		goto C
	}
	dj = *(*int64)(unsafe.Add(a, _consts[14]))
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
	ci = Fn8197(m, aM, ch)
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
	dl = *(*int64)(unsafe.Add(a, _consts[15]))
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
	cp = Fn8197(m, aU, co)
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
	V = Fn202(m, aM)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	m.StepsLeft = b - 1
	W = Fn202(m, cj)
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
	Fn201(m, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn201(m, W)
	a = m.M
	b = m.StepsLeft
	goto ar
as:
	m.StepsLeft = b - 1
	cl = Fn205(m, c+220, X, c+224)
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
	aa = Fn202(m, aU)
	a = m.M
	b = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	m.StepsLeft = b - 1
	ab = Fn202(m, cq)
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
	Fn201(m, aa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn201(m, ab)
	a = m.M
	b = m.StepsLeft
	goto au
av:
	m.StepsLeft = b - 1
	cs = Fn205(m, c+220, ac, c+224)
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
	Fn8210(m, o)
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
	cD = Fn8197(m, a4, cC)
	a = m.M
	b = m.StepsLeft
	if cD != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16850108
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
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16788976
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = do
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a2
	v = e
	w = a2
	goto b
aF:
	cw = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dn = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16850014
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dn
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cw
	j = e
	h = f
	goto a
aI:
	m.StepsLeft = b - 1
	t = Fn8209(m, 8)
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
	ag = Fn202(m, a4)
	a = m.M
	b = m.StepsLeft
	cF = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	m.StepsLeft = b - 1
	ah = Fn202(m, cF)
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
	Fn201(m, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn201(m, ah)
	a = m.M
	b = m.StepsLeft
	goto aA
aK:
	m.StepsLeft = b - 1
	cH = Fn205(m, c+220, ai, c+224)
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
	cN = Fn8209(m, am)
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
	cM = Fn8212(m, ak, am)
	a = m.M
	b = m.StepsLeft
	u = cM
	goto aP
F:
	m.StepsLeft = b - 1
	cX = Fn968(m, c)
	a = m.M
	b = m.StepsLeft
	bi = 1
	cY = m.G1
	if cY == bi {
		bB = ao
		bC = p
		bD = ap
		bE = C
		bF = s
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
	Fn8210(m, L)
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
	Fn8210(m, h)
	a = m.M
	b = m.StepsLeft
	goto aT
aV:
	m.StepsLeft = b - 1
	Fn8210(m, bv)
	a = m.M
	b = m.StepsLeft
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn8210(m, bt)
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
	Fn8210(m, O)
	a = m.M
	b = m.StepsLeft
	goto a0
aa:
	m.G0 = d + 128
	m.StepsLeft = b
	return bA
}
func Fn1315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bU, bV, bW, bX, bY, t, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, y, f, i, a0, a1, V, a2, aF, W, X, b9, ca, cb, cc, cd int32
	var ce, cf, g, cg, ch, a3, a4, F, aG, u, ci, a5, cj, a6, a7, a8 int32
	var ck, Y, Z, cl, a9, cm, cn, aa, co, ba, bb, aH, cp, bc, bd, be int32
	var bf, bg, D, A, aI, d, v, e, cq, bh, cr, G, B, E, cs, bi int32
	var bj, ct, bk, bl, aJ, ab, ac, bm, h, cu, H, bn, aK, aL, aM, cv int32
	var bo, cw, cx, bp, bq, cy, br, cz, ad, aN, bs, bt, c, I, ae, J int32
	var w, cA, cB, cC, C, cD, cE, af, cF, ag, ah, cG, cH, cI, bu, bv int32
	var ai, cJ, cK, aj, cL, ak, cM, cN, cO, cP, cQ, cR, bw, cS, cT, al int32
	var aO, cU, cV, cW, cX, cY, cZ, c0, c1, bx, by, c2, c3, bz, c4, c5 int32
	var c6, c7, c8, c9, da, bA, db, dc, dd, bB, de, K, df, dg, dh, di int32
	var dj, dk, am, an, ao, dl, dm, dn, aP, do, dp, ap, aq, ar, as, dq int32
	var dr, at, ds, aQ, dt, du, dv, dw, dx, au, dy, dz, dA, dB, aR, av int32
	var bC, bD, dC, dD, dE, dF, dG, dH, dI, bE, dJ, dK, aS, bF, aT, aU int32
	var dL, bG, bH, dM, dN, bI, dO, dP, dQ, dR, dS, dT, dU, aw, dV, dW int32
	var dX, bJ, dY, aV, dZ, ax, d0, bK, aW, d1, d2, d3, bL, bM, d4, L int32
	var ay, az, aA, aB, aC, aD, aE, d5, bN, d6, d7, N, O, P, Q, R int32
	var S, T, U, d8, d9, ea, aX, bO, aY, bP, bQ, bR, bS, bT, eb, ec int32
	var aZ, ed, ee, ef, j, k, l, n, o, p, q, r, s, eg, eh, ei int32
	var ej, ek, el, x, em, en, eo int32
	z = 0
	bU = m.G1
	if bU == 2 {
		goto g
	}
	y = l0
	f = l1
	i = l2
	a0 = z
	a1 = z
	V = z
	a2 = z
	aF = z
	W = z
	X = z
h:
	b9 = m.G1
	if b9 == 2 {
		goto i
	}
	g = z
j:
	cg = m.G1
	if cg == 0 {
		goto k
	}
	F = a0
	aG = a1
	u = a2
l:
	ci = m.G1
	if ci == 0 {
		goto m
	}
	Y = aG
	Z = aF
n:
	cl = m.G1
	a9 = 0
	if base.B2i32(cl == a9)|base.B2i32(g == a9) != 0 {
		goto o
	}
	aa = V
p:
	co = m.G1
	if co == 0 {
		goto q
	}
	bc = y
	bd = F
	be = Y
	bf = Z
	bg = W
r:
	D = bc
	A = bd
	aI = be
	d = aa
	v = bf
	e = bg
c:
	cq = m.G1
	if cq == 0 {
		goto s
	}
	aJ = D
	ab = f
	ac = A
	bm = aI
	h = X
t:
	cu = m.G1
	if cu == 0 {
		goto u
	}
	aL = aJ
	aM = bm
v:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
x:
	cx = m.G1
	if cx == 0 {
		goto y
	}
	bp = aL
	bq = aM
z:
	cy = m.G1
	if cy == 0 {
		goto A
	}
	c = bp
	I = ab
	ae = ac
	J = bq
	w = v
B:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	C = ae
D:
	cD = m.G1
	if cD == 0 {
		goto E
	}
	af = I
F:
	cF = m.G1
	if cF == 0 {
		goto G
	}
	ag = af
	ah = J
H:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
	bu = ag
J:
	bv = bu
	ai = ah
K:
	cJ = m.G1
	if cJ == 0 {
		goto L
	}
	aj = bv
M:
	cL = m.G1
	if cL == 0 {
		goto N
	}
	ak = aj
O:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(g == 4) != 0 {
		goto P
	}
	K = d
Q:
	df = m.G1
	if df == 0 {
		goto R
	}
	am = ak
	an = C
	ao = ai
S:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(g == 5) != 0 {
		goto T
	}
	aP = am
U:
	do = m.G1
	if do == 0 {
		goto V
	}
W:
	ap = aP
	aq = an
	ar = ao
	as = K
X:
	dq = m.G1
	if dq == 0 {
		goto Y
	}
	at = c
Z:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 6) != 0 {
		goto aa
	}
	aV = at
ab:
	dZ = m.G1
	if dZ != 0 {
		goto ac
	}
	ax = base.B2i32(aV == 0)
ad:
	d0 = m.G1
	if d0 == 0 {
		goto ae
	}
	aW = ax
af:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(g == 7) != 0 {
		goto ag
	}
	bL = aW
ah:
	bM = bL
ai:
	d4 = m.G1
	if d4 == 0 {
		goto aj
	}
	L = bM
	ay = ap
	az = aq
	aA = ar
	aB = as
	aC = w
	aD = e
	aE = h
d:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 8) != 0 {
		goto ak
	}
al:
	d7 = m.G1
	if d7 == 0 {
		goto am
	}
	N = L
	O = ay
	P = az
	Q = aA
	R = aB
	S = aC
	T = aD
	U = aE
b:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(g == 9) != 0 {
		goto an
	}
ao:
	ea = m.G1
	if ea == 0 {
		goto ap
	}
	aX = N
	bO = O
	aY = P
	bP = Q
	bQ = R
	bR = S
	bS = T
	bT = U
aq:
	eb = m.G1
	if eb == 0 {
		goto ar
	}
	aZ = aX
as:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(g == 10) != 0 {
		goto at
	}
au:
	ef = m.G1
	if ef == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 40
	bY = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(t)))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+36))
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	y = bZ
	f = b8
	i = b0
	a0 = b1
	a1 = b2
	V = b3
	a2 = b4
	aF = b5
	W = b6
	X = b7
	goto h
a:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = s
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(el)))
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
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 40
	m.StepsLeft = b
	return 0
i:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	g = cf
	goto j
k:
	ch = m.G0
	a3 = ch - 16
	m.G0 = a3
	a4 = 1
	F = a4
	aG = base.B2i32(a4 < y)
	u = a3
	goto l
m:
	if aG != 0 {
		a8 = 2
		ck = *(*int32)(unsafe.Add(a, uint32(y<<(uint(a8)%32)+f-4)))
		Y = ck
		Z = a8
		goto n
	}
	a5 = base.B2i32(y != 1)
	if y != 1 {
		L = y
		ay = f
		az = F
		aA = a5
		aB = V
		aC = aF
		aD = W
		aE = X
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = 1
	a7 = 2
	D = a6
	A = a6
	aI = a5
	d = a7
	v = a7
	e = cj
	goto c
o:
	m.StepsLeft = b - 1
	cm = Fn4448(m, Y, 8, 16843072, 16842608)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		j = y
		k = f
		l = F
		n = Y
		o = V
		p = Z
		q = W
		r = X
		s = 0
		goto a
	}
	aa = cm
	goto p
q:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	bb = y - base.B2i32(aa != 2)
	aH = base.B2i32(bb != 1)
	if aH != 0 {
		cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
		bc = bb
		bd = 2
		be = aH
		bf = cp
		bg = ba
		goto r
	}
	D = 1
	A = F
	aI = aH
	d = aa
	v = Z
	e = ba
	goto c
s:
	if uint32(D) <= uint32(A) {
		goto aw
	}
	bh = A << 2
	cr = *(*int32)(unsafe.Add(a, uint32(bh+f)))
	G = bh
	B = A + 1
	E = cr
ax:
	if D != B {
		L = D
		ay = f
		az = G
		aA = B
		aB = d
		aC = v
		aD = e
		aE = E
		goto d
	}
	cs = base.B2i32(i == 0)
	if i == 0 {
		N = cs
		O = f
		P = G
		Q = B
		R = d
		S = v
		T = e
		U = E
		goto b
	}
	bi = i & 3
	if bi != 0 {
		N = bi
		O = f
		P = G
		Q = B
		R = d
		S = v
		T = e
		U = E
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	ct = base.B2i32(bj&31 != 12)
	if bj&31 != 12 {
		N = ct
		O = f
		P = G
		Q = B
		R = d
		S = v
		T = e
		U = E
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bl = bk & -2
	aJ = bl
	ab = bl
	ac = bk
	bm = B
	h = E
	goto t
aw:
	G = A
	B = A
	E = 2
	goto ax
u:
	H = aJ
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = base.B2i32(H == 17887312)
	if H == 17887312 {
		bp = H
		bq = bn
		goto z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if aK != 0 {
		H = aK
		goto ay
	}
	aL = aK
	aM = bn
	goto v
w:
	m.StepsLeft = b - 1
	Fn2371(m, ab, 17887312)
	a = m.M
	b = m.StepsLeft
	bo = 1
	cw = m.G1
	if cw == bo {
		j = aL
		k = ab
		l = ac
		n = aM
		o = d
		p = v
		q = e
		r = h
		s = bo
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	br = i + 20
	if ac&1 == 0 {
		goto az
	}
	ad = br
aA:
	if v == 2 {
		goto aB
	}
	aN = v >> 1
aC:
	*(*int32)(unsafe.Add(a, uint32(ad)+84)) = aN
	bs = h >> 1
	if h != 2 {
		goto aD
	}
	bt = 0
aE:
	c = ad
	I = bt
	ae = aN
	J = bs
	w = ad + 20
	goto B
az:
	cz = *(*int32)(unsafe.Add(a, uint32(br)))
	ad = cz
	goto aA
aB:
	aN = -1
	goto aC
aD:
	bt = bs
	goto aE
C:
	m.StepsLeft = b - 1
	cB = Fn1224(m, w, ae, -15, 8, I, 16921337, 56)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		j = c
		k = I
		l = ae
		n = J
		o = d
		p = w
		q = e
		r = h
		s = 2
		goto a
	}
	C = cB
	goto D
E:
	if C != 0 {
		aX = c
		bO = I
		aY = C
		bP = J
		bQ = d
		bR = w
		bS = e
		bT = h
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = e
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cE | 1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	af = base.B2i32(d == 2)
	goto F
G:
	if af != 0 {
		bv = af
		ai = J
		goto K
	}
	ag = c + 136
	ah = c + 132
	goto H
I:
	m.StepsLeft = b - 1
	cH = Fn3416(m, d, ah, ag, 0)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		j = c
		k = ag
		l = C
		n = ah
		o = d
		p = w
		q = e
		r = h
		s = 3
		goto a
	}
	bu = cH
	goto J
L:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+136))
	aj = base.B2i32(cK == 0)
	goto M
N:
	if aj != 0 {
		ap = aj
		aq = C
		ar = ai
		as = d
		goto X
	}
	ak = u + 12
	goto O
P:
	cN = m.G1
	if cN == 2 {
		goto aF
	}
	al = d
	aO = ak
aG:
	cU = m.G1
	cV = m.G1
	if cV == 2 {
		goto aH
	}
	bx = 0
aI:
	if base.B2i32(cU == 0)|base.B2i32(bx == 0) != 0 {
		goto aJ
	}
	bz = al
aK:
	c4 = m.G1
	if c4 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	de = m.G1
	if de == 1 {
		j = c
		k = ak
		l = C
		n = ai
		o = d
		p = w
		q = e
		r = h
		s = 4
		goto a
	}
	K = bB
	goto Q
aF:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 8
	cR = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(bw)))
	cT = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	al = cS
	aO = cT
	goto aG
aM:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = by
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = al
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = aO
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 8
	bB = 0
	goto e
aH:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	bx = c1
	goto aI
aJ:
	by = 0
	m.StepsLeft = b - 1
	c2 = Fn6711(m, al, aO, by)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		goto aM
	}
	bz = c2
	goto aK
aL:
	bB = bz
	goto e
R:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = K
	dg = *(*int32)(unsafe.Add(a, uint32(c)+136))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	di = *(*int32)(unsafe.Add(a, uint32(c)+132))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(u)+12))
	am = dk
	an = dh
	ao = dj
	goto S
T:
	m.StepsLeft = b - 1
	dm = Fn6713(m, an, ao, K, am)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		j = c
		k = am
		l = an
		n = ao
		o = K
		p = w
		q = e
		r = h
		s = 5
		goto a
	}
	aP = dm
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aP
	dp = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = dp
	goto W
Y:
	dr = *(*int32)(unsafe.Add(a, _consts[16]))
	at = dr
	goto Z
aa:
	aQ = 0
	dt = m.G1
	if dt == 2 {
		goto aN
	}
	aR = e
	av = at
	bC = aQ
	bD = aQ
aO:
	dC = m.G1
	if dC == 2 {
		goto aP
	}
	bE = aQ
aQ:
	dJ = m.G1
	if dJ == 0 {
		goto aR
	}
	aT = bC
	aU = bD
aS:
	dL = m.G1
	bG = 0
	if base.B2i32(dL == bG)|base.B2i32(bE == bG) != 0 {
		goto aT
	}
	bI = av
aU:
	dO = m.G1
	if dO == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dY = m.G1
	if dY == 1 {
		j = at
		k = ap
		l = aq
		n = ar
		o = as
		p = w
		q = e
		r = h
		s = 6
		goto a
	}
	aV = bJ
	goto ab
aN:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 16
	dx = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(au)))
	dz = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(au)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(au)+12))
	aR = dy
	av = dz
	bC = dB
	bD = dA
	goto aO
aW:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bH
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = aR
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = aT
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 16
	bJ = 0
	goto f
aP:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	bE = dI
	goto aQ
aR:
	dK = m.G0
	aS = dK - 16
	m.G0 = aS
	bF = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = bF
	aT = bF
	aU = aS
	goto aS
aT:
	bH = 0
	m.StepsLeft = b - 1
	dM = Fn6988(m, aT, aR, av, bH)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto aW
	}
	bI = dM
	goto aU
aV:
	m.G0 = aU + 16
	bJ = bI
	goto f
ac:
	ax = aV
	goto ad
ae:
	if ax != 0 {
		bM = ax
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	bK = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(u))) = bK
	aW = bK
	goto af
ag:
	m.StepsLeft = b - 1
	d2 = Fn2498(m, 917, i, 0, 2, u)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		j = aW
		k = ap
		l = aq
		n = ar
		o = as
		p = w
		q = e
		r = h
		s = 7
		goto a
	}
	bL = d2
	goto ah
aj:
	m.G0 = u + 16
	m.StepsLeft = b
	return i
ak:
	bN = 1
	m.StepsLeft = b - 1
	Fn6954(m, L, bN, 3)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == bN {
		j = L
		k = ay
		l = az
		n = aA
		o = aB
		p = aC
		q = aD
		r = aE
		s = 8
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	Fn2372(m, i, 16861593)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		j = N
		k = O
		l = P
		n = Q
		o = R
		p = S
		q = T
		r = U
		s = 9
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	ec = *(*int32)(unsafe.Add(a, uint32(aX)+44))
	aZ = ec
	goto as
at:
	m.StepsLeft = b - 1
	Fn1343(m, aY, aZ)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		j = aZ
		k = bO
		l = aY
		n = bP
		o = bQ
		p = bR
		q = bS
		r = bT
		s = 10
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1436(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5918(m, b)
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
	Fn1409(m, b)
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
	Fn1427(m, b, L)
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
	cp = Fn1434(m, b)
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
	Fn2455(m, F)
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
	cV = *(*int32)(unsafe.Add(a, _consts[6]))
	aA = cV
	aB = W
	goto aT
aU:
	m.StepsLeft = c - 1
	Fn2345(m, aA, 16929902, aB)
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
	dr = *(*int32)(unsafe.Add(a, _consts[6]))
	aE = dr
	aF = X
	goto a4
a5:
	m.StepsLeft = c - 1
	Fn2345(m, aE, 16929902, aF)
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
func Fn1467(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1467(m, c, i, Z)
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
	Fn1467(m, c, e, a5)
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
	ez = *(*int32)(unsafe.Add(a, _consts[6]))
	bO = ez
	bP = bd
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn2345(m, bO, 16929902, bP)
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
	e5 = *(*int32)(unsafe.Add(a, _consts[6]))
	bS = e5
	bT = be
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn2345(m, bS, 16929902, bT)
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
func Fn1653(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a8, a9, ba, bb, bc, i, bd, be, bf, bg, bh, c, d, D, Y int32
	var as, bi, bj, bk, bl, bm, bn, bo, t, bp, bq, at, Z, u, br, aa int32
	var ab, bs, bt, ac, E, F, ad, bu, au, h, av, aw, j, v, G, ax int32
	var ay, bv, k, ae, az, af, bw, bx, H, I, by, bz, J, K, L, ag int32
	var ah, bA, aA, g, ai, aj, bB, aB, p, w, aC, aD, ak, al, am, bC int32
	var bD, aE, aF, an, aG, ao, aH, bE, bF, aI, q, aJ, aK, aL, N, ap int32
	var aM, aN, aO, aP, aQ, aR, aq, x, bG, aS, bH, bI, O, bJ, bK, aT int32
	var bL, P, bM, bN, bO, y, bP, aU, z, A, bQ, bR, bS, ar, bT, aV int32
	var aW, aX, bU, bV, aY, aZ, a0, a1, bW, a2, f, bX, Q, R, S, bY int32
	var bZ, b0, b1, b2, b3, l, b4, b5, b6 int32
	var a3, b7, b8, B, C, e, a4, T, a5, b9, r, n, U, V, W, X float64
	var o, a6, a7 int64
	s = 0
	a3 = float64(0)
	a8 = m.G1
	if a8 == 2 {
		goto k
	}
	c = l0
	d = l1
	D = s
	Y = s
	as = s
	B = a3
	C = a3
l:
	bi = m.G1
	if bi == 2 {
		goto m
	}
	t = s
n:
	bp = m.G1
	if bp == 0 {
		goto o
	}
	Z = s
	u = as
p:
	br = m.G1
	if br == 0 {
		goto q
	}
	ay = Z
r:
	bv = m.G1
	if bv == 0 {
		goto s
	}
	aq = d
	x = D
	r = B
	n = C
t:
	bG = m.G1
	aS = 0
	if base.B2i32(bG == aS)|base.B2i32(t == aS) != 0 {
		goto u
	}
	O = aq
v:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(t == 1) != 0 {
		goto w
	}
	P = O
x:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(t == 2) != 0 {
		goto y
	}
	y = x
z:
	bP = m.G1
	if bP == 0 {
		goto A
	}
	z = P
	A = y
	U = r
	V = n
e:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(t == 3) != 0 {
		goto B
	}
	ar = A
C:
	bT = m.G1
	if bT == 0 {
		f = ar
		goto a
	}
	aV = c
	aW = ar
	aX = Y
D:
	bU = m.G1
	if bU == 0 {
		goto E
	}
	aY = aX
F:
	aZ = aW
	a0 = aY
G:
	if a0 != 0 {
		goto H
	}
	a1 = -1
I:
	bW = m.G1
	if bW != 0 {
		goto J
	}
	a2 = a1
K:
	f = a2
a:
	bX = m.G1
	if bX == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 36
	bc = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	be = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b7 = *(*float64)(unsafe.Add(a, uint32(i)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+20))
	b8 = *(*float64)(unsafe.Add(a, uint32(i)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = bd
	d = bh
	D = be
	Y = bf
	as = bg
	B = b7
	C = b8
	goto l
b:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = S
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = R
	*(*float64)(unsafe.Add(a, uint32(l)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = Y
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = u
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 36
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
	t = bo
	goto n
o:
	bq = m.G0
	at = bq - 16
	m.G0 = at
	Z = base.B2i32(d&1 == 0)
	u = at
	goto p
q:
	if Z != 0 {
		ay = base.B2i32(d == 0)
		goto r
	}
	aa = 1
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab&16384 != 0 {
		goto M
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bt = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ac = bs
	E = bt
N:
	if E == 0 {
		G = aa
		goto g
	}
	F = ac + E<<2 - 4
	ad = E
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(F)))
	if bu != 0 {
		goto P
	}
	au = ad - 1
	if au != 0 {
		F = F - 4
		ad = au
		goto O
	}
	G = aa
g:
	if G < d {
		goto Q
	}
	if d < G {
		goto R
	}
	ax = 1
S:
	f = ax
	goto a
M:
	ac = c + 12
	E = int32(uint32(ab)>>15) & 511
	goto N
P:
	if ad != 1 {
		j = c
		v = F
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ab&8192 != 0 {
		goto T
	}
	if 1073741824 < uint32(h) {
		j = c
		v = h
		goto c
	}
	aw = 1
	j = aw - h<<(uint(aw)%32)
	v = h
c:
	if j&1 == 0 {
		aV = j
		aW = v
		aX = aa
		goto D
	}
	G = j
	goto g
T:
	if 1073741823 < uint32(h) {
		j = c
		v = h
		goto c
	}
	av = 1
	j = h<<(uint(av)%32) | av
	v = h
	goto c
Q:
	f = -1
	goto a
R:
	ax = 3
	goto S
s:
	if ay != 0 {
		z = d
		A = D
		U = B
		V = C
		goto e
	}
	if d&2 != 0 {
		z = d
		A = D
		U = B
		V = C
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	switch k&31 - 4 {
	case 0:
	default:
		z = d
		A = k
		U = B
		V = C
		goto e
	case 6:
		goto U
	}
	e = *(*float64)(unsafe.Add(a, uint32(d+12)))
	if base.F64_ne(e, e) != 0 {
		goto V
	}
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto W
	}
	N = u + 8
	o = base.I64_reinterpret_f64(e)
	ap = base.I32_wrap_i64(int64(uint64(o)>>52)) & 2047
	aM = ap - 1023
	if 1075 <= uint32(ap) {
		goto X
	}
	if uint32(ap) <= 1022 {
		goto Y
	}
	a6 = base.I64_extend_i32_u(aM)
	if o<<(uint(a6)%64)&4503599627370495 == 0 {
		goto Z
	}
	a7 = int64(-4503599627370496) >> (uint(a6) % 64) & o
	*(*int64)(unsafe.Add(a, uint32(N))) = a7
	a4 = base.F64_sub(e, base.F64_reinterpret_i64(a7))
aa:
	T = a4
f:
	aN = 0
	aO = base.B2i32(c&1 == aN)
	if aO == aN {
		goto ab
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(u)+8))
	aq = aO
	x = k
	r = b9
	n = T
	goto t
U:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	az = 8192
	af = ae & az
	if int32(uint32(af^k&az)>>13) != 0 {
		aZ = k
		a0 = af
		goto G
	}
	if ae&16384 == 0 {
		goto ac
	}
	H = c + 12
	I = int32(uint32(ae)>>15) & 511
ad:
	if k&16384 == 0 {
		goto ae
	}
	J = d + 12
	K = int32(uint32(k)>>15) & 511
af:
	L = 0
	if I == L {
		g = L
		goto h
	}
	ag = H + I<<2 - 4
	ah = I
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bA != 0 {
		g = ah
		goto h
	}
	aA = ah - 1
	if aA != 0 {
		ag = ag - 4
		ah = aA
		goto ag
	}
	g = 0
h:
	if K == 0 {
		p = L
		goto i
	}
	ai = K
	aj = J + K<<2 - 4
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bB != 0 {
		goto ai
	}
	aB = ai - 1
	if aB != 0 {
		ai = aB
		aj = aj - 4
		goto ah
	}
	p = L
i:
	if uint32(g) < uint32(p) {
		goto aj
	}
	if uint32(p) < uint32(g) {
		goto ak
	}
	w = 0
	if g == w {
		an = w
		goto j
	}
	aC = 2
	aD = 4
	ak = w
	al = H + g<<(uint(aC)%32) - aD
	am = J + p<<(uint(aC)%32) - aD
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(al)))
	bD = *(*int32)(unsafe.Add(a, uint32(am)))
	if bC != bD {
		an = ak
		goto j
	}
	aE = 4
	aF = ak + 1
	if g != aF {
		ak = aF
		al = al - aE
		am = am - aE
		goto al
	}
	q = w
d:
	if af != 0 {
		goto am
	}
	aJ = 0 - q
an:
	aK = 1
	f = aJ<<(uint(aK)%32) | aK
	goto a
ac:
	bw = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bx = *(*int32)(unsafe.Add(a, uint32(c+12)))
	H = bw
	I = bx
	goto ad
ae:
	by = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bz = *(*int32)(unsafe.Add(a, uint32(d+12)))
	J = by
	K = bz
	goto af
ai:
	p = ai
	goto i
aj:
	q = -1
	goto d
ak:
	q = 1
	goto d
j:
	if an == g {
		q = w
		goto d
	}
	aG = -1
	ao = 2
	aH = (an ^ aG) << (uint(ao) % 32)
	bE = *(*int32)(unsafe.Add(a, uint32(aH+(H+g<<(uint(ao)%32)))))
	bF = *(*int32)(unsafe.Add(a, uint32(aH+(J+p<<(uint(ao)%32)))))
	if uint32(bE) < uint32(bF) {
		goto ao
	}
	aI = 1
ap:
	q = aI
	goto d
ao:
	aI = aG
	goto ap
am:
	aJ = q
	goto an
V:
	f = 2
	goto a
W:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aq
	}
	aL = 3
ar:
	f = aL
	goto a
aq:
	aL = -1
	goto ar
X:
	*(*float64)(unsafe.Add(a, uint32(N))) = e
	if base.B2i32(aM == 1024)&base.B2i32(o&4503599627370495 != 0) != 0 {
		a4 = e
		goto aa
	}
	T = base.F64_reinterpret_i64(o & int64(-9223372036854775807-1))
	goto f
Y:
	*(*int64)(unsafe.Add(a, uint32(N))) = o & int64(-9223372036854775807-1)
	T = e
	goto f
Z:
	*(*float64)(unsafe.Add(a, uint32(N))) = e
	T = base.F64_reinterpret_i64(o & int64(-9223372036854775807-1))
	goto f
ab:
	aP = 1
	a5 = base.F64_convert_i32_s(c >> (uint(aP) % 32))
	if base.F64_gt(a5, e) != 0 {
		goto as
	}
	aQ = aP
at:
	if base.F64_gt(e, a5) != 0 {
		goto au
	}
	aR = aQ
av:
	f = aR
	goto a
as:
	aQ = 3
	goto at
au:
	aR = -1
	goto av
u:
	m.StepsLeft = b - 1
	bH = Fn1649(m, r)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		Q = aq
		R = x
		W = r
		X = n
		S = 0
		goto b
	}
	O = bH
	goto v
w:
	m.StepsLeft = b - 1
	bK = Fn1619(m, O)
	a = m.M
	b = m.StepsLeft
	aT = 1
	bL = m.G1
	if bL == aT {
		Q = O
		R = x
		W = r
		X = n
		S = aT
		goto b
	}
	P = bK
	goto x
y:
	m.StepsLeft = b - 1
	bN = Fn1653(m, c, P)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		Q = P
		R = x
		W = r
		X = n
		S = 2
		goto b
	}
	y = bN
	goto z
A:
	if base.F64_eq(n, float64(0)) != 0 {
		f = y
		goto a
	}
	if y != 1 {
		f = y
		goto a
	}
	if base.F64_lt(n, float64(0)) != 0 {
		goto aw
	}
	aU = -1
ax:
	f = aU
	goto a
aw:
	aU = 3
	goto ax
B:
	m.StepsLeft = b - 1
	bR = Fn4238(m, c, z, 135)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		Q = z
		R = A
		W = U
		X = V
		S = 3
		goto b
	}
	ar = bR
	goto C
E:
	bV = *(*int32)(unsafe.Add(a, uint32(aV)))
	aY = bV & 8192
	goto F
H:
	a1 = 3
	goto I
J:
	a2 = aZ
	goto K
L:
	m.G0 = u + 16
	m.StepsLeft = b
	return f
}
func Fn1655(m *base.Module, l0 int32, l1 int32) int32 {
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
	aF = p
	bj = p
	bh = float64(0)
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
	af = aF
	A = bh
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
	bS = h
	cp = B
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
	J = bS
	aa = cp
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
	aF = cC
	bj = cD
	bh = eR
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
		bS = aF
		cp = bh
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
		J = af
		aa = A
		goto f
	}
	if ag != 0 {
		e = g
		f = c
		v = ag
		at = ah
		w = ah
		I = o
		J = af
		aa = A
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
		J = h
		aa = A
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
		Y = h
		ab = A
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
	dh = *(*int32)(unsafe.Add(a, _consts[6]))
	aU = dh
	aV = ao
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn2345(m, aU, 16929902, aV)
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
	dy = Fn1649(m, B)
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
		Y = h
		ab = B
		Z = bL
		goto c
	}
	aq = dy
	goto E
F:
	m.StepsLeft = b - 1
	dB = Fn1619(m, aq)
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
		Y = h
		ab = B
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
		af = h
		A = B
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
	dJ = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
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
	dL = *(*int32)(unsafe.Add(a, _consts[5]))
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
	dQ = Fn5993(m, f, e)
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
		Y = J
		ab = aa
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
	d0 = *(*int32)(unsafe.Add(a, _consts[18]))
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
		Y = J
		ab = aa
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
	cb = *(*int32)(unsafe.Add(a, _consts[2]))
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
	em = Fn6977(m, ax, z, 140, ay)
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
	if er != 2718 {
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
	et = Fn6978(m, z, 140, bf, P)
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
func Fn1713(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, cq, cr, cs, ct, cu, u, cv, cw, cx, cy, cz, cA, cB, cC, c int32
	var be, q, r, x, bf, bg, s, cD, cE, cF, cG, cH, cI, cJ, f, cK int32
	var bh, bi, cL, au, E, y, cM, bj, cN, bk, cO, cP, av, cQ, e, cR int32
	var cS, F, cT, bl, cU, cV, cW, cX, cY, cZ, bm, c0, c1, O, aw, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, bn, da, db, bo, dc, dd, de, df, dg int32
	var dh, di, bp, dj, dk, dl, bq, br, dm, P, dn, do, dp, z, dq, bs int32
	var dr, ds, d, dt, du, bt, bu, ax, A, B, dv, G, bv, ay, az, aA int32
	var dw, dx, dy, bw, bx, dz, by, dA, aB, dB, aC, p, dC, dD, dE, bz int32
	var Q, dF, H, dG, dH, dI, dJ, dK, R, dL, dM, dN, dO, S, bA, bB int32
	var bC, dP, dQ, dR, dS, dT, dU, dV, bD, dW, dX, aD, bE, bF, bG, bH int32
	var bI, dY, T, dZ, bJ, U, bK, V, d0, bL, d1, bM, bN, bO, bP, bQ int32
	var d2, aE, aF, d3, bR, d4, d5, d6, d7, d8, d9, ea, eb, W, ec, ed int32
	var ee, ef, eg, eh, ei, aG, bS, bT, X, ej, ek, aH, el, bU, em, bV int32
	var bW, Y, aI, en, bX, eo, Z, aJ, ep, eq, er, es, et, eu, aa, ev int32
	var ew, ex, ey, ab, I, aK, aL, ez, eA, eB, eC, eD, eE, eF, ac, eG int32
	var bY, bZ, eH, eI, ad, eJ, eK, b0, eL, aM, eM, b1, eN, aN, aO, aP int32
	var eO, eP, eQ, eR, eS, eT, ae, eU, eV, eW, eX, eY, eZ, C, aQ, J int32
	var b2, e0, b3, e1, af, ag, D, e2, e3, e4, aR, e5, e6, aS, e7, b4 int32
	var aT, K, e8, e9, fa, fb, fc, fd, aU, fe, ff, fg, ah, aV, ai, fh int32
	var fi, fj, fk, fl, fm, fn, aW, fo, b5, fp, fq, fr, b6, fs, ft, b7 int32
	var fu, fv, fw, fx, fy, fz, aX, fA, fB, fC, b8, fD, b9, fE, fF, aj int32
	var fG, ca, cb, aY, fH, cc, fI, fJ, fK, fL, fM, aZ, fN, fO, fP, ak int32
	var a0, cd, fQ, fR, fS, fT, fU, fV, fW, ce, fX, fY, a1, fZ, cf, cg int32
	var f0, f1, ch, f2, f3, f4, f5, f6, f7, f8, a2, f9, ga, gb, ci, gc int32
	var al, gd, cj, ge, gf, ck, a3, gg, a4, a5, a6, a7, a8, gh, gi, am int32
	var gj, gk, gl, v, cl, a9, ba, bb, bc, gm, gn, cm, L, an, gp, cn int32
	var bd, gq, co, cp, ao, gr, gs, gt, ap, aq, ar, as, N, at, gu, gv int32
	var gw, g, h, i, j, k, l, n, o, gx, gy, gz, gA, gB, gC, w int32
	var gD, gE, gF int32
	_, _, _ = dD, eh, fr
	t = 0
	cq = m.G1
	if cq == 2 {
		goto q
	}
	c = l0
	be = t
	q = t
	r = t
	x = t
	bf = t
	bg = t
	s = t
r:
	cD = m.G1
	if cD == 2 {
		goto s
	}
	f = t
t:
	cK = m.G1
	if cK == 0 {
		goto u
	}
	au = be
	E = bf
	y = bg
v:
	cM = m.G1
	if E != 0 {
		goto w
	}
	bj = 1
x:
	if bj != 0 {
		goto y
	}
	e = E
z:
	cR = m.G1
	if cR == 0 {
		goto A
	}
	F = au
B:
	cT = m.G1
	if F != 0 {
		goto C
	}
	bl = 1
D:
	if bl != 0 {
		goto E
	}
	a4 = F
	a5 = q
	a6 = r
	a7 = x
	a8 = s
F:
	gh = m.G1
	if gh == 0 {
		goto G
	}
	am = c
H:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(f == 10) != 0 {
		goto I
	}
J:
	gl = m.G1
	if gl == 0 {
		goto K
	}
	v = am
	cl = a4
	a9 = a5
	ba = a6
	bb = a7
	bc = a8
L:
	gm = m.G1
	if gm == 0 {
		goto M
	}
	ao = cl
N:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(f == 11) != 0 {
		goto O
	}
P:
	gt = m.G1
	if gt == 0 {
		goto Q
	}
	ap = v
	aq = ao
	ar = a9
	as = ba
	N = bb
	at = bc
c:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(f == 12) != 0 {
		goto R
	}
S:
	gw = m.G1
	if gw == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 32
	cu = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(u)))
	cw = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cB = *(*int32)(unsafe.Add(a, uint32(u)+28))
	cC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = cv
	be = cC
	q = cw
	r = cx
	x = cy
	bf = cA
	bg = cz
	s = cB
	goto r
a:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = o
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = n
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 32
	m.StepsLeft = b
	return 0
s:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	f = cJ
	goto t
u:
	bh = m.G0
	bi = bh - 16
	m.G0 = bi
	cL = *(*int32)(unsafe.Add(a, _consts[19]))
	au = bh
	E = cL
	y = bi
	goto v
w:
	bj = cM
	goto x
y:
	cN = m.G1
	bk = 0
	if base.B2i32(cN == bk)|base.B2i32(f == bk) != 0 {
		goto U
	}
	av = E
V:
	cQ = m.G1
	if cQ == 0 {
		goto W
	}
X:
	e = av
	goto z
U:
	m.StepsLeft = b - 1
	cO = Fn6292(m, 16889793, 13)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		g = c
		h = au
		i = q
		j = r
		k = x
		l = E
		n = s
		o = 0
		goto a
	}
	av = cO
	goto V
W:
	*(*int32)(unsafe.Add(a, _consts[19])) = av
	goto X
A:
	cS = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	F = base.B2i32(cS == 0)
	goto B
C:
	bl = cT
	goto D
E:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(f == 1) != 0 {
		goto Y
	}
	P = F
Z:
	dn = m.G1
	if dn == 0 {
		goto aa
	}
	z = P
ab:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(f == 2) != 0 {
		goto ac
	}
	d = x
ad:
	dt = m.G1
	if dt == 0 {
		goto ae
	}
	ax = z
	A = q
	B = s
af:
	dv = m.G1
	if dv == 0 {
		goto ag
	}
	az = ax
	aA = r
ah:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 3) != 0 {
		goto ai
	}
aj:
	dy = m.G1
	if dy == 0 {
		goto ak
	}
	bw = az
	bx = aA
al:
	dz = m.G1
	if dz == 0 {
		goto am
	}
	aC = bw
	p = bx
an:
	dC = m.G1
	if dC == 0 {
		goto ao
	}
	Q = aC
ap:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(f == 4) != 0 {
		goto aq
	}
ar:
	eg = m.G1
	if eg == 0 {
		goto as
	}
	bV = Q
	bW = A
at:
	Y = bV
	aI = bW
e:
	en = m.G1
	if en == 0 {
		goto au
	}
	Z = Y
	aJ = aI
av:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(f == 5) != 0 {
		goto aw
	}
ax:
	eY = m.G1
	if eY == 0 {
		goto ay
	}
	af = Z
	ag = aJ
	D = B
az:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(f == 6) != 0 {
		goto aA
	}
	aR = ag
aB:
	e5 = m.G1
	if e5 == 0 {
		goto aC
	}
	aT = af
	K = aR
aD:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(f == 7) != 0 {
		goto aE
	}
	b9 = aT
aF:
	fE = m.G1
	if fE == 0 {
		goto aG
	}
	aj = b9
aH:
	fG = m.G1
	if fG == 0 {
		goto aI
	}
	aY = aj
aJ:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(f == 8) != 0 {
		goto aK
	}
	al = aY
aL:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(f == 9) != 0 {
		goto aM
	}
	ck = al
aN:
	a3 = ck
f:
	gg = m.G1
	if gg == 0 {
		goto aO
	}
	a4 = a3
	a5 = K
	a6 = p
	a7 = d
	a8 = D
	goto F
Y:
	cV = m.G1
	if cV == 2 {
		goto aP
	}
	O = c
	aw = e
aQ:
	c2 = m.G1
	c3 = m.G1
	if c3 == 2 {
		goto aR
	}
	bn = 0
aS:
	if base.B2i32(c2 == 0)|base.B2i32(bn == 0) != 0 {
		goto aT
	}
	bo = O
aU:
	dc = m.G1
	if dc == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	br = 1
	dm = m.G1
	if dm == br {
		g = c
		h = F
		i = q
		j = r
		k = x
		l = e
		n = s
		o = br
		goto a
	}
	P = bq
	goto Z
aP:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 8
	cZ = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bm)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	O = c0
	aw = c1
	goto aQ
aW:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = O
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = aw
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 8
	bq = 0
	goto g
aR:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	bn = c9
	goto aS
aT:
	m.StepsLeft = b - 1
	da = Fn6838(m, O, aw, 2)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aW
	}
	bo = da
	goto aU
aV:
	bq = bo
	goto g
aa:
	do = base.B2i32(P != 2)
	if P != 2 {
		v = c
		cl = do
		a9 = q
		ba = r
		bb = x
		bc = s
		goto L
	}
	dp = *(*int32)(unsafe.Add(a, _consts[21]))
	z = dp
	goto ab
ac:
	bs = 0
	m.StepsLeft = b - 1
	dr = Fn4438(m, bs, bs, z)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		g = c
		h = z
		i = q
		j = r
		k = x
		l = e
		n = s
		o = 2
		goto a
	}
	d = dr
	goto ad
ae:
	if d == 0 {
		ap = c
		aq = z
		ar = q
		as = r
		N = d
		at = s
		goto c
	}
	if d&3 != 0 {
		ap = c
		aq = z
		ar = q
		as = r
		N = d
		at = s
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(d)))
	if du&31 != 12 {
		ap = c
		aq = z
		ar = q
		as = r
		N = d
		at = s
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bu = bt & -2
	ax = bu
	A = bt
	B = bu
	goto af
ag:
	G = ax
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = base.B2i32(G == 17888572)
	if G == 17888572 {
		bw = G
		bx = bv
		goto al
	}
	ay = *(*int32)(unsafe.Add(a, uint32(G+52)))
	if ay != 0 {
		G = ay
		goto aX
	}
	az = ay
	aA = bv
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn2371(m, B, 17888572)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		g = c
		h = az
		i = A
		j = aA
		k = d
		l = e
		n = B
		o = 3
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	by = d + 20
	if A&1 == 0 {
		goto aY
	}
	aB = by
aZ:
	*(*int32)(unsafe.Add(a, uint32(aB))) = c
	dB = *(*int32)(unsafe.Add(a, _consts[22]))
	aC = base.B2i32(dB == 0)
	p = aB
	goto an
aY:
	dA = *(*int32)(unsafe.Add(a, uint32(by)))
	aB = dA
	goto aZ
ao:
	if aC != 0 {
		Q = y + 12
		goto ap
	}
	dD = 18641296
	dE = *(*int32)(unsafe.Add(a, _consts[23]))
	bz = dE + 1
	*(*int32)(unsafe.Add(a, _consts[23])) = bz
	Y = bz
	aI = A
	goto e
aq:
	H = 0
	dG = m.G1
	if dG == 2 {
		goto a0
	}
	S = Q
	bA = H
	bB = H
	bC = H
a1:
	dP = m.G1
	if dP == 2 {
		goto a2
	}
	bD = H
a3:
	dW = m.G1
	if dW == 0 {
		goto a4
	}
	bJ = H
	U = bA
	bK = bB
	V = bC
a5:
	d0 = m.G1
	if d0 == 0 {
		goto a6
	}
	aF = bK
a7:
	d3 = m.G1
	bR = 0
	if base.B2i32(d3 == bR)|base.B2i32(bD == bR) != 0 {
		goto a8
	}
h:
	d5 = m.G1
	if d5 == 0 {
		goto a9
	}
i:
	ef = m.G1
	if ef == 1 {
		g = c
		h = Q
		i = A
		j = p
		k = d
		l = e
		n = B
		o = 4
		goto a
	}
	goto ar
a0:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 16
	dK = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(R)))
	dM = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = dL
	bA = dO
	bB = dM
	bC = dN
	goto a1
ba:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = 0
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(W))) = S
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = U
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 16
	goto i
a2:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bD = dV
	goto a3
a4:
	dX = m.G0
	aD = dX - 16
	m.G0 = aD
	bE = *(*int32)(unsafe.Add(a, _consts[24]))
	bF = *(*int32)(unsafe.Add(a, _consts[22]))
	if bF != 0 {
		T = bF
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bG
	bH = 0
	bI = *(*int32)(unsafe.Add(a, uint32(bG+28)))
	if bI == bH {
		T = bH
		goto j
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	T = dY
j:
	dZ = *(*int32)(unsafe.Add(a, uint32(bE+44)))
	bJ = base.B2i32(T != dZ)
	U = aD
	bK = T
	V = bE
	goto a5
a6:
	if bJ == 0 {
		goto bb
	}
	bN = *(*int32)(unsafe.Add(a, _consts[22]))
	if bN != 0 {
		aE = bN
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bO
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(bO+28)))
	if bQ == bP {
		aE = bP
		goto k
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bQ+12)))
	aE = d2
k:
	aF = aE
	goto a7
bb:
	bL = V + 48
	d1 = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = d1 + 1
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	*(*int32)(unsafe.Add(a, uint32(S))) = bM
	goto h
a8:
	m.StepsLeft = b - 1
	Fn7437(m, aF, V, S)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		goto ba
	}
	goto h
a9:
	m.G0 = U + 16
	goto i
as:
	eh = 18641296
	ei = *(*int32)(unsafe.Add(a, _consts[23]))
	aG = ei + 1
	*(*int32)(unsafe.Add(a, _consts[23])) = aG
	bS = *(*int32)(unsafe.Add(a, _consts[22]))
	if bS != 0 {
		Y = aG
		aI = bS
		goto e
	}
	bT = y + 12
	X = *(*int32)(unsafe.Add(a, _consts[24]))
	ej = *(*int32)(unsafe.Add(a, uint32(X+184)))
	ek = *(*int32)(unsafe.Add(a, uint32(X+44)))
	if ej == ek {
	}
	aH = X + 48
	el = *(*int32)(unsafe.Add(a, uint32(aH)))
	bU = el - 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = bU
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	em = *(*int32)(unsafe.Add(a, uint32(aH)))
	if em == 0 {
		goto bc
	}
bd:
	bV = aG
	bW = bT
	goto at
bc:
	*(*int32)(unsafe.Add(a, uint32(X+44))) = 0
	goto bd
au:
	bX = p + 4
	*(*int32)(unsafe.Add(a, uint32(bX))) = Y
	eo = *(*int32)(unsafe.Add(a, uint32(p+12)))
	Z = eo
	aJ = bX
	goto av
aw:
	eq = m.G1
	if eq == 2 {
		goto be
	}
	ab = Z
	I = 16842089
	aK = 1101
	aL = 1
bf:
	ez = m.G1
	if ez == 2 {
		goto bg
	}
	ac = 0
bh:
	eG = m.G1
	bY = 0
	if base.B2i32(eG == bY)|base.B2i32(ac == bY) != 0 {
		goto bi
	}
	ad = ab
bj:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(ac == 1) != 0 {
		goto bk
	}
	aM = I
bl:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(ac == 2) != 0 {
		goto bm
	}
l:
	eX = m.G1
	if eX == 1 {
		g = c
		h = Z
		i = aJ
		j = p
		k = d
		l = e
		n = B
		o = 5
		goto a
	}
	goto ax
be:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 16
	eu = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(aa)))
	ew = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = ev
	I = ew
	aK = ex
	aL = ey
	goto bf
d:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = aP
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aN
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aL
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 16
	goto l
bg:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	ac = eF
	goto bh
bi:
	bZ = 0
	m.StepsLeft = b - 1
	eH = Fn1784(m, ab, bZ, 10)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		aN = ab
		aO = I
		aP = bZ
		goto d
	}
	ad = eH
	goto bj
bk:
	m.StepsLeft = b - 1
	eK = Fn6293(m, I)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	eL = m.G1
	if eL == b0 {
		aN = ad
		aO = I
		aP = b0
		goto d
	}
	aM = eK
	goto bl
bm:
	b1 = 1
	m.StepsLeft = b - 1
	Fn7035(m, ad, aM, aK, aL, b1)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == b1 {
		aN = ad
		aO = aM
		aP = 2
		goto d
	}
	goto l
ay:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	C = eZ
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = C | 16384
	if C != aQ {
		goto bo
	}
	b3 = aQ
bp:
	e1 = *(*int32)(unsafe.Add(a, _consts[25]))
	af = c + 36
	ag = e1
	D = b3
	goto az
bo:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if C == J {
		goto bq
	}
	b2 = J
br:
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	e0 = base.B2i32(C != J)
	if C != J {
		C = J
		goto bn
	}
	b3 = e0
	goto bp
bq:
	b2 = aQ
	goto br
aA:
	m.StepsLeft = b - 1
	e3 = Fn1712(m, ag, p)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		g = c
		h = af
		i = ag
		j = p
		k = d
		l = e
		n = D
		o = 6
		goto a
	}
	aR = e3
	goto aB
aC:
	e6 = *(*int32)(unsafe.Add(a, uint32(aR+20)))
	*(*int32)(unsafe.Add(a, uint32(af))) = e6
	aS = c + 94
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	b4 = e7 | 2
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(b4)
	aT = aS
	K = b4
	goto aD
aE:
	e9 = m.G1
	if e9 == 2 {
		goto bs
	}
	ah = c
	aV = e
	ai = d
bt:
	fh = m.G1
	if fh == 2 {
		goto bu
	}
	aW = 0
bv:
	fo = m.G1
	b5 = 0
	if base.B2i32(fo == b5)|base.B2i32(aW == b5) != 0 {
		goto bw
	}
bx:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(aW == 1) != 0 {
		goto by
	}
bz:
	ft = m.G1
	if ft == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fD = m.G1
	if fD == 1 {
		g = c
		h = aT
		i = K
		j = p
		k = d
		l = e
		n = D
		o = 7
		goto a
	}
	b9 = b8
	goto aF
bs:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 12
	fd = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(aU)))
	ff = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	ah = fe
	aV = ff
	ai = fg
	goto bt
n:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = b7
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = ah
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = ai
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 12
	b8 = 0
	goto m
bu:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	aW = fn
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn6851(m, ah)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		b7 = 0
		goto n
	}
	goto bx
by:
	m.StepsLeft = b - 1
	fr = Fn6854(m, ah, aV, ai)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	fs = m.G1
	if fs == b6 {
		b7 = b6
		goto n
	}
	goto bz
bA:
	b8 = ai
	goto m
aG:
	fF = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	aj = base.B2i32(fF != 1)
	goto aH
aI:
	if aj != 0 {
		a3 = aj
		goto f
	}
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	cb = base.B2i32(ca&1 == 0)
	if ca&1 == 0 {
		a3 = cb
		goto f
	}
	aY = cb
	goto aJ
aK:
	cc = 0
	fI = m.G1
	if fI == 2 {
		goto bB
	}
	ak = 16779359
	a0 = 25
	cd = cc
bC:
	fQ = m.G1
	if fQ == 2 {
		goto bD
	}
	ce = cc
bE:
	fX = m.G1
	if fX == 0 {
		goto bF
	}
	a1 = cd
bG:
	fZ = m.G1
	cf = 0
	if base.B2i32(fZ == cf)|base.B2i32(ce == cf) != 0 {
		goto bH
	}
	ch = ak
bI:
	f2 = m.G1
	if f2 == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gc = m.G1
	if gc == 1 {
		g = c
		h = aY
		i = K
		j = p
		k = d
		l = e
		n = D
		o = 8
		goto a
	}
	al = ci
	goto aL
bB:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 12
	fM = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	fO = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	ak = fN
	a0 = fO
	cd = fP
	goto bC
bK:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = cg
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ak
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = a1
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 12
	ci = 0
	goto o
bD:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	ce = fW
	goto bE
bF:
	fY = *(*int32)(unsafe.Add(a, _consts[5]))
	a1 = fY
	goto bG
bH:
	cg = 0
	m.StepsLeft = b - 1
	f0 = Fn5906(m, a1, ak, a0, cg)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		goto bK
	}
	ch = f0
	goto bI
bJ:
	ci = ch
	goto o
aM:
	cj = 2
	m.StepsLeft = b - 1
	ge = Fn7214(m, cj, 1117, 18637067, cj, al, p)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		g = c
		h = al
		i = K
		j = p
		k = d
		l = e
		n = D
		o = 9
		goto a
	}
	ck = ge
	goto aN
aO:
	m.G0 = y + 16
	m.StepsLeft = b
	return c
G:
	gi = *(*int32)(unsafe.Add(a, _consts[28]))
	am = gi
	goto H
I:
	m.StepsLeft = b - 1
	Fn2345(m, am, 16923643, 0)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		g = am
		h = a4
		i = a5
		j = a6
		k = a7
		l = e
		n = a8
		o = 10
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	gn = *(*int32)(unsafe.Add(a, _consts[29]))
	if v == 0 {
		goto p
	}
	if v&3 != 0 {
		goto p
	}
	L = v + 4
b:
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	if an == 0 {
		goto bL
	}
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if gp&8220 != 0 {
		goto bM
	}
	co = an
bN:
	cp = co
bO:
	*(*int32)(unsafe.Add(a, uint32(y))) = cp
	ao = gn
	goto N
p:
	switch v {
	case 0:
		L = 18652948
		goto b
	default:
	case 2:
		goto bP
	case 6:
		goto bQ
	}
	if v&1 != 0 {
		goto bR
	}
	cm = 18654428
bS:
	L = cm
	goto b
bQ:
	L = 18652944
	goto b
bP:
	L = 18652940
	goto b
bR:
	cm = 18652876
	goto bS
bL:
	cp = 0
	goto bO
bM:
	cn = an
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(cn+20)))
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	if gq&8220 != 0 {
		cn = bd
		goto bT
	}
	co = bd
	goto bN
O:
	m.StepsLeft = b - 1
	Fn2345(m, ao, 16959002, y)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		g = v
		h = ao
		i = a9
		j = ba
		k = bb
		l = e
		n = bc
		o = 11
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	Fn2372(m, N, 16778359)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		g = ap
		h = aq
		i = ar
		j = as
		k = N
		l = e
		n = at
		o = 12
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1755(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ci, cj, ck, cl, cm, k, cn, co, cp, cq, cr, cs, ct, c, B int32
	var a3, L, t, a4, N, cu, cv, cw, cx, cy, cz, cA, i, cB, cC, a5 int32
	var cD, aE, f, cE, a6, aF, cF, a7, aG, cG, cH, cI, cJ, cK, a8, cL int32
	var cM, a9, ba, cN, cO, cP, cQ, cR, cS, cT, bb, cU, cV, bc, cW, O int32
	var P, cX, cY, bd, Q, cZ, be, c0, c1, bf, aH, c2, c3, c4, c5, c6 int32
	var c7, c8, bg, c9, da, db, bh, dc, g, dd, de, df, bi, dg, R, u int32
	var dh, S, di, dj, C, T, D, dk, dl, bj, dm, U, dn, bk, do, bl int32
	var bm, V, v, W, X, dp, bn, bo, bp, bq, aI, aJ, aK, Y, dq, aL int32
	var dr, ds, Z, dt, du, br, bs, E, e, bt, aa, w, dv, bu, dw, dx int32
	var ab, dy, aM, aN, bv, bw, aO, x, dz, aP, dA, dB, dC, dD, dE, bx int32
	var dF, dG, by, bz, dH, dI, dJ, dK, dL, dM, dN, bA, dO, dP, bB, dQ int32
	var ac, ad, dR, dS, bC, ae, dT, bD, dU, dV, bE, aQ, dW, dX, dY, dZ int32
	var d0, d1, d2, bF, d3, d4, d5, bG, d6, h, d7, d8, bH, d9, bI, y int32
	var af, ea, ag, eb, ec, ah, F, G, ed, ee, ef, ai, eg, bJ, eh, bK int32
	var bL, aj, z, ak, al, bM, ei, bN, am, an, ao, ap, aq, ej, aR, bO int32
	var ek, bP, d, bQ, ar, as, el, em, en, at, A, eo, aS, aT, ep, eq int32
	var er, aU, es, bR, bS, aV, H, et, eu, au, ev, av, ew, I, ex, ey int32
	var ez, eA, eB, aw, eC, eD, eE, eF, ax, bT, bU, bV, eG, eH, eI, eJ int32
	var eK, eL, eM, bW, eN, eO, aW, bX, bY, bZ, b0, b1, eP, ay, eQ, b2 int32
	var az, b3, aA, eR, b4, eS, b5, b6, b7, b8, b9, eT, aX, aY, eU, ca int32
	var eV, eW, eX, eY, eZ, e0, e1, e2, aB, e3, e4, e5, e6, cb, e7, e8 int32
	var aZ, e9, fa, cc, cd, aC, J, a0, fb, fc, fd, K, fe, ff, fg, ce int32
	var fh, fi, aD, fj, fk, a1, fl, cf, fm, fn, a2, cg, ch, fo, l, n int32
	var o, p, q, r, fp, fq, fr, fs, ft, fu, s, fv, fw, fx int32
	j = 0
	ci = m.G1
	if ci == 2 {
		goto s
	}
	c = l0
	B = j
	a3 = j
	L = j
	t = j
	a4 = j
	N = j
t:
	cu = m.G1
	if cu == 2 {
		goto u
	}
	i = j
v:
	cB = m.G1
	if cB == 0 {
		goto w
	}
	aE = a3
	f = a4
x:
	cE = m.G1
	if cE == 0 {
		goto y
	}
	aF = aE
z:
	cF = m.G1
	a7 = 0
	if base.B2i32(cF == a7)|base.B2i32(i == a7) != 0 {
		goto A
	}
	g = L
B:
	dd = m.G1
	if dd == 0 {
		goto C
	}
	R = B
	u = aF
D:
	dh = m.G1
	if dh == 0 {
		goto E
	}
	C = R
	T = g
	D = t
F:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(i == 1) != 0 {
		goto G
	}
	U = T
H:
	dn = m.G1
	if dn == 0 {
		goto I
	}
	bl = u
	bm = U
J:
	V = C
	v = bl
	W = bm
	X = D
c:
	dp = m.G1
	if dp != 0 {
		goto K
	}
	bn = c + 16
	if v != 0 {
		goto L
	}
	bo = bn
M:
	bp = bn
	bq = bo
N:
	aI = V
	aJ = bp
	aK = X
	Y = bq
e:
	dq = m.G1
	if dq != 0 {
		goto O
	}
	aL = base.B2i32(c == 0)
P:
	dr = m.G1
	if dr == 0 {
		goto Q
	}
	br = Y
	bs = aL
R:
	E = aI
	e = br
	bt = bs
	aa = aK
	w = N
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = m.G1
	if dv == 0 {
		goto T
	}
	ab = bt
U:
	dy = m.G1
	if dy == 0 {
		goto V
	}
	aO = ab
	x = aa
W:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(i == 2) != 0 {
		goto X
	}
	h = E
Y:
	d7 = m.G1
	if d7 == 0 {
		goto Z
	}
	y = aO
	af = w
aa:
	ea = m.G1
	if ea == 0 {
		goto ab
	}
	ah = h
	F = x
	G = af
ac:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(i == 3) != 0 {
		goto ad
	}
	ai = ah
ae:
	eg = m.G1
	if eg == 0 {
		goto af
	}
	bK = ai
	bL = y
ag:
	aj = bK
	z = bL
	ak = F
	al = G
d:
	if z != 0 {
		goto ah
	}
	bM = e + 16
ai:
	ei = m.G1
	if ei != 0 {
		goto aj
	}
	bN = bM
ak:
	am = aj
	an = z
	ao = ak
	ap = al
	aq = bN
f:
	ej = m.G1
	if ej == 0 {
		goto al
	}
	bO = aq
am:
	ek = m.G1
	if ek == 0 {
		goto a
	}
	bP = am
	d = bO
	bQ = an
	ar = ao
	as = ap
an:
	el = m.G1
	if el == 0 {
		goto ao
	}
	at = bP
	A = bQ
ap:
	eo = m.G1
	if eo == 0 {
		goto aq
	}
	aT = at
ar:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(i == 4) != 0 {
		goto as
	}
at:
	er = m.G1
	if er == 0 {
		goto au
	}
	bR = aT
	bS = A
av:
	aV = bR
	H = bS
g:
	et = m.G1
	if et == 0 {
		goto aw
	}
	au = aV
ax:
	ev = m.G1
	if ev == 0 {
		goto ay
	}
	av = au
az:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(i == 5) != 0 {
		goto aA
	}
aB:
	cb = av
aC:
	e7 = m.G1
	if e7 == 0 {
		goto aD
	}
	aZ = cb
aE:
	e9 = m.G1
	if e9 == 0 {
		goto aF
	}
	aC = aZ
	J = ar
	a0 = as
aG:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(i == 6) != 0 {
		goto aH
	}
	K = aC
aI:
	fe = m.G1
	if fe == 0 {
		goto aJ
	}
aK:
	ce = K
aL:
	fh = m.G1
	if fh == 0 {
		goto aM
	}
a:
	fo = m.G1
	if fo == 0 {
		goto aN
	}
aO:
	m.StepsLeft = b
	return
s:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 28
	cm = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(k)))
	co = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = cn
	B = ct
	a3 = co
	L = cp
	t = cq
	a4 = cr
	N = cs
	goto t
b:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = r
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = q
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 28
	m.StepsLeft = b
	return
u:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	i = cA
	goto v
w:
	cC = m.G0
	a5 = cC - 16
	m.G0 = a5
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aE = base.B2i32(cD&1 == 0)
	f = a5
	goto x
y:
	if aE == 0 {
		goto aP
	}
aQ:
	aI = B
	aJ = L
	aK = t
	Y = c + 16
	goto e
aR:
	aF = a6
	goto z
aP:
	a6 = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if a6 != 0 {
		goto aR
	}
	goto aQ
A:
	aG = 0
	cG = m.G1
	if cG == 2 {
		goto aS
	}
	a9 = aG
	ba = aG
aT:
	cN = m.G1
	if cN == 2 {
		goto aU
	}
	bb = aG
aV:
	cU = m.G1
	if cU == 0 {
		goto aW
	}
	O = a9
	P = ba
aX:
	cX = m.G1
	if cX == 0 {
		goto aY
	}
	Q = O
aZ:
	cZ = m.G1
	be = 0
	if base.B2i32(cZ == be)|base.B2i32(bb == be) != 0 {
		goto a0
	}
	bf = Q
a1:
	aH = bf
h:
	c2 = m.G1
	if c2 == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dc = m.G1
	if dc == 1 {
		l = B
		n = aF
		o = L
		p = t
		q = N
		r = 0
		goto b
	}
	g = bh
	goto B
aS:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 8
	cK = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(a8)))
	cM = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	a9 = cL
	ba = cM
	goto aT
a3:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = Q
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = P
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 8
	bh = 0
	goto i
aU:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	bb = cT
	goto aV
aW:
	cV = m.G0
	bc = cV - 16
	m.G0 = bc
	cW = *(*int32)(unsafe.Add(a, _consts[30]))
	O = cW
	P = bc
	goto aX
aY:
	if O == 0 {
		goto a4
	}
	cY = *(*int32)(unsafe.Add(a, _consts[31]))
	if cY == 0 {
		aH = O
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bd
	Q = bd
	goto aZ
a4:
	aH = 18637072
	goto h
a0:
	m.StepsLeft = b - 1
	c0 = Fn7216(m, Q)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto a3
	}
	bf = c0
	goto a1
a2:
	m.G0 = P + 16
	bh = aH
	goto i
C:
	if g == 0 {
		goto j
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(g+72))))
	if de != 0 {
		goto j
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(g+73))))
	if df == 0 {
		aI = B
		aJ = g
		aK = t
		Y = c + 16
		goto e
	}
j:
	bi = 0
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	R = base.B2i32(dg&1 == bi)
	u = bi
	goto D
E:
	if R != 0 {
		V = R
		v = u
		W = g
		X = t
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+96)))
	di = base.B2i32(S == 0)
	if S == 0 {
		V = S
		v = u
		W = g
		X = di
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint32(g)))
	C = S
	T = dj
	D = f + 8
	goto F
G:
	m.StepsLeft = b - 1
	dl = Fn5818(m, C, T, D)
	a = m.M
	b = m.StepsLeft
	bj = 1
	dm = m.G1
	if dm == bj {
		l = C
		n = u
		o = T
		p = D
		q = N
		r = bj
		goto b
	}
	U = dl
	goto H
I:
	bk = base.B2i32(U == 0)
	if U == 0 {
		V = C
		v = u
		W = bk
		X = D
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bl = do
	bm = bk
	goto J
K:
	bp = W
	bq = v
	goto N
L:
	bo = v
	goto M
O:
	aL = aJ
	goto P
Q:
	if aL != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	if ds&31 != 2 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if Z == 10 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c+52)))
	if dt != 0 {
		goto a
	}
	du = base.B2i32(Z == 0)
	if Z == 0 {
		goto a
	}
	br = Z
	bs = du
	goto R
T:
	if e&3 == 0 {
		goto a5
	}
a6:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	ab = base.B2i32(dx&1 == 0)
	goto U
a5:
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	dw = base.B2i32(bu&31 == 2)
	if bu&31 == 2 {
		bP = E
		d = e
		bQ = dw
		ar = aa
		as = w
		goto an
	}
	goto a6
V:
	if ab == 0 {
		goto a7
	}
	bv = ab
	bw = aa
a8:
	am = E
	an = bv
	ao = bw
	ap = w
	aq = e + 16
	goto f
a9:
	aO = aN
	x = aM
	goto W
a7:
	aM = e + 96
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN != 0 {
		goto a9
	}
	bv = aN
	bw = aM
	goto a8
X:
	aP = 0
	dA = m.G1
	if dA == 2 {
		goto ba
	}
	by = aP
	bz = aP
bb:
	dH = m.G1
	if dH == 2 {
		goto bc
	}
	bA = aP
bd:
	dO = m.G1
	if dO == 0 {
		goto be
	}
	ac = by
	ad = bz
bf:
	dR = m.G1
	if dR == 0 {
		goto bg
	}
	ae = ac
bh:
	dT = m.G1
	bD = 0
	if base.B2i32(dT == bD)|base.B2i32(bA == bD) != 0 {
		goto bi
	}
	bE = ae
bj:
	aQ = bE
k:
	dW = m.G1
	if dW == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d6 = m.G1
	if d6 == 1 {
		l = E
		n = e
		o = aO
		p = x
		q = w
		r = 2
		goto b
	}
	h = bG
	goto Y
ba:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 8
	dE = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(bx)))
	dG = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	by = dF
	bz = dG
	goto bb
bl:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ae
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = ad
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 8
	bG = 0
	goto l
bc:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bA = dN
	goto bd
be:
	dP = m.G0
	bB = dP - 16
	m.G0 = bB
	dQ = *(*int32)(unsafe.Add(a, _consts[30]))
	ac = dQ
	ad = bB
	goto bf
bg:
	if ac == 0 {
		goto bm
	}
	dS = *(*int32)(unsafe.Add(a, _consts[31]))
	if dS == 0 {
		aQ = ac
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bC
	ae = bC
	goto bh
bm:
	aQ = 18637072
	goto k
bi:
	m.StepsLeft = b - 1
	dU = Fn7216(m, ae)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		goto bl
	}
	bE = dU
	goto bj
bk:
	m.G0 = ad + 16
	bG = aQ
	goto l
Z:
	if h == 0 {
		goto m
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(h+72))))
	if d8 != 0 {
		goto m
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(h+73))))
	if bH == 0 {
		am = h
		an = bH
		ao = x
		ap = w
		aq = e + 16
		goto f
	}
m:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	bI = 0
	y = bI
	af = base.B2i32(d9&1 == bI)
	goto aa
ab:
	if af != 0 {
		aj = h
		z = y
		ak = x
		al = af
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	eb = base.B2i32(ag == 0)
	if ag == 0 {
		aj = h
		z = y
		ak = ag
		al = eb
		goto d
	}
	ec = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = ec
	F = ag
	G = f + 12
	goto ac
ad:
	m.StepsLeft = b - 1
	ee = Fn5818(m, F, ah, G)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		l = ah
		n = e
		o = y
		p = F
		q = G
		r = 3
		goto b
	}
	ai = ee
	goto ae
af:
	bJ = base.B2i32(ai == 0)
	if ai == 0 {
		aj = bJ
		z = y
		ak = F
		al = G
		goto d
	}
	eh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bK = bJ
	bL = eh
	goto ag
ah:
	bM = z
	goto ai
aj:
	bN = e
	goto ak
al:
	aR = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	if aR != 0 {
		E = am
		e = aR
		bt = an
		aa = ao
		w = ap
		goto S
	}
	bO = aR
	goto am
ao:
	em = int32(*(*uint16)(unsafe.Add(a, uint32(d+88))))
	en = *(*int32)(unsafe.Add(a, _consts[32]))
	at = base.B2i32(en == d)
	A = em
	goto ap
aq:
	if at != 0 {
		aV = at
		H = A
		goto g
	}
	aS = A & 65535
	if aS != 0 {
		aV = aS
		H = A
		goto g
	}
	aT = aS
	goto ar
as:
	m.StepsLeft = b - 1
	Fn1755(m, d)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		l = aT
		n = d
		o = A
		p = ar
		q = as
		r = 4
		goto b
	}
	goto at
au:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(d+88))))
	es = base.B2i32(aU == 0)
	if aU == 0 {
		goto a
	}
	bR = es
	bS = aU
	goto av
aw:
	eu = *(*int32)(unsafe.Add(a, _consts[22]))
	au = eu
	goto ax
ay:
	if au != 0 {
		cb = au
		goto aC
	}
	av = f + 4
	goto az
aA:
	I = 0
	ex = m.G1
	if ex == 2 {
		goto bn
	}
	ax = av
	bT = I
	bU = I
	bV = I
bo:
	eG = m.G1
	if eG == 2 {
		goto bp
	}
	bW = I
bq:
	eN = m.G1
	if eN == 0 {
		goto br
	}
	b2 = I
	az = bT
	b3 = bU
	aA = bV
bs:
	eR = m.G1
	if eR == 0 {
		goto bt
	}
	aY = b3
bu:
	eU = m.G1
	ca = 0
	if base.B2i32(eU == ca)|base.B2i32(bW == ca) != 0 {
		goto bv
	}
n:
	eW = m.G1
	if eW == 0 {
		goto bw
	}
o:
	e6 = m.G1
	if e6 == 1 {
		l = av
		n = d
		o = H
		p = ar
		q = as
		r = 5
		goto b
	}
	goto aB
bn:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 16
	eB = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(aw)))
	eD = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = eC
	bT = eF
	bU = eD
	bV = eE
	goto bo
bx:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ax
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = az
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 16
	goto o
bp:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	bW = eM
	goto bq
br:
	eO = m.G0
	aW = eO - 16
	m.G0 = aW
	bX = *(*int32)(unsafe.Add(a, _consts[24]))
	bY = *(*int32)(unsafe.Add(a, _consts[22]))
	if bY != 0 {
		ay = bY
		goto p
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = bZ
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(bZ+28)))
	if b1 == b0 {
		ay = b0
		goto p
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b1+12)))
	ay = eP
p:
	eQ = *(*int32)(unsafe.Add(a, uint32(bX+44)))
	b2 = base.B2i32(ay != eQ)
	az = aW
	b3 = ay
	aA = bX
	goto bs
bt:
	if b2 == 0 {
		goto by
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[22]))
	if b6 != 0 {
		aX = b6
		goto q
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = b7
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(b7+28)))
	if b9 == b8 {
		aX = b8
		goto q
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b9+12)))
	aX = eT
q:
	aY = aX
	goto bu
by:
	b4 = aA + 48
	eS = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = eS + 1
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	*(*int32)(unsafe.Add(a, uint32(ax))) = b5
	goto n
bv:
	m.StepsLeft = b - 1
	Fn7437(m, aY, aA, ax)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		goto bx
	}
	goto n
bw:
	m.G0 = az + 16
	goto o
aD:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(d+93))))
	aZ = base.B2i32(e8 != 1)
	goto aE
aF:
	if aZ != 0 {
		cc = int32(*(*uint16)(unsafe.Add(a, uint32(d+88))))
		cd = cc << 2
		aC = cd + 4
		J = cd
		a0 = cc
		goto aG
	}
	fa = *(*int32)(unsafe.Add(a, uint32(d+52)))
	ce = fa
	goto aL
aH:
	m.StepsLeft = b - 1
	fc = Fn2944(m, aC)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		l = aC
		n = d
		o = H
		p = J
		q = a0
		r = 6
		goto b
	}
	K = fc
	goto aI
aJ:
	if a0 == 0 {
		goto r
	}
	if J == 0 {
		goto r
	}
	ff = *(*int32)(unsafe.Add(a, uint32(d+52)))
	base.MemoryCopy(m, K, ff, J)
r:
	*(*int32)(unsafe.Add(a, uint32(K+J))) = d
	fg = 1
	*(*uint8)(unsafe.Add(a, uint32(d+93))) = uint8(fg)
	*(*int32)(unsafe.Add(a, uint32(d+52))) = K
	goto aK
aM:
	fi = *(*int32)(unsafe.Add(a, _consts[22]))
	if fi == 0 {
		goto bz
	}
bA:
	fn = 0
	*(*uint8)(unsafe.Add(a, uint32(c+93))) = uint8(fn)
	*(*int32)(unsafe.Add(a, uint32(c+52))) = ce
	a2 = 65535
	cg = H&a2 + 1
	if uint32(cg) < uint32(a2) {
		goto bB
	}
	ch = a2
bC:
	*(*uint16)(unsafe.Add(a, uint32(c+88))) = uint16(ch)
	goto a
bz:
	aD = *(*int32)(unsafe.Add(a, _consts[24]))
	fj = *(*int32)(unsafe.Add(a, uint32(aD+184)))
	fk = *(*int32)(unsafe.Add(a, uint32(aD+44)))
	if fj == fk {
	}
	a1 = aD + 48
	fl = *(*int32)(unsafe.Add(a, uint32(a1)))
	cf = fl - 1
	*(*int32)(unsafe.Add(a, uint32(a1))) = cf
	*(*int32)(unsafe.Add(a, uint32(f+4))) = cf
	fm = *(*int32)(unsafe.Add(a, uint32(a1)))
	if fm == 0 {
		goto bD
	}
bE:
	goto bA
bD:
	*(*int32)(unsafe.Add(a, uint32(aD+44))) = 0
	goto bE
bB:
	ch = cg
	goto bC
aN:
	m.G0 = f + 16
	goto aO
}
func Fn1798(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, b4, b5, b6, b7, b8, i, b9, ca, cb, cc, cd, ce, cf, c, f int32
	var aW, t, u, v, w, cg, ch, ci, cj, ck, cl, cm, x, cn, y, co int32
	var as, aX, at, aY, cp, H, cq, au, cr, cs, I, J, ct, cu, cv, cw int32
	var cx, K, cy, cz, aZ, cA, o, L, cB, a0, a1, cC, a2, e, cD, z int32
	var cE, av, a3, aw, a4, cF, N, cG, ax, cH, cI, O, P, cJ, cK, cL int32
	var cM, cN, Q, cO, cP, a5, cQ, p, a6, cR, q, ay, cS, a7, cT, cU int32
	var cV, cW, cX, j, cY, cZ, c0, c1, c2, c3, c4, az, a8, a9, ba, bb int32
	var bc, A, c5, c6, c7, c8, c9, da, db, aA, dc, dd, bd, aB, aC, B int32
	var de, be, g, bf, bg, R, C, df, dg, S, dh, bh, aD, bi, aE, T int32
	var di, bj, aF, dj, dk, dl, dm, dn, bk, do, dp, bl, bm, dq, dr, ds int32
	var dt, du, dv, dw, bn, dx, dy, bo, dz, U, V, dA, dB, bp, W, dC int32
	var bq, dD, dE, br, aG, dF, dG, dH, dI, dJ, dK, dL, bs, dM, dN, dO int32
	var bt, dP, h, dQ, dR, bu, dS, bv, r, X, dT, aH, dU, dV, Y, D int32
	var E, dW, dX, bw, dY, bx, dZ, d0, by, s, Z, aa, bz, d1, bA, aI int32
	var aJ, aK, aL, d2, F, aM, d3, bB, aN, d4, bC, bD, bE, bF, bG, d5 int32
	var d6, d7, d8, d9, ea, k, eb, ec, ed, bH, ee, ab, ef, ac, ad, eg int32
	var bI, eh, bJ, l, bK, aO, ei, ej, bL, ek, bM, el, ae, aP, em, aQ int32
	var en, eo, aR, ep, bN, G, af, eq, bO, er, es, et, bP, bQ, eu, bR int32
	var ev, ag, bS, ew, ex, bT, bU, bV, bW, bX, bY, aS, aT, ah, ai, bZ int32
	var b0, ey, b1, aU, aj, ez, b2, eA, eB, eC, eD, b3, ak, eE, aV, eF int32
	var al, am, an, ao, ap, aq, ar, eG, eH, eI, eJ, eK, eL, n, eM, eN int32
	var eO int32
	var eP, eQ int64
	d = 0
	b4 = m.G1
	if b4 == 2 {
		goto r
	}
	c = l0
	f = l1
	aW = d
	t = d
	u = d
	v = d
	w = d
s:
	cg = m.G1
	if cg == 2 {
		goto t
	}
	x = d
u:
	cn = m.G1
	if cn == 0 {
		goto v
	}
	L = aW
w:
	cB = m.G1
	if cB == 0 {
		goto x
	}
	q = L
	ay = t
y:
	cS = m.G1
	a7 = 0
	if base.B2i32(cS == a7)|base.B2i32(x == a7) != 0 {
		goto z
	}
	ab = ay
A:
	ef = m.G1
	if ef == 0 {
		goto B
	}
	ac = q
	ad = ab
e:
	eg = m.G1
	if eg == 0 {
		goto C
	}
	bJ = ac
D:
	l = c
	bK = bJ
	aO = ad
E:
	ei = m.G1
	if ei == 0 {
		goto F
	}
	ae = bK
	aP = aO
G:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(x == 1) != 0 {
		goto H
	}
	aR = ae
I:
	ep = m.G1
	if ep == 0 {
		goto J
	}
	G = aR
	af = aP
K:
	eq = m.G1
	if af != 0 {
		goto L
	}
	bO = 1
M:
	if bO != 0 {
		goto N
	}
	bQ = G
O:
	eu = m.G1
	if eu == 0 {
		goto P
	}
	bW = l
	bX = bQ
	bY = af
	aS = v
Q:
	aT = bW
	ah = bX
	ai = bY
	bZ = u
	b0 = w
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = m.G1
	if ey == 0 {
		goto S
	}
	aU = bZ
	aj = b0
T:
	ez = m.G1
	b2 = 0
	if aj&base.B2i32(ez == b2) == b2 {
		goto U
	}
	ak = ai
V:
	eE = m.G1
	if eE == 0 {
		goto W
	}
a:
	m.StepsLeft = b
	return
r:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 28
	b8 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = b9
	f = cf
	aW = ca
	t = cb
	u = cc
	v = cd
	w = ce
	goto s
d:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = ar
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aq
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 28
	m.StepsLeft = b
	return
t:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	x = cm
	goto u
v:
	y = 0
	co = m.G0
	as = co - 16
	m.G0 = as
	if c == y {
		o = y
		goto b
	}
	if c&3 != 0 {
		o = y
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, _consts[22]))
	if aX == 0 {
		goto X
	}
	H = aX
Y:
	if H != 0 {
		goto Z
	}
aa:
	au = H
g:
	m.StepsLeft = b - 1
	cr = Fn2800(m, au)
	a = m.M
	b = m.StepsLeft
	I = cr
ab:
	J = 0
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if ct == J {
		goto h
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+36)))
	if cv == I {
		goto h
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(I+16))))
	if cw&128 == 0 {
		o = J
		goto b
	}
h:
	cx = *(*int32)(unsafe.Add(a, uint32(I+1340)))
	if cx == 0 {
		o = J
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(K+28))))
	if cy&1 == 0 {
		o = J
		goto b
	}
	eP = *(*int64)(unsafe.Add(a, uint32(K+8)))
	cz = *(*int32)(unsafe.Add(a, uint32(K+4)))
	aZ = base.I32_wrap_i64(int64(uint64(eP*base.I64_extend_i32_u(c-cz)) >> 48))
	cA = *(*int32)(unsafe.Add(a, uint32(K+int32(uint32(aZ)>>3)&8188+316)))
	o = int32(uint32(cA^-1)>>(uint(aZ)%32)) & 1
b:
	m.G0 = as + 16
	if o != 0 {
		goto a
	}
	L = base.B2i32(c == 0)
	goto w
ac:
	cs = *(*int32)(unsafe.Add(a, uint32(H+328)))
	I = cs
	goto ab
X:
	at = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = at
	if at == 0 {
		au = y
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(at+28)))
	if aY == 0 {
		au = y
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aY+12)))
	H = cp
	goto Y
Z:
	cq = *(*int32)(unsafe.Add(a, _consts[34]))
	if cq == 0 {
		goto ac
	}
	goto aa
x:
	if L != 0 {
		ac = L
		ad = t
		goto e
	}
	a0 = c & 3
	if a0 != 0 {
		ac = a0
		ad = t
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	cC = base.B2i32(a1&31 != 28)
	if a1&31 != 28 {
		ac = cC
		ad = t
		goto e
	}
	a2 = c
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(a2+68)))
	if e == 0 {
		goto a
	}
	if e&3 == 0 {
		goto ae
	}
af:
	if e == 10 {
		goto a
	}
	z = 0
	cE = m.G0
	av = cE - 16
	m.G0 = av
	if e == z {
		p = z
		goto c
	}
	if e&3 != 0 {
		p = z
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[22]))
	if a3 == 0 {
		goto ag
	}
	N = a3
ah:
	if N != 0 {
		goto ai
	}
aj:
	ax = N
i:
	m.StepsLeft = b - 1
	cH = Fn2800(m, ax)
	a = m.M
	b = m.StepsLeft
	O = cH
ak:
	P = 0
	cJ = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if cJ == P {
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+36)))
	if cL == O {
		goto j
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(O+16))))
	if cM&128 == 0 {
		p = P
		goto c
	}
j:
	cN = *(*int32)(unsafe.Add(a, uint32(O+1340)))
	if cN == 0 {
		p = P
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(Q+28))))
	if cO&1 == 0 {
		p = P
		goto c
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(Q+8)))
	cP = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	a5 = base.I32_wrap_i64(int64(uint64(eQ*base.I64_extend_i32_u(e-cP)) >> 48))
	cQ = *(*int32)(unsafe.Add(a, uint32(Q+int32(uint32(a5)>>3)&8188+316)))
	p = int32(uint32(cQ^-1)>>(uint(a5)%32)) & 1
c:
	m.G0 = av + 16
	if p != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	cR = base.B2i32(a6&8223 == 8194)
	if a6&8223 == 8194 {
		goto a
	}
	q = e
	ay = cR
	goto y
ae:
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if cD&31 == 28 {
		a2 = e
		goto ad
	}
	goto af
al:
	cI = *(*int32)(unsafe.Add(a, uint32(N+328)))
	O = cI
	goto ak
ag:
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = aw
	if aw == 0 {
		ax = z
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	if a4 == 0 {
		ax = z
		goto i
	}
	cF = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	N = cF
	goto ah
ai:
	cG = *(*int32)(unsafe.Add(a, _consts[34]))
	if cG == 0 {
		goto al
	}
	goto aj
z:
	cT = m.G1
	if cT == 2 {
		goto am
	}
	az = q
	a8 = d
	a9 = d
	ba = d
	bb = d
	bc = d
	A = c
an:
	c5 = m.G1
	if c5 == 2 {
		goto ao
	}
	aA = d
ap:
	dc = m.G1
	if dc == 0 {
		goto aq
	}
	aB = a8
	aC = a9
	B = bc
ar:
	de = m.G1
	if aC != 0 {
		goto as
	}
	be = 1
at:
	if be == 0 {
		aN = aB
		goto k
	}
	g = az
	bf = aB
	bg = aC
	R = ba
	C = bb
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = m.G1
	if df == 0 {
		goto av
	}
	S = bf
aw:
	dh = m.G1
	if dh == 0 {
		goto ax
	}
	aE = S
	T = bg
ay:
	di = m.G1
	bj = 0
	if base.B2i32(di == bj)|base.B2i32(aA == bj) != 0 {
		goto az
	}
	h = R
aA:
	dQ = m.G1
	if dQ == 0 {
		goto aB
	}
	r = aE
	X = C
aC:
	dT = m.G1
	if dT == 0 {
		goto aD
	}
	Y = T
	D = h
	E = X
aE:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(aA == 1) != 0 {
		goto aF
	}
	bx = Y
aG:
	dZ = m.G1
	if dZ == 0 {
		goto aH
	}
	by = r
aI:
	s = by
	Z = D
	aa = E
f:
	if s != 0 {
		goto aJ
	}
	bz = g + 16
aK:
	d1 = m.G1
	if d1 != 0 {
		goto aL
	}
	bA = bz
aM:
	aI = s
	aJ = Z
	aK = aa
	aL = bA
l:
	d2 = m.G1
	if d2 == 0 {
		goto aN
	}
	bB = aI
aO:
	aN = bB
k:
	d4 = m.G1
	if d4 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ee = m.G1
	if ee == 1 {
		al = c
		am = q
		an = ay
		ao = u
		ap = v
		aq = w
		ar = 0
		goto d
	}
	ab = bH
	goto A
am:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 28
	cX = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	az = c4
	a8 = cZ
	a9 = c0
	ba = c1
	bb = c2
	bc = c3
	A = cY
	goto an
n:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bG
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bE
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bF
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = B
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 28
	bH = 0
	goto m
ao:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	aA = db
	goto ap
aq:
	dd = m.G0
	bd = dd - 16
	m.G0 = bd
	aB = 1
	aC = base.B2i32(az == A)
	B = bd
	goto ar
as:
	be = de
	goto at
av:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	S = base.B2i32(dg&1 == 0)
	goto aw
ax:
	if S == 0 {
		goto aQ
	}
	bi = S
aR:
	aI = bi
	aJ = R
	aK = C
	aL = g + 16
	goto l
aS:
	aE = aD
	T = bh
	goto ay
aQ:
	bh = g + 96
	aD = *(*int32)(unsafe.Add(a, uint32(bh)))
	if aD != 0 {
		goto aS
	}
	bi = aD
	goto aR
az:
	aF = 0
	dj = m.G1
	if dj == 2 {
		goto aT
	}
	bl = aF
	bm = aF
aU:
	dq = m.G1
	if dq == 2 {
		goto aV
	}
	bn = aF
aW:
	dx = m.G1
	if dx == 0 {
		goto aX
	}
	U = bl
	V = bm
aY:
	dA = m.G1
	if dA == 0 {
		goto aZ
	}
	W = U
a0:
	dC = m.G1
	bq = 0
	if base.B2i32(dC == bq)|base.B2i32(bn == bq) != 0 {
		goto a1
	}
	br = W
a2:
	aG = br
o:
	dF = m.G1
	if dF == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dP = m.G1
	if dP == 1 {
		bC = aE
		bD = T
		bE = R
		bF = C
		bG = 0
		goto n
	}
	h = bt
	goto aA
aT:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 8
	dn = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(bk)))
	dp = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	bl = do
	bm = dp
	goto aU
a4:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = W
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = V
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 8
	bt = 0
	goto p
aV:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bn = dw
	goto aW
aX:
	dy = m.G0
	bo = dy - 16
	m.G0 = bo
	dz = *(*int32)(unsafe.Add(a, _consts[30]))
	U = dz
	V = bo
	goto aY
aZ:
	if U == 0 {
		goto a5
	}
	dB = *(*int32)(unsafe.Add(a, _consts[31]))
	if dB == 0 {
		aG = U
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bp
	W = bp
	goto a0
a5:
	aG = 18637072
	goto o
a1:
	m.StepsLeft = b - 1
	dD = Fn7216(m, W)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto a4
	}
	br = dD
	goto a2
a3:
	m.G0 = V + 16
	bt = aG
	goto p
aB:
	if h == 0 {
		goto q
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(h+72))))
	if dR != 0 {
		goto q
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(h+73))))
	if bu == 0 {
		aI = bu
		aJ = h
		aK = C
		aL = g + 16
		goto l
	}
q:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	bv = 0
	r = bv
	X = base.B2i32(dS&1 == bv)
	goto aC
aD:
	if X != 0 {
		s = r
		Z = h
		aa = X
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(T)))
	dU = base.B2i32(aH == 0)
	if aH == 0 {
		s = r
		Z = h
		aa = dU
		goto f
	}
	dV = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = aH
	D = dV
	E = B + 12
	goto aE
aF:
	m.StepsLeft = b - 1
	dX = Fn5818(m, Y, D, E)
	a = m.M
	b = m.StepsLeft
	bw = 1
	dY = m.G1
	if dY == bw {
		bC = r
		bD = Y
		bE = D
		bF = E
		bG = bw
		goto n
	}
	bx = dX
	goto aG
aH:
	if bx == 0 {
		s = r
		Z = D
		aa = E
		goto f
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	by = d0
	goto aI
aJ:
	bz = s
	goto aK
aL:
	bA = g
	goto aM
aN:
	F = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	aM = base.B2i32(F != 0)
	d3 = base.B2i32(F == A)
	if F == A {
		aN = aM
		goto k
	}
	if F != 0 {
		g = F
		bf = aM
		bg = d3
		R = aJ
		C = aK
		goto au
	}
	bB = aM
	goto aO
aP:
	m.G0 = B + 16
	bH = aN
	goto m
B:
	if ab != 0 {
		l = q
		bK = q
		aO = ab
		goto E
	}
	goto a
C:
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	eh = base.B2i32(bI&8223 == 8194)
	if bI&8223 == 8194 {
		goto a
	}
	bJ = eh
	goto D
F:
	ej = *(*int32)(unsafe.Add(a, uint32(f)))
	if ej != 0 {
		goto a6
	}
	bM = aO
a7:
	el = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ae = el
	aP = bM
	goto G
a6:
	bL = *(*int32)(unsafe.Add(a, uint32(f+8)))
	ek = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bL <= ek {
		goto a
	}
	bM = bL
	goto a7
H:
	aQ = 1
	m.StepsLeft = b - 1
	en = Fn5821(m, ae, l, aQ)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == aQ {
		al = l
		am = ae
		an = aP
		ao = u
		ap = v
		aq = w
		ar = aQ
		goto d
	}
	aR = en
	goto I
J:
	if aR != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	G = bN
	af = base.B2i32(bN == 0)
	goto K
L:
	bO = eq
	goto M
N:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(x == 2) != 0 {
		goto a8
	}
	bP = G
a9:
	bQ = bP
	goto O
a8:
	m.StepsLeft = b - 1
	es = Fn1428(m, G, l)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		al = l
		am = G
		an = af
		ao = u
		ap = v
		aq = w
		ar = 2
		goto d
	}
	bP = es
	goto a9
P:
	bR = f + 4
	ev = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = ev + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l+56)))
	switch ag {
	case 0, 6:
		goto a
	default:
	}
	bS = ag + 12
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+2)))
	if ew&4 != 0 {
		goto ba
	}
	bT = bS
bb:
	bU = ag + 4
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if bV == 0 {
		goto a
	}
	bW = 0
	bX = bT
	bY = bV
	aS = bU
	goto Q
ba:
	ex = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = ex
	goto bb
S:
	b1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	aU = b1
	aj = base.B2i32(b1 == 0)
	goto T
U:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(x == 3) != 0 {
		goto bc
	}
bd:
	eC = m.G1
	if eC != 0 {
		goto be
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aS)))
	b3 = eD
bf:
	ak = b3
	goto V
bc:
	m.StepsLeft = b - 1
	Fn1798(m, aU, f)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		al = aT
		am = ah
		an = ai
		ao = aU
		ap = aS
		aq = aj
		ar = 3
		goto d
	}
	goto bd
be:
	b3 = ai
	goto bf
W:
	aV = aT + 1
	eF = base.B2i32(uint32(aV) < uint32(ak))
	if uint32(aV) < uint32(ak) {
		aT = aV
		ah = ah + 4
		ai = ak
		bZ = eF
		b0 = aj
		goto R
	}
	goto a
	goto a
}
func Fn1886(m *base.Module, l0 int32) int32 {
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
	cP = Fn5264(m, F)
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
	cX = Fn5253(m, w, am)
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
	c1 = Fn5264(m, an)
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
	c4 = Fn5253(m, w, Z)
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
		aa = 18652948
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
	bb = 18654428
a2:
	aa = bb
	goto h
a0:
	aa = 18652944
	goto h
aZ:
	aa = 18652940
	goto h
a1:
	bb = 18652876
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
	dF = Fn5242(m, L)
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
	ek = Fn5242(m, ad)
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
	eB = Fn6978(m, ay, 47, bA, ax)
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
	eE = Fn1855(m, y, H)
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
	e3 = Fn5242(m, P)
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
	fI = Fn5242(m, ah)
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
	fZ = Fn6978(m, d, 47, b4, E)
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
	f2 = Fn1855(m, l, C)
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
	f9 = Fn1848(m, aB, J)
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
	gc = Fn1842(m, k, ai, S)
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
func Fn2265(m *base.Module, l0 int32) int32 {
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
	cK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cP = *(*int32)(unsafe.Add(a, uint32(l)+28))
	cQ = *(*int32)(unsafe.Add(a, uint32(l)+32))
	fH = *(*float64)(unsafe.Add(a, uint32(l)+36))
	cR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	k = cJ
	bG = cR
	ae = cK
	af = cL
	ag = cM
	r = cO
	G = cN
	bH = cP
	s = cQ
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
	c4 = base.B2i32(ai == 17889812)
	if ai == 17889812 {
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
	Fn2371(m, av, 17889812)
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
	dt = Fn1414(m, bT, az)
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
	dY = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	fI = *(*float64)(unsafe.Add(a, uint32(bl)+8))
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
	Fn2388(m, d, 16795689)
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
	fK = Fn1650(m, d)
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
	fL = Fn4468(m, d)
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
	Fn2388(m, d, 16795689)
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
	ep = Fn4447(m, d, cq, 16795689, 3505)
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
	eG = Fn6978(m, f, 42, cv, ah)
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
	e3 = Fn6990(m, aK, bs, bt, bu, 10, cx)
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
	fi = Fn1448(m, h, 0)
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
	fn = Fn1428(m, h, as)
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
	fr = *(*int32)(unsafe.Add(a, _consts[6]))
	aZ = fr
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn2345(m, aZ, 16794271, 0)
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
	Fn2372(m, at, 16794305)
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
func Fn2274(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bU, bV, bW, bX, bY, r, bZ, b0, b1, b2, b3, b4, b5, c, aQ int32
	var G, H, s, t, I, b6, b7, b8, b9, ca, cb, cc, e, cd, z, ce int32
	var cf, aR, aS, W, aj, X, cg, J, aT, ak, al, am, ch, aU, ci, cj int32
	var aV, aW, ck, K, an, cl, aX, cm, cn, aY, co, aZ, a0, ao, a1, d int32
	var u, A, f, cp, L, a2, ap, aq, ar, cq, a3, cr, cs, a4, a5, ct int32
	var a6, cu, a7, cv, Y, as, cw, cx, cy, cz, cA, cB, cC, cD, Z, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, a8, cM, cN, a9, cO, ba, cP, cQ, cR int32
	var cS, cT, bb, cU, cV, cW, cX, cY, bc, cZ, v, bd, c0, N, c1, c2 int32
	var c3, c4, be, p, c5, c6, bf, bg, at, aa, w, c7, ab, au, av, c8 int32
	var c9, da, bh, db, bi, dc, bj, dd, ac, aw, de, df, dg, dh, di, dj int32
	var dk, dl, ad, dm, dn, do, dp, dq, dr, ds, dt, bk, du, dv, bl, dw int32
	var bm, dx, dy, dz, dA, dB, bn, dC, dD, dE, dF, dG, bo, dH, B, bp int32
	var dI, O, dJ, dK, dL, dM, bq, x, dN, dO, br, bs, ax, C, D, dP int32
	var ae, ay, az, dQ, dR, dS, bt, dT, dU, aA, dV, af, P, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, ag, d4, d5, d6, d7, d8, d9, ea, eb, bu, ec int32
	var ed, bv, ee, bw, ef, eg, eh, ei, ej, bx, ek, el, em, en, eo, by int32
	var ep, E, eq, er, bz, es, et, eu, bA, aB, ev, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, aC, F, Q, R, S, T, U, V int32
	var ew, ex, ey, ah, aD, aE, aF, aG, aH, aI, ez, eA, eB, ai, aJ, aK int32
	var aL, aM, aN, aO, eC, eD, eE, aP, bO, bP, bQ, bR, bS, bT, eF, eG int32
	var eH, g, h, i, j, k, l, n, o, eI, eJ, eK, eL, eM, eN, y int32
	var eO, eP, eQ int32
	q = 0
	bU = m.G1
	if bU == 2 {
		goto f
	}
	c = l0
	aQ = q
	G = q
	H = q
	s = q
	t = q
	I = q
g:
	b6 = m.G1
	if b6 == 2 {
		goto h
	}
	e = q
i:
	cd = m.G1
	if cd != 0 {
		goto j
	}
	z = base.B2i32(c == 0)
k:
	ce = m.G1
	if ce == 0 {
		goto l
	}
	W = z
	aj = H
	X = I
m:
	cg = m.G1
	if cg == 0 {
		goto n
	}
	al = G
	am = aj
o:
	ch = m.G1
	aU = 0
	if base.B2i32(ch == aU)|base.B2i32(e == aU) != 0 {
		goto p
	}
q:
	cj = m.G1
	if cj == 0 {
		goto r
	}
	aV = al
	aW = am
s:
	ck = m.G1
	if ck == 0 {
		goto t
	}
	ao = W
	a1 = aV
	d = aW
	u = s
	A = t
	f = X
u:
	cp = m.G1
	if cp == 0 {
		goto v
	}
	aq = ao
	ar = a1
w:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
y:
	cs = m.G1
	if cs == 0 {
		goto z
	}
	a4 = aq
	a5 = ar
A:
	ct = m.G1
	if ct == 0 {
		goto B
	}
	Y = a4
	as = a5
C:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	v = Y
E:
	bd = 1
	c0 = m.G1
	if c0 != 0 {
		goto F
	}
	N = base.B2i32(v&bd == 0)
G:
	c1 = m.G1
	if N|c1 == 0 {
		p = v >> (uint(bd) % 32)
		goto H
	}
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	be = A
J:
	p = be
H:
	c5 = m.G1
	if c5 == 0 {
		goto K
	}
	at = v
	aa = N
	w = u
L:
	c7 = m.G1
	if c7 == 0 {
		goto M
	}
	av = at
N:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
P:
	da = m.G1
	if da == 0 {
		goto Q
	}
	bh = av
R:
	db = m.G1
	if db == 0 {
		goto S
	}
	ac = bh
	aw = aa
T:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
	B = ac
V:
	bp = 1
	dI = m.G1
	if dI != 0 {
		goto W
	}
	O = base.B2i32(B&bp == 0)
X:
	dJ = m.G1
	if O|dJ == 0 {
		x = B >> (uint(bp) % 32)
		goto Y
	}
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(e == 6) != 0 {
		goto Z
	}
	bq = B
aa:
	x = bq
Y:
	dN = m.G1
	if dN == 0 {
		goto ab
	}
	ax = c
	C = O
	D = w
ac:
	dP = m.G1
	if dP == 0 {
		goto ad
	}
	az = ax
ae:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(e == 7) != 0 {
		goto af
	}
ag:
	dS = m.G1
	if dS == 0 {
		goto ah
	}
	bt = az
ai:
	dT = m.G1
	if dT == 0 {
		goto aj
	}
	af = bt
	P = d
ak:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(e == 8) != 0 {
		goto al
	}
	E = af
am:
	eq = m.G1
	er = m.G1
	if er != 0 {
		goto an
	}
	bz = base.B2i32(E&1 == 0)
ao:
	if eq|bz != 0 {
		goto ap
	}
	aB = E >> 1
aq:
	ev = m.G1
	if ev == 0 {
		goto ar
	}
	F = aB
	Q = x
	R = C
	S = P
	T = D
	U = p
	V = f
b:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(e == 10) != 0 {
		goto as
	}
at:
	ey = m.G1
	if ey == 0 {
		goto au
	}
	ah = F
	aD = Q
	aE = R
	aF = S
	aG = T
	aH = U
	aI = V
av:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(e == 11) != 0 {
		goto aw
	}
ax:
	eB = m.G1
	if eB == 0 {
		goto ay
	}
	ai = ah
	aJ = aD
	aK = aE
	aL = aF
	aM = aG
	aN = aH
	aO = aI
az:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(e == 12) != 0 {
		goto aA
	}
aB:
	eE = m.G1
	if eE == 0 {
		goto aC
	}
	aP = ai
	bO = aJ
	bP = aK
	bQ = aL
	bR = aM
	bS = aN
	bT = aO
aD:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(e == 13) != 0 {
		goto aE
	}
aF:
	eH = m.G1
	if eH == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 28
	bY = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = bZ
	aQ = b5
	G = b0
	H = b1
	s = b2
	t = b3
	I = b4
	goto g
a:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = o
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = n
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 28
	m.StepsLeft = b
	return 0
h:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	e = cc
	goto i
j:
	z = aQ
	goto k
l:
	if z != 0 {
		F = c
		Q = z
		R = G
		S = H
		T = s
		U = t
		V = I
		goto b
	}
	if c&3 != 0 {
		F = c
		Q = z
		R = G
		S = H
		T = s
		U = t
		V = I
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if cf&31 != 12 {
		F = c
		Q = z
		R = G
		S = H
		T = s
		U = t
		V = I
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aS = aR & -2
	W = aS
	aj = aS
	X = aR
	goto m
n:
	J = aj
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = base.B2i32(J == 17889008)
	if J == 17889008 {
		aV = aT
		aW = J
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if ak != 0 {
		J = ak
		goto aH
	}
	al = aT
	am = ak
	goto o
p:
	m.StepsLeft = b - 1
	Fn2371(m, W, 17889008)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		g = c
		h = W
		i = al
		j = am
		k = s
		l = t
		n = X
		o = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	K = c + 20
	an = X & 1
	if an != 0 {
		goto aI
	}
	cl = *(*int32)(unsafe.Add(a, uint32(K)))
	aX = cl
aJ:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aX+60))))
	cn = *(*int32)(unsafe.Add(a, _consts[35]))
	aY = cn + cm
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	if co&31 != 12 {
		ah = c
		aD = K
		aE = an
		aF = K
		aG = s
		aH = t
		aI = aY
		goto av
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a0 = aZ & -2
	ao = a0
	a1 = an
	d = K
	u = a0
	A = aZ
	f = aY
	goto u
aI:
	aX = K
	goto aJ
v:
	L = ao
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = base.B2i32(L == 17889008)
	if L == 17889008 {
		a4 = L
		a5 = a2
		goto A
	}
	ap = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if ap != 0 {
		L = ap
		goto aK
	}
	aq = ap
	ar = a2
	goto w
x:
	m.StepsLeft = b - 1
	Fn2371(m, u, 17889008)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cr = m.G1
	if cr == a3 {
		g = c
		h = aq
		i = ar
		j = d
		k = u
		l = A
		n = f
		o = a3
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a6 = A & 1
	if a6 != 0 {
		goto aL
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	a7 = cu
aM:
	cv = *(*int32)(unsafe.Add(a, uint32(a7+48)))
	Y = cv
	as = a6
	goto C
aL:
	a7 = d
	goto aM
D:
	cx = m.G1
	if cx == 2 {
		goto aN
	}
	Z = Y
aO:
	cE = m.G1
	cF = m.G1
	if cF == 2 {
		goto aP
	}
	a8 = 0
aQ:
	if base.B2i32(cE == 0)|base.B2i32(a8 == 0) != 0 {
		goto aR
	}
	a9 = Z
aS:
	cO = m.G1
	if cO == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cZ = m.G1
	if cZ == 1 {
		g = c
		h = Y
		i = as
		j = d
		k = u
		l = A
		n = f
		o = 2
		goto a
	}
	v = bc
	goto E
aN:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	Z = cD
	goto aO
aU:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	bb = 4
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + bb
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = Z
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + bb
	bc = 0
	goto c
aP:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	a8 = cL
	goto aQ
aR:
	m.StepsLeft = b - 1
	cM = Fn3077(m, Z, 1924)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto aU
	}
	a9 = cM
	goto aS
aT:
	ba = 1
	bc = a9<<(uint(ba)%32) | ba
	goto c
F:
	N = as
	goto G
I:
	m.StepsLeft = b - 1
	c3 = Fn4254(m, v)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		g = c
		h = v
		i = N
		j = d
		k = u
		l = A
		n = f
		o = 3
		goto a
	}
	be = c3
	goto J
K:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c6&31 != 12 {
		ai = c
		aJ = v
		aK = N
		aL = d
		aM = u
		aN = p
		aO = f
		goto az
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bg = bf & -2
	at = bg
	aa = bg
	w = bf
	goto L
M:
	ab = at
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 17889008 {
		bh = ab
		goto R
	}
	au = *(*int32)(unsafe.Add(a, uint32(ab+52)))
	if au != 0 {
		ab = au
		goto aV
	}
	av = au
	goto N
O:
	m.StepsLeft = b - 1
	Fn2371(m, aa, 17889008)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		g = c
		h = av
		i = aa
		j = d
		k = w
		l = p
		n = f
		o = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bi = w & 1
	if bi != 0 {
		goto aW
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	bj = dc
aX:
	dd = *(*int32)(unsafe.Add(a, uint32(bj+52)))
	ac = dd
	aw = bi
	goto T
aW:
	bj = d
	goto aX
U:
	df = m.G1
	if df == 2 {
		goto aY
	}
	ad = ac
aZ:
	dm = m.G1
	dn = m.G1
	if dn == 2 {
		goto a0
	}
	bk = 0
a1:
	if base.B2i32(dm == 0)|base.B2i32(bk == 0) != 0 {
		goto a2
	}
	bl = ad
a3:
	dw = m.G1
	if dw == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dH = m.G1
	if dH == 1 {
		g = c
		h = ac
		i = aw
		j = d
		k = w
		l = p
		n = f
		o = 5
		goto a
	}
	B = bo
	goto V
aY:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	ad = dl
	goto aZ
a5:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = 0
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bn = 4
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + bn
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = ad
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + bn
	bo = 0
	goto d
a0:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bk = dt
	goto a1
a2:
	m.StepsLeft = b - 1
	du = Fn3077(m, ad, 1924)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto a5
	}
	bl = du
	goto a3
a4:
	bm = 1
	bo = bl<<(uint(bm)%32) | bm
	goto d
W:
	O = aw
	goto X
Z:
	m.StepsLeft = b - 1
	dL = Fn4254(m, B)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		g = c
		h = B
		i = O
		j = d
		k = w
		l = p
		n = f
		o = 6
		goto a
	}
	bq = dL
	goto aa
ab:
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if dO&31 != 12 {
		aP = c
		bO = x
		bP = O
		bQ = d
		bR = w
		bS = p
		bT = f
		goto aD
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bs = br & -2
	ax = bs
	C = bs
	D = br
	goto ac
ad:
	ae = ax
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 17889008 {
		bt = ae
		goto ai
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ae+52)))
	if ay != 0 {
		ae = ay
		goto a6
	}
	az = ay
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2371(m, C, 17889008)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		g = az
		h = x
		i = C
		j = d
		k = D
		l = p
		n = f
		o = 7
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	if D&1 == 0 {
		goto a7
	}
	aA = d
a8:
	dV = *(*int32)(unsafe.Add(a, uint32(aA+56)))
	af = dV
	P = aA
	goto ak
a7:
	dU = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = dU
	goto a8
al:
	dX = m.G1
	if dX == 2 {
		goto a9
	}
	ag = af
ba:
	d4 = m.G1
	d5 = m.G1
	if d5 == 2 {
		goto bb
	}
	bu = 0
bc:
	if base.B2i32(d4 == 0)|base.B2i32(bu == 0) != 0 {
		goto bd
	}
	bv = ag
be:
	ee = m.G1
	if ee == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ep = m.G1
	if ep == 1 {
		g = af
		h = x
		i = C
		j = P
		k = D
		l = p
		n = f
		o = 8
		goto a
	}
	E = by
	goto am
a9:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	ag = d3
	goto ba
bg:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = 0
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	bx = 4
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + bx
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = ag
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + bx
	by = 0
	goto e
bb:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	bu = eb
	goto bc
bd:
	m.StepsLeft = b - 1
	ec = Fn3077(m, ag, 1924)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		goto bg
	}
	bv = ec
	goto be
bf:
	bw = 1
	by = bv<<(uint(bw)%32) | bw
	goto e
an:
	bz = P
	goto ao
ap:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(e == 9) != 0 {
		goto bh
	}
	bA = E
bi:
	aB = bA
	goto aq
bh:
	m.StepsLeft = b - 1
	et = Fn4254(m, E)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		g = E
		h = x
		i = C
		j = P
		k = D
		l = p
		n = f
		o = 9
		goto a
	}
	bA = et
	goto bi
ar:
	bB = f + p
	bC = int32(uint32(bB*-862048943)>>15) | bB*1520566272 ^ f
	bD = int32(uint32(bC*461845907)>>21) | bC*967612416
	bE = bD + x
	bF = int32(uint32(bE*-862048943)>>15) | bE*1520566272 ^ bD
	bG = int32(uint32(bF*461845907)>>21) | bF*967612416
	bH = bG + aB
	bI = int32(uint32(bH*-862048943)>>15) | bH*1520566272 ^ bG
	bJ = int32(uint32(bI*461845907)>>21) | bI*967612416
	bK = 16
	bL = (int32(uint32(bJ)>>(uint(bK)%32)) ^ bJ) * -2048144789
	bM = (int32(uint32(bL)>>13) ^ bL) * -1028477387
	bN = int32(uint32(bM)>>(uint(bK)%32)) ^ bM
	aC = 1
	m.StepsLeft = b
	return (int32(uint32(bN)>>(uint(aC)%32))&1073741824|bN&1073741823)<<(uint(aC)%32) | aC
as:
	m.StepsLeft = b - 1
	Fn2372(m, F, 16813977)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		g = F
		h = Q
		i = R
		j = S
		k = T
		l = U
		n = V
		o = 10
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	Fn2372(m, ah, 16813977)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		g = ah
		h = aD
		i = aE
		j = aF
		k = aG
		l = aH
		n = aI
		o = 11
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	m.StepsLeft = b - 1
	Fn2372(m, ai, 16813977)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		g = ai
		h = aJ
		i = aK
		j = aL
		k = aM
		l = aN
		n = aO
		o = 12
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	m.StepsLeft = b - 1
	Fn2372(m, aP, 16813977)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		g = aP
		h = bO
		i = bP
		j = bQ
		k = bR
		l = bS
		n = bT
		o = 13
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2364(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, cE, cF, cG, cH, cI, h, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, l, i, F, bA, bB, bC, bD, O, P, Q, R, cU, cV, cW int32
	var cX, cY, cZ, c0, j, c1, c2, bE, bF, bG, c, ad, aq, ae, c3, c4 int32
	var bH, af, c5, c6, c7, c8, c9, da, db, G, dc, dd, de, df, dg, dh int32
	var di, dj, bI, dk, dl, bJ, aW, dm, aX, bK, aY, aZ, dn, bL, do, bM int32
	var ag, dp, dq, dr, ds, dt, bN, du, dv, dw, dx, dy, a0, dz, S, dA int32
	var bO, bP, T, a1, dB, a2, a3, ar, dC, bQ, bR, bS, bT, U, bU, bV int32
	var H, V, bW, bX, dD, dE, as, a4, at, W, I, J, dF, a5, dG, dH int32
	var ah, dI, bY, au, bZ, a6, a7, a8, dJ, b0, av, b1, aw, ax, ay, az int32
	var dK, aA, ai, aj, dL, dM, dN, b2, dO, aB, dP, a9, dQ, dR, dS, dT int32
	var dU, aC, dV, dW, dX, dY, aD, ak, b3, b4, dZ, d0, d1, d2, d3, d4 int32
	var d5, aE, d6, d7, d8, d9, al, aF, ea, b5, eb, ec, X, ed, ee, b6 int32
	var b7, ef, eg, b8, eh, am, ei, b9, ej, ek, el, em, ca, ba, en, bb int32
	var bc, bd, eo, ep, eq, er, es, et, aG, eu, ev, ew, be, ex, cb, n int32
	var K, d, o, p, q, r, s, ey, ez, an, eA, bf, eB, eC, eD, eE int32
	var eF, Y, eG, eH, eI, eJ, eK, eL, L, aH, bg, aI, cc, cd, eM, eN int32
	var eO, eP, eQ, eR, eS, ce, eT, eU, cf, aJ, e, eV, cg, ch, eW, ci int32
	var bh, bi, bj, eX, cj, eY, eZ, bk, e0, e1, e2, bl, e3, e4, e5, e6 int32
	var e7, e8, e9, Z, fa, fb, fc, ck, fd, bm, fe, bn, bo, ff, aK, aL int32
	var fg, bp, fh, fi, fj, fk, fl, aa, fm, fn, fo, fp, fq, fr, N, aM int32
	var bq, aN, cl, cm, fs, ft, fu, fv, fw, fx, fy, cn, fz, fA, co, aO int32
	var f, fB, cp, cq, fC, cr, br, bs, bt, fD, cs, fE, fF, bu, fG, fH int32
	var fI, bv, fJ, fK, fL, fM, fN, fO, fP, ab, fQ, fR, fS, ct, fT, cu int32
	var bw, ac, g, fU, aP, fV, fW, aQ, fX, cv, fY, fZ, aR, f0, f1, bx int32
	var f2, f3, f4, cw, cx, f5, f6, aS, ao, f7, cy, f8, f9, by, ga, gb int32
	var aT, ap, cz, gc, cA, gd, ge, cB, cC, gf, cD, bz, gg, t, u, v int32
	var w, x, y, z, A, B, C, D, gh, gi, gj, gk, gl, gm, k, gn int32
	var gp, gq int32
	var aU, aV int64
	_ = ek
	E = 0
	cE = m.G1
	if cE == 2 {
		goto o
	}
	l = l0
	i = l1
	F = l2
	bA = E
	bB = E
	bC = E
	bD = E
	O = E
	P = E
	Q = E
	R = E
p:
	cU = m.G1
	if cU == 2 {
		goto q
	}
	j = E
r:
	c1 = m.G1
	if c1 == 0 {
		goto s
	}
	c = bA
	ad = bB
	aq = bC
	ae = bD
t:
	c3 = m.G1
	if c3|ae == 0 {
		goto u
	}
	c4 = m.G1
	bH = 0
	if base.B2i32(c4 == bH)|base.B2i32(j == bH) != 0 {
		goto v
	}
	S = ad
w:
	dA = m.G1
	if dA == 0 {
		goto x
	}
	bP = ae
y:
	T = S
	a1 = bP
z:
	dB = m.G1
	if dB == 0 {
		goto A
	}
	a3 = aq
	ar = a1
B:
	dC = m.G1
	if dC == 0 {
		goto C
	}
	bR = T
	bS = ar
	bT = O
	U = P
D:
	bU = bR
	bV = a3
	H = bS
	V = bT
	bW = Q
	bX = R
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = m.G1
	if dD == 0 {
		goto F
	}
	at = bU
	W = bV
	I = bW
	J = bX
G:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(j == 1) != 0 {
		goto H
	}
	ah = at
I:
	dI = m.G1
	if dI == 0 {
		goto J
	}
	a6 = ah
	a7 = H
	a8 = V
K:
	dJ = m.G1
	if dJ == 0 {
		goto L
	}
	b0 = a6
	av = W
	b1 = a7
	aw = a8
	ax = U
	ay = I
	az = J
M:
	dK = m.G1
	if dK == 0 {
		goto N
	}
	aA = F
	ai = b0
	aj = b1
O:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(j == 2) != 0 {
		goto P
	}
	b2 = aA
Q:
	dO = m.G1
	if dO != 0 {
		goto R
	}
	aB = c + 32
S:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(j == 3) != 0 {
		goto T
	}
	cb = av
U:
	n = aB
	K = ai
	d = cb
	o = aj
	p = aw
	q = ax
	r = ay
	s = az
b:
	ey = m.G1
	if ey|l == 0 {
		goto V
	}
	ez = m.G1
	if ez == 0 {
		goto W
	}
	an = l
X:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(j == 4) != 0 {
		goto Y
	}
	bm = K
Z:
	fe = m.G1
	if fe == 0 {
		bw = an
		ac = i
		g = bm
		goto g
	}
	bn = an
	bo = bm
aa:
	ff = m.G1
	if ff == 0 {
		goto ab
	}
	aK = bn
	aL = i
ac:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(j == 5) != 0 {
		goto ad
	}
	cu = bo
ae:
	bw = aK
	ac = aL
	g = cu
g:
	fU = m.G1
	if fU != 0 {
		goto af
	}
	aP = base.B2i32(d == 0)
ag:
	fV = m.G1
	if fV == 0 {
		goto ah
	}
	aQ = aP
ai:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(j == 6) != 0 {
		goto aj
	}
	aR = aQ
ak:
	f0 = m.G1
	if f0 == 0 {
		goto al
	}
	bx = aR
am:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(j == 7) != 0 {
		goto an
	}
	cw = bx
ao:
	cx = cw
ap:
	f5 = m.G1
	if f5 == 0 {
		goto aq
	}
	aS = cx
	ao = d
ar:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(j == 8) != 0 {
		goto as
	}
	by = aS
at:
	ga = m.G1
	if ga == 0 {
		goto au
	}
	aT = by
	ap = ao
av:
	cz = 0
	gc = m.G1
	if base.B2i32(gc == cz)|base.B2i32(j == 9) != 0 {
		goto aw
	}
	cB = aT
ax:
	if cB == g {
		goto ay
	}
	cC = cz
az:
	gf = m.G1
	if gf != 0 {
		goto aA
	}
	cD = cC
aB:
	bz = cD
h:
	gg = m.G1
	if gg == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 44
	cI = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(h)))
	cK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cP = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cR = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cS = *(*int32)(unsafe.Add(a, uint32(h)+40))
	cT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l = cJ
	i = cT
	F = cK
	bA = cL
	bB = cM
	bC = cN
	bD = cO
	O = cP
	P = cQ
	Q = cR
	R = cS
	goto p
a:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = D
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = C
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 44
	m.StepsLeft = b
	return 0
q:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	j = c0
	goto r
s:
	c2 = m.G0
	bE = c2 - 400
	m.G0 = bE
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[36]))
	c = bE
	ad = bG
	aq = bF
	ae = base.B2i32(bG == bF)
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = ad
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = aU
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = aU
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = aU
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = aU
	T = ad
	a1 = ae
	goto z
v:
	af = 0
	c5 = m.G1
	if c5 == 2 {
		goto aD
	}
	G = 16892731
aE:
	dc = m.G1
	dd = m.G1
	if dd == 2 {
		goto aF
	}
	bI = af
aG:
	if base.B2i32(dc == 0)|base.B2i32(bI == 0) != 0 {
		goto aH
	}
aI:
	dl = m.G1
	if dl == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dz = m.G1
	if dz == 1 {
		t = l
		u = i
		v = F
		w = ad
		x = aq
		y = ae
		z = O
		A = P
		B = Q
		C = R
		D = 0
		goto a
	}
	S = a0
	goto w
aD:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	G = db
	goto aE
aK:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = 0
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bN = 4
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + bN
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = G
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + bN
	a0 = 0
	goto d
aF:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	bI = dj
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn8079(m)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto aK
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	bJ = Fn8196(m, G, 61)
	a = m.M
	b = m.StepsLeft
	if G == bJ {
		goto aL
	}
	aW = bJ - G
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(aW+G))))
	if dm != 0 {
		ag = af
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, _consts[37]))
	if aX == 0 {
		ag = af
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if bK == 0 {
		ag = af
		goto c
	}
	aY = bK
	aZ = aX + 4
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dn = Fn8204(m, G, aY, aW)
	a = m.M
	b = m.StepsLeft
	if dn == 0 {
		goto aN
	}
aO:
	bM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if bM != 0 {
		aY = bM
		aZ = aZ + 4
		goto aM
	}
	ag = af
c:
	a0 = ag
	goto d
aL:
	a0 = 0
	goto d
aP:
	ag = bL + 1
	goto c
aN:
	bL = aY + aW
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if do == 61 {
		goto aP
	}
	goto aO
x:
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = S
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = aV
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = aV
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = aV
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = aV
	bO = base.B2i32(S == 0)
	if S == 0 {
		n = F
		K = S
		d = aq
		o = bO
		p = O
		q = P
		r = Q
		s = R
		goto b
	}
	bP = bO
	goto y
A:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if a2 != 0 {
		a3 = a2
		ar = base.B2i32(a2 != 124)
		goto B
	}
	n = F
	K = T
	d = 0
	o = a1
	p = O
	q = P
	r = Q
	s = R
	goto b
C:
	if ar != 0 {
		b0 = T
		av = a3
		b1 = ar
		aw = O
		ax = P
		ay = Q
		az = R
		goto M
	}
	bQ = T + 1
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = bQ
	bR = bQ
	bS = c + 32
	bT = 0
	U = c + 288
	goto D
F:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+396))
	as = dE
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if a4 == 0 {
		goto i
	}
	if a4&255 != 32 {
		goto aR
	}
aS:
	as = as + 1
	goto aQ
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = as
	at = c + 396
	W = c + 288 + V<<2
	I = c + 360
	J = U - H
	goto G
i:
	goto aT
aR:
	if uint32(base.I32_extend8_s(a4)-14) < 4294967291 {
		goto i
	}
	goto aS
H:
	a5 = 1
	m.StepsLeft = b - 1
	dG = Fn2368(m, at, I, H, J, a5)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == a5 {
		t = l
		u = i
		v = F
		w = at
		x = W
		y = H
		z = V
		A = U
		B = I
		C = J
		D = a5
		goto a
	}
	ah = dG
	goto I
J:
	if ah == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = H
	au = V + 1
	bZ = base.B2i32(au != 15)
	if au != 15 {
		bU = bZ
		bV = W
		H = ah
		V = au
		bW = I
		bX = J
		goto E
	}
	a6 = bZ
	a7 = ah
	a8 = au
	goto K
aU:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = bY
	n = F
	K = c + 288
	d = bY
	o = H
	p = V
	q = U
	r = I
	s = J
	goto b
L:
	n = F
	K = a6
	d = 0
	o = a7
	p = a8
	q = U
	r = I
	s = J
	goto b
N:
	aA = c + 396
	ai = c + 360
	aj = c + 32
	goto O
P:
	m.StepsLeft = b - 1
	dM = Fn2368(m, aA, ai, aj, 256, 0)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		t = l
		u = i
		v = aA
		w = ai
		x = av
		y = aj
		z = aw
		A = ax
		B = ay
		C = az
		D = 2
		goto a
	}
	b2 = dM
	goto Q
R:
	aB = b2
	goto S
T:
	a9 = 0
	dQ = m.G1
	if dQ == 2 {
		goto aV
	}
	aD = aB
	ak = 16783016
	b3 = a9
	b4 = a9
aW:
	dZ = m.G1
	if dZ == 2 {
		goto aX
	}
	aE = a9
aY:
	d6 = m.G1
	if d6 == 0 {
		goto aZ
	}
	al = b3
	aF = b4
a0:
	ea = m.G1
	b5 = 0
	if base.B2i32(ea == b5)|base.B2i32(aE == b5) != 0 {
		goto a1
	}
	X = aD
a2:
	ed = m.G1
	ee = m.G1
	if ee != 0 {
		goto a3
	}
	b6 = base.B2i32(X < 0)
a4:
	if b6 != 0 {
		goto a5
	}
	b7 = 1
a6:
	if b7 == 0 {
		ba = al
		goto j
	}
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(aE == 1) != 0 {
		goto a7
	}
	am = al
a8:
	ei = m.G1
	if am != 0 {
		goto a9
	}
	b9 = 1
ba:
	if b9 == 0 {
		ba = am
		goto j
	}
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(aE == 2) != 0 {
		goto bb
	}
bc:
	em = m.G1
	if em != 0 {
		goto bd
	}
	ca = 0
be:
	ba = ca
j:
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
		t = l
		u = i
		v = aB
		w = ai
		x = av
		y = aj
		z = aw
		A = ax
		B = ay
		C = az
		D = 3
		goto a
	}
	cb = be
	goto U
aV:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 16
	dU = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(aC)))
	dW = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = dV
	ak = dY
	b3 = dW
	b4 = dX
	goto aW
f:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = bd
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bb
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = aF
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 16
	be = 0
	goto e
aX:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	aE = d5
	goto aY
aZ:
	d7 = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	m.StepsLeft = b - 1
	d8 = Fn8192(m, 16887359, d7, 4)
	a = m.M
	b = m.StepsLeft
	if d8 != 0 {
		m.StepsLeft = b - 1
		d9 = Fn8167(m, ak)
		a = m.M
		b = m.StepsLeft
		al = 0
		aF = d9
		goto a0
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 28
	be = 0
	goto e
a1:
	m.StepsLeft = b - 1
	eb = Fn8084(m, aD, aF)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		bb = aD
		bc = al
		bd = 0
		goto f
	}
	X = eb
	goto a2
a3:
	b6 = aF
	goto a4
a5:
	b7 = ed
	goto a6
a7:
	m.StepsLeft = b - 1
	eg = Fn8158(m, X, ak)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	eh = m.G1
	if eh == b8 {
		bb = X
		bc = al
		bd = b8
		goto f
	}
	am = eg
	goto a8
a9:
	b9 = ei
	goto ba
bb:
	m.StepsLeft = b - 1
	ek = Fn8058(m, X)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		bb = X
		bc = am
		bd = 2
		goto f
	}
	goto bc
bd:
	ca = am
	goto be
bf:
	be = ba
	goto e
V:
	bw = l
	ac = i
	g = 0
	goto g
W:
	if i != 0 {
		bn = l
		bo = K
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	an = c + 32
	goto X
Y:
	bf = 0
	eB = m.G1
	if eB == 2 {
		goto bg
	}
	L = an
	aH = 256
	bg = 16951720
	aI = c
	cc = bf
	cd = bf
bh:
	eM = m.G1
	if eM == 2 {
		goto bi
	}
	ce = bf
bj:
	eT = m.G1
	if eT == 0 {
		goto bk
	}
	aJ = cc
	e = cd
bl:
	eV = m.G1
	if eV == 0 {
		goto bm
	}
	bi = aH
	bj = aJ
bn:
	eX = m.G1
	cj = 0
	if base.B2i32(eX == cj)|base.B2i32(ce == cj) != 0 {
		goto bo
	}
	bk = bj
bp:
	e0 = m.G1
	if e0 == 0 {
		goto bq
	}
br:
	bl = bk
k:
	e3 = m.G1
	if e3 == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fd = m.G1
	if fd == 1 {
		t = an
		u = i
		v = n
		w = K
		x = d
		y = o
		z = p
		A = q
		B = r
		C = s
		D = 4
		goto a
	}
	bm = ck
	goto Z
bg:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 24
	eF = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(Y)))
	eH = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	eL = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	L = eG
	aH = eH
	bg = eI
	aI = eJ
	cc = eL
	cd = eK
	goto bh
bt:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = 0
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = L
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = bj
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 24
	ck = 0
	goto l
bi:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	ce = eS
	goto bj
bk:
	eU = m.G0
	cf = eU - 32
	m.G0 = cf
	aJ = base.B2i32(L == 0)
	e = cf
	goto bl
bm:
	if aJ == 0 {
		goto bu
	}
	ch = aJ
bv:
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L
	eW = 520
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(eW)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 3467
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ci
	if L != 0 {
		goto bw
	}
	bh = ci
bx:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bh
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bh
	bi = e + 4
	bj = ch
	goto bn
bu:
	cg = -1
	if aH <= 0 {
		bl = cg
		goto k
	}
	ch = cg
	goto bv
bw:
	bh = aH - 1
	goto bx
bo:
	m.StepsLeft = b - 1
	eY = Fn5797(m, bi, bg, aI)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		goto bt
	}
	bk = eY
	goto bp
bq:
	if L == 0 {
		bl = bk
		goto k
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e2 = 0
	*(*uint8)(unsafe.Add(a, uint32(e1))) = uint8(e2)
	goto br
bs:
	m.G0 = e + 32
	ck = bl
	goto l
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bn
	aK = c + 32
	aL = c + 16
	goto ac
ad:
	bp = 0
	fh = m.G1
	if fh == 2 {
		goto by
	}
	N = aK
	aM = 256
	bq = 16956719
	aN = aL
	cl = bp
	cm = bp
bz:
	fs = m.G1
	if fs == 2 {
		goto bA
	}
	cn = bp
bB:
	fz = m.G1
	if fz == 0 {
		goto bC
	}
	aO = cl
	f = cm
bD:
	fB = m.G1
	if fB == 0 {
		goto bE
	}
	bs = aM
	bt = aO
bF:
	fD = m.G1
	cs = 0
	if base.B2i32(fD == cs)|base.B2i32(cn == cs) != 0 {
		goto bG
	}
	bu = bt
bH:
	fG = m.G1
	if fG == 0 {
		goto bI
	}
bJ:
	bv = bu
m:
	fJ = m.G1
	if fJ == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fT = m.G1
	if fT == 1 {
		t = aK
		u = aL
		v = n
		w = bo
		x = d
		y = o
		z = p
		A = q
		B = r
		C = s
		D = 5
		goto a
	}
	cu = ct
	goto ae
by:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 24
	fl = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(aa)))
	fn = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	N = fm
	aM = fn
	bq = fo
	aN = fp
	cl = fr
	cm = fq
	goto bz
bL:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = 0
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = N
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = bt
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 24
	ct = 0
	goto n
bA:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	cn = fy
	goto bB
bC:
	fA = m.G0
	co = fA - 32
	m.G0 = co
	aO = base.B2i32(N == 0)
	f = co
	goto bD
bE:
	if aO == 0 {
		goto bM
	}
	cq = aO
bN:
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = N
	fC = 520
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(fC)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 3467
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = cr
	if N != 0 {
		goto bO
	}
	br = cr
bP:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = br
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = br
	bs = f + 4
	bt = cq
	goto bF
bM:
	cp = -1
	if aM <= 0 {
		bv = cp
		goto m
	}
	cq = cp
	goto bN
bO:
	br = aM - 1
	goto bP
bG:
	m.StepsLeft = b - 1
	fE = Fn5797(m, bs, bq, aN)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		goto bL
	}
	bu = fE
	goto bH
bI:
	if N == 0 {
		bv = bu
		goto m
	}
	fH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fI = 0
	*(*uint8)(unsafe.Add(a, uint32(fH))) = uint8(fI)
	goto bJ
bK:
	m.G0 = f + 32
	ct = bv
	goto n
af:
	aP = bw
	goto ag
ah:
	if aP != 0 {
		cx = aP
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	fW = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = fW | 64
	aQ = c + 32
	goto ai
aj:
	cv = 1
	m.StepsLeft = b - 1
	fY = Fn8174(m, aQ, cv, g, d)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == cv {
		t = aQ
		u = ac
		v = n
		w = g
		x = d
		y = o
		z = p
		A = q
		B = r
		C = s
		D = 6
		goto a
	}
	aR = fY
	goto ak
al:
	f1 = base.B2i32(aR == g)
	if aR == g {
		bz = d
		goto h
	}
	bx = f1
	goto am
an:
	m.StepsLeft = b - 1
	f3 = Fn8164(m, d)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		t = bx
		u = ac
		v = n
		w = g
		x = d
		y = o
		z = p
		A = q
		B = r
		C = s
		D = 7
		goto a
	}
	cw = f3
	goto ao
aq:
	f6 = *(*int32)(unsafe.Add(a, _consts[39]))
	aS = c + 32
	ao = f6
	goto ar
as:
	cy = 1
	m.StepsLeft = b - 1
	f8 = Fn8174(m, aS, cy, g, ao)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == cy {
		t = aS
		u = ac
		v = n
		w = g
		x = ao
		y = o
		z = p
		A = q
		B = r
		C = s
		D = 8
		goto a
	}
	by = f8
	goto at
au:
	if by == g {
		bz = ao
		goto h
	}
	gb = *(*int32)(unsafe.Add(a, _consts[40]))
	aT = c + 32
	ap = gb
	goto av
aw:
	cA = 1
	m.StepsLeft = b - 1
	gd = Fn8174(m, aT, cA, g, ap)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == cA {
		t = aT
		u = ac
		v = n
		w = g
		x = ap
		y = o
		z = p
		A = q
		B = r
		C = s
		D = 9
		goto a
	}
	cB = gd
	goto ax
ay:
	cC = ap
	goto az
aA:
	cD = ap
	goto aB
aC:
	m.G0 = c + 400
	m.StepsLeft = b
	return bz
}
func Fn2365(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cN, cO, cP, cQ, cR, bg, cS, cT, az, U, cU, cV, cW, cX, cY int32
	var cZ, c0, bh, c1, c2, bi, c3, bj, c4, c5, c6, c7, c8, v, c9, da int32
	var db, dc, dd, de, J, bk, bl, aA, bm, e, df, dg, dh, di, dj, dk int32
	var dl, g, dm, dn, V, aB, bn, W, d, X, do, Y, dp, bo, C, dq int32
	var dr, ds, dt, du, K, dv, dw, dx, dy, dz, D, bp, bq, br, bs, dA int32
	var dB, dC, dD, dE, dF, dG, bt, dH, dI, aC, Z, dJ, dK, bu, bv, aD int32
	var aE, L, aF, bw, dL, aa, dM, dN, bx, by, ab, ac, dO, bz, dP, bA int32
	var dQ, dR, bB, dS, dT, dU, aG, bC, dV, dW, bD, N, dX, dY, dZ, d0 int32
	var d1, d2, d3, O, d4, d5, d6, bE, d7, bF, bG, h, d8, bH, d9, aH int32
	var bI, w, ad, ea, aI, bJ, bK, aJ, bL, bM, ae, eb, af, ec, ed, ee int32
	var ef, eg, eh, aK, ei, ej, ek, aL, ag, bN, el, aM, em, en, eo, ep int32
	var eq, er, es, et, bO, eu, ev, aN, ew, bP, ex, ey, ez, eA, eB, eC int32
	var aO, eD, eE, eF, bQ, bR, eG, aP, eH, aQ, bS, eI, y, aR, aS, eJ int32
	var eK, ah, ai, eL, eM, eN, c, eO, eP, aT, eQ, bT, eR, eS, bU, eT int32
	var u, eU, aU, eV, eW, eX, eY, eZ, E, e0, e1, e2, e3, e4, e5, z int32
	var aj, aV, aW, bV, bW, e6, e7, e8, e9, fa, fb, fc, bX, fd, fe, bY int32
	var ak, i, ff, bZ, b0, fg, b1, aX, aY, aZ, fh, b2, fi, fj, a0, fk int32
	var fl, fm, a1, fn, fo, fp, fq, fr, fs, ft, F, fu, fv, fw, b3, fx int32
	var b4, fy, al, fz, b5, fA, fB, fC, fD, fE, a2, fF, fG, fH, P, a3 int32
	var b6, fI, fJ, fK, fL, fM, fN, fO, b7, fP, fQ, am, fR, b8, b9, fS int32
	var fT, ca, fU, cb, fV, fW, fX, fY, fZ, f0, a4, f1, f2, f3, cc, f4 int32
	var cd, f5, f6, an, f7, a5, f8, f9, ga, gb, gc, G, gd, ge, gf, gg int32
	var gh, gi, A, ao, a6, ap, ce, cf, gj, gk, gl, gm, gn, gp, gq, cg int32
	var gr, gs, ch, aq, f, gt, ci, cj, gu, ck, a7, a8, a9, gv, cl, gw int32
	var gx, ba, gy, gz, gA, bb, gB, gC, gD, gE, gF, gG, gH, H, gI, gJ int32
	var gK, cm, gL, cn, gM, ar, gN, co, gO, gP, gQ, gR, gS, bc, gT, gU int32
	var gV, Q, bd, cp, gW, gX, gY, gZ, g0, g1, g2, cq, g3, g4, as, g5 int32
	var cr, cs, g6, g7, ct, g8, cu, g9, ha, hb, hc, hd, he, be, hf, hg int32
	var hh, cv, hi, bf, hj, hk, hl, cw, hm, hn, at, ho, cx, cy, cz, I int32
	var au, cA, hp, hq, hr, av, R, hs, ht, hu, cB, aw, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, hv, hw, hx, hy, hz, hA, hB, j, k, l, n int32
	var o, p, hC, hD, hE, hF, hG, hH, x, hI, hJ, hK, hL, hM, hN, hO int32
	var hP, hQ, hR, hS, hT, cL, hU, hV, hW int32
	var cM, hX, hY, S, T, hZ, h0, ax, ay, q, r, s, t int64
	_, _, _ = d9, hz, hN
	B = 0
	cM = 0
	cN = m.G1
	if cN == 2 {
		goto n
	}
	az = l0
	U = l1
o:
	cU = m.G1
	if cU == 2 {
		goto p
	}
	bh = B
q:
	c1 = m.G1
	if c1 == 0 {
		goto r
	}
s:
	c3 = m.G1
	bj = 0
	if base.B2i32(c3 == bj)|base.B2i32(bh == bj) != 0 {
		goto t
	}
u:
	hM = m.G1
	if hM == 0 {
		goto v
	}
	m.StepsLeft = b
	return
n:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 8
	cR = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(bg)))
	cT = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	az = cS
	U = cT
	goto o
w:
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = 0
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 4
	hT = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = az
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = U
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 8
	m.StepsLeft = b
	return
p:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	bh = c0
	goto q
r:
	c2 = m.G0
	bi = c2 - 16
	m.G0 = bi
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = U
	goto s
t:
	c4 = m.G1
	if c4 == 2 {
		goto x
	}
	J = az
	bk = B
	bl = B
	aA = B
	bm = B
	e = U
	S = cM
	T = cM
y:
	df = m.G1
	if df == 2 {
		goto z
	}
	g = B
A:
	dm = m.G1
	if dm == 0 {
		goto B
	}
	W = bk
	d = bl
	X = bm
C:
	do = m.G1
	if do == 0 {
		goto D
	}
	Y = W
E:
	dp = m.G1
	bo = 0
	if base.B2i32(dp == bo)|base.B2i32(g == bo) != 0 {
		goto F
	}
	bF = X
G:
	bG = Y
	h = bF
H:
	d8 = m.G1
	if d8 == 0 {
		goto I
	}
	w = bG
	ad = aA
J:
	ea = m.G1
	if ea == 0 {
		goto K
	}
	aJ = w
	bL = ad
	ax = S
	ay = T
L:
	bM = J
	ae = bL
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = m.G1
	if eb == 0 {
		goto N
	}
	af = bM
O:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(g == 1) != 0 {
		goto P
	}
	aP = af
Q:
	eH = m.G1
	if eH == 0 {
		goto R
	}
	bS = ae
S:
	eI = m.G1
	if eI == 0 {
		goto b
	}
	y = aP
	aR = aJ
	aS = bS
	q = ax
	r = ay
d:
	eJ = m.G1
	if eJ == 0 {
		goto T
	}
	ah = aR
	ai = aS
U:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(g == 2) != 0 {
		goto V
	}
	c = ah
W:
	eO = m.G1
	if eO == 0 {
		goto X
	}
	aT = ai
Y:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(g == 3) != 0 {
		goto Z
	}
	bU = aT
aa:
	eT = m.G1
	if eT != 0 {
		goto ab
	}
	u = d + 16
ac:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(g == 4) != 0 {
		goto ad
	}
	b4 = y
ae:
	fy = m.G1
	if fy != 0 {
		goto af
	}
	al = d + 16
ag:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(g == 5) != 0 {
		goto ah
	}
	cd = al
ai:
	f5 = m.G1
	if f5 == 0 {
		goto aj
	}
	an = cd
ak:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(g == 6) != 0 {
		goto al
	}
	cn = an
am:
	gM = m.G1
	if gM != 0 {
		goto an
	}
	ar = d + 16
ao:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(g == 7) != 0 {
		goto ap
	}
	bf = ar
aq:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(g == 8) != 0 {
		goto ar
	}
	cw = bf
as:
	hm = m.G1
	if hm == 0 {
		goto at
	}
	at = cw
au:
	ho = m.G1
	if ho == 0 {
		goto av
	}
	cx = u
	cy = h
aw:
	cz = at
	I = cx
	au = cy
	cA = e
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hp = m.G1
	if hp == 0 {
		goto ay
	}
	av = cz
	R = cA
az:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(g == 9) != 0 {
		goto aA
	}
aB:
	hu = m.G1
	if hu == 0 {
		goto aC
	}
	cE = av
	cF = I
	cG = au
aD:
	cH = cE
	cI = cF
	cJ = cG
	cK = R
aE:
	hv = m.G1
	if hv == 0 {
		goto aF
	}
aG:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(g == 10) != 0 {
		goto aH
	}
b:
	hB = m.G1
	if hB == 0 {
		goto aI
	}
e:
	hL = m.G1
	if hL == 1 {
		goto w
	}
	goto u
x:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 40
	c8 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(v)))
	da = *(*int32)(unsafe.Add(a, uint32(v)+12))
	db = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(v)+20))
	hX = *(*int64)(unsafe.Add(a, uint32(v)+24))
	hY = *(*int64)(unsafe.Add(a, uint32(v)+32))
	dd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	de = *(*int32)(unsafe.Add(a, uint32(v)+8))
	J = c9
	bk = de
	bl = db
	aA = da
	bm = dc
	e = dd
	S = hX
	T = hY
	goto y
a:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = p
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 4
	hH = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = n
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = t
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 40
	goto e
z:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	g = dl
	goto A
B:
	dn = m.G0
	V = dn - 272
	m.G0 = V
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aB
	bn = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bn
	W = base.B2i32(bn == aB)
	d = V
	X = aB
	goto C
D:
	if W != 0 {
		bG = W
		h = X
		goto H
	}
	Y = d + 12
	goto E
F:
	C = 0
	dq = m.G1
	if dq == 2 {
		goto aJ
	}
	D = Y
	bp = C
	bq = C
	br = C
	bs = C
aK:
	dA = m.G1
	if dA == 2 {
		goto aL
	}
	bt = C
aM:
	dH = m.G1
	if dH == 0 {
		goto aN
	}
	aD = bp
	aE = bq
	L = br
	aF = bs
	bw = C
aO:
	dL = m.G1
	if dL == 0 {
		goto aP
	}
	ab = aD
	ac = aE
aQ:
	dO = m.G1
	if ac != 0 {
		goto aR
	}
	bz = 1
aS:
	if bz != 0 {
		goto aT
	}
aU:
	dT = m.G1
	if dT == 0 {
		goto aV
	}
	bD = L
aW:
	N = bD
c:
	dX = m.G1
	if dX == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d7 = m.G1
	if d7 == 1 {
		j = J
		k = Y
		l = aA
		n = X
		o = e
		s = S
		t = T
		p = 0
		goto a
	}
	bF = bE
	goto G
aJ:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 20
	du = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(K)))
	dw = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(K)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(K)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(K)+8))
	D = dv
	bp = dw
	bq = dz
	br = dx
	bs = dy
	goto aK
aY:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 0
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(O))) = D
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aF
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 20
	bE = 0
	goto f
aL:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	bt = dG
	goto aM
aN:
	dI = m.G0
	aC = dI - 16
	m.G0 = aC
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = Z
	dJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	dK = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	bu = dJ + dK<<2
	bv = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	aD = bv
	aE = bu
	L = 0
	aF = aC
	bw = base.B2i32(uint32(bu) <= uint32(bv))
	goto aO
aP:
	if bw == 0 {
		goto aZ
	}
a0:
	if D == 0 {
		N = L
		goto c
	}
	by = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = by
	N = by
	goto c
a1:
	ab = aa
	ac = base.B2i32(D == 0)
	goto aQ
aZ:
	aa = aD
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	if dN&128 == 0 {
		goto a1
	}
	bx = aa + 28
	if uint32(bx) < uint32(aE) {
		aa = bx
		goto a2
	}
	goto a0
aR:
	bz = dO
	goto aS
aT:
	dP = m.G1
	bA = 0
	if base.B2i32(dP == bA)|base.B2i32(bt == bA) != 0 {
		goto a3
	}
	bB = ac
a4:
	dS = m.G1
	if dS == 0 {
		goto a5
	}
a6:
	goto aU
a3:
	m.StepsLeft = b - 1
	dQ = Fn7396(m, ab)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		goto aY
	}
	bB = dQ
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(D))) = bB
	goto a6
aV:
	dU = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	m.StepsLeft = b - 1
	aG = Fn4020(m, dU)
	a = m.M
	b = m.StepsLeft
	if aG == 2 {
		N = L
		goto c
	}
	bC = aG + 16
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+1)))
	if dV&32 == 0 {
		N = bC
		goto c
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = dW
	goto aW
aX:
	m.G0 = aF + 16
	bE = N
	goto f
I:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	bH = *(*int32)(unsafe.Add(a, _consts[2]))
	d9 = 18648076
	aH = *(*int32)(unsafe.Add(a, _consts[41]))
	if aH != 0 {
		goto a7
	}
	bI = 1
a8:
	*(*int32)(unsafe.Add(a, _consts[41])) = bI
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bH
	w = bH
	ad = aH
	goto J
a7:
	bI = aH
	goto a8
K:
	if ad == 0 {
		goto a9
	}
	if w != 0 {
		goto ba
	}
	bK = w
bb:
	hZ = *(*int64)(unsafe.Add(a, _consts[42]))
	h0 = *(*int64)(unsafe.Add(a, _consts[43]))
	aJ = bK
	bL = 100
	ax = hZ
	ay = h0
	goto L
a9:
	*(*int32)(unsafe.Add(a, _consts[44])) = w
	y = J
	aR = w
	aS = ad
	q = S
	r = T
	goto d
ba:
	aI = *(*int32)(unsafe.Add(a, _consts[44]))
	bJ = base.B2i32(aI == w)
	if aI == w {
		y = J
		aR = bJ
		aS = aI
		q = S
		r = T
		goto d
	}
	bK = bJ
	goto bb
N:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ax
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ay
	af = d + 16
	goto O
P:
	ed = m.G1
	if ed == 2 {
		goto bc
	}
	aL = af
	ag = 0
	bN = 0
bd:
	el = m.G1
	if el != 0 {
		goto be
	}
	aM = 0
bf:
	em = m.G1
	en = m.G1
	if en == 2 {
		goto bg
	}
	bO = 0
bh:
	if base.B2i32(em == 0)|base.B2i32(bO == 0) != 0 {
		goto bi
	}
	aN = ag
bj:
	ew = m.G1
	if ew == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bR = 1
	eG = m.G1
	if eG == bR {
		j = af
		k = aJ
		l = ae
		n = h
		o = e
		s = ax
		t = ay
		p = bR
		goto a
	}
	aP = bQ
	goto Q
bl:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = 0
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aL
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aM
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 12
	bQ = 0
	goto g
bc:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 12
	eh = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(aK)))
	ej = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	aL = ei
	ag = ej
	bN = ek
	goto bd
be:
	aM = bN
	goto bf
bg:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bO = et
	goto bh
bi:
	m.StepsLeft = b - 1
	eu = Fn8046(m, aL, ag)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		goto bl
	}
	aN = eu
	goto bj
bk:
	if aN != 0 {
		goto bm
	}
	bP = aM
bn:
	bQ = bP
	goto g
bm:
	*(*int32)(unsafe.Add(a, _consts[38])) = aN
	bP = -1
	goto bn
R:
	aQ = ae - 1
	if aQ != 0 {
		bM = aP
		ae = aQ
		goto M
	}
	bS = aQ
	goto S
T:
	eK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = eK
	ai = d + 8
	goto U
V:
	m.StepsLeft = b - 1
	eM = Fn2364(m, h, ah, ai)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		j = y
		k = ah
		l = ai
		n = h
		o = e
		s = q
		t = r
		p = 2
		goto a
	}
	c = eM
	goto W
X:
	eP = base.B2i32(c == 0)
	if c == 0 {
		goto b
	}
	aT = eP
	goto Y
Z:
	bT = 1
	m.StepsLeft = b - 1
	eR = Fn8174(m, 16951616, 6, bT, c)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == bT {
		j = y
		k = c
		l = aT
		n = h
		o = e
		s = q
		t = r
		p = 3
		goto a
	}
	bU = eR
	goto aa
ab:
	u = bU
	goto ac
ad:
	aU = 0
	eV = m.G1
	if eV == 2 {
		goto bo
	}
	z = u
	aj = 256
	aV = y
	aW = e
	bV = aU
	bW = aU
bp:
	e6 = m.G1
	if e6 == 2 {
		goto bq
	}
	bX = aU
br:
	fd = m.G1
	if fd == 0 {
		goto bs
	}
	ak = bV
	i = bW
bt:
	ff = m.G1
	if ff == 0 {
		goto bu
	}
	aY = aj
	aZ = ak
bv:
	fh = m.G1
	b2 = 0
	if base.B2i32(fh == b2)|base.B2i32(bX == b2) != 0 {
		goto bw
	}
	a0 = aZ
bx:
	fk = m.G1
	if fk == 0 {
		goto by
	}
bz:
	a1 = a0
h:
	fn = m.G1
	if fn == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fx = m.G1
	if fx == 1 {
		j = y
		k = c
		l = u
		n = h
		o = e
		s = q
		t = r
		p = 4
		goto a
	}
	b4 = b3
	goto ae
bo:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 24
	eZ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(E)))
	e1 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	e5 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	z = e0
	aj = e1
	aV = e2
	aW = e3
	bV = e5
	bW = e4
	goto bp
bB:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = 0
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(F))) = z
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = aZ
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 24
	b3 = 0
	goto i
bq:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	bX = fc
	goto br
bs:
	fe = m.G0
	bY = fe - 32
	m.G0 = bY
	ak = base.B2i32(z == 0)
	i = bY
	goto bt
bu:
	if ak == 0 {
		goto bC
	}
	b0 = ak
bD:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = z
	fg = 520
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(fg)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 3467
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = b1
	if z != 0 {
		goto bE
	}
	aX = b1
bF:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aX
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aX
	aY = i + 4
	aZ = b0
	goto bv
bC:
	bZ = -1
	if aj <= 0 {
		a1 = bZ
		goto h
	}
	b0 = bZ
	goto bD
bE:
	aX = aj - 1
	goto bF
bw:
	m.StepsLeft = b - 1
	fi = Fn5797(m, aY, aV, aW)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		goto bB
	}
	a0 = fi
	goto bx
by:
	if z == 0 {
		a1 = a0
		goto h
	}
	fl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fm = 0
	*(*uint8)(unsafe.Add(a, uint32(fl))) = uint8(fm)
	goto bz
bA:
	m.G0 = i + 32
	b3 = a1
	goto i
af:
	al = b4
	goto ag
ah:
	b5 = 0
	fA = m.G1
	if fA == 2 {
		goto bG
	}
	P = al
	a3 = c
	b6 = b5
bH:
	fI = m.G1
	if fI == 2 {
		goto bI
	}
	b7 = b5
bJ:
	fP = m.G1
	if fP == 0 {
		goto bK
	}
	am = b6
bL:
	fR = m.G1
	b8 = 0
	if base.B2i32(fR == b8)|base.B2i32(b7 == b8) != 0 {
		goto bM
	}
	ca = P
bN:
	fU = m.G1
	if fU == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f4 = m.G1
	if f4 == 1 {
		j = al
		k = c
		l = u
		n = h
		o = e
		s = q
		t = r
		p = 5
		goto a
	}
	cd = cc
	goto ai
bG:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 12
	fE = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(a2)))
	fG = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	P = fF
	a3 = fG
	b6 = fH
	goto bH
bP:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = 0
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = P
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = am
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 12
	cc = 0
	goto j
bI:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	b7 = fO
	goto bJ
bK:
	m.StepsLeft = b - 1
	fQ = Fn8202(m, P)
	a = m.M
	b = m.StepsLeft
	am = fQ
	goto bL
bM:
	b9 = 1
	m.StepsLeft = b - 1
	fS = Fn8174(m, P, b9, am, a3)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == b9 {
		goto bP
	}
	ca = fS
	goto bN
bO:
	if ca != am {
		goto bQ
	}
	cb = 0
bR:
	cc = cb
	goto j
bQ:
	cb = -1
	goto bR
aj:
	f6 = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(d))) = f6
	an = d + 16
	goto ak
al:
	a5 = 0
	f8 = m.G1
	if f8 == 2 {
		goto bS
	}
	A = an
	ao = 256
	a6 = 16976307
	ap = d
	ce = a5
	cf = a5
bT:
	gj = m.G1
	if gj == 2 {
		goto bU
	}
	cg = a5
bV:
	gr = m.G1
	if gr == 0 {
		goto bW
	}
	aq = ce
	f = cf
bX:
	gt = m.G1
	if gt == 0 {
		goto bY
	}
	a8 = ao
	a9 = aq
bZ:
	gv = m.G1
	cl = 0
	if base.B2i32(gv == cl)|base.B2i32(cg == cl) != 0 {
		goto b0
	}
	ba = a9
b1:
	gy = m.G1
	if gy == 0 {
		goto b2
	}
b3:
	bb = ba
k:
	gB = m.G1
	if gB == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gL = m.G1
	if gL == 1 {
		j = an
		k = c
		l = u
		n = h
		o = e
		s = q
		t = r
		p = 6
		goto a
	}
	cn = cm
	goto am
bS:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 24
	gc = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(G)))
	ge = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(G)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gh = *(*int32)(unsafe.Add(a, uint32(G)+16))
	gi = *(*int32)(unsafe.Add(a, uint32(G)+20))
	A = gd
	ao = ge
	a6 = gf
	ap = gg
	ce = gi
	cf = gh
	goto bT
b5:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = 0
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(H))) = A
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = a9
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 24
	cm = 0
	goto l
bU:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	cg = gq
	goto bV
bW:
	gs = m.G0
	ch = gs - 32
	m.G0 = ch
	aq = base.B2i32(A == 0)
	f = ch
	goto bX
bY:
	if aq == 0 {
		goto b6
	}
	cj = aq
b7:
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	gu = 520
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(gu)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 3467
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ck
	if A != 0 {
		goto b8
	}
	a7 = ck
b9:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a7
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a7
	a8 = f + 4
	a9 = cj
	goto bZ
b6:
	ci = -1
	if ao <= 0 {
		bb = ci
		goto k
	}
	cj = ci
	goto b7
b8:
	a7 = ao - 1
	goto b9
b0:
	m.StepsLeft = b - 1
	gw = Fn5797(m, a8, a6, ap)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		goto b5
	}
	ba = gw
	goto b1
b2:
	if A == 0 {
		bb = ba
		goto k
	}
	gz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gA = 0
	*(*uint8)(unsafe.Add(a, uint32(gz))) = uint8(gA)
	goto b3
b4:
	m.G0 = f + 32
	cm = bb
	goto l
an:
	ar = cn
	goto ao
ap:
	co = 0
	gO = m.G1
	if gO == 2 {
		goto ca
	}
	Q = ar
	bd = c
	cp = co
cb:
	gW = m.G1
	if gW == 2 {
		goto cc
	}
	cq = co
cd:
	g3 = m.G1
	if g3 == 0 {
		goto ce
	}
	as = cp
cf:
	g5 = m.G1
	cr = 0
	if base.B2i32(g5 == cr)|base.B2i32(cq == cr) != 0 {
		goto cg
	}
	ct = Q
ch:
	g8 = m.G1
	if g8 == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hi = m.G1
	if hi == 1 {
		j = ar
		k = c
		l = u
		n = h
		o = e
		s = q
		t = r
		p = 7
		goto a
	}
	bf = cv
	goto aq
ca:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 12
	gS = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = *(*int32)(unsafe.Add(a, uint32(bc)))
	gU = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	Q = gT
	bd = gU
	cp = gV
	goto cb
cj:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = 0
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(be))) = Q
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = as
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 12
	cv = 0
	goto m
cc:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	cq = g2
	goto cd
ce:
	m.StepsLeft = b - 1
	g4 = Fn8202(m, Q)
	a = m.M
	b = m.StepsLeft
	as = g4
	goto cf
cg:
	cs = 1
	m.StepsLeft = b - 1
	g6 = Fn8174(m, Q, cs, as, bd)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == cs {
		goto cj
	}
	ct = g6
	goto ch
ci:
	if ct != as {
		goto ck
	}
	cu = 0
cl:
	cv = cu
	goto m
ck:
	cu = -1
	goto cl
ar:
	m.StepsLeft = b - 1
	hk = Fn7434(m, 0, c)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		j = bf
		k = c
		l = u
		n = h
		o = e
		s = q
		t = r
		p = 8
		goto a
	}
	cw = hk
	goto as
at:
	hn = *(*int32)(unsafe.Add(a, _consts[46]))
	at = base.B2i32(hn <= 0)
	goto au
av:
	if at != 0 {
		cH = at
		cI = u
		cJ = h
		cK = e
		goto aE
	}
	cx = 18645792
	cy = 0
	goto aw
ay:
	hq = *(*int32)(unsafe.Add(a, uint32(I)))
	hr = *(*int32)(unsafe.Add(a, uint32(I+4)))
	av = hr
	R = hq
	goto az
aA:
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32, int32))(m, c, av)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		j = av
		k = c
		l = I
		n = au
		o = R
		s = q
		t = r
		p = 9
		goto a
	}
	goto aB
aC:
	cB = I + 8
	aw = au + 1
	cC = *(*int32)(unsafe.Add(a, _consts[46]))
	cD = base.B2i32(aw < cC)
	if aw < cC {
		cz = cD
		I = cB
		au = aw
		cA = R
		goto ax
	}
	cE = cD
	cF = cB
	cG = aw
	goto aD
aF:
	hw = *(*int32)(unsafe.Add(a, _consts[40]))
	if c == hw {
		goto b
	}
	hx = *(*int32)(unsafe.Add(a, _consts[39]))
	if c == hx {
		goto b
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	hz = Fn8164(m, c)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		j = cH
		k = c
		l = cI
		n = cJ
		o = cK
		s = q
		t = r
		p = 10
		goto a
	}
	goto b
aI:
	m.G0 = d + 272
	goto e
v:
	m.StepsLeft = b - 1
	hN = Fn8020(m, 6, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ec, ed, ee, ef, eg, d, eh, ei, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, ai, aj, U, b1, aX, aY, b2, aZ, a0, a1 int32
	var a2, b3, a3, a4, a5, ew, ex, ey, ez, eA, eB, eC, p, eD, eE, b4 int32
	var a6, q, eF, b5, V, b6, b7, b8, b9, ca, eG, ak, al, eH, am, eI int32
	var cb, W, eJ, eK, eL, eM, eN, an, eO, eP, eQ, eR, ao, cc, cd, ce int32
	var eS, eT, eU, eV, eW, eX, eY, cf, eZ, e0, a7, cg, ch, ci, cj, ck int32
	var e1, ap, e2, cl, aq, cm, ar, e3, cn, e4, co, cp, cq, cr, cs, e5 int32
	var a8, a9, e6, ct, e7, e8, e9, fa, fb, fc, fd, fe, as, ff, fg, fh int32
	var fi, cu, fj, ba, fk, cv, n, r, cw, cx, at, cy, cz, cA, bb, y int32
	var cB, X, cC, fl, z, cD, cE, cF, cG, cH, cI, cJ, k, au, bc, g int32
	var h, c, i, l, fm, cK, cL, cM, fn, bd, be, av, cN, cO, cP, cQ int32
	var cR, bf, cS, cT, bg, cU, cV, bh, cW, cX, fo, bi, fp, cY, cZ, aw int32
	var bj, Y, fq, c0, c1, bk, A, fr, ax, fs, ft, fu, fv, fw, ay, fx int32
	var fy, fz, fA, az, c2, bl, bm, fB, fC, fD, fE, fF, fG, fH, Z, fI int32
	var fJ, aa, fK, c3, fL, fM, ab, fN, fO, c4, fP, s, fQ, fR, c5, fS int32
	var fT, fU, fV, fW, fX, fY, ac, fZ, f0, aA, aB, aC, f1, f2, f3, f4 int32
	var f5, f6, aD, f7, f8, f9, c6, c7, ga, B, gb, c8, gc, gd, ge, gf int32
	var c9, t, aE, ad, gg, da, db, aF, gh, gi, gj, gk, gl, bn, gm, gn int32
	var gp, bo, dc, bp, gq, gr, gs, gt, gu, gv, gw, bq, gx, gy, dd, o int32
	var de, gz, df, br, bs, gA, bt, gB, dg, gC, gD, bu, gE, dh, gF, di int32
	var gG, gH, dj, dk, gI, gJ, gK, gL, gM, gN, bv, gO, gP, gQ, dl, gR int32
	var u, gS, gT, dm, bw, dn, gU, do, dp, dq, aG, j, dr, ds, C, D int32
	var gV, dt, bx, by, bz, du, dv, dw, dx, dy, aH, v, aI, gW, dz, aJ int32
	var E, gX, bA, gY, gZ, g0, g1, g2, bB, g3, g4, g5, w, bC, bD, g6 int32
	var g7, g8, g9, ha, hb, hc, bE, hd, dA, he, hf, x, hg, bF, hh, bG int32
	var dB, dC, dD, dE, dF, dG, dH, dI, aK, dJ, hi, bH, hj, hk, dK, hl int32
	var hm, dL, dM, dN, dO, hn, ho, hp, hq, hr, hs, bI, ht, hu, hv, dP int32
	var hw, ae, hx, bJ, dQ, aL, bK, bL, hy, hz, hA, hB, hC, hD, bM, hE int32
	var hF, hG, bN, af, bO, hH, hI, hJ, hK, hL, hM, hN, dR, hO, dS, bP int32
	var hP, dT, hQ, hR, hS, hT, hU, hV, hW, hX, bQ, hY, hZ, h0, dU, h1 int32
	var dV, h2, dW, dX, bR, bS, aM, bT, bU, h3, h4, h5, h6, h7, h8, bV int32
	var h9, ia, ib, bW, ag, bX, ic, id, ie, ig, ih, ii, ij, dY, ik, dZ int32
	var bY, il, d0, im, in, io, ip, iq, ir, is, it, bZ, iu, iv, iw, d1 int32
	var ix, d2, aN, aO, ah, aP, aQ, aR, aS, aT, aU, iy, d3, iz, d4, aV int32
	var iA, iB, aW, iC, iD, b0, iE, d5, iF, d6, d7, d8, iG, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, iH, iI, iJ, iK, iL int32
	var iM, e, iN, iO, iP int32
	var d9, ea, eb int64
	f = 0
	ec = m.G1
	if ec == 2 {
		goto s
	}
	ai = l0
	aj = l1
	U = l2
	b1 = f
	aX = f
	aY = f
	b2 = f
	aZ = f
	a0 = f
	a1 = f
	a2 = f
	b3 = f
	a3 = f
	a4 = f
	a5 = f
t:
	ew = m.G1
	if ew == 2 {
		goto u
	}
	p = f
v:
	eD = m.G1
	if eD == 0 {
		goto w
	}
	a6 = b1
	q = b3
x:
	eF = m.G1
	if eF == 0 {
		goto y
	}
	ak = a6
	al = b2
z:
	eH = m.G1
	if eH == 0 {
		goto A
	}
	am = ak
B:
	eI = m.G1
	cb = 0
	if base.B2i32(eI == cb)|base.B2i32(p == cb) != 0 {
		goto C
	}
D:
	cu = am
E:
	fj = m.G1
	if fj != 0 {
		goto F
	}
	ba = base.B2i32(U == 0)
G:
	fk = m.G1
	if fk == 0 {
		goto H
	}
	cv = aY
I:
	n = aj
	r = U
	cw = ba
	cx = aX
	at = cv
	cy = al
	cz = aZ
	cA = a0
	bb = a1
	y = a2
	cB = a3
	X = a4
	cC = a5
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = m.G1
	if fl == 0 {
		goto K
	}
	k = cw
	au = cx
	bc = at
	g = cy
	h = cz
	c = cA
	i = cB
	l = cC
L:
	fm = m.G1
	if fm == 0 {
		goto M
	}
	aw = au
	bj = bc
	Y = bb
N:
	fq = m.G1
	if fq == 0 {
		goto O
	}
	bk = bj
	A = X
P:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(p == 1) != 0 {
		goto Q
	}
	B = bk
R:
	gb = m.G1
	if gb == 0 {
		goto S
	}
	t = aw
	aE = Y
	ad = y
T:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(p == 2) != 0 {
		goto U
	}
	u = ad
V:
	gS = m.G1
	if gS == 0 {
		goto W
	}
	do = B
	dp = h
	dq = aE
X:
	aG = t
	j = do
	dr = dp
	ds = dq
	C = u
	D = A
Y:
	gV = m.G1
	if gV == 0 {
		goto Z
	}
	aH = aG
	v = dr
	aI = ds
aa:
	gW = m.G1
	if gW == 0 {
		goto ab
	}
	aJ = k
	E = aH
ac:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(p == 3) != 0 {
		goto ad
	}
	ae = c
ae:
	hx = m.G1
	if hx == 0 {
		goto af
	}
	aL = aJ
	bK = aI
	bL = i
ag:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(p == 4) != 0 {
		goto ah
	}
	dV = aL
ai:
	h2 = m.G1
	if h2 == 0 {
		goto aj
	}
	dX = dV
ak:
	bR = dX
	bS = E
	aM = ae
	bT = bK
	bU = bL
al:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(p == 5) != 0 {
		goto am
	}
	d2 = bR
an:
	aN = d2
	aO = bS
	ah = j
	aP = v
	aQ = aM
	aR = bT
	aS = C
	aT = bU
	aU = D
c:
	iy = m.G1
	if iy == 0 {
		goto ao
	}
ap:
	iz = m.G1
	if iz != 0 {
		goto aq
	}
	d4 = ah << 2
ar:
	aV = d4
as:
	iA = m.G1
	if iA != 0 {
		goto at
	}
	iB = *(*int32)(unsafe.Add(a, _consts[22]))
	if iB == 0 {
		goto au
	}
av:
	if ai != 0 {
		goto aw
	}
	d6 = aV
ax:
	d7 = d6
ay:
	d8 = d7
az:
	iG = m.G1
	if iG == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 60
	eg = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	ei = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(d)+16))
	el = *(*int32)(unsafe.Add(a, uint32(d)+20))
	em = *(*int32)(unsafe.Add(a, uint32(d)+24))
	en = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eo = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ep = *(*int32)(unsafe.Add(a, uint32(d)+36))
	eq = *(*int32)(unsafe.Add(a, uint32(d)+40))
	er = *(*int32)(unsafe.Add(a, uint32(d)+44))
	es = *(*int32)(unsafe.Add(a, uint32(d)+48))
	et = *(*int32)(unsafe.Add(a, uint32(d)+52))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ev = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = eh
	aj = ev
	U = ei
	b1 = ej
	aX = ek
	aY = el
	b2 = em
	aZ = en
	a0 = eo
	a1 = ep
	a2 = er
	b3 = eq
	a3 = es
	a4 = et
	a5 = eu
	goto t
a:
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = T
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 4
	iM = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = S
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 60
	m.StepsLeft = b
	return 0
u:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	p = eC
	goto v
w:
	eE = m.G0
	b4 = eE - 16
	m.G0 = b4
	a6 = base.B2i32(U != 1)
	q = b4
	goto x
y:
	if a6 != 0 {
		eG = *(*int32)(unsafe.Add(a, _consts[22]))
		ak = eG
		al = 0
		goto z
	}
	b5 = 4
	V = *(*int32)(unsafe.Add(a, uint32(aj)))
	if V&1 != 0 {
		goto aB
	}
	b6 = 0
aC:
	if uint32(V) < 175 {
		goto aD
	}
	b7 = b6
aE:
	if 174 < uint32(V) {
		goto aF
	}
	b8 = V
aG:
	b9 = 3
	if ai != 0 {
		goto aH
	}
	ca = 1
aI:
	d8 = b7 | b8<<(uint(b9)%32) | ca
	goto az
aB:
	b6 = b5
	goto aC
aD:
	b7 = b5
	goto aE
aF:
	b8 = int32(uint32(V) >> 4)
	goto aG
aH:
	ca = b9
	goto aI
A:
	if ak != 0 {
		cu = ak
		goto E
	}
	am = q + 8
	goto B
C:
	W = 0
	eJ = m.G1
	if eJ == 2 {
		goto aJ
	}
	ao = am
	cc = W
	cd = W
	ce = W
aK:
	eS = m.G1
	if eS == 2 {
		goto aL
	}
	cf = W
aM:
	eZ = m.G1
	if eZ == 0 {
		goto aN
	}
	cl = W
	aq = cc
	cm = cd
	ar = ce
aO:
	e3 = m.G1
	if e3 == 0 {
		goto aP
	}
	a9 = cm
aQ:
	e6 = m.G1
	ct = 0
	if base.B2i32(e6 == ct)|base.B2i32(cf == ct) != 0 {
		goto aR
	}
d:
	e8 = m.G1
	if e8 == 0 {
		goto aS
	}
e:
	fi = m.G1
	if fi == 1 {
		F = aj
		G = U
		H = am
		I = aX
		J = aY
		K = al
		L = aZ
		N = a0
		O = a1
		P = a2
		Q = a3
		R = a4
		S = a5
		T = 0
		goto a
	}
	goto D
aJ:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 16
	eN = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(an)))
	eP = *(*int32)(unsafe.Add(a, uint32(an)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = eO
	cc = eR
	cd = eP
	ce = eQ
	goto aK
aT:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = 0
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ao
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aq
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 16
	goto e
aL:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	cf = eY
	goto aM
aN:
	e0 = m.G0
	a7 = e0 - 16
	m.G0 = a7
	cg = *(*int32)(unsafe.Add(a, _consts[24]))
	ch = *(*int32)(unsafe.Add(a, _consts[22]))
	if ch != 0 {
		ap = ch
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = ci
	cj = 0
	ck = *(*int32)(unsafe.Add(a, uint32(ci+28)))
	if ck == cj {
		ap = cj
		goto f
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ck+12)))
	ap = e1
f:
	e2 = *(*int32)(unsafe.Add(a, uint32(cg+44)))
	cl = base.B2i32(ap != e2)
	aq = a7
	cm = ap
	ar = cg
	goto aO
aP:
	if cl == 0 {
		goto aU
	}
	cp = *(*int32)(unsafe.Add(a, _consts[22]))
	if cp != 0 {
		a8 = cp
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = cq
	cr = 0
	cs = *(*int32)(unsafe.Add(a, uint32(cq+28)))
	if cs == cr {
		a8 = cr
		goto g
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(cs+12)))
	a8 = e5
g:
	a9 = a8
	goto aQ
aU:
	cn = ar + 48
	e4 = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = e4 + 1
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	*(*int32)(unsafe.Add(a, uint32(ao))) = co
	goto d
aR:
	m.StepsLeft = b - 1
	Fn7437(m, a9, ar, ao)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		goto aT
	}
	goto d
aS:
	m.G0 = aq + 16
	goto e
F:
	ba = cu
	goto G
H:
	if ba != 0 {
		aV = al
		goto as
	}
	cv = 0
	goto I
K:
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 174 < uint32(z) {
		goto aV
	}
	cD = z
aW:
	cE = 1
	cF = *(*int32)(unsafe.Add(a, _consts[47]))
	cG = 8
	cH = cF + cG
	cI = at * 12
	cJ = *(*int32)(unsafe.Add(a, uint32(cH+cI+cG)))
	k = at
	au = cH
	bc = base.B2i32(cJ == 0)
	g = z
	h = cF
	c = cJ
	i = cD<<(uint(cE)%32) | (z|base.B2i32(uint32(z) < 175))&cE
	l = cI
	goto L
aV:
	cD = int32(uint32(z) >> 4)
	goto aW
M:
	if bc != 0 {
		goto h
	}
	if c&1 != 0 {
		goto aX
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if be <= bd {
		bi = bd
		goto i
	}
	if 174 < uint32(g) {
		goto aY
	}
	av = g
aZ:
	cN = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cO = 2
	cP = cN + be<<(uint(cO)%32)
	cQ = 1
	cR = be - cQ
	bf = av & cR
	cS = *(*int32)(unsafe.Add(a, uint32(cP+bf<<(uint(cO)%32))))
	if av != int32(uint32(cS)>>(uint(cQ)%32)) {
		goto a0
	}
	cX = bf
a1:
	fo = *(*int32)(unsafe.Add(a, uint32(cN+cX<<2)))
	*(*int32)(unsafe.Add(a, uint32(q+12))) = fo
	bi = 1
i:
	if bi != 0 {
		fp = *(*int32)(unsafe.Add(a, uint32(q)+12))
		aN = k
		aO = au
		ah = fp
		aP = h
		aQ = c
		aR = bb
		aS = y
		aT = i
		aU = X
		goto c
	}
h:
	cY = *(*int32)(unsafe.Add(a, uint32(h+4)))
	cZ = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = cY
	bj = cZ
	Y = base.B2i32(uint32(cY) <= uint32(cZ))
	goto N
aX:
	cK = int32(uint32(c) >> 1)
	cL = cK * 12
	cM = *(*int32)(unsafe.Add(a, uint32(cL+au+4)))
	fn = base.B2i32(i != cM)
	if i != cM {
		goto h
	}
	aN = k
	aO = fn
	ah = cK
	aP = h
	aQ = c
	aR = cL
	aS = y
	aT = i
	aU = X
	goto c
aY:
	av = int32(uint32(g) >> 4)
	goto aZ
a0:
	cT = bf
	bg = 1
	cU = cS
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cU&1 == 0 {
		bi = bd
		goto i
	}
	cV = 1
	bh = (cT + bg) & cR
	cW = *(*int32)(unsafe.Add(a, uint32(cP+bh<<2)))
	if av != int32(uint32(cW)>>(uint(cV)%32)) {
		cT = bh
		bg = bg + cV
		cU = cW
		goto a2
	}
	cX = bh
	goto a1
O:
	if Y != 0 {
		c0 = 1
		c1 = aw << (uint(c0) % 32)
		bk = c1
		A = c1 | c0
		goto P
	}
	aG = h
	j = bj
	dr = h
	ds = Y
	C = y
	D = X
	goto Y
Q:
	ax = 0
	fs = m.G1
	if fs == 2 {
		goto a3
	}
	az = A
	c2 = ax
	bl = ax
	bm = ax
a4:
	fB = m.G1
	if fB == 2 {
		goto a5
	}
	Z = ax
a6:
	fI = m.G1
	if fI == 0 {
		goto a7
	}
	aa = c2
a8:
	fK = m.G1
	c3 = 0
	if base.B2i32(fK == c3)|base.B2i32(Z == c3) != 0 {
		goto a9
	}
	ab = bl
ba:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(Z == 1) != 0 {
		goto bb
	}
	s = aa
bc:
	fQ = m.G1
	fR = m.G1
	if fR != 0 {
		goto bd
	}
	c5 = base.B2i32(s != -1)
be:
	if base.B2i32(fQ == 0)&c5 == 0 {
		goto bf
	}
bg:
	fV = m.G1
	if fV == 0 {
		goto bh
	}
bi:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(Z == 3) != 0 {
		goto bj
	}
	ac = s
bk:
	fZ = m.G1
	if fZ == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	c7 = 1
	ga = m.G1
	if ga == c7 {
		F = n
		G = r
		H = k
		I = aw
		J = bk
		K = g
		L = h
		N = c
		O = Y
		P = y
		Q = i
		R = A
		S = l
		T = c7
		goto a
	}
	B = c6
	goto R
a3:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 16
	fw = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(ay)))
	fy = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	az = fx
	c2 = fA
	bl = fy
	bm = fz
	goto a4
b:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = aC
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = az
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bm
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 16
	c6 = 0
	goto j
a5:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	Z = fH
	goto a6
a7:
	fJ = *(*int32)(unsafe.Add(a, _consts[28]))
	aa = fJ
	goto a8
a9:
	m.StepsLeft = b - 1
	fL = Fn2805(m, 12, az, 8, aa)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		aA = aa
		aB = bl
		aC = 0
		goto b
	}
	ab = fL
	goto ba
bb:
	m.StepsLeft = b - 1
	fO = Fn8017(m, ab, 3, 34, -1, 0)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	fP = m.G1
	if fP == c4 {
		aA = aa
		aB = ab
		aC = c4
		goto b
	}
	s = fO
	goto bc
bd:
	c5 = bm
	goto be
bf:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(Z == 2) != 0 {
		goto bm
	}
bn:
	fU = m.G1
	if fU == 0 {
		goto bo
	}
	goto bg
bm:
	m.StepsLeft = b - 1
	Fn2804(m)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		aA = s
		aB = ab
		aC = 2
		goto b
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(s+4))) = az
	goto bi
bj:
	m.StepsLeft = b - 1
	fX = Fn2822(m, 0, s, 17890440)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		aA = s
		aB = ab
		aC = 3
		goto b
	}
	ac = fX
	goto bk
bl:
	f0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = f0 | 256
	m.StepsLeft = b - 1
	Fn2900(m, ac)
	a = m.M
	b = m.StepsLeft
	c6 = ac
	goto j
S:
	c8 = B + 20
	gc = *(*int32)(unsafe.Add(a, uint32(h)))
	gd = *(*int32)(unsafe.Add(a, _consts[28]))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(B+16))))
	if ge&1 != 0 {
		goto bp
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = gf
bq:
	t = c9
	aE = gd
	ad = gc
	goto T
bp:
	c9 = c8
	goto bq
U:
	da = 12
	db = 8
	aF = 0
	gh = m.G1
	if gh == 2 {
		goto br
	}
	bo = aE
	dc = aF
	bp = aF
bs:
	gq = m.G1
	if gq == 2 {
		goto bt
	}
	bq = aF
bu:
	gx = m.G1
	if gx == 0 {
		goto bv
	}
	o = dc
	de = aF
	ea = 0
bw:
	gz = m.G1
	if gz == 0 {
		goto bx
	}
	bt = bp
by:
	gB = m.G1
	dg = 0
	if base.B2i32(gB == dg)|base.B2i32(bq == dg) != 0 {
		goto bz
	}
bA:
	gD = m.G1
	if gD == 0 {
		goto bB
	}
	bu = bt
bC:
	gE = m.G1
	if gE == 0 {
		goto bD
	}
	dh = bu
bE:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(bq == 1) != 0 {
		goto bF
	}
bG:
	gH = m.G1
	if gH == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gR = m.G1
	if gR == 1 {
		F = n
		G = r
		H = k
		I = t
		J = B
		K = g
		L = h
		N = c
		O = aE
		P = ad
		Q = i
		R = A
		S = l
		T = 2
		goto a
	}
	u = dl
	goto V
br:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 12
	gl = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(bn)))
	gn = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	bo = gm
	dc = gn
	bp = gp
	goto bs
l:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = dk
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bo
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = dj
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 12
	dl = 0
	goto k
bt:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 4
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	bq = gw
	goto bu
bv:
	gy = m.G0
	dd = gy - 16
	m.G0 = dd
	d9 = base.I64_extend_i32_u(da) * base.I64_extend_i32_u(ad)
	o = dd
	de = base.I32_wrap_i64(int64(uint64(d9) >> 32))
	ea = d9
	goto bw
bx:
	if de == 0 {
		goto bI
	}
	bs = bp
bJ:
	m.StepsLeft = b - 1
	gA = Fn2802(m)
	a = m.M
	b = m.StepsLeft
	if gA != 0 {
		dh = bs
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(o))) = da
	bt = bs
	goto by
bI:
	df = base.I32_wrap_i64(ea)
	br = df + db
	if uint32(df) <= uint32(br) {
		bu = br
		goto bC
	}
	bs = br
	goto bJ
bz:
	m.StepsLeft = b - 1
	Fn2803(m, bo, 16783228, o)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		dj = bt
		dk = 0
		goto l
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	m.G0 = o + 16
	dl = bu
	goto k
bF:
	m.StepsLeft = b - 1
	Fn2804(m)
	a = m.M
	b = m.StepsLeft
	di = 1
	gG = m.G1
	if gG == di {
		dj = dh
		dk = di
		goto l
	}
	goto bG
bH:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	gT = base.B2i32(u == 0)
	if u == 0 {
		bw = gT
		goto m
	}
	dm = base.B2i32(u == 0)
	if u == 0 {
		bw = dm
		goto m
	}
	base.MemoryCopy(m, t, h, u)
	bw = dm
m:
	dn = t + 4
	*(*int32)(unsafe.Add(a, uint32(dn))) = A
	*(*int32)(unsafe.Add(a, _consts[48])) = B
	*(*int32)(unsafe.Add(a, _consts[47])) = t
	gU = *(*int32)(unsafe.Add(a, uint32(t)))
	do = gU
	dp = dn
	dq = bw
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(aG))) = j + 1
	dt = 8
	bx = aG + dt
	by = bx + j*12
	*(*int32)(unsafe.Add(a, uint32(by))) = k
	bz = by + dt
	du = 0
	*(*int32)(unsafe.Add(a, uint32(bz))) = du
	dv = by + 4
	*(*int32)(unsafe.Add(a, uint32(dv))) = i
	if c != du {
		aH = base.B2i32(c&1 == 0)
		v = bx
		aI = bz
		goto aa
	}
	dw = bx + l + 8
	dx = 1
	dy = j<<(uint(dx)%32) | dx
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy
	aN = dy
	aO = dv
	ah = j
	aP = dw
	aQ = c
	aR = bz
	aS = C
	aT = i
	aU = D
	goto c
ab:
	if aH != 0 {
		bR = k
		bS = aH
		aM = c
		bT = aI
		bU = i
		goto al
	}
	if k != 0 {
		goto bK
	}
	dz = 128
bL:
	aJ = dz
	E = int32(uint32(c) >> 1)
	goto ac
bK:
	dz = 2
	goto bL
ad:
	bA = 0
	gY = m.G1
	if gY == 2 {
		goto bM
	}
	w = aJ
	bC = bA
	bD = bA
bN:
	g6 = m.G1
	if g6 == 2 {
		goto bO
	}
	bE = bA
bP:
	hd = m.G1
	dA = 0
	if base.B2i32(hd == dA)|base.B2i32(bE == dA) != 0 {
		goto bQ
	}
	x = bD
bR:
	hg = m.G1
	if hg == 0 {
		goto bS
	}
	bF = bC
bT:
	hh = m.G1
	if hh == 0 {
		goto bU
	}
	aK = w
	dJ = bF
bV:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(bE == 1) != 0 {
		goto bW
	}
	dK = aK
bX:
	hl = m.G1
	if hl == 0 {
		goto bY
	}
n:
	hm = m.G1
	if hm == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hw = m.G1
	if hw == 1 {
		F = n
		G = r
		H = aJ
		I = E
		J = j
		K = g
		L = v
		N = c
		O = aI
		P = C
		Q = i
		R = D
		S = l
		T = 3
		goto a
	}
	ae = dP
	goto ae
bM:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 12
	g2 = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(g2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(bB)))
	g4 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	w = g3
	bC = g4
	bD = g5
	goto bN
p:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = dO
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 4
	hs = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = dL
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = dM
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = dN
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 12
	dP = 0
	goto o
bO:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 4
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	bE = hc
	goto bP
bQ:
	m.StepsLeft = b - 1
	he = Fn2944(m, 16)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		dL = w
		dM = bC
		dN = bD
		dO = 0
		goto p
	}
	x = he
	goto bR
bS:
	eb = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = eb
	*(*int64)(unsafe.Add(a, uint32(x))) = eb
	bF = base.B2i32(w <= 0)
	goto bT
bU:
	if bF != 0 {
		goto n
	}
	bG = 2
	dB = 3
	dC = int32(uint32(w) >> (uint(dB) % 32))
	dD = dC | int32(uint32(int32(uint32(w)>>(uint(bG)%32))|w|dC)>>(uint(bG)%32))
	dE = 4
	dF = dD | int32(uint32(dD)>>(uint(dE)%32))
	dG = dF | int32(uint32(dF)>>8)
	dH = int32(uint32(dG) >> 16)
	dI = (dG|dH)<<(uint(bG)%32) + dE
	*(*int32)(unsafe.Add(a, uint32(x))) = dI
	aK = dI << (uint(dB) % 32)
	dJ = dH
	goto bV
bW:
	bH = 1
	m.StepsLeft = b - 1
	hj = Fn2827(m, bH, aK)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == bH {
		dL = aK
		dM = dJ
		dN = x
		dO = bH
		goto p
	}
	dK = hj
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = dK
	goto n
bZ:
	dP = x
	goto o
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(v+E*12+4)))
	dQ = bJ & 1
	aL = dQ | bJ<<3 | 10
	bK = dQ
	bL = bJ
	goto ag
ah:
	hz = m.G1
	if hz == 2 {
		goto b0
	}
	bN = ae
	af = aL
	bO = E
b1:
	hH = m.G1
	if hH == 2 {
		goto b2
	}
	dR = 0
b3:
	hO = m.G1
	if hO == 0 {
		goto b4
	}
	bP = af
b5:
	hP = m.G1
	dT = 0
	if base.B2i32(hP == dT)|base.B2i32(dR == dT) != 0 {
		goto b6
	}
b7:
	hR = m.G1
	if hR == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	h1 = m.G1
	if h1 == 1 {
		F = n
		G = r
		H = aL
		I = E
		J = j
		K = g
		L = v
		N = ae
		O = bK
		P = C
		Q = bL
		R = D
		S = l
		T = 4
		goto a
	}
	dV = dU
	goto ai
b0:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 12
	hD = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(hD)))
	hE = *(*int32)(unsafe.Add(a, uint32(bM)))
	hF = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	bN = hE
	af = hF
	bO = hG
	goto b1
b9:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = 0
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bN
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = bO
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 12
	dU = 0
	goto q
b2:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	dR = hN
	goto b3
b4:
	if 174 < uint32(af) {
		goto ca
	}
	dS = af
cb:
	bP = dS
	goto b5
ca:
	dS = int32(uint32(af) >> 4)
	goto cb
b6:
	m.StepsLeft = b - 1
	Fn6329(m, bN, bP, bO)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		goto b9
	}
	goto b7
b8:
	dU = 1
	goto q
aj:
	dW = v + l + 8
	*(*int32)(unsafe.Add(a, uint32(dW))) = ae
	dX = dW
	goto ak
am:
	h4 = m.G1
	if h4 == 2 {
		goto cc
	}
	bW = aM
	ag = g
	bX = j
cd:
	ic = m.G1
	if ic == 2 {
		goto ce
	}
	dY = 0
cf:
	ik = m.G1
	if ik == 0 {
		goto cg
	}
	bY = ag
ch:
	il = m.G1
	d0 = 0
	if base.B2i32(il == d0)|base.B2i32(dY == d0) != 0 {
		goto ci
	}
cj:
	in = m.G1
	if in == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ix = m.G1
	if ix == 1 {
		F = n
		G = r
		H = bR
		I = bS
		J = j
		K = g
		L = v
		N = aM
		O = bT
		P = C
		Q = bU
		R = D
		S = l
		T = 5
		goto a
	}
	d2 = d1
	goto an
cc:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 12
	h8 = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(h8)))
	h9 = *(*int32)(unsafe.Add(a, uint32(bV)))
	ia = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	bW = h9
	ag = ia
	bX = ib
	goto cd
cl:
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = 0
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 4
	it = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bW
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = bX
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 12
	d1 = 0
	goto r
ce:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 4
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	dY = ij
	goto cf
cg:
	if 174 < uint32(ag) {
		goto cm
	}
	dZ = ag
cn:
	bY = dZ
	goto ch
cm:
	dZ = int32(uint32(ag) >> 4)
	goto cn
ci:
	m.StepsLeft = b - 1
	Fn6329(m, bW, bY, bX)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		goto cl
	}
	goto cj
ck:
	d1 = 1
	goto r
ao:
	d3 = r - 1
	if d3 != 0 {
		n = n + 4
		r = d3
		cw = aN
		cx = aO
		at = ah
		cy = g
		cz = aP
		cA = aQ
		bb = aR
		y = aS
		cB = aT
		X = aU
		cC = l
		goto J
	}
	goto ap
aq:
	d4 = g
	goto ar
at:
	d7 = aV
	goto ay
au:
	aW = *(*int32)(unsafe.Add(a, _consts[24]))
	iC = *(*int32)(unsafe.Add(a, uint32(aW+184)))
	iD = *(*int32)(unsafe.Add(a, uint32(aW+44)))
	if iC == iD {
	}
	b0 = aW + 48
	iE = *(*int32)(unsafe.Add(a, uint32(b0)))
	d5 = iE - 1
	*(*int32)(unsafe.Add(a, uint32(b0))) = d5
	*(*int32)(unsafe.Add(a, uint32(q+8))) = d5
	iF = *(*int32)(unsafe.Add(a, uint32(b0)))
	if iF == 0 {
		goto co
	}
cp:
	goto av
co:
	*(*int32)(unsafe.Add(a, uint32(aW+44))) = 0
	goto cp
aw:
	d6 = aV | 2
	goto ax
aA:
	m.G0 = q + 16
	m.StepsLeft = b
	return d8
}
func Fn2779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, dm, dn, do, dp, dq, p, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var dA, L, q, d, aj, ak, bM, aR, bN, bO, C, dB, dC, dD, dE, dF int32
	var dG, dH, e, dI, dJ, aS, dK, D, al, o, dL, bP, bQ, bR, am, dM int32
	var dN, dO, dP, dQ, aT, dR, dS, dT, aU, bS, aV, dU, dV, dW, dX, dY int32
	var dZ, d0, aW, d1, d2, bT, v, bU, d3, bV, aX, aY, d4, aZ, d5, bW int32
	var d6, d7, a0, d8, bX, d9, bY, ea, eb, bZ, b0, ec, ed, ee, ef, eg int32
	var eh, a1, ei, ej, ek, b1, el, E, em, an, en, b2, b3, ao, eo, N int32
	var ep, eq, er, es, et, w, eu, ev, ew, ex, ey, ez, eA, a2, O, a3 int32
	var b4, b5, ap, aq, eB, eC, eD, eE, eF, eG, eH, ar, eI, eJ, b6, as int32
	var at, eK, eL, au, eM, b7, b8, eN, eO, P, eP, b9, av, eQ, ca, eR int32
	var cb, eS, F, eT, cc, eU, cd, a4, a5, eV, eW, eX, a6, eY, a7, a8 int32
	var a9, ba, bb, eZ, e0, e1, e2, e3, e4, x, e5, e6, e7, ce, cf, e8 int32
	var cg, ch, c, aw, e9, bc, ci, Q, ax, fa, cj, fb, fc, fd, bd, fe int32
	var ck, ff, cl, r, cm, be, y, fg, cn, bf, s, fh, co, fi, fj, R int32
	var fk, cp, fl, fm, fn, bg, fo, ay, fp, bh, fq, fr, fs, ft, fu, S int32
	var fv, fw, fx, fy, fz, az, bi, bj, bk, bl, fA, fB, fC, fD, fE, fF int32
	var fG, fH, cq, cr, fI, fJ, cs, fK, fL, fM, fN, fO, fP, fQ, T, fR int32
	var fS, fT, ct, fU, bm, fV, aA, fW, bn, fX, fY, fZ, f0, f1, cu, f2 int32
	var f3, aB, cv, f4, f5, f6, f7, f8, f9, ga, cw, gb, cx, z, cy, gc int32
	var gd, ge, cz, gf, gg, bo, gh, cA, gi, gj, gk, gl, gm, gn, gp, cB int32
	var gq, gr, gs, cC, gt, cD, gu, gv, cE, bp, aC, gw, aD, gx, gy, gz int32
	var gA, gB, aE, gC, gD, gE, gF, f, cF, cG, U, gG, gH, gI, gJ, gK int32
	var gL, gM, G, gN, gO, cH, cI, aF, bq, gP, cJ, br, gQ, cK, gR, gS int32
	var t, gT, aG, gU, aH, cL, cM, V, bs, gV, gW, cN, gX, W, gY, gZ int32
	var g0, aI, aJ, g1, g2, g3, cO, A, H, I, J, g4, g5, g6, aK, g7 int32
	var g8, g9, cP, ha, X, Y, Z, aa, ab, hb, hc, hd, he, hf, hg, aL int32
	var hh, hi, hj, cQ, hk, ac, hl, hm, cR, bt, hn, ho, hp, ad, hq, cS int32
	var aM, cT, hr, hs, cU, ae, cV, bu, cW, bv, ht, bw, hu, hv, hw, bx int32
	var hx, cX, aN, cY, K, cZ, hy, hz, hA, af, ag, hB, hC, hD, hE, hF int32
	var hG, c0, hH, hI, by, bz, hJ, hK, hL, hM, hN, hO, hP, hQ, c1, hR int32
	var hS, hT, hU, hV, hW, hX, c2, hY, hZ, h0, h1, h2, c3, bA, c4, c5 int32
	var c6, bB, c7, bC, aO, h3, bD, h4, h5, h6, h7, h8, bE, h9, c8, c9 int32
	var da, ia, aP, ah, ai, ib, db, ic, id, ie, ig, ih, ii, ij, ik, bF int32
	var il, im, in, aQ, bG, bH, io, ip, iq, ir, is, it, iu, bI, iv, dc int32
	var iw, ix, bJ, iy, dd, iz, iA, de, df, iB, iC, iD, iE, iF, iG, bK int32
	var iH, iI, iJ, iK, iL, iM, iN, bL, iO, dg, dh, di, iP, dj, g, h int32
	var i, j, k, l, n, iQ, iR, iS, iT, iU, iV, u, iW, iX, iY int32
	var dk, dl int64
	B = 0
	dm = m.G1
	if dm == 2 {
		goto r
	}
	L = l0
	q = l1
	d = l2
	aj = l3
	ak = l4
	bM = B
	aR = B
	bN = B
	bO = B
	C = B
s:
	dB = m.G1
	if dB == 2 {
		goto t
	}
	e = B
u:
	dI = m.G1
	if dI == 0 {
		goto v
	}
	D = bM
	al = bN
	o = bO
w:
	dL = m.G1
	bP = 0
	if base.B2i32(dL == bP)|base.B2i32(e == bP) != 0 {
		goto x
	}
	E = aR
y:
	em = m.G1
	if em != 0 {
		goto z
	}
	an = base.B2i32(1023 < E)
A:
	en = m.G1
	if en == 0 {
		goto B
	}
	ao = D
C:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 1) != 0 {
		goto D
	}
	cg = E
E:
	ch = ao
	c = cg
	aw = an
F:
	e9 = m.G1
	if e9 == 0 {
		goto G
	}
	Q = L
	ax = ch
H:
	fa = m.G1
	if Q != 0 {
		goto I
	}
	cj = 1
J:
	if cj != 0 {
		goto K
	}
	ck = C
L:
	ff = m.G1
	if ff == 0 {
		goto M
	}
	cl = ax
	r = ck
N:
	cm = Q
	be = cl
	y = aw
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = m.G1
	if fg == 0 {
		goto P
	}
	bf = cm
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
	cp = 1
U:
	if cp != 0 {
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
	cD = aA
ac:
	gu = m.G1
	if gu == 0 {
		goto ad
	}
	cE = s
ae:
	bp = cD
	aC = cE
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
	cW = ad
	bv = y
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
	cX = q
at:
	aN = cX
	cY = d
	K = bw
	cZ = bv
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = m.G1
	if hy == 0 {
		goto av
	}
	af = cY
	ag = cZ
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
	c4 = aN
	c5 = K
aA:
	c6 = c4
	bB = af
	c7 = c5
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
	ah = c7
	ai = c
aF:
	ib = m.G1
	if aP != 0 {
		goto aG
	}
	db = 1
aH:
	if db != 0 {
		goto aI
	}
aJ:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(e == 11) != 0 {
		goto aK
	}
aL:
	iL = m.G1
	if iL == 0 {
		goto aM
	}
aN:
	iM = m.G1
	if iM == 0 {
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
	bM = dv
	aR = dw
	bN = dx
	bO = dy
	C = dz
	goto s
a:
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = n
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 4
	iV = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(iV)))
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
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 40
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
	dK = *(*int32)(unsafe.Add(a, _consts[6]))
	D = aS
	al = dK
	o = aS
	goto w
x:
	bQ = 12
	bR = 20
	am = 0
	dM = m.G1
	if dM == 2 {
		goto aP
	}
	aU = al
	bS = am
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
	v = bS
	bU = am
	dl = 0
aU:
	d3 = m.G1
	if d3 == 0 {
		goto aV
	}
	aZ = aV
aW:
	d5 = m.G1
	bW = 0
	if base.B2i32(d5 == bW)|base.B2i32(aW == bW) != 0 {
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
	bX = a0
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
		i = D
		j = aR
		k = al
		l = C
		n = 0
		goto a
	}
	E = b1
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
	bS = dS
	aV = dT
	goto aQ
f:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = b0
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = aU
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = bZ
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 12
	b1 = 0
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
	bT = d2 - 16
	m.G0 = bT
	dk = base.I64_extend_i32_u(q) * base.I64_extend_i32_u(bQ)
	v = bT
	bU = base.I32_wrap_i64(int64(uint64(dk) >> 32))
	dl = dk
	goto aU
aV:
	if bU == 0 {
		goto a6
	}
	aY = aV
a7:
	m.StepsLeft = b - 1
	d4 = Fn2802(m)
	a = m.M
	b = m.StepsLeft
	if d4 != 0 {
		bX = aY
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	aZ = aY
	goto aW
a6:
	bV = base.I32_wrap_i64(dl)
	aX = bV + bR
	if uint32(bV) <= uint32(aX) {
		a0 = aX
		goto a0
	}
	aY = aX
	goto a7
aX:
	m.StepsLeft = b - 1
	Fn2803(m, aU, 16783228, v)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		bZ = aZ
		b0 = 0
		goto f
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	m.G0 = v + 16
	b1 = a0
	goto e
a3:
	m.StepsLeft = b - 1
	Fn2804(m)
	a = m.M
	b = m.StepsLeft
	bY = 1
	ea = m.G1
	if ea == bY {
		bZ = bX
		b0 = bY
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
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	b2 = (E + 15) & -16
	b3 = D - b2
	m.G0 = b3
	ch = D
	c = b3
	aw = b2
	goto F
D:
	N = 0
	ep = m.G1
	if ep == 2 {
		goto a8
	}
	a2 = ao
	O = E
	a3 = 1
	b4 = N
	b5 = N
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
	as = b4
	at = b5
bd:
	eK = m.G1
	if eK == 0 {
		goto be
	}
	au = a2
bf:
	eM = m.G1
	b7 = 0
	if base.B2i32(eM == b7)|base.B2i32(ar == b7) != 0 {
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
	F = av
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
	cf = 1
	e8 = m.G1
	if e8 == cf {
		g = L
		h = d
		i = ao
		j = E
		k = an
		l = C
		n = cf
		goto a
	}
	cg = ce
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
	b4 = ew
	b5 = ex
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
	x = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(x))) = a7
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = a9
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = ba
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 28
	ce = 0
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
	b6 = eJ - 16
	m.G0 = b6
	as = base.B2i32(0 <= O)
	at = b6
	goto bd
be:
	if as != 0 {
		P = a2
		goto bj
	}
	eL = *(*int32)(unsafe.Add(a, _consts[6]))
	au = eL
	goto bf
bg:
	b8 = 0
	m.StepsLeft = b - 1
	Fn2345(m, au, 16936162, b8)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		a7 = au
		a8 = as
		a9 = ap
		ba = aq
		bb = b8
		goto d
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	b9 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = b9
	av = b9
	goto bl
bm:
	ca = 0
	m.StepsLeft = b - 1
	eR = Fn2811(m, av, ca, 32794, 1610612736, ca, 16)
	a = m.M
	b = m.StepsLeft
	cb = 1
	eS = m.G1
	if eS == cb {
		a7 = P
		a8 = av
		a9 = ap
		ba = aq
		bb = cb
		goto d
	}
	F = eR
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn2821(m)
	a = m.M
	b = m.StepsLeft
	cc = F + 12
	eU = 0
	*(*uint8)(unsafe.Add(a, uint32(cc))) = uint8(eU)
	cd = F + 4
	*(*int64)(unsafe.Add(a, uint32(cd))) = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = F
	a4 = cc
	a5 = cd
	goto bp
bq:
	m.StepsLeft = b - 1
	eW = Fn2944(m, O)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		a7 = P
		a8 = F
		a9 = a4
		ba = a5
		bb = 2
		goto d
	}
	a6 = eW
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(F+8))) = O
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(a3)
	m.G0 = at + 16
	ce = a6
	goto g
G:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aj
	*(*int32)(unsafe.Add(a, uint32(c+4))) = q
	*(*int32)(unsafe.Add(a, uint32(c+8))) = bc
	ci = c + 12
	*(*int32)(unsafe.Add(a, uint32(ci))) = L
	Q = base.B2i32(bc < q)
	ax = ci
	goto H
I:
	cj = fa
	goto J
K:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(e == 2) != 0 {
		goto bt
	}
	bd = C
bu:
	fe = m.G1
	if fe == 0 {
		c6 = Q
		bB = d
		c7 = ax
		bC = aw
		aO = bd
		goto aB
	}
	ck = bd
	goto L
bt:
	m.StepsLeft = b - 1
	fc = Fn6445(m, 1831, c, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		g = Q
		h = d
		i = ax
		j = c
		k = aw
		l = C
		n = 2
		goto a
	}
	bd = fc
	goto bu
M:
	cl = 0
	r = c + 20
	goto N
P:
	cn = *(*int32)(unsafe.Add(a, uint32(d+be<<2)))
	bf = base.B2i32(cn == 0)
	s = cn
	goto Q
R:
	if bf != 0 {
		goto h
	}
	if s&3 != 0 {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(s)))
	fi = base.B2i32(co&31 == 5)
	if co&31 == 5 {
		bp = fi
		aC = s
		goto af
	}
h:
	fj = *(*int32)(unsafe.Add(a, _consts[49]))
	R = fj
	goto S
T:
	cp = fk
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
	fm = Fn6292(m, 16842056, 7)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		g = R
		h = d
		i = s
		j = c
		k = y
		l = r
		n = 3
		goto a
	}
	bg = fm
	goto bw
bx:
	*(*int32)(unsafe.Add(a, _consts[49])) = bg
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
	cq = bh
bC:
	if base.B2i32(fA == 0)|base.B2i32(cq == 0) != 0 {
		goto bD
	}
	cs = az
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
		k = y
		l = r
		n = 4
		goto a
	}
	bm = ct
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
	*(*int32)(unsafe.Add(a, uint32(fM))) = cr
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
	ct = 0
	goto i
bB:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	cq = fH
	goto bC
bD:
	cr = 0
	m.StepsLeft = b - 1
	fI = Fn6990(m, az, bi, bj, bk, bl, cr)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		goto bG
	}
	cs = fI
	goto bE
bF:
	ct = cs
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
	cv = bn
bI:
	f4 = m.G1
	if f4 == 2 {
		goto bJ
	}
	cw = bn
bK:
	gb = m.G1
	if gb == 0 {
		goto bL
	}
	z = cv
	cy = bn
bM:
	gc = m.G1
	if gc == 0 {
		goto bN
	}
bO:
	ge = m.G1
	cz = 0
	if base.B2i32(ge == cz)|base.B2i32(cw == cz) != 0 {
		goto bP
	}
	bo = z
bQ:
	gh = m.G1
	if gh == 0 {
		goto bR
	}
bS:
	cA = bo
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
		k = y
		l = r
		n = 5
		goto a
	}
	cD = cC
	goto ac
bH:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 8
	f1 = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(cu)))
	f3 = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	aB = f2
	cv = f3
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
	cB = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aB
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = z
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 8
	cC = 0
	goto j
bJ:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	cw = ga
	goto bK
bL:
	cx = *(*int32)(unsafe.Add(a, uint32(aB)))
	z = cx
	cy = base.B2i32(cx == 0)
	goto bM
bN:
	if cy != 0 {
		goto k
	}
	if z&3 != 0 {
		goto k
	}
	gd = *(*int32)(unsafe.Add(a, uint32(z)))
	if gd&31 == 5 {
		cA = z
		goto bT
	}
k:
	goto bO
bP:
	m.StepsLeft = b - 1
	gf = Fn4447(m, z, 5, 16845851, 3377)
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
	cC = cA
	goto j
ad:
	gv = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cE = gv
	goto ae
ag:
	aD = 0
	gx = m.G1
	if gx == 2 {
		goto bW
	}
	f = aC
	cF = aD
	cG = aD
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
	aF = cF
	bq = cG
b1:
	gP = m.G1
	if aF != 0 {
		goto b2
	}
	cJ = 1
b3:
	br = 0
	gQ = m.G1
	if base.B2i32(gQ == br)|base.B2i32(G == br) != 0 {
		goto b4
	}
	cK = br
b5:
	if cK != 0 {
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
	cO = f
ch:
	A = cO
	H = aI
	I = aJ
	J = W
c:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(G == 3) != 0 {
		goto ci
	}
	aK = A
cj:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(G == 4) != 0 {
		goto ck
	}
	cP = aK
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
		k = y
		l = r
		n = 6
		goto a
	}
	ac = cQ
	goto ah
bW:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 16
	gB = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(gB)))
	gC = *(*int32)(unsafe.Add(a, uint32(aE)))
	gD = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	gF = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	f = gC
	cF = gD
	cG = gF
	U = gE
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
	cQ = 0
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
	cH = 127
	cI = int32(uint32(gO)>>22) & cH
	aF = base.B2i32(cI != cH)
	bq = cI
	goto b1
b2:
	cJ = gP
	goto b3
b4:
	cK = cJ
	goto b5
b6:
	m.StepsLeft = b - 1
	gR = Fn1919(m, f)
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
		A = f
		H = aG
		I = t
		J = U
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, _consts[50]))
	if aH == t {
		A = f
		H = aH
		I = t
		J = U
		goto c
	}
	m.StepsLeft = b - 1
	cL = Fn1972(m)
	a = m.M
	b = m.StepsLeft
	cM = base.B2i32(cL == 0)
	if cL == 0 {
		A = f
		H = aH
		I = t
		J = cM
		goto c
	}
	V = aH
	bs = cM
	goto cb
cc:
	m.StepsLeft = b - 1
	gW = Fn5896(m, f)
	a = m.M
	b = m.StepsLeft
	cN = 1
	gX = m.G1
	if gX == cN {
		X = f
		Y = V
		Z = t
		aa = bs
		ab = cN
		goto b
	}
	W = gW
	goto cd
ce:
	if W != 0 {
		A = f
		H = V
		I = t
		J = W
		goto c
	}
	m.StepsLeft = b - 1
	gZ = Fn1926(m, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g0 = Fn1926(m, V)
	a = m.M
	b = m.StepsLeft
	aI = g0
	aJ = gZ
	goto cf
cg:
	m.StepsLeft = b - 1
	g2 = Fn5920(m, f, aJ, aI)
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
	cO = g2
	goto ch
ci:
	m.StepsLeft = b - 1
	g5 = Fn2636(m, A)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		X = A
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
	g8 = Fn5926(m, aK)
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
	cP = g8
	goto cl
cm:
	cQ = cP
	goto l
ai:
	hm = *(*int32)(unsafe.Add(a, uint32(c)))
	cR = r + hm*12 + 4
	*(*int32)(unsafe.Add(a, uint32(cR))) = ac
	bt = cR
	goto aj
ak:
	m.StepsLeft = b - 1
	ho = Fn5930(m, ac)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		g = bt
		h = d
		i = ac
		j = c
		k = y
		l = r
		n = 7
		goto a
	}
	ad = ho
	goto al
am:
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = r + cS*12
	*(*int32)(unsafe.Add(a, uint32(aM+8))) = ad
	cT = ad + 16
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if hr&32 != 0 {
		goto cn
	}
	cU = cT
co:
	*(*int32)(unsafe.Add(a, uint32(aM))) = cU
	ae = cS + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	cV = base.B2i32(ae < q)
	if ae < q {
		cm = cV
		be = ae
		y = aM
		goto O
	}
	bu = cV
	cW = ae
	bv = aM
	goto an
cn:
	hs = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = hs
	goto co
ao:
	bw = cW
	goto ap
aq:
	m.StepsLeft = b - 1
	hv = Fn6445(m, 1831, c, -1, 0, 4)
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
	cX = bu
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
	c1 = 0
cs:
	if base.B2i32(hJ == 0)|base.B2i32(c1 == 0) != 0 {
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
	c0 = *(*int32)(unsafe.Add(a, uint32(hG)))
	hH = *(*int32)(unsafe.Add(a, uint32(c0)))
	hI = *(*int32)(unsafe.Add(a, uint32(c0)+4))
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
	c2 = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = by
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = bz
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
	c1 = hQ
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn5932(m, by, bz)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		goto cu
	}
	goto m
az:
	c3 = K + 12
	bA = aN - 1
	if bA != 0 {
		aN = bA
		cY = af
		K = c3
		cZ = ag
		goto au
	}
	c4 = bA
	c5 = c3
	goto aA
aC:
	bD = c6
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
	c8 = *(*int32)(unsafe.Add(a, uint32(bE)))
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(bE))) = c9
	if c8 == c9 {
		goto n
	}
	da = c8 + 4
	ia = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int64)(unsafe.Add(a, uint32(da))) = 0
	m.StepsLeft = b - 1
	Fn2967(m, ia)
	a = m.M
	b = m.StepsLeft
n:
	goto cw
aG:
	db = ib
	goto aH
aI:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(e == 10) != 0 {
		goto cx
	}
cy:
	goto aJ
cx:
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32, int32, int32))(m, ah, ai, aj)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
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
	ig = m.G1
	if ig == 2 {
		goto cz
	}
	aQ = 16803623
	bG = ah
	bH = ai
cA:
	io = m.G1
	if io == 2 {
		goto cB
	}
	bI = 0
cC:
	iv = m.G1
	dc = 0
	if base.B2i32(iv == dc)|base.B2i32(bI == dc) != 0 {
		goto cD
	}
	bJ = aQ
cE:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(bI == 1) != 0 {
		goto cF
	}
cG:
	iA = m.G1
	if iA == 0 {
		goto cH
	}
cI:
	iK = m.G1
	if iK == 1 {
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
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 12
	ik = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = *(*int32)(unsafe.Add(a, uint32(bF)))
	im = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	in = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	aQ = il
	bG = im
	bH = in
	goto cA
o:
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = df
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 4
	iG = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = de
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = bH
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 12
	goto cI
cB:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	bI = iu
	goto cC
cD:
	m.StepsLeft = b - 1
	iw = Fn2451(m, aQ, bG, bH)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		de = aQ
		df = 0
		goto o
	}
	bJ = iw
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn2474(m, bJ)
	a = m.M
	b = m.StepsLeft
	dd = 1
	iz = m.G1
	if iz == dd {
		de = bJ
		df = dd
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
	iN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if iN != 0 {
		goto cJ
	}
p:
	m.G0 = o + 16
	dj = 1
	m.StepsLeft = b
	return q<<(uint(dj)%32) | dj
cJ:
	bL = o + 8
	iO = *(*int32)(unsafe.Add(a, uint32(bL)))
	if iO == 0 {
		goto q
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bL)))
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(bL))) = dh
	if dg == dh {
		goto q
	}
	di = dg + 4
	iP = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int64)(unsafe.Add(a, uint32(di))) = 0
	m.StepsLeft = b - 1
	Fn2967(m, iP)
	a = m.M
	b = m.StepsLeft
q:
	goto p
	goto p
}
func Fn3523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, c2, c3, c4, c5, c6, z, c7, c8, c9, da, db, dc, v, A, c int32
	var bG, bH, bI, dd, de, df, dg, dh, di, dj, f, dk, dl, bJ, Y, Z int32
	var r, dm, dn, aF, aG, bK, bL, H, aa, d, aH, do, dp, bM, dq, dr int32
	var ds, dt, du, dv, dw, ab, dx, dy, dz, dA, dB, dC, dD, dE, bN, bO int32
	var dF, dG, bP, dH, dI, dJ, dK, dL, dM, bQ, dN, dO, dP, dQ, dR, bR int32
	var dS, bS, q, dT, aI, dU, aJ, aK, aL, aM, dV, bT, dW, dX, dY, dZ int32
	var d0, d1, d2, u, d3, d4, d5, d6, d7, d8, d9, bU, ea, bV, eb, ec int32
	var ed, bW, ee, ef, bX, bY, eg, eh, ei, ej, ek, el, bZ, em, en, eo int32
	var ep, eq, b0, b1, er, g, es, et, I, b2, eu, ev, ew, aN, ex, aO int32
	var ey, ez, eA, b3, B, J, eB, b4, eC, eD, eE, b5, eF, b6, eG, eH int32
	var aP, b7, b8, b9, ac, aQ, eI, ad, eJ, eK, eL, eM, eN, ae, eO, eP int32
	var eQ, eR, w, ca, cb, cc, eS, eT, eU, eV, eW, eX, eY, af, eZ, aR int32
	var ag, K, aS, e0, cd, ce, aT, ah, e1, cf, aU, e2, cg, e3, e4, aV int32
	var e5, e6, ch, e7, ci, cj, ck, ai, e8, e9, L, fa, fb, cl, fc, aW int32
	var fd, aX, fe, ff, aY, aZ, a0, a1, fg, fh, fi, fj, fk, fl, aj, fm int32
	var fn, fo, fp, fq, cm, fr, fs, a2, cn, ft, co, cp, e, x, h, fu int32
	var a3, N, fv, cq, fw, fx, fy, C, ak, a4, y, al, fz, cr, fA, O int32
	var fB, fC, fD, a5, fE, cs, a6, fF, am, fG, a7, fH, fI, fJ, fK, fL int32
	var an, fM, fN, fO, fP, i, a8, a9, ct, fQ, fR, fS, fT, fU, fV, fW int32
	var P, fX, Q, fY, fZ, ao, ap, cu, cv, f0, cw, f1, f2, f3, cx, D int32
	var f4, f5, f6, cy, f7, ba, f8, E, R, f9, ga, gb, cz, cA, gc, gd int32
	var bb, ge, gf, gg, aq, ar, as, gh, gi, gj, gk, gl, gm, at, gn, gp int32
	var gq, cB, gr, cC, bc, au, gs, gt, gu, gv, gw, gx, bd, gy, gz, gA int32
	var s, t, be, gB, gC, gD, gE, gF, gG, gH, av, cD, gI, cE, gJ, gK int32
	var cF, bf, cG, gL, cH, gM, bg, cI, cJ, gN, aw, cK, cL, bh, bi, gO int32
	var cM, gP, gQ, bj, gR, cN, cO, ax, gS, gT, gU, ay, az, gV, cP, gW int32
	var gX, cQ, cR, cS, gY, gZ, bk, g0, g1, g2, bl, bm, bn, bo, g3, g4 int32
	var g5, g6, g7, g8, bp, g9, ha, hb, bq, hc, br, hd, S, aA, aB, aC int32
	var aD, he, cT, hf, hg, T, U, F, V, W, hh, hi, hj, cU, bs, bt int32
	var bu, bv, hk, hl, aE, hm, hn, ho, bw, bx, by, bz, bA, hp, bB, hq int32
	var hr, hs, ht, hu, cV, hv, hw, cW, cX, hx, hy, hz, hA, hB, hC, hD int32
	var cY, hE, hF, bC, cZ, bD, bE, hG, c0, hH, hI, hJ, hK, hL, hM, hN int32
	var hO, c1, hP, hQ, hR, hS, hT, hU, bF, hV, hW, hX, j, k, l, n int32
	var o, p, hY, hZ, h0, h1, h2, h3, G, h4, h5, h6 int32
	X = 0
	c2 = m.G1
	if c2 == 2 {
		goto r
	}
	v = l0
	A = l1
	c = l2
	bG = X
	bH = X
	bI = X
s:
	dd = m.G1
	if dd == 2 {
		goto t
	}
	f = X
u:
	dk = m.G1
	if dk == 0 {
		goto v
	}
	Y = bG
	Z = bH
	r = bI
w:
	dm = m.G1
	if dm == 0 {
		goto x
	}
	H = v
	aa = A
	d = Y
	aH = Z
y:
	do = m.G1
	if do|aa == 0 {
		q = H >> 1
		goto z
	}
	dp = m.G1
	bM = 0
	if base.B2i32(dp == bM)|base.B2i32(f == bM) != 0 {
		goto A
	}
	bS = aa
B:
	q = bS
z:
	dT = m.G1
	if dT != 0 {
		goto C
	}
	aI = d & -3
D:
	dU = m.G1
	if dU == 0 {
		goto E
	}
	aL = aI
	aM = aH
F:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 1) != 0 {
		goto G
	}
	g = aL
H:
	es = m.G1
	et = m.G1
	if et != 0 {
		goto I
	}
	I = base.B2i32(g != 2)
J:
	if I != 0 {
		goto K
	}
	b2 = 1
L:
	if b2 != 0 {
		goto M
	}
	aO = I
N:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
P:
	eA = m.G1
	if eA == 0 {
		goto Q
	}
	B = d
	J = aO
R:
	eB = m.G1
	if J != 0 {
		goto S
	}
	b4 = 1
T:
	if b4 != 0 {
		goto U
	}
	ac = B
	aQ = J
V:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(f == 5) != 0 {
		goto W
	}
X:
	fq = m.G1
	if fq == 0 {
		goto Y
	}
	co = ac
	cp = aQ
Z:
	e = g
	x = co
	h = cp
b:
	fu = m.G1
	if fu == 0 {
		goto aa
	}
	N = x
ab:
	fv = m.G1
	if N != 0 {
		goto ac
	}
	cq = 1
ad:
	if cq != 0 {
		goto ae
	}
af:
	fy = m.G1
	if fy == 0 {
		goto ag
	}
	a4 = q
	y = c
	al = N
ah:
	fz = m.G1
	if fz == 0 {
		goto ai
	}
	O = a4
aj:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
	a5 = al
al:
	fE = m.G1
	if fE == 0 {
		bc = O
		au = a5
		goto am
	}
	cs = O
	a6 = a5
an:
	fF = m.G1
	if fF != 0 {
		goto ao
	}
	am = r + 20
ap:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(f == 8) != 0 {
		goto aq
	}
	cC = a6
ar:
	bc = am
	au = cC
am:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(f == 9) != 0 {
		goto as
	}
	br = e
at:
	hd = m.G1
	if hd == 0 {
		goto au
	}
	S = br
	aA = bc
	aB = y
	aC = au
	aD = h
k:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(f == 10) != 0 {
		goto av
	}
aw:
	hg = m.G1
	if hg == 0 {
		goto ax
	}
	T = S
	U = aA
	F = aB
	V = aC
	W = aD
d:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(f == 11) != 0 {
		goto ay
	}
az:
	hj = m.G1
	if hj == 0 {
		goto aA
	}
	cU = T
	bs = U
	bt = F
	bu = V
	bv = W
aB:
	hk = m.G1
	if hk == 0 {
		goto aC
	}
	aE = cU
aD:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(f == 12) != 0 {
		goto aE
	}
aF:
	ho = m.G1
	if ho == 0 {
		goto aG
	}
	bw = aE
	bx = bs
	by = bt
	bz = bu
	bA = bv
aH:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(f == 13) != 0 {
		goto aI
	}
aJ:
	hT = m.G1
	if hT == 0 {
		goto aK
	}
	bF = bw
aL:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(f == 14) != 0 {
		goto aM
	}
aN:
	hX = m.G1
	if hX == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 24
	c6 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(z)))
	c8 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	da = *(*int32)(unsafe.Add(a, uint32(z)+16))
	db = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(z)+4))
	v = c7
	A = dc
	c = c8
	bG = c9
	bH = da
	bI = db
	goto s
a:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = p
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(G))) = j
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = r
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 24
	m.StepsLeft = b
	return 0
t:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	f = dj
	goto u
v:
	dl = m.G0
	bJ = dl - 32
	m.G0 = bJ
	Y = base.B2i32(v <= 0)
	Z = 1
	r = bJ
	goto w
x:
	if Y != 0 {
		S = v
		aA = A
		aB = c
		aC = Y
		aD = Z
		goto k
	}
	if v != 1 {
		goto aP
	}
	aF = 2
	aG = Z
aQ:
	bK = base.B2i32(aG == 0)
	if aG == 0 {
		S = v
		aA = A
		aB = c
		aC = aF
		aD = bK
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(A)))
	H = bL
	aa = base.B2i32(bL&1 == 0)
	d = aF
	aH = bK
	goto y
aP:
	dn = *(*int32)(unsafe.Add(a, uint32(A+4)))
	aF = dn
	aG = base.B2i32(v == 2)
	goto aQ
A:
	dq = m.G1
	if dq == 2 {
		goto aR
	}
	ab = H
aS:
	dx = m.G1
	dy = m.G1
	if dy == 2 {
		goto aT
	}
	bN = 0
aU:
	if base.B2i32(dx == 0)|base.B2i32(bN == 0) != 0 {
		goto aV
	}
	bP = ab
aW:
	dH = m.G1
	if dH == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dS = m.G1
	if dS == 1 {
		j = H
		k = aa
		l = c
		n = d
		o = aH
		p = 0
		goto a
	}
	bS = bR
	goto B
aR:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	ab = dw
	goto aS
aY:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = bO
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	bQ = 4
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + bQ
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = ab
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + bQ
	bR = 0
	goto l
aT:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bN = dE
	goto aU
aV:
	bO = 0
	m.StepsLeft = b - 1
	dF = Fn4279(m, ab, bO)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto aY
	}
	bP = dF
	goto aW
aX:
	bR = bP
	goto l
C:
	aI = H
	goto D
E:
	if aI == 0 {
		goto aZ
	}
	aJ = 1
	if d&aJ != 0 {
		goto a0
	}
	aK = 6
	if d == aK {
		e = aK
		x = d
		h = aJ
		goto b
	}
	aL = aK
	aM = aJ
	goto F
aZ:
	e = d
	x = d
	h = 0
	goto b
a0:
	e = d
	x = d
	h = d >> 1
	goto b
G:
	bT = 0
	dW = m.G1
	if dW == 2 {
		goto a1
	}
	u = d
a2:
	d3 = m.G1
	if d3 == 2 {
		goto a3
	}
	bU = bT
a4:
	ea = m.G1
	if ea != 0 {
		goto a5
	}
	bV = base.B2i32(u == 0)
a6:
	eb = m.G1
	if eb == 0 {
		goto a7
	}
a8:
	ed = m.G1
	bW = 0
	if base.B2i32(ed == bW)|base.B2i32(bU == bW) != 0 {
		goto a9
	}
	bX = u
ba:
	bY = bX
bb:
	eg = m.G1
	if eg == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b1 = 1
	er = m.G1
	if er == b1 {
		j = aL
		k = q
		l = c
		n = d
		o = aM
		p = b1
		goto a
	}
	g = b0
	goto H
a1:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	u = d2
	goto a2
bd:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = 0
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	bZ = 4
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + bZ
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = u
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + bZ
	b0 = 0
	goto m
a3:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bU = d9
	goto a4
a5:
	bV = bT
	goto a6
a7:
	if bV != 0 {
		goto n
	}
	if u&3 != 0 {
		goto n
	}
	ec = *(*int32)(unsafe.Add(a, uint32(u)))
	if ec&31 == 5 {
		bY = u
		goto bb
	}
n:
	goto a8
a9:
	m.StepsLeft = b - 1
	ee = Fn4449(m, u, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		goto bd
	}
	bX = ee
	goto ba
bc:
	b0 = bY
	goto m
I:
	I = aM
	goto J
K:
	b2 = es
	goto L
M:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(f == 2) != 0 {
		goto be
	}
	aN = I
bf:
	ex = m.G1
	if ex == 0 {
		goto bg
	}
	aO = aN
	goto N
be:
	m.StepsLeft = b - 1
	ev = Fn4254(m, d)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		j = g
		k = q
		l = c
		n = d
		o = I
		p = 2
		goto a
	}
	aN = ev
	goto bf
bg:
	e = d
	x = d
	h = aN
	goto b
O:
	m.StepsLeft = b - 1
	Fn5918(m, g)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		j = g
		k = q
		l = c
		n = d
		o = aO
		p = 3
		goto a
	}
	goto P
Q:
	b3 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	B = b3
	J = base.B2i32(256 < b3)
	goto R
S:
	b4 = eB
	goto T
U:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 4) != 0 {
		goto bh
	}
	b5 = J
bi:
	eF = m.G1
	if eF != 0 {
		goto bj
	}
	b6 = g + 16
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if eG&32 != 0 {
		goto bk
	}
	aP = b6
bl:
	b7 = 256 - B
	if b7 != 0 {
		goto bm
	}
bn:
	b8 = aP
	b9 = 257
bo:
	ac = b9
	aQ = b8
	goto V
bh:
	m.StepsLeft = b - 1
	eD = Fn5882(m, g, 257)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		j = g
		k = q
		l = c
		n = B
		o = J
		p = 4
		goto a
	}
	b5 = eD
	goto bi
bj:
	b8 = b5
	b9 = B
	goto bo
bk:
	eH = *(*int32)(unsafe.Add(a, uint32(b6)))
	aP = eH
	goto bl
bm:
	base.MemoryFill(m, B+aP, int32(0), b7)
	goto bn
W:
	ad = 0
	eJ = m.G1
	if eJ == 2 {
		goto bp
	}
	w = g
	ca = ad
	cb = ad
	cc = ad
bq:
	eS = m.G1
	if eS == 2 {
		goto br
	}
	af = ad
bs:
	eZ = m.G1
	if eZ == 0 {
		goto bt
	}
	ag = ca
	K = cb
	aS = cc
bu:
	e0 = m.G1
	if e0 == 0 {
		goto bv
	}
	aT = ag
	ah = aS
bw:
	e1 = m.G1
	if ah != 0 {
		goto bx
	}
	cf = 1
by:
	aU = 0
	e2 = m.G1
	if base.B2i32(e2 == aU)|base.B2i32(af == aU) != 0 {
		goto bz
	}
	cg = aU
bA:
	if cg != 0 {
		goto bB
	}
	aV = aT
bC:
	e5 = m.G1
	if e5 == 0 {
		goto bD
	}
	ci = aV
	cj = ah
bE:
	ck = ci
	ai = cj
bF:
	e8 = m.G1
	if e8 == 0 {
		goto bG
	}
	L = ck
bH:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(af == 1) != 0 {
		goto bI
	}
	aW = K
bJ:
	fd = m.G1
	if fd != 0 {
		goto bK
	}
	aX = aW - L
bL:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(af == 2) != 0 {
		goto bM
	}
e:
	fp = m.G1
	if fp == 1 {
		j = g
		k = q
		l = c
		n = ac
		o = aQ
		p = 5
		goto a
	}
	goto X
bp:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 16
	eN = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(ae)))
	eP = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	w = eO
	ca = eR
	cb = eP
	cc = eQ
	goto bq
f:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = a1
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = w
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = a0
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 16
	goto e
br:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	af = eY
	goto bs
bt:
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if aR&8192 != 0 {
		goto e
	}
	ag = aR
	K = base.B2i32(uint32(aR&532676608) < 12582912)
	aS = 1
	goto bu
bv:
	if K != 0 {
		ck = ag
		ai = aS
		goto bF
	}
	cd = 127
	ce = int32(uint32(ag)>>22) & cd
	aT = ce
	ah = base.B2i32(ce != cd)
	goto bw
bx:
	cf = e1
	goto by
bz:
	cg = cf
	goto bA
bB:
	m.StepsLeft = b - 1
	e3 = Fn1919(m, w)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		aY = aT
		aZ = K
		a0 = ah
		a1 = 0
		goto f
	}
	aV = e3
	goto bC
bD:
	m.StepsLeft = b - 1
	e6 = Fn1926(m, aV)
	a = m.M
	b = m.StepsLeft
	ch = e6 + 12
	e7 = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = ch
	cj = e7
	goto bE
bG:
	e9 = *(*int32)(unsafe.Add(a, uint32(w+12)))
	L = e9
	goto bH
bI:
	m.StepsLeft = b - 1
	fb = Fn5877(m, w)
	a = m.M
	b = m.StepsLeft
	cl = 1
	fc = m.G1
	if fc == cl {
		aY = L
		aZ = K
		a0 = ai
		a1 = cl
		goto f
	}
	aW = fb
	goto bJ
bK:
	aX = aW
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn5875(m, w, L, aX, ai)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		aY = L
		aZ = aX
		a0 = ai
		a1 = 2
		goto f
	}
	goto e
Y:
	cm = g + 16
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if fr&32 != 0 {
		goto bN
	}
	a2 = cm
bO:
	cn = ac + a2 - 1
	ft = 17
	*(*uint8)(unsafe.Add(a, uint32(cn))) = uint8(ft)
	co = cn
	cp = a2
	goto Z
bN:
	fs = *(*int32)(unsafe.Add(a, uint32(cm)))
	a2 = fs
	goto bO
aa:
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
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3&2048 != 0 {
		T = e
		U = q
		F = c
		V = a3
		W = h
		goto d
	}
	N = base.B2i32(a3&16415 != 16389)
	goto ab
ac:
	cq = fv
	goto ad
ae:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(f == 6) != 0 {
		goto bP
	}
bQ:
	goto af
bP:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		j = e
		k = q
		l = c
		n = N
		o = h
		p = 6
		goto a
	}
	goto bQ
ag:
	C = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if C == 0 {
		cU = e
		bs = q
		bt = C
		bu = N
		bv = h
		goto aB
	}
	ak = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if ak < 0 {
		bw = e
		bx = q
		by = C
		bz = ak
		bA = h
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 2320
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = r + 8
	a4 = base.B2i32(e == 0)
	y = C
	al = ak
	goto ah
ai:
	if a4 != 0 {
		goto o
	}
	if e&3 != 0 {
		goto o
	}
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	fA = base.B2i32(cr&31 == 5)
	if cr&31 == 5 {
		cs = fA
		a6 = al
		goto an
	}
o:
	O = r + 8
	goto aj
ak:
	m.StepsLeft = b - 1
	fC = Fn6455(m, y, 2320, O, 0)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		j = e
		k = O
		l = y
		n = al
		o = h
		p = 7
		goto a
	}
	a5 = fC
	goto al
ao:
	am = cs
	goto ap
aq:
	a7 = 0
	fH = m.G1
	if fH == 2 {
		goto bR
	}
	i = e
	a8 = 2321
	a9 = am
	ct = a7
bS:
	fQ = m.G1
	if fQ == 2 {
		goto bT
	}
	P = a7
bU:
	fX = m.G1
	if fX != 0 {
		goto bV
	}
	Q = base.B2i32(i == 0)
bW:
	fY = m.G1
	fZ = m.G1
	if fZ != 0 {
		goto bX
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
	cu = base.B2i32(ao&16415 != 16389)
bY:
	if cu != 0 {
		goto bZ
	}
	cv = 1
b0:
	if cv != 0 {
		goto b1
	}
	D = ap
b2:
	f4 = m.G1
	if f4 == 0 {
		goto b3
	}
b4:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(P == 1) != 0 {
		goto b5
	}
	ba = i
b6:
	f8 = m.G1
	if f8 == 0 {
		goto b7
	}
	E = ba
	R = D
g:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(P == 2) != 0 {
		goto b8
	}
b9:
	gb = m.G1
	if gb == 0 {
		goto ca
	}
	cz = E
	cA = R
cb:
	gc = m.G1
	if gc == 0 {
		goto cc
	}
	bb = cz
cd:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(P == 3) != 0 {
		goto ce
	}
cf:
	gg = m.G1
	if gg == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gr = m.G1
	if gr == 1 {
		j = e
		k = am
		l = y
		n = a6
		o = h
		p = 8
		goto a
	}
	cC = cB
	goto ar
bR:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 16
	fL = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(an)))
	fN = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(an)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(an)+12))
	i = fM
	a8 = fN
	a9 = fO
	ct = fP
	goto bS
c:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = as
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(at))) = aq
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = ar
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 16
	cB = 0
	goto p
bT:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	P = fW
	goto bU
bV:
	Q = ct
	goto bW
bX:
	ap = Q
	cu = a7
	goto bY
bZ:
	cv = fY
	goto b0
b1:
	f0 = m.G1
	cw = 0
	if base.B2i32(f0 == cw)|base.B2i32(P == cw) != 0 {
		goto ch
	}
ci:
	f2 = m.G1
	if f2 != 0 {
		goto cj
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(i)))
	cx = f3
ck:
	D = cx
	goto b2
ch:
	m.StepsLeft = b - 1
	Fn5918(m, i)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		aq = i
		ar = ap
		as = 0
		goto c
	}
	goto ci
cj:
	cx = ap
	goto ck
b3:
	if D&524288 != 0 {
		cz = i
		cA = D
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = D | 524288
	goto b4
b5:
	m.StepsLeft = b - 1
	f6 = Fn2502(m, a8, a9, 2315, i)
	a = m.M
	b = m.StepsLeft
	cy = 1
	f7 = m.G1
	if f7 == cy {
		aq = i
		ar = D
		as = cy
		goto c
	}
	ba = f6
	goto b6
b7:
	cB = ba
	goto p
b8:
	m.StepsLeft = b - 1
	Fn2455(m, E)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		aq = E
		ar = R
		as = 2
		goto c
	}
	goto b9
ca:
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	gd = *(*int32)(unsafe.Add(a, _consts[28]))
	bb = gd
	goto cd
ce:
	m.StepsLeft = b - 1
	Fn2345(m, bb, 16845755, 0)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		aq = bb
		ar = cA
		as = 3
		goto c
	}
	goto cf
cg:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	gt = m.G1
	if gt == 2 {
		goto cl
	}
	s = au
	t = e
	be = y
cm:
	gB = m.G1
	if gB == 2 {
		goto cn
	}
	av = 0
co:
	cD = 0
	gI = m.G1
	if gI != 0 {
		goto cp
	}
	cE = base.B2i32(s < cD)
cq:
	gJ = m.G1
	if gJ == 0 {
		goto cr
	}
	bh = t
	bi = be
cs:
	gO = m.G1
	cM = 0
	if base.B2i32(gO == cM)|base.B2i32(av == cM) != 0 {
		goto ct
	}
	bj = s
cu:
	gR = m.G1
	if gR == 0 {
		goto cv
	}
	cN = bj
	cO = bh
	ax = bi
cw:
	gS = m.G1
	if gS == 0 {
		goto cx
	}
	ay = cN
	az = cO
cy:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(av == 1) != 0 {
		goto cz
	}
cA:
	gX = m.G1
	if gX == 0 {
		goto cB
	}
	cQ = ay
	cR = az
	cS = ax
cC:
	gY = m.G1
	if gY == 0 {
		goto cD
	}
	bk = cQ
cE:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(av == 2) != 0 {
		goto cF
	}
cG:
	g2 = m.G1
	if g2 == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hc = m.G1
	if hc == 1 {
		j = e
		k = bc
		l = y
		n = au
		o = h
		p = 9
		goto a
	}
	br = bq
	goto at
cl:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 12
	gx = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(bd)))
	gz = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	s = gy
	t = gz
	be = gA
	goto cm
i:
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = bo
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 4
	g8 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bl
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = bn
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 12
	bq = 0
	goto h
cn:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 4
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	av = gH
	goto co
cp:
	cE = cD
	goto cq
cr:
	if cE != 0 {
		cN = s
		cO = t
		ax = be
		goto cw
	}
	gK = base.B2i32(t == 0)
	if t == 0 {
		aw = gK
		goto j
	}
	cF = t & 3
	if cF != 0 {
		aw = cF
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	if bf&31 != 5 {
		aw = bf
		goto j
	}
	cG = t + 16
	if bf&8192 != 0 {
		goto cI
	}
	cH = cG
cJ:
	gM = *(*int32)(unsafe.Add(a, uint32(t+12)))
	bg = cH + gM - 1
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	cJ = base.B2i32(cI != 17)
	if cI != 17 {
		cQ = s
		cR = bg
		cS = cJ
		goto cC
	}
	gN = 0
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(gN)
	aw = cJ
j:
	cK = base.B2i32(1073741823 < uint32(s))
	if cK == 0 {
		goto cK
	}
	bh = cK
	bi = aw
	goto cs
cI:
	gL = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = gL
	goto cJ
cK:
	cL = 1
	bq = s<<(uint(cL)%32) | cL
	goto h
ct:
	m.StepsLeft = b - 1
	gP = Fn1621(m, s)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		bl = s
		bm = bh
		bn = bi
		bo = 0
		goto i
	}
	bj = gP
	goto cu
cv:
	bq = bj
	goto h
cx:
	gT = *(*int32)(unsafe.Add(a, uint32(ax+24)))
	gU = *(*int32)(unsafe.Add(a, _consts[38]))
	ay = gU
	az = gT
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn2450(m, 16843642, ay, az)
	a = m.M
	b = m.StepsLeft
	cP = 1
	gW = m.G1
	if gW == cP {
		bl = ay
		bm = az
		bn = ax
		bo = cP
		goto i
	}
	goto cA
cB:
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	gZ = *(*int32)(unsafe.Add(a, _consts[6]))
	bk = gZ
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn2345(m, bk, 16845487, 0)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		bl = bk
		bm = cR
		bn = cS
		bo = 2
		goto i
	}
	goto cG
cH:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.G0 = r + 32
	m.StepsLeft = b
	return br
av:
	cT = 1
	m.StepsLeft = b - 1
	Fn6954(m, S, cT, 2)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == cT {
		j = S
		k = aA
		l = aB
		n = aC
		o = aD
		p = 10
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	m.StepsLeft = b - 1
	Fn2455(m, F)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		j = T
		k = U
		l = F
		n = V
		o = W
		p = 11
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	hl = *(*int32)(unsafe.Add(a, _consts[10]))
	aE = hl
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn2345(m, aE, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		j = aE
		k = bs
		l = bt
		n = bu
		o = bv
		p = 12
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	bB = 0
	hq = m.G1
	if hq == 2 {
		goto cL
	}
	cW = bB
	cX = bB
cM:
	hx = m.G1
	if hx == 2 {
		goto cN
	}
	cY = bB
cO:
	hE = m.G1
	if hE == 0 {
		goto cP
	}
	bD = cW
	bE = cX
cQ:
	hG = m.G1
	c0 = 0
	if base.B2i32(hG == c0)|base.B2i32(cY == c0) != 0 {
		goto cR
	}
cS:
	hI = m.G1
	if hI == 0 {
		goto cT
	}
q:
	hS = m.G1
	if hS == 1 {
		j = bw
		k = bx
		l = by
		n = bz
		o = bA
		p = 13
		goto a
	}
	goto aJ
cL:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 8
	hu = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(cV)))
	hw = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	cW = hw
	cX = hv
	goto cM
cU:
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = 0
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 4
	hO = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = bE
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = bD
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 8
	goto q
cN:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	cY = hD
	goto cO
cP:
	hF = m.G0
	bC = hF - 16
	m.G0 = bC
	cZ = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = cZ
	bD = cZ
	bE = bC
	goto cQ
cR:
	m.StepsLeft = b - 1
	Fn6440(m, bD)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		goto cU
	}
	goto cS
cT:
	m.G0 = bE + 16
	goto q
aK:
	hU = *(*int32)(unsafe.Add(a, _consts[10]))
	bF = hU
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn2345(m, bF, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		j = bF
		k = bx
		l = by
		n = bz
		o = bA
		p = 14
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3722(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bF, bG, bH, bI, bJ, k, bK, bL, bM, bN, bO, bP, bQ, l, s int32
	var v, aT, aU, G, H, bR, bS, bT, bU, bV, bW, bX, w, bY, bZ, aV int32
	var I, n, b0, aW, b1, aX, aq, aY, ar, J, as, b2, aZ, b3, b4, b5 int32
	var b6, b7, b8, b9, K, ca, cb, cc, cd, ce, cf, cg, ch, a0, a1, ci int32
	var cj, a2, ck, cl, cm, cn, co, cp, a3, cq, cr, cs, ct, cu, a4, cv int32
	var a5, at, x, cw, L, N, y, z, cx, cy, a6, cz, a7, cA, cB, cC int32
	var O, P, Q, cD, cE, cF, cG, cH, cI, o, cJ, cK, cL, cM, cN, cO int32
	var cP, R, S, a8, t, A, B, au, cQ, cR, cS, cT, cU, cV, cW, d int32
	var cX, cY, a9, e, cZ, ba, c0, c1, c, c2, T, c3, c4, c5, c6, c7 int32
	var U, c8, c9, da, db, av, bb, bc, bd, dc, dd, de, df, dg, dh, di int32
	var aw, dj, dk, ax, ay, dl, be, az, bf, bg, bh, dm, bi, C, aA, D int32
	var V, aB, W, dn, do, bj, dp, dq, dr, bk, bl, aC, X, aD, ds, Y int32
	var aE, aF, dt, bm, du, dv, bn, dw, bo, aG, dx, aH, bp, dy, bq, Z int32
	var dz, br, bs, bt, bu, dA, dB, dC, dD, dE, dF, aa, dG, dH, dI, E int32
	var bv, dJ, ab, dK, ac, u, dL, dM, dN, ad, dO, ae, dP, dQ, dR, bw int32
	var dS, af, p, dT, dU, dV, ag, dW, F, bx, dX, dY, aI, aJ, dZ, d0 int32
	var ah, d1, d2, d3, aK, by, aL, d4, d5, ai, d6, d7, d8, aM, bz, aN int32
	var d9, ea, aj, eb, ec, ed, aO, aP, aQ, ee, ef, aR, eg, eh, ei, g int32
	var h, i, j, ej, ek, el, em, en, eo, q, ep, eq, er, es, et, aS int32
	var bA, bB, bC, bD, eu, bE, ev, ew, ak, al, am, an, ao, ap, ex, ey int32
	var ez, eA, eB, eC, r, eD, eE, eF int32
	f = 0
	bF = m.G1
	if bF == 2 {
		goto k
	}
	l = l0
	s = l1
	v = l2
	aT = f
	aU = f
	G = f
	H = f
l:
	bR = m.G1
	if bR == 2 {
		goto m
	}
	w = f
n:
	bY = m.G1
	if bY == 0 {
		goto o
	}
	I = aT
	n = aU
p:
	b0 = m.G1
	if I != 0 {
		goto q
	}
	aW = 1
r:
	if aW != 0 {
		goto s
	}
	aS = l
	bA = s
	bB = I
	bC = G
	bD = H
t:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(w == 3) != 0 {
		goto u
	}
v:
	ew = m.G1
	if ew == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 28
	bJ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	bL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = bK
	s = bQ
	v = bL
	aT = bM
	aU = bN
	G = bO
	H = bP
	goto l
c:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = ap
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = ao
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 28
	m.StepsLeft = b
	return 0
m:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	w = bX
	goto n
o:
	bZ = m.G0
	aV = bZ - 16
	m.G0 = aV
	I = base.B2i32(4 <= uint32(l))
	n = aV
	goto p
q:
	aW = b0
	goto r
s:
	b1 = m.G1
	if b1 == 0 {
		goto x
	}
	J = I
	as = G
y:
	b2 = m.G1
	aZ = 0
	if base.B2i32(b2 == aZ)|base.B2i32(w == aZ) != 0 {
		goto z
	}
	a5 = J
A:
	at = as
	x = a5
e:
	cw = m.G1
	if cw == 0 {
		goto B
	}
	L = l
	N = s
	y = at
	z = H
C:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(w == 1) != 0 {
		goto D
	}
	a7 = L
E:
	cA = m.G1
	if cA == 0 {
		goto F
	}
	O = a7
	P = N
	Q = x
G:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(w == 2) != 0 {
		goto H
	}
I:
	et = m.G1
	if et == 0 {
		goto J
	}
	aS = O
	bA = P
	bB = Q
	bC = y
	bD = z
	goto t
x:
	aX = 0
	if l == aX {
		at = G
		x = aX
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	aY = 0
	ar = base.B2i32(aq&1 == aY)
	if ar != aY {
		J = aq
		as = ar
		goto y
	}
	at = ar
	x = aq >> 1
	goto e
z:
	b3 = m.G1
	if b3 == 2 {
		goto K
	}
	K = J
L:
	ca = m.G1
	cb = m.G1
	if cb == 2 {
		goto M
	}
	a0 = 0
N:
	if base.B2i32(ca == 0)|base.B2i32(a0 == 0) != 0 {
		goto O
	}
	a2 = K
P:
	ck = m.G1
	if ck == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cv = m.G1
	if cv == 1 {
		ak = l
		al = s
		am = J
		an = as
		ao = H
		ap = 0
		goto c
	}
	a5 = a4
	goto A
K:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	K = b9
	goto L
R:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = a1
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + a3
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = K
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + a3
	a4 = 0
	goto f
M:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	a0 = ch
	goto N
O:
	a1 = 0
	m.StepsLeft = b - 1
	ci = Fn4279(m, K, a1)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto R
	}
	a2 = ci
	goto P
Q:
	a4 = a2
	goto f
B:
	L = l - 1
	N = s + 4
	y = n + 12
	z = n + 8
	goto C
D:
	m.StepsLeft = b - 1
	cy = Fn3748(m, v, L, N, y, z)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cz = m.G1
	if cz == a6 {
		ak = L
		al = N
		am = x
		an = y
		ao = z
		ap = a6
		goto c
	}
	a7 = cy
	goto E
F:
	cB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	O = x & 255
	P = cC
	Q = cB
	goto G
H:
	cE = m.G1
	if cE == 2 {
		goto S
	}
	R = f
	S = v
	a8 = f
	t = Q
	A = f
	B = P
	au = O
T:
	cQ = m.G1
	if cQ == 2 {
		goto U
	}
	d = f
V:
	cX = m.G1
	if cX == 0 {
		goto W
	}
	e = a8
X:
	cZ = m.G1
	ba = 0
	if base.B2i32(cZ == ba)|base.B2i32(d == ba) != 0 {
		goto Y
	}
	c = S
Z:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(d == 1) != 0 {
		goto aa
	}
	ab = R
ab:
	dK = m.G1
	if dK == 0 {
		goto ac
	}
	ac = ab
	u = A
ad:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(d == 2) != 0 {
		goto ae
	}
	ad = ac
af:
	dO = m.G1
	if dO == 0 {
		goto ag
	}
	ae = ad
ah:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(d == 3) != 0 {
		goto ai
	}
	bw = ae
aj:
	dS = m.G1
	if dS == 0 {
		goto ak
	}
	af = bw
	p = u
al:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(d == 4) != 0 {
		goto am
	}
	ag = af
an:
	dW = m.G1
	if dW == 0 {
		goto ao
	}
	aI = ag
	aJ = p
ap:
	dZ = m.G1
	if dZ == 0 {
		goto aq
	}
	ah = c
ar:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(d == 5) != 0 {
		goto as
	}
at:
	d3 = m.G1
	if d3 == 0 {
		goto au
	}
	aK = aI
	by = ah
	aL = aJ
av:
	d4 = m.G1
	if d4 == 0 {
		goto aw
	}
	ai = by
ax:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(d == 6) != 0 {
		goto ay
	}
az:
	d8 = m.G1
	if d8 == 0 {
		goto aA
	}
	aM = aK
	bz = ai
	aN = aL
aB:
	d9 = m.G1
	if d9 == 0 {
		goto aC
	}
	aj = bz
aD:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(d == 7) != 0 {
		goto aE
	}
aF:
	ed = m.G1
	if ed == 0 {
		goto aG
	}
	aO = aM
	aP = aj
	aQ = aN
g:
	ee = m.G1
	if ee == 0 {
		goto aH
	}
	aR = aP
aI:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(d == 8) != 0 {
		goto aJ
	}
aK:
	ei = m.G1
	if ei == 0 {
		goto aL
	}
h:
	es = m.G1
	if es == 1 {
		ak = O
		al = P
		am = Q
		an = y
		ao = z
		ap = 2
		goto c
	}
	goto I
S:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 28
	cI = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(o)))
	cK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cN = *(*int32)(unsafe.Add(a, uint32(o)+24))
	cO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(o)+16))
	R = cP
	S = cJ
	a8 = cM
	t = cL
	A = cN
	B = cK
	au = cO
	goto T
a:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = j
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = i
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 28
	goto h
U:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	d = cW
	goto V
W:
	cY = m.G0
	a9 = cY - 16
	m.G0 = a9
	e = a9
	goto X
Y:
	m.StepsLeft = b - 1
	c0 = Fn3686(m, S)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		g = R
		h = S
		i = A
		j = 0
		goto a
	}
	c = c0
	goto Z
aa:
	T = 0
	c3 = m.G1
	if c3 == 2 {
		goto aM
	}
	av = c
	bb = T
	bc = T
	bd = T
aN:
	dc = m.G1
	if dc == 2 {
		goto aO
	}
	aw = T
aP:
	dj = m.G1
	if dj == 0 {
		goto aQ
	}
	ax = bb
	ay = bd
aR:
	dl = m.G1
	if ay != 0 {
		goto aS
	}
	be = 1
aT:
	if be == 0 {
		Z = ax
		goto d
	}
	az = av
	bf = ax
	bg = bc
	bh = ay
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = m.G1
	if dm == 0 {
		goto aV
	}
	D = az
	V = bf
	aB = bg
	W = bh
aW:
	dn = m.G1
	if dn == 0 {
		goto aX
	}
aY:
	do = m.G1
	bj = 0
	if base.B2i32(do == bj)|base.B2i32(aw == bj) != 0 {
		goto aZ
	}
a0:
	dq = m.G1
	if dq == 0 {
		goto a1
	}
a2:
	dr = m.G1
	if dr == 0 {
		goto a3
	}
	aC = V
	X = aB
	aD = W
a4:
	ds = m.G1
	if ds == 0 {
		goto a5
	}
	aF = aC
a6:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(aw == 1) != 0 {
		goto a7
	}
a8:
	dv = m.G1
	if dv == 0 {
		goto a9
	}
	bn = aF
ba:
	dw = m.G1
	if dw == 0 {
		goto bb
	}
	bq = bn
bc:
	Z = bq
d:
	dz = m.G1
	if dz == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bv = 1
	dJ = m.G1
	if dJ == bv {
		g = R
		h = c
		i = A
		j = bv
		goto a
	}
	ab = E
	goto ab
aM:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 16
	c7 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(U)))
	c9 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	da = *(*int32)(unsafe.Add(a, uint32(U)+8))
	db = *(*int32)(unsafe.Add(a, uint32(U)+12))
	av = c8
	bb = c9
	bc = db
	bd = da
	goto aN
i:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = bu
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = D
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bs
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 16
	E = 0
	goto b
aO:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	aw = di
	goto aP
aQ:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(av+8))))
	ax = 1
	ay = dk & 128
	goto aR
aS:
	be = dl
	goto aT
aV:
	bi = 0
	C = *(*int32)(unsafe.Add(a, uint32(az+12)))
	if C == 2 {
		Z = bi
		goto d
	}
	if C == 0 {
		goto be
	}
	if C&3 != 0 {
		goto bf
	}
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	if aA&2048 != 0 {
		goto bg
	}
	D = C
	V = bi
	aB = aA
	W = aA&31 - 5
	goto aW
be:
	E = 1
	goto b
bf:
	E = 1
	goto b
bg:
	E = 1
	goto b
aX:
	switch W {
	case 0:
		Z = V
		goto d
	default:
	case 7:
		goto a2
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn2372(m, D, 16819401)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		br = V
		bs = aB
		bt = W
		bu = 0
		goto i
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	bk = *(*int32)(unsafe.Add(a, uint32(D+16)))
	bl = bk & -2
	aC = bl
	X = bk
	aD = bl
	goto a4
a5:
	Y = aC
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 17892528 {
		bn = Y
		goto ba
	}
	aE = *(*int32)(unsafe.Add(a, uint32(Y+52)))
	if aE != 0 {
		Y = aE
		goto bh
	}
	aF = aE
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn2371(m, aD, 17892528)
	a = m.M
	b = m.StepsLeft
	bm = 1
	du = m.G1
	if du == bm {
		br = aF
		bs = X
		bt = aD
		bu = bm
		goto i
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	bo = D + 20
	aG = 1
	if X&aG == 0 {
		goto bi
	}
	aH = bo
bj:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aH+8))))
	dy = base.B2i32(bp&128 == 0)
	if bp&128 == 0 {
		az = aH
		bf = aG
		bg = X
		bh = dy
		goto aU
	}
	bq = aG
	goto bc
bi:
	dx = *(*int32)(unsafe.Add(a, uint32(bo)))
	aH = dx
	goto bj
bd:
	E = Z
	goto b
ac:
	if ab != 0 {
		aI = ab
		aJ = A
		goto ap
	}
	ac = e + 12
	u = e + 8
	goto ad
ae:
	m.StepsLeft = b - 1
	dM = Fn3677(m, c, ac, u)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		g = ac
		h = c
		i = u
		j = 2
		goto a
	}
	ad = dM
	goto af
ag:
	if ad == 0 {
		aK = ad
		by = c
		aL = u
		goto av
	}
	ae = e + 4
	goto ah
ai:
	m.StepsLeft = b - 1
	dQ = Fn3677(m, c, ae, e)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		g = ae
		h = c
		i = u
		j = 3
		goto a
	}
	bw = dQ
	goto aj
ak:
	af = e + 12
	p = e + 8
	goto al
am:
	m.StepsLeft = b - 1
	dU = Fn3677(m, c, af, p)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		g = af
		h = c
		i = p
		j = 4
		goto a
	}
	ag = dU
	goto an
ao:
	if ag == 0 {
		aM = ag
		bz = c
		aN = p
		goto aB
	}
	F = t + B
	if uint32(F) < uint32(B) {
		aO = F
		aP = c
		aQ = p
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dX = base.B2i32(uint32(bx) < uint32(F))
	if uint32(bx) < uint32(F) {
		aO = F
		aP = dX
		aQ = p
		goto g
	}
	if t == 0 {
		goto j
	}
	if t == 0 {
		goto j
	}
	dY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	base.MemoryFill(m, B+dY, au, t)
j:
	m.G0 = e + 16
	goto h
aq:
	d0 = *(*int32)(unsafe.Add(a, _consts[51]))
	ah = d0
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2345(m, ah, 16949865, 0)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		g = aI
		h = ah
		i = aJ
		j = 5
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	d5 = *(*int32)(unsafe.Add(a, _consts[52]))
	ai = d5
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn2345(m, ai, 16950161, 0)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		g = aK
		h = ai
		i = aL
		j = 6
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	ea = *(*int32)(unsafe.Add(a, _consts[52]))
	aj = ea
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn2345(m, aj, 16950256, 0)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		g = aM
		h = aj
		i = aN
		j = 7
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	ef = *(*int32)(unsafe.Add(a, _consts[6]))
	aR = ef
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn2345(m, aR, 16949339, 0)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		g = aO
		h = aR
		i = aQ
		j = 8
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.G0 = n + 16
	m.StepsLeft = b
	return v
u:
	bE = 3
	m.StepsLeft = b - 1
	Fn6954(m, aS, 0, bE)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		ak = aS
		al = bA
		am = bB
		an = bC
		ao = bD
		ap = bE
		goto c
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	cq = *(*int32)(unsafe.Add(a, _consts[4]))
	L = i
	H = cq
	goto b
aq:
	cr = *(*int32)(unsafe.Add(a, _consts[53]))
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
	cJ = Fn1941(m, V)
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
	df = Fn1941(m, X)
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
	Fn3964(m, G, o, I, j, E, D, q, p)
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
	dX = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	dY = Fn1915(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = dY
	aF = dX
	goto aP
aQ:
	m.StepsLeft = b - 1
	d0 = Fn5906(m, aF, af, aC, aE)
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
	ef = Fn5880(m, ah)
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
	el = Fn3770(m, G, ai, aj, ak, bE, al)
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
	et = Fn3770(m, G, ar, as, 43, 2, c)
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
	eA = Fn3770(m, G, aT, aU, 41, bT, aS)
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
func Fn3881(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bq, br, bs, bt, bu, f, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, O, i, P, al, am, an, ao, ap, aq, ar, as, at int32
	var au, bI, bJ, bK, bL, bM, bN, bO, s, bP, bQ, n, av, bR, aw, bS int32
	var ax, ay, Q, c, j, k, bT, az, R, aA, w, S, x, l, t, bU int32
	var bV, T, bW, u, aB, bX, bY, aC, y, z, U, bZ, aD, b0, b1, d int32
	var b2, b3, aE, aF, aG, V, aH, b4, aI, aJ, b5, b6, aK, W, A, X int32
	var Y, b7, b8, aL, b9, e, ca, cb, aM, Z, aN, cc, cd, aO, aP, aQ int32
	var aR, aS, aT, o, B, ce, aU, C, v, cf, cg, ch, aV, D, ci, cj int32
	var ck, p, cl, aa, aW, aX, aY, ab, aZ, a0, a1, ac, a2, q, cm, a3 int32
	var a4, cn, a5, co, cp, a6, a7, a8, cq, a9, E, ad, F, cr, ba, cs int32
	var bb, ct, cu, cv, cw, bc, r, cx, ae, cy, af, bd, cz, be, bf, bg int32
	var bh, bi, cA, ag, ah, ai, aj, ak, cB, bj, bk, cC, cD, bl, bm, bn int32
	var cE, cF, cG, G, H, I, J, K, L, N, cH, cI, cJ, cK, cL, cM int32
	var g, cN, cO, cP int32
	var bo, bp int64
	_ = ct
	h = 0
	bq = m.G1
	if bq == 2 {
		goto e
	}
	O = l0
	i = l1
	P = l2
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
	s = h
h:
	bP = m.G1
	if bP == 0 {
		goto i
	}
	ay = al
	Q = am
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
	R = ay
	aA = Q
	w = ao
	S = ap
	x = aq
	l = az
	t = au
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = m.G1
	if bU == 0 {
		goto n
	}
	T = aA
o:
	bW = m.G1
	if bW == 0 {
		goto p
	}
	y = R
	z = T
	U = S
q:
	bZ = m.G1
	aD = 0
	if base.B2i32(bZ == aD)|base.B2i32(s == aD) != 0 {
		goto r
	}
	d = w
s:
	b2 = m.G1
	if b2 == 0 {
		goto t
	}
	W = y
	A = z
	X = U
	Y = x
u:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(s == 1) != 0 {
		goto v
	}
	e = Y
w:
	ca = m.G1
	if ca == 0 {
		goto x
	}
	aP = W
	aQ = A
	aR = X
y:
	aS = aP
	aT = aQ
	o = aR
	B = t
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = m.G1
	if ce == 0 {
		goto A
	}
	C = aS
	v = aT
B:
	cf = m.G1
	if cf == 0 {
		goto C
	}
	D = C
D:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(s == 2) != 0 {
		goto E
	}
	p = B
F:
	cl = m.G1
	if cl == 0 {
		goto G
	}
	a0 = D
	a1 = v
H:
	ac = a0
	a2 = a1
	q = p
I:
	cm = m.G1
	if cm == 0 {
		goto J
	}
	a5 = a2
K:
	co = m.G1
	if co == 0 {
		goto L
	}
	E = ac
	ad = a5
	F = o
M:
	cr = m.G1
	if E != 0 {
		goto N
	}
	ba = 1
O:
	if ba != 0 {
		goto P
	}
	r = d
Q:
	cx = m.G1
	if cx == 0 {
		goto R
	}
	be = E
	bf = r
	bg = F
	bh = e
	bi = q
S:
	cA = m.G1
	if cA|P == 0 {
		goto c
	}
	ag = be
	ah = bf
	ai = bg
	aj = bh
	ak = bi
d:
	cB = m.G1
	if cB == 0 {
		goto T
	}
c:
	cC = m.G1
	if cC == 0 {
		goto U
	}
b:
	cG = m.G1
	if cG == 0 {
		goto V
	}
W:
	m.StepsLeft = b
	return
e:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 52
	bu = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	by = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+48))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = bv
	i = bH
	P = bw
	al = bx
	am = by
	an = bz
	ao = bA
	ap = bB
	aq = bC
	ar = bD
	as = bE
	at = bF
	au = bG
	goto f
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = N
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = L
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 52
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
	s = bO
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
	ay = ax
	Q = aw
	c = n
	j = av
	k = bS
	goto j
k:
	if k != 0 {
		az = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = k
	goto b
n:
	bV = *(*int32)(unsafe.Add(a, uint32(l+8)))
	T = base.B2i32(bV == 0)
	goto o
p:
	if T != 0 {
		be = R
		bf = w
		bg = S
		bh = x
		bi = t
		goto S
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	bX = base.B2i32(aB&16 == u)
	if aB&16 == u {
		goto X
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = bY
Y:
	y = aC + 44
	z = u
	U = bX
	goto q
X:
	aC = u
	goto Y
r:
	m.StepsLeft = b - 1
	b0 = Fn3771(m, y, 36)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		G = y
		H = z
		I = w
		J = U
		K = x
		L = t
		N = 0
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
	bo = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d+24))) = bo
	V = 16
	*(*int64)(unsafe.Add(a, uint32(d+V))) = bo
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aF
	aH = d + 32
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	aI = b4 & 192
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	b5 = base.B2i32(aJ&V == 0)
	if aJ&V == 0 {
		goto Z
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(j)))
	aK = b6
aa:
	W = b5
	A = aK + 44
	X = aI
	Y = aG
	goto u
Z:
	aK = z
	goto aa
v:
	m.StepsLeft = b - 1
	b8 = Fn3771(m, A, 36)
	a = m.M
	b = m.StepsLeft
	aL = 1
	b9 = m.G1
	if b9 == aL {
		G = W
		H = A
		I = d
		J = X
		K = Y
		L = t
		N = aL
		goto a
	}
	e = b8
	goto w
x:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	aM = cb + 68
	Z = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = Z + 1
	aN = e + 32
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	cd = cc & 192
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(cd)
	bp = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+24))) = bp
	*(*int64)(unsafe.Add(a, uint32(e+16))) = bp
	aO = e + 12
	*(*int32)(unsafe.Add(a, uint32(aO))) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	aP = aO
	aQ = Z
	aR = k
	goto y
A:
	aU = *(*int32)(unsafe.Add(a, uint32(o+8)))
	C = base.B2i32(aU == 0)
	v = aU
	goto B
C:
	if C != 0 {
		ac = C
		a2 = v
		q = B
		goto I
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if cg&16 != 0 {
		goto ab
	}
	aV = 0
ac:
	D = aV + 44
	goto D
ab:
	ch = *(*int32)(unsafe.Add(a, uint32(j)))
	aV = ch
	goto ac
E:
	m.StepsLeft = b - 1
	cj = Fn3771(m, D, 12)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		G = D
		H = v
		I = d
		J = o
		K = e
		L = B
		N = 2
		goto a
	}
	p = cj
	goto F
G:
	aa = v
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = aa + 8
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX != 0 {
		aa = aX
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 0
	aY = 4
	ab = aa + aY
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(p+aY))) = aZ
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	*(*int32)(unsafe.Add(a, uint32(aW))) = p
	*(*int32)(unsafe.Add(a, uint32(ab))) = d
	a0 = aZ
	a1 = ab
	goto H
J:
	a3 = base.B2i32(o == l)
	if a3 != 0 {
		a5 = a3
		goto K
	}
	a4 = o + 4
	cn = *(*int32)(unsafe.Add(a, uint32(a4)))
	aS = ac
	aT = a4
	o = cn
	B = q
	goto z
L:
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	a6 = d + 8
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	a8 = 4
	*(*int32)(unsafe.Add(a, uint32(a7+a8))) = d
	cq = *(*int32)(unsafe.Add(a, uint32(l+a8)))
	*(*int32)(unsafe.Add(a, uint32(cp+36))) = cq
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	E = base.B2i32(a9 == 0)
	ad = a9
	F = a6
	goto M
N:
	ba = cr
	goto O
P:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(s == 3) != 0 {
		goto ae
	}
af:
	cv = m.G1
	if cv != 0 {
		goto ag
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bc = cw
ah:
	r = bc
	goto Q
ae:
	bb = 1
	m.StepsLeft = b - 1
	ct = Fn3774(m, i, c, ad, bb)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == bb {
		G = E
		H = ad
		I = d
		J = F
		K = e
		L = q
		N = 3
		goto a
	}
	goto af
ag:
	bc = d
	goto ah
R:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = e
	*(*int32)(unsafe.Add(a, uint32(e+8))) = r
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = base.B2i32(ae == 0)
	if ae == 0 {
		ag = cy
		ah = r
		ai = F
		aj = e
		ak = q
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bd = af + 4
	*(*int32)(unsafe.Add(a, uint32(bd))) = ae
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(cz+8))) = af
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	ag = af
	ah = r
	ai = bd
	aj = e
	ak = q
	goto d
T:
	bj = l + 4
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if bk != 0 {
		R = ag
		aA = bj
		w = ah
		S = ai
		x = aj
		l = bk
		t = ak
		goto m
	}
	goto c
U:
	cD = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(cD+36))) = k
	bl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bl == 0 {
		goto b
	}
	bm = O + 12
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn+4))) = bl
	cE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(bm))) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(cF+8))) = bn
	goto b
V:
	m.G0 = c + 32
	goto W
}
func Fn3952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	b0 = Fn3771(m, y, 36)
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
	b8 = Fn3771(m, z, 36)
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
	ci = Fn3771(m, C, 12)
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
	Fn3797(m, i, ac, c, ba, O)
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
func Fn3968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	bs = Fn3767(m, i, o, p, 18, ah, ah)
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
	Fn3797(m, i, x, y, 0, c)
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
	bA = Fn3770(m, i, o, p, 56, aI, P)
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
	bE = Fn3770(m, i, o, p, 64, aK, Q)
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
	Fn3972(m, i, c, x, y, E)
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
	bM = Fn3770(m, i, o, p, 64, aM, R)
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
	bR = Fn3770(m, i, o, p, 15, aR, h)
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
func Fn4011(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, bo, bp, bq, br, bs, t, bt, bu, bv, bw, bx, e, au, av, aw int32
	var ax, by, bz, bA, bB, bC, bD, bE, f, bF, bG, ay, az, bH, i, aA int32
	var bI, aB, T, aC, aD, U, aE, A, bJ, V, B, aF, j, u, bK, k int32
	var W, bL, aG, bM, X, C, l, D, bN, bO, E, bP, aH, aI, bQ, bR int32
	var bS, bT, bU, F, bV, bW, bX, bY, Y, G, H, aJ, bZ, b0, b1, b2 int32
	var b3, b4, b5, Z, b6, b7, aK, v, b8, aL, b9, ca, aa, cb, ab, cc int32
	var ac, cd, ce, aM, cf, aN, aO, cg, ch, ci, cj, ck, cl, I, cm, cn int32
	var co, aP, cp, aQ, ad, g, cq, aR, cr, cs, ct, cu, cv, ae, cw, cx int32
	var cy, J, K, aS, cz, cA, cB, cC, cD, cE, cF, aT, cG, cH, L, cI int32
	var cJ, N, cK, aU, cL, cM, af, cN, aV, cO, cP, cQ, cR, cS, cT, cU int32
	var ag, cV, cW, cX, aW, aX, cY, w, cZ, O, c0, c1, c2, c3, c4, c5 int32
	var P, c6, c7, c8, c9, Q, ah, ai, aj, da, db, dc, dd, de, df, dg int32
	var dh, aY, aZ, di, dj, a0, dk, dl, dm, dn, do, dp, dq, R, dr, ds int32
	var dt, a1, du, ak, dv, dw, dx, dy, dz, dA, dB, dC, al, dD, dE, dF int32
	var dG, dH, dI, dJ, dK, a2, dL, dM, dN, dO, dP, dQ, dR, a3, dS, dT int32
	var dU, dV, dW, dX, dY, n, am, a4, an, dZ, d0, x, d1, d2, d3, d4 int32
	var d5, d6, ao, d7, d8, d9, h, a5, a6, ea, eb, ec, ed, ee, ef, eg int32
	var a7, eh, c, a8, a9, ba, bb, y, ei, bc, bd, ap, ej, be, bf, ek int32
	var bg, bh, el, aq, em, bi, S, ar, en, bj, eo, ep, eq, er, es, et int32
	var eu, ev, as, ew, ex, ey, ez, eA, eB, bk, eC, bl, at, bm, bn, eD int32
	var eE, eF, o, p, q, r, s, eG, eH, eI, eJ, eK, eL, z, eM, eN int32
	var eO int32
	var eP int64
	d = 0
	bo = m.G1
	if bo == 2 {
		goto i
	}
	e = l0
	au = d
	av = d
	aw = d
	ax = d
j:
	by = m.G1
	if by == 2 {
		goto k
	}
	f = d
l:
	bF = m.G1
	if bF == 0 {
		goto m
	}
	V = au
	B = av
	aF = d
	j = aw
	u = ax
n:
	bK = m.G1
	if bK == 0 {
		goto o
	}
	C = e
	l = V
	D = B
p:
	bN = m.G1
	if bN == 0 {
		goto q
	}
	E = C
r:
	bP = m.G1
	aH = 0
	if base.B2i32(bP == aH)|base.B2i32(f == aH) != 0 {
		goto s
	}
	aQ = j
t:
	ad = E
	g = aQ
u:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	w = D
w:
	cZ = m.G1
	if cZ != 0 {
		goto x
	}
	O = u + 12
y:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	ak = O
A:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	dY = m.G1
	if dY == 0 {
		goto D
	}
	n = ak
	am = l
	a4 = w
	an = g
E:
	dZ = m.G1
	if dZ == 0 {
		goto F
	}
	x = a4
G:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
I:
	eA = m.G1
	eB = m.G1
	if eB != 0 {
		goto J
	}
	bk = 0
	*(*uint16)(unsafe.Add(a, uint32(n+12))) = uint16(bk)
	eC = *(*int32)(unsafe.Add(a, _consts[54]))
	bl = eC & 20351
	at = bl
	bm = base.B2i32(bl == bk)
K:
	if bm != 0 {
		goto L
	}
	bn = 1
M:
	if bn != 0 {
		goto N
	}
O:
	eF = m.G1
	if eF == 0 {
		goto P
	}
Q:
	m.StepsLeft = b
	return
i:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 20
	bs = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	bu = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(t)+8))
	e = bt
	au = bu
	av = bx
	aw = bv
	ax = bw
	goto j
b:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = s
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(z))) = o
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = u
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 20
	m.StepsLeft = b
	return
k:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	f = bE
	goto l
m:
	bG = m.G0
	ay = bG - 16
	m.G0 = ay
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if az&1048576 != 0 {
		goto R
	}
	i = 0
S:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = az & -1048577
	bI = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(i+40)))
	if aB != 0 {
		goto T
	}
U:
	aD = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if aD != 0 {
		goto V
	}
W:
	A = *(*int32)(unsafe.Add(a, uint32(i+104)))
	if A != 0 {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	Fn2967(m, i)
	a = m.M
	b = m.StepsLeft
	V = A
	B = base.B2i32(aA&-3 == 0)
	aF = bI
	j = aA
	u = ay
	goto n
R:
	bH = *(*int32)(unsafe.Add(a, uint32(e+8)))
	i = bH
	goto S
T:
	T = aB
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	m.StepsLeft = b - 1
	Fn2967(m, T)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		T = aC
		goto Z
	}
	goto U
V:
	U = aD
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(U)))
	m.StepsLeft = b - 1
	Fn2967(m, U)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		U = aE
		goto aa
	}
	goto W
X:
	bJ = *(*int32)(unsafe.Add(a, uint32(A+12)))
	m.StepsLeft = b - 1
	Fn2893(m, bJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2893(m, A)
	a = m.M
	b = m.StepsLeft
	goto Y
o:
	if B != 0 {
		n = e
		am = V
		a4 = B
		an = j
		goto E
	}
	k = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if k == 0 {
		goto d
	}
	if k&3 != 0 {
		goto d
	}
	if W&31 == 5 {
		X = k
		goto ab
	}
d:
	if W&8192 != 0 {
		goto ac
	}
	bL = *(*int32)(unsafe.Add(a, uint32(k+20)))
	aG = bL
ad:
	bM = *(*int32)(unsafe.Add(a, uint32(aG)))
	X = bM
ab:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = X
	C = base.B2i32(j != 6)
	l = X
	D = W
	goto p
ac:
	aG = k + 12
	goto ad
q:
	if C != 0 {
		ad = C
		g = j
		goto u
	}
	bO = *(*int32)(unsafe.Add(a, _consts[55]))
	E = bO
	goto r
s:
	aI = 0
	bQ = m.G1
	if bQ == 2 {
		goto ae
	}
	Y = E
	G = 16814664
	H = 13
	aJ = aI
af:
	bZ = m.G1
	if bZ == 2 {
		goto ag
	}
	Z = aI
ah:
	b6 = m.G1
	if b6 == 0 {
		goto ai
	}
	v = aJ
aj:
	b8 = m.G1
	aL = 0
	if base.B2i32(b8 == aL)|base.B2i32(Z == aL) != 0 {
		goto ak
	}
	aa = G
al:
	cb = m.G1
	if cb == 0 {
		goto am
	}
	ab = aa
an:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(Z == 1) != 0 {
		goto ao
	}
	aM = H
ap:
	cf = m.G1
	if cf == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cp = m.G1
	if cp == 1 {
		o = E
		p = l
		q = D
		r = j
		s = 0
		goto b
	}
	aQ = aP
	goto t
ae:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 16
	bU = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(F)))
	bW = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Y = bV
	G = bY
	H = bW
	aJ = bX
	goto af
f:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aO
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(I))) = Y
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = v
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 16
	aP = 0
	goto e
ag:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	Z = b5
	goto ah
ai:
	b7 = m.G0
	aK = b7 - 16
	m.G0 = aK
	v = aK
	goto aj
ak:
	m.StepsLeft = b - 1
	b9 = Fn5897(m, G, H)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		aN = G
		aO = 0
		goto f
	}
	aa = b9
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aa
	ab = v + 12
	goto an
ao:
	ac = 1
	m.StepsLeft = b - 1
	cd = Fn4440(m, ac, ab, Y)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == ac {
		aN = ab
		aO = ac
		goto f
	}
	aM = cd
	goto ap
aq:
	m.G0 = v + 16
	aP = aM
	goto e
v:
	aR = 0
	cr = m.G1
	if cr == 2 {
		goto ar
	}
	J = 18651920
	K = 16871409
	aS = aR
as:
	cz = m.G1
	if cz == 2 {
		goto at
	}
	aT = aR
au:
	cG = m.G1
	if cG == 0 {
		goto av
	}
	L = aS
aw:
	cI = m.G1
	if cI == 0 {
		goto ax
	}
	N = L
ay:
	cK = m.G1
	aU = 0
	if base.B2i32(cK == aU)|base.B2i32(aT == aU) != 0 {
		goto az
	}
	af = N
aA:
	cN = m.G1
	if cN == 0 {
		goto aB
	}
aC:
	aV = af
aD:
	cO = m.G1
	if cO == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aX = 1
	cY = m.G1
	if cY == aX {
		o = ad
		p = l
		q = D
		r = g
		s = aX
		goto b
	}
	w = aW
	goto w
ar:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 12
	cv = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(ae)))
	cx = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	J = cw
	K = cx
	aS = cy
	goto as
aF:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = J
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = N
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 12
	aW = 0
	goto g
at:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aT = cF
	goto au
av:
	cH = *(*int32)(unsafe.Add(a, uint32(J)))
	L = cH
	goto aw
ax:
	if L != 0 {
		aV = L
		goto aD
	}
	m.StepsLeft = b - 1
	cJ = Fn8202(m, K)
	a = m.M
	b = m.StepsLeft
	N = cJ
	goto ay
az:
	m.StepsLeft = b - 1
	cL = Fn6292(m, K, N)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto aF
	}
	af = cL
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(J))) = af
	goto aC
aE:
	aW = aV
	goto g
x:
	O = ad
	goto y
z:
	c1 = m.G1
	if c1 == 2 {
		goto aG
	}
	Q = g
	ah = w
	ai = 1
	aj = O
aH:
	da = m.G1
	db = m.G1
	if db == 2 {
		goto aI
	}
	aY = 0
aJ:
	if base.B2i32(da == 0)|base.B2i32(aY == 0) != 0 {
		goto aK
	}
	a0 = Q
aL:
	dk = m.G1
	if dk == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	du = m.G1
	if du == 1 {
		o = O
		p = l
		q = w
		r = g
		s = 2
		goto b
	}
	ak = a1
	goto A
aG:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 16
	c5 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(P)))
	c7 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = c6
	ah = c7
	ai = c8
	aj = c9
	goto aH
aN:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aj
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 16
	a1 = 0
	goto h
aI:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	aY = dh
	goto aJ
aK:
	aZ = 1
	m.StepsLeft = b - 1
	di = Fn7002(m, Q, ah, ai, aj, aZ)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == aZ {
		goto aN
	}
	a0 = di
	goto aL
aM:
	a1 = a0
	goto h
B:
	dw = m.G1
	if dw == 2 {
		goto aO
	}
	al = g
aP:
	dD = m.G1
	dE = m.G1
	if dE == 2 {
		goto aQ
	}
	a2 = 0
aR:
	if base.B2i32(dD == 0)|base.B2i32(a2 == 0) != 0 {
		goto aS
	}
aT:
	dM = m.G1
	if dM == 0 {
		goto aU
	}
aV:
	dX = m.G1
	if dX == 1 {
		o = ak
		p = l
		q = w
		r = g
		s = 3
		goto b
	}
	goto C
aO:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	al = dC
	goto aP
aW:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = 0
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + a3
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = al
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + a3
	goto aV
aQ:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	a2 = dK
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn2486(m, al, 6, 10)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		goto aW
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	d0 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	x = d0
	goto G
H:
	d2 = m.G1
	if d2 == 2 {
		goto aX
	}
	h = x
	a5 = 0
	a6 = d
aY:
	ea = m.G1
	if ea == 2 {
		goto aZ
	}
	a7 = d
a0:
	eh = m.G1
	if eh == 0 {
		goto a1
	}
	S = a5
	ar = a6
a2:
	en = m.G1
	bj = 0
	if base.B2i32(en == bj)|base.B2i32(a7 == bj) != 0 {
		goto a3
	}
a4:
	ep = m.G1
	if ep == 0 {
		goto a5
	}
a:
	ez = m.G1
	if ez == 1 {
		o = n
		p = am
		q = x
		r = an
		s = 4
		goto b
	}
	goto I
aX:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 12
	d6 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	d8 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	h = d7
	a5 = d8
	a6 = d9
	goto aY
a6:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = 0
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(as))) = h
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ar
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 12
	goto a
aZ:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	a7 = eg
	goto a0
a1:
	eP = *(*int64)(unsafe.Add(a, uint32(h+16)))
	c = base.I32_wrap_i64(eP)
	if c&1 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if 255 < uint32(a8) {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 255 < uint32(a9) {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if 255 < uint32(ba) {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if 255 < uint32(bb) {
		goto a
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if y&64 != 0 {
		goto a7
	}
a8:
	bc = c + 24
	bd = y & 48
	if bd == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 255 < uint32(ap) {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if 127 < uint32(ej) {
		goto a
	}
	be = y & 32
	bf = ba + (a8 + a9) + int32(uint32(y)>>2)&1
	if y&16 != 0 {
		goto a9
	}
	bg = 0
	if be == bg {
		goto c
	}
	bh = bg
ba:
	el = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if el != bf+bh {
		goto a
	}
c:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(h+17))) = aq
	em = 1
	*(*uint8)(unsafe.Add(a, uint32(h+16))) = uint8(em)
	*(*int32)(unsafe.Add(a, uint32(h+20))) = aq
	if bd != 0 {
		goto bb
	}
	bi = aq
bc:
	S = c
	ar = bi
	goto a2
a7:
	ei = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if ei != bb-1 {
		goto a
	}
	goto a8
a9:
	ek = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if ek != bf+ap {
		goto a
	}
	if be == 0 {
		goto c
	}
	bh = ap + 1
	goto ba
bb:
	bi = bc
	goto bc
a3:
	m.StepsLeft = b - 1
	Fn3998(m, h, S, ar)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		goto a6
	}
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn2967(m, S)
	a = m.M
	b = m.StepsLeft
	goto a
J:
	at = am
	bm = x
	goto K
L:
	bn = eA
	goto M
N:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(f == 5) != 0 {
		goto bd
	}
be:
	goto O
bd:
	m.StepsLeft = b - 1
	Fn4005(m, n, at)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		o = n
		p = at
		q = x
		r = an
		s = 5
		goto b
	}
	goto be
P:
	m.G0 = u + 16
	goto Q
}
func Fn4016(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, X, Y, Z, aa, ab, r, ac, ad, ae, af, c, h, i, F, ag int32
	var ah, ai, aj, ak, al, am, j, an, d, ao, ap, G, H, s, A, e int32
	var aq, t, B, C, ar, I, as, at, J, au, K, av, L, N, O, aw int32
	var k, l, f, ax, P, ay, Q, az, aA, aB, R, D, aC, S, aD, g int32
	var n, o, p, aE, aF, aG, T, U, V, W, aH, aI, E, aJ, aK, aL int32
	var u, v, w, x, y, aM, aN, aO, aP, aQ, aR, z, aS, aT, aU int32
	q = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	c = l0
	h = q
	i = q
	F = q
d:
	ag = m.G1
	if ag == 2 {
		goto e
	}
	j = q
f:
	an = m.G1
	if an != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	s = h
	A = i
	e = d
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
	C = A
l:
	ar = m.G1
	I = 0
	if base.B2i32(ar == I)|base.B2i32(j == I) != 0 {
		goto m
	}
n:
	at = m.G1
	if at == 0 {
		goto o
	}
	J = C
p:
	au = m.G1
	if au == 0 {
		goto q
	}
	k = c
	l = s
	f = J
r:
	ax = m.G1
	if k != 0 {
		goto s
	}
	P = 1
t:
	if P != 0 {
		goto u
	}
	D = k
v:
	aC = m.G1
	if aC == 0 {
		goto w
	}
	g = D
	n = l
	o = f
	p = e
b:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
y:
	aG = m.G1
	if aG == 0 {
		goto z
	}
	T = g
	U = n
	V = o
	W = p
A:
	aH = m.G1
	if aH == 0 {
		goto B
	}
	E = T
C:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(j == 3) != 0 {
		goto D
	}
E:
	aL = m.G1
	if aL == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 16
	ab = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(r)+8))
	af = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c = ac
	h = af
	i = ad
	F = ae
	goto d
a:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = y
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(z))) = u
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = v
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 16
	m.StepsLeft = b
	return 0
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	j = am
	goto f
g:
	d = F
	goto h
i:
	if d != 0 {
		g = c
		n = h
		o = i
		p = d
		goto b
	}
	if c&3 != 0 {
		g = c
		n = h
		o = i
		p = d
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap&31 != 12 {
		g = c
		n = h
		o = i
		p = d
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16)))
	H = G & -2
	s = G
	A = H
	e = H
	goto j
k:
	t = A
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 17898740 {
		J = t
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if B != 0 {
		t = B
		goto G
	}
	C = B
	goto l
m:
	m.StepsLeft = b - 1
	Fn2371(m, e, 17898740)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		u = c
		v = s
		w = C
		x = e
		y = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	K = c + 20
	if s&1 != 0 {
		goto H
	}
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	L = av
I:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = N + 4
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	k = aw
	l = O
	f = N
	goto r
H:
	L = K
	goto I
s:
	P = ax
	goto t
u:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(j == 1) != 0 {
		goto J
	}
K:
	aA = m.G1
	if aA != 0 {
		goto L
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	R = aB
M:
	D = R
	goto v
J:
	m.StepsLeft = b - 1
	Fn3787(m, f)
	a = m.M
	b = m.StepsLeft
	Q = 1
	az = m.G1
	if az == Q {
		u = k
		v = l
		w = f
		x = e
		y = Q
		goto a
	}
	goto K
L:
	R = k
	goto M
w:
	S = *(*int32)(unsafe.Add(a, uint32(D+32)))
	aD = base.B2i32(S == 0)
	if S == 0 {
		T = aD
		U = l
		V = f
		W = e
		goto A
	}
	m.StepsLeft = b
	return f
x:
	m.StepsLeft = b - 1
	Fn2372(m, g, 16821394)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		u = g
		v = n
		w = o
		x = p
		y = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aI = *(*int32)(unsafe.Add(a, _consts[29]))
	E = aI
	goto C
D:
	m.StepsLeft = b - 1
	Fn2345(m, E, 16870579, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		u = E
		v = U
		w = V
		x = W
		y = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4080(m *base.Module, l0 int32) int32 {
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
	fm = Fn5818(m, aq, as, ar)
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
	fS = Fn4447(m, z, 5, 16845851, 3377)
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
	gD = Fn1412(m, gB, gC)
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
	gG = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn7436(m, aH)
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
	gN = *(*int32)(unsafe.Add(a, _consts[22]))
	if gN != 0 {
		bV = aI
		goto u
	}
	m.StepsLeft = b - 1
	Fn7439(m, ac+12)
	a = m.M
	b = m.StepsLeft
	ef = aI
	goto bm
bn:
	m.StepsLeft = b - 1
	gP = Fn2502(m, 2518, k, 2519, k)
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
	g7 = Fn4118(m, i, A, V, u, ad, aJ)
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
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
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
	b3 = 16825109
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
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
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
	ca = 16887276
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
func Fn4121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, dd, de, df, dg, dh, i, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var bO, d, D, ad, ae, aW, af, o, bP, dr, ds, dt, du, dv, dw, dx int32
	var f, dy, dz, ag, e, dA, dB, dC, bQ, ah, ai, n, K, dD, bR, bS int32
	var aX, dE, dF, aY, bT, dG, aZ, a0, E, aj, dH, bU, bV, dI, dJ, L int32
	var dK, bW, bX, bY, dL, dM, bZ, b0, a1, ak, a2, a3, a4, al, b1, am int32
	var an, ao, b2, b3, b4, b5, c, ap, F, N, dN, G, dO, g, a5, p int32
	var dP, q, H, dQ, b6, dR, h, dS, b7, O, b8, b9, ca, dT, cb, cc int32
	var a6, aq, a7, a8, a9, ar, cd, as, at, ce, cf, au, dU, av, aw, ba int32
	var bb, bc, ax, dV, P, bd, Q, I, R, j, ay, az, be, cg, ch, ci int32
	var S, aA, aB, aC, aD, aE, dW, dX, cj, dY, aF, dZ, d0, aG, aH, aI int32
	var bf, aJ, aK, aL, d1, bg, d2, d3, d4, bh, d5, ck, cl, cm, bi, bj int32
	var cn, co, cp, cq, d6, aM, k, cr, T, r, aN, aO, d7, aP, cs, aQ int32
	var d8, d9, bk, ct, bl, cu, cv, cw, cx, cy, cz, cA, cB, ea, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, eb, U, V, W, J, X, Y, Z int32
	var aa, ab, ac, ec, ed, ee, bm, bn, bo, aR, bp, bq, br, bs, bt, bu int32
	var ef, cM, eg, eh, ei, ej, ek, cN, el, em, bv, cO, en, eo, ep, eq int32
	var er, es, et, cP, eu, ev, aS, ew, bw, bx, ex, cQ, ey, ez, eA, eB int32
	var eC, eD, eE, eF, cR, eG, eH, eI, eJ, eK, by, bz, bA, bB, bC, bD int32
	var bE, aT, bF, bG, eL, cS, eM, eN, eO, eP, eQ, cT, eR, eS, bH, cU int32
	var eT, eU, eV, eW, eX, eY, eZ, cV, e0, e1, aU, e2, bI, bJ, e3, cW int32
	var e4, e5, e6, e7, e8, e9, fa, fb, cX, fc, fd, fe, ff, fg, cY, bK int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, fh, c7, fi, fj, fk, fl, fm, c8 int32
	var fn, fo, bL, c9, fp, fq, fr, fs, ft, fu, fv, da, fw, fx, aV, fy int32
	var bM, bN, fz, db, fA, fB, fC, fD, fE, fF, fG, fH, dc, fI, fJ, fK int32
	var fL, fM, s, t, u, v, w, x, y, z, A, B, fN, fO, fP, fQ int32
	var fR, fS, l, fT, fU, fV int32
	C = 0
	dd = m.G1
	if dd == 2 {
		goto i
	}
	bO = l0
	d = l1
	D = l2
	ad = l3
	ae = C
	aW = C
	af = C
	o = C
	bP = C
j:
	dr = m.G1
	if dr == 2 {
		goto k
	}
	f = C
l:
	dy = m.G1
	if dy == 0 {
		goto m
	}
	ag = bO
	e = bP
n:
	dA = m.G1
	if dA == 0 {
		goto o
	}
	ah = ag
	ai = D
	n = ad
	K = aW
p:
	dD = m.G1
	if dD == 0 {
		goto q
	}
	aZ = ah
	a0 = ai
	E = ae
	aj = af
r:
	dH = m.G1
	bU = 0
	if base.B2i32(dH == bU)|base.B2i32(f == bU) != 0 {
		goto s
	}
	L = K
t:
	dK = m.G1
	if dK == 0 {
		goto u
	}
	b5 = aZ
	c = a0
	ap = E
	F = L
	N = aj
v:
	dN = m.G1
	if dN != 0 {
		goto w
	}
	G = base.B2i32(n&1 == 0)
x:
	dO = m.G1
	if dO == 0 {
		goto y
	}
	S = G
	aA = n
	aB = ap
	aC = F
	aD = N
	aE = o
z:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(f == 1) != 0 {
		goto A
	}
	aF = c
B:
	dZ = m.G1
	if dZ == 0 {
		goto C
	}
	aG = S
	aH = aF
	aI = aA
	bf = aB
	aJ = aC
	aK = aD
	aL = aE
e:
	d1 = m.G1
	if d1 != 0 {
		goto D
	}
	bg = 0
E:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	bh = aH
G:
	d5 = m.G1
	if d5 == 0 {
		goto H
	}
	ck = aI
	cl = aJ
I:
	cm = aG
	bi = bh
	bj = ck
	cn = bg
	co = cl
	cp = aK
	cq = aL
J:
	d6 = m.G1
	if d6 == 0 {
		goto K
	}
L:
	aM = cm
	k = bi
	cr = bj
	T = cn
	r = co
	aN = cp
	aO = cq
M:
	d7 = m.G1
	if d7 == 0 {
		goto N
	}
	cv = aM
	cw = k
	cx = cr
	cy = T
	cz = r
	cA = aN
	cB = aO
O:
	ea = m.G1
	if ea == 0 {
		goto P
	}
Q:
	cC = cv
	cD = d
	cE = cw
	cF = cx
	cG = cy
	cH = cz
	cI = cA
	cJ = cB
	cK = f
	cL = e
R:
	eb = m.G1
	if eb == 0 {
		goto S
	}
	U = cC
	V = cD
	W = cE
	J = cF
	X = cG
	Y = cH
	Z = cI
	aa = cJ
	ab = cK
	ac = cL
b:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(ab == 3) != 0 {
		goto T
	}
U:
	ee = m.G1
	if ee == 0 {
		goto V
	}
	bm = U
	bn = V
	bo = W
	aR = J
	bp = X
	bq = Y
	br = Z
	bs = aa
	bt = ab
	bu = ac
W:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(bt == 4) != 0 {
		goto X
	}
Y:
	eK = m.G1
	if eK == 0 {
		goto Z
	}
	by = bm
	bz = bn
	bA = bo
	bB = aR
	bC = bp
	bD = bq
	bE = br
	aT = bs
	bF = bt
	bG = bu
aa:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(bF == 5) != 0 {
		goto ab
	}
ac:
	fg = m.G1
	if fg == 0 {
		goto ad
	}
	cY = by
	bK = bz
	cZ = bA
	c0 = bB
	c1 = bC
	c2 = bD
	c3 = bE
	c4 = aT
	c5 = bF
	c6 = bG
ae:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(c5 == 6) != 0 {
		goto af
	}
ag:
	fM = m.G1
	if fM == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 36
	dh = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(i)))
	dj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(i)+24))
	do = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dp = *(*int32)(unsafe.Add(a, uint32(i)+32))
	dq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bO = di
	d = dq
	D = dj
	ad = dk
	ae = dl
	aW = dm
	af = dn
	o = do
	bP = dp
	goto j
a:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = B
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = A
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 36
	m.StepsLeft = b
	return 0
k:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	f = dx
	goto l
m:
	dz = *(*int32)(unsafe.Add(a, uint32(D+4)))
	ag = base.B2i32(ad == 0)
	e = dz
	goto n
o:
	if ag != 0 {
		cv = ag
		cw = D
		cx = ad
		cy = ae
		cz = aW
		cA = af
		cB = o
		goto O
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(D+8))))
	dC = *(*int32)(unsafe.Add(a, uint32(D)))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = base.B2i32(bQ&1 == 0)
	ai = bQ
	n = dB
	K = dC
	goto p
q:
	if ah != 0 {
		b5 = ah
		c = ai
		ap = ae
		F = K
		N = af
		goto v
	}
	bR = ai >> 1
	bS = 32
	aX = *(*int32)(unsafe.Add(a, uint32(K+bS)))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+1)))
	if dE&bS != 0 {
		goto ai
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aX+20)))
	aY = dF
aj:
	bT = bR<<2 + aY
	dG = *(*int32)(unsafe.Add(a, uint32(bT)))
	aZ = bT
	a0 = aY
	E = dG
	aj = bR
	goto r
ai:
	aY = aX + 12
	goto aj
s:
	bV = 1
	m.StepsLeft = b - 1
	dI = Fn2827(m, bV, 16)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == bV {
		s = aZ
		t = d
		u = a0
		v = n
		w = E
		x = K
		y = aj
		z = o
		A = e
		B = 0
		goto a
	}
	L = dI
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(L))) = 8589934594
	bW = 0
	if n&1 == bW {
		ao = bW
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if bX < 4 {
		ao = 1
		goto f
	}
	bY = E + 16
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if dL&32 != 0 {
		goto ak
	}
	bZ = bY
al:
	b0 = bZ + bX - 3
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if ak == 0 {
		am = a1
		an = ak
		goto c
	}
	if a1 != ak {
		am = a1
		an = ak
		goto c
	}
	a2 = b0 + 1
	a3 = 16887276
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if al == 0 {
		am = a4
		an = al
		goto c
	}
	b1 = 1
	if a4 == al {
		a2 = a2 + b1
		a3 = a3 + b1
		goto am
	}
	am = a4
	an = al
c:
	ao = base.B2i32(an-am != 0)
f:
	b2 = 2
	b3 = L + 8
	*(*int32)(unsafe.Add(a, uint32(ao<<(uint(b2)%32)+b3))) = aj
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	b4 = 1
	*(*int32)(unsafe.Add(a, uint32(b3+(ao^b4)<<(uint(b2)%32)))) = e >> (uint(b4) % 32)
	m.StepsLeft = b
	return 0
ak:
	dM = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = dM
	goto al
w:
	G = b5
	goto x
y:
	if G != 0 {
		av = G
		aw = n
		ba = ap
		bb = F
		bc = N
		ax = o
		goto g
	}
	if c == 0 {
		aG = G
		aH = c
		aI = n
		bf = ap
		aJ = F
		aK = N
		aL = o
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		av = G
		aw = n
		ba = g
		bb = F
		bc = N
		ax = o
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F+32)))
	p = a5 + 12
	dP = *(*int32)(unsafe.Add(a, uint32(a5)))
	q = 0
	H = c + 8
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dP&8192 != 0 {
		goto ao
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(a5+20)))
	b6 = dQ
ap:
	dR = *(*int32)(unsafe.Add(a, uint32(H)))
	h = *(*int32)(unsafe.Add(a, uint32(b6+dR<<2)))
	dS = base.B2i32(h == 0)
	if h == 0 {
		U = p
		V = d
		W = c
		J = h
		X = g
		Y = q
		Z = H
		aa = dS
		ab = f
		ac = e
		goto b
	}
	b7 = h & 3
	if b7 != 0 {
		U = p
		V = d
		W = c
		J = h
		X = g
		Y = q
		Z = H
		aa = b7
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
	b8 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if b8 < 4 {
		P = p
		bd = h
		Q = g
		I = q
		R = O
		goto h
	}
	b9 = h + 16
	ca = base.B2i32(O&8192 == 0)
	if O&8192 == 0 {
		goto aq
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = dT
ar:
	cc = cb + b8 - 3
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if aq == 0 {
		as = a6
		at = aq
		goto d
	}
	if a6 != aq {
		as = a6
		at = aq
		goto d
	}
	a7 = cc + 1
	a8 = 16887276
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if ar == 0 {
		as = a9
		at = ar
		goto d
	}
	cd = 1
	if a9 == ar {
		a7 = a7 + cd
		a8 = a8 + cd
		goto as
	}
	as = a9
	at = ar
d:
	ce = at - as
	if ce != 0 {
		P = p
		bd = ce
		Q = g
		I = q
		R = ca
		goto h
	}
	cf = H + 4
	au = q + 1
	dU = base.B2i32(g != au)
	if g != au {
		q = au
		H = cf
		goto an
	}
	av = p
	aw = dU
	ba = g
	bb = au
	bc = cf
	ax = ca
g:
	if c == 0 {
		aG = av
		aH = c
		aI = aw
		bf = ba
		aJ = bb
		aK = bc
		aL = ax
		goto e
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	P = av
	bd = aw
	Q = dV
	I = -1
	R = ax
h:
	j = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32(Q) < uint32(j) {
		aM = P
		k = c
		cr = bd
		T = Q
		r = I
		aN = j
		aO = R
		goto M
	}
	if j == 0 {
		goto at
	}
	ay = j << 1
	if 1073741824 <= uint32(ay) {
		bm = P
		bn = d
		bo = c
		aR = ay
		bp = Q
		bq = I
		br = j
		bs = R
		bt = f
		bu = e
		goto W
	}
	az = j << 3
	be = az + 8
	if uint32(be) < uint32(az) {
		by = P
		bz = d
		bA = c
		bB = ay
		bC = be
		bD = I
		bE = j
		aT = az
		bF = f
		bG = e
		goto aa
	}
	cg = ay
	ch = be
	ci = az
au:
	S = j<<2 + 8
	aA = cg
	aB = ch
	aC = I
	aD = j
	aE = ci
	goto z
ao:
	b6 = p
	goto ap
aq:
	cb = b9
	goto ar
at:
	cg = 1
	ch = 12
	ci = R
	goto au
A:
	m.StepsLeft = b - 1
	dX = Fn2962(m, c, aB, S)
	a = m.M
	b = m.StepsLeft
	cj = 1
	dY = m.G1
	if dY == cj {
		s = S
		t = d
		u = c
		v = aA
		w = aB
		x = aC
		y = aD
		z = aE
		A = e
		B = cj
		goto a
	}
	aF = dX
	goto B
C:
	d0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	cm = S
	bi = aF
	bj = aA
	cn = d0
	co = aC
	cp = aD
	cq = aE
	goto J
D:
	bg = bf
	goto E
F:
	m.StepsLeft = b - 1
	d3 = Fn2962(m, 0, 12, 8)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		s = aG
		t = d
		u = aH
		v = aI
		w = bg
		x = aJ
		y = aK
		z = aL
		A = e
		B = 2
		goto a
	}
	bh = d3
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	ck = 1
	cl = -1
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(bi+4))) = bj
	goto L
N:
	aP = k + 8
	cs = 1
	aQ = e >> (uint(cs) % 32)
	*(*int32)(unsafe.Add(a, uint32(aP+T<<2))) = aQ
	d8 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d8 + cs
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if r < 0 {
		cC = aM
		cD = d
		cE = k
		cF = aP
		cG = T
		cH = r
		cI = aN
		cJ = aO
		cK = f
		cL = aQ
		goto R
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(k)))
	bk = d9 + (r ^ -1)
	if 1073741824 <= uint32(bk) {
		cY = aM
		bK = bk
		cZ = k
		c0 = aP
		c1 = T
		c2 = r
		c3 = aN
		c4 = aO
		c5 = f
		c6 = aQ
		goto ae
	}
	ct = 2
	bl = aP + r<<(uint(ct)%32)
	cu = bk << (uint(ct) % 32)
	if cu != 0 {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(bl))) = aQ
	m.StepsLeft = b
	return 0
av:
	base.MemoryCopy(m, bl+4, bl, cu)
	goto aw
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	goto Q
S:
	m.StepsLeft = b
	return 0
T:
	m.StepsLeft = b - 1
	Fn2348(m, J, 5)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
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
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	cM = 0
	eg = m.G1
	if eg == 2 {
		goto ax
	}
	bv = aR
	cO = cM
ay:
	en = m.G1
	if en == 2 {
		goto az
	}
	cP = cM
aA:
	eu = m.G1
	if eu == 0 {
		goto aB
	}
	bw = bv
	bx = cO
aC:
	ex = m.G1
	cQ = 0
	if base.B2i32(ex == cQ)|base.B2i32(cP == cQ) != 0 {
		goto aD
	}
aE:
	ez = m.G1
	if ez == 0 {
		goto aF
	}
aG:
	eJ = m.G1
	if eJ == 1 {
		s = bm
		t = bn
		u = bo
		v = aR
		w = bp
		x = bq
		y = br
		z = bs
		A = bu
		B = 4
		goto a
	}
	goto Y
ax:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 8
	ek = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(cN)))
	em = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	bv = el
	cO = em
	goto ay
aH:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = 0
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = bw
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = bx
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 8
	goto aG
az:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	cP = et
	goto aA
aB:
	ev = m.G0
	aS = ev - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS))) = bv
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = 4
	ew = *(*int32)(unsafe.Add(a, _consts[6]))
	bw = ew
	bx = aS
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn2345(m, bw, 16929902, bx)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		goto aH
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	cS = 0
	eM = m.G1
	if eM == 2 {
		goto aI
	}
	bH = aT
	cU = cS
aJ:
	eT = m.G1
	if eT == 2 {
		goto aK
	}
	cV = cS
aL:
	e0 = m.G1
	if e0 == 0 {
		goto aM
	}
	bI = bH
	bJ = cU
aN:
	e3 = m.G1
	cW = 0
	if base.B2i32(e3 == cW)|base.B2i32(cV == cW) != 0 {
		goto aO
	}
aP:
	e5 = m.G1
	if e5 == 0 {
		goto aQ
	}
aR:
	ff = m.G1
	if ff == 1 {
		s = by
		t = bz
		u = bA
		v = bB
		w = bC
		x = bD
		y = bE
		z = aT
		A = bG
		B = 5
		goto a
	}
	goto ac
aI:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 8
	eQ = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(cT)))
	eS = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	bH = eR
	cU = eS
	goto aJ
aS:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = 0
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = bI
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = bJ
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 8
	goto aR
aK:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	cV = eZ
	goto aL
aM:
	e1 = m.G0
	aU = e1 - 16
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU))) = bH
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = 8
	e2 = *(*int32)(unsafe.Add(a, _consts[6]))
	bI = e2
	bJ = aU
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn2345(m, bI, 16929858, bJ)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		goto aS
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	c7 = 0
	fi = m.G1
	if fi == 2 {
		goto aT
	}
	bL = 4
	c9 = c7
aU:
	fp = m.G1
	if fp == 2 {
		goto aV
	}
	da = c7
aW:
	fw = m.G1
	if fw == 0 {
		goto aX
	}
	bM = bL
	bN = c9
aY:
	fz = m.G1
	db = 0
	if base.B2i32(fz == db)|base.B2i32(da == db) != 0 {
		goto aZ
	}
a0:
	fB = m.G1
	if fB == 0 {
		goto a1
	}
a2:
	fL = m.G1
	if fL == 1 {
		s = cY
		t = bK
		u = cZ
		v = c0
		w = c1
		x = c2
		y = c3
		z = c4
		A = c6
		B = 6
		goto a
	}
	goto ag
aT:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 8
	fm = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(c8)))
	fo = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	bL = fn
	c9 = fo
	goto aU
a3:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = 0
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = bM
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = bN
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 8
	goto a2
aV:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	da = fv
	goto aW
aX:
	fx = m.G0
	aV = fx - 16
	m.G0 = aV
	*(*int32)(unsafe.Add(a, uint32(aV))) = bL
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = bK
	fy = *(*int32)(unsafe.Add(a, _consts[6]))
	bM = fy
	bN = aV
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn2345(m, bM, 16929902, bN)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		goto a3
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, cU, cV, cW, cX, cY, bH, cZ, c0, G, u, c1, c2, c3, c4, c5 int32
	var c6, c7, ah, c8, bI, c9, ai, da, bJ, H, bK, db, dc, bL, dd, de int32
	var bM, B, df, bN, dg, dh, di, dj, dk, dl, I, dm, dn, do, dp, dq int32
	var bO, d, v, bP, bQ, dr, ds, dt, du, dv, dw, dx, f, dy, bR, a1 int32
	var t, J, dz, aj, dA, bS, bT, bU, a2, dB, bV, dC, dD, a3, dE, K int32
	var dF, bW, dG, bX, dH, C, dI, dJ, dK, dL, bY, L, dM, N, dN, ak int32
	var dO, dP, dQ, w, dR, al, dS, dT, bZ, a4, b0, b1, b2, dU, a5, b3 int32
	var dV, am, b4, b5, b6, a6, an, a7, a8, dW, a9, dX, dY, dZ, d0, d1 int32
	var ba, d2, d3, d4, O, b7, b8, d5, d6, d7, d8, d9, ea, eb, b9, ec int32
	var ca, ed, ao, ap, ee, cb, bb, ef, eg, x, eh, bc, cc, ei, cd, ce int32
	var ej, ek, el, em, en, eo, bd, ep, eq, er, cf, es, be, et, bf, c int32
	var e, P, eu, ev, cg, ch, ci, cj, bg, bh, bi, Q, ew, ex, ey, j int32
	var ez, ck, bj, bk, cl, aq, eA, bl, eB, eC, eD, eE, eF, ar, eG, eH int32
	var eI, eJ, D, y, cm, cn, eK, eL, eM, eN, eO, eP, eQ, R, eR, eS int32
	var co, g, as, eT, cp, eU, cq, eV, eW, bm, eX, k, eY, S, eZ, e0 int32
	var e1, e2, cr, e3, bn, e4, T, e5, at, au, e6, e7, e8, e9, fa, av int32
	var fb, cs, fc, fd, ct, bo, fe, aw, ax, ay, az, ff, fg, fh, fi, fj int32
	var fk, aA, fl, fm, fn, cu, fo, aB, fp, bp, fq, fr, fs, ft, fu, aC int32
	var fv, fw, fx, fy, E, z, cv, cw, fz, fA, fB, fC, fD, fE, fF, U int32
	var fG, fH, cx, h, aD, fI, cy, fJ, cz, fK, fL, bq, fM, l, fN, V int32
	var fO, fP, fQ, fR, cA, fS, br, fT, W, fU, aE, aF, fV, fW, fX, fY int32
	var fZ, aG, f0, cB, f1, f2, cC, bs, f3, aH, aI, aJ, aK, f4, f5, f6 int32
	var f7, f8, f9, aL, ga, gb, gc, cD, gd, cE, bt, bu, bv, aM, ge, X int32
	var aN, Y, Z, gf, gg, aO, gh, gi, gj, aP, aa, bw, bx, gk, by, gl int32
	var gm, gn, gp, gq, aQ, gr, gs, gt, gu, F, A, cF, cG, gv, gw, gx int32
	var gy, gz, gA, gB, ab, gC, gD, cH, i, aR, gE, cI, gF, cJ, gG, gH int32
	var bz, gI, n, gJ, ac, gK, gL, gM, gN, cK, gO, bA, gP, ad, gQ, aS int32
	var aT, gR, gS, gT, gU, gV, aU, gW, cL, gX, gY, cM, bB, gZ, aV, aW int32
	var aX, aY, g0, g1, g2, g3, g4, g5, aZ, g6, g7, g8, cN, g9, cO, ha int32
	var o, p, q, r, s, hb, hc, hd, he, hf, hg, ae, hh, hi, hj, af int32
	var cP, hk, cQ, bC, a0, hl, bD, cR, hm, cS, hn, ho, bE, bF, bG, hp int32
	var hq, hr, hs, ht, hu, cT, hv, hw, hx int32
	ag = 0
	cU = m.G1
	if cU == 2 {
		goto y
	}
	G = l0
	u = l2
z:
	c1 = m.G1
	if c1 == 2 {
		goto A
	}
	ah = ag
B:
	c8 = m.G1
	if c8 != 0 {
		goto C
	}
	bI = base.B2i32(2 <= uint32(G))
D:
	c9 = m.G1
	if c9 == 0 {
		goto E
	}
	ai = G
F:
	da = m.G1
	if da != 0 {
		goto G
	}
	if ai != 0 {
		bC = ai
		a0 = u
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = bJ
	bK = base.B2i32(bJ&1 == 0)
H:
	db = m.G1
	if bK|db == 0 {
		goto I
	}
	dc = m.G1
	bL = 0
	if base.B2i32(dc == bL)|base.B2i32(ah == bL) != 0 {
		goto J
	}
	bM = H
K:
	B = bM
L:
	df = m.G1
	bN = 0
	if base.B2i32(df == bN)&base.B2i32(bN <= B) != 0 {
		bC = B
		a0 = u
		goto m
	}
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(ah == 1) != 0 {
		goto M
	}
	cQ = u
N:
	bC = B
	a0 = cQ
m:
	hl = m.G1
	if hl == 0 {
		goto O
	}
	bD = bC
	cR = a0
P:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(ah == 2) != 0 {
		goto Q
	}
R:
	ho = m.G1
	if ho == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 8
	cY = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bH)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	G = cZ
	u = c0
	goto z
f:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = bG
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = bE
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = bF
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 8
	m.StepsLeft = b
	return 0
A:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	ah = c7
	goto B
C:
	bI = 0
	goto D
E:
	if bI != 0 {
		bD = G
		cR = u
		goto P
	}
	ai = base.B2i32(G == 0)
	goto F
G:
	H = ai
	bK = l1
	goto H
I:
	B = H >> 1
	goto L
J:
	m.StepsLeft = b - 1
	dd = Fn4254(m, H)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		bE = H
		bF = u
		bG = 0
		goto f
	}
	bM = dd
	goto K
M:
	dh = m.G1
	if dh == 2 {
		goto T
	}
	bO = 0
	d = u
	v = B
	bP = ag
	bQ = ag
U:
	dr = m.G1
	if dr == 2 {
		goto V
	}
	f = ag
W:
	dy = m.G1
	if dy == 0 {
		goto X
	}
	a1 = bO
	t = bP
	J = bQ
Y:
	dz = m.G1
	if dz == 0 {
		goto Z
	}
	aj = a1
aa:
	dA = m.G1
	if dA == 0 {
		goto ab
	}
	a2 = aj
ac:
	dB = m.G1
	bV = 0
	if base.B2i32(dB == bV)|base.B2i32(f == bV) != 0 {
		goto ad
	}
	a3 = a2
ae:
	dE = m.G1
	if dE == 0 {
		L = a3
		goto g
	}
	K = a3
h:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(f == 1) != 0 {
		goto af
	}
	C = K
ag:
	dI = m.G1
	if base.B2i32(dI == 0)&(C&1) != 0 {
		goto ah
	}
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(f == 2) != 0 {
		goto ai
	}
	bY = C
aj:
	L = bY
g:
	dM = m.G1
	if dM == 0 {
		goto ak
	}
	N = L
al:
	dN = m.G1
	if dN == 0 {
		goto am
	}
	ak = v
an:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(f == 3) != 0 {
		goto ao
	}
	w = ak
ap:
	dR = m.G1
	if dR != 0 {
		goto aq
	}
	al = base.B2i32(J == 0)
ar:
	dS = m.G1
	if dS == 0 {
		goto as
	}
	a6 = al
	an = d
	a7 = w
	a8 = t
at:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(f == 4) != 0 {
		goto au
	}
	be = an
av:
	et = m.G1
	if et == 0 {
		af = be
		goto b
	}
	bf = a6
	c = be
	e = a7
	P = a8
n:
	eu = m.G1
	if eu == 0 {
		goto aw
	}
	bi = bf
	Q = P
ax:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(f == 5) != 0 {
		goto ay
	}
	j = bi
az:
	ez = m.G1
	if ez == 0 {
		goto aA
	}
	aq = Q
aB:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(f == 6) != 0 {
		goto aC
	}
	aB = e
aD:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(f == 7) != 0 {
		goto aE
	}
	cE = aq
aF:
	bt = j
	bu = c
	bv = aB
	aM = cE
o:
	ge = m.G1
	if ge == 0 {
		af = aM
		goto b
	}
	X = bt
	aN = bu
	Y = bv
	Z = aM
i:
	gf = m.G1
	if gf == 0 {
		goto aG
	}
	aO = aN
aH:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(f == 8) != 0 {
		goto aI
	}
aJ:
	gj = m.G1
	if gj == 0 {
		goto aK
	}
	aP = X
	aa = aO
	bw = Y
	bx = Z
p:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(f == 9) != 0 {
		goto aL
	}
	cO = aa
aM:
	ha = m.G1
	if ha == 0 {
		af = cO
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cP = 1
	hk = m.G1
	if hk == cP {
		bE = B
		bF = u
		bG = cP
		goto f
	}
	cQ = af
	goto N
T:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 20
	dl = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(I)))
	dn = *(*int32)(unsafe.Add(a, uint32(I)+12))
	do = *(*int32)(unsafe.Add(a, uint32(I)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bO = dq
	d = dm
	v = dp
	bP = dn
	bQ = do
	goto U
a:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = s
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = p
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = J
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 20
	af = 0
	goto b
V:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	f = dx
	goto W
X:
	bR = 1
	a1 = 4
	t = bR
	J = d & bR
	goto Y
Z:
	if J != 0 {
		L = a1
		goto g
	}
	aj = base.B2i32(d == 0)
	goto aa
ab:
	if aj != 0 {
		K = aj
		goto h
	}
	bS = d & 2
	if bS != 0 {
		K = bS
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	bU = base.B2i32(bT&31 != 10)
	if bT&31 != 10 {
		K = bU
		goto h
	}
	a2 = bU
	goto ac
ad:
	m.StepsLeft = b - 1
	dC = Fn1691(m, d)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		o = a2
		p = d
		q = v
		r = t
		s = 0
		goto a
	}
	a3 = dC
	goto ae
af:
	bW = 0
	m.StepsLeft = b - 1
	dG = Fn6978(m, d, 3121, bW, bW)
	a = m.M
	b = m.StepsLeft
	bX = 1
	dH = m.G1
	if dH == bX {
		o = K
		p = d
		q = v
		r = t
		s = bX
		goto a
	}
	C = dG
	goto ag
ah:
	L = C >> 1
	goto g
ai:
	m.StepsLeft = b - 1
	dK = Fn4254(m, C)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		o = C
		p = d
		q = v
		r = t
		s = 2
		goto a
	}
	bY = dK
	goto aj
ak:
	N = base.F64_lt(base.F64_convert_i32_s(L), base.F64_add(base.F64_mul(base.F64_convert_i32_s(v), float64(-0.415241)), float64(-0.125)))
	goto al
am:
	if N != 0 {
		bt = N
		bu = d
		bv = v
		aM = t
		goto o
	}
	ak = 0 - v
	goto an
ao:
	m.StepsLeft = b - 1
	dP = Fn4262(m, 10, ak)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		o = N
		p = d
		q = ak
		r = t
		s = 3
		goto a
	}
	w = dP
	goto ap
aq:
	al = N
	goto ar
as:
	if al != 0 {
		bf = al
		c = d
		e = w
		P = t
		goto n
	}
	dT = base.B2i32(w&1 == 0)
	if w&1 == 0 {
		bf = dT
		c = d
		e = w
		P = t
		goto n
	}
	bZ = 1
	a4 = d >> (uint(bZ) % 32)
	b0 = d >> 31
	b1 = a4 ^ b0
	b2 = b1 - b0
	dU = base.I32_rem_s(b2, w>>(uint(bZ)%32))
	a5 = 0
	b3 = b2 - dU
	dV = base.B2i32(a4 < a5)
	if a4 < a5 {
		goto aN
	}
	am = b3
aO:
	b4 = 0
	b5 = base.B2i32(am+1073741824 < b4)
	if b5 == b4 {
		goto aP
	}
	a6 = dV
	an = am
	a7 = b5
	a8 = b1
	goto at
aN:
	am = a5 - b3
	goto aO
aP:
	b6 = 1
	af = am<<(uint(b6)%32) | b6
	goto b
au:
	a9 = 0
	dX = m.G1
	if dX == 2 {
		goto aQ
	}
	O = an
	b7 = a9
	b8 = a9
aR:
	d5 = m.G1
	if d5 == 2 {
		goto aS
	}
	b9 = a9
aT:
	ec = m.G1
	if ec == 0 {
		goto aU
	}
	ao = b7
	ap = b8
aV:
	ee = m.G1
	cb = 0
	if base.B2i32(ee == cb)|base.B2i32(b9 == cb) != 0 {
		goto aW
	}
	x = ao
aX:
	eh = m.G1
	if eh == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	es = m.G1
	if es == 1 {
		o = a6
		p = an
		q = a7
		r = a8
		s = 4
		goto a
	}
	be = cf
	goto av
aQ:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 12
	d1 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(ba)))
	d3 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	O = d2
	b7 = d3
	b8 = d4
	goto aR
aZ:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = O
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = ap
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 12
	cf = 0
	goto q
aS:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	b9 = eb
	goto aT
aU:
	ca = O >> 31
	ed = *(*int32)(unsafe.Add(a, _consts[58]))
	ao = ed
	ap = ca ^ O - ca
	goto aV
aW:
	bb = 1
	m.StepsLeft = b - 1
	ef = Fn1604(m, ao, bb, bb)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == bb {
		goto aZ
	}
	x = ef
	goto aX
aY:
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if bc&16384 != 0 {
		goto a0
	}
	ei = *(*int32)(unsafe.Add(a, uint32(x+16)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ap
	cd = bc
	ce = 1
a1:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = ce
	if O < 0 {
		goto a2
	}
a3:
	cf = x
	goto q
a0:
	cc = bc&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(x))) = cc
	cd = cc
	ce = ap
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(x))) = cd & -8193
	goto a3
aw:
	ev = base.B2i32(e == 0)
	if e == 0 {
		bg = ev
		bh = P
		goto r
	}
	cg = e & 3
	if cg != 0 {
		bg = cg
		bh = P
		goto r
	}
	ch = 1
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	cj = base.B2i32(ci&31 == 4)
	if ci&31 == 4 {
		bt = cj
		bu = c
		bv = e
		aM = ch
		goto o
	}
	bg = cj
	bh = ch
r:
	bi = bg
	Q = bh
	goto ax
ay:
	m.StepsLeft = b - 1
	ex = Fn4269(m, c, e)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		o = bi
		p = c
		q = e
		r = Q
		s = 5
		goto a
	}
	j = ex
	goto az
aA:
	if J != 0 {
		goto a4
	}
	if c == 0 {
		X = j
		aN = c
		Y = e
		Z = Q
		goto i
	}
	if c&2 != 0 {
		X = j
		aN = c
		Y = e
		Z = Q
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if bj&31 != 10 {
		X = j
		aN = c
		Y = e
		Z = bj
		goto i
	}
	bk = bj & 8192
	if bk != 0 {
		aP = j
		aa = c
		bw = e
		bx = bk
		goto p
	}
	cl = bk
a5:
	aq = cl
	goto aB
a4:
	ck = base.B2i32(c < 0)
	if c < 0 {
		cl = ck
		goto a5
	}
	aP = j
	aa = c
	bw = e
	bx = ck
	goto p
aC:
	bl = 0
	eB = m.G1
	if eB == 2 {
		goto a6
	}
	D = e
	y = j
	cm = bl
	cn = bl
a7:
	eK = m.G1
	if eK == 2 {
		goto a8
	}
	R = bl
a9:
	eR = m.G1
	if eR == 0 {
		goto ba
	}
	g = cm
	as = cn
bb:
	eT = m.G1
	if as != 0 {
		goto bc
	}
	cp = 1
bd:
	if cp != 0 {
		goto be
	}
	k = D
bf:
	eY = m.G1
	if eY != 0 {
		goto bg
	}
	S = base.B2i32(k == 0)
bh:
	eZ = m.G1
	if eZ == 0 {
		goto bi
	}
bj:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(R == 1) != 0 {
		goto bk
	}
	bn = k
bl:
	e4 = m.G1
	if e4 == 0 {
		bo = bn
		goto s
	}
	T = bn
j:
	e5 = m.G1
	if e5 == 0 {
		goto bm
	}
	at = T
	au = y
bn:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(R == 2) != 0 {
		goto bo
	}
bp:
	e8 = m.G1
	if e8 == 0 {
		goto bq
	}
	av = at
br:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(R == 3) != 0 {
		goto bs
	}
	ct = av
bt:
	bo = ct
s:
	fe = m.G1
	if fe == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	fo = m.G1
	if fo == 1 {
		o = j
		p = c
		q = e
		r = aq
		s = 6
		goto a
	}
	aB = cu
	goto aD
a6:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 16
	eF = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(ar)))
	eH = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	D = eG
	y = eJ
	cm = eH
	cn = eI
	goto a7
c:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = az
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 4
	fk = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aw
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = ay
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 16
	cu = 0
	goto t
a8:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	R = eQ
	goto a9
ba:
	eS = m.G0
	co = eS - 16
	m.G0 = co
	g = co
	as = base.B2i32(D&1 == 0)
	goto bb
bc:
	cp = eT
	goto bd
be:
	eU = m.G1
	cq = 0
	if base.B2i32(eU == cq)|base.B2i32(R == cq) != 0 {
		goto bv
	}
	bm = D
bw:
	eX = m.G1
	if eX == 0 {
		bo = bm
		goto s
	}
	k = bm
	goto bf
bv:
	m.StepsLeft = b - 1
	eV = Fn4272(m, D, y)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		aw = D
		ax = y
		ay = as
		az = 0
		goto c
	}
	bm = eV
	goto bw
bg:
	S = as
	goto bh
bi:
	if S != 0 {
		T = k
		goto j
	}
	if k&2 != 0 {
		T = k
		goto j
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if e0&31 != 10 {
		T = k
		goto j
	}
	goto bj
bk:
	m.StepsLeft = b - 1
	e2 = Fn1664(m, k, y)
	a = m.M
	b = m.StepsLeft
	cr = 1
	e3 = m.G1
	if e3 == cr {
		aw = k
		ax = y
		ay = S
		az = cr
		goto c
	}
	bn = e2
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	at = g + 12
	au = g + 8
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn4236(m, at, au)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		aw = at
		ax = au
		ay = S
		az = 2
		goto c
	}
	goto bp
bq:
	e9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	av = fa
	goto br
bs:
	cs = 1
	m.StepsLeft = b - 1
	fc = Fn6978(m, av, 45, cs, g)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == cs {
		aw = av
		ax = au
		ay = S
		az = 3
		goto c
	}
	ct = fc
	goto bt
bu:
	m.G0 = g + 16
	cu = bo
	goto t
aE:
	bp = 0
	fq = m.G1
	if fq == 2 {
		goto bx
	}
	E = c
	z = aB
	cv = bp
	cw = bp
by:
	fz = m.G1
	if fz == 2 {
		goto bz
	}
	U = bp
bA:
	fG = m.G1
	if fG == 0 {
		goto bB
	}
	h = cv
	aD = cw
bC:
	fI = m.G1
	if aD != 0 {
		goto bD
	}
	cy = 1
bE:
	if cy != 0 {
		goto bF
	}
	l = E
bG:
	fN = m.G1
	if fN != 0 {
		goto bH
	}
	V = base.B2i32(l == 0)
bI:
	fO = m.G1
	if fO == 0 {
		goto bJ
	}
bK:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(U == 1) != 0 {
		goto bL
	}
	br = l
bM:
	fT = m.G1
	if fT == 0 {
		bs = br
		goto u
	}
	W = br
k:
	fU = m.G1
	if fU == 0 {
		goto bN
	}
	aE = W
	aF = z
bO:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(U == 2) != 0 {
		goto bP
	}
bQ:
	fX = m.G1
	if fX == 0 {
		goto bR
	}
	aG = aE
bS:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(U == 3) != 0 {
		goto bT
	}
	cC = aG
bU:
	bs = cC
u:
	f3 = m.G1
	if f3 == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	gd = m.G1
	if gd == 1 {
		o = j
		p = c
		q = aB
		r = aq
		s = 7
		goto a
	}
	cE = cD
	goto aF
bx:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 16
	fu = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(aC)))
	fw = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	E = fv
	z = fy
	cv = fw
	cw = fx
	goto by
d:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = aK
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aH
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = aJ
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 16
	cD = 0
	goto v
bz:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	U = fF
	goto bA
bB:
	fH = m.G0
	cx = fH - 16
	m.G0 = cx
	h = cx
	aD = base.B2i32(E&1 == 0)
	goto bC
bD:
	cy = fI
	goto bE
bF:
	fJ = m.G1
	cz = 0
	if base.B2i32(fJ == cz)|base.B2i32(U == cz) != 0 {
		goto bW
	}
	bq = E
bX:
	fM = m.G1
	if fM == 0 {
		bs = bq
		goto u
	}
	l = bq
	goto bG
bW:
	m.StepsLeft = b - 1
	fK = Fn4271(m, E, z)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		aH = E
		aI = z
		aJ = aD
		aK = 0
		goto d
	}
	bq = fK
	goto bX
bH:
	V = aD
	goto bI
bJ:
	if V != 0 {
		W = l
		goto k
	}
	if l&2 != 0 {
		W = l
		goto k
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l)))
	if fP&31 != 10 {
		W = l
		goto k
	}
	goto bK
bL:
	m.StepsLeft = b - 1
	fR = Fn1659(m, l, z)
	a = m.M
	b = m.StepsLeft
	cA = 1
	fS = m.G1
	if fS == cA {
		aH = l
		aI = z
		aJ = V
		aK = cA
		goto d
	}
	br = fR
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	aE = h + 12
	aF = h + 8
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn4236(m, aE, aF)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		aH = aE
		aI = aF
		aJ = V
		aK = 2
		goto d
	}
	goto bQ
bR:
	fY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aG = fZ
	goto bS
bT:
	cB = 1
	m.StepsLeft = b - 1
	f1 = Fn6978(m, aG, 43, cB, h)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == cB {
		aH = aG
		aI = aF
		aJ = V
		aK = 3
		goto d
	}
	cC = f1
	goto bU
bV:
	m.G0 = h + 16
	cD = bs
	goto v
aG:
	gg = *(*int32)(unsafe.Add(a, _consts[29]))
	aO = gg
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn2345(m, aO, 16819254, 0)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		o = X
		p = aO
		q = Y
		r = Z
		s = 8
		goto a
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	by = 0
	gl = m.G1
	if gl == 2 {
		goto bY
	}
	F = aa
	A = aP
	cF = by
	cG = by
bZ:
	gv = m.G1
	if gv == 2 {
		goto b0
	}
	ab = by
b1:
	gC = m.G1
	if gC == 0 {
		goto b2
	}
	i = cF
	aR = cG
b3:
	gE = m.G1
	if aR != 0 {
		goto b4
	}
	cI = 1
b5:
	if cI != 0 {
		goto b6
	}
	n = F
b7:
	gJ = m.G1
	if gJ != 0 {
		goto b8
	}
	ac = base.B2i32(n == 0)
b9:
	gK = m.G1
	if gK == 0 {
		goto ca
	}
cb:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(ab == 1) != 0 {
		goto cc
	}
	bA = n
cd:
	gP = m.G1
	if gP == 0 {
		bB = bA
		goto w
	}
	ad = bA
l:
	gQ = m.G1
	if gQ == 0 {
		goto ce
	}
	aS = ad
	aT = A
cf:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(ab == 2) != 0 {
		goto cg
	}
ch:
	gT = m.G1
	if gT == 0 {
		goto ci
	}
	aU = aS
cj:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(ab == 3) != 0 {
		goto ck
	}
	cM = aU
cl:
	bB = cM
w:
	gZ = m.G1
	if gZ == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	g9 = m.G1
	if g9 == 1 {
		o = aP
		p = aa
		q = bw
		r = bx
		s = 9
		goto a
	}
	cO = cN
	goto aM
bY:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 16
	gq = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = *(*int32)(unsafe.Add(a, uint32(aQ)))
	gs = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	F = gr
	A = gu
	cF = gs
	cG = gt
	goto bZ
e:
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = aY
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 4
	g5 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aV
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = aX
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 16
	cN = 0
	goto x
b0:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 4
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	ab = gB
	goto b1
b2:
	gD = m.G0
	cH = gD - 16
	m.G0 = cH
	i = cH
	aR = base.B2i32(F&1 == 0)
	goto b3
b4:
	cI = gE
	goto b5
b6:
	gF = m.G1
	cJ = 0
	if base.B2i32(gF == cJ)|base.B2i32(ab == cJ) != 0 {
		goto cn
	}
	bz = F
co:
	gI = m.G1
	if gI == 0 {
		bB = bz
		goto w
	}
	n = bz
	goto b7
cn:
	m.StepsLeft = b - 1
	gG = Fn4272(m, F, A)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		aV = F
		aW = A
		aX = aR
		aY = 0
		goto e
	}
	bz = gG
	goto co
b8:
	ac = aR
	goto b9
ca:
	if ac != 0 {
		ad = n
		goto l
	}
	if n&2 != 0 {
		ad = n
		goto l
	}
	gL = *(*int32)(unsafe.Add(a, uint32(n)))
	if gL&31 != 10 {
		ad = n
		goto l
	}
	goto cb
cc:
	m.StepsLeft = b - 1
	gN = Fn1664(m, n, A)
	a = m.M
	b = m.StepsLeft
	cK = 1
	gO = m.G1
	if gO == cK {
		aV = n
		aW = A
		aX = ac
		aY = cK
		goto e
	}
	bA = gN
	goto cd
ce:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = A
	aS = i + 12
	aT = i + 8
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn4236(m, aS, aT)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		aV = aS
		aW = aT
		aX = ac
		aY = 2
		goto e
	}
	goto ch
ci:
	gU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aU = gV
	goto cj
ck:
	cL = 1
	m.StepsLeft = b - 1
	gX = Fn6978(m, aU, 45, cL, i)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == cL {
		aV = aU
		aW = aT
		aX = ac
		aY = 3
		goto e
	}
	cM = gX
	goto cl
cm:
	m.G0 = i + 16
	cN = bB
	goto x
O:
	m.StepsLeft = b
	return a0
Q:
	cS = 1
	m.StepsLeft = b - 1
	Fn6954(m, bD, 0, cS)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == cS {
		bE = bD
		bF = cR
		bG = 2
		goto f
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dZ = Fn4375(m, Y, Z, I, c, ab)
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
	d5 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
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
	d8 = *(*int32)(unsafe.Add(a, _consts[5]))
	if ae == d8 {
		a4 = ae
		goto p
	}
	bU = *(*int32)(unsafe.Add(a, _consts[18]))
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
	bZ = *(*int32)(unsafe.Add(a, _consts[2]))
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
	eu = Fn6977(m, ah, B, 140, ai)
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
	if ez != 2718 {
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
	eB = Fn6978(m, B, 140, a9, L)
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
	eU = *(*int32)(unsafe.Add(a, _consts[58]))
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
	fd = Fn6971(m, Q, be, ci)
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
	fw = *(*int32)(unsafe.Add(a, _consts[58]))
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
	fP = Fn6971(m, S, bi, cs)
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
	gr = Fn6990(m, aw, bl, bm, bn, 10, cw)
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
	cC = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = cC
	gJ = *(*int32)(unsafe.Add(a, _consts[3]))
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
	he = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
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
	g9 = Fn2812(m, aF, aC, aD, cH, aE, bt)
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
	Fn2813(m, u)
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
	c1 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c1
	hv = *(*int32)(unsafe.Add(a, _consts[3]))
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
	h0 = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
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
	hV = Fn2812(m, aO, aL, aM, c6, aN, bz)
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
	Fn2813(m, v)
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
	Fn6784(m, aS)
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
	in = *(*int32)(unsafe.Add(a, _consts[29]))
	aT = in
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn2345(m, aT, 16885812, 0)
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
	is = *(*int32)(unsafe.Add(a, _consts[6]))
	aW = is
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn2345(m, aW, 16922111, 0)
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
	iT = Fn4426(m, p)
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
	iX = Fn4410(m, bM)
	a = m.M
	b = m.StepsLeft
	dy = iX
	goto cD
cE:
	iZ = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	i0 = Fn4410(m, bI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = i0
	*(*int32)(unsafe.Add(a, uint32(X))) = bN
	bO = iZ
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn2345(m, bO, 16958492, X)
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
func Fn4411(m *base.Module, l0 int32, l1 int32) {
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
	cU = Fn6863(m, e)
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
	bx = *(*int32)(unsafe.Add(a, _consts[60]))
	by = 524287
	bz = 20
	Z = w&by*bz + bx
	aO = bx + g&by*bz
	goto an
ao:
	m.StepsLeft = b - 1
	dk = Fn5764(m, aO, Z)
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
	dn = *(*int32)(unsafe.Add(a, _consts[60]))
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
	dV = *(*int32)(unsafe.Add(a, _consts[60]))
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
	dZ = Fn3309(m, x, 67108864, aT, aU)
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
	Fn6846(m, y, 3980, ad, aV)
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
	ez = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn7436(m, ak)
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
	eE = Fn6831(m, z)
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
	Fn6836(m, z, ai, al)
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
	eJ = *(*int32)(unsafe.Add(a, _consts[22]))
	if eJ != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn7439(m, O+12)
	a = m.M
	b = m.StepsLeft
	goto i
bg:
	m.StepsLeft = b - 1
	eL = Fn6831(m, z)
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
	Fn6836(m, z, ai, aZ)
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
	b5 = *(*int32)(unsafe.Add(a, _consts[60]))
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
	fs = *(*int32)(unsafe.Add(a, _consts[60]))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(fs+an&524287*20+17))))
	cf = *(*int32)(unsafe.Add(a, _consts[2]))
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
	fv = Fn2811(m, a5, a1, a4, ao, ci, a7)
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
	f3 = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn7436(m, au)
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
	f8 = Fn6831(m, B)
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
	Fn6836(m, B, as, av)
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
	gd = *(*int32)(unsafe.Add(a, _consts[22]))
	if gd != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn7439(m, U+12)
	a = m.M
	b = m.StepsLeft
	goto j
b7:
	m.StepsLeft = b - 1
	gf = Fn6831(m, B)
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
	Fn6836(m, B, as, bb)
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
	Fn5765(m, c, ay, d, A, h)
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
	Fn5765(m, c, bg, d, A, h)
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
func Fn4597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	be = Fn4690(m, e, g)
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
	Fn4572(m, e, B, 16830370)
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
	bs = Fn4221(m, I, y, 48)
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
	bC = Fn4221(m, N, L, 48)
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
func Fn4747(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, cg, ch, ci, cj, ck, j, cl, cm, cn, co, e, d, aN, aO, cp int32
	var cq, cr, cs, ct, cu, cv, k, cw, cx, L, l, cy, aP, aQ, N, cz int32
	var aR, aS, cA, cB, aT, cC, cD, aU, aV, aW, O, n, aX, P, Q, R int32
	var o, aY, p, q, S, T, r, cE, U, s, aZ, cF, cG, a0, V, t int32
	var a1, W, X, Y, u, a2, v, w, Z, a3, cH, cI, a4, cJ, cK, a5 int32
	var cL, cM, a6, a7, a8, aa, x, a9, ab, ac, ad, y, ba, z, A, B int32
	var bb, cN, cO, bc, cP, cQ, bd, cR, cS, be, cT, cU, bf, bg, bh, ae int32
	var C, bi, af, ag, ah, D, bj, E, F, bk, bl, ai, bm, aj, ak, cV int32
	var bn, cW, cX, bo, cY, cZ, al, am, bp, c0, c1, bq, an, br, bs, bt int32
	var bu, ao, bv, ap, aq, c2, bw, c3, c4, bx, c5, c6, ar, as, by, c7 int32
	var c8, bz, at, bA, bB, au, bC, c9, da, bD, av, bE, aw, ax, db, bF int32
	var dc, dd, bG, de, df, ay, az, bH, dg, dh, bI, aA, bJ, bK, bL, di int32
	var dj, bM, bN, aB, bO, aC, aD, dk, bP, dl, dm, bQ, dn, do, aE, aF int32
	var bR, dp, dq, bS, aG, bT, bU, bV, dr, ds, c, f, g, dt, bW, aH int32
	var du, dv, dw, dx, dy, bX, dz, dA, bY, bZ, dB, dC, dD, dE, dF, dG int32
	var dH, b0, dI, dJ, b1, dK, b2, G, h, dL, dM, b3, dN, dO, dP, dQ int32
	var dR, dS, dT, dU, dV, b4, dW, dX, dY, b5, dZ, H, d0, aI, d1, d2 int32
	var d3, d4, d5, b6, d6, d7, b7, b8, d8, d9, ea, eb, ec, ed, ee, b9 int32
	var ef, eg, ca, eh, cb, I, i, ei, ej, cc, ek, el, em, en, eo, ep int32
	var eq, er, es, cd, et, eu, ev, ce, cf, ew, aJ, ex, ey, ez, eA, aK int32
	var aL, aM, eB, eC, eD, eE, eF, eG, J, eH, eI, eJ int32
	K = 0
	cg = m.G1
	if cg == 2 {
		goto j
	}
	e = l0
	d = l1
	aN = K
	aO = K
k:
	cp = m.G1
	if cp == 2 {
		goto l
	}
	k = K
m:
	cw = m.G1
	if cw == 0 {
		goto n
	}
	f = aN
	g = aO
o:
	dt = m.G1
	bW = 0
	if base.B2i32(dt == bW)|base.B2i32(k == bW) != 0 {
		goto p
	}
	H = e
q:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	aJ = d
s:
	ex = m.G1
	if ex == 0 {
		goto t
	}
u:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	eA = m.G1
	if eA == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 16
	ck = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	cm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(j)+12))
	co = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = cl
	d = co
	aN = cm
	aO = cn
	goto k
b:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = aM
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aK
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = g
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 16
	m.StepsLeft = b
	return 0
l:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	k = cv
	goto m
n:
	cx = m.G0
	L = cx - 16
	m.G0 = L
	l = 0
	if e == d {
		c = l
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = 8
	aQ = 127
	N = int32(uint32(cy)>>(uint(aP)%32)) & aQ
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	if N != int32(uint32(cz)>>(uint(aP)%32))&aQ {
		goto y
	}
	switch N - 59 {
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
	f = N
	g = L
	goto o
a:
	m.G0 = L + 16
	m.StepsLeft = b
	return c
y:
	c = -1
	goto a
I:
	bV = 24
	dr = *(*int32)(unsafe.Add(a, uint32(e+bV)))
	ds = *(*int32)(unsafe.Add(a, uint32(d+bV)))
	c = base.B2i32(dr != ds)
	goto a
H:
	bM = 1
	bN = 24
	aB = *(*int32)(unsafe.Add(a, uint32(e+bN)))
	bO = 8
	aC = *(*int32)(unsafe.Add(a, uint32(aB+bO)))
	aD = *(*int32)(unsafe.Add(a, uint32(d+bN)))
	dk = *(*int32)(unsafe.Add(a, uint32(aD+bO)))
	if aC != dk {
		c = bM
		goto a
	}
	bP = 4
	dl = *(*int32)(unsafe.Add(a, uint32(aB+bP)))
	dm = *(*int32)(unsafe.Add(a, uint32(aD+bP)))
	if dl != dm {
		c = bM
		goto a
	}
	bQ = 12
	dn = *(*int32)(unsafe.Add(a, uint32(aB+bQ)))
	do = *(*int32)(unsafe.Add(a, uint32(aD+bQ)))
	if aC != 0 {
		goto J
	}
K:
	bU = 0
L:
	c = base.B2i32(bU != 0)
	goto a
G:
	bL = 4
	di = *(*int32)(unsafe.Add(a, uint32(e+bL)))
	dj = *(*int32)(unsafe.Add(a, uint32(d+bL)))
	c = base.B2i32(di != dj)
	goto a
E:
	au = 1
	bC = 28
	c9 = *(*int32)(unsafe.Add(a, uint32(e+bC)))
	da = *(*int32)(unsafe.Add(a, uint32(d+bC)))
	if c9 != da {
		c = au
		goto a
	}
	bD = 24
	av = *(*int32)(unsafe.Add(a, uint32(e+bD)))
	bE = 8
	aw = *(*int32)(unsafe.Add(a, uint32(av+bE)))
	ax = *(*int32)(unsafe.Add(a, uint32(d+bD)))
	db = *(*int32)(unsafe.Add(a, uint32(ax+bE)))
	if aw != db {
		c = au
		goto a
	}
	bF = 4
	dc = *(*int32)(unsafe.Add(a, uint32(av+bF)))
	dd = *(*int32)(unsafe.Add(a, uint32(ax+bF)))
	if dc != dd {
		c = au
		goto a
	}
	bG = 12
	de = *(*int32)(unsafe.Add(a, uint32(av+bG)))
	df = *(*int32)(unsafe.Add(a, uint32(ax+bG)))
	if aw != 0 {
		goto M
	}
N:
	bK = 0
O:
	c = base.B2i32(bK != 0)
	goto a
F:
	bt = 1
	bu = 24
	ao = *(*int32)(unsafe.Add(a, uint32(e+bu)))
	bv = 8
	ap = *(*int32)(unsafe.Add(a, uint32(ao+bv)))
	aq = *(*int32)(unsafe.Add(a, uint32(d+bu)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aq+bv)))
	if ap != c2 {
		c = bt
		goto a
	}
	bw = 4
	c3 = *(*int32)(unsafe.Add(a, uint32(ao+bw)))
	c4 = *(*int32)(unsafe.Add(a, uint32(aq+bw)))
	if c3 != c4 {
		c = bt
		goto a
	}
	bx = 12
	c5 = *(*int32)(unsafe.Add(a, uint32(ao+bx)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aq+bx)))
	if ap != 0 {
		goto P
	}
Q:
	bB = 0
R:
	c = base.B2i32(bB != 0)
	goto a
D:
	bk = 1
	bl = 24
	ai = *(*int32)(unsafe.Add(a, uint32(e+bl)))
	bm = 8
	aj = *(*int32)(unsafe.Add(a, uint32(ai+bm)))
	ak = *(*int32)(unsafe.Add(a, uint32(d+bl)))
	cV = *(*int32)(unsafe.Add(a, uint32(ak+bm)))
	if aj != cV {
		c = bk
		goto a
	}
	bn = 4
	cW = *(*int32)(unsafe.Add(a, uint32(ai+bn)))
	cX = *(*int32)(unsafe.Add(a, uint32(ak+bn)))
	if cW != cX {
		c = bk
		goto a
	}
	bo = 12
	cY = *(*int32)(unsafe.Add(a, uint32(ai+bo)))
	cZ = *(*int32)(unsafe.Add(a, uint32(ak+bo)))
	if aj != 0 {
		goto S
	}
T:
	bs = 0
U:
	c = base.B2i32(bs != 0)
	goto a
C:
	B = 1
	bb = 28
	cN = *(*int32)(unsafe.Add(a, uint32(e+bb)))
	cO = *(*int32)(unsafe.Add(a, uint32(d+bb)))
	if cN != cO {
		c = B
		goto a
	}
	bc = 32
	cP = *(*int32)(unsafe.Add(a, uint32(e+bc)))
	cQ = *(*int32)(unsafe.Add(a, uint32(d+bc)))
	if cP != cQ {
		c = B
		goto a
	}
	bd = 36
	cR = *(*int32)(unsafe.Add(a, uint32(e+bd)))
	cS = *(*int32)(unsafe.Add(a, uint32(d+bd)))
	if cR != cS {
		c = B
		goto a
	}
	be = 40
	cT = *(*int32)(unsafe.Add(a, uint32(e+be)))
	cU = *(*int32)(unsafe.Add(a, uint32(d+be)))
	if cT != cU {
		c = B
		goto a
	}
	bf = 24
	bg = *(*int32)(unsafe.Add(a, uint32(e+bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(d+bf)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if C == 0 {
		E = ae
		F = C
		goto c
	}
	if ae != C {
		E = ae
		F = C
		goto c
	}
	bi = 1
	af = bg + bi
	ag = bh + bi
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if D == 0 {
		E = ah
		F = D
		goto c
	}
	bj = 1
	if ah == D {
		af = af + bj
		ag = ag + bj
		goto V
	}
	E = ah
	F = D
c:
	c = base.B2i32(F-E != 0)
	goto a
B:
	Z = 1
	a3 = 28
	cH = *(*int32)(unsafe.Add(a, uint32(e+a3)))
	cI = *(*int32)(unsafe.Add(a, uint32(d+a3)))
	if cH != cI {
		c = Z
		goto a
	}
	a4 = 32
	cJ = *(*int32)(unsafe.Add(a, uint32(e+a4)))
	cK = *(*int32)(unsafe.Add(a, uint32(d+a4)))
	if cJ != cK {
		c = Z
		goto a
	}
	a5 = 36
	cL = *(*int32)(unsafe.Add(a, uint32(e+a5)))
	cM = *(*int32)(unsafe.Add(a, uint32(d+a5)))
	if cL != cM {
		c = Z
		goto a
	}
	a6 = 24
	a7 = *(*int32)(unsafe.Add(a, uint32(e+a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d+a6)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if x == 0 {
		z = aa
		A = x
		goto d
	}
	if aa != x {
		z = aa
		A = x
		goto d
	}
	a9 = 1
	ab = a7 + a9
	ac = a8 + a9
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if y == 0 {
		z = ad
		A = y
		goto d
	}
	ba = 1
	if ad == y {
		ab = ab + ba
		ac = ac + ba
		goto W
	}
	z = ad
	A = y
d:
	c = base.B2i32(A-z != 0)
	goto a
A:
	S = *(*int32)(unsafe.Add(a, uint32(e+24)))
	T = S
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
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
		T = T + 1
		goto X
	}
Y:
	aZ = 28
	cF = *(*int32)(unsafe.Add(a, uint32(e+aZ)))
	cG = *(*int32)(unsafe.Add(a, uint32(d+aZ)))
	if cF != cG {
		goto Z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if t == 0 {
		v = V
		w = t
		goto f
	}
	if V != t {
		v = V
		w = t
		goto f
	}
	a1 = 1
	W = S + a1
	X = a0 + a1
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if u == 0 {
		v = Y
		w = u
		goto f
	}
	a2 = 1
	if Y == u {
		W = W + a2
		X = X + a2
		goto aa
	}
	v = Y
	w = u
f:
	c = base.B2i32(w-v != 0)
	goto a
z:
	aR = 1
	aS = 28
	cA = *(*int32)(unsafe.Add(a, uint32(e+aS)))
	cB = *(*int32)(unsafe.Add(a, uint32(d+aS)))
	if cA != cB {
		c = aR
		goto a
	}
	aT = 32
	cC = *(*int32)(unsafe.Add(a, uint32(e+aT)))
	cD = *(*int32)(unsafe.Add(a, uint32(d+aT)))
	if cC != cD {
		c = aR
		goto a
	}
	aU = 24
	aV = *(*int32)(unsafe.Add(a, uint32(e+aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(d+aU)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if n == 0 {
		p = O
		q = n
		goto g
	}
	if O != n {
		p = O
		q = n
		goto g
	}
	aX = 1
	P = aV + aX
	Q = aW + aX
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if o == 0 {
		p = R
		q = o
		goto g
	}
	aY = 1
	if R == o {
		P = P + aY
		Q = Q + aY
		goto ab
	}
	p = R
	q = o
g:
	c = base.B2i32(q-p != 0)
	goto a
e:
	cE = *(*int32)(unsafe.Add(a, uint32(d+24)))
	U = cE
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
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
		U = U + 1
		goto ac
	}
	goto Y
Z:
	c = 1
	goto a
S:
	al = cY
	am = cZ
	bp = aj
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bq = c0 - c1
	if bq != 0 {
		bs = bq
		goto U
	}
	an = 1
	br = bp - an
	if br != 0 {
		al = al + an
		am = am + an
		bp = br
		goto ad
	}
	goto T
P:
	ar = c5
	as = c6
	by = ap
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bz = c7 - c8
	if bz != 0 {
		bB = bz
		goto R
	}
	at = 1
	bA = by - at
	if bA != 0 {
		ar = ar + at
		as = as + at
		by = bA
		goto ae
	}
	goto Q
M:
	ay = de
	az = df
	bH = aw
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	bI = dg - dh
	if bI != 0 {
		bK = bI
		goto O
	}
	aA = 1
	bJ = bH - aA
	if bJ != 0 {
		ay = ay + aA
		az = az + aA
		bH = bJ
		goto af
	}
	goto N
J:
	aE = dn
	aF = do
	bR = aC
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	bS = dp - dq
	if bS != 0 {
		bU = bS
		goto L
	}
	aG = 1
	bT = bR - aG
	if bT != 0 {
		aE = aE + aG
		aF = aF + aG
		bR = bT
		goto ag
	}
	goto K
p:
	aH = 0
	du = m.G1
	if du == 2 {
		goto ah
	}
	bY = aH
	bZ = aH
ai:
	dB = m.G1
	if dB == 2 {
		goto aj
	}
	b0 = aH
ak:
	dI = m.G1
	if dI == 0 {
		goto al
	}
	G = bY
	h = bZ
am:
	dL = m.G1
	if dL == 0 {
		goto an
	}
ao:
	dM = m.G1
	b3 = 0
	if base.B2i32(dM == b3)|base.B2i32(b0 == b3) != 0 {
		goto ap
	}
aq:
	dO = m.G1
	if dO == 0 {
		goto ar
	}
as:
	dP = m.G1
	if dP == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dZ = m.G1
	if dZ == 1 {
		aK = e
		aL = d
		aM = 0
		goto b
	}
	H = b5
	goto q
ah:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 8
	dy = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(bX)))
	dA = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	bY = dA
	bZ = dz
	goto ai
au:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = h
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = G
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 8
	b5 = 0
	goto h
aj:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	b0 = dH
	goto ak
al:
	dJ = m.G0
	b1 = dJ - 16
	m.G0 = b1
	if uint32(f) <= 111 {
		goto av
	}
	b2 = 0
aw:
	G = b2
	h = b1
	goto am
av:
	dK = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[61])))
	b2 = dK
	goto aw
an:
	if G != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn2365(m, 16884778, h)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto au
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.G0 = h + 16
	b5 = G
	goto h
r:
	aI = 0
	d1 = m.G1
	if d1 == 2 {
		goto ax
	}
	b7 = aI
	b8 = aI
ay:
	d8 = m.G1
	if d8 == 2 {
		goto az
	}
	b9 = aI
aA:
	ef = m.G1
	if ef == 0 {
		goto aB
	}
	I = b7
	i = b8
aC:
	ei = m.G1
	if ei == 0 {
		goto aD
	}
aE:
	ej = m.G1
	cc = 0
	if base.B2i32(ej == cc)|base.B2i32(b9 == cc) != 0 {
		goto aF
	}
aG:
	el = m.G1
	if el == 0 {
		goto aH
	}
aI:
	em = m.G1
	if em == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cf = 1
	ew = m.G1
	if ew == cf {
		aK = H
		aL = d
		aM = cf
		goto b
	}
	aJ = ce
	goto s
ax:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 8
	d5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(b6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	b7 = d7
	b8 = d6
	goto ay
aK:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = 0
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = i
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = I
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 8
	ce = 0
	goto i
az:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	b9 = ee
	goto aA
aB:
	eg = m.G0
	ca = eg - 16
	m.G0 = ca
	if uint32(f) <= 111 {
		goto aL
	}
	cb = 0
aM:
	I = cb
	i = ca
	goto aC
aL:
	eh = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[61])))
	cb = eh
	goto aM
aD:
	if I != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn2365(m, 16884778, i)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		goto aK
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	m.G0 = i + 16
	ce = I
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	goto u
v:
	m.StepsLeft = b - 1
	Fn2365(m, 16810030, g)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		aK = H
		aL = aJ
		aM = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4923(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bH = *(*int32)(unsafe.Add(a, _consts[2]))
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
	ae = 17997868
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
	bN = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bN
	dN = *(*int32)(unsafe.Add(a, uint32(bN+28)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN+12)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO+328)))
	aP = dP
	aQ = aO
	goto am
an:
	m.StepsLeft = b - 1
	dR = Fn2826(m, aP, aM, aN, ae)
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
	Fn4898(m, P, v, aR, e)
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
	if ai == 17997868 {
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
	Fn2371(m, ag, 17997868)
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
	ey = Fn2502(m, 2954, aZ, 2955, T)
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
	eO = Fn4887(m, G, 0)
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
	H = 17997804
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
	Fn2371(m, an, H)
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
	Fn2372(m, x, a4)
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
	fw = Fn4430(m, w)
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
	fV = Fn2446(m, au, a7)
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
	Fn2474(m, a9)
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
	V = 16841584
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
	gu = Fn8202(m, V)
	a = m.M
	b = m.StepsLeft
	bb = gu
	goto bN
bO:
	m.StepsLeft = b - 1
	gw = Fn5905(m, V, bb)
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
	gM = Fn4962(m, L, y)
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
	aw = 16956812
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
	g5 = Fn8202(m, aw)
	a = m.M
	b = m.StepsLeft
	be = g5
	goto bX
bY:
	m.StepsLeft = b - 1
	g7 = Fn5919(m, bd, aw, be)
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
	hE = Fn4447(m, u, 5, 16845851, 3377)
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
	hI = Fn5987(m, bi, ay)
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
	hW = *(*int32)(unsafe.Add(a, _consts[28]))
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
	ig = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = ig
	aA = W + 8
	aB = W
	goto cl
cm:
	m.StepsLeft = b - 1
	ii = Fn5960(m, aA)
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
	im = Fn4440(m, br, aC, bo)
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
	Fn2486(m, bt, 6, 10)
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
	Fn2372(m, N, 16843930)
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
	jb = *(*int32)(unsafe.Add(a, _consts[38]))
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
	js = Fn2446(m, aJ, bB)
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
	Fn2474(m, bD)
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
func Fn5826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, b9, ca, cb, cc, cd, c, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, e, x, ak, a7, aF int32
	var aG, aH, aI, a8, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, a9, aS, cy int32
	var cz, cA, cB, cC, cD, cE, G, cF, cG, ba, bb, cH, cI, al, A, aT int32
	var cJ, bc, cK, cL, J, cM, cN, aU, bd, y, B, C, D, E, v, n int32
	var o, s, t, p, u, q, r, cO, be, cP, cQ, cR, am, cS, bf, bg int32
	var cT, aV, an, g, h, cU, cV, bh, bi, bj, i, j, aW, k, bk, l int32
	var bl, cW, cX, aX, w, cY, ao, bm, bn, cZ, c0, ap, aq, c1, c2, c3 int32
	var K, c4, bo, c5, bp, c6, bq, ar, br, bs, bt, bu, L, as, bv, c7 int32
	var bw, aY, bx, at, by, au, c8, bz, av, aw, c9, aZ, da, bA, N, a0 int32
	var ax, ay, az, aA, aB, db, bB, a1, O, P, bC, Q, R, S, T, dc int32
	var aC, H, dd, de, df, z, dg, bD, a2, dh, bE, bF, bG, bH, a3, bI int32
	var bJ, bK, bL, bM, di, dj, bN, bO, bP, bQ, bR, bS, bT, bU, bV, dk int32
	var dl, bW, bX, a4, bY, bZ, b0, b1, b2, b3, F, dm, dn, do, b4, dp int32
	var b5, a5, b6, a6, U, b7, aD, dq, aE, dr, b8, I, ds, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, dt, du, dv, dw int32
	var dx, dy, d, dz, dA, dB int32
	f = 0
	b9 = m.G1
	if b9 == 2 {
		goto f
	}
	e = l0
	x = l1
	ak = l2
	a7 = f
	aF = f
	aG = f
	aH = f
	aI = f
	a8 = f
	aJ = f
	aK = f
	aL = 1210
	aM = f
	aN = f
	aO = f
	aP = f
	aQ = f
	aR = f
	a9 = f
	aS = f
g:
	cy = m.G1
	if cy == 2 {
		goto h
	}
	G = f
i:
	cF = m.G1
	if cF == 0 {
		goto j
	}
	al = a7
	A = a8
	aT = a9
k:
	cJ = m.G1
	bc = 0
	if base.B2i32(cJ == bc)|base.B2i32(G == bc) != 0 {
		goto l
	}
	J = aF
m:
	cM = m.G1
	if cM == 0 {
		goto n
	}
	bd = al
	y = aJ
	B = aM
	C = aN
	D = aO
	E = aP
o:
	v = bd
	n = J
	o = aG
	s = aH
	t = aI
	p = aK
	u = aQ
	q = aR
	r = aS
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(G == 1) != 0 {
		goto p
	}
q:
	cQ = m.G1
	if cQ == 0 {
		goto r
	}
	am = v
s:
	cS = m.G1
	if cS == 0 {
		goto t
	}
	aV = am
	an = s
	g = t
	h = u
u:
	cU = m.G1
	if cU == 0 {
		goto v
	}
	bi = aV
	bj = n
	i = q
	j = r
w:
	aW = bi
	k = bj
	bk = o
	l = an
	bl = p
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = m.G1
	if cW == 0 {
		goto y
	}
	aX = bk
	w = bl
z:
	cY = m.G1
	if cY == 0 {
		goto A
	}
	ap = aW
	aq = aX
B:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(G == 2) != 0 {
		goto C
	}
	K = aq
D:
	c4 = m.G1
	if c4 == 0 {
		goto E
	}
	bs = ap
	bt = K
	bu = w
F:
	L = bs
	as = bt
	bv = bu
G:
	c7 = m.G1
	if c7 == 0 {
		goto H
	}
	au = bv
I:
	c8 = m.G1
	if au&base.B2i32(c8 == 0) != 0 {
		v = L
		n = k
		o = as
		s = l
		t = g
		p = au
		u = h
		q = i
		r = j
		goto a
	}
	bz = L
	av = as
	aw = au
J:
	c9 = m.G1
	if c9 == 0 {
		goto K
	}
	bA = bz
L:
	N = bA
	a0 = k
	ax = av
	ay = l
	az = aw
	aA = i
	aB = j
d:
	db = m.G1
	if db == 0 {
		goto M
	}
	bB = N
	a1 = a0
	O = ax
	P = ay
	bC = g
	Q = az
	R = h
	S = aA
	T = aB
N:
	dc = m.G1
	if dc == 0 {
		goto O
	}
	aC = bB
	H = bC
P:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(G == 3) != 0 {
		goto Q
	}
	z = a1
R:
	dg = m.G1
	if dg == 0 {
		goto S
	}
	a2 = aC
T:
	dh = m.G1
	if dh == 0 {
		goto U
	}
	bE = P
V:
	bF = a2
	bG = z
	bH = O
	a3 = bE
	bI = H
	bJ = Q
	bK = R
	bL = S
	bM = T
W:
	di = m.G1
	if di == 0 {
		goto X
	}
	bN = bF
	bO = bG
	bP = bH
	bQ = a3
	bR = bI
	bS = bJ
	bT = bK
	bU = bL
	bV = bM
Y:
	dk = m.G1
	if dk != 0 {
		goto Z
	}
	dl = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bW = dl
aa:
	bX = bN
	a4 = bP
	bY = bQ
	bZ = bR
	b0 = bS
	b1 = bT
	b2 = bU
	b3 = bV
	F = bW
ab:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(G == 4) != 0 {
		goto ac
	}
	b4 = a4
ad:
	dp = m.G1
	if dp == 0 {
		goto ae
	}
	b8 = x
af:
	I = b8
b:
	ds = m.G1
	if ds == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 80
	cd = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	co = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+76))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = ce
	x = cx
	ak = cf
	a7 = ch
	aF = ci
	aG = ck
	aH = cj
	aI = cl
	a8 = cm
	aJ = cn
	aK = co
	aL = cg
	aM = cs
	aN = cp
	aO = cq
	aP = cr
	aQ = ct
	aR = cu
	a9 = cv
	aS = cw
	goto g
c:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = aj
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = ai
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 80
	m.StepsLeft = b
	return 0
h:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	G = cE
	goto i
j:
	cG = m.G0
	ba = cG - 16
	m.G0 = ba
	bb = e + 8
	cH = *(*int32)(unsafe.Add(a, uint32(bb)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH+4)))
	al = cI
	A = ba
	aT = bb
	goto k
l:
	m.StepsLeft = b - 1
	cK = m.T0[al].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		V = al
		W = aF
		X = aG
		Y = aH
		Z = aI
		aa = aJ
		ab = aK
		ac = aM
		ad = aN
		ae = aO
		af = aP
		ag = aQ
		ah = aR
		ai = aS
		aj = 0
		goto c
	}
	J = cK
	goto m
n:
	cN = base.B2i32(J == -1)
	if J == -1 {
		goto ah
	}
	aU = J
ai:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aU
	bd = cN
	y = e + 20
	B = e + 12
	C = e + 3
	D = aU
	E = e + 16
	goto o
ah:
	aU = 0
	goto ai
p:
	m.StepsLeft = b - 1
	Fn5822(m, e)
	a = m.M
	b = m.StepsLeft
	be = 1
	cP = m.G1
	if cP == be {
		V = v
		W = n
		X = o
		Y = s
		Z = t
		aa = y
		ab = p
		ac = B
		ad = C
		ae = D
		af = E
		ag = u
		ah = q
		ai = r
		aj = be
		goto c
	}
	goto q
r:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	am = base.B2i32(4 < uint32(cR))
	goto s
t:
	if am != 0 {
		bB = am
		a1 = n
		O = o
		P = s
		bC = t
		Q = p
		R = u
		S = q
		T = r
		goto N
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	cT = *(*int32)(unsafe.Add(a, uint32(B)))
	aV = base.B2i32(uint32(bf) < uint32(bg))
	an = bf
	g = cT
	h = bg
	goto u
v:
	if aV != 0 {
		cV = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
		bh = *(*int32)(unsafe.Add(a, uint32(y)))
		bi = g
		bj = bh + an*12
		i = bh
		j = cV
		goto w
	}
	N = g
	a0 = n
	ax = o
	ay = an
	az = p
	aA = q
	aB = r
	goto d
y:
	cX = *(*int32)(unsafe.Add(a, uint32(k)))
	aX = 0
	w = base.B2i32(D != cX)
	goto z
A:
	if w != 0 {
		L = aW
		as = aX
		bv = w
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if x != ao {
		cZ = *(*int32)(unsafe.Add(a, uint32(aT)))
		c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
		ap = c0
		aq = ao
		goto B
	}
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	bn = base.B2i32(i != bm)
	if i != bm {
		v = bn
		n = k
		o = ao
		s = l
		t = g
		p = w
		u = h
		q = i
		r = j
		goto a
	}
	bz = bn
	av = ao
	aw = w
	goto J
C:
	m.StepsLeft = b - 1
	c2 = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, x, aq)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		V = ap
		W = k
		X = aq
		Y = l
		Z = g
		aa = y
		ab = w
		ac = B
		ad = C
		ae = D
		af = E
		ag = h
		ah = i
		ai = j
		aj = 2
		goto c
	}
	K = c2
	goto D
E:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	c5 = base.B2i32(j != bo)
	if j != bo {
		v = c5
		n = k
		o = K
		s = l
		t = g
		p = w
		u = h
		q = i
		r = j
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	c6 = base.B2i32(h != bp)
	if h != bp {
		v = c6
		n = k
		o = K
		s = l
		t = g
		p = w
		u = h
		q = i
		r = j
		goto a
	}
	bq = base.B2i32(K == 0)
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	br = base.B2i32(g != ar)
	if g != ar {
		v = ar
		n = k
		o = bq
		s = l
		t = g
		p = br
		u = h
		q = i
		r = j
		goto a
	}
	bs = ar
	bt = bq
	bu = br
	goto F
H:
	bw = *(*int32)(unsafe.Add(a, uint32(y)))
	aY = base.B2i32(i != bw)
	if i != bw {
		goto e
	}
	if as != 0 {
		goto e
	}
	bx = k + 12
	at = l + 1
	by = base.B2i32(h != at)
	if h != at {
		aW = L
		k = bx
		bk = by
		l = at
		bl = aY
		goto x
	}
	N = L
	a0 = bx
	ax = by
	ay = at
	az = aY
	aA = i
	aB = j
	goto d
e:
	au = aY
	goto I
K:
	aZ = l + 2
	switch aZ {
	case 0:
		v = aZ
		n = k
		o = av
		s = l
		t = g
		p = aw
		u = h
		q = i
		r = j
		goto a
	case 1:
	default:
		bF = aZ
		bG = k
		bH = av
		a3 = l
		bI = g
		bJ = aw
		bK = h
		bL = i
		bM = j
		goto W
	}
	da = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bA = da
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = N + 1
	bX = N
	a4 = ax
	bY = ay
	bZ = g
	b0 = az
	b1 = h
	b2 = aA
	b3 = aB
	F = -1
	goto ab
O:
	aC = A + 12
	H = A + 8
	goto P
Q:
	m.StepsLeft = b - 1
	de = Fn5823(m, e, aC, x, H)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		V = aC
		W = a1
		X = O
		Y = P
		Z = H
		aa = y
		ab = Q
		ac = B
		ad = C
		ae = D
		af = E
		ag = R
		ah = S
		ai = T
		aj = 3
		goto c
	}
	z = de
	goto R
S:
	bD = base.B2i32(z == -2)
	if z == -2 {
		v = bD
		n = z
		o = O
		s = P
		t = H
		p = Q
		u = R
		q = S
		r = T
		goto a
	}
	a2 = bD
	goto T
U:
	if z == -1 {
		bN = a2
		bO = z
		bP = O
		bQ = P
		bR = H
		bS = Q
		bT = R
		bU = S
		bV = T
		goto Y
	}
	bE = z - 2
	goto V
X:
	dj = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*int32)(unsafe.Add(a, uint32(dj+a3*12+8))) = ak
	I = 1
	goto b
Z:
	bW = bO
	goto aa
ac:
	m.StepsLeft = b - 1
	dn = m.T0[aL].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		V = bX
		W = F
		X = a4
		Y = bY
		Z = bZ
		aa = y
		ab = b0
		ac = B
		ad = C
		ae = D
		af = E
		ag = b1
		ah = b2
		ai = b3
		aj = 4
		goto c
	}
	b4 = dn
	goto ad
ae:
	b5 = e + 16
	a5 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = a5 + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	a6 = b6 + a5*12
	*(*int32)(unsafe.Add(a, uint32(a6))) = D
	*(*int32)(unsafe.Add(a, uint32(a6+8))) = ak
	*(*int32)(unsafe.Add(a, uint32(a6+4))) = b4
	U = 0
	if F == -1 {
		I = U
		goto b
	}
	b7 = 2
	aD = a5 + b7
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aE = int32(int64(b6) + int64(int32(12)<<(uint(dq)%32)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(e+b7))))
	switch dr {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aE+F<<2))) = aD
	b8 = U
	goto af
al:
	*(*int32)(unsafe.Add(a, uint32(aE+F<<2))) = aD
	I = U
	goto b
ak:
	*(*uint16)(unsafe.Add(a, uint32(aE+F<<1))) = uint16(aD)
	I = U
	goto b
aj:
	*(*uint8)(unsafe.Add(a, uint32(F+aE))) = uint8(aD)
	I = U
	goto b
ag:
	m.G0 = A + 16
	m.StepsLeft = b
	return I
}
func Fn5856(m *base.Module, l0 int32, l1 int32) int32 {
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
	cR = Fn5857(m, c, F, ad)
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
func Fn5938(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var l, bU, bV, bW, bX, bY, g, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var c, b, a1, a2, W, X, Y, ax, ay, b8, b9, ca, cb, cc, cd, ce int32
	var u, cf, cg, a3, a4, az, A, ch, a5, aA, ci, a6, cj, ck, B, cl int32
	var a7, a8, cm, cn, aB, co, o, v, cp, a9, cq, cr, aC, ba, bb, bc int32
	var aD, bd, cs, aE, be, ct, cu, cv, aF, bf, bg, p, C, f, h, w int32
	var cw, aG, bh, aH, bi, cx, D, bj, cy, cz, E, cA, Z, cB, q, cC int32
	var aa, cD, cE, cF, cG, cH, ab, cI, cJ, cK, cL, r, bk, bl, bm, cM int32
	var cN, cO, cP, cQ, cR, cS, ac, cT, cU, bn, cV, aI, i, cW, bo, ad int32
	var cX, bp, aJ, cY, bq, cZ, c0, ae, c1, c2, br, c3, aK, c4, bs, bt int32
	var c5, c6, c7, aL, aM, aN, c8, c9, da, db, dc, dd, af, de, df, dg int32
	var bu, dh, x, di, ag, dj, bv, dk, bw, bx, by, ah, ai, aj, n, dl int32
	var bz, bA, dm, bB, aO, bC, dn, do, bD, y, F, j, ak, dp, dq, dr int32
	var e, G, ds, dt, z, H, du, dv, dw, dx, dy, dz, aP, dA, dB, I int32
	var bE, s, dC, bF, J, K, L, dD, dE, al, am, an, ao, dF, bG, dG int32
	var dH, dI, bH, ap, aQ, aR, aS, aT, dJ, bI, aq, ar, as, at, au, dK int32
	var bJ, dL, dM, dN, dO, dP, aU, dQ, dR, dS, t, av, bK, dT, dU, dV int32
	var dW, dX, dY, dZ, aV, d0, d1, aW, bL, d2, d3, d4, aw, N, d5, bM int32
	var d6, bN, d7, d8, aX, d9, aY, bO, ea, aZ, eb, ec, bP, ed, bQ, bR int32
	var bS, ee, ef, eg, eh, ei, ej, a0, ek, el, em, en, eo, ep, O, P int32
	var Q, R, S, T, U, V, eq, er, es, et, eu, ev, k, ew, ex, ey int32
	var bT int64
	_ = ec
	l = 0
	bU = m.G1
	if bU == 2 {
		goto q
	}
	c = l0
	b = l1
	a1 = l
	a2 = l
	W = l
	X = l
	Y = l
	ax = l
	ay = l
r:
	b8 = m.G1
	if b8 == 2 {
		goto s
	}
	u = l
t:
	cf = m.G1
	if cf == 0 {
		goto u
	}
	az = a1
	A = a2
v:
	ch = m.G1
	if A != 0 {
		goto w
	}
	a5 = 1
x:
	aA = 0
	ci = m.G1
	if base.B2i32(ci == aA)|base.B2i32(u == aA) != 0 {
		goto y
	}
	a6 = aA
z:
	if a6 != 0 {
		goto A
	}
	B = az
B:
	cl = m.G1
	if cl == 0 {
		goto C
	}
	o = ax
	v = ay
D:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(u == 1) != 0 {
		goto E
	}
F:
	cr = m.G1
	if cr == 0 {
		goto G
	}
	p = B
	C = A
	f = W
	h = X
	w = Y
H:
	cw = m.G1
	if cw == 0 {
		goto I
	}
	Z = w
J:
	cB = m.G1
	if cB == 0 {
		goto K
	}
	q = Z
L:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(u == 2) != 0 {
		goto M
	}
	x = h
N:
	di = m.G1
	if di == 0 {
		goto O
	}
	bx = p
	by = f
P:
	ah = bx
	ai = by
	aj = x
	n = q
c:
	dl = m.G1
	if dl == 0 {
		goto Q
	}
	y = ah
	F = C
	j = ai
	ak = aj
R:
	dp = m.G1
	if dp == 0 {
		goto S
	}
	e = F
	G = ak
T:
	ds = m.G1
	if ds == 0 {
		goto U
	}
	z = G
	H = n
V:
	du = m.G1
	if du == 0 {
		goto W
	}
X:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(u == 3) != 0 {
		goto Y
	}
d:
	dx = m.G1
	if dx == 0 {
		goto Z
	}
	bF = j
aa:
	J = bF
	K = z
	L = H
e:
	dD = m.G1
	if dD == 0 {
		goto ab
	}
	al = e
	am = J
	an = K
	ao = L
j:
	dF = m.G1
	if dF == 0 {
		goto ac
	}
	bH = y
ad:
	ap = bH
	aQ = al
	aR = am
	aS = an
	aT = ao
k:
	dJ = m.G1
	if dJ == 0 {
		goto ae
	}
af:
	aq = ap
	ar = aQ
	as = aR
	at = aS
	au = aT
f:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(u == 4) != 0 {
		goto ag
	}
ah:
	eo = m.G1
	if eo == 0 {
		goto ai
	}
aj:
	m.StepsLeft = d
	return
q:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 36
	bY = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bZ
	b = b7
	a1 = b1
	a2 = b0
	W = b2
	X = b4
	Y = b3
	ax = b5
	ay = b6
	goto r
a:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = V
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = U
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 36
	m.StepsLeft = d
	return
s:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	u = ce
	goto t
u:
	cg = *(*int32)(unsafe.Add(a, uint32(b)))
	a3 = 127
	a4 = int32(uint32(cg)>>22) & a3
	az = a4
	A = base.B2i32(a4 != a3)
	goto v
w:
	a5 = ch
	goto x
y:
	a6 = a5
	goto z
A:
	m.StepsLeft = d - 1
	cj = Fn1919(m, b)
	a = m.M
	d = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		O = az
		P = A
		Q = W
		R = X
		S = Y
		T = ax
		U = ay
		V = 0
		goto a
	}
	B = cj
	goto B
C:
	a7 = 0
	if B < a7 {
		aB = a7
		goto l
	}
	a8 = B & 16777215
	cm = *(*int32)(unsafe.Add(a, _consts[62]))
	if cm <= a8 {
		aB = 0
		goto l
	}
	cn = *(*int32)(unsafe.Add(a, uint32(a8<<4)+uint32(_consts[63])))
	aB = cn
l:
	co = *(*int32)(unsafe.Add(a, uint32(b)))
	o = aB
	v = co
	goto D
E:
	m.StepsLeft = d - 1
	Fn5939(m, c)
	a = m.M
	d = m.StepsLeft
	a9 = 1
	cq = m.G1
	if cq == a9 {
		O = B
		P = A
		Q = W
		R = X
		S = Y
		T = o
		U = v
		V = a9
		goto a
	}
	goto F
G:
	aC = 12
	ba = *(*int32)(unsafe.Add(a, uint32(b+aC)))
	*(*int32)(unsafe.Add(a, uint32(c+aC))) = ba
	bb = c & 3
	bc = *(*int32)(unsafe.Add(a, uint32(o+aC)))
	if c == 0 {
		goto b
	}
	if bb != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD&31 != 26 {
		goto b
	}
	if aD&127002 == 53274 {
		goto b
	}
	if aD&131072 != 0 {
		goto ak
	}
	bd = 1610612736
al:
	aE = bd
am:
	be = 66584576
	if aE&be != be {
		goto an
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(ct+16))))
	cv = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aF = cv
	bf = cu
ao:
	bg = aF + bc
	p = aF
	C = bb
	f = bg
	h = bc
	w = base.B2i32(bf-16 < bg)
	goto H
b:
	cs = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aE = cs
	goto am
ak:
	bd = 1879048193
	goto al
an:
	aF = ba
	bf = int32(uint32(aE)>>17)&508 + 12
	goto ao
I:
	if w != 0 {
		cA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
		Z = cA & 32
		goto J
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if c == 0 {
		aH = aG
		goto m
	}
	if C != 0 {
		aH = aG
		goto m
	}
	bh = aG & -1073754113
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	aH = bh
m:
	bi = c + 16
	if aH&8192 != 0 {
		goto ap
	}
	D = bi
aq:
	bj = b + 16
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cy&32 != 0 {
		goto ar
	}
	E = bj
as:
	if f == 0 {
		aq = E
		ar = D
		as = f
		at = h
		au = w
		goto f
	}
	if f == 0 {
		aq = E
		ar = D
		as = f
		at = h
		au = w
		goto f
	}
	base.MemoryCopy(m, D, E, f)
	aq = E
	ar = D
	as = f
	at = h
	au = w
	goto f
ap:
	cx = *(*int32)(unsafe.Add(a, uint32(bi)))
	D = cx
	goto aq
ar:
	cz = *(*int32)(unsafe.Add(a, uint32(bj)))
	E = cz
	goto as
K:
	if Z != 0 {
		ah = p
		ai = f
		aj = h
		n = Z
		goto c
	}
	q = b + 16
	goto L
M:
	aa = 0
	cD = m.G1
	if cD == 2 {
		goto at
	}
	r = p
	bk = aa
	bl = aa
	bm = aa
au:
	cM = m.G1
	if cM == 2 {
		goto av
	}
	ac = aa
aw:
	cT = m.G1
	if cT == 0 {
		goto ax
	}
	aI = bk
	i = bl
	bT = 0
ay:
	cW = m.G1
	if cW == 0 {
		goto az
	}
	aJ = bm
aA:
	cY = m.G1
	bq = 0
	if base.B2i32(cY == bq)|base.B2i32(ac == bq) != 0 {
		goto aB
	}
aC:
	c0 = m.G1
	if c0 == 0 {
		goto aD
	}
	ae = aJ
aE:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(ac == 1) != 0 {
		goto aF
	}
	aK = r
aG:
	c4 = m.G1
	if c4 == 0 {
		goto aH
	}
	bs = aK
	bt = ae
aI:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(ac == 2) != 0 {
		goto aJ
	}
aK:
	c7 = m.G1
	if c7 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dh = m.G1
	if dh == 1 {
		O = p
		P = C
		Q = f
		R = h
		S = q
		T = o
		U = v
		V = 2
		goto a
	}
	x = bu
	goto N
at:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 16
	cH = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(ab)))
	cJ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	r = cI
	bk = cL
	bl = cJ
	bm = cK
	goto au
g:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = aN
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aL
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aI
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 16
	bu = 0
	goto n
av:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	ac = cS
	goto aw
ax:
	cU = m.G0
	bn = cU - 32
	m.G0 = bn
	cV = *(*int32)(unsafe.Add(a, _consts[6]))
	aI = cV
	i = bn
	bT = base.I64_extend_i32_u(r)
	goto ay
az:
	bo = base.I32_wrap_i64(bT)
	ad = h + bo
	if uint32(bo) <= uint32(ad) {
		ae = ad
		goto aE
	}
	m.StepsLeft = d - 1
	cX = Fn2802(m)
	a = m.M
	d = m.StepsLeft
	if cX != 0 {
		bs = r
		bt = ad
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(i+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	bp = 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	aJ = ad
	goto aA
aB:
	m.StepsLeft = d - 1
	Fn2803(m, aI, 16871853, i)
	a = m.M
	d = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		aL = r
		aM = aJ
		aN = 0
		goto g
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.StepsLeft = d - 1
	c2 = Fn2944(m, ae)
	a = m.M
	d = m.StepsLeft
	br = 1
	c3 = m.G1
	if c3 == br {
		aL = r
		aM = ae
		aN = br
		goto g
	}
	aK = c2
	goto aG
aH:
	m.G0 = i + 32
	bu = aK
	goto n
aJ:
	m.StepsLeft = d - 1
	Fn2804(m)
	a = m.M
	d = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		aL = bs
		aM = bt
		aN = 2
		goto g
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if f == 0 {
		goto o
	}
	if f == 0 {
		goto o
	}
	base.MemoryCopy(m, x, q, f)
o:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = p
	ag = b + 12
	*(*int32)(unsafe.Add(a, uint32(ag))) = p
	*(*int32)(unsafe.Add(a, uint32(q))) = x
	dj = base.B2i32(b == 0)
	if b == 0 {
		ah = dj
		ai = ag
		aj = x
		n = q
		goto c
	}
	bv = b & 3
	if bv != 0 {
		ah = bv
		ai = ag
		aj = x
		n = q
		goto c
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)))
	bw = dk&-405505 | 8192
	*(*int32)(unsafe.Add(a, uint32(b))) = bw
	bx = bw
	by = ag
	goto P
Q:
	bz = 0
	bA = base.B2i32(C == bz) & base.B2i32(c != bz)
	if bA != 0 {
		goto aM
	}
aN:
	bB = 16
	aO = b + bB
	bC = c + bB
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if dn&32 != 0 {
		goto aO
	}
	bD = aO
aP:
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	y = aO
	F = base.B2i32(b == 0)
	j = bA
	ak = bC
	goto R
aM:
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dm&-405505 | 8192
	goto aN
aO:
	do = *(*int32)(unsafe.Add(a, uint32(aO)))
	bD = do
	goto aP
S:
	if F != 0 {
		al = F
		am = j
		an = ak
		ao = n
		goto j
	}
	if b&3 != 0 {
		al = F
		am = j
		an = ak
		ao = n
		goto j
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b+20)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	e = dq
	G = dr & 16
	goto T
U:
	if G == 0 {
		goto aQ
	}
	if j != 0 {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = e
	z = e & 3
	H = base.B2i32(e == 0)
	goto V
aQ:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = e
	J = j
	K = G
	L = n
	goto e
aR:
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if dt < 0 {
		J = j
		K = G
		L = n
		goto e
	}
	goto aS
W:
	if H != 0 {
		goto d
	}
	if z != 0 {
		goto d
	}
	goto X
Y:
	m.StepsLeft = d - 1
	Fn2819(m, c, e)
	a = m.M
	d = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		O = y
		P = e
		Q = j
		R = z
		S = H
		T = o
		U = v
		V = 3
		goto a
	}
	goto d
Z:
	if j != 0 {
		goto aT
	}
aU:
	dz = m.G0
	aP = dz - 16
	m.G0 = aP
	dA = *(*int32)(unsafe.Add(a, _consts[22]))
	if dA == 0 {
		goto aV
	}
aW:
	m.G0 = aP + 16
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if I&131072 != 0 {
		s = I
		goto h
	}
	if e == 0 {
		s = I
		goto h
	}
	if z != 0 {
		s = I
		goto h
	}
	bE = I | 131072
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	s = bE
h:
	dC = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if dC|s&262144 != 0 {
		J = s
		K = z
		L = H
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s | 262144
	bF = s
	goto aa
aT:
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dy | 4096
	goto aU
aV:
	dB = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = dB
	goto aW
ab:
	dE = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = dE & -1073754113
	ap = y
	aQ = e
	aR = J
	aS = K
	aT = L
	goto k
ac:
	bG = 20
	dG = *(*int32)(unsafe.Add(a, uint32(b+bG)))
	*(*int32)(unsafe.Add(a, uint32(c+bG))) = dG
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if dH&32 == 0 {
		ap = y
		aQ = al
		aR = am
		aS = an
		aT = ao
		goto k
	}
	dI = *(*int32)(unsafe.Add(a, uint32(y)))
	bH = dI
	goto ad
ae:
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(bI)
	*(*int32)(unsafe.Add(a, uint32(b+12))) = bI
	goto af
ag:
	bJ = 0
	dL = m.G1
	if dL == 2 {
		goto aX
	}
	t = c
	av = o
	bK = bJ
aY:
	dT = m.G1
	if dT == 2 {
		goto aZ
	}
	aV = bJ
a0:
	d0 = m.G1
	if d0 == 0 {
		goto a1
	}
	aw = av
	N = bK
a2:
	d5 = m.G1
	if N != 0 {
		goto a3
	}
	bM = 1
a4:
	if bM != 0 {
		goto a5
	}
	aY = N
a6:
	bO = 1
	ea = m.G1
	if ea != 0 {
		goto a7
	}
	aZ = aw<<(uint(bO)%32) | bO
a8:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(aV == 1) != 0 {
		goto a9
	}
i:
	en = m.G1
	if en == 1 {
		O = aq
		P = ar
		Q = as
		R = at
		S = au
		T = o
		U = v
		V = 4
		goto a
	}
	goto ah
aX:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 12
	dP = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	dR = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	t = dQ
	av = dS
	bK = dR
	goto aY
p:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bS
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = t
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = bR
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 12
	goto i
aZ:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	aV = dZ
	goto a0
a1:
	if av == 0 {
		goto ba
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(av+68)))
	aW = d1 & 16777215
	if 126 < uint32(aW) {
		goto bb
	}
	bL = aW
bc:
	d2 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d2&-532676609 | bL<<22
	goto i
bb:
	d3 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d3 | 532676608
	d4 = *(*int32)(unsafe.Add(a, _consts[64]))
	aw = aW
	N = d4
	goto a2
ba:
	bL = 0
	goto bc
a3:
	bM = d5
	goto a4
a5:
	d6 = m.G1
	bN = 0
	if base.B2i32(d6 == bN)|base.B2i32(aV == bN) != 0 {
		goto bd
	}
	aX = N
be:
	d9 = m.G1
	if d9 == 0 {
		goto bf
	}
bg:
	aY = aX
	goto a6
bd:
	m.StepsLeft = d - 1
	d7 = Fn6292(m, 16847122, 8)
	a = m.M
	d = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		bQ = aw
		bR = N
		bS = 0
		goto p
	}
	aX = d7
	goto be
bf:
	*(*int32)(unsafe.Add(a, _consts[64])) = aX
	goto bg
a7:
	aZ = aw
	goto a8
a9:
	m.StepsLeft = d - 1
	ec = Fn6853(m, t, aY, aZ)
	a = m.M
	d = m.StepsLeft
	bP = 1
	ed = m.G1
	if ed == bP {
		bQ = aZ
		bR = aY
		bS = bP
		goto p
	}
	goto i
ai:
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ep&-3145729 | v&3145728
	goto aj
}
func Fn6127(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ds, dt, du, dv, dw, e, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, dH, dI, O, X, c, a7, b1, an, b2, ao, Y, Z, aa, ab, dJ int32
	var dK, dL, dM, dN, dO, dP, f, dQ, b3, b4, a8, d, dR, b5, ac, dS int32
	var dT, dU, dV, dW, ad, dX, dY, dZ, d0, d1, g, b6, b7, a9, ba, d2 int32
	var d3, d4, d5, d6, d7, d8, ap, d9, b8, aq, ar, ea, b9, eb, ca, ec int32
	var ed, y, ee, as, bb, at, au, ef, cb, cc, av, aw, eg, cd, eh, ei int32
	var ce, ej, cf, bc, ek, el, cg, em, ch, ci, bd, be, en, eo, ep, eq int32
	var cj, D, er, ck, bf, bg, bh, bi, bj, es, et, eu, ev, ew, ex, ae int32
	var ey, ez, eA, eB, eC, eD, cl, cm, ax, ay, eE, cn, eF, eG, co, eH int32
	var cp, az, eI, cq, cr, eJ, eK, bk, bl, eL, eM, cs, bm, v, aA, bn int32
	var eN, bo, ct, E, cu, cv, F, bp, bq, br, bs, eO, bt, G, aB, eP int32
	var cw, cx, cy, bu, bv, eQ, eR, eS, bw, eT, P, bx, eU, z, A, w int32
	var x, eV, eW, eX, H, eY, eZ, e0, cz, aC, cA, by, bz, aD, e1, af int32
	var e2, e3, e4, e5, e6, ag, e7, e8, e9, fa, fb, h, cB, cC, bA, bB int32
	var fc, fd, fe, ff, fg, fh, fi, aE, fj, cD, aF, aG, fk, cE, fl, cF int32
	var fm, fn, B, fo, aH, bC, aI, aJ, fp, cG, cH, aK, aL, fq, cI, fr int32
	var fs, cJ, ft, cK, bD, fu, fv, cL, fw, cM, cN, bE, bF, fx, fy, fz int32
	var fA, cO, I, fB, cP, bG, bH, bI, bJ, bK, fC, fD, fE, fF, fG, fH int32
	var ah, fI, fJ, fK, fL, fM, fN, cQ, cR, aM, aN, fO, cS, fP, fQ, fR int32
	var cT, aO, fS, cU, cV, fT, fU, bL, fV, fW, bM, cW, fX, fY, aP, J int32
	var Q, aQ, K, aR, ai, fZ, f0, f1, aj, f2, f3, f4, aS, aT, aU, aV int32
	var f5, f6, f7, bN, f8, cX, L, cY, bO, R, bP, cZ, bQ, bR, f9, c0 int32
	var c1, bS, S, aW, ga, aX, gb, gc, gd, ge, gf, T, gg, gh, gi, gj int32
	var gk, gl, aY, N, C, bT, c2, c3, gm, gn, gp, gq, gr, gs, gt, bU int32
	var gu, gv, c4, c5, U, c6, ak, gw, gx, c7, gy, gz, bV, gA, c8, c9 int32
	var V, gB, aZ, gC, gD, da, gE, a0, gF, gG, a1, gH, bW, gI, db, gJ int32
	var a2, dc, gK, dd, de, al, gL, df, bX, gM, dg, dh, di, gN, gO, gP int32
	var gQ, gR, gS, W, gT, gU, gV, dj, gW, a3, gX, bY, gY, gZ, g0, dk int32
	var am, a4, bZ, dl, dm, g1, dn, a5, a6, do, b0, dp, g2, dq, dr, j int32
	var k, l, n, o, p, q, r, s, t, g3, g4, g5, g6, g7, g8, i int32
	var g9, ha, hb int32
	u = 0
	ds = m.G1
	if ds == 2 {
		goto t
	}
	O = l0
	X = l1
	c = l2
	a7 = u
	b1 = u
	an = u
	b2 = u
	ao = u
	Y = u
	Z = u
	aa = u
	ab = u
u:
	dJ = m.G1
	if dJ == 2 {
		goto v
	}
	f = u
w:
	dQ = m.G1
	if dQ == 0 {
		goto x
	}
	a8 = b1
	d = b2
y:
	dR = m.G1
	b5 = 0
	if base.B2i32(dR == b5)|base.B2i32(f == b5) != 0 {
		goto z
	}
A:
	eC = m.G1
	if eC == 0 {
		goto B
	}
	ax = a7
	ay = a8
C:
	eE = m.G1
	if ay != 0 {
		goto D
	}
	cn = 1
E:
	if cn != 0 {
		goto F
	}
	az = ax
G:
	eI = m.G1
	if eI == 0 {
		goto H
	}
	bm = az
	v = ay
	aA = an
	bn = ao
I:
	eN = m.G1
	if eN == 0 {
		goto J
	}
	ct = bn
K:
	E = X
	cu = bm
	cv = aA
	F = ct
	bp = Y
	bq = Z
	br = aa
	bs = ab
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = m.G1
	if eO == 0 {
		goto M
	}
	G = cu
	aB = cv
N:
	eP = m.G1
	if eP == 0 {
		goto O
	}
	bv = aB
P:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(f == 2) != 0 {
		goto Q
	}
	bw = G
R:
	eT = m.G1
	if eT == 0 {
		goto S
	}
T:
	P = bw
	bx = bv
U:
	eU = m.G1
	if eU == 0 {
		goto V
	}
	z = bp
	A = bq
	w = br
	x = bs
W:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(f == 3) != 0 {
		goto X
	}
	H = bx
Y:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(f == 4) != 0 {
		goto Z
	}
aa:
	e0 = m.G1
	if e0 == 0 {
		goto ab
	}
	by = E
	bz = P
	aD = F
ac:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(f == 5) != 0 {
		goto ad
	}
ae:
	fM = m.G1
	if fM == 0 {
		goto af
	}
	aM = by
	aN = bz
ag:
	fO = m.G1
	if aM != 0 {
		goto ah
	}
	cS = 1
ai:
	if cS != 0 {
		goto aj
	}
	aO = aN
ak:
	fS = m.G1
	if fS == 0 {
		goto al
	}
	aP = aM
	J = aO
	Q = v
	aQ = H
	K = aD
	aR = z
	ai = A
am:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(f == 7) != 0 {
		goto an
	}
	aj = aP
ao:
	f2 = m.G1
	if f2 == 0 {
		goto ap
	}
	aS = aQ
	aT = aR
	aU = w
	aV = x
aq:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(f == 8) != 0 {
		goto ar
	}
	bN = Q
as:
	f8 = m.G1
	if f8 == 0 {
		am = aj
		a4 = J
		bZ = bN
		dl = K
		dm = ai
		goto at
	}
	cX = aj
	L = J
	cY = bN
	bO = aS
	R = K
	bP = aT
	cZ = ai
	bQ = aU
	bR = aV
au:
	f9 = m.G1
	if f9 == 0 {
		goto av
	}
	bS = cX
	S = cY
	aW = cZ
aw:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(f == 9) != 0 {
		goto ax
	}
	a3 = bS
ay:
	gX = m.G1
	if gX != 0 {
		goto az
	}
	bY = a3 + L
aA:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(f == 10) != 0 {
		goto aB
	}
	dk = S
aC:
	am = a3
	a4 = L
	bZ = dk
	dl = R
	dm = aW
at:
	g1 = m.G1
	if g1 == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 48
	dw = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(e)))
	dy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dE = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dF = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dG = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dH = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = dx
	X = dI
	c = dy
	a7 = dz
	b1 = dA
	an = dB
	b2 = dC
	ao = dD
	Y = dE
	Z = dF
	aa = dG
	ab = dH
	goto u
a:
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = t
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 4
	g8 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = s
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 48
	m.StepsLeft = b
	return 0
v:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	f = dP
	goto w
x:
	b3 = m.G0
	b4 = b3 - 288
	m.G0 = b4
	a8 = b3
	d = b4
	goto y
z:
	ac = 0
	dS = m.G1
	if dS == 2 {
		goto aE
	}
	g = c
	b6 = ac
	b7 = ac
	a9 = ac
	ba = ac
aF:
	d2 = m.G1
	if d2 == 2 {
		goto aG
	}
	ap = ac
aH:
	d9 = m.G1
	if d9 == 0 {
		goto aI
	}
	aq = b6
	ar = b7
aJ:
	ea = m.G1
	if ar != 0 {
		goto aK
	}
	b9 = 1
aL:
	if b9 == 0 {
		D = aq
		goto b
	}
	eb = m.G1
	ca = 0
	if base.B2i32(eb == ca)|base.B2i32(ap == ca) != 0 {
		goto aM
	}
aN:
	ed = m.G1
	if ed == 0 {
		goto aO
	}
	as = aq
	bb = ar
	at = a9
	au = ba
aP:
	ef = m.G1
	if ef == 0 {
		goto aQ
	}
	av = as
	aw = bb
aR:
	eg = m.G1
	if aw != 0 {
		goto aS
	}
	cd = 1
aT:
	if cd != 0 {
		goto aU
	}
	bc = av
aV:
	ek = m.G1
	if ek == 0 {
		goto aW
	}
	ch = bc
	ci = aw
aX:
	bd = ch
	be = ci
aY:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(ap == 2) != 0 {
		goto aZ
	}
a0:
	ep = m.G1
	if ep == 0 {
		goto a1
	}
	cj = bd
a2:
	D = cj
b:
	er = m.G1
	ck = 3145728
	if base.B2i32(er == 0)&base.B2i32(D&ck == ck) != 0 {
		goto a3
	}
g:
	eB = m.G1
	if eB == 1 {
		j = X
		k = a7
		l = a8
		n = an
		o = ao
		p = Y
		q = Z
		r = aa
		s = ab
		t = 0
		goto a
	}
	goto A
aE:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 20
	dW = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(ad)))
	dY = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	g = dX
	b6 = d1
	b7 = dY
	a9 = d0
	ba = dZ
	goto aF
d:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = bj
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = g
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = bh
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 20
	goto g
aG:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	ap = d8
	goto aH
aI:
	b8 = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = b8
	ar = base.B2i32(b8&1074288640 == 0)
	goto aJ
aK:
	b9 = ea
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5885(m, g)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		bf = aq
		bg = ar
		bh = a9
		bi = ba
		bj = 0
		goto d
	}
	goto aN
aO:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if y&8192 == 0 {
		D = y
		goto b
	}
	if g == 0 {
		D = y
		goto b
	}
	if g&3 != 0 {
		D = y
		goto b
	}
	if y&1073745920 == 0 {
		D = y
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(g+12)))
	as = y
	bb = 1
	at = base.B2i32(uint32(y&532676608) < 12582912)
	au = ee
	goto aP
aQ:
	if at != 0 {
		bd = as
		be = bb
		goto aY
	}
	cb = 127
	cc = int32(uint32(as)>>22) & cb
	av = cc
	aw = base.B2i32(cc != cb)
	goto aR
aS:
	cd = eg
	goto aT
aU:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(ap == 1) != 0 {
		goto a4
	}
	cf = av
a5:
	bc = cf
	goto aV
a4:
	m.StepsLeft = b - 1
	ei = Fn1919(m, g)
	a = m.M
	b = m.StepsLeft
	ce = 1
	ej = m.G1
	if ej == ce {
		bf = av
		bg = aw
		bh = at
		bi = au
		bj = ce
		goto d
	}
	cf = ei
	goto a5
aW:
	m.StepsLeft = b - 1
	el = Fn1926(m, bc)
	a = m.M
	b = m.StepsLeft
	cg = el + 12
	em = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = cg
	ci = em
	goto aX
aZ:
	m.StepsLeft = b - 1
	Fn5875(m, g, au, 0, be)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		bf = bd
		bg = be
		bh = at
		bi = au
		bj = 2
		goto d
	}
	goto a0
a1:
	eq = *(*int32)(unsafe.Add(a, uint32(g)))
	cj = eq
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(g))) = D & -3145729
	goto g
B:
	eD = *(*int32)(unsafe.Add(a, uint32(c)))
	cl = 127
	cm = int32(uint32(eD)>>22) & cl
	ax = cm
	ay = base.B2i32(cm != cl)
	goto C
D:
	cn = eE
	goto E
F:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 1) != 0 {
		goto a6
	}
	cp = ax
a7:
	az = cp
	goto G
a6:
	m.StepsLeft = b - 1
	eG = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	co = 1
	eH = m.G1
	if eH == co {
		j = X
		k = ax
		l = ay
		n = an
		o = ao
		p = Y
		q = Z
		r = aa
		s = ab
		t = co
		goto a
	}
	cp = eG
	goto a7
H:
	cq = 0
	if az < cq {
		bk = cq
		goto h
	}
	cr = az & 16777215
	eJ = *(*int32)(unsafe.Add(a, _consts[62]))
	if eJ <= cr {
		bk = 0
		goto h
	}
	eK = *(*int32)(unsafe.Add(a, uint32(cr<<4)+uint32(_consts[63])))
	bk = eK
h:
	bl = c + 16
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eL&32 != 0 {
		goto a8
	}
	cs = bl
a9:
	bm = cs
	v = bl
	aA = base.B2i32(O <= 0)
	bn = bk
	goto I
a8:
	eM = *(*int32)(unsafe.Add(a, uint32(bl)))
	cs = eM
	goto a9
J:
	if aA != 0 {
		cX = X
		L = bm
		cY = v
		bO = aA
		R = bn
		bP = Y
		cZ = Z
		bQ = aa
		bR = ab
		goto au
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bo
	ct = bo
	goto K
M:
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = bt
	G = bt
	aB = base.B2i32(bt == 0)
	goto N
O:
	if aB != 0 {
		bu = aB
		goto i
	}
	cw = G & 3
	if cw != 0 {
		bu = cw
		goto i
	}
	cx = *(*int32)(unsafe.Add(a, uint32(G)))
	cy = base.B2i32(cx&31 == 5)
	if cx&31 == 5 {
		P = G
		bx = cy
		goto U
	}
	bu = cy
i:
	bv = bu
	goto P
Q:
	m.StepsLeft = b - 1
	eR = Fn4447(m, G, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		j = E
		k = G
		l = v
		n = bv
		o = F
		p = bp
		q = bq
		r = br
		s = bs
		t = 2
		goto a
	}
	bw = eR
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = bw
	goto T
V:
	z = d + 8
	A = d + 16
	w = base.B2i32(F == 0)
	x = d + 12
	goto W
X:
	m.StepsLeft = b - 1
	eW = Fn1953(m, c, P)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		j = E
		k = P
		l = v
		n = bx
		o = F
		p = z
		q = A
		r = w
		s = x
		t = 3
		goto a
	}
	H = eW
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn6198(m, P, A, w, x, z, H)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		j = E
		k = P
		l = v
		n = H
		o = F
		p = z
		q = A
		r = w
		s = x
		t = 4
		goto a
	}
	goto aa
ab:
	cz = E + 4
	aC = F + 1
	cA = base.B2i32(aC != O)
	if aC != O {
		E = cz
		cu = cA
		cv = H
		F = aC
		bp = z
		bq = A
		br = w
		bs = x
		goto L
	}
	by = cz
	bz = cA
	aD = aC
	goto ac
ad:
	af = 0
	e2 = m.G1
	if e2 == 2 {
		goto ba
	}
	h = c
	cB = af
	cC = af
	bA = af
	bB = af
bb:
	fc = m.G1
	if fc == 2 {
		goto bc
	}
	aE = af
bd:
	fj = m.G1
	if fj == 0 {
		goto be
	}
	aF = cB
	aG = cC
bf:
	fk = m.G1
	if aG != 0 {
		goto bg
	}
	cE = 1
bh:
	if cE == 0 {
		I = aF
		goto c
	}
	fl = m.G1
	cF = 0
	if base.B2i32(fl == cF)|base.B2i32(aE == cF) != 0 {
		goto bi
	}
bj:
	fn = m.G1
	if fn == 0 {
		goto bk
	}
	aH = aF
	bC = aG
	aI = bA
	aJ = bB
bl:
	fp = m.G1
	if fp == 0 {
		goto bm
	}
	aK = aH
	aL = bC
bn:
	fq = m.G1
	if aL != 0 {
		goto bo
	}
	cI = 1
bp:
	if cI != 0 {
		goto bq
	}
	bD = aK
br:
	fu = m.G1
	if fu == 0 {
		goto bs
	}
	cM = bD
	cN = aL
bt:
	bE = cM
	bF = cN
bu:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(aE == 2) != 0 {
		goto bv
	}
bw:
	fz = m.G1
	if fz == 0 {
		goto bx
	}
	cO = bE
by:
	I = cO
c:
	fB = m.G1
	cP = 3145728
	if base.B2i32(fB == 0)&base.B2i32(I&cP == cP) != 0 {
		goto bz
	}
j:
	fL = m.G1
	if fL == 1 {
		j = by
		k = bz
		l = v
		n = H
		o = aD
		p = z
		q = A
		r = w
		s = x
		t = 5
		goto a
	}
	goto ae
ba:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 20
	e6 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	e8 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	fb = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	h = e7
	cB = fb
	cC = e8
	bA = fa
	bB = e9
	goto bb
e:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = bK
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = h
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = bJ
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = bI
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 20
	goto j
bc:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	aE = fi
	goto bd
be:
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	aF = cD
	aG = base.B2i32(cD&1074288640 == 0)
	goto bf
bg:
	cE = fk
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn5885(m, h)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		bG = aF
		bH = aG
		bI = bA
		bJ = bB
		bK = 0
		goto e
	}
	goto bj
bk:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if B&8192 == 0 {
		I = B
		goto c
	}
	if h == 0 {
		I = B
		goto c
	}
	if h&3 != 0 {
		I = B
		goto c
	}
	if B&1073745920 == 0 {
		I = B
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aH = B
	bC = 1
	aI = base.B2i32(uint32(B&532676608) < 12582912)
	aJ = fo
	goto bl
bm:
	if aI != 0 {
		bE = aH
		bF = bC
		goto bu
	}
	cG = 127
	cH = int32(uint32(aH)>>22) & cG
	aK = cH
	aL = base.B2i32(cH != cG)
	goto bn
bo:
	cI = fq
	goto bp
bq:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(aE == 1) != 0 {
		goto bA
	}
	cK = aK
bB:
	bD = cK
	goto br
bA:
	m.StepsLeft = b - 1
	fs = Fn1919(m, h)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	ft = m.G1
	if ft == cJ {
		bG = aK
		bH = aL
		bI = aI
		bJ = aJ
		bK = cJ
		goto e
	}
	cK = fs
	goto bB
bs:
	m.StepsLeft = b - 1
	fv = Fn1926(m, bD)
	a = m.M
	b = m.StepsLeft
	cL = fv + 12
	fw = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = cL
	cN = fw
	goto bt
bv:
	m.StepsLeft = b - 1
	Fn5875(m, h, aJ, 0, bF)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		bG = bE
		bH = bF
		bI = aI
		bJ = aJ
		bK = 2
		goto e
	}
	goto bw
bx:
	fA = *(*int32)(unsafe.Add(a, uint32(h)))
	cO = fA
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(h))) = I & -3145729
	goto j
af:
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	cQ = 127
	cR = int32(uint32(fN)>>22) & cQ
	aM = base.B2i32(cR != cQ)
	aN = cR
	goto ag
ah:
	cS = fO
	goto ai
aj:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(f == 6) != 0 {
		goto bC
	}
	cT = aN
bD:
	aO = cT
	goto ak
bC:
	m.StepsLeft = b - 1
	fQ = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		j = aM
		k = aN
		l = v
		n = H
		o = aD
		p = z
		q = A
		r = w
		s = x
		t = 6
		goto a
	}
	cT = fQ
	goto bD
al:
	cU = 0
	if aO < cU {
		bL = cU
		goto k
	}
	cV = aO & 16777215
	fT = *(*int32)(unsafe.Add(a, _consts[62]))
	if fT <= cV {
		bL = 0
		goto k
	}
	fU = *(*int32)(unsafe.Add(a, uint32(cV<<4)+uint32(_consts[63])))
	bL = fU
k:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if fV&32 != 0 {
		goto bE
	}
	bM = v
bF:
	cW = *(*int32)(unsafe.Add(a, uint32(c+12)))
	fX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aP = fY
	J = bM
	Q = bM + cW
	aQ = fX
	K = bL
	aR = d + 16
	ai = cW
	goto am
bE:
	fW = *(*int32)(unsafe.Add(a, uint32(v)))
	bM = fW
	goto bF
an:
	m.StepsLeft = b - 1
	f0 = Fn6199(m, J, Q, K, aR, aQ, aP)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		j = aP
		k = J
		l = Q
		n = aQ
		o = K
		p = aR
		q = ai
		r = w
		s = x
		t = 7
		goto a
	}
	aj = f0
	goto ao
ap:
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aS = f4
	aT = f3
	aU = aj + J
	aV = d + 16
	goto aq
ar:
	m.StepsLeft = b - 1
	f6 = Fn6200(m, c, aU, Q, K, aV, aT, aS)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		j = aj
		k = J
		l = Q
		n = aS
		o = K
		p = aT
		q = ai
		r = aU
		s = aV
		t = 8
		goto a
	}
	bN = f6
	goto as
av:
	c0 = c + 12
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	bS = c0
	S = c1 + L
	aW = c1
	goto aw
ax:
	aX = 0
	gb = m.G1
	if gb == 2 {
		goto bG
	}
	aY = c
	N = L
	C = S
	bT = R
	c2 = aX
	c3 = aX
bH:
	gm = m.G1
	if gm == 2 {
		goto bI
	}
	bU = aX
bJ:
	gu = m.G1
	if gu == 0 {
		goto bK
	}
	U = c2
	c6 = aX
	ak = c3
bL:
	gw = m.G1
	if gw == 0 {
		goto bM
	}
bN:
	gx = m.G1
	c7 = 0
	if base.B2i32(gx == c7)|base.B2i32(bU == c7) != 0 {
		goto bO
	}
	bV = aY
bP:
	gA = m.G1
	if gA == 0 {
		goto bQ
	}
	c8 = U
bR:
	c9 = bV
	V = c8
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = m.G1
	if gB != 0 {
		goto bT
	}
	aZ = ak + 12
bU:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(bU == 1) != 0 {
		goto bV
	}
	a0 = aZ
bW:
	gF = m.G1
	if gF == 0 {
		goto bX
	}
	bW = V
bY:
	gI = m.G1
	if gI == 0 {
		al = bW
		goto f
	}
	db = bW
bZ:
	gJ = m.G1
	if gJ == 0 {
		goto b0
	}
	de = db
b1:
	al = de
f:
	gL = m.G1
	if gL != 0 {
		goto b2
	}
	df = al - N
b3:
	bX = df
l:
	gM = m.G1
	if gM == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gW = m.G1
	if gW == 1 {
		j = bS
		k = L
		l = S
		n = bO
		o = R
		p = bP
		q = aW
		r = bQ
		s = bR
		t = 9
		goto a
	}
	a3 = dj
	goto ay
bG:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 24
	gf = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(T)))
	gh = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(T)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(T)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(T)+16))
	gl = *(*int32)(unsafe.Add(a, uint32(T)+20))
	aY = gg
	N = gh
	C = gi
	bT = gj
	c2 = gk
	c3 = gl
	goto bH
n:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = di
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 4
	gS = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(W))) = dg
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = dh
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = ak
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 24
	dj = 0
	goto m
bI:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 4
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	bU = gt
	goto bJ
bK:
	gv = m.G0
	c4 = gv - 16
	m.G0 = c4
	c5 = 0
	U = c5
	c6 = base.B2i32(N == c5)
	ak = c4
	goto bL
bM:
	if c6 != 0 {
		bX = U
		goto l
	}
	if uint32(C) <= uint32(N) {
		bX = U
		goto l
	}
	goto bN
bO:
	m.StepsLeft = b - 1
	gy = Fn5956(m, aY)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		dg = aY
		dh = U
		di = 0
		goto n
	}
	bV = gy
	goto bP
bQ:
	if bV != 0 {
		db = U
		goto bZ
	}
	c8 = N
	goto bR
bT:
	aZ = c9
	goto bU
bV:
	m.StepsLeft = b - 1
	gD = Fn1962(m, V, C, aZ, bT)
	a = m.M
	b = m.StepsLeft
	da = 1
	gE = m.G1
	if gE == da {
		dg = aZ
		dh = V
		di = da
		goto n
	}
	a0 = gD
	goto bW
bX:
	if uint32(a0-9) < 5 {
		goto o
	}
	if a0 == 0 {
		goto o
	}
	if a0 != 32 {
		al = V
		goto f
	}
o:
	gG = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	a1 = V + gG
	gH = base.B2i32(uint32(a1) < uint32(C))
	if uint32(a1) < uint32(C) {
		c9 = gH
		V = a1
		goto bS
	}
	bW = a1
	goto bY
b0:
	a2 = N
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if dc != 0 {
		goto b6
	}
b7:
	dd = a2 + 1
	if dd != C {
		a2 = dd
		goto b5
	}
	de = C
	goto b1
b6:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+uint32(_consts[65]))))
	if gK == 0 {
		al = a2
		goto f
	}
	goto b7
b2:
	df = al
	goto b3
b4:
	m.G0 = ak + 16
	dj = bX
	goto m
az:
	bY = bO
	goto aA
aB:
	m.StepsLeft = b - 1
	gZ = Fn6202(m, c, bY, S, R)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		j = a3
		k = L
		l = S
		n = bY
		o = R
		p = bP
		q = aW
		r = bQ
		s = bR
		t = 10
		goto a
	}
	dk = gZ
	goto aC
aD:
	if am <= 0 {
		goto b8
	}
p:
	dn = dm - bZ
	if am <= 0 {
		a6 = dn
		goto q
	}
	a5 = dn - am
	if a5 == 0 {
		a6 = a5
		goto q
	}
	base.MemoryCopy(m, a4, am+a4, a5)
	a6 = a5
q:
	do = 12
	*(*int32)(unsafe.Add(a, uint32(c+do))) = a6
	b0 = *(*int32)(unsafe.Add(a, uint32(dl+do)))
	dp = a4 + a6
	g2 = 0
	*(*uint8)(unsafe.Add(a, uint32(dp))) = uint8(g2)
	if b0 < 2 {
		goto r
	}
	if b0 == 0 {
		goto r
	}
	base.MemoryFill(m, dp, int32(0), b0)
r:
	if O <= 0 {
		goto s
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if dq&3145728 == 1048576 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dq & -3145729
s:
	dr = c
b9:
	m.G0 = d + 288
	m.StepsLeft = b
	return dr
b8:
	if bZ <= 0 {
		dr = 2
		goto b9
	}
	goto p
	goto p
}
func Fn6148(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, cu, cv, cw, cx, cy, E, cz, cA, cB, cC, cD, cE, c, k, bh int32
	var U, bi, o, cF, cG, cH, cI, cJ, cK, cL, d, cM, cN, bj, ai, p int32
	var cO, bk, cP, bl, aD, cQ, bm, aE, cR, cS, cT, cU, cV, F, cW, cX int32
	var cY, cZ, c0, c1, aj, ak, aF, al, aG, bn, c2, V, c3, c4, c5, c6 int32
	var c7, c8, c9, aH, da, bo, aI, db, dc, r, dd, de, bp, W, df, aJ int32
	var aK, bq, dg, aL, br, dh, bs, di, dj, bt, bu, bv, bw, dk, dl, dm int32
	var dn, do, dp, G, dq, dr, ds, bx, dt, X, du, dv, by, bz, bA, am int32
	var dw, aM, dx, dy, dz, dA, dB, H, dC, dD, dE, dF, dG, dH, an, ao int32
	var aN, ap, aO, bB, dI, Y, dJ, dK, dL, dM, dN, dO, dP, aP, dQ, bC int32
	var aQ, dR, dS, s, dT, dU, bD, Z, dV, aR, aS, bE, dW, aT, bF, dX int32
	var bG, dY, dZ, bH, bI, bJ, bK, d0, d1, d2, d3, d4, d5, I, d6, d7 int32
	var d8, bL, bM, d9, aa, ea, bN, bO, l, u, eb, ec, bP, bQ, bR, aU int32
	var ed, aV, ee, ef, eg, eh, ei, aq, ej, ek, el, em, ar, aW, aX, aY int32
	var en, eo, ep, eq, er, es, et, eu, bS, bT, bU, ev, ew, bV, ex, ey int32
	var ez, eA, eB, eC, eD, as, eE, eF, eG, bW, eH, at, eI, eJ, eK, J int32
	var eL, y, eM, eN, eO, eP, bX, eQ, eR, aZ, eS, bY, eT, a0, eU, eV int32
	var bZ, K, eW, eX, b0, eY, eZ, b1, b2, a1, e0, e1, z, e2, e3, e4 int32
	var b3, e5, b4, a2, e6, b5, L, au, ab, e7, e8, e9, ac, fa, fb, fc int32
	var N, v, O, fd, b6, fe, ff, ad, fg, b7, b8, P, q, b9, fh, ca int32
	var fi, a3, a4, fj, A, ae, fk, fl, fm, t, fn, fo, fp, fq, B, fr int32
	var fs, ft, C, fu, fv, fw, av, fx, fy, fz, a5, fA, n, aw, af, ag int32
	var D, fB, fC, ax, fD, fE, fF, w, fG, fH, fI, ay, ah, fJ, cb, fK int32
	var fL, x, fM, fN, fO, fP, fQ, fR, cc, fS, fT, a6, az, fU, fV, fW int32
	var fX, fY, fZ, f0, a7, f1, cd, f2, f3, a8, f4, f5, ce, f6, cf, cg int32
	var f7, f8, f9, ga, gb, gc, ch, gd, ge, gf, gg, gh, gi, gj, aA, Q int32
	var gk, ci, gl, gm, R, gn, gp, gq, gr, gs, gt, cj, gu, gv, a9, aB int32
	var gw, gx, gy, gz, gA, gB, gC, ba, gD, ck, gE, gF, bb, gG, gH, cl int32
	var gI, cm, cn, gJ, gK, gL, gM, gN, gO, co, gP, gQ, gR, gS, gT, gU int32
	var gV, gW, cp, bc, cq, cr, cs, ct, gX, bd, aC, be, bf, bg, gY, gZ int32
	var g0, e, f, g, h, i, j, g1, g2, g3, g4, g5, g6, S, g7, g8 int32
	var g9 int32
	_, _ = f5, gH
	T = 0
	cu = m.G1
	if cu == 2 {
		goto x
	}
	c = l0
	k = l1
	bh = T
	U = T
	bi = T
	o = T
y:
	cF = m.G1
	if cF == 2 {
		goto z
	}
	d = T
A:
	cM = m.G1
	if cM == 0 {
		goto B
	}
	ai = bh
	p = bi
C:
	cO = m.G1
	if cO == 0 {
		goto D
	}
	aD = ai
E:
	cQ = m.G1
	bm = 0
	if base.B2i32(cQ == bm)|base.B2i32(d == bm) != 0 {
		goto F
	}
	X = aD
G:
	du = m.G1
	if du == 0 {
		goto H
	}
	am = X
f:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(d == 1) != 0 {
		goto I
	}
	aa = am
J:
	ea = m.G1
	if ea == 0 {
		goto K
	}
	bO = U
L:
	l = aa
	u = bO
g:
	eb = m.G1
	if eb == 0 {
		goto M
	}
	aU = k
N:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(d == 2) != 0 {
		goto O
	}
	at = aU
P:
	eI = m.G1
	if eI == 0 {
		goto Q
	}
	L = at
	au = l
	ab = u
R:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(d == 3) != 0 {
		goto S
	}
	ac = au
T:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(d == 4) != 0 {
		goto U
	}
V:
	fc = m.G1
	if fc == 0 {
		P = L
		q = ac
		b9 = ab
		goto W
	}
	N = L
	v = ac
	O = ab
b:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(d == 5) != 0 {
		goto X
	}
	ad = N
Y:
	fg = m.G1
	if fg == 0 {
		goto Z
	}
	b8 = O
aa:
	P = ad
	q = v
	b9 = b8
W:
	fh = m.G1
	if fh == 0 {
		goto ab
	}
	A = b9
	ae = o
ac:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(d == 6) != 0 {
		goto ad
	}
	t = P
ae:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(d == 7) != 0 {
		goto af
	}
ag:
	fp = m.G1
	if fp == 0 {
		goto ah
	}
	B = ae
ai:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(d == 8) != 0 {
		goto aj
	}
	C = A
ak:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(d == 9) != 0 {
		goto al
	}
am:
	fw = m.G1
	if fw == 0 {
		goto an
	}
	av = c
ao:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(d == 10) != 0 {
		goto ap
	}
	a5 = av
aq:
	fA = m.G1
	if fA == 0 {
		bc = a5
		cq = t
		cr = q
		cs = C
		ct = B
		goto ar
	}
	n = a5
	aw = t
	af = q
	ag = C
	D = B
c:
	fB = m.G1
	if fB == 0 {
		goto as
	}
	ax = aw
at:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(d == 11) != 0 {
		goto au
	}
	w = af
av:
	fG = m.G1
	if fG == 0 {
		goto aw
	}
	ay = ax
	ah = ag
ax:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(d == 12) != 0 {
		goto ay
	}
	x = ay
az:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(d == 13) != 0 {
		goto aA
	}
aB:
	gh = m.G1
	if gh == 0 {
		goto aC
	}
	aA = ah
	Q = D
aD:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(d == 14) != 0 {
		goto aE
	}
	R = aA
aF:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(d == 15) != 0 {
		goto aG
	}
aH:
	gT = m.G1
	if gT == 0 {
		goto aI
	}
aJ:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(d == 16) != 0 {
		goto aK
	}
	cp = n
aL:
	bc = cp
	cq = x
	cr = w
	cs = R
	ct = Q
ar:
	gX = m.G1
	if gX == 0 {
		goto aM
	}
	bd = bc
	aC = cq
	be = cr
	bf = cs
	bg = ct
h:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(d == 17) != 0 {
		goto aN
	}
aO:
	g0 = m.G1
	if g0 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 24
	cy = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(E)))
	cA = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(E)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(E)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c = cz
	k = cE
	bh = cA
	U = cB
	bi = cC
	o = cD
	goto y
a:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = j
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(S))) = e
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = i
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 24
	m.StepsLeft = b
	return 0
z:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	d = cL
	goto A
B:
	cN = m.G0
	bj = cN - 32
	m.G0 = bj
	ai = base.B2i32(k == 0)
	p = bj
	goto C
D:
	if ai != 0 {
		am = ai
		goto f
	}
	bk = k & 3
	if bk != 0 {
		am = bk
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(k)))
	bl = base.B2i32(2 <= uint32(cP&31-5))
	if bl != 0 {
		aD = bl
		goto E
	}
	l = k
	u = U
	goto g
F:
	aE = 0
	cR = m.G1
	if cR == 2 {
		goto aQ
	}
	aj = k
	ak = 5
	aF = 16845851
	al = 3377
	aG = aE
	bn = aE
aR:
	c2 = m.G1
	if c2 != 0 {
		goto aS
	}
	V = 2
aT:
	c3 = m.G1
	if c3 == 2 {
		goto aU
	}
	aH = aE
aV:
	da = m.G1
	bo = 0
	if base.B2i32(da == bo)|base.B2i32(aH == bo) != 0 {
		goto aW
	}
	r = aG
aX:
	dd = m.G1
	if dd == 0 {
		goto aY
	}
	aL = ak
	br = V
aZ:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(aH == 1) != 0 {
		goto a0
	}
a1:
	dj = m.G1
	if dj == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dt = m.G1
	if dt == 1 {
		e = c
		f = k
		g = aD
		h = U
		i = o
		j = 0
		goto a
	}
	X = bx
	goto G
j:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = bw
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aj
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bv
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = bu
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 24
	bx = 0
	goto i
aQ:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 24
	cV = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(F)))
	cX = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	aj = cW
	ak = cX
	aF = cY
	al = cZ
	aG = c0
	bn = c1
	goto aR
aS:
	V = bn
	goto aT
aU:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	aH = c9
	goto aV
aW:
	aI = 0
	m.StepsLeft = b - 1
	db = Fn7115(m, aj, al, aI, aI)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		bt = ak
		bu = V
		bv = aG
		bw = aI
		goto j
	}
	r = db
	goto aX
aY:
	switch r - 2 {
	case 0, 8:
		bq = V
		goto a3
	default:
	}
	if r == 0 {
		goto k
	}
	if r&3 != 0 {
		goto k
	}
	de = *(*int32)(unsafe.Add(a, uint32(r)))
	aJ = V
	aK = de & 31
l:
	if aK != ak {
		goto a4
	}
	bq = r
a3:
	bx = bq
	goto i
a4:
	m.StepsLeft = b - 1
	dg = Fn6300(m, al)
	a = m.M
	b = m.StepsLeft
	aL = dg
	br = aJ
	goto aZ
k:
	bp = 1
	W = base.I32_rotl(r, int32(31))
	if base.B2i32(uint32(W) <= 5)&(int32(base.Ui32(int32(43))>>(uint(W)%32))&bp) == 0 {
		aJ = W
		aK = r&bp | 20
		goto l
	}
	df = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[66])))
	aJ = W
	aK = df
	goto l
a0:
	m.StepsLeft = b - 1
	Fn2392(m, aj, aF, aL, r)
	a = m.M
	b = m.StepsLeft
	bs = 1
	di = m.G1
	if di == bs {
		bt = aL
		bu = br
		bv = r
		bw = bs
		goto j
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	dv = base.B2i32(X != 2)
	if X != 2 {
		l = X
		u = dv
		goto g
	}
	by = 2
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	bA = base.B2i32(bz&31 == 6)
	if bz&31 == 6 {
		N = k
		v = by
		O = bA
		goto b
	}
	bd = c
	aC = k
	be = by
	bf = bA
	bg = o
	goto h
I:
	aM = 0
	dx = m.G1
	if dx == 2 {
		goto a5
	}
	an = k
	ao = 5
	aN = 16845851
	ap = 3377
	aO = aM
	bB = aM
a6:
	dI = m.G1
	if dI != 0 {
		goto a7
	}
	Y = 2
a8:
	dJ = m.G1
	if dJ == 2 {
		goto a9
	}
	aP = aM
ba:
	dQ = m.G1
	bC = 0
	if base.B2i32(dQ == bC)|base.B2i32(aP == bC) != 0 {
		goto bb
	}
	s = aO
bc:
	dT = m.G1
	if dT == 0 {
		goto bd
	}
	aT = ao
	bF = Y
be:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(aP == 1) != 0 {
		goto bf
	}
bg:
	dZ = m.G1
	if dZ == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bM = 1
	d9 = m.G1
	if d9 == bM {
		e = c
		f = k
		g = am
		h = U
		i = o
		j = bM
		goto a
	}
	aa = bL
	goto J
n:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = bK
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(I))) = an
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = bJ
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bI
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 24
	bL = 0
	goto m
a5:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 24
	dB = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(H)))
	dD = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(H)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(H)+20))
	an = dC
	ao = dD
	aN = dE
	ap = dF
	aO = dG
	bB = dH
	goto a6
a7:
	Y = bB
	goto a8
a9:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	aP = dP
	goto ba
bb:
	aQ = 0
	m.StepsLeft = b - 1
	dR = Fn7115(m, an, ap, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		bH = ao
		bI = Y
		bJ = aO
		bK = aQ
		goto n
	}
	s = dR
	goto bc
bd:
	switch s - 2 {
	case 0, 8:
		bE = Y
		goto bi
	default:
	}
	if s == 0 {
		goto o
	}
	if s&3 != 0 {
		goto o
	}
	dU = *(*int32)(unsafe.Add(a, uint32(s)))
	aR = Y
	aS = dU & 31
p:
	if aS != ao {
		goto bj
	}
	bE = s
bi:
	bL = bE
	goto m
bj:
	m.StepsLeft = b - 1
	dW = Fn6300(m, ap)
	a = m.M
	b = m.StepsLeft
	aT = dW
	bF = aR
	goto be
o:
	bD = 1
	Z = base.I32_rotl(s, int32(31))
	if base.B2i32(uint32(Z) <= 5)&(int32(base.Ui32(int32(43))>>(uint(Z)%32))&bD) == 0 {
		aR = Z
		aS = s&bD | 20
		goto p
	}
	dV = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[66])))
	aR = Z
	aS = dV
	goto p
bf:
	m.StepsLeft = b - 1
	Fn2392(m, an, aN, aT, s)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dY = m.G1
	if dY == bG {
		bH = aT
		bI = bF
		bJ = s
		bK = bG
		goto n
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bN = base.B2i32(aa == 2)
	if aa == 2 {
		bd = c
		aC = k
		be = aa
		bf = bN
		bg = o
		goto h
	}
	bO = bN
	goto L
M:
	ec = base.B2i32(l == 0)
	if l == 0 {
		N = ec
		v = l
		O = u
		goto b
	}
	bP = l & 3
	if bP != 0 {
		N = bP
		v = l
		O = u
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	bR = base.B2i32(bQ&31 != 6)
	if bQ&31 != 6 {
		N = bR
		v = l
		O = u
		goto b
	}
	aU = bR
	goto N
O:
	aV = 0
	ee = m.G1
	if ee == 2 {
		goto bk
	}
	ar = l
	aW = c
	aX = aV
	aY = aV
bl:
	en = m.G1
	eo = m.G1
	if eo == 2 {
		goto bm
	}
	bS = aV
bn:
	if base.B2i32(en == 0)|base.B2i32(bS == 0) != 0 {
		goto bo
	}
	bV = ar
bp:
	ex = m.G1
	if ex == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	eH = m.G1
	if eH == 1 {
		e = c
		f = aU
		g = l
		h = u
		i = o
		j = 2
		goto a
	}
	at = bW
	goto P
bk:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 16
	ei = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(aq)))
	ek = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	el = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	em = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = ej
	aW = ek
	aX = el
	aY = em
	goto bl
br:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = bU
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aY
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 16
	bW = 0
	goto q
bm:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	bS = eu
	goto bn
bo:
	bT = 1
	bU = 0
	m.StepsLeft = b - 1
	ev = Fn5310(m, ar, aW, aX, aY, bT, bU)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == bT {
		goto br
	}
	bV = ev
	goto bp
bq:
	bW = bV
	goto q
Q:
	eJ = base.B2i32(at < 0)
	if at < 0 {
		n = c
		aw = eJ
		af = l
		ag = u
		D = o
		goto c
	}
	eK = m.G0
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(eK-16)+12)) = J
	eL = *(*int32)(unsafe.Add(a, uint32(J+8)))
	y = eL
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = *(*int32)(unsafe.Add(a, uint32(y)))
	if eM != 0 {
		goto bt
	}
bu:
	eO = *(*int32)(unsafe.Add(a, uint32(y+16)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	if eP&2147418113 == 1717960705 {
		goto bv
	}
	bX = y + 28
	eQ = *(*int32)(unsafe.Add(a, uint32(J)))
	eR = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if uint32(bX) < uint32(eQ+eR<<2) {
		y = bX
		goto bs
	}
d:
	b1 = J + 68
bw:
	b2 = 2
	a1 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if a1 == 0 {
		z = b2
		goto r
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if e0&126976 != 8192 {
		z = b2
		goto r
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	z = e1
r:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if e2&32 != 0 {
		goto bx
	}
	b3 = z + 36
	e5 = *(*int32)(unsafe.Add(a, uint32(z+28)))
	b4 = b3
	a2 = b3 + e5<<2
by:
	e6 = *(*int32)(unsafe.Add(a, uint32(a2)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	L = b5
	au = e6 - b5
	ab = a2
	goto R
s:
	b1 = K - 8
	goto bw
e:
	eW = *(*int32)(unsafe.Add(a, uint32(J - -64)))
	if eW == K {
		goto d
	}
	eX = *(*int32)(unsafe.Add(a, uint32(K)))
	b0 = 5
	if eX&b0 != b0 {
		goto s
	}
	eY = *(*int32)(unsafe.Add(a, uint32(K+4)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+1)))
	if eZ&1 == 0 {
		goto s
	}
	goto d
bv:
	eV = *(*int32)(unsafe.Add(a, uint32(y+8)))
	bZ = *(*int32)(unsafe.Add(a, uint32(eV+4)))
	if bZ == 0 {
		goto d
	}
	K = bZ
	goto e
bz:
	aZ = *(*int32)(unsafe.Add(a, uint32(y+16)))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if eS&2 != 0 {
		K = aZ
		goto e
	}
	bY = aZ
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bY-4)))
	a0 = eT & -4
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if eU&2 == 0 {
		bY = a0
		goto bA
	}
	K = a0
	goto e
bt:
	eN = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if eN != 0 {
		goto bz
	}
	goto bu
bx:
	e3 = *(*int32)(unsafe.Add(a, uint32(z+44)))
	e4 = *(*int32)(unsafe.Add(a, uint32(z+48)))
	b4 = e3
	a2 = e4
	goto by
S:
	m.StepsLeft = b - 1
	e8 = Fn5976(m, c, L, au)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		e = c
		f = L
		g = au
		h = ab
		i = o
		j = 3
		goto a
	}
	ac = e8
	goto T
U:
	m.StepsLeft = b - 1
	Fn5962(m, ac, c)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		e = c
		f = L
		g = ac
		h = ab
		i = o
		j = 4
		goto a
	}
	goto V
X:
	b6 = 0
	m.StepsLeft = b - 1
	fe = Fn6012(m, c, v, b6, b6)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		e = c
		f = N
		g = v
		h = O
		i = o
		j = 5
		goto a
	}
	ad = fe
	goto Y
Z:
	b7 = base.B2i32(ad < 0)
	if ad < 0 {
		n = c
		aw = ad
		af = v
		ag = b7
		D = o
		goto c
	}
	b8 = b7
	goto aa
ab:
	ca = 12
	fi = *(*int32)(unsafe.Add(a, uint32(q+ca)))
	a3 = fi + P
	a4 = c + ca
	fj = *(*int32)(unsafe.Add(a, uint32(a4)))
	if fj < a3 {
		n = c
		aw = P
		af = q
		ag = a3
		D = a4
		goto c
	}
	A = a3
	ae = a4
	goto ac
ad:
	m.StepsLeft = b - 1
	fl = Fn5976(m, c, 0, P)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		e = c
		f = P
		g = q
		h = A
		i = ae
		j = 6
		goto a
	}
	t = fl
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5962(m, t, c)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		e = c
		f = t
		g = q
		h = A
		i = ae
		j = 7
		goto a
	}
	goto ag
ah:
	fq = *(*int32)(unsafe.Add(a, uint32(ae)))
	B = fq - A
	goto ai
aj:
	m.StepsLeft = b - 1
	fs = Fn5976(m, c, A, B)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		e = c
		f = t
		g = q
		h = A
		i = B
		j = 8
		goto a
	}
	C = fs
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5962(m, C, c)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		e = c
		f = t
		g = q
		h = C
		i = B
		j = 9
		goto a
	}
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = t
	av = p + 16
	goto ao
ap:
	m.StepsLeft = b - 1
	fy = Fn1416(m, 3, av)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		e = av
		f = t
		g = q
		h = C
		i = B
		j = 10
		goto a
	}
	a5 = fy
	goto aq
as:
	fC = *(*int32)(unsafe.Add(a, _consts[5]))
	ax = fC
	goto at
au:
	m.StepsLeft = b - 1
	fE = Fn5911(m, ax, n)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		e = n
		f = ax
		g = af
		h = ag
		i = D
		j = 11
		goto a
	}
	w = fE
	goto av
aw:
	fH = *(*int32)(unsafe.Add(a, _consts[4]))
	fI = *(*int32)(unsafe.Add(a, _consts[5]))
	ay = fI
	ah = fH
	goto ax
ay:
	cb = 0
	m.StepsLeft = b - 1
	fK = Fn5881(m, ay, cb, cb, ah)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		e = n
		f = ay
		g = w
		h = ah
		i = D
		j = 12
		goto a
	}
	x = fK
	goto az
aA:
	fN = m.G1
	if fN == 2 {
		goto bB
	}
	a6 = x
	az = n
bC:
	fU = m.G1
	if fU == 2 {
		goto bD
	}
	a7 = 0
bE:
	f1 = m.G1
	cd = 0
	if base.B2i32(f1 == cd)|base.B2i32(a7 == cd) != 0 {
		goto bF
	}
	a8 = az
bG:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(a7 == 1) != 0 {
		goto bH
	}
t:
	gg = m.G1
	if gg == 1 {
		e = n
		f = x
		g = w
		h = ah
		i = D
		j = 13
		goto a
	}
	goto aB
bB:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 8
	fR = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(cc)))
	fT = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	a6 = fS
	az = fT
	goto bC
u:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = cg
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = a6
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = cf
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 8
	goto t
bD:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	a7 = f0
	goto bE
bF:
	m.StepsLeft = b - 1
	f2 = Fn1919(m, az)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		cf = az
		cg = 0
		goto u
	}
	a8 = f2
	goto bG
bH:
	m.StepsLeft = b - 1
	f5 = Fn1948(m, a6, a8)
	a = m.M
	b = m.StepsLeft
	ce = 1
	f6 = m.G1
	if f6 == ce {
		cf = a8
		cg = ce
		goto u
	}
	goto t
aC:
	gi = *(*int32)(unsafe.Add(a, _consts[4]))
	gj = *(*int32)(unsafe.Add(a, _consts[5]))
	aA = gj
	Q = gi
	goto aD
aE:
	ci = 0
	m.StepsLeft = b - 1
	gl = Fn5881(m, aA, ci, ci, Q)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		e = n
		f = x
		g = w
		h = aA
		i = Q
		j = 14
		goto a
	}
	R = gl
	goto aF
aG:
	gp = m.G1
	if gp == 2 {
		goto bI
	}
	a9 = R
	aB = n
bJ:
	gw = m.G1
	if gw == 2 {
		goto bK
	}
	ba = 0
bL:
	gD = m.G1
	ck = 0
	if base.B2i32(gD == ck)|base.B2i32(ba == ck) != 0 {
		goto bM
	}
	bb = aB
bN:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(ba == 1) != 0 {
		goto bO
	}
v:
	gS = m.G1
	if gS == 1 {
		e = n
		f = x
		g = w
		h = R
		i = Q
		j = 15
		goto a
	}
	goto aH
bI:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 8
	gt = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(cj)))
	gv = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	a9 = gu
	aB = gv
	goto bJ
w:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = cn
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(co))) = a9
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = cm
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 8
	goto v
bK:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	ba = gC
	goto bL
bM:
	m.StepsLeft = b - 1
	gE = Fn1919(m, aB)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		cm = aB
		cn = 0
		goto w
	}
	bb = gE
	goto bN
bO:
	m.StepsLeft = b - 1
	gH = Fn1948(m, a9, bb)
	a = m.M
	b = m.StepsLeft
	cl = 1
	gI = m.G1
	if gI == cl {
		cm = bb
		cn = cl
		goto w
	}
	goto v
aI:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(p))) = w
	goto aJ
aK:
	m.StepsLeft = b - 1
	gV = Fn1416(m, 3, p)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		e = n
		f = x
		g = w
		h = R
		i = Q
		j = 16
		goto a
	}
	cp = gV
	goto aL
aM:
	m.G0 = p + 32
	m.StepsLeft = b
	return bc
aN:
	m.StepsLeft = b - 1
	Fn2348(m, aC, 6)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		e = bd
		f = aC
		g = be
		h = bf
		i = bg
		j = 17
		goto a
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6235(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bP, bQ, bR, bS, bT, h, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, U, f, aV, aW, aw, V, ax, W, aX, X, Y, Z int32
	var aa, b7, b8, b9, ca, cb, cc, cd, g, ce, aY, cf, ay, ah, az, Q int32
	var cg, aZ, ab, a0, R, ai, aA, aj, ch, a1, ci, cj, ck, cl, cm, cn int32
	var co, ak, cp, cq, cr, cs, ct, cu, cv, cw, a2, a3, cx, cy, a4, cz int32
	var cA, cB, cC, cD, cE, a5, cF, cG, cH, cI, cJ, a6, cK, c, a7, cL int32
	var al, cM, a8, cN, cO, a9, D, ba, E, F, G, bb, bc, aB, am, bd int32
	var cP, cQ, cR, be, bf, bg, cS, aC, aD, i, cT, cU, cV, aE, cW, bh int32
	var bi, bj, H, bk, aF, J, cX, cY, bl, bm, cZ, ac, S, c0, bn, c1 int32
	var c2, c3, aG, an, I, c4, c5, c6, K, c7, c8, bo, c9, aH, ao, ap int32
	var da, db, dc, bp, aI, aJ, dd, bq, L, d, N, O, x, y, z, A int32
	var B, C, de, aq, df, dg, dh, di, dj, ad, dk, dl, dm, dn, do, aK int32
	var aL, ar, br, bs, dp, dq, dr, ds, dt, du, dv, bt, dw, dx, aM, bu int32
	var dy, dz, dA, aN, aO, dB, bv, dC, dD, bw, dE, dF, dG, dH, dI, dJ int32
	var dK, ae, dL, dM, dN, bx, dO, e, dP, by, dQ, dR, aP, T, as, dS int32
	var aQ, aR, dT, dU, aS, dV, P, dW, dX, dY, dZ, d0, af, d1, bz, d2 int32
	var d3, d4, d5, d6, d7, d8, d9, at, ea, eb, ec, ed, ee, ef, eg, eh int32
	var bA, ei, ej, ek, el, em, en, eo, bB, ep, eq, er, es, et, bC, eu int32
	var bD, ag, ev, ew, ex, bE, bF, ey, ez, eA, eB, eC, eD, eE, eF, au int32
	var eG, eH, eI, eJ, eK, eL, eM, eN, bG, eO, eP, eQ, eR, eS, eT, eU int32
	var bH, eV, eW, eX, eY, eZ, bI, e0, bJ, aT, e1, e2, e3, e4, e5, e6 int32
	var e7, e8, av, e9, fa, fb, fc, fd, fe, ff, fg, bK, fh, fi, fj, fk int32
	var fl, fm, fn, bL, fo, fp, fq, fr, fs, bM, ft, bN, fu, fv, bO, aU int32
	var fw, fx, fy, fz, j, k, l, n, o, p, q, r, s, t, u, fA int32
	var fB, fC, fD, fE, fF, v, fG, fH, fI int32
	w = 0
	bP = m.G1
	if bP == 2 {
		goto k
	}
	U = l0
	f = l1
	aV = w
	aW = w
	aw = w
	V = w
	ax = w
	W = w
	aX = w
	X = w
	Y = w
	Z = w
	aa = w
l:
	b7 = m.G1
	if b7 == 2 {
		goto m
	}
	g = w
n:
	ce = m.G1
	if ce == 0 {
		goto o
	}
	ah = aV
	az = aW
	Q = aX
p:
	cg = m.G1
	if cg == 0 {
		goto q
	}
	R = ah
	ai = az
	aA = aw
	aj = ax
r:
	ch = m.G1
	a1 = 0
	if base.B2i32(ch == a1)|base.B2i32(g == a1) != 0 {
		goto s
	}
	c = ai
t:
	a7 = 1
	cL = m.G1
	if cL != 0 {
		goto u
	}
	al = Q<<(uint(a7)%32) | a7
v:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
x:
	cO = m.G1
	if cO == 0 {
		goto y
	}
	D = V
	ba = W
	E = Y
	F = Z
	G = aa
z:
	bb = R
	bc = al
	aB = aj
	am = ba
	bd = X
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = m.G1
	if cP == 0 {
		goto B
	}
	aC = bb
	aD = bc
	i = bd
C:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
	aE = aC
E:
	cW = m.G1
	if cW == 0 {
		goto F
	}
	bi = aE
	bj = aD
	H = aB
G:
	bk = bi
	aF = bj
	J = am
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = m.G1
	if cX == 0 {
		goto I
	}
	ac = bk
	S = aF
J:
	c0 = m.G1
	if ac != 0 {
		goto K
	}
	bn = 1
L:
	if bn != 0 {
		goto M
	}
	bp = ac
	aI = S
	aJ = J
N:
	dd = m.G1
	if dd == 0 {
		goto O
	}
	L = bp
	d = c
	N = aI
	O = D
	x = H
	y = aJ
	z = i
	A = E
	B = F
	C = G
b:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(g == 6) != 0 {
		goto P
	}
	e = L
Q:
	dP = m.G1
	if dP == 0 {
		goto R
	}
	T = N
	as = O
S:
	dS = m.G1
	if dS == 0 {
		goto T
	}
	aR = as
U:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(g == 7) != 0 {
		goto V
	}
W:
	aS = aR
e:
	dV = m.G1
	if dV == 0 {
		goto X
	}
	P = aS
Y:
	dW = m.G1
	if dW == 0 {
		goto Z
	}
aa:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(g == 8) != 0 {
		goto ab
	}
c:
	dZ = m.G1
	if dZ == 0 {
		goto ac
	}
	af = T
ad:
	d1 = m.G1
	if af != 0 {
		goto ae
	}
	bz = 1
af:
	if bz != 0 {
		goto ag
	}
	ag = af
ah:
	ev = m.G1
	ew = m.G1
	if ew != 0 {
		goto ai
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bE = ex & 1
aj:
	if bE != 0 {
		goto ak
	}
	bF = 1
al:
	if bF != 0 {
		goto am
	}
	aT = d
an:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(g == 11) != 0 {
		goto ao
	}
	bN = aT
ap:
	fu = m.G1
	if fu == 0 {
		goto aq
	}
	aU = bN
ar:
	fw = m.G1
	if fw == 0 {
		goto as
	}
at:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(g == 12) != 0 {
		goto au
	}
d:
	fz = m.G1
	if fz == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 52
	bT = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	bV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+44))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+48))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	U = bU
	f = b6
	aV = bV
	aW = bX
	aw = bW
	V = bY
	ax = bZ
	W = b0
	aX = b1
	X = b2
	Y = b3
	Z = b4
	aa = b5
	goto l
a:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = u
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = t
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 52
	m.StepsLeft = b
	return 0
m:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	g = cd
	goto n
o:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if aY&8192 != 0 {
		goto aw
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ay = cf
ax:
	ah = base.B2i32(ay < 11)
	az = f
	Q = ay
	goto p
aw:
	ay = int32(uint32(aY)>>15) & 127
	goto ax
q:
	if ah != 0 {
		L = ah
		d = az
		N = aw
		O = V
		x = ax
		y = W
		z = X
		A = Y
		B = Z
		C = aa
		goto b
	}
	aZ = Q * 5
	ab = 64
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = ab << 1
	if ab < aZ {
		ab = a0
		goto ay
	}
	R = ab
	ai = ab | 1
	aA = a0
	aj = aZ
	goto r
s:
	ci = m.G1
	if ci == 2 {
		goto az
	}
	ak = ai
aA:
	cp = m.G1
	cq = m.G1
	if cq == 2 {
		goto aB
	}
	a2 = 0
aC:
	if base.B2i32(cp == 0)|base.B2i32(a2 == 0) != 0 {
		goto aD
	}
	a4 = ak
aE:
	cz = m.G1
	if cz == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cK = m.G1
	if cK == 1 {
		j = R
		k = ai
		l = aA
		n = V
		o = aj
		p = W
		q = X
		r = Y
		s = Z
		t = aa
		u = 0
		goto a
	}
	c = a6
	goto t
az:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	ak = co
	goto aA
aG:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = a3
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	a5 = 4
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + a5
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = ak
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + a5
	a6 = 0
	goto f
aB:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	a2 = cw
	goto aC
aD:
	a3 = 0
	m.StepsLeft = b - 1
	cx = Fn1414(m, a3, ak)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto aG
	}
	a4 = cx
	goto aE
aF:
	a6 = a4
	goto f
u:
	al = aA
	goto v
w:
	m.StepsLeft = b - 1
	Fn1426(m, c, R, al)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cN = m.G1
	if cN == a8 {
		j = R
		k = c
		l = al
		n = V
		o = aj
		p = W
		q = X
		r = Y
		s = Z
		t = aa
		u = a8
		goto a
	}
	goto x
y:
	a9 = 12
	D = f + a9
	ba = 0
	E = R - 2
	F = c + a9
	G = f + 20
	goto z
B:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cQ&32 != 0 {
		goto aH
	}
	cR = *(*int32)(unsafe.Add(a, uint32(G)))
	be = cR
aI:
	bf = am << 2
	bg = be + bf
	cS = *(*int32)(unsafe.Add(a, uint32(bg)))
	aC = bg
	aD = bf
	i = cS
	goto C
aH:
	be = D
	goto aI
D:
	m.StepsLeft = b - 1
	cU = Fn6285(m, i)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		j = aC
		k = c
		l = aD
		n = D
		o = aB
		p = am
		q = i
		r = E
		s = F
		t = G
		u = 2
		goto a
	}
	aE = cU
	goto E
F:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = bh
	bj = int32(uint32(aE) >> 3)
	H = bh & 8192
	goto G
I:
	if H != 0 {
		goto aJ
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bl = cY
aK:
	bm = aF & E
	cZ = *(*int32)(unsafe.Add(a, uint32(bl+bm<<2)))
	ac = cZ & -3
	S = bm
	goto J
aJ:
	bl = F
	goto aK
K:
	bn = c0
	goto L
M:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(g == 3) != 0 {
		goto aL
	}
aM:
	c3 = m.G1
	if c3 == 0 {
		goto aN
	}
	an = ac
	I = S
aO:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(g == 4) != 0 {
		goto aP
	}
aQ:
	c6 = m.G1
	if c6 == 0 {
		goto aR
	}
	ao = an
	ap = J
aS:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(g == 5) != 0 {
		goto aT
	}
aU:
	dc = m.G1
	if dc == 0 {
		L = ao
		d = c
		N = I
		O = D
		x = H
		y = ap
		z = i
		A = E
		B = F
		C = G
		goto b
	}
	bp = ao
	aI = I
	aJ = ap
	goto N
aL:
	m.StepsLeft = b - 1
	Fn1426(m, c, S, i)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		j = ac
		k = c
		l = S
		n = D
		o = H
		p = J
		q = i
		r = E
		s = F
		t = G
		u = 3
		goto a
	}
	goto aM
aN:
	aG = 1
	an = S | aG
	I = J<<(uint(aG)%32) | aG
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn1426(m, c, an, I)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		j = an
		k = c
		l = I
		n = D
		o = H
		p = J
		q = i
		r = E
		s = F
		t = G
		u = 4
		goto a
	}
	goto aQ
aR:
	K = J + 1
	c7 = base.B2i32(K != Q)
	if K != Q {
		bb = c7
		bc = I
		aB = H
		am = K
		bd = i
		goto A
	}
	c8 = base.B2i32(c == 0)
	if c == 0 {
		L = c8
		d = c
		N = I
		O = D
		x = H
		y = K
		z = i
		A = E
		B = F
		C = G
		goto b
	}
	bo = c & 3
	if bo != 0 {
		L = bo
		d = c
		N = I
		O = D
		x = H
		y = K
		z = i
		A = E
		B = F
		C = G
		goto b
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aH = c9 & 8
	if aH != 0 {
		L = aH
		d = c
		N = I
		O = D
		x = H
		y = K
		z = i
		A = E
		B = F
		C = G
		goto b
	}
	ao = aH
	ap = K
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn6784(m, c)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		j = ao
		k = c
		l = I
		n = D
		o = H
		p = ap
		q = i
		r = E
		s = F
		t = G
		u = 5
		goto a
	}
	goto aU
O:
	bq = aI * 5
	bk = bq
	aF = bq + 2
	J = aJ
	goto H
P:
	aq = 0
	df = m.G1
	if df == 2 {
		goto aV
	}
	aK = aq
	aL = 12
	ar = 18006868
	br = aq
	bs = aq
aW:
	dp = m.G1
	if dp == 2 {
		goto aX
	}
	bt = aq
aY:
	dw = m.G1
	if dw == 0 {
		goto aZ
	}
	aN = br
	aO = bs
a0:
	dB = m.G1
	bv = 0
	if base.B2i32(dB == bv)|base.B2i32(bt == bv) != 0 {
		goto a1
	}
	bw = ar
a2:
	dE = m.G1
	if dE == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dO = m.G1
	if dO == 1 {
		j = L
		k = d
		l = N
		n = O
		o = x
		p = y
		q = z
		r = A
		s = B
		t = C
		u = 6
		goto a
	}
	e = bx
	goto Q
aV:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 20
	dj = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(ad)))
	dl = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	do = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	aK = dk
	aL = dl
	ar = dm
	br = do
	bs = dn
	goto aW
a4:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aK
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = aN
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 20
	bx = 0
	goto g
aX:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bt = dv
	goto aY
aZ:
	dx = m.G0
	aM = dx - 16
	m.G0 = aM
	bu = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bu
	dy = *(*int32)(unsafe.Add(a, uint32(bu+28)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy+12)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz+328)))
	aN = dA
	aO = aM
	goto a0
a1:
	m.StepsLeft = b - 1
	dC = Fn2826(m, aN, aK, aL, ar)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		goto a4
	}
	bw = dC
	goto a2
a3:
	m.G0 = aO + 16
	bx = bw
	goto g
R:
	by = e + 20
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if dQ&1 == 0 {
		goto a5
	}
	aP = by
a6:
	*(*int32)(unsafe.Add(a, uint32(aP))) = f
	T = aP
	as = base.B2i32(f == 0)
	goto S
a5:
	dR = *(*int32)(unsafe.Add(a, uint32(by)))
	aP = dR
	goto a6
T:
	if as != 0 {
		aS = as
		goto e
	}
	aQ = f & 3
	if aQ != 0 {
		aS = aQ
		goto e
	}
	aR = aQ
	goto U
V:
	m.StepsLeft = b - 1
	Fn2819(m, e, f)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		j = e
		k = d
		l = T
		n = aR
		o = x
		p = y
		q = z
		r = A
		s = B
		t = C
		u = 7
		goto a
	}
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(T+4))) = d
	P = base.B2i32(d == 0)
	goto Y
Z:
	if P != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn2819(m, e, d)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		j = e
		k = d
		l = T
		n = P
		o = x
		p = y
		q = z
		r = A
		s = B
		t = C
		u = 8
		goto a
	}
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint32(T+8))) = 2
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	af = d0 & 1
	goto ad
ae:
	bz = d1
	goto af
ag:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(g == 9) != 0 {
		goto a7
	}
	bD = af
a8:
	ag = bD
	goto ah
a7:
	d3 = m.G1
	if d3 == 2 {
		goto a9
	}
	at = f
ba:
	ea = m.G1
	eb = m.G1
	if eb == 2 {
		goto bb
	}
	bA = 0
bc:
	if base.B2i32(ea == 0)|base.B2i32(bA == 0) != 0 {
		goto bd
	}
be:
	ej = m.G1
	if ej == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eu = m.G1
	if eu == 1 {
		j = e
		k = d
		l = af
		n = P
		o = x
		p = y
		q = z
		r = A
		s = B
		t = C
		u = 9
		goto a
	}
	bD = bC
	goto a8
a9:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	at = d9
	goto ba
bg:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bB = 4
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + bB
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = at
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + bB
	bC = 0
	goto h
bb:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bA = eh
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn4984(m, at)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto bg
	}
	goto be
bf:
	bC = at
	goto h
ai:
	bE = ag
	goto aj
ak:
	bF = ev
	goto al
am:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(g == 10) != 0 {
		goto bh
	}
	bJ = d
bi:
	aT = bJ
	goto an
bh:
	ez = m.G1
	if ez == 2 {
		goto bj
	}
	au = d
bk:
	eG = m.G1
	eH = m.G1
	if eH == 2 {
		goto bl
	}
	bG = 0
bm:
	if base.B2i32(eG == 0)|base.B2i32(bG == 0) != 0 {
		goto bn
	}
bo:
	eP = m.G1
	if eP == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e0 = m.G1
	if e0 == 1 {
		j = e
		k = d
		l = ag
		n = P
		o = x
		p = y
		q = z
		r = A
		s = B
		t = C
		u = 10
		goto a
	}
	bJ = bI
	goto bi
bj:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	au = eF
	goto bk
bq:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = 0
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	bH = 4
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + bH
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = au
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + bH
	bI = 0
	goto i
bl:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	bG = eN
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn4984(m, au)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto bq
	}
	goto bo
bp:
	bI = au
	goto i
ao:
	e2 = m.G1
	if e2 == 2 {
		goto br
	}
	av = e
bs:
	e9 = m.G1
	fa = m.G1
	if fa == 2 {
		goto bt
	}
	bK = 0
bu:
	if base.B2i32(e9 == 0)|base.B2i32(bK == 0) != 0 {
		goto bv
	}
bw:
	fi = m.G1
	if fi == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ft = m.G1
	if ft == 1 {
		j = e
		k = aT
		l = ag
		n = P
		o = x
		p = y
		q = z
		r = A
		s = B
		t = C
		u = 11
		goto a
	}
	bN = bM
	goto ap
br:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	av = e8
	goto bs
by:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = 0
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	bL = 4
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + bL
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = av
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + bL
	bM = 0
	goto j
bt:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	bK = fg
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn4984(m, av)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		goto by
	}
	goto bw
bx:
	bM = av
	goto j
aq:
	fv = *(*int32)(unsafe.Add(a, uint32(U)))
	if fv&65536 != 0 {
		goto bz
	}
	bO = 96
bA:
	*(*int32)(unsafe.Add(a, uint32(bO+U))) = e
	aU = base.B2i32(e == 0)
	goto ar
bz:
	bO = 104
	goto bA
as:
	if aU != 0 {
		goto d
	}
	if e&3 != 0 {
		goto d
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn2819(m, U, e)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		j = e
		k = aU
		l = ag
		n = P
		o = x
		p = y
		q = z
		r = A
		s = B
		t = C
		u = 12
		goto a
	}
	goto d
av:
	m.StepsLeft = b
	return f
}
func Fn6690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, cf, cg, ch, ci, cj, q, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, s, d, at, au, a6, P, a7, w, x, y, cu, cv, cw, cx, cy int32
	var cz, cA, e, cB, cC, a8, av, aw, E, F, a9, ba, bb, bc, ax, ay int32
	var bd, be, c, Q, cD, cE, bf, cF, cG, t, cH, cI, az, cJ, cK, cL int32
	var cM, cN, bg, cO, cP, aA, aB, cQ, cR, cS, cT, cU, cV, cW, aC, cX int32
	var bh, cY, cZ, aD, c0, c1, bi, c2, z, c3, bj, bk, c4, c5, c6, c7 int32
	var c8, c9, bl, da, db, dc, bm, bn, dd, A, de, df, dg, dh, di, R int32
	var dj, S, dk, G, dl, dm, dn, do, dp, T, dq, dr, ds, dt, U, bo int32
	var bp, bq, du, dv, dw, dx, dy, dz, dA, br, dB, dC, aE, bs, bt, bu int32
	var bv, bw, dD, V, dE, bx, W, by, X, dF, bz, dG, bA, bB, bC, bD int32
	var bE, dH, aF, aG, dI, bF, dJ, dK, dL, dM, dN, dO, dP, dQ, Y, dR int32
	var dS, dT, dU, bG, dV, bH, v, bI, bJ, f, bK, bL, dW, bM, bN, dX int32
	var dY, B, Z, H, p, dZ, d0, d1, aH, d2, aa, d3, d4, I, ab, d5 int32
	var d6, d7, aI, d8, C, d9, ea, eb, ac, J, ec, ed, ee, aJ, ad, ef int32
	var eg, ae, eh, bO, ei, ej, ek, el, em, af, en, eo, ep, eq, aK, aL int32
	var ag, bP, er, es, et, eu, ev, ew, ex, bQ, ey, ez, K, aM, aN, eA int32
	var bR, aO, eB, eC, bS, eD, eE, eF, eG, eH, eI, eJ, ah, eK, eL, eM int32
	var bT, eN, bU, eO, aP, aQ, aR, eP, aS, bV, eQ, bW, bX, bY, L, aT int32
	var eR, eS, ai, eT, eU, aU, eV, bZ, eW, aV, aW, eX, aX, b0, aY, aZ int32
	var b1, eY, b2, b3, aj, b4, ak, b5, eZ, e0, N, D, e1, e2, e3, b6 int32
	var e4, b7, a0, b8, al, e5, e6, am, an, e7, e8, e9, b9, fa, ca, a1 int32
	var fb, cb, ao, cc, ap, aq, O, a2, fc, fd, fe, ff, fg, a3, ar, as int32
	var fh, fi, fj, fk, cd, a4, fl, a5, fm, fn, ce, fo, g, h, i, j int32
	var k, l, n, o, fp, fq, fr, fs, ft, fu, r, fv, fw, fx int32
	_ = fi
	u = 0
	cf = m.G1
	if cf == 2 {
		goto j
	}
	s = l0
	d = l1
	at = l2
	au = l3
	a6 = u
	P = u
	a7 = u
	w = u
	x = u
	y = u
k:
	cu = m.G1
	if cu == 2 {
		goto l
	}
	e = u
m:
	cB = m.G1
	if cB == 0 {
		goto n
	}
	c = a6
	Q = a7
o:
	cD = m.G1
	if cD|Q == 0 {
		goto p
	}
	cE = m.G1
	bf = 0
	if base.B2i32(cE == bf)|base.B2i32(e == bf) != 0 {
		goto q
	}
	t = Q
r:
	cH = m.G1
	if cH == 0 {
		goto s
	}
t:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
	A = P
v:
	de = m.G1
	if de == 0 {
		goto w
	}
x:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
z:
	dh = m.G1
	if dh == 0 {
		goto A
	}
	R = s
B:
	dj = m.G1
	if dj == 0 {
		goto C
	}
	S = R
D:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
F:
	bG = S
G:
	dV = m.G1
	if dV == 0 {
		goto H
	}
	bH = bG
	v = x
I:
	bI = bH
	bJ = A
	f = t
	bK = w
	bL = y
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = m.G1
	if dW == 0 {
		goto K
	}
	B = bI
	Z = bJ
	H = bK
	p = bL
L:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
	aH = Z
N:
	d2 = m.G1
	if d2 != 0 {
		goto O
	}
	aa = base.B2i32(aH == 0)
P:
	d3 = m.G1
	if d3 == 0 {
		goto Q
	}
	I = aa
	ab = H
R:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
	aI = ab
T:
	d8 = m.G1
	if d8 != 0 {
		goto U
	}
	C = base.B2i32(aI == 0)
V:
	d9 = m.G1
	if d9 == 0 {
		goto W
	}
	ac = B
	J = I
X:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(e == 6) != 0 {
		goto Y
	}
Z:
	ee = m.G1
	if ee == 0 {
		goto aa
	}
	aJ = ac
	ad = J
ab:
	ef = m.G1
	if ef == 0 {
		goto ac
	}
	ae = aJ
ad:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(e == 7) != 0 {
		goto ae
	}
	bU = ae
af:
	eO = m.G1
	if eO == 0 {
		goto ag
	}
ah:
	aP = bU
	aQ = ad
	aR = C
ai:
	eP = m.G1
	if eP == 0 {
		goto aj
	}
	bV = f
ak:
	eQ = m.G1
	if eQ != 0 {
		goto al
	}
	bW = 0
am:
	bX = aQ
	bY = bV
	L = aR
	aT = bW
an:
	eR = m.G1
	if eR == 0 {
		goto ao
	}
	aY = aT
	aZ = bX
	b1 = bY
ap:
	eY = m.G1
	if eY == 0 {
		goto aq
	}
	b2 = aY
	b3 = b1
ar:
	aj = b2
	b4 = aZ
	ak = b3
	b5 = v
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = m.G1
	if eZ == 0 {
		goto at
	}
	N = b4
	D = b5
au:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(e == 8) != 0 {
		goto av
	}
	b6 = aj
aw:
	e4 = m.G1
	if e4 == 0 {
		goto ax
	}
	b8 = b6
	al = ak
ay:
	e5 = m.G1
	if e5 == 0 {
		goto az
	}
	am = b8
	an = N
aA:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(e == 9) != 0 {
		goto aB
	}
	b9 = am
aC:
	fa = m.G1
	if fa == 0 {
		goto aD
	}
	cb = b9
	ao = an
	cc = D
aE:
	ap = cb
	aq = d
	O = al
	a2 = cc
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(e == 10) != 0 {
		goto aG
	}
aH:
	fe = m.G1
	if fe == 0 {
		goto aI
	}
	a3 = ap
	ar = aq
	as = a2
aJ:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(e == 11) != 0 {
		goto aK
	}
aL:
	fk = m.G1
	if fk == 0 {
		goto aM
	}
aN:
	a4 = ao
b:
	fl = m.G1
	if fl == 0 {
		goto aO
	}
aP:
	ce = a4
aQ:
	fo = m.G1
	if fo == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 40
	cj = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(q)))
	cl = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(q)+16))
	co = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(q)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(q)+28))
	cr = *(*int32)(unsafe.Add(a, uint32(q)+32))
	cs = *(*int32)(unsafe.Add(a, uint32(q)+36))
	ct = *(*int32)(unsafe.Add(a, uint32(q)+4))
	s = ck
	d = ct
	at = cl
	au = cm
	a6 = cn
	P = co
	a7 = cp
	w = cq
	x = cr
	y = cs
	goto k
a:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = o
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(fu)))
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
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 40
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
	e = cA
	goto m
n:
	cC = m.G0
	a8 = cC - 32
	m.G0 = a8
	av = s
	aw = d
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if F != 0 {
		goto aT
	}
	a9 = 0
aU:
	if a9 == 0 {
		goto aV
	}
	bc = 1
	if uint32((E-65)&255) < 26 {
		goto aW
	}
	ax = E
aX:
	if uint32((F-65)&255) < 26 {
		goto aY
	}
	ay = F
aZ:
	if ax == ay&255 {
		av = av + bc
		aw = aw + bc
		goto aS
	}
	if base.I32_extend8_s(ay) < base.I32_extend8_s(ax) {
		goto a0
	}
	bd = -1
a1:
	be = bd
a2:
	c = a8
	Q = be
	goto o
aT:
	a9 = E
	goto aU
aV:
	if F&255 != 0 {
		goto a3
	}
	ba = 0
a4:
	if E != 0 {
		goto a5
	}
	bb = ba
a6:
	be = bb
	goto a2
a3:
	ba = -1
	goto a4
a5:
	bb = 1
	goto a6
aW:
	ax = E | 32
	goto aX
aY:
	ay = F | 32
	goto aZ
a0:
	bd = 1
	goto a1
p:
	ce = -1
	goto aQ
q:
	m.StepsLeft = b - 1
	cF = Fn2944(m, 8)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		g = s
		h = d
		i = P
		j = Q
		k = w
		l = x
		n = y
		o = 0
		goto a
	}
	t = cF
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	goto t
u:
	az = 0
	cJ = m.G1
	if cJ == 2 {
		goto a7
	}
	aA = az
	aB = az
a8:
	cQ = m.G1
	if cQ == 2 {
		goto a9
	}
	aC = az
ba:
	cX = m.G1
	bh = 0
	if base.B2i32(cX == bh)|base.B2i32(aC == bh) != 0 {
		goto bb
	}
	aD = aB
bc:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(aC == 1) != 0 {
		goto bd
	}
	z = aA
be:
	c3 = m.G1
	if c3 == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bn = 1
	dd = m.G1
	if dd == bn {
		g = s
		h = d
		i = P
		j = t
		k = w
		l = x
		n = y
		o = bn
		goto a
	}
	A = bm
	goto v
a7:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 8
	cN = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(bg)))
	cP = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	aA = cO
	aB = cP
	goto a8
d:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = bk
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = aA
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = bj
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 8
	bm = 0
	goto c
a9:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aC = cW
	goto ba
bb:
	m.StepsLeft = b - 1
	cY = Fn2944(m, 48)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		bj = aB
		bk = 0
		goto d
	}
	aD = cY
	goto bc
bd:
	m.StepsLeft = b - 1
	c1 = Fn2944(m, 24)
	a = m.M
	b = m.StepsLeft
	bi = 1
	c2 = m.G1
	if c2 == bi {
		bj = aD
		bk = bi
		goto d
	}
	z = c1
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = aD
	*(*int64)(unsafe.Add(a, uint32(z)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 18005728
	*(*int64)(unsafe.Add(a, uint32(z))) = 770
	bm = z
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	goto x
y:
	m.StepsLeft = b - 1
	Fn5825(m, A, s, 0)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		g = s
		h = d
		i = A
		j = t
		k = w
		l = x
		n = y
		o = 2
		goto a
	}
	goto z
A:
	di = *(*int32)(unsafe.Add(a, _consts[22]))
	R = di
	goto B
C:
	if R != 0 {
		bG = R
		goto G
	}
	S = c + 8
	goto D
E:
	G = 0
	dl = m.G1
	if dl == 2 {
		goto bg
	}
	U = S
	bo = G
	bp = G
	bq = G
bh:
	du = m.G1
	if du == 2 {
		goto bi
	}
	br = G
bj:
	dB = m.G1
	if dB == 0 {
		goto bk
	}
	bx = G
	W = bo
	by = bp
	X = bq
bl:
	dF = m.G1
	if dF == 0 {
		goto bm
	}
	aG = by
bn:
	dI = m.G1
	bF = 0
	if base.B2i32(dI == bF)|base.B2i32(br == bF) != 0 {
		goto bo
	}
e:
	dK = m.G1
	if dK == 0 {
		goto bp
	}
f:
	dU = m.G1
	if dU == 1 {
		g = S
		h = d
		i = A
		j = t
		k = w
		l = x
		n = y
		o = 3
		goto a
	}
	goto F
bg:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 16
	dp = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(T)))
	dr = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = dq
	bo = dt
	bp = dr
	bq = ds
	goto bh
bq:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = 0
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = U
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = W
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 16
	goto f
bi:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	br = dA
	goto bj
bk:
	dC = m.G0
	aE = dC - 16
	m.G0 = aE
	bs = *(*int32)(unsafe.Add(a, _consts[24]))
	bt = *(*int32)(unsafe.Add(a, _consts[22]))
	if bt != 0 {
		V = bt
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bu
	bv = 0
	bw = *(*int32)(unsafe.Add(a, uint32(bu+28)))
	if bw == bv {
		V = bv
		goto g
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	V = dD
g:
	dE = *(*int32)(unsafe.Add(a, uint32(bs+44)))
	bx = base.B2i32(V != dE)
	W = aE
	by = V
	X = bs
	goto bl
bm:
	if bx == 0 {
		goto br
	}
	bB = *(*int32)(unsafe.Add(a, _consts[22]))
	if bB != 0 {
		aF = bB
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bC
	bD = 0
	bE = *(*int32)(unsafe.Add(a, uint32(bC+28)))
	if bE == bD {
		aF = bD
		goto h
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	aF = dH
h:
	aG = aF
	goto bn
br:
	bz = X + 48
	dG = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = dG + 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	*(*int32)(unsafe.Add(a, uint32(U))) = bA
	goto e
bo:
	m.StepsLeft = b - 1
	Fn7437(m, aG, X, U)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		goto bq
	}
	goto e
bp:
	m.G0 = W + 16
	goto f
H:
	bH = c + 16
	v = c + 20
	goto I
K:
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bM
	if bM == 0 {
		goto bs
	}
bt:
	bN = f + 4
	dX = *(*int32)(unsafe.Add(a, uint32(bN)))
	dY = *(*int32)(unsafe.Add(a, _consts[67]))
	B = bN
	Z = dY
	H = dX
	p = c + 12
	goto L
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	goto bt
M:
	m.StepsLeft = b - 1
	d0 = Fn5818(m, Z, H, p)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		g = B
		h = d
		i = Z
		j = f
		k = H
		l = v
		n = p
		o = 4
		goto a
	}
	aH = d0
	goto N
O:
	aa = aH
	goto P
Q:
	if aa != 0 {
		aP = B
		aQ = aa
		aR = H
		goto ai
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = d4
	ab = c + 12
	goto R
S:
	m.StepsLeft = b - 1
	d6 = Fn5818(m, I, d, ab)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		g = B
		h = d
		i = I
		j = f
		k = ab
		l = v
		n = p
		o = 5
		goto a
	}
	aI = d6
	goto T
U:
	C = aI
	goto V
W:
	if C != 0 {
		aJ = B
		ad = I
		goto ab
	}
	ea = *(*int32)(unsafe.Add(a, uint32(f+4)))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = eb
	J = ea
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5825(m, ac, d, J)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		g = ac
		h = d
		i = J
		j = f
		k = C
		l = v
		n = p
		o = 6
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2967(m, f)
	a = m.M
	b = m.StepsLeft
	bX = J
	bY = f
	L = C
	aT = 1
	goto an
ac:
	eg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eg
	ae = c + 16
	goto ad
ae:
	bO = 0
	ei = m.G1
	if ei == 2 {
		goto bu
	}
	aK = ad
	aL = 3917
	ag = ae
	bP = bO
bv:
	er = m.G1
	if er == 2 {
		goto bw
	}
	bQ = bO
bx:
	ey = m.G1
	if ey == 0 {
		goto by
	}
	aM = aL
	aN = bP
bz:
	eA = m.G1
	bR = 0
	if base.B2i32(eA == bR)|base.B2i32(bQ == bR) != 0 {
		goto bA
	}
	bS = ag
bB:
	eD = m.G1
	if eD == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eN = m.G1
	if eN == 1 {
		g = ae
		h = d
		i = ad
		j = f
		k = C
		l = v
		n = p
		o = 7
		goto a
	}
	bU = bT
	goto af
bu:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 16
	em = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(af)))
	eo = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(af)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aK = en
	aL = eo
	ag = ep
	bP = eq
	goto bv
bD:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = aO
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aK
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aN
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 16
	bT = 0
	goto i
bw:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	bQ = ex
	goto bx
by:
	ez = m.G0
	K = ez - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aL
	aM = K + 8
	aN = K
	goto bz
bA:
	aO = 0
	m.StepsLeft = b - 1
	eB = Fn5833(m, aK, 3470, aO, aM, aO)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto bD
	}
	bS = eB
	goto bB
bC:
	m.G0 = aN + 16
	bT = bS
	goto i
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto ah
aj:
	m.StepsLeft = b - 1
	Fn2967(m, f)
	a = m.M
	b = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aS != 0 {
		bI = aP
		bJ = aQ
		f = aS
		bK = aR
		bL = p
		goto J
	}
	bV = aS
	goto ak
al:
	bW = aP
	goto am
ao:
	eS = *(*int32)(unsafe.Add(a, _consts[22]))
	if eS == 0 {
		goto bE
	}
bF:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aV != 0 {
		goto bG
	}
	b0 = aV
bH:
	aY = base.B2i32(aT == 0)
	aZ = -1
	b1 = b0
	goto ap
bE:
	ai = *(*int32)(unsafe.Add(a, _consts[24]))
	eT = *(*int32)(unsafe.Add(a, uint32(ai+184)))
	eU = *(*int32)(unsafe.Add(a, uint32(ai+44)))
	if eT == eU {
	}
	aU = ai + 48
	eV = *(*int32)(unsafe.Add(a, uint32(aU)))
	bZ = eV - 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = bZ
	*(*int32)(unsafe.Add(a, uint32(c+8))) = bZ
	eW = *(*int32)(unsafe.Add(a, uint32(aU)))
	if eW == 0 {
		goto bI
	}
bJ:
	goto bF
bI:
	*(*int32)(unsafe.Add(a, uint32(ai+44))) = 0
	goto bJ
bG:
	aW = aV
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eX
	m.StepsLeft = b - 1
	Fn2967(m, aW)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aX != 0 {
		aW = aX
		goto bK
	}
	b0 = aX
	goto bH
aq:
	if aY != 0 {
		a4 = aZ
		goto b
	}
	b2 = d
	b3 = -2
	goto ar
at:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = e0
	D = c + 12
	goto au
av:
	m.StepsLeft = b - 1
	e2 = Fn5818(m, N, aj, D)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		g = aj
		h = d
		i = N
		j = ak
		k = L
		l = D
		n = p
		o = 8
		goto a
	}
	b6 = e2
	goto aw
ax:
	b7 = ak + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a0 != 0 {
		aj = a0
		b4 = N
		ak = b7
		b5 = D
		goto as
	}
	b8 = a0
	al = b7
	goto ay
az:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = e6
	an = c + 12
	goto aA
aB:
	m.StepsLeft = b - 1
	e8 = Fn5818(m, am, d, an)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		g = am
		h = d
		i = an
		j = al
		k = L
		l = D
		n = p
		o = 9
		goto a
	}
	b9 = e8
	goto aC
aD:
	ca = al + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fb = base.B2i32(a1 == 0)
	if a1 == 0 {
		a4 = ca
		goto b
	}
	cb = a1
	ao = ca
	cc = fb
	goto aE
aG:
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32, int32, int32, int32))(m, ap, aq, O, au)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		g = ap
		h = aq
		i = ao
		j = O
		k = L
		l = a2
		n = p
		o = 10
		goto a
	}
	goto aH
aI:
	ff = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a3 = fg
	ar = ff
	as = c + 12
	goto aJ
aK:
	m.StepsLeft = b - 1
	fi = Fn5818(m, a3, ar, as)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		g = a3
		h = ar
		i = ao
		j = O
		k = L
		l = as
		n = p
		o = 11
		goto a
	}
	goto aL
aM:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cd != 0 {
		ap = cd
		aq = ar
		O = O - 1
		a2 = as
		goto aF
	}
	goto aN
aO:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(a5+20)))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if !(5 <= uint32(fn)) {
	}
	m.StepsLeft = b - 1
	Fn2967(m, fm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, a5)
	a = m.M
	b = m.StepsLeft
	goto aP
aR:
	m.G0 = c + 32
	m.StepsLeft = b
	return ce
}
func Fn6754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c7, c8, c9, da, db, f, dc, dd, de, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, u, q, d, c, aO, aP, aQ, aR, aS, aT, aU int32
	var by, bz, aV, dq, dr, ds, dt, du, dv, dw, e, dx, dy, bA, al, v int32
	var dz, dA, dB, bB, aW, bC, dC, dD, L, am, dE, aX, dF, bD, aY, dG int32
	var dH, dI, dJ, dK, bE, dL, dM, H, bF, dN, dO, dP, dQ, dR, dS, dT int32
	var aZ, dU, bG, an, bH, dV, ao, dW, bI, dX, dY, a0, dZ, N, bJ, d0 int32
	var d1, a1, d2, d3, bK, d4, bL, d5, bM, bN, bO, d6, d7, d8, d9, ea int32
	var eb, bP, ec, ed, ee, a2, ef, bQ, r, t, eg, eh, ei, O, ej, P int32
	var a3, bR, ap, Q, aq, ek, el, bS, em, w, bT, en, R, eo, ep, eq int32
	var er, bU, a4, es, a5, S, T, x, et, ar, eu, U, ev, ew, ex, a6 int32
	var ey, bV, bW, ez, bX, a7, a8, as, p, eA, eB, V, at, eC, eD, eE int32
	var y, eF, W, eG, bY, bZ, eH, eI, a9, eJ, ba, eK, eL, eM, eN, eO int32
	var b0, eP, eQ, au, b1, eR, eS, eT, eU, eV, eW, eX, b2, eY, b3, z int32
	var b4, eZ, e0, e1, b5, e2, e3, bb, e4, b6, e5, e6, e7, e8, e9, fa int32
	var fb, b7, fc, fd, fe, b8, ff, av, fg, b9, fh, fi, fj, fk, fl, ca int32
	var fm, fn, A, cb, fo, fp, fq, fr, fs, ft, fu, cc, fv, fw, bc, fx int32
	var fy, bd, fz, cd, ce, fA, fB, cf, cg, fC, fD, fE, fF, fG, fH, fI int32
	var ch, fJ, fK, fL, ci, fM, be, fN, s, cj, fO, fP, X, aw, fQ, fR int32
	var fS, B, fT, fU, ck, cl, cm, fV, fW, bf, fX, bg, fY, fZ, f0, f1 int32
	var f2, cn, f3, f4, ax, co, f5, f6, f7, f8, f9, ga, gb, cp, gc, cq int32
	var C, cr, gd, ge, gf, cs, gg, gh, bh, gi, ct, gj, gk, gl, gm, gn int32
	var gp, gq, cu, gr, gs, gt, cv, gu, ay, gv, cw, gw, gx, gy, gz, gA int32
	var cx, gB, gC, D, cy, gD, gE, gF, gG, gH, gI, gJ, cz, gK, gL, bi int32
	var gM, gN, bj, gO, cA, cB, gP, gQ, cC, cD, gR, gS, gT, gU, gV, gW int32
	var gX, cE, gY, gZ, g0, cF, g1, bk, g2, E, cG, g3, I, g4, g5, g6 int32
	var az, g7, g8, g9, ha, hb, bl, hc, hd, he, Y, cH, cI, hf, hg, hh int32
	var hi, hj, hk, hl, Z, hm, hn, cJ, cK, F, cL, aa, ho, hp, hq, cM int32
	var hr, hs, bm, ht, aA, hu, ab, hv, hw, cN, hx, aB, hy, cO, hz, aC int32
	var hA, hB, hC, bn, hD, bo, hE, hF, hG, aD, aE, aF, hH, hI, hJ, hK int32
	var hL, hM, bp, hN, hO, hP, cP, hQ, cQ, aG, hR, hS, cR, hT, hU, aH int32
	var hV, hW, hX, hY, hZ, bq, h0, h1, h2, ac, cS, cT, h3, h4, h5, h6 int32
	var h7, h8, h9, ad, ia, ib, cU, cV, G, cW, ae, ic, id, ie, cX, ig int32
	var ih, br, ii, aI, ij, af, ik, il, cY, im, aJ, in, cZ, io, aK, ip int32
	var iq, ir, bs, is, bt, it, iu, iv, aL, aM, aN, iw, ix, iy, iz, iA int32
	var iB, bu, iC, iD, iE, c0, iF, c1, bv, iG, iH, J, ag, ah, ai, aj int32
	var ak, iI, iJ, iK, bw, c2, c3, c4, c5, c6, iL, bx, iM, iN, iO, g int32
	var h, i, j, k, l, n, iP, iQ, iR, iS, iT, iU, o, iV, iW, iX int32
	K = 0
	c7 = m.G1
	if c7 == 2 {
		goto u
	}
	u = l0
	q = l1
	d = l2
	c = l3
	aO = l4
	aP = l5
	aQ = l6
	aR = l7
	aS = l8
	aT = l9
	aU = K
	by = K
	bz = K
	aV = K
v:
	dq = m.G1
	if dq == 2 {
		goto w
	}
	e = K
x:
	dx = m.G1
	if dx == 0 {
		goto y
	}
	al = by
	v = bz
z:
	dz = m.G1
	if dz == 0 {
		goto A
	}
	L = aU
	am = al
B:
	dE = m.G1
	if dE == 0 {
		goto C
	}
	aX = u
D:
	dF = m.G1
	bD = 0
	if base.B2i32(dF == bD)|base.B2i32(e == bD) != 0 {
		goto E
	}
	bQ = am
F:
	r = aX
	t = bQ
G:
	eg = m.G1
	if eg == 0 {
		goto H
	}
	O = L
I:
	ej = m.G1
	if ej == 0 {
		goto J
	}
	ap = q
	Q = O
	aq = t
K:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(e == 1) != 0 {
		goto L
	}
	w = r
M:
	bT = 1
	en = m.G1
	if en != 0 {
		goto N
	}
	R = base.B2i32(w&bT == 0)
O:
	eo = m.G1
	if R|eo == 0 {
		a4 = w >> (uint(bT) % 32)
		goto P
	}
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(e == 2) != 0 {
		goto Q
	}
	bU = aq
R:
	a4 = bU
P:
	es = m.G1
	if es == 0 {
		goto S
	}
	a5 = w
	S = R
	T = Q
	x = a4
f:
	et = m.G1
	if et != 0 {
		goto T
	}
	ar = base.B2i32(x == 2)
U:
	eu = m.G1
	if eu == 0 {
		goto V
	}
	U = ar
W:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 3) != 0 {
		goto X
	}
	a6 = x
Y:
	ey = m.G1
	if ey == 0 {
		a7 = U
		a8 = S
		as = T
		p = a6
		goto g
	}
	bV = U
	bW = a6
Z:
	ez = m.G1
	if ez == 0 {
		goto aa
	}
	bX = bW
ab:
	a7 = bV
	a8 = S
	as = T
	p = bX
g:
	eA = m.G1
	if eA == 0 {
		goto ac
	}
	V = a7
	at = a8
ad:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(e == 4) != 0 {
		goto ae
	}
	y = at
af:
	eF = m.G1
	if eF != 0 {
		goto ag
	}
	W = base.B2i32(y < 0)
ah:
	eG = m.G1
	if W|eG == 0 {
		goto ai
	}
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(e == 5) != 0 {
		goto aj
	}
	av = y
ak:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(e == 6) != 0 {
		goto al
	}
	be = av
am:
	fN = m.G1
	if fN == 0 {
		goto an
	}
ao:
	s = V
	cj = be
ap:
	fO = m.G1
	if fO == 0 {
		goto aq
	}
	X = cj
	aw = W
ar:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(e == 7) != 0 {
		goto as
	}
	B = aw
at:
	fT = m.G1
	fU = m.G1
	if fU != 0 {
		goto au
	}
	ck = base.B2i32(B < 0)
av:
	if fT|ck == 0 {
		goto aw
	}
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(e == 8) != 0 {
		goto ax
	}
	ay = B
ay:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(e == 9) != 0 {
		goto az
	}
	bk = ay
aA:
	g2 = m.G1
	if g2 == 0 {
		goto aB
	}
aC:
	E = X
	cG = bk
aD:
	g3 = m.G1
	if g3 != 0 {
		goto aE
	}
	I = base.B2i32(s == 0)
aF:
	g4 = m.G1
	if I|g4 == 0 {
		goto aG
	}
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(e == 10) != 0 {
		goto aH
	}
	cQ = d
aI:
	aG = cQ
aJ:
	hR = m.G1
	hS = m.G1
	if hS != 0 {
		goto aK
	}
	cR = base.B2i32(E == 0)
aL:
	if hR|cR == 0 {
		goto aM
	}
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(e == 11) != 0 {
		goto aN
	}
	c1 = c
aO:
	bv = c1
aP:
	iG = m.G1
	if iG == 0 {
		goto aQ
	}
	J = s
	ag = E
	ah = aG
	ai = bv
	aj = I
	ak = p
d:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(e == 12) != 0 {
		goto aR
	}
aS:
	iK = m.G1
	if iK == 0 {
		goto aT
	}
	bw = J
	c2 = ag
	c3 = ah
	c4 = ai
	c5 = aj
	c6 = ak
aU:
	iL = m.G1
	if iL != 0 {
		goto aV
	}
	bx = bw + 1
aW:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(e == 13) != 0 {
		goto aX
	}
aY:
	iO = m.G1
	if iO == 0 {
		goto aZ
	}
	m.StepsLeft = b
	return
u:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 56
	db = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(f)))
	dd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	de = *(*int32)(unsafe.Add(a, uint32(f)+12))
	df = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(f)+24))
	di = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dj = *(*int32)(unsafe.Add(a, uint32(f)+32))
	dk = *(*int32)(unsafe.Add(a, uint32(f)+36))
	dl = *(*int32)(unsafe.Add(a, uint32(f)+40))
	dm = *(*int32)(unsafe.Add(a, uint32(f)+44))
	dn = *(*int32)(unsafe.Add(a, uint32(f)+48))
	do = *(*int32)(unsafe.Add(a, uint32(f)+52))
	dp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = dc
	q = dp
	d = dd
	c = de
	aO = df
	aP = dg
	aQ = dh
	aR = di
	aS = dj
	aT = dk
	aU = dl
	by = dm
	bz = dn
	aV = do
	goto v
a:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = n
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 4
	iU = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = aR
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = aS
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = aT
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = aV
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 56
	m.StepsLeft = b
	return
w:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	e = dw
	goto x
y:
	dy = m.G0
	bA = dy - 16
	m.G0 = bA
	al = base.B2i32(u <= 0)
	v = bA
	goto z
A:
	if al != 0 {
		J = u
		ag = q
		ah = d
		ai = c
		aj = aU
		ak = al
		goto d
	}
	dA = *(*int32)(unsafe.Add(a, uint32(u<<2+q-4)))
	dB = m.G0
	bB = 16
	aW = dB - bB
	m.G0 = aW
	bC = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bC
	dC = *(*int32)(unsafe.Add(a, uint32(bC+8)))
	m.StepsLeft = b - 1
	dD = Fn6940(m, dC)
	a = m.M
	b = m.StepsLeft
	m.G0 = aW + bB
	L = dD
	am = dA
	goto B
C:
	if L == 0 {
		r = u
		t = 2
		goto G
	}
	aX = u - 1
	goto D
E:
	aY = 0
	dG = m.G1
	if dG == 2 {
		goto a0
	}
	H = am
	bF = aY
a1:
	dN = m.G1
	if dN == 2 {
		goto a2
	}
	aZ = aY
a3:
	dU = m.G1
	if dU == 0 {
		goto a4
	}
	an = bF
	bH = aY
a5:
	dV = m.G1
	if dV == 0 {
		goto a6
	}
	ao = an
a7:
	dW = m.G1
	bI = 0
	if base.B2i32(dW == bI)|base.B2i32(aZ == bI) != 0 {
		goto a8
	}
	a0 = H
a9:
	dZ = m.G1
	if dZ == 0 {
		goto ba
	}
	N = a0
	bJ = ao
bb:
	d0 = m.G1
	if d0 == 0 {
		goto bc
	}
	a1 = bJ
bd:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(aZ == 1) != 0 {
		goto be
	}
	bL = N
bf:
	d5 = m.G1
	if d5 == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ef = m.G1
	if ef == 1 {
		g = aX
		h = q
		i = d
		j = c
		k = L
		l = am
		n = 0
		goto a
	}
	bQ = a2
	goto F
a0:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 8
	dK = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(bE)))
	dM = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	H = dL
	bF = dM
	goto a1
h:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = bO
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bM
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = bN
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 8
	a2 = 0
	goto e
a2:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	aZ = dT
	goto a3
a4:
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	an = bG
	bH = bG & 32768
	goto a5
a6:
	if bH != 0 {
		N = H
		bJ = an
		goto bb
	}
	ao = int32(uint32(an)>>16) & 15
	goto a7
a8:
	m.StepsLeft = b - 1
	dX = Fn3097(m, H, ao)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		bM = H
		bN = ao
		bO = 0
		goto h
	}
	a0 = dX
	goto a9
ba:
	a2 = a0
	goto e
bc:
	d1 = *(*int32)(unsafe.Add(a, uint32(N+28)))
	a1 = d1
	goto bd
be:
	m.StepsLeft = b - 1
	d3 = Fn3097(m, N, a1)
	a = m.M
	b = m.StepsLeft
	bK = 1
	d4 = m.G1
	if d4 == bK {
		bM = N
		bN = a1
		bO = bK
		goto h
	}
	bL = d3
	goto bf
bg:
	a2 = bL
	goto e
H:
	if uint32(r) < 2 {
		J = r
		ag = q
		ah = d
		ai = c
		aj = L
		ak = t
		goto d
	}
	eh = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(d))) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(q+4)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ei
	O = base.B2i32(r == 2)
	goto I
J:
	if O != 0 {
		a5 = r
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
	a3 = base.B2i32(P == 2)
	if P == 2 {
		a5 = r
		S = P
		T = a3
		x = t
		goto f
	}
	bR = base.B2i32(t != 2)
	if t != 2 {
		bw = r
		c2 = P
		c3 = d
		c4 = c
		c5 = a3
		c6 = bR
		goto aU
	}
	ap = P
	Q = a3
	aq = bR
	goto K
L:
	m.StepsLeft = b - 1
	el = Fn4451(m, ap)
	a = m.M
	b = m.StepsLeft
	bS = 1
	em = m.G1
	if em == bS {
		g = r
		h = ap
		i = d
		j = c
		k = Q
		l = aq
		n = bS
		goto a
	}
	w = el
	goto M
N:
	R = ap
	goto O
Q:
	m.StepsLeft = b - 1
	eq = Fn4254(m, w)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		g = w
		h = R
		i = d
		j = c
		k = Q
		l = aq
		n = 2
		goto a
	}
	bU = eq
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 2
	a7 = w
	a8 = R
	as = Q
	p = a4
	goto g
T:
	ar = a5
	goto U
V:
	if ar != 0 {
		bV = ar
		bW = x
		goto Z
	}
	U = v + 12
	goto W
X:
	m.StepsLeft = b - 1
	ew = Fn6711(m, x, U, 0)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		g = U
		h = S
		i = d
		j = c
		k = T
		l = x
		n = 3
		goto a
	}
	a6 = ew
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 2
	bX = 0
	goto ab
ac:
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	V = 0
	at = eB
	goto ad
ae:
	m.StepsLeft = b - 1
	eD = Fn1917(m, at)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		g = V
		h = at
		i = d
		j = c
		k = as
		l = p
		n = 4
		goto a
	}
	y = eD
	goto af
ag:
	W = as
	goto ah
ai:
	bY = 0
	if y < bY {
		a9 = bY
		goto i
	}
	bZ = y & 16777215
	eH = *(*int32)(unsafe.Add(a, _consts[62]))
	if eH <= bZ {
		a9 = 0
		goto i
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bZ<<4)+uint32(_consts[63])))
	a9 = eI
i:
	s = a9
	cj = y
	goto ap
aj:
	ba = 0
	eK = m.G1
	if eK == 2 {
		goto bh
	}
	au = d
	b1 = ba
bi:
	eR = m.G1
	if eR == 2 {
		goto bj
	}
	b2 = ba
bk:
	eY = m.G1
	if eY == 0 {
		goto bl
	}
	z = b1
	b4 = ba
bm:
	eZ = m.G1
	if eZ == 0 {
		goto bn
	}
bo:
	e1 = m.G1
	b5 = 0
	if base.B2i32(e1 == b5)|base.B2i32(b2 == b5) != 0 {
		goto bp
	}
	bb = z
bq:
	e4 = m.G1
	if e4 == 0 {
		goto br
	}
bs:
	b6 = bb
bt:
	e5 = m.G1
	if e5 == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ff = m.G1
	if ff == 1 {
		g = V
		h = y
		i = d
		j = c
		k = W
		l = p
		n = 5
		goto a
	}
	av = b8
	goto ak
bh:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 8
	eO = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(b0)))
	eQ = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	au = eP
	b1 = eQ
	goto bi
bv:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = 0
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = au
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = z
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 8
	b8 = 0
	goto j
bj:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	b2 = eX
	goto bk
bl:
	b3 = *(*int32)(unsafe.Add(a, uint32(au)))
	z = b3
	b4 = base.B2i32(b3 == 0)
	goto bm
bn:
	if b4 != 0 {
		goto k
	}
	if z&3 != 0 {
		goto k
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if e0&31 == 5 {
		b6 = z
		goto bt
	}
k:
	goto bo
bp:
	m.StepsLeft = b - 1
	e2 = Fn4447(m, z, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		goto bv
	}
	bb = e2
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(au))) = bb
	goto bs
bu:
	b8 = b6
	goto j
al:
	b9 = 0
	fh = m.G1
	if fh == 2 {
		goto bw
	}
	A = av
	cb = b9
bx:
	fo = m.G1
	if fo == 2 {
		goto by
	}
	cc = b9
bz:
	fv = m.G1
	if fv == 0 {
		goto bA
	}
	bc = cb
bB:
	fx = m.G1
	if fx == 0 {
		goto bC
	}
	bd = bc
bD:
	fz = m.G1
	cd = 0
	if base.B2i32(fz == cd)|base.B2i32(cc == cd) != 0 {
		goto bE
	}
	cf = A
bF:
	cg = cf
bG:
	fC = m.G1
	if fC == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fM = m.G1
	if fM == 1 {
		g = V
		h = av
		i = d
		j = c
		k = W
		l = p
		n = 6
		goto a
	}
	be = ci
	goto am
bw:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 8
	fl = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(ca)))
	fn = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	A = fm
	cb = fn
	goto bx
bI:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = 0
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = A
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = bd
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 8
	ci = 0
	goto l
by:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	cc = fu
	goto bz
bA:
	fw = *(*int32)(unsafe.Add(a, uint32(A)))
	bc = base.B2i32(fw&18432 == 2048)
	goto bB
bC:
	if bc != 0 {
		cg = A
		goto bG
	}
	m.StepsLeft = b - 1
	fy = Fn4410(m, A)
	a = m.M
	b = m.StepsLeft
	bd = fy
	goto bD
bE:
	ce = 1
	m.StepsLeft = b - 1
	fA = Fn5886(m, bd, A, ce)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == ce {
		goto bI
	}
	cf = fA
	goto bF
bH:
	ci = cg
	goto l
an:
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	goto ao
aq:
	fP = *(*int32)(unsafe.Add(a, uint32(c)))
	X = 0
	aw = fP
	goto ar
as:
	m.StepsLeft = b - 1
	fR = Fn1917(m, aw)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		g = s
		h = X
		i = d
		j = c
		k = aw
		l = p
		n = 7
		goto a
	}
	B = fR
	goto at
au:
	ck = aV
	goto av
aw:
	cl = 0
	if B < cl {
		bf = cl
		goto m
	}
	cm = B & 16777215
	fV = *(*int32)(unsafe.Add(a, _consts[62]))
	if fV <= cm {
		bf = 0
		goto m
	}
	fW = *(*int32)(unsafe.Add(a, uint32(cm<<4)+uint32(_consts[63])))
	bf = fW
m:
	E = bf
	cG = B
	goto aD
ax:
	bg = 0
	fY = m.G1
	if fY == 2 {
		goto bJ
	}
	ax = c
	co = bg
bK:
	f5 = m.G1
	if f5 == 2 {
		goto bL
	}
	cp = bg
bM:
	gc = m.G1
	if gc == 0 {
		goto bN
	}
	C = co
	cr = bg
bO:
	gd = m.G1
	if gd == 0 {
		goto bP
	}
bQ:
	gf = m.G1
	cs = 0
	if base.B2i32(gf == cs)|base.B2i32(cp == cs) != 0 {
		goto bR
	}
	bh = C
bS:
	gi = m.G1
	if gi == 0 {
		goto bT
	}
bU:
	ct = bh
bV:
	gj = m.G1
	if gj == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gu = m.G1
	if gu == 1 {
		g = s
		h = X
		i = d
		j = c
		k = B
		l = p
		n = 8
		goto a
	}
	ay = cv
	goto ay
bJ:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 8
	f2 = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(cn)))
	f4 = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	ax = f3
	co = f4
	goto bK
bX:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = 0
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ax
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = C
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 8
	cv = 0
	goto n
bL:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	cp = gb
	goto bM
bN:
	cq = *(*int32)(unsafe.Add(a, uint32(ax)))
	C = cq
	cr = base.B2i32(cq == 0)
	goto bO
bP:
	if cr != 0 {
		goto o
	}
	if C&3 != 0 {
		goto o
	}
	ge = *(*int32)(unsafe.Add(a, uint32(C)))
	if ge&31 == 5 {
		ct = C
		goto bV
	}
o:
	goto bQ
bR:
	m.StepsLeft = b - 1
	gg = Fn4447(m, C, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		goto bX
	}
	bh = gg
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint32(ax))) = bh
	goto bU
bW:
	cv = ct
	goto n
az:
	cw = 0
	gw = m.G1
	if gw == 2 {
		goto bY
	}
	D = ay
	cy = cw
bZ:
	gD = m.G1
	if gD == 2 {
		goto b0
	}
	cz = cw
b1:
	gK = m.G1
	if gK == 0 {
		goto b2
	}
	bi = cy
b3:
	gM = m.G1
	if gM == 0 {
		goto b4
	}
	bj = bi
b5:
	gO = m.G1
	cA = 0
	if base.B2i32(gO == cA)|base.B2i32(cz == cA) != 0 {
		goto b6
	}
	cC = D
b7:
	cD = cC
b8:
	gR = m.G1
	if gR == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g1 = m.G1
	if g1 == 1 {
		g = s
		h = X
		i = d
		j = c
		k = ay
		l = p
		n = 9
		goto a
	}
	bk = cF
	goto aA
bY:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 8
	gA = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = *(*int32)(unsafe.Add(a, uint32(cx)))
	gC = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	D = gB
	cy = gC
	goto bZ
ca:
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = 0
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 4
	gX = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = D
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = bj
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 8
	cF = 0
	goto p
b0:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	cz = gJ
	goto b1
b2:
	gL = *(*int32)(unsafe.Add(a, uint32(D)))
	bi = base.B2i32(gL&18432 == 2048)
	goto b3
b4:
	if bi != 0 {
		cD = D
		goto b8
	}
	m.StepsLeft = b - 1
	gN = Fn4410(m, D)
	a = m.M
	b = m.StepsLeft
	bj = gN
	goto b5
b6:
	cB = 1
	m.StepsLeft = b - 1
	gP = Fn5886(m, bj, D, cB)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == cB {
		goto ca
	}
	cC = gP
	goto b7
b9:
	cF = cD
	goto p
aB:
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	goto aC
aE:
	I = cG
	goto aF
aG:
	g5 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aG = g5
	goto aJ
aH:
	az = 0
	g7 = m.G1
	if g7 == 2 {
		goto cb
	}
	Y = d
	cH = az
	cI = az
cc:
	hf = m.G1
	if hf == 2 {
		goto cd
	}
	Z = az
ce:
	hm = m.G1
	if hm == 0 {
		goto cf
	}
	F = cH
	cL = az
	aa = cI
cg:
	ho = m.G1
	if ho == 0 {
		goto ch
	}
ci:
	hq = m.G1
	cM = 0
	if base.B2i32(hq == cM)|base.B2i32(Z == cM) != 0 {
		goto cj
	}
	bm = F
ck:
	ht = m.G1
	if ht == 0 {
		goto cl
	}
cm:
	aA = bm
cn:
	hu = m.G1
	if hu != 0 {
		goto co
	}
	ab = aa + 12
cp:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(Z == 1) != 0 {
		goto cq
	}
	aB = aA
cr:
	hy = m.G1
	if hy == 0 {
		goto cs
	}
	aC = aB
ct:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(Z == 2) != 0 {
		goto cu
	}
cv:
	hC = m.G1
	if hC == 0 {
		goto cw
	}
	bn = aC
cx:
	hD = m.G1
	if hD == 0 {
		goto cy
	}
	bo = bn
cz:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(Z == 3) != 0 {
		goto cA
	}
cB:
	hG = m.G1
	if hG == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hQ = m.G1
	if hQ == 1 {
		g = s
		h = E
		i = d
		j = c
		k = I
		l = p
		n = 10
		goto a
	}
	cQ = cP
	goto aI
cb:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 12
	hb = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(bl)))
	hd = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	he = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	Y = hc
	cH = hd
	cI = he
	goto cc
b:
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = aF
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 4
	hM = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = aD
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = aa
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 12
	cP = 0
	goto q
cd:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	Z = hl
	goto ce
cf:
	hn = m.G0
	cJ = hn - 16
	m.G0 = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(Y)))
	F = cK
	cL = base.B2i32(cK == 0)
	aa = cJ
	goto cg
ch:
	if cL != 0 {
		goto r
	}
	if F&3 != 0 {
		goto r
	}
	hp = *(*int32)(unsafe.Add(a, uint32(F)))
	if hp&31 == 5 {
		aA = F
		goto cn
	}
r:
	goto ci
cj:
	m.StepsLeft = b - 1
	hr = Fn4447(m, F, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		aD = Y
		aE = F
		aF = 0
		goto b
	}
	bm = hr
	goto ck
cl:
	*(*int32)(unsafe.Add(a, uint32(Y))) = bm
	goto cm
co:
	ab = Y
	goto cp
cq:
	m.StepsLeft = b - 1
	hw = Fn5968(m, aA, ab)
	a = m.M
	b = m.StepsLeft
	cN = 1
	hx = m.G1
	if hx == cN {
		aD = ab
		aE = aA
		aF = cN
		goto b
	}
	aB = hw
	goto cr
cs:
	if aB != 0 {
		bn = aB
		goto cx
	}
	cO = *(*int32)(unsafe.Add(a, _consts[6]))
	hz = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if hz != 0 {
		bo = cO
		goto cz
	}
	aC = cO
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn2345(m, aC, 16852035, 0)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		aD = ab
		aE = aC
		aF = 2
		goto b
	}
	goto cv
cw:
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	m.G0 = aa + 16
	cP = bn
	goto q
cA:
	m.StepsLeft = b - 1
	Fn2345(m, bo, 16821241, 0)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		aD = ab
		aE = bo
		aF = 3
		goto b
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	cR = I
	goto aL
aM:
	hT = *(*int32)(unsafe.Add(a, uint32(E+4)))
	bv = hT
	goto aP
aN:
	aH = 0
	hV = m.G1
	if hV == 2 {
		goto cD
	}
	ac = c
	cS = aH
	cT = aH
cE:
	h3 = m.G1
	if h3 == 2 {
		goto cF
	}
	ad = aH
cG:
	ia = m.G1
	if ia == 0 {
		goto cH
	}
	G = cS
	cW = aH
	ae = cT
cI:
	ic = m.G1
	if ic == 0 {
		goto cJ
	}
cK:
	ie = m.G1
	cX = 0
	if base.B2i32(ie == cX)|base.B2i32(ad == cX) != 0 {
		goto cL
	}
	br = G
cM:
	ii = m.G1
	if ii == 0 {
		goto cN
	}
cO:
	aI = br
cP:
	ij = m.G1
	if ij != 0 {
		goto cQ
	}
	af = ae + 12
cR:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(ad == 1) != 0 {
		goto cS
	}
	aJ = aI
cT:
	in = m.G1
	if in == 0 {
		goto cU
	}
	aK = aJ
cV:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(ad == 2) != 0 {
		goto cW
	}
cX:
	ir = m.G1
	if ir == 0 {
		goto cY
	}
	bs = aK
cZ:
	is = m.G1
	if is == 0 {
		goto c0
	}
	bt = bs
c1:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(ad == 3) != 0 {
		goto c2
	}
c3:
	iv = m.G1
	if iv == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iF = m.G1
	if iF == 1 {
		g = s
		h = E
		i = aG
		j = c
		k = I
		l = p
		n = 11
		goto a
	}
	c1 = c0
	goto aO
cD:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 12
	hZ = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	h1 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	ac = h0
	cS = h1
	cT = h2
	goto cE
c:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = aN
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = aL
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = ae
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 12
	c0 = 0
	goto s
cF:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 4
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ad = h9
	goto cG
cH:
	ib = m.G0
	cU = ib - 16
	m.G0 = cU
	cV = *(*int32)(unsafe.Add(a, uint32(ac)))
	G = cV
	cW = base.B2i32(cV == 0)
	ae = cU
	goto cI
cJ:
	if cW != 0 {
		goto t
	}
	if G&3 != 0 {
		goto t
	}
	id = *(*int32)(unsafe.Add(a, uint32(G)))
	if id&31 == 5 {
		aI = G
		goto cP
	}
t:
	goto cK
cL:
	m.StepsLeft = b - 1
	ig = Fn4447(m, G, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		aL = ac
		aM = G
		aN = 0
		goto c
	}
	br = ig
	goto cM
cN:
	*(*int32)(unsafe.Add(a, uint32(ac))) = br
	goto cO
cQ:
	af = ac
	goto cR
cS:
	m.StepsLeft = b - 1
	il = Fn5968(m, aI, af)
	a = m.M
	b = m.StepsLeft
	cY = 1
	im = m.G1
	if im == cY {
		aL = af
		aM = aI
		aN = cY
		goto c
	}
	aJ = il
	goto cT
cU:
	if aJ != 0 {
		bs = aJ
		goto cZ
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[6]))
	io = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if io != 0 {
		bt = cZ
		goto c1
	}
	aK = cZ
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn2345(m, aK, 16852035, 0)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		aL = af
		aM = aK
		aN = 2
		goto c
	}
	goto cX
cY:
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	m.G0 = ae + 16
	c0 = bs
	goto s
c2:
	m.StepsLeft = b - 1
	Fn2345(m, bt, 16821241, 0)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		aL = af
		aM = bt
		aN = 3
		goto c
	}
	goto c3
c4:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(aO))) = aG
	*(*int32)(unsafe.Add(a, uint32(aQ))) = s
	*(*int32)(unsafe.Add(a, uint32(aS))) = p
	iH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(aT))) = iH
	*(*int32)(unsafe.Add(a, uint32(aP))) = bv
	*(*int32)(unsafe.Add(a, uint32(aR))) = E
	m.G0 = v + 16
	m.StepsLeft = b
	return
aR:
	m.StepsLeft = b - 1
	Fn6954(m, J, 2, 3)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		g = J
		h = ag
		i = ah
		j = ai
		k = aj
		l = ak
		n = 12
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	bx = bw
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn6954(m, bx, 2, 3)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		g = bx
		h = c2
		i = c3
		j = c4
		k = c5
		l = c6
		n = 13
		goto a
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	a2 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = a2
	ch = *(*int32)(unsafe.Add(a, uint32(a2+8)))
	m.StepsLeft = b - 1
	ci = Fn6940(m, ch)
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
	cm = Fn6285(m, O)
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
		P = 18652948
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
	a4 = 18654428
aE:
	P = a4
	goto c
aC:
	P = 18652944
	goto c
aB:
	P = 18652940
	goto c
aD:
	a4 = 18652876
	goto aE
w:
	a7 = cp
	goto x
z:
	m.StepsLeft = b - 1
	cr = Fn6971(m, d, h, 0)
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
	cy = Fn7069(m, j, f, af)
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
	cF = Fn6982(m, o, Q, R)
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
	c2 = *(*int32)(unsafe.Add(a, _consts[30]))
	ai = c2
	aj = bj
	goto aN
aO:
	if ai == 0 {
		goto aU
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[31]))
	if c4 == 0 {
		aO = ai
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bk
	ak = bk
	goto aP
aU:
	aO = 18637072
	goto h
aQ:
	m.StepsLeft = b - 1
	c6 = Fn7216(m, ak)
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
	dq = Fn5818(m, T, an, U)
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
	aS = *(*int32)(unsafe.Add(a, _consts[2]))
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
	dA = Fn7051(m, V, c, h, G, I, 0, H)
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
	dE = Fn6996(m, az, c, h, G, I, z, H)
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
	dI = *(*int32)(unsafe.Add(a, _consts[6]))
	aV = dI
	goto av
aw:
	m.StepsLeft = b - 1
	Fn2345(m, aV, 16831949, 0)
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
func Fn7136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ct, cu, cv, cw, cx, f, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, q, j, r, e, bf, bg, bh, bi, bj, bk, h, cJ, cK, cL int32
	var cM, cN, cO, cP, l, cQ, cR, i, cS, az, bl, bm, bn, aA, bo, cT int32
	var bp, cU, aB, c, aC, T, ae, J, n, cV, bq, cW, cX, s, cY, cZ int32
	var c0, c1, c2, c3, c4, br, c5, c6, d, bs, c7, c8, aD, c9, da, db int32
	var dc, dd, de, df, dg, bt, dh, bu, di, aE, dj, bv, dk, dl, dm, dn int32
	var do, dp, dq, bw, dr, ds, dt, bx, by, du, U, dv, aF, bz, af, aG int32
	var ag, t, dw, ah, bA, dx, aH, bB, bC, K, aI, bD, dy, u, L, N int32
	var O, dz, bE, ai, aJ, aK, aj, ak, dA, dB, dC, al, dD, dE, dF, aL int32
	var aM, v, w, V, W, dG, dH, o, dI, X, dJ, dK, dL, dM, dN, am int32
	var dO, dP, dQ, dR, an, bF, bG, bH, dS, dT, dU, dV, dW, dX, dY, bI int32
	var dZ, d0, bJ, bK, bL, bM, d1, bN, bO, bP, d2, d3, d4, aN, bQ, aO int32
	var aP, aQ, bR, bS, aR, d5, bT, d6, d7, d8, d9, ea, eb, ec, ed, ao int32
	var ee, ef, eg, bU, eh, Y, ei, bV, ap, ej, aS, bW, ek, bX, bY, bZ int32
	var aq, aT, aU, P, p, Z, el, Q, aa, b0, R, em, en, eo, ar, ep int32
	var eq, er, as, es, et, at, eu, ev, ew, b1, aV, ex, b2, aW, ey, ez int32
	var eA, eB, b3, b4, ab, eC, b5, b6, b7, b8, b9, ca, eD, aX, eE, cb int32
	var cc, cd, ce, cf, cg, aY, S, aZ, ch, ci, cj, ck, eF, eG, a0, eH int32
	var cl, a1, a2, cm, eI, ac, eJ, eK, au, eL, eM, a3, a4, av, aw, x int32
	var ax, a5, a6, a7, a8, eN, eO, a9, eP, cn, ba, bb, co, eQ, ad, eR int32
	var eS, ay, eT, eU, bc, eV, eW, eX, eY, eZ, e0, e1, e2, bd, e3, e4 int32
	var e5, e6, e7, e8, e9, cp, fa, cq, fb, be, fc, cr, fd, fe, ff, fg int32
	var fh, fi, fj, cs, fk, fl, fm, fn, fo, fp, fq, y, z, A, B, C int32
	var D, E, F, G, H, I, fr, fs, ft, fu, fv, fw, g, fx, fy, fz int32
	k = 0
	ct = m.G1
	if ct == 2 {
		goto k
	}
	q = l0
	j = l1
	r = l2
	e = l3
	bf = k
	bg = k
	bh = k
	bi = k
	bj = k
	bk = k
	h = k
l:
	cJ = m.G1
	if cJ == 2 {
		goto m
	}
	l = k
n:
	cQ = m.G1
	if cQ == 0 {
		goto o
	}
	c = bf
	aC = bg
	T = bh
	ae = bi
	J = bj
	n = bk
p:
	cV = m.G1
	bq = 0
	if base.B2i32(cV == bq)|base.B2i32(l == bq) != 0 {
		goto q
	}
	s = aC
r:
	cY = m.G1
	if cY == 0 {
		goto s
	}
t:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	U = ae
v:
	dv = m.G1
	if dv == 0 {
		goto w
	}
	ai = r
	aJ = s
	aK = T
	aj = U
	ak = J
x:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
	al = q
z:
	dD = m.G1
	if dD == 0 {
		goto A
	}
	aL = al
	aM = ai
	v = aJ
	w = aK
	V = aj
	W = ak
B:
	dG = m.G1
	if dG == 0 {
		goto C
	}
	o = e
D:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(l == 3) != 0 {
		goto E
	}
	Y = aM
F:
	ei = m.G1
	if ei == 0 {
		goto G
	}
	aq = aL
	aT = j
	aU = Y
	P = V
	p = W
	Z = n
H:
	el = m.G1
	if el == 0 {
		goto I
	}
	Q = aT
	aa = h
J:
	b0 = aq
	R = aU
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = m.G1
	if em == 0 {
		goto L
	}
	ar = b0
M:
	ep = m.G1
	if ep == 0 {
		goto N
	}
	as = ar
O:
	es = m.G1
	if es == 0 {
		goto P
	}
	at = as
Q:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(l == 4) != 0 {
		goto R
	}
	b1 = at
S:
	aV = b1
T:
	ex = m.G1
	if ex == 0 {
		goto U
	}
	aW = aV
V:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(l == 5) != 0 {
		goto W
	}
X:
	eA = m.G1
	if eA == 0 {
		goto Y
	}
	b3 = R
Z:
	b4 = aW
	ab = b3
aa:
	eC = m.G1
	if eC == 0 {
		goto ab
	}
	b6 = b4
ac:
	b7 = b6
	b8 = Q
	b9 = ab
	ca = aa
ad:
	eD = m.G1
	if eD == 0 {
		goto ae
	}
	cc = b7
	cd = b9
af:
	ce = cc
	cf = b8
	cg = cd
	aY = o
	S = v
	aZ = w
	ch = P
	ci = p
	cj = Z
	ck = ca
ag:
	eF = m.G1
	if eF == 0 {
		goto ah
	}
	a3 = ce
	a4 = cf
	av = cg
	aw = aY
	x = S
	ax = aZ
	a5 = ch
	a6 = ci
	a7 = cj
	a8 = ck
h:
	eN = m.G1
	if eN == 0 {
		goto ai
	}
	bc = a3
aj:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(l == 6) != 0 {
		goto ak
	}
al:
	fq = m.G1
	if fq == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 44
	cx = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	cz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cG = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cH = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	q = cy
	j = cI
	r = cz
	e = cA
	bf = cB
	bg = cC
	bh = cD
	bi = cE
	bj = cF
	bk = cG
	h = cH
	goto l
a:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = I
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = H
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 44
	m.StepsLeft = b
	return 0
m:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	l = cP
	goto n
o:
	cR = m.G0
	i = cR - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = e
	cS = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = cS
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 10
	az = 0
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = az
	bl = 12
	bm = *(*int32)(unsafe.Add(a, uint32(e+bl)))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(e+28)))
	aA = *(*int32)(unsafe.Add(a, uint32(bn+16)))
	bo = *(*int32)(unsafe.Add(a, uint32(aA+44)))
	cT = *(*int32)(unsafe.Add(a, uint32(bn+bl)))
	bp = base.B2i32(bo != cT)
	if bp == az {
		goto an
	}
	aB = az
ao:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = aB
	c = i
	aC = aB
	T = bm
	ae = bp
	J = aA
	n = bo
	goto p
an:
	cU = *(*int32)(unsafe.Add(a, uint32(aA+48)))
	aB = cU
	goto ao
q:
	m.StepsLeft = b - 1
	cW = Fn2944(m, 24600)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		y = q
		z = j
		A = r
		B = e
		C = aC
		D = T
		E = ae
		F = J
		G = n
		H = h
		I = 0
		goto a
	}
	s = cW
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[68]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	goto t
u:
	c0 = m.G1
	if c0 == 2 {
		goto ap
	}
	d = s
	bs = 0
aq:
	c7 = m.G0
	c8 = m.G1
	if c8 != 0 {
		goto ar
	}
	aD = c7
as:
	c9 = m.G1
	da = m.G1
	if da == 2 {
		goto at
	}
	bt = 0
au:
	if base.B2i32(c9 == 0)|base.B2i32(bt == 0) != 0 {
		goto av
	}
	bv = d
aw:
	dk = m.G1
	if dk == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	by = 1
	du = m.G1
	if du == by {
		y = q
		z = j
		A = r
		B = e
		C = s
		D = T
		E = ae
		F = J
		G = n
		H = h
		I = by
		goto a
	}
	U = bx
	goto v
ay:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = d
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = aD
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 8
	bx = 0
	goto i
ap:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 8
	c4 = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(br)))
	c6 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	d = c5
	bs = c6
	goto aq
ar:
	aD = bs
	goto as
at:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	bt = dg
	goto au
av:
	dh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	switch dh {
	case 0:
		goto az
	case 1:
		goto aA
	default:
	case 3:
		goto aB
	}
	m.StepsLeft = b - 1
	Fn8100(m, 16946646, 16886370, 108, 16837513)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dj = m.G1
	if dj == 1 {
		goto ay
	}
	bv = aE
	goto aw
az:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69]))) = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = d
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 24584
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[71]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[72])) = d
	m.StepsLeft = b - 1
	Fn8223(m, d)
	a = m.M
	b = m.StepsLeft
	aE = -1
	goto e
aB:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68]))) = 2
	*(*int32)(unsafe.Add(a, _consts[70])) = 0
	di = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	aE = di
	goto e
aA:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68]))) = 2
	bu = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = bu
	aE = bu
	goto e
ax:
	m.G0 = aD
	bx = bv
	goto i
w:
	if U != 0 {
		aL = q
		aM = r
		v = s
		w = T
		V = U
		W = J
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = c + 8
	aF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if r != 0 {
		goto aC
	}
	af = 0
	aG = *(*int32)(unsafe.Add(a, uint32(aF+16)))
	ag = *(*int32)(unsafe.Add(a, uint32(aG)))
	t = ag & 2147418113
	dw = base.B2i32(t == 858980353)
	if t == 858980353 {
		u = af
		L = t
		N = ag
		O = dw
		goto b
	}
	ah = base.B2i32(t == 1145307137)
	if t == 1145307137 {
		u = af
		L = t
		N = ag
		O = ah
		goto b
	}
	if ag&2 == 0 {
		goto aD
	}
	bC = aG
	K = t
aE:
	aI = base.B2i32(K == 858980353)
	if K == 858980353 {
		u = af
		L = K
		N = aI
		O = ah
		goto b
	}
	bD = base.B2i32(K == 1145307137)
	if K == 1145307137 {
		u = af
		L = bD
		N = aI
		O = ah
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bC-4)))
	u = dy
	L = bD
	N = aI
	O = ah
b:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bE = dz + 80
	*(*int32)(unsafe.Add(a, uint32(bE))) = u
	ai = u
	aJ = bE
	aK = L
	aj = N
	ak = O
	goto x
aC:
	bz = aF + 20
	*(*int32)(unsafe.Add(a, uint32(bz))) = r
	u = aF + 12 | 3
	L = bz
	N = U
	O = J
	goto b
aD:
	bA = aG
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bA-4)))
	aH = dx & -4
	bB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bB&2 == 0 {
		bA = aH
		goto aF
	}
	bC = aH
	K = bB & 2147418113
	goto aE
y:
	m.StepsLeft = b - 1
	dB = m.T0[q].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		y = q
		z = j
		A = ai
		B = e
		C = aJ
		D = aK
		E = aj
		F = ak
		G = n
		H = h
		I = 2
		goto a
	}
	al = dB
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = al
	dE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ce = al
	cf = j
	cg = ai
	aY = e
	S = dE
	aZ = dF
	ch = aj
	ci = ak
	cj = n
	ck = h
	goto ag
C:
	dH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	o = dH
	goto D
E:
	X = 0
	dJ = m.G1
	if dJ == 2 {
		goto aG
	}
	an = o
	bF = X
	bG = X
	bH = X
aH:
	dS = m.G1
	if dS == 2 {
		goto aI
	}
	bI = X
aJ:
	dZ = m.G1
	d0 = m.G1
	if d0 != 0 {
		goto aK
	}
	bJ = 12
	bK = *(*int32)(unsafe.Add(a, uint32(an+bJ)))
	bL = 16
	bM = bK + bL
	d1 = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(an+28)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+bL)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bP+44)))
	d3 = *(*int32)(unsafe.Add(a, uint32(bO+bJ)))
	if d2 == d3 {
		goto aL
	}
	aN = bN
aM:
	bQ = *(*int32)(unsafe.Add(a, uint32(bK+20)))
	aO = d1
	aP = bQ
	aQ = aN
	bR = base.B2i32(aN == bQ)
aN:
	if bR != 0 {
		goto aO
	}
	bS = 1
aP:
	aR = 0
	d5 = m.G1
	if base.B2i32(d5 == aR)|base.B2i32(bI == aR) != 0 {
		goto aQ
	}
	bT = aR
aR:
	if bT != 0 {
		goto aS
	}
aT:
	d7 = m.G1
	if d7 == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eh = m.G1
	if eh == 1 {
		y = aL
		z = j
		A = aM
		B = o
		C = v
		D = w
		E = V
		F = W
		G = n
		H = h
		I = 3
		goto a
	}
	Y = bU
	goto F
aG:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 16
	dN = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(am)))
	dP = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(am)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = dO
	bF = dR
	bG = dP
	bH = dQ
	goto aH
aV:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = 0
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aO
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 16
	bU = 0
	goto j
aI:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	bI = dY
	goto aJ
aK:
	aO = bF
	aP = bG
	aQ = bH
	bR = X
	goto aN
aL:
	d4 = *(*int32)(unsafe.Add(a, uint32(bP+48)))
	aN = d4
	goto aM
aO:
	bS = dZ
	goto aP
aQ:
	bT = bS
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn7443(m, aP, aQ)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto aV
	}
	goto aT
aU:
	bU = aO
	goto j
G:
	bV = Y - 2
	switch bV {
	case 0, 2:
	default:
		a3 = bV
		a4 = j
		av = Y
		aw = o
		x = v
		ax = w
		a5 = V
		a6 = W
		a7 = n
		a8 = h
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ej = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aS = *(*int32)(unsafe.Add(a, uint32(ej+76)))
	bW = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	ek = base.B2i32(ap != bW)
	if ap != bW {
		a3 = ek
		a4 = ap
		av = Y
		aw = o
		x = v
		ax = w
		a5 = V
		a6 = W
		a7 = aS
		a8 = h
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+8)))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aq = base.B2i32(bY == bZ)
	aT = ap
	aU = bY
	P = bZ
	p = bX
	Z = aS
	goto H
I:
	if aq != 0 {
		b7 = aq
		b8 = aT
		b9 = aU
		ca = h
		goto ad
	}
	Q = p + 8
	aa = p + 20
	goto J
L:
	en = *(*int32)(unsafe.Add(a, uint32(R+16)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ar = base.B2i32(eo&2147418113 == 1431633921)
	goto M
N:
	if ar != 0 {
		aW = ar
		goto V
	}
	eq = *(*int32)(unsafe.Add(a, uint32(p+16)))
	er = *(*int32)(unsafe.Add(a, uint32(aa)))
	as = base.B2i32(eq&(er^-1) == 0)
	goto O
P:
	if as != 0 {
		aV = as
		goto T
	}
	et = *(*int32)(unsafe.Add(a, uint32(p+28)))
	at = et
	goto Q
R:
	m.StepsLeft = b - 1
	ev = Fn6366(m, at, 0)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		y = at
		z = Q
		A = R
		B = o
		C = v
		D = w
		E = P
		F = p
		G = Z
		H = aa
		I = 4
		goto a
	}
	b1 = ev
	goto S
U:
	b2 = R + 28
	*(*int32)(unsafe.Add(a, uint32(Q))) = b2
	b4 = aV
	ab = b2
	goto aa
W:
	m.StepsLeft = b - 1
	Fn7139(m)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		y = aW
		z = Q
		A = R
		B = o
		C = v
		D = w
		E = P
		F = p
		G = Z
		H = aa
		I = 5
		goto a
	}
	goto X
Y:
	eB = *(*int32)(unsafe.Add(a, uint32(Q)))
	b3 = eB
	goto Z
ab:
	b5 = base.B2i32(ab != P)
	if ab != P {
		b0 = b5
		R = ab
		goto K
	}
	b6 = b5
	goto ac
ae:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aX+76))) = 2
	eE = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	*(*int32)(unsafe.Add(a, uint32(eE+16))) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cb
	cc = cb
	cd = aX
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(aY+12))) = aZ
	eG = m.G0
	a0 = eG - 16
	m.G0 = a0
	if S == 0 {
		goto f
	}
	eH = *(*int32)(unsafe.Add(a, _consts[24]))
	if eH != 0 {
		goto aW
	}
	m.StepsLeft = b - 1
	Fn8210(m, S)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = a0 + 16
	eM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.G0 = c + 48
	m.StepsLeft = b
	return eM
aW:
	cl = *(*int32)(unsafe.Add(a, _consts[22]))
	if cl == 0 {
		goto aX
	}
	ac = cl
aY:
	if ac == 0 {
		au = ac
		goto c
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[34]))
	if eJ != 0 {
		au = ac
		goto c
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ac+328)))
	m.StepsLeft = b - 1
	Fn2890(m, eK, S)
	a = m.M
	b = m.StepsLeft
	goto f
c:
	m.StepsLeft = b - 1
	eL = Fn2800(m, au)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, eL, S)
	a = m.M
	b = m.StepsLeft
	goto f
aX:
	a1 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = a1
	a2 = 0
	if a1 == a2 {
		au = a2
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	if cm == 0 {
		au = a2
		goto c
	}
	eI = *(*int32)(unsafe.Add(a, uint32(cm+12)))
	ac = eI
	goto aY
ai:
	*(*int32)(unsafe.Add(a, uint32(aw+12))) = ax
	eO = m.G0
	a9 = eO - 16
	m.G0 = a9
	if x == 0 {
		goto g
	}
	eP = *(*int32)(unsafe.Add(a, _consts[24]))
	if eP != 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	Fn8210(m, x)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = a9 + 16
	eU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bc = eU
	goto aj
aZ:
	cn = *(*int32)(unsafe.Add(a, _consts[22]))
	if cn == 0 {
		goto a0
	}
	ad = cn
a1:
	if ad == 0 {
		ay = ad
		goto d
	}
	eR = *(*int32)(unsafe.Add(a, _consts[34]))
	if eR != 0 {
		ay = ad
		goto d
	}
	eS = *(*int32)(unsafe.Add(a, uint32(ad+328)))
	m.StepsLeft = b - 1
	Fn2890(m, eS, x)
	a = m.M
	b = m.StepsLeft
	goto g
d:
	m.StepsLeft = b - 1
	eT = Fn2800(m, ay)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, eT, x)
	a = m.M
	b = m.StepsLeft
	goto g
a0:
	ba = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = ba
	bb = 0
	if ba == bb {
		ay = bb
		goto d
	}
	co = *(*int32)(unsafe.Add(a, uint32(ba+28)))
	if co == 0 {
		ay = bb
		goto d
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(co+12)))
	ad = eQ
	goto a1
ak:
	eW = m.G1
	if eW == 2 {
		goto a2
	}
	bd = bc
a3:
	e3 = m.G1
	if e3 == 2 {
		goto a4
	}
	cp = 0
a5:
	fa = m.G1
	if fa == 0 {
		goto a6
	}
	be = bd
a7:
	fc = m.G1
	cr = 0
	if base.B2i32(fc == cr)|base.B2i32(cp == cr) != 0 {
		goto a8
	}
a9:
	fe = m.G1
	if fe == 0 {
		goto ba
	}
bb:
	fp = m.G1
	if fp == 1 {
		y = bc
		z = a4
		A = av
		B = aw
		C = x
		D = ax
		E = a5
		F = a6
		G = a7
		H = a8
		I = 6
		goto a
	}
	goto al
a2:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	bd = e2
	goto a3
bc:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = 0
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	cs = 4
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + cs
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = be
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + cs
	goto bb
a4:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	cp = e9
	goto a5
a6:
	cq = *(*int32)(unsafe.Add(a, uint32(bd+12)))
	*(*int32)(unsafe.Add(a, uint32(cq+16))) = av
	fb = *(*int32)(unsafe.Add(a, uint32(cq+8)))
	be = fb
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn8012(m, be)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		goto bc
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7190(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bN, bO, bP, bQ, bR, u, bS, bT, bU, bV, bW, bX, bY, h, i int32
	var a5, as, a6, a7, t, bZ, b0, b1, b2, b3, b4, b5, f, b6, b7, a8 int32
	var b8, a9, S, v, at, b9, T, ca, ba, C, D, cb, bb, au, av, cc int32
	var cd, g, U, y, d, ce, cf, cg, aw, V, ch, bc, bd, ci, cj, z int32
	var ck, cl, W, cm, cn, co, cp, cq, cr, cs, ct, X, cu, cv, cw, cx int32
	var cy, cz, cA, cB, be, ax, cC, cD, cE, cF, cG, E, cH, cI, cJ, cK int32
	var cL, ay, az, Y, bf, bg, cM, cN, cO, cP, cQ, cR, cS, bh, cT, cU int32
	var aA, bi, cV, cW, cX, aB, aC, cY, bj, cZ, c0, bk, c1, c2, c3, c4 int32
	var c5, c6, c7, F, c8, c9, da, bl, db, bm, dc, dd, de, df, dg, dh int32
	var bn, di, dj, dk, dl, dm, bo, bp, dn, c, do, bq, dp, dq, aD, aE int32
	var G, e, s, dr, ds, dt, du, br, bs, bt, H, Z, dv, aF, aG, dw int32
	var dx, aH, dy, aI, I, aa, dz, aJ, aK, dA, dB, ab, dC, aL, ac, J int32
	var dD, aM, aN, dE, dF, aO, dG, dH, bu, aP, K, L, N, dI, dJ, dK int32
	var dL, dM, dN, bv, ad, dO, bw, dP, dQ, ae, aQ, dR, af, dS, dT, dU int32
	var dV, dW, aR, dX, dY, dZ, O, bx, by, d0, d1, d2, d3, d4, d5, d6 int32
	var aS, d7, d8, d9, ag, aT, ea, ah, eb, ec, ed, A, B, P, bz, ee int32
	var ef, eg, bA, Q, bB, eh, ai, ei, bC, ej, ek, aU, el, bD, aV, em int32
	var en, bE, eo, bF, R, ep, eq, bG, aW, er, es, bH, aj, et, bI, bJ int32
	var bK, eu, ev, ew, ex, ey, ez, aX, eA, eB, eC, bL, eD, aY, eE, bM int32
	var aZ, a0, a1, a2, a3, eF, eG, ak, eH, eI, eJ, al, am, an, ao, ap int32
	var aq, ar, eK, eL, a4, eM, eN, eO, j, k, l, n, o, p, q, r int32
	var eP, eQ, eR, eS, eT, eU, w, eV, eW, eX int32
	x = 0
	bN = m.G1
	if bN == 2 {
		goto n
	}
	h = l0
	i = l1
	a5 = x
	as = x
	a6 = x
	a7 = x
	t = x
o:
	bZ = m.G1
	if bZ == 2 {
		goto p
	}
	f = x
q:
	b6 = m.G1
	if b6 == 0 {
		goto r
	}
	S = a5
	v = a6
	at = a7
s:
	b9 = m.G1
	if b9 == 0 {
		goto t
	}
	g = S
	U = as
	y = v
	d = at
u:
	ce = m.G1
	if ce|y == 0 {
		goto v
	}
	V = i
w:
	ch = m.G1
	bc = 0
	if base.B2i32(ch == bc)|base.B2i32(f == bc) != 0 {
		goto x
	}
	z = U
y:
	ck = m.G1
	if ck == 0 {
		goto z
	}
	W = h
A:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	c = V
C:
	do = m.G1
	if do == 0 {
		goto D
	}
	G = W
	e = y
	s = t
E:
	dr = m.G1
	if dr == 0 {
		goto F
	}
G:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
b:
	du = m.G1
	if du == 0 {
		goto I
	}
	H = G
	Z = z
J:
	dv = m.G1
	if dv == 0 {
		goto K
	}
	aG = Z
L:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
N:
	aH = aG
e:
	dy = m.G1
	if dy == 0 {
		goto O
	}
	I = H
	aa = aH
P:
	dz = m.G1
	if dz == 0 {
		goto Q
	}
	aK = aa
R:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
T:
	ab = aK
f:
	dC = m.G1
	if dC == 0 {
		goto U
	}
	ac = I
	J = g
V:
	dD = m.G1
	if dD == 0 {
		goto W
	}
	aN = ac
X:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
Z:
	aO = aN
g:
	dG = m.G1
	if dG == 0 {
		goto aa
	}
	K = aO
	L = J
	N = ab
ab:
	dI = m.G1
	if dI == 0 {
		goto ac
	}
ad:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(f == 6) != 0 {
		goto ae
	}
af:
	dL = m.G1
	if dL == 0 {
		goto ag
	}
	bv = K
ah:
	ad = bv
h:
	dO = m.G1
	if dO == 0 {
		goto ai
	}
	ae = ad
	aQ = L
aj:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
	aY = aQ
al:
	eE = m.G1
	if eE == 0 {
		goto am
	}
	bM = ae
	aZ = c
	a0 = aY
	a1 = N
	a2 = e
	a3 = s
an:
	eF = m.G1
	if eF == 0 {
		goto ao
	}
	ak = bM
ap:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(f == 8) != 0 {
		goto aq
	}
ar:
	eJ = m.G1
	if eJ == 0 {
		goto as
	}
	al = ak
	am = aZ
	an = a0
	ao = a1
	ap = a2
	aq = d
	ar = a3
c:
	eK = m.G1
	if eK == 0 {
		goto at
	}
	a4 = al
au:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(f == 9) != 0 {
		goto av
	}
aw:
	eO = m.G1
	if eO == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 28
	bR = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(u)))
	bT = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = bS
	i = bY
	a5 = bT
	as = bV
	a6 = bU
	a7 = bW
	t = bX
	goto o
a:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = r
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = q
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 28
	m.StepsLeft = b
	return 0
p:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	f = b5
	goto q
r:
	b7 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	a8 = b7 << 2
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	a9 = a8 + b8
	S = base.B2i32(uint32(a9) <= uint32(i))
	v = a9
	at = a8
	goto s
t:
	if S != 0 {
		al = h
		am = i
		an = S
		ao = as
		ap = v
		aq = at
		ar = t
		goto c
	}
	T = i
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if ca != 0 {
		C = T
		goto az
	}
	ba = T + 28
	if uint32(ba) < uint32(v) {
		T = ba
		goto ay
	}
	C = 0
az:
	D = i
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(D+16)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	au = base.B2i32(bb&128 == 0)
	if bb&128 == 0 {
		goto aB
	}
	av = D + 28
	if uint32(av) < uint32(v) {
		D = av
		goto aA
	}
	al = h
	am = i
	an = C
	ao = au
	ap = v
	aq = av
	ar = t
	goto c
aB:
	if C == 0 {
		al = h
		am = i
		an = C
		ao = au
		ap = v
		aq = D
		ar = t
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(i+16)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	g = C
	U = au
	y = base.B2i32(cd&128 == 0)
	d = D
	goto u
v:
	cf = *(*int32)(unsafe.Add(a, uint32(i+44)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	aw = cg & 128
	if aw != 0 {
		bM = h
		aZ = aw
		a0 = g
		a1 = U
		a2 = y
		a3 = t
		goto an
	}
	V = aw
	goto w
x:
	bd = 0
	m.StepsLeft = b - 1
	ci = Fn7145(m, h, g, bd)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		j = h
		k = V
		l = g
		n = U
		o = y
		p = d
		q = t
		r = bd
		goto a
	}
	z = ci
	goto y
z:
	cl = *(*int32)(unsafe.Add(a, _consts[73]))
	W = cl
	goto A
B:
	cn = m.G1
	if cn == 2 {
		goto aC
	}
	X = W
aD:
	cu = m.G1
	cv = m.G1
	if cv == 2 {
		goto aE
	}
	be = 0
aF:
	if base.B2i32(cu == 0)|base.B2i32(be == 0) != 0 {
		goto aG
	}
	bm = X
aH:
	dc = m.G1
	if dc == 0 {
		bo = bm
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bp = 1
	dn = m.G1
	if dn == bp {
		j = W
		k = V
		l = g
		n = z
		o = y
		p = d
		q = t
		r = bp
		goto a
	}
	c = bo
	goto C
aC:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	X = ct
	goto aD
aI:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	bn = 4
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + bn
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = X
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + bn
	bo = 0
	goto i
aE:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	be = cB
	goto aF
aG:
	ax = 0
	cC = m.G1
	if cC == 2 {
		goto aJ
	}
	ay = X
	az = 28
	Y = 17997536
	bf = ax
	bg = ax
aK:
	cM = m.G1
	if cM == 2 {
		goto aL
	}
	bh = ax
aM:
	cT = m.G1
	if cT == 0 {
		goto aN
	}
	aB = bf
	aC = bg
aO:
	cY = m.G1
	bj = 0
	if base.B2i32(cY == bj)|base.B2i32(bh == bj) != 0 {
		goto aP
	}
	bk = Y
aQ:
	c1 = m.G1
	if c1 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	db = m.G1
	if db == 1 {
		goto aI
	}
	bm = bl
	goto aH
aJ:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 20
	cG = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(E)))
	cI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ay = cH
	az = cI
	Y = cJ
	bf = cL
	bg = cK
	goto aK
aS:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ay
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aB
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 20
	bl = 0
	goto j
aL:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	bh = cS
	goto aM
aN:
	cU = m.G0
	aA = cU - 16
	m.G0 = aA
	bi = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bi
	cV = *(*int32)(unsafe.Add(a, uint32(bi+28)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV+12)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW+328)))
	aB = cX
	aC = aA
	goto aO
aP:
	m.StepsLeft = b - 1
	cZ = Fn2826(m, aB, ay, az, Y)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto aS
	}
	bk = cZ
	goto aQ
aR:
	m.G0 = aC + 16
	bl = bk
	goto j
D:
	bq = c + 20
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if dp&1 == 0 {
		goto aT
	}
	aD = bq
aU:
	aE = *(*int32)(unsafe.Add(a, uint32(z+4)))
	*(*int32)(unsafe.Add(a, uint32(aD+12))) = aE
	G = aE
	e = aD
	s = base.B2i32(aE == 0)
	goto E
aT:
	dq = *(*int32)(unsafe.Add(a, uint32(bq)))
	aD = dq
	goto aU
F:
	if s != 0 {
		goto b
	}
	if G&3 != 0 {
		goto b
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn2819(m, c, G)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		j = G
		k = c
		l = g
		n = z
		o = e
		p = d
		q = s
		r = 2
		goto a
	}
	goto b
I:
	br = 8
	bs = *(*int32)(unsafe.Add(a, uint32(z+br)))
	*(*int32)(unsafe.Add(a, uint32(e+br))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	H = bt
	Z = base.B2i32(bt == 0)
	goto J
K:
	if Z != 0 {
		aH = Z
		goto e
	}
	aF = H & 3
	if aF != 0 {
		aH = aF
		goto e
	}
	aG = aF
	goto L
M:
	m.StepsLeft = b - 1
	Fn2819(m, c, H)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		j = H
		k = c
		l = g
		n = aG
		o = e
		p = d
		q = s
		r = 3
		goto a
	}
	goto N
O:
	aI = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(e+4))) = aI
	I = aI
	aa = base.B2i32(aI == 0)
	goto P
Q:
	if aa != 0 {
		ab = aa
		goto f
	}
	aJ = I & 3
	if aJ != 0 {
		ab = aJ
		goto f
	}
	aK = aJ
	goto R
S:
	m.StepsLeft = b - 1
	Fn2819(m, c, I)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		j = I
		k = c
		l = g
		n = aK
		o = e
		p = d
		q = s
		r = 4
		goto a
	}
	goto T
U:
	aL = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aL
	ac = base.B2i32(aL == 0)
	J = aL
	goto V
W:
	if ac != 0 {
		aO = ac
		goto g
	}
	aM = J & 3
	if aM != 0 {
		aO = aM
		goto g
	}
	aN = aM
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2819(m, c, J)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		j = aN
		k = c
		l = J
		n = ab
		o = e
		p = d
		q = s
		r = 5
		goto a
	}
	goto Z
aa:
	dH = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bu = *(*int32)(unsafe.Add(a, uint32(dH+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(bu+28)))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aP
	K = bu
	L = aP
	N = base.B2i32(aP == 0)
	goto ab
ac:
	if N != 0 {
		ad = K
		goto h
	}
	if L&3 != 0 {
		ad = K
		goto h
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn2819(m, c, L)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		j = K
		k = c
		l = L
		n = N
		o = e
		p = d
		q = s
		r = 6
		goto a
	}
	goto af
ag:
	dM = *(*int32)(unsafe.Add(a, uint32(d+8)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM+4)))
	bv = dN
	goto ah
ai:
	bw = e + 24
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(ad+84))))
	dQ = int32(uint32(dP)>>6) & 1
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(dQ)
	ae = e + 20
	aQ = bw
	goto aj
ak:
	af = 0
	dS = m.G1
	if dS == 2 {
		goto aV
	}
	O = d
	bx = af
	by = af
aW:
	d0 = m.G1
	if d0 == 2 {
		goto aX
	}
	aS = af
aY:
	d7 = m.G1
	if d7 == 0 {
		goto aZ
	}
	ag = bx
	aT = by
a0:
	ea = m.G1
	if ea == 0 {
		goto a1
	}
	A = O
	B = ag
	P = aT
	bz = af
a2:
	ee = m.G1
	if ee == 0 {
		goto a3
	}
	Q = B
	bB = bz
a4:
	eh = m.G1
	if eh == 0 {
		goto a5
	}
	ai = A
a6:
	ei = m.G1
	bC = 0
	if base.B2i32(ei == bC)|base.B2i32(aS == bC) != 0 {
		goto a7
	}
	aU = Q
a8:
	el = m.G1
	if el == 0 {
		R = aU
		goto k
	}
	bD = ai
	aV = aU
a9:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(aS == 1) != 0 {
		goto ba
	}
	bF = aV
bb:
	R = bF
k:
	ep = m.G1
	if ep == 0 {
		goto bc
	}
	bG = R
bd:
	aW = bG
be:
	er = m.G1
	if er == 0 {
		goto bf
	}
	bH = aW
bg:
	aj = bH
d:
	et = m.G1
	if et == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eD = m.G1
	if eD == 1 {
		j = ae
		k = c
		l = aQ
		n = N
		o = e
		p = d
		q = s
		r = 7
		goto a
	}
	aY = bL
	goto al
aV:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 12
	dW = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(aR)))
	dY = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	O = dX
	bx = dY
	by = dZ
	goto aW
m:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = bK
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = bI
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = P
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 12
	bL = 0
	goto l
aX:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	aS = d6
	goto aY
aZ:
	d8 = *(*int32)(unsafe.Add(a, uint32(O+16)))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	ag = 0
	aT = d9 & 128
	goto a0
a1:
	if aT != 0 {
		aj = ag
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(O+8)))
	eb = base.B2i32(ah == 0)
	if ah == 0 {
		aj = ag
		goto d
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ed = *(*int32)(unsafe.Add(a, uint32(O)))
	A = ed
	B = ec
	P = ah
	bz = eb
	goto a2
a3:
	if A != 0 {
		bA = *(*int32)(unsafe.Add(a, uint32(B)))
		Q = bA
		bB = base.B2i32(bA == A)
		goto a4
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(B+84))))
	if ef&31 == 0 {
		aW = B
		goto be
	}
	eg = *(*int32)(unsafe.Add(a, uint32(B+36)))
	R = eg
	goto k
a5:
	if bB != 0 {
		bD = A
		aV = Q
		goto a9
	}
	ai = (A - Q) >> 2
	goto a6
a7:
	m.StepsLeft = b - 1
	ej = Fn4028(m, P, ai)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		bI = ai
		bJ = Q
		bK = 0
		goto m
	}
	aU = ej
	goto a8
ba:
	m.StepsLeft = b - 1
	en = Fn4027(m, P, 0)
	a = m.M
	b = m.StepsLeft
	bE = 1
	eo = m.G1
	if eo == bE {
		bI = bD
		bJ = aV
		bK = bE
		goto m
	}
	bF = en
	goto bb
bc:
	if R != 0 {
		aj = R
		goto d
	}
	eq = *(*int32)(unsafe.Add(a, uint32(P+4)))
	bG = eq
	goto bd
bf:
	es = *(*int32)(unsafe.Add(a, uint32(aW+36)))
	bH = es
	goto bg
bh:
	bL = aj
	goto l
am:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aY
	m.StepsLeft = b
	return c
ao:
	eG = *(*int32)(unsafe.Add(a, _consts[28]))
	ak = eG
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2345(m, ak, 16818519, 0)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		j = ak
		k = aZ
		l = a0
		n = a1
		o = a2
		p = d
		q = a3
		r = 8
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	eL = *(*int32)(unsafe.Add(a, _consts[28]))
	a4 = eL
	goto au
av:
	m.StepsLeft = b - 1
	Fn2345(m, a4, 16924893, 0)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		j = a4
		k = am
		l = an
		n = ao
		o = ap
		p = aq
		q = ar
		r = 9
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Fn7259(m, v, i, o, d)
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
	cK = Fn4449(m, q, 7, 16780924, 3361)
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
	Fn7289(m, Z, aa, 0, C, d, d)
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
	dj = Fn7293(m, ac, ad, ag, o, ae, af)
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
	bI = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = bI
	aF = bI
	goto aM
aN:
	bK = 1
	m.StepsLeft = b - 1
	Fn6950(m, aF, bK)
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
func Fn7390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	cL = *(*int32)(unsafe.Add(a, _consts[30]))
	aa = cL
	ab = a6
	goto aG
aH:
	if aa == 0 {
		goto aN
	}
	cN = *(*int32)(unsafe.Add(a, _consts[31]))
	if cN == 0 {
		aC = aa
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = a7
	ac = a7
	goto aI
aN:
	aC = 18637072
	goto g
aJ:
	m.StepsLeft = b - 1
	cP = Fn7216(m, ac)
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
	c8 = Fn5818(m, P, ae, Q)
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
	dg = Fn6971(m, R, j, 0)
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
	dp = Fn6366(m, al, 0)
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
	dP = *(*int32)(unsafe.Add(a, _consts[74]))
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
	dS = Fn6292(m, 16889898, 17)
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
	*(*int32)(unsafe.Add(a, _consts[74])) = aL
	goto a6
a0:
	m.StepsLeft = b - 1
	dW = Fn6840(m, ap, aM)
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
	ec = Fn4428(m, r, e)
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
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 4007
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
	eh = Fn7053(m, D, c, X)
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
	eq = Fn7051(m, D, av, J, aw, X, I, au)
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
	eK = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	eL = Fn4410(m, aQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(ax))) = eL
	aT = eK
	aU = ax
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn2345(m, aT, 16942922, aU)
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
func Fn7860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	k := m.StepsLeft
	if k < 0 {
		k = base.StepsOut(m, k)
	}
	a := m.M
	var g, a0, a1, a2, a3, a4, c, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, d, p, q, D, r, E, s, ak, al, am, an, ao int32
	var F, bi, bj, bk, bl, bm, bn, bo, G, bp, bq, j, ap, br, aq, H int32
	var ar, I, J, K, L, bs, as, bt, at, au, bu, bv, N, n, O, o int32
	var b, P, Q, R, S, bw, bx, av, by, t, u, v, w, bz, aw, bA int32
	var bB, bC, bD, bE, x, bF, bG, bH, bI, y, T, U, V, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, ax, ay, bR, bS, az, bT, bU, bV, bW, bX, bY int32
	var bZ, z, b0, b1, b2, aA, b3, W, b4, aB, aC, aD, X, aE, aF, aG int32
	var b5, A, Y, Z, b6, b7, b8, b9, ca, cb, h, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, cm, B, aH, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, cn, co, cp, cq, cr, cs, ct, aI, cu, aJ, l, aK, cv, cw, aj int32
	var aL, aM, C, cx, aN, cy, cz, aO, f, cA, cB, cC, cD, cE, cF, cG int32
	var cH, i, cI, cJ, cK, aP, aQ, cL, aR, cM, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, cN, cO, cP, cQ, cR, cS, e, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4 int64
	g = 0
	a0 = m.G1
	if a0 == 2 {
		goto e
	}
	d = l0
	p = l1
	q = l2
	D = l3
	r = l4
	E = l5
	s = l6
	ak = g
	al = g
	am = g
	an = g
	ao = g
	F = g
f:
	bi = m.G1
	if bi == 2 {
		goto g
	}
	G = g
h:
	bp = m.G1
	if bp == 0 {
		goto i
	}
	N = p
	n = q
	O = r
	o = s
	b = ak
	P = al
	Q = am
	R = an
	S = ao
j:
	bw = m.G1
	if bw == 0 {
		goto k
	}
	t = O
	u = Q
	v = R
	w = F
l:
	bz = m.G1
	aw = 0
	if base.B2i32(bz == aw)|base.B2i32(G == aw) != 0 {
		goto m
	}
	W = t
n:
	b4 = m.G1
	if b4 == 0 {
		goto o
	}
	aC = d
p:
	aD = aC
	X = W
	aE = u
	aF = v
	aG = w
q:
	b5 = m.G1
	if b5 == 0 {
		goto r
	}
	A = aD
	Y = n
	Z = o
s:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(G == 1) != 0 {
		goto t
	}
	aR = A
u:
	cM = m.G1
	if cM == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 52
	a4 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	be = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = a5
	p = bh
	q = a6
	D = a7
	r = a8
	E = a9
	s = ba
	ak = bb
	al = bc
	am = bd
	an = be
	ao = bf
	F = bg
	goto f
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aZ
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aV
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aW
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aX
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aY
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 52
	m.StepsLeft = k
	return 0
g:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	G = bo
	goto h
i:
	bq = m.G0
	j = bq + -64
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = 0
	if p != 0 {
		goto w
	}
x:
	ap = d + 28
	br = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = br + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	H = 8
	ar = *(*int32)(unsafe.Add(a, uint32(s+H)))
	I = 4
	J = *(*int32)(unsafe.Add(a, uint32(q+I)))
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = ar - J
	K = *(*int32)(unsafe.Add(a, uint32(d+172)))
	L = J - K
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = L
	bs = *(*int32)(unsafe.Add(a, uint32(q+H)))
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = bs - J
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = L
	as = *(*int32)(unsafe.Add(a, uint32(s+I)))
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = ar - as
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = as - K
	bt = *(*int32)(unsafe.Add(a, uint32(r+H)))
	at = *(*int32)(unsafe.Add(a, uint32(r+I)))
	au = d + 32
	bu = *(*int32)(unsafe.Add(a, uint32(au)))
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	N = bv
	n = bt
	O = base.B2i32(at != bu)
	o = at
	b = j
	P = au
	Q = K
	R = L
	S = aq
	goto j
w:
	cW = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = cW
	goto x
k:
	if O != 0 {
		goto y
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if bx == n {
		av = d + 40
		by = *(*int32)(unsafe.Add(a, uint32(av)))
		aD = av
		X = by
		aE = Q
		aF = R
		aG = F
		goto q
	}
y:
	t = d + 4
	u = d + 40
	v = d + 364
	w = n - o
	goto l
m:
	bA = m.G1
	if bA == 2 {
		goto z
	}
	y = t
	T = v
	U = o
	V = w
A:
	bJ = m.G1
	bK = m.G1
	if bK == 2 {
		goto B
	}
	ax = 0
C:
	if base.B2i32(bJ == 0)|base.B2i32(ax == 0) != 0 {
		goto D
	}
	az = y
E:
	bT = m.G1
	if bT == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b3 = m.G1
	if b3 == 1 {
		aS = d
		aT = n
		aU = t
		aV = o
		aW = u
		aX = v
		aY = w
		aZ = 0
		goto a
	}
	W = aA
	goto n
z:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(x)))
	bG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = bF
	T = bG
	U = bH
	V = bI
	goto A
G:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = ay
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = V
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 16
	aA = 0
	goto b
B:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	ax = bQ
	goto C
D:
	ay = 0
	m.StepsLeft = k - 1
	bR = Fn7572(m, y, T, U, V, ay)
	a = m.M
	k = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto G
	}
	az = bR
	goto E
F:
	aA = az
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(u))) = W
	aB = d + 36
	*(*int32)(unsafe.Add(a, uint32(aB))) = n
	*(*int32)(unsafe.Add(a, uint32(P))) = o
	aC = aB
	goto p
r:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = c0
	A = b + 24
	Y = b + 16
	Z = b + 8
	goto s
t:
	b7 = m.G1
	if b7 == 2 {
		goto H
	}
	B = N
	aH = g
	aa = S
	ab = A
	ac = Y
	ad = Z
	ae = D
	af = E
	ag = b
	ah = X
	ai = g
I:
	cn = m.G1
	if cn == 2 {
		goto J
	}
	aI = g
K:
	cu = m.G1
	if cu == 0 {
		goto L
	}
	l = aH
	aK = g
M:
	cv = m.G1
	if cv == 0 {
		goto N
	}
O:
	cx = m.G1
	aN = 0
	if base.B2i32(cx == aN)|base.B2i32(aI == aN) != 0 {
		goto P
	}
	aO = l
Q:
	f = aO
R:
	cA = m.G1
	if cA == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aQ = 1
	cL = m.G1
	if cL == aQ {
		aS = A
		aT = Y
		aU = X
		aV = Z
		aW = aE
		aX = aF
		aY = aG
		aZ = aQ
		goto a
	}
	aR = aP
	goto u
H:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 44
	cb = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	cd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cj = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ck = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cl = *(*int32)(unsafe.Add(a, uint32(h)+40))
	cm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	B = cc
	aH = cl
	aa = cm
	ab = ce
	ac = cf
	ad = cg
	ae = ch
	af = ci
	ag = cj
	ah = ck
	ai = cd
	goto I
T:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = l
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 44
	aP = 0
	goto c
J:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aI = ct
	goto K
L:
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	l = aJ
	aK = base.B2i32(aJ == 0)
	goto M
N:
	if aK != 0 {
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(l+8)))
	aL = cw - aj
	aM = l + aj
	C = (-12 - aM) & 3
	if uint32(aL) < uint32(C) {
		goto d
	}
	if !(uint32(aL-C) < 52) {
		*(*int32)(unsafe.Add(a, uint32(l+8))) = C + aj + 52
		f = C + (aM + 12)
		goto R
	}
d:
	goto O
P:
	m.StepsLeft = k - 1
	cy = Fn7533(m, B, 52, 4)
	a = m.M
	k = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto T
	}
	aO = cy
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aa
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(ai)
	cB = 104
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(cB)
	c1 = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = c4
	aP = f
	goto c
v:
	m.G0 = b - -64
	m.StepsLeft = k
	return aR
}
func Fn7908(m *base.Module, l0 int32) int32 {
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
	eU = Fn7588(m, L, e, K)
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
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6)+uint32(_consts[75]))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+uint32(_consts[76]))))
	if cL == 0 {
		goto W
	}
	if q == 1 {
		goto h
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e8)+uint32(_consts[75]))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(e9+cL<<4)+uint32(_consts[76]))))
	if cM == 0 {
		goto X
	}
	if q == 2 {
		goto h
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+uint32(_consts[75]))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(fb+cM<<4)+uint32(_consts[76]))))
	if cN == 0 {
		goto Y
	}
	if q == 3 {
		goto h
	}
	cO = 4
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(fc)+uint32(_consts[75]))))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd+cN<<(uint(cO)%32))+uint32(_consts[76]))))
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
	Fn8100(m, 16922293, 16886485, 365, 16841822)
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
	b9 = 16887601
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
	ce = 16887592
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
	cj = 16885881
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
	b3 = 16792045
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
	aP = 16872214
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
	aK = 16833417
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
	bY = 16818338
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
	bT = 16871760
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
	bJ = 16787148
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
	bO = 16794325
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
	bz = 16816019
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
	bE = 16831121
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
	bp = 16843085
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
	bu = 16838656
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
	bk = 16792046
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
	bf = 16834827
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
	ba = 16838555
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
	aV = 16833472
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
	a0 = 16888059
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
	a5 = 16901462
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
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 16857967
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 16886355
	*(*int32)(unsafe.Add(a, uint32(y))) = 16944658
	cx = y
	goto cN
cO:
	m.StepsLeft = b - 1
	fN = Fn8169(m, 18622928, 16974679, cx)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		goto cS
	}
	goto cP
cQ:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	Fn7900(m, d, v, w, 18029856)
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
