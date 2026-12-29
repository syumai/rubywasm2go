package p92

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p82"
	"math"
	"unsafe"
)

func Fn77(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, dA, dB, dC, dD, dE, x, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, d, y, bW, aE, O, C, g, P, h, i, j, dQ, dR, dS int32
	var dT, dU, dV, dW, e, dX, T, dY, aF, ad, aG, dZ, bX, d0, bY, d1 int32
	var d2, d3, bZ, aH, d4, b0, b1, ae, bd, Q, d5, af, b2, be, bf, bg int32
	var d6, b3, d7, d8, b4, ag, d9, b5, ea, N, eb, b6, bh, c, ec, ed int32
	var ee, D, ef, b7, aI, E, eg, b8, b9, bi, bj, U, eh, ca, aJ, R int32
	var ei, ej, cb, ek, aK, el, em, en, cc, bk, eo, ep, aL, eq, cd, er int32
	var V, es, et, eu, ev, ew, W, ex, ey, ez, eA, eB, eC, S, ce, cf int32
	var cg, aM, bl, eD, eE, eF, eG, eH, eI, eJ, ah, eK, eL, bm, eM, ch int32
	var aN, aO, bn, eN, ci, eO, eP, H, eQ, cj, bo, eR, eS, ck, eT, ai int32
	var eU, eV, eW, cl, cm, aP, cn, co, eX, eY, eZ, cp, bp, e0, e1, e2 int32
	var e3, e4, aQ, aR, aS, aT, e5, e6, e7, e8, e9, fa, X, fb, fc, fd int32
	var cq, fe, aj, ff, aU, fg, I, aV, aW, fh, cr, cs, ct, cu, fi, aX int32
	var f, J, z, F, K, fj, aY, fk, ak, fl, fm, fn, fo, fp, al, fq int32
	var fr, fs, ft, fu, aZ, cv, cw, cx, cy, fv, fw, fx, fy, fz, fA, fB int32
	var a0, fC, fD, cz, cA, cB, bq, fE, fF, am, an, ao, a1, fG, cC, a2 int32
	var fH, cD, fI, fJ, ap, fK, cE, Y, cF, fL, cG, a3, fM, fN, cH, fO int32
	var Z, fP, br, fQ, cI, fR, fS, bs, fT, fU, cJ, fV, bt, bu, bv, bw int32
	var fW, fX, fY, fZ, f0, f1, aq, f2, f3, f4, cK, f5, aa, f6, f7, a4 int32
	var G, f8, f9, ga, cL, gb, cM, cN, gc, gd, bx, cO, ge, gf, by, cP int32
	var cQ, a5, a6, gg, gh, gi, bz, ab, ac, gj, bA, bB, gk, gl, gm, cR int32
	var cS, gn, gp, a7, gq, a8, bC, gr, gs, gt, gu, cT, cU, cV, cW, gv int32
	var cX, a9, ar, ba, gw, bD, gx, gy, gz, gA, gB, bE, gC, gD, gE, bF int32
	var L, cY, gF, gG, gH, gI, gJ, gK, gL, bG, gM, gN, bH, cZ, bb, gO int32
	var gP, gQ, c0, gR, gS, bI, gT, bc, gU, gV, c1, gW, c2, gX, c3, c4 int32
	var gY, gZ, g0, g1, g2, g3, bJ, g4, g5, g6, c5, g7, c6, g8, g9, c7 int32
	var as, bK, c8, c9, da, db, dc, dd, de, ha, df, hb, hc, at, hd, dg int32
	var dh, di, dj, dk, dl, dm, dn, do, dp, he, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, hf, hg, hh, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, hi, hj, hk, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, hl, hm int32
	var bV, hn, ho, hp, k, l, n, o, p, q, r, s, t, u, v, w int32
	var hq, hr, hs, ht, hu, hv, A, hw, hx, hy int32
	B = 0
	dA = m.G1
	if dA == 2 {
		goto n
	}
	d = l0
	y = l1
	bW = B
	aE = B
	O = B
	C = B
	g = B
	P = B
	h = B
	i = B
	j = B
o:
	dQ = m.G1
	if dQ == 2 {
		goto p
	}
	e = B
q:
	dX = m.G1
	if dX != 0 {
		goto r
	}
	T = base.B2i32(d == 0)
s:
	dY = m.G1
	if dY == 0 {
		goto t
	}
	ad = T
	aG = aE
u:
	dZ = m.G1
	if ad != 0 {
		goto v
	}
	bX = 1
w:
	if bX != 0 {
		goto x
	}
	aH = aG
y:
	d4 = m.G1
	if d4 == 0 {
		goto z
	}
	ae = ad
	bd = aH
	Q = O
A:
	d5 = m.G1
	if d5 == 0 {
		goto B
	}
	bf = bd
	bg = P
C:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(e == 1) != 0 {
		goto D
	}
E:
	d8 = m.G1
	if d8 == 0 {
		goto F
	}
	b4 = bf
	ag = bg
G:
	d9 = m.G1
	if d9 == 0 {
		goto H
	}
	bh = ae
	c = b4
I:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(e == 2) != 0 {
		goto J
	}
	D = y
K:
	ef = m.G1
	if ef == 0 {
		goto L
	}
	aI = bh
	E = C
M:
	eg = m.G1
	if eg == 0 {
		goto N
	}
	bi = aI
	bj = Q
	U = ag
O:
	eh = m.G1
	if eh == 0 {
		goto P
	}
	aJ = bi
	R = bj
Q:
	ei = m.G1
	if ei == 0 {
		goto R
	}
	aK = aJ
S:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(e == 3) != 0 {
		goto T
	}
	cc = aK
U:
	bk = cc
f:
	eo = m.G1
	if eo == 0 {
		goto V
	}
	aL = bk
W:
	eq = m.G1
	if aL != 0 {
		goto X
	}
	cd = 1
Y:
	if cd != 0 {
		goto Z
	}
	aU = D
aa:
	fg = m.G1
	if fg == 0 {
		goto ab
	}
	I = aU
	aV = aL
	aW = R
ac:
	fh = m.G1
	if fh == 0 {
		goto ad
	}
	aX = aW
	f = g
	J = U
	z = h
	F = i
	K = j
ae:
	fj = m.G1
	if fj == 0 {
		goto af
	}
	aY = aV
ag:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(e == 5) != 0 {
		goto ah
	}
	aa = aY
ai:
	f6 = m.G1
	if f6 == 0 {
		goto aj
	}
	a4 = aa
	G = aX
ak:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(e == 6) != 0 {
		goto al
	}
	cL = a4
am:
	gb = m.G1
	if gb == 0 {
		goto an
	}
	a5 = cL
	a6 = E
ao:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(e == 7) != 0 {
		goto ap
	}
aq:
	gi = m.G1
	if gi == 0 {
		goto ar
	}
	bz = a5
	ab = G
	ac = a6
as:
	gj = m.G1
	if gj == 0 {
		goto at
	}
	bB = bz
au:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(e == 8) != 0 {
		goto av
	}
aw:
	gm = m.G1
	if gm == 0 {
		goto ax
	}
	a8 = bB
	bC = ab
ay:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(e == 9) != 0 {
		goto az
	}
aA:
	gt = m.G1
	if gt == 0 {
		goto aB
	}
	cT = bC
aC:
	cU = a8
	cV = cT
	cW = ac
aD:
	gv = m.G1
	if gv != 0 {
		goto aE
	}
	cX = 0
aF:
	a9 = cX
	ar = cV
	ba = cW
g:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(e == 10) != 0 {
		goto aG
	}
	c6 = I
aH:
	g8 = m.G1
	if g8 == 0 {
		goto aI
	}
	c7 = c6
aJ:
	as = c7
	bK = a9
	c8 = ar
	c9 = ba
	da = f
	db = J
	dc = z
	dd = F
	de = K
aK:
	ha = m.G1
	if ha == 0 {
		goto aL
	}
	dg = c8
aM:
	dh = as
	di = bK
	dj = dg
	dk = c9
	dl = da
	dm = db
	dn = dc
	do = dd
	dp = de
aN:
	he = m.G1
	if he == 0 {
		goto aO
	}
	au = dh
	av = di
	aw = c
	ax = dj
	ay = dk
	az = dl
	aA = dm
	aB = dn
	aC = do
	aD = dp
c:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(e == 11) != 0 {
		goto aP
	}
aQ:
	hh = m.G1
	if hh == 0 {
		goto aR
	}
	bL = au
	bM = av
	bN = aw
	bO = ax
	bP = ay
	bQ = az
	bR = aA
	bS = aB
	bT = aC
	bU = aD
aS:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(e == 12) != 0 {
		goto aT
	}
aU:
	hk = m.G1
	if hk == 0 {
		goto aV
	}
	dq = bL
	dr = bM
	ds = bN
	dt = bO
	du = bP
	dv = bQ
	dw = bR
	dx = bS
	dy = bT
	dz = bU
aW:
	hl = m.G1
	if hl == 0 {
		goto aX
	}
	bV = d
aY:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(e == 13) != 0 {
		goto aZ
	}
a0:
	hp = m.G1
	if hp == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 44
	dE = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(x)))
	dG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(x)+24))
	dL = *(*int32)(unsafe.Add(a, uint32(x)+28))
	dM = *(*int32)(unsafe.Add(a, uint32(x)+32))
	dN = *(*int32)(unsafe.Add(a, uint32(x)+36))
	dO = *(*int32)(unsafe.Add(a, uint32(x)+40))
	dP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	d = dF
	y = dP
	bW = dG
	aE = dH
	O = dI
	C = dJ
	g = dK
	P = dL
	h = dM
	i = dN
	j = dO
	goto o
a:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = w
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = v
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 44
	m.StepsLeft = b
	return 0
p:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	e = dW
	goto q
r:
	T = bW
	goto s
t:
	if T != 0 {
		au = y
		av = T
		aw = aE
		ax = O
		ay = C
		az = g
		aA = P
		aB = h
		aC = i
		aD = j
		goto c
	}
	if d&3 != 0 {
		au = y
		av = T
		aw = aE
		ax = O
		ay = C
		az = g
		aA = P
		aB = h
		aC = i
		aD = j
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if aF&2048 != 0 {
		au = y
		av = T
		aw = aF
		ax = O
		ay = C
		az = g
		aA = P
		aB = h
		aC = i
		aD = j
		goto c
	}
	ad = base.B2i32(aF&16415 != 16389)
	aG = aF
	goto u
v:
	bX = dZ
	goto w
x:
	d0 = m.G1
	bY = 0
	if base.B2i32(d0 == bY)|base.B2i32(e == bY) != 0 {
		goto a2
	}
a3:
	d2 = m.G1
	if d2 != 0 {
		goto a4
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)))
	bZ = d3
a5:
	aH = bZ
	goto y
a2:
	m.StepsLeft = b - 1
	Fn7558(m, d)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		k = d
		l = y
		n = ad
		o = aG
		p = O
		q = C
		r = g
		s = P
		t = h
		u = i
		v = j
		w = 0
		goto a
	}
	goto a3
a4:
	bZ = aG
	goto a5
z:
	if aH&31 != 12 {
		bL = y
		bM = ad
		bN = aH
		bO = O
		bP = C
		bQ = g
		bR = P
		bS = h
		bT = i
		bU = j
		goto aS
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b1 = b0 & -2
	ae = b1
	bd = b1
	Q = b0
	goto A
B:
	af = bd
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = base.B2i32(af == 17197264)
	if af == 17197264 {
		b4 = af
		ag = b2
		goto G
	}
	be = *(*int32)(unsafe.Add(a, uint32(af)+52))
	if be != 0 {
		af = be
		goto a6
	}
	bf = be
	bg = b2
	goto C
D:
	m.StepsLeft = b - 1
	Fn4013(m, ae, 17197264)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	d7 = m.G1
	if d7 == b3 {
		k = d
		l = y
		n = ae
		o = bf
		p = Q
		q = C
		r = g
		s = bg
		t = h
		u = i
		v = j
		w = b3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	b5 = d + 20
	if Q&1 == 0 {
		goto a7
	}
	N = b5
a8:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(N)+381)))
	if eb == 1 {
		dq = y
		dr = ae
		ds = N
		dt = Q
		du = C
		dv = g
		dw = ag
		dx = h
		dy = i
		dz = j
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(N)+48)) = N + 344
	b6 = N + 328
	*(*int32)(unsafe.Add(a, uint32(N)+44)) = b6
	bh = b6
	c = N
	goto I
a7:
	ea = *(*int32)(unsafe.Add(a, uint32(b5)))
	N = ea
	goto a8
J:
	m.StepsLeft = b - 1
	ed = Fn89(m, y)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		k = d
		l = y
		n = bh
		o = c
		p = Q
		q = C
		r = g
		s = ag
		t = h
		u = i
		v = j
		w = 2
		goto a
	}
	D = ed
	goto K
L:
	b7 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aI = base.B2i32(b7 == 0)
	E = b7
	goto M
N:
	if aI != 0 {
		dh = D
		di = aI
		dj = Q
		dk = E
		dl = g
		dm = ag
		dn = h
		do = i
		dp = j
		goto aN
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bi = b8
	bj = b9
	U = base.B2i32(b8 != b9)
	goto O
P:
	if U != 0 {
		I = D
		aV = bi
		aW = bj
		goto ac
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+360))
	aJ = base.B2i32(ca == 0)
	R = ca
	goto Q
R:
	if aJ != 0 {
		bk = aJ
		goto f
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	cb = ej & 8
	if cb != 0 {
		bk = cb
		goto f
	}
	ek = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = ek
	goto S
T:
	m.StepsLeft = b - 1
	em = Fn7592(m, R, aK)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		k = d
		l = D
		n = aK
		o = c
		p = R
		q = E
		r = g
		s = U
		t = h
		u = i
		v = j
		w = 3
		goto a
	}
	cc = em
	goto U
V:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	aL = ep & 8
	goto W
X:
	cd = eq
	goto Y
Z:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(e == 4) != 0 {
		goto a9
	}
	aj = D
ba:
	ff = m.G1
	if ff != 0 {
		goto d
	}
	if aj == 0 {
		goto d
	}
	if aj&3 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aj+4))) = 0
d:
	aU = aj
	goto aa
a9:
	V = 0
	es = m.G1
	if es == 2 {
		goto bb
	}
	S = D
	ce = V
	cf = V
	cg = V
	aM = V
	bl = V
bc:
	eD = m.G1
	if eD == 2 {
		goto bd
	}
	ah = V
be:
	eK = m.G1
	if eK == 0 {
		goto bf
	}
	aN = ce
	aO = cf
	bn = cg
bg:
	eN = m.G1
	ci = 0
	if base.B2i32(eN == ci)|base.B2i32(ah == ci) != 0 {
		goto bh
	}
	H = aN
bi:
	eQ = m.G1
	if eQ == 0 {
		goto bj
	}
	bo = aO
bk:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(ah == 1) != 0 {
		goto bl
	}
	ai = aM
bm:
	eU = m.G1
	eV = m.G1
	if eV != 0 {
		goto bn
	}
	eW = *(*int32)(unsafe.Add(a, uint32(S)))
	cl = 127
	cm = int32(uint32(eW)>>22) & cl
	aP = cm
	cn = base.B2i32(cm != cl)
bo:
	if cn != 0 {
		goto bp
	}
	co = 1
bq:
	if co != 0 {
		goto br
	}
	bp = aP
bs:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(ah == 3) != 0 {
		goto bt
	}
bu:
	e2 = m.G1
	if e2 == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fe = m.G1
	if fe == 1 {
		k = d
		l = D
		n = aL
		o = c
		p = R
		q = E
		r = g
		s = U
		t = h
		u = i
		v = j
		w = 4
		goto a
	}
	aj = cq
	goto ba
bb:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 24
	ew = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(W)))
	ey = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(W)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(W)+16))
	eB = *(*int32)(unsafe.Add(a, uint32(W)+20))
	eC = *(*int32)(unsafe.Add(a, uint32(W)+4))
	S = ex
	ce = eC
	cf = ey
	cg = ez
	aM = eA
	bl = eB
	goto bc
b:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = aT
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(X))) = S
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = bl
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 24
	cq = 0
	goto h
bd:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	ah = eJ
	goto be
bf:
	eL = m.G0
	bm = eL - 16
	m.G0 = bm
	m.StepsLeft = b - 1
	eM = Fn6051(m, S)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = ch
	aN = eM
	aO = ch
	bn = bm
	goto bg
bh:
	m.StepsLeft = b - 1
	eO = Fn4456(m, aO, aN, 8197, 24)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		aQ = aN
		aR = aO
		aS = aM
		aT = 0
		goto b
	}
	H = eO
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(H+20))) = 0
	cj = H + 12
	*(*int64)(unsafe.Add(a, uint32(cj))) = 0
	bo = cj
	goto bk
bl:
	m.StepsLeft = b - 1
	eS = Fn7524(m, H, S)
	a = m.M
	b = m.StepsLeft
	ck = 1
	eT = m.G1
	if eT == ck {
		aQ = H
		aR = bo
		aS = aM
		aT = ck
		goto b
	}
	ai = eS
	goto bm
bn:
	aP = bo
	cn = bl
	goto bo
bp:
	co = eU
	goto bq
br:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(ah == 2) != 0 {
		goto bw
	}
	cp = aP
bx:
	bp = cp
	goto bs
bw:
	m.StepsLeft = b - 1
	eY = Fn3562(m, S)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		aQ = H
		aR = aP
		aS = ai
		aT = 2
		goto b
	}
	cp = eY
	goto bx
bt:
	m.StepsLeft = b - 1
	Fn3589(m, ai, bp)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		aQ = H
		aR = bp
		aS = ai
		aT = 3
		goto b
	}
	goto bu
bv:
	e3 = *(*int32)(unsafe.Add(a, uint32(S)))
	e4 = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = e3&3145728 | e4&-3145729
	m.G0 = bn + 16
	cq = ai
	goto h
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = aU
	as = aU
	bK = 0
	c8 = R
	c9 = E
	da = g
	db = U
	dc = h
	dd = i
	de = j
	goto aK
ad:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cs = aW - cr
	ct = aW - aV
	cu = *(*int32)(unsafe.Add(a, uint32(c)+360))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+1)))
	aX = cu
	f = ct
	J = base.B2i32(fi&8 == 0)
	z = cs - ct
	F = cs
	K = cr
	goto ae
af:
	if J != 0 {
		bz = aV
		ab = aX
		ac = E
		goto as
	}
	aY = E + f
	goto ag
ah:
	ak = 0
	fl = m.G1
	if fl == 2 {
		goto by
	}
	aZ = aY
	cv = ak
	cw = ak
	cx = ak
	cy = ak
bz:
	fv = m.G1
	if fv == 2 {
		goto bA
	}
	a0 = ak
bB:
	fC = m.G1
	if fC == 0 {
		goto bC
	}
	am = cv
	an = cw
	ao = cx
	a1 = cy
bD:
	fG = m.G1
	if fG == 0 {
		goto bE
	}
	a2 = aZ
bF:
	fH = m.G1
	cD = 0
	if base.B2i32(fH == cD)|base.B2i32(a0 == cD) != 0 {
		goto bG
	}
	ap = am
bH:
	fK = m.G1
	if fK == 0 {
		goto bI
	}
	Y = a2
	cF = ap
bJ:
	fL = m.G1
	if fL == 0 {
		goto bK
	}
	a3 = cF
bL:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(a0 == 1) != 0 {
		goto bM
	}
	Z = a3
bN:
	fP = m.G1
	if fP == 0 {
		goto bO
	}
	br = an
bP:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(a0 == 2) != 0 {
		goto bQ
	}
	bs = Y
bR:
	fT = m.G1
	if fT == 0 {
		goto bS
	}
bT:
	cJ = Z
bU:
	fV = m.G1
	if fV == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f5 = m.G1
	if f5 == 1 {
		k = d
		l = I
		n = aY
		o = c
		p = aX
		q = E
		r = f
		s = J
		t = z
		u = F
		v = K
		w = 5
		goto a
	}
	aa = cK
	goto ai
by:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 20
	fp = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(al)))
	fr = *(*int32)(unsafe.Add(a, uint32(al)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(al)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(al)+16))
	fu = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aZ = fq
	cv = fu
	cw = fr
	cx = fs
	cy = ft
	goto bz
e:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = bw
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bt
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = a1
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 20
	cK = 0
	goto i
bA:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	a0 = fB
	goto bB
bC:
	fD = m.G0
	cz = fD - 16
	m.G0 = cz
	cA = aZ + 17
	cB = 24
	if uint32(cB) < uint32(cA) {
		goto bW
	}
	bq = cB
bX:
	m.StepsLeft = b - 1
	fE = Fn4573(m, bq)
	a = m.M
	b = m.StepsLeft
	fF = *(*int32)(unsafe.Add(a, _consts[2]))
	am = base.B2i32(fE == 0)
	an = bq
	ao = cz
	a1 = fF
	goto bD
bW:
	bq = cA
	goto bX
bE:
	if am != 0 {
		Y = aZ
		cF = am
		goto bJ
	}
	cC = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = cC
	a2 = cC
	goto bF
bG:
	m.StepsLeft = b - 1
	fI = Fn4456(m, a2, a1, 5, an)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		bt = a2
		bu = am
		bv = an
		bw = 0
		goto e
	}
	ap = fI
	goto bH
bI:
	cE = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+16))) = uint8(cE)
	*(*int32)(unsafe.Add(a, uint32(ap+12))) = cE
	cJ = ap
	goto bU
bK:
	cG = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = cG
	a3 = cG
	goto bL
bM:
	m.StepsLeft = b - 1
	fN = Fn4456(m, a3, a1, 8197, 24)
	a = m.M
	b = m.StepsLeft
	cH = 1
	fO = m.G1
	if fO == cH {
		bt = Y
		bu = a3
		bv = an
		bw = cH
		goto e
	}
	Z = fN
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(Z+20))) = Y
	*(*int64)(unsafe.Add(a, uint32(Z+12))) = 0
	br = Z + 16
	goto bP
bQ:
	cI = 1
	m.StepsLeft = b - 1
	fR = Fn4611(m, Y, cI)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == cI {
		bt = Y
		bu = Z
		bv = br
		bw = 2
		goto e
	}
	bs = fR
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	fU = 0
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(fU)
	goto bT
bV:
	m.G0 = ao + 16
	cK = cJ
	goto i
aj:
	if aa == 0 {
		goto j
	}
	if aa&3 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aa+4))) = 0
j:
	f7 = *(*int32)(unsafe.Add(a, _consts[3]))
	a4 = f7
	G = aa
	goto ak
al:
	m.StepsLeft = b - 1
	f9 = Fn3591(m, G, a4)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		k = d
		l = I
		n = a4
		o = c
		p = G
		q = E
		r = f
		s = J
		t = z
		u = F
		v = K
		w = 6
		goto a
	}
	cL = f9
	goto am
an:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+360))
	cN = cM + 16
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+1)))
	if gc&32 != 0 {
		goto bY
	}
	bx = cN
bZ:
	cO = G + 16
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if ge&32 != 0 {
		goto b0
	}
	by = cO
b1:
	if f != 0 {
		goto b2
	}
	cQ = bx
b3:
	a5 = cQ
	a6 = by
	goto ao
bY:
	gd = *(*int32)(unsafe.Add(a, uint32(cN)))
	bx = gd
	goto bZ
b0:
	gf = *(*int32)(unsafe.Add(a, uint32(cO)))
	by = gf
	goto b1
b2:
	cP = bx + z
	base.MemoryCopy(m, by, cP, f)
	cQ = cP
	goto b3
ap:
	m.StepsLeft = b - 1
	Fn7555(m, G, f)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		k = d
		l = I
		n = a5
		o = c
		p = G
		q = a6
		r = f
		s = J
		t = z
		u = F
		v = K
		w = 7
		goto a
	}
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = G
	cU = a5
	cV = G
	cW = a6
	goto aD
at:
	bA = bz - K
	if uint32(F) < 512 {
		a9 = bA
		ar = ab
		ba = ac
		goto g
	}
	if uint32(z) <= uint32(int32(uint32(F)>>1)) {
		a9 = bA
		ar = ab
		ba = ac
		goto g
	}
	bB = bA
	goto au
av:
	m.StepsLeft = b - 1
	Fn7558(m, ab)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		k = d
		l = I
		n = bB
		o = c
		p = ab
		q = ac
		r = f
		s = J
		t = z
		u = F
		v = K
		w = 8
		goto a
	}
	goto aw
ax:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+360))
	cS = cR + 16
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+1)))
	if gn&32 != 0 {
		goto b4
	}
	a7 = cS
b5:
	if f != 0 {
		goto b6
	}
b7:
	gq = *(*int32)(unsafe.Add(a, uint32(c)+360))
	a8 = gq
	bC = a7
	goto ay
b4:
	gp = *(*int32)(unsafe.Add(a, uint32(cS)))
	a7 = gp
	goto b5
b6:
	base.MemoryCopy(m, a7, a7+z, f)
	goto b7
az:
	m.StepsLeft = b - 1
	Fn7555(m, a8, f)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		k = d
		l = I
		n = a8
		o = c
		p = bC
		q = ac
		r = f
		s = J
		t = z
		u = F
		v = K
		w = 9
		goto a
	}
	goto aA
aB:
	gu = *(*int32)(unsafe.Add(a, uint32(c)+360))
	cT = gu
	goto aC
aE:
	cX = cU
	goto aF
aG:
	bD = 0
	gx = m.G1
	if gx == 2 {
		goto b8
	}
	bF = ar
	L = I
	cY = bD
b9:
	gF = m.G1
	if gF == 2 {
		goto ca
	}
	bG = bD
cb:
	gM = m.G1
	if gM == 0 {
		goto cc
	}
	cZ = bD
	bb = cY
cd:
	gO = m.G1
	if gO == 0 {
		goto ce
	}
cf:
	gQ = m.G1
	c0 = 0
	if base.B2i32(gQ == c0)|base.B2i32(bG == c0) != 0 {
		goto cg
	}
	bI = L
ch:
	gT = m.G1
	if gT == 0 {
		goto ci
	}
cj:
	bc = bI
ck:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(bG == 1) != 0 {
		goto cl
	}
	c2 = bc
cm:
	gX = m.G1
	if gX == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	g7 = m.G1
	if g7 == 1 {
		k = d
		l = I
		n = a9
		o = c
		p = ar
		q = ba
		r = f
		s = J
		t = z
		u = F
		v = K
		w = 10
		goto a
	}
	c6 = c5
	goto aH
b8:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 12
	gB = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(gB)))
	gC = *(*int32)(unsafe.Add(a, uint32(bE)))
	gD = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	bF = gC
	L = gD
	cY = gE
	goto b9
l:
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = c4
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 4
	g3 = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bF
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = bb
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 12
	c5 = 0
	goto k
ca:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 4
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	bG = gL
	goto cb
cc:
	gN = m.G0
	bH = gN - 16
	m.G0 = bH
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = L
	cZ = base.B2i32(L == 0)
	bb = bH
	goto cd
ce:
	if cZ != 0 {
		goto m
	}
	if L&3 != 0 {
		goto m
	}
	gP = *(*int32)(unsafe.Add(a, uint32(L)))
	if gP&31 == 5 {
		bc = L
		goto ck
	}
m:
	goto cf
cg:
	m.StepsLeft = b - 1
	gR = Fn6088(m, L, 5, 16860564, 3377)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		c3 = L
		c4 = 0
		goto l
	}
	bI = gR
	goto ch
ci:
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = bI
	goto cj
cl:
	m.StepsLeft = b - 1
	gV = Fn7627(m, bF, bc)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	gW = m.G1
	if gW == c1 {
		c3 = bc
		c4 = c1
		goto l
	}
	c2 = gV
	goto cm
cn:
	m.G0 = bb + 16
	c5 = c2
	goto k
aI:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+360))
	c7 = g9
	goto aJ
aL:
	df = as + 16
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if hb&32 != 0 {
		goto co
	}
	at = df
cp:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bK + at
	hd = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = at + hd
	dg = at
	goto aM
co:
	hc = *(*int32)(unsafe.Add(a, uint32(df)))
	at = hc
	goto cp
aO:
	m.StepsLeft = b
	return d
aP:
	m.StepsLeft = b - 1
	Fn4097(m, d)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		k = d
		l = au
		n = av
		o = aw
		p = ax
		q = ay
		r = az
		s = aA
		t = aB
		u = aC
		v = aD
		w = 11
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	m.StepsLeft = b - 1
	Fn4014(m, d, 16828108)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		k = d
		l = bL
		n = bM
		o = bN
		p = bO
		q = bP
		r = bQ
		s = bR
		t = bS
		u = bT
		v = bU
		w = 12
		goto a
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	hm = *(*int32)(unsafe.Add(a, _consts[4]))
	bV = hm
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn3987(m, bV, 16780193, 0)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		k = bV
		l = dq
		n = dr
		o = ds
		p = dt
		q = du
		r = dv
		s = dw
		t = dx
		u = dy
		v = dz
		w = 13
		goto a
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn433(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, gr, gs, gt, gu, gv, C, gw, gx, gy, gz, gA, gB, gC, gD, v int32
	var D, dS, G, cD, V, dT, bj, gE, gF, gG, gH, gI, gJ, gK, c, gL int32
	var dU, dV, aK, W, gM, dW, cE, gN, gO, gP, gQ, gR, bk, gS, gT, gU int32
	var gV, w, o, dX, dY, gW, gX, gY, gZ, g0, g1, g2, cF, g3, dZ, X int32
	var H, g4, g5, cG, cH, Y, g6, d0, d1, cI, d2, g7, cJ, g8, cK, cL int32
	var g9, ha, bl, bm, cM, bn, hb, d3, hc, hd, d4, Z, aa, I, ab, he int32
	var d5, d6, d7, d8, hf, hg, cN, hh, d9, hi, hj, ea, eb, ec, ed, ee int32
	var hk, hl, hm, hn, ho, hp, bo, hq, hr, hs, ef, ht, x, hu, eg, cO int32
	var hv, hw, hx, hy, hz, bp, hA, hB, hC, hD, y, p, eh, ei, hE, hF int32
	var hG, hH, hI, hJ, hK, cP, hL, ej, ac, J, hM, hN, cQ, cR, ad, hO int32
	var ek, el, cS, em, hP, cT, hQ, cU, cV, hR, hS, bq, br, cW, bs, hT int32
	var en, hU, hV, eo, ae, af, K, ag, hW, ep, eq, er, es, hX, hY, cX int32
	var hZ, et, h0, h1, eu, ev, ew, ex, ey, h2, h3, h4, h5, h6, h7, bt int32
	var h8, h9, ia, ez, eA, ib, d, ic, cY, id, ie, ig, ih, ii, bu, ij int32
	var ik, il, im, z, q, eB, eC, in, io, ip, iq, ir, is, it, cZ, iu int32
	var eD, ah, L, iv, iw, c0, c1, ai, ix, eE, eF, c2, eG, iy, c3, iz int32
	var c4, c5, iA, iB, bv, bw, c6, bx, iC, eH, iD, iE, eI, aj, ak, N int32
	var al, iF, eJ, eK, eL, eM, iG, iH, c7, iI, eN, iJ, iK, eO, eP, eQ int32
	var eR, eS, iL, iM, iN, iO, iP, iQ, by, iR, iS, iT, eT, iU, t, iV int32
	var c8, iW, iX, iY, iZ, i0, bz, i1, i2, i3, i4, A, r, eU, eV, i5 int32
	var i6, i7, i8, i9, ja, jb, c9, jc, eW, am, O, jd, je, da, db, an int32
	var jf, eX, eY, dc, eZ, jg, dd, jh, de, df, ji, jj, bA, bB, dg, bC int32
	var jk, e0, jl, jm, e1, ao, ap, P, aq, jn, e2, e3, e4, e5, jo, jp int32
	var dh, jq, e6, jr, js, e7, e8, e9, fa, fb, jt, ju, jv, jw, jx, jy int32
	var bD, jz, jA, jB, fc, jC, n, jD, di, jE, jF, jG, jH, jI, bE, jJ int32
	var jK, jL, jM, B, s, fd, fe, jN, jO, jP, jQ, jR, jS, jT, dj, jU int32
	var ff, ar, Q, jV, jW, dk, dl, as, jX, fg, fh, dm, fi, jY, dn, jZ int32
	var do, dp, j0, j1, bF, bG, dq, bH, j2, fj, j3, j4, fk, at, au, R int32
	var av, j5, fl, fm, fn, fo, j6, j7, dr, j8, fp, j9, ka, fq, fr, fs int32
	var ft, fu, kb, kc, kd, ke, kf, kg, bI, kh, ki, kj, fv, kk, l, kl int32
	var km, aL, kn, fw, ko, kp, kq, ds, kr, dt, ks, kt, aM, ku, aN, kv int32
	var kw, kx, ky, kz, aw, kA, kB, kC, kD, kE, kF, du, ax, bJ, fx, bK int32
	var bL, kG, kH, kI, kJ, kK, kL, kM, aO, kN, kO, bM, bN, S, kP, fy int32
	var kQ, kR, fz, kS, kT, bO, kU, fA, kV, kW, dv, fB, kX, kY, fC, fD int32
	var kZ, bP, bQ, bR, k0, k1, k2, aP, k3, dw, k4, k5, bS, k6, k7, k8 int32
	var bT, k9, fE, bU, bV, bW, bX, bY, la, lb, lc, ld, le, lf, ay, lg int32
	var lh, li, fF, lj, az, lk, ll, lm, fG, ln, lo, aQ, lp, fH, lq, lr int32
	var ls, dx, lt, dy, lu, lv, aR, lw, aS, lx, ly, lz, lA, lB, aA, lC int32
	var lD, lE, lF, lG, lH, dz, aB, bZ, fI, b0, b1, lI, lJ, lK, lL, lM int32
	var lN, lO, aT, lP, lQ, b2, b3, T, lR, fJ, lS, lT, fK, lU, lV, b4 int32
	var lW, fL, lX, lY, dA, fM, lZ, l2, fN, fO, l3, b5, b6, b7, l4, l5 int32
	var l6, aU, l7, dB, l8, l9, b8, ma, mb, mc, b9, md, fP, ca, cb, cc int32
	var cd, ce, me, mf, mg, mh, mi, mj, aC, mk, ml, mm, fQ, mn, u, mo int32
	var mp, mq, fR, mr, cf, ms, mt, aV, mu, fS, mv, mw, mx, dC, my, dD int32
	var mz, mA, aW, mB, aX, mC, mD, mE, mF, mG, aD, mH, mI, mJ, mK, mL int32
	var mM, dE, aE, cg, fT, ch, ci, mN, mO, mP, mQ, mR, mS, mT, aY, mU int32
	var mV, cj, ck, U, mW, fU, mX, mY, fV, mZ, m0, cl, m1, fW, m2, m3 int32
	var dF, fX, m4, m5, fY, fZ, m6, cm, cn, co, m7, m8, m9, aZ, na, dG int32
	var nb, nc, cp, nd, ne, nf, cq, ng, f0, cr, cs, ct, cu, cv, nh, ni int32
	var nj, nk, nl, nm, aF, nn, no, np, f1, nq, cw, nr, ns, nt, f2, f3 int32
	var a0, nu, cx, nv, nw, a1, nx, f4, ny, nz, nA, dH, nB, dI, nC, nD int32
	var a2, nE, a3, nF, nG, nH, nI, nJ, a4, nK, nL, nM, nN, nO, aG, dJ int32
	var f5, dK, dL, nP, nQ, nR, nS, nT, nU, nV, aH, nW, nX, f6, a5, nY int32
	var f7, f8, nZ, n0, aI, n1, n2, a6, n3, f9, n4, n5, ga, n6, dM, n7 int32
	var a7, n8, gb, a8, gc, n9, gd, oa, ob, oc, ge, cy, od, oe, gf, of int32
	var og, cz, oh, oi, oj, gg, ok, a9, ba, bb, bc, ol, om, on, oo, op int32
	var oq, bd, or, os, ot, gh, ou, cA, ov, ow, ox, gi, gj, be, oy, dN int32
	var oz, oA, bf, oB, gk, oC, oD, oE, dO, oF, dP, oG, oH, cB, oI, oJ int32
	var oK, gl, oL, oM, bg, oN, gm, oO, oP, oQ, dQ, oR, dR, oS, oT, bh int32
	var aJ, bi, oU, oV, oW, cC, oX, oY, oZ, gn, gp, o0, gq, o1, o2, o3 int32
	var o4, o5, e, f, g, h, i, j, k, o6, o7, o8, o9, pa, pb, E int32
	var pc, pd, pe int32
	_ = o3
	F = 0
	gr = m.G1
	if gr == 2 {
		goto C
	}
	v = l0
	D = l1
	dS = F
	G = F
	cD = F
	V = F
	dT = F
	bj = F
D:
	gE = m.G1
	if gE == 2 {
		goto E
	}
	c = F
F:
	gL = m.G1
	if gL == 0 {
		goto G
	}
	aK = dS
	W = dT
H:
	gM = m.G1
	dW = 0
	if base.B2i32(gM == dW)|base.B2i32(c == dW) != 0 {
		goto I
	}
	x = cD
J:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(c == 1) != 0 {
		goto K
	}
	d = bj
L:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(c == 2) != 0 {
		goto M
	}
	t = aK
N:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(c == 3) != 0 {
		goto O
	}
	n = V
P:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(c == 4) != 0 {
		goto Q
	}
	l = v
R:
	kl = m.G1
	if kl == 0 {
		goto S
	}
	aL = G
T:
	kn = m.G1
	if aL != 0 {
		goto U
	}
	fw = 1
V:
	if fw != 0 {
		goto W
	}
	dt = aL
X:
	ks = m.G1
	if ks == 0 {
		goto Y
	}
	aM = dt
Z:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(c == 6) != 0 {
		goto aa
	}
	az = x
ab:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(c == 7) != 0 {
		goto ac
	}
	fG = aM
ad:
	ln = m.G1
	if ln == 0 {
		goto ae
	}
	aQ = fG
af:
	lp = m.G1
	if aQ != 0 {
		goto ag
	}
	fH = 1
ah:
	if fH != 0 {
		goto ai
	}
	dy = aQ
aj:
	lu = m.G1
	if lu == 0 {
		goto ak
	}
	aR = dy
al:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(c == 9) != 0 {
		goto am
	}
	u = az
an:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(c == 10) != 0 {
		goto ao
	}
	fR = aR
ap:
	mr = m.G1
	if mr != 0 {
		goto aq
	}
	cf = base.B2i32(t == 2)
ar:
	ms = m.G1
	if ms == 0 {
		goto as
	}
	aV = cf
at:
	mu = m.G1
	if aV != 0 {
		goto au
	}
	fS = 1
av:
	if fS != 0 {
		goto aw
	}
	dD = aV
ax:
	mz = m.G1
	if mz == 0 {
		goto ay
	}
	aW = dD
az:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(c == 12) != 0 {
		goto aA
	}
	cw = t
aB:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(c == 13) != 0 {
		goto aC
	}
	f2 = cw
aD:
	f3 = f2
	a0 = aW
aE:
	nu = m.G1
	if nu != 0 {
		goto aF
	}
	cx = base.B2i32(n == 2)
aG:
	nv = m.G1
	if nv == 0 {
		goto aH
	}
	a1 = cx
aI:
	nx = m.G1
	if a1 != 0 {
		goto aJ
	}
	f4 = 1
aK:
	if f4 != 0 {
		goto aL
	}
	dI = a1
aM:
	nC = m.G1
	if nC == 0 {
		goto aN
	}
	a2 = dI
aO:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(c == 15) != 0 {
		goto aP
	}
	cA = a0
aQ:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(c == 16) != 0 {
		goto aR
	}
	gi = a2
aS:
	gj = gi
	be = cA
aT:
	oy = m.G1
	if oy != 0 {
		goto aU
	}
	dN = base.B2i32(l == 2)
aV:
	oz = m.G1
	if oz == 0 {
		goto aW
	}
	bf = dN
aX:
	oB = m.G1
	if bf != 0 {
		goto aY
	}
	gk = 1
aZ:
	if gk != 0 {
		goto a0
	}
	dP = bf
a1:
	oG = m.G1
	if oG == 0 {
		goto a2
	}
	cB = dP
a3:
	oI = m.G1
	if base.B2i32(oI == 0)|base.B2i32(c == 18) != 0 {
		goto a4
	}
	gl = cB
a5:
	oL = m.G1
	if oL == 0 {
		goto a6
	}
	bg = gl
a7:
	oN = m.G1
	if bg != 0 {
		goto a8
	}
	gm = 1
a9:
	if gm != 0 {
		goto ba
	}
	dR = bg
bb:
	oS = m.G1
	if oS == 0 {
		goto bc
	}
	bh = dR
	aJ = be
	bi = n
bd:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(c == 20) != 0 {
		goto be
	}
	cC = l
bf:
	oX = m.G1
	oY = m.G1
	if oY != 0 {
		goto bg
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	gn = base.B2i32(oZ == 0)
bh:
	if gn != 0 {
		goto bi
	}
	gp = 1
bj:
	if gp != 0 {
		goto bk
	}
bl:
	o2 = m.G1
	if base.B2i32(o2 == 0)|base.B2i32(c == 22) != 0 {
		goto bm
	}
k:
	o5 = m.G1
	if o5 == 0 {
		goto bn
	}
bo:
	m.StepsLeft = b
	return
C:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 32
	gv = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(C)))
	gx = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(C)+16))
	gA = *(*int32)(unsafe.Add(a, uint32(C)+20))
	gB = *(*int32)(unsafe.Add(a, uint32(C)+24))
	gC = *(*int32)(unsafe.Add(a, uint32(C)+28))
	gD = *(*int32)(unsafe.Add(a, uint32(C)+4))
	v = gw
	D = gD
	dS = gx
	G = gy
	cD = gz
	V = gB
	dT = gA
	bj = gC
	goto D
a:
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = k
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa + 4
	pb = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(E))) = e
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = j
	pc = m.G2
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pe + 32
	m.StepsLeft = b
	return
E:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 4
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	c = gK
	goto F
G:
	dU = m.G0
	dV = dU - 16
	m.G0 = dV
	aK = dU
	W = dV
	goto H
I:
	cE = 0
	gN = m.G1
	if gN == 2 {
		goto bp
	}
	w = 1
	o = v
	dX = cE
	dY = cE
bq:
	gW = m.G1
	if gW == 2 {
		goto br
	}
	cF = cE
bs:
	g3 = m.G1
	if g3 == 0 {
		goto bt
	}
	X = dX
	H = dY
bu:
	g4 = m.G1
	if g4 == 0 {
		goto bv
	}
	bl = w
	bm = o
	cM = X
	bn = H
bw:
	hb = m.G1
	d3 = 0
	if base.B2i32(hb == d3)|base.B2i32(cF == d3) != 0 {
		goto bx
	}
	d4 = cM
by:
	Z = bl
	aa = bm
	I = d4
	ab = bn
b:
	he = m.G1
	if he == 0 {
		goto bz
	}
	d5 = Z
	d6 = aa
	d7 = I
	d8 = ab
bA:
	hf = m.G1
	if hf == 0 {
		goto bB
	}
	cN = d5
bC:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(cF == 1) != 0 {
		goto bD
	}
bE:
	hj = m.G1
	if hj == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ht = m.G1
	if ht == 1 {
		e = v
		f = aK
		g = G
		h = cD
		i = V
		j = bj
		k = 0
		goto a
	}
	x = ef
	goto J
bp:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 16
	gR = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(bk)))
	gT = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	w = gS
	o = gV
	dX = gT
	dY = gU
	goto bq
m:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = ee
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ea
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = eb
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = ec
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = ed
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 16
	ef = 0
	goto l
br:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	cF = g2
	goto bs
bt:
	dZ = 2
	X = dZ
	H = base.B2i32(o == dZ)
	goto bu
bv:
	if H != 0 {
		Z = w
		aa = o
		I = X
		ab = H
		goto b
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if g5 == 0 {
		d5 = w
		d6 = o
		d7 = X
		d8 = H
		goto bA
	}
	cG = *(*int32)(unsafe.Add(a, uint32(o+28)))
	if cG <= w {
		Z = w
		aa = o
		I = X
		ab = H
		goto b
	}
	if w < 0 {
		goto bG
	}
	Y = w
bH:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if g6&32 == 0 {
		goto bI
	}
	d2 = 2
	g7 = *(*int32)(unsafe.Add(a, uint32(o+44)))
	cJ = *(*int32)(unsafe.Add(a, uint32(g7+Y<<(uint(d2)%32))))
	if cJ == -1 {
		Z = Y
		aa = o
		I = d2
		ab = cJ
		goto b
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(o+48)))
	cK = cJ
	cL = g8
bJ:
	g9 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	ha = *(*int32)(unsafe.Add(a, uint32(cL+Y<<2)))
	bl = ha - cK
	bm = g9
	cM = cL
	bn = cK
	goto bw
bG:
	cH = w + cG
	if cH <= 0 {
		Z = cH
		aa = o
		I = X
		ab = H
		goto b
	}
	Y = cH
	goto bH
bI:
	d0 = 2
	d1 = o + 36
	cI = *(*int32)(unsafe.Add(a, uint32(d1+Y<<(uint(d0)%32))))
	if cI == -1 {
		Z = Y
		aa = o
		I = d0
		ab = cI
		goto b
	}
	cK = cI
	cL = d1 + cG<<2
	goto bJ
bx:
	m.StepsLeft = b - 1
	hc = Fn7615(m, bm, bn, bl)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		ea = bl
		eb = bm
		ec = cM
		ed = bn
		ee = 0
		goto m
	}
	d4 = hc
	goto by
bz:
	ef = I
	goto l
bB:
	hg = *(*int32)(unsafe.Add(a, _consts[5]))
	cN = hg
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn3987(m, cN, 16909798, 0)
	a = m.M
	b = m.StepsLeft
	d9 = 1
	hi = m.G1
	if hi == d9 {
		ea = cN
		eb = d6
		ec = d7
		ed = d8
		ee = d9
		goto m
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	eg = 2
	cO = 0
	hv = m.G1
	if hv == eg {
		goto bK
	}
	y = eg
	p = v
	eh = cO
	ei = cO
bL:
	hE = m.G1
	if hE == 2 {
		goto bM
	}
	cP = cO
bN:
	hL = m.G1
	if hL == 0 {
		goto bO
	}
	ac = eh
	J = ei
bP:
	hM = m.G1
	if hM == 0 {
		goto bQ
	}
	bq = y
	br = p
	cW = ac
	bs = J
bR:
	hT = m.G1
	en = 0
	if base.B2i32(hT == en)|base.B2i32(cP == en) != 0 {
		goto bS
	}
	eo = cW
bT:
	ae = bq
	af = br
	K = eo
	ag = bs
c:
	hW = m.G1
	if hW == 0 {
		goto bU
	}
	ep = ae
	eq = af
	er = K
	es = ag
bV:
	hX = m.G1
	if hX == 0 {
		goto bW
	}
	cX = ep
bX:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(cP == 1) != 0 {
		goto bY
	}
bZ:
	h1 = m.G1
	if h1 == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eA = 1
	ib = m.G1
	if ib == eA {
		e = v
		f = aK
		g = G
		h = x
		i = V
		j = bj
		k = eA
		goto a
	}
	d = ez
	goto L
bK:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 16
	hz = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = *(*int32)(unsafe.Add(a, uint32(bp)))
	hB = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	y = hA
	p = hD
	eh = hB
	ei = hC
	goto bL
o:
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = ey
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 4
	h7 = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = eu
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = ev
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = ew
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = ex
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 16
	ez = 0
	goto n
bM:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 4
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	cP = hK
	goto bN
bO:
	ej = 2
	ac = ej
	J = base.B2i32(p == ej)
	goto bP
bQ:
	if J != 0 {
		ae = y
		af = p
		K = ac
		ag = J
		goto c
	}
	hN = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if hN == 0 {
		ep = y
		eq = p
		er = ac
		es = J
		goto bV
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(p+28)))
	if cQ <= y {
		ae = y
		af = p
		K = ac
		ag = J
		goto c
	}
	if y < 0 {
		goto b1
	}
	ad = y
b2:
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if hO&32 == 0 {
		goto b3
	}
	em = 2
	hP = *(*int32)(unsafe.Add(a, uint32(p+44)))
	cT = *(*int32)(unsafe.Add(a, uint32(hP+ad<<(uint(em)%32))))
	if cT == -1 {
		ae = ad
		af = p
		K = em
		ag = cT
		goto c
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(p+48)))
	cU = cT
	cV = hQ
b4:
	hR = *(*int32)(unsafe.Add(a, uint32(p+12)))
	hS = *(*int32)(unsafe.Add(a, uint32(cV+ad<<2)))
	bq = hS - cU
	br = hR
	cW = cV
	bs = cU
	goto bR
b1:
	cR = y + cQ
	if cR <= 0 {
		ae = cR
		af = p
		K = ac
		ag = J
		goto c
	}
	ad = cR
	goto b2
b3:
	ek = 2
	el = p + 36
	cS = *(*int32)(unsafe.Add(a, uint32(el+ad<<(uint(ek)%32))))
	if cS == -1 {
		ae = ad
		af = p
		K = ek
		ag = cS
		goto c
	}
	cU = cS
	cV = el + cQ<<2
	goto b4
bS:
	m.StepsLeft = b - 1
	hU = Fn7615(m, br, bs, bq)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		eu = bq
		ev = br
		ew = cW
		ex = bs
		ey = 0
		goto o
	}
	eo = hU
	goto bT
bU:
	ez = K
	goto n
bW:
	hY = *(*int32)(unsafe.Add(a, _consts[5]))
	cX = hY
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn3987(m, cX, 16909798, 0)
	a = m.M
	b = m.StepsLeft
	et = 1
	h0 = m.G1
	if h0 == et {
		eu = cX
		ev = eq
		ew = er
		ex = es
		ey = et
		goto o
	}
	goto bZ
b0:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cY = 0
	id = m.G1
	if id == 2 {
		goto b5
	}
	z = 3
	q = v
	eB = cY
	eC = cY
b6:
	in = m.G1
	if in == 2 {
		goto b7
	}
	cZ = cY
b8:
	iu = m.G1
	if iu == 0 {
		goto b9
	}
	ah = eB
	L = eC
ca:
	iv = m.G1
	if iv == 0 {
		goto cb
	}
	bv = z
	bw = q
	c6 = ah
	bx = L
cc:
	iC = m.G1
	eH = 0
	if base.B2i32(iC == eH)|base.B2i32(cZ == eH) != 0 {
		goto cd
	}
	eI = c6
ce:
	aj = bv
	ak = bw
	N = eI
	al = bx
d:
	iF = m.G1
	if iF == 0 {
		goto cf
	}
	eJ = aj
	eK = ak
	eL = N
	eM = al
cg:
	iG = m.G1
	if iG == 0 {
		goto ch
	}
	c7 = eJ
ci:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(cZ == 1) != 0 {
		goto cj
	}
ck:
	iK = m.G1
	if iK == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iU = m.G1
	if iU == 1 {
		e = v
		f = aK
		g = G
		h = x
		i = V
		j = d
		k = 2
		goto a
	}
	t = eT
	goto N
b5:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 16
	ii = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(ii)))
	ij = *(*int32)(unsafe.Add(a, uint32(bu)))
	ik = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	il = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	im = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	z = ij
	q = im
	eB = ik
	eC = il
	goto b6
q:
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = eS
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 4
	iQ = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(by))) = eO
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = eP
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = eQ
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = eR
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 16
	eT = 0
	goto p
b7:
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq - 4
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	cZ = it
	goto b8
b9:
	eD = 2
	ah = eD
	L = base.B2i32(q == eD)
	goto ca
cb:
	if L != 0 {
		aj = z
		ak = q
		N = ah
		al = L
		goto d
	}
	iw = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if iw == 0 {
		eJ = z
		eK = q
		eL = ah
		eM = L
		goto cg
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(q+28)))
	if c0 <= z {
		aj = z
		ak = q
		N = ah
		al = L
		goto d
	}
	if z < 0 {
		goto cm
	}
	ai = z
cn:
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if ix&32 == 0 {
		goto co
	}
	eG = 2
	iy = *(*int32)(unsafe.Add(a, uint32(q+44)))
	c3 = *(*int32)(unsafe.Add(a, uint32(iy+ai<<(uint(eG)%32))))
	if c3 == -1 {
		aj = ai
		ak = q
		N = eG
		al = c3
		goto d
	}
	iz = *(*int32)(unsafe.Add(a, uint32(q+48)))
	c4 = c3
	c5 = iz
cp:
	iA = *(*int32)(unsafe.Add(a, uint32(q+12)))
	iB = *(*int32)(unsafe.Add(a, uint32(c5+ai<<2)))
	bv = iB - c4
	bw = iA
	c6 = c5
	bx = c4
	goto cc
cm:
	c1 = z + c0
	if c1 <= 0 {
		aj = c1
		ak = q
		N = ah
		al = L
		goto d
	}
	ai = c1
	goto cn
co:
	eE = 2
	eF = q + 36
	c2 = *(*int32)(unsafe.Add(a, uint32(eF+ai<<(uint(eE)%32))))
	if c2 == -1 {
		aj = ai
		ak = q
		N = eE
		al = c2
		goto d
	}
	c4 = c2
	c5 = eF + c0<<2
	goto cp
cd:
	m.StepsLeft = b - 1
	iD = Fn7615(m, bw, bx, bv)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		eO = bv
		eP = bw
		eQ = c6
		eR = bx
		eS = 0
		goto q
	}
	eI = iD
	goto ce
cf:
	eT = N
	goto p
ch:
	iH = *(*int32)(unsafe.Add(a, _consts[5]))
	c7 = iH
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn3987(m, c7, 16909798, 0)
	a = m.M
	b = m.StepsLeft
	eN = 1
	iJ = m.G1
	if iJ == eN {
		eO = c7
		eP = eK
		eQ = eL
		eR = eM
		eS = eN
		goto q
	}
	goto ck
cl:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	c8 = 0
	iW = m.G1
	if iW == 2 {
		goto cq
	}
	A = 4
	r = v
	eU = c8
	eV = c8
cr:
	i5 = m.G1
	if i5 == 2 {
		goto cs
	}
	c9 = c8
ct:
	jc = m.G1
	if jc == 0 {
		goto cu
	}
	am = eU
	O = eV
cv:
	jd = m.G1
	if jd == 0 {
		goto cw
	}
	bA = A
	bB = r
	dg = am
	bC = O
cx:
	jk = m.G1
	e0 = 0
	if base.B2i32(jk == e0)|base.B2i32(c9 == e0) != 0 {
		goto cy
	}
	e1 = dg
cz:
	ao = bA
	ap = bB
	P = e1
	aq = bC
e:
	jn = m.G1
	if jn == 0 {
		goto cA
	}
	e2 = ao
	e3 = ap
	e4 = P
	e5 = aq
cB:
	jo = m.G1
	if jo == 0 {
		goto cC
	}
	dh = e2
cD:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(c9 == 1) != 0 {
		goto cE
	}
cF:
	js = m.G1
	if js == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jC = m.G1
	if jC == 1 {
		e = v
		f = t
		g = G
		h = x
		i = V
		j = d
		k = 3
		goto a
	}
	n = fc
	goto P
cq:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 16
	i0 = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(i0)))
	i1 = *(*int32)(unsafe.Add(a, uint32(bz)))
	i2 = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	i3 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	i4 = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	A = i1
	r = i4
	eU = i2
	eV = i3
	goto cr
s:
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = fb
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 4
	jy = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = e7
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = e8
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = e9
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = fa
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 16
	fc = 0
	goto r
cs:
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 - 4
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	c9 = jb
	goto ct
cu:
	eW = 2
	am = eW
	O = base.B2i32(r == eW)
	goto cv
cw:
	if O != 0 {
		ao = A
		ap = r
		P = am
		aq = O
		goto e
	}
	je = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if je == 0 {
		e2 = A
		e3 = r
		e4 = am
		e5 = O
		goto cB
	}
	da = *(*int32)(unsafe.Add(a, uint32(r+28)))
	if da <= A {
		ao = A
		ap = r
		P = am
		aq = O
		goto e
	}
	if A < 0 {
		goto cH
	}
	an = A
cI:
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if jf&32 == 0 {
		goto cJ
	}
	eZ = 2
	jg = *(*int32)(unsafe.Add(a, uint32(r+44)))
	dd = *(*int32)(unsafe.Add(a, uint32(jg+an<<(uint(eZ)%32))))
	if dd == -1 {
		ao = an
		ap = r
		P = eZ
		aq = dd
		goto e
	}
	jh = *(*int32)(unsafe.Add(a, uint32(r+48)))
	de = dd
	df = jh
cK:
	ji = *(*int32)(unsafe.Add(a, uint32(r+12)))
	jj = *(*int32)(unsafe.Add(a, uint32(df+an<<2)))
	bA = jj - de
	bB = ji
	dg = df
	bC = de
	goto cx
cH:
	db = A + da
	if db <= 0 {
		ao = db
		ap = r
		P = am
		aq = O
		goto e
	}
	an = db
	goto cI
cJ:
	eX = 2
	eY = r + 36
	dc = *(*int32)(unsafe.Add(a, uint32(eY+an<<(uint(eX)%32))))
	if dc == -1 {
		ao = an
		ap = r
		P = eX
		aq = dc
		goto e
	}
	de = dc
	df = eY + da<<2
	goto cK
cy:
	m.StepsLeft = b - 1
	jl = Fn7615(m, bB, bC, bA)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		e7 = bA
		e8 = bB
		e9 = dg
		fa = bC
		fb = 0
		goto s
	}
	e1 = jl
	goto cz
cA:
	fc = P
	goto r
cC:
	jp = *(*int32)(unsafe.Add(a, _consts[5]))
	dh = jp
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn3987(m, dh, 16909798, 0)
	a = m.M
	b = m.StepsLeft
	e6 = 1
	jr = m.G1
	if jr == e6 {
		e7 = dh
		e8 = e3
		e9 = e4
		fa = e5
		fb = e6
		goto s
	}
	goto cF
cG:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	di = 0
	jE = m.G1
	if jE == 2 {
		goto cL
	}
	B = 5
	s = v
	fd = di
	fe = di
cM:
	jN = m.G1
	if jN == 2 {
		goto cN
	}
	dj = di
cO:
	jU = m.G1
	if jU == 0 {
		goto cP
	}
	ar = fd
	Q = fe
cQ:
	jV = m.G1
	if jV == 0 {
		goto cR
	}
	bF = B
	bG = s
	dq = ar
	bH = Q
cS:
	j2 = m.G1
	fj = 0
	if base.B2i32(j2 == fj)|base.B2i32(dj == fj) != 0 {
		goto cT
	}
	fk = dq
cU:
	at = bF
	au = bG
	R = fk
	av = bH
f:
	j5 = m.G1
	if j5 == 0 {
		goto cV
	}
	fl = at
	fm = au
	fn = R
	fo = av
cW:
	j6 = m.G1
	if j6 == 0 {
		goto cX
	}
	dr = fl
cY:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(dj == 1) != 0 {
		goto cZ
	}
c0:
	ka = m.G1
	if ka == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	kk = m.G1
	if kk == 1 {
		e = v
		f = t
		g = G
		h = x
		i = n
		j = d
		k = 4
		goto a
	}
	l = fv
	goto R
cL:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 16
	jI = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(jI)))
	jJ = *(*int32)(unsafe.Add(a, uint32(bE)))
	jK = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	jL = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	jM = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	B = jJ
	s = jM
	fd = jK
	fe = jL
	goto cM
u:
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = fu
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 4
	kg = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = fq
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = fr
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = fs
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = ft
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 16
	fv = 0
	goto t
cN:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 4
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	dj = jT
	goto cO
cP:
	ff = 2
	ar = ff
	Q = base.B2i32(s == ff)
	goto cQ
cR:
	if Q != 0 {
		at = B
		au = s
		R = ar
		av = Q
		goto f
	}
	jW = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if jW == 0 {
		fl = B
		fm = s
		fn = ar
		fo = Q
		goto cW
	}
	dk = *(*int32)(unsafe.Add(a, uint32(s+28)))
	if dk <= B {
		at = B
		au = s
		R = ar
		av = Q
		goto f
	}
	if B < 0 {
		goto c2
	}
	as = B
c3:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if jX&32 == 0 {
		goto c4
	}
	fi = 2
	jY = *(*int32)(unsafe.Add(a, uint32(s+44)))
	dn = *(*int32)(unsafe.Add(a, uint32(jY+as<<(uint(fi)%32))))
	if dn == -1 {
		at = as
		au = s
		R = fi
		av = dn
		goto f
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(s+48)))
	do = dn
	dp = jZ
c5:
	j0 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	j1 = *(*int32)(unsafe.Add(a, uint32(dp+as<<2)))
	bF = j1 - do
	bG = j0
	dq = dp
	bH = do
	goto cS
c2:
	dl = B + dk
	if dl <= 0 {
		at = dl
		au = s
		R = ar
		av = Q
		goto f
	}
	as = dl
	goto c3
c4:
	fg = 2
	fh = s + 36
	dm = *(*int32)(unsafe.Add(a, uint32(fh+as<<(uint(fg)%32))))
	if dm == -1 {
		at = as
		au = s
		R = fg
		av = dm
		goto f
	}
	do = dm
	dp = fh + dk<<2
	goto c5
cT:
	m.StepsLeft = b - 1
	j3 = Fn7615(m, bG, bH, bF)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		fq = bF
		fr = bG
		fs = dq
		ft = bH
		fu = 0
		goto u
	}
	fk = j3
	goto cU
cV:
	fv = R
	goto t
cX:
	j7 = *(*int32)(unsafe.Add(a, _consts[5]))
	dr = j7
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn3987(m, dr, 16909798, 0)
	a = m.M
	b = m.StepsLeft
	fp = 1
	j9 = m.G1
	if j9 == fp {
		fq = dr
		fr = fm
		fs = fn
		ft = fo
		fu = fp
		goto u
	}
	goto c0
c1:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	km = *(*int32)(unsafe.Add(a, _consts[6]))
	aL = km
	goto T
U:
	fw = kn
	goto V
W:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(c == 5) != 0 {
		goto c6
	}
	ds = aL
c7:
	kr = m.G1
	if kr == 0 {
		goto c8
	}
c9:
	dt = ds
	goto X
c6:
	m.StepsLeft = b - 1
	kp = Fn7933(m, 16820163, 4)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		e = l
		f = t
		g = aL
		h = x
		i = n
		j = d
		k = 5
		goto a
	}
	ds = kp
	goto c7
c8:
	*(*int32)(unsafe.Add(a, _consts[6])) = ds
	goto c9
Y:
	m.StepsLeft = b - 1
	kt = Fn7939(m, dt)
	a = m.M
	b = m.StepsLeft
	aM = kt
	goto Z
aa:
	aN = 0
	kv = m.G1
	if kv == 2 {
		goto da
	}
	du = x
	ax = 10
	bJ = aN
	fx = aN
	bK = aN
	bL = aN
db:
	kG = m.G1
	if kG == 2 {
		goto dc
	}
	aO = aN
dd:
	kN = m.G1
	if kN == 0 {
		goto de
	}
	bN = du
	S = fx
df:
	kP = m.G1
	fy = 0
	if base.B2i32(kP == fy)|base.B2i32(aO == fy) != 0 {
		goto dg
	}
	fz = bN
dh:
	kS = m.G1
	if kS == 0 {
		goto di
	}
	bO = fz
dj:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(aO == 1) != 0 {
		goto dk
	}
dl:
	kW = m.G1
	if kW == 0 {
		goto dm
	}
	bP = bO
	bQ = bK
	bR = bL
dn:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(aO == 2) != 0 {
		goto do
	}
	aP = bP
dp:
	k3 = m.G1
	if k3 != 0 {
		goto dq
	}
	dw = base.B2i32(bJ == 0)
dr:
	k4 = m.G1
	if k4 == 0 {
		goto ds
	}
	bS = aP
dt:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(aO == 3) != 0 {
		goto du
	}
dv:
	k8 = m.G1
	if k8 == 0 {
		goto dw
	}
	bT = bS
v:
	k9 = m.G1
	if k9 == 0 {
		goto dx
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	lj = m.G1
	if lj == 1 {
		e = l
		f = t
		g = aM
		h = x
		i = n
		j = d
		k = 6
		goto a
	}
	az = fF
	goto ab
da:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 24
	kz = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(kz)))
	kA = *(*int32)(unsafe.Add(a, uint32(aw)))
	kB = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	kC = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	kD = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	kE = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	kF = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	du = kA
	ax = kF
	bJ = kB
	fx = kC
	bK = kD
	bL = kE
	goto db
h:
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = bY
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 4
	lf = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bU
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = bW
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = bX
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 24
	fF = 0
	goto w
dc:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 4
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	aO = kM
	goto dd
de:
	kO = m.G0
	bM = kO - 16
	m.G0 = bM
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = du
	bN = bM + 12
	S = bM
	goto df
dg:
	m.StepsLeft = b - 1
	kQ = Fn7600(m, bN)
	a = m.M
	b = m.StepsLeft
	kR = m.G1
	if kR == 1 {
		bU = bN
		bV = ax
		bW = bK
		bX = bL
		bY = 0
		goto h
	}
	fz = kQ
	goto dh
di:
	kT = *(*int32)(unsafe.Add(a, uint32(S)+12))
	bO = kT
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn7604(m, bO)
	a = m.M
	b = m.StepsLeft
	fA = 1
	kV = m.G1
	if kV == fA {
		bU = bO
		bV = ax
		bW = bK
		bX = bL
		bY = fA
		goto h
	}
	goto dl
dm:
	dv = *(*int32)(unsafe.Add(a, uint32(S)+12))
	fB = dv + 16
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(dv)+1)))
	if kX&32 != 0 {
		goto dy
	}
	fC = fB
dz:
	if bJ != 0 {
		goto dA
	}
	fD = S + 8
dB:
	kZ = *(*int32)(unsafe.Add(a, uint32(dv+12)))
	bP = kZ
	bQ = fC
	bR = fD
	goto dn
dy:
	kY = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = kY
	goto dz
dA:
	fD = 0
	goto dB
do:
	m.StepsLeft = b - 1
	k1 = Fn3275(m, bQ, bP, bR, 0, ax, 7)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == 1 {
		bU = bP
		bV = ax
		bW = bQ
		bX = bR
		bY = 2
		goto h
	}
	aP = k1
	goto dp
dq:
	dw = ax
	goto dr
ds:
	if dw != 0 {
		bT = aP
		goto v
	}
	if aP != 2 {
		bT = aP
		goto v
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	bS = k5
	goto dt
du:
	m.StepsLeft = b - 1
	Fn3280(m, bS)
	a = m.M
	b = m.StepsLeft
	k7 = m.G1
	if k7 == 1 {
		bU = bS
		bV = dw
		bW = bQ
		bX = bR
		bY = 3
		goto h
	}
	goto dv
dw:
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	m.G0 = S + 16
	if bT == 2 {
		goto dC
	}
	fE = bT
dD:
	fF = fE
	goto w
dC:
	fE = 1
	goto dD
ac:
	m.StepsLeft = b - 1
	ll = Fn4769(m, D, aM, az)
	a = m.M
	b = m.StepsLeft
	lm = m.G1
	if lm == 1 {
		e = l
		f = t
		g = aM
		h = az
		i = n
		j = d
		k = 7
		goto a
	}
	fG = ll
	goto ad
ae:
	lo = *(*int32)(unsafe.Add(a, _consts[7]))
	aQ = lo
	goto af
ag:
	fH = lp
	goto ah
ai:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(c == 8) != 0 {
		goto dE
	}
	dx = aQ
dF:
	lt = m.G1
	if lt == 0 {
		goto dG
	}
dH:
	dy = dx
	goto aj
dE:
	m.StepsLeft = b - 1
	lr = Fn7933(m, 16844449, 3)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		e = l
		f = t
		g = aQ
		h = az
		i = n
		j = d
		k = 8
		goto a
	}
	dx = lr
	goto dF
dG:
	*(*int32)(unsafe.Add(a, _consts[7])) = dx
	goto dH
ak:
	m.StepsLeft = b - 1
	lv = Fn7939(m, dy)
	a = m.M
	b = m.StepsLeft
	aR = lv
	goto al
am:
	aS = 0
	lx = m.G1
	if lx == 2 {
		goto dI
	}
	dz = d
	aB = 10
	bZ = aS
	fI = aS
	b0 = aS
	b1 = aS
dJ:
	lI = m.G1
	if lI == 2 {
		goto dK
	}
	aT = aS
dL:
	lP = m.G1
	if lP == 0 {
		goto dM
	}
	b3 = dz
	T = fI
dN:
	lR = m.G1
	fJ = 0
	if base.B2i32(lR == fJ)|base.B2i32(aT == fJ) != 0 {
		goto dO
	}
	fK = b3
dP:
	lU = m.G1
	if lU == 0 {
		goto dQ
	}
	b4 = fK
dR:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(aT == 1) != 0 {
		goto dS
	}
dT:
	lY = m.G1
	if lY == 0 {
		goto dU
	}
	b5 = b4
	b6 = b0
	b7 = b1
dV:
	l4 = m.G1
	if base.B2i32(l4 == 0)|base.B2i32(aT == 2) != 0 {
		goto dW
	}
	aU = b5
dX:
	l7 = m.G1
	if l7 != 0 {
		goto dY
	}
	dB = base.B2i32(bZ == 0)
dZ:
	l8 = m.G1
	if l8 == 0 {
		goto d0
	}
	b8 = aU
d1:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(aT == 3) != 0 {
		goto d2
	}
d3:
	mc = m.G1
	if mc == 0 {
		goto d4
	}
	b9 = b8
x:
	md = m.G1
	if md == 0 {
		goto d5
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	mn = m.G1
	if mn == 1 {
		e = l
		f = t
		g = aR
		h = az
		i = n
		j = d
		k = 9
		goto a
	}
	u = fQ
	goto an
dI:
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA - 24
	lB = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(lB)))
	lC = *(*int32)(unsafe.Add(a, uint32(aA)))
	lD = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	lE = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	lF = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	lG = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	lH = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dz = lC
	aB = lH
	bZ = lD
	fI = lE
	b0 = lF
	b1 = lG
	goto dJ
i:
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = ce
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi + 4
	mj = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = ca
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = cc
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = cd
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm + 24
	fQ = 0
	goto y
dK:
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL - 4
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	aT = lO
	goto dL
dM:
	lQ = m.G0
	b2 = lQ - 16
	m.G0 = b2
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = dz
	b3 = b2 + 12
	T = b2
	goto dN
dO:
	m.StepsLeft = b - 1
	lS = Fn7600(m, b3)
	a = m.M
	b = m.StepsLeft
	lT = m.G1
	if lT == 1 {
		ca = b3
		cb = aB
		cc = b0
		cd = b1
		ce = 0
		goto i
	}
	fK = lS
	goto dP
dQ:
	lV = *(*int32)(unsafe.Add(a, uint32(T)+12))
	b4 = lV
	goto dR
dS:
	m.StepsLeft = b - 1
	Fn7604(m, b4)
	a = m.M
	b = m.StepsLeft
	fL = 1
	lX = m.G1
	if lX == fL {
		ca = b4
		cb = aB
		cc = b0
		cd = b1
		ce = fL
		goto i
	}
	goto dT
dU:
	dA = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fM = dA + 16
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(dA)+1)))
	if lZ&32 != 0 {
		goto d6
	}
	fN = fM
d7:
	if bZ != 0 {
		goto d8
	}
	fO = T + 8
d9:
	l3 = *(*int32)(unsafe.Add(a, uint32(dA+12)))
	b5 = l3
	b6 = fN
	b7 = fO
	goto dV
d6:
	l2 = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = l2
	goto d7
d8:
	fO = 0
	goto d9
dW:
	m.StepsLeft = b - 1
	l5 = Fn3275(m, b6, b5, b7, 0, aB, 7)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		ca = b5
		cb = aB
		cc = b6
		cd = b7
		ce = 2
		goto i
	}
	aU = l5
	goto dX
dY:
	dB = aB
	goto dZ
d0:
	if dB != 0 {
		b9 = aU
		goto x
	}
	if aU != 2 {
		b9 = aU
		goto x
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	b8 = l9
	goto d1
d2:
	m.StepsLeft = b - 1
	Fn3280(m, b8)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		ca = b8
		cb = dB
		cc = b6
		cd = b7
		ce = 3
		goto i
	}
	goto d3
d4:
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	m.G0 = T + 16
	if b9 == 2 {
		goto ea
	}
	fP = b9
eb:
	fQ = fP
	goto y
ea:
	fP = 1
	goto eb
ao:
	m.StepsLeft = b - 1
	mp = Fn4769(m, D, aR, u)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == 1 {
		e = l
		f = t
		g = aR
		h = u
		i = n
		j = d
		k = 10
		goto a
	}
	fR = mp
	goto ap
aq:
	cf = fR
	goto ar
as:
	if cf != 0 {
		f3 = t
		a0 = cf
		goto aE
	}
	mt = *(*int32)(unsafe.Add(a, _consts[8]))
	aV = mt
	goto at
au:
	fS = mu
	goto av
aw:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(c == 11) != 0 {
		goto ec
	}
	dC = aV
ed:
	my = m.G1
	if my == 0 {
		goto ee
	}
ef:
	dD = dC
	goto ax
ec:
	m.StepsLeft = b - 1
	mw = Fn7933(m, 16908135, 3)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		e = l
		f = t
		g = aV
		h = u
		i = n
		j = d
		k = 11
		goto a
	}
	dC = mw
	goto ed
ee:
	*(*int32)(unsafe.Add(a, _consts[8])) = dC
	goto ef
ay:
	m.StepsLeft = b - 1
	mA = Fn7939(m, dD)
	a = m.M
	b = m.StepsLeft
	aW = mA
	goto az
aA:
	aX = 0
	mC = m.G1
	if mC == 2 {
		goto eg
	}
	dE = t
	aE = 10
	cg = aX
	fT = aX
	ch = aX
	ci = aX
eh:
	mN = m.G1
	if mN == 2 {
		goto ei
	}
	aY = aX
ej:
	mU = m.G1
	if mU == 0 {
		goto ek
	}
	ck = dE
	U = fT
el:
	mW = m.G1
	fU = 0
	if base.B2i32(mW == fU)|base.B2i32(aY == fU) != 0 {
		goto em
	}
	fV = ck
en:
	mZ = m.G1
	if mZ == 0 {
		goto eo
	}
	cl = fV
ep:
	m1 = m.G1
	if base.B2i32(m1 == 0)|base.B2i32(aY == 1) != 0 {
		goto eq
	}
er:
	m3 = m.G1
	if m3 == 0 {
		goto es
	}
	cm = cl
	cn = ch
	co = ci
et:
	m7 = m.G1
	if base.B2i32(m7 == 0)|base.B2i32(aY == 2) != 0 {
		goto eu
	}
	aZ = cm
ev:
	na = m.G1
	if na != 0 {
		goto ew
	}
	dG = base.B2i32(cg == 0)
ex:
	nb = m.G1
	if nb == 0 {
		goto ey
	}
	cp = aZ
ez:
	nd = m.G1
	if base.B2i32(nd == 0)|base.B2i32(aY == 3) != 0 {
		goto eA
	}
eB:
	nf = m.G1
	if nf == 0 {
		goto eC
	}
	cq = cp
z:
	ng = m.G1
	if ng == 0 {
		goto eD
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	nq = m.G1
	if nq == 1 {
		e = l
		f = t
		g = aW
		h = u
		i = n
		j = d
		k = 12
		goto a
	}
	cw = f1
	goto aB
eg:
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF - 24
	mG = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(mG)))
	mH = *(*int32)(unsafe.Add(a, uint32(aD)))
	mI = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	mJ = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	mK = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	mL = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	mM = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	dE = mH
	aE = mM
	cg = mI
	fT = mJ
	ch = mK
	ci = mL
	goto eh
j:
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = cv
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 4
	nm = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = cr
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = ct
	*(*int32)(unsafe.Add(a, uint32(aF)+20)) = cu
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np + 24
	f1 = 0
	goto A
ei:
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ - 4
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	aY = mT
	goto ej
ek:
	mV = m.G0
	cj = mV - 16
	m.G0 = cj
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = dE
	ck = cj + 12
	U = cj
	goto el
em:
	m.StepsLeft = b - 1
	mX = Fn7600(m, ck)
	a = m.M
	b = m.StepsLeft
	mY = m.G1
	if mY == 1 {
		cr = ck
		cs = aE
		ct = ch
		cu = ci
		cv = 0
		goto j
	}
	fV = mX
	goto en
eo:
	m0 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	cl = m0
	goto ep
eq:
	m.StepsLeft = b - 1
	Fn7604(m, cl)
	a = m.M
	b = m.StepsLeft
	fW = 1
	m2 = m.G1
	if m2 == fW {
		cr = cl
		cs = aE
		ct = ch
		cu = ci
		cv = fW
		goto j
	}
	goto er
es:
	dF = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fX = dF + 16
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+1)))
	if m4&32 != 0 {
		goto eE
	}
	fY = fX
eF:
	if cg != 0 {
		goto eG
	}
	fZ = U + 8
eH:
	m6 = *(*int32)(unsafe.Add(a, uint32(dF+12)))
	cm = m6
	cn = fY
	co = fZ
	goto et
eE:
	m5 = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = m5
	goto eF
eG:
	fZ = 0
	goto eH
eu:
	m.StepsLeft = b - 1
	m8 = Fn3275(m, cn, cm, co, 0, aE, 7)
	a = m.M
	b = m.StepsLeft
	m9 = m.G1
	if m9 == 1 {
		cr = cm
		cs = aE
		ct = cn
		cu = co
		cv = 2
		goto j
	}
	aZ = m8
	goto ev
ew:
	dG = aE
	goto ex
ey:
	if dG != 0 {
		cq = aZ
		goto z
	}
	if aZ != 2 {
		cq = aZ
		goto z
	}
	nc = *(*int32)(unsafe.Add(a, uint32(U)+12))
	cp = nc
	goto ez
eA:
	m.StepsLeft = b - 1
	Fn3280(m, cp)
	a = m.M
	b = m.StepsLeft
	ne = m.G1
	if ne == 1 {
		cr = cp
		cs = dG
		ct = cn
		cu = co
		cv = 3
		goto j
	}
	goto eB
eC:
	base.Wasm_trap_unreachable()
	for {
	}
eD:
	m.G0 = U + 16
	if cq == 2 {
		goto eI
	}
	f0 = cq
eJ:
	f1 = f0
	goto A
eI:
	f0 = 1
	goto eJ
aC:
	m.StepsLeft = b - 1
	ns = Fn4769(m, D, aW, cw)
	a = m.M
	b = m.StepsLeft
	nt = m.G1
	if nt == 1 {
		e = l
		f = cw
		g = aW
		h = u
		i = n
		j = d
		k = 13
		goto a
	}
	f2 = ns
	goto aD
aF:
	cx = f3
	goto aG
aH:
	if cx != 0 {
		gj = cx
		be = a0
		goto aT
	}
	nw = *(*int32)(unsafe.Add(a, _consts[9]))
	a1 = nw
	goto aI
aJ:
	f4 = nx
	goto aK
aL:
	ny = m.G1
	if base.B2i32(ny == 0)|base.B2i32(c == 14) != 0 {
		goto eK
	}
	dH = a1
eL:
	nB = m.G1
	if nB == 0 {
		goto eM
	}
eN:
	dI = dH
	goto aM
eK:
	m.StepsLeft = b - 1
	nz = Fn7933(m, 16840736, 12)
	a = m.M
	b = m.StepsLeft
	nA = m.G1
	if nA == 1 {
		e = l
		f = a1
		g = a0
		h = u
		i = n
		j = d
		k = 14
		goto a
	}
	dH = nz
	goto eL
eM:
	*(*int32)(unsafe.Add(a, _consts[9])) = dH
	goto eN
aN:
	m.StepsLeft = b - 1
	nD = Fn7939(m, dI)
	a = m.M
	b = m.StepsLeft
	a2 = nD
	goto aO
aP:
	a3 = 0
	nF = m.G1
	if nF == 2 {
		goto eO
	}
	aG = n
	dJ = a3
	f5 = a3
	dK = a3
	dL = a3
eP:
	nP = m.G1
	if nP == 2 {
		goto eQ
	}
	aH = a3
eR:
	nW = m.G1
	if nW == 0 {
		goto eS
	}
	a5 = f5
eT:
	nY = m.G1
	f7 = 0
	if base.B2i32(nY == f7)|base.B2i32(aH == f7) != 0 {
		goto eU
	}
	aI = dK
eV:
	n1 = m.G1
	if n1 == 0 {
		goto eW
	}
	a6 = dJ
eX:
	n3 = m.G1
	if a6 != 0 {
		goto eY
	}
	f9 = 1
eZ:
	if f9 != 0 {
		goto e0
	}
	a7 = a6
e1:
	n8 = m.G1
	if n8 != 0 {
		goto e2
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	a8 = gb
	gc = base.B2i32(gb+1073741824 < 0)
e3:
	n9 = m.G1
	if gc|n9 == 0 {
		goto e4
	}
	oa = m.G1
	if base.B2i32(oa == 0)|base.B2i32(aH == 2) != 0 {
		goto e5
	}
	ge = a8
e6:
	cy = ge
e7:
	od = m.G1
	if od == 0 {
		goto e8
	}
e9:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(aH == 3) != 0 {
		goto fa
	}
	cz = cy
fb:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(aH == 4) != 0 {
		goto fc
	}
	gg = cz
fd:
	ok = m.G1
	if ok == 0 {
		goto fe
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ou = m.G1
	if ou == 1 {
		e = l
		f = a2
		g = a0
		h = u
		i = n
		j = d
		k = 15
		goto a
	}
	cA = gh
	goto aQ
eO:
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI - 20
	nJ = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nK = *(*int32)(unsafe.Add(a, uint32(a4)))
	nL = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	nM = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	nN = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	nO = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	aG = nK
	dJ = nO
	f5 = nL
	dK = nM
	dL = nN
	goto eP
g:
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(om))) = bc
	on = m.G2
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(on))) = op + 4
	oq = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = a9
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(bd)+16)) = dL
	or = m.G2
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ot + 20
	gh = 0
	goto B
eQ:
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS - 4
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	aH = nV
	goto eR
eS:
	nX = m.G0
	f6 = nX - 16
	m.G0 = f6
	a5 = f6
	goto eT
eU:
	f8 = 0
	m.StepsLeft = b - 1
	nZ = Fn3281(m, aG, 10, f8)
	a = m.M
	b = m.StepsLeft
	n0 = m.G1
	if n0 == 1 {
		a9 = aG
		ba = dJ
		bb = dK
		bc = f8
		goto g
	}
	aI = nZ
	goto eV
eW:
	n2 = *(*int32)(unsafe.Add(a, _consts[10]))
	a6 = n2
	goto eX
eY:
	f9 = n3
	goto eZ
e0:
	n4 = m.G1
	if base.B2i32(n4 == 0)|base.B2i32(aH == 1) != 0 {
		goto ff
	}
	dM = a6
fg:
	n7 = m.G1
	if n7 == 0 {
		goto fh
	}
fi:
	a7 = dM
	goto e1
ff:
	m.StepsLeft = b - 1
	n5 = Fn7933(m, 16957659, 2)
	a = m.M
	b = m.StepsLeft
	ga = 1
	n6 = m.G1
	if n6 == ga {
		a9 = aG
		ba = a6
		bb = aI
		bc = ga
		goto g
	}
	dM = n5
	goto fg
fh:
	*(*int32)(unsafe.Add(a, _consts[10])) = dM
	goto fi
e2:
	a8 = aG
	gc = dL
	goto e3
e4:
	gd = 1
	cy = a8<<(uint(gd)%32) | gd
	goto e7
e5:
	m.StepsLeft = b - 1
	ob = Fn3263(m, a8)
	a = m.M
	b = m.StepsLeft
	oc = m.G1
	if oc == 1 {
		a9 = a8
		ba = a7
		bb = aI
		bc = 2
		goto g
	}
	ge = ob
	goto e6
e8:
	*(*int32)(unsafe.Add(a, uint32(a5))) = cy
	goto e9
fa:
	gf = 1
	m.StepsLeft = b - 1
	of = Fn8619(m, 21, a7, gf, a5)
	a = m.M
	b = m.StepsLeft
	og = m.G1
	if og == gf {
		a9 = cy
		ba = a7
		bb = aI
		bc = 3
		goto g
	}
	cz = of
	goto fb
fc:
	m.StepsLeft = b - 1
	oi = Fn6897(m, aI, cz)
	a = m.M
	b = m.StepsLeft
	oj = m.G1
	if oj == 1 {
		a9 = cz
		ba = a7
		bb = aI
		bc = 4
		goto g
	}
	gg = oi
	goto fd
fe:
	m.G0 = a5 + 16
	gh = gg
	goto B
aR:
	m.StepsLeft = b - 1
	ow = Fn4769(m, D, a2, cA)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == 1 {
		e = l
		f = a2
		g = cA
		h = u
		i = n
		j = d
		k = 16
		goto a
	}
	gi = ow
	goto aS
aU:
	dN = gj
	goto aV
aW:
	if dN != 0 {
		goto k
	}
	oA = *(*int32)(unsafe.Add(a, _consts[11]))
	bf = oA
	goto aX
aY:
	gk = oB
	goto aZ
a0:
	oC = m.G1
	if base.B2i32(oC == 0)|base.B2i32(c == 17) != 0 {
		goto fj
	}
	dO = bf
fk:
	oF = m.G1
	if oF == 0 {
		goto fl
	}
fm:
	dP = dO
	goto a1
fj:
	m.StepsLeft = b - 1
	oD = Fn7933(m, 16875729, 4)
	a = m.M
	b = m.StepsLeft
	oE = m.G1
	if oE == 1 {
		e = l
		f = bf
		g = be
		h = u
		i = n
		j = d
		k = 17
		goto a
	}
	dO = oD
	goto fk
fl:
	*(*int32)(unsafe.Add(a, _consts[11])) = dO
	goto fm
a2:
	m.StepsLeft = b - 1
	oH = Fn7939(m, dP)
	a = m.M
	b = m.StepsLeft
	cB = oH
	goto a3
a4:
	m.StepsLeft = b - 1
	oJ = Fn4769(m, D, cB, l)
	a = m.M
	b = m.StepsLeft
	oK = m.G1
	if oK == 1 {
		e = l
		f = cB
		g = be
		h = u
		i = n
		j = d
		k = 18
		goto a
	}
	gl = oJ
	goto a5
a6:
	oM = *(*int32)(unsafe.Add(a, _consts[12]))
	bg = oM
	goto a7
a8:
	gm = oN
	goto a9
ba:
	oO = m.G1
	if base.B2i32(oO == 0)|base.B2i32(c == 19) != 0 {
		goto fn
	}
	dQ = bg
fo:
	oR = m.G1
	if oR == 0 {
		goto fp
	}
fq:
	dR = dQ
	goto bb
fn:
	m.StepsLeft = b - 1
	oP = Fn7933(m, 16795616, 6)
	a = m.M
	b = m.StepsLeft
	oQ = m.G1
	if oQ == 1 {
		e = l
		f = bg
		g = be
		h = u
		i = n
		j = d
		k = 19
		goto a
	}
	dQ = oP
	goto fo
fp:
	*(*int32)(unsafe.Add(a, _consts[12])) = dQ
	goto fq
bc:
	m.StepsLeft = b - 1
	oT = Fn7939(m, dR)
	a = m.M
	b = m.StepsLeft
	bh = oT
	aJ = W + 12
	bi = W + 8
	goto bd
be:
	m.StepsLeft = b - 1
	oV = Fn411(m, l, aJ, bi)
	a = m.M
	b = m.StepsLeft
	oW = m.G1
	if oW == 1 {
		e = l
		f = bh
		g = aJ
		h = u
		i = bi
		j = d
		k = 20
		goto a
	}
	cC = oV
	goto bf
bg:
	gn = aJ
	goto bh
bi:
	gp = oX
	goto bj
bk:
	o0 = m.G1
	if base.B2i32(o0 == 0)|base.B2i32(c == 21) != 0 {
		goto fr
	}
fs:
	goto bl
fr:
	gq = 1
	m.StepsLeft = b - 1
	Fn3998(m, gq, 16843576, 0)
	a = m.M
	b = m.StepsLeft
	o1 = m.G1
	if o1 == gq {
		e = cC
		f = bh
		g = aJ
		h = u
		i = bi
		j = d
		k = 21
		goto a
	}
	goto fs
bm:
	m.StepsLeft = b - 1
	o3 = Fn4769(m, D, bh, cC)
	a = m.M
	b = m.StepsLeft
	o4 = m.G1
	if o4 == 1 {
		e = cC
		f = bh
		g = aJ
		h = u
		i = bi
		j = d
		k = 22
		goto a
	}
	goto k
bn:
	m.G0 = W + 16
	goto bo
}
func Fn594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, bw, bx, by, bz, bA, f, bB, bC, bD, bE, bF, bG, bH, b, B int32
	var o, Y, C, D, Z, bI, bJ, bK, bL, bM, bN, bO, l, bP, E, bQ int32
	var ax, ay, az, F, G, aa, bR, aA, bS, aB, bT, bU, ab, bV, bW, aC int32
	var H, bX, aD, aE, bY, bZ, aF, aG, aH, ac, ad, ae, b0, af, b1, g int32
	var d, aI, aJ, aK, p, b2, ag, q, r, ah, b3, aL, aM, b4, I, ai int32
	var b5, aN, b6, b7, aO, b8, aj, b9, ca, aP, e, cb, J, aQ, cc, aR int32
	var aS, aT, cd, aU, ce, cf, aV, ak, cg, aW, ch, aX, ci, K, L, al int32
	var aY, aZ, a0, a1, cj, am, h, an, ck, a2, a3, a4, a5, cl, N, O int32
	var a6, a7, i, a8, a9, n, ba, cm, cn, bb, co, P, j, Q, cp, bc int32
	var cq, cr, cs, ao, ct, cu, bd, R, cv, be, cw, cx, cy, bf, S, T int32
	var cz, bg, cA, cB, cC, ap, cD, cE, bh, U, cF, bi, bj, cG, cH, cI int32
	var bk, V, W, cJ, bl, cK, cL, cM, aq, cN, cO, bm, ar, cP, bn, bo int32
	var bp, X, as, cQ, bq, br, at, bs, bt, bu, bv, s, au, av, aw, cR int32
	var cS, cT, t, u, v, w, x, y, z, cU, cV, cW, cX, cY, cZ, k int32
	var c0, c1, c2 int32
	A = 0
	bw = m.G1
	if bw == 2 {
		goto h
	}
	b = l0
	B = l1
	o = l2
	Y = l3
	C = A
	D = A
	Z = A
i:
	bI = m.G1
	if bI == 2 {
		goto j
	}
	l = A
k:
	bP = m.G1
	if bP != 0 {
		goto l
	}
	E = base.B2i32(Y == 0)
m:
	bQ = m.G1
	if bQ == 0 {
		goto n
	}
	F = E
	G = C
	aa = D
o:
	bR = m.G1
	if G != 0 {
		goto p
	}
	aA = 1
q:
	if aA != 0 {
		goto r
	}
	H = F
s:
	bX = m.G1
	if bX == 0 {
		goto t
	}
	aG = H
	aH = G
u:
	ac = aG
	ad = aH
	ae = aa
d:
	b0 = m.G1
	if b0 != 0 {
		goto v
	}
	af = base.B2i32(o == 0)
w:
	b1 = m.G1
	if b1 == 0 {
		goto x
	}
	g = Z
y:
	d = B
	aI = o
	aJ = af
	aK = ad
	p = ae
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b2 = m.G1
	if b2 == 0 {
		goto A
	}
	q = aI
	r = aJ
	ah = aK
B:
	b3 = m.G1
	if b3 == 0 {
		goto C
	}
	I = r
	ai = ah
D:
	b5 = m.G1
	if I != 0 {
		goto E
	}
	aN = 1
F:
	if aN != 0 {
		goto G
	}
	e = q
H:
	cb = m.G1
	if cb == 0 {
		goto I
	}
	am = e
	h = I
	an = ai
J:
	ck = m.G1
	if ck == 0 {
		goto K
	}
	a6 = am
	a7 = an
L:
	i = d
	a8 = a6
	a9 = h
	n = a7
	ba = p
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cm = m.G1
	if cm == 0 {
		goto N
	}
	P = a8
	j = a9
	Q = ba
O:
	cp = m.G1
	if Q != 0 {
		goto P
	}
	bc = 1
Q:
	if bc != 0 {
		goto R
	}
	R = P
S:
	cv = m.G1
	if cv == 0 {
		goto T
	}
	S = R
	T = Q
U:
	cz = m.G1
	if T != 0 {
		goto V
	}
	bg = 1
W:
	if bg != 0 {
		goto X
	}
	U = S
Y:
	cF = m.G1
	if cF == 0 {
		goto Z
	}
	V = U
	W = T
aa:
	cJ = m.G1
	if W != 0 {
		goto ab
	}
	bl = 1
ac:
	if bl != 0 {
		goto ad
	}
	ar = V
ae:
	cP = m.G1
	if cP == 0 {
		goto af
	}
	bs = i
	bt = j
	bu = n
	bv = W
ag:
	s = bs
	au = bt
	av = bu
	aw = bv
e:
	cR = m.G1
	if cR == 0 {
		goto ah
	}
f:
	cT = m.G1
	if cT == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 28
	bA = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = bB
	B = bH
	o = bC
	Y = bD
	C = bE
	D = bF
	Z = bG
	goto i
a:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = z
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = y
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 28
	m.StepsLeft = c
	return 0
j:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	l = bO
	goto k
l:
	E = Y
	goto m
n:
	if E != 0 {
		ac = E
		ad = C
		ae = D
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ax != 0 {
		ac = ax
		ad = C
		ae = D
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+32))
	az = *(*int32)(unsafe.Add(a, uint32(b)+36))
	F = az
	G = base.B2i32(uint32(az+5) < uint32(ay))
	aa = ay
	goto o
p:
	aA = bR
	goto q
r:
	bS = m.G1
	aB = 0
	if base.B2i32(bS == aB)|base.B2i32(l == aB) != 0 {
		goto aj
	}
	ab = F
ak:
	bV = m.G1
	if bV != 0 {
		goto al
	}
	if ab == 0 {
		goto am
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aC = bW
an:
	H = aC
	goto s
aj:
	m.StepsLeft = c - 1
	bT = Fn1222(m, b)
	a = m.M
	c = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		t = B
		u = o
		v = F
		w = G
		x = aa
		y = Z
		z = 0
		goto a
	}
	ab = bT
	goto ak
al:
	aC = ab
	goto an
am:
	m.StepsLeft = c
	return 0
t:
	aD = 1
	aE = H + aD
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE
	bY = 32
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bY)
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	aF = bZ + aD
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aF
	aG = aF
	aH = aE
	goto u
v:
	af = ac
	goto w
x:
	if af != 0 {
		goto f
	}
	g = B + o
	goto y
A:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	q = base.I32_extend8_s(ag)
	r = ag
	ah = base.B2i32(uint32((ag-48)&255) < 10)
	goto B
C:
	if ah != 0 {
		goto g
	}
	if uint32((r&223-65)&255) < 26 {
		goto g
	}
	aL = r - 36
	switch aL {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 22, 23, 25, 27, 28, 55, 57, 59, 90:
	default:
		am = q
		h = r
		an = aL
		goto J
	}
g:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	I = base.B2i32(uint32(b4+5) < uint32(aM))
	ai = aM
	goto D
E:
	aN = b5
	goto F
G:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(l == 1) != 0 {
		goto ao
	}
	aj = q
ap:
	b9 = m.G1
	if b9 != 0 {
		goto aq
	}
	if aj == 0 {
		goto ar
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aP = ca
as:
	e = aP
	goto H
ao:
	m.StepsLeft = c - 1
	b7 = Fn1222(m, b)
	a = m.M
	c = m.StepsLeft
	aO = 1
	b8 = m.G1
	if b8 == aO {
		t = d
		u = q
		v = I
		w = ai
		x = p
		y = g
		z = aO
		goto a
	}
	aj = b7
	goto ap
aq:
	aP = aj
	goto as
ar:
	m.StepsLeft = c
	return 0
I:
	if 0 <= base.I32_extend8_s(e) {
		K = e
		L = d + 1
		goto b
	}
	J = e & 255
	if J&224 == 192 {
		goto at
	}
	aR = base.B2i32(J&240 != 224)
	if aR == 0 {
		goto au
	}
	cf = base.B2i32(J&248 != 240)
	if J&248 != 240 {
		aZ = d
		a0 = cf
		a1 = aR
		goto av
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aV + ak
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(e)
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW + ak
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(cg)
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX + ak
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(ch)
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	K = ci
	L = d + 4
b:
	al = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aY = al + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aY
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(K)
	aZ = L
	a0 = al
	a1 = aY
av:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cj + 1
	s = aZ
	au = a0
	av = a1
	aw = p
	goto e
at:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ + 1
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(e)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	K = cc
	L = d + 2
	goto b
au:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aT = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS + aT
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(e)
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU + aT
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(cd)
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	K = ce
	L = d + 3
	goto b
K:
	a2 = 0
	a3 = base.B2i32(am < a2)
	if a3 == a2 {
		N = a3
		O = 1
		goto c
	}
	a4 = base.B2i32(h&224 != 192)
	if a4 == 0 {
		N = a4
		O = 2
		goto c
	}
	a5 = base.B2i32(h&240 != 224)
	if a5 == 0 {
		N = a5
		O = 3
		goto c
	}
	cl = base.B2i32(h&248 != 240)
	if h&248 != 240 {
		s = d
		au = h
		av = an
		aw = p
		goto e
	}
	N = cl
	O = 4
c:
	a6 = N
	a7 = O
	goto L
N:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+36))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	P = bb
	j = co
	Q = base.B2i32(uint32(bb+5) < uint32(cn))
	goto O
P:
	bc = cp
	goto Q
R:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(l == 2) != 0 {
		goto aw
	}
	ao = P
ax:
	ct = m.G1
	if ct != 0 {
		goto ay
	}
	if ao == 0 {
		goto az
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bd = cu
aA:
	R = bd
	goto S
aw:
	m.StepsLeft = c - 1
	cr = Fn1222(m, b)
	a = m.M
	c = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		t = i
		u = P
		v = j
		w = n
		x = Q
		y = g
		z = 2
		goto a
	}
	ao = cr
	goto ax
ay:
	bd = ao
	goto aA
az:
	m.StepsLeft = c
	return 0
T:
	be = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + be
	cw = 37
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(cw)
	cx = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cx + be
	cy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+36))
	S = bf
	T = base.B2i32(uint32(bf+5) < uint32(cy))
	goto U
V:
	bg = cz
	goto W
X:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(l == 3) != 0 {
		goto aB
	}
	ap = S
aC:
	cD = m.G1
	if cD != 0 {
		goto aD
	}
	if ap == 0 {
		goto aE
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bh = cE
aF:
	U = bh
	goto Y
aB:
	m.StepsLeft = c - 1
	cB = Fn1222(m, b)
	a = m.M
	c = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		t = i
		u = S
		v = j
		w = n
		x = T
		y = g
		z = 3
		goto a
	}
	ap = cB
	goto aC
aD:
	bh = ap
	goto aF
aE:
	m.StepsLeft = c
	return 0
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 1
	bi = j & 255
	if uint32(bi) < 160 {
		goto aG
	}
	bj = 55
aH:
	cG = bj + int32(uint32(bi)>>4)
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(cG)
	cH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cH + 1
	cI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	V = bk
	W = base.B2i32(uint32(bk+5) < uint32(cI))
	goto aa
aG:
	bj = 48
	goto aH
ab:
	bl = cJ
	goto ac
ad:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(l == 4) != 0 {
		goto aI
	}
	aq = V
aJ:
	cN = m.G1
	if cN != 0 {
		goto aK
	}
	if aq == 0 {
		goto aL
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bm = cO
aM:
	ar = bm
	goto ae
aI:
	m.StepsLeft = c - 1
	cL = Fn1222(m, b)
	a = m.M
	c = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		t = i
		u = V
		v = j
		w = n
		x = W
		y = g
		z = 4
		goto a
	}
	aq = cL
	goto aJ
aK:
	bm = aq
	goto aM
aL:
	m.StepsLeft = c
	return 0
af:
	bn = 1
	bo = i + bn
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + bn
	bp = j & 15
	if uint32(bp) < 10 {
		goto aN
	}
	X = 55
aO:
	as = bp + X
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(as)
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bq = 1
	br = cQ + bq
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = br
	at = n - bq
	if at != 0 {
		i = bo
		a8 = br
		a9 = as
		n = at
		ba = X
		goto M
	}
	bs = bo
	bt = as
	bu = at
	bv = X
	goto ag
aN:
	X = 48
	goto aO
ah:
	cS = base.B2i32(s != g)
	if s != g {
		d = s
		aI = cS
		aJ = au
		aK = av
		p = aw
		goto z
	}
	goto f
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = 0
	m.StepsLeft = c
	return 1
}
func Fn726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, eK, eL, eM, eN, eO, A, eP, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var eY, c, i, e, j, f, cy, af, cz, ag, ah, eZ, e0, e1, e2, e3 int32
	var e4, e5, l, e6, e7, aW, aX, z, e8, cA, cB, e9, cC, cD, by, aY int32
	var aZ, fa, ai, cE, bz, bA, bB, fb, cF, fc, fd, cG, cH, fe, cI, cJ int32
	var ff, cK, fg, h, y, aj, Q, fh, cL, cM, bC, fi, cN, fj, fk, fl int32
	var fm, fn, bD, fo, fp, fq, U, bE, bF, fr, fs, ft, fu, fv, fw, fx int32
	var bG, fy, fz, fA, cO, cP, bH, cQ, cR, bI, fB, cS, fC, fD, bJ, fE int32
	var fF, bK, fG, fH, cT, fI, cU, fJ, cV, cW, fK, fL, fM, fN, fO, fP int32
	var bL, fQ, fR, fS, cX, cY, fT, a0, fU, cZ, c0, O, fV, ak, n, fW int32
	var c1, c2, bM, fX, c3, fY, fZ, f0, f1, f2, bN, f3, f4, f5, V, bO int32
	var bP, f6, f7, f8, f9, ga, gb, gc, bQ, gd, ge, gf, c4, c5, bR, c6 int32
	var c7, bS, gg, c8, gh, gi, bT, gj, gk, bU, gl, gm, c9, gn, da, gp int32
	var db, dc, gq, gr, gs, gt, gu, gv, bV, gw, gx, gy, dd, gz, a1, gA int32
	var de, al, gB, df, am, a2, gC, a3, gD, a4, gE, gF, gG, gH, gI, bW int32
	var gJ, gK, gL, an, dg, dh, gM, gN, gO, gP, gQ, gR, gS, ao, gT, gU int32
	var di, dj, R, dk, ap, gV, gW, gX, dl, gY, gZ, bX, g0, a5, g1, aq int32
	var g2, g3, dm, g4, a6, g5, dn, g6, a7, g7, g8, g9, bY, ha, bZ, hb int32
	var hc, hd, a8, a9, ba, he, hf, hg, hh, hi, hj, b0, hk, hl, hm, do int32
	var hn, dp, d, P, ho, bb, hp, bc, hq, hr, hs, ht, hu, b1, hv, hw int32
	var hx, ar, dq, dr, hy, hz, hA, hB, hC, hD, hE, as, hF, hG, ds, dt int32
	var S, du, at, hH, hI, hJ, dv, hK, hL, b2, hM, bd, hN, au, hO, hP int32
	var dw, hQ, be, hR, dx, hS, bf, hT, hU, hV, b3, hW, b4, hX, hY, hZ int32
	var bg, bh, bi, h0, h1, h2, h3, h4, h5, b5, h6, h7, h8, dy, h9, dz int32
	var dA, g, ia, dB, av, bj, ib, ic, id, ie, dC, T, ig, k, ih, ii int32
	var ij, ik, il, im, in, io, dD, ip, dE, iq, bk, ir, bl, is, dF, bm int32
	var it, b6, W, dG, dH, dI, dJ, b7, dK, dL, dM, b8, dN, dO, iu, aw int32
	var b9, ca, B, dP, C, iv, dQ, iw, cb, dR, dS, I, dT, J, ax, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, d2, ix, d3, d4, X, Y, D, cc, iy int32
	var cd, bn, bo, iz, bp, iA, bq, iB, d5, br, iC, ce, Z, d6, d7, d8 int32
	var d9, cf, ea, eb, ec, cg, ed, ee, iD, ay, ch, ci, E, ef, F, iE int32
	var eg, iF, cj, eh, ei, K, ej, L, az, ek, el, em, en, eo, ep, eq int32
	var er, es, iG, et, eu, aa, ab, G, ck, iH, cl, bs, ev, iI, ew, ex int32
	var iJ, iK, iL, iM, iN, iO, iP, ey, iQ, iR, iS, iT, iU, iV, iW, ez int32
	var iX, iY, ac, cm, iZ, eA, i0, i1, i2, i3, i4, i5, i6, i7, eB, i8 int32
	var i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, cn, jk, bt, jl, bu int32
	var jm, jn, jo, bv, jp, aA, aB, aC, aD, aE, aF, aG, aH, jq, jr, js int32
	var ad, aI, aJ, aK, aL, aM, aN, aO, jt, ju, jv, aP, ae, aQ, aR, aS int32
	var aT, aU, aV, jw, jx, jy, co, cp, cq, cr, cs, ct, cu, cv, jz, jA int32
	var bw, jB, jC, jD, eC, eD, eE, eF, eG, cw, eH, eI, eJ, jE, jF, jG int32
	var cx, jH, jI, jJ, o, p, q, r, s, t, u, v, w, x, jK, jL int32
	var jM, jN, jO, jP, H, jQ, jR, jS int32
	var bx int64
	_, _, _, _, _ = iv, iw, iE, iF, i0
	N = 0
	eK = m.G1
	if eK == 2 {
		goto H
	}
	c = l0
	i = l1
	e = l2
	j = l3
	f = l4
	cy = N
	af = N
	cz = N
	ag = N
	ah = N
I:
	eZ = m.G1
	if eZ == 2 {
		goto J
	}
	l = N
K:
	e6 = m.G1
	if e6 == 0 {
		goto L
	}
	aX = cy
	z = cz
M:
	e8 = m.G1
	if e8 == 0 {
		goto N
	}
	by = aX
	aY = af
	aZ = ag
O:
	fa = m.G1
	if fa == 0 {
		goto P
	}
	bA = by
	bB = ah
Q:
	fb = m.G1
	cF = 0
	if base.B2i32(fb == cF)|base.B2i32(l == cF) != 0 {
		goto R
	}
S:
	fd = m.G1
	if fd == 0 {
		goto T
	}
	cG = bA
	cH = bB
U:
	fe = m.G1
	if fe == 0 {
		goto V
	}
	h = cG
	y = aY
	aj = aZ
	Q = cH
W:
	fh = m.G1
	if fh == 0 {
		goto X
	}
	bC = aj
Y:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(l == 1) != 0 {
		goto Z
	}
	a0 = i
aa:
	fU = m.G1
	if fU == 0 {
		goto ab
	}
	cZ = bC
ac:
	c0 = a0
	O = cZ
ad:
	fV = m.G1
	if fV == 0 {
		goto ae
	}
	ak = c0
	n = Q
af:
	fW = m.G1
	if fW == 0 {
		goto ag
	}
	bM = ak
ah:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(l == 2) != 0 {
		goto ai
	}
	a1 = bM
aj:
	gA = m.G1
	if gA == 0 {
		goto ak
	}
	de = a1
al:
	al = de
am:
	gB = m.G1
	if gB == 0 {
		goto an
	}
	am = e
	a2 = y
ao:
	gC = m.G1
	if gC == 0 {
		goto ap
	}
	a3 = O
aq:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(l == 3) != 0 {
		goto ar
	}
	dp = a2
as:
	d = dp
	P = a3
at:
	ho = m.G1
	if ho == 0 {
		goto au
	}
	bb = al
av:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(l == 4) != 0 {
		goto aw
	}
	dz = am
ax:
	dA = bb
	g = dz
ay:
	ia = m.G1
	if ia == 0 {
		goto az
	}
	av = dA
	bj = j
aA:
	ib = m.G1
	if ib|bj != 0 {
		goto aB
	}
	T = f >> 1
aC:
	ig = m.G1
	if ig != 0 {
		goto aD
	}
	k = z + 16
aE:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(l == 6) != 0 {
		goto aF
	}
	bt = av
aG:
	jl = m.G1
	if jl == 0 {
		goto aH
	}
	bu = bt
aI:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(l == 7) != 0 {
		goto aJ
	}
	bv = bu
aK:
	jp = m.G1
	if jp == 0 {
		goto aL
	}
	aA = bv
	aB = g
	aC = k
	aD = T
	aE = h
	aF = d
	aG = P
	aH = n
m:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(l == 8) != 0 {
		goto aM
	}
aN:
	js = m.G1
	if js == 0 {
		goto aO
	}
	ad = aA
	aI = aB
	aJ = aC
	aK = aD
	aL = aE
	aM = aF
	aN = aG
	aO = aH
n:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(l == 9) != 0 {
		goto aP
	}
aQ:
	jv = m.G1
	if jv == 0 {
		goto aR
	}
	aP = ad
	ae = aI
	aQ = aJ
	aR = aK
	aS = aL
	aT = aM
	aU = aN
	aV = aO
o:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(l == 10) != 0 {
		goto aS
	}
aT:
	jy = m.G1
	if jy == 0 {
		goto aU
	}
	co = aP
	cp = ae
	cq = aQ
	cr = aR
	cs = aS
	ct = aT
	cu = aU
	cv = aV
aV:
	jz = m.G1
	if jz == 0 {
		goto aW
	}
	bw = c
aX:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(l == 11) != 0 {
		goto aY
	}
aZ:
	jD = m.G1
	if jD == 0 {
		goto a0
	}
	eC = bw
	eD = co
	eE = cp
	eF = cq
	eG = cr
	cw = cs
	eH = ct
	eI = cu
	eJ = cv
a1:
	jE = m.G1
	if jE == 0 {
		goto a2
	}
	cx = eC
a3:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(l == 12) != 0 {
		goto a4
	}
a5:
	jJ = m.G1
	if jJ == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 40
	eO = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(A)))
	eQ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(A)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(A)+20))
	eU = *(*int32)(unsafe.Add(a, uint32(A)+24))
	eV = *(*int32)(unsafe.Add(a, uint32(A)+28))
	eW = *(*int32)(unsafe.Add(a, uint32(A)+32))
	eX = *(*int32)(unsafe.Add(a, uint32(A)+36))
	eY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = eP
	i = eY
	e = eQ
	j = eR
	f = eS
	cy = eT
	af = eW
	cz = eU
	ag = eV
	ah = eX
	goto I
a:
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = x
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + 4
	jP = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(H))) = o
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = w
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + 40
	m.StepsLeft = b
	return 0
J:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	l = e5
	goto K
L:
	e7 = m.G0
	aW = e7 - 80
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(aW)+76)) = i
	aX = base.B2i32(c == 0)
	z = aW
	goto M
N:
	if aX != 0 {
		aA = i
		aB = e
		aC = j
		aD = f
		aE = aX
		aF = af
		aG = ag
		aH = ah
		goto m
	}
	cA = c & 3
	if cA != 0 {
		aA = i
		aB = e
		aC = j
		aD = f
		aE = cA
		aF = af
		aG = ag
		aH = ah
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	e9 = base.B2i32(cB&31 != 12)
	if cB&31 != 12 {
		aA = i
		aB = e
		aC = j
		aD = f
		aE = e9
		aF = af
		aG = ag
		aH = ah
		goto m
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cD = cC & -2
	by = cD
	aY = cC
	aZ = cD
	goto O
P:
	ai = by
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = base.B2i32(ai == 17217080)
	if ai == 17217080 {
		cG = ai
		cH = cE
		goto U
	}
	bz = *(*int32)(unsafe.Add(a, uint32(ai)+52))
	if bz != 0 {
		ai = bz
		goto a7
	}
	bA = bz
	bB = cE
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4013(m, aZ, 17217080)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		o = c
		p = i
		q = e
		r = j
		s = f
		t = bA
		u = aY
		v = aZ
		w = bB
		x = 0
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cI = c + 20
	cJ = 1
	if aY&cJ == 0 {
		goto a8
	}
	cK = cI
a9:
	fg = *(*int32)(unsafe.Add(a, _consts[13]))
	h = cK
	y = fg
	aj = cJ
	Q = base.B2i32(i == 2)
	goto W
a8:
	ff = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = ff
	goto a9
X:
	if Q != 0 {
		c0 = i
		O = aj
		goto ad
	}
	if i == 0 {
		ad = i
		aI = e
		aJ = j
		aK = f
		aL = h
		aM = y
		aN = aj
		aO = Q
		goto n
	}
	if i&3 != 0 {
		ad = i
		aI = e
		aJ = j
		aK = f
		aL = h
		aM = y
		aN = aj
		aO = Q
		goto n
	}
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	cM = base.B2i32(cL&31 != 5)
	if cL&31 != 5 {
		ad = i
		aI = e
		aJ = j
		aK = f
		aL = h
		aM = y
		aN = cM
		aO = Q
		goto n
	}
	bC = cM
	goto Y
Z:
	cN = 0
	fj = m.G1
	if fj == 2 {
		goto ba
	}
	U = i
	bE = y
	bF = cN
bb:
	fr = m.G1
	if fr == 2 {
		goto bc
	}
	bG = cN
bd:
	fy = m.G1
	fz = m.G1
	if fz != 0 {
		goto be
	}
	fA = *(*int32)(unsafe.Add(a, uint32(U)))
	cO = 127
	cP = int32(uint32(fA)>>22) & cO
	bH = cP
	cQ = base.B2i32(cP != cO)
bf:
	if cQ != 0 {
		goto bg
	}
	cR = 1
bh:
	bI = 0
	fB = m.G1
	if base.B2i32(fB == bI)|base.B2i32(bG == bI) != 0 {
		goto bi
	}
	cS = bI
bj:
	if cS != 0 {
		goto bk
	}
	bJ = bH
bl:
	fE = m.G1
	if fE == 0 {
		goto bm
	}
	bK = bJ
bn:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(bG == 1) != 0 {
		goto bo
	}
	cU = U
bp:
	fJ = m.G1
	if fJ == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cY = 1
	fT = m.G1
	if fT == cY {
		o = c
		p = i
		q = e
		r = j
		s = f
		t = h
		u = y
		v = bC
		w = Q
		x = cY
		goto a
	}
	a0 = cX
	goto aa
ba:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 12
	fn = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = *(*int32)(unsafe.Add(a, uint32(bD)))
	fp = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	U = fo
	bE = fq
	bF = fp
	goto bb
t:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = cW
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = U
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = cV
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 12
	cX = 0
	goto s
bc:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	bG = fx
	goto bd
be:
	bH = bF
	cQ = bF
	goto bf
bg:
	cR = fy
	goto bh
bi:
	cS = cR
	goto bj
bk:
	m.StepsLeft = b - 1
	fC = Fn3562(m, U)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		cV = bH
		cW = 0
		goto t
	}
	bJ = fC
	goto bl
bm:
	m.StepsLeft = b - 1
	fF = Fn3569(m, bJ)
	a = m.M
	b = m.StepsLeft
	bK = fF
	goto bn
bo:
	m.StepsLeft = b - 1
	fH = Fn7550(m, U, bK, bE, 0, 2)
	a = m.M
	b = m.StepsLeft
	cT = 1
	fI = m.G1
	if fI == cT {
		cV = bK
		cW = cT
		goto t
	}
	cU = fH
	goto bp
bq:
	cX = cU
	goto s
ab:
	*(*int32)(unsafe.Add(a, uint32(z)+76)) = a0
	cZ = base.B2i32(a0 == 2)
	goto ac
ae:
	ak = 1
	n = base.B2i32(e == 2)
	goto af
ag:
	if n != 0 {
		al = ak
		goto am
	}
	if e == 0 {
		aP = ak
		ae = e
		aQ = j
		aR = f
		aS = h
		aT = y
		aU = O
		aV = n
		goto o
	}
	if e&3 != 0 {
		aP = ak
		ae = e
		aQ = j
		aR = f
		aS = h
		aT = y
		aU = O
		aV = n
		goto o
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(e)))
	c2 = base.B2i32(c1&31 != 5)
	if c1&31 != 5 {
		aP = c2
		ae = e
		aQ = j
		aR = f
		aS = h
		aT = y
		aU = O
		aV = n
		goto o
	}
	bM = c2
	goto ah
ai:
	c3 = 0
	fY = m.G1
	if fY == 2 {
		goto br
	}
	V = e
	bO = y
	bP = c3
bs:
	f6 = m.G1
	if f6 == 2 {
		goto bt
	}
	bQ = c3
bu:
	gd = m.G1
	ge = m.G1
	if ge != 0 {
		goto bv
	}
	gf = *(*int32)(unsafe.Add(a, uint32(V)))
	c4 = 127
	c5 = int32(uint32(gf)>>22) & c4
	bR = c5
	c6 = base.B2i32(c5 != c4)
bw:
	if c6 != 0 {
		goto bx
	}
	c7 = 1
by:
	bS = 0
	gg = m.G1
	if base.B2i32(gg == bS)|base.B2i32(bQ == bS) != 0 {
		goto bz
	}
	c8 = bS
bA:
	if c8 != 0 {
		goto bB
	}
	bT = bR
bC:
	gj = m.G1
	if gj == 0 {
		goto bD
	}
	bU = bT
bE:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(bQ == 1) != 0 {
		goto bF
	}
	da = V
bG:
	gp = m.G1
	if gp == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	gz = m.G1
	if gz == 1 {
		o = c
		p = bM
		q = e
		r = j
		s = f
		t = h
		u = y
		v = O
		w = n
		x = 2
		goto a
	}
	a1 = dd
	goto aj
br:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 12
	f2 = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(bN)))
	f4 = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	V = f3
	bO = f5
	bP = f4
	goto bs
v:
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = dc
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 4
	gv = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = V
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = db
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 12
	dd = 0
	goto u
bt:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	bQ = gc
	goto bu
bv:
	bR = bP
	c6 = bP
	goto bw
bx:
	c7 = gd
	goto by
bz:
	c8 = c7
	goto bA
bB:
	m.StepsLeft = b - 1
	gh = Fn3562(m, V)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		db = bR
		dc = 0
		goto v
	}
	bT = gh
	goto bC
bD:
	m.StepsLeft = b - 1
	gk = Fn3569(m, bT)
	a = m.M
	b = m.StepsLeft
	bU = gk
	goto bE
bF:
	m.StepsLeft = b - 1
	gm = Fn7550(m, V, bU, bO, 0, 2)
	a = m.M
	b = m.StepsLeft
	c9 = 1
	gn = m.G1
	if gn == c9 {
		db = bU
		dc = c9
		goto v
	}
	da = gm
	goto bG
bH:
	dd = da
	goto u
ak:
	*(*int32)(unsafe.Add(a, uint32(z)+72)) = a1
	de = base.B2i32(a1 == 2)
	goto al
an:
	df = 0
	am = df
	a2 = df
	goto ao
ap:
	if O != 0 {
		d = a2
		P = O
		goto at
	}
	a3 = z + 76
	goto aq
ar:
	a4 = 0
	gE = m.G1
	if gE == 2 {
		goto bI
	}
	an = a3
	dg = a4
	dh = a4
bJ:
	gM = m.G1
	if gM == 2 {
		goto bK
	}
	ao = a4
bL:
	gT = m.G1
	if gT == 0 {
		goto bM
	}
	R = dg
	dk = a4
	ap = dh
bN:
	gV = m.G1
	if gV == 0 {
		goto bO
	}
bP:
	gX = m.G1
	dl = 0
	if base.B2i32(gX == dl)|base.B2i32(ao == dl) != 0 {
		goto bQ
	}
	bX = R
bR:
	g0 = m.G1
	if g0 == 0 {
		goto bS
	}
bT:
	a5 = bX
bU:
	g1 = m.G1
	if g1 != 0 {
		goto bV
	}
	aq = ap + 12
bW:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(ao == 1) != 0 {
		goto bX
	}
	a6 = a5
bY:
	g5 = m.G1
	if g5 == 0 {
		goto bZ
	}
	a7 = a6
b0:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(ao == 2) != 0 {
		goto b1
	}
b2:
	g9 = m.G1
	if g9 == 0 {
		goto b3
	}
	bY = a7
b4:
	ha = m.G1
	if ha == 0 {
		goto b5
	}
	bZ = bY
b6:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(ao == 3) != 0 {
		goto b7
	}
b8:
	hd = m.G1
	if hd == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	hn = m.G1
	if hn == 1 {
		o = c
		p = al
		q = am
		r = j
		s = f
		t = h
		u = a2
		v = a3
		w = n
		x = 3
		goto a
	}
	dp = do
	goto as
bI:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 12
	gI = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(bW)))
	gK = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	an = gJ
	dg = gK
	dh = gL
	goto bJ
f:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = ba
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = a8
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = ap
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 12
	do = 0
	goto w
bK:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	ao = gS
	goto bL
bM:
	gU = m.G0
	di = gU - 16
	m.G0 = di
	dj = *(*int32)(unsafe.Add(a, uint32(an)))
	R = dj
	dk = base.B2i32(dj == 0)
	ap = di
	goto bN
bO:
	if dk != 0 {
		goto x
	}
	if R&3 != 0 {
		goto x
	}
	gW = *(*int32)(unsafe.Add(a, uint32(R)))
	if gW&31 == 5 {
		a5 = R
		goto bU
	}
x:
	goto bP
bQ:
	m.StepsLeft = b - 1
	gY = Fn6088(m, R, 5, 16860564, 3377)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		a8 = an
		a9 = R
		ba = 0
		goto f
	}
	bX = gY
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(an))) = bX
	goto bT
bV:
	aq = an
	goto bW
bX:
	m.StepsLeft = b - 1
	g3 = Fn7608(m, a5, aq)
	a = m.M
	b = m.StepsLeft
	dm = 1
	g4 = m.G1
	if g4 == dm {
		a8 = aq
		a9 = a5
		ba = dm
		goto f
	}
	a6 = g3
	goto bY
bZ:
	if a6 != 0 {
		bY = a6
		goto b4
	}
	dn = *(*int32)(unsafe.Add(a, _consts[4]))
	g6 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if g6 != 0 {
		bZ = dn
		goto b6
	}
	a7 = dn
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn3987(m, a7, 16867822, 0)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		a8 = aq
		a9 = a7
		ba = 2
		goto f
	}
	goto b2
b3:
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	m.G0 = ap + 16
	do = bY
	goto w
b7:
	m.StepsLeft = b - 1
	Fn3987(m, bZ, 16831799, 0)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		a8 = aq
		a9 = bZ
		ba = 3
		goto f
	}
	goto b8
b9:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	if al != 0 {
		dA = al
		g = am
		goto ay
	}
	bb = z + 72
	goto av
aw:
	bc = 0
	hq = m.G1
	if hq == 2 {
		goto ca
	}
	ar = bb
	dq = bc
	dr = bc
cb:
	hy = m.G1
	if hy == 2 {
		goto cc
	}
	as = bc
cd:
	hF = m.G1
	if hF == 0 {
		goto ce
	}
	S = dq
	du = bc
	at = dr
cf:
	hH = m.G1
	if hH == 0 {
		goto cg
	}
ch:
	hJ = m.G1
	dv = 0
	if base.B2i32(hJ == dv)|base.B2i32(as == dv) != 0 {
		goto ci
	}
	b2 = S
cj:
	hM = m.G1
	if hM == 0 {
		goto ck
	}
cl:
	bd = b2
cm:
	hN = m.G1
	if hN != 0 {
		goto cn
	}
	au = at + 12
co:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(as == 1) != 0 {
		goto cp
	}
	be = bd
cq:
	hR = m.G1
	if hR == 0 {
		goto cr
	}
	bf = be
cs:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(as == 2) != 0 {
		goto ct
	}
cu:
	hV = m.G1
	if hV == 0 {
		goto cv
	}
	b3 = bf
cw:
	hW = m.G1
	if hW == 0 {
		goto cx
	}
	b4 = b3
cy:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(as == 3) != 0 {
		goto cz
	}
cA:
	hZ = m.G1
	if hZ == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	h9 = m.G1
	if h9 == 1 {
		o = c
		p = bb
		q = am
		r = j
		s = f
		t = h
		u = d
		v = P
		w = n
		x = 4
		goto a
	}
	dz = dy
	goto ax
ca:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 12
	hu = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(b1)))
	hw = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	ar = hv
	dq = hw
	dr = hx
	goto cb
g:
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = bi
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 4
	h5 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = bg
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = at
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 12
	dy = 0
	goto y
cc:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	as = hE
	goto cd
ce:
	hG = m.G0
	ds = hG - 16
	m.G0 = ds
	dt = *(*int32)(unsafe.Add(a, uint32(ar)))
	S = dt
	du = base.B2i32(dt == 0)
	at = ds
	goto cf
cg:
	if du != 0 {
		goto z
	}
	if S&3 != 0 {
		goto z
	}
	hI = *(*int32)(unsafe.Add(a, uint32(S)))
	if hI&31 == 5 {
		bd = S
		goto cm
	}
z:
	goto ch
ci:
	m.StepsLeft = b - 1
	hK = Fn6088(m, S, 5, 16860564, 3377)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		bg = ar
		bh = S
		bi = 0
		goto g
	}
	b2 = hK
	goto cj
ck:
	*(*int32)(unsafe.Add(a, uint32(ar))) = b2
	goto cl
cn:
	au = ar
	goto co
cp:
	m.StepsLeft = b - 1
	hP = Fn7608(m, bd, au)
	a = m.M
	b = m.StepsLeft
	dw = 1
	hQ = m.G1
	if hQ == dw {
		bg = au
		bh = bd
		bi = dw
		goto g
	}
	be = hP
	goto cq
cr:
	if be != 0 {
		b3 = be
		goto cw
	}
	dx = *(*int32)(unsafe.Add(a, _consts[4]))
	hS = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if hS != 0 {
		b4 = dx
		goto cy
	}
	bf = dx
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn3987(m, bf, 16867822, 0)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		bg = au
		bh = bf
		bi = 2
		goto g
	}
	goto cu
cv:
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	m.G0 = at + 16
	dy = b3
	goto y
cz:
	m.StepsLeft = b - 1
	Fn3987(m, b4, 16831799, 0)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		bg = au
		bh = b4
		bi = 3
		goto g
	}
	goto cA
cB:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	dB = 0
	av = base.B2i32(j != dB)
	bj = base.B2i32(f&1 == dB)
	goto aA
aB:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(l == 5) != 0 {
		goto cC
	}
	dC = f
cD:
	T = dC
	goto aC
cC:
	m.StepsLeft = b - 1
	id = Fn5895(m, f)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		o = c
		p = av
		q = g
		r = bj
		s = f
		t = h
		u = d
		v = P
		w = n
		x = 5
		goto a
	}
	dC = id
	goto cD
aD:
	k = bj
	goto aE
aF:
	ii = m.G1
	if ii == 2 {
		goto cE
	}
	dD = N
cF:
	ip = m.G1
	if k != 0 {
		goto cG
	}
	dE = 1
cH:
	if dE == 0 {
		goto cI
	}
	iI = m.G1
	ew = 0
	if base.B2i32(iI == ew)|base.B2i32(dD == ew) != 0 {
		goto cJ
	}
cK:
	je = m.G1
	if je == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jk = m.G1
	if jk == 1 {
		o = c
		p = av
		q = g
		r = k
		s = T
		t = h
		u = d
		v = P
		w = n
		x = 6
		goto a
	}
	bt = cn
	goto aG
cM:
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = 0
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 4
	cn = 0
	goto p
cE:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	dD = io
	goto cF
cG:
	dE = ip
	goto cH
cI:
	if d != 0 {
		goto cN
	}
	bo = 0
cO:
	if g != 0 {
		goto cP
	}
	ev = N
cQ:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 0
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = bx
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = bx
	*(*int32)(unsafe.Add(a, uint32(k))) = 9
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = bx
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = bx
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ev
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bo
	cn = 1
	goto p
h:
	cn = 0
	goto p
cN:
	if d&3 == 0 {
		W = d
		goto i
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if iq == 0 {
		goto cR
	}
	bk = d + 1
	if bk&3 == 0 {
		W = bk
		goto i
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if ir == 0 {
		aw = bk
		goto j
	}
	bl = d + 2
	if bl&3 == 0 {
		W = bl
		goto i
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if is == 0 {
		aw = bl
		goto j
	}
	dF = 3
	bm = d + dF
	if bm&dF == 0 {
		W = bm
		goto i
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if it == 0 {
		aw = bm
		goto j
	}
	b6 = d + 4
	if b6&3 != 0 {
		aw = b6
		goto j
	}
	W = b6
i:
	dG = W - 5
	dH = W - 4
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = 4
	dJ = dG + dI
	b7 = dH + dI
	dK = *(*int32)(unsafe.Add(a, uint32(b7)))
	dL = -2139062144
	if (16843008-dK|dK)&dL == dL {
		dG = dJ
		dH = b7
		goto cS
	}
	dM = dJ
	b8 = b7
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = 1
	dO = dM + dN
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if iu != 0 {
		dM = dO
		b8 = b8 + dN
		goto cT
	}
	aw = dO
j:
	b9 = aw - d
cU:
	if b9 != 0 {
		goto cV
	}
cW:
	D = 1
b:
	cc = D
A:
	if cc == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	iy = Fn9834(m, d)
	a = m.M
	b = m.StepsLeft
	cd = iy + 1
	m.StepsLeft = b - 1
	bn = Fn9842(m, cd)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		goto B
	}
	if cd == 0 {
		goto B
	}
	base.MemoryCopy(m, bn, d, cd)
B:
	if bn == 0 {
		goto h
	}
	bo = bn
	goto cO
cR:
	b9 = 0
	goto cU
cV:
	ca = d + b9
	B = d
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	if dP < 0 {
		goto cY
	}
	dU = B + 1
	if uint32(dU) <= uint32(ca) {
		Y = dU
		goto d
	}
	cc = 0
	goto A
d:
	if uint32(Y) < uint32(ca) {
		B = Y
		goto cX
	}
	goto cW
cZ:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if dV&192 != 128 {
		D = J
		goto b
	}
	dW = dT << 6
	if I == 2 {
		X = dW
		goto q
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	if dX&192 != 128 {
		D = J
		goto b
	}
	dY = (dV&63 | dW) << 6
	if I == 3 {
		X = dY
		goto q
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+3)))
	if dZ&192 != 128 {
		D = J
		goto b
	}
	d0 = (dX&63 | dY) << 6
	if I == 4 {
		X = d0
		goto q
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if d1&192 != 128 {
		D = J
		goto b
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+5)))
	if d2&192 != 128 {
		D = J
		goto b
	}
	ix = int32(*(*int8)(unsafe.Add(a, uint32(B)+6)))
	if -65 < ix {
		D = J
		goto b
	}
	d3 = 63
	d4 = 6
	X = (d2&d3 | (d1<<(uint(d4)%32)&4032 | (dZ&d3|d0)<<12)) << (uint(d4) % 32)
q:
	if I != 2 {
		goto C
	}
	if uint32(X) <= 127 {
		goto C
	}
	Y = ax
	goto d
cY:
	C = dP & 255
	if C&224 != 192 {
		goto c0
	}
	I = 2
	dT = C & 31
c1:
	J = 0
	ax = B + I
	if uint32(ca) < uint32(ax) {
		D = J
		goto b
	}
	if 2 <= uint32(I) {
		goto cZ
	}
	Y = ax
	goto d
c0:
	iv = base.B2i32(C&248 == 240)
	if C&248 == 240 {
		goto c2
	}
	dQ = 0
c3:
	iw = base.B2i32(C&240 == 224)
	if C&240 == 224 {
		goto c4
	}
	cb = dQ
c5:
	if C&240 == 224 {
		goto c6
	}
	if C&248 == 240 {
		goto c7
	}
	dR = 0
c8:
	dS = dR
c9:
	if cb != 0 {
		I = cb
		dT = dS
		goto c1
	}
	cc = 0
	goto A
c2:
	dQ = 4
	goto c3
c4:
	cb = 3
	goto c5
c6:
	dS = C & 15
	goto c9
c7:
	dR = C & 7
	goto c8
C:
	if I != 3 {
		goto da
	}
	if !(uint32(X) <= 2047) {
		Y = ax
		goto d
	}
da:
	if I != 4 {
		D = J
		goto b
	}
	if uint32(X) < 65536 {
		D = J
		goto b
	}
	Y = ax
	goto d
D:
	if bo == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn9843(m, bo)
	a = m.M
	b = m.StepsLeft
	goto h
cP:
	if g&3 == 0 {
		Z = g
		goto k
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if iz == 0 {
		goto db
	}
	bp = g + 1
	if bp&3 == 0 {
		Z = bp
		goto k
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if iA == 0 {
		ay = bp
		goto l
	}
	bq = g + 2
	if bq&3 == 0 {
		Z = bq
		goto k
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if iB == 0 {
		ay = bq
		goto l
	}
	d5 = 3
	br = g + d5
	if br&d5 == 0 {
		Z = br
		goto k
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if iC == 0 {
		ay = br
		goto l
	}
	ce = g + 4
	if ce&3 != 0 {
		ay = ce
		goto l
	}
	Z = ce
k:
	d6 = Z - 5
	d7 = Z - 4
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = 4
	d9 = d6 + d8
	cf = d7 + d8
	ea = *(*int32)(unsafe.Add(a, uint32(cf)))
	eb = -2139062144
	if (16843008-ea|ea)&eb == eb {
		d6 = d9
		d7 = cf
		goto dc
	}
	ec = d9
	cg = cf
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = 1
	ee = ec + ed
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if iD != 0 {
		ec = ee
		cg = cg + ed
		goto dd
	}
	ay = ee
l:
	ch = ay - g
de:
	if ch != 0 {
		goto df
	}
dg:
	G = 1
c:
	ck = G
E:
	if ck == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	iH = Fn9834(m, g)
	a = m.M
	b = m.StepsLeft
	cl = iH + 1
	m.StepsLeft = b - 1
	bs = Fn9842(m, cl)
	a = m.M
	b = m.StepsLeft
	if bs == 0 {
		goto F
	}
	if cl == 0 {
		goto F
	}
	base.MemoryCopy(m, bs, g, cl)
F:
	if bs == 0 {
		goto D
	}
	ev = bs
	goto cQ
db:
	ch = 0
	goto de
df:
	ci = g + ch
	E = g
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	if ef < 0 {
		goto di
	}
	ek = E + 1
	if uint32(ek) <= uint32(ci) {
		ab = ek
		goto e
	}
	ck = 0
	goto E
e:
	if uint32(ab) < uint32(ci) {
		E = ab
		goto dh
	}
	goto dg
dj:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if el&192 != 128 {
		G = L
		goto c
	}
	em = ej << 6
	if K == 2 {
		aa = em
		goto r
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	if en&192 != 128 {
		G = L
		goto c
	}
	eo = (el&63 | em) << 6
	if K == 3 {
		aa = eo
		goto r
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	if ep&192 != 128 {
		G = L
		goto c
	}
	eq = (en&63 | eo) << 6
	if K == 4 {
		aa = eq
		goto r
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if er&192 != 128 {
		G = L
		goto c
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(E)+5)))
	if es&192 != 128 {
		G = L
		goto c
	}
	iG = int32(*(*int8)(unsafe.Add(a, uint32(E)+6)))
	if -65 < iG {
		G = L
		goto c
	}
	et = 63
	eu = 6
	aa = (es&et | (er<<(uint(eu)%32)&4032 | (ep&et|eq)<<12)) << (uint(eu) % 32)
r:
	if K != 2 {
		goto G
	}
	if uint32(aa) <= 127 {
		goto G
	}
	ab = az
	goto e
di:
	F = ef & 255
	if F&224 != 192 {
		goto dk
	}
	K = 2
	ej = F & 31
dl:
	L = 0
	az = E + K
	if uint32(ci) < uint32(az) {
		G = L
		goto c
	}
	if 2 <= uint32(K) {
		goto dj
	}
	ab = az
	goto e
dk:
	iE = base.B2i32(F&248 == 240)
	if F&248 == 240 {
		goto dm
	}
	eg = 0
dn:
	iF = base.B2i32(F&240 == 224)
	if F&240 == 224 {
		goto do
	}
	cj = eg
dp:
	if F&240 == 224 {
		goto dq
	}
	if F&248 == 240 {
		goto dr
	}
	eh = 0
ds:
	ei = eh
dt:
	if cj != 0 {
		K = cj
		ej = ei
		goto dl
	}
	ck = 0
	goto E
dm:
	eg = 4
	goto dn
do:
	cj = 3
	goto dp
dq:
	ei = F & 15
	goto dt
dr:
	eh = F & 7
	goto ds
G:
	if K != 3 {
		goto du
	}
	if !(uint32(aa) <= 2047) {
		ab = az
		goto e
	}
du:
	if K != 4 {
		G = L
		goto c
	}
	if uint32(aa) < 65536 {
		G = L
		goto c
	}
	ab = az
	goto e
cJ:
	ex = 0
	iJ = m.G1
	if iJ == 2 {
		goto dv
	}
	ey = ex
dw:
	iQ = m.G1
	if iQ == 2 {
		goto dx
	}
	ez = ex
dy:
	iX = m.G1
	if iX == 0 {
		goto dz
	}
	cm = ey
dA:
	iZ = m.G1
	eA = 0
	if base.B2i32(iZ == eA)|base.B2i32(ez == eA) != 0 {
		goto dB
	}
dC:
	i2 = m.G1
	if i2 == 0 {
		goto dD
	}
dE:
	jd = m.G1
	if jd == 1 {
		goto cM
	}
	goto cK
dv:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 4
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	ey = iP
	goto dw
dF:
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = 0
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	eB = 4
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + eB
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = cm
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + eB
	goto dE
dx:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 4
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	ez = iW
	goto dy
dz:
	iY = m.G0
	ac = iY - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = 938
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = 16864660
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 16908607
	*(*int32)(unsafe.Add(a, uint32(ac))) = 16789877
	cm = ac
	goto dA
dB:
	m.StepsLeft = b - 1
	i0 = Fn9803(m, 18692832, 17010756, cm)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		goto dF
	}
	goto dC
dD:
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	if bt == 0 {
		co = bt
		cp = g
		cq = k
		cr = T
		cs = h
		ct = d
		cu = P
		cv = n
		goto aV
	}
	bu = z + 16
	goto aI
aJ:
	m.StepsLeft = b - 1
	jn = Fn582(m, h, bu)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		o = c
		p = bu
		q = g
		r = k
		s = T
		t = h
		u = d
		v = P
		w = n
		x = 7
		goto a
	}
	bv = jn
	goto aK
aL:
	if bv == 0 {
		eC = c
		eD = bv
		eE = g
		eF = k
		eG = T
		cw = h
		eH = d
		eI = P
		eJ = n
		goto a1
	}
	m.G0 = z + 80
	m.StepsLeft = b
	return c
aM:
	m.StepsLeft = b - 1
	Fn4014(m, c, 16825936)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		o = c
		p = aA
		q = aB
		r = aC
		s = aD
		t = aE
		u = aF
		v = aG
		w = aH
		x = 8
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	m.StepsLeft = b - 1
	Fn3990(m, ad, 5)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		o = c
		p = ad
		q = aI
		r = aJ
		s = aK
		t = aL
		u = aM
		v = aN
		w = aO
		x = 9
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	m.StepsLeft = b - 1
	Fn3990(m, ae, 5)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		o = c
		p = aP
		q = ae
		r = aQ
		s = aR
		t = aS
		u = aT
		v = aU
		w = aV
		x = 10
		goto a
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	jA = *(*int32)(unsafe.Add(a, _consts[14]))
	bw = jA
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn3987(m, bw, 16789548, 0)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		o = bw
		p = co
		q = cp
		r = cq
		s = cr
		t = cs
		u = ct
		v = cu
		w = cv
		x = 11
		goto a
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	jF = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	*(*int32)(unsafe.Add(a, uint32(z))) = jF
	jG = *(*int32)(unsafe.Add(a, _consts[14]))
	cx = jG
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn3987(m, cx, 16819530, z)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		o = cx
		p = eD
		q = eE
		r = eF
		s = eG
		t = cw
		u = eH
		v = eI
		w = eJ
		x = 12
		goto a
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, d6, d7, d8, d9, ea, z, eb, ec, ed, ee, ef, eg, eh, ei, ej int32
	var ek, el, em, L, H, N, Z, b6, aa, b7, ab, ac, ad, ae, af, en int32
	var eo, ep, eq, er, es, et, g, eu, ev, b8, ag, w, ew, ex, ey, ah int32
	var ez, b9, eA, eB, aU, eC, eD, ca, h, d, aV, I, aW, O, cb, P int32
	var E, eE, aX, eF, cc, ai, f, c, e, eG, eH, aY, eI, eJ, aj, Q int32
	var J, eK, eL, cd, eM, aZ, eN, R, eO, eP, t, eQ, ce, eR, eS, eT int32
	var eU, eV, a0, eW, eX, eY, ak, a1, cf, eZ, e0, e1, e2, e3, e4, e5 int32
	var cg, e6, e7, a2, e8, ch, e9, fa, ci, fb, fc, fd, fe, ff, fg, fh int32
	var a3, fi, fj, fk, cj, fl, u, fm, fn, ck, x, v, fo, fp, a4, fq int32
	var fr, fs, ft, fu, a5, fv, fw, fx, K, cl, cm, fy, fz, fA, fB, fC int32
	var fD, fE, a6, fF, fG, fH, al, a7, fI, cn, fJ, fK, S, fL, fM, fN int32
	var co, cp, fO, fP, cq, fQ, cr, cs, fR, ct, cu, fS, fT, fU, fV, fW int32
	var fX, a8, fY, fZ, f0, cv, f1, a9, f2, ba, f3, f4, f5, f6, f7, f8 int32
	var cw, f9, am, ga, gb, gc, gd, ge, gf, gg, cx, gh, gi, cy, bb, gj int32
	var cz, gk, gl, cA, gm, gn, gp, gq, gr, gs, gt, cB, gu, gv, gw, cC int32
	var gx, bc, gy, bd, gz, an, gA, gB, gC, gD, gE, ao, gF, gG, gH, gI int32
	var F, cD, cE, cF, gJ, gK, gL, gM, gN, gO, gP, be, gQ, gR, gS, gT int32
	var ap, bf, bg, gU, cG, gV, gW, T, gX, gY, gZ, cH, cI, g0, g1, cJ int32
	var g2, cK, cL, g3, cM, cN, g4, g5, g6, g7, g8, g9, aq, ha, hb, hc int32
	var cO, hd, bh, he, bi, hf, hg, hh, bj, hi, bk, hj, bl, hk, hl, hm int32
	var hn, ho, bm, hp, hq, hr, bn, cP, cQ, hs, ht, hu, hv, hw, hx, hy int32
	var cR, hz, bo, hA, hB, hC, ar, bp, bq, hD, cS, hE, hF, as, hG, hH int32
	var hI, hJ, hK, hL, hM, hN, br, hO, hP, hQ, bs, hR, bt, hS, bu, hT int32
	var at, hU, hV, hW, hX, hY, au, hZ, h0, h1, h2, U, cT, cU, cV, h3 int32
	var h4, h5, h6, h7, h8, h9, bv, ia, bw, ib, ic, id, av, bx, by, ie int32
	var cW, ig, ih, bz, ii, ij, aw, ik, cX, il, cY, im, cZ, in, c0, c1 int32
	var c2, io, ip, iq, ir, is, it, ax, iu, iv, iw, c3, ix, bA, iy, bB int32
	var iz, iA, iB, iC, iD, iE, iF, iG, bC, iH, iI, iJ, iK, iL, iM, iN int32
	var c4, iO, bD, c5, ay, iP, c6, iQ, iR, c7, iS, iT, iU, iV, iW, iX int32
	var c8, iY, iZ, i0, i1, i2, bE, i3, bF, i4, bG, i5, i6, i7, i8, i9 int32
	var ja, jb, jc, bH, jd, je, jf, jg, jh, ji, jj, c9, jk, jl, az, jm int32
	var da, jn, jo, db, jp, jq, jr, js, jt, ju, dc, jv, jw, jx, jy, jz int32
	var dd, jA, bI, jB, bJ, jC, bK, jD, jE, jF, jG, jH, bL, jI, jJ, jK int32
	var bM, de, df, jL, jM, jN, jO, jP, jQ, jR, bN, jS, bO, jT, jU, jV int32
	var aA, aB, bP, jW, dg, jX, jY, V, jZ, j0, j1, dh, di, j2, j3, dj int32
	var j4, j5, dk, dl, j6, j7, j8, j9, ka, kb, bQ, kc, kd, ke, dm, kf int32
	var bR, kg, G, kh, bS, ki, kj, kk, kl, km, dn, kn, ko, do, dp, kp int32
	var kq, kr, ks, kt, ku, kv, dq, kw, kx, dr, ky, ds, aC, W, kz, kA int32
	var dt, kB, kC, kD, kE, kF, kG, kH, kI, kJ, du, kK, kL, kM, dv, kN int32
	var aD, kO, kP, kQ, kR, bT, bU, kS, bV, kT, kU, kV, kW, kX, bW, kY int32
	var kZ, k0, bX, dw, dx, k1, k2, k3, k4, k5, k6, k7, bY, k8, bZ, k9 int32
	var la, lb, aE, aF, b0, lc, dy, ld, le, X, lf, lg, lh, dz, dA, li int32
	var lj, dB, lk, ll, dC, dD, lm, ln, lo, lp, lq, lr, b1, ls, lt, lu int32
	var dE, lv, dF, C, A, lw, lx, aG, ly, lz, lA, dG, aH, dH, dI, b2 int32
	var b3, b4, lB, lC, lD, aI, aJ, lE, lF, lG, dJ, aK, aL, aM, aN, aO int32
	var aP, aQ, lH, dK, aR, dL, dM, dN, dO, dP, dQ, dR, lI, aS, lJ, lK int32
	var dS, Y, dT, dU, dV, dW, dX, dY, dZ, d0, lL, lM, aT, lN, lO, lP int32
	var y, lQ, d1, lR, lS, i, j, k, l, n, o, p, q, r, s, lT int32
	var lU, lV, lW, lX, lY, B, lZ, l3, l4 int32
	var l5, d2, d3, d4, b5 float64
	var d5, l6, l7 int64
	_, _ = j3, lj
	D = 0
	d6 = m.G1
	if d6 == 2 {
		goto t
	}
	L = l0
	H = l1
	N = l2
	Z = D
	b6 = D
	aa = D
	b7 = D
	ab = D
	ac = D
	ad = D
	ae = D
	af = D
u:
	en = m.G1
	if en == 2 {
		goto v
	}
	g = D
w:
	eu = m.G1
	if eu == 0 {
		goto x
	}
	ag = b6
	w = b7
y:
	ew = m.G1
	if ew == 0 {
		goto z
	}
	ah = ag
A:
	ez = m.G1
	b9 = 0
	if base.B2i32(ez == b9)|base.B2i32(g == b9) != 0 {
		goto B
	}
	aU = ah
C:
	eC = m.G1
	if eC == 0 {
		goto D
	}
	ca = aU
	h = af
E:
	d = L
	aV = Z
	I = ca
	aW = aa
	O = ab
	cb = ac
	P = ad
	E = ae
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = m.G1
	if eE == 0 {
		goto G
	}
	ai = aV
	f = I
	c = aW
	e = cb
H:
	eG = m.G1
	if eG == 0 {
		goto I
	}
	aj = ai
	Q = O
	J = P
J:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(g == 1) != 0 {
		goto K
	}
	aZ = aj
L:
	eN = m.G1
	if eN != 0 {
		goto M
	}
	R = base.B2i32(aZ == 0)
N:
	eO = m.G1
	if eO == 0 {
		goto O
	}
	t = Q
P:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(g == 2) != 0 {
		goto Q
	}
	u = J
R:
	fm = m.G1
	if fm == 0 {
		goto S
	}
	x = R
	v = E
T:
	fo = m.G1
	if fo == 0 {
		goto U
	}
V:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(g == 3) != 0 {
		goto W
	}
	a9 = x
X:
	f2 = m.G1
	if f2 == 0 {
		C = d
		A = a9
		goto b
	}
	ba = a9
Y:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(g == 4) != 0 {
		goto Z
	}
	bc = ba
aa:
	gy = m.G1
	if gy == 0 {
		C = d
		A = bc
		goto b
	}
	bd = bc
ab:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(g == 5) != 0 {
		goto ac
	}
	bh = bd
ad:
	he = m.G1
	if he == 0 {
		C = d
		A = bh
		goto b
	}
	bi = bh
ae:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(g == 6) != 0 {
		goto af
	}
	bj = bi
ag:
	hi = m.G1
	if hi == 0 {
		C = d
		A = bj
		goto b
	}
	bk = bj
ah:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(g == 7) != 0 {
		goto ai
	}
	bt = bk
aj:
	hS = m.G1
	if hS == 0 {
		C = d
		A = bt
		goto b
	}
	bu = bt
ak:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(g == 8) != 0 {
		goto al
	}
	bA = bu
am:
	iy = m.G1
	if iy == 0 {
		C = d
		A = bA
		goto b
	}
	bB = bA
an:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(g == 9) != 0 {
		goto ao
	}
	bF = bB
ap:
	i4 = m.G1
	if i4 == 0 {
		C = d
		A = bF
		goto b
	}
	bG = bF
aq:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(g == 10) != 0 {
		goto ar
	}
	bI = bG
as:
	jB = m.G1
	if jB == 0 {
		C = d
		A = bI
		goto b
	}
	bJ = bI
at:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(g == 11) != 0 {
		goto au
	}
	bR = bJ
av:
	kg = m.G1
	if kg == 0 {
		C = d
		A = bR
		goto b
	}
	G = bR
aw:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(g == 12) != 0 {
		goto ax
	}
	aD = d
ay:
	kO = m.G1
	if kO == 0 {
		goto az
	}
aA:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(g == 13) != 0 {
		goto aB
	}
aC:
	kR = m.G1
	if kR == 0 {
		goto aD
	}
	bT = aD
	bU = G
aE:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(g == 14) != 0 {
		goto aF
	}
	dF = bU
aG:
	C = bT
	A = dF
b:
	lw = m.G1
	if lw == 0 {
		goto aH
	}
	aG = c
aI:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(g == 15) != 0 {
		goto aJ
	}
	dG = aG
aK:
	aH = C
	dH = A
	dI = dG
	b2 = t
	b3 = u
	b4 = v
aL:
	lB = m.G1
	if lB == 0 {
		goto aM
	}
	aI = dH
	aJ = dI
aN:
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(g == 16) != 0 {
		goto aO
	}
	dJ = e
aP:
	aK = aH
	aL = aI
	aM = aJ
	aN = b2
	aO = dJ
	aP = b3
	aQ = b4
e:
	lH = m.G1
	if f != 0 {
		goto aQ
	}
	dK = 1
aR:
	if dK == 0 {
		d = aK
		aV = aL
		I = f
		aW = aM
		O = aN
		cb = aO
		P = aP
		E = aQ
		goto F
	}
	aR = aK
	dL = aL
	dM = f
	dN = aM
	dO = aN
	dP = aO
	dQ = aP
	dR = aQ
aS:
	lI = m.G1
	if lI == 0 {
		goto aT
	}
	dS = dM
aU:
	Y = aR
	dT = dL
	dU = dS
	dV = dN
	dW = dO
	dX = dP
	dY = dQ
	dZ = dR
	d0 = h
aV:
	lL = m.G1
	if lL == 0 {
		goto aW
	}
	aT = dU
aX:
	lN = m.G1
	if base.B2i32(lN == 0)|base.B2i32(g == 17) != 0 {
		goto aY
	}
	y = aT
aZ:
	lQ = m.G1
	if lQ == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 48
	ea = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(z)))
	ec = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(z)+20))
	eg = *(*int32)(unsafe.Add(a, uint32(z)+24))
	eh = *(*int32)(unsafe.Add(a, uint32(z)+28))
	ei = *(*int32)(unsafe.Add(a, uint32(z)+32))
	ej = *(*int32)(unsafe.Add(a, uint32(z)+36))
	ek = *(*int32)(unsafe.Add(a, uint32(z)+40))
	el = *(*int32)(unsafe.Add(a, uint32(z)+44))
	em = *(*int32)(unsafe.Add(a, uint32(z)+4))
	L = eb
	H = em
	N = ec
	Z = ef
	b6 = ed
	aa = ee
	b7 = eg
	ab = eh
	ac = ei
	ad = ej
	ae = ek
	af = el
	goto u
a:
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = s
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX + 4
	lY = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = r
	lZ = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l4 + 48
	m.StepsLeft = b
	return 0
v:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	g = et
	goto w
x:
	ev = m.G0
	b8 = ev - 48
	m.G0 = b8
	ag = base.B2i32(H == 0)
	w = b8
	goto y
z:
	if ag != 0 {
		Y = L
		dT = Z
		dU = ag
		dV = aa
		dW = ab
		dX = ac
		dY = ad
		dZ = ae
		d0 = af
		goto aV
	}
	ex = *(*int32)(unsafe.Add(a, uint32(H)+28))
	ey = base.I32_div_s(ex, int32(2))
	ah = ey
	goto A
B:
	m.StepsLeft = b - 1
	eA = Fn7446(m, 17311788, ah)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		i = L
		j = Z
		k = ah
		l = aa
		n = ab
		o = ac
		p = ad
		q = ae
		r = af
		s = 0
		goto a
	}
	aU = eA
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(L)+212)) = aU
	eD = *(*int32)(unsafe.Add(a, _consts[15]))
	ca = H
	h = eD
	goto E
G:
	aX = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if aX == 0 {
		aR = d
		dL = aV
		dM = aX
		dN = aW
		dO = O
		dP = I
		dQ = P
		dR = E
		goto aS
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aX)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(I)+24))
	ai = base.B2i32(cc == 0)
	f = eF
	c = cc
	e = I
	goto H
I:
	if ai != 0 {
		aK = d
		aL = ai
		aM = c
		aN = O
		aO = e
		aP = P
		aQ = E
		goto e
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c)))
	switch int32(uint32(eH)>>8)&127 - 59 {
	case 0, 1, 2, 3, 4, 9, 42, 50, 51, 52:
		aY = 1
		goto a1
	default:
	}
	aY = 0
a1:
	eI = base.B2i32(aY == 0)
	if aY == 0 {
		aK = d
		aL = eI
		aM = c
		aN = O
		aO = e
		aP = P
		aQ = E
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = c
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+212))
	aj = eJ
	Q = w + 44
	J = w + 40
	goto J
K:
	m.StepsLeft = b - 1
	eL = Fn7469(m, aj, Q, J)
	a = m.M
	b = m.StepsLeft
	cd = 1
	eM = m.G1
	if eM == cd {
		i = d
		j = aj
		k = f
		l = c
		n = Q
		o = e
		p = J
		q = E
		r = h
		s = cd
		goto a
	}
	aZ = eL
	goto L
M:
	R = aZ
	goto N
O:
	if R != 0 {
		aH = d
		dH = R
		dI = c
		b2 = Q
		b3 = J
		b4 = E
		goto aL
	}
	eP = *(*int32)(unsafe.Add(a, uint32(d)+256))
	t = eP
	goto P
Q:
	ce = 0
	eR = m.G1
	if eR == 2 {
		goto a2
	}
	ak = 16905448
	a1 = 50
	cf = ce
a3:
	eZ = m.G1
	if eZ == 2 {
		goto a4
	}
	cg = ce
a5:
	e6 = m.G1
	if e6 == 0 {
		goto a6
	}
	a2 = cf
a7:
	e8 = m.G1
	ch = 0
	if base.B2i32(e8 == ch)|base.B2i32(cg == ch) != 0 {
		goto a8
	}
	ci = ak
a9:
	fb = m.G1
	if fb == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fl = m.G1
	if fl == 1 {
		i = d
		j = R
		k = f
		l = c
		n = t
		o = e
		p = J
		q = E
		r = h
		s = 2
		goto a
	}
	u = cj
	goto R
a2:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 12
	eV = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(a0)))
	eX = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	ak = eW
	a1 = eX
	cf = eY
	goto a3
bb:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = 0
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = ak
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = a2
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 12
	cj = 0
	goto f
a4:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	cg = e5
	goto a5
a6:
	e7 = *(*int32)(unsafe.Add(a, _consts[2]))
	a2 = e7
	goto a7
a8:
	m.StepsLeft = b - 1
	e9 = Fn7546(m, a2, ak, a1, 2)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		goto bb
	}
	ci = e9
	goto a9
ba:
	cj = ci
	goto f
S:
	fn = *(*int32)(unsafe.Add(a, uint32(c)))
	ck = int32(uint32(fn)>>8) & 127
	x = ck
	v = ck - 59
	goto T
U:
	switch v {
	case 0:
	case 1:
		ba = x
		goto Y
	case 2:
		bd = x
		goto ab
	case 3:
		bi = x
		goto ae
	case 4:
		bT = d
		bU = x
		goto aE
	default:
		G = x
		goto aw
	case 9:
		bu = x
		goto ak
	case 42:
		bk = x
		goto ah
	case 50:
		bB = x
		goto an
	case 51:
		bJ = x
		goto at
	case 52:
		bG = x
		goto aq
	}
	goto V
W:
	a4 = 0
	fq = m.G1
	if fq == 2 {
		goto bc
	}
	K = c
	cl = a4
	cm = a4
bd:
	fy = m.G1
	if fy == 2 {
		goto be
	}
	a6 = a4
bf:
	fF = m.G1
	if fF == 0 {
		goto bg
	}
	al = cl
	a7 = cm
bh:
	fI = m.G1
	cn = 0
	if base.B2i32(fI == cn)|base.B2i32(a6 == cn) != 0 {
		goto bi
	}
	S = al
bj:
	fL = m.G1
	fM = m.G1
	if fM != 0 {
		goto bk
	}
	fN = *(*int32)(unsafe.Add(a, uint32(K+28)))
	co = base.B2i32(fN == 0)
bl:
	if co != 0 {
		goto bm
	}
	cp = 1
bn:
	if cp != 0 {
		goto bo
	}
	cs = S
bp:
	fR = m.G1
	if fR == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f1 = m.G1
	if f1 == 1 {
		i = d
		j = x
		k = f
		l = c
		n = t
		o = e
		p = u
		q = v
		r = h
		s = 3
		goto a
	}
	a9 = cv
	goto X
bc:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 12
	fu = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(a5)))
	fw = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	K = fv
	cl = fx
	cm = fw
	goto bd
h:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = cu
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = K
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = a7
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 12
	cv = 0
	goto g
be:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	a6 = fE
	goto bf
bg:
	fG = *(*int32)(unsafe.Add(a, uint32(K+32)))
	fH = *(*int32)(unsafe.Add(a, uint32(K+24)))
	al = fH
	a7 = fG
	goto bh
bi:
	m.StepsLeft = b - 1
	fJ = Fn3274(m, al, a7)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		ct = al
		cu = 0
		goto h
	}
	S = fJ
	goto bj
bk:
	co = K
	goto bl
bm:
	cp = fL
	goto bn
bo:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(a6 == 1) != 0 {
		goto br
	}
	cr = S
bs:
	cs = cr
	goto bp
br:
	m.StepsLeft = b - 1
	fP = Fn7244(m, S)
	a = m.M
	b = m.StepsLeft
	cq = 1
	fQ = m.G1
	if fQ == cq {
		ct = S
		cu = cq
		goto h
	}
	cr = fP
	goto bs
bq:
	cv = cs
	goto g
Z:
	f4 = m.G1
	if f4 == 2 {
		goto bt
	}
	am = c
	d2 = float64(0)
bu:
	ga = m.G1
	if ga == 2 {
		goto bv
	}
	cx = 0
bw:
	gh = m.G1
	if gh == 0 {
		goto bx
	}
	bb = am
	b5 = d2
by:
	gj = m.G1
	cz = 0
	if base.B2i32(gj == cz)|base.B2i32(cx == cz) != 0 {
		goto bz
	}
	cA = bb
bA:
	gm = m.G1
	if gm == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gx = m.G1
	if gx == 1 {
		i = d
		j = ba
		k = f
		l = c
		n = t
		o = e
		p = u
		q = v
		r = h
		s = 4
		goto a
	}
	bc = cC
	goto aa
bt:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 12
	f8 = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(cw)))
	l5 = *(*float64)(unsafe.Add(a, uint32(cw)+4))
	am = f9
	d2 = l5
	goto bu
bC:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = 0
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = bb
	*(*float64)(unsafe.Add(a, uint32(cB)+4)) = b5
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 12
	cC = 0
	goto i
bv:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	cx = gg
	goto bw
bx:
	gi = *(*int32)(unsafe.Add(a, uint32(am+24)))
	m.StepsLeft = b - 1
	d3 = Fn8407(m, gi, 0)
	a = m.M
	b = m.StepsLeft
	cy = *(*int32)(unsafe.Add(a, uint32(am+28)))
	if cy != 0 {
		goto bD
	}
	d4 = d3
bE:
	bb = cy
	b5 = d4
	goto by
bD:
	d4 = base.F64_neg(d3)
	goto bE
bz:
	m.StepsLeft = b - 1
	gk = Fn5882(m, b5)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		goto bC
	}
	cA = gk
	goto bA
bB:
	cC = cA
	goto i
ac:
	an = 0
	gA = m.G1
	if gA == 2 {
		goto bF
	}
	F = c
	cD = an
	cE = an
	cF = an
bG:
	gJ = m.G1
	if gJ == 2 {
		goto bH
	}
	be = an
bI:
	gQ = m.G1
	if gQ == 0 {
		goto bJ
	}
	ap = cD
	bf = cE
	bg = cF
bK:
	gU = m.G1
	cG = 0
	if base.B2i32(gU == cG)|base.B2i32(be == cG) != 0 {
		goto bL
	}
	T = ap
bM:
	gX = m.G1
	gY = m.G1
	if gY != 0 {
		goto bN
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(F+28)))
	cH = base.B2i32(gZ == 0)
bO:
	if cH != 0 {
		goto bP
	}
	cI = 1
bQ:
	if cI != 0 {
		goto bR
	}
	cL = T
bS:
	g3 = m.G1
	if g3 == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hd = m.G1
	if hd == 1 {
		i = d
		j = bd
		k = f
		l = c
		n = t
		o = e
		p = u
		q = v
		r = h
		s = 5
		goto a
	}
	bh = cO
	goto ad
bF:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 16
	gE = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(ao)))
	gG = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	F = gF
	cD = gI
	cE = gG
	cF = gH
	goto bG
k:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = cN
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = F
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bg
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 16
	cO = 0
	goto j
bH:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	be = gP
	goto bI
bJ:
	gR = *(*int32)(unsafe.Add(a, uint32(F+32)))
	gS = *(*int32)(unsafe.Add(a, uint32(F+36)))
	gT = *(*int32)(unsafe.Add(a, uint32(F+24)))
	ap = gT
	bf = gR
	bg = gS
	goto bK
bL:
	m.StepsLeft = b - 1
	gV = Fn7247(m, ap, bf, bg)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		cM = ap
		cN = 0
		goto k
	}
	T = gV
	goto bM
bN:
	cH = F
	goto bO
bP:
	cI = gX
	goto bQ
bR:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(be == 1) != 0 {
		goto bU
	}
	cK = T
bV:
	cL = cK
	goto bS
bU:
	m.StepsLeft = b - 1
	g1 = Fn7244(m, T)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	g2 = m.G1
	if g2 == cJ {
		cM = T
		cN = cJ
		goto k
	}
	cK = g1
	goto bV
bT:
	cO = cL
	goto j
af:
	m.StepsLeft = b - 1
	hg = Fn7248(m, c)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		i = d
		j = bi
		k = f
		l = c
		n = t
		o = e
		p = u
		q = v
		r = h
		s = 6
		goto a
	}
	bj = hg
	goto ag
ai:
	bl = 0
	hk = m.G1
	if hk == 2 {
		goto bW
	}
	bn = c
	cP = bl
	cQ = bl
bX:
	hs = m.G1
	if hs == 2 {
		goto bY
	}
	cR = bl
bZ:
	hz = m.G1
	if hz == 0 {
		goto b0
	}
	ar = bn
	bp = cP
	bq = cQ
b1:
	hD = m.G1
	cS = 0
	if base.B2i32(hD == cS)|base.B2i32(cR == cS) != 0 {
		goto b2
	}
	as = ar
b3:
	hG = m.G1
	if hG == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	hR = m.G1
	if hR == 1 {
		i = d
		j = bk
		k = f
		l = c
		n = t
		o = e
		p = u
		q = v
		r = h
		s = 7
		goto a
	}
	bt = bs
	goto aj
bW:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 12
	ho = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(bm)))
	hq = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	bn = hp
	cP = hr
	cQ = hq
	goto bX
b5:
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = 0
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 4
	hN = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ar
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = bp
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 12
	bs = 0
	goto c
bY:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	cR = hy
	goto bZ
b0:
	bo = *(*int32)(unsafe.Add(a, uint32(bn+24)))
	hA = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	hB = *(*int32)(unsafe.Add(a, uint32(bo+8)))
	hC = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	ar = hC
	bp = hB
	bq = hA
	goto b1
b2:
	m.StepsLeft = b - 1
	hE = Fn7931(m, bq, bp, ar)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		goto b5
	}
	as = hE
	goto b3
b4:
	if as&1 == 0 {
		m.StepsLeft = b - 1
		hH = Fn7939(m, as)
		a = m.M
		b = m.StepsLeft
		bs = hH
		goto c
	}
	bs = as<<8 | 14
	goto c
al:
	at = 0
	hU = m.G1
	if hU == 2 {
		goto b6
	}
	U = c
	cT = at
	cU = at
	cV = at
b7:
	h3 = m.G1
	if h3 == 2 {
		goto b8
	}
	bv = at
b9:
	ia = m.G1
	if ia == 0 {
		goto ca
	}
	av = cT
	bx = cU
	by = cV
cb:
	ie = m.G1
	cW = 0
	if base.B2i32(ie == cW)|base.B2i32(bv == cW) != 0 {
		goto cc
	}
	bz = av
cd:
	ii = m.G1
	if ii == 0 {
		goto ce
	}
	aw = U
cf:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(bv == 1) != 0 {
		goto cg
	}
	cZ = aw
ch:
	in = m.G1
	if in == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ix = m.G1
	if ix == 1 {
		i = d
		j = bu
		k = f
		l = c
		n = t
		o = e
		p = u
		q = v
		r = h
		s = 8
		goto a
	}
	bA = c3
	goto am
b6:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 16
	hY = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(hY)))
	hZ = *(*int32)(unsafe.Add(a, uint32(au)))
	h0 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	h2 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	U = hZ
	cT = h2
	cU = h0
	cV = h1
	goto b7
m:
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = c2
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 4
	it = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = c0
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = by
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 16
	c3 = 0
	goto l
b8:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 4
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	bv = h9
	goto b9
ca:
	bw = *(*int32)(unsafe.Add(a, uint32(U+24)))
	ib = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	ic = *(*int32)(unsafe.Add(a, uint32(bw+8)))
	id = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	av = id
	bx = ib
	by = ic
	goto cb
cc:
	m.StepsLeft = b - 1
	ig = Fn7540(m, bx, by, av)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		c0 = U
		c1 = av
		c2 = 0
		goto m
	}
	bz = ig
	goto cd
ce:
	ij = *(*int32)(unsafe.Add(a, uint32(U+28)))
	aw = ij
	goto cf
cg:
	cX = 0
	m.StepsLeft = b - 1
	il = Fn6968(m, bz, aw, cX, cX)
	a = m.M
	b = m.StepsLeft
	cY = 1
	im = m.G1
	if im == cY {
		c0 = aw
		c1 = bz
		c2 = cY
		goto m
	}
	cZ = il
	goto ch
ci:
	c3 = cZ
	goto l
ao:
	iA = m.G1
	if iA == 2 {
		goto cj
	}
	bC = c
ck:
	iH = m.G1
	if iH == 2 {
		goto cl
	}
	c4 = 0
cm:
	iO = m.G1
	if iO == 0 {
		goto cn
	}
	ay = bC
co:
	iP = m.G1
	c6 = 0
	if base.B2i32(iP == c6)|base.B2i32(c4 == c6) != 0 {
		goto cp
	}
	c7 = ay
cq:
	iS = m.G1
	if iS == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i3 = m.G1
	if i3 == 1 {
		i = d
		j = bB
		k = f
		l = c
		n = t
		o = e
		p = u
		q = v
		r = h
		s = 9
		goto a
	}
	bF = bE
	goto ap
cj:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 4
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	bC = iG
	goto ck
cs:
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = 0
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	c8 = 4
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + c8
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = ay
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + c8
	bE = 0
	goto d
cl:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	c4 = iN
	goto cm
cn:
	bD = *(*int32)(unsafe.Add(a, uint32(bC+4)))
	if !(0 <= bD+1073741824) {
		ay = bD
		goto co
	}
	c5 = 1
	bE = bD<<(uint(c5)%32) | c5
	goto d
cp:
	m.StepsLeft = b - 1
	iQ = Fn3263(m, ay)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		goto cs
	}
	c7 = iQ
	goto cq
cr:
	bE = c7
	goto d
ar:
	i6 = m.G1
	if i6 == 2 {
		goto ct
	}
	bH = c
cu:
	jd = m.G1
	if jd == 2 {
		goto cv
	}
	c9 = 0
cw:
	jk = m.G1
	if jk == 0 {
		goto cx
	}
	az = bH
cy:
	jm = m.G1
	da = 0
	if base.B2i32(jm == da)|base.B2i32(c9 == da) != 0 {
		goto cz
	}
	db = az
cA:
	jp = m.G1
	if jp == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	jA = m.G1
	if jA == 1 {
		i = d
		j = bG
		k = f
		l = c
		n = t
		o = e
		p = u
		q = v
		r = h
		s = 10
		goto a
	}
	bI = dd
	goto as
ct:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 4
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	bH = jc
	goto cu
cC:
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = 0
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	dc = 4
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + dc
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = az
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + dc
	dd = 0
	goto n
cv:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 4
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	c9 = jj
	goto cw
cx:
	jl = *(*int32)(unsafe.Add(a, uint32(bH+24)))
	az = jl
	goto cy
cz:
	m.StepsLeft = b - 1
	jn = Fn3557(m, az)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		goto cC
	}
	db = jn
	goto cA
cB:
	dd = db
	goto n
au:
	bK = 0
	jD = m.G1
	if jD == 2 {
		goto cD
	}
	bM = c
	de = bK
	df = bK
cE:
	jL = m.G1
	if jL == 2 {
		goto cF
	}
	bN = bK
cG:
	jS = m.G1
	if jS == 0 {
		goto cH
	}
	aA = bM
	aB = de
	bP = df
cI:
	jW = m.G1
	dg = 0
	if base.B2i32(jW == dg)|base.B2i32(bN == dg) != 0 {
		goto cJ
	}
	V = aA
cK:
	jZ = m.G1
	j0 = m.G1
	if j0 != 0 {
		goto cL
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	dh = j1 & 48
cM:
	if dh != 0 {
		goto cN
	}
	di = 1
cO:
	if di != 0 {
		goto cP
	}
cQ:
	j5 = m.G1
	if j5 == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	kf = m.G1
	if kf == 1 {
		i = d
		j = bJ
		k = f
		l = c
		n = t
		o = e
		p = u
		q = v
		r = h
		s = 11
		goto a
	}
	bR = dm
	goto av
cD:
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG - 12
	jH = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(jH)))
	jI = *(*int32)(unsafe.Add(a, uint32(bL)))
	jJ = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	jK = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	bM = jI
	de = jK
	df = jJ
	goto cE
p:
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = dl
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka + 4
	kb = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dk
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = bP
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 12
	dm = 0
	goto o
cF:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 4
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	bN = jR
	goto cG
cH:
	bO = *(*int32)(unsafe.Add(a, uint32(bM+24)))
	jT = *(*int32)(unsafe.Add(a, uint32(bO+12)))
	jU = *(*int32)(unsafe.Add(a, uint32(bO+8)))
	jV = *(*int32)(unsafe.Add(a, uint32(bO+4)))
	aA = jV
	aB = jT
	bP = jU
	goto cI
cJ:
	m.StepsLeft = b - 1
	jX = Fn7676(m, aB, bP, aA)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		dk = aA
		dl = 0
		goto p
	}
	V = jX
	goto cK
cL:
	dh = aB
	goto cM
cN:
	di = jZ
	goto cO
cP:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(bN == 1) != 0 {
		goto cS
	}
cT:
	goto cQ
cS:
	m.StepsLeft = b - 1
	j3 = Fn7535(m, V)
	a = m.M
	b = m.StepsLeft
	dj = 1
	j4 = m.G1
	if j4 == dj {
		dk = V
		dl = dj
		goto p
	}
	goto cT
cR:
	dm = V
	goto o
ax:
	bS = 0
	ki = m.G1
	if ki == 2 {
		goto cU
	}
	do = bS
	dp = bS
cV:
	kp = m.G1
	if kp == 2 {
		goto cW
	}
	dq = bS
cX:
	kw = m.G1
	if kw == 0 {
		goto cY
	}
	aC = do
	W = dp
cZ:
	kz = m.G1
	if kz == 0 {
		goto c0
	}
c1:
	kA = m.G1
	dt = 0
	if base.B2i32(kA == dt)|base.B2i32(dq == dt) != 0 {
		goto c2
	}
c3:
	kC = m.G1
	if kC == 0 {
		goto c4
	}
c5:
	kD = m.G1
	if kD == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	kN = m.G1
	if kN == 1 {
		i = d
		j = G
		k = f
		l = c
		n = t
		o = e
		p = u
		q = v
		r = h
		s = 12
		goto a
	}
	aD = dv
	goto ay
cU:
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - 8
	km = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(km)))
	kn = *(*int32)(unsafe.Add(a, uint32(dn)))
	ko = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	do = ko
	dp = kn
	goto cV
c7:
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = 0
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 4
	kJ = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(du))) = W
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = aC
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 8
	dv = 0
	goto q
cW:
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks - 4
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	dq = kv
	goto cX
cY:
	kx = m.G0
	dr = kx - 16
	m.G0 = dr
	if uint32(G) <= 111 {
		goto c8
	}
	ds = 0
c9:
	aC = ds
	W = dr
	goto cZ
c8:
	ky = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[16])))
	ds = ky
	goto c9
c0:
	if aC != 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = G
	goto c1
c2:
	m.StepsLeft = b - 1
	Fn4007(m, 16906799, W)
	a = m.M
	b = m.StepsLeft
	kB = m.G1
	if kB == 1 {
		goto c7
	}
	goto c3
c4:
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	m.G0 = W + 16
	dv = aC
	goto q
az:
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4007(m, 16818105, w)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		i = aD
		j = G
		k = f
		l = c
		n = t
		o = e
		p = u
		q = v
		r = h
		s = 13
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	bV = 0
	kT = m.G1
	if kT == 2 {
		goto da
	}
	bX = c
	dw = bV
	dx = bV
db:
	k1 = m.G1
	if k1 == 2 {
		goto dc
	}
	bY = bV
dd:
	k8 = m.G1
	if k8 == 0 {
		goto de
	}
	aE = bX
	aF = dw
	b0 = dx
df:
	lc = m.G1
	dy = 0
	if base.B2i32(lc == dy)|base.B2i32(bY == dy) != 0 {
		goto dg
	}
	X = aE
dh:
	lf = m.G1
	lg = m.G1
	if lg != 0 {
		goto di
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(X)+2)))
	dz = lh & 48
dj:
	if dz != 0 {
		goto dk
	}
	dA = 1
dl:
	if dA != 0 {
		goto dm
	}
dn:
	ll = m.G1
	if ll == 0 {
		goto do
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	lv = m.G1
	if lv == 1 {
		i = bT
		j = bU
		k = f
		l = c
		n = t
		o = e
		p = u
		q = v
		r = h
		s = 14
		goto a
	}
	dF = dE
	goto aG
da:
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW - 12
	kX = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(kX)))
	kY = *(*int32)(unsafe.Add(a, uint32(bW)))
	kZ = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	k0 = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	bX = kY
	dw = k0
	dx = kZ
	goto db
s:
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = dD
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 4
	lr = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = dC
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = b0
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 12
	dE = 0
	goto r
dc:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 4
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	bY = k7
	goto dd
de:
	bZ = *(*int32)(unsafe.Add(a, uint32(bX+24)))
	k9 = *(*int32)(unsafe.Add(a, uint32(bZ+12)))
	la = *(*int32)(unsafe.Add(a, uint32(bZ+8)))
	lb = *(*int32)(unsafe.Add(a, uint32(bZ+4)))
	aE = lb
	aF = k9
	b0 = la
	goto df
dg:
	m.StepsLeft = b - 1
	ld = Fn7676(m, aF, b0, aE)
	a = m.M
	b = m.StepsLeft
	le = m.G1
	if le == 1 {
		dC = aE
		dD = 0
		goto s
	}
	X = ld
	goto dh
di:
	dz = aF
	goto dj
dk:
	dA = lf
	goto dl
dm:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(bY == 1) != 0 {
		goto dp
	}
dq:
	goto dn
dp:
	m.StepsLeft = b - 1
	lj = Fn7535(m, X)
	a = m.M
	b = m.StepsLeft
	dB = 1
	lk = m.G1
	if lk == dB {
		dC = X
		dD = dB
		goto s
	}
	goto dq
do:
	dE = X
	goto r
aH:
	lx = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = lx>>14 | 1
	aG = w + 16
	goto aI
aJ:
	m.StepsLeft = b - 1
	lz = Fn8619(m, t, h, 3, aG)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		i = C
		j = A
		k = f
		l = aG
		n = t
		o = e
		p = u
		q = v
		r = h
		s = 15
		goto a
	}
	dG = lz
	goto aK
aM:
	lC = *(*int32)(unsafe.Add(a, uint32(aH)+212))
	lD = *(*int32)(unsafe.Add(a, uint32(w)+44))
	aI = lD
	aJ = lC
	goto aN
aO:
	m.StepsLeft = b - 1
	lF = Fn7461(m, aJ, aI, e)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		i = aH
		j = aI
		k = f
		l = aJ
		n = b2
		o = e
		p = b3
		q = b4
		r = h
		s = 16
		goto a
	}
	dJ = lF
	goto aP
aQ:
	dK = lH
	goto aR
aT:
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+212))
	lJ = *(*int32)(unsafe.Add(a, uint32(aS+20)))
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if !(5 <= uint32(lK)) {
	}
	m.StepsLeft = b - 1
	Fn4609(m, lJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4609(m, aS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR)+212)) = 0
	dS = aS
	goto aU
aW:
	lM = *(*int32)(unsafe.Add(a, uint32(Y)+204))
	aT = lM
	goto aX
aY:
	m.StepsLeft = b - 1
	lO = Fn5862(m, aT, 45, 32)
	a = m.M
	b = m.StepsLeft
	lP = m.G1
	if lP == 1 {
		i = Y
		j = dT
		k = aT
		l = dV
		n = dW
		o = dX
		p = dY
		q = dZ
		r = d0
		s = 17
		goto a
	}
	y = lO
	goto aZ
a0:
	d5 = 0
	*(*int64)(unsafe.Add(a, uint32(y+4))) = d5
	*(*int64)(unsafe.Add(a, uint32(y+12))) = d5
	*(*int32)(unsafe.Add(a, uint32(y+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(y))) = 11520
	l6 = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = l7
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = H
	d1 = *(*int32)(unsafe.Add(a, uint32(Y)+208))
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = d1
	*(*int32)(unsafe.Add(a, uint32(Y)+208)) = d1 + 1
	lR = *(*int32)(unsafe.Add(a, uint32(y)))
	lS = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(y))) = lR&32767 | lS<<15
	m.G0 = w + 48
	m.StepsLeft = b
	return y
}
func Fn1282(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, dv, dw, dx, dy, dz, p, dA, dB, dC, dD, dE, dF, j, V, I int32
	var J, bf, bg, dG, dH, dI, dJ, dK, dL, dM, l, dN, dO, bh, q, r int32
	var dP, dQ, bi, bj, ah, n, K, dR, W, ai, aj, dS, bk, dT, dU, L int32
	var dV, bl, dW, X, dX, o, s, dY, ak, dZ, d0, d1, d2, d3, bm, d4 int32
	var d5, Y, bn, d6, d7, d8, d9, ea, eb, ec, bo, ed, bp, t, bq, ee int32
	var ef, eg, br, eh, ei, bs, ej, ek, el, em, en, eo, ep, eq, bt, er int32
	var es, et, bu, eu, ev, ew, al, am, h, ex, ey, k, f, i, ez, eA int32
	var c, eB, Z, an, eC, bv, u, v, bw, eD, ao, ap, bx, by, bz, aq int32
	var bA, bB, bC, bD, bE, ar, e, eE, bF, eF, bG, eG, bH, eH, bI, eI int32
	var bJ, eJ, bK, eK, bL, eL, bM, eM, bN, eN, bO, eO, bP, eP, bQ, eQ int32
	var bR, eR, bS, eS, bT, eT, as, bU, bV, bW, aa, ab, bX, at, w, bY int32
	var bZ, b0, b1, d, b2, b3, b4, eU, b5, eV, b6, eW, b7, eX, b8, eY int32
	var b9, eZ, ca, e0, cb, e1, cc, e2, cd, e3, ce, e4, cf, e5, cg, e6 int32
	var ch, e7, ci, e8, cj, ck, e9, ac, au, cl, cm, ad, av, N, aw, ax int32
	var cn, co, cp, ay, cq, cr, cs, az, ct, cu, fa, aA, cv, cw, cx, cy int32
	var aB, aC, cz, x, cA, cB, fb, cC, fc, cD, fd, cE, fe, aD, cF, cG int32
	var cH, O, aE, cI, ff, cJ, cK, aF, cL, cM, cN, aG, cO, cP, fg, aH int32
	var cQ, cR, cS, cT, aI, aJ, cU, y, cV, cW, fh, cX, fi, cY, fj, cZ int32
	var fk, aK, c0, c1, c2, aL, aM, c3, fl, fm, c4, c5, c6, aN, c7, fn int32
	var c8, fo, aO, c9, fp, aP, fq, ae, aQ, aR, fr, fs, aS, P, da, aT int32
	var aU, aV, aW, db, aX, Q, aY, ft, aZ, dc, fu, a0, dd, de, z, df int32
	var dg, R, dh, a1, fv, a2, di, fw, dj, fx, a3, dk, fy, dl, dm, dn int32
	var do, a4, a5, dp, fz, dq, g, A, S, T, U, fA, fB, fC, dr, a6 int32
	var a7, a8, fD, fE, af, fF, fG, fH, ds, a9, ba, bb, fI, fJ, ag, fK int32
	var fL, fM, bc, bd, dt, du, fN, fO, be, fP, fQ, fR, B, C, D, E int32
	var F, fS, fT, fU, fV, fW, fX, G, fY, fZ, f0 int32
	H = 0
	dv = m.G1
	if dv == 2 {
		goto o
	}
	j = l0
	V = l1
	I = H
	J = H
	bf = H
	bg = H
p:
	dG = m.G1
	if dG == 2 {
		goto q
	}
	l = H
r:
	dN = m.G1
	if dN == 0 {
		goto s
	}
	q = bf
	r = bg
t:
	dP = m.G1
	if dP == 0 {
		goto u
	}
	ah = I
	n = J
	K = q
v:
	dR = m.G1
	if dR == 0 {
		goto w
	}
	aj = ah
x:
	dS = m.G1
	bk = 0
	if base.B2i32(dS == bk)|base.B2i32(l == bk) != 0 {
		goto y
	}
z:
	dU = m.G1
	if dU == 0 {
		goto A
	}
	L = aj
B:
	dV = m.G1
	if dV == 0 {
		goto C
	}
	o = j
	s = K
D:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(l == 1) != 0 {
		goto E
	}
F:
	ev = m.G1
	if ev == 0 {
		goto G
	}
	A = o
	S = L
	T = n
	U = s
c:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(l == 2) != 0 {
		goto H
	}
I:
	fC = m.G1
	if fC == 0 {
		goto J
	}
	dr = A
	a6 = S
	a7 = T
	a8 = U
K:
	fD = m.G1
	if fD == 0 {
		goto L
	}
	af = dr
M:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(l == 3) != 0 {
		goto N
	}
O:
	fH = m.G1
	if fH == 0 {
		goto P
	}
	ds = af
	a9 = a6
	ba = a7
	bb = a8
Q:
	fI = m.G1
	if fI == 0 {
		goto R
	}
	ag = ds
S:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(l == 4) != 0 {
		goto T
	}
U:
	fM = m.G1
	if fM == 0 {
		goto V
	}
	bc = ag
	bd = a9
	dt = ba
	du = bb
W:
	fN = m.G1
	if fN == 0 {
		goto X
	}
	be = bc
Y:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(l == 5) != 0 {
		goto Z
	}
aa:
	fR = m.G1
	if fR == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 24
	dz = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(p)))
	dB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(p)+20))
	j = dA
	V = dB
	I = dC
	J = dF
	bf = dD
	bg = dE
	goto p
b:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = F
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(G))) = B
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = D
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 24
	m.StepsLeft = b
	return 0
q:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	l = dM
	goto r
s:
	dO = m.G0
	bh = dO - 16
	m.G0 = bh
	q = base.B2i32(j == 0)
	r = bh
	goto t
u:
	if q != 0 {
		A = j
		S = I
		T = J
		U = q
		goto c
	}
	if j&3 != 0 {
		A = j
		S = I
		T = J
		U = q
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if dQ&31 != 12 {
		A = j
		S = I
		T = J
		U = q
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bj = bi & -2
	ah = bj
	n = bi
	K = bj
	goto v
w:
	W = ah
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 17923288 {
		L = W
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(W)+52))
	if ai != 0 {
		W = ai
		goto ac
	}
	aj = ai
	goto x
y:
	m.StepsLeft = b - 1
	Fn4013(m, K, 17923288)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		B = j
		C = aj
		D = n
		E = K
		F = 0
		goto b
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bl = j + 20
	if n&1 == 0 {
		goto ad
	}
	X = bl
ae:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if dX&1 == 0 {
		dr = X
		a6 = L
		a7 = n
		a8 = K
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = V
	o = X
	s = r + 12
	goto D
ad:
	dW = *(*int32)(unsafe.Add(a, uint32(bl)))
	X = dW
	goto ae
E:
	ak = 0
	dZ = m.G1
	if dZ == 2 {
		goto af
	}
	Y = s
	bn = ak
ag:
	d6 = m.G1
	if d6 == 2 {
		goto ah
	}
	bo = ak
ai:
	ed = m.G1
	if ed == 0 {
		goto aj
	}
	t = bn
	bq = ak
ak:
	ee = m.G1
	if ee == 0 {
		goto al
	}
am:
	eg = m.G1
	br = 0
	if base.B2i32(eg == br)|base.B2i32(bo == br) != 0 {
		goto an
	}
	bs = t
ao:
	ej = m.G1
	if ej == 0 {
		goto ap
	}
e:
	ek = m.G1
	if ek == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bu = 1
	eu = m.G1
	if eu == bu {
		B = o
		C = L
		D = n
		E = s
		F = bu
		goto b
	}
	goto F
af:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 8
	d3 = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	Y = d4
	bn = d5
	goto ag
aq:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = 0
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = Y
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = t
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 8
	goto f
ah:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	bo = ec
	goto ai
aj:
	bp = *(*int32)(unsafe.Add(a, uint32(Y)))
	t = bp
	bq = base.B2i32(bp == 0)
	goto ak
al:
	if bq != 0 {
		goto g
	}
	if t&3 != 0 {
		goto g
	}
	ef = *(*int32)(unsafe.Add(a, uint32(t)))
	if ef&31 == 5 {
		goto e
	}
g:
	goto am
an:
	m.StepsLeft = b - 1
	eh = Fn6088(m, t, 5, 16860564, 3377)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto aq
	}
	bs = eh
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(Y))) = bs
	goto e
G:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ew&64 != 0 {
		ds = o
		a9 = L
		ba = n
		bb = s
		goto Q
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)+12))
	am = al + 16
	h = o + 20
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	if ex&32 != 0 {
		goto ar
	}
	k = am
as:
	f = *(*int32)(unsafe.Add(a, uint32(al)+12))
	i = -2
	if h == 0 {
		g = i
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if ez == 0 {
		g = i
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if eA == 0 {
		g = i
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if c == 0 {
		g = i
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(c)))
	if eB != h {
		g = i
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch Z - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		g = i
		goto a
	default:
	}
	if Z == 666 {
		goto h
	}
	if Z != 42 {
		g = i
		goto a
	}
h:
	if k == 0 {
		g = i
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	switch an - 1 {
	case 0:
		goto at
	case 1:
		g = i
		goto a
	default:
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if fn != 0 {
		g = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(f) < uint32(c8) {
		goto au
	}
	if an != 0 {
		ae = c8
		goto i
	}
	fo = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aO = fo<<1 - 2
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	fp = 0
	*(*uint16)(unsafe.Add(a, uint32(aO+c9))) = uint16(fp)
	if aO != 0 {
		goto av
	}
aw:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aP
	fq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ae = fq
i:
	aQ = ae
	aR = k + (f - ae)
j:
	fr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aQ
	fs = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	m.StepsLeft = b - 1
	Fn1228(m, c)
	a = m.M
	b = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if 3 <= uint32(aS) {
		goto ax
	}
	a5 = aS
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = a5
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = 8589934592
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = dp
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = fr
	*(*int32)(unsafe.Add(a, uint32(h))) = fs
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = an
	fz = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dq = fz + a5
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = dq
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = dq
	g = dp
a:
	if g != 0 {
		bc = o
		bd = g
		dt = am
		du = s
		goto W
	}
	m.G0 = r + 16
	m.StepsLeft = b
	return V
ar:
	ey = *(*int32)(unsafe.Add(a, uint32(am)))
	k = ey
	goto as
at:
	if Z != 42 {
		g = i
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if eC != 0 {
		g = i
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)+48))
	u = bv & 65535
	v = int32(uint32(bv) >> 16)
	bw = 1
	if f == bw {
		goto az
	}
	if k != 0 {
		goto aA
	}
	c6 = bw
aB:
	aN = c6
k:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = aN
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(c7) <= uint32(f) {
		ae = c7
		goto i
	}
	aQ = f
	aR = k
	goto j
az:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ao = u + eD
	if 65520 < uint32(ao) {
		goto aC
	}
	ap = ao
aD:
	bx = ap + v
	by = bx << 16
	if 65520 < uint32(bx) {
		goto aE
	}
	bz = by
aF:
	aN = bz | ap
	goto k
aC:
	ap = ao - 65521
	goto aD
aE:
	bz = by + 983040
	goto aF
aA:
	if 16 <= uint32(f) {
		goto aG
	}
	if f == 0 {
		O = u
		aE = v
		goto l
	}
	co = f & 3
	if co == 0 {
		goto aH
	}
	cp = f
	ay = k
	cq = u
	cr = v
	cs = co
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = 1
	ct = ay + az
	cu = cp - az
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	aA = cq + fa
	cv = aA + cr
	cw = cs - az
	if cw != 0 {
		cp = cu
		ay = ct
		cq = aA
		cr = cv
		cs = cw
		goto aI
	}
	cx = cu
	cy = ct
	aB = aA
	aC = cv
aJ:
	if uint32(f) < 4 {
		O = aB
		aE = aC
		goto l
	}
	cz = cx
	x = cy
	cA = aB
	cB = aC
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	cC = cA + fb
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(x+1))))
	cD = cC + fc
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(x+2))))
	cE = cD + fd
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(x+3))))
	aD = cE + fe
	cF = aD + (cE + (cD + (cB + cC)))
	cG = 4
	cH = cz - cG
	if cH != 0 {
		cz = cH
		x = x + cG
		cA = aD
		cB = cF
		goto aK
	}
	O = aD
	aE = cF
l:
	cI = 65521
	ff = base.I32_rem_u_s(aE, cI)
	if 65520 < uint32(O) {
		goto aL
	}
	cJ = O
aM:
	aN = ff<<16 | cJ
	goto k
m:
	c6 = c5<<16 | c4
	goto aB
d:
	c3 = 65521
	fl = base.I32_rem_u_s(aM, c3)
	fm = base.I32_rem_u_s(aL, c3)
	c4 = fm
	c5 = fl
	goto m
n:
	if uint32(N) < 4 {
		aL = aI
		aM = aJ
		goto d
	}
	cU = cS
	y = cT
	cV = aI
	cW = aJ
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	cX = cV + fh
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	cY = cX + fi
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(y+2))))
	cZ = cY + fj
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(y+3))))
	aK = cZ + fk
	c0 = aK + (cZ + (cY + (cW + cX)))
	c1 = 4
	c2 = cU - c1
	if c2 != 0 {
		cU = c2
		y = y + c1
		cV = aK
		cW = c0
		goto aN
	}
	aL = aK
	aM = c0
	goto d
aO:
	cK = N
	aF = av
	cL = aw
	cM = ax
	cN = cn
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = 1
	cO = aF + aG
	cP = cK - aG
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	aH = cL + fg
	cQ = aH + cM
	cR = cN - aG
	if cR != 0 {
		cK = cP
		aF = cO
		cL = aH
		cM = cQ
		cN = cR
		goto aP
	}
	cS = cP
	cT = cO
	aI = aH
	aJ = cQ
	goto n
aG:
	if 5552 <= uint32(f) {
		goto aQ
	}
	bY = k
	bZ = f
	b0 = u
	b1 = v
aR:
	d = bY
	b2 = bZ
	b3 = b0
	b4 = b1
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	b5 = b3 + eU
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	b6 = b5 + eV
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	b7 = b6 + eW
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	b8 = b7 + eX
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	b9 = b8 + eY
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	ca = b9 + eZ
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	cb = ca + e0
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	cc = cb + e1
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	cd = cc + e2
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	ce = cd + e3
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	cf = ce + e4
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(d+11))))
	cg = cf + e5
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	ch = cg + e6
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	ci = ch + e7
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(d+14))))
	cj = ci + e8
	ck = 15
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+ck))))
	ac = cj + e9
	au = b5 + b4 + b6 + b7 + b8 + b9 + ca + cb + cc + cd + ce + cf + cg + ch + ci + cj + ac
	cl = 16
	cm = d + cl
	ad = b2 - cl
	if uint32(ck) < uint32(ad) {
		d = cm
		b2 = ad
		b3 = ac
		b4 = au
		goto aS
	}
	if ad == 0 {
		aL = ac
		aM = au
		goto d
	}
	av = cm
	N = ad
	aw = ac
	ax = au
aT:
	cn = N & 3
	if cn != 0 {
		goto aO
	}
	cS = N
	cT = av
	aI = aw
	aJ = ax
	goto n
aQ:
	aq = k
	bA = f
	bB = u
	bC = v
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = bB
	bE = bC
	ar = 0
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = aq + ar
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bF = bD + eE
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	bG = bF + eF
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	bH = bG + eG
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	bI = bH + eH
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	bJ = bI + eI
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	bK = bJ + eJ
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	bL = bK + eK
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	bM = bL + eL
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	bN = bM + eM
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	bO = bN + eN
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(e+10))))
	bP = bO + eO
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(e+11))))
	bQ = bP + eP
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	bR = bQ + eQ
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(e+13))))
	bS = bR + eR
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(e+14))))
	bT = bS + eS
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(e+15))))
	as = bT + eT
	bU = bF + bE + bG + bH + bI + bJ + bK + bL + bM + bN + bO + bP + bQ + bR + bS + bT + as
	bV = ar + 16
	if bV != 5552 {
		bD = as
		bE = bU
		ar = bV
		goto aV
	}
	bW = 65521
	aa = base.I32_rem_u_s(bU, bW)
	ab = base.I32_rem_u_s(as, bW)
	bX = 5552
	at = aq + bX
	w = bA - bX
	if 5551 < uint32(w) {
		aq = at
		bA = w
		bB = ab
		bC = aa
		goto aU
	}
	if w == 0 {
		c4 = ab
		c5 = aa
		goto m
	}
	if uint32(w) < 16 {
		av = at
		N = w
		aw = ab
		ax = aa
		goto aT
	}
	bY = at
	bZ = w
	b0 = ab
	b1 = aa
	goto aR
aH:
	cx = f
	cy = k
	aB = u
	aC = v
	goto aJ
aL:
	cJ = O - cI
	goto aM
au:
	aQ = f
	aR = k
	goto j
av:
	base.MemoryFill(m, c9, int32(0), aO)
	goto aw
ax:
	P = aS
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+84))
	db = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+88))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if P&1 != 0 {
		goto aX
	}
	a0 = Q
	dd = da
	de = P - 2
aY:
	if P != 3 {
		goto aZ
	}
	dn = a0
a0:
	do = 2
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = do
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = dn
	m.StepsLeft = b - 1
	Fn1228(m, c)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if uint32(do) < uint32(a4) {
		P = a4
		goto aW
	}
	a5 = a4
	goto ay
aX:
	aY = 1
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(Q+db+2))))
	aZ = int32(int64(ft)^int64(da<<(uint(aX)%32))) & aW
	dc = aV + aZ<<(uint(aY)%32)
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(dc))))
	*(*uint16)(unsafe.Add(a, uint32(aU+Q&aT<<(uint(aY)%32)))) = uint16(fu)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aZ
	*(*uint16)(unsafe.Add(a, uint32(dc))) = uint16(Q)
	a0 = Q + aY
	dd = aZ
	de = P - 3
	goto aY
aZ:
	z = a0
	df = dd
	dg = de
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 1
	dh = z + db
	a1 = 2
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(dh+a1))))
	a2 = int32(int64(fv)^int64(df<<(uint(aX)%32))) & aW
	di = aV + a2<<(uint(R)%32)
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(di))))
	*(*uint16)(unsafe.Add(a, uint32(aU+z&aT<<(uint(R)%32)))) = uint16(fw)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a2
	*(*uint16)(unsafe.Add(a, uint32(di))) = uint16(z)
	dj = z + R
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(dh+3))))
	a3 = int32(int64(fx)^int64(a2<<(uint(aX)%32))) & aW
	dk = aV + a3<<(uint(R)%32)
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(dk))))
	*(*uint16)(unsafe.Add(a, uint32(aU+aT&dj<<(uint(R)%32)))) = uint16(fy)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a3
	*(*uint16)(unsafe.Add(a, uint32(dk))) = uint16(dj)
	dl = z + a1
	dm = dg - a1
	if dm != 0 {
		z = dl
		df = a3
		dg = dm
		goto a1
	}
	dn = dl
	goto a0
H:
	m.StepsLeft = b - 1
	Fn4014(m, A, 16848180)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		B = A
		C = S
		D = T
		E = U
		F = 2
		goto b
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	fE = *(*int32)(unsafe.Add(a, _consts[18]))
	af = fE
	goto M
N:
	m.StepsLeft = b - 1
	Fn3987(m, af, 16780922, 0)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		B = af
		C = a6
		D = a7
		E = a8
		F = 3
		goto b
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	fJ = *(*int32)(unsafe.Add(a, _consts[19]))
	ag = fJ
	goto S
T:
	m.StepsLeft = b - 1
	Fn3987(m, ag, 16802556, 0)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		B = ag
		C = a9
		D = ba
		E = bb
		F = 4
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	fO = *(*int32)(unsafe.Add(a, uint32(bc)+44))
	be = fO
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn1344(m, bd, be)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		B = be
		C = bd
		D = dt
		E = du
		F = 5
		goto b
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1455(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, b9, ca, cb, cc, cd, w, ce, cf, cg, ch, ci, cj, ck, b, d int32
	var aL, aM, S, aN, T, cl, cm, cn, co, cp, cq, cr, f, cs, ct, aO int32
	var cu, cv, F, e, u, cw, aP, cx, aQ, cy, cz, U, cA, cB, cC, cD int32
	var cE, G, cF, cG, cH, cI, cJ, q, v, aR, aS, aT, cK, cL, cM, cN int32
	var cO, cP, cQ, ao, cR, cS, ap, aU, cT, H, s, V, cU, aV, cV, aW int32
	var cW, cX, cY, cZ, c0, c1, aX, aY, c2, aq, c3, c4, aZ, c5, c6, a0 int32
	var ar, I, c7, a1, c8, c9, da, a2, db, dc, dd, de, df, dg, J, dh int32
	var di, dj, a3, dk, dl, dm, a4, a5, dn, as, W, g, do, X, dp, dq int32
	var a6, Y, Z, dr, a7, ds, a8, a9, dt, du, dv, ba, aa, dw, bb, bc int32
	var dx, dy, dz, bd, be, dA, dB, dC, ab, K, dD, ac, dE, bf, dF, bg int32
	var bh, dG, dH, bi, bj, dI, dJ, bk, bl, dK, at, dL, dM, ad, bm, dN int32
	var bn, dO, dP, bo, bp, dQ, dR, bq, br, dS, bs, bt, bu, au, av, A int32
	var dT, dU, bv, h, ae, dV, bw, dW, dX, dY, dZ, bx, af, aw, d0, by int32
	var d1, bz, d2, d3, bA, d4, d5, bB, ax, L, d6, bC, d7, d8, ay, x int32
	var t, d9, ag, ea, bD, eb, bE, ec, ed, ah, ee, bF, ef, eg, eh, ei int32
	var ej, bG, ek, el, ai, bH, em, en, eo, ep, eq, er, es, bI, et, eu int32
	var bJ, N, ev, ew, az, bK, ex, aA, bL, aB, ey, bM, ez, eA, aC, eB int32
	var eC, eD, eE, eF, eG, eH, bN, eI, eJ, eK, bO, eL, aj, eM, ak, bP int32
	var eN, eO, eP, eQ, eR, B, eS, eT, eU, eV, eW, eX, O, aD, al, aE int32
	var bQ, bR, eY, eZ, e0, e1, e2, e3, e4, aF, e5, e6, C, am, an, aG int32
	var e7, bS, bT, e8, e9, aH, fa, fb, aI, fc, fd, bU, fe, bV, ff, bW int32
	var bX, bY, fg, fh, fi, fj, fk, fl, D, fm, fn, fo, bZ, fp, aJ, fq int32
	var fr, b0, i, P, E, fs, ft, fu, b1, fv, Q, r, fw, b2, fx, fy int32
	var fz, fA, fB, fC, fD, b3, b4, fE, b5, fF, fG, b6, fH, fI, b7, aK int32
	var R, fJ, b8, fK, fL, fM, j, k, l, n, o, p, fN, fO, fP, fQ int32
	var fR, fS, y, fT, fU, fV int32
	z = 0
	b9 = m.G1
	if b9 == 2 {
		goto o
	}
	b = l0
	d = l1
	aL = z
	aM = z
	S = z
	aN = z
	T = z
p:
	cl = m.G1
	if cl == 2 {
		goto q
	}
	f = z
r:
	cs = m.G1
	if cs == 0 {
		goto s
	}
	F = aL
	e = aM
	u = aN
t:
	cw = m.G1
	if F != 0 {
		goto u
	}
	aP = 1
v:
	if aP != 0 {
		goto w
	}
x:
	dm = m.G1
	if dm == 0 {
		goto y
	}
	as = F
	W = S
	g = T
z:
	do = m.G1
	if do == 0 {
		goto A
	}
	X = as
B:
	dp = m.G1
	if dp == 0 {
		goto C
	}
	Y = X
	Z = W
D:
	dr = m.G1
	if Z != 0 {
		goto E
	}
	a7 = 1
F:
	if a7 != 0 {
		goto G
	}
	aa = Y
H:
	dw = m.G1
	if dw == 0 {
		goto I
	}
	bd = aa
	be = Z
J:
	dA = m.G1
	if dA == 0 {
		goto K
	}
	ab = bd
	K = be
L:
	dD = m.G1
	if dD == 0 {
		goto M
	}
	ac = ab
N:
	dE = m.G1
	if ac != 0 {
		goto O
	}
	bf = 1
P:
	if bf != 0 {
		goto Q
	}
R:
	dH = m.G1
	if dH == 0 {
		goto S
	}
	at = ac
T:
	dL = m.G1
	dM = m.G1
	if dM != 0 {
		goto U
	}
	ad = base.B2i32(4 < uint32(at))
V:
	if ad != 0 {
		goto W
	}
	bm = 1
X:
	if bm != 0 {
		goto Y
	}
Z:
	dP = m.G1
	if dP != 0 {
		goto aa
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bp = bo + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bp
	dQ = 198
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(dQ)
	dR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bq = 16711935
	br = base.I32_rotr(e, int32(24))&bq | base.I32_rotr(e&bq, int32(8))
	*(*int32)(unsafe.Add(a, uint32(dR))) = br
	dS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bs = br
	bt = bp
	bu = dS + 4
ab:
	au = bs
	av = bt
	A = bu
e:
	dT = m.G1
	if dT == 0 {
		goto ac
	}
	h = au
	ae = av
ad:
	dV = m.G1
	if ae != 0 {
		goto ae
	}
	bw = 1
af:
	if bw != 0 {
		goto ag
	}
ah:
	dZ = m.G1
	if dZ == 0 {
		goto ai
	}
	af = A
	aw = ae
aj:
	d0 = m.G1
	if af != 0 {
		goto ak
	}
	by = 1
al:
	if by != 0 {
		goto am
	}
an:
	d3 = m.G1
	if d3 == 0 {
		goto ao
	}
	ay = af
	x = h
	t = aw
ap:
	d9 = m.G1
	if d9 != 0 {
		goto aq
	}
	ag = base.B2i32(ay&3145728 == 1048576)
ar:
	ea = m.G1
	if ea == 0 {
		goto as
	}
	ah = ag
at:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(f == 7) != 0 {
		goto au
	}
	aj = ah
av:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(f == 8) != 0 {
		goto aw
	}
	aJ = d
ax:
	fq = m.G1
	if fq == 0 {
		goto ay
	}
	b0 = x
az:
	i = aJ
	P = aj
	E = b0
c:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(f == 9) != 0 {
		goto aA
	}
aB:
	fu = m.G1
	if fu == 0 {
		goto aC
	}
	Q = P
	r = E
aD:
	fw = m.G1
	if Q != 0 {
		goto aE
	}
	b2 = 1
aF:
	if b2 != 0 {
		goto aG
	}
aH:
	fA = m.G1
	fB = m.G1
	if fB != 0 {
		goto aI
	}
	if r == 0 {
		goto b
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b3 = base.B2i32(uint32(r) <= uint32(fC-fD))
aJ:
	if b3 != 0 {
		goto aK
	}
	b4 = 1
aL:
	if b4 != 0 {
		goto aM
	}
aN:
	fG = m.G1
	if fG == 0 {
		goto aO
	}
b:
	fM = m.G1
	if fM == 0 {
		goto aP
	}
aQ:
	m.StepsLeft = c
	return
o:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 28
	cd = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(w)))
	cf = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(w)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b = ce
	d = ck
	aL = cf
	aM = cg
	S = ch
	aN = ci
	T = cj
	goto p
a:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = p
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = o
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 28
	m.StepsLeft = c
	return
q:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	f = cr
	goto r
s:
	ct = m.G0
	aO = ct - 16
	m.G0 = aO
	cu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	F = base.B2i32(cv != 1)
	e = cu
	u = aO
	goto t
u:
	aP = cw
	goto v
w:
	cx = m.G1
	aQ = 0
	if base.B2i32(cx == aQ)|base.B2i32(f == aQ) != 0 {
		goto aR
	}
aS:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 1) != 0 {
		goto aT
	}
aU:
	dl = m.G1
	if dl == 0 {
		goto b
	}
	goto x
aR:
	m.StepsLeft = c - 1
	Fn1461(m, b, e)
	a = m.M
	c = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		j = d
		k = F
		l = e
		n = S
		o = T
		p = 0
		goto a
	}
	goto aS
aT:
	U = 0
	cA = m.G1
	if cA == 2 {
		goto aV
	}
	q = b
	v = d
	aR = U
	aS = U
	aT = U
aW:
	cK = m.G1
	if cK == 2 {
		goto aX
	}
	ao = U
aY:
	cR = m.G1
	if cR == 0 {
		goto aZ
	}
	H = aR
	s = aS
	V = aT
a0:
	cU = m.G1
	if V != 0 {
		goto a1
	}
	aV = 1
a2:
	if aV != 0 {
		goto a3
	}
a4:
	cY = m.G1
	cZ = m.G1
	if cZ != 0 {
		goto a5
	}
	if s == 0 {
		goto d
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aX = base.B2i32(uint32(s) <= uint32(c0-c1))
a6:
	if aX != 0 {
		goto a7
	}
	aY = 1
a8:
	if aY != 0 {
		goto a9
	}
ba:
	c4 = m.G1
	if c4 == 0 {
		goto bb
	}
d:
	da = m.G1
	if da == 0 {
		goto bc
	}
f:
	a3 = 1
	dk = m.G1
	if dk == a3 {
		j = d
		k = F
		l = e
		n = S
		o = T
		p = a3
		goto a
	}
	goto aU
aV:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 20
	cE = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(G)))
	cG = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(G)+16))
	q = cF
	v = cG
	aR = cJ
	aS = cH
	aT = cI
	goto aW
g:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = a2
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(J))) = q
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = H
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 20
	goto f
aX:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	ao = cQ
	goto aY
aZ:
	cS = m.G0
	ap = cS - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = v
	aU = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(q)+68))
	H = ap
	s = aU
	V = base.B2i32(uint32(aU) <= uint32(cT))
	goto a0
a1:
	aV = cU
	goto a2
a3:
	cV = m.G1
	aW = 0
	if base.B2i32(cV == aW)|base.B2i32(ao == aW) != 0 {
		goto bd
	}
be:
	cX = m.G1
	if cX == 0 {
		goto d
	}
	goto a4
bd:
	m.StepsLeft = c - 1
	Fn1420(m, q, v)
	a = m.M
	c = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		a2 = 0
		goto g
	}
	goto be
a5:
	aX = V
	goto a6
a7:
	aY = cY
	goto a8
a9:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(ao == 1) != 0 {
		goto bf
	}
bg:
	goto ba
bf:
	aq = 1
	m.StepsLeft = c - 1
	Fn1422(m, q, 0, s, aq)
	a = m.M
	c = m.StepsLeft
	c3 = m.G1
	if c3 == aq {
		a2 = aq
		goto g
	}
	goto bg
bb:
	aZ = v + 16
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if c5&32 != 0 {
		goto bh
	}
	a0 = aZ
bi:
	ar = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if uint32(ar) < uint32(s) {
		goto bj
	}
	I = s
bk:
	if I != 0 {
		goto bl
	}
bm:
	if uint32(s) <= uint32(ar) {
		goto h
	}
	a1 = s - I
	if a1 == 0 {
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	base.MemoryFill(m, c8+I, int32(0), a1)
h:
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = s + c9
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = H + 12
	goto d
bh:
	c6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = c6
	goto bi
bj:
	I = ar
	goto bk
bl:
	c7 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	base.MemoryCopy(m, c7, a0, I)
	goto bm
bc:
	m.G0 = H + 16
	goto f
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = int32(uint32(a4)>>22) & 127
	dn = *(*int32)(unsafe.Add(a, _consts[20]))
	as = a4
	W = a5
	g = base.B2i32(a5 != dn)
	goto z
A:
	if g != 0 {
		ay = as
		x = e
		t = W
		goto ap
	}
	X = base.B2i32(255 < uint32(e))
	goto B
C:
	if X != 0 {
		bd = X
		be = W
		goto J
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = a6
	Z = base.B2i32(1 < uint32(dq-a6))
	goto D
E:
	a7 = dr
	goto F
G:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(f == 2) != 0 {
		goto bn
	}
bo:
	du = m.G1
	if du != 0 {
		goto bp
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ba = dv
bq:
	aa = ba
	goto H
bn:
	a8 = 2
	a9 = 1
	m.StepsLeft = c - 1
	Fn1422(m, b, 0, a8, a9)
	a = m.M
	c = m.StepsLeft
	dt = m.G1
	if dt == a9 {
		j = d
		k = Y
		l = e
		n = Z
		o = g
		p = a8
		goto a
	}
	goto bo
bp:
	ba = Y
	goto bq
I:
	bb = 1
	bc = aa + bb
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	dx = 196
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(dx)
	dy = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(dy))) = uint8(e)
	dz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	au = e
	av = bc
	A = dz + bb
	goto e
K:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ab = dB - dC
	K = base.B2i32(65535 < uint32(e))
	goto L
M:
	if K != 0 {
		at = ab
		goto T
	}
	ac = base.B2i32(2 < uint32(ab))
	goto N
O:
	bf = dE
	goto P
Q:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(f == 3) != 0 {
		goto br
	}
bs:
	goto R
br:
	bg = 3
	bh = 1
	m.StepsLeft = c - 1
	Fn1422(m, b, 0, bg, bh)
	a = m.M
	c = m.StepsLeft
	dG = m.G1
	if dG == bh {
		j = d
		k = ac
		l = e
		n = K
		o = g
		p = bg
		goto a
	}
	goto bs
S:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bj = bi + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bj
	dI = 197
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(dI)
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bk = 8
	bl = (e<<(uint(bk)%32) | int32(uint32(e)>>(uint(bk)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(dJ))) = uint16(bl)
	dK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	au = bl
	av = bj
	A = dK + 2
	goto e
U:
	ad = at
	goto V
W:
	bm = dL
	goto X
Y:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 4) != 0 {
		goto bt
	}
bu:
	goto Z
bt:
	bn = 1
	m.StepsLeft = c - 1
	Fn1422(m, b, 0, 5, bn)
	a = m.M
	c = m.StepsLeft
	dO = m.G1
	if dO == bn {
		j = d
		k = ad
		l = e
		n = K
		o = g
		p = 4
		goto a
	}
	goto bu
aa:
	bs = e
	bt = K
	bu = ad
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	dU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	bv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = bv
	ae = base.B2i32(uint32(bv) <= uint32(dU))
	goto ad
ae:
	bw = dV
	goto af
ag:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(f == 5) != 0 {
		goto bv
	}
bw:
	dY = m.G1
	if dY == 0 {
		goto b
	}
	goto ah
bv:
	m.StepsLeft = c - 1
	Fn1420(m, b, d)
	a = m.M
	c = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		j = d
		k = A
		l = h
		n = ae
		o = g
		p = 5
		goto a
	}
	goto bw
ai:
	if h == 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	af = base.B2i32(uint32(h) <= uint32(bx-A))
	aw = bx
	goto aj
ak:
	by = d0
	goto al
am:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(f == 6) != 0 {
		goto bx
	}
by:
	goto an
bx:
	bz = 1
	m.StepsLeft = c - 1
	Fn1422(m, b, 0, h, bz)
	a = m.M
	c = m.StepsLeft
	d2 = m.G1
	if d2 == bz {
		j = d
		k = af
		l = h
		n = aw
		o = g
		p = 6
		goto a
	}
	goto by
ao:
	bA = d + 16
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if d4&32 != 0 {
		goto bz
	}
	bB = bA
bA:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(ax) < uint32(h) {
		goto bB
	}
	L = h
bC:
	if L != 0 {
		goto bD
	}
bE:
	if uint32(h) <= uint32(ax) {
		goto i
	}
	bC = h - L
	if bC == 0 {
		goto i
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryFill(m, L+d7, int32(0), bC)
i:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + d8
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = u + 12
	goto b
bz:
	d5 = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = d5
	goto bA
bB:
	L = ax
	goto bC
bD:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, d6, bB, L)
	goto bE
aq:
	ag = ay
	goto ar
as:
	if ag != 0 {
		i = d
		P = ag
		E = x
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, _consts[21]))
	eb = base.B2i32(t == bD)
	if t == bD {
		i = d
		P = eb
		E = x
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, _consts[22]))
	ec = base.B2i32(t == bE)
	if t == bE {
		i = d
		P = ec
		E = x
		goto c
	}
	ed = *(*int32)(unsafe.Add(a, _consts[13]))
	ah = ed
	goto at
au:
	bF = 0
	ef = m.G1
	if ef == 2 {
		goto bF
	}
	ai = ah
	bH = bF
bG:
	em = m.G1
	if em == 2 {
		goto bH
	}
	bI = bF
bI:
	et = m.G1
	if et == 0 {
		goto bJ
	}
	N = bH
bK:
	ev = m.G1
	if ev == 0 {
		goto bL
	}
	aB = ai
bM:
	ey = m.G1
	bM = 0
	if base.B2i32(ey == bM)|base.B2i32(bI == bM) != 0 {
		goto bN
	}
bO:
	eA = m.G1
	if eA == 0 {
		goto bP
	}
	aC = aB
j:
	eB = m.G1
	if eB == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eL = m.G1
	if eL == 1 {
		j = d
		k = ah
		l = x
		n = t
		o = g
		p = 7
		goto a
	}
	aj = bO
	goto av
bF:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 8
	ej = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(bG)))
	el = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	ai = ek
	bH = el
	goto bG
bR:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = 0
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aB
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = N
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 8
	bO = 0
	goto k
bH:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	bI = es
	goto bI
bJ:
	eu = m.G0
	bJ = eu - 16
	m.G0 = bJ
	N = bJ
	goto bK
bL:
	if ai == 0 {
		goto bS
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ai+68)))
	az = ew & 16777215
	bK = base.B2i32(255 < uint32(az))
	if bK == 0 {
		goto bT
	}
	bL = bK
bU:
	*(*int32)(unsafe.Add(a, uint32(N))) = az
	aB = bL
	goto bM
bS:
	aC = 2
	goto j
bT:
	ex = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = c - 1
	aA = Fn3081(m, ex, az)
	a = m.M
	c = m.StepsLeft
	if aA != 2 {
		aC = aA
		goto j
	}
	bL = aA
	goto bU
bN:
	m.StepsLeft = c - 1
	Fn4007(m, 16795137, N)
	a = m.M
	c = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		goto bR
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	m.G0 = N + 16
	bO = aC
	goto k
aw:
	ak = 0
	bP = 2
	eN = m.G1
	if eN == bP {
		goto bV
	}
	O = d
	aD = aj
	al = ak
	aE = bP
	bQ = ak
	bR = ak
bW:
	eY = m.G1
	if eY == 2 {
		goto bX
	}
	aF = ak
bY:
	e5 = m.G1
	if e5 == 0 {
		goto bZ
	}
	am = aD
	an = bQ
	aG = bR
b0:
	e7 = m.G1
	bS = 0
	if base.B2i32(e7 == bS)|base.B2i32(aF == bS) != 0 {
		goto b1
	}
	aH = am
b2:
	fa = m.G1
	if fa == 0 {
		goto b3
	}
	aI = al
b4:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(aF == 1) != 0 {
		goto b5
	}
	bV = O
b6:
	ff = m.G1
	if ff == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fp = m.G1
	if fp == 1 {
		j = d
		k = aj
		l = x
		n = t
		o = g
		p = 8
		goto a
	}
	aJ = bZ
	goto ax
bV:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 24
	eR = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(B)))
	eT = *(*int32)(unsafe.Add(a, uint32(B)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(B)+16))
	eW = *(*int32)(unsafe.Add(a, uint32(B)+20))
	eX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	O = eS
	aD = eX
	al = eT
	aE = eU
	bQ = eV
	bR = eW
	goto bW
m:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = bY
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(D))) = O
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = aG
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 24
	bZ = 0
	goto l
bX:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	aF = e4
	goto bY
bZ:
	e6 = m.G0
	C = e6 - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = O
	am = C + 12
	an = C
	aG = C + 8
	goto b0
b1:
	bT = 1
	m.StepsLeft = c - 1
	e8 = Fn8356(m, bT, am, aG, al, aE)
	a = m.M
	c = m.StepsLeft
	e9 = m.G1
	if e9 == bT {
		bW = am
		bX = al
		bY = 0
		goto m
	}
	aH = e8
	goto b2
b3:
	fb = *(*int32)(unsafe.Add(a, uint32(an)+8))
	aI = fb
	goto b4
b5:
	m.StepsLeft = c - 1
	fd = Fn8357(m, aI, O, aH)
	a = m.M
	c = m.StepsLeft
	bU = 1
	fe = m.G1
	if fe == bU {
		bW = aH
		bX = aI
		bY = bU
		goto m
	}
	bV = fd
	goto b6
b7:
	m.G0 = an + 16
	bZ = bV
	goto l
ay:
	fr = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	b0 = fr
	goto az
aA:
	m.StepsLeft = c - 1
	Fn1461(m, b, E)
	a = m.M
	c = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		j = i
		k = P
		l = E
		n = t
		o = g
		p = 9
		goto a
	}
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = i
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Q = base.B2i32(uint32(b1) <= uint32(fv))
	r = b1
	goto aD
aE:
	b2 = fw
	goto aF
aG:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(f == 10) != 0 {
		goto b8
	}
b9:
	fz = m.G1
	if fz == 0 {
		goto b
	}
	goto aH
b8:
	m.StepsLeft = c - 1
	Fn1420(m, b, i)
	a = m.M
	c = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		j = i
		k = Q
		l = r
		n = t
		o = g
		p = 10
		goto a
	}
	goto b9
aI:
	b3 = Q
	goto aJ
aK:
	b4 = fA
	goto aL
aM:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(f == 11) != 0 {
		goto ca
	}
cb:
	goto aN
ca:
	b5 = 1
	m.StepsLeft = c - 1
	Fn1422(m, b, 0, r, b5)
	a = m.M
	c = m.StepsLeft
	fF = m.G1
	if fF == b5 {
		j = i
		k = Q
		l = r
		n = t
		o = g
		p = 11
		goto a
	}
	goto cb
aO:
	b6 = i + 16
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if fH&32 != 0 {
		goto cc
	}
	b7 = b6
cd:
	aK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(aK) < uint32(r) {
		goto ce
	}
	R = r
cf:
	if R != 0 {
		goto cg
	}
ch:
	if uint32(r) <= uint32(aK) {
		goto n
	}
	b8 = r - R
	if b8 == 0 {
		goto n
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryFill(m, R+fK, int32(0), b8)
n:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + fL
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = u + 12
	goto b
cc:
	fI = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = fI
	goto cd
ce:
	R = aK
	goto cf
cg:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, fJ, b7, R)
	goto ch
aP:
	m.G0 = u + 16
	goto aQ
}
func Fn1748(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, b3, b4, b5, b6, b7, g, b8, b9, ca, cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, k, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, ck int32
	var cl, cm, cn, co, cp, cq, q, cr, cs, bd, P, ct, cu, aj, ak, S int32
	var T, be, cv, bf, bg, bh, aD, aE, bi, bj, h, r, al, s, cw, bk int32
	var t, bl, bm, bn, am, bo, u, l, bp, cx, bq, cy, aF, v, cz, aG int32
	var aH, br, cA, z, A, aI, bs, bt, bu, cB, bv, aJ, bw, aK, aL, aM int32
	var cC, bx, an, by, aN, bz, B, bA, bB, cD, cE, ao, U, aO, cF, bC int32
	var bD, cG, cH, V, cI, cJ, ap, cK, cL, bE, cM, W, cN, X, bF, aP int32
	var bG, bH, Y, cO, cP, bI, Z, aq, ar, cQ, cR, cS, aQ, aR, aS, C int32
	var cT, cU, cV, cW, as, at, D, cX, cY, cZ, n, c0, c1, aa, ab, c2 int32
	var c3, d, c4, c5, p, c6, c7, Q, bJ, aT, bK, bL, ac, c8, c9, bM int32
	var au, aU, aV, da, db, E, w, c, j, dc, aW, bN, bO, bP, bQ, aX int32
	var dd, de, bR, bS, bT, aY, R, av, df, dg, dh, di, aw, ad, dj, dk int32
	var dl, o, dm, ax, dn, ae, ay, do, dp, e, dq, dr, x, ds, dt, y int32
	var aZ, du, bU, bV, af, dv, dw, bW, a0, az, a1, dx, dy, aA, aB, aC int32
	var dz, bX, bY, ag, dA, dB, dC, F, G, H, I, J, K, L, N, O int32
	var dD, dE, dF, dG, dH, dI, i, dJ, dK, dL int32
	var dM, dN, dO, dP, bZ, dQ, ah, dR, b0, dS, dT, b1, dU, ai, dV, b2 int64
	var dW int64
	f = 0
	b3 = m.G1
	if b3 == 2 {
		goto g
	}
	k = l0
	a2 = f
	a3 = f
	a4 = f
	a5 = f
	a6 = f
	a7 = f
	a8 = f
	a9 = f
	ba = f
	bb = f
	bc = f
h:
	ck = m.G1
	if ck == 2 {
		goto i
	}
	q = f
j:
	cr = m.G1
	if cr == 0 {
		goto k
	}
	aE = a2
	bi = a3
	bj = a4
	h = a5
	r = a6
	al = a8
	s = bc
l:
	cw = m.G1
	if cw == 0 {
		goto m
	}
	t = a7
	bl = a9
	bm = ba
n:
	bn = aE
	am = bi
	bo = bj
	u = bl
	l = bm
	bp = bb
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = m.G1
	if cx == 0 {
		goto p
	}
	aF = bn
	v = bp
q:
	cz = m.G1
	if cz == 0 {
		goto r
	}
	ao = aF
	U = am
	aO = bo
s:
	cF = m.G1
	bC = 0
	if base.B2i32(cF == bC)|base.B2i32(q == bC) != 0 {
		goto t
	}
	V = aO
u:
	cI = m.G1
	if cI == 0 {
		goto v
	}
	ap = ao
w:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(q == 1) != 0 {
		goto x
	}
	W = V
y:
	cN = m.G1
	if cN == 0 {
		goto z
	}
	Z = ap
	aq = U
	ar = u
A:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(q == 2) != 0 {
		goto B
	}
C:
	cS = m.G1
	if cS == 0 {
		E = Z
		w = aq
		c = W
		j = ar
		goto b
	}
	aQ = Z
	aR = aq
	aS = W
	C = ar
f:
	cT = m.G1
	if cT == 0 {
		goto D
	}
	as = aQ
	at = aR
	D = aS
E:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(q == 3) != 0 {
		goto F
	}
	n = at
G:
	c0 = m.G1
	if c0 == 0 {
		goto H
	}
	au = as
	aU = n
	aV = C
I:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(q == 4) != 0 {
		goto J
	}
K:
	E = au
	w = aU
	c = D
	j = aV
b:
	dc = m.G1
	if dc == 0 {
		goto L
	}
	bQ = E
	aX = l
M:
	dd = m.G1
	if dd == 0 {
		goto N
	}
	bR = k
O:
	bS = bR
	bT = bQ
	aY = w
	R = t
	av = s
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = m.G1
	if df == 0 {
		goto Q
	}
	aw = bS
	ad = bT
R:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(q == 5) != 0 {
		goto S
	}
	o = aY
T:
	dm = m.G1
	if dm != 0 {
		goto U
	}
	ax = base.B2i32(o == 0)
V:
	dn = m.G1
	if dn == 0 {
		goto W
	}
	a0 = ax
	az = ad
	a1 = o
X:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(q == 6) != 0 {
		goto Y
	}
Z:
	aA = a0
	aB = az
	aC = a1
e:
	dz = m.G1
	if dz == 0 {
		goto aa
	}
ab:
	ag = c
d:
	dA = m.G1
	if dA == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 48
	b7 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cg = *(*int32)(unsafe.Add(a, uint32(g)+36))
	ch = *(*int32)(unsafe.Add(a, uint32(g)+40))
	ci = *(*int32)(unsafe.Add(a, uint32(g)+44))
	cj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	k = b8
	a2 = b9
	a3 = cj
	a4 = ca
	a5 = cb
	a6 = cc
	a7 = cd
	a8 = ce
	a9 = cf
	ba = cg
	bb = ch
	bc = ci
	goto h
a:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = O
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = al
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = N
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 48
	m.StepsLeft = b
	return 0
i:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	q = cq
	goto j
k:
	cs = m.G0
	bd = cs - 16
	m.G0 = bd
	P = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(P)+21)))
	cu = ct | 4
	*(*uint8)(unsafe.Add(a, uint32(P)+21)) = uint8(cu)
	aj = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dM = int64(*(*uint32)(unsafe.Add(a, uint32(P)+156)))
	dN = *(*int64)(unsafe.Add(a, uint32(P)+168))
	dO = base.I64_div_s(dM, dN)
	ak = base.I32_wrap_i64(dO)
	S = (aj - 1) & (0 - ak)
	T = *(*int32)(unsafe.Add(a, uint32(P)+28))
	if uint32(T) < uint32(aj) {
		goto ad
	}
	be = T - S
	cv = base.B2i32(uint32(T) < uint32(ak+S))
	if uint32(T) < uint32(ak+S) {
		goto ae
	}
	bf = ak
af:
	bg = cv
	bh = be
	aD = bf
ag:
	aE = base.B2i32(0 < aD)
	bi = bg
	bj = bh
	h = P
	r = bd
	al = S
	s = aD
	goto l
ad:
	bg = T
	bh = aj
	aD = aj - S
	goto ag
ae:
	bf = be
	goto af
m:
	if aE != 0 {
		bk = 0
		t = al + 1
		bl = bk
		bm = bk
		goto n
	}
	ag = 0
	goto d
p:
	bq = t + l
	cy = *(*int32)(unsafe.Add(a, uint32(k)+24))
	aF = base.B2i32(bq == cy)
	v = bq
	goto q
r:
	if aF != 0 {
		B = am
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if aG == 0 {
		B = am
		goto c
	}
	aH = al + l
	br = *(*int32)(unsafe.Add(a, uint32(aG)))
	cA = base.B2i32(uint32(br) <= uint32(aH))
	if uint32(br) <= uint32(aH) {
		B = cA
		goto c
	}
	z = aH
	A = aG
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aI == 0 {
		goto ai
	}
	bs = base.I32_div_u_s(z, aI)
	bt = A + bs<<2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if bu != 0 {
		z = z - bs*aI
		A = bu
		goto ah
	}
	B = bt
c:
	bA = 0
	bB = *(*int32)(unsafe.Add(a, uint32(h)+164))
	cD = base.B2i32(v == bB)
	if v == bB {
		E = cD
		w = B
		c = bA
		j = u
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(h)+220))
	ao = r + 12
	U = cE
	aO = bA
	goto s
ai:
	cB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 4001 <= uint32(cB) {
		goto aj
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(z)>>3))+12)))
	bz = int32(uint32(aN)>>(uint(z&7)%32)) & 1
	if bz != 0 {
		aQ = bz
		aR = aN
		aS = A
		C = u
		goto f
	}
	B = aN
	goto c
aj:
	bv = A + 12
	aJ = base.I32_rem_u_s(z, int32(125))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+aJ<<2)))
	if bw == 0 {
		B = aJ
		goto c
	}
	aK = z + 1
	aL = aJ
	aM = bw
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = base.B2i32(aK == aM)
	if aK == aM {
		aQ = aK
		aR = aL
		aS = cC
		C = u
		goto f
	}
	bx = aL + 1
	if bx == 125 {
		goto al
	}
	an = bx
am:
	by = *(*int32)(unsafe.Add(a, uint32(bv+an<<2)))
	if by != 0 {
		aL = an
		aM = by
		goto ak
	}
	B = an
	goto c
al:
	an = 0
	goto am
t:
	bD = 0
	m.StepsLeft = b - 1
	cG = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, v, ao, bD)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		F = k
		G = ao
		H = U
		I = aO
		J = t
		K = u
		L = l
		N = s
		O = bD
		goto a
	}
	V = cG
	goto u
v:
	if V != 0 {
		ag = V
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ap = cJ
	goto w
x:
	m.StepsLeft = b - 1
	cL = Fn1749(m, ap)
	a = m.M
	b = m.StepsLeft
	bE = 1
	cM = m.G1
	if cM == bE {
		F = k
		G = ap
		H = U
		I = V
		J = t
		K = u
		L = l
		N = s
		O = bE
		goto a
	}
	W = cL
	goto y
z:
	X = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(X)+28)))
	if bF&8 != 0 {
		goto an
	}
	aP = u
ao:
	bG = 0
	bH = base.B2i32(bF&32 == bG)
	if bH == bG {
		goto ap
	}
	Z = X
	aq = bH
	ar = aP
	goto A
an:
	aP = 1
	goto ao
ap:
	Y = *(*int32)(unsafe.Add(a, uint32(X)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(Y)+144))
	*(*int32)(unsafe.Add(a, uint32(Y)+144)) = X
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(Y)+128))
	bI = cP - 1
	*(*int32)(unsafe.Add(a, uint32(Y)+128)) = bI
	E = bI
	w = Y
	c = W
	j = aP
	goto b
B:
	m.StepsLeft = b - 1
	Fn1713(m, Z)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		F = k
		G = Z
		H = aq
		I = W
		J = t
		K = ar
		L = l
		N = s
		O = 2
		goto a
	}
	goto C
D:
	cU = *(*int32)(unsafe.Add(a, uint32(h)+228))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+52))
	cW = *(*int32)(unsafe.Add(a, _consts[24]))
	as = cV
	at = cW
	D = 0
	goto E
F:
	m.StepsLeft = b - 1
	cY = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, as, v, 0)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		F = k
		G = as
		H = at
		I = D
		J = t
		K = C
		L = l
		N = s
		O = 3
		goto a
	}
	n = cY
	goto G
H:
	c1 = base.B2i32(n == 0)
	if n == 0 {
		E = c1
		w = n
		c = D
		j = C
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)+228))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if c2 != 0 {
		goto aq
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = c3
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ah
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ah
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ah
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ah
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 48
	c5 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(c5)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c4
	p = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c6 == 0 {
		d = p
		goto ar
	}
	dR = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	b0 = 1
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = dR + b0
	dS = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = dS + b0
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	c7 = base.B2i32(p == 0)
	if p == 0 {
		E = p
		w = c7
		c = D
		j = C
		goto b
	}
	Q = p
as:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+28)))
	if bJ&8 != 0 {
		goto at
	}
	aT = C
au:
	bK = 0
	bL = base.B2i32(bJ&32 == bK)
	if bL == bK {
		goto av
	}
	au = Q
	aU = bL
	aV = aT
	goto I
aq:
	dP = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	bZ = 1
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = dP + bZ
	dQ = *(*int64)(unsafe.Add(a, uint32(ab)+32))
	*(*int64)(unsafe.Add(a, uint32(ab)+32)) = dQ + bZ
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ab
	Q = ab
	goto as
at:
	aT = 1
	goto au
av:
	ac = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	c8 = *(*int32)(unsafe.Add(a, uint32(ac)+144))
	*(*int32)(unsafe.Add(a, uint32(ac)+144)) = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)+128))
	bM = c9 - 1
	*(*int32)(unsafe.Add(a, uint32(ac)+128)) = bM
	E = bM
	w = ac
	c = D
	j = aT
	goto b
J:
	m.StepsLeft = b - 1
	Fn1713(m, au)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		F = k
		G = au
		H = aU
		I = D
		J = t
		K = aV
		L = l
		N = s
		O = 4
		goto a
	}
	goto K
L:
	aW = l + 1
	bN = base.B2i32(s <= aW)
	if bN == 0 {
		goto aw
	}
	bP = bN
ax:
	bQ = bP
	aX = aW
	goto M
aw:
	bO = base.B2i32(c == 0)
	if c == 0 {
		bn = bO
		am = w
		bo = c
		u = j
		l = aW
		bp = v
		goto o
	}
	bP = bO
	goto ax
N:
	if c != 0 {
		ag = c
		goto d
	}
	de = base.B2i32(j == 0)
	if j == 0 {
		ag = c
		goto d
	}
	bR = de
	goto O
Q:
	dg = *(*int32)(unsafe.Add(a, _consts[24]))
	dh = *(*int32)(unsafe.Add(a, uint32(h)+228))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+52))
	aw = di
	ad = dg
	goto R
S:
	m.StepsLeft = b - 1
	dk = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, aw, R, 0)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		F = aw
		G = ad
		H = aY
		I = c
		J = R
		K = j
		L = aX
		N = av
		O = 5
		goto a
	}
	o = dk
	goto T
U:
	ax = aw
	goto V
W:
	if ax != 0 {
		aA = ax
		aB = ad
		aC = o
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)+228))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+4))
	do = *(*int32)(unsafe.Add(a, uint32(ay)))
	if do != 0 {
		goto ay
	}
	dp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = dp
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ai
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ai
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ai
	dq = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = ai
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 48
	dr = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(dr)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dq
	x = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(x)))
	if ds == 0 {
		e = x
		goto az
	}
	dV = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	b2 = 1
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = dV + b2
	dW = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = dW + b2
	dt = base.B2i32(x == 0)
	if x == 0 {
		aA = dt
		aB = x
		aC = o
		goto e
	}
	y = x
aA:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(y)+28)))
	du = aZ | 8
	*(*uint16)(unsafe.Add(a, uint32(y)+28)) = uint16(du)
	bU = 0
	bV = base.B2i32(aZ&32 == bU)
	if bV == bU {
		goto aB
	}
	a0 = bV
	az = y
	a1 = aZ
	goto X
ay:
	dT = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	b1 = 1
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = dT + b1
	dU = *(*int64)(unsafe.Add(a, uint32(ay)+32))
	*(*int64)(unsafe.Add(a, uint32(ay)+32)) = dU + b1
	y = ay
	goto aA
aB:
	af = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(af)+144))
	*(*int32)(unsafe.Add(a, uint32(af)+144)) = y
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(af)+128))
	bW = dw - 1
	*(*int32)(unsafe.Add(a, uint32(af)+128)) = bW
	aA = bW
	aB = y
	aC = af
	goto e
Y:
	m.StepsLeft = b - 1
	Fn1713(m, az)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		F = a0
		G = az
		H = a1
		I = c
		J = R
		K = j
		L = aX
		N = av
		O = 6
		goto a
	}
	goto Z
aa:
	bX = 1
	bY = av - bX
	if bY != 0 {
		bS = aA
		bT = aB
		aY = aC
		R = R + bX
		av = bY
		goto P
	}
	goto ab
ac:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+21)))
	dC = dB & 251
	*(*uint8)(unsafe.Add(a, uint32(h)+21)) = uint8(dC)
	m.G0 = r + 16
	m.StepsLeft = b
	return ag
}
func Fn1920(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, br, bs, bt, bu, bv, g, bw, bx, by, bz, bA, bB, bC, bD, c int32
	var t, az, aA, aB, w, aC, l, bE, bF, bG, bH, bI, bJ, bK, h, bL int32
	var bM, aD, aE, E, ae, b, af, bN, bO, F, e, bP, bQ, u, ag, bR int32
	var bS, G, bT, aF, bU, bV, H, I, x, bW, aG, bX, bY, y, bZ, aH int32
	var b0, aI, aJ, aK, aL, b1, b2, b3, J, K, L, b4, b5, aM, b6, aN int32
	var N, aO, aP, b7, b8, b9, aQ, aR, n, f, ah, ca, cb, O, cc, aS int32
	var cd, ce, P, Q, z, cf, cg, ch, A, ci, aT, cj, aU, aV, aW, ai int32
	var ck, cl, cm, R, S, T, cn, co, cp, aX, U, aY, aZ, a0, cq, a1 int32
	var a2, a3, a4, a5, cr, cs, aj, a6, B, V, ct, cu, ak, al, am, cv int32
	var cw, W, cx, an, a7, cy, cz, cA, X, i, Y, cB, cC, cD, v, cE int32
	var cF, a8, cG, a9, ba, bb, bc, cH, cI, cJ, Z, aa, ab, cK, cL, cM int32
	var bd, ac, ao, ap, cN, be, bf, bg, aq, cO, bh, ar, as, at, cP, au int32
	var cQ, bi, bj, C, av, ad, cR, cS, bk, aw, cT, bl, cU, cV, cW, bm int32
	var cX, ax, cY, cZ, ay, c0, c1, bn, D, c2, o, p, q, r, s, c3 int32
	var c4, c5, c6, c7, c8, j, c9, da, db int32
	var bo, bp, bq int64
	k = 0
	br = m.G1
	if br == 2 {
		goto h
	}
	c = l0
	t = l1
	az = k
	aA = k
	aB = k
	w = k
	aC = k
	l = k
i:
	bE = m.G1
	if bE == 2 {
		goto j
	}
	h = k
k:
	bL = m.G1
	if bL == 0 {
		goto l
	}
	E = az
	ae = aA
	b = aB
	af = aC
m:
	bN = m.G1
	if bN == 0 {
		goto n
	}
	F = ae
	e = af
o:
	bP = m.G1
	if bP == 0 {
		goto p
	}
	u = E
	ag = F
q:
	bR = m.G1
	if bR == 0 {
		goto r
	}
	G = ag
	bp = 0
s:
	bT = m.G1
	if bT == 0 {
		goto t
	}
	H = u
	I = G
	x = w
u:
	bW = m.G1
	aG = 0
	if base.B2i32(bW == aG)|base.B2i32(h == aG) != 0 {
		goto v
	}
	y = H
w:
	bZ = m.G1
	if bZ == 0 {
		goto x
	}
	aJ = y
	aK = I
	aL = x
y:
	b1 = m.G1
	if b1 == 0 {
		goto z
	}
	J = aJ
	K = aK
	L = aL
A:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(h == 1) != 0 {
		goto B
	}
	aN = J
C:
	N = aN
	aO = K
	aP = L
D:
	b7 = m.G1
	if b7 == 0 {
		goto E
	}
	aQ = N
	aR = aO
F:
	n = aQ
	f = aR
	ah = aP
c:
	ca = m.G1
	if ca == 0 {
		goto G
	}
	O = ah
H:
	cc = m.G1
	if cc == 0 {
		goto I
	}
	P = n
	Q = O
	z = l
J:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(h == 2) != 0 {
		goto K
	}
	A = P
L:
	ci = m.G1
	if ci == 0 {
		goto M
	}
	aV = A
	aW = Q
	ai = z
N:
	ck = m.G1
	if ck == 0 {
		goto O
	}
	R = aV
	S = f
	T = aW
P:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 3) != 0 {
		goto Q
	}
	aX = R
R:
	U = aX
	aY = S
	aZ = T
	a0 = ai
S:
	cq = m.G1
	if U != 0 {
		goto T
	}
	a1 = 1
U:
	if a1 == 0 {
		ay = U
		goto d
	}
	a2 = U
	a3 = aY
	a4 = aZ
	a5 = a0
V:
	cr = m.G1
	if cr == 0 {
		goto W
	}
X:
	aj = a2
	a6 = a3
	B = a4
	V = a5
Y:
	ct = m.G1
	if ct == 0 {
		goto Z
	}
	al = aj
	am = a6
aa:
	cv = m.G1
	if cv == 0 {
		goto ab
	}
	W = am
ac:
	cx = m.G1
	if cx == 0 {
		goto ad
	}
	X = al
	i = W
	Y = B
ae:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(h == 4) != 0 {
		goto af
	}
	v = X
ag:
	cE = m.G1
	if cE == 0 {
		goto ah
	}
	ba = v
	bb = i
	bc = Y
ai:
	cH = m.G1
	if cH == 0 {
		goto aj
	}
	Z = ba
	aa = bb
	ab = bc
ak:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(h == 5) != 0 {
		goto al
	}
	bd = Z
am:
	ac = bd
	ao = aa
	ap = ab
an:
	cN = m.G1
	if ac != 0 {
		goto ao
	}
	be = 1
ap:
	if be == 0 {
		ar = ac
		as = ao
		at = ap
		goto e
	}
	bf = ac
	bg = ao
	aq = ap
aq:
	cO = m.G1
	if cO == 0 {
		goto ar
	}
	ar = bf
	as = bg
	at = aq
e:
	cP = m.G1
	if cP != 0 {
		goto as
	}
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(au)
	cQ = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cQ
	bi = 2058
	bj = au
at:
	C = bi
	av = at
	ad = bj
f:
	cR = m.G1
	if cR == 0 {
		goto au
	}
	aw = av
av:
	cT = m.G1
	if aw != 0 {
		goto aw
	}
	bl = 1
ax:
	if bl != 0 {
		goto ay
	}
az:
	cW = m.G1
	if cW|ad == 0 {
		D = C
		goto b
	}
	bm = C
aA:
	cX = m.G1
	if cX == 0 {
		goto aB
	}
	ax = bm
g:
	cY = m.G1
	if cY == 0 {
		goto aC
	}
	ay = ax
d:
	c0 = m.G1
	if c0 == 0 {
		goto aD
	}
	bn = ay
aE:
	D = bn
b:
	c2 = m.G1
	if c2 == 0 {
		goto aF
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
	c = bw
	t = bD
	az = by
	aA = bx
	aB = bz
	w = bA
	aC = bB
	l = bC
	goto i
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = s
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = r
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 32
	m.StepsLeft = d
	return 0
j:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	h = bK
	goto k
l:
	bM = m.G0
	aD = bM - 160
	m.G0 = aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	E = 0
	ae = aE
	b = aD
	af = base.B2i32(aE <= t)
	goto m
n:
	if af != 0 {
		D = E
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = base.B2i32(uint32(ae) < 2)
	e = bO
	goto o
p:
	if F != 0 {
		aj = E
		a6 = F
		B = w
		V = l
		goto Y
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[26]))
	u = bQ
	ag = base.B2i32(t == 1)
	goto q
r:
	if ag != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = 510
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
		bo = base.I64_extend_i32_s(u + 2)
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
		bS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
		G = base.B2i32(bS&3 != 1)
		bp = bo
		goto s
	}
	n = u
	f = e
	ah = w
	goto c
t:
	if G != 0 {
		aJ = u
		aK = G
		aL = w
		goto y
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+29)))
	if aF != 0 {
		n = u
		f = e
		ah = aF
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 510
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 1
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 128
	bV = *(*int32)(unsafe.Add(a, _consts[27]))
	H = bU
	I = b - -64
	x = bV
	goto u
v:
	m.StepsLeft = d - 1
	bX = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, H, 13, I)
	a = m.M
	d = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		o = H
		p = I
		q = x
		r = l
		s = 0
		goto a
	}
	y = bX
	goto w
x:
	if y < 0 {
		ax = y
		goto g
	}
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+29)) = uint8(aH)
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aI = b0 + aH
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aI
	N = y
	aO = aI
	aP = x
	goto D
z:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 96
	b3 = *(*int32)(unsafe.Add(a, _consts[27]))
	J = b2
	K = b + 80
	L = b3
	goto A
B:
	m.StepsLeft = d - 1
	b5 = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, 13, K)
	a = m.M
	d = m.StepsLeft
	aM = 1
	b6 = m.G1
	if b6 == aM {
		o = J
		p = K
		q = L
		r = l
		s = aM
		goto a
	}
	aN = b5
	goto C
E:
	if N != 0 {
		ax = N
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b9 = *(*int32)(unsafe.Add(a, _consts[26]))
	aQ = b9
	aR = b8
	goto F
G:
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_s(n)
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	O = base.B2i32(cb&3 != 1)
	goto H
I:
	if O != 0 {
		aV = n
		aW = O
		ai = l
		goto N
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+29)))
	if aS != 0 {
		a2 = n
		a3 = f
		a4 = aS
		a5 = l
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 510
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_s(n + 2)
	cd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 128
	ce = *(*int32)(unsafe.Add(a, _consts[27]))
	P = cd
	Q = b + 32
	z = ce
	goto J
K:
	m.StepsLeft = d - 1
	cg = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, P, 13, Q)
	a = m.M
	d = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		o = P
		p = f
		q = Q
		r = z
		s = 2
		goto a
	}
	A = cg
	goto L
M:
	if A < 0 {
		ay = A
		goto d
	}
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+29)) = uint8(aT)
	cj = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aU = cj + aT
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aU
	U = A
	aY = f
	aZ = aU
	a0 = z
	goto S
O:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 96
	cm = *(*int32)(unsafe.Add(a, _consts[27]))
	R = cl
	S = b + 48
	T = cm
	goto P
Q:
	m.StepsLeft = d - 1
	co = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, 13, S)
	a = m.M
	d = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		o = R
		p = S
		q = T
		r = ai
		s = 3
		goto a
	}
	aX = co
	goto R
T:
	a1 = cq
	goto U
W:
	cs = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(cs)
	goto X
Z:
	if t != 0 {
		bm = aj
		goto aA
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ak = cu - 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ak
	al = ak
	am = base.B2i32(ak == 0)
	goto aa
ab:
	if am != 0 {
		bq = 0
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = bq
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = bq
		cw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
		W = base.B2i32(cw&3 != 1)
		goto ac
	}
	C = 0
	av = B
	ad = 1
	goto f
ad:
	if W != 0 {
		ba = al
		bb = W
		bc = B
		goto ai
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+29)))
	if a7 != 0 {
		bf = a7
		bg = an
		aq = B
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 510
	cy = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_s(cy + 2)
	cz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 128
	cA = *(*int32)(unsafe.Add(a, _consts[27]))
	X = cz
	i = an
	Y = cA
	goto ae
af:
	m.StepsLeft = d - 1
	cC = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, X, 13, b)
	a = m.M
	d = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		o = X
		p = i
		q = Y
		r = V
		s = 4
		goto a
	}
	v = cC
	goto ag
ah:
	cF = base.B2i32(v < 0)
	if v < 0 {
		ar = v
		as = i
		at = cF
		goto e
	}
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+29)) = uint8(a8)
	cG = *(*int32)(unsafe.Add(a, uint32(i)+24))
	a9 = cG + a8
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = a9
	ac = v
	ao = i
	ap = a9
	goto an
aj:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 96
	cJ = *(*int32)(unsafe.Add(a, _consts[27]))
	Z = cI
	aa = b + 16
	ab = cJ
	goto ak
al:
	m.StepsLeft = d - 1
	cL = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, Z, 13, aa)
	a = m.M
	d = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		o = Z
		p = aa
		q = ab
		r = V
		s = 5
		goto a
	}
	bd = cL
	goto am
ao:
	be = cN
	goto ap
ar:
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(bh)
	C = bh
	av = aq
	ad = 1
	goto f
as:
	bi = ar
	bj = as
	goto at
au:
	cS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bk = cS - 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bk
	aw = bk
	goto av
aw:
	bl = cT
	goto ax
ay:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(h == 6) != 0 {
		goto aG
	}
aH:
	goto az
aG:
	m.StepsLeft = d - 1
	Fn1921(m, c)
	a = m.M
	d = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		o = C
		p = ad
		q = aw
		r = V
		s = 6
		goto a
	}
	goto aH
aB:
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	D = 0
	goto b
aC:
	cZ = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cZ
	D = 2314
	goto b
aD:
	c1 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c1
	bn = 2058
	goto aE
aF:
	m.G0 = b + 160
	m.StepsLeft = d
	return D
}
func Fn2499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, cS, cT, cU, cV, cW, e, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, da, aB, aC, ad, aV, aW, aX, bI, bJ, aY, aZ, a0 int32
	var bK, a1, a2, db, dc, dd, de, df, dg, dh, a3, di, dj, bL, dk, dl int32
	var aD, a4, a5, dm, bM, dn, bN, bO, bP, bQ, f, h, p, j, a6, a7 int32
	var bR, c, bS, n, ae, i, q, v, o, do, bT, aE, k, dp, D, a8 int32
	var bU, bV, bW, dq, bX, dr, bY, bZ, a9, ds, af, ba, d, dt, du, bb int32
	var b0, aF, ag, aG, b1, bc, bd, b2, dv, aH, be, aI, b3, b4, b5, dw int32
	var b6, ah, ai, b7, dx, dy, aj, b8, dz, dA, dB, b9, ca, aJ, aK, cb int32
	var aL, cc, bf, bg, dC, A, s, dD, dE, bh, cd, t, dF, dG, bi, ce int32
	var cf, cg, ch, bj, aM, ci, dH, bk, cj, ck, cl, bl, bm, E, aN, dI int32
	var cm, dJ, dK, dL, ak, bn, bo, dM, cn, u, w, x, y, dN, dO, dP int32
	var dQ, co, dR, aO, dS, dT, cp, bp, bq, aP, cq, br, cr, dU, F, r int32
	var cs, bs, bt, z, G, dV, bu, dW, ct, cu, cv, bv, H, I, dX, dY int32
	var aQ, dZ, d0, d1, aR, d2, d3, aS, d4, aT, d5, d6, d7, cw, cx, d8 int32
	var cy, cz, cA, d9, cB, bw, bx, ea, by, bz, bA, eb, J, K, L, B int32
	var N, O, P, ec, Q, R, C, S, T, U, al, V, W, X, Y, Z int32
	var aa, ed, cC, aU, cD, cE, cF, cG, cH, cI, bB, bC, bD, cJ, bE, cK int32
	var bF, cL, cM, cN, bG, cO, cP, cQ, ee, ef, eg, cR, ab, ac, eh, am int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, ei, ej int32
	var ek, el, em, en, g, eo, ep, eq int32
	var bH int64
	l = 0
	cS = m.G1
	if cS == 2 {
		goto l
	}
	aB = l0
	aC = l1
	ad = l2
	aV = l3
	aW = l
	aX = l
	bI = l
	bJ = l
	aY = l
	aZ = l
	a0 = l
	bK = l
	a1 = l
	a2 = l
m:
	db = m.G1
	if db == 2 {
		goto n
	}
	a3 = l
o:
	di = m.G1
	if di == 0 {
		goto p
	}
	aD = bI
	a4 = bJ
	a5 = bK
q:
	dm = m.G1
	if dm == 0 {
		goto r
	}
	bN = aD
	bO = aZ
	bP = a1
	bQ = a2
s:
	f = aB
	h = aC
	p = ad
	j = aV
	a6 = aW
	a7 = aX
	bR = bN
	c = a4
	bS = aY
	n = bO
	ae = a0
	i = a5
	q = a3
	v = bP
	o = bQ
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = m.G1
	if do == 0 {
		goto u
	}
	aE = bR
	k = bS
v:
	dp = m.G1
	if dp == 0 {
		goto w
	}
	af = a6
	ba = a7
	d = aE
x:
	dt = m.G1
	if dt == 0 {
		goto y
	}
	cc = af
	bf = ba
	bg = ae
z:
	dC = m.G1
	if dC == 0 {
		goto A
	}
	bl = f
	bm = cc
	E = bf
	aN = bg
B:
	dI = m.G1
	cm = 0
	if base.B2i32(dI == cm)|base.B2i32(q == cm) != 0 {
		goto C
	}
D:
	dK = m.G1
	if dK == 0 {
		goto E
	}
	u = bl
	w = bm
	x = E
	y = aN
a:
	dN = m.G1
	if dN == 0 {
		goto F
	}
G:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(q == 1) != 0 {
		goto H
	}
	aO = d
I:
	dS = m.G1
	if dS == 0 {
		goto J
	}
	cp = u
	bp = h
	bq = w
	aP = x
	cq = aO
	br = k
	cr = y
K:
	dU = m.G1
	if dU == 0 {
		goto L
	}
	F = cp
	r = bp
	cs = bq
	bs = aP
	bt = cq
	z = br
	G = cr
M:
	dV = m.G1
	if dV == 0 {
		goto N
	}
	ct = cs
	cu = bs
	cv = bt
O:
	bv = ct
	H = cu
	I = cv
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = m.G1
	if dX == 0 {
		goto Q
	}
	aQ = bv
R:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(q == 2) != 0 {
		goto S
	}
	aR = aQ
T:
	d2 = m.G1
	if d2 == 0 {
		goto U
	}
	aS = aR
V:
	d4 = m.G1
	if d4 == 0 {
		goto W
	}
	aT = aS
X:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(q == 3) != 0 {
		goto Y
	}
	cw = aT
Z:
	cx = cw
aa:
	d8 = m.G1
	if d8 == 0 {
		goto ab
	}
	cz = cx
ac:
	cA = cz
ad:
	d9 = m.G1
	if d9 == 0 {
		goto ae
	}
	by = cA
	bz = H
	bA = I
af:
	eb = m.G1
	if eb == 0 {
		Q = F
		R = r
		C = p
		S = j
		T = by
		U = bz
		al = bA
		V = c
		W = z
		X = G
		Y = i
		Z = q
		aa = o
		goto e
	}
	J = F
	K = r
	L = by
	B = bz
	N = bA
	O = z
	P = G
b:
	ec = m.G1
	if ec == 0 {
		goto ag
	}
ah:
	Q = J
	R = K
	C = p
	S = j
	T = L
	U = B
	al = N
	V = c
	W = O
	X = P
	Y = i
	Z = q
	aa = o
e:
	ed = m.G1
	if ed == 0 {
		goto ai
	}
	cF = al
	cG = n
	cH = v
aj:
	cI = Q
	bB = R
	bC = C
	bD = S
	cJ = T
	bE = U
	cK = cF
	bF = V
	cL = W
	cM = cG
	cN = X
	bG = Y
	cO = Z
	cP = cH
	cQ = aa
ak:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(cO == 4) != 0 {
		goto al
	}
	cR = bE
am:
	ab = cR
	ac = bF
c:
	eh = m.G1
	if eh == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 56
	cW = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	cY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	da = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = cX
	aC = da
	ad = cY
	aV = cZ
	aW = c0
	aX = c1
	bI = c2
	bJ = c3
	aY = c4
	aZ = c5
	a0 = c6
	bK = c7
	a1 = c8
	a2 = c9
	goto m
d:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = aA
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = av
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aw
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = ax
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ay
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = az
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 56
	m.StepsLeft = b
	return 0
n:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	a3 = dh
	goto o
p:
	dj = m.G0
	bL = dj - 48
	m.G0 = bL
	dk = *(*int32)(unsafe.Add(a, uint32(aB)))
	dl = *(*int32)(unsafe.Add(a, uint32(ad)))
	aD = base.B2i32(dl <= 0)
	a4 = bL
	a5 = dk
	goto q
r:
	if aD != 0 {
		cI = aB
		bB = aC
		bC = ad
		bD = aV
		cJ = aW
		bE = aX
		cK = aD
		bF = a4
		cL = aY
		cM = aZ
		cN = a0
		bG = a5
		cO = a3
		cP = a1
		cQ = a2
		goto ak
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = bM
	bO = ad + 8
	bP = 0
	bQ = dn
	goto s
u:
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	aE = base.B2i32(bT == 0)
	k = bT
	goto v
w:
	if aE != 0 {
		Q = f
		R = h
		C = p
		S = j
		T = a6
		U = a7
		al = aE
		V = c
		W = k
		X = ae
		Y = i
		Z = q
		aa = o
		goto e
	}
	D = k
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bU = base.B2i32(a8&532480 == 0)
	if a8&532480 == 0 {
		goto h
	}
	bV = 0
	bW = base.B2i32(a8&524288 == bV)
	if bW == bV {
		goto ap
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	dr = base.B2i32(bX != 114)
	if bX != 114 {
		goto h
	}
	bY = dr
	bZ = D + 12
aq:
	a9 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if a9 != 0 {
		D = a9
		goto ao
	}
	Q = f
	R = h
	C = p
	S = j
	T = bU
	U = bY
	al = a9
	V = c
	W = k
	X = ae
	Y = i
	Z = q
	aa = o
	goto e
h:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	af = bU
	ba = base.B2i32(ds == 71)
	d = D
	goto x
ap:
	dq = *(*int32)(unsafe.Add(a, uint32(D)+20))
	bY = bW
	bZ = dq + 8
	goto aq
y:
	if ba != 0 {
		aL = af
		goto f
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if du != 60 {
		aL = af
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if b0 <= 0 {
		aL = af
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = ae
	aG = 0
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = bb + 8 + aG<<4
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(b1)+9)))
	bd = bc & 3
	if bd != 0 {
		aJ = bd
		aK = ag
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if b2 == 0 {
		goto as
	}
	dv = base.B2i32(aF == 0)
	if aF == 0 {
		aJ = dv
		aK = ag
		goto g
	}
	aH = aF
	be = b2
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if aI == b3 {
		goto au
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[28]))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[28]))))
	dw = base.B2i32(b4 != b5)
	if b4 != b5 {
		aJ = aH
		aK = dw
		goto g
	}
av:
	b6 = 1
	aH = aH + b6
	be = be + b6
	goto at
f:
	cc = aL
	bf = d
	bg = 1
	goto z
aw:
	aL = aJ
	goto f
g:
	cb = aG + 1
	if b0 != cb {
		ag = aK
		aG = cb
		goto ar
	}
	goto aw
i:
	ai = aG + 1
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+242)))
	dx = base.B2i32(uint32(b7) < 2)
	if uint32(b7) < 2 {
		J = f
		K = h
		L = dx
		B = ai
		N = d
		O = k
		P = ah
		goto b
	}
	dy = base.B2i32(bc&256 == 0)
	if bc&256 == 0 {
		J = f
		K = h
		L = dy
		B = ai
		N = d
		O = k
		P = ah
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(bb+ai<<4-8)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	dz = base.B2i32(b8 != 168)
	if b8 != 168 {
		J = f
		K = h
		L = aj
		B = ai
		N = d
		O = dz
		P = ah
		goto b
	}
	dA = 168
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(dA)
	dB = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = dB
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+32)))
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(b9)
	ca = *(*int32)(unsafe.Add(a, uint32(aj)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ca
	J = f
	K = h
	L = ca
	B = ai
	N = d
	O = b9
	P = ah
	goto b
as:
	if aF == 0 {
		ah = ag
		goto i
	}
	aJ = bd
	aK = ag
	goto g
au:
	if aI != 0 {
		goto av
	}
	ah = aI
	goto i
A:
	A = bf
	s = bg
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(A)+5)))
	if dD&8 != 0 {
		aM = A
		goto j
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	bh = dE - 173
	switch bh {
	case 0:
		goto ay
	case 1:
		cf = bh
		cg = A
		goto k
	default:
		u = f
		w = bh
		x = A
		y = s
		goto a
	}
j:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+2)))
	if ci != 0 {
		u = f
		w = ci
		x = aM
		y = s
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	bk = s * dH
	cj = base.B2i32(4294901760 < uint32(bk-65536))
	if 4294901760 < uint32(bk-65536) {
		J = f
		K = h
		L = cj
		B = bk
		N = d
		O = k
		P = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	ck = 1
	cl = v + ck
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	bl = cl
	bm = cj
	E = ck
	aN = s
	goto B
az:
	u = f
	w = cf
	x = bj
	y = ch
	goto a
k:
	ch = 0 - s
	bj = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	if bj != 0 {
		A = bj
		s = ch
		goto ax
	}
	goto az
ay:
	cd = A
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	dF = base.B2i32(t == 0)
	if t == 0 {
		u = f
		w = dF
		x = t
		y = s
		goto a
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(t)+5)))
	if dG&8 != 0 {
		aM = t
		goto j
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bi == 173 {
		cd = t
		goto aA
	}
	ce = base.B2i32(bi != 174)
	if bi != 174 {
		u = f
		w = ce
		x = t
		y = s
		goto a
	}
	cf = ce
	cg = t
	goto k
C:
	m.StepsLeft = b - 1
	Fn1719(m, i, 16905617, c)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		am = bl
		an = h
		ao = p
		ap = j
		aq = bm
		ar = E
		as = d
		at = c
		au = k
		av = n
		aw = aN
		ax = i
		ay = v
		az = o
		aA = 0
		goto d
	}
	goto D
E:
	dL = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = d
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if bn&81920 != 0 {
		ab = E
		ac = c
		goto c
	}
	if bn&3 == 0 {
		goto aC
	}
aD:
	cn = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if cn != 0 {
		ak = cn
		goto aB
	}
	ab = E
	ac = c
	goto c
aC:
	bo = *(*int32)(unsafe.Add(a, uint32(ak)+36))
	dM = base.B2i32(0 < bo)
	if 0 < bo {
		cp = dM
		bp = bo
		bq = bn
		aP = E
		cq = ak
		br = dL
		cr = aN
		goto K
	}
	goto aD
F:
	dO = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+12)) = uint16(dO)
	goto G
H:
	m.StepsLeft = b - 1
	dQ = Fn2296(m, u, k)
	a = m.M
	b = m.StepsLeft
	co = 1
	dR = m.G1
	if dR == co {
		am = u
		an = h
		ao = p
		ap = j
		aq = w
		ar = x
		as = d
		at = c
		au = k
		av = n
		aw = y
		ax = i
		ay = v
		az = o
		aA = co
		goto d
	}
	aO = dQ
	goto I
J:
	dT = base.B2i32(aO == 0)
	if aO == 0 {
		F = u
		r = h
		cs = w
		bs = x
		bt = dT
		z = k
		G = y
		goto M
	}
	ab = 1
	ac = c
	goto c
L:
	if bq&1073741824 != 0 {
		ab = aP
		ac = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(br)+68)) = bp
	ab = aP
	ac = c
	goto c
N:
	bu = *(*int32)(unsafe.Add(a, uint32(r)+20))
	dW = *(*int32)(unsafe.Add(a, uint32(bu)))
	if dW <= 0 {
		Q = F
		R = r
		C = p
		S = j
		T = bu
		U = bs
		al = bt
		V = c
		W = z
		X = G
		Y = i
		Z = q
		aa = o
		goto e
	}
	ct = bu
	cu = 0
	cv = 8
	goto O
Q:
	dY = *(*int32)(unsafe.Add(a, uint32(bv+I)))
	aQ = dY
	goto R
S:
	m.StepsLeft = b - 1
	d0 = Fn2466(m, 0, z, aQ, -1)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		am = F
		an = r
		ao = p
		ap = j
		aq = aQ
		ar = H
		as = I
		at = c
		au = z
		av = n
		aw = G
		ax = i
		ay = v
		az = o
		aA = 2
		goto d
	}
	aR = d0
	goto T
U:
	if aR != 0 {
		cA = aR
		goto ad
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(r)+60))
	aS = base.B2i32(d3 == 0)
	goto V
W:
	if aS != 0 {
		cx = aS
		goto aa
	}
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bH
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bH
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bH
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1186
	aT = c + 16
	goto X
Y:
	m.StepsLeft = b - 1
	d6 = Fn1838(m, aT, z)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		am = F
		an = r
		ao = p
		ap = j
		aq = aT
		ar = H
		as = I
		at = c
		au = z
		av = n
		aw = G
		ax = i
		ay = v
		az = o
		aA = 3
		goto d
	}
	cw = d6
	goto Z
ab:
	cy = H + 1
	*(*uint16)(unsafe.Add(a, uint32(n)+12)) = uint16(cy)
	cz = cy
	goto ac
ae:
	cB = I + 16
	bw = H + 1
	bx = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ea = *(*int32)(unsafe.Add(a, uint32(bx)))
	if bw < ea {
		bv = bx
		H = bw
		I = cB
		goto P
	}
	by = bx
	bz = bw
	bA = cB
	goto af
ag:
	*(*uint16)(unsafe.Add(a, uint32(n)+12)) = uint16(B)
	goto ah
ai:
	cC = n + 16
	aU = v + 1
	cD = *(*int32)(unsafe.Add(a, uint32(C)))
	cE = base.B2i32(aU < cD)
	if aU < cD {
		f = Q
		h = R
		p = C
		j = S
		a6 = T
		a7 = U
		bR = cE
		c = V
		bS = W
		n = cC
		ae = X
		i = Y
		q = Z
		v = aU
		o = aa
		goto t
	}
	cF = cE
	cG = cC
	cH = aU
	goto aj
al:
	m.StepsLeft = b - 1
	ef = Fn2506(m, bG, bB, bC, bD)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		am = cI
		an = bB
		ao = bC
		ap = bD
		aq = cJ
		ar = bE
		as = cK
		at = bF
		au = cL
		av = cM
		aw = cN
		ax = bG
		ay = cP
		az = cQ
		aA = 4
		goto d
	}
	cR = ef
	goto am
an:
	m.G0 = ac + 48
	m.StepsLeft = b
	return ab
}
func Fn2732(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cp, cq, cr, cs, ct, u, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var P, F, Z, be, bf, aa, ab, ac, ad, cD, cE, cF, cG, cH, cI, cJ int32
	var d, cK, cL, bg, ae, c, cM, cN, af, cO, bh, bi, cP, cQ, bj, cR int32
	var ag, cS, cT, cU, ah, cV, bk, Q, R, bl, G, H, I, f, cW, cX int32
	var A, cY, cZ, ai, c0, ay, c1, c2, bm, c3, c4, c5, az, c6, aj, J int32
	var c7, c8, ak, c9, da, db, aA, dc, dd, de, df, dg, bn, bo, bp, aB int32
	var dh, di, al, dj, dk, dl, g, h, bq, dm, am, dn, do, aC, br, dp int32
	var S, T, dq, bs, dr, bt, ds, dt, du, dv, dw, aD, dx, dy, dz, K int32
	var aE, aF, dA, dB, dC, dD, dE, dF, dG, dH, bu, bv, dI, dJ, bw, dK int32
	var dL, dM, dN, dO, dP, dQ, dR, aG, dS, dT, dU, dV, dW, dX, dY, an int32
	var ao, dZ, bx, by, bz, y, ap, aq, d0, bA, bB, d1, aH, bC, aI, aJ int32
	var aK, aL, d2, bD, d3, d4, bE, d5, d6, bF, e, aM, aN, i, d7, bG int32
	var aO, B, d8, d9, ea, bH, bI, bJ, bK, aP, aQ, aR, eb, ec, ed, ee int32
	var ef, eg, bL, eh, ei, ar, as, ej, ek, el, em, en, eo, ep, eq, bM int32
	var er, es, bN, et, eu, ev, ew, ex, ey, ez, eA, bO, eB, eC, eD, aS int32
	var eE, bP, L, j, w, eF, eG, eH, U, eI, bQ, eJ, bR, eK, eL, eM int32
	var eN, eO, aT, eP, eQ, eR, N, aU, aV, eS, eT, eU, eV, eW, eX, eY int32
	var eZ, bS, bT, e0, e1, bU, e2, e3, e4, e5, e6, e7, e8, e9, aW, fa int32
	var fb, fc, fd, fe, ff, bV, fg, bW, fh, bX, bY, bZ, C, fi, fj, at int32
	var fk, fl, fm, b0, au, b1, V, W, X, fn, fo, b2, fp, fq, fr, fs int32
	var ft, aX, fu, fv, fw, O, aY, aZ, fx, fy, fz, fA, fB, fC, fD, fE int32
	var b3, b4, fF, fG, b5, fH, fI, fJ, fK, fL, fM, fN, fO, a0, fP, fQ int32
	var fR, fS, fT, a1, a2, a3, a4, a5, a6, a7, fU, fV, fW, a8, b6, b7 int32
	var b8, b9, ca, cb, fX, cc, fY, fZ, a9, f0, f1, f2, f3, k, l, n int32
	var o, p, q, r, s, f4, f5, f6, f7, f8, f9, v, ga, gb, gc int32
	var gd, ba, cd, bb, ce, ge, cf, av, bc, aw, cg, ch, x, gf, ci, cj int64
	var ck, D, cl, gg, E, cm, bd, gh, ax, cn, Y, co, t int64
	_, _ = dd, df
	z = 0
	cp = m.G1
	if cp == 2 {
		goto l
	}
	P = l0
	F = l1
	Z = l2
	be = z
	bf = z
	aa = z
	ab = z
	ac = z
	ad = z
	ba = 0
m:
	cD = m.G1
	if cD == 2 {
		goto n
	}
	d = z
o:
	cK = m.G1
	if cK == 0 {
		goto p
	}
	ae = be
	c = bf
q:
	cM = m.G1
	if cM == 0 {
		goto r
	}
	af = P
s:
	cO = m.G1
	bh = 0
	if base.B2i32(cO == bh)|base.B2i32(d == bh) != 0 {
		goto t
	}
	bj = af
u:
	cR = m.G1
	if cR == 0 {
		goto b
	}
	ag = bj
v:
	cS = m.G1
	if cS == 0 {
		goto w
	}
	ah = ae
	bb = ba
x:
	cV = m.G1
	if cV == 0 {
		goto y
	}
	bk = ad
z:
	Q = ag
	R = Z
	bl = ah
	G = aa
	H = ab
	I = ac
	f = bk
	ce = bb
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = m.G1
	if cW == 0 {
		goto B
	}
	A = bl
	av = ce
C:
	cY = m.G1
	if cY == 0 {
		goto D
	}
	ai = Q
E:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(d == 1) != 0 {
		goto F
	}
	bm = ai
G:
	c3 = m.G1
	if c3 == 0 {
		goto H
	}
	aj = bm
	J = R
	aw = av
I:
	c7 = m.G1
	if c7 == 0 {
		goto J
	}
	ak = aj
K:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(d == 2) != 0 {
		goto L
	}
	aA = A
M:
	dc = m.G1
	if dc == 0 {
		goto N
	}
	bo = ak
O:
	bp = bo
	aB = aA
P:
	dh = m.G1
	if dh == 0 {
		goto Q
	}
	al = bp
R:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(d == 3) != 0 {
		goto S
	}
T:
	dl = m.G1
	if dl == 0 {
		goto b
	}
	g = al
	h = J
	bq = aB
	cg = aw
U:
	dm = m.G1
	if dm == 0 {
		goto V
	}
	am = bq
	x = cg
W:
	dn = m.G1
	if dn == 0 {
		goto X
	}
	S = am
	T = G
Y:
	dq = m.G1
	if T != 0 {
		goto Z
	}
	bs = 1
aa:
	if bs != 0 {
		goto ab
	}
ac:
	dX = m.G1
	if dX == 0 {
		goto ad
	}
	ck = x
ae:
	an = S
	ao = T
	D = ck
d:
	dZ = m.G1
	if dZ == 0 {
		goto af
	}
	y = an
	ap = ao
	aq = H
ag:
	d0 = m.G1
	if d0 == 0 {
		goto ah
	}
	aJ = ap
	aK = aq
	aL = I
ai:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(d == 5) != 0 {
		goto aj
	}
	bE = aL
ak:
	d5 = m.G1
	if d5 == 0 {
		goto al
	}
	bF = y
am:
	e = bF
	aM = aJ
	aN = aK
	i = bE
f:
	d7 = m.G1
	if d7 == 0 {
		goto an
	}
	aO = aM
	B = aN
ao:
	d8 = m.G1
	if d8 == 0 {
		goto ap
	}
	aQ = aO
	aR = B
aq:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(d == 6) != 0 {
		goto ar
	}
	bP = aQ
as:
	L = e
	j = aR
	w = bP
c:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(d == 7) != 0 {
		goto at
	}
au:
	eH = m.G1
	if eH == 0 {
		goto av
	}
	U = L
	E = D
aw:
	eI = m.G1
	if U != 0 {
		goto ax
	}
	bQ = 1
ay:
	if bQ != 0 {
		goto az
	}
aA:
	ff = m.G1
	if ff == 0 {
		goto aB
	}
	bX = U
	bY = w
aC:
	bZ = bX
	C = bY
aD:
	fi = m.G1
	if fi == 0 {
		goto aE
	}
	at = bZ
aF:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(d == 9) != 0 {
		goto aG
	}
aH:
	fm = m.G1
	if fm == 0 {
		goto aI
	}
	V = h
	W = at
	X = f
aJ:
	fn = m.G1
	if fn == 0 {
		goto aK
	}
	ax = E
aL:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(d == 10) != 0 {
		goto aM
	}
aN:
	fT = m.G1
	if fT == 0 {
		a8 = g
		b6 = V
		b7 = W
		b8 = C
		b9 = j
		ca = i
		cb = X
		co = ax
		goto aO
	}
	a1 = g
	a2 = V
	a3 = W
	a4 = C
	a5 = j
	a6 = i
	a7 = X
	Y = ax
g:
	fU = m.G1
	if fU == 0 {
		goto aP
	}
aQ:
	a8 = a1
	b6 = a2
	b7 = a3
	b8 = a4
	b9 = a5
	ca = a6
	cb = a7
	co = Y
aO:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(d == 11) != 0 {
		goto aR
	}
aS:
	fZ = m.G1
	if fZ == 0 {
		goto aT
	}
b:
	f3 = m.G1
	if f3 == 0 {
		goto aU
	}
aV:
	m.StepsLeft = b
	return
l:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 44
	ct = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(u)))
	cv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(u)+20))
	gd = *(*int64)(unsafe.Add(a, uint32(u)+24))
	cz = *(*int32)(unsafe.Add(a, uint32(u)+32))
	cA = *(*int32)(unsafe.Add(a, uint32(u)+36))
	cB = *(*int32)(unsafe.Add(a, uint32(u)+40))
	cC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	P = cu
	F = cC
	Z = cv
	be = cw
	bf = cx
	aa = cy
	ab = cz
	ac = cB
	ad = cA
	ba = gd
	goto m
a:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = s
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = o
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = q
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 44
	m.StepsLeft = b
	return
n:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	d = cJ
	goto o
p:
	cL = m.G0
	bg = cL - 128
	m.G0 = bg
	ae = base.B2i32(F&1 == 0)
	c = bg
	goto q
r:
	if ae != 0 {
		ag = P
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = 1
	cN = *(*int32)(unsafe.Add(a, uint32(P)))
	af = cN
	goto s
t:
	bi = 1
	m.StepsLeft = b - 1
	cP = Fn1723(m, af, 16800604, -1, bi, -1)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == bi {
		k = af
		l = Z
		n = ae
		o = aa
		p = ab
		q = ac
		r = ad
		t = ba
		s = 0
		goto a
	}
	bj = cP
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 100
	cT = 123
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(cT)
	cd = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cd
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 26
	cU = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(cU)
	ah = base.B2i32(F <= 0)
	bb = cd
	goto x
y:
	if ah != 0 {
		a1 = ag
		a2 = Z
		a3 = ah
		a4 = aa
		a5 = ab
		a6 = ac
		a7 = ad
		Y = bb
		goto g
	}
	bk = 0
	goto z
B:
	cX = *(*int32)(unsafe.Add(a, uint32(R)))
	ge = int64(*(*uint16)(unsafe.Add(a, uint32(cX)+16)))
	cf = int64(1) << (uint(ge) % 64) & 1125899907104772
	A = base.B2i32(cf != 0)
	av = cf
	goto C
D:
	if A != 0 {
		g = Q
		h = R
		bq = A
		cg = av
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = 1
	cZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	ai = cZ
	goto E
F:
	ay = 1
	m.StepsLeft = b - 1
	c1 = Fn1723(m, ai, 16915399, -1, ay, -1)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == ay {
		k = ai
		l = R
		n = A
		o = G
		p = H
		q = I
		r = f
		t = av
		s = ay
		goto a
	}
	bm = c1
	goto G
H:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if c4 != 0 {
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = c5 - 8
	bc = *(*int64)(unsafe.Add(a, uint32(az)))
	if !(2 <= uint64(bc)) {
		c6 = *(*int32)(unsafe.Add(a, _consts[29]))
		aj = base.B2i32(c6 == 0)
		J = az
		aw = bc
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(az))) = bc - 1
	goto b
J:
	if aj != 0 {
		bp = aj
		aB = A
		goto P
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[30]))
	ak = c8
	goto K
L:
	m.StepsLeft = b - 1
	da = m.T0[ak].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		k = ak
		l = J
		n = A
		o = G
		p = H
		q = I
		r = f
		t = aw
		s = 2
		goto a
	}
	aA = da
	goto M
N:
	dd = 18698088
	de = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = de - aA
	df = 18698124
	dg = *(*int32)(unsafe.Add(a, _consts[32]))
	bn = dg - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = bn
	bo = bn
	goto O
Q:
	di = *(*int32)(unsafe.Add(a, _consts[33]))
	al = di
	goto R
S:
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32))(m, J)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		k = al
		l = J
		n = aB
		o = G
		p = H
		q = I
		r = f
		t = aw
		s = 3
		goto a
	}
	goto T
V:
	ch = *(*int64)(unsafe.Add(a, uint32(c)+16))
	am = base.B2i32(ch == 0)
	x = ch
	goto W
X:
	if am != 0 {
		an = am
		ao = G
		D = x
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = do + base.I32_wrap_i64(x)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aC-1))))
	dp = base.B2i32(br&223 == 91)
	if br&223 == 91 {
		an = aC
		ao = dp
		D = x
		goto d
	}
	gf = *(*int64)(unsafe.Add(a, uint32(c)+8))
	S = aC
	T = base.B2i32(uint64(x) < uint64(gf))
	goto Y
Z:
	bs = dq
	goto aa
ab:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(d == 4) != 0 {
		goto aW
	}
aX:
	dW = m.G1
	if dW == 0 {
		an = S
		ao = T
		D = x
		goto d
	}
	goto ac
aW:
	bt = 0
	ds = m.G1
	if ds == 2 {
		goto aY
	}
	K = c
	aE = 44
	aF = bt
aZ:
	dA = m.G1
	dB = m.G1
	if dB == 2 {
		goto a0
	}
	bu = bt
a1:
	if base.B2i32(dA == 0)|base.B2i32(bu == 0) != 0 {
		goto a2
	}
	bw = aF
a3:
	dK = m.G1
	if bw|dK == 0 {
		goto a4
	}
h:
	dV = m.G1
	if dV == 1 {
		k = g
		l = h
		n = S
		o = T
		p = H
		q = I
		r = f
		t = x
		s = 4
		goto a
	}
	goto aX
aY:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 12
	dw = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(aD)))
	dy = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	K = dx
	aE = dy
	aF = dz
	goto aZ
a5:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = K
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aF
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 12
	goto h
a0:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bu = dH
	goto a1
a2:
	bv = 1
	m.StepsLeft = b - 1
	dI = Fn2204(m, K, bv)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == bv {
		goto a5
	}
	bw = dI
	goto a3
a4:
	ci = *(*int64)(unsafe.Add(a, uint32(K)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = ci + 1
	dL = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*uint8)(unsafe.Add(a, uint32(dL+base.I32_wrap_i64(ci)))) = uint8(aE)
	goto h
ad:
	cj = x + 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cj
	dY = 44
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(dY)
	ck = cj
	goto ae
af:
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+16)))
	bz = 514
	y = bx
	ap = by
	aq = base.B2i32(by&bz != bz)
	goto ag
ah:
	if aq != 0 {
		aH = aq
		goto i
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(y)+18)))
	bB = base.B2i32(bA != 1)
	if bA != 1 {
		aH = bB
		goto i
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	e = y
	aM = ap
	aN = bB
	i = d1
	goto f
i:
	bC = 0
	aI = ap & 1
	if aI != 0 {
		e = y
		aM = aI
		aN = aH
		i = bC
		goto f
	}
	aJ = aI
	aK = aH
	aL = bC
	goto ai
aj:
	bD = 1
	m.StepsLeft = b - 1
	d3 = Fn1671(m, y, bD)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == bD {
		k = g
		l = h
		n = y
		o = aJ
		p = aK
		q = aL
		r = f
		t = D
		s = 5
		goto a
	}
	bE = d3
	goto ak
al:
	d6 = *(*int32)(unsafe.Add(a, uint32(h)))
	bF = d6
	goto am
an:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	aO = base.B2i32(bG&2 == 0)
	B = bG
	goto ao
ap:
	if aO != 0 {
		goto a6
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if d9 == 1 {
		ea = *(*int32)(unsafe.Add(a, uint32(e)+12))
		L = e
		j = B
		w = ea
		goto c
	}
a6:
	if B&16 != 0 {
		goto a7
	}
	bK = 0
	aP = B & 1
	if aP != 0 {
		L = e
		j = aP
		w = bK
		goto c
	}
	aQ = bK
	aR = aP
	goto aq
a7:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bI = base.B2i32(B&1024 == 0)
	if B&1024 == 0 {
		L = e
		j = bI
		w = bH
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	L = bJ
	j = bI
	w = bH + bJ
	goto c
ar:
	ec = m.G1
	if ec == 2 {
		goto a8
	}
	ar = e
	as = 1
a9:
	ej = m.G1
	ek = m.G1
	if ek == 2 {
		goto ba
	}
	bM = 0
bb:
	if base.B2i32(ej == 0)|base.B2i32(bM == 0) != 0 {
		goto bc
	}
	bN = as
bd:
	et = m.G1
	if et == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eE = m.G1
	if eE == 1 {
		k = g
		l = h
		n = e
		o = aQ
		p = aR
		q = i
		r = f
		t = D
		s = 6
		goto a
	}
	bP = aS
	goto as
a8:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 8
	eg = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(bL)))
	ei = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	ar = eh
	as = ei
	goto a9
bf:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = ar
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = as
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 8
	aS = 0
	goto e
ba:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bM = eq
	goto bb
bc:
	m.StepsLeft = b - 1
	er = Fn1671(m, ar, as)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		goto bf
	}
	bN = er
	goto bd
be:
	if bN != 0 {
		eu = *(*int32)(unsafe.Add(a, uint32(ar)+12))
		aS = eu
		goto e
	}
	aS = 0
	goto e
at:
	m.StepsLeft = b - 1
	Fn2212(m, c, i, w)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		k = g
		l = h
		n = L
		o = w
		p = j
		q = i
		r = f
		t = D
		s = 7
		goto a
	}
	goto au
av:
	cl = *(*int64)(unsafe.Add(a, uint32(c)+16))
	gg = *(*int64)(unsafe.Add(a, uint32(c)+8))
	U = base.B2i32(uint64(cl) < uint64(gg))
	E = cl
	goto aw
ax:
	bQ = eI
	goto ay
az:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(d == 8) != 0 {
		goto bg
	}
bh:
	fe = m.G1
	if fe == 0 {
		bZ = U
		C = w
		goto aD
	}
	goto aA
bg:
	bR = 0
	eK = m.G1
	if eK == 2 {
		goto bi
	}
	N = c
	aU = 58
	aV = bR
bj:
	eS = m.G1
	eT = m.G1
	if eT == 2 {
		goto bk
	}
	bS = bR
bl:
	if base.B2i32(eS == 0)|base.B2i32(bS == 0) != 0 {
		goto bm
	}
	bU = aV
bn:
	e2 = m.G1
	if bU|e2 == 0 {
		goto bo
	}
j:
	fd = m.G1
	if fd == 1 {
		k = g
		l = h
		n = U
		o = w
		p = j
		q = i
		r = f
		t = E
		s = 8
		goto a
	}
	goto bh
bi:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 12
	eO = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(aT)))
	eQ = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	N = eP
	aU = eQ
	aV = eR
	goto bj
bp:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = 0
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = N
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aV
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 12
	goto j
bk:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	bS = eZ
	goto bl
bm:
	bT = 1
	m.StepsLeft = b - 1
	e0 = Fn2204(m, N, bT)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == bT {
		goto bp
	}
	bU = e0
	goto bn
bo:
	cm = *(*int64)(unsafe.Add(a, uint32(N)+16))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = cm + 1
	e3 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*uint8)(unsafe.Add(a, uint32(e3+base.I32_wrap_i64(cm)))) = uint8(aU)
	goto j
aB:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = E + 1
	bV = base.I32_wrap_i64(E)
	fg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = bV + fg
	fh = 58
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(fh)
	bX = bW
	bY = bV
	goto aC
aE:
	fj = *(*int32)(unsafe.Add(a, uint32(h+4)))
	at = fj
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn2726(m, c, at)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		k = g
		l = h
		n = at
		o = C
		p = j
		q = i
		r = f
		t = E
		s = 9
		goto a
	}
	goto aH
aI:
	b0 = h + 8
	au = f + 2
	b1 = base.B2i32(au < F)
	if au < F {
		Q = g
		R = b0
		bl = b1
		G = C
		H = j
		I = i
		f = au
		ce = E
		goto A
	}
	V = b0
	W = b1
	X = au
	goto aJ
aK:
	bd = *(*int64)(unsafe.Add(a, uint32(c)+16))
	gh = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(bd) < uint64(gh) {
		a1 = g
		a2 = V
		a3 = W
		a4 = C
		a5 = j
		a6 = i
		a7 = X
		Y = bd
		goto g
	}
	ax = bd
	goto aL
aM:
	b2 = 0
	fp = m.G1
	if fp == 2 {
		goto bq
	}
	O = c
	aY = 125
	aZ = b2
br:
	fx = m.G1
	fy = m.G1
	if fy == 2 {
		goto bs
	}
	b3 = b2
bt:
	if base.B2i32(fx == 0)|base.B2i32(b3 == 0) != 0 {
		goto bu
	}
	b5 = aZ
bv:
	fH = m.G1
	if b5|fH == 0 {
		goto bw
	}
k:
	fS = m.G1
	if fS == 1 {
		k = g
		l = V
		n = W
		o = C
		p = j
		q = i
		r = X
		t = ax
		s = 10
		goto a
	}
	goto aN
bq:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 12
	ft = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = *(*int32)(unsafe.Add(a, uint32(aX)))
	fv = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	O = fu
	aY = fv
	aZ = fw
	goto br
bx:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = 0
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = O
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = aZ
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 12
	goto k
bs:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	b3 = fE
	goto bt
bu:
	b4 = 1
	m.StepsLeft = b - 1
	fF = Fn2204(m, O, b4)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == b4 {
		goto bx
	}
	b5 = fF
	goto bv
bw:
	cn = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = cn + 1
	fI = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*uint8)(unsafe.Add(a, uint32(fI+base.I32_wrap_i64(cn)))) = uint8(aY)
	goto k
aP:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Y + 1
	fV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fW = 125
	*(*uint8)(unsafe.Add(a, uint32(fV+base.I32_wrap_i64(Y)))) = uint8(fW)
	goto aQ
aR:
	cc = 0
	m.StepsLeft = b - 1
	Fn2210(m, c, cc, cc)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		k = a8
		l = b6
		n = b7
		o = b8
		p = b9
		q = ca
		r = cb
		t = co
		s = 11
		goto a
	}
	goto aS
aT:
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	f0 = 74
	*(*uint8)(unsafe.Add(a, uint32(a9)+19)) = uint8(f0)
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(a9)+16)))
	f2 = f1 | 2048
	*(*uint16)(unsafe.Add(a, uint32(a9)+16)) = uint16(f2)
	goto b
aU:
	m.G0 = c + 128
	goto aV
}
func Fn2817(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, b7, b8, b9, ca, cb, s, cc, cd, ce, cf, cg, ch, ci, cj, c int32
	var a3, ar, as, at, X, a4, a5, ck, cl, cm, cn, co, cp, cq, g, cr int32
	var cs, a6, ct, Y, x, D, cu, a7, cv, a8, cw, cx, a9, J, au, av int32
	var K, cy, ba, cz, cA, Z, cB, bb, bc, bd, be, bf, bg, cC, aw, cD int32
	var cE, bh, e, aa, t, d, cF, cG, u, L, cH, bi, cI, bj, cJ, cK int32
	var cL, cM, E, cN, ax, cO, cP, bk, bl, bm, ay, cQ, az, cR, cS, cT int32
	var cU, cV, bn, cW, cX, q, ab, cY, cZ, c0, c1, c2, c3, c4, bo, c5 int32
	var c6, ac, bp, c7, c8, bq, ad, c9, br, da, aA, aB, aC, db, bs, dc int32
	var dd, bt, de, df, dg, dh, di, dj, dk, dl, bu, dm, dn, do, aD, dp int32
	var bv, aE, aF, aG, dq, bw, dr, F, ae, G, ds, dt, N, du, bx, dv int32
	var dw, dx, dy, dz, by, bz, af, dA, bA, dB, dC, bB, dD, bC, dE, bD int32
	var dF, ag, aH, dG, dH, dI, aI, dJ, aJ, dK, bE, dL, bF, f, aK, ah int32
	var y, dM, dN, O, v, dO, bG, dP, dQ, dR, dS, dT, A, dU, aL, dV int32
	var dW, bH, bI, bJ, ai, dX, aM, dY, dZ, d0, d1, d2, bK, d3, d4, r int32
	var aj, d5, d6, d7, d8, d9, ea, eb, bL, ec, ed, ak, bM, ee, ef, bN int32
	var al, eg, bO, eh, aN, aO, aP, ei, bP, ej, ek, bQ, el, em, en, eo int32
	var ep, eq, er, es, bR, et, eu, ev, aQ, ew, am, ex, bS, aR, P, aS int32
	var ey, bT, an, Q, ez, eA, R, eB, eC, S, eD, eE, eF, aT, eG, eH int32
	var bU, bV, aU, ao, eI, eJ, bW, aV, eK, eL, eM, bX, aW, aX, T, eN int32
	var bY, eO, eP, ap, eQ, eR, eS, aY, eT, aZ, eU, eV, H, eW, h, i int32
	var j, k, l, n, o, eX, eY, eZ, e0, e1, e2, w, e3, e4, e5 int32
	var e6, aq, bZ, I, b0, U, e7, e8, a0, b1, e9, b2, B, b3, C, b4 int64
	var V, fa, fb, a1, b5, fc, b6, W, a2, p int64
	z = 0
	b7 = m.G1
	if b7 == 2 {
		goto k
	}
	c = l0
	a3 = l1
	ar = z
	as = z
	at = z
	X = z
	a4 = z
	a5 = z
	aq = 0
l:
	ck = m.G1
	if ck == 2 {
		goto m
	}
	g = z
n:
	cr = m.G1
	if cr == 0 {
		goto o
	}
	Y = a3
	x = a4
	D = a5
p:
	cu = m.G1
	if cu == 0 {
		goto q
	}
	J = Y
	au = ar
	av = as
	K = at
r:
	cy = m.G1
	ba = 0
	if base.B2i32(cy == ba)|base.B2i32(g == ba) != 0 {
		goto s
	}
	Z = av
t:
	cB = m.G1
	if cB == 0 {
		goto u
	}
	bc = J
v:
	bd = bc
	be = au
	bf = Z
	bg = K
w:
	cC = m.G1
	if cC == 0 {
		goto x
	}
	e = bd
	aa = be
	t = bf
	d = bg
y:
	cF = m.G1
	if cF == 0 {
		goto z
	}
	u = aa
	L = X
	I = aq
A:
	cH = m.G1
	if L != 0 {
		goto B
	}
	bi = 1
C:
	if bi != 0 {
		goto D
	}
E:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
	E = L
G:
	cN = m.G1
	if cN == 0 {
		goto H
	}
	ay = e
I:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(g == 3) != 0 {
		goto J
	}
	bv = ay
K:
	aE = bv
	aF = u
	aG = E
	U = I
e:
	dq = m.G1
	if dq == 0 {
		goto L
	}
	F = aE
	ae = aF
	G = aG
M:
	ds = m.G1
	if ds == 0 {
		goto N
	}
	N = ae
O:
	du = m.G1
	if N != 0 {
		goto P
	}
	bx = 1
Q:
	if bx != 0 {
		goto R
	}
	b1 = U
S:
	dy = m.G1
	if dy == 0 {
		goto T
	}
	bz = N
	b2 = b1
U:
	af = bz
	B = b2
f:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(g == 5) != 0 {
		goto V
	}
	bB = F
W:
	dD = m.G1
	if dD == 0 {
		goto X
	}
	ag = bB
	aH = af
Y:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(g == 6) != 0 {
		goto Z
	}
	aI = ag
aa:
	dJ = m.G1
	if dJ == 0 {
		goto ab
	}
	f = aI
	aK = aH
	ah = t
	y = G
ac:
	dM = m.G1
	if dM == 0 {
		goto ad
	}
	O = aK
	v = ah
	C = B
ae:
	dO = m.G1
	if O != 0 {
		goto af
	}
	bG = 1
ag:
	if bG != 0 {
		goto ah
	}
ai:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(g == 8) != 0 {
		goto aj
	}
	A = O
ak:
	dU = m.G1
	if dU == 0 {
		goto al
	}
	ai = f
am:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(g == 9) != 0 {
		goto an
	}
	am = v
ao:
	ex = m.G1
	if am != 0 {
		goto ap
	}
	bS = 1
aq:
	if bS == 0 {
		bX = c
		aW = ai
		aX = A
		T = am
		a2 = C
		goto ar
	}
	aR = ai
	P = A
	aS = am
	V = C
g:
	ey = m.G1
	if ey == 0 {
		goto as
	}
	an = aR
	Q = aS
at:
	ez = m.G1
	if ez == 0 {
		goto au
	}
	R = an
av:
	eB = m.G1
	if eB == 0 {
		goto aw
	}
	S = c
ax:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(g == 10) != 0 {
		goto ay
	}
	a1 = V
az:
	eF = m.G1
	if eF == 0 {
		aU = S
		ao = R
		W = a1
		goto h
	}
	aT = S
	b5 = a1
aA:
	eG = m.G1
	if eG == 0 {
		goto aB
	}
	bV = aT
	b6 = b5
aC:
	aU = bV
	ao = R
	W = b6
h:
	eI = m.G1
	if eI == 0 {
		goto aD
	}
	aV = aU
aE:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(g == 11) != 0 {
		goto aF
	}
aG:
	eM = m.G1
	if eM == 0 {
		goto aH
	}
	bX = aV
	aW = ao
	aX = P
	T = Q
	a2 = W
ar:
	eN = m.G1
	if eN == 0 {
		goto aI
	}
	ap = bX
aJ:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(g == 12) != 0 {
		goto aK
	}
	aY = ap
aL:
	eT = m.G1
	if eT == 0 {
		goto aM
	}
	aZ = aY
aN:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(g == 13) != 0 {
		goto aO
	}
aP:
	H = T
b:
	eW = m.G1
	if eW == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 40
	cb = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(s)))
	cd = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(s)+12))
	e6 = *(*int64)(unsafe.Add(a, uint32(s)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(s)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(s)+28))
	ch = *(*int32)(unsafe.Add(a, uint32(s)+32))
	ci = *(*int32)(unsafe.Add(a, uint32(s)+36))
	cj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = cc
	a3 = cj
	ar = cd
	as = ce
	at = cf
	X = cg
	a4 = ch
	a5 = ci
	aq = e6
	goto l
a:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = o
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = D
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 40
	m.StepsLeft = b
	return 0
m:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	g = cq
	goto n
o:
	cs = m.G0
	a6 = cs - 32
	m.G0 = a6
	ct = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Y = ct
	x = a6
	D = c + 48
	goto p
q:
	if Y != 0 {
		bd = Y
		be = ar
		bf = as
		bg = at
		goto w
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	cv = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cw = base.B2i32(a8 != 5)
	if a8 != 5 {
		goto aR
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a9 = base.B2i32(cx != 0)
aS:
	J = a9
	au = cw
	av = a7
	K = cv
	goto r
aR:
	a9 = 2
	goto aS
s:
	m.StepsLeft = b - 1
	cz = Fn2808(m, K, J, D)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		h = c
		i = J
		j = au
		k = av
		l = K
		n = X
		p = aq
		o = 0
		goto a
	}
	Z = cz
	goto t
u:
	if Z != 0 {
		H = Z
		goto b
	}
	bb = K + J<<2
	*(*int32)(unsafe.Add(a, uint32(bb)+32)) = 0
	bc = bb
	goto v
x:
	aw = 0
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	if cD&2 == aw {
		H = aw
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	e = bh
	aa = base.B2i32(bh == 0)
	t = aw
	d = cE
	goto y
z:
	if aa != 0 {
		aE = e
		aF = aa
		aG = X
		U = aq
		goto e
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(e)+136))
	cG = *(*int32)(unsafe.Add(a, uint32(e)))
	u = cG
	L = base.B2i32(bZ <= 0)
	I = bZ
	goto A
B:
	bi = cH
	goto C
D:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 1) != 0 {
		goto aT
	}
aU:
	goto E
aT:
	m.StepsLeft = b - 1
	Fn1716(m, u, e)
	a = m.M
	b = m.StepsLeft
	bj = 1
	cJ = m.G1
	if cJ == bj {
		h = c
		i = e
		j = u
		k = t
		l = d
		n = L
		p = I
		o = bj
		goto a
	}
	goto aU
F:
	m.StepsLeft = b - 1
	cL = Fn1717(m, e)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		h = c
		i = e
		j = u
		k = t
		l = d
		n = L
		p = I
		o = 2
		goto a
	}
	E = cL
	goto G
H:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ax
	cO = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+151)) = uint8(cO)
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = b0
	cP = 65282
	*(*uint16)(unsafe.Add(a, uint32(e)+148)) = uint16(cP)
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = b0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ax
	if E == ax {
		goto aV
	}
	bm = e
aW:
	ay = bm
	goto I
aV:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(u)+83)))
	bl = base.B2i32(bk == 0)
	if bk == 0 {
		aE = bl
		aF = u
		aG = E
		U = I
		goto e
	}
	bm = bl
	goto aW
J:
	az = 0
	cR = m.G1
	if cR == 2 {
		goto aX
	}
	q = u
	ab = E
aY:
	cY = m.G1
	if cY == 2 {
		goto aZ
	}
	bo = az
a0:
	c5 = m.G1
	if c5 == 0 {
		goto a1
	}
	ac = az
	bp = az
a2:
	c7 = m.G1
	if c7 == 0 {
		goto a3
	}
	aC = ab
a4:
	db = m.G1
	bs = 0
	if base.B2i32(db == bs)|base.B2i32(bo == bs) != 0 {
		goto a5
	}
a6:
	dd = m.G1
	if dd == 0 {
		goto a7
	}
	bt = aC
a8:
	de = m.G1
	if de == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dp = m.G1
	if dp == 1 {
		h = c
		i = ay
		j = u
		k = t
		l = d
		n = E
		p = I
		o = 3
		goto a
	}
	bv = aD
	goto K
aX:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 8
	cV = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(bn)))
	cX = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	q = cW
	ab = cX
	goto aY
ba:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = q
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = aC
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 8
	aD = 0
	goto c
aZ:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bo = c4
	goto a0
a1:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+83)))
	ac = c6
	bp = base.B2i32(ab == 3082)
	goto a2
a3:
	if bp|ac&255 == 0 {
		bt = ab
		goto a8
	}
	c8 = base.B2i32(ac&255 == 0)
	if ac&255 == 0 {
		aB = c8
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)+220))
	if bq != 0 {
		aB = bq
		goto i
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(q)+320)) = ad
	*(*uint8)(unsafe.Add(a, uint32(q)+83)) = uint8(ad)
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+328))
	br = c9 - 1
	*(*int32)(unsafe.Add(a, uint32(q)+328)) = br
	if br == ad {
		goto bb
	}
	aA = ad
bc:
	*(*uint16)(unsafe.Add(a, uint32(q)+332)) = uint16(aA)
	aB = aA
i:
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = 7
	aC = aB
	goto a4
bb:
	da = int32(*(*uint16)(unsafe.Add(a, uint32(q)+334)))
	aA = da
	goto bc
a5:
	m.StepsLeft = b - 1
	Fn1726(m, q, 7)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		goto ba
	}
	goto a6
a7:
	aD = 7
	goto c
a9:
	df = *(*int32)(unsafe.Add(a, uint32(q)+72))
	aD = bt & df
	goto c
L:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+48))
	F = dr
	ae = bw
	G = base.B2i32(bw == 0)
	goto M
N:
	if G != 0 {
		dt = *(*int32)(unsafe.Add(a, uint32(c)+24))
		N = base.B2i32(dt < 5)
		goto O
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	af = ae
	B = e7
	goto f
P:
	bx = du
	goto Q
R:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(g == 4) != 0 {
		goto bd
	}
	a0 = U
be:
	dx = m.G1
	if dx == 0 {
		af = N
		B = a0
		goto f
	}
	b1 = a0
	goto S
bd:
	m.StepsLeft = b - 1
	e8 = Fn1709(m, F, 0)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		h = c
		i = F
		j = N
		k = t
		l = d
		n = G
		p = U
		o = 4
		goto a
	}
	a0 = e8
	goto be
T:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	by = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	e9 = *(*int64)(unsafe.Add(a, uint32(by)+24))
	bz = by
	b2 = e9
	goto U
V:
	bA = 1
	m.StepsLeft = b - 1
	dB = Fn1821(m, F, bA, B)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == bA {
		h = c
		i = F
		j = af
		k = t
		l = d
		n = G
		p = B
		o = 5
		goto a
	}
	bB = dB
	goto W
X:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(bC)+108))
	bD = dE + 1
	*(*int32)(unsafe.Add(a, uint32(bC)+108)) = bD
	dF = *(*int32)(unsafe.Add(a, uint32(D)))
	ag = dF
	aH = bD
	goto Y
Z:
	m.StepsLeft = b - 1
	dH = Fn1708(m, ag)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		h = c
		i = ag
		j = aH
		k = t
		l = d
		n = G
		p = B
		o = 6
		goto a
	}
	aI = dH
	goto aa
ab:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(aJ)+108))
	bE = dK - 1
	*(*int32)(unsafe.Add(a, uint32(aJ)+108)) = bE
	if aI != 100 {
		bF = *(*int32)(unsafe.Add(a, uint32(D)))
		f = bF
		aK = aJ
		ah = base.B2i32(bF == 0)
		y = bE
		goto ac
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dL & -3
	H = t
	goto b
ad:
	if ah != 0 {
		aR = f
		P = aK
		aS = ah
		V = B
		goto g
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(f)+136))
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	O = base.B2i32(b3 <= 0)
	v = dN
	C = b3
	goto ae
af:
	bG = dO
	goto ag
ah:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(g == 7) != 0 {
		goto bf
	}
bg:
	goto ai
bf:
	m.StepsLeft = b - 1
	Fn1716(m, v, f)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		h = c
		i = f
		j = O
		k = v
		l = d
		n = y
		p = C
		o = 7
		goto a
	}
	goto bg
aj:
	m.StepsLeft = b - 1
	dS = Fn1717(m, f)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		h = c
		i = f
		j = O
		k = v
		l = d
		n = y
		p = C
		o = 8
		goto a
	}
	A = dS
	goto ak
al:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aL
	dV = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+151)) = uint8(dV)
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = b4
	dW = 65282
	*(*uint16)(unsafe.Add(a, uint32(f)+148)) = uint16(dW)
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = b4
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aL
	if A == aL {
		goto bh
	}
	bJ = f
bi:
	ai = bJ
	goto am
bh:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(v)+83)))
	bI = base.B2i32(bH == 0)
	if bH == 0 {
		aR = bI
		P = A
		aS = v
		V = C
		goto g
	}
	bJ = bI
	goto bi
an:
	aM = 0
	dY = m.G1
	if dY == 2 {
		goto bj
	}
	r = v
	aj = A
bk:
	d5 = m.G1
	if d5 == 2 {
		goto bl
	}
	bL = aM
bm:
	ec = m.G1
	if ec == 0 {
		goto bn
	}
	ak = aM
	bM = aM
bo:
	ee = m.G1
	if ee == 0 {
		goto bp
	}
	aP = aj
bq:
	ei = m.G1
	bP = 0
	if base.B2i32(ei == bP)|base.B2i32(bL == bP) != 0 {
		goto br
	}
bs:
	ek = m.G1
	if ek == 0 {
		goto bt
	}
	bQ = aP
bu:
	el = m.G1
	if el == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ew = m.G1
	if ew == 1 {
		h = c
		i = ai
		j = A
		k = v
		l = d
		n = y
		p = C
		o = 9
		goto a
	}
	am = aQ
	goto ao
bj:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 8
	d2 = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	r = d3
	aj = d4
	goto bk
bw:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = 0
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = r
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = aP
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 8
	aQ = 0
	goto d
bl:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	bL = eb
	goto bm
bn:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(r)+83)))
	ak = ed
	bM = base.B2i32(aj == 3082)
	goto bo
bp:
	if bM|ak&255 == 0 {
		bQ = aj
		goto bu
	}
	ef = base.B2i32(ak&255 == 0)
	if ak&255 == 0 {
		aO = ef
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(r)+220))
	if bN != 0 {
		aO = bN
		goto j
	}
	al = 0
	*(*int32)(unsafe.Add(a, uint32(r)+320)) = al
	*(*uint8)(unsafe.Add(a, uint32(r)+83)) = uint8(al)
	eg = *(*int32)(unsafe.Add(a, uint32(r)+328))
	bO = eg - 1
	*(*int32)(unsafe.Add(a, uint32(r)+328)) = bO
	if bO == al {
		goto bx
	}
	aN = al
by:
	*(*uint16)(unsafe.Add(a, uint32(r)+332)) = uint16(aN)
	aO = aN
j:
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = 7
	aP = aO
	goto bq
bx:
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(r)+334)))
	aN = eh
	goto by
br:
	m.StepsLeft = b - 1
	Fn1726(m, r, 7)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		goto bw
	}
	goto bs
bt:
	aQ = 7
	goto d
bv:
	em = *(*int32)(unsafe.Add(a, uint32(r)+72))
	aQ = bQ & em
	goto d
ap:
	bS = ex
	goto aq
as:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+56))
	an = bT
	Q = base.B2i32(bT == 0)
	goto at
au:
	if Q != 0 {
		eA = *(*int32)(unsafe.Add(a, uint32(c)+24))
		R = base.B2i32(eA < 5)
		goto av
	}
	fa = *(*int64)(unsafe.Add(a, uint32(an)+8))
	aU = c
	ao = an
	W = fa
	goto h
aw:
	if R != 0 {
		aT = c
		b5 = V
		goto aA
	}
	eC = *(*int32)(unsafe.Add(a, uint32(D)))
	S = eC
	goto ax
ay:
	m.StepsLeft = b - 1
	fb = Fn1709(m, S, 0)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		h = S
		i = R
		j = P
		k = Q
		l = d
		n = y
		p = V
		o = 10
		goto a
	}
	a1 = fb
	goto az
aB:
	eH = *(*int32)(unsafe.Add(a, uint32(aT)+52))
	bU = *(*int32)(unsafe.Add(a, uint32(eH)+8))
	fc = *(*int64)(unsafe.Add(a, uint32(bU)+24))
	bV = bU
	b6 = fc
	goto aC
aD:
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(eJ)+48))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bW
	*(*int64)(unsafe.Add(a, uint32(x))) = W
	aV = bW
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn2800(m, d, 16814394, x)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		h = aV
		i = ao
		j = P
		k = Q
		l = d
		n = y
		p = W
		o = 11
		goto a
	}
	goto aG
aH:
	H = 267
	goto b
aI:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(bY)+164))
	if eO == 0 {
		H = T
		goto b
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bY)))
	ap = eP
	goto aJ
aK:
	m.StepsLeft = b - 1
	eR = Fn1729(m, ap)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		h = ap
		i = aW
		j = aX
		k = T
		l = d
		n = y
		p = a2
		o = 12
		goto a
	}
	aY = eR
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aY
	aZ = x + 16
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn2800(m, d, 16819530, aZ)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		h = aZ
		i = aW
		j = aX
		k = T
		l = d
		n = y
		p = a2
		o = 13
		goto a
	}
	goto aP
aQ:
	m.G0 = x + 32
	m.StepsLeft = b
	return H
}
func Fn2850(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, by, bz, bA, bB, bC, g, bD, bE, bF, bG, bH, bI, bJ, h, v int32
	var l, aQ, aR, aS, aT, bK, bL, bM, bN, bO, bP, bQ, H, bR, bS, aU int32
	var bT, aV, n, aA, bU, bV, aW, I, bW, bX, bY, bZ, b0, aX, W, w int32
	var o, J, b1, i, aB, b2, b3, b4, x, y, K, p, z, b5, aY, b6 int32
	var b7, aZ, a0, X, A, b8, b9, Y, ca, cb, Z, cc, cd, a1, ce, aC int32
	var cf, cg, ch, ci, cj, a2, a3, a4, ck, cl, aa, cm, cn, a5, co, L int32
	var ab, ac, N, ad, ae, cp, cq, cr, cs, ct, cu, cv, O, cw, cx, cy int32
	var cz, cA, q, a6, a7, r, a8, cB, cC, cD, cE, cF, cG, cH, s, cI int32
	var cJ, aD, cK, c, af, P, cL, a9, cM, ba, cN, cO, ag, cP, bb, Q int32
	var cQ, aE, ah, cR, bc, cS, cT, bd, t, B, cU, cV, be, cW, cX, R int32
	var cY, aF, cZ, c0, c1, c2, c3, ai, c4, c5, c6, d, bf, bg, c7, c8 int32
	var c9, da, db, dc, dd, aj, de, bh, S, ak, df, bi, dg, bj, dh, di int32
	var aG, dj, aH, dk, dl, bk, dm, bl, j, dn, do, dp, bm, dq, dr, ds int32
	var dt, du, bn, bo, dv, dw, dx, aI, aJ, dy, dz, dA, dB, dC, dD, al int32
	var dE, dF, dG, aK, dH, aL, dI, am, an, dJ, dK, bp, e, T, U, dL int32
	var dM, ao, dN, bq, dO, dP, br, dQ, aM, dR, dS, ap, dT, dU, aq, dV int32
	var dW, dX, aN, dY, dZ, d0, d1, d2, bs, bt, bu, d3, d4, aO, d5, d6 int32
	var d7, C, D, E, F, G, d8, d9, ea, eb, ec, ed, V, ee, ef, eg int32
	var eh, ei, ar, as, at, au, av, aw, ax, ej, ek, el, em, en, eo, k int32
	var ep, eq, er int32
	var es, bv, et, bw, eu, u, ay, ev, ew, bx, ex, az int64
	var aP float64
	_, _, _, _, _ = bZ, cg, ci, dZ, d1
	f = 0
	by = m.G1
	if by == 2 {
		goto l
	}
	h = l0
	v = l1
	l = l2
	aQ = f
	aR = f
	aS = f
	aT = f
	bv = 0
m:
	bK = m.G1
	if bK == 2 {
		goto n
	}
	H = f
o:
	bR = m.G1
	if bR == 0 {
		goto p
	}
	W = aQ
	w = aR
	o = aS
	J = aT
	ay = bv
q:
	b1 = m.G1
	if b1 == 0 {
		goto r
	}
	x = v
	y = l
	K = W
	p = w
	z = o
s:
	b5 = m.G1
	aY = 0
	if base.B2i32(b5 == aY)|base.B2i32(H == aY) != 0 {
		goto t
	}
u:
	b7 = m.G1
	if b7 == 0 {
		goto v
	}
	X = h
	A = K
w:
	b8 = m.G1
	if b8 == 0 {
		goto x
	}
	Y = X
y:
	ca = m.G1
	if ca == 0 {
		goto z
	}
	Z = Y
A:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(H == 1) != 0 {
		goto B
	}
	aC = Z
C:
	cf = m.G1
	if cf == 0 {
		goto D
	}
	a3 = aC
E:
	a4 = a3
F:
	ck = m.G1
	if ck == 0 {
		goto G
	}
	aa = a4
H:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(H == 2) != 0 {
		goto I
	}
J:
	a5 = aa
K:
	co = m.G1
	if co == 0 {
		goto L
	}
	L = a5
	ab = x
	ac = y
	N = A
	ad = p
	ae = z
d:
	cp = m.G1
	if cp == 0 {
		goto M
	}
N:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(H == 3) != 0 {
		goto O
	}
h:
	ei = m.G1
	if ei == 0 {
		goto P
	}
Q:
	m.StepsLeft = b
	return
l:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 36
	bC = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	bE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	es = *(*int64)(unsafe.Add(a, uint32(g)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bI = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = bD
	v = bJ
	l = bE
	aQ = bF
	aR = bG
	aS = bH
	aT = bI
	bv = es
	goto m
c:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = ax
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = av
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = aw
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = J
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 36
	m.StepsLeft = b
	return
n:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	H = bQ
	goto o
p:
	bS = m.G0
	aU = bS - 16
	m.G0 = aU
	bT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	if aA&36 != 0 {
		goto R
	}
	if aA&8 != 0 {
		goto S
	}
	bw = 0
	if aA&18 == 0 {
		u = bw
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if bU == 0 {
		u = bw
		goto a
	}
	bV = m.G0
	aW = 16
	I = bV - aW
	m.G0 = I
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	m.StepsLeft = b - 1
	bZ = Fn1832(m, bW, I+8, bX, bY)
	a = m.M
	b = m.StepsLeft
	eu = *(*int64)(unsafe.Add(a, uint32(I)+8))
	m.G0 = I + aW
	u = eu
a:
	b0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(b0)+52))
	W = aX
	w = base.B2i32(aX == 0)
	o = aV
	J = aU
	ay = u
	goto q
R:
	et = *(*int64)(unsafe.Add(a, uint32(n)))
	u = et
	goto a
S:
	aP = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(aP, float64(-9.223372036854775e+18)) != 0 {
		goto T
	}
	if base.F64_gt(aP, float64(9.223372036854775e+18)) != 0 {
		goto U
	}
	u = base.I64_trunc_sat_f64_s(aP)
	goto a
T:
	u = int64(-9223372036854775807 - 1)
	goto a
U:
	u = 9223372036854775807
	goto a
r:
	if w != 0 {
		L = h
		ab = v
		ac = l
		N = W
		ad = w
		ae = o
		goto d
	}
	i = W
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if ev == ay {
		goto W
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aB != 0 {
		i = aB
		goto V
	}
	L = h
	ab = v
	ac = l
	N = aB
	ad = w
	ae = o
	goto d
W:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	switch b2 {
	case 0, 3:
		L = h
		ab = v
		ac = l
		N = i
		ad = w
		ae = o
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(i)+96)) = o
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	x = v - 1
	y = l + 4
	K = i
	p = b3
	z = b4
	goto s
t:
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32))(m, 17949540, K, h, x, y)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		ar = h
		as = x
		at = y
		au = K
		av = p
		aw = z
		ax = 0
		goto c
	}
	goto u
v:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(K)+96)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	X = base.B2i32(a0 == aZ)
	A = a0
	goto w
x:
	if X != 0 {
		a5 = X
		goto K
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[29]))
	Y = base.B2i32(b9 == 0)
	goto y
z:
	if Y != 0 {
		a4 = Y
		goto F
	}
	cb = *(*int32)(unsafe.Add(a, _consts[30]))
	Z = cb
	goto A
B:
	m.StepsLeft = b - 1
	cd = m.T0[Z].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	ce = m.G1
	if ce == a1 {
		ar = Z
		as = x
		at = y
		au = A
		av = p
		aw = z
		ax = a1
		goto c
	}
	aC = cd
	goto C
D:
	cg = 18698088
	ch = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = ch - aC
	ci = 18698124
	cj = *(*int32)(unsafe.Add(a, _consts[32]))
	a2 = cj - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = a2
	a3 = a2
	goto E
G:
	cl = *(*int32)(unsafe.Add(a, _consts[33]))
	aa = cl
	goto H
I:
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		ar = aa
		as = x
		at = y
		au = A
		av = p
		aw = z
		ax = 2
		goto c
	}
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	goto h
M:
	*(*int64)(unsafe.Add(a, uint32(J))) = ay
	goto N
O:
	cr = m.G1
	if cr == 2 {
		goto X
	}
	q = L
	a6 = N
	a7 = f
	r = J
	a8 = f
Y:
	cB = m.G1
	if cB == 2 {
		goto Z
	}
	s = f
aa:
	cI = m.G1
	if cI == 0 {
		goto ab
	}
	c = a6
	af = a7
	P = a8
ac:
	cL = m.G1
	if P != 0 {
		goto ad
	}
	a9 = 1
ae:
	if a9 != 0 {
		goto af
	}
	Q = P
ag:
	cQ = m.G1
	if cQ == 0 {
		goto ah
	}
	ah = af
ai:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(s == 1) != 0 {
		goto aj
	}
ak:
	cT = m.G1
	if cT == 0 {
		goto al
	}
	t = ah
	B = r
am:
	cU = m.G1
	if cU == 0 {
		goto an
	}
	R = B
ao:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(s == 2) != 0 {
		goto ap
	}
	aL = t
aq:
	dI = m.G1
	if dI == 0 {
		e = aL
		T = R
		U = Q
		goto i
	}
	am = aL
	an = R
e:
	dJ = m.G1
	if dJ == 0 {
		goto ar
	}
	bp = am
as:
	e = bp
	T = an
	U = Q
i:
	dL = m.G1
	if dL == 0 {
		goto at
	}
	ao = q
au:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(s == 3) != 0 {
		goto av
	}
	br = ao
aw:
	dQ = m.G1
	if dQ != 0 {
		goto ax
	}
	aM = base.B2i32(e == 0)
ay:
	dR = m.G1
	if dR == 0 {
		goto az
	}
	ap = aM
aA:
	dT = m.G1
	if dT == 0 {
		goto aB
	}
	aq = ap
aC:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(s == 4) != 0 {
		goto aD
	}
	aN = aq
aE:
	dY = m.G1
	if dY == 0 {
		goto aF
	}
	bt = aN
aG:
	bu = bt
aH:
	d3 = m.G1
	if d3 == 0 {
		goto aI
	}
	aO = bu
aJ:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(s == 5) != 0 {
		goto aK
	}
j:
	d7 = m.G1
	if d7 == 0 {
		goto aL
	}
k:
	eh = m.G1
	if eh == 1 {
		ar = L
		as = ab
		at = ac
		au = N
		av = ad
		aw = ae
		ax = 3
		goto c
	}
	goto h
X:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 20
	cv = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(O)))
	cx = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(O)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(O)+4))
	q = cw
	a6 = cA
	a7 = cy
	r = cx
	a8 = cz
	goto Y
b:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = G
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(V))) = C
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = F
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 20
	goto k
Z:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	s = cH
	goto aa
ab:
	cJ = m.G0
	aD = cJ - 112
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = r
	cK = *(*int32)(unsafe.Add(a, _consts[34]))
	c = aD
	af = 0
	P = cK
	goto ac
ad:
	a9 = cL
	goto ae
af:
	cM = m.G1
	ba = 0
	if base.B2i32(cM == ba)|base.B2i32(s == ba) != 0 {
		goto aM
	}
	ag = P
aN:
	cP = m.G1
	if ag != 0 {
		goto aO
	}
	bb = 1
aP:
	if bb == 0 {
		e = af
		T = r
		U = ag
		goto i
	}
	Q = ag
	goto ag
aM:
	m.StepsLeft = b - 1
	cN = Fn1662(m)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		C = q
		D = af
		E = r
		F = P
		G = 0
		goto b
	}
	ag = cN
	goto aN
aO:
	bb = cP
	goto aP
ah:
	aE = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aE
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 32
	ah = c + 8
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn1667(m, ah, 16893293, r)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cS = m.G1
	if cS == bc {
		C = q
		D = ah
		E = r
		F = Q
		G = bc
		goto b
	}
	goto ak
al:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = bd
	B = base.B2i32(bd == 0)
	goto am
an:
	if B != 0 {
		am = t
		an = B
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(t+cV))) = uint8(be)
	cW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cW == be {
		am = t
		an = B
		goto e
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if cX&4 != 0 {
		am = t
		an = B
		goto e
	}
	R = c + 8
	goto ao
ap:
	aF = 0
	cZ = m.G1
	if cZ == 2 {
		goto aQ
	}
	d = R
	bf = aF
	bg = aF
	bx = 0
aR:
	c7 = m.G1
	if c7 == 2 {
		goto aS
	}
	aj = aF
aT:
	de = m.G1
	if de == 0 {
		goto aU
	}
	S = bf
	ak = bg
	az = bx
aV:
	df = m.G1
	if ak != 0 {
		goto aW
	}
	bi = 1
aX:
	if bi != 0 {
		goto aY
	}
	aH = S
aZ:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(aj == 1) != 0 {
		goto a0
	}
	bl = aH
a1:
	j = bl
a2:
	dn = m.G1
	do = m.G1
	if do != 0 {
		goto a3
	}
	if j != 0 {
		goto a4
	}
	dt = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(dt)
	du = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bn = base.B2i32(du == 0)
a5:
	if bn != 0 {
		goto a6
	}
	bo = 1
a7:
	if bo != 0 {
		goto a8
	}
a9:
	dx = m.G1
	if dx == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dH = m.G1
	if dH == 1 {
		C = q
		D = t
		E = R
		F = Q
		G = 2
		goto b
	}
	aL = aK
	goto aq
aQ:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 20
	c3 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ew = *(*int64)(unsafe.Add(a, uint32(ai)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	d = c4
	bf = c6
	bg = c5
	bx = ew
	goto aR
g:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = aJ
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(al))) = d
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(al)+12)) = az
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 20
	aK = 0
	goto f
aS:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aj = dd
	goto aT
aU:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	ex = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	S = bh
	ak = base.B2i32(bh == 0)
	az = ex + 1
	goto aV
aW:
	bi = df
	goto aX
aY:
	dg = m.G1
	bj = 0
	if base.B2i32(dg == bj)|base.B2i32(aj == bj) != 0 {
		goto bb
	}
	aG = S
bc:
	dj = m.G1
	if dj == 0 {
		j = aG
		goto a2
	}
	aH = aG
	goto aZ
bb:
	m.StepsLeft = b - 1
	dh = Fn1678(m, S, az)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		aI = S
		aJ = 0
		goto g
	}
	aG = dh
	goto bc
a0:
	m.StepsLeft = b - 1
	dl = Fn1663(m, az)
	a = m.M
	b = m.StepsLeft
	bk = 1
	dm = m.G1
	if dm == bk {
		aI = aH
		aJ = bk
		goto g
	}
	bl = dl
	goto a1
a3:
	bn = ak
	goto a5
a4:
	dp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bm = dp + 1
	if bm != 0 {
		goto bd
	}
be:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	ds = dr | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(ds)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	aK = j
	goto f
bd:
	dq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, j, dq, bm)
	goto be
a6:
	bo = dn
	goto a7
a8:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(aj == 2) != 0 {
		goto bf
	}
bg:
	goto a9
bf:
	m.StepsLeft = b - 1
	Fn1674(m, d)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		aI = j
		aJ = 2
		goto g
	}
	goto bg
ba:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	aK = j
	goto f
ar:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bp = dK
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 1
	dM = *(*int32)(unsafe.Add(a, uint32(q)))
	ao = dM
	goto au
av:
	bq = 1
	m.StepsLeft = b - 1
	dO = Fn1723(m, ao, e, -1, bq, -1)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == bq {
		C = ao
		D = e
		E = T
		F = U
		G = 3
		goto b
	}
	br = dO
	goto aw
ax:
	aM = br
	goto ay
az:
	if aM != 0 {
		goto j
	}
	dS = *(*int32)(unsafe.Add(a, _consts[29]))
	ap = base.B2i32(dS == 0)
	goto aA
aB:
	if ap != 0 {
		bu = ap
		goto aH
	}
	dU = *(*int32)(unsafe.Add(a, _consts[30]))
	aq = dU
	goto aC
aD:
	m.StepsLeft = b - 1
	dW = m.T0[aq].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		C = aq
		D = e
		E = T
		F = U
		G = 4
		goto b
	}
	aN = dW
	goto aE
aF:
	dZ = 18698088
	d0 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = d0 - aN
	d1 = 18698124
	d2 = *(*int32)(unsafe.Add(a, _consts[32]))
	bs = d2 - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = bs
	bt = bs
	goto aG
aI:
	d4 = *(*int32)(unsafe.Add(a, _consts[33]))
	aO = d4
	goto aJ
aK:
	m.StepsLeft = b - 1
	m.T0[aO].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		C = aO
		D = e
		E = T
		F = U
		G = 5
		goto b
	}
	goto j
aL:
	m.G0 = c + 112
	goto k
P:
	m.G0 = J + 16
	goto Q
}
func Fn3007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, br, bs, bt, bu, bv, d, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, e, I, z, aF, aX, aa, ab, aG, aY, aZ, aH, bH, bI, bJ int32
	var bK, bL, bM, bN, f, bO, bP, ac, aI, a0, ad, J, A, a1, a2, B int32
	var K, aJ, ae, a3, bQ, aK, a4, af, ag, ah, ai, aj, ak, al, bR, i int32
	var g, L, aL, u, C, v, aM, w, bS, a5, bT, a6, bU, bV, am, bW int32
	var bX, aN, bY, a7, bZ, aO, N, b0, b1, an, b2, b3, a8, b4, O, b5 int32
	var b6, a9, ba, b7, b8, ao, b9, ap, aq, ca, cb, cc, x, cd, ce, ar int32
	var cf, cg, ch, aP, ci, cj, ck, aQ, cl, cm, cn, D, bb, bc, P, bd int32
	var as, co, cp, at, cq, cr, cs, au, ct, av, c, aw, cu, cv, Q, R int32
	var y, cw, cx, cy, S, cz, be, bf, bg, bh, bi, cA, cB, T, U, V int32
	var W, X, cC, cD, cE, ax, cF, aR, Y, Z, aS, E, F, cG, bj, ay int32
	var az, cH, cI, aA, cJ, cK, bk, cL, bl, cM, aB, aC, cN, cO, aD, cP int32
	var cQ, cR, aT, cS, cT, cU, cV, cW, bm, bn, bo, bp, cX, cY, aU, cZ int32
	var c0, G, H, c1, j, k, l, n, o, p, q, r, s, c2, c3, c4 int32
	var c5, c6, c7, h, c8, c9, da int32
	var bq, aV, aW, aE, db, dc int64
	_, _, _, _ = cj, cm, cT, cV
	t = 0
	br = m.G1
	if br == 2 {
		goto i
	}
	e = l0
	I = l1
	z = l2
	aF = l3
	aX = t
	aa = t
	ab = t
	aG = t
	aY = t
	aZ = t
	aH = t
j:
	bH = m.G1
	if bH == 2 {
		goto k
	}
	f = t
l:
	bO = m.G1
	if bO == 0 {
		goto m
	}
	i = I
	g = z
	L = aX
	aL = aa
	u = ab
	C = aG
	v = aY
	aM = aZ
	w = aH
n:
	bS = m.G1
	if L != 0 {
		goto o
	}
	a5 = 1
p:
	if a5 == 0 {
		aN = L
		goto f
	}
	bT = m.G1
	a6 = 0
	if base.B2i32(bT == a6)|base.B2i32(f == a6) != 0 {
		goto q
	}
	am = L
r:
	bW = m.G1
	if bW == 0 {
		goto s
	}
	aN = am
f:
	bY = m.G1
	if bY == 0 {
		goto t
	}
	aO = aN
	N = aL
u:
	b0 = m.G1
	if b0 == 0 {
		goto v
	}
	an = aO
w:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	O = N
y:
	b5 = m.G1
	if b5 == 0 {
		goto z
	}
	ap = an
	aq = C
A:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	x = O
C:
	cd = m.G1
	if cd == 0 {
		goto D
	}
	ar = ap
E:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
	aP = ar
G:
	ci = m.G1
	if ci == 0 {
		goto H
	}
	P = aP
	bd = x
	as = aq
I:
	co = m.G1
	if co == 0 {
		goto J
	}
	at = bd
K:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	au = at
M:
	ct = m.G1
	if ct == 0 {
		goto N
	}
	av = P
	c = au
	aw = as
c:
	cu = m.G1
	if cu == 0 {
		goto O
	}
	Q = av
	R = aw
	y = w
P:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(f == 5) != 0 {
		goto Q
	}
	S = u
R:
	cz = m.G1
	if cz == 0 {
		goto S
	}
	T = e
	U = i
	V = g
	W = Q
	X = R
T:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 6) != 0 {
		goto U
	}
	ax = S
V:
	cF = m.G1
	if cF == 0 {
		goto W
	}
	aR = T
	Y = U
	Z = V
	aS = W
	E = ax
	F = X
g:
	cG = m.G1
	if cG == 0 {
		goto X
	}
	ay = aR
	az = aS
Y:
	cH = m.G1
	if cH == 0 {
		goto Z
	}
	aA = ay
aa:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(f == 7) != 0 {
		goto ab
	}
ac:
	bk = aA
ad:
	cL = m.G1
	if cL == 0 {
		goto ae
	}
	aB = bk
	aC = az
af:
	cN = m.G1
	if cN == 0 {
		goto ag
	}
	aD = aB
ah:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(f == 8) != 0 {
		goto ai
	}
	aT = F
aj:
	cS = m.G1
	if cS == 0 {
		goto ak
	}
	bn = aD
al:
	bo = bn
	bp = aT
am:
	cX = m.G1
	if cX == 0 {
		goto an
	}
	aU = bo
ao:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(f == 9) != 0 {
		goto ap
	}
aq:
	G = aC
	H = E
b:
	c1 = m.G1
	if c1 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 44
	bv = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	by = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = bw
	I = bG
	z = bx
	aF = by
	aX = bz
	aa = bA
	ab = bC
	aG = bB
	aY = bD
	aZ = bE
	aH = bF
	goto j
a:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = s
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = aM
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = r
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 44
	m.StepsLeft = b
	return 0
k:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	f = bN
	goto l
m:
	bP = m.G0
	ac = bP - 16
	m.G0 = ac
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aI
	a0 = 16948583
	if z <= aI {
		af = I
		ag = z
		ah = aa
		ai = ab
		aj = aG
		ak = a0
		al = aH
		goto d
	}
	ad = z<<2 + I
	J = I
	A = z
	a1 = aa
	a2 = ab
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(J)))
	if B == 0 {
		goto at
	}
	K = 0
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(K+B))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[35]))))
	if aJ == ae {
		goto av
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[28]))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[28]))))
	if a3 == bQ {
		goto h
	}
	af = J
	ag = A
	ah = K
	ai = a3
	aj = B
	ak = B
	al = ad
d:
	bR = *(*int32)(unsafe.Add(a, _consts[34]))
	i = af
	g = ag
	L = bR
	aL = ah
	u = ai
	C = aj
	v = ac
	aM = ak
	w = al
	goto n
at:
	af = J
	ag = A
	ah = a1
	ai = a2
	aj = B
	ak = 0
	al = ad
	goto d
h:
	K = K + 1
	goto au
aw:
	aK = 1
	a4 = base.B2i32(aK < A)
	if aK < A {
		J = J + 4
		A = A - aK
		a1 = a4
		a2 = ae
		goto as
	}
	af = ad
	ag = 0
	ah = a4
	ai = ae
	aj = B
	ak = a0
	al = ad
	goto d
av:
	if aJ == 0 {
		goto aw
	}
	goto h
o:
	a5 = bS
	goto p
q:
	m.StepsLeft = b - 1
	bU = Fn1662(m)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		j = e
		k = i
		l = g
		n = L
		o = aL
		p = u
		q = C
		r = w
		s = 0
		goto a
	}
	am = bU
	goto r
s:
	bX = base.B2i32(am == 0)
	if am == 0 {
		aN = bX
		goto f
	}
	G = 0
	H = 7
	goto b
t:
	a7 = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[29]))
	aO = a7
	N = base.B2i32(bZ == a7)
	goto u
v:
	if N != 0 {
		P = aO
		bd = N
		as = C
		goto I
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[36]))
	an = b1
	goto w
x:
	m.StepsLeft = b - 1
	b3 = m.T0[an].(func(*base.Module, int32) int32)(m, 148)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	b4 = m.G1
	if b4 == a8 {
		j = e
		k = i
		l = g
		n = an
		o = N
		p = u
		q = C
		r = w
		s = a8
		goto a
	}
	O = b3
	goto y
z:
	b6 = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(b6) <= 147 {
		goto ax
	}
ay:
	bq = *(*int64)(unsafe.Add(a, _consts[38]))
	if bq <= 0 {
		ao = C
		goto e
	}
	a9 = 0
	aV = base.I64_extend_i32_s(O)
	aW = int64(*(*uint32)(unsafe.Add(a, _consts[31])))
	ba = base.B2i32(aW < bq-aV)
	if ba == a9 {
		goto az
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = 0
	ao = ba
e:
	b9 = *(*int32)(unsafe.Add(a, _consts[40]))
	ap = b9
	aq = ao
	goto A
ax:
	*(*int32)(unsafe.Add(a, _consts[37])) = 148
	goto ay
az:
	*(*int32)(unsafe.Add(a, _consts[39])) = 1
	aE = *(*int64)(unsafe.Add(a, _consts[41]))
	b7 = base.B2i32(aE == 0)
	if aE == 0 {
		ao = b7
		goto e
	}
	b8 = base.B2i32(aW < aE-aV)
	if aW < aE-aV {
		ao = b8
		goto e
	}
	G = a9
	H = 7
	goto b
B:
	m.StepsLeft = b - 1
	cb = m.T0[ap].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		j = e
		k = i
		l = g
		n = ap
		o = O
		p = u
		q = aq
		r = w
		s = 2
		goto a
	}
	x = cb
	goto C
D:
	if x != 0 {
		ce = *(*int32)(unsafe.Add(a, _consts[30]))
		ar = ce
		goto E
	}
	G = 0
	H = 7
	goto b
F:
	m.StepsLeft = b - 1
	cg = m.T0[ar].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		j = e
		k = i
		l = g
		n = ar
		o = x
		p = u
		q = aq
		r = w
		s = 3
		goto a
	}
	aP = cg
	goto G
H:
	cj = 18698088
	ck = *(*int32)(unsafe.Add(a, _consts[31]))
	aQ = ck + aP
	*(*int32)(unsafe.Add(a, _consts[31])) = aQ
	cl = *(*int32)(unsafe.Add(a, _consts[42]))
	if uint32(cl) < uint32(aQ) {
		goto aA
	}
aB:
	cm = 18698124
	cn = *(*int32)(unsafe.Add(a, _consts[32]))
	D = cn + 1
	*(*int32)(unsafe.Add(a, _consts[32])) = D
	bb = *(*int32)(unsafe.Add(a, _consts[43]))
	bc = base.B2i32(uint32(D) <= uint32(bb))
	if uint32(D) <= uint32(bb) {
		av = D
		c = x
		aw = bc
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = D
	av = D
	c = x
	aw = bc
	goto c
aA:
	*(*int32)(unsafe.Add(a, _consts[42])) = aQ
	goto aB
J:
	cp = *(*int32)(unsafe.Add(a, _consts[40]))
	at = cp
	goto K
L:
	m.StepsLeft = b - 1
	cr = m.T0[at].(func(*base.Module, int32) int32)(m, 148)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		j = e
		k = i
		l = g
		n = P
		o = at
		p = u
		q = as
		r = w
		s = 4
		goto a
	}
	au = cr
	goto M
N:
	if au != 0 {
		av = P
		c = au
		aw = as
		goto c
	}
	G = P
	H = 7
	goto b
O:
	base.MemoryFill(m, c, int32(0), int32(148))
	cv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Q = v + 12
	R = v + 8
	y = cv
	goto P
Q:
	m.StepsLeft = b - 1
	cx = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, aM, Q, R)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		j = e
		k = i
		l = g
		n = Q
		o = c
		p = u
		q = R
		r = y
		s = 5
		goto a
	}
	S = cx
	goto R
S:
	if S != 0 {
		aR = e
		Y = i
		Z = g
		aS = Q
		E = S
		F = R
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(v)+8))
	db = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(c))) = db
	dc = *(*int64)(unsafe.Add(a, uint32(be)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dc
	bf = 1
	if g <= bf {
		goto aC
	}
	bg = g
aD:
	bh = bg - 1
	if bh != 0 {
		goto aE
	}
	bi = 0
aF:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(v)+12))
	T = cB
	U = bi
	V = c + 16
	W = bh
	X = cA
	goto T
aC:
	bg = bf
	goto aD
aE:
	bi = i + 4
	goto aF
U:
	m.StepsLeft = b - 1
	cD = m.T0[X].(func(*base.Module, int32, int32, int32, int32) int32)(m, T, U, W, V)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		j = T
		k = U
		l = V
		n = W
		o = c
		p = S
		q = X
		r = y
		s = 6
		goto a
	}
	ax = cD
	goto V
W:
	if ax != 0 {
		aR = T
		Y = U
		Z = V
		aS = W
		E = ax
		F = X
		goto g
	}
	G = c
	H = 0
	goto b
X:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = base.B2i32(bj == 0)
	az = bj
	goto Y
Z:
	if ay != 0 {
		bk = ay
		goto ad
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = cI
	goto aa
ab:
	m.StepsLeft = b - 1
	m.T0[aA].(func(*base.Module, int32))(m, az)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		j = aA
		k = Y
		l = Z
		n = az
		o = c
		p = E
		q = F
		r = y
		s = 7
		goto a
	}
	goto ac
ae:
	bl = 0
	cM = *(*int32)(unsafe.Add(a, _consts[29]))
	aB = base.B2i32(cM == bl)
	aC = bl
	goto af
ag:
	if aB != 0 {
		bo = aB
		bp = F
		goto am
	}
	cO = *(*int32)(unsafe.Add(a, _consts[30]))
	aD = cO
	goto ah
ai:
	m.StepsLeft = b - 1
	cQ = m.T0[aD].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		j = aD
		k = Y
		l = Z
		n = aC
		o = c
		p = E
		q = F
		r = y
		s = 8
		goto a
	}
	aT = cQ
	goto aj
ak:
	cT = 18698088
	cU = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = cU - aT
	cV = 18698124
	cW = *(*int32)(unsafe.Add(a, _consts[32]))
	bm = cW - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = bm
	bn = bm
	goto al
an:
	cY = *(*int32)(unsafe.Add(a, _consts[33]))
	aU = cY
	goto ao
ap:
	m.StepsLeft = b - 1
	m.T0[aU].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		j = aU
		k = Y
		l = Z
		n = aC
		o = c
		p = E
		q = bp
		r = y
		s = 9
		goto a
	}
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(aF))) = G
	m.G0 = v + 16
	m.StepsLeft = b
	return H
}
func Fn3016(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bo, bp, bq, br, bs, y, bt, bu, bv, bw, bx, by, bz, bA, c int32
	var ao, ap, aN, Z, aO, aa, C, bB, bC, bD, bE, bF, bG, bH, f, bI int32
	var bJ, aq, aP, bK, ab, h, bL, ac, bM, aQ, bN, bO, ar, bP, g, bQ int32
	var bR, as, ad, ae, bS, bT, aR, bU, z, bV, aS, at, bW, aT, bX, af int32
	var ag, D, bY, aU, bZ, b0, E, b1, b2, ah, b3, b4, ai, b5, b6, b7 int32
	var au, b8, b9, aV, ca, cb, aW, aX, aY, aZ, H, cc, cd, aj, ce, cf int32
	var cg, a0, av, a1, I, A, ch, ci, cj, ak, ck, a2, aw, P, cl, cm int32
	var cn, co, al, cp, Q, a3, ax, cq, a4, a5, a6, u, J, d, e, K int32
	var cr, ay, s, v, cs, a7, ct, cu, cv, a8, cw, F, cx, a9, cy, cz int32
	var cA, R, cB, cC, cD, cE, az, cF, ba, am, cG, cH, cI, bb, cJ, aA int32
	var aB, cK, cL, cM, S, cN, cO, T, bc, cP, cQ, cR, bd, cS, be, cT int32
	var cU, cV, cW, U, V, cX, bf, cY, cZ, c0, an, c1, bg, aC, c2, bh int32
	var bi, aD, L, c3, c4, c5, t, c6, c7, bj, c8, c9, aE, aF, aG, da int32
	var aH, db, dc, dd, W, X, de, bk, df, i, j, k, l, n, o, p int32
	var q, dg, dh, di, dj, dk, dl, B, dm, dn, do int32
	var dp, aI, dq, bl, aJ, w, dr, N, bm, x, ds, bn, aK, aL, O, Y int64
	var aM, r int64
	_, _, _ = b9, ca, dc
	G = 0
	bo = m.G1
	if bo == 2 {
		goto e
	}
	c = l0
	ao = l1
	ap = G
	aN = G
	Z = G
	aO = G
	aa = G
	C = G
	aI = 0
f:
	bB = m.G1
	if bB == 2 {
		goto g
	}
	f = G
h:
	bI = m.G1
	if bI == 0 {
		goto i
	}
	ab = aN
	h = aO
j:
	bL = m.G1
	if bL == 0 {
		goto k
	}
	ac = ao
	aJ = aI
l:
	bM = m.G1
	aQ = 0
	if base.B2i32(bM == aQ)|base.B2i32(f == aQ) != 0 {
		goto m
	}
	ar = ac
n:
	bP = m.G1
	if bP == 0 {
		goto o
	}
	g = ar
	w = aJ
p:
	bQ = m.G1
	if bQ == 0 {
		goto q
	}
	ad = ap
	ae = ab
r:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	z = ad
t:
	bV = m.G1
	if bV == 0 {
		goto u
	}
	af = ae
	ag = Z
	D = aa
v:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	E = af
x:
	b1 = m.G1
	if b1 == 0 {
		goto y
	}
	ah = ag
z:
	b3 = m.G1
	if b3 == 0 {
		goto A
	}
	ai = ah
B:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
	au = ai
D:
	b8 = m.G1
	if b8 == 0 {
		goto E
	}
	aX = au
	aY = C
F:
	aZ = aX
	H = aY
G:
	cc = m.G1
	if cc == 0 {
		goto H
	}
	aj = aZ
I:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
K:
	cg = m.G1
	if cg == 0 {
		goto L
	}
	I = z
	A = aj
M:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(f == 5) != 0 {
		goto N
	}
	ak = E
O:
	ck = m.G1
	if ck == 0 {
		goto P
	}
	aw = ak
	P = D
Q:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(f == 6) != 0 {
		goto R
	}
	N = w
S:
	cn = m.G1
	if cn == 0 {
		goto T
	}
	a4 = aw
	a5 = P
	a6 = H
U:
	u = I
	J = a4
	d = A
	e = a5
	K = a6
	x = N
b:
	cr = m.G1
	if cr == 0 {
		goto V
	}
	s = J
	v = K
W:
	cs = m.G1
	if v != 0 {
		goto X
	}
	a7 = 1
Y:
	if a7 != 0 {
		goto Z
	}
	F = c
aa:
	cx = m.G1
	if e != 0 {
		goto ab
	}
	a9 = 1
ac:
	if a9 != 0 {
		goto ad
	}
	aA = F
	aB = u
	O = x
ae:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(f == 11) != 0 {
		goto af
	}
	S = aB
ag:
	cN = m.G1
	cO = m.G1
	if cO != 0 {
		goto ah
	}
	T = base.B2i32(S == 0)
ai:
	if T != 0 {
		goto aj
	}
	bc = 1
ak:
	if bc != 0 {
		goto al
	}
	be = T
am:
	cT = m.G1
	if cT == 0 {
		goto an
	}
	U = be
	V = S
ao:
	cX = m.G1
	if V != 0 {
		goto ap
	}
	bf = 1
aq:
	if bf != 0 {
		goto ar
	}
	aC = V
as:
	c2 = m.G1
	if c2 == 0 {
		goto at
	}
	aD = U
	L = v
	Y = O
au:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(f == 14) != 0 {
		goto av
	}
	t = aD
aw:
	c6 = m.G1
	if c6 == 0 {
		goto ax
	}
	aE = t
	aF = aC
	aG = L
	aM = Y
d:
	da = m.G1
	if da != 0 {
		goto ay
	}
	aH = 7
az:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(f == 15) != 0 {
		goto aA
	}
aB:
	W = aH
	X = s
c:
	de = m.G1
	if de == 0 {
		goto aC
	}
aD:
	bk = W
aE:
	df = m.G1
	if df == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 40
	bs = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	bu = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(y)+20))
	by = *(*int32)(unsafe.Add(a, uint32(y)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(y)+28))
	dp = *(*int64)(unsafe.Add(a, uint32(y)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = bt
	ao = bA
	ap = bu
	aN = bv
	Z = bw
	aO = bx
	aa = by
	C = bz
	aI = dp
	goto f
a:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = q
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = r
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 40
	m.StepsLeft = b
	return 0
g:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	f = bH
	goto h
i:
	bJ = m.G0
	aq = bJ - 48
	m.G0 = aq
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(aq)+44)) = aP
	bK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ab = base.B2i32(bK == aP)
	h = aq
	goto j
k:
	if ab != 0 {
		g = ao
		w = aI
		goto p
	}
	dq = *(*int64)(unsafe.Add(a, uint32(c)+12))
	bl = base.I64_rotl(dq, int64(32))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bl
	ac = h + 32
	aJ = bl
	goto l
m:
	m.StepsLeft = b - 1
	bN = Fn1683(m, 16811845, ac)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		i = c
		j = ac
		k = ap
		l = ab
		n = Z
		o = aa
		p = C
		r = aJ
		q = 0
		goto a
	}
	ar = bN
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ar
	bk = 1
	goto aE
q:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bR
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = as
	ad = h + 16
	ae = h + 44
	goto r
s:
	m.StepsLeft = b - 1
	bT = Fn2802(m, ae, 16977698, ad)
	a = m.M
	b = m.StepsLeft
	aR = 1
	bU = m.G1
	if bU == aR {
		i = c
		j = g
		k = ad
		l = ae
		n = Z
		o = aa
		p = C
		r = w
		q = aR
		goto a
	}
	z = bT
	goto t
u:
	if z != 0 {
		bX = *(*int32)(unsafe.Add(a, uint32(c)+20))
		af = bX
		ag = h + 40
		D = 0
		goto v
	}
	aS = 0
	at = *(*int32)(unsafe.Add(a, uint32(h)+44))
	bW = base.B2i32(at == 1)
	if at == 1 {
		goto aG
	}
	aT = at
aH:
	u = aT
	J = bW
	d = aS
	e = 0
	K = C
	x = w
	goto b
aG:
	aT = aS
	goto aH
w:
	aU = 0
	m.StepsLeft = b - 1
	bZ = Fn1707(m, af, z, -1, 128, aU, ag, aU)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		i = c
		j = g
		k = z
		l = af
		n = ag
		o = D
		p = C
		r = w
		q = 2
		goto a
	}
	E = bZ
	goto x
y:
	b2 = *(*int32)(unsafe.Add(a, _consts[29]))
	ah = base.B2i32(b2 == 0)
	goto z
A:
	if ah != 0 {
		aZ = ah
		H = C
		goto G
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[30]))
	ai = b4
	goto B
C:
	m.StepsLeft = b - 1
	b6 = m.T0[ai].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		i = c
		j = g
		k = z
		l = E
		n = ai
		o = D
		p = C
		r = w
		q = 3
		goto a
	}
	au = b6
	goto D
E:
	b9 = 18698088
	aV = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = aV - au
	ca = 18698124
	cb = *(*int32)(unsafe.Add(a, _consts[32]))
	aW = cb - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = aW
	aX = aW
	aY = aV
	goto F
H:
	cd = *(*int32)(unsafe.Add(a, _consts[33]))
	aj = cd
	goto I
J:
	m.StepsLeft = b - 1
	m.T0[aj].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		i = c
		j = g
		k = z
		l = E
		n = aj
		o = D
		p = H
		r = w
		q = 4
		goto a
	}
	goto K
L:
	a0 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a0
	if E != a0 {
		goto aI
	}
	av = 0
aJ:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if a1 == 0 {
		goto aK
	}
	I = av
	A = a1
	goto M
aI:
	av = E
	goto aJ
aK:
	u = av
	J = E
	d = 0
	e = D
	K = H
	x = w
	goto b
N:
	m.StepsLeft = b - 1
	ci = Fn1708(m, A)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		i = c
		j = g
		k = I
		l = E
		n = A
		o = D
		p = H
		r = w
		q = 5
		goto a
	}
	ak = ci
	goto O
P:
	a2 = base.B2i32(ak != 100)
	if ak != 100 {
		u = I
		J = a2
		d = A
		e = D
		K = H
		x = w
		goto b
	}
	aw = a2
	P = 0
	goto Q
R:
	m.StepsLeft = b - 1
	dr = Fn1709(m, A, 0)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		i = c
		j = g
		k = I
		l = aw
		n = A
		o = P
		p = H
		r = w
		q = 6
		goto a
	}
	N = dr
	goto S
T:
	co = *(*int32)(unsafe.Add(a, uint32(c)+24))
	al = *(*int32)(unsafe.Add(a, uint32(co)+52))
	cp = base.B2i32(al == 0)
	if al == 0 {
		u = I
		J = al
		d = A
		e = P
		K = cp
		x = N
		goto b
	}
	Q = al
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	a3 = base.B2i32(bm == N)
	if bm == N {
		goto aM
	}
	ax = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if ax != 0 {
		Q = ax
		goto aL
	}
	u = I
	J = ax
	d = A
	e = P
	K = a3
	x = N
	goto b
aM:
	cq = *(*int32)(unsafe.Add(a, uint32(Q)))
	a4 = Q
	a5 = cq
	a6 = a3
	goto U
V:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ay
	s = ay
	v = base.B2i32(u == ay)
	goto W
X:
	a7 = cs
	goto Y
Z:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(f == 7) != 0 {
		goto aN
	}
	a8 = c
aO:
	cw = m.G1
	if cw == 0 {
		W = u
		X = s
		goto c
	}
	F = a8
	goto aa
aN:
	m.StepsLeft = b - 1
	cu = Fn1714(m, d)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		i = c
		j = g
		k = u
		l = s
		n = d
		o = e
		p = v
		r = x
		q = 7
		goto a
	}
	a8 = cu
	goto aO
ab:
	a9 = cx
	goto ac
ad:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 8) != 0 {
		goto aP
	}
	R = u
aQ:
	cB = m.G1
	if cB == 0 {
		goto aR
	}
	aK = x
aS:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 9) != 0 {
		goto aT
	}
	az = R
aU:
	cF = m.G1
	if cF == 0 {
		goto aV
	}
	ba = az
aW:
	am = ba
	aL = aK
aX:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 10) != 0 {
		goto aY
	}
	bb = F
aZ:
	cJ = m.G1
	if cJ == 0 {
		W = am
		X = s
		goto c
	}
	aA = bb
	aB = am
	O = aL
	goto ae
aP:
	m.StepsLeft = b - 1
	cz = Fn1714(m, d)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		i = F
		j = g
		k = u
		l = s
		n = d
		o = e
		p = v
		r = x
		q = 8
		goto a
	}
	R = cz
	goto aQ
aR:
	if R != 0 {
		am = R
		aL = x
		goto aX
	}
	ds = *(*int64)(unsafe.Add(a, uint32(F)+12))
	bn = base.I64_rotl(ds, int64(32))
	*(*int64)(unsafe.Add(a, uint32(h))) = bn
	aK = bn
	goto aS
aT:
	m.StepsLeft = b - 1
	cD = Fn1683(m, 16812085, h)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		i = F
		j = g
		k = R
		l = s
		n = d
		o = e
		p = v
		r = aK
		q = 9
		goto a
	}
	az = cD
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = az
	ba = 1
	goto aW
aY:
	m.StepsLeft = b - 1
	cH = Fn1714(m, 0)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		i = F
		j = g
		k = am
		l = s
		n = d
		o = e
		p = v
		r = aL
		q = 10
		goto a
	}
	bb = cH
	goto aZ
af:
	m.StepsLeft = b - 1
	cL = Fn2822(m, e)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		i = aA
		j = g
		k = aB
		l = s
		n = d
		o = e
		p = v
		r = O
		q = 11
		goto a
	}
	S = cL
	goto ag
ah:
	T = aA
	goto ai
aj:
	bc = cN
	goto ak
al:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(f == 12) != 0 {
		goto a0
	}
	bd = T
a1:
	cS = m.G1
	if cS == 0 {
		W = S
		X = s
		goto c
	}
	be = bd
	goto am
a0:
	m.StepsLeft = b - 1
	cQ = Fn1714(m, d)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		i = T
		j = g
		k = S
		l = s
		n = d
		o = e
		p = v
		r = O
		q = 12
		goto a
	}
	bd = cQ
	goto a1
an:
	cU = *(*int32)(unsafe.Add(a, _consts[34]))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+16))
	U = cW
	V = cU
	goto ao
ap:
	bf = cX
	goto aq
ar:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 13) != 0 {
		goto a2
	}
	an = V
a3:
	c1 = m.G1
	if an != 0 {
		goto a4
	}
	bg = 1
a5:
	if bg == 0 {
		aE = U
		aF = an
		aG = v
		aM = O
		goto d
	}
	aC = an
	goto as
a2:
	m.StepsLeft = b - 1
	cZ = Fn1662(m)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		i = U
		j = g
		k = V
		l = s
		n = d
		o = e
		p = v
		r = O
		q = 13
		goto a
	}
	an = cZ
	goto a3
a4:
	bg = c1
	goto a5
at:
	bh = U << 4
	bi = bh + 88
	aD = bh
	L = bi
	Y = base.I64_extend_i32_u(bi)
	goto au
av:
	m.StepsLeft = b - 1
	c4 = Fn1663(m, Y)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		i = aD
		j = g
		k = aC
		l = s
		n = d
		o = e
		p = L
		r = Y
		q = 14
		goto a
	}
	t = c4
	goto aw
ax:
	c7 = base.B2i32(t == 0)
	if t == 0 {
		aE = t
		aF = c7
		aG = L
		aM = Y
		goto d
	}
	if L != 0 {
		goto a6
	}
a7:
	bj = t + 88
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = bj
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = e
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = c9<<3 + bj
	W = 0
	X = t
	goto c
a6:
	base.MemoryFill(m, t, int32(0), L)
	goto a7
ay:
	aH = aF
	goto az
aA:
	m.StepsLeft = b - 1
	dc = Fn1714(m, d)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		i = aE
		j = g
		k = aH
		l = s
		n = d
		o = e
		p = aG
		r = aM
		q = 15
		goto a
	}
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	goto aD
aF:
	m.G0 = h + 48
	m.StepsLeft = b
	return bk
}
func Fn3322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, cj, ck, cl, cm, cn, i, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var d, an, c, e, E, bj, V, bk, f, cx, cy, cz, cA, cB, cC, cD int32
	var r, cE, bl, ao, F, W, j, cF, X, cG, Y, ap, cH, bm, G, Z int32
	var H, k, cI, bn, cJ, cK, s, cL, cM, cN, aa, ab, aq, cO, cP, ar int32
	var bo, as, bp, t, u, bq, at, br, bs, bt, au, bu, ac, bv, bw, bx int32
	var av, aw, by, bz, bA, ax, bB, bC, bD, bE, bF, bG, ay, bH, ad, az int32
	var o, cQ, bI, aA, cR, bJ, I, aB, ae, cS, cT, J, aC, af, aD, cU int32
	var bK, aE, ag, ah, aF, cV, cW, bL, cX, g, cY, aG, cZ, c0, aH, ai int32
	var bM, bN, c1, aj, v, w, h, c2, c3, c4, l, c5, bO, c6, ak, bP int32
	var bQ, bR, aI, aJ, aK, aL, bS, al, bT, aM, aN, aO, bU, bV, bW, bX int32
	var bY, bZ, aP, aQ, aR, aS, b0, b1, aT, aU, aV, aW, aX, c7, c8, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, c9, b2, da, b3, x, y, z, A, p int32
	var B, C, D, db, a6, a7, a8, a9, ba, bb, bc, bd, dc, dd, be, de int32
	var df, dg, K, L, N, O, P, Q, R, S, T, dh, di, dj, dk, dl int32
	var dm, n, dn, do, dp int32
	var b4, U, b5, dq, b6, dr, ds, b7, am, dt, du, b8, dv, dw, b9, dx int64
	var bf, ca, cb, dy, cc, dz, cd, ce, bg, bh, cf, cg, ch, dA, bi, dB int64
	var ci, dC, dD int64
	q = 0
	b4 = 0
	cj = m.G1
	if cj == 2 {
		goto f
	}
	d = l0
	an = l1
	c = l2
	e = l3
	E = q
	bj = q
	V = q
	bk = q
	f = q
g:
	cx = m.G1
	if cx == 2 {
		goto h
	}
	r = q
i:
	cE = m.G1
	if cE == 0 {
		goto j
	}
	F = an
	W = bj
	j = bk
k:
	cF = m.G1
	if cF == 0 {
		goto l
	}
	G = F
	Z = E
	H = W
	k = V
m:
	cI = m.G1
	bn = 0
	if base.B2i32(cI == bn)|base.B2i32(r == bn) != 0 {
		goto n
	}
	s = Z
o:
	cL = m.G1
	if cL == 0 {
		goto p
	}
	bH = G
	ad = s
	az = H
	o = k
q:
	cQ = m.G1
	if cQ == 0 {
		goto r
	}
	ag = d
	ah = bH
	aF = az
s:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(r == 1) != 0 {
		goto t
	}
	g = f
u:
	cY = m.G1
	if cY == 0 {
		goto v
	}
	aj = ag
	v = ah
	w = aF
	h = o
w:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(r == 2) != 0 {
		goto x
	}
	l = ad
y:
	c5 = m.G1
	if c5 == 0 {
		goto z
	}
	aT = aj
	aU = v
	aV = c
	aW = e
	aX = w
A:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(r == 3) != 0 {
		goto B
	}
C:
	aY = aT
	aZ = aU
	a0 = aV
	a1 = aW
	a2 = l
	a3 = aX
	a4 = h
	a5 = g
c:
	c9 = m.G1
	if c9 == 0 {
		goto D
	}
	b3 = aY
E:
	x = b3
	y = aZ
	z = a0
	A = a1
	p = a2
	B = a3
	C = a4
	D = a5
a:
	db = m.G1
	if db == 0 {
		goto F
	}
	a6 = x
	a7 = y
	a8 = z
	a9 = A
	ba = p
	bb = B
	bc = C
	bd = D
d:
	dc = m.G1
	if dc == 0 {
		goto G
	}
	be = a6
H:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(r == 4) != 0 {
		goto I
	}
J:
	dg = m.G1
	if dg == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 36
	cn = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(i)))
	cp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cu = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cv = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = co
	an = cw
	c = cp
	e = cq
	E = cs
	bj = cr
	V = ct
	bk = cu
	f = cv
	goto g
b:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = T
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = S
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 36
	m.StepsLeft = b
	return 0
h:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	r = cD
	goto i
j:
	bl = m.G0
	ao = bl - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = d
	F = base.B2i32(an == 0)
	W = bl
	j = ao
	goto k
l:
	if F != 0 {
		bH = F
		ad = E
		az = W
		o = V
		goto q
	}
	if c < 0 {
		a6 = d
		a7 = F
		a8 = c
		a9 = e
		ba = E
		bb = W
		bc = V
		bd = f
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if X&16384 == 0 {
		goto L
	}
	Y = int32(uint32(X)>>15) & 511
M:
	ap = Y + c
	if 536870910 < ap {
		a6 = d
		a7 = X
		a8 = c
		a9 = e
		ba = E
		bb = ap
		bc = Y
		bd = f
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, _consts[44]))
	bm = 1
	G = int32(uint32(X)>>13) & bm
	Z = cH
	H = ap + bm
	k = Y
	goto m
L:
	cG = *(*int32)(unsafe.Add(a, uint32(d+12)))
	Y = cG
	goto M
n:
	m.StepsLeft = b - 1
	cJ = Fn3246(m, Z, H, G)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		K = d
		L = G
		N = c
		O = e
		P = Z
		Q = H
		R = k
		S = f
		T = 0
		goto b
	}
	s = cJ
	goto o
p:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if cM&64 != 0 {
		goto N
	}
	cN = *(*int32)(unsafe.Add(a, uint32(s+16)))
	aa = cN
O:
	if c == 0 {
		aq = G
		goto e
	}
	ab = c << 2
	if ab == 0 {
		aq = ab
		goto e
	}
	base.MemoryFill(m, aa, int32(0), ab)
	aq = ab
e:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cO&64 != 0 {
		goto P
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ar = cP
Q:
	bo = 2
	if k != 0 {
		goto R
	}
	bE = aq
	bF = e
	bG = H
	ay = 0
S:
	*(*int32)(unsafe.Add(a, uint32(aa+k<<(uint(bo)%32)+c<<(uint(bo)%32)))) = ay
	aY = ay
	aZ = bE
	a0 = c
	a1 = bF
	a2 = s
	a3 = bG
	a4 = k
	a5 = f
	goto c
N:
	aa = s + 12
	goto O
P:
	ar = d + 12
	goto Q
R:
	as = k & 3
	bp = aa + c<<2
	U = base.I64_extend_i32_u(e)
	if 4 <= uint32(k) {
		goto T
	}
	bv = ar
	bw = bp
	bx = e
	ca = b4
U:
	av = bv
	aw = bw
	by = as
	cb = ca
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = int64(*(*uint32)(unsafe.Add(a, uint32(av))))
	cc = dy << (uint(U) % 64)
	dz = cb | cc
	*(*uint32)(unsafe.Add(a, uint32(aw))) = uint32(dz)
	bz = 4
	bA = aw + bz
	cd = int64(uint64(cc) >> 32)
	ax = by - 1
	if ax != 0 {
		av = av + bz
		aw = bA
		by = ax
		cb = cd
		goto V
	}
	bB = bA
	bC = bx
	bD = ax
	ce = cd
W:
	bE = bB
	bF = bC
	bG = bD
	ay = base.I32_wrap_i64(ce)
	goto S
T:
	t = ar
	u = bp
	bq = k & -4
	b5 = b4
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
	b6 = dq << (uint(U) % 64)
	dr = b5 | b6
	*(*uint32)(unsafe.Add(a, uint32(u))) = uint32(dr)
	at = 4
	ds = int64(*(*uint32)(unsafe.Add(a, uint32(t+at))))
	b7 = ds << (uint(U) % 64)
	am = 32
	dt = b7 | int64(uint64(b6)>>(uint(am)%64))
	*(*uint32)(unsafe.Add(a, uint32(u+at))) = uint32(dt)
	br = 8
	du = int64(*(*uint32)(unsafe.Add(a, uint32(t+br))))
	b8 = du << (uint(U) % 64)
	dv = b8 | int64(uint64(b7)>>(uint(am)%64))
	*(*uint32)(unsafe.Add(a, uint32(u+br))) = uint32(dv)
	bs = 12
	dw = int64(*(*uint32)(unsafe.Add(a, uint32(t+bs))))
	b9 = dw << (uint(U) % 64)
	dx = b9 | int64(uint64(b8)>>(uint(am)%64))
	*(*uint32)(unsafe.Add(a, uint32(u+bs))) = uint32(dx)
	bt = 16
	au = u + bt
	bu = t + bt
	bf = int64(uint64(b9) >> (uint(am) % 64))
	ac = bq - at
	if ac != 0 {
		t = bu
		u = au
		bq = ac
		b5 = bf
		goto X
	}
	if as == 0 {
		bB = au
		bC = ac
		bD = as
		ce = bf
		goto W
	}
	bv = bu
	bw = au
	bx = ac
	ca = bf
	goto U
r:
	if 0 <= c {
		goto Y
	}
	I = az
Z:
	aB = 1
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae&8192 != 0 {
		x = d
		y = ae
		z = c
		A = e
		p = aB
		B = I
		C = o
		D = f
		goto a
	}
	if ae&16384 == 0 {
		goto aa
	}
	J = int32(uint32(ae)>>15) & 511
	aC = d + 12
ab:
	if J == 0 {
		x = aC
		y = J
		z = c
		A = e
		p = aB
		B = I
		C = o
		D = f
		goto a
	}
	af = J<<2 + aC - 4
	aD = J
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = *(*int32)(unsafe.Add(a, uint32(af)))
	if cU != 0 {
		goto ad
	}
	bK = af - 4
	aE = aD - 1
	if aE != 0 {
		af = bK
		aD = aE
		goto ac
	}
	x = bK
	y = aE
	z = c
	A = e
	p = aB
	B = I
	C = o
	D = f
	goto a
ae:
	ag = j + 12
	ah = j + 8
	aF = aA
	goto s
Y:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = bI & 16384
	if aA == 0 {
		goto af
	}
	bJ = int32(uint32(bI)>>15) & 511
ag:
	if uint32(c) < uint32(bJ) {
		goto ae
	}
	I = aA
	goto Z
af:
	cR = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bJ = cR
	goto ag
aa:
	cS = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cT = *(*int32)(unsafe.Add(a, uint32(d+16)))
	J = cS
	aC = cT
	goto ab
ad:
	x = af
	y = aD
	z = c
	A = e
	p = -1
	B = I
	C = o
	D = f
	goto a
t:
	m.StepsLeft = b - 1
	cW = Fn3325(m, ag, ah)
	a = m.M
	b = m.StepsLeft
	bL = 1
	cX = m.G1
	if cX == bL {
		K = ag
		L = ah
		N = c
		O = e
		P = ad
		Q = aF
		R = o
		S = f
		T = bL
		goto b
	}
	g = cW
	goto u
v:
	aG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+1)))
	if cZ&64 != 0 {
		goto ah
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aG+16)))
	aH = c0
ai:
	ai = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bM = base.B2i32(c < ai)
	if bM == 0 {
		goto aj
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[44]))
	aj = c1
	v = ai
	w = aH
	h = ai - c
	goto w
ah:
	aH = aG + 12
	goto ai
aj:
	if g != 0 {
		goto ak
	}
	bN = 1
al:
	x = bM
	y = ai
	z = c
	A = e
	p = bN
	B = aH
	C = o
	D = g
	goto a
ak:
	bN = -1
	goto al
x:
	m.StepsLeft = b - 1
	c3 = Fn3246(m, aj, h, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		K = aj
		L = v
		N = c
		O = e
		P = ad
		Q = w
		R = h
		S = g
		T = 2
		goto b
	}
	l = c3
	goto y
z:
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	if bO&16384 != 0 {
		goto am
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l+16)))
	ak = c6
an:
	if g != 0 {
		goto ao
	}
	bg = 0
ap:
	bP = c << 2
	bQ = bP + w
	bh = base.I64_extend_i32_u(e)
	if v != c+1 {
		goto aq
	}
	bU = 0
	bV = v
	bW = c
	bX = e
	bY = w
	ci = bg
ar:
	bZ = (h + (bU ^ -1)) << 2
	dC = int64(*(*uint32)(unsafe.Add(a, uint32(bZ+bQ))))
	dD = int64(uint64(dC|ci<<32) >> (uint(bh) % 64))
	*(*uint32)(unsafe.Add(a, uint32(ak+bZ))) = uint32(dD)
	aP = bV
	aQ = bW
	aR = bX
	aS = bY
as:
	if g != 0 {
		goto at
	}
	b0 = 8192
au:
	*(*int32)(unsafe.Add(a, uint32(l))) = bO&-8193 | b0
	b1 = base.B2i32(g == 0)
	if g == 0 {
		aY = b1
		aZ = aP
		a0 = aQ
		a1 = aR
		a2 = l
		a3 = aS
		a4 = h
		a5 = g
		goto c
	}
	aT = b1
	aU = aP
	aV = aQ
	aW = aR
	aX = aS
	goto A
am:
	ak = l + 12
	goto an
ao:
	bg = 4294967295
	goto ap
aq:
	bR = v<<2 - 4
	aI = h & -2
	aJ = 0
	aK = ak + (bR - bP)
	aL = bR + w
	cf = bg
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = 32
	ch = int64(*(*uint32)(unsafe.Add(a, uint32(aL))))
	dA = int64(uint64(cf<<(uint(cg)%64)|ch) >> (uint(bh) % 64))
	*(*uint32)(unsafe.Add(a, uint32(aK))) = uint32(dA)
	bS = 2
	al = (h + (aJ ^ 1073741822)) << (uint(bS) % 32)
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(al+bQ))))
	dB = int64(uint64(ch<<(uint(cg)%64)|bi) >> (uint(bh) % 64))
	*(*uint32)(unsafe.Add(a, uint32(ak+al))) = uint32(dB)
	bT = 8
	aM = aL - bT
	aN = aK - bT
	aO = aJ + bS
	if aI != aO {
		aJ = aO
		aK = aN
		aL = aM
		cf = bi
		goto av
	}
	if h&1 == 0 {
		aP = aN
		aQ = aI
		aR = al
		aS = aM
		goto as
	}
	bU = aO
	bV = aN
	bW = aI
	bX = al
	bY = aM
	ci = bi
	goto ar
at:
	b0 = 0
	goto au
B:
	m.StepsLeft = b - 1
	Fn3259(m, l)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		K = aT
		L = aU
		N = aV
		O = aW
		P = l
		Q = aX
		R = h
		S = g
		T = 3
		goto b
	}
	goto C
D:
	b2 = j + 12
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b2
	da = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = da
	goto E
F:
	m.G0 = j + 16
	m.StepsLeft = b
	return p
G:
	dd = *(*int32)(unsafe.Add(a, _consts[45]))
	be = dd
	goto H
I:
	m.StepsLeft = b - 1
	Fn3987(m, be, 16862373, 0)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		K = be
		L = a7
		N = a8
		O = a9
		P = ba
		Q = bb
		R = bc
		S = bd
		T = 4
		goto b
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3422(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, dl, dm, dn, do, dp, B, dq, dr, ds, dt, du, n, e, bm, bn int32
	var bo, dv, dw, dx, dy, dz, dA, dB, f, dC, dD, dE, s, C, av, dF int32
	var I, dG, bp, aw, dH, dI, dJ, dK, dL, bq, dM, dN, br, bs, dO, dP int32
	var dQ, dR, dS, dT, dU, bt, dV, dW, bu, dX, J, K, dY, dZ, bv, L int32
	var d0, bw, d1, d2, bx, ax, d3, d4, d5, d6, d7, d8, d9, by, ea, eb int32
	var ec, bz, ed, N, ee, bA, ay, D, ef, az, eg, eh, ei, ej, ek, bB int32
	var el, em, bC, bD, en, eo, ep, eq, er, es, et, bE, eu, ev, bF, ew int32
	var O, P, ex, ey, bG, Q, ez, bH, eA, eB, bI, aA, eC, eD, eE, eF int32
	var eG, eH, eI, bJ, eJ, eK, eL, bK, bL, eM, aB, eN, aC, aD, eO, aE int32
	var eP, eQ, eR, eS, eT, bM, eU, eV, bN, bO, eW, eX, eY, eZ, e0, e1 int32
	var e2, bP, e3, e4, bQ, e5, R, S, e6, e7, bR, T, e8, bS, e9, fa int32
	var bT, aF, fb, fc, fd, fe, ff, fg, fh, bU, fi, fj, fk, bV, fl, aG int32
	var fm, fn, bW, t, E, fo, U, fp, fq, fr, d, fs, ft, V, fu, fv int32
	var aH, fw, fx, fy, fz, fA, bX, fB, fC, bY, bZ, fD, fE, fF, fG, fH int32
	var fI, fJ, b0, fK, fL, b1, fM, W, X, fN, fO, b2, Y, fP, b3, fQ int32
	var fR, b4, aI, fS, fT, fU, fV, fW, fX, fY, b5, fZ, f0, f1, b6, f2 int32
	var o, f3, f4, b7, aJ, aK, aL, f5, f6, f7, b8, aM, Z, f8, b9, f9 int32
	var aa, aN, ga, aO, aP, gb, gc, aQ, gd, aR, ge, ca, gf, cb, cc, c int32
	var ab, ac, gg, gh, aS, gi, gj, gk, gl, gm, cd, gn, gp, ce, cf, gq int32
	var gr, gs, gt, gu, gv, gw, cg, gx, gy, ch, gz, ad, ae, gA, gB, ci int32
	var af, gC, cj, gD, gE, ck, aT, gF, gG, gH, gI, gJ, gK, gL, cl, gM int32
	var gN, gO, cm, gP, p, gQ, gR, cn, aU, aV, aW, gS, gT, gU, co, z int32
	var ag, gV, gW, ah, gX, gY, cp, cq, aX, gZ, aY, g0, g1, g2, g3, g4 int32
	var cr, g5, g6, cs, ct, g7, g8, g9, ha, hb, hc, hd, cu, he, hf, cv int32
	var hg, ai, aj, hh, hi, cw, ak, hj, cx, hk, hl, cy, aZ, hm, hn, ho int32
	var hp, hq, hr, hs, cz, ht, hu, hv, cA, hw, q, hx, hy, cB, a0, a1 int32
	var al, hz, hA, hB, a2, hC, a3, a4, hD, am, hE, hF, hG, hH, hI, a5 int32
	var hJ, hK, hL, u, a6, a7, hM, hN, hO, hP, hQ, hR, hS, a8, hT, cC int32
	var hU, hV, v, hW, a9, hX, ba, cD, cE, cF, cG, cH, cI, cJ, cK, an int32
	var cL, hY, bb, hZ, h0, cM, h1, h2, cN, cO, cP, cQ, h3, h4, h5, h6 int32
	var h7, h8, bc, h9, ia, ib, cR, ic, F, id, ie, ao, ig, ih, bd, ii int32
	var ij, ik, il, im, cS, in, io, cT, cU, ip, iq, ir, is, it, iu, iv int32
	var cV, iw, ix, cW, iy, ap, aq, iz, iA, cX, ar, iB, cY, iC, iD, cZ int32
	var be, iE, iF, iG, iH, iI, iJ, iK, c0, iL, iM, iN, c1, iO, w, iP int32
	var iQ, iR, iS, iT, iU, c2, r, iV, iW, c3, c4, bf, iX, bg, iY, iZ int32
	var i0, i1, i2, c5, i3, i4, c6, c7, i5, i6, i7, i8, i9, ja, jb, c8 int32
	var jc, jd, c9, je, as, at, jf, jg, da, au, jh, db, ji, jj, dc, bh int32
	var jk, jl, jm, jn, jo, jp, jq, dd, jr, js, jt, de, ju, x, jv, jw int32
	var jx, jy, jz, jA, df, y, A, jB, jC, bi, jD, dg, bj, bk, jE, dh int32
	var jF, jG, bl, jH, jI, di, dj, jJ, jK, jL, g, h, i, j, k, l int32
	var jM, jN, jO, jP, jQ, jR, G, jS, jT, jU int32
	var dk int64
	H = 0
	dl = m.G1
	if dl == 2 {
		goto F
	}
	n = l0
	e = l1
	bm = H
	bn = H
	bo = H
G:
	dv = m.G1
	if dv == 2 {
		goto H
	}
	f = H
I:
	dC = m.G1
	if dC == 0 {
		goto J
	}
	s = bm
	C = bn
	av = bo
K:
	dF = m.G1
	if dF == 0 {
		goto L
	}
	I = av
M:
	dG = m.G1
	bp = 0
	if base.B2i32(dG == bp)|base.B2i32(f == bp) != 0 {
		goto N
	}
	N = C
O:
	ee = m.G1
	if ee == 0 {
		goto P
	}
	ay = N
	D = I
Q:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(f == 1) != 0 {
		goto R
	}
	aB = ay
S:
	eN = m.G1
	if eN == 0 {
		goto T
	}
	aD = aB
U:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(f == 2) != 0 {
		goto V
	}
	aG = D
W:
	fm = m.G1
	if fm == 0 {
		goto X
	}
	bW = aG
Y:
	t = aD
	E = bW
c:
	fo = m.G1
	if fo != 0 {
		goto Z
	}
	U = E & 1
aa:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(f == 3) != 0 {
		goto ab
	}
	d = U
ac:
	fs = m.G1
	if fs == 0 {
		goto ad
	}
	V = s
ae:
	fu = m.G1
	if fu|V == 0 {
		aM = t
		Z = n + 16
		goto g
	}
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(f == 4) != 0 {
		goto af
	}
	o = V
ag:
	f3 = m.G1
	if f3 == 0 {
		goto ah
	}
	aL = t
ai:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(f == 5) != 0 {
		goto aj
	}
	b8 = o
ak:
	aM = aL
	Z = b8
g:
	f8 = m.G1
	if f8 == 0 {
		goto al
	}
	aa = Z
	aN = aM
am:
	ga = m.G1
	if ga == 0 {
		goto an
	}
	aP = aa
ao:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(f == 6) != 0 {
		goto ap
	}
aq:
	aQ = aP
h:
	gd = m.G1
	if gd == 0 {
		goto ar
	}
	c = n
	ab = aQ
	ac = aN
as:
	gg = m.G1
	if gg|ab == 0 {
		z = ac
		ag = c + 16
		goto i
	}
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(f == 7) != 0 {
		goto at
	}
	p = ab
au:
	gQ = m.G1
	if gQ == 0 {
		goto av
	}
	aW = ac
aw:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(f == 8) != 0 {
		goto ax
	}
	co = p
ay:
	z = aW
	ag = co
i:
	gV = m.G1
	if gV == 0 {
		goto az
	}
	ah = ag
aA:
	gX = m.G1
	if gX == 0 {
		goto aB
	}
	aX = ah
aC:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(f == 9) != 0 {
		goto aD
	}
	q = aX
aE:
	hx = m.G1
	if hx == 0 {
		goto aF
	}
	al = z
aG:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(f == 10) != 0 {
		goto aH
	}
	a2 = q
aI:
	hC = m.G1
	if hC == 0 {
		y = a2
		A = al
		goto b
	}
	a3 = a2
	a4 = al
aJ:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(f == 11) != 0 {
		goto aK
	}
	F = a3
aL:
	id = m.G1
	if id == 0 {
		goto aM
	}
	ao = a4
aN:
	ig = m.G1
	if ig|ao == 0 {
		r = c + 16
		goto j
	}
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(f == 12) != 0 {
		goto aO
	}
	w = ao
aP:
	iP = m.G1
	if iP == 0 {
		goto aQ
	}
aR:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(f == 13) != 0 {
		goto aS
	}
	c2 = w
aT:
	r = c2
j:
	iV = m.G1
	if iV == 0 {
		goto aU
	}
	bf = F
aV:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(f == 14) != 0 {
		goto aW
	}
	x = bf
aX:
	jv = m.G1
	if jv == 0 {
		goto aY
	}
aZ:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(f == 15) != 0 {
		goto a0
	}
	df = x
a1:
	y = df
	A = r
b:
	jB = m.G1
	if jB == 0 {
		goto a2
	}
	bj = y
	bk = A
a3:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(f == 16) != 0 {
		goto a4
	}
	bl = e
a5:
	jH = m.G1
	jI = m.G1
	if jI != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = c
	di = c & 3
a7:
	if di != 0 {
		goto a8
	}
	dj = 1
a9:
	if dj != 0 {
		goto ba
	}
bb:
	jL = m.G1
	if jL == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 20
	dp = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(B)))
	dr = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(B)+16))
	du = *(*int32)(unsafe.Add(a, uint32(B)+4))
	n = dq
	e = du
	bm = dr
	bn = ds
	bo = dt
	goto G
a:
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = l
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + 4
	jR = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(G))) = g
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = k
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 20
	m.StepsLeft = b
	return 0
H:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	f = dB
	goto I
J:
	dD = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	dE = *(*int32)(unsafe.Add(a, _consts[47]))
	s = dE
	C = base.B2i32(dD != 1)
	av = 0
	goto K
L:
	if C != 0 {
		t = C
		E = av
		goto c
	}
	I = 0
	goto M
N:
	aw = 0
	dH = m.G1
	if dH == 2 {
		goto bd
	}
	br = aw
	bs = aw
be:
	dO = m.G1
	if dO == 2 {
		goto bf
	}
	bt = aw
bg:
	dV = m.G1
	if dV == 0 {
		goto bh
	}
	J = br
	K = bs
bi:
	dY = m.G1
	if dY == 0 {
		goto bj
	}
	L = J
bk:
	d0 = m.G1
	bw = 0
	if base.B2i32(d0 == bw)|base.B2i32(bt == bw) != 0 {
		goto bl
	}
	bx = L
bm:
	ax = bx
k:
	d3 = m.G1
	if d3 == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ed = m.G1
	if ed == 1 {
		g = n
		h = e
		i = s
		j = C
		k = I
		l = 0
		goto a
	}
	N = bz
	goto O
bd:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 8
	dL = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(bq)))
	dN = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	br = dM
	bs = dN
	goto be
bo:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = 0
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(by))) = L
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = K
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 8
	bz = 0
	goto l
bf:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	bt = dU
	goto bg
bh:
	dW = m.G0
	bu = dW - 16
	m.G0 = bu
	dX = *(*int32)(unsafe.Add(a, _consts[48]))
	J = dX
	K = bu
	goto bi
bj:
	if J == 0 {
		goto bp
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[49]))
	if dZ == 0 {
		ax = J
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bv
	L = bv
	goto bk
bp:
	ax = 18707968
	goto k
bl:
	m.StepsLeft = b - 1
	d1 = Fn8859(m, L)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		goto bo
	}
	bx = d1
	goto bm
bn:
	m.G0 = K + 16
	bz = ax
	goto l
P:
	bA = base.B2i32(N == 0)
	if N == 0 {
		t = bA
		E = I
		goto c
	}
	ay = bA
	D = 0
	goto Q
R:
	az = 0
	eg = m.G1
	if eg == 2 {
		goto bq
	}
	bC = az
	bD = az
br:
	en = m.G1
	if en == 2 {
		goto bs
	}
	bE = az
bt:
	eu = m.G1
	if eu == 0 {
		goto bu
	}
	O = bC
	P = bD
bv:
	ex = m.G1
	if ex == 0 {
		goto bw
	}
	Q = O
bx:
	ez = m.G1
	bH = 0
	if base.B2i32(ez == bH)|base.B2i32(bE == bH) != 0 {
		goto by
	}
	bI = Q
bz:
	aA = bI
m:
	eC = m.G1
	if eC == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bL = 1
	eM = m.G1
	if eM == bL {
		g = n
		h = e
		i = s
		j = ay
		k = D
		l = bL
		goto a
	}
	aB = bK
	goto S
bq:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 8
	ek = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(bB)))
	em = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bC = el
	bD = em
	goto br
bB:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = 0
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = Q
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = P
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 8
	bK = 0
	goto n
bs:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bE = et
	goto bt
bu:
	ev = m.G0
	bF = ev - 16
	m.G0 = bF
	ew = *(*int32)(unsafe.Add(a, _consts[48]))
	O = ew
	P = bF
	goto bv
bw:
	if O == 0 {
		goto bC
	}
	ey = *(*int32)(unsafe.Add(a, _consts[49]))
	if ey == 0 {
		aA = O
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bG
	Q = bG
	goto bx
bC:
	aA = 18707968
	goto m
by:
	m.StepsLeft = b - 1
	eA = Fn8859(m, Q)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		goto bB
	}
	bI = eA
	goto bz
bA:
	m.G0 = P + 16
	bK = aA
	goto n
T:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+72))))
	if aC != 0 {
		t = aC
		E = D
		goto c
	}
	aD = aC
	goto U
V:
	aE = 0
	eP = m.G1
	if eP == 2 {
		goto bD
	}
	bN = aE
	bO = aE
bE:
	eW = m.G1
	if eW == 2 {
		goto bF
	}
	bP = aE
bG:
	e3 = m.G1
	if e3 == 0 {
		goto bH
	}
	R = bN
	S = bO
bI:
	e6 = m.G1
	if e6 == 0 {
		goto bJ
	}
	T = R
bK:
	e8 = m.G1
	bS = 0
	if base.B2i32(e8 == bS)|base.B2i32(bP == bS) != 0 {
		goto bL
	}
	bT = T
bM:
	aF = bT
o:
	fb = m.G1
	if fb == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fl = m.G1
	if fl == 1 {
		g = n
		h = e
		i = s
		j = aD
		k = D
		l = 2
		goto a
	}
	aG = bV
	goto W
bD:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 8
	eT = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(bM)))
	eV = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	bN = eU
	bO = eV
	goto bE
bO:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = 0
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = T
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = S
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 8
	bV = 0
	goto p
bF:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	bP = e2
	goto bG
bH:
	e4 = m.G0
	bQ = e4 - 16
	m.G0 = bQ
	e5 = *(*int32)(unsafe.Add(a, _consts[48]))
	R = e5
	S = bQ
	goto bI
bJ:
	if R == 0 {
		goto bP
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[49]))
	if e7 == 0 {
		aF = R
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bR
	T = bR
	goto bK
bP:
	aF = 18707968
	goto o
bL:
	m.StepsLeft = b - 1
	e9 = Fn8859(m, T)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		goto bO
	}
	bT = e9
	goto bM
bN:
	m.G0 = S + 16
	bV = aF
	goto p
X:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(aG+73))))
	bW = fn ^ 1
	goto Y
Z:
	U = E
	goto aa
ab:
	m.StepsLeft = b - 1
	fq = Fn3399(m, 28, s, U, 0)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		g = n
		h = e
		i = s
		j = t
		k = U
		l = 3
		goto a
	}
	d = fq
	goto ac
ad:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	V = base.B2i32(ft&64 == 0)
	goto ae
af:
	aH = 0
	fw = m.G1
	if fw == 2 {
		goto bQ
	}
	bY = aH
	bZ = aH
bR:
	fD = m.G1
	if fD == 2 {
		goto bS
	}
	b0 = aH
bT:
	fK = m.G1
	if fK == 0 {
		goto bU
	}
	W = bY
	X = bZ
bV:
	fN = m.G1
	if fN == 0 {
		goto bW
	}
	Y = W
bX:
	fP = m.G1
	b3 = 0
	if base.B2i32(fP == b3)|base.B2i32(b0 == b3) != 0 {
		goto bY
	}
	b4 = Y
bZ:
	aI = b4
q:
	fS = m.G1
	if fS == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	f2 = m.G1
	if f2 == 1 {
		g = n
		h = e
		i = V
		j = t
		k = d
		l = 4
		goto a
	}
	o = b6
	goto ag
bQ:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 8
	fA = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(bX)))
	fC = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	bY = fB
	bZ = fC
	goto bR
b1:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = Y
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = X
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 8
	b6 = 0
	goto r
bS:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	b0 = fJ
	goto bT
bU:
	fL = m.G0
	b1 = fL - 16
	m.G0 = b1
	fM = *(*int32)(unsafe.Add(a, _consts[48]))
	W = fM
	X = b1
	goto bV
bW:
	if W == 0 {
		goto b2
	}
	fO = *(*int32)(unsafe.Add(a, _consts[49]))
	if fO == 0 {
		aI = W
		goto q
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = b2
	Y = b2
	goto bX
b2:
	aI = 18707968
	goto q
bY:
	m.StepsLeft = b - 1
	fQ = Fn8859(m, Y)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		goto b1
	}
	b4 = fQ
	goto bZ
b0:
	m.G0 = X + 16
	b6 = aI
	goto r
ah:
	f4 = base.B2i32(o == 0)
	if o == 0 {
		aK = f4
		goto d
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(o+72))))
	if b7 != 0 {
		aK = b7
		goto d
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(o+73))))
	if aJ != 0 {
		aK = aJ
		goto d
	}
	aM = aJ
	Z = n + 16
	goto g
d:
	aL = aK
	goto ai
aj:
	m.StepsLeft = b - 1
	f6 = Fn3386(m, n, o)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		g = n
		h = e
		i = o
		j = aL
		k = d
		l = 5
		goto a
	}
	b8 = f6
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(d+60))) = d
	b9 = d + 32
	f9 = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = f9
	aa = base.B2i32(d == 0)
	aN = b9
	goto am
an:
	if aa != 0 {
		aQ = aa
		goto h
	}
	aO = d & 3
	if aO != 0 {
		aQ = aO
		goto h
	}
	aP = aO
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4461(m, d, d)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		g = n
		h = e
		i = aP
		j = aN
		k = d
		l = 6
		goto a
	}
	goto aq
ar:
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	ge = base.B2i32(aR&31 != 28)
	if aR&31 != 28 {
		goto b3
	}
	ca = *(*int32)(unsafe.Add(a, uint32(n+4)))
	gf = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = ca
	cc = gf
b4:
	c = cb
	ab = base.B2i32(cc&16384 == 0)
	ac = ge
	goto as
b3:
	cb = n
	cc = aR
	goto b4
at:
	aS = 0
	gi = m.G1
	if gi == 2 {
		goto b5
	}
	ce = aS
	cf = aS
b6:
	gq = m.G1
	if gq == 2 {
		goto b7
	}
	cg = aS
b8:
	gx = m.G1
	if gx == 0 {
		goto b9
	}
	ad = ce
	ae = cf
ca:
	gA = m.G1
	if gA == 0 {
		goto cb
	}
	af = ad
cc:
	gC = m.G1
	cj = 0
	if base.B2i32(gC == cj)|base.B2i32(cg == cj) != 0 {
		goto cd
	}
	ck = af
ce:
	aT = ck
s:
	gF = m.G1
	if gF == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	gP = m.G1
	if gP == 1 {
		g = c
		h = e
		i = ab
		j = ac
		k = d
		l = 7
		goto a
	}
	p = cm
	goto au
b5:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 8
	gm = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(gm)))
	gn = *(*int32)(unsafe.Add(a, uint32(cd)))
	gp = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	ce = gn
	cf = gp
	goto b6
cg:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = 0
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = af
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = ae
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 8
	cm = 0
	goto t
b7:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 4
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	cg = gw
	goto b8
b9:
	gy = m.G0
	ch = gy - 16
	m.G0 = ch
	gz = *(*int32)(unsafe.Add(a, _consts[48]))
	ad = gz
	ae = ch
	goto ca
cb:
	if ad == 0 {
		goto ch
	}
	gB = *(*int32)(unsafe.Add(a, _consts[49]))
	if gB == 0 {
		aT = ad
		goto s
	}
	ci = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ci
	af = ci
	goto cc
ch:
	aT = 18707968
	goto s
cd:
	m.StepsLeft = b - 1
	gD = Fn8859(m, af)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		goto cg
	}
	ck = gD
	goto ce
cf:
	m.G0 = ae + 16
	cm = aT
	goto t
av:
	gR = base.B2i32(p == 0)
	if p == 0 {
		aV = gR
		goto e
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(p+72))))
	if cn != 0 {
		aV = cn
		goto e
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p+73))))
	if aU != 0 {
		aV = aU
		goto e
	}
	z = aU
	ag = c + 16
	goto i
e:
	aW = aV
	goto aw
ax:
	m.StepsLeft = b - 1
	gT = Fn3386(m, c, p)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		g = c
		h = e
		i = p
		j = aW
		k = d
		l = 8
		goto a
	}
	co = gT
	goto ay
az:
	gW = *(*int32)(unsafe.Add(a, uint32(ag+20)))
	ah = base.B2i32(gW == 0)
	goto aA
aB:
	if ah != 0 {
		a3 = ah
		a4 = z
		goto aJ
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cp = 0
	cq = base.B2i32(gY&64 == cp)
	if cq != cp {
		aX = cq
		goto aC
	}
	y = c + 16
	A = z
	goto b
aD:
	aY = 0
	g0 = m.G1
	if g0 == 2 {
		goto ci
	}
	cs = aY
	ct = aY
cj:
	g7 = m.G1
	if g7 == 2 {
		goto ck
	}
	cu = aY
cl:
	he = m.G1
	if he == 0 {
		goto cm
	}
	ai = cs
	aj = ct
cn:
	hh = m.G1
	if hh == 0 {
		goto co
	}
	ak = ai
cp:
	hj = m.G1
	cx = 0
	if base.B2i32(hj == cx)|base.B2i32(cu == cx) != 0 {
		goto cq
	}
	cy = ak
cr:
	aZ = cy
u:
	hm = m.G1
	if hm == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	hw = m.G1
	if hw == 1 {
		g = c
		h = e
		i = aX
		j = z
		k = d
		l = 9
		goto a
	}
	q = cA
	goto aE
ci:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 8
	g4 = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(cr)))
	g6 = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	cs = g5
	ct = g6
	goto cj
ct:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = 0
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 4
	hs = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = ak
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = aj
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 8
	cA = 0
	goto v
ck:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 4
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	cu = hd
	goto cl
cm:
	hf = m.G0
	cv = hf - 16
	m.G0 = cv
	hg = *(*int32)(unsafe.Add(a, _consts[48]))
	ai = hg
	aj = cv
	goto cn
co:
	if ai == 0 {
		goto cu
	}
	hi = *(*int32)(unsafe.Add(a, _consts[49]))
	if hi == 0 {
		aZ = ai
		goto u
	}
	cw = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = cw
	ak = cw
	goto cp
cu:
	aZ = 18707968
	goto u
cq:
	m.StepsLeft = b - 1
	hk = Fn8859(m, ak)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		goto ct
	}
	cy = hk
	goto cr
cs:
	m.G0 = aj + 16
	cA = aZ
	goto v
aF:
	hy = base.B2i32(q == 0)
	if q == 0 {
		a1 = hy
		goto f
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(q+72))))
	if cB != 0 {
		a1 = cB
		goto f
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(q+73))))
	if a0 != 0 {
		a1 = a0
		goto f
	}
	y = c + 16
	A = a0
	goto b
f:
	al = a1
	goto aG
aH:
	m.StepsLeft = b - 1
	hA = Fn3386(m, c, q)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		g = c
		h = e
		i = q
		j = al
		k = d
		l = 10
		goto a
	}
	a2 = hA
	goto aI
aK:
	am = 0
	hE = m.G1
	if hE == 2 {
		goto cv
	}
	u = am
	a6 = am
	a7 = am
cw:
	hM = m.G1
	if hM == 2 {
		goto cx
	}
	a8 = am
cy:
	hT = m.G1
	cC = 0
	if base.B2i32(hT == cC)|base.B2i32(a8 == cC) != 0 {
		goto cz
	}
	v = a7
cA:
	hW = m.G1
	if hW == 0 {
		goto cB
	}
	a9 = a6
cC:
	hX = m.G1
	if hX == 0 {
		goto cD
	}
	an = u
	cL = a9
cE:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(a8 == 1) != 0 {
		goto cF
	}
	cM = an
cG:
	h1 = m.G1
	if h1 == 0 {
		goto cH
	}
w:
	h2 = m.G1
	if h2 == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ic = m.G1
	if ic == 1 {
		g = c
		h = e
		i = a3
		j = a4
		k = d
		l = 11
		goto a
	}
	F = cR
	goto aL
cv:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 12
	hI = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	hK = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	u = hJ
	a6 = hK
	a7 = hL
	goto cw
y:
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = cQ
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 4
	h8 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = cN
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = cP
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 12
	cR = 0
	goto x
cx:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 4
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	a8 = hS
	goto cy
cz:
	m.StepsLeft = b - 1
	hU = Fn4586(m, 16)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		cN = u
		cO = a6
		cP = a7
		cQ = 0
		goto y
	}
	v = hU
	goto cA
cB:
	dk = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = dk
	*(*int64)(unsafe.Add(a, uint32(v))) = dk
	a9 = base.B2i32(u <= 0)
	goto cC
cD:
	if a9 != 0 {
		goto w
	}
	ba = 2
	cD = 3
	cE = int32(uint32(u) >> (uint(cD) % 32))
	cF = cE | int32(uint32(int32(uint32(u)>>(uint(ba)%32))|u|cE)>>(uint(ba)%32))
	cG = 4
	cH = cF | int32(uint32(cF)>>(uint(cG)%32))
	cI = cH | int32(uint32(cH)>>8)
	cJ = int32(uint32(cI) >> 16)
	cK = (cI|cJ)<<(uint(ba)%32) + cG
	*(*int32)(unsafe.Add(a, uint32(v))) = cK
	an = cK << (uint(cD) % 32)
	cL = cJ
	goto cE
cF:
	bb = 1
	m.StepsLeft = b - 1
	hZ = Fn4469(m, bb, an)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == bb {
		cN = an
		cO = cL
		cP = v
		cQ = bb
		goto y
	}
	cM = hZ
	goto cG
cH:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = cM
	goto w
cI:
	cR = v
	goto x
aM:
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ao = base.B2i32(ie&64 == 0)
	goto aN
aO:
	bd = 0
	ii = m.G1
	if ii == 2 {
		goto cJ
	}
	cT = bd
	cU = bd
cK:
	ip = m.G1
	if ip == 2 {
		goto cL
	}
	cV = bd
cM:
	iw = m.G1
	if iw == 0 {
		goto cN
	}
	ap = cT
	aq = cU
cO:
	iz = m.G1
	if iz == 0 {
		goto cP
	}
	ar = ap
cQ:
	iB = m.G1
	cY = 0
	if base.B2i32(iB == cY)|base.B2i32(cV == cY) != 0 {
		goto cR
	}
	cZ = ar
cS:
	be = cZ
z:
	iE = m.G1
	if iE == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	iO = m.G1
	if iO == 1 {
		g = c
		h = e
		i = F
		j = ao
		k = d
		l = 12
		goto a
	}
	w = c1
	goto aP
cJ:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 8
	im = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(im)))
	in = *(*int32)(unsafe.Add(a, uint32(cS)))
	io = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	cT = in
	cU = io
	goto cK
cU:
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = 0
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 4
	iK = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = ar
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = aq
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 8
	c1 = 0
	goto A
cL:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 4
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	cV = iv
	goto cM
cN:
	ix = m.G0
	cW = ix - 16
	m.G0 = cW
	iy = *(*int32)(unsafe.Add(a, _consts[48]))
	ap = iy
	aq = cW
	goto cO
cP:
	if ap == 0 {
		goto cV
	}
	iA = *(*int32)(unsafe.Add(a, _consts[49]))
	if iA == 0 {
		be = ap
		goto z
	}
	cX = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = cX
	ar = cX
	goto cQ
cV:
	be = 18707968
	goto z
cR:
	m.StepsLeft = b - 1
	iC = Fn8859(m, ar)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		goto cU
	}
	cZ = iC
	goto cS
cT:
	m.G0 = aq + 16
	c1 = be
	goto A
aQ:
	if w == 0 {
		goto B
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(w+72))))
	if iQ != 0 {
		goto B
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(w+73))))
	if iR == 0 {
		r = c + 16
		goto j
	}
B:
	goto aR
aS:
	m.StepsLeft = b - 1
	iT = Fn3386(m, c, w)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		g = c
		h = e
		i = F
		j = w
		k = d
		l = 13
		goto a
	}
	c2 = iT
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(r+20))) = F
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	c3 = 0
	c4 = base.B2i32(iW&64 == c3)
	if c4 != c3 {
		bf = c4
		goto aV
	}
	y = c + 16
	A = r
	goto b
aW:
	bg = 0
	iY = m.G1
	if iY == 2 {
		goto cW
	}
	c6 = bg
	c7 = bg
cX:
	i5 = m.G1
	if i5 == 2 {
		goto cY
	}
	c8 = bg
cZ:
	jc = m.G1
	if jc == 0 {
		goto c0
	}
	as = c6
	at = c7
c1:
	jf = m.G1
	if jf == 0 {
		goto c2
	}
	au = as
c3:
	jh = m.G1
	db = 0
	if base.B2i32(jh == db)|base.B2i32(c8 == db) != 0 {
		goto c4
	}
	dc = au
c5:
	bh = dc
C:
	jk = m.G1
	if jk == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ju = m.G1
	if ju == 1 {
		g = c
		h = e
		i = bf
		j = r
		k = d
		l = 14
		goto a
	}
	x = de
	goto aX
cW:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 8
	i2 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i3 = *(*int32)(unsafe.Add(a, uint32(c5)))
	i4 = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	c6 = i3
	c7 = i4
	goto cX
c7:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = 0
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = au
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = at
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 8
	de = 0
	goto D
cY:
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 - 4
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	c8 = jb
	goto cZ
c0:
	jd = m.G0
	c9 = jd - 16
	m.G0 = c9
	je = *(*int32)(unsafe.Add(a, _consts[48]))
	as = je
	at = c9
	goto c1
c2:
	if as == 0 {
		goto c8
	}
	jg = *(*int32)(unsafe.Add(a, _consts[49]))
	if jg == 0 {
		bh = as
		goto C
	}
	da = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = da
	au = da
	goto c3
c8:
	bh = 18707968
	goto C
c4:
	m.StepsLeft = b - 1
	ji = Fn8859(m, au)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		goto c7
	}
	dc = ji
	goto c5
c6:
	m.G0 = at + 16
	de = bh
	goto D
aY:
	if x == 0 {
		goto E
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(x+72))))
	if jw != 0 {
		goto E
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(x+73))))
	if jx == 0 {
		y = c + 16
		A = r
		goto b
	}
E:
	goto aZ
a0:
	m.StepsLeft = b - 1
	jz = Fn3386(m, c, x)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		g = c
		h = e
		i = x
		j = r
		k = d
		l = 15
		goto a
	}
	df = jz
	goto a1
a2:
	jC = *(*int32)(unsafe.Add(a, uint32(y+20)))
	*(*int32)(unsafe.Add(a, uint32(d+36))) = jC
	bi = d + 94
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	dg = jD | 2
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(dg)
	bj = bi
	bk = dg
	goto a3
a4:
	dh = 1
	m.StepsLeft = b - 1
	jF = Fn3397(m, d, e, dh)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == dh {
		g = c
		h = e
		i = bj
		j = bk
		k = d
		l = 16
		goto a
	}
	bl = jF
	goto a5
a6:
	di = bl
	goto a7
a8:
	dj = jH
	goto a9
ba:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(f == 17) != 0 {
		goto c9
	}
da:
	goto bb
c9:
	m.StepsLeft = b - 1
	Fn4461(m, d, c)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		g = c
		h = bl
		i = bj
		j = bk
		k = d
		l = 17
		goto a
	}
	goto da
bc:
	m.StepsLeft = b
	return d
}
func Fn3435(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, dC, dD, dE, dF, dG, B, dH, dI, dJ, dK, dL, dM, dN, dO, d int32
	var bT, V, F, r, bU, al, bf, dP, dQ, dR, dS, dT, dU, dV, f, dW int32
	var bV, bW, bg, g, dX, bX, H, dY, dZ, d0, d1, d2, W, d3, d4, d5 int32
	var d6, d7, bY, bZ, b0, bh, am, d8, d9, ea, eb, ec, ed, ee, an, ef int32
	var eg, b1, eh, ei, X, ao, ap, ej, b2, ek, b3, el, em, bi, en, aq int32
	var eo, b4, ar, ep, eq, b5, er, Y, es, b6, b7, bj, bk, et, eu, ev int32
	var b8, ew, b9, ex, bl, bm, bn, bo, ey, ez, eA, eB, eC, eD, Z, eE int32
	var eF, eG, ca, eH, e, eI, eJ, as, eK, bp, cb, bq, eL, br, eM, eN int32
	var eO, eP, eQ, cc, eR, eS, cd, ce, eT, eU, eV, eW, eX, eY, eZ, cf int32
	var e0, e1, cg, e2, at, au, e3, e4, ch, av, e5, ci, e6, e7, cj, bs int32
	var e8, e9, fa, fb, fc, fd, fe, ck, ff, fg, fh, cl, cm, fi, s, fj int32
	var fk, cn, co, fl, aw, I, fm, ax, fn, fo, ay, aa, ab, fp, fq, fr int32
	var az, fs, cp, ft, cq, cr, aA, aB, aC, J, fu, cs, ct, cu, cv, bt int32
	var ac, K, aD, fv, fw, fx, aE, t, fy, bu, cw, bv, fz, bw, fA, fB int32
	var fC, fD, fE, cx, fF, fG, cy, cz, fH, fI, fJ, fK, fL, fM, fN, cA int32
	var fO, fP, cB, fQ, aF, aG, fR, fS, cC, aH, fT, cD, fU, fV, cE, bx int32
	var fW, fX, fY, fZ, f0, f1, f2, cF, f3, f4, f5, cG, f6, u, f7, f8 int32
	var cH, f9, cI, L, aI, ga, aJ, gb, gc, aK, ad, ae, gd, ge, gf, aL int32
	var gg, cJ, gh, cK, cL, N, aM, aN, aO, cM, gi, cN, by, bz, bA, bB int32
	var aP, gj, cO, cP, bC, gk, cQ, c, cR, af, aQ, O, gl, aR, gm, gn int32
	var bD, gp, bE, cS, cT, bF, P, gq, bG, gr, gs, gt, gu, gv, cU, gw int32
	var gx, cV, cW, gy, gz, gA, gB, gC, gD, gE, cX, gF, gG, cY, gH, aS int32
	var aT, gI, gJ, cZ, aU, gK, c0, gL, gM, c1, bH, gN, gO, gP, gQ, gR int32
	var gS, gT, c2, gU, gV, gW, c3, gX, v, gY, gZ, g0, g1, c4, Q, aV int32
	var g2, aW, g3, g4, aX, ag, ah, g5, g6, g7, aY, g8, c5, g9, c6, c7 int32
	var R, aZ, a0, a1, ha, c8, c9, da, db, ai, w, x, a2, hb, dc, hc int32
	var dd, hd, C, he, de, df, dg, a3, bI, hf, hg, hh, dh, G, y, D int32
	var h, hi, hj, a4, hk, bJ, bK, di, dj, bL, S, hl, bM, hm, hn, ho int32
	var hp, hq, dk, hr, hs, dl, dm, ht, hu, hv, hw, hx, hy, hz, dn, hA int32
	var hB, do, hC, a5, a6, hD, hE, dp, a7, hF, dq, hG, hH, dr, bN, hI int32
	var hJ, hK, hL, hM, hN, hO, ds, hP, hQ, hR, dt, hS, z, hT, hU, du int32
	var hV, dv, T, a8, hW, a9, hX, hY, ba, aj, ak, hZ, h0, h1, bb, h2 int32
	var dw, h3, dx, dy, U, bc, bd, be, dz, h4, dA, bO, bP, bQ, bR, bS int32
	var h5, dB, h6, i, j, k, l, n, o, p, q, h7, h8, h9, ia, ib int32
	var ic, E, id, ie, ig int32
	A = 0
	dC = m.G1
	if dC == 2 {
		goto y
	}
	d = l0
	bT = A
	V = A
	F = A
	r = A
	bU = A
	al = A
	bf = A
z:
	dP = m.G1
	if dP == 2 {
		goto A
	}
	f = A
B:
	dW = m.G1
	if dW == 0 {
		goto C
	}
	bg = bT
	g = bU
D:
	dX = m.G1
	bX = 0
	if base.B2i32(dX == bX)|base.B2i32(f == bX) != 0 {
		goto E
	}
	e = bf
F:
	eI = m.G1
	if eI == 0 {
		goto G
	}
	as = bg
H:
	eK = m.G1
	if eK == 0 {
		goto I
	}
	bq = as
J:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 1) != 0 {
		goto K
	}
	s = bq
L:
	fj = m.G1
	if fj == 0 {
		goto M
	}
	aw = V
	I = al
N:
	fm = m.G1
	if fm == 0 {
		goto O
	}
	ay = s
	aa = aw
	ab = F
P:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(f == 2) != 0 {
		goto Q
	}
	az = ay
R:
	fs = m.G1
	if fs == 0 {
		goto S
	}
	cq = az
	cr = I
T:
	aA = cq
	aB = aa
	aC = ab
	J = cr
c:
	fu = m.G1
	if fu != 0 {
		goto U
	}
	cs = d + 16
	if J != 0 {
		goto V
	}
	ct = cs
W:
	cu = cs
	cv = ct
X:
	bt = cu
	ac = aB
	K = aC
	aD = cv
h:
	fv = m.G1
	if fv == 0 {
		goto Y
	}
	aE = bt
	t = aD
Z:
	fy = m.G1
	if fy == 0 {
		goto aa
	}
	bv = aE
ab:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(f == 3) != 0 {
		goto ac
	}
	u = ac
ad:
	f7 = m.G1
	if f7 == 0 {
		goto ae
	}
	L = bv
	aI = K
af:
	ga = m.G1
	if ga == 0 {
		goto ag
	}
	aK = u
	ad = aI
	ae = r
ah:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(f == 4) != 0 {
		goto ai
	}
	aL = aK
aj:
	gg = m.G1
	if gg == 0 {
		goto ak
	}
	cK = L
	cL = aL
al:
	N = cK
	aM = cL
	aN = ad
	aO = ae
d:
	if N != 0 {
		goto am
	}
	cM = d + 16
an:
	gi = m.G1
	if gi != 0 {
		goto ao
	}
	cN = cM
ap:
	by = N
	bz = aM
	bA = aN
	bB = aO
	aP = cN
i:
	gj = m.G1
	if gj == 0 {
		goto aq
	}
	cP = aP
	bC = by
ar:
	gk = m.G1
	if bC != 0 {
		goto as
	}
	cQ = 1
at:
	if cQ != 0 {
		goto au
	}
av:
	h6 = m.G1
	if h6 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 32
	dG = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(B)))
	dI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(B)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(B)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(B)+24))
	dN = *(*int32)(unsafe.Add(a, uint32(B)+28))
	dO = *(*int32)(unsafe.Add(a, uint32(B)+8))
	d = dH
	bT = dI
	V = dO
	F = dJ
	r = dK
	bU = dL
	al = dM
	bf = dN
	goto z
a:
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = q
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 4
	ic = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = p
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 32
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
	f = dV
	goto B
C:
	bV = m.G0
	bW = bV - 16
	m.G0 = bW
	bg = bV
	g = bW
	goto D
E:
	H = 0
	dY = m.G1
	if dY == 2 {
		goto ax
	}
	bY = H
	bZ = H
	b0 = H
	bh = H
	am = H
ay:
	d8 = m.G1
	if d8 == 2 {
		goto az
	}
	an = H
aA:
	ef = m.G1
	if ef == 0 {
		goto aB
	}
	X = bY
	ao = bZ
	ap = b0
aC:
	ej = m.G1
	if ao != 0 {
		goto aD
	}
	b2 = 1
aE:
	if b2 != 0 {
		goto aF
	}
	aq = X
aG:
	eo = m.G1
	if eo == 0 {
		goto aH
	}
	ar = ao
aI:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(an == 1) != 0 {
		goto aJ
	}
	Y = aq
aK:
	es = m.G1
	if es == 0 {
		goto aL
	}
	bj = ar
	bk = am
aM:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(an == 2) != 0 {
		goto aN
	}
	b8 = bh
aO:
	ew = m.G1
	if ew == 0 {
		goto aP
	}
aQ:
	b9 = Y
aR:
	ex = m.G1
	if ex == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eH = m.G1
	if eH == 1 {
		i = d
		j = bg
		k = V
		l = F
		n = r
		o = al
		p = bf
		q = 0
		goto a
	}
	e = ca
	goto F
ax:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 20
	d2 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(W)))
	d4 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	bY = d3
	bZ = d4
	b0 = d5
	bh = d7
	am = d6
	goto ay
e:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = bo
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bl
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = bh
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 20
	ca = 0
	goto j
az:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	an = ee
	goto aA
aB:
	eg = m.G0
	b1 = eg - 16
	m.G0 = b1
	eh = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	ei = Fn4573(m, 24)
	a = m.M
	b = m.StepsLeft
	X = eh
	ao = base.B2i32(ei == 0)
	ap = b1
	goto aC
aD:
	b2 = ej
	goto aE
aF:
	ek = m.G1
	b3 = 0
	if base.B2i32(ek == b3)|base.B2i32(an == b3) != 0 {
		goto aT
	}
	bi = X
aU:
	en = m.G1
	if en == 0 {
		b9 = bi
		goto aR
	}
	aq = bi
	goto aG
aT:
	m.StepsLeft = b - 1
	el = Fn4457(m, X, 8199, 24)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		bl = X
		bm = ao
		bn = am
		bo = 0
		goto e
	}
	bi = el
	goto aU
aH:
	b4 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = b4
	ar = b4
	goto aI
aJ:
	m.StepsLeft = b - 1
	eq = Fn4456(m, ar, aq, 7, 24)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	er = m.G1
	if er == b5 {
		bl = aq
		bm = ar
		bn = am
		bo = b5
		goto e
	}
	Y = eq
	goto aK
aL:
	b6 = Y + 20
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = Y + 12
	*(*int64)(unsafe.Add(a, uint32(b7))) = 0
	bj = b6
	bk = b7
	goto aM
aN:
	m.StepsLeft = b - 1
	eu = Fn4531(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		bl = Y
		bm = bj
		bn = bk
		bo = 2
		goto e
	}
	b8 = eu
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	*(*int32)(unsafe.Add(a, uint32(bj))) = b8
	goto aQ
aS:
	m.G0 = ap + 16
	ca = b9
	goto j
G:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	as = base.B2i32(eJ&1 == 0)
	goto H
I:
	if as == 0 {
		goto aV
	}
	cb = as
aW:
	bt = cb
	ac = V
	K = F
	aD = d + 16
	goto h
aX:
	bq = bp
	goto J
aV:
	bp = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if bp != 0 {
		goto aX
	}
	cb = bp
	goto aW
K:
	br = 0
	eM = m.G1
	if eM == 2 {
		goto aY
	}
	cd = br
	ce = br
aZ:
	eT = m.G1
	if eT == 2 {
		goto a0
	}
	cf = br
a1:
	e0 = m.G1
	if e0 == 0 {
		goto a2
	}
	at = cd
	au = ce
a3:
	e3 = m.G1
	if e3 == 0 {
		goto a4
	}
	av = at
a5:
	e5 = m.G1
	ci = 0
	if base.B2i32(e5 == ci)|base.B2i32(cf == ci) != 0 {
		goto a6
	}
	cj = av
a7:
	bs = cj
k:
	e8 = m.G1
	if e8 == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cm = 1
	fi = m.G1
	if fi == cm {
		i = d
		j = bq
		k = V
		l = F
		n = r
		o = al
		p = e
		q = cm
		goto a
	}
	s = cl
	goto L
aY:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 8
	eQ = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(cc)))
	eS = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	cd = eR
	ce = eS
	goto aZ
a9:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = 0
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = av
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = au
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 8
	cl = 0
	goto l
a0:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	cf = eZ
	goto a1
a2:
	e1 = m.G0
	cg = e1 - 16
	m.G0 = cg
	e2 = *(*int32)(unsafe.Add(a, _consts[48]))
	at = e2
	au = cg
	goto a3
a4:
	if at == 0 {
		goto ba
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[49]))
	if e4 == 0 {
		bs = at
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = ch
	av = ch
	goto a5
ba:
	bs = 18707968
	goto k
a6:
	m.StepsLeft = b - 1
	e6 = Fn8859(m, av)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		goto a9
	}
	cj = e6
	goto a7
a8:
	m.G0 = au + 16
	cl = bs
	goto l
M:
	if s == 0 {
		goto m
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(s+72))))
	if fk != 0 {
		goto m
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(s+73))))
	if cn == 0 {
		bt = s
		ac = cn
		K = F
		aD = d + 16
		goto h
	}
m:
	co = 0
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aw = base.B2i32(fl&1 == co)
	I = co
	goto N
O:
	if aw != 0 {
		aA = s
		aB = aw
		aC = F
		J = I
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d+96)))
	fn = base.B2i32(ax == 0)
	if ax == 0 {
		aA = s
		aB = ax
		aC = fn
		J = I
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(s)))
	ay = fo
	aa = ax
	ab = g + 12
	goto P
Q:
	m.StepsLeft = b - 1
	fq = Fn7458(m, aa, ay, ab)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		i = d
		j = ay
		k = aa
		l = ab
		n = r
		o = I
		p = e
		q = 2
		goto a
	}
	az = fq
	goto R
S:
	cp = base.B2i32(az == 0)
	if az == 0 {
		aA = cp
		aB = aa
		aC = ab
		J = I
		goto c
	}
	ft = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cq = cp
	cr = ft
	goto T
U:
	cu = aA
	cv = J
	goto X
V:
	ct = J
	goto W
Y:
	fw = *(*int32)(unsafe.Add(a, uint32(aD+44)))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aE = base.B2i32(fx&1 == 0)
	t = fw
	goto Z
aa:
	if aE == 0 {
		goto bb
	}
	cw = aE
bc:
	by = cw
	bz = ac
	bA = K
	bB = r
	aP = d + 16
	goto i
bd:
	bv = bu
	goto ab
bb:
	bu = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if bu != 0 {
		goto bd
	}
	cw = bu
	goto bc
ac:
	bw = 0
	fA = m.G1
	if fA == 2 {
		goto be
	}
	cy = bw
	cz = bw
bf:
	fH = m.G1
	if fH == 2 {
		goto bg
	}
	cA = bw
bh:
	fO = m.G1
	if fO == 0 {
		goto bi
	}
	aF = cy
	aG = cz
bj:
	fR = m.G1
	if fR == 0 {
		goto bk
	}
	aH = aF
bl:
	fT = m.G1
	cD = 0
	if base.B2i32(fT == cD)|base.B2i32(cA == cD) != 0 {
		goto bm
	}
	cE = aH
bn:
	bx = cE
n:
	fW = m.G1
	if fW == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	f6 = m.G1
	if f6 == 1 {
		i = d
		j = bv
		k = ac
		l = K
		n = r
		o = t
		p = e
		q = 3
		goto a
	}
	u = cG
	goto ad
be:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 8
	fE = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(cx)))
	fG = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	cy = fF
	cz = fG
	goto bf
bp:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = 0
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aH
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = aG
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 8
	cG = 0
	goto o
bg:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	cA = fN
	goto bh
bi:
	fP = m.G0
	cB = fP - 16
	m.G0 = cB
	fQ = *(*int32)(unsafe.Add(a, _consts[48]))
	aF = fQ
	aG = cB
	goto bj
bk:
	if aF == 0 {
		goto bq
	}
	fS = *(*int32)(unsafe.Add(a, _consts[49]))
	if fS == 0 {
		bx = aF
		goto n
	}
	cC = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = cC
	aH = cC
	goto bl
bq:
	bx = 18707968
	goto n
bm:
	m.StepsLeft = b - 1
	fU = Fn8859(m, aH)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		goto bp
	}
	cE = fU
	goto bn
bo:
	m.G0 = aG + 16
	cG = bx
	goto o
ae:
	if u == 0 {
		goto p
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(u+72))))
	if f8 != 0 {
		goto p
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(u+73))))
	if cH == 0 {
		by = cH
		bz = u
		bA = K
		bB = r
		aP = d + 16
		goto i
	}
p:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cI = 0
	L = cI
	aI = base.B2i32(f9&1 == cI)
	goto af
ag:
	if aI != 0 {
		N = L
		aM = u
		aN = aI
		aO = r
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d+96)))
	gb = base.B2i32(aJ == 0)
	if aJ == 0 {
		N = L
		aM = u
		aN = aJ
		aO = gb
		goto d
	}
	gc = *(*int32)(unsafe.Add(a, uint32(u)))
	aK = gc
	ad = aJ
	ae = g + 12
	goto ah
ai:
	m.StepsLeft = b - 1
	ge = Fn7458(m, ad, aK, ae)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		i = d
		j = L
		k = aK
		l = ad
		n = ae
		o = t
		p = e
		q = 4
		goto a
	}
	aL = ge
	goto aj
ak:
	cJ = base.B2i32(aL == 0)
	if aL == 0 {
		N = L
		aM = cJ
		aN = ad
		aO = ae
		goto d
	}
	gh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cK = gh
	cL = cJ
	goto al
am:
	cM = N
	goto an
ao:
	cN = d
	goto ap
aq:
	cO = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	cP = cO
	bC = base.B2i32(cO == 0)
	goto ar
as:
	cQ = gk
	goto at
au:
	c = cP
	cR = bC
	af = bz
	aQ = bA
	O = bB
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = m.G1
	if gl != 0 {
		goto bs
	}
	aR = base.B2i32(c == t)
bt:
	gm = m.G1
	if gm == 0 {
		goto bu
	}
	bD = aR
bv:
	gp = m.G1
	if gp == 0 {
		goto bw
	}
	bF = bD
	P = aQ
bx:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(f == 5) != 0 {
		goto by
	}
	v = af
bz:
	gY = m.G1
	if gY == 0 {
		goto bA
	}
	Q = bF
	aV = O
bB:
	g2 = m.G1
	if g2 == 0 {
		goto bC
	}
	aX = v
	ag = P
	ah = aV
bD:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(f == 6) != 0 {
		goto bE
	}
	aY = aX
bF:
	g8 = m.G1
	if g8 == 0 {
		goto bG
	}
	c6 = Q
	c7 = aY
bH:
	R = c6
	aZ = c7
	a0 = ag
	a1 = ah
f:
	ha = m.G1
	if ha != 0 {
		goto bI
	}
	c8 = c + 16
	if R != 0 {
		goto bJ
	}
	c9 = c8
bK:
	da = c8
	db = c9
bL:
	ai = da
	w = a0
	x = a1
	a2 = db
q:
	hb = m.G1
	if hb == 0 {
		goto bM
	}
	a3 = a2
	bI = ai
bN:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(f == 7) != 0 {
		goto bO
	}
	dh = a3
bP:
	G = dh
	y = bI
	D = w
	h = x
b:
	hi = m.G1
	if hi == 0 {
		goto bQ
	}
	a4 = G
bR:
	hk = m.G1
	if hk == 0 {
		goto bS
	}
	bL = a4
	S = D
bT:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(f == 8) != 0 {
		goto bU
	}
	z = y
bV:
	hT = m.G1
	if hT == 0 {
		goto bW
	}
	T = bL
	a8 = h
bX:
	hW = m.G1
	if hW == 0 {
		goto bY
	}
	ba = z
	aj = S
	ak = a8
bZ:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(f == 9) != 0 {
		goto b0
	}
	bb = ba
b1:
	h2 = m.G1
	if h2 == 0 {
		goto b2
	}
	dx = T
	dy = bb
b3:
	U = dx
	bc = dy
	bd = aj
	be = ak
g:
	if U != 0 {
		goto b4
	}
	dz = c + 16
b5:
	h4 = m.G1
	if h4 != 0 {
		goto b6
	}
	dA = dz
b7:
	bO = U
	bP = bc
	bQ = bd
	bR = be
	bS = dA
r:
	h5 = m.G1
	if h5 == 0 {
		goto b8
	}
b9:
	goto av
bs:
	aR = cR
	goto bt
bu:
	if aR != 0 {
		G = aR
		y = af
		D = aQ
		h = O
		goto b
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bD = base.B2i32(gn&1 == 0)
	goto bv
bw:
	if bD == 0 {
		goto ca
	}
	cT = aQ
cb:
	ai = af
	w = cT
	x = O
	a2 = c + 16
	goto q
cc:
	bF = cS
	P = bE
	goto bx
ca:
	bE = c + 96
	cS = *(*int32)(unsafe.Add(a, uint32(bE)))
	if cS != 0 {
		goto cc
	}
	cT = bE
	goto cb
by:
	bG = 0
	gr = m.G1
	if gr == 2 {
		goto cd
	}
	cV = bG
	cW = bG
ce:
	gy = m.G1
	if gy == 2 {
		goto cf
	}
	cX = bG
cg:
	gF = m.G1
	if gF == 0 {
		goto ch
	}
	aS = cV
	aT = cW
ci:
	gI = m.G1
	if gI == 0 {
		goto cj
	}
	aU = aS
ck:
	gK = m.G1
	c0 = 0
	if base.B2i32(gK == c0)|base.B2i32(cX == c0) != 0 {
		goto cl
	}
	c1 = aU
cm:
	bH = c1
s:
	gN = m.G1
	if gN == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	gX = m.G1
	if gX == 1 {
		i = c
		j = bF
		k = af
		l = P
		n = O
		o = t
		p = e
		q = 5
		goto a
	}
	v = c3
	goto bz
cd:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 8
	gv = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(cU)))
	gx = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	cV = gw
	cW = gx
	goto ce
co:
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = 0
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 4
	gT = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = aU
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = aT
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 8
	c3 = 0
	goto t
cf:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	cX = gE
	goto cg
ch:
	gG = m.G0
	cY = gG - 16
	m.G0 = cY
	gH = *(*int32)(unsafe.Add(a, _consts[48]))
	aS = gH
	aT = cY
	goto ci
cj:
	if aS == 0 {
		goto cp
	}
	gJ = *(*int32)(unsafe.Add(a, _consts[49]))
	if gJ == 0 {
		bH = aS
		goto s
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = cZ
	aU = cZ
	goto ck
cp:
	bH = 18707968
	goto s
cl:
	m.StepsLeft = b - 1
	gL = Fn8859(m, aU)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		goto co
	}
	c1 = gL
	goto cm
cn:
	m.G0 = aT + 16
	c3 = bH
	goto t
bA:
	if v == 0 {
		goto u
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(v+72))))
	if gZ != 0 {
		goto u
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(v+73))))
	if g0 == 0 {
		ai = v
		w = P
		x = O
		a2 = c + 16
		goto q
	}
u:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	c4 = 0
	Q = c4
	aV = base.B2i32(g1&1 == c4)
	goto bB
bC:
	if aV != 0 {
		R = Q
		aZ = v
		a0 = P
		a1 = aV
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	g3 = base.B2i32(aW == 0)
	if aW == 0 {
		R = Q
		aZ = v
		a0 = aW
		a1 = g3
		goto f
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(v)))
	aX = g4
	ag = aW
	ah = g + 12
	goto bD
bE:
	m.StepsLeft = b - 1
	g6 = Fn7458(m, ag, aX, ah)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		i = c
		j = Q
		k = aX
		l = ag
		n = ah
		o = t
		p = e
		q = 6
		goto a
	}
	aY = g6
	goto bF
bG:
	c5 = base.B2i32(aY == 0)
	if aY == 0 {
		R = Q
		aZ = c5
		a0 = ag
		a1 = ah
		goto f
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c6 = g9
	c7 = c5
	goto bH
bI:
	da = aZ
	db = R
	goto bL
bJ:
	c9 = R
	goto bK
bM:
	dc = *(*int32)(unsafe.Add(a, uint32(a2+44)))
	hc = base.B2i32(dc != c)
	if dc != c {
		G = hc
		y = ai
		D = w
		h = x
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	hd = base.B2i32(dd&31 != 28)
	if dd&31 != 28 {
		G = hd
		y = ai
		D = w
		h = x
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+4)))
	he = base.B2i32(C == 0)
	if C == 0 {
		G = C
		y = he
		D = w
		h = x
		goto b
	}
	de = C & 3
	if de != 0 {
		G = C
		y = de
		D = w
		h = x
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(C)))
	dg = base.B2i32(df&31 != 3)
	if df&31 != 3 {
		G = C
		y = dg
		D = w
		h = x
		goto b
	}
	a3 = C
	bI = dg
	goto bN
bO:
	m.StepsLeft = b - 1
	hg = Fn3071(m, e, a3)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		i = c
		j = a3
		k = bI
		l = w
		n = x
		o = t
		p = e
		q = 7
		goto a
	}
	dh = hg
	goto bP
bQ:
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	a4 = base.B2i32(hj&1 == 0)
	goto bR
bS:
	if a4 == 0 {
		goto cq
	}
	di = a4
	dj = D
cr:
	bO = di
	bP = y
	bQ = dj
	bR = h
	bS = c + 16
	goto r
cs:
	bL = bK
	S = bJ
	goto bT
cq:
	bJ = c + 96
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if bK != 0 {
		goto cs
	}
	di = bK
	dj = bJ
	goto cr
bU:
	bM = 0
	hm = m.G1
	if hm == 2 {
		goto ct
	}
	dl = bM
	dm = bM
cu:
	ht = m.G1
	if ht == 2 {
		goto cv
	}
	dn = bM
cw:
	hA = m.G1
	if hA == 0 {
		goto cx
	}
	a5 = dl
	a6 = dm
cy:
	hD = m.G1
	if hD == 0 {
		goto cz
	}
	a7 = a5
cA:
	hF = m.G1
	dq = 0
	if base.B2i32(hF == dq)|base.B2i32(dn == dq) != 0 {
		goto cB
	}
	dr = a7
cC:
	bN = dr
v:
	hI = m.G1
	if hI == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	hS = m.G1
	if hS == 1 {
		i = c
		j = bL
		k = y
		l = S
		n = h
		o = t
		p = e
		q = 8
		goto a
	}
	z = dt
	goto bV
ct:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 8
	hq = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(dk)))
	hs = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	dl = hr
	dm = hs
	goto cu
cE:
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = 0
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 4
	hO = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = a7
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = a6
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 8
	dt = 0
	goto w
cv:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 4
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	dn = hz
	goto cw
cx:
	hB = m.G0
	do = hB - 16
	m.G0 = do
	hC = *(*int32)(unsafe.Add(a, _consts[48]))
	a5 = hC
	a6 = do
	goto cy
cz:
	if a5 == 0 {
		goto cF
	}
	hE = *(*int32)(unsafe.Add(a, _consts[49]))
	if hE == 0 {
		bN = a5
		goto v
	}
	dp = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = dp
	a7 = dp
	goto cA
cF:
	bN = 18707968
	goto v
cB:
	m.StepsLeft = b - 1
	hG = Fn8859(m, a7)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		goto cE
	}
	dr = hG
	goto cC
cD:
	m.G0 = a6 + 16
	dt = bN
	goto w
bW:
	if z == 0 {
		goto x
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(z+72))))
	if hU != 0 {
		goto x
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(z+73))))
	if du == 0 {
		bO = du
		bP = z
		bQ = S
		bR = h
		bS = c + 16
		goto r
	}
x:
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	dv = 0
	T = dv
	a8 = base.B2i32(hV&1 == dv)
	goto bX
bY:
	if a8 != 0 {
		U = T
		bc = z
		bd = S
		be = a8
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(S)))
	hX = base.B2i32(a9 == 0)
	if a9 == 0 {
		U = T
		bc = z
		bd = a9
		be = hX
		goto g
	}
	hY = *(*int32)(unsafe.Add(a, uint32(z)))
	ba = hY
	aj = a9
	ak = g + 12
	goto bZ
b0:
	m.StepsLeft = b - 1
	h0 = Fn7458(m, aj, ba, ak)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		i = c
		j = T
		k = ba
		l = aj
		n = ak
		o = t
		p = e
		q = 9
		goto a
	}
	bb = h0
	goto b1
b2:
	dw = base.B2i32(bb == 0)
	if bb == 0 {
		U = T
		bc = dw
		bd = aj
		be = ak
		goto g
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dx = h3
	dy = dw
	goto b3
b4:
	dz = U
	goto b5
b6:
	dA = c
	goto b7
b8:
	dB = *(*int32)(unsafe.Add(a, uint32(bS+4)))
	if dB != 0 {
		c = dB
		cR = bO
		af = bP
		aQ = bQ
		O = bR
		goto br
	}
	goto b9
aw:
	m.G0 = g + 16
	m.StepsLeft = b
	return e
}
func Fn3492(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, bv, bw, bx, by, bz, N, bA, bB, bC, bD, c, p, aO, z, bE int32
	var bF, bG, bH, bI, bJ, bK, d, bL, O, bM, aP, aQ, bN, aR, bO, bP int32
	var P, Q, bQ, aS, bR, bS, k, bT, aT, bU, bV, R, S, bW, bX, aU int32
	var bY, q, bZ, aV, aW, A, B, b0, T, r, b1, aX, b2, b3, b4, at int32
	var b5, aY, b6, b7, C, aZ, b8, b9, ca, au, cb, a0, cc, cd, D, ce int32
	var a1, cf, cg, ch, av, ci, a2, cj, ck, cl, E, U, cm, cn, co, V int32
	var cp, cq, cr, aw, cs, l, e, W, t, ct, cu, X, cv, cw, cx, ax int32
	var cy, Y, cz, a3, Z, cA, a4, cB, aa, ay, cC, az, cD, cE, cF, cG int32
	var cH, a5, cI, cJ, aA, a6, cK, cL, cM, cN, cO, cP, cQ, a7, cR, u int32
	var a8, cS, cT, cU, w, ab, a9, cV, x, ba, cW, cX, aB, aC, cY, bb int32
	var bc, cZ, c0, bd, c1, be, aD, c2, c3, c4, c5, c6, c7, c8, bf, c9 int32
	var da, db, F, dc, ac, dd, bg, ad, de, df, ae, dg, bh, dh, di, af int32
	var dj, bi, ag, dk, bj, dl, dm, dn, do, dp, ah, dq, dr, ds, dt, aE int32
	var aF, aG, bk, du, dv, dw, dx, dy, dz, dA, aH, dB, dC, y, ai, aj int32
	var v, dD, bl, dE, dF, dG, dH, aI, dI, aJ, dJ, dK, bm, dL, bn, bo int32
	var dM, dN, dO, dP, dQ, dR, ak, dS, dT, dU, bp, dV, aK, dW, n, G int32
	var dX, bq, H, dY, dZ, s, I, d0, d1, d2, o, d3, d4, J, d5, br int32
	var d6, d7, d8, aL, d9, K, ea, eb, al, bs, ec, ed, ee, aM, ef, L int32
	var eg, eh, am, ei, bt, ej, ek, el, aN, em, an, en, eo, ep, ao, ap int32
	var eq, er, es, aq, et, eu, ev, bu, ew, f, g, h, i, j, ex, ey int32
	var ez, eA, eB, eC, ar, eD, eE, eF int32
	var eG float64
	as = 0
	bv = m.G1
	if bv == 2 {
		goto q
	}
	c = l0
	p = l1
	aO = as
	z = as
r:
	bE = m.G1
	if bE == 2 {
		goto s
	}
	d = as
t:
	bL = m.G1
	if bL != 0 {
		goto u
	}
	O = base.B2i32(p == 0)
v:
	bM = m.G1
	if bM == 0 {
		goto w
	}
	P = O
	Q = z
x:
	bQ = m.G1
	aS = 0
	if base.B2i32(bQ == aS)|base.B2i32(d == aS) != 0 {
		goto y
	}
	k = P
z:
	bT = m.G1
	if bT == 0 {
		goto A
	}
	R = p
	S = Q
B:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(d == 1) != 0 {
		goto C
	}
	q = S
D:
	bZ = m.G1
	if bZ == 0 {
		goto E
	}
	T = c
	r = R
F:
	b1 = m.G1
	if k != 0 {
		goto G
	}
	aX = 1
H:
	if aX != 0 {
		goto I
	}
	aY = T
J:
	b6 = m.G1
	b7 = m.G1
	if b7 != 0 {
		goto K
	}
	C = base.B2i32(k&3 == 0)
L:
	if C != 0 {
		goto M
	}
	aZ = 1
N:
	if aZ != 0 {
		goto O
	}
	a0 = C
P:
	cc = m.G1
	if cc == 0 {
		goto Q
	}
	D = a0
R:
	ce = m.G1
	if D != 0 {
		goto S
	}
	a1 = 1
T:
	if a1 != 0 {
		goto U
	}
	a2 = D
V:
	cj = m.G1
	if cj == 0 {
		goto W
	}
	E = a2
	U = k
X:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(d == 5) != 0 {
		goto Y
	}
	V = U
Z:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(d == 6) != 0 {
		goto aa
	}
	aw = E
ab:
	cs = m.G1
	if cs == 0 {
		goto ac
	}
	l = aw
	e = r
	W = V
	t = q
f:
	ct = m.G1
	if ct == 0 {
		goto ad
	}
	X = W
ae:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(d == 7) != 0 {
		goto af
	}
	ax = X
ag:
	cy = m.G1
	if cy != 0 {
		goto ah
	}
	Y = base.B2i32(ax == 0)
ai:
	cz = m.G1
	if cz == 0 {
		goto aj
	}
	Z = Y
ak:
	cA = m.G1
	if cA == 0 {
		goto al
	}
	ay = Z
am:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(d == 8) != 0 {
		goto an
	}
	ac = ay
ao:
	dd = m.G1
	if dd == 0 {
		goto ap
	}
	ad = ac
g:
	de = m.G1
	if de == 0 {
		goto aq
	}
	ae = ad
ar:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(d == 9) != 0 {
		goto as
	}
	af = ae
at:
	dj = m.G1
	if af != 0 {
		goto au
	}
	bi = 1
av:
	if bi == 0 {
		n = l
		G = af
		goto c
	}
	ag = af
h:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(d == 10) != 0 {
		goto aw
	}
	aK = l
ax:
	dW = m.G1
	if dW == 0 {
		goto ay
	}
	n = aK
	G = ag
c:
	dX = m.G1
	if dX == 0 {
		goto az
	}
	s = G
	I = t
aA:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(d == 11) != 0 {
		goto aB
	}
	o = e
aC:
	d3 = m.G1
	if d3 == 0 {
		goto aD
	}
	J = n
aE:
	d5 = m.G1
	if o != 0 {
		goto aF
	}
	br = 1
aG:
	if br != 0 {
		goto aH
	}
	K = J
aI:
	ea = m.G1
	eb = m.G1
	if eb != 0 {
		goto aJ
	}
	al = base.B2i32(o&3 == 0)
aK:
	if al != 0 {
		goto aL
	}
	bs = 1
aM:
	if bs != 0 {
		goto aN
	}
	L = K
aO:
	eg = m.G1
	if eg == 0 {
		goto aP
	}
	am = al
aQ:
	ei = m.G1
	if am != 0 {
		goto aR
	}
	bt = 1
aS:
	if bt != 0 {
		goto aT
	}
	an = L
aU:
	en = m.G1
	if en == 0 {
		goto aV
	}
	ao = o
	ap = am
aW:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(d == 15) != 0 {
		goto aX
	}
	aq = an
aY:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(d == 16) != 0 {
		goto aZ
	}
	bu = aq
a0:
	ew = m.G1
	if ew == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 16
	bz = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	bB = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(N)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(N)+4))
	c = bA
	p = bD
	aO = bB
	z = bC
	goto r
a:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = j
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = f
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = i
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 16
	m.StepsLeft = b
	return 0
s:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	d = bK
	goto t
u:
	O = aO
	goto v
w:
	if O != 0 {
		l = c
		e = p
		W = O
		t = z
		goto f
	}
	aP = p & 3
	if aP != 0 {
		l = c
		e = p
		W = aP
		t = z
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	bN = base.B2i32(aQ&31 != 14)
	if aQ&31 != 14 {
		l = c
		e = p
		W = bN
		t = z
		goto f
	}
	aR = 12
	bO = *(*int32)(unsafe.Add(a, uint32(p+aR)))
	bP = *(*int32)(unsafe.Add(a, uint32(c+aR)))
	P = bP
	Q = bO
	goto x
y:
	m.StepsLeft = b - 1
	bR = Fn3491(m, P, Q)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		f = c
		g = p
		h = P
		i = Q
		j = 0
		goto a
	}
	k = bR
	goto z
A:
	aT = 16
	bU = *(*int32)(unsafe.Add(a, uint32(c+aT)))
	bV = *(*int32)(unsafe.Add(a, uint32(p+aT)))
	R = bV
	S = bU
	goto B
C:
	m.StepsLeft = b - 1
	bX = Fn3491(m, S, R)
	a = m.M
	b = m.StepsLeft
	aU = 1
	bY = m.G1
	if bY == aU {
		f = c
		g = R
		h = k
		i = S
		j = aU
		goto a
	}
	q = bX
	goto D
E:
	if c == 0 {
		goto i
	}
	if c&3 != 0 {
		goto i
	}
	A = c
	B = c + 4
d:
	b0 = *(*int32)(unsafe.Add(a, uint32(B)))
	T = A
	r = b0
	goto F
i:
	switch c {
	case 0:
		A = c
		B = 18723844
		goto d
	default:
	case 2:
		goto a2
	case 6:
		goto a3
	}
	aV = c & 1
	if aV != 0 {
		goto a4
	}
	aW = 18725340
a5:
	A = aV
	B = aW
	goto d
a3:
	A = c
	B = 18723840
	goto d
a2:
	A = c
	B = 18723836
	goto d
a4:
	aW = 18723772
	goto a5
G:
	aX = b1
	goto H
I:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(d == 2) != 0 {
		goto a6
	}
	at = T
a7:
	b5 = m.G1
	if b5 == 0 {
		goto a8
	}
	aY = at
	goto J
a6:
	m.StepsLeft = b - 1
	b3 = Fn3485(m, r, k, q)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		f = T
		g = r
		h = k
		i = q
		j = 2
		goto a
	}
	at = b3
	goto a7
a8:
	m.StepsLeft = b
	return at
K:
	C = aY
	goto L
M:
	aZ = b6
	goto N
O:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(d == 3) != 0 {
		goto a9
	}
	au = C
ba:
	cb = m.G1
	if cb == 0 {
		goto bb
	}
	a0 = au
	goto P
a9:
	m.StepsLeft = b - 1
	b9 = Fn3485(m, r, k, q)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		f = C
		g = r
		h = k
		i = q
		j = 3
		goto a
	}
	au = b9
	goto ba
bb:
	m.StepsLeft = b
	return au
Q:
	cd = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(cd&31 == 14)
	goto R
S:
	a1 = ce
	goto T
U:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(d == 4) != 0 {
		goto bc
	}
	av = D
bd:
	ci = m.G1
	if ci == 0 {
		goto be
	}
	a2 = av
	goto V
bc:
	m.StepsLeft = b - 1
	cg = Fn3485(m, r, k, q)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		f = D
		g = r
		h = k
		i = q
		j = 4
		goto a
	}
	av = cg
	goto bd
be:
	m.StepsLeft = b
	return av
W:
	ck = *(*int32)(unsafe.Add(a, uint32(k+12)))
	cl = *(*int32)(unsafe.Add(a, uint32(k+16)))
	E = ck
	U = cl
	goto X
Y:
	m.StepsLeft = b - 1
	cn = Fn3491(m, U, q)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		f = E
		g = r
		h = U
		i = q
		j = 5
		goto a
	}
	V = cn
	goto Z
aa:
	m.StepsLeft = b - 1
	cq = Fn3485(m, r, E, V)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		f = E
		g = r
		h = V
		i = q
		j = 6
		goto a
	}
	aw = cq
	goto ab
ac:
	m.StepsLeft = b
	return aw
ad:
	cu = *(*int32)(unsafe.Add(a, _consts[51]))
	X = cu
	goto ae
af:
	m.StepsLeft = b - 1
	cw = Fn6069(m, e, X)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		f = l
		g = e
		h = X
		i = t
		j = 7
		goto a
	}
	ax = cw
	goto ag
ah:
	Y = ax
	goto ai
aj:
	if Y != 0 {
		ag = Y
		goto h
	}
	a3 = e & 1
	if a3 != 0 {
		n = l
		G = a3
		goto c
	}
	Z = base.B2i32(e == 0)
	goto ak
al:
	if Z != 0 {
		ad = Z
		goto g
	}
	a4 = e & 2
	if a4 != 0 {
		ad = a4
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = cB&31 - 4
	switch aa {
	case 0, 6, 11:
		n = l
		G = aa
		goto c
	default:
		ad = aa
		goto g
	case 10:
	}
	ay = aa
	goto am
an:
	az = 0
	cD = m.G1
	if cD == 2 {
		goto bf
	}
	aA = e
	a6 = az
bg:
	cK = m.G1
	if cK == 2 {
		goto bh
	}
	a7 = az
bi:
	cR = m.G1
	if cR == 0 {
		goto bj
	}
	w = aA
	ab = a6
	a9 = az
bk:
	cV = m.G1
	if cV == 0 {
		goto bl
	}
	aC = ab
bm:
	cY = m.G1
	bb = 0
	if base.B2i32(cY == bb)|base.B2i32(a7 == bb) != 0 {
		goto bn
	}
	bd = w
bo:
	c1 = m.G1
	if c1 != 0 {
		goto bp
	}
	be = base.B2i32(bd != 0)
bq:
	aD = be
j:
	c2 = m.G1
	if c2 == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dc = m.G1
	if dc == 1 {
		f = l
		g = e
		h = ay
		i = t
		j = 8
		goto a
	}
	ac = F
	goto ao
bf:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 8
	cH = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(a5)))
	cJ = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	aA = cI
	a6 = cJ
	goto bg
bs:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = w
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = aC
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 8
	F = 0
	goto b
bh:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	a7 = cQ
	goto bi
bj:
	u = *(*int32)(unsafe.Add(a, uint32(aA+16)))
	if u&1 != 0 {
		goto k
	}
	a8 = u & 2
	if u == 0 {
		goto l
	}
	if a8 != 0 {
		goto l
	}
	cS = *(*int32)(unsafe.Add(a, uint32(u)))
	switch cS&31 - 4 {
	case 0:
		goto bt
	default:
	case 6:
		goto k
	case 11:
		goto bu
	}
l:
	cU = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	w = u
	ab = cU & 32
	a9 = a8
	goto bk
bu:
	cT = *(*int32)(unsafe.Add(a, uint32(u+12)))
	F = base.B2i32(cT == 1)
	goto b
bt:
	eG = *(*float64)(unsafe.Add(a, uint32(u+12)))
	F = base.F64_eq(eG, float64(0))
	goto b
k:
	F = base.B2i32(u == 1)
	goto b
bl:
	if ab != 0 {
		aB = ab
		goto m
	}
	x = 0
	if base.B2i32(a9 == x) == base.B2i32(w == x) {
		aD = x
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(w+4)))
	cW = *(*int32)(unsafe.Add(a, _consts[2]))
	if ba == cW {
		aB = x
		goto m
	}
	cX = *(*int32)(unsafe.Add(a, _consts[53]))
	if cX == ba {
		aD = x
		goto j
	}
	aB = x
m:
	aC = aB
	goto bm
bn:
	bc = 1
	m.StepsLeft = b - 1
	cZ = Fn8617(m, w, bc)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == bc {
		goto bs
	}
	bd = cZ
	goto bo
bp:
	be = aC
	goto bq
br:
	F = aD
	goto b
ap:
	bg = base.B2i32(ac == 0)
	if ac == 0 {
		ag = bg
		goto h
	}
	n = l
	G = bg
	goto c
aq:
	df = *(*int32)(unsafe.Add(a, _consts[54]))
	ae = df
	goto ar
as:
	bh = 0
	m.StepsLeft = b - 1
	dh = Fn8619(m, e, ae, bh, bh)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		f = l
		g = e
		h = ae
		i = t
		j = 9
		goto a
	}
	af = dh
	goto at
au:
	bi = dj
	goto av
aw:
	bj = 0
	dl = m.G1
	if dl == 2 {
		goto bv
	}
	aE = l
	aF = e
	aG = 43
	bk = bj
bw:
	du = m.G1
	if du == 2 {
		goto bx
	}
	aH = bj
by:
	dB = m.G1
	if dB == 0 {
		goto bz
	}
	ai = aE
	aj = aF
	v = bk
bA:
	dD = m.G1
	bl = 0
	if base.B2i32(dD == bl)|base.B2i32(aH == bl) != 0 {
		goto bB
	}
bC:
	dF = m.G1
	if dF == 0 {
		goto bD
	}
	aI = ai
bE:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(aH == 1) != 0 {
		goto bF
	}
	bm = aj
bG:
	dL = m.G1
	if dL == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dV = m.G1
	if dV == 1 {
		f = l
		g = e
		h = ag
		i = t
		j = 10
		goto a
	}
	aK = bp
	goto ax
bv:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 16
	dp = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(ah)))
	dr = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aE = dq
	aF = dr
	aG = ds
	bk = dt
	goto bw
o:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = bo
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bn
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = v
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 16
	bp = 0
	goto n
bx:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	aH = dA
	goto by
bz:
	dC = m.G0
	y = dC - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aE
	ai = y + 12
	aj = y + 8
	v = y
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn5877(m, ai, aj)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		bn = ai
		bo = 0
		goto o
	}
	goto bC
bD:
	dG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(v))) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aI = dH
	goto bE
bF:
	aJ = 1
	m.StepsLeft = b - 1
	dJ = Fn8619(m, aI, aG, aJ, v)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == aJ {
		bn = aI
		bo = aJ
		goto o
	}
	bm = dJ
	goto bG
bH:
	m.G0 = v + 16
	bp = bm
	goto n
ay:
	m.StepsLeft = b
	return aK
az:
	if n == 0 {
		goto p
	}
	if n&3 != 0 {
		goto p
	}
	H = n + 4
e:
	dY = *(*int32)(unsafe.Add(a, uint32(n+12)))
	dZ = *(*int32)(unsafe.Add(a, uint32(H)))
	s = dZ
	I = dY
	goto aA
p:
	switch n {
	case 0:
		H = 18723844
		goto e
	default:
	case 2:
		goto bI
	case 6:
		goto bJ
	}
	if n&1 != 0 {
		goto bK
	}
	bq = 18725340
bL:
	H = bq
	goto e
bJ:
	H = 18723840
	goto e
bI:
	H = 18723836
	goto e
bK:
	bq = 18723772
	goto bL
aB:
	m.StepsLeft = b - 1
	d1 = Fn3491(m, I, e)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		f = n
		g = e
		h = s
		i = I
		j = 11
		goto a
	}
	o = d1
	goto aC
aD:
	d4 = *(*int32)(unsafe.Add(a, uint32(n+16)))
	J = d4
	goto aE
aF:
	br = d5
	goto aG
aH:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(d == 12) != 0 {
		goto bM
	}
	aL = J
bN:
	d9 = m.G1
	if d9 == 0 {
		goto bO
	}
	K = aL
	goto aI
bM:
	m.StepsLeft = b - 1
	d7 = Fn3485(m, s, o, J)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		f = J
		g = o
		h = s
		i = I
		j = 12
		goto a
	}
	aL = d7
	goto bN
bO:
	m.StepsLeft = b
	return aL
aJ:
	al = I
	goto aK
aL:
	bs = ea
	goto aM
aN:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(d == 13) != 0 {
		goto bP
	}
	aM = K
bQ:
	ef = m.G1
	if ef == 0 {
		goto bR
	}
	L = aM
	goto aO
bP:
	m.StepsLeft = b - 1
	ed = Fn3485(m, s, o, K)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		f = K
		g = o
		h = s
		i = al
		j = 13
		goto a
	}
	aM = ed
	goto bQ
bR:
	m.StepsLeft = b
	return aM
aP:
	eh = *(*int32)(unsafe.Add(a, uint32(o)))
	am = base.B2i32(eh&31 == 14)
	goto aQ
aR:
	bt = ei
	goto aS
aT:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(d == 14) != 0 {
		goto bS
	}
	aN = L
bT:
	em = m.G1
	if em == 0 {
		goto bU
	}
	an = aN
	goto aU
bS:
	m.StepsLeft = b - 1
	ek = Fn3485(m, s, o, L)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		f = L
		g = o
		h = s
		i = am
		j = 14
		goto a
	}
	aN = ek
	goto bT
bU:
	m.StepsLeft = b
	return aN
aV:
	eo = *(*int32)(unsafe.Add(a, uint32(o+12)))
	ep = *(*int32)(unsafe.Add(a, uint32(o+16)))
	ao = ep
	ap = eo
	goto aW
aX:
	m.StepsLeft = b - 1
	er = Fn3491(m, ao, an)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		f = an
		g = ao
		h = s
		i = ap
		j = 15
		goto a
	}
	aq = er
	goto aY
aZ:
	m.StepsLeft = b - 1
	eu = Fn3485(m, s, ap, aq)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		f = aq
		g = ao
		h = s
		i = ap
		j = 16
		goto a
	}
	bu = eu
	goto a0
a1:
	m.StepsLeft = b
	return bu
}
func Fn3787(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, cG, cH, cI, cJ, cK, u, cL, cM, cN, cO, cP, cQ, cR, aa, c int32
	var ab, bt, ac, s, bu, cS, cT, cU, cV, cW, cX, cY, d, cZ, c0, bv int32
	var c1, ad, z, c2, bw, aK, c3, bx, c4, c5, G, c6, c7, ae, c8, by int32
	var c9, bz, da, db, dc, bA, aL, q, dd, de, bB, bC, bD, Q, aM, aN int32
	var aO, aP, af, aQ, aR, df, dg, dh, di, dj, dk, ag, dl, dm, dn, do int32
	var ah, aS, aT, aU, dp, dq, dr, ds, dt, du, dv, dw, bE, bF, dx, dy int32
	var bG, dz, dA, dB, dC, dD, dE, dF, ai, dG, dH, dI, bH, dJ, aV, dK int32
	var r, bI, aW, dL, aX, dM, dN, bJ, aY, bK, bL, bM, A, B, dO, aZ int32
	var dP, aj, dQ, ak, a0, R, dR, a1, dS, dT, dU, dV, dW, a2, dX, dY int32
	var dZ, S, bN, bO, d0, d1, d2, d3, d4, d5, d6, bP, d7, bQ, d8, al int32
	var am, d9, bR, a3, ea, eb, C, ec, a4, bS, ed, bT, bU, ee, ef, eg int32
	var eh, ei, ej, a5, ek, el, em, bV, en, an, eo, ep, ao, eq, er, es int32
	var a6, et, ap, a7, aq, eu, ev, ew, a8, ex, T, bW, bX, ey, bY, bZ int32
	var ar, as, at, ez, b0, eA, eB, eC, b1, a9, eD, D, f, b2, au, eE int32
	var b3, eF, b4, av, aw, eG, eH, eI, eJ, eK, eL, b5, eM, eN, ax, ba int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, b6, eW, eX, b7, eY, eZ, e0, e1 int32
	var e2, e3, e4, b8, e5, e6, e7, b9, e8, v, e9, ca, cb, cc, w, H int32
	var ay, fa, cd, ce, cf, bb, fb, fc, fd, bc, fe, I, J, ff, fg, cg int32
	var fh, fi, fj, fk, fl, bd, fm, fn, e, ch, fo, fp, fq, fr, fs, ft int32
	var fu, K, fv, be, fw, fx, ci, cj, bf, fy, ck, fz, fA, cl, fB, fC int32
	var L, fD, fE, cm, fF, fG, fH, fI, fJ, fK, fL, fM, fN, cn, fO, fP int32
	var co, fQ, U, V, fR, fS, fT, fU, fV, fW, bg, fX, fY, fZ, f0, f1 int32
	var cp, bh, f2, f3, f4, N, t, bi, W, bj, az, f5, cq, f6, cr, aA int32
	var aB, f7, f8, f9, ga, gb, gc, cs, gd, ge, aC, bk, gf, gg, gh, gi int32
	var gj, gk, gl, gm, ct, gn, gp, cu, gq, gr, gs, gt, gu, gv, gw, cv int32
	var gx, gy, gz, cw, gA, x, gB, cx, cy, cz, O, aD, aE, gC, gD, gE int32
	var gF, gG, bl, gH, X, gI, aF, gJ, gK, gL, gM, gN, gO, aG, gP, gQ int32
	var gR, gS, aH, bm, bn, bo, gT, gU, gV, gW, gX, gY, gZ, g0, cA, cB int32
	var g1, g2, cC, g3, g4, g5, g6, g7, g8, g9, aI, ha, hb, hc, cD, hd int32
	var cE, he, hf, g, h, i, j, k, l, n, hg, hh, hi, hj, hk, hl int32
	var y, hm, hn, ho int32
	var hp, o, hq, E, hr, hs, bp, bq, ht, br, bs, cF, hu, Y, P, aJ float64
	var Z, p float64
	F = 0
	cG = m.G1
	if cG == 2 {
		goto p
	}
	aa = l0
	c = l1
	ab = F
	bt = F
	ac = F
	s = F
	bu = F
	o = float64(0)
q:
	cS = m.G1
	if cS == 2 {
		goto r
	}
	d = F
s:
	cZ = m.G1
	if cZ == 0 {
		goto t
	}
	ad = bt
	z = bu
u:
	c2 = m.G1
	if ad != 0 {
		goto v
	}
	bw = 1
w:
	aK = 0
	c3 = m.G1
	if base.B2i32(c3 == aK)|base.B2i32(d == aK) != 0 {
		goto x
	}
	bx = aK
y:
	if bx != 0 {
		goto z
	}
	G = aa
A:
	c6 = m.G1
	if c6 == 0 {
		goto B
	}
	ae = ad
C:
	c8 = m.G1
	if ae != 0 {
		goto D
	}
	by = 1
E:
	if by != 0 {
		goto F
	}
G:
	dc = m.G1
	if dc == 0 {
		goto H
	}
	aL = ab
	q = ae
I:
	dd = m.G1
	if dd == 0 {
		goto J
	}
	af = G
	aQ = aL
	aR = ac
K:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(d == 2) != 0 {
		goto L
	}
	aV = af
M:
	dK = m.G1
	if dK == 0 {
		goto N
	}
	r = aV
	bI = aQ
	aW = aR
O:
	dL = m.G1
	if dL != 0 {
		goto P
	}
	aX = base.B2i32(r == 0)
Q:
	dM = m.G1
	if dM == 0 {
		goto R
	}
	A = aX
	B = aW
S:
	dO = m.G1
	if dO == 0 {
		goto T
	}
	ak = r
	a0 = A
	R = q
U:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(d == 3) != 0 {
		goto V
	}
	an = ak
W:
	eo = m.G1
	if eo == 0 {
		goto X
	}
	ao = a0
Y:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(d == 4) != 0 {
		goto Z
	}
	a6 = an
aa:
	et = m.G1
	if et == 0 {
		goto ab
	}
	ap = a6
	a7 = ao
	aq = R
ac:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(d == 5) != 0 {
		goto ad
	}
	a8 = ap
ae:
	ex = m.G1
	if ex == 0 {
		goto af
	}
	T = a8
	bW = a7
	bX = aq
ag:
	ey = m.G1
	if ey == 0 {
		goto ah
	}
	ar = c
	as = bW
	at = bX
ai:
	ez = m.G1
	if as != 0 {
		goto aj
	}
	b0 = 1
ak:
	if b0 != 0 {
		goto al
	}
	a9 = T
am:
	eD = m.G1
	if eD == 0 {
		goto an
	}
	D = a9
	f = ar
	b2 = as
	au = at
ao:
	eE = m.G1
	if eE == 0 {
		goto ap
	}
	av = b2
	aw = B
aq:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(d == 7) != 0 {
		goto ar
	}
	v = au
as:
	e9 = m.G1
	if e9 == 0 {
		goto at
	}
	w = av
	H = aw
	ay = s
au:
	fa = m.G1
	if fa == 0 {
		goto av
	}
	bb = ay
aw:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(d == 8) != 0 {
		goto ax
	}
	bc = v
ay:
	fe = m.G1
	if fe == 0 {
		goto az
	}
aA:
	I = bc
	J = bb
e:
	ff = m.G1
	if ff == 0 {
		goto aB
	}
aC:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(d == 9) != 0 {
		goto aD
	}
	aJ = o
aE:
	f1 = m.G1
	if f1 == 0 {
		goto aF
	}
	bh = I
aG:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(d == 10) != 0 {
		goto aH
	}
aI:
	f4 = m.G1
	if f4 == 0 {
		goto b
	}
	N = D
	t = f
	bi = w
	W = bh
	bj = H
	az = J
	Z = aJ
g:
	f5 = m.G1
	if f5 == 0 {
		goto aJ
	}
	aA = bi
	aB = bj
aK:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(d == 11) != 0 {
		goto aL
	}
	x = W
aM:
	gB = m.G1
	if gB == 0 {
		goto aN
	}
	O = aA
	aD = aB
	aE = az
aO:
	gC = m.G1
	if gC == 0 {
		goto aP
	}
aQ:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(d == 12) != 0 {
		goto aR
	}
	bl = x
aS:
	gH = m.G1
	if gH == 0 {
		goto aT
	}
aU:
	X = bl
f:
	gI = m.G1
	if gI == 0 {
		goto aV
	}
	aF = N
aW:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(d == 13) != 0 {
		goto aX
	}
	cE = aF
aY:
	he = m.G1
	if he == 0 {
		goto aZ
	}
b:
	hf = m.G1
	if hf == 0 {
		goto a0
	}
a1:
	m.StepsLeft = b
	return
p:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 36
	cK = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	cM = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(u)+24))
	hp = *(*float64)(unsafe.Add(a, uint32(u)+28))
	cR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aa = cL
	c = cR
	ab = cM
	bt = cN
	ac = cO
	s = cP
	bu = cQ
	o = hp
	goto q
a:
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = n
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 4
	hl = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = z
	*(*float64)(unsafe.Add(a, uint32(y)+28)) = p
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 36
	m.StepsLeft = b
	return
r:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	d = cY
	goto s
t:
	c0 = m.G0
	bv = c0 - 16
	m.G0 = bv
	c1 = *(*int32)(unsafe.Add(a, uint32(c+32)))
	ad = base.B2i32(c1 == 0)
	z = bv
	goto u
v:
	bw = c2
	goto w
x:
	bx = bw
	goto y
z:
	m.StepsLeft = b - 1
	c4 = Fn8771(m, aa)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		g = aa
		h = c
		i = ab
		j = ad
		k = ac
		l = s
		p = o
		n = 0
		goto a
	}
	G = c4
	goto A
B:
	c7 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	ae = base.B2i32(c7 == 0)
	goto C
D:
	by = c8
	goto E
F:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(d == 1) != 0 {
		goto a2
	}
a3:
	db = m.G1
	if db == 0 {
		goto b
	}
	goto G
a2:
	m.StepsLeft = b - 1
	Fn3788(m, G, c)
	a = m.M
	b = m.StepsLeft
	bz = 1
	da = m.G1
	if da == bz {
		g = G
		h = c
		i = ab
		j = ae
		k = ac
		l = s
		p = o
		n = bz
		goto a
	}
	goto a3
H:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = base.B2i32(bA == 0)
	q = bA
	goto I
J:
	if aL != 0 {
		goto h
	}
	if q&3 != 0 {
		goto h
	}
	de = *(*int32)(unsafe.Add(a, uint32(q)))
	Q = de & 31
a4:
	aM = base.B2i32(21 < uint32(Q))
	if 21 < uint32(Q) {
		aO = Q
		aP = aM
		goto i
	}
	aN = int32(1) << (uint(Q) % 32) & 2130960
	if aN != 0 {
		r = G
		bI = aN
		aW = aM
		goto O
	}
	aO = aN
	aP = aM
i:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = G
	af = z + 8
	aQ = aO
	aR = aP
	goto K
h:
	bB = base.I32_rotl(q, int32(31))
	bC = base.B2i32(5 < uint32(bB))
	if bC == 0 {
		goto a5
	}
a6:
	Q = q&1 | 20
	goto a4
a5:
	bD = int32(1) << (uint(bB) % 32) & 43
	if bD != 0 {
		aO = bD
		aP = bC
		goto i
	}
	goto a6
L:
	dg = m.G1
	if dg == 2 {
		goto a7
	}
	ah = q
	aS = 43
	aT = 1
	aU = af
a8:
	dp = m.G1
	dq = m.G1
	if dq == 2 {
		goto a9
	}
	bE = 0
ba:
	if base.B2i32(dp == 0)|base.B2i32(bE == 0) != 0 {
		goto bb
	}
	bG = ah
bc:
	dz = m.G1
	if dz == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dJ = m.G1
	if dJ == 1 {
		g = af
		h = c
		i = aQ
		j = q
		k = aR
		l = s
		p = o
		n = 2
		goto a
	}
	aV = bH
	goto M
a7:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 16
	dk = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(ag)))
	dm = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	do = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = dl
	aS = dm
	aT = dn
	aU = do
	goto a8
be:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aU
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 16
	bH = 0
	goto j
a9:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bE = dw
	goto ba
bb:
	bF = 1
	m.StepsLeft = b - 1
	dx = Fn8643(m, ah, aS, aT, aU, bF)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == bF {
		goto be
	}
	bG = dx
	goto bc
bd:
	bH = bG
	goto j
N:
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	goto b
P:
	aX = bI
	goto Q
R:
	if aX != 0 {
		goto k
	}
	if r&3 != 0 {
		goto k
	}
	dN = *(*int32)(unsafe.Add(a, uint32(r)))
	bL = aW
	bM = dN & 31
bf:
	A = bM - 4
	B = bL
	goto S
k:
	bJ = base.I32_rotl(r, int32(31))
	aY = base.B2i32(5 < uint32(bJ))
	if aY == 0 {
		goto bg
	}
bh:
	bL = aY
	bM = r&1 | 20
	goto bf
bg:
	bK = int32(1) << (uint(bJ) % 32) & 43
	if bK != 0 {
		N = r
		t = c
		bi = bK
		W = q
		bj = aY
		az = s
		Z = o
		goto g
	}
	goto bh
T:
	switch A {
	case 0:
		D = r
		f = c
		b2 = A
		au = q
		goto ao
	default:
		N = r
		t = c
		bi = A
		W = q
		bj = B
		az = s
		Z = o
		goto g
	case 6:
		ap = r
		a7 = A
		aq = q
		goto ac
	case 11:
		T = r
		bW = A
		bX = q
		goto ag
	case 17:
	}
	aZ = c + 8
	dP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	aj = dP + r>>1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aj
	dQ = base.B2i32(0 <= aj+1073741824)
	if 0 <= aj+1073741824 {
		goto b
	}
	ak = aj
	a0 = dQ
	R = aZ
	goto U
V:
	a1 = 0
	dS = m.G1
	if dS == 2 {
		goto bi
	}
	S = ak
	bN = a1
	bO = a1
bj:
	d0 = m.G1
	if d0 == 2 {
		goto bk
	}
	bP = a1
bl:
	d7 = m.G1
	if d7 == 0 {
		goto bm
	}
	al = bN
	am = bO
bn:
	d9 = m.G1
	bR = 0
	if base.B2i32(d9 == bR)|base.B2i32(bP == bR) != 0 {
		goto bo
	}
	C = al
bp:
	ec = m.G1
	if ec == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	en = m.G1
	if en == 1 {
		g = ak
		h = c
		i = a0
		j = R
		k = B
		l = s
		p = o
		n = 3
		goto a
	}
	an = bV
	goto W
bi:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 12
	dW = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(a2)))
	dY = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	S = dX
	bN = dY
	bO = dZ
	goto bj
br:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = S
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = am
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 12
	bV = 0
	goto l
bk:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bP = d6
	goto bl
bm:
	bQ = S >> 31
	d8 = *(*int32)(unsafe.Add(a, _consts[44]))
	al = d8
	am = bQ ^ S - bQ
	goto bn
bo:
	a3 = 1
	m.StepsLeft = b - 1
	ea = Fn3246(m, al, a3, a3)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == a3 {
		goto br
	}
	C = ea
	goto bp
bq:
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a4&16384 != 0 {
		goto bs
	}
	ed = *(*int32)(unsafe.Add(a, uint32(C+16)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = am
	bT = a4
	bU = 1
bt:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = bU
	if S < 0 {
		goto bu
	}
bv:
	bV = C
	goto l
bs:
	bS = a4&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(C))) = bS
	bT = bS
	bU = am
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint32(C))) = bT & -8193
	goto bv
X:
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = ep
	goto Y
Z:
	m.StepsLeft = b - 1
	er = Fn3303(m, an, ao)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		g = an
		h = c
		i = ao
		j = R
		k = B
		l = s
		p = o
		n = 4
		goto a
	}
	a6 = er
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	goto b
ad:
	m.StepsLeft = b - 1
	ev = Fn3303(m, ap, aq)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		g = ap
		h = c
		i = a7
		j = aq
		k = B
		l = s
		p = o
		n = 5
		goto a
	}
	a8 = ev
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	goto b
ah:
	bY = c + 4
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	ar = bY
	as = base.B2i32(bZ == 10)
	at = bZ
	goto ai
aj:
	b0 = ez
	goto ak
al:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(d == 6) != 0 {
		goto bw
	}
	b1 = T
bx:
	a9 = b1
	goto am
bw:
	m.StepsLeft = b - 1
	eB = Fn6865(m, at, T)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		g = T
		h = ar
		i = as
		j = at
		k = B
		l = s
		p = o
		n = 6
		goto a
	}
	b1 = eB
	goto bx
an:
	*(*int32)(unsafe.Add(a, uint32(ar))) = a9
	goto b
ap:
	b3 = f + 8
	eF = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = 1
	av = b3
	aw = eF<<(uint(b4)%32) | b4
	goto aq
ar:
	eH = m.G1
	if eH == 2 {
		goto by
	}
	ax = aw
	ba = au
bz:
	eO = m.G1
	eP = m.G1
	if eP == 2 {
		goto bA
	}
	b6 = 0
bB:
	if base.B2i32(eO == 0)|base.B2i32(b6 == 0) != 0 {
		goto bC
	}
	b7 = ax
bD:
	eY = m.G1
	if eY == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	e8 = m.G1
	if e8 == 1 {
		g = D
		h = f
		i = av
		j = au
		k = aw
		l = s
		p = o
		n = 7
		goto a
	}
	v = b9
	goto as
by:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 8
	eL = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(b5)))
	eN = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	ax = eM
	ba = eN
	goto bz
bF:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = 0
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ax
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = ba
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 8
	b9 = 0
	goto m
bA:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	b6 = eV
	goto bB
bC:
	m.StepsLeft = b - 1
	eW = Fn5912(m, ax, ba)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		goto bF
	}
	b7 = eW
	goto bD
bE:
	b9 = b7
	goto m
at:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = ca
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	cb = f + 4
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	w = cc
	H = cb
	ay = base.B2i32(cc == ca)
	goto au
av:
	if ay != 0 {
		I = v
		J = ay
		goto e
	}
	cd = w & 3
	if cd != 0 {
		I = v
		J = cd
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(w)))
	cf = base.B2i32(ce&31 != 15)
	if ce&31 != 15 {
		I = v
		J = cf
		goto e
	}
	bb = cf
	goto aw
ax:
	m.StepsLeft = b - 1
	fc = Fn6865(m, w, v)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		g = D
		h = f
		i = w
		j = v
		k = H
		l = bb
		p = o
		n = 8
		goto a
	}
	bc = fc
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(H))) = 10
	goto aC
aD:
	cg = 0
	fh = m.G1
	if fh == 2 {
		goto bG
	}
	e = I
	ch = cg
	E = float64(0)
bH:
	fo = m.G1
	if fo == 2 {
		goto bI
	}
	K = cg
bJ:
	fv = m.G1
	if fv != 0 {
		goto bK
	}
	be = base.B2i32(e == 0)
bL:
	fw = m.G1
	if fw == 0 {
		goto bM
	}
	bf = be
bN:
	fy = m.G1
	ck = 0
	if base.B2i32(fy == ck)|base.B2i32(K == ck) != 0 {
		goto bO
	}
bP:
	fA = m.G1
	if fA == 0 {
		goto bQ
	}
	cl = bf
bR:
	fB = m.G1
	if fB == 0 {
		goto bS
	}
	L = cl
bT:
	fD = m.G1
	if fD == 0 {
		goto bU
	}
bV:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(K == 1) != 0 {
		goto bW
	}
	bp = E
bX:
	fG = m.G1
	if fG == 0 {
		goto bY
	}
	bq = bp
bZ:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(K == 2) != 0 {
		goto b0
	}
	br = bq
b1:
	fJ = m.G1
	if fJ == 0 {
		goto b2
	}
	bs = br
b3:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(K == 3) != 0 {
		goto b4
	}
b5:
	fM = m.G1
	if fM == 0 {
		goto b6
	}
	cF = bs
b7:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(K == 4) != 0 {
		goto b8
	}
	co = e
b9:
	fQ = m.G1
	if fQ == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f0 = m.G1
	if f0 == 1 {
		g = D
		h = f
		i = w
		j = I
		k = H
		l = J
		p = o
		n = 9
		goto a
	}
	aJ = P
	goto aE
bG:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 16
	fl = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(bd)))
	fn = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	hq = *(*float64)(unsafe.Add(a, uint32(bd)+8))
	e = fm
	ch = fn
	E = hq
	goto bH
d:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = V
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = e
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = U
	*(*float64)(unsafe.Add(a, uint32(bg)+8)) = Y
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 16
	P = float64(0)
	goto c
bI:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	K = fu
	goto bJ
bK:
	be = ch
	goto bL
bM:
	if be == 0 {
		goto cb
	}
cc:
	ci = 0
	cj = base.B2i32(e&1 == ci)
	if cj == ci {
		goto cd
	}
	bf = cj
	goto bN
cb:
	fx = base.B2i32(e&3 == 0)
	if e&3 == 0 {
		cl = fx
		goto bR
	}
	goto cc
cd:
	P = base.F64_convert_i32_s(e >> 1)
	goto c
bO:
	m.StepsLeft = b - 1
	Fn4030(m, e, 16798879)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		U = bf
		Y = E
		V = 0
		goto d
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	fC = *(*int32)(unsafe.Add(a, uint32(e)))
	L = fC&31 - 4
	goto bT
bU:
	switch L {
	case 0:
		goto ce
	case 1:
		bs = E
		goto b3
	default:
		cF = E
		goto b7
	case 6:
	case 11:
		bq = E
		goto bZ
	}
	goto bV
ce:
	hr = *(*float64)(unsafe.Add(a, uint32(e+12)))
	P = hr
	goto c
bW:
	m.StepsLeft = b - 1
	hs = Fn3294(m, e)
	a = m.M
	b = m.StepsLeft
	cm = 1
	fF = m.G1
	if fF == cm {
		U = L
		Y = E
		V = cm
		goto d
	}
	bp = hs
	goto bX
bY:
	P = bp
	goto c
b0:
	m.StepsLeft = b - 1
	ht = Fn6109(m, e)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		U = L
		Y = bq
		V = 2
		goto d
	}
	br = ht
	goto b1
b2:
	P = br
	goto c
b4:
	m.StepsLeft = b - 1
	Fn4030(m, e, 16798879)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		U = L
		Y = bs
		V = 3
		goto d
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	cn = 4
	m.StepsLeft = b - 1
	fO = Fn6088(m, e, cn, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		U = L
		Y = cF
		V = cn
		goto d
	}
	co = fO
	goto b9
ca:
	hu = *(*float64)(unsafe.Add(a, uint32(co+12)))
	P = hu
	goto c
aF:
	*(*int32)(unsafe.Add(a, uint32(f+36))) = 1
	*(*int64)(unsafe.Add(a, uint32(f+24))) = 0
	cp = f + 16
	*(*float64)(unsafe.Add(a, uint32(cp))) = aJ
	bh = cp
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn3788(m, D, f)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		g = D
		h = f
		i = w
		j = bh
		k = H
		l = J
		p = aJ
		n = 10
		goto a
	}
	goto aI
aJ:
	cq = t + 8
	f6 = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = 1
	aA = cq
	aB = f6<<(uint(cr)%32) | cr
	goto aK
aL:
	f8 = m.G1
	if f8 == 2 {
		goto cf
	}
	aC = aB
	bk = W
cg:
	gf = m.G1
	gg = m.G1
	if gg == 2 {
		goto ch
	}
	ct = 0
ci:
	if base.B2i32(gf == 0)|base.B2i32(ct == 0) != 0 {
		goto cj
	}
	cu = aC
ck:
	gq = m.G1
	if gq == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gA = m.G1
	if gA == 1 {
		g = N
		h = t
		i = aA
		j = W
		k = aB
		l = az
		p = Z
		n = 11
		goto a
	}
	x = cw
	goto aM
cf:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 8
	gc = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(cs)))
	ge = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	aC = gd
	bk = ge
	goto cg
cm:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = 0
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aC
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = bk
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 8
	cw = 0
	goto n
ch:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	ct = gm
	goto ci
cj:
	m.StepsLeft = b - 1
	gn = Fn5912(m, aC, bk)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		goto cm
	}
	cu = gn
	goto ck
cl:
	cw = cu
	goto n
aN:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(aA))) = cx
	*(*int32)(unsafe.Add(a, uint32(t))) = x
	cy = t + 4
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	O = cz
	aD = cy
	aE = base.B2i32(cz == cx)
	goto aO
aP:
	if aE != 0 {
		X = x
		goto f
	}
	if O&3 != 0 {
		X = x
		goto f
	}
	gD = *(*int32)(unsafe.Add(a, uint32(O)))
	if gD&31 != 15 {
		X = x
		goto f
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	gF = Fn6865(m, O, x)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		g = N
		h = t
		i = O
		j = x
		k = aD
		l = aE
		p = Z
		n = 12
		goto a
	}
	bl = gF
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(aD))) = 10
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = N
	aF = z + 12
	goto aW
aX:
	gK = m.G1
	if gK == 2 {
		goto cn
	}
	aH = X
	bm = 43
	bn = 1
	bo = aF
co:
	gT = m.G1
	gU = m.G1
	if gU == 2 {
		goto cp
	}
	cA = 0
cq:
	if base.B2i32(gT == 0)|base.B2i32(cA == 0) != 0 {
		goto cr
	}
	cC = aH
cs:
	g3 = m.G1
	if g3 == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hd = m.G1
	if hd == 1 {
		g = aF
		h = t
		i = O
		j = X
		k = aD
		l = aE
		p = Z
		n = 13
		goto a
	}
	cE = cD
	goto aY
cn:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 16
	gO = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(aG)))
	gQ = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = gP
	bm = gQ
	bn = gR
	bo = gS
	goto co
cu:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = 0
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bo
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 16
	cD = 0
	goto o
cp:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 4
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	cA = g0
	goto cq
cr:
	cB = 1
	m.StepsLeft = b - 1
	g1 = Fn8643(m, aH, bm, bn, bo, cB)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == cB {
		goto cu
	}
	cC = g1
	goto cs
ct:
	cD = cC
	goto o
aZ:
	*(*int32)(unsafe.Add(a, uint32(t))) = cE
	goto b
a0:
	m.G0 = z + 16
	goto a1
}
func Fn4781(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, e, q, r, c, d, s, t, u, v, w, x int32
	var y, z, f, g, A, B, h, C, i, D, E, F, G, H, I, j int32
	var J, K, L int32
	k = m.G1
	if k == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(s == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	h = c
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 8
	p = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = q
	d = r
	goto b
h:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = g
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H + 4
	I = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L + 8
	m.StepsLeft = b
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	f = z
	goto d
e:
	g = 0
	m.StepsLeft = b - 1
	A = Fn4753(m, c, d, g)
	a = m.M
	b = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	h = A
	goto f
g:
	if h != 0 {
		goto i
	}
	i = 0
j:
	m.StepsLeft = b
	return i
i:
	i = 6
	goto j
}
func Fn5155(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cV, cW, cX, cY, cZ, s, c0, c1, c2, c3, c4, c5, c6, c, Q int32
	var bR, bS, bT, aG, aH, c7, c8, c9, da, db, dc, dd, f, de, df, bU int32
	var bV, R, t, u, dg, bW, bX, bY, o, S, d, e, dh, di, bZ, aI int32
	var aJ, F, aK, dj, b0, aL, dk, b1, dl, dm, A, dn, T, b2, q, aM int32
	var v, do, aN, dp, dq, w, dr, G, ds, b3, dt, du, U, dv, b4, V int32
	var B, p, dw, dx, b5, aO, aP, H, aQ, dy, b6, dz, dA, dB, C, dC int32
	var W, b7, r, aR, D, dD, b8, dE, dF, x, dG, I, dH, b9, X, dI int32
	var dJ, dK, Y, dL, ca, cb, cc, dM, cd, aS, aT, aU, aV, aW, dN, dO int32
	var Z, dP, dQ, dR, aa, J, ab, ac, ad, ae, dS, dT, dU, ce, aX, aY int32
	var aZ, a0, a1, dV, dW, af, dX, dY, dZ, a2, ag, ah, ai, aj, ak, d0 int32
	var a3, d1, d2, d3, d4, d5, cf, d6, d7, cg, ch, d8, d9, ea, eb, ec int32
	var ed, ee, ci, ef, eg, a4, cj, a5, a6, eh, ck, ei, ej, ek, el, em int32
	var en, eo, ep, cl, eq, er, es, et, eu, ev, al, ew, ex, ey, cm, cn int32
	var a7, am, a8, a9, ez, eA, eB, an, ao, eC, eD, eE, eF, eG, eH, ba int32
	var eI, eJ, eK, ap, bb, bc, eL, eM, eN, eO, eP, eQ, eR, bd, eS, co int32
	var eT, eU, be, eV, cp, eW, eX, cq, cr, eY, eZ, e0, e1, e2, e3, bf int32
	var e4, e5, e6, e7, e8, cs, ct, bg, aq, bh, bi, e9, fa, fb, ar, as int32
	var fc, fd, fe, ff, fg, fh, bj, fi, fj, fk, at, bk, bl, fl, fm, fn int32
	var fo, fp, fq, fr, bm, fs, cu, ft, fu, bn, fv, cv, fw, fx, cw, cx int32
	var fy, fz, fA, fB, fC, fD, bo, fE, fF, fG, fH, fI, E, K, L, N int32
	var O, P, fJ, fK, fL, cy, bp, bq, br, bs, bt, fM, fN, au, fO, fP int32
	var fQ, bu, av, aw, ax, ay, az, fR, bv, fS, fT, fU, fV, fW, cz, fX int32
	var fY, cA, cB, fZ, f0, f1, f2, f3, f4, f5, cC, f6, f7, bw, cD, bx int32
	var by, f8, cE, f9, ga, gb, gc, gd, ge, gf, gg, cF, gh, gi, gj, gk int32
	var gl, gm, aA, gn, gp, gq, cG, cH, aB, bz, bA, bB, gr, gs, gt, aC int32
	var aD, gu, gv, gw, gx, gy, gz, bC, gA, gB, gC, aE, bD, bE, gD, gE int32
	var gF, gG, gH, gI, gJ, bF, gK, cI, gL, gM, bG, gN, cJ, gO, gP, cK int32
	var cL, gQ, gR, gS, gT, gU, gV, bH, gW, gX, gY, gZ, g0, cM, cN, bI int32
	var cO, cP, cQ, g1, g2, g3, bJ, bK, g4, g5, g6, g7, g8, g9, bL, ha int32
	var hb, hc, aF, bM, bN, hd, he, hf, hg, hh, hi, hj, bO, hk, cR, hl int32
	var hm, bP, hn, cS, ho, hp, cT, cU, hq, hr, hs, ht, hu, hv, bQ, hw int32
	var hx, hy, hz, hA, g, h, i, j, k, l, n, hB, hC, hD, hE, hF int32
	var hG, y, hH, hI, hJ int32
	z = 0
	cV = m.G1
	if cV == 2 {
		goto k
	}
	c = l0
	Q = l1
	bR = z
	bS = z
	bT = z
	aG = z
	aH = z
l:
	c7 = m.G1
	if c7 == 2 {
		goto m
	}
	f = z
n:
	de = m.G1
	if de == 0 {
		goto o
	}
	R = bR
	t = bS
	u = bT
p:
	dg = m.G1
	if dg == 0 {
		goto q
	}
	o = Q
	S = R
	d = aG
	e = aH
r:
	dh = m.G1
	if dh == 0 {
		goto s
	}
	F = S
	aK = t
t:
	dj = m.G1
	if F != 0 {
		goto u
	}
	b0 = 1
v:
	aL = 0
	dk = m.G1
	if base.B2i32(dk == aL)|base.B2i32(f == aL) != 0 {
		goto w
	}
	b1 = aL
x:
	if b1 != 0 {
		goto y
	}
z:
	dm = m.G1
	if dm == 0 {
		goto A
	}
	q = o
	aM = F
	v = aK
B:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
	w = aM
D:
	dr = m.G1
	if dr == 0 {
		goto E
	}
	G = w
F:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
	U = q
H:
	dv = m.G1
	if U != 0 {
		goto I
	}
	b4 = 1
J:
	if b4 == 0 {
		cs = c
		ct = U
		bg = G
		aq = v
		bh = d
		bi = e
		goto K
	}
	V = U
	B = G
	p = v
b:
	dw = m.G1
	if dw == 0 {
		goto L
	}
	H = V
	aQ = B
M:
	dy = m.G1
	if H != 0 {
		goto N
	}
	b6 = 1
O:
	if b6 != 0 {
		goto P
	}
Q:
	dB = m.G1
	if dB == 0 {
		goto R
	}
	r = c
	aR = H
	D = aQ
S:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(f == 4) != 0 {
		goto T
	}
	x = aR
U:
	dG = m.G1
	if dG == 0 {
		goto V
	}
	I = p
W:
	dH = m.G1
	if dH == 0 {
		goto X
	}
	X = x
Y:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(f == 5) != 0 {
		goto Z
	}
	Y = r
aa:
	dL = m.G1
	if Y != 0 {
		goto ab
	}
	ca = 1
ac:
	if ca == 0 {
		cM = Y
		cN = X
		bI = D
		cO = I
		cP = d
		cQ = e
		goto ad
	}
	cb = Y
	cc = X
ae:
	dM = m.G1
	if dM == 0 {
		goto af
	}
	cd = cb
	aS = cc
	aT = D
	aU = I
	aV = d
	aW = e
ag:
	dN = m.G1
	if dN == 0 {
		goto ah
	}
	Z = cd
ai:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(f == 6) != 0 {
		goto aj
	}
ak:
	dR = m.G1
	if dR == 0 {
		goto al
	}
	aa = Z
	J = aS
	ab = aT
	ac = aU
	ad = aV
	ae = aW
d:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 7) != 0 {
		goto am
	}
an:
	dU = m.G1
	if dU == 0 {
		goto ao
	}
	ce = aa
	aX = J
	aY = ab
	aZ = ac
	a0 = ad
	a1 = ae
ap:
	dV = m.G1
	if dV == 0 {
		goto aq
	}
	af = ce
ar:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 8) != 0 {
		goto as
	}
at:
	dZ = m.G1
	if dZ == 0 {
		goto au
	}
	a2 = af
	ag = aX
	ah = aY
	ai = aZ
	aj = a0
	ak = a1
av:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(f == 9) != 0 {
		goto aw
	}
ax:
	eu = m.G1
	if eu == 0 {
		goto ay
	}
	al = a2
az:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(f == 10) != 0 {
		goto aA
	}
aB:
	ey = m.G1
	if ey == 0 {
		goto aC
	}
	cm = al
	cn = ag
	a7 = ah
	am = ai
	a8 = aj
	a9 = ak
aD:
	ez = m.G1
	if ez == 0 {
		goto aE
	}
	an = cm
	ao = cn
aF:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 11) != 0 {
		goto aG
	}
aH:
	e8 = m.G1
	if e8 == 0 {
		goto aI
	}
	cs = an
	ct = ao
	bg = a7
	aq = am
	bh = a8
	bi = a9
K:
	e9 = m.G1
	if e9 == 0 {
		goto aJ
	}
	ar = cs
	as = ct
aK:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(f == 12) != 0 {
		goto aL
	}
aM:
	fI = m.G1
	if fI == 0 {
		goto aN
	}
	E = ar
	K = as
	L = bg
	N = aq
	O = bh
	P = bi
c:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(f == 13) != 0 {
		goto aO
	}
aP:
	fL = m.G1
	if fL == 0 {
		goto aQ
	}
	cy = E
	bp = K
	bq = L
	br = N
	bs = O
	bt = P
aR:
	fM = m.G1
	if fM == 0 {
		goto aS
	}
	au = cy
aT:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(f == 14) != 0 {
		goto aU
	}
aV:
	fQ = m.G1
	if fQ == 0 {
		goto aW
	}
	bu = au
	av = bp
	aw = bq
	ax = br
	ay = bs
	az = bt
aX:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(f == 15) != 0 {
		goto aY
	}
aZ:
	gl = m.G1
	if gl == 0 {
		goto a0
	}
	aA = bu
a1:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(f == 16) != 0 {
		goto a2
	}
a3:
	gq = m.G1
	if gq == 0 {
		goto a4
	}
	cG = aA
	cH = av
	aB = aw
	bz = ax
	bA = ay
	bB = az
a5:
	gr = m.G1
	if gr == 0 {
		goto a6
	}
	aC = cG
	aD = cH
a7:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(f == 17) != 0 {
		goto a8
	}
a9:
	g0 = m.G1
	if g0 == 0 {
		goto ba
	}
	cM = aC
	cN = aD
	bI = aB
	cO = bz
	cP = bA
	cQ = bB
ad:
	g1 = m.G1
	if g1 == 0 {
		goto bb
	}
	bJ = cM
	bK = cN
bc:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(f == 18) != 0 {
		goto bd
	}
be:
	hA = m.G1
	if hA == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 28
	cZ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	c1 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(s)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = c0
	Q = c6
	bR = c1
	bS = c2
	bT = c3
	aG = c4
	aH = c5
	goto l
a:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = n
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = l
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 28
	m.StepsLeft = b
	return 0
m:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	f = dd
	goto n
o:
	df = m.G0
	bU = df - 32
	m.G0 = bU
	bV = *(*int32)(unsafe.Add(a, uint32(c+12)))
	R = bV
	t = base.B2i32(bV == 0)
	u = bU
	goto p
q:
	if t != 0 {
		cd = c
		aS = Q
		aT = R
		aU = t
		aV = aG
		aW = aH
		goto ag
	}
	bW = Q & -3
	bX = 0
	bY = *(*int32)(unsafe.Add(a, uint32(R - -64)))
	o = bY
	S = base.B2i32(bY == bX)
	d = bW
	e = base.B2i32(bW != bX)
	goto r
s:
	if S != 0 {
		V = o
		B = S
		p = t
		goto b
	}
	di = base.B2i32(c == o)
	if c == o {
		V = o
		B = di
		p = t
		goto b
	}
	bZ = o & 3
	if bZ != 0 {
		aa = c
		J = o
		ab = bZ
		ac = t
		ad = d
		ae = e
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	aJ = aI & 2048
	if aJ != 0 {
		aa = c
		J = o
		ab = aI
		ac = aJ
		ad = d
		ae = e
		goto d
	}
	F = base.B2i32(aI&16415 != 16389)
	aK = aJ
	goto t
u:
	b0 = dj
	goto v
w:
	b1 = b0
	goto x
y:
	m.StepsLeft = b - 1
	Fn7558(m, o)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		g = c
		h = o
		i = F
		j = aK
		k = d
		l = e
		n = 0
		goto a
	}
	goto z
A:
	A = *(*int32)(unsafe.Add(a, uint32(o+12)))
	dn = base.B2i32(A == 0)
	if A == 0 {
		ce = c
		aX = dn
		aY = F
		aZ = A
		a0 = d
		a1 = e
		goto ap
	}
	T = *(*int32)(unsafe.Add(a, uint32(A+8)))
	b2 = base.B2i32(T < 0)
	if T < 0 {
		a2 = c
		ag = T
		ah = b2
		ai = A
		aj = d
		ak = e
		goto av
	}
	q = T
	aM = b2
	v = A
	goto B
C:
	aN = 1
	m.StepsLeft = b - 1
	dp = Fn9681(m, q, aN, 0)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == aN {
		g = c
		h = q
		i = aM
		j = v
		k = d
		l = e
		n = aN
		goto a
	}
	w = dp
	goto D
E:
	if w == -1 {
		cm = c
		cn = q
		a7 = w
		am = v
		a8 = d
		a9 = e
		goto aD
	}
	if w&1 == base.B2i32(d != 0) {
		V = q
		B = w
		p = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = e | w&-2
	G = u + 16
	goto F
G:
	b3 = 2
	m.StepsLeft = b - 1
	dt = Fn9681(m, q, b3, G)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		g = c
		h = q
		i = G
		j = v
		k = d
		l = e
		n = b3
		goto a
	}
	U = dt
	goto H
I:
	b4 = dv
	goto J
L:
	dx = base.B2i32(c == 0)
	if c == 0 {
		E = c
		K = dx
		L = B
		N = p
		O = d
		P = e
		goto c
	}
	b5 = c & 3
	if b5 != 0 {
		E = c
		K = b5
		L = B
		N = p
		O = d
		P = e
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = aO & 2048
	if aP != 0 {
		E = c
		K = aO
		L = aP
		N = p
		O = d
		P = e
		goto c
	}
	H = base.B2i32(aO&16415 != 16389)
	aQ = aP
	goto M
N:
	b6 = dy
	goto O
P:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(f == 3) != 0 {
		goto bg
	}
bh:
	goto Q
bg:
	m.StepsLeft = b - 1
	Fn7558(m, c)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		g = c
		h = H
		i = aQ
		j = p
		k = d
		l = e
		n = 3
		goto a
	}
	goto bh
R:
	C = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dC = base.B2i32(C == 0)
	if C == 0 {
		cy = dC
		bp = H
		bq = C
		br = p
		bs = d
		bt = e
		goto aR
	}
	W = *(*int32)(unsafe.Add(a, uint32(C+8)))
	b7 = base.B2i32(W < 0)
	if W < 0 {
		bu = W
		av = b7
		aw = C
		ax = p
		ay = d
		az = e
		goto aX
	}
	r = W
	aR = b7
	D = C
	goto S
T:
	b8 = 1
	m.StepsLeft = b - 1
	dE = Fn9681(m, r, b8, 0)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == b8 {
		g = r
		h = aR
		i = D
		j = p
		k = d
		l = e
		n = 4
		goto a
	}
	x = dE
	goto U
V:
	if x == -1 {
		cG = r
		cH = x
		aB = D
		bz = p
		bA = d
		bB = e
		goto a5
	}
	I = base.B2i32(x&1 == base.B2i32(d != 0))
	goto W
X:
	if I != 0 {
		cb = r
		cc = x
		goto ae
	}
	b9 = e | x&-2
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	X = b9
	goto Y
Z:
	m.StepsLeft = b - 1
	dJ = Fn9681(m, r, 2, u)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		g = r
		h = X
		i = D
		j = I
		k = d
		l = e
		n = 5
		goto a
	}
	Y = dJ
	goto aa
ab:
	ca = dL
	goto ac
af:
	m.G0 = u + 32
	m.StepsLeft = b
	return 2
ah:
	dO = *(*int32)(unsafe.Add(a, _consts[55]))
	Z = dO
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3987(m, Z, 16848297, 0)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		g = Z
		h = aS
		i = aT
		j = aU
		k = aV
		l = aW
		n = 6
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.StepsLeft = b - 1
	Fn4097(m, J)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		g = aa
		h = J
		i = ab
		j = ac
		k = ad
		l = ae
		n = 7
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	dW = *(*int32)(unsafe.Add(a, _consts[55]))
	af = dW
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3987(m, af, 16848297, 0)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		g = af
		h = aX
		i = aY
		j = aZ
		k = a0
		l = a1
		n = 8
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	a3 = 0
	d1 = m.G1
	if d1 == 2 {
		goto bi
	}
	cg = a3
	ch = a3
bj:
	d8 = m.G1
	if d8 == 2 {
		goto bk
	}
	ci = a3
bl:
	ef = m.G1
	if ef == 0 {
		goto bm
	}
	a5 = cg
	a6 = ch
bn:
	eh = m.G1
	ck = 0
	if base.B2i32(eh == ck)|base.B2i32(ci == ck) != 0 {
		goto bo
	}
bp:
	ej = m.G1
	if ej == 0 {
		goto bq
	}
e:
	et = m.G1
	if et == 1 {
		g = a2
		h = ag
		i = ah
		j = ai
		k = aj
		l = ak
		n = 9
		goto a
	}
	goto ax
bi:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 8
	d5 = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(cf)))
	d7 = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	cg = d7
	ch = d6
	goto bj
br:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = a6
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = a5
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 8
	goto e
bk:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ci = ee
	goto bl
bm:
	eg = m.G0
	a4 = eg - 16
	m.G0 = a4
	cj = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = cj
	a5 = cj
	a6 = a4
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn8081(m, a5)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto br
	}
	goto bp
bq:
	m.G0 = a6 + 16
	goto e
ay:
	ev = *(*int32)(unsafe.Add(a, _consts[55]))
	al = ev
	goto az
aA:
	m.StepsLeft = b - 1
	Fn3987(m, al, 17968112, 0)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		g = al
		h = ag
		i = ah
		j = ai
		k = aj
		l = ak
		n = 10
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	eA = *(*int32)(unsafe.Add(a, uint32(am+24)))
	eB = *(*int32)(unsafe.Add(a, _consts[25]))
	an = eB
	ao = eA
	goto aF
aG:
	eD = m.G1
	if eD == 2 {
		goto bs
	}
	ap = 16908051
	bb = an
	bc = ao
bt:
	eL = m.G1
	if eL == 2 {
		goto bu
	}
	bd = 0
bv:
	eS = m.G1
	co = 0
	if base.B2i32(eS == co)|base.B2i32(bd == co) != 0 {
		goto bw
	}
	be = ap
bx:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(bd == 1) != 0 {
		goto by
	}
bz:
	eX = m.G1
	if eX == 0 {
		goto bA
	}
bB:
	e7 = m.G1
	if e7 == 1 {
		g = an
		h = ao
		i = a7
		j = am
		k = a8
		l = a9
		n = 11
		goto a
	}
	goto aH
bs:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 12
	eH = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(ba)))
	eJ = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	ap = eI
	bb = eJ
	bc = eK
	goto bt
f:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = cr
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = cq
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = bc
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 12
	goto bB
bu:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	bd = eR
	goto bv
bw:
	m.StepsLeft = b - 1
	eT = Fn4093(m, ap, bb, bc)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		cq = ap
		cr = 0
		goto f
	}
	be = eT
	goto bx
by:
	m.StepsLeft = b - 1
	Fn4116(m, be)
	a = m.M
	b = m.StepsLeft
	cp = 1
	eW = m.G1
	if eW == cp {
		cq = be
		cr = cp
		goto f
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	fa = *(*int32)(unsafe.Add(a, uint32(aq+24)))
	fb = *(*int32)(unsafe.Add(a, _consts[25]))
	ar = fb
	as = fa
	goto aK
aL:
	fd = m.G1
	if fd == 2 {
		goto bC
	}
	at = 16908051
	bk = ar
	bl = as
bD:
	fl = m.G1
	if fl == 2 {
		goto bE
	}
	bm = 0
bF:
	fs = m.G1
	cu = 0
	if base.B2i32(fs == cu)|base.B2i32(bm == cu) != 0 {
		goto bG
	}
	bn = at
bH:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(bm == 1) != 0 {
		goto bI
	}
bJ:
	fx = m.G1
	if fx == 0 {
		goto bK
	}
bL:
	fH = m.G1
	if fH == 1 {
		g = ar
		h = as
		i = bg
		j = aq
		k = bh
		l = bi
		n = 12
		goto a
	}
	goto aM
bC:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 12
	fh = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(bj)))
	fj = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	at = fi
	bk = fj
	bl = fk
	goto bD
g:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = cx
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = cw
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = bl
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 12
	goto bL
bE:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	bm = fr
	goto bF
bG:
	m.StepsLeft = b - 1
	ft = Fn4093(m, at, bk, bl)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		cw = at
		cx = 0
		goto g
	}
	bn = ft
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn4116(m, bn)
	a = m.M
	b = m.StepsLeft
	cv = 1
	fw = m.G1
	if fw == cv {
		cw = bn
		cx = cv
		goto g
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m.StepsLeft = b - 1
	Fn4097(m, E)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		g = E
		h = K
		i = L
		j = N
		k = O
		l = P
		n = 13
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	fN = *(*int32)(unsafe.Add(a, _consts[55]))
	au = fN
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn3987(m, au, 16848297, 0)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		g = au
		h = bp
		i = bq
		j = br
		k = bs
		l = bt
		n = 14
		goto a
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	bv = 0
	fS = m.G1
	if fS == 2 {
		goto bM
	}
	cA = bv
	cB = bv
bN:
	fZ = m.G1
	if fZ == 2 {
		goto bO
	}
	cC = bv
bP:
	f6 = m.G1
	if f6 == 0 {
		goto bQ
	}
	bx = cA
	by = cB
bR:
	f8 = m.G1
	cE = 0
	if base.B2i32(f8 == cE)|base.B2i32(cC == cE) != 0 {
		goto bS
	}
bT:
	ga = m.G1
	if ga == 0 {
		goto bU
	}
h:
	gk = m.G1
	if gk == 1 {
		g = bu
		h = av
		i = aw
		j = ax
		k = ay
		l = az
		n = 15
		goto a
	}
	goto aZ
bM:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 8
	fW = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(cz)))
	fY = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	cA = fY
	cB = fX
	goto bN
bV:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = 0
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = by
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = bx
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 8
	goto h
bO:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	cC = f5
	goto bP
bQ:
	f7 = m.G0
	bw = f7 - 16
	m.G0 = bw
	cD = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = cD
	bx = cD
	by = bw
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn8081(m, bx)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		goto bV
	}
	goto bT
bU:
	m.G0 = by + 16
	goto h
a0:
	gm = *(*int32)(unsafe.Add(a, _consts[55]))
	aA = gm
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn3987(m, aA, 17968112, 0)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		g = aA
		h = av
		i = aw
		j = ax
		k = ay
		l = az
		n = 16
		goto a
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	gs = *(*int32)(unsafe.Add(a, uint32(aB+24)))
	gt = *(*int32)(unsafe.Add(a, _consts[25]))
	aC = gt
	aD = gs
	goto a7
a8:
	gv = m.G1
	if gv == 2 {
		goto bW
	}
	aE = 16908051
	bD = aC
	bE = aD
bX:
	gD = m.G1
	if gD == 2 {
		goto bY
	}
	bF = 0
bZ:
	gK = m.G1
	cI = 0
	if base.B2i32(gK == cI)|base.B2i32(bF == cI) != 0 {
		goto b0
	}
	bG = aE
b1:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(bF == 1) != 0 {
		goto b2
	}
b3:
	gP = m.G1
	if gP == 0 {
		goto b4
	}
b5:
	gZ = m.G1
	if gZ == 1 {
		g = aC
		h = aD
		i = aB
		j = bz
		k = bA
		l = bB
		n = 17
		goto a
	}
	goto a9
bW:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 12
	gz = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(gz)))
	gA = *(*int32)(unsafe.Add(a, uint32(bC)))
	gB = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	aE = gA
	bD = gB
	bE = gC
	goto bX
i:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = cL
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 4
	gV = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = cK
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = bE
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 12
	goto b5
bY:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	bF = gJ
	goto bZ
b0:
	m.StepsLeft = b - 1
	gL = Fn4093(m, aE, bD, bE)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		cK = aE
		cL = 0
		goto i
	}
	bG = gL
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn4116(m, bG)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	gO = m.G1
	if gO == cJ {
		cK = bG
		cL = cJ
		goto i
	}
	goto b3
b4:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	g2 = *(*int32)(unsafe.Add(a, uint32(bI+24)))
	g3 = *(*int32)(unsafe.Add(a, _consts[25]))
	bJ = g3
	bK = g2
	goto bc
bd:
	g5 = m.G1
	if g5 == 2 {
		goto b6
	}
	aF = 16908051
	bM = bJ
	bN = bK
b7:
	hd = m.G1
	if hd == 2 {
		goto b8
	}
	bO = 0
b9:
	hk = m.G1
	cR = 0
	if base.B2i32(hk == cR)|base.B2i32(bO == cR) != 0 {
		goto ca
	}
	bP = aF
cb:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(bO == 1) != 0 {
		goto cc
	}
cd:
	hp = m.G1
	if hp == 0 {
		goto ce
	}
cf:
	hz = m.G1
	if hz == 1 {
		g = bJ
		h = bK
		i = bI
		j = cO
		k = cP
		l = cQ
		n = 18
		goto a
	}
	goto be
b6:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 12
	g9 = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(g9)))
	ha = *(*int32)(unsafe.Add(a, uint32(bL)))
	hb = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	aF = ha
	bM = hb
	bN = hc
	goto b7
j:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = cU
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cT
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = bN
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 12
	goto cf
b8:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 4
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	bO = hj
	goto b9
ca:
	m.StepsLeft = b - 1
	hl = Fn4093(m, aF, bM, bN)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		cT = aF
		cU = 0
		goto j
	}
	bP = hl
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn4116(m, bP)
	a = m.M
	b = m.StepsLeft
	cS = 1
	ho = m.G1
	if ho == cS {
		cT = bP
		cU = cS
		goto j
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5535(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, dG, dH, dI, dJ, dK, e, dL, dM, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, A, B, cn, V, co, W, X, cp, cq, Y, Z, aa int32
	var ab, dY, dZ, d0, d1, d2, d3, d4, c, d5, d6, cr, d7, cs, ai, aj int32
	var R, G, d8, ct, d9, cu, bp, ea, eb, ec, ed, ee, bq, ef, eg, eh int32
	var ak, cv, cw, ei, ej, ek, el, em, en, eo, cx, ep, eq, er, es, aE int32
	var br, bs, et, cy, eu, ev, cz, ew, ex, ey, ez, eA, eB, eC, bt, eD int32
	var eE, eF, cA, eG, H, eH, eI, al, eJ, cB, eK, eL, cC, eM, am, eN int32
	var cD, cE, cF, cG, eO, aF, bu, cH, cI, bv, aG, eP, eQ, eR, aH, aI int32
	var aJ, eS, ac, eT, eU, eV, eW, eX, I, eY, eZ, e0, e1, e2, e3, e4 int32
	var e5, e6, an, aK, bw, ao, cJ, cK, cL, cM, cN, e7, e8, e9, fa, fb int32
	var fc, fd, aL, fe, ff, bx, cO, fg, by, fh, cP, bz, bA, aM, bB, bC int32
	var fi, cQ, cR, fj, fk, N, fl, fm, aN, fn, fo, cS, fp, fq, fr, fs int32
	var ft, fu, fv, bD, bE, bF, fw, fx, fy, fz, fA, fB, J, fC, fD, fE int32
	var fF, fG, bG, bH, aO, bI, bJ, bK, fH, fI, fJ, cT, ad, bL, bM, bN int32
	var bO, bP, aP, fK, aQ, fL, d, v, w, x, y, cU, S, cV, O, D int32
	var C, z, fM, cW, fN, ap, ae, fO, fP, aR, fQ, bQ, fR, fS, fT, fU int32
	var fV, bR, fW, fX, fY, aq, cX, cY, fZ, f0, f1, f2, f3, f4, f5, cZ int32
	var f6, f7, f8, f9, aS, bS, bT, ga, c0, gb, gc, c1, gd, ge, gf, gg int32
	var gh, gi, gj, bU, gk, gl, gm, c2, gn, E, gp, gq, ar, gr, c3, gs int32
	var gt, gu, T, gv, bV, c4, bW, bX, gw, aT, bY, bZ, b0, as, aU, gx int32
	var gy, gz, b1, gA, c5, c6, c7, c8, gB, gC, c9, aV, b2, b3, aW, aX int32
	var gD, aY, gE, af, gF, gG, gH, gI, gJ, K, gK, gL, gM, gN, gO, gP int32
	var gQ, gR, gS, at, aZ, b4, au, da, db, dc, dd, de, gT, gU, gV, gW int32
	var gX, gY, gZ, a0, g0, g1, b5, df, g2, b6, g3, dg, b7, b8, a1, b9 int32
	var ca, g4, dh, di, g5, g6, P, g7, g8, a2, g9, ha, dj, hb, hc, hd int32
	var he, hf, hg, hh, cb, cc, cd, hi, hj, hk, hl, hm, hn, L, ho, hp int32
	var hq, hr, hs, av, a3, ce, a4, aw, a5, a6, ht, hu, hv, a7, hw, F int32
	var ag, dk, dl, U, dm, ah, hx, dn, do, ax, ay, az, hy, hz, aA, hA int32
	var hB, hC, Q, hD, cf, hE, dp, hF, hG, a8, a9, aB, hH, dq, hI, hJ int32
	var aC, hK, cg, dr, ds, ba, ch, ci, hL, dt, hM, bb, hN, hO, cj, hP int32
	var hQ, du, dv, dw, dx, dy, ck, cl, hR, hS, hT, bc, bd, be, hU, hV int32
	var hW, bf, hX, hY, hZ, dz, dA, dB, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, h0, cm, dC, dD, dE, h1, dF, aD, h2, f, g, h, i, j, k int32
	var l, n, o, p, q, r, s, h3, h4, h5, h6, h7, h8, t, h9, ia int32
	var ib int32
	u = 0
	dG = m.G1
	if dG == 2 {
		goto q
	}
	A = l0
	B = l1
	cn = u
	V = u
	co = u
	W = u
	X = u
	cp = u
	cq = u
	Y = u
	Z = u
	aa = u
	ab = u
r:
	dY = m.G1
	if dY == 2 {
		goto s
	}
	c = u
t:
	d5 = m.G1
	if d5 == 0 {
		goto u
	}
	ai = cn
	aj = co
	R = cp
	G = cq
v:
	d8 = m.G1
	if ai != 0 {
		goto w
	}
	ct = 1
x:
	if ct == 0 {
		ad = A
		bL = B
		bM = ai
		bN = V
		bO = aj
		bP = W
		aP = R
		goto j
	}
	d9 = m.G1
	cu = 0
	if base.B2i32(d9 == cu)|base.B2i32(c == cu) != 0 {
		goto y
	}
	H = aj
z:
	eH = m.G1
	if eH == 0 {
		goto A
	}
	al = ai
B:
	eJ = m.G1
	if al != 0 {
		goto C
	}
	cB = 1
D:
	if cB != 0 {
		goto E
	}
	cF = al
	cG = W
F:
	eO = m.G1
	if eO == 0 {
		goto G
	}
	bv = cF
	aG = cG
H:
	eP = m.G1
	if eP == 0 {
		goto I
	}
	aH = A
	aI = B
	aJ = R
J:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(c == 2) != 0 {
		goto K
	}
L:
	fG = m.G1
	if fG == 0 {
		goto M
	}
	bG = aH
	bH = aI
	aO = bv
	bI = V
	bJ = aG
	bK = aJ
N:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(c == 3) != 0 {
		goto O
	}
	cT = aO
P:
	ad = bG
	bL = bH
	bM = cT
	bN = bI
	bO = H
	bP = bJ
	aP = bK
j:
	fK = m.G1
	if fK != 0 {
		goto Q
	}
	aQ = base.B2i32(aP == 0)
R:
	fL = m.G1
	if fL == 0 {
		goto S
	}
	d = bP
	v = Z
	w = aa
T:
	x = ad
	y = bL
	cU = aQ
	S = bN
	cV = bO
	O = X
	D = aP
	C = Y
	z = ab
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = m.G1
	if fM == 0 {
		goto V
	}
	ap = cU
	ae = cV
W:
	fO = m.G1
	if fO == 0 {
		goto X
	}
	aR = ap
Y:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(c == 4) != 0 {
		goto Z
	}
	E = ae
aa:
	gp = m.G1
	if gp == 0 {
		goto ab
	}
	ar = aR
ac:
	gr = m.G1
	if ar != 0 {
		goto ad
	}
	c3 = 1
ae:
	if c3 == 0 {
		bW = ar
		bX = S
		goto k
	}
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(c == 5) != 0 {
		goto af
	}
	T = ar
ag:
	gv = m.G1
	if gv == 0 {
		goto ah
	}
	bW = T
	bX = S
k:
	gw = m.G1
	if gw == 0 {
		goto ai
	}
	b0 = bW
	as = bX
	aU = O
aj:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(c == 6) != 0 {
		goto ak
	}
	b1 = b0
al:
	gA = m.G1
	if gA == 0 {
		bg = x
		bh = y
		bi = b1
		bj = as
		bk = E
		bl = aU
		bm = D
		bn = C
		bo = z
		goto c
	}
	c5 = b1
	c6 = as
	c7 = aU
	c8 = D
am:
	gB = m.G1
	if gB != 0 {
		goto an
	}
	gC = *(*int32)(unsafe.Add(a, uint32(y)))
	c9 = gC >> 15
ao:
	aV = c5
	b2 = c6
	b3 = c7
	aW = c8
	aX = c9
ap:
	gD = m.G1
	if gD == 0 {
		goto aq
	}
	aY = y
ar:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(c == 7) != 0 {
		goto as
	}
at:
	hs = m.G1
	if hs == 0 {
		goto au
	}
	av = aX
	a3 = aY
	ce = aV
	a4 = b2
	aw = E
	a5 = b3
	a6 = aW
av:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(c == 8) != 0 {
		goto aw
	}
	a7 = ce
ax:
	hw = m.G1
	if hw == 0 {
		goto ay
	}
	F = av
	ag = a3
	dk = a7
	dl = a4
	U = aw
	dm = a5
	ah = a6
az:
	hx = m.G1
	if hx == 0 {
		goto aA
	}
	ax = dk
	ay = dl
	az = dm
aB:
	hy = m.G1
	if hy == 0 {
		goto aC
	}
	aA = C
aD:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(c == 9) != 0 {
		goto aE
	}
	Q = ax
aF:
	hD = m.G1
	if hD == 0 {
		goto aG
	}
	a8 = ay
	a9 = az
	aB = z
aH:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(c == 10) != 0 {
		goto aI
	}
	aC = a8
aJ:
	hK = m.G1
	if hK == 0 {
		goto aK
	}
	ba = aC
	ch = a9
	ci = aA
aL:
	hL = m.G1
	if hL == 0 {
		goto aM
	}
	bb = ba
aN:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(c == 11) != 0 {
		goto aO
	}
aP:
	cj = bb
l:
	hP = m.G1
	if hP == 0 {
		goto aQ
	}
	dv = Q
aR:
	dw = dv
	dx = cj
	dy = ch
	ck = ci
	cl = aB
aS:
	hR = m.G1
	if hR == 0 {
		goto aT
	}
	bc = dw
	bd = dx
	be = dy
aU:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(c == 12) != 0 {
		goto aV
	}
	bf = U
aW:
	hX = m.G1
	if hX == 0 {
		goto aX
	}
	dA = bc
	dB = bf
aY:
	bg = F
	bh = ag
	bi = dA
	bj = bd
	bk = dB
	bl = be
	bm = ah
	bn = ck
	bo = cl
c:
	h0 = m.G1
	if h0 == 0 {
		goto aZ
	}
	dD = bi
a0:
	dE = dD
a1:
	h1 = m.G1
	if h1 != 0 {
		goto a2
	}
	dF = 1
a3:
	aD = dF
b:
	h2 = m.G1
	if h2 == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 52
	dK = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(e)))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dR = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dS = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dT = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dU = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dV = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dW = *(*int32)(unsafe.Add(a, uint32(e)+48))
	dX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = dL
	B = dX
	cn = dM
	V = dN
	co = dO
	W = dP
	X = dQ
	cp = dR
	cq = dS
	Y = dT
	Z = dU
	aa = dV
	ab = dW
	goto r
a:
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = s
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 4
	h8 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = r
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 52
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
	c = d4
	goto t
u:
	d6 = m.G0
	cr = d6 - 48
	m.G0 = cr
	d7 = *(*int32)(unsafe.Add(a, uint32(B+32)))
	cs = *(*int32)(unsafe.Add(a, uint32(B+24)))
	ai = base.B2i32(cs == 0)
	aj = cs
	R = d7
	G = cr
	goto v
w:
	ct = d8
	goto x
y:
	bp = 0
	ea = m.G1
	if ea == 2 {
		goto a5
	}
	ak = aj
	cv = bp
	cw = bp
a6:
	ei = m.G1
	if ei == 2 {
		goto a7
	}
	cx = bp
a8:
	ep = m.G1
	if ep == 0 {
		goto a9
	}
	aE = ak
	br = cv
	bs = cw
ba:
	et = m.G1
	cy = 0
	if base.B2i32(et == cy)|base.B2i32(cx == cy) != 0 {
		goto bb
	}
	cz = aE
bc:
	ew = m.G1
	if ew == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eG = m.G1
	if eG == 1 {
		f = A
		g = B
		h = ai
		i = V
		j = aj
		k = W
		l = X
		n = R
		o = Y
		p = Z
		q = aa
		r = ab
		s = 0
		goto a
	}
	H = cA
	goto z
a5:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 12
	ee = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(bq)))
	eg = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	ak = ef
	cv = eh
	cw = eg
	goto a6
be:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = 0
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = aE
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = br
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 12
	cA = 0
	goto m
a7:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	cx = eo
	goto a8
a9:
	eq = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	er = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	es = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	aE = es
	br = er
	bs = eq
	goto ba
bb:
	m.StepsLeft = b - 1
	eu = Fn7540(m, bs, br, aE)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		goto be
	}
	cz = eu
	goto bc
bd:
	cA = cz
	goto m
A:
	eI = *(*int32)(unsafe.Add(a, uint32(A+20)))
	al = base.B2i32(eI == 0)
	goto B
C:
	cB = eJ
	goto D
E:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(c == 1) != 0 {
		goto bf
	}
	am = W
bg:
	eN = m.G1
	if eN == 0 {
		goto bh
	}
	cE = al
bi:
	cF = cE
	cG = am
	goto F
bf:
	m.StepsLeft = b - 1
	eL = Fn6959(m, H)
	a = m.M
	b = m.StepsLeft
	cC = 1
	eM = m.G1
	if eM == cC {
		f = A
		g = B
		h = al
		i = V
		j = H
		k = W
		l = X
		n = R
		o = Y
		p = Z
		q = aa
		r = ab
		s = cC
		goto a
	}
	am = eL
	goto bg
bh:
	cD = base.B2i32(am != 2)
	if am != 2 {
		bv = cD
		aG = am
		goto H
	}
	cE = cD
	goto bi
G:
	aF = A + 8
	bu = *(*int32)(unsafe.Add(a, uint32(aF)))
	cH = base.B2i32(bu != 2)
	if bu != 2 {
		bG = A
		bH = B
		aO = bu
		bI = cH
		bJ = aF
		bK = R
		goto N
	}
	cI = A + 12
	*(*int32)(unsafe.Add(a, uint32(cI))) = B
	*(*int32)(unsafe.Add(a, uint32(aF))) = H
	ad = A
	bL = B
	bM = cI
	bN = cH
	bO = H
	bP = aF
	aP = R
	goto j
I:
	eQ = *(*int32)(unsafe.Add(a, uint32(A)))
	eR = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = aG
	aH = eR >> 15
	aI = G + 32
	aJ = eQ
	goto J
K:
	ac = 0
	eT = m.G1
	if eT == 2 {
		goto bj
	}
	an = aJ
	aK = aH
	bw = 16996600
	ao = aI
	cJ = ac
	cK = ac
	cL = ac
	cM = ac
	cN = ac
bk:
	e7 = m.G1
	if e7 == 2 {
		goto bl
	}
	aL = ac
bm:
	fe = m.G1
	if fe == 0 {
		goto bn
	}
	bz = cJ
	bA = cK
	aM = cL
	bB = cM
	bC = cN
bo:
	fi = m.G1
	cQ = 0
	if base.B2i32(fi == cQ)|base.B2i32(aL == cQ) != 0 {
		goto bp
	}
	N = ao
bq:
	fl = m.G1
	if fl == 0 {
		goto br
	}
	aN = aK
bs:
	fn = m.G1
	if fn == 0 {
		goto bt
	}
bu:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(aL == 1) != 0 {
		goto bv
	}
d:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(aL == 2) != 0 {
		goto bw
	}
bx:
	fs = m.G1
	if fs == 0 {
		goto e
	}
by:
	ft = m.G1
	if ft == 0 {
		goto bz
	}
e:
	fv = m.G1
	if fv == 0 {
		goto bA
	}
n:
	fF = m.G1
	if fF == 1 {
		f = aH
		g = aI
		h = bv
		i = V
		j = H
		k = aG
		l = X
		n = aJ
		o = Y
		p = Z
		q = aa
		r = ab
		s = 2
		goto a
	}
	goto L
bj:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 36
	eX = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(I)))
	eZ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	e2 = *(*int32)(unsafe.Add(a, uint32(I)+20))
	e3 = *(*int32)(unsafe.Add(a, uint32(I)+24))
	e4 = *(*int32)(unsafe.Add(a, uint32(I)+28))
	e5 = *(*int32)(unsafe.Add(a, uint32(I)+32))
	e6 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = eY
	aK = e6
	bw = eZ
	ao = e0
	cJ = e1
	cK = e2
	cL = e3
	cM = e4
	cN = e5
	goto bk
f:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = bF
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(J))) = an
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = bA
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = bB
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = bC
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 36
	goto n
bl:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	aL = fd
	goto bm
bn:
	ff = m.G0
	bx = ff - 16
	m.G0 = bx
	cO = an + 8
	fg = *(*int32)(unsafe.Add(a, uint32(cO)))
	by = *(*int32)(unsafe.Add(a, uint32(fg)))
	m.StepsLeft = b - 1
	fh = Fn5661(m, an)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = ao
	if by != 6 {
		goto bB
	}
	cP = 0
bC:
	bz = by
	bA = bx
	aM = cO
	bB = cP
	bC = fh
	goto bo
bB:
	cP = by
	goto bC
bp:
	cR = 0
	m.StepsLeft = b - 1
	fj = Fn3986(m, bB, bC, aK, -1, cR, bw, ao)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		bD = aK
		bE = ao
		bF = cR
		goto f
	}
	N = fj
	goto bq
br:
	switch bz {
	case 0:
		goto by
	default:
		goto e
	case 2:
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = N
	aN = base.B2i32(N == 0)
	goto bs
bt:
	if aN != 0 {
		goto d
	}
	if N&3 != 0 {
		goto d
	}
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn4461(m, an, N)
	a = m.M
	b = m.StepsLeft
	cS = 1
	fp = m.G1
	if fp == cS {
		bD = aN
		bE = N
		bF = cS
		goto f
	}
	goto d
bw:
	m.StepsLeft = b - 1
	Fn4155(m, N)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		bD = aN
		bE = N
		bF = 2
		goto f
	}
	goto bx
bz:
	fu = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = 6
	goto e
bA:
	m.G0 = bA + 16
	goto n
M:
	aD = 0
	goto b
O:
	m.StepsLeft = b - 1
	fI = Fn7627(m, aO, H)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		f = bG
		g = bH
		h = aO
		i = bI
		j = H
		k = bJ
		l = X
		n = bK
		o = Y
		p = Z
		q = aa
		r = ab
		s = 3
		goto a
	}
	cT = fI
	goto P
Q:
	aQ = bM
	goto R
S:
	if aQ != 0 {
		dE = aQ
		goto a1
	}
	d = ad + 16
	v = ad + 4
	w = ad + 12
	goto T
V:
	cW = *(*int32)(unsafe.Add(a, uint32(D+24)))
	fN = *(*int32)(unsafe.Add(a, uint32(cW)))
	ap = int32(uint32(fN)>>8)&127 - 63
	ae = cW
	goto W
X:
	switch ap {
	case 0:
	case 1:
		av = x
		a3 = y
		ce = ap
		a4 = S
		aw = ae
		a5 = O
		a6 = D
		goto av
	default:
		F = x
		ag = y
		dk = ap
		dl = S
		U = ae
		dm = O
		ah = D
		goto az
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ae+24)))
	aR = fP
	goto Y
Z:
	bQ = 0
	fR = m.G1
	if fR == 2 {
		goto bD
	}
	aq = aR
	cX = bQ
	cY = bQ
bE:
	fZ = m.G1
	if fZ == 2 {
		goto bF
	}
	cZ = bQ
bG:
	f6 = m.G1
	if f6 == 0 {
		goto bH
	}
	aS = aq
	bS = cX
	bT = cY
bI:
	ga = m.G1
	c0 = 0
	if base.B2i32(ga == c0)|base.B2i32(cZ == c0) != 0 {
		goto bJ
	}
	c1 = aS
bK:
	gd = m.G1
	if gd == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gn = m.G1
	if gn == 1 {
		f = x
		g = y
		h = aR
		i = S
		j = ae
		k = d
		l = O
		n = D
		o = C
		p = v
		q = w
		r = z
		s = 4
		goto a
	}
	E = c2
	goto aa
bD:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 12
	fV = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(bR)))
	fX = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	aq = fW
	cX = fY
	cY = fX
	goto bE
bM:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = 0
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aS
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = bS
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 12
	c2 = 0
	goto o
bF:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	cZ = f5
	goto bG
bH:
	f7 = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	f8 = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	aS = f9
	bS = f8
	bT = f7
	goto bI
bJ:
	m.StepsLeft = b - 1
	gb = Fn7540(m, bT, bS, aS)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		goto bM
	}
	c1 = gb
	goto bK
bL:
	c2 = c1
	goto o
ab:
	gq = *(*int32)(unsafe.Add(a, uint32(x+20)))
	ar = base.B2i32(gq == 0)
	goto ac
ad:
	c3 = gr
	goto ae
af:
	m.StepsLeft = b - 1
	gt = Fn6959(m, E)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		f = x
		g = y
		h = ar
		i = S
		j = E
		k = d
		l = O
		n = D
		o = C
		p = v
		q = w
		r = z
		s = 5
		goto a
	}
	T = gt
	goto ag
ah:
	bV = base.B2i32(T == 2)
	if T == 2 {
		bW = T
		bX = bV
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		c5 = T
		c6 = bV
		c7 = O
		c8 = c4
		goto am
	}
	aV = T
	b2 = bV
	b3 = O
	aW = c4
	aX = -1
	goto ap
ai:
	aT = x + 8
	bY = *(*int32)(unsafe.Add(a, uint32(aT)))
	bZ = base.B2i32(bY != 2)
	if bZ != 0 {
		b0 = aT
		as = bY
		aU = bZ
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = y
	*(*int32)(unsafe.Add(a, uint32(aT))) = E
	bg = x
	bh = y
	bi = aT
	bj = bY
	bk = E
	bl = bZ
	bm = D
	bn = C
	bo = z
	goto c
ak:
	m.StepsLeft = b - 1
	gy = Fn7627(m, as, E)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		f = x
		g = y
		h = b0
		i = as
		j = E
		k = d
		l = aU
		n = D
		o = C
		p = v
		q = w
		r = z
		s = 6
		goto a
	}
	b1 = gy
	goto al
an:
	c9 = x
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aV
	aY = G + 16
	goto ar
as:
	af = 0
	gF = m.G1
	if gF == 2 {
		goto bN
	}
	at = aW
	aZ = aX
	b4 = 16996600
	au = aY
	da = af
	db = af
	dc = af
	dd = af
	de = af
bO:
	gT = m.G1
	if gT == 2 {
		goto bP
	}
	a0 = af
bQ:
	g0 = m.G1
	if g0 == 0 {
		goto bR
	}
	b7 = da
	b8 = db
	a1 = dc
	b9 = dd
	ca = de
bS:
	g4 = m.G1
	dh = 0
	if base.B2i32(g4 == dh)|base.B2i32(a0 == dh) != 0 {
		goto bT
	}
	P = au
bU:
	g7 = m.G1
	if g7 == 0 {
		goto bV
	}
	a2 = aZ
bW:
	g9 = m.G1
	if g9 == 0 {
		goto bX
	}
bY:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(a0 == 1) != 0 {
		goto bZ
	}
g:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(a0 == 2) != 0 {
		goto b0
	}
b1:
	he = m.G1
	if he == 0 {
		goto h
	}
b2:
	hf = m.G1
	if hf == 0 {
		goto b3
	}
h:
	hh = m.G1
	if hh == 0 {
		goto b4
	}
p:
	hr = m.G1
	if hr == 1 {
		f = aX
		g = aY
		h = aV
		i = b2
		j = E
		k = d
		l = b3
		n = aW
		o = C
		p = v
		q = w
		r = z
		s = 7
		goto a
	}
	goto at
bN:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 36
	gJ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(K)))
	gL = *(*int32)(unsafe.Add(a, uint32(K)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(K)+12))
	gN = *(*int32)(unsafe.Add(a, uint32(K)+16))
	gO = *(*int32)(unsafe.Add(a, uint32(K)+20))
	gP = *(*int32)(unsafe.Add(a, uint32(K)+24))
	gQ = *(*int32)(unsafe.Add(a, uint32(K)+28))
	gR = *(*int32)(unsafe.Add(a, uint32(K)+32))
	gS = *(*int32)(unsafe.Add(a, uint32(K)+4))
	at = gK
	aZ = gS
	b4 = gL
	au = gM
	da = gN
	db = gO
	dc = gP
	dd = gQ
	de = gR
	goto bO
i:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = cd
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(L))) = at
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = b7
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = b8
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = a1
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = b9
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = ca
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 36
	goto p
bP:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	a0 = gZ
	goto bQ
bR:
	g1 = m.G0
	b5 = g1 - 16
	m.G0 = b5
	df = at + 8
	g2 = *(*int32)(unsafe.Add(a, uint32(df)))
	b6 = *(*int32)(unsafe.Add(a, uint32(g2)))
	m.StepsLeft = b - 1
	g3 = Fn5661(m, at)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = au
	if b6 != 6 {
		goto b5
	}
	dg = 0
b6:
	b7 = b6
	b8 = b5
	a1 = df
	b9 = dg
	ca = g3
	goto bS
b5:
	dg = b6
	goto b6
bT:
	di = 0
	m.StepsLeft = b - 1
	g5 = Fn3986(m, b9, ca, aZ, -1, di, b4, au)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		cb = aZ
		cc = au
		cd = di
		goto i
	}
	P = g5
	goto bU
bV:
	switch b7 {
	case 0:
		goto b2
	default:
		goto h
	case 2:
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = P
	a2 = base.B2i32(P == 0)
	goto bW
bX:
	if a2 != 0 {
		goto g
	}
	if P&3 != 0 {
		goto g
	}
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn4461(m, at, P)
	a = m.M
	b = m.StepsLeft
	dj = 1
	hb = m.G1
	if hb == dj {
		cb = a2
		cc = P
		cd = dj
		goto i
	}
	goto g
b0:
	m.StepsLeft = b - 1
	Fn4155(m, P)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		cb = a2
		cc = P
		cd = 2
		goto i
	}
	goto b1
b3:
	hg = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = 6
	goto h
b4:
	m.G0 = b8 + 16
	goto p
au:
	aD = 0
	goto b
aw:
	m.StepsLeft = b - 1
	hu = Fn5535(m, av, aw)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		f = av
		g = a3
		h = ce
		i = a4
		j = aw
		k = d
		l = a5
		n = a6
		o = C
		p = v
		q = w
		r = z
		s = 8
		goto a
	}
	a7 = hu
	goto ax
ay:
	if a7 != 0 {
		bg = av
		bh = a3
		bi = a7
		bj = a4
		bk = aw
		bl = a5
		bm = a6
		bn = C
		bo = z
		goto c
	}
	aD = 0
	goto b
aA:
	dn = F + 8
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	ax = dn
	ay = do
	az = base.B2i32(do == 2)
	goto aB
aC:
	if az != 0 {
		dw = ax
		dx = ay
		dy = az
		ck = C
		cl = z
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = 2
	hz = *(*int32)(unsafe.Add(a, uint32(F)))
	aA = hz
	goto aD
aE:
	m.StepsLeft = b - 1
	hB = Fn7520(m, ay)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		f = F
		g = ag
		h = ax
		i = ay
		j = U
		k = d
		l = az
		n = ah
		o = aA
		p = v
		q = w
		r = z
		s = 9
		goto a
	}
	Q = hB
	goto aF
aG:
	cf = *(*int32)(unsafe.Add(a, uint32(w)))
	if cf != 0 {
		goto b7
	}
	dp = -1
b8:
	hF = *(*int32)(unsafe.Add(a, uint32(v)))
	hG = *(*int32)(unsafe.Add(a, uint32(cf+20)))
	*(*int32)(unsafe.Add(a, uint32(G))) = Q
	a8 = hG
	a9 = dp
	aB = hF
	goto aH
b7:
	hE = *(*int32)(unsafe.Add(a, uint32(cf)))
	dp = hE >> 15
	goto b8
aI:
	dq = 1
	m.StepsLeft = b - 1
	hI = Fn5411(m, aA, a9, a8, 7, dq, G)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == dq {
		f = F
		g = ag
		h = Q
		i = a8
		j = U
		k = d
		l = a9
		n = ah
		o = aA
		p = v
		q = w
		r = aB
		s = 10
		goto a
	}
	aC = hI
	goto aJ
aK:
	cg = aB + 12
	dr = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(aC+8))) = dr
	*(*int32)(unsafe.Add(a, uint32(cg))) = aC
	ds = dr + 4
	*(*int32)(unsafe.Add(a, uint32(ds))) = aC
	ba = base.B2i32(Q == 0)
	ch = ds
	ci = cg
	goto aL
aM:
	if ba != 0 {
		cj = ba
		goto l
	}
	dt = Q & 3
	if dt != 0 {
		cj = dt
		goto l
	}
	hM = *(*int32)(unsafe.Add(a, uint32(F)))
	bb = hM
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn4461(m, bb, Q)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		f = F
		g = ag
		h = Q
		i = bb
		j = U
		k = d
		l = ch
		n = ah
		o = ci
		p = v
		q = w
		r = aB
		s = 11
		goto a
	}
	goto aP
aQ:
	hQ = *(*int32)(unsafe.Add(a, uint32(d)))
	du = hQ + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = du
	dv = du
	goto aR
aT:
	hS = *(*int32)(unsafe.Add(a, uint32(F)))
	hT = *(*int32)(unsafe.Add(a, uint32(v)))
	bc = 0
	bd = hS
	be = hT
	goto aU
aV:
	m.StepsLeft = b - 1
	hV = Fn5415(m, bd, be, U, 0)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		f = F
		g = ag
		h = bc
		i = bd
		j = U
		k = d
		l = be
		n = ah
		o = ck
		p = v
		q = w
		r = cl
		s = 12
		goto a
	}
	bf = hV
	goto aW
aX:
	hY = base.B2i32(bf == 0)
	if bf == 0 {
		aD = bc
		goto b
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(d)))
	dz = hZ + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = dz
	dA = dz
	dB = hY
	goto aY
aZ:
	cm = bm + 32
	dC = *(*int32)(unsafe.Add(a, uint32(cm)))
	if dC != 0 {
		x = bg
		y = bh
		cU = cm
		S = bj
		cV = bk
		O = bl
		D = dC
		C = bn
		z = bo
		goto U
	}
	dD = cm
	goto a0
a2:
	dF = dE
	goto a3
a4:
	m.G0 = G + 48
	m.StepsLeft = b
	return aD
}
func Fn5537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bx, by, bz, bA, bB, r, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var e, g, B, c, aS, aT, aU, aV, x, bL, bM, bN, bO, bP, bQ, bR int32
	var f, bS, bT, aW, aX, aY, y, z, A, d, bU, aZ, bV, N, O, P int32
	var Q, bW, a0, a1, bX, bY, C, bZ, a2, a3, ao, b0, b1, ap, a4, a5 int32
	var b2, aq, ar, R, as, at, S, au, b3, av, b4, b5, D, b6, a6, aw int32
	var h, a7, a8, ax, ay, az, b7, a9, b8, T, U, u, b9, ba, ca, cb int32
	var E, cc, aA, bb, cd, ce, cf, v, V, W, X, cg, bc, ch, ci, F int32
	var cj, bd, ck, cl, Y, Z, G, cm, be, cn, co, H, cp, aB, cq, cr int32
	var aC, bf, bg, cs, bh, aa, ab, aD, aE, ac, ct, bi, cu, cv, I, cw int32
	var bj, aF, s, ad, bk, aG, aH, J, cx, cy, ae, cz, cA, cB, aI, cC int32
	var bl, cD, cE, af, ag, ah, ai, cF, bm, bn, cG, cH, K, cI, aJ, aK int32
	var cJ, cK, aL, cL, bo, aj, ak, aM, aN, al, cM, bp, cN, cO, L, cP int32
	var bq, aO, aP, aQ, br, bs, bt, bu, cQ, am, cR, cS, cT, bv, cU, an int32
	var cV, bw, aR, cW, i, j, k, l, n, o, p, q, cX, cY, cZ, c0 int32
	var c1, c2, t, c3, c4, c5 int32
	w = 0
	bx = m.G1
	if bx == 2 {
		goto d
	}
	e = l0
	g = l1
	B = l2
	c = l3
	aS = w
	aT = w
	aU = w
	aV = w
	x = w
e:
	bL = m.G1
	if bL == 2 {
		goto f
	}
	f = w
g:
	bS = m.G1
	if bS == 0 {
		goto h
	}
	y = aS
	z = aT
	A = aU
	d = aV
i:
	bU = m.G1
	if bU == 0 {
		goto j
	}
	N = B
	O = y
	P = z
	Q = A
k:
	bW = m.G1
	a0 = 0
	if base.B2i32(bW == a0)|base.B2i32(f == a0) != 0 {
		goto l
	}
	C = N
m:
	bZ = m.G1
	if bZ == 0 {
		goto n
	}
	ar = g
	R = C
	as = O
	at = P
	S = Q
	au = x
o:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
	D = ar
q:
	b6 = m.G1
	if b6 == 0 {
		goto r
	}
	h = D
	a7 = R
	a8 = as
	ax = at
	ay = S
	az = au
s:
	b7 = m.G1
	if b7 == 0 {
		goto t
	}
	T = a7
	U = a8
	u = ay
u:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
	E = U
w:
	cc = m.G1
	if cc == 0 {
		goto x
	}
	v = T
	V = E
	W = ax
	X = az
y:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
	F = V
A:
	cj = m.G1
	if cj == 0 {
		goto B
	}
	Y = F
	Z = W
	G = X
C:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
	H = Y
E:
	cp = m.G1
	if cp == 0 {
		goto F
	}
	aa = h
	ab = v
	aD = H
	aE = Z
	ac = u
G:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
	I = aa
I:
	cw = m.G1
	if cw == 0 {
		goto J
	}
	s = I
	ad = ab
	bk = aD
	aG = aE
	aH = ac
	J = G
K:
	cx = m.G1
	if cx == 0 {
		goto L
	}
	ae = bk
M:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 6) != 0 {
		goto N
	}
	aI = ad
O:
	cC = m.G1
	if cC == 0 {
		goto P
	}
	af = aI
	ag = ae
	ah = aG
	ai = aH
Q:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(f == 7) != 0 {
		goto R
	}
	K = af
S:
	cI = m.G1
	if cI == 0 {
		goto T
	}
	aj = s
	ak = K
	aM = ag
	aN = ah
	al = ai
U:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(f == 8) != 0 {
		goto V
	}
	L = aj
W:
	cP = m.G1
	if cP == 0 {
		goto X
	}
	aP = L
	aQ = ak
	br = aM
	bs = aN
	bt = al
	bu = J
Y:
	cQ = m.G1
	if cQ != 0 {
		goto Z
	}
	am = 0
aa:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(f == 9) != 0 {
		goto ab
	}
	bv = e
ac:
	cU = m.G1
	if bv|cU == 0 {
		aR = am
		goto c
	}
	an = am
b:
	cV = m.G1
	if cV != 0 {
		goto ad
	}
	bw = 1
ae:
	aR = bw
c:
	cW = m.G1
	if cW == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 36
	bB = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	bD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(r)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(r)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = bC
	g = bK
	B = bD
	c = bE
	aS = bF
	aT = bG
	aU = bH
	aV = bI
	x = bJ
	goto e
a:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = q
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = p
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 36
	m.StepsLeft = b
	return 0
f:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	f = bR
	goto g
h:
	bT = m.G0
	aW = bT - 112
	m.G0 = aW
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	aY = int32(uint32(aX)>>8) & 127
	y = aY
	z = aY - 88
	A = aX
	d = aW
	goto i
j:
	switch z {
	case 0:
		s = g
		ad = B
		bk = y
		aG = z
		aH = A
		J = x
		goto K
	case 1:
		h = g
		a7 = B
		a8 = y
		ax = z
		ay = A
		az = x
		goto s
	default:
	}
	if y != 52 {
		aP = g
		aQ = B
		br = y
		bs = z
		bt = A
		bu = x
		goto Y
	}
	aZ = g + 20
	bV = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 6
	N = bV
	O = aZ
	P = d + 16
	Q = A >> 15
	goto k
l:
	a1 = 1
	m.StepsLeft = b - 1
	bX = Fn5411(m, e, Q, N, 7, a1, P)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == a1 {
		i = g
		j = N
		k = c
		l = O
		n = P
		o = Q
		p = x
		q = 0
		goto a
	}
	C = bX
	goto m
n:
	a2 = C + 8
	a3 = c + 12
	ao = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ao
	*(*int32)(unsafe.Add(a, uint32(a3))) = C
	*(*int32)(unsafe.Add(a, uint32(ao+4))) = C
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	b1 = *(*int32)(unsafe.Add(a, uint32(O)))
	ap = *(*int32)(unsafe.Add(a, uint32(g+24)))
	a4 = 0
	a5 = base.B2i32(ap&1 == a4)
	if a5 == a4 {
		goto ag
	}
	m.StepsLeft = b - 1
	b2 = Fn7939(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = b2
ah:
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	ar = aq
	R = b0 >> 15
	as = a5
	at = ao
	S = b1
	au = a2
	goto o
ag:
	aq = ap<<8 | 14
	goto ah
p:
	av = 1
	m.StepsLeft = b - 1
	b4 = Fn5411(m, e, R, S, 37, av, d)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == av {
		i = ar
		j = R
		k = c
		l = as
		n = at
		o = S
		p = au
		q = av
		goto a
	}
	D = b4
	goto q
r:
	a6 = c + 12
	aw = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(D+8))) = aw
	*(*int32)(unsafe.Add(a, uint32(a6))) = D
	*(*int32)(unsafe.Add(a, uint32(aw+4))) = D
	an = aw
	goto b
t:
	a9 = h + 20
	b8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	T = ay >> 15
	U = b8
	u = a9
	goto u
v:
	ba = 0
	m.StepsLeft = b - 1
	ca = Fn5408(m, e, T, U, 9, ba, ba)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		i = h
		j = T
		k = c
		l = U
		n = ax
		o = u
		p = az
		q = 2
		goto a
	}
	E = ca
	goto w
x:
	aA = c + 12
	bb = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(E+8))) = bb
	*(*int32)(unsafe.Add(a, uint32(aA))) = E
	*(*int32)(unsafe.Add(a, uint32(bb+4))) = E
	cd = *(*int32)(unsafe.Add(a, uint32(u)))
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	cf = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cf
	v = aA
	V = cd
	W = ce >> 15
	X = d - -64
	goto y
z:
	bc = 1
	m.StepsLeft = b - 1
	ch = Fn5411(m, e, W, V, 7, bc, X)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == bc {
		i = h
		j = v
		k = c
		l = V
		n = W
		o = u
		p = X
		q = 3
		goto a
	}
	F = ch
	goto A
B:
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = bd
	*(*int32)(unsafe.Add(a, uint32(v))) = F
	*(*int32)(unsafe.Add(a, uint32(bd+4))) = F
	ck = *(*int32)(unsafe.Add(a, uint32(u)))
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 6
	Y = ck
	Z = cl >> 15
	G = d + 48
	goto C
D:
	be = 1
	m.StepsLeft = b - 1
	cn = Fn5411(m, e, Z, Y, 7, be, G)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == be {
		i = h
		j = v
		k = c
		l = Y
		n = Z
		o = u
		p = G
		q = 4
		goto a
	}
	H = cn
	goto E
F:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = aB
	*(*int32)(unsafe.Add(a, uint32(v))) = H
	*(*int32)(unsafe.Add(a, uint32(aB+4))) = H
	cq = *(*int32)(unsafe.Add(a, uint32(h)))
	cr = *(*int32)(unsafe.Add(a, uint32(u)))
	aC = *(*int32)(unsafe.Add(a, uint32(h+24)))
	bf = 0
	bg = base.B2i32(aC&1 == bf)
	if bg == bf {
		goto ai
	}
	m.StepsLeft = b - 1
	cs = Fn7939(m, aC)
	a = m.M
	b = m.StepsLeft
	bh = cs
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bh
	aa = d + 32
	ab = cq >> 15
	aD = bg
	aE = aB
	ac = cr
	goto G
ai:
	bh = aC<<8 | 14
	goto aj
H:
	bi = 1
	m.StepsLeft = b - 1
	cu = Fn5411(m, e, ab, ac, 37, bi, aa)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == bi {
		i = aa
		j = ab
		k = c
		l = aD
		n = aE
		o = ac
		p = G
		q = 5
		goto a
	}
	I = cu
	goto I
J:
	bj = c + 12
	aF = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = aF
	*(*int32)(unsafe.Add(a, uint32(bj))) = I
	*(*int32)(unsafe.Add(a, uint32(aF+4))) = I
	an = aF
	goto b
L:
	cy = *(*int32)(unsafe.Add(a, uint32(s+24)))
	ae = cy
	goto M
N:
	m.StepsLeft = b - 1
	cA = Fn5537(m, e, ae, ad, c)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		i = s
		j = ad
		k = c
		l = ae
		n = aG
		o = aH
		p = J
		q = 6
		goto a
	}
	aI = cA
	goto O
P:
	if aI != 0 {
		bl = s + 20
		cD = *(*int32)(unsafe.Add(a, uint32(bl)))
		cE = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(d)+96)) = 0
		af = cD
		ag = cE >> 15
		ah = d + 96
		ai = bl
		goto Q
	}
	aR = 0
	goto c
R:
	bm = 7
	bn = 1
	m.StepsLeft = b - 1
	cG = Fn5411(m, e, ag, af, bm, bn, ah)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == bn {
		i = s
		j = af
		k = c
		l = ag
		n = ah
		o = ai
		p = J
		q = bm
		goto a
	}
	K = cG
	goto S
T:
	aJ = c + 12
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(K+8))) = aK
	*(*int32)(unsafe.Add(a, uint32(aJ))) = K
	*(*int32)(unsafe.Add(a, uint32(aK+4))) = K
	cJ = *(*int32)(unsafe.Add(a, uint32(s)))
	cK = *(*int32)(unsafe.Add(a, uint32(ai)))
	aL = *(*int32)(unsafe.Add(a, uint32(s+28)))
	if aL&1 != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	cL = Fn7939(m, aL)
	a = m.M
	b = m.StepsLeft
	bo = cL
al:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bo
	aj = d + 80
	ak = cJ >> 15
	aM = aJ
	aN = aK
	al = cK
	goto U
ak:
	bo = aL<<8 | 14
	goto al
V:
	bp = 1
	m.StepsLeft = b - 1
	cN = Fn5411(m, e, ak, al, 37, bp, aj)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == bp {
		i = aj
		j = ak
		k = c
		l = aM
		n = aN
		o = al
		p = J
		q = 8
		goto a
	}
	L = cN
	goto W
X:
	bq = c + 12
	aO = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = aO
	*(*int32)(unsafe.Add(a, uint32(bq))) = L
	*(*int32)(unsafe.Add(a, uint32(aO+4))) = L
	an = aO
	goto b
Z:
	am = c
	goto aa
ab:
	m.StepsLeft = b - 1
	cS = Fn5415(m, e, aQ, aP, 0)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		i = aP
		j = aQ
		k = am
		l = br
		n = bs
		o = bt
		p = bu
		q = 9
		goto a
	}
	bv = cS
	goto ac
ad:
	bw = an
	goto ae
af:
	m.G0 = d + 112
	m.StepsLeft = b
	return aR
}
func Fn5645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ci, cj, ck, cl, cm, d, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, k, an, f, c, ao, j, bl, bm, bn, n, V, ap int32
	var W, cA, cB, cC, cD, cE, cF, cG, o, cH, bo, cI, cJ, cK, cL, cM int32
	var cN, x, cO, cP, aq, X, Y, p, bp, cQ, bq, y, br, bs, ar, Z int32
	var as, at, z, aa, q, r, s, cR, bt, cS, cT, i, cU, cV, bu, ab int32
	var bv, A, ac, t, bw, B, bx, C, by, D, bz, E, bA, F, bB, G int32
	var bC, H, bD, au, av, aw, ax, ay, az, aA, cW, bE, cX, cY, cZ, c0 int32
	var c1, bF, c2, c3, aB, bG, c4, c5, c6, c7, c8, c9, da, bH, db, dc int32
	var ad, dd, aC, aD, de, bI, df, dg, dh, di, dj, dk, dl, dm, bJ, dn int32
	var do, dp, bK, dq, dr, aE, aF, aG, aH, ae, aI, ds, bL, dt, du, dv int32
	var dw, dx, bM, dy, dz, aJ, bN, dA, dB, dC, dD, dE, dF, dG, bO, dH int32
	var dI, af, dJ, aK, aL, dK, bP, dL, dM, dN, dO, dP, dQ, dR, dS, bQ int32
	var dT, dU, dV, dW, dX, ag, aM, aN, ah, aO, aP, dY, bR, dZ, d0, d1 int32
	var d2, d3, bS, d4, d5, aQ, bT, d6, d7, d8, d9, ea, eb, ec, bU, ed int32
	var ee, ai, ef, aR, aS, eg, bV, eh, ei, ej, ek, el, em, en, eo, bW int32
	var ep, eq, er, es, et, bX, aT, aU, bY, aV, bZ, eu, b0, ev, ew, ex int32
	var ey, ez, b1, eA, eB, aW, b2, eC, eD, eE, eF, eG, eH, eI, b3, eJ int32
	var eK, aj, eL, aX, aY, eM, b4, eN, eO, eP, eQ, eR, eS, eT, eU, b5 int32
	var eV, eW, eX, eY, eZ, aZ, a0, a1, a2, e0, a3, a4, b6, b7, a5, u int32
	var l, I, J, K, L, N, O, P, Q, e1, e2, e3, e4, e5, e6, e int32
	var e7, e8, e9 int32
	var fa, a6, ak, b8, v, g, fb, b9, fc, fd, a7, fe, a8, ff, a9, fg int64
	var ba, fh, bb, fi, bc, fj, bd, fk, ca, cb, be, bf, bg, bh, bi, cc int64
	var bj, bk, al, R, fl, cd, ce, w, am, fm, S, fn, T, cf, cg, ch int64
	var U int64
	h = 0
	ci = m.G1
	if ci == 2 {
		goto g
	}
	k = l0
	an = l1
	f = l2
	c = l3
	ao = l4
	j = l5
	bl = h
	bm = h
	bn = h
	n = h
	V = h
	ap = h
	W = h
	a6 = 0
h:
	cA = m.G1
	if cA == 2 {
		goto i
	}
	o = h
j:
	cH = m.G1
	if cH == 0 {
		goto k
	}
	X = bl
	Y = bm
	p = bn
	bp = h
l:
	cQ = m.G1
	if cQ == 0 {
		goto m
	}
	z = X
	aa = Y
	q = V
	r = ap
	s = W
	v = a6
n:
	cR = m.G1
	bt = 0
	if base.B2i32(cR == bt)|base.B2i32(o == bt) != 0 {
		goto o
	}
	i = n
p:
	cU = m.G1
	if cU == 0 {
		goto q
	}
	av = z
	aw = aa
	ax = i
	ay = q
	az = r
	aA = s
	be = v
r:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
t:
	dr = m.G1
	if dr == 0 {
		goto u
	}
	aE = av
	aF = aw
	aG = ax
	aH = ay
	ae = az
	aI = aA
	bf = be
v:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(o == 2) != 0 {
		goto w
	}
x:
	dX = m.G1
	if dX == 0 {
		goto y
	}
	ag = aE
	aM = aF
	aN = aG
	ah = aH
	aO = ae
	aP = aI
	bg = bf
z:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(o == 3) != 0 {
		goto A
	}
B:
	et = m.G1
	if et == 0 {
		goto C
	}
	bX = ag
	aT = aM
	aU = aN
	bY = ah
	aV = aO
	bZ = aP
	bh = bg
D:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(o == 4) != 0 {
		goto E
	}
F:
	eZ = m.G1
	if eZ == 0 {
		goto G
	}
	aZ = j
	a0 = aT
	a1 = aU
	a2 = aV
	bi = bh
b:
	e0 = m.G1
	if e0 == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
g:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 60
	cm = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	co = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+48))
	fa = *(*int64)(unsafe.Add(a, uint32(d)+52))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = cn
	an = cz
	f = co
	c = cp
	ao = cq
	j = cr
	bl = cs
	bm = ct
	bn = cu
	n = cw
	V = cv
	ap = cx
	W = cy
	a6 = fa
	goto h
a:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = Q
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = P
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = U
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 60
	m.StepsLeft = b
	return
i:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	o = cG
	goto j
k:
	bo = k + 84
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	cJ = cI & 127
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(cJ)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(k+86))))
	if cK&128 == 0 {
		goto J
	}
	cM = *(*int32)(unsafe.Add(a, uint32(k+80)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+24)))
	x = cN
K:
	cO = base.I32_div_s(x+8, int32(9))
	cP = base.B2i32(x < 54)
	if x < 54 {
		goto L
	}
	aq = 6
M:
	X = x
	Y = cP
	p = aq
	bp = base.B2i32(536870912 <= uint32(aq))
	goto l
J:
	cL = *(*int32)(unsafe.Add(a, uint32(k+88)))
	x = cL & 8191
	goto K
L:
	aq = cO
	goto M
m:
	if bp != 0 {
		av = X
		aw = Y
		ax = n
		ay = V
		az = ap
		aA = W
		be = a6
		goto r
	}
	bq = base.I32_div_s(X+457, int32(512))
	if Y != 0 {
		goto N
	}
	y = bq
O:
	ak = base.I64_extend_i32_u(y)
	b8 = ak * 80
	br = base.I32_wrap_i64(int64(uint64(b8) >> 32))
	if br != 0 {
		aE = bq
		aF = br
		aG = n
		aH = V
		ae = y
		aI = W
		bf = ak
		goto v
	}
	bs = 3
	ar = c << (uint(bs) % 32)
	Z = (ar + j + 15) & -8
	as = base.I32_wrap_i64(b8) + p<<(uint(bs)%32)
	at = Z + as
	if uint32(at) < uint32(Z) {
		ag = Z
		aM = at
		aN = n
		ah = as
		aO = y
		aP = ar
		bg = ak
		goto z
	}
	z = Z
	aa = at
	q = as
	r = y
	s = ar
	v = ak
	goto n
N:
	y = 0
	goto O
o:
	m.StepsLeft = b - 1
	cS = Fn4586(m, aa)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		J = z
		K = aa
		L = n
		N = q
		O = r
		P = s
		U = v
		Q = 0
		goto a
	}
	i = cS
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i+4))) = j
	cV = base.B2i32(536870912 <= uint32(c))
	if 536870912 <= uint32(c) {
		bX = z
		aT = cV
		aU = i
		bY = q
		aV = r
		bZ = s
		bh = v
		goto D
	}
	bu = i + 8
	if c == 0 {
		goto c
	}
	if s == 0 {
		goto c
	}
	base.MemoryCopy(m, bu, an, s)
c:
	if j == 0 {
		goto d
	}
	if j == 0 {
		goto d
	}
	base.MemoryCopy(m, bu+c<<3, ao, j)
d:
	ab = z + i
	bv = 0
	if q != 0 {
		goto P
	}
Q:
	if p == 0 {
		aZ = bv
		a0 = ab
		a1 = i
		a2 = r
		bi = v
		goto b
	}
	A = bv
	ac = ab
	g = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A < c {
		goto S
	}
	t = A
T:
	b9 = base.I64_extend_i32_s(t)
	fc = *(*int64)(unsafe.Add(a, uint32(ac)))
	if c <= t {
		goto U
	}
	fd = int64(*(*uint32)(unsafe.Add(a, uint32(f+t<<2))))
	bw = t + base.B2i32(fd == g+1)
	B = bw
	a7 = base.I64_extend_i32_s(bw)
V:
	if c <= B {
		goto W
	}
	fe = int64(*(*uint32)(unsafe.Add(a, uint32(f+B<<2))))
	bx = B + base.B2i32(fe == g+2)
	C = bx
	a8 = base.I64_extend_i32_s(bx)
X:
	if c <= C {
		goto Y
	}
	ff = int64(*(*uint32)(unsafe.Add(a, uint32(f+C<<2))))
	by = C + base.B2i32(ff == g+3)
	D = by
	a9 = base.I64_extend_i32_s(by)
Z:
	if D < c {
		goto aa
	}
	E = D
	ba = a9
ab:
	if E < c {
		goto ac
	}
	F = E
	bb = ba
ad:
	if F < c {
		goto ae
	}
	G = F
	bc = bb
af:
	if c <= G {
		goto ag
	}
	fj = int64(*(*uint32)(unsafe.Add(a, uint32(f+G<<2))))
	bC = G + base.B2i32(fj == g+7)
	H = bC
	bd = base.I64_extend_i32_u(bC)
ah:
	if H < c {
		goto ai
	}
	au = H
	ca = bd
aj:
	*(*int64)(unsafe.Add(a, uint32(ac))) = b9 | (fc | a7<<7 | a8<<14 | a9<<21 | ba<<28 | bb<<35 | bc<<42 | bd<<49 | ca<<56)
	cb = g + 9
	if base.I64_extend_i32_u(p)*9 != cb {
		A = au
		ac = ac + 8
		g = cb
		goto R
	}
	aZ = au
	a0 = ab
	a1 = i
	a2 = r
	bi = v
	goto b
P:
	base.MemoryFill(m, ab, int32(0), q)
	goto Q
S:
	fb = int64(*(*uint32)(unsafe.Add(a, uint32(f+A<<2))))
	t = A + base.B2i32(g == fb)
	goto T
U:
	B = t
	a7 = b9
	goto V
W:
	C = B
	a8 = a7
	goto X
Y:
	D = C
	a9 = a8
	goto Z
aa:
	fg = int64(*(*uint32)(unsafe.Add(a, uint32(f+D<<2))))
	bz = D + base.B2i32(fg == g+4)
	E = bz
	ba = base.I64_extend_i32_s(bz)
	goto ab
ac:
	fh = int64(*(*uint32)(unsafe.Add(a, uint32(f+E<<2))))
	bA = E + base.B2i32(fh == g+5)
	F = bA
	bb = base.I64_extend_i32_u(bA)
	goto ad
ae:
	fi = int64(*(*uint32)(unsafe.Add(a, uint32(f+F<<2))))
	bB = F + base.B2i32(fi == g+6)
	G = bB
	bc = base.I64_extend_i32_u(bB)
	goto af
ag:
	H = G
	bd = bc
	goto ah
ai:
	fk = int64(*(*uint32)(unsafe.Add(a, uint32(f+H<<2))))
	bD = H + base.B2i32(fk == g+8)
	au = bD
	ca = base.I64_extend_i32_u(bD)
	goto aj
s:
	bE = 0
	cX = m.G1
	if cX == 2 {
		goto ak
	}
	aB = p
	bG = bE
al:
	c4 = m.G1
	if c4 == 2 {
		goto am
	}
	bH = bE
an:
	db = m.G1
	if db == 0 {
		goto ao
	}
	aC = aB
	aD = bG
ap:
	de = m.G1
	bI = 0
	if base.B2i32(de == bI)|base.B2i32(bH == bI) != 0 {
		goto aq
	}
ar:
	dg = m.G1
	if dg == 0 {
		goto as
	}
at:
	bK = 1
	dq = m.G1
	if dq == bK {
		J = av
		K = aw
		L = ax
		N = ay
		O = az
		P = aA
		U = be
		Q = bK
		goto a
	}
	goto t
ak:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 8
	c1 = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(bF)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	aB = c2
	bG = c3
	goto al
au:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aC
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = aD
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 8
	goto at
am:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	bH = da
	goto an
ao:
	dc = m.G0
	ad = dc - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad))) = aB
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 8
	dd = *(*int32)(unsafe.Add(a, _consts[4]))
	aC = dd
	aD = ad
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn3987(m, aC, 16958565, aD)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		goto au
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bL = 0
	dt = m.G1
	if dt == 2 {
		goto av
	}
	aJ = ae
	bN = bL
aw:
	dA = m.G1
	if dA == 2 {
		goto ax
	}
	bO = bL
ay:
	dH = m.G1
	if dH == 0 {
		goto az
	}
	aK = aJ
	aL = bN
aA:
	dK = m.G1
	bP = 0
	if base.B2i32(dK == bP)|base.B2i32(bO == bP) != 0 {
		goto aB
	}
aC:
	dM = m.G1
	if dM == 0 {
		goto aD
	}
aE:
	dW = m.G1
	if dW == 1 {
		J = aE
		K = aF
		L = aG
		N = aH
		O = ae
		P = aI
		U = bf
		Q = 2
		goto a
	}
	goto x
av:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 8
	dx = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(bM)))
	dz = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	aJ = dy
	bN = dz
	goto aw
aF:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = 0
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aK
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = aL
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 8
	goto aE
ax:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	bO = dG
	goto ay
az:
	dI = m.G0
	af = dI - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af))) = aJ
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 80
	dJ = *(*int32)(unsafe.Add(a, _consts[4]))
	aK = dJ
	aL = af
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn3987(m, aK, 16958565, aL)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		goto aF
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bR = 0
	dZ = m.G1
	if dZ == 2 {
		goto aG
	}
	aQ = ag
	bT = bR
aH:
	d6 = m.G1
	if d6 == 2 {
		goto aI
	}
	bU = bR
aJ:
	ed = m.G1
	if ed == 0 {
		goto aK
	}
	aR = aQ
	aS = bT
aL:
	eg = m.G1
	bV = 0
	if base.B2i32(eg == bV)|base.B2i32(bU == bV) != 0 {
		goto aM
	}
aN:
	ei = m.G1
	if ei == 0 {
		goto aO
	}
aP:
	es = m.G1
	if es == 1 {
		J = ag
		K = aM
		L = aN
		N = ah
		O = aO
		P = aP
		U = bg
		Q = 3
		goto a
	}
	goto B
aG:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 8
	d3 = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bS)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	aQ = d4
	bT = d5
	goto aH
aQ:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aR
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = aS
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 8
	goto aP
aI:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	bU = ec
	goto aJ
aK:
	ee = m.G0
	ai = ee - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai))) = aQ
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ah
	ef = *(*int32)(unsafe.Add(a, _consts[4]))
	aR = ef
	aS = ai
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn3987(m, aR, 16958521, aS)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		goto aQ
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	b0 = 0
	ev = m.G1
	if ev == 2 {
		goto aR
	}
	aW = 8
	b2 = b0
aS:
	eC = m.G1
	if eC == 2 {
		goto aT
	}
	b3 = b0
aU:
	eJ = m.G1
	if eJ == 0 {
		goto aV
	}
	aX = aW
	aY = b2
aW:
	eM = m.G1
	b4 = 0
	if base.B2i32(eM == b4)|base.B2i32(b3 == b4) != 0 {
		goto aX
	}
aY:
	eO = m.G1
	if eO == 0 {
		goto aZ
	}
a0:
	eY = m.G1
	if eY == 1 {
		J = bX
		K = aT
		L = aU
		N = bY
		O = aV
		P = bZ
		U = bh
		Q = 4
		goto a
	}
	goto F
aR:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 8
	ez = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(b1)))
	eB = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	aW = eA
	b2 = eB
	goto aS
a1:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = 0
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aX
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = aY
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 8
	goto a0
aT:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	b3 = eI
	goto aU
aV:
	eK = m.G0
	aj = eK - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj))) = aW
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = c
	eL = *(*int32)(unsafe.Add(a, _consts[4]))
	aX = eL
	aY = aj
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn3987(m, aX, 16958565, aY)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		goto a1
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if 0 < a2 {
		goto a2
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(k+60))) = a1
	goto I
a2:
	cc = 0
	a3 = aZ
	bj = cc
	bk = cc
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = a0 + 48 + base.I32_wrap_i64(bj)*80
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3
	b6 = a4 + 8
	b7 = a3
	a5 = 0
	al = bk
	R = 0
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R != 0 {
		goto a6
	}
a7:
	ce = 0
	u = b7
	w = ce
	am = ce
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c <= u {
		l = u
		S = am
		goto e
	}
	fm = int64(*(*uint32)(unsafe.Add(a, uint32(f+u<<2))))
	if fm != w+al+54 {
		l = u
		S = am
		goto e
	}
	l = u + 1
	S = am | int64(1)<<(uint(w)%64)
e:
	if c <= l {
		I = l
		T = S
		goto f
	}
	fn = int64(*(*uint32)(unsafe.Add(a, uint32(f+l<<2))))
	if fn != w+al+55 {
		I = l
		T = S
		goto f
	}
	I = l + 1
	T = S | int64(2)<<(uint(w)%64)
f:
	cf = w + 2
	if cf != 64 {
		u = I
		w = cf
		am = T
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(a4+16+base.I32_wrap_i64(R)<<3))) = T
	cg = R + 1
	if cg != 8 {
		b7 = I
		a5 = a5 + base.I32_wrap_i64(base.I64_popcnt(T))
		al = al - -64
		R = cg
		goto a5
	}
	ch = bj + 1
	if bi != ch {
		a3 = I
		bj = ch
		bk = bk + 512
		goto a4
	}
	goto a3
a6:
	fl = *(*int64)(unsafe.Add(a, uint32(b6)))
	cd = 9
	*(*int64)(unsafe.Add(a, uint32(b6))) = fl | base.I64_extend_i32_s(a5)<<(uint(R*cd-cd)%64)
	goto a7
}
func Fn5769(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, de, df, dg, dh, di, z, dj, dk, dl, dm, dn, do, dp, dq, q int32
	var d, r, aD, by, aE, bz, x, dr, ds, dt, du, dv, dw, dx, e, dy int32
	var bA, bB, aF, s, dz, bC, bD, dA, dB, dC, dD, dE, dF, dG, A, dH int32
	var dI, dJ, dK, dL, dM, dN, bE, dO, bF, dP, dQ, dR, bG, dS, dT, bH int32
	var bI, dU, dV, dW, dX, dY, dZ, bJ, d0, d1, d2, d3, d4, bK, d5, t int32
	var d6, y, aG, d7, d8, R, d9, aH, ea, eb, ec, ed, ee, S, ef, eg int32
	var eh, ei, aI, T, bL, bM, ej, ek, el, em, en, eo, ep, bN, eq, er int32
	var aJ, bO, aK, aL, es, bP, bQ, et, eu, bR, ev, ew, ex, ey, ez, eA int32
	var eB, U, eC, eD, eE, bS, bT, eF, V, eG, eH, W, eI, aM, eJ, eK int32
	var eL, eM, eN, X, eO, eP, eQ, eR, aN, Y, bU, bV, eS, eT, eU, eV int32
	var eW, eX, eY, bW, eZ, e0, aO, bX, aP, aQ, e1, bY, bZ, e2, e3, b0 int32
	var e4, e5, e6, e7, e8, e9, fa, Z, fb, fc, fd, b1, fe, aa, ff, fg int32
	var ab, fh, aR, fi, fj, fk, fl, fm, ac, fn, fo, fp, fq, ad, aS, aT int32
	var aU, fr, fs, ft, fu, fv, fw, fx, fy, b2, b3, fz, fA, b4, fB, fC int32
	var fD, fE, fF, fG, fH, ae, fI, fJ, fK, b5, fL, b6, fM, b7, af, fN int32
	var ag, fO, fP, fQ, fR, fS, G, fT, fU, fV, fW, fX, aV, aW, ah, b8 int32
	var b9, fY, fZ, f0, f1, f2, f3, f4, ca, f5, f6, aX, cb, f7, f8, f9 int32
	var aY, aZ, ga, cc, gb, gc, cd, gd, ge, gf, gg, gh, gi, gj, H, gk int32
	var gl, gm, ce, gn, I, gp, cf, gq, cg, gr, J, ch, c, a0, f, a1 int32
	var gs, ci, gt, gu, gv, gw, gx, cj, gy, gz, ai, a2, gA, gB, gC, gD int32
	var gE, gF, gG, gH, ck, gI, gJ, cl, gK, gL, gM, gN, gO, gP, gQ, cm int32
	var gR, gS, gT, cn, gU, co, gV, cp, gW, a3, p, gX, cq, gY, gZ, g0 int32
	var g1, g2, cr, g3, g4, a4, a5, g5, g6, g7, g8, g9, ha, hb, hc, cs int32
	var hd, he, hf, hg, hh, hi, hj, hk, ct, hl, hm, hn, ho, hp, cu, hq int32
	var cv, hr, hs, aj, ht, cw, hu, hv, hw, hx, hy, cx, hz, hA, a6, a7 int32
	var hB, hC, hD, hE, hF, hG, hH, hI, cy, hJ, hK, hL, hM, hN, hO, hP int32
	var hQ, cz, hR, hS, hT, hU, hV, cA, hW, cB, cC, hX, a8, cD, a9, ak int32
	var K, hY, cE, ba, hZ, h0, h1, bb, h2, cF, h3, cG, cH, L, cI, h4 int32
	var cJ, v, h5, h6, h7, E, h8, h9, ia, w, ib, ic, cK, cL, cM, cN int32
	var id, bc, ie, al, ig, cO, am, bd, ih, an, ii, ij, ik, il, im, N int32
	var in, io, ip, iq, ir, O, F, cP, cQ, be, is, it, iu, iv, iw, ix int32
	var iy, ao, iz, iA, cR, iB, iC, bf, B, iD, ap, iE, cS, iF, iG, aq int32
	var iH, iI, ar, iJ, iK, cT, iL, bg, iM, iN, iO, bh, bi, bj, iP, cU int32
	var iQ, iR, iS, bk, bl, bm, bn, bo, iT, iU, iV, iW, iX, iY, P, iZ int32
	var i0, i1, i2, bp, Q, i3, cV, cW, cX, as, i4, i5, i6, at, i7, bq int32
	var i8, i9, br, ja, jb, cY, jc, jd, je, jf, jg, jh, ji, cZ, jj, jk int32
	var jl, jm, c0, jn, jo, jp, jq, au, av, aw, ax, ay, az, aA, jr, c1 int32
	var js, jt, ju, jv, jw, jx, jy, c2, jz, jA, jB, jC, jD, jE, jF, c3 int32
	var jG, jH, bs, jI, c4, c5, jJ, jK, jL, jM, jN, jO, jP, c6, jQ, jR int32
	var jS, jT, jU, jV, jW, u, bt, aB, aC, bu, bv, bw, jX, c7, jY, c8 int32
	var jZ, c9, da, j0, j1, db, j2, j3, j4, bx, j5, j6, j7, g, h, i int32
	var j, k, l, n, o, j8, j9, ka, kb, kc, kd, C, ke, kf, kg int32
	var dc, dd int64
	_, _, _ = hd, hJ, iQ
	D = 0
	de = m.G1
	if de == 2 {
		goto t
	}
	q = l0
	d = l1
	r = l2
	aD = D
	by = D
	aE = D
	bz = D
	x = D
u:
	dr = m.G1
	if dr == 2 {
		goto v
	}
	e = D
w:
	dy = m.G1
	if dy == 0 {
		goto x
	}
	aF = by
	s = bz
y:
	dz = m.G1
	bC = 0
	if base.B2i32(dz == bC)|base.B2i32(e == bC) != 0 {
		goto z
	}
	t = aE
A:
	d6 = m.G1
	if d6 == 0 {
		goto B
	}
	y = aD
	aG = aF
C:
	d7 = m.G1
	if d7 == 0 {
		goto D
	}
	R = aG
E:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(e == 1) != 0 {
		goto F
	}
	V = R
G:
	eG = m.G1
	if eG == 0 {
		goto H
	}
	W = V
I:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(e == 2) != 0 {
		goto J
	}
	aa = W
K:
	ff = m.G1
	if ff == 0 {
		goto L
	}
	ab = aa
M:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(e == 3) != 0 {
		goto N
	}
	b6 = ab
O:
	fM = m.G1
	if fM != 0 {
		goto P
	}
	b7 = q
Q:
	af = b7
R:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
	I = y
T:
	gp = m.G1
	if gp == 0 {
		goto U
	}
	c = q
	a0 = I
	f = af
	a1 = x
V:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(e == 5) != 0 {
		goto W
	}
	co = a0
X:
	gV = m.G1
	if gV == 0 {
		goto Y
	}
	a3 = co
	p = a1
Z:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(e == 6) != 0 {
		goto aa
	}
ab:
	hp = m.G1
	if hp == 0 {
		goto ac
	}
	cv = a3
ad:
	hr = m.G1
	if hr == 0 {
		goto ae
	}
	aj = cv
af:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(e == 7) != 0 {
		goto ag
	}
ah:
	hV = m.G1
	if hV == 0 {
		goto ai
	}
	cB = aj
aj:
	cC = cB
ak:
	hX = m.G1
	if hX == 0 {
		goto al
	}
	a9 = r
	ak = cC
	K = t
am:
	hY = m.G1
	if hY == 0 {
		goto an
	}
	ba = a9
ao:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(e == 8) != 0 {
		goto ap
	}
	bb = ba
aq:
	h2 = m.G1
	if h2 == 0 {
		L = bb
		cI = K
		goto ar
	}
	cF = bb
as:
	h3 = m.G1
	if h3 == 0 {
		goto at
	}
	cH = K
au:
	L = cF
	cI = cH
ar:
	h4 = m.G1
	if h4 == 0 {
		goto av
	}
	v = cI
aw:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(e == 9) != 0 {
		goto ax
	}
	E = ak
ay:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(e == 10) != 0 {
		goto az
	}
	w = L
aA:
	ib = m.G1
	if ib == 0 {
		goto aB
	}
	al = E
aC:
	ig = m.G1
	if ig == 0 {
		goto aD
	}
	am = w
	bd = al
aE:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(e == 11) != 0 {
		goto aF
	}
aG:
	bp = am
	Q = bd
c:
	i3 = m.G1
	if i3 == 0 {
		goto aH
	}
	as = bp
aI:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(e == 12) != 0 {
		goto aJ
	}
	at = d
aK:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(e == 13) != 0 {
		goto aL
	}
	br = at
aM:
	ja = m.G1
	if ja == 0 {
		goto aN
	}
	au = c
	av = br
	aw = as
	ax = Q
	ay = f
	az = v
	aA = p
d:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(e == 14) != 0 {
		goto aO
	}
aP:
	jW = m.G1
	if jW == 0 {
		goto aQ
	}
	u = au
	bt = av
	aB = aw
	aC = ax
	bu = ay
	bv = az
	bw = aA
e:
	jX = m.G1
	if jX == 0 {
		goto aR
	}
	bx = u
aS:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(e == 15) != 0 {
		goto aT
	}
aU:
	j7 = m.G1
	if j7 == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 32
	di = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(z)))
	dk = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(z)+20))
	do = *(*int32)(unsafe.Add(a, uint32(z)+24))
	dp = *(*int32)(unsafe.Add(a, uint32(z)+28))
	dq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	q = dj
	d = dq
	r = dk
	aD = dm
	by = dl
	aE = dn
	bz = do
	x = dp
	goto u
a:
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = o
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 4
	kd = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = n
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 32
	m.StepsLeft = b
	return 0
v:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	e = dx
	goto w
x:
	bA = m.G0
	bB = bA - 48
	m.G0 = bB
	aF = bA
	s = bB
	goto y
z:
	bD = 0
	dA = m.G1
	if dA == 2 {
		goto aW
	}
	A = q
aX:
	dH = m.G1
	if dH == 2 {
		goto aY
	}
	bE = bD
aZ:
	dO = m.G1
	if dO != 0 {
		goto a0
	}
	bF = base.B2i32(A == 0)
a1:
	dP = m.G1
	if dP == 0 {
		goto a2
	}
a3:
	dR = m.G1
	bG = 0
	if base.B2i32(dR == bG)|base.B2i32(bE == bG) != 0 {
		goto a4
	}
	bH = A
a5:
	bI = bH
a6:
	dU = m.G1
	if dU == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d5 = m.G1
	if d5 == 1 {
		g = q
		h = d
		i = r
		j = aD
		k = aF
		l = aE
		n = x
		o = 0
		goto a
	}
	t = bK
	goto A
aW:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	A = dG
	goto aX
a8:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bJ = 4
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + bJ
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = A
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + bJ
	bK = 0
	goto f
aY:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bE = dN
	goto aZ
a0:
	bF = bD
	goto a1
a2:
	if bF != 0 {
		goto g
	}
	if A&3 != 0 {
		goto g
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if dQ&31 == 5 {
		bI = A
		goto a6
	}
g:
	goto a3
a4:
	m.StepsLeft = b - 1
	dS = Fn6090(m, A, 5, 16860564, 3377)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto a8
	}
	bH = dS
	goto a5
a7:
	bK = bI
	goto f
B:
	y = base.B2i32(t != 2)
	aG = t
	goto C
D:
	if y != 0 {
		af = aG
		goto R
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[57]))
	R = d8
	goto E
F:
	aH = 0
	ea = m.G1
	if ea == 2 {
		goto a9
	}
	aI = q
	T = R
	bL = aH
	bM = aH
ba:
	ej = m.G1
	if ej == 2 {
		goto bb
	}
	bN = aH
bc:
	eq = m.G1
	if eq == 0 {
		goto bd
	}
	aK = bL
	aL = bM
be:
	es = m.G1
	bP = 0
	if base.B2i32(es == bP)|base.B2i32(bN == bP) != 0 {
		goto bf
	}
	bR = T
bg:
	ev = m.G1
	if ev == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bT = 1
	eF = m.G1
	if eF == bT {
		g = q
		h = d
		i = r
		j = y
		k = R
		l = t
		n = x
		o = bT
		goto a
	}
	V = bS
	goto G
a9:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 16
	ee = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(S)))
	eg = *(*int32)(unsafe.Add(a, uint32(S)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(S)+12))
	aI = ef
	T = eg
	bL = ei
	bM = eh
	goto ba
bi:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = bQ
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aI
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aK
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 16
	bS = 0
	goto h
bb:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bN = ep
	goto bc
bd:
	er = m.G0
	aJ = er - 16
	m.G0 = aJ
	bO = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bO
	aK = bO
	aL = aJ
	goto be
bf:
	bQ = 0
	m.StepsLeft = b - 1
	et = Fn8629(m, aK, aI, T, bQ)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		goto bi
	}
	bR = et
	goto bg
bh:
	m.G0 = aL + 16
	bS = bR
	goto h
H:
	if V == 0 {
		au = q
		av = d
		aw = r
		ax = y
		ay = V
		az = t
		aA = x
		goto d
	}
	eH = *(*int32)(unsafe.Add(a, _consts[58]))
	W = eH
	goto I
J:
	aM = 0
	eJ = m.G1
	if eJ == 2 {
		goto bj
	}
	aN = q
	Y = W
	bU = aM
	bV = aM
bk:
	eS = m.G1
	if eS == 2 {
		goto bl
	}
	bW = aM
bm:
	eZ = m.G1
	if eZ == 0 {
		goto bn
	}
	aP = bU
	aQ = bV
bo:
	e1 = m.G1
	bY = 0
	if base.B2i32(e1 == bY)|base.B2i32(bW == bY) != 0 {
		goto bp
	}
	b0 = Y
bq:
	e4 = m.G1
	if e4 == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fe = m.G1
	if fe == 1 {
		g = q
		h = d
		i = r
		j = y
		k = W
		l = t
		n = x
		o = 2
		goto a
	}
	aa = b1
	goto K
bj:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 16
	eN = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(X)))
	eP = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(X)+12))
	aN = eO
	Y = eP
	bU = eR
	bV = eQ
	goto bk
bs:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = bZ
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aN
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aP
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 16
	b1 = 0
	goto i
bl:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	bW = eY
	goto bm
bn:
	e0 = m.G0
	aO = e0 - 16
	m.G0 = aO
	bX = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bX
	aP = bX
	aQ = aO
	goto bo
bp:
	bZ = 0
	m.StepsLeft = b - 1
	e2 = Fn8629(m, aP, aN, Y, bZ)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		goto bs
	}
	b0 = e2
	goto bq
br:
	m.G0 = aQ + 16
	b1 = b0
	goto i
L:
	if aa == 0 {
		au = q
		av = d
		aw = r
		ax = y
		ay = aa
		az = t
		aA = x
		goto d
	}
	fg = *(*int32)(unsafe.Add(a, _consts[59]))
	ab = fg
	goto M
N:
	aR = 0
	fi = m.G1
	if fi == 2 {
		goto bt
	}
	ad = q
	aS = ab
	aT = aR
	aU = aR
bu:
	fr = m.G1
	fs = m.G1
	if fs == 2 {
		goto bv
	}
	b2 = aR
bw:
	if base.B2i32(fr == 0)|base.B2i32(b2 == 0) != 0 {
		goto bx
	}
	b4 = ad
by:
	fB = m.G1
	if fB == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fL = m.G1
	if fL == 1 {
		g = q
		h = d
		i = r
		j = y
		k = ab
		l = t
		n = x
		o = 3
		goto a
	}
	b6 = b5
	goto O
bt:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 16
	fm = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(ac)))
	fo = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = fn
	aS = fo
	aT = fp
	aU = fq
	goto bu
bA:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = b3
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aU
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 16
	b5 = 0
	goto j
bv:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	b2 = fy
	goto bw
bx:
	b3 = 0
	m.StepsLeft = b - 1
	fz = Fn8631(m, ad, aS, aT, aU, 10, b3)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		goto bA
	}
	b4 = fz
	goto by
bz:
	b5 = b4
	goto j
P:
	b7 = b6
	goto Q
S:
	ag = 0
	fO = m.G1
	if fO == 2 {
		goto bB
	}
	aV = ag
	aW = 132
	ah = 17975008
	b8 = ag
	b9 = ag
bC:
	fY = m.G1
	if fY == 2 {
		goto bD
	}
	ca = ag
bE:
	f5 = m.G1
	if f5 == 0 {
		goto bF
	}
	aY = b8
	aZ = b9
bG:
	ga = m.G1
	cc = 0
	if base.B2i32(ga == cc)|base.B2i32(ca == cc) != 0 {
		goto bH
	}
	cd = ah
bI:
	gd = m.G1
	if gd == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gn = m.G1
	if gn == 1 {
		g = q
		h = d
		i = r
		j = y
		k = af
		l = t
		n = x
		o = 4
		goto a
	}
	I = ce
	goto T
bB:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 20
	fS = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(G)))
	fU = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(G)+16))
	aV = fT
	aW = fU
	ah = fV
	b8 = fX
	b9 = fW
	goto bC
bK:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = 0
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aY
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 20
	ce = 0
	goto k
bD:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	ca = f4
	goto bE
bF:
	f6 = m.G0
	aX = f6 - 16
	m.G0 = aX
	cb = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = cb
	f7 = *(*int32)(unsafe.Add(a, uint32(cb+28)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7+12)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8+328)))
	aY = f9
	aZ = aX
	goto bG
bH:
	m.StepsLeft = b - 1
	gb = Fn4468(m, aY, aV, aW, ah)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		goto bK
	}
	cd = gb
	goto bI
bJ:
	m.G0 = aZ + 16
	ce = cd
	goto k
U:
	cf = I + 20
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(I+16))))
	cg = gq & 1
	if cg == 0 {
		goto bL
	}
	J = cf
bM:
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = I
	ch = J + 20
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = af
	c = J
	a0 = ch
	f = J + 24
	a1 = cg
	goto V
bL:
	gr = *(*int32)(unsafe.Add(a, uint32(cf)))
	J = gr
	goto bM
W:
	ci = 0
	gt = m.G1
	if gt == 2 {
		goto bN
	}
	ai = f
	a2 = ci
bO:
	gA = m.G1
	gB = m.G1
	if gB == 2 {
		goto bP
	}
	ck = ci
bQ:
	if base.B2i32(gA == 0)|base.B2i32(ck == 0) != 0 {
		goto bR
	}
	cl = ai
bS:
	gK = m.G1
	if gK == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gU = m.G1
	if gU == 1 {
		g = c
		h = d
		i = r
		j = a0
		k = f
		l = t
		n = a1
		o = 5
		goto a
	}
	co = cn
	goto X
bN:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 8
	gx = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(cj)))
	gz = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	ai = gy
	a2 = gz
	goto bO
bU:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = 0
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = ai
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = a2
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 8
	cn = 0
	goto l
bP:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 4
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	ck = gH
	goto bQ
bR:
	m.StepsLeft = b - 1
	gI = Fn7444(m, ai, 18081520, a2)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		goto bU
	}
	cl = gI
	goto bS
bT:
	cn = cl
	goto l
Y:
	cp = c + 124
	gW = 1
	*(*uint8)(unsafe.Add(a, uint32(cp))) = uint8(gW)
	a3 = cp
	p = c + 48
	goto Z
aa:
	cq = 0
	gY = m.G1
	if gY == 2 {
		goto bV
	}
	a4 = p
	a5 = cq
bW:
	g5 = m.G1
	g6 = m.G1
	if g6 == 2 {
		goto bX
	}
	cs = cq
bY:
	if base.B2i32(g5 == 0)|base.B2i32(cs == 0) != 0 {
		goto bZ
	}
m:
	ho = m.G1
	if ho == 1 {
		g = c
		h = d
		i = r
		j = a3
		k = f
		l = t
		n = p
		o = 6
		goto a
	}
	goto ab
bV:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 8
	g2 = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(g2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(cr)))
	g4 = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	a4 = g3
	a5 = g4
	goto bW
b0:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = 0
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = a4
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = a5
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 8
	goto m
bX:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 4
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	cs = hc
	goto bY
bZ:
	m.StepsLeft = b - 1
	hd = Fn7444(m, a4, 17967376, a5)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		goto b0
	}
	goto m
ac:
	cu = c + 125
	hq = 1
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(hq)
	cv = cu
	goto ad
ae:
	if r == 0 {
		goto b1
	}
b2:
	aj = c + 72
	goto af
b1:
	hs = base.B2i32(d&-3 == 0)
	if d&-3 == 0 {
		cC = hs
		goto ak
	}
	goto b2
ag:
	cw = 0
	hu = m.G1
	if hu == 2 {
		goto b3
	}
	a6 = aj
	a7 = cw
b4:
	hB = m.G1
	hC = m.G1
	if hC == 2 {
		goto b5
	}
	cy = cw
b6:
	if base.B2i32(hB == 0)|base.B2i32(cy == 0) != 0 {
		goto b7
	}
n:
	hU = m.G1
	if hU == 1 {
		g = c
		h = d
		i = r
		j = aj
		k = f
		l = t
		n = p
		o = 7
		goto a
	}
	goto ah
b3:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 8
	hy = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(hy)))
	hz = *(*int32)(unsafe.Add(a, uint32(cx)))
	hA = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	a6 = hz
	a7 = hA
	goto b4
b8:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = 0
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = a6
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = a7
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 8
	goto n
b5:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 4
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	cy = hI
	goto b6
b7:
	m.StepsLeft = b - 1
	hJ = Fn7444(m, a6, 17967376, a7)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		goto b8
	}
	goto n
ai:
	cA = c + 126
	hW = 1
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(hW)
	cB = cA
	goto aj
al:
	*(*uint8)(unsafe.Add(a, uint32(c+128))) = uint8(r)
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = a8
	cD = c + 96
	*(*int32)(unsafe.Add(a, uint32(cD))) = a8
	a9 = a8
	ak = cD
	K = base.B2i32(t != 2)
	goto am
an:
	if K != 0 {
		cF = a9
		goto as
	}
	cE = c + 8
	*(*int32)(unsafe.Add(a, uint32(cE))) = 1024
	ba = cE
	goto ao
ap:
	m.StepsLeft = b - 1
	h0 = Fn4586(m, 1024)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		g = c
		h = d
		i = ba
		j = ak
		k = f
		l = K
		n = p
		o = 8
		goto a
	}
	bb = h0
	goto aq
at:
	cG = c + 8
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = cG
	goto au
av:
	cJ = c + 4
	*(*int32)(unsafe.Add(a, uint32(cJ))) = L
	v = cJ
	goto aw
ax:
	m.StepsLeft = b - 1
	h6 = Fn5767(m, c)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		g = c
		h = d
		i = L
		j = ak
		k = f
		l = v
		n = p
		o = 9
		goto a
	}
	E = h6
	goto ay
az:
	m.StepsLeft = b - 1
	h9 = Fn5767(m, c)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		g = c
		h = d
		i = L
		j = E
		k = f
		l = v
		n = p
		o = 10
		goto a
	}
	w = h9
	goto aA
aB:
	if E != 4 {
		u = c
		bt = d
		aB = w
		aC = E
		bu = f
		bv = v
		bw = p
		goto e
	}
	if 9 <= uint32(w) {
		u = c
		bt = d
		aB = w
		aC = E
		bu = f
		bv = v
		bw = p
		goto e
	}
	ic = m.G0
	cK = *(*int32)(unsafe.Add(a, _consts[60]))
	if cK != 0 {
		bc = cK
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ic-16)+12)) = cL
	cM = 0
	cN = *(*int32)(unsafe.Add(a, uint32(cL+28)))
	if cN == cM {
		bc = cM
		goto o
	}
	id = *(*int32)(unsafe.Add(a, uint32(cN+12)))
	bc = id
o:
	ie = *(*int32)(unsafe.Add(a, uint32(bc+312)))
	al = base.B2i32(ie&-3 == 0)
	goto aC
aD:
	if al != 0 {
		bp = w
		Q = al
		goto c
	}
	cO = base.B2i32(w == 8)
	if w == 8 {
		bp = w
		Q = cO
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 4
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = 34359738372
	am = s + 16
	bd = cO
	goto aE
aF:
	an = 0
	ii = m.G1
	if ii == 2 {
		goto b9
	}
	O = 16845667
	F = am
	cP = an
	cQ = an
	be = an
ca:
	is = m.G1
	if is == 2 {
		goto cb
	}
	ao = an
cc:
	iz = m.G1
	if iz == 0 {
		goto cd
	}
	bf = cP
	B = cQ
ce:
	iD = m.G1
	if iD == 0 {
		goto cf
	}
	ap = bf
cg:
	iE = m.G1
	cS = 0
	if base.B2i32(iE == cS)|base.B2i32(ao == cS) != 0 {
		goto ch
	}
	aq = ap
ci:
	iH = m.G1
	if iH == 0 {
		goto cj
	}
	ar = be
ck:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(ao == 1) != 0 {
		goto cl
	}
	bg = F
cm:
	iM = m.G1
	if iM == 0 {
		goto cn
	}
	bh = O
	bi = bg
	bj = aq
co:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(ao == 2) != 0 {
		goto cp
	}
p:
	iS = m.G1
	if iS == 0 {
		goto cq
	}
q:
	i2 = m.G1
	if i2 == 1 {
		g = c
		h = d
		i = am
		j = bd
		k = f
		l = v
		n = p
		o = 11
		goto a
	}
	goto aG
b9:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 20
	im = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(im)))
	in = *(*int32)(unsafe.Add(a, uint32(N)))
	io = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(N)+12))
	iq = *(*int32)(unsafe.Add(a, uint32(N)+16))
	ir = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = in
	F = ir
	cP = io
	cQ = ip
	be = iq
	goto ca
b:
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = bo
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 4
	iY = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bk
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = bn
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 20
	goto q
cb:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 4
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	ao = iy
	goto cc
cd:
	iA = m.G0
	cR = iA - 16
	m.G0 = cR
	m.StepsLeft = b - 1
	iB = Fn8722(m)
	a = m.M
	b = m.StepsLeft
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	bf = base.B2i32(iC == 2)
	B = cR
	goto ce
cf:
	if bf != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = F
	ap = B + 8
	goto cg
ch:
	m.StepsLeft = b - 1
	iF = Fn8824(m, ap)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		bk = O
		bl = F
		bm = ap
		bn = be
		bo = 0
		goto b
	}
	aq = iF
	goto ci
cj:
	iI = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ar = iI
	goto ck
cl:
	m.StepsLeft = b - 1
	iK = Fn3994(m, 0, aq, ar, O, F)
	a = m.M
	b = m.StepsLeft
	cT = 1
	iL = m.G1
	if iL == cT {
		bk = O
		bl = F
		bm = aq
		bn = ar
		bo = cT
		goto b
	}
	bg = iK
	goto cm
cn:
	iN = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bg
	iO = *(*int32)(unsafe.Add(a, _consts[62]))
	bh = iN
	bi = iO
	bj = B + 12
	goto co
cp:
	cU = 1
	m.StepsLeft = b - 1
	iQ = Fn8706(m, bh, bi, cU, bj)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == cU {
		bk = bh
		bl = bi
		bm = bj
		bn = ar
		bo = 2
		goto b
	}
	goto p
cq:
	m.G0 = B + 16
	goto q
aH:
	cV = base.B2i32(d == 2)
	if cV == 0 {
		goto cr
	}
	cX = cV
cs:
	as = cX
	goto aI
cr:
	cW = c + 96
	*(*int32)(unsafe.Add(a, uint32(cW))) = d
	cX = cW
	goto cs
aJ:
	m.StepsLeft = b - 1
	i5 = Fn5767(m, c)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		g = c
		h = d
		i = as
		j = Q
		k = f
		l = v
		n = p
		o = 12
		goto a
	}
	at = i5
	goto aK
aL:
	bq = 0
	m.StepsLeft = b - 1
	i8 = Fn5774(m, c, bq, bq, bq, 2, at)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		g = c
		h = at
		i = as
		j = Q
		k = f
		l = v
		n = p
		o = 13
		goto a
	}
	br = i8
	goto aM
aN:
	jb = *(*int32)(unsafe.Add(a, uint32(c+4)))
	m.StepsLeft = b - 1
	Fn4609(m, jb)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 0
	dc = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = dc
	*(*int64)(unsafe.Add(a, uint32(v))) = dc
	cY = c + 124
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	if jc != 1 {
		goto r
	}
	jd = *(*int32)(unsafe.Add(a, uint32(f+20)))
	je = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if !(5 <= uint32(je)) {
	}
	m.StepsLeft = b - 1
	Fn4609(m, jd)
	a = m.M
	b = m.StepsLeft
	jf = 0
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(jf)
	jg = *(*int32)(unsafe.Add(a, uint32(p+20)))
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if !(5 <= uint32(jh)) {
	}
	m.StepsLeft = b - 1
	Fn4609(m, jg)
	a = m.M
	b = m.StepsLeft
	ji = 0
	*(*uint8)(unsafe.Add(a, uint32(c+125))) = uint8(ji)
	cZ = c + 126
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if jj == 1 {
		goto ct
	}
cu:
	c0 = c + 127
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if jn != 1 {
		goto r
	}
	jo = *(*int32)(unsafe.Add(a, uint32(c+120)))
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(c+100))))
	if !(5 <= uint32(jp)) {
	}
	m.StepsLeft = b - 1
	Fn4609(m, jo)
	a = m.M
	b = m.StepsLeft
	jq = 0
	*(*uint8)(unsafe.Add(a, uint32(c0))) = uint8(jq)
r:
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = s + 44
	m.G0 = s + 48
	m.StepsLeft = b
	return br
ct:
	jk = *(*int32)(unsafe.Add(a, uint32(c+92)))
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(c+72))))
	if !(5 <= uint32(jl)) {
	}
	m.StepsLeft = b - 1
	Fn4609(m, jk)
	a = m.M
	b = m.StepsLeft
	jm = 0
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(jm)
	goto cu
aO:
	c1 = 0
	js = m.G1
	if js == 2 {
		goto cv
	}
	c2 = c1
cw:
	jz = m.G1
	if jz == 2 {
		goto cx
	}
	c3 = c1
cy:
	jG = m.G1
	if jG == 0 {
		goto cz
	}
	bs = c2
cA:
	jI = m.G1
	c4 = 0
	if base.B2i32(jI == c4)|base.B2i32(c3 == c4) != 0 {
		goto cB
	}
cC:
	jK = m.G1
	if jK == 0 {
		goto cD
	}
cE:
	jV = m.G1
	if jV == 1 {
		g = au
		h = av
		i = aw
		j = ax
		k = ay
		l = az
		n = aA
		o = 14
		goto a
	}
	goto aP
cv:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 4
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	c2 = jy
	goto cw
cF:
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = c5
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	c6 = 4
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + c6
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = bs
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + c6
	goto cE
cx:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 4
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	c3 = jF
	goto cy
cz:
	jH = *(*int32)(unsafe.Add(a, _consts[5]))
	bs = jH
	goto cA
cB:
	c5 = 0
	m.StepsLeft = b - 1
	Fn3987(m, bs, 16902623, c5)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		goto cF
	}
	goto cC
cD:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	c7 = u + 4
	jY = *(*int32)(unsafe.Add(a, uint32(c7)))
	m.StepsLeft = b - 1
	Fn4609(m, jY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u+20))) = 0
	dd = 0
	*(*int64)(unsafe.Add(a, uint32(u+12))) = dd
	*(*int64)(unsafe.Add(a, uint32(c7))) = dd
	c8 = u + 124
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if jZ != 1 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn7454(m, u+24)
	a = m.M
	b = m.StepsLeft
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(c9)
	m.StepsLeft = b - 1
	Fn7454(m, u+48)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(u+125))) = uint8(c9)
	da = u + 126
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if j0 == 1 {
		goto cG
	}
cH:
	db = u + 127
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	if j2 != 1 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn7454(m, u+100)
	a = m.M
	b = m.StepsLeft
	j3 = 0
	*(*uint8)(unsafe.Add(a, uint32(db))) = uint8(j3)
s:
	*(*int64)(unsafe.Add(a, uint32(s))) = 34359738372
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aB
	j4 = *(*int32)(unsafe.Add(a, _consts[5]))
	bx = j4
	goto aS
cG:
	m.StepsLeft = b - 1
	Fn7454(m, u+72)
	a = m.M
	b = m.StepsLeft
	j1 = 0
	*(*uint8)(unsafe.Add(a, uint32(da))) = uint8(j1)
	goto cH
aT:
	m.StepsLeft = b - 1
	Fn3987(m, bx, 16845574, s)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		g = bx
		h = bt
		i = aB
		j = aC
		k = bu
		l = bv
		n = bw
		o = 15
		goto a
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, du, dv, dw, dx, dy, v, dz, dA, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, f, s, aJ, aK, aL, bI, bJ, aM, H, aN, W, dK, dL, dM int32
	var dN, dO, dP, dQ, g, dR, bK, bL, aO, t, dS, bM, X, dT, dU, dV int32
	var dW, dX, N, dY, dZ, d0, d1, d2, aP, aQ, Y, bN, bO, d3, d4, d5 int32
	var d6, d7, d8, d9, bP, ea, eb, aR, bQ, ec, ed, ee, aS, aT, ef, bR int32
	var eg, eh, bS, ei, ej, ek, el, em, en, eo, O, ep, eq, er, bT, es int32
	var D, et, bU, eu, bV, ev, Z, bW, c, aU, w, d, ew, bX, ex, ey int32
	var ez, eA, eB, bY, eC, eD, aa, aV, eE, eF, eG, eH, eI, eJ, eK, eL int32
	var bZ, eM, eN, b0, eO, eP, eQ, eR, eS, eT, eU, b1, eV, eW, eX, b2 int32
	var b3, eY, b4, eZ, b5, e0, aW, e, e1, b6, e2, e3, e4, e5, e6, b7 int32
	var e7, e8, aX, aY, e9, fa, fb, fc, fd, fe, ff, fg, b8, fh, fi, fj int32
	var fk, fl, fm, fn, fo, b9, fp, fq, fr, fs, ft, ca, fu, aZ, fv, I int32
	var fw, fx, fy, fz, fA, P, fB, fC, fD, fE, fF, ab, cb, cc, cd, ce int32
	var fG, fH, fI, fJ, fK, fL, fM, ac, fN, fO, cf, cg, ch, a0, fP, fQ int32
	var Q, R, S, ad, fR, ci, ae, fS, cj, fT, fU, T, fV, ck, J, cl int32
	var fW, cm, af, fX, fY, cn, fZ, K, f0, a1, f1, co, f2, f3, a2, f4 int32
	var f5, cp, f6, a3, a4, a5, a6, f7, f8, f9, ga, gb, gc, U, gd, ge int32
	var gf, cq, gg, B, gh, a7, x, gi, gj, ag, gk, a8, gl, gm, gn, gp int32
	var gq, ah, gr, gs, gt, gu, a9, ai, cr, cs, gv, gw, gx, gy, gz, gA int32
	var gB, ct, gC, gD, ba, cu, bb, bc, gE, cv, cw, gF, gG, cx, gH, gI int32
	var gJ, gK, gL, gM, gN, aj, gO, gP, gQ, cy, gR, ak, gS, gT, al, gU int32
	var bd, gV, gW, gX, gY, gZ, am, g0, g1, g2, g3, an, be, bf, bg, g4 int32
	var g5, g6, g7, g8, g9, ha, hb, cz, cA, hc, hd, cB, he, hf, hg, hh int32
	var hi, hj, hk, ao, hl, hm, hn, cC, ho, bh, hp, hq, hr, cD, cE, C int32
	var u, hs, ht, ap, hu, cF, hv, hw, cG, hx, cH, L, aq, hy, cI, cJ int32
	var ar, hz, bi, hA, hB, hC, hD, hE, as, hF, hG, hH, hI, bj, bk, cK int32
	var cL, hJ, hK, hL, hM, hN, hO, hP, cM, hQ, hR, at, hS, au, bl, bm int32
	var hT, cN, cO, hU, hV, cP, hW, hX, hY, hZ, h0, h1, h2, av, h3, h4 int32
	var h5, cQ, h6, bn, h7, h8, h9, cR, bo, aw, ia, ib, ic, ax, y, id int32
	var cS, ie, ig, cT, ih, cU, cV, E, F, G, ii, ij, ik, bp, il, im int32
	var in, io, ip, ay, iq, ir, is, it, bq, br, cW, cX, iu, iv, iw, ix int32
	var iy, iz, iA, cY, iB, iC, az, iD, bs, bt, bu, iE, cZ, c0, iF, iG int32
	var iH, iI, iJ, iK, iL, iM, iN, aA, iO, iP, iQ, iR, iS, iT, iU, c1 int32
	var aB, iV, iW, iX, c2, aC, V, iY, iZ, aD, i0, bv, i1, i2, i3, i4 int32
	var i5, aE, i6, i7, i8, i9, bw, bx, c3, c4, ja, jb, jc, jd, je, jf int32
	var jg, c5, jh, ji, aF, jj, aG, by, bz, jk, c6, c7, jl, jm, c8, jn int32
	var jo, jp, jq, jr, js, jt, aH, ju, jv, jw, c9, jx, da, jy, jz, aI int32
	var jA, jB, jC, db, dc, jD, dd, jE, jF, jG, jH, jI, jJ, de, df, jK int32
	var jL, jM, jN, dg, jO, jP, jQ, jR, dh, jS, jT, jU, jV, bA, bB, bC int32
	var bD, bE, bF, jW, di, jX, jY, jZ, j0, j1, j2, j3, dj, j4, j5, j6 int32
	var j7, j8, j9, ka, dk, kb, kc, bG, kd, dl, dm, ke, kf, kg, kh, ki int32
	var kj, kk, dn, kl, km, kn, ko, kp, kq, kr, do, dp, dq, dr, ds, dt int32
	var ks, kt, bH, ku, kv, kw, h, i, j, k, l, n, o, p, q, r int32
	var kx, ky, kz, kA, kB, kC, z, kD, kE, kF int32
	_, _ = fh, iF
	A = 0
	du = m.G1
	if du == 2 {
		goto o
	}
	f = l0
	s = l1
	aJ = l2
	aK = A
	aL = A
	bI = A
	bJ = A
	aM = A
	H = A
	aN = A
	W = A
p:
	dK = m.G1
	if dK == 2 {
		goto q
	}
	g = A
r:
	dR = m.G1
	if dR == 0 {
		goto s
	}
	aO = bI
	t = bJ
t:
	dS = m.G1
	bM = 0
	if base.B2i32(dS == bM)|base.B2i32(g == bM) != 0 {
		goto u
	}
	D = aK
v:
	et = m.G1
	if et == 0 {
		goto w
	}
	c = aL
	aU = aO
	w = aM
	d = aN
x:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
	b4 = aU
z:
	eZ = m.G1
	if eZ == 0 {
		goto A
	}
	aW = b4
	e = W
B:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
D:
	ft = m.G1
	if ft == 0 {
		goto E
	}
	aZ = aW
F:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	B = D
H:
	gh = m.G1
	if gh == 0 {
		goto I
	}
	a7 = aZ
	x = H
J:
	gi = m.G1
	if gi == 0 {
		goto K
	}
	ag = a7
L:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
	ak = ag
N:
	gS = m.G1
	if gS == 0 {
		goto O
	}
	al = ak
P:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(g == 5) != 0 {
		goto Q
	}
	bh = al
R:
	hp = m.G1
	if hp == 0 {
		goto S
	}
	cD = B
	cE = bh
T:
	C = cD
	u = cE
U:
	hs = m.G1
	if hs == 0 {
		goto V
	}
	ap = s
W:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(g == 6) != 0 {
		goto X
	}
	cG = ap
Y:
	hx = m.G1
	if hx == 0 {
		goto Z
	}
	L = cG
	aq = w
aa:
	hy = m.G1
	if hy == 0 {
		goto ab
	}
	ar = aq
ac:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(g == 7) != 0 {
		goto ad
	}
	bn = L
ae:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(g == 8) != 0 {
		goto af
	}
	cR = bn
ag:
	bo = cR
	aw = ar
c:
	ia = m.G1
	if ia == 0 {
		goto ah
	}
	ax = bo
	y = C
ai:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(g == 9) != 0 {
		goto aj
	}
	cT = ax
ak:
	ih = m.G1
	if ih == 0 {
		goto al
	}
	E = cT
	F = aw
	G = x
am:
	ii = m.G1
	if ii == 0 {
		goto an
	}
ao:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(g == 10) != 0 {
		goto ap
	}
aq:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(g == 11) != 0 {
		goto ar
	}
	c1 = y
as:
	aB = c1
d:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(g == 12) != 0 {
		goto at
	}
au:
	iX = m.G1
	if iX == 0 {
		goto av
	}
	aC = f
	V = aB
aw:
	iY = m.G1
	if iY == 0 {
		goto ax
	}
	aD = aC
ay:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(g == 13) != 0 {
		goto az
	}
	da = aD
aA:
	jy = m.G1
	if jy == 0 {
		goto aB
	}
	aI = da
aC:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(g == 14) != 0 {
		goto aD
	}
	db = aI
aE:
	dc = db
aF:
	jD = m.G1
	if jD == 0 {
		goto aG
	}
	bA = dc
	bB = E
	bC = V
	bD = u
	bE = F
	bF = G
aH:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(g == 15) != 0 {
		goto aI
	}
aJ:
	kr = m.G1
	if kr == 0 {
		goto aK
	}
	do = bA
	dp = bB
	dq = bC
	dr = bD
	ds = bE
	dt = bF
aL:
	ks = m.G1
	if ks == 0 {
		goto aM
	}
	bH = do
aN:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(g == 16) != 0 {
		goto aO
	}
aP:
	kw = m.G1
	if kw == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 44
	dy = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(v)))
	dA = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dE = *(*int32)(unsafe.Add(a, uint32(v)+24))
	dF = *(*int32)(unsafe.Add(a, uint32(v)+28))
	dG = *(*int32)(unsafe.Add(a, uint32(v)+32))
	dH = *(*int32)(unsafe.Add(a, uint32(v)+36))
	dI = *(*int32)(unsafe.Add(a, uint32(v)+40))
	dJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = dz
	s = dJ
	aJ = dA
	aK = dB
	aL = dC
	bI = dD
	bJ = dE
	aM = dF
	H = dG
	aN = dH
	W = dI
	goto p
a:
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = r
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB + 4
	kC = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = q
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF + 44
	m.StepsLeft = b
	return 0
q:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	g = dQ
	goto r
s:
	bK = m.G0
	bL = bK - 16
	m.G0 = bL
	aO = bK
	t = bL
	goto t
u:
	X = 0
	dT = m.G1
	if dT == 2 {
		goto aR
	}
	aP = X
	aQ = 140
	Y = 17974944
	bN = X
	bO = X
aS:
	d3 = m.G1
	if d3 == 2 {
		goto aT
	}
	bP = X
aU:
	ea = m.G1
	if ea == 0 {
		goto aV
	}
	aS = bN
	aT = bO
aW:
	ef = m.G1
	bR = 0
	if base.B2i32(ef == bR)|base.B2i32(bP == bR) != 0 {
		goto aX
	}
	bS = Y
aY:
	ei = m.G1
	if ei == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	es = m.G1
	if es == 1 {
		h = f
		i = s
		j = aK
		k = aL
		l = aO
		n = aM
		o = H
		p = aN
		q = W
		r = 0
		goto a
	}
	D = bT
	goto v
aR:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 20
	dX = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(N)))
	dZ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	aP = dY
	aQ = dZ
	Y = d0
	bN = d2
	bO = d1
	goto aS
a0:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aP
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aS
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 20
	bT = 0
	goto e
aT:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bP = d9
	goto aU
aV:
	eb = m.G0
	aR = eb - 16
	m.G0 = aR
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bQ
	ec = *(*int32)(unsafe.Add(a, uint32(bQ+28)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec+12)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed+328)))
	aS = ee
	aT = aR
	goto aW
aX:
	m.StepsLeft = b - 1
	eg = Fn4468(m, aS, aP, aQ, Y)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		goto a0
	}
	bS = eg
	goto aY
aZ:
	m.G0 = aT + 16
	bT = bS
	goto e
w:
	bU = D + 20
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(D+16))))
	bV = eu & 1
	if bV == 0 {
		goto a1
	}
	Z = bU
a2:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = D
	bW = Z + 4
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	c = Z
	aU = bV
	w = bW
	d = Z + 8
	goto x
a1:
	ev = *(*int32)(unsafe.Add(a, uint32(bU)))
	Z = ev
	goto a2
y:
	bX = 0
	ex = m.G1
	if ex == 2 {
		goto a3
	}
	aa = d
	aV = bX
a4:
	eE = m.G1
	eF = m.G1
	if eF == 2 {
		goto a5
	}
	bZ = bX
a6:
	if base.B2i32(eE == 0)|base.B2i32(bZ == 0) != 0 {
		goto a7
	}
	b0 = aa
a8:
	eO = m.G1
	if eO == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b3 = 1
	eY = m.G1
	if eY == b3 {
		h = f
		i = s
		j = D
		k = c
		l = aU
		n = w
		o = H
		p = d
		q = W
		r = b3
		goto a
	}
	b4 = b2
	goto z
a3:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 8
	eB = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(bY)))
	eD = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	aa = eC
	aV = eD
	goto a4
ba:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = 0
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = aa
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = aV
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 8
	b2 = 0
	goto f
a5:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	bZ = eL
	goto a6
a7:
	m.StepsLeft = b - 1
	eM = Fn7444(m, aa, 18081520, aV)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		goto ba
	}
	b0 = eM
	goto a8
a9:
	b2 = b0
	goto f
A:
	b5 = c + 128
	e0 = 1
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(e0)
	aW = b5
	e = c + 32
	goto B
C:
	b6 = 0
	e2 = m.G1
	if e2 == 2 {
		goto bb
	}
	aX = e
	aY = b6
bc:
	e9 = m.G1
	fa = m.G1
	if fa == 2 {
		goto bd
	}
	b8 = b6
be:
	if base.B2i32(e9 == 0)|base.B2i32(b8 == 0) != 0 {
		goto bf
	}
g:
	fs = m.G1
	if fs == 1 {
		h = f
		i = s
		j = D
		k = c
		l = aW
		n = w
		o = H
		p = d
		q = e
		r = 2
		goto a
	}
	goto D
bb:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 8
	e6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(b7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	aX = e7
	aY = e8
	goto bc
bg:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = 0
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aX
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = aY
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 8
	goto g
bd:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	b8 = fg
	goto be
bf:
	m.StepsLeft = b - 1
	fh = Fn7444(m, aX, 17967376, aY)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		goto bg
	}
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(c+136))) = 0
	ca = c + 129
	fu = 1
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(fu)
	aZ = ca
	goto F
G:
	I = 0
	fw = m.G1
	if fw == 2 {
		goto bh
	}
	ab = I
	cb = I
	cc = I
	cd = I
	ce = I
bi:
	fG = m.G1
	if fG == 2 {
		goto bj
	}
	ac = I
bk:
	fN = m.G1
	if fN == 0 {
		goto bl
	}
	Q = cb
	R = cc
	S = cd
	ad = ce
bm:
	fR = m.G1
	if fR == 0 {
		goto bn
	}
	ae = ab
bo:
	fS = m.G1
	cj = 0
	if base.B2i32(fS == cj)|base.B2i32(ac == cj) != 0 {
		goto bp
	}
	T = Q
bq:
	fV = m.G1
	if fV == 0 {
		goto br
	}
	J = ae
	cl = T
bs:
	fW = m.G1
	if fW == 0 {
		goto bt
	}
	af = cl
bu:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(ac == 1) != 0 {
		goto bv
	}
	K = af
bw:
	f0 = m.G1
	if f0 == 0 {
		goto bx
	}
	a1 = R
by:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(ac == 2) != 0 {
		goto bz
	}
	a2 = J
bA:
	f4 = m.G1
	if f4 == 0 {
		goto bB
	}
bC:
	cp = K
bD:
	f6 = m.G1
	if f6 == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gg = m.G1
	if gg == 1 {
		h = f
		i = s
		j = D
		k = c
		l = aZ
		n = w
		o = H
		p = d
		q = e
		r = 3
		goto a
	}
	B = cq
	goto H
bh:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 20
	fA = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(P)))
	fC = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(P)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ab = fB
	cb = fF
	cc = fC
	cd = fD
	ce = fE
	goto bi
b:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = a6
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(U))) = a3
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = ad
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 20
	cq = 0
	goto h
bj:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	ac = fM
	goto bk
bl:
	fO = m.G0
	cf = fO - 16
	m.G0 = cf
	cg = ab + 17
	ch = 24
	if uint32(ch) < uint32(cg) {
		goto bF
	}
	a0 = ch
bG:
	m.StepsLeft = b - 1
	fP = Fn4573(m, a0)
	a = m.M
	b = m.StepsLeft
	fQ = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = base.B2i32(fP == 0)
	R = a0
	S = cf
	ad = fQ
	goto bm
bF:
	a0 = cg
	goto bG
bn:
	if Q != 0 {
		J = ab
		cl = Q
		goto bs
	}
	ci = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ci
	ae = ci
	goto bo
bp:
	m.StepsLeft = b - 1
	fT = Fn4456(m, ae, ad, 5, R)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		a3 = ae
		a4 = Q
		a5 = R
		a6 = 0
		goto b
	}
	T = fT
	goto bq
br:
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(T+16))) = uint8(ck)
	*(*int32)(unsafe.Add(a, uint32(T+12))) = ck
	cp = T
	goto bD
bt:
	cm = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = cm
	af = cm
	goto bu
bv:
	m.StepsLeft = b - 1
	fY = Fn4456(m, af, ad, 8197, 24)
	a = m.M
	b = m.StepsLeft
	cn = 1
	fZ = m.G1
	if fZ == cn {
		a3 = J
		a4 = af
		a5 = R
		a6 = cn
		goto b
	}
	K = fY
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(K+20))) = J
	*(*int64)(unsafe.Add(a, uint32(K+12))) = 0
	a1 = K + 16
	goto by
bz:
	co = 1
	m.StepsLeft = b - 1
	f2 = Fn4611(m, J, co)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == co {
		a3 = J
		a4 = K
		a5 = a1
		a6 = 2
		goto b
	}
	a2 = f2
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	f5 = 0
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(f5)
	goto bC
bE:
	m.G0 = S + 16
	cq = cp
	goto h
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	a7 = B
	x = base.B2i32(s == 2)
	goto J
K:
	if x != 0 {
		C = B
		u = a7
		goto U
	}
	gj = *(*int32)(unsafe.Add(a, _consts[63]))
	ag = gj
	goto L
M:
	a8 = 0
	gl = m.G1
	if gl == 2 {
		goto bH
	}
	a9 = s
	ai = ag
	cr = a8
	cs = a8
bI:
	gv = m.G1
	if gv == 2 {
		goto bJ
	}
	ct = a8
bK:
	gC = m.G1
	if gC == 0 {
		goto bL
	}
	bb = cr
	bc = cs
bM:
	gE = m.G1
	cv = 0
	if base.B2i32(gE == cv)|base.B2i32(ct == cv) != 0 {
		goto bN
	}
	cx = ai
bO:
	gH = m.G1
	if gH == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gR = m.G1
	if gR == 1 {
		h = f
		i = s
		j = B
		k = c
		l = ag
		n = w
		o = x
		p = d
		q = e
		r = 4
		goto a
	}
	ak = cy
	goto N
bH:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 16
	gq = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = *(*int32)(unsafe.Add(a, uint32(ah)))
	gs = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	a9 = gr
	ai = gs
	cr = gu
	cs = gt
	goto bI
bQ:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = cw
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a9
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bb
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 16
	cy = 0
	goto i
bJ:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 4
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	ct = gB
	goto bK
bL:
	gD = m.G0
	ba = gD - 16
	m.G0 = ba
	cu = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = cu
	bb = cu
	bc = ba
	goto bM
bN:
	cw = 0
	m.StepsLeft = b - 1
	gF = Fn8629(m, bb, a9, ai, cw)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		goto bQ
	}
	cx = gF
	goto bO
bP:
	m.G0 = bc + 16
	cy = cx
	goto i
O:
	if ak == 0 {
		bA = f
		bB = s
		bC = B
		bD = ak
		bE = w
		bF = x
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = s
	gT = *(*int32)(unsafe.Add(a, _consts[59]))
	al = gT
	goto P
Q:
	bd = 0
	gV = m.G1
	if gV == 2 {
		goto bR
	}
	an = s
	be = al
	bf = bd
	bg = bd
bS:
	g4 = m.G1
	g5 = m.G1
	if g5 == 2 {
		goto bT
	}
	cz = bd
bU:
	if base.B2i32(g4 == 0)|base.B2i32(cz == 0) != 0 {
		goto bV
	}
	cB = an
bW:
	he = m.G1
	if he == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ho = m.G1
	if ho == 1 {
		h = f
		i = s
		j = B
		k = c
		l = al
		n = w
		o = x
		p = d
		q = e
		r = 5
		goto a
	}
	bh = cC
	goto R
bR:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 16
	gZ = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(am)))
	g1 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = g0
	be = g1
	bf = g2
	bg = g3
	goto bS
bY:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = cA
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bg
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 16
	cC = 0
	goto j
bT:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	cz = hb
	goto bU
bV:
	cA = 0
	m.StepsLeft = b - 1
	hc = Fn8631(m, an, be, bf, bg, 10, cA)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		goto bY
	}
	cB = hc
	goto bW
bX:
	cC = cB
	goto j
S:
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(c+128))))
	if hq != 1 {
		do = f
		dp = s
		dq = B
		dr = bh
		ds = w
		dt = x
		goto aL
	}
	hr = *(*int32)(unsafe.Add(a, uint32(c)))
	cD = hr
	cE = s
	goto T
V:
	ht = 4
	*(*uint8)(unsafe.Add(a, uint32(t)+14)) = uint8(ht)
	ap = t + 14
	goto W
X:
	cF = 1
	m.StepsLeft = b - 1
	hv = Fn7559(m, C, ap, cF)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == cF {
		h = f
		i = ap
		j = C
		k = c
		l = u
		n = w
		o = x
		p = d
		q = e
		r = 6
		goto a
	}
	cG = hv
	goto Y
Z:
	cH = *(*int32)(unsafe.Add(a, uint32(w)))
	L = cH
	aq = base.B2i32(cH == 0)
	goto aa
ab:
	if aq != 0 {
		bo = L
		aw = aq
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(C+12)))
	cJ = base.B2i32(cI < 1024)
	if cI < 1024 {
		bo = L
		aw = cJ
		goto c
	}
	ar = cJ
	goto ac
ad:
	bi = 0
	hA = m.G1
	if hA == 2 {
		goto bZ
	}
	bj = L
	bk = C
	cK = bi
	cL = bi
b0:
	hJ = m.G1
	if hJ == 2 {
		goto b1
	}
	cM = bi
b2:
	hQ = m.G1
	if hQ == 0 {
		goto b3
	}
	au = bk
	bl = cK
	bm = cL
b4:
	hT = m.G1
	cN = 0
	if base.B2i32(hT == cN)|base.B2i32(cM == cN) != 0 {
		goto b5
	}
	cP = au
b6:
	hW = m.G1
	if hW == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	h6 = m.G1
	if h6 == 1 {
		h = f
		i = L
		j = C
		k = c
		l = u
		n = ar
		o = x
		p = d
		q = e
		r = 7
		goto a
	}
	bn = cQ
	goto ae
bZ:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 16
	hE = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = *(*int32)(unsafe.Add(a, uint32(as)))
	hG = *(*int32)(unsafe.Add(a, uint32(as)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(as)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(as)+12))
	bj = hF
	bk = hG
	cK = hI
	cL = hH
	goto b0
b8:
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = 0
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 4
	h2 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bj
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bl
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 16
	cQ = 0
	goto k
b1:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	cM = hP
	goto b2
b3:
	hR = m.G0
	at = hR - 16
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bk
	hS = *(*int32)(unsafe.Add(a, _consts[64]))
	au = hS
	bl = at + 12
	bm = at
	goto b4
b5:
	cO = 1
	m.StepsLeft = b - 1
	hU = Fn8706(m, bj, au, cO, bl)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == cO {
		goto b8
	}
	cP = hU
	goto b6
b7:
	m.G0 = bm + 16
	cQ = cP
	goto k
af:
	m.StepsLeft = b - 1
	h8 = Fn7522(m, C, 0)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		h = f
		i = bn
		j = C
		k = c
		l = u
		n = ar
		o = x
		p = d
		q = e
		r = 8
		goto a
	}
	cR = h8
	goto ag
ah:
	ib = 8
	*(*uint8)(unsafe.Add(a, uint32(t)+15)) = uint8(ib)
	ic = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = t + 15
	y = ic
	goto ai
aj:
	cS = 1
	m.StepsLeft = b - 1
	ie = Fn7559(m, y, ax, cS)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == cS {
		h = f
		i = ax
		j = y
		k = c
		l = u
		n = aw
		o = x
		p = d
		q = e
		r = 9
		goto a
	}
	cT = ie
	goto ak
al:
	cU = c + 4
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	E = cU
	F = cV
	G = base.B2i32(cV == 0)
	goto am
an:
	if G != 0 {
		aB = y
		goto d
	}
	ij = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if ij < 1024 {
		aB = y
		goto d
	}
	goto ao
ap:
	bp = 0
	il = m.G1
	if il == 2 {
		goto b9
	}
	bq = F
	br = y
	cW = bp
	cX = bp
ca:
	iu = m.G1
	if iu == 2 {
		goto cb
	}
	cY = bp
cc:
	iB = m.G1
	if iB == 0 {
		goto cd
	}
	bs = br
	bt = cW
	bu = cX
ce:
	iE = m.G1
	cZ = 0
	if base.B2i32(iE == cZ)|base.B2i32(cY == cZ) != 0 {
		goto cf
	}
cg:
	iH = m.G1
	if iH == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	iR = m.G1
	if iR == 1 {
		h = f
		i = E
		j = y
		k = c
		l = u
		n = F
		o = G
		p = d
		q = e
		r = 10
		goto a
	}
	goto aq
b9:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 16
	ip = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ip)))
	iq = *(*int32)(unsafe.Add(a, uint32(ay)))
	ir = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	is = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	it = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	bq = iq
	br = ir
	cW = it
	cX = is
	goto ca
ci:
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = 0
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 4
	iN = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bq
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bt
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 16
	goto l
cb:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	cY = iA
	goto cc
cd:
	iC = m.G0
	az = iC - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = br
	iD = *(*int32)(unsafe.Add(a, _consts[64]))
	bs = iD
	bt = az + 12
	bu = az
	goto ce
cf:
	c0 = 1
	m.StepsLeft = b - 1
	iF = Fn8706(m, bq, bs, c0, bt)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == c0 {
		goto ci
	}
	goto cg
ch:
	m.G0 = bu + 16
	goto l
ar:
	m.StepsLeft = b - 1
	iT = Fn7522(m, y, 0)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		h = f
		i = E
		j = y
		k = c
		l = u
		n = F
		o = G
		p = d
		q = e
		r = 11
		goto a
	}
	c1 = iT
	goto as
at:
	m.StepsLeft = b - 1
	Fn5773(m, f, c, aJ)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		h = f
		i = E
		j = aB
		k = c
		l = u
		n = F
		o = G
		p = d
		q = e
		r = 12
		goto a
	}
	goto au
av:
	c2 = *(*int32)(unsafe.Add(a, uint32(E)))
	aC = base.B2i32(c2 == 0)
	V = c2
	goto aw
ax:
	if aC != 0 {
		dc = aC
		goto aF
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = iZ
	goto ay
az:
	bv = 0
	i1 = m.G1
	if i1 == 2 {
		goto cj
	}
	bw = V
	bx = aD
	c3 = bv
	c4 = bv
ck:
	ja = m.G1
	if ja == 2 {
		goto cl
	}
	c5 = bv
cm:
	jh = m.G1
	if jh == 0 {
		goto cn
	}
	aG = bx
	by = c3
	bz = c4
co:
	jk = m.G1
	c6 = 0
	if base.B2i32(jk == c6)|base.B2i32(c5 == c6) != 0 {
		goto cp
	}
	c8 = aG
cq:
	jn = m.G1
	if jn == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	jx = m.G1
	if jx == 1 {
		h = aD
		i = E
		j = V
		k = c
		l = u
		n = F
		o = G
		p = d
		q = e
		r = 13
		goto a
	}
	da = c9
	goto aA
cj:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 16
	i5 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(i5)))
	i6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	i7 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	bw = i6
	bx = i7
	c3 = i9
	c4 = i8
	goto ck
cs:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = 0
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 4
	jt = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bw
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = by
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 16
	c9 = 0
	goto m
cl:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 4
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	c5 = jg
	goto cm
cn:
	ji = m.G0
	aF = ji - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = bx
	jj = *(*int32)(unsafe.Add(a, _consts[64]))
	aG = jj
	by = aF + 12
	bz = aF
	goto co
cp:
	c7 = 1
	m.StepsLeft = b - 1
	jl = Fn8706(m, bw, aG, c7, by)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == c7 {
		goto cs
	}
	c8 = jl
	goto cq
cr:
	m.G0 = bz + 16
	c9 = c8
	goto m
aB:
	jz = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = jz
	goto aC
aD:
	m.StepsLeft = b - 1
	jB = Fn7522(m, aI, 0)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		h = aI
		i = E
		j = V
		k = c
		l = u
		n = F
		o = G
		p = d
		q = e
		r = 14
		goto a
	}
	db = jB
	goto aE
aG:
	dd = c + 128
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if jE != 1 {
		goto n
	}
	jF = *(*int32)(unsafe.Add(a, uint32(d+20)))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if !(5 <= uint32(jG)) {
	}
	m.StepsLeft = b - 1
	Fn4609(m, jF)
	a = m.M
	b = m.StepsLeft
	jH = 0
	*(*uint8)(unsafe.Add(a, uint32(dd))) = uint8(jH)
	jI = *(*int32)(unsafe.Add(a, uint32(e+20)))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if !(5 <= uint32(jJ)) {
	}
	m.StepsLeft = b - 1
	Fn4609(m, jI)
	a = m.M
	b = m.StepsLeft
	de = 0
	*(*int32)(unsafe.Add(a, uint32(c+136))) = de
	*(*uint8)(unsafe.Add(a, uint32(c+129))) = uint8(de)
	df = c + 132
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if jK == 1 {
		goto ct
	}
cu:
	dg = c + 131
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if jO == 1 {
		goto cv
	}
cw:
	dh = c + 130
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if jS != 1 {
		goto n
	}
	jT = *(*int32)(unsafe.Add(a, uint32(c+76)))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(c+56))))
	if !(5 <= uint32(jU)) {
	}
	m.StepsLeft = b - 1
	Fn4609(m, jT)
	a = m.M
	b = m.StepsLeft
	jV = 0
	*(*uint8)(unsafe.Add(a, uint32(dh))) = uint8(jV)
n:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = t + 8
	m.G0 = t + 16
	m.StepsLeft = b
	return u
ct:
	jL = *(*int32)(unsafe.Add(a, uint32(c+124)))
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(c+104))))
	if !(5 <= uint32(jM)) {
	}
	m.StepsLeft = b - 1
	Fn4609(m, jL)
	a = m.M
	b = m.StepsLeft
	jN = 0
	*(*uint8)(unsafe.Add(a, uint32(df))) = uint8(jN)
	goto cu
cv:
	jP = *(*int32)(unsafe.Add(a, uint32(c+100)))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+80))))
	if !(5 <= uint32(jQ)) {
	}
	m.StepsLeft = b - 1
	Fn4609(m, jP)
	a = m.M
	b = m.StepsLeft
	jR = 0
	*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(jR)
	goto cw
aI:
	di = 0
	jX = m.G1
	if jX == 2 {
		goto cx
	}
	dj = di
cy:
	j4 = m.G1
	if j4 == 2 {
		goto cz
	}
	dk = di
cA:
	kb = m.G1
	if kb == 0 {
		goto cB
	}
	bG = dj
cC:
	kd = m.G1
	dl = 0
	if base.B2i32(kd == dl)|base.B2i32(dk == dl) != 0 {
		goto cD
	}
cE:
	kf = m.G1
	if kf == 0 {
		goto cF
	}
cG:
	kq = m.G1
	if kq == 1 {
		h = bA
		i = bB
		j = bC
		k = c
		l = bD
		n = bE
		o = bF
		p = d
		q = e
		r = 15
		goto a
	}
	goto aJ
cx:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 4
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	dj = j3
	goto cy
cH:
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = dm
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	dn = 4
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + dn
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(km))) = bG
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp + dn
	goto cG
cz:
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 - 4
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	dk = ka
	goto cA
cB:
	kc = *(*int32)(unsafe.Add(a, _consts[5]))
	bG = kc
	goto cC
cD:
	dm = 0
	m.StepsLeft = b - 1
	Fn3987(m, bG, 16902623, dm)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		goto cH
	}
	goto cE
cF:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(t))) = 16885245
	kt = *(*int32)(unsafe.Add(a, _consts[14]))
	bH = kt
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn3987(m, bH, 16812736, t)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		h = bH
		i = dp
		j = dq
		k = c
		l = dr
		n = ds
		o = dt
		p = d
		q = e
		r = 16
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5936(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, cT, cU, cV, cW, cX, F, cY, cZ, c0, c1, c2, c3, e, c, bq int32
	var br, bs, L, c4, c5, c6, c7, c8, c9, da, j, db, dc, bt, n, f int32
	var dd, de, bu, bv, df, aJ, aK, x, dg, ap, dh, bw, bx, di, dj, dk int32
	var dl, dm, aL, dn, do, dp, aq, N, by, dq, dr, ds, dt, du, dv, dw int32
	var bz, dx, dy, bA, O, dz, bB, dA, dB, A, dC, bC, bD, dD, dE, aM int32
	var bE, ar, aN, ad, aO, bF, bG, dF, aP, dG, bH, aQ, dH, dI, dJ, dK int32
	var dL, dM, aR, dN, dO, dP, bI, dQ, P, dR, dS, bJ, bK, bL, as, dT int32
	var at, dU, bM, dV, dW, dX, dY, dZ, aS, d0, d1, d2, au, Q, bN, d3 int32
	var d4, d5, d6, d7, d8, d9, bO, ea, eb, bP, R, ec, bQ, ed, ee, B int32
	var ef, bR, bS, eg, eh, aT, bT, av, aU, ae, aV, bU, bV, ei, aW, ej int32
	var bW, aX, ek, el, em, en, eo, ep, aY, eq, er, es, bX, bY, et, S int32
	var eu, ev, bZ, b0, b1, af, ew, ex, ey, ez, eA, eB, b2, eC, eD, aw int32
	var ax, eE, eF, eG, eH, eI, eJ, eK, aZ, eL, b3, eM, eN, a0, eO, eP int32
	var b4, eQ, b5, eR, b6, b7, eS, eT, eU, eV, eW, eX, b8, eY, eZ, e0 int32
	var b9, e1, h, e2, ag, e3, ca, e4, e5, e6, a1, e7, z, e8, T, e9 int32
	var fa, fb, fc, fd, fe, ff, fg, cb, fh, fi, ay, a2, fj, fk, fl, fm int32
	var fn, fo, fp, fq, cc, fr, fs, cd, ft, fu, fv, fw, fx, fy, fz, ce int32
	var fA, fB, fC, cf, fD, a3, fE, U, fF, fG, fH, cg, C, D, fI, fJ int32
	var ah, ch, fK, fL, fM, a4, fN, E, fO, V, fP, fQ, fR, fS, fT, fU int32
	var fV, fW, ci, fX, fY, az, a5, fZ, f0, f1, f2, f3, f4, f5, f6, cj int32
	var f7, f8, ck, f9, ga, gb, gc, gd, ge, gf, cl, gg, gh, gi, cm, gj int32
	var a6, gk, ai, gl, gm, gn, cn, g, d, y, k, l, gp, aA, gq, co int32
	var cp, cq, aj, gr, gs, W, gt, aB, gu, a7, gv, gw, gx, gy, gz, a8 int32
	var gA, gB, gC, ak, cr, cs, gD, gE, gF, gG, gH, gI, gJ, ct, gK, cu int32
	var gL, aC, aD, gM, cv, a9, gN, gO, G, gP, ba, cw, gQ, cx, cy, gR int32
	var gS, gT, gU, gV, gW, bb, gX, gY, gZ, cz, g0, aE, g1, g2, g3, bc int32
	var g4, cA, al, H, g5, aF, X, g6, g7, g8, g9, ha, aG, hb, cB, hc int32
	var hd, aH, he, cC, hf, hg, hh, hi, hj, bd, hk, hl, o, cD, hm, hn int32
	var ho, hp, hq, hr, hs, Y, ht, be, hu, hv, cE, cF, bf, hw, cG, hx int32
	var hy, cH, hz, hA, Z, hB, hC, cI, hD, hE, hF, hG, hH, hI, hJ, hK int32
	var hL, cJ, hM, hN, cK, hO, am, an, hP, hQ, hR, hS, hT, hU, bg, hV int32
	var hW, hX, hY, hZ, aa, bh, cL, h0, h1, h2, h3, h4, p, q, r, s int32
	var t, u, h5, h6, h7, h8, h9, ia, I, ib, ic, id int32
	var ie, i, cM, cN, ig, bi, cO, cP, bj, J, ih, K, ii, ij, bk, bl float64
	var ik, bm, bn, cQ, il, ao, ab, bo, cR, aI, bp, im, cS, w, v float64
	ac = 0
	cT = m.G1
	if cT == 2 {
		goto u
	}
	e = l0
	c = l1
	bq = ac
	br = ac
	bs = ac
	L = ac
	i = float64(0)
v:
	c4 = m.G1
	if c4 == 2 {
		goto w
	}
	j = ac
x:
	db = m.G1
	if db == 0 {
		goto y
	}
	n = br
	f = bs
z:
	dd = m.G1
	if dd == 0 {
		goto A
	}
	aK = bq
	x = L
B:
	dg = m.G1
	if dg == 0 {
		goto C
	}
	ap = aK
D:
	dh = m.G1
	bw = 0
	if base.B2i32(dh == bw)|base.B2i32(j == bw) != 0 {
		goto E
	}
	P = ap
F:
	dR = m.G1
	if dR == 0 {
		goto G
	}
	bL = P
H:
	as = bL
i:
	dT = m.G1
	if dT == 0 {
		goto I
	}
	at = as
J:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(j == 1) != 0 {
		goto K
	}
	S = at
L:
	eu = m.G1
	if eu == 0 {
		goto M
	}
	b1 = S
N:
	af = b1
f:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(j == 2) != 0 {
		goto O
	}
	h = af
P:
	e2 = m.G1
	if e2 == 0 {
		goto Q
	}
	ag = x
R:
	e3 = m.G1
	if ag != 0 {
		goto S
	}
	ca = 1
T:
	if ca != 0 {
		goto U
	}
	z = e
V:
	e8 = m.G1
	if e8 != 0 {
		goto W
	}
	T = base.B2i32(z == 0)
X:
	e9 = m.G1
	if e9 == 0 {
		goto Y
	}
Z:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(j == 4) != 0 {
		goto aa
	}
	a3 = z
ab:
	fE = m.G1
	if fE == 0 {
		C = a3
		D = T
		goto j
	}
	U = a3
g:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(j == 5) != 0 {
		goto ac
	}
	cg = U
ad:
	C = cg
	D = T
j:
	fI = m.G1
	fJ = m.G1
	if fJ != 0 {
		goto ae
	}
	ah = base.B2i32(f == 0)
af:
	if ah != 0 {
		goto ag
	}
	ch = 1
ah:
	if ch != 0 {
		goto ai
	}
	E = c
aj:
	fO = m.G1
	if fO != 0 {
		goto ak
	}
	V = E & 2
al:
	fP = m.G1
	if fP == 0 {
		goto am
	}
an:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(j == 7) != 0 {
		goto ao
	}
	a6 = E
ap:
	gk = m.G1
	if gk == 0 {
		g = C
		d = a6
		y = h
		k = V
		l = D
		goto c
	}
	ai = a6
k:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(j == 8) != 0 {
		goto aq
	}
	cn = ai
ar:
	g = C
	d = cn
	y = h
	k = V
	l = D
c:
	gp = m.G1
	if gp != 0 {
		goto as
	}
	aA = base.B2i32(g&1 == 0)
at:
	gq = m.G1
	if gq == 0 {
		goto au
	}
	aj = aA
av:
	gr = m.G1
	if gr == 0 {
		goto aw
	}
	W = aj
ax:
	gt = m.G1
	if gt == 0 {
		goto ay
	}
	aB = g
az:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(j == 9) != 0 {
		goto aA
	}
	aE = aB
aB:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(j == 10) != 0 {
		goto aC
	}
	bi = i
aD:
	g3 = m.G1
	if g3 == 0 {
		w = bi
		goto b
	}
	bc = aE
	cO = bi
aE:
	g4 = m.G1
	if g4 == 0 {
		goto aF
	}
	al = bc
	H = W
	J = cO
h:
	g5 = m.G1
	if g5 == 0 {
		goto aG
	}
	aF = al
	X = d
aH:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(j == 11) != 0 {
		goto aI
	}
aJ:
	g8 = m.G1
	if g8 == 0 {
		goto aK
	}
	aG = aF
aL:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(j == 12) != 0 {
		goto aM
	}
	aH = aG
aN:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(j == 13) != 0 {
		goto aO
	}
	bo = J
aP:
	hZ = m.G1
	if hZ == 0 {
		w = bo
		goto b
	}
	aa = aH
	bh = X
	cL = H
	cR = bo
aQ:
	h0 = m.G1
	if h0 == 0 {
		goto aR
	}
	bp = cR
aS:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(j == 14) != 0 {
		goto aT
	}
	cS = bp
aU:
	w = cS
b:
	h4 = m.G1
	if h4 == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 32
	cX = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(F)))
	cZ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ie = *(*float64)(unsafe.Add(a, uint32(F)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	c1 = *(*int32)(unsafe.Add(a, uint32(F)+24))
	c2 = *(*int32)(unsafe.Add(a, uint32(F)+28))
	c3 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	e = cY
	c = c3
	bq = cZ
	br = c0
	bs = c1
	L = c2
	i = ie
	goto v
a:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = u
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(I))) = p
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(I)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = t
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 32
	m.StepsLeft = b
	return float64(0)
w:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	j = da
	goto x
y:
	dc = m.G0
	bt = dc - 16
	m.G0 = bt
	n = bt
	f = c & 1
	goto z
A:
	if f == 0 {
		goto aW
	}
aX:
	aJ = base.B2i32(c != 1)
	if aJ == 0 {
		goto aY
	}
	aK = aJ
	x = e & 1
	goto B
aW:
	de = base.B2i32(c == 0)
	if c == 0 {
		g = e
		d = c
		y = de
		k = f
		l = L
		goto c
	}
	bu = c & 2
	if bu != 0 {
		g = e
		d = c
		y = bu
		k = f
		l = L
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	df = base.B2i32(bv&31 != 10)
	if bv&31 != 10 {
		g = e
		d = c
		y = df
		k = f
		l = L
		goto c
	}
	goto aX
aY:
	g = e
	d = 1
	y = aJ
	k = f
	l = L
	goto c
C:
	if x != 0 {
		as = aK
		goto i
	}
	ap = n + 12
	goto D
E:
	bx = 0
	di = m.G1
	if di == 2 {
		goto aZ
	}
	aq = e
	N = ap
	by = bx
a0:
	dq = m.G1
	if dq == 2 {
		goto a1
	}
	bz = bx
a2:
	dx = m.G1
	if dx == 0 {
		goto a3
	}
	O = by
a4:
	dz = m.G1
	bB = 0
	if base.B2i32(dz == bB)|base.B2i32(bz == bB) != 0 {
		goto a5
	}
	A = aq
a6:
	dC = m.G1
	if dC == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dQ = m.G1
	if dQ == 1 {
		p = e
		q = c
		r = ap
		s = f
		t = x
		v = i
		u = 0
		goto a
	}
	P = bI
	goto F
aZ:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 12
	dm = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(aL)))
	do = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	aq = dn
	N = dp
	by = do
	goto a0
a8:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aq
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = O
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 12
	bI = 0
	goto l
a1:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bz = dw
	goto a2
a3:
	dy = m.G0
	bA = dy - 16
	m.G0 = bA
	O = bA
	goto a4
a5:
	m.StepsLeft = b - 1
	dA = Fn6092(m, aq)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto a8
	}
	A = dA
	goto a6
a7:
	if A&1 != 0 {
		goto a9
	}
	bD = *(*int32)(unsafe.Add(a, uint32(A)))
	if bD&16384 == 0 {
		goto ba
	}
	aM = A + 12
	bE = int32(uint32(bD)>>15) & 511
bb:
	ar = aM
	aN = bE<<2 + aM
bc:
	ad = aN
	aO = ar - aN
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ad) <= uint32(ar) {
		goto be
	}
	bF = 4
	bG = ad - bF
	dF = *(*int32)(unsafe.Add(a, uint32(bG)))
	if dF == 0 {
		ad = bG
		aO = aO + bF
		goto bd
	}
be:
	if ad == ar {
		goto bf
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ad-4)))
	bH = base.I32_clz(dG)
	if N != 0 {
		goto bg
	}
bh:
	aQ = 0 - (aO + int32(uint32(bH)>>3))
m:
	m.G0 = O + 16
	bI = aQ
	goto l
a9:
	bC = A >> 31
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = A>>1 ^ bC - bC
	ar = O + 12
	aN = O + 16
	goto bc
ba:
	dD = *(*int32)(unsafe.Add(a, uint32(A+16)))
	dE = *(*int32)(unsafe.Add(a, uint32(A+12)))
	aM = dD
	bE = dE
	goto bb
bf:
	aP = 0
	if N == aP {
		aQ = aP
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	aQ = aP
	goto m
bg:
	*(*int32)(unsafe.Add(a, uint32(N))) = bH & 7
	goto bh
G:
	if uint32(P) <= 6 {
		as = P
		goto i
	}
	dS = base.B2i32(P != 7)
	if P != 7 {
		af = dS
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bK = base.B2i32(uint32(bJ) < 3)
	if uint32(bJ) < 3 {
		af = bK
		goto f
	}
	bL = bK
	goto H
I:
	if f != 0 {
		g = e
		d = c
		y = as
		k = f
		l = x
		goto c
	}
	at = n + 12
	goto J
K:
	bM = 0
	dV = m.G1
	if dV == 2 {
		goto bi
	}
	au = c
	Q = at
	bN = bM
bj:
	d3 = m.G1
	if d3 == 2 {
		goto bk
	}
	bO = bM
bl:
	ea = m.G1
	if ea == 0 {
		goto bm
	}
	R = bN
bn:
	ec = m.G1
	bQ = 0
	if base.B2i32(ec == bQ)|base.B2i32(bO == bQ) != 0 {
		goto bo
	}
	B = au
bp:
	ef = m.G1
	if ef == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bY = 1
	et = m.G1
	if et == bY {
		p = e
		q = c
		r = at
		s = f
		t = x
		v = i
		u = bY
		goto a
	}
	S = bX
	goto L
bi:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 12
	dZ = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(aS)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	au = d0
	Q = d2
	bN = d1
	goto bj
br:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = au
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = R
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 12
	bX = 0
	goto n
bk:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bO = d9
	goto bl
bm:
	eb = m.G0
	bP = eb - 16
	m.G0 = bP
	R = bP
	goto bn
bo:
	m.StepsLeft = b - 1
	ed = Fn6092(m, au)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto br
	}
	B = ed
	goto bp
bq:
	if B&1 != 0 {
		goto bs
	}
	bS = *(*int32)(unsafe.Add(a, uint32(B)))
	if bS&16384 == 0 {
		goto bt
	}
	aT = B + 12
	bT = int32(uint32(bS)>>15) & 511
bu:
	av = aT
	aU = bT<<2 + aT
bv:
	ae = aU
	aV = av - aU
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ae) <= uint32(av) {
		goto bx
	}
	bU = 4
	bV = ae - bU
	ei = *(*int32)(unsafe.Add(a, uint32(bV)))
	if ei == 0 {
		ae = bV
		aV = aV + bU
		goto bw
	}
bx:
	if ae == av {
		goto by
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ae-4)))
	bW = base.I32_clz(ej)
	if Q != 0 {
		goto bz
	}
bA:
	aX = 0 - (aV + int32(uint32(bW)>>3))
o:
	m.G0 = R + 16
	bX = aX
	goto n
bs:
	bR = B >> 31
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = B>>1 ^ bR - bR
	av = R + 12
	aU = R + 16
	goto bv
bt:
	eg = *(*int32)(unsafe.Add(a, uint32(B+16)))
	eh = *(*int32)(unsafe.Add(a, uint32(B+12)))
	aT = eg
	bT = eh
	goto bu
by:
	aW = 0
	if Q == aW {
		aX = aW
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	aX = aW
	goto o
bz:
	*(*int32)(unsafe.Add(a, uint32(Q))) = bW & 7
	goto bA
M:
	if uint32(S) <= 6 {
		g = e
		d = c
		y = S
		k = f
		l = x
		goto c
	}
	ev = base.B2i32(S != 7)
	if S != 7 {
		af = ev
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b0 = base.B2i32(2 < uint32(bZ))
	if 2 < uint32(bZ) {
		g = e
		d = c
		y = b0
		k = f
		l = x
		goto c
	}
	b1 = b0
	goto N
O:
	ex = m.G1
	if ex == 2 {
		goto bB
	}
	aw = e
	ax = c
bC:
	eE = m.G1
	if eE == 2 {
		goto bD
	}
	aZ = 0
bE:
	eL = m.G1
	b3 = 0
	if base.B2i32(eL == b3)|base.B2i32(aZ == b3) != 0 {
		goto bF
	}
	a0 = ax
bG:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(aZ == 1) != 0 {
		goto bH
	}
	b5 = aw
bI:
	eR = m.G1
	if eR == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	e1 = m.G1
	if e1 == 1 {
		p = e
		q = c
		r = af
		s = f
		t = x
		v = i
		u = 2
		goto a
	}
	h = b9
	goto P
bB:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 8
	eB = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(b2)))
	eD = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	aw = eC
	ax = eD
	goto bC
q:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = b7
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aw
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = b6
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 8
	b9 = 0
	goto p
bD:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	aZ = eK
	goto bE
bF:
	m.StepsLeft = b - 1
	eM = Fn6891(m, ax)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		b6 = ax
		b7 = 0
		goto q
	}
	a0 = eM
	goto bG
bH:
	m.StepsLeft = b - 1
	eP = Fn6862(m, aw, a0)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	eQ = m.G1
	if eQ == b4 {
		b6 = a0
		b7 = b4
		goto q
	}
	b5 = eP
	goto bI
bJ:
	b9 = b5
	goto p
Q:
	switch h - 1 {
	case 0, 2:
		g = e
		d = c
		y = h
		k = f
		l = x
		goto c
	default:
	}
	ag = base.B2i32(x == 0)
	goto R
S:
	ca = e3
	goto T
U:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(j == 3) != 0 {
		goto bK
	}
	a1 = e
bL:
	e7 = m.G1
	if e7 == 0 {
		C = a1
		D = ag
		goto j
	}
	z = a1
	goto V
bK:
	m.StepsLeft = b - 1
	e5 = Fn5906(m, e, h, 3697)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		p = e
		q = c
		r = h
		s = f
		t = ag
		v = i
		u = 3
		goto a
	}
	a1 = e5
	goto bL
W:
	T = ag
	goto X
Y:
	if T != 0 {
		U = z
		goto g
	}
	if z&2 != 0 {
		U = z
		goto g
	}
	fa = *(*int32)(unsafe.Add(a, uint32(z)))
	if fa&31 != 10 {
		U = z
		goto g
	}
	goto Z
aa:
	fc = m.G1
	if fc == 2 {
		goto bM
	}
	ay = z
	a2 = h
bN:
	fj = m.G1
	fk = m.G1
	if fk == 2 {
		goto bO
	}
	cc = 0
bP:
	if base.B2i32(fj == 0)|base.B2i32(cc == 0) != 0 {
		goto bQ
	}
	cd = ay
bR:
	ft = m.G1
	if ft == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fD = m.G1
	if fD == 1 {
		p = z
		q = c
		r = h
		s = f
		t = T
		v = i
		u = 4
		goto a
	}
	a3 = cf
	goto ab
bM:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 8
	fg = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(cb)))
	fi = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	ay = fh
	a2 = fi
	goto bN
bT:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = 0
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = ay
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = a2
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 8
	cf = 0
	goto r
bO:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	cc = fq
	goto bP
bQ:
	m.StepsLeft = b - 1
	fr = Fn3313(m, ay, a2, 3697)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		goto bT
	}
	cd = fr
	goto bR
bS:
	cf = cd
	goto r
ac:
	m.StepsLeft = b - 1
	fG = Fn5937(m, U, h)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		p = U
		q = c
		r = h
		s = f
		t = T
		v = i
		u = 5
		goto a
	}
	cg = fG
	goto ad
ae:
	ah = f
	goto af
ag:
	ch = fI
	goto ah
ai:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(j == 6) != 0 {
		goto bU
	}
	a4 = c
bV:
	fN = m.G1
	if fN == 0 {
		g = C
		d = a4
		y = h
		k = ah
		l = D
		goto c
	}
	E = a4
	goto aj
bU:
	m.StepsLeft = b - 1
	fL = Fn5906(m, c, h, 3697)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		p = C
		q = c
		r = h
		s = ah
		t = D
		v = i
		u = 6
		goto a
	}
	a4 = fL
	goto bV
ak:
	V = ah
	goto al
am:
	if V != 0 {
		ai = E
		goto k
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if fQ&31 != 10 {
		ai = E
		goto k
	}
	goto an
ao:
	fS = m.G1
	if fS == 2 {
		goto bW
	}
	az = E
	a5 = h
bX:
	fZ = m.G1
	f0 = m.G1
	if f0 == 2 {
		goto bY
	}
	cj = 0
bZ:
	if base.B2i32(fZ == 0)|base.B2i32(cj == 0) != 0 {
		goto b0
	}
	ck = az
b1:
	f9 = m.G1
	if f9 == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gj = m.G1
	if gj == 1 {
		p = C
		q = E
		r = h
		s = V
		t = D
		v = i
		u = 7
		goto a
	}
	a6 = cm
	goto ap
bW:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 8
	fW = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(ci)))
	fY = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	az = fX
	a5 = fY
	goto bX
b3:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = 0
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = az
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = a5
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 8
	cm = 0
	goto s
bY:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	cj = f6
	goto bZ
b0:
	m.StepsLeft = b - 1
	f7 = Fn3313(m, az, a5, 3697)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		goto b3
	}
	ck = f7
	goto b1
b2:
	cm = ck
	goto s
aq:
	m.StepsLeft = b - 1
	gm = Fn5937(m, ai, h)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		p = C
		q = ai
		r = h
		s = V
		t = D
		v = i
		u = 8
		goto a
	}
	cn = gm
	goto ar
as:
	aA = y
	goto at
au:
	if aA != 0 {
		aa = g
		bh = d
		cL = aA
		cR = i
		goto aQ
	}
	if d&1 == 0 {
		aj = base.B2i32(d == 0)
		goto av
	}
	co = 1
	cp = d >> (uint(co) % 32)
	cM = base.F64_convert_i32_s(cp)
	cq = g >> (uint(co) % 32)
	cN = base.F64_convert_i32_s(cq)
	if cp != 0 {
		goto b4
	}
	if cq == 0 {
		goto b5
	}
	w = base.F64_mul(base.F64_mul(base.F64_copysign(float64(1), cM), cN), math.Float64frombits(uint64(0x7ff0000000000000)))
	goto b
b4:
	w = base.F64_div(cN, cM)
	goto b
b5:
	w = math.Float64frombits(uint64(0x7ff8000000000000))
	goto b
aw:
	if aj != 0 {
		al = g
		H = aj
		J = i
		goto h
	}
	if d&2 != 0 {
		al = g
		H = aj
		J = i
		goto h
	}
	gs = *(*int32)(unsafe.Add(a, uint32(d)))
	W = gs&31 - 4
	goto ax
ay:
	switch W {
	case 0:
		bc = g
		cO = i
		goto aE
	default:
		al = g
		H = W
		J = i
		goto h
	case 6:
	}
	aB = g >> 1
	goto az
aA:
	a7 = 0
	gv = m.G1
	if gv == 2 {
		goto b6
	}
	ak = aB
	cr = a7
	cs = a7
b7:
	gD = m.G1
	if gD == 2 {
		goto b8
	}
	ct = a7
b9:
	gK = m.G1
	if gK == 0 {
		goto ca
	}
	aC = cr
	aD = cs
cb:
	gM = m.G1
	cv = 0
	if base.B2i32(gM == cv)|base.B2i32(ct == cv) != 0 {
		goto cc
	}
	G = aC
cd:
	gP = m.G1
	if gP == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	g0 = m.G1
	if g0 == 1 {
		p = aB
		q = d
		r = W
		s = k
		t = l
		v = i
		u = 9
		goto a
	}
	aE = cz
	goto aB
b6:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 12
	gz = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(gz)))
	gA = *(*int32)(unsafe.Add(a, uint32(a8)))
	gB = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	ak = gA
	cr = gB
	cs = gC
	goto b7
cf:
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = 0
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 4
	gW = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ak
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = aD
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 12
	cz = 0
	goto t
b8:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	ct = gJ
	goto b9
ca:
	cu = ak >> 31
	gL = *(*int32)(unsafe.Add(a, _consts[44]))
	aC = gL
	aD = cu ^ ak - cu
	goto cb
cc:
	a9 = 1
	m.StepsLeft = b - 1
	gN = Fn3246(m, aC, a9, a9)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == a9 {
		goto cf
	}
	G = gN
	goto cd
ce:
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	if ba&16384 != 0 {
		goto cg
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(G+16)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = aD
	cx = ba
	cy = 1
ch:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = cy
	if ak < 0 {
		goto ci
	}
cj:
	cz = G
	goto t
cg:
	cw = ba&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(G))) = cw
	cx = cw
	cy = aD
	goto ch
ci:
	*(*int32)(unsafe.Add(a, uint32(G))) = cx & -8193
	goto cj
aC:
	m.StepsLeft = b - 1
	ig = Fn3319(m, aE, d)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		p = aE
		q = d
		r = W
		s = k
		t = l
		v = i
		u = 10
		goto a
	}
	bi = ig
	goto aD
aF:
	cA = bc >> 1
	cP = base.F64_convert_i32_s(cA)
	bj = *(*float64)(unsafe.Add(a, uint32(d+12)))
	if base.F64_ne(bj, float64(0)) != 0 {
		goto ck
	}
	if cA == 0 {
		goto cl
	}
	w = base.F64_mul(base.F64_mul(base.F64_copysign(float64(1), bj), cP), math.Float64frombits(uint64(0x7ff0000000000000)))
	goto b
ck:
	w = base.F64_div(cP, bj)
	goto b
cl:
	w = math.Float64frombits(uint64(0x7ff8000000000000))
	goto b
aG:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d
	aF = n + 12
	X = n + 8
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5877(m, aF, X)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		p = aF
		q = X
		r = H
		s = k
		t = l
		v = J
		u = 11
		goto a
	}
	goto aJ
aK:
	g9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aG = ha
	goto aL
aM:
	cB = 1
	m.StepsLeft = b - 1
	hc = Fn8619(m, aG, 3729, cB, n)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == cB {
		p = aG
		q = X
		r = H
		s = k
		t = l
		v = J
		u = 12
		goto a
	}
	aH = hc
	goto aN
aO:
	cC = 0
	hf = m.G1
	if hf == 2 {
		goto cm
	}
	o = aH
	cD = cC
	K = float64(0)
cn:
	hm = m.G1
	if hm == 2 {
		goto co
	}
	Y = cC
cp:
	ht = m.G1
	if ht != 0 {
		goto cq
	}
	be = base.B2i32(o == 0)
cr:
	hu = m.G1
	if hu == 0 {
		goto cs
	}
	bf = be
ct:
	hw = m.G1
	cG = 0
	if base.B2i32(hw == cG)|base.B2i32(Y == cG) != 0 {
		goto cu
	}
cv:
	hy = m.G1
	if hy == 0 {
		goto cw
	}
	cH = bf
cx:
	hz = m.G1
	if hz == 0 {
		goto cy
	}
	Z = cH
cz:
	hB = m.G1
	if hB == 0 {
		goto cA
	}
cB:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(Y == 1) != 0 {
		goto cC
	}
	bk = K
cD:
	hE = m.G1
	if hE == 0 {
		goto cE
	}
	bl = bk
cF:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(Y == 2) != 0 {
		goto cG
	}
	bm = bl
cH:
	hH = m.G1
	if hH == 0 {
		goto cI
	}
	bn = bm
cJ:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(Y == 3) != 0 {
		goto cK
	}
cL:
	hK = m.G1
	if hK == 0 {
		goto cM
	}
	cQ = bn
cN:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(Y == 4) != 0 {
		goto cO
	}
	cK = o
cP:
	hO = m.G1
	if hO == 0 {
		goto cQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	hY = m.G1
	if hY == 1 {
		p = aH
		q = X
		r = H
		s = k
		t = l
		v = J
		u = 13
		goto a
	}
	bo = ab
	goto aP
cm:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 16
	hj = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = *(*int32)(unsafe.Add(a, uint32(bd)))
	hl = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	ih = *(*float64)(unsafe.Add(a, uint32(bd)+8))
	o = hk
	cD = hl
	K = ih
	goto cn
e:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = an
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = o
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = am
	*(*float64)(unsafe.Add(a, uint32(bg)+8)) = ao
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 16
	ab = float64(0)
	goto d
co:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	Y = hs
	goto cp
cq:
	be = cD
	goto cr
cs:
	if be == 0 {
		goto cR
	}
cS:
	cE = 0
	cF = base.B2i32(o&1 == cE)
	if cF == cE {
		goto cT
	}
	bf = cF
	goto ct
cR:
	hv = base.B2i32(o&3 == 0)
	if o&3 == 0 {
		cH = hv
		goto cx
	}
	goto cS
cT:
	ab = base.F64_convert_i32_s(o >> 1)
	goto d
cu:
	m.StepsLeft = b - 1
	Fn4030(m, o, 16798879)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		am = bf
		ao = K
		an = 0
		goto e
	}
	goto cv
cw:
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	hA = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = hA&31 - 4
	goto cz
cA:
	switch Z {
	case 0:
		goto cU
	case 1:
		bn = K
		goto cJ
	default:
		cQ = K
		goto cN
	case 6:
	case 11:
		bl = K
		goto cF
	}
	goto cB
cU:
	ii = *(*float64)(unsafe.Add(a, uint32(o+12)))
	ab = ii
	goto d
cC:
	m.StepsLeft = b - 1
	ij = Fn3294(m, o)
	a = m.M
	b = m.StepsLeft
	cI = 1
	hD = m.G1
	if hD == cI {
		am = Z
		ao = K
		an = cI
		goto e
	}
	bk = ij
	goto cD
cE:
	ab = bk
	goto d
cG:
	m.StepsLeft = b - 1
	ik = Fn6109(m, o)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		am = Z
		ao = bl
		an = 2
		goto e
	}
	bm = ik
	goto cH
cI:
	ab = bm
	goto d
cK:
	m.StepsLeft = b - 1
	Fn4030(m, o, 16798879)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		am = Z
		ao = bn
		an = 3
		goto e
	}
	goto cL
cM:
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	cJ = 4
	m.StepsLeft = b - 1
	hM = Fn6088(m, o, cJ, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		am = Z
		ao = cQ
		an = cJ
		goto e
	}
	cK = hM
	goto cP
cQ:
	il = *(*float64)(unsafe.Add(a, uint32(cK+12)))
	ab = il
	goto d
aR:
	aI = math.Float64frombits(uint64(0x7ff8000000000000))
	if aa == 0 {
		w = aI
		goto b
	}
	if aa&2 != 0 {
		w = aI
		goto b
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if h1&31 != 10 {
		w = aI
		goto b
	}
	bp = aI
	goto aS
aT:
	m.StepsLeft = b - 1
	im = Fn3319(m, aa, bh)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		p = aa
		q = bh
		r = cL
		s = k
		t = l
		v = bp
		u = 14
		goto a
	}
	cS = im
	goto aU
aV:
	m.G0 = n + 16
	m.StepsLeft = b
	return w
}
func Fn6269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, eq, er, es, et, eu, y, ev, ew, ex, ey, ez, eA, eB, eC, eD int32
	var eE, eF, eG, eH, J, K, P, ad, cj, ae, ck, af, ag, ah, aZ, ai int32
	var aj, eI, eJ, eK, eL, eM, eN, eO, h, eP, eQ, cl, ak, z, eR, eS int32
	var eT, al, e, eU, cm, eV, eW, a0, eX, cn, i, d, a1, L, a2, co int32
	var Q, R, G, eY, a3, eZ, cp, am, g, c, f, e0, e1, a4, e2, e3 int32
	var an, S, T, e4, e5, cq, e6, a5, e7, ao, e8, e9, cr, fa, cs, fb int32
	var ct, A, v, w, x, fc, fd, a6, fe, ff, fg, fh, fi, a7, fj, fk int32
	var fl, N, cu, cv, fm, fn, fo, fp, fq, fr, fs, a8, ft, fu, fv, ap int32
	var a9, fw, cw, fx, fy, U, fz, fA, fB, cx, cy, fC, fD, cz, fE, cA int32
	var cB, fF, cC, cD, fG, fH, fI, fJ, fK, fL, ba, fM, fN, fO, cE, fP int32
	var bb, fQ, bc, fR, fS, fT, fU, fV, fW, cF, fX, aq, fY, fZ, f0, f1 int32
	var f2, f3, f4, cG, f5, f6, cH, bd, f7, cI, f8, f9, cJ, ga, gb, gc int32
	var gd, ge, gf, gg, cK, gh, gi, gj, cL, gk, be, gl, bf, gm, ar, gn int32
	var gp, gq, gr, gs, as, gt, gu, gv, gw, H, cM, cN, cO, gx, gy, gz int32
	var gA, gB, gC, gD, bg, gE, gF, gG, gH, at, bh, bi, gI, cP, gJ, gK int32
	var V, gL, gM, gN, cQ, cR, gO, gP, cS, gQ, cT, cU, gR, cV, cW, gS int32
	var gT, gU, gV, gW, gX, au, gY, gZ, g0, cX, g1, bj, g2, bk, g3, g4 int32
	var g5, bl, g6, bm, g7, bn, g8, g9, ha, hb, hc, bo, hd, he, hf, bp int32
	var cY, cZ, hg, hh, hi, hj, hk, hl, hm, c0, hn, bq, ho, hp, hq, av int32
	var br, bs, hr, c1, hs, ht, aw, hu, hv, hw, hx, hy, hz, hA, hB, bt int32
	var hC, hD, hE, bu, hF, bv, hG, bw, hH, ax, hI, hJ, hK, hL, hM, ay int32
	var hN, hO, hP, hQ, W, c2, c3, c4, hR, hS, hT, hU, hV, hW, hX, bx int32
	var hY, by, hZ, h0, h1, az, bz, bA, h2, c5, h3, h4, bB, h5, h6, aA int32
	var h7, c6, h8, c7, h9, c8, ia, c9, da, db, ib, ic, id, ie, ig, ih int32
	var aB, ii, ij, ik, dc, il, bC, im, bD, in, io, ip, iq, ir, is, it int32
	var iu, bE, iv, iw, ix, iy, iz, iA, iB, dd, iC, bF, de, aC, iD, df int32
	var iE, iF, dg, iG, iH, iI, iJ, iK, iL, dh, iM, iN, iO, iP, iQ, bG int32
	var iR, bH, iS, bI, iT, iU, iV, iW, iX, iY, iZ, i0, bJ, i1, i2, i3 int32
	var i4, i5, i6, i7, di, i8, i9, aD, ja, dj, jb, jc, dk, jd, je, jf int32
	var jg, jh, ji, dl, jj, jk, jl, jm, jn, dm, jo, bK, jp, bL, jq, bM int32
	var jr, js, jt, ju, jv, bN, jw, jx, jy, bO, dn, do, jz, jA, jB, jC int32
	var jD, jE, jF, bP, jG, bQ, jH, jI, jJ, aE, aF, bR, jK, dp, jL, jM int32
	var X, jN, jO, jP, dq, dr, jQ, jR, ds, jS, jT, dt, du, jU, jV, jW int32
	var jX, jY, jZ, bS, j0, j1, j2, dv, j3, bT, j4, I, j5, bU, j6, j7 int32
	var j8, j9, ka, dw, kb, kc, dx, dy, kd, ke, kf, kg, kh, ki, kj, dz int32
	var kk, kl, dA, km, dB, aG, Y, kn, ko, dC, kp, kq, kr, ks, kt, ku int32
	var kv, kw, kx, dD, ky, kz, kA, dE, kB, aH, kC, kD, kE, kF, bV, bW int32
	var kG, bX, kH, kI, kJ, kK, kL, bY, kM, kN, kO, bZ, dF, dG, kP, kQ int32
	var kR, kS, kT, kU, kV, b0, kW, b1, kX, kY, kZ, aI, aJ, b2, k0, dH int32
	var k1, k2, Z, k3, k4, k5, dI, dJ, k6, k7, dK, k8, k9, dL, dM, la int32
	var lb, lc, ld, le, lf, b3, lg, lh, li, dN, lj, dO, F, D, lk, ll int32
	var aK, lm, b4, ln, lo, lp, lq, lr, aa, ls, lt, lu, lv, lw, aL, aM int32
	var aN, ab, dP, lx, ly, lz, lA, lB, lC, lD, b5, lE, lF, dQ, lG, lH int32
	var O, dR, lI, lJ, dS, dT, lK, lL, b6, lM, lN, lO, b7, b8, b9, lP int32
	var ca, lQ, lR, lS, dU, dV, dW, dX, dY, lT, lU, lV, lW, lX, lY, ac int32
	var lZ, l3, l4, l5, cb, dZ, d0, cc, cd, ce, l6, l7, l8, aO, aP, l9 int32
	var ma, mb, d1, aQ, aR, aS, aT, aU, aV, aW, mc, d2, cf, d3, d4, d5 int32
	var d6, d7, d8, d9, md, cg, ch, me, mf, ea, aX, eb, ec, ed, ee, ef int32
	var eg, eh, ei, ej, mg, mh, aY, mi, mj, mk, B, ml, ek, el, mm, mn int32
	var j, k, l, n, o, p, q, r, s, t, u, mo, mp, mq, mr, ms int32
	var mt, C, mu, mv, mw int32
	var mx, em, en, eo, ci float64
	var ep, my, mz int64
	_, _, _ = jR, k7, lQ
	E = 0
	eq = m.G1
	if eq == 2 {
		goto v
	}
	J = l0
	K = l1
	P = l2
	ad = E
	cj = E
	ae = E
	ck = E
	af = E
	ag = E
	ah = E
	aZ = E
	ai = E
	aj = E
w:
	eI = m.G1
	if eI == 2 {
		goto x
	}
	h = E
y:
	eP = m.G1
	if eP == 0 {
		goto z
	}
	ak = cj
	z = ck
A:
	eR = m.G1
	if eR == 0 {
		goto B
	}
	al = ak
	e = aZ
C:
	eU = m.G1
	cm = 0
	if base.B2i32(eU == cm)|base.B2i32(h == cm) != 0 {
		goto D
	}
	a0 = al
E:
	eX = m.G1
	if eX == 0 {
		goto F
	}
	cn = a0
	i = ai
G:
	d = J
	a1 = ad
	L = cn
	a2 = ae
	co = af
	Q = ag
	R = ah
	G = aj
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = m.G1
	if eY == 0 {
		goto I
	}
	am = a1
	g = L
	c = a2
	f = co
J:
	e0 = m.G1
	if e0 == 0 {
		goto K
	}
	an = am
	S = Q
	T = R
L:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(h == 1) != 0 {
		goto M
	}
	a5 = an
N:
	e7 = m.G1
	if e7 != 0 {
		goto O
	}
	ao = base.B2i32(a5 == 0)
P:
	e8 = m.G1
	if e8 == 0 {
		goto Q
	}
	A = ao
	v = S
	w = T
	x = G
R:
	fc = m.G1
	if fc == 0 {
		goto S
	}
T:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(h == 2) != 0 {
		goto U
	}
	bb = A
V:
	fQ = m.G1
	if fQ == 0 {
		F = d
		D = bb
		goto b
	}
	bc = bb
W:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(h == 3) != 0 {
		goto X
	}
	be = bc
Y:
	gl = m.G1
	if gl == 0 {
		F = d
		D = be
		goto b
	}
	bf = be
Z:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(h == 4) != 0 {
		goto aa
	}
	bj = bf
ab:
	g2 = m.G1
	if g2 == 0 {
		F = d
		D = bj
		goto b
	}
	bk = bj
ac:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(h == 5) != 0 {
		goto ad
	}
	bl = bk
ae:
	g6 = m.G1
	if g6 == 0 {
		F = d
		D = bl
		goto b
	}
	bm = bl
af:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(h == 6) != 0 {
		goto ag
	}
	bv = bm
ah:
	hG = m.G1
	if hG == 0 {
		F = d
		D = bv
		goto b
	}
	bw = bv
ai:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(h == 7) != 0 {
		goto aj
	}
	bC = bw
ak:
	im = m.G1
	if im == 0 {
		F = d
		D = bC
		goto b
	}
	bD = bC
al:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(h == 8) != 0 {
		goto am
	}
	bH = bD
an:
	iS = m.G1
	if iS == 0 {
		F = d
		D = bH
		goto b
	}
	bI = bH
ao:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(h == 9) != 0 {
		goto ap
	}
	bK = bI
aq:
	jp = m.G1
	if jp == 0 {
		F = d
		D = bK
		goto b
	}
	bL = bK
ar:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(h == 10) != 0 {
		goto as
	}
	bT = bL
at:
	j4 = m.G1
	if j4 == 0 {
		F = d
		D = bT
		goto b
	}
	I = bT
au:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(h == 11) != 0 {
		goto av
	}
	aH = d
aw:
	kC = m.G1
	if kC == 0 {
		goto ax
	}
ay:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(h == 12) != 0 {
		goto az
	}
aA:
	kF = m.G1
	if kF == 0 {
		goto aB
	}
	bV = aH
	bW = I
aC:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(h == 13) != 0 {
		goto aD
	}
	dO = bW
aE:
	F = bV
	D = dO
b:
	lk = m.G1
	if lk == 0 {
		goto aF
	}
	aK = c
aG:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(h == 14) != 0 {
		goto aH
	}
aI:
	cb = F
	dZ = D
	d0 = aK
	cc = v
	cd = w
	ce = x
aJ:
	l6 = m.G1
	if l6 == 0 {
		goto aK
	}
	aO = dZ
	aP = d0
aL:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(h == 15) != 0 {
		goto aM
	}
	d1 = f
aN:
	aQ = cb
	aR = aO
	aS = aP
	aT = d1
	aU = cc
	aV = cd
	aW = ce
e:
	mc = m.G1
	if g != 0 {
		goto aO
	}
	d2 = 1
aP:
	if d2 == 0 {
		d = aQ
		a1 = aR
		L = g
		a2 = aS
		co = aT
		Q = aU
		R = aV
		G = aW
		goto H
	}
	cf = aQ
	d3 = aR
	d4 = g
	d5 = aS
	d6 = aT
	d7 = aU
	d8 = aV
	d9 = aW
aQ:
	md = m.G1
	if md == 0 {
		goto aR
	}
	ea = d4
aS:
	aX = cf
	eb = d3
	ec = ea
	ed = d5
	ee = d6
	ef = d7
	eg = d8
	eh = e
	ei = i
	ej = d9
aT:
	mg = m.G1
	if mg == 0 {
		goto aU
	}
	aY = ec
aV:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(h == 16) != 0 {
		goto aW
	}
	B = aY
aX:
	ml = m.G1
	if ml == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 52
	eu = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(y)))
	ew = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ez = *(*int32)(unsafe.Add(a, uint32(y)+20))
	eA = *(*int32)(unsafe.Add(a, uint32(y)+24))
	eB = *(*int32)(unsafe.Add(a, uint32(y)+28))
	eC = *(*int32)(unsafe.Add(a, uint32(y)+32))
	eD = *(*int32)(unsafe.Add(a, uint32(y)+36))
	eE = *(*int32)(unsafe.Add(a, uint32(y)+40))
	eF = *(*int32)(unsafe.Add(a, uint32(y)+44))
	eG = *(*int32)(unsafe.Add(a, uint32(y)+48))
	eH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	J = ev
	K = eH
	P = ew
	ad = ey
	cj = ex
	ae = ez
	ck = eA
	af = eB
	ag = eC
	ah = eD
	aZ = eE
	ai = eF
	aj = eG
	goto w
a:
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = u
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms + 4
	mt = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(C))) = j
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = t
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw + 52
	m.StepsLeft = b
	return 0
x:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 4
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	h = eO
	goto y
z:
	eQ = m.G0
	cl = eQ - 32
	m.G0 = cl
	ak = base.B2i32(K == 0)
	z = cl
	goto A
B:
	if ak != 0 {
		aX = J
		eb = ad
		ec = ak
		ed = ae
		ee = af
		ef = ag
		eg = ah
		eh = aZ
		ei = ai
		ej = aj
		goto aT
	}
	eS = *(*int32)(unsafe.Add(a, uint32(K+28)))
	eT = base.I32_div_s(eS, int32(2))
	al = eT
	e = J + 212
	goto C
D:
	m.StepsLeft = b - 1
	eV = Fn7446(m, 18072140, al)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		j = J
		k = ad
		l = al
		n = ae
		o = af
		p = ag
		q = ah
		r = e
		s = ai
		t = aj
		u = 0
		goto a
	}
	a0 = eV
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	cn = K
	i = J + 148
	goto G
I:
	a3 = *(*int32)(unsafe.Add(a, uint32(L+32)))
	if a3 == 0 {
		cf = d
		d3 = a1
		d4 = a3
		d5 = a2
		d6 = L
		d7 = Q
		d8 = R
		d9 = G
		goto aQ
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(a3+32)))
	cp = *(*int32)(unsafe.Add(a, uint32(L+24)))
	am = base.B2i32(cp == 0)
	g = eZ
	c = cp
	f = L
	goto J
K:
	if am != 0 {
		aQ = d
		aR = am
		aS = c
		aT = f
		aU = Q
		aV = R
		aW = G
		goto e
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)))
	switch int32(uint32(e1)>>8)&127 - 59 {
	case 0, 1, 2, 3, 4, 9, 42, 50, 51, 52:
		a4 = 1
		goto aZ
	default:
	}
	a4 = 0
aZ:
	e2 = base.B2i32(a4 == 0)
	if a4 == 0 {
		aQ = d
		aR = e2
		aS = c
		aT = f
		aU = Q
		aV = R
		aW = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = c
	e3 = *(*int32)(unsafe.Add(a, uint32(e)))
	an = e3
	S = z + 28
	T = z + 24
	goto L
M:
	m.StepsLeft = b - 1
	e5 = Fn7469(m, an, S, T)
	a = m.M
	b = m.StepsLeft
	cq = 1
	e6 = m.G1
	if e6 == cq {
		j = d
		k = an
		l = g
		n = c
		o = f
		p = S
		q = T
		r = e
		s = i
		t = G
		u = cq
		goto a
	}
	a5 = e5
	goto N
O:
	ao = a5
	goto P
Q:
	if ao != 0 {
		cb = d
		dZ = ao
		d0 = c
		cc = S
		cd = T
		ce = G
		goto aJ
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	cr = int32(uint32(e9)>>8) & 127
	fa = *(*int32)(unsafe.Add(a, uint32(i)))
	cs = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if cs != 0 {
		goto a0
	}
	ct = -1
a1:
	A = cr
	v = ct
	w = fa
	x = cr - 59
	goto R
a0:
	fb = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = fb >> 15
	goto a1
S:
	switch x {
	case 0:
	case 1:
		bc = A
		goto W
	case 2:
		bf = A
		goto Z
	case 3:
		bk = A
		goto ac
	case 4:
		bV = d
		bW = A
		goto aC
	default:
		I = A
		goto au
	case 9:
		bw = A
		goto ai
	case 42:
		bm = A
		goto af
	case 50:
		bD = A
		goto al
	case 51:
		bL = A
		goto ar
	case 52:
		bI = A
		goto ao
	}
	goto T
U:
	a6 = 0
	fe = m.G1
	if fe == 2 {
		goto a2
	}
	N = c
	cu = a6
	cv = a6
a3:
	fm = m.G1
	if fm == 2 {
		goto a4
	}
	a8 = a6
a5:
	ft = m.G1
	if ft == 0 {
		goto a6
	}
	ap = cu
	a9 = cv
a7:
	fw = m.G1
	cw = 0
	if base.B2i32(fw == cw)|base.B2i32(a8 == cw) != 0 {
		goto a8
	}
	U = ap
a9:
	fz = m.G1
	fA = m.G1
	if fA != 0 {
		goto ba
	}
	fB = *(*int32)(unsafe.Add(a, uint32(N+28)))
	cx = base.B2i32(fB == 0)
bb:
	if cx != 0 {
		goto bc
	}
	cy = 1
bd:
	if cy != 0 {
		goto be
	}
	cB = U
bf:
	fF = m.G1
	if fF == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fP = m.G1
	if fP == 1 {
		j = d
		k = A
		l = g
		n = c
		o = f
		p = v
		q = w
		r = e
		s = i
		t = x
		u = 2
		goto a
	}
	bb = cE
	goto V
a2:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 12
	fi = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(a7)))
	fk = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	N = fj
	cu = fl
	cv = fk
	goto a3
g:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = cD
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = N
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = a9
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 12
	cE = 0
	goto f
a4:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	a8 = fs
	goto a5
a6:
	fu = *(*int32)(unsafe.Add(a, uint32(N+32)))
	fv = *(*int32)(unsafe.Add(a, uint32(N+24)))
	ap = fv
	a9 = fu
	goto a7
a8:
	m.StepsLeft = b - 1
	fx = Fn3274(m, ap, a9)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		cC = ap
		cD = 0
		goto g
	}
	U = fx
	goto a9
ba:
	cx = N
	goto bb
bc:
	cy = fz
	goto bd
be:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(a8 == 1) != 0 {
		goto bh
	}
	cA = U
bi:
	cB = cA
	goto bf
bh:
	m.StepsLeft = b - 1
	fD = Fn7244(m, U)
	a = m.M
	b = m.StepsLeft
	cz = 1
	fE = m.G1
	if fE == cz {
		cC = U
		cD = cz
		goto g
	}
	cA = fD
	goto bi
bg:
	cE = cB
	goto f
X:
	fS = m.G1
	if fS == 2 {
		goto bj
	}
	aq = c
	em = float64(0)
bk:
	fY = m.G1
	if fY == 2 {
		goto bl
	}
	cG = 0
bm:
	f5 = m.G1
	if f5 == 0 {
		goto bn
	}
	bd = aq
	ci = em
bo:
	f7 = m.G1
	cI = 0
	if base.B2i32(f7 == cI)|base.B2i32(cG == cI) != 0 {
		goto bp
	}
	cJ = bd
bq:
	ga = m.G1
	if ga == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gk = m.G1
	if gk == 1 {
		j = d
		k = bc
		l = g
		n = c
		o = f
		p = v
		q = w
		r = e
		s = i
		t = x
		u = 3
		goto a
	}
	be = cL
	goto Y
bj:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 12
	fW = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(cF)))
	mx = *(*float64)(unsafe.Add(a, uint32(cF)+4))
	aq = fX
	em = mx
	goto bk
bs:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = 0
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = bd
	*(*float64)(unsafe.Add(a, uint32(cK)+4)) = ci
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 12
	cL = 0
	goto h
bl:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	cG = f4
	goto bm
bn:
	f6 = *(*int32)(unsafe.Add(a, uint32(aq+24)))
	m.StepsLeft = b - 1
	en = Fn8407(m, f6, 0)
	a = m.M
	b = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, uint32(aq+28)))
	if cH != 0 {
		goto bt
	}
	eo = en
bu:
	bd = cH
	ci = eo
	goto bo
bt:
	eo = base.F64_neg(en)
	goto bu
bp:
	m.StepsLeft = b - 1
	f8 = Fn5882(m, ci)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		goto bs
	}
	cJ = f8
	goto bq
br:
	cL = cJ
	goto h
aa:
	ar = 0
	gn = m.G1
	if gn == 2 {
		goto bv
	}
	H = c
	cM = ar
	cN = ar
	cO = ar
bw:
	gx = m.G1
	if gx == 2 {
		goto bx
	}
	bg = ar
by:
	gE = m.G1
	if gE == 0 {
		goto bz
	}
	at = cM
	bh = cN
	bi = cO
bA:
	gI = m.G1
	cP = 0
	if base.B2i32(gI == cP)|base.B2i32(bg == cP) != 0 {
		goto bB
	}
	V = at
bC:
	gL = m.G1
	gM = m.G1
	if gM != 0 {
		goto bD
	}
	gN = *(*int32)(unsafe.Add(a, uint32(H+28)))
	cQ = base.B2i32(gN == 0)
bE:
	if cQ != 0 {
		goto bF
	}
	cR = 1
bG:
	if cR != 0 {
		goto bH
	}
	cU = V
bI:
	gR = m.G1
	if gR == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	g1 = m.G1
	if g1 == 1 {
		j = d
		k = bf
		l = g
		n = c
		o = f
		p = v
		q = w
		r = e
		s = i
		t = x
		u = 4
		goto a
	}
	bj = cX
	goto ab
bv:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 16
	gs = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(as)))
	gu = *(*int32)(unsafe.Add(a, uint32(as)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(as)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(as)+4))
	H = gt
	cM = gw
	cN = gu
	cO = gv
	goto bw
j:
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = cW
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 4
	gX = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(au))) = H
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bi
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 16
	cX = 0
	goto i
bx:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	bg = gD
	goto by
bz:
	gF = *(*int32)(unsafe.Add(a, uint32(H+32)))
	gG = *(*int32)(unsafe.Add(a, uint32(H+36)))
	gH = *(*int32)(unsafe.Add(a, uint32(H+24)))
	at = gH
	bh = gF
	bi = gG
	goto bA
bB:
	m.StepsLeft = b - 1
	gJ = Fn7247(m, at, bh, bi)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		cV = at
		cW = 0
		goto j
	}
	V = gJ
	goto bC
bD:
	cQ = H
	goto bE
bF:
	cR = gL
	goto bG
bH:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(bg == 1) != 0 {
		goto bK
	}
	cT = V
bL:
	cU = cT
	goto bI
bK:
	m.StepsLeft = b - 1
	gP = Fn7244(m, V)
	a = m.M
	b = m.StepsLeft
	cS = 1
	gQ = m.G1
	if gQ == cS {
		cV = V
		cW = cS
		goto j
	}
	cT = gP
	goto bL
bJ:
	cX = cU
	goto i
ad:
	m.StepsLeft = b - 1
	g4 = Fn7248(m, c)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		j = d
		k = bk
		l = g
		n = c
		o = f
		p = v
		q = w
		r = e
		s = i
		t = x
		u = 5
		goto a
	}
	bl = g4
	goto ae
ag:
	bn = 0
	g8 = m.G1
	if g8 == 2 {
		goto bM
	}
	bp = c
	cY = bn
	cZ = bn
bN:
	hg = m.G1
	if hg == 2 {
		goto bO
	}
	c0 = bn
bP:
	hn = m.G1
	if hn == 0 {
		goto bQ
	}
	av = bp
	br = cY
	bs = cZ
bR:
	hr = m.G1
	c1 = 0
	if base.B2i32(hr == c1)|base.B2i32(c0 == c1) != 0 {
		goto bS
	}
	aw = av
bT:
	hu = m.G1
	if hu == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	hF = m.G1
	if hF == 1 {
		j = d
		k = bm
		l = g
		n = c
		o = f
		p = v
		q = w
		r = e
		s = i
		t = x
		u = 6
		goto a
	}
	bv = bu
	goto ah
bM:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 12
	hc = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(bo)))
	he = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	bp = hd
	cY = hf
	cZ = he
	goto bN
bV:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = 0
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = av
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = br
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 12
	bu = 0
	goto c
bO:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 4
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	c0 = hm
	goto bP
bQ:
	bq = *(*int32)(unsafe.Add(a, uint32(bp+24)))
	ho = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	hp = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	hq = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	av = hq
	br = hp
	bs = ho
	goto bR
bS:
	m.StepsLeft = b - 1
	hs = Fn7931(m, bs, br, av)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		goto bV
	}
	aw = hs
	goto bT
bU:
	if aw&1 == 0 {
		m.StepsLeft = b - 1
		hv = Fn7939(m, aw)
		a = m.M
		b = m.StepsLeft
		bu = hv
		goto c
	}
	bu = aw<<8 | 14
	goto c
aj:
	ax = 0
	hI = m.G1
	if hI == 2 {
		goto bW
	}
	W = c
	c2 = ax
	c3 = ax
	c4 = ax
bX:
	hR = m.G1
	if hR == 2 {
		goto bY
	}
	bx = ax
bZ:
	hY = m.G1
	if hY == 0 {
		goto b0
	}
	az = c2
	bz = c3
	bA = c4
b1:
	h2 = m.G1
	c5 = 0
	if base.B2i32(h2 == c5)|base.B2i32(bx == c5) != 0 {
		goto b2
	}
	bB = az
b3:
	h5 = m.G1
	if h5 == 0 {
		goto b4
	}
	aA = W
b5:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(bx == 1) != 0 {
		goto b6
	}
	c8 = aA
b7:
	ia = m.G1
	if ia == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	il = m.G1
	if il == 1 {
		j = d
		k = bw
		l = g
		n = c
		o = f
		p = v
		q = w
		r = e
		s = i
		t = x
		u = 7
		goto a
	}
	bC = dc
	goto ak
bW:
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL - 16
	hM = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(hM)))
	hN = *(*int32)(unsafe.Add(a, uint32(ay)))
	hO = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	hP = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	hQ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	W = hN
	c2 = hQ
	c3 = hO
	c4 = hP
	goto bX
l:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = db
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = c9
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bA
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 16
	dc = 0
	goto k
bY:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	bx = hX
	goto bZ
b0:
	by = *(*int32)(unsafe.Add(a, uint32(W+24)))
	hZ = *(*int32)(unsafe.Add(a, uint32(by+12)))
	h0 = *(*int32)(unsafe.Add(a, uint32(by+8)))
	h1 = *(*int32)(unsafe.Add(a, uint32(by+4)))
	az = h1
	bz = hZ
	bA = h0
	goto b1
b2:
	m.StepsLeft = b - 1
	h3 = Fn7540(m, bz, bA, az)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		c9 = W
		da = az
		db = 0
		goto l
	}
	bB = h3
	goto b3
b4:
	h6 = *(*int32)(unsafe.Add(a, uint32(W+28)))
	aA = h6
	goto b5
b6:
	c6 = 0
	m.StepsLeft = b - 1
	h8 = Fn6968(m, bB, aA, c6, c6)
	a = m.M
	b = m.StepsLeft
	c7 = 1
	h9 = m.G1
	if h9 == c7 {
		c9 = aA
		da = bB
		db = c7
		goto l
	}
	c8 = h8
	goto b7
b8:
	dc = c8
	goto k
am:
	io = m.G1
	if io == 2 {
		goto b9
	}
	bE = c
ca:
	iv = m.G1
	if iv == 2 {
		goto cb
	}
	dd = 0
cc:
	iC = m.G1
	if iC == 0 {
		goto cd
	}
	aC = bE
ce:
	iD = m.G1
	df = 0
	if base.B2i32(iD == df)|base.B2i32(dd == df) != 0 {
		goto cf
	}
	dg = aC
cg:
	iG = m.G1
	if iG == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	iR = m.G1
	if iR == 1 {
		j = d
		k = bD
		l = g
		n = c
		o = f
		p = v
		q = w
		r = e
		s = i
		t = x
		u = 8
		goto a
	}
	bH = bG
	goto an
b9:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	bE = iu
	goto ca
ci:
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = 0
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	dh = 4
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + dh
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = aC
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + dh
	bG = 0
	goto d
cb:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 4
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	dd = iB
	goto cc
cd:
	bF = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	if !(0 <= bF+1073741824) {
		aC = bF
		goto ce
	}
	de = 1
	bG = bF<<(uint(de)%32) | de
	goto d
cf:
	m.StepsLeft = b - 1
	iE = Fn3263(m, aC)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		goto ci
	}
	dg = iE
	goto cg
ch:
	bG = dg
	goto d
ap:
	iU = m.G1
	if iU == 2 {
		goto cj
	}
	bJ = c
ck:
	i1 = m.G1
	if i1 == 2 {
		goto cl
	}
	di = 0
cm:
	i8 = m.G1
	if i8 == 0 {
		goto cn
	}
	aD = bJ
co:
	ja = m.G1
	dj = 0
	if base.B2i32(ja == dj)|base.B2i32(di == dj) != 0 {
		goto cp
	}
	dk = aD
cq:
	jd = m.G1
	if jd == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	jo = m.G1
	if jo == 1 {
		j = d
		k = bI
		l = g
		n = c
		o = f
		p = v
		q = w
		r = e
		s = i
		t = x
		u = 9
		goto a
	}
	bK = dm
	goto aq
cj:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 4
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	bJ = i0
	goto ck
cs:
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = 0
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	dl = 4
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + dl
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = aD
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + dl
	dm = 0
	goto m
cl:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 4
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	di = i7
	goto cm
cn:
	i9 = *(*int32)(unsafe.Add(a, uint32(bJ+24)))
	aD = i9
	goto co
cp:
	m.StepsLeft = b - 1
	jb = Fn3557(m, aD)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		goto cs
	}
	dk = jb
	goto cq
cr:
	dm = dk
	goto m
as:
	bM = 0
	jr = m.G1
	if jr == 2 {
		goto ct
	}
	bO = c
	dn = bM
	do = bM
cu:
	jz = m.G1
	if jz == 2 {
		goto cv
	}
	bP = bM
cw:
	jG = m.G1
	if jG == 0 {
		goto cx
	}
	aE = bO
	aF = dn
	bR = do
cy:
	jK = m.G1
	dp = 0
	if base.B2i32(jK == dp)|base.B2i32(bP == dp) != 0 {
		goto cz
	}
	X = aE
cA:
	jN = m.G1
	jO = m.G1
	if jO != 0 {
		goto cB
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(X)+2)))
	dq = jP & 48
cC:
	if dq != 0 {
		goto cD
	}
	dr = 1
cE:
	if dr != 0 {
		goto cF
	}
cG:
	jT = m.G1
	if jT == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	j3 = m.G1
	if j3 == 1 {
		j = d
		k = bL
		l = g
		n = c
		o = f
		p = v
		q = w
		r = e
		s = i
		t = x
		u = 10
		goto a
	}
	bT = dv
	goto at
ct:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 12
	jv = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(jv)))
	jw = *(*int32)(unsafe.Add(a, uint32(bN)))
	jx = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	jy = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	bO = jw
	dn = jy
	do = jx
	goto cu
o:
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = du
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 4
	jZ = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = dt
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = bR
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 12
	dv = 0
	goto n
cv:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 4
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	bP = jF
	goto cw
cx:
	bQ = *(*int32)(unsafe.Add(a, uint32(bO+24)))
	jH = *(*int32)(unsafe.Add(a, uint32(bQ+12)))
	jI = *(*int32)(unsafe.Add(a, uint32(bQ+8)))
	jJ = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	aE = jJ
	aF = jH
	bR = jI
	goto cy
cz:
	m.StepsLeft = b - 1
	jL = Fn7676(m, aF, bR, aE)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		dt = aE
		du = 0
		goto o
	}
	X = jL
	goto cA
cB:
	dq = aF
	goto cC
cD:
	dr = jN
	goto cE
cF:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(bP == 1) != 0 {
		goto cI
	}
cJ:
	goto cG
cI:
	m.StepsLeft = b - 1
	jR = Fn7535(m, X)
	a = m.M
	b = m.StepsLeft
	ds = 1
	jS = m.G1
	if jS == ds {
		dt = X
		du = ds
		goto o
	}
	goto cJ
cH:
	dv = X
	goto n
av:
	bU = 0
	j6 = m.G1
	if j6 == 2 {
		goto cK
	}
	dx = bU
	dy = bU
cL:
	kd = m.G1
	if kd == 2 {
		goto cM
	}
	dz = bU
cN:
	kk = m.G1
	if kk == 0 {
		goto cO
	}
	aG = dx
	Y = dy
cP:
	kn = m.G1
	if kn == 0 {
		goto cQ
	}
cR:
	ko = m.G1
	dC = 0
	if base.B2i32(ko == dC)|base.B2i32(dz == dC) != 0 {
		goto cS
	}
cT:
	kq = m.G1
	if kq == 0 {
		goto cU
	}
cV:
	kr = m.G1
	if kr == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	kB = m.G1
	if kB == 1 {
		j = d
		k = I
		l = g
		n = c
		o = f
		p = v
		q = w
		r = e
		s = i
		t = x
		u = 11
		goto a
	}
	aH = dE
	goto aw
cK:
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 - 8
	ka = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(ka)))
	kb = *(*int32)(unsafe.Add(a, uint32(dw)))
	kc = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	dx = kc
	dy = kb
	goto cL
cX:
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = 0
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw + 4
	kx = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = Y
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = aG
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + 8
	dE = 0
	goto p
cM:
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg - 4
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	dz = kj
	goto cN
cO:
	kl = m.G0
	dA = kl - 16
	m.G0 = dA
	if uint32(I) <= 111 {
		goto cY
	}
	dB = 0
cZ:
	aG = dB
	Y = dA
	goto cP
cY:
	km = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[16])))
	dB = km
	goto cZ
cQ:
	if aG != 0 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = I
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn4007(m, 16906799, Y)
	a = m.M
	b = m.StepsLeft
	kp = m.G1
	if kp == 1 {
		goto cX
	}
	goto cT
cU:
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	m.G0 = Y + 16
	dE = aG
	goto p
ax:
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4007(m, 16818105, z)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		j = aH
		k = I
		l = g
		n = c
		o = f
		p = v
		q = w
		r = e
		s = i
		t = x
		u = 12
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	bX = 0
	kH = m.G1
	if kH == 2 {
		goto c0
	}
	bZ = c
	dF = bX
	dG = bX
c1:
	kP = m.G1
	if kP == 2 {
		goto c2
	}
	b0 = bX
c3:
	kW = m.G1
	if kW == 0 {
		goto c4
	}
	aI = bZ
	aJ = dF
	b2 = dG
c5:
	k0 = m.G1
	dH = 0
	if base.B2i32(k0 == dH)|base.B2i32(b0 == dH) != 0 {
		goto c6
	}
	Z = aI
c7:
	k3 = m.G1
	k4 = m.G1
	if k4 != 0 {
		goto c8
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	dI = k5 & 48
c9:
	if dI != 0 {
		goto da
	}
	dJ = 1
db:
	if dJ != 0 {
		goto dc
	}
dd:
	k9 = m.G1
	if k9 == 0 {
		goto de
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	lj = m.G1
	if lj == 1 {
		j = bV
		k = bW
		l = g
		n = c
		o = f
		p = v
		q = w
		r = e
		s = i
		t = x
		u = 13
		goto a
	}
	dO = dN
	goto aE
c0:
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK - 12
	kL = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(kL)))
	kM = *(*int32)(unsafe.Add(a, uint32(bY)))
	kN = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	kO = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	bZ = kM
	dF = kO
	dG = kN
	goto c1
r:
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = dM
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 4
	lf = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = dL
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = b2
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 12
	dN = 0
	goto q
c2:
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS - 4
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	b0 = kV
	goto c3
c4:
	b1 = *(*int32)(unsafe.Add(a, uint32(bZ+24)))
	kX = *(*int32)(unsafe.Add(a, uint32(b1+12)))
	kY = *(*int32)(unsafe.Add(a, uint32(b1+8)))
	kZ = *(*int32)(unsafe.Add(a, uint32(b1+4)))
	aI = kZ
	aJ = kX
	b2 = kY
	goto c5
c6:
	m.StepsLeft = b - 1
	k1 = Fn7676(m, aJ, b2, aI)
	a = m.M
	b = m.StepsLeft
	k2 = m.G1
	if k2 == 1 {
		dL = aI
		dM = 0
		goto r
	}
	Z = k1
	goto c7
c8:
	dI = aJ
	goto c9
da:
	dJ = k3
	goto db
dc:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(b0 == 1) != 0 {
		goto df
	}
dg:
	goto dd
df:
	m.StepsLeft = b - 1
	k7 = Fn7535(m, Z)
	a = m.M
	b = m.StepsLeft
	dK = 1
	k8 = m.G1
	if k8 == dK {
		dL = Z
		dM = dK
		goto r
	}
	goto dg
de:
	dN = Z
	goto q
aF:
	ll = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = ll >> 15
	aK = z + 16
	goto aG
aH:
	b4 = 0
	ln = m.G1
	if ln == 2 {
		goto dh
	}
	aL = w
	aM = v
	aN = 16905448
	ab = aK
	dP = b4
di:
	lx = m.G1
	if lx == 2 {
		goto dj
	}
	b5 = b4
dk:
	lE = m.G1
	if lE == 0 {
		goto dl
	}
	O = dP
	dR = b4
dm:
	lI = m.G1
	if lI == 0 {
		goto dn
	}
do:
	lJ = m.G1
	dS = 0
	if base.B2i32(lJ == dS)|base.B2i32(b5 == dS) != 0 {
		goto dp
	}
	b6 = ab
dq:
	lM = m.G1
	if lM == 0 {
		goto dr
	}
	b7 = aL
	b8 = aM
	b9 = aN
ds:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(b5 == 1) != 0 {
		goto dt
	}
s:
	lS = m.G1
	if lS == 0 {
		goto du
	}
t:
	l5 = m.G1
	if l5 == 1 {
		j = F
		k = D
		l = g
		n = aK
		o = f
		p = v
		q = w
		r = e
		s = i
		t = x
		u = 14
		goto a
	}
	goto aI
dh:
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq - 20
	lr = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(lr)))
	ls = *(*int32)(unsafe.Add(a, uint32(aa)))
	lt = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	lu = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	lv = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	lw = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	aL = ls
	aM = lt
	aN = lu
	ab = lv
	dP = lw
	goto di
u:
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = dY
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX + 4
	lY = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = dU
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = dW
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = dX
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = O
	lZ = m.G2
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l4 + 20
	goto t
dj:
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA - 4
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	b5 = lD
	goto dk
dl:
	lF = m.G0
	dQ = lF - 16
	m.G0 = dQ
	m.StepsLeft = b - 1
	lG = Fn8722(m)
	a = m.M
	b = m.StepsLeft
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	O = dQ
	dR = base.B2i32(lH == 2)
	goto dm
dn:
	if dR != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ab
	goto do
dp:
	dT = 0
	m.StepsLeft = b - 1
	lK = Fn3994(m, dT, aL, aM, aN, ab)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == 1 {
		dU = aL
		dV = aM
		dW = aN
		dX = ab
		dY = dT
		goto u
	}
	b6 = lK
	goto dq
dr:
	lN = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = b6
	lO = *(*int32)(unsafe.Add(a, _consts[62]))
	b7 = lO
	b8 = O + 12
	b9 = lN
	goto ds
dt:
	ca = 1
	m.StepsLeft = b - 1
	lQ = Fn8706(m, b9, b7, ca, b8)
	a = m.M
	b = m.StepsLeft
	lR = m.G1
	if lR == ca {
		dU = b7
		dV = b8
		dW = b9
		dX = b6
		dY = ca
		goto u
	}
	goto s
du:
	m.G0 = O + 16
	goto t
aK:
	l7 = *(*int32)(unsafe.Add(a, uint32(e)))
	l8 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	aO = l8
	aP = l7
	goto aL
aM:
	m.StepsLeft = b - 1
	ma = Fn7461(m, aP, aO, f)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		j = cb
		k = aO
		l = g
		n = aP
		o = f
		p = cc
		q = cd
		r = e
		s = i
		t = ce
		u = 15
		goto a
	}
	d1 = ma
	goto aN
aO:
	d2 = mc
	goto aP
aR:
	cg = cf + 212
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	me = *(*int32)(unsafe.Add(a, uint32(ch+20)))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if !(5 <= uint32(mf)) {
	}
	m.StepsLeft = b - 1
	Fn4609(m, me)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4609(m, ch)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ea = cg
	goto aS
aU:
	mh = *(*int32)(unsafe.Add(a, uint32(aX+204)))
	aY = mh
	goto aV
aW:
	m.StepsLeft = b - 1
	mj = Fn5862(m, aY, 45, 32)
	a = m.M
	b = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		j = aX
		k = eb
		l = aY
		n = ed
		o = ee
		p = ef
		q = eg
		r = eh
		s = ei
		t = ej
		u = 16
		goto a
	}
	B = mj
	goto aX
aY:
	ep = 0
	*(*int64)(unsafe.Add(a, uint32(B+4))) = ep
	*(*int64)(unsafe.Add(a, uint32(B+12))) = ep
	*(*int32)(unsafe.Add(a, uint32(B+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(B))) = 11520
	my = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(B+12))) = my
	mz = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(B+4))) = mz
	*(*int32)(unsafe.Add(a, uint32(B+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(B+24))) = K
	ek = aX + 208
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(B+20))) = el
	*(*int32)(unsafe.Add(a, uint32(ek))) = el + 1
	mm = *(*int32)(unsafe.Add(a, uint32(B)))
	mn = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(B))) = mm&32767 | mn<<15
	m.G0 = z + 32
	m.StepsLeft = b
	return B
}
func Fn6570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, dc, dd, de, df, dg, b2, dh, di, ag, aT, dj, dk, dl, dm, dn int32
	var do, dp, dq, b3, dr, ds, dt, du, dv, d, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, G, b4, aU, g, V, ah, H, b5 int32
	var ai, I, J, K, L, N, dK, dL, dM, dN, dO, dP, dQ, h, dR, dS int32
	var b6, aj, R, dT, b7, W, X, dU, ak, dV, b8, b9, aV, dW, dX, ca int32
	var cb, Y, dY, al, S, dZ, T, Z, aa, d0, cc, ab, ac, d1, d2, d3 int32
	var cd, d4, ce, am, d5, d6, O, cf, cg, ch, c, d7, ci, d8, d9, ea int32
	var aW, cj, aX, ck, cl, cm, cn, l, co, i, n, j, o, cp, cq, cr int32
	var aY, cs, k, eb, ct, D, cu, P, Q, cv, ec, cw, ad, an, ed, ee int32
	var ef, eg, cx, ao, eh, ae, ei, cy, ej, E, aZ, ek, el, a0, ap, a1 int32
	var em, cz, en, eo, ep, eq, er, cA, es, et, aq, a2, eu, ev, ew, ex int32
	var ey, ez, eA, a3, eB, cB, eC, eD, a4, eE, cC, eF, eG, cD, cE, eH int32
	var eI, eJ, eK, eL, eM, cF, eN, eO, eP, eQ, eR, cG, a5, a6, eS, a7 int32
	var F, U, eT, cH, ar, cI, as, at, au, eU, a8, a9, cJ, ba, bb, eV int32
	var eW, av, eX, cK, eY, eZ, e0, e1, e2, cL, e3, e4, aw, bc, e5, e6 int32
	var e7, e8, e9, fa, fb, bd, fc, cM, fd, fe, be, ff, cN, fg, fh, cO int32
	var cP, fi, fj, fk, fl, fm, fn, cQ, fo, fp, fq, fr, fs, cR, ax, ay int32
	var af, az, ft, fu, bf, aA, fv, fw, cS, cT, bg, bh, bi, fx, bj, bk int32
	var bl, cU, bm, bn, bo, bp, bq, br, bs, bt, bu, fy, fz, aB, fA, cV int32
	var fB, fC, fD, fE, fF, cW, fG, fH, aC, bv, fI, fJ, fK, fL, fM, fN int32
	var fO, bw, fP, cX, fQ, fR, bx, fS, cY, fT, fU, cZ, c0, fV, fW, fX int32
	var fY, fZ, f0, c1, f1, f2, f3, f4, f5, by, bz, bA, aD, bB, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, f6, f7, f8, bK, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, f9, ga, gb, aQ, gc, gd, bL, bM, bN, aR int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, ge, gf, c2, bX, c3, gg, gh int32
	var bY, gi, gj, gk, gl, gm, gn, gp, gq, aS, gr, gs, gt, gu, gv, gw int32
	var gx, bZ, gy, c4, gz, gA, b0, gB, b1, gC, gD, c5, c6, gE, gF, gG int32
	var gH, gI, c7, gJ, gK, gL, gM, gN, gO, gP, c8, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, gQ, gR, gS, gT, gU, gV, e int32
	var gW, gX, gY, c9, gZ, da, g0, g1, g2, g3, g4, g5, g6, db, g7, g8 int32
	var g9 int32
	_, _ = fv, gC
	f = 0
	dc = m.G1
	if dc == 2 {
		goto m
	}
	ag = l0
	aT = l1
n:
	dj = m.G1
	dk = m.G1
	if dk == 2 {
		goto o
	}
	b3 = 0
p:
	if base.B2i32(dj == 0)|base.B2i32(b3 == 0) != 0 {
		goto q
	}
	da = ag
r:
	g0 = m.G1
	if g0 == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 8
	dg = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(b2)))
	di = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	ag = dh
	aT = di
	goto n
t:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = 0
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(db))) = ag
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = aT
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 8
	m.StepsLeft = b
	return 0
o:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	b3 = dq
	goto p
q:
	dr = m.G1
	if dr == 2 {
		goto u
	}
	G = aT
	b4 = f
	aU = f
	g = ag
	V = f
	ah = f
	H = f
	b5 = f
	ai = f
	I = f
	J = f
	K = f
	L = f
	N = f
v:
	dK = m.G1
	if dK == 2 {
		goto w
	}
	h = f
x:
	dR = m.G1
	if dR == 0 {
		goto y
	}
	aj = b4
	R = b5
z:
	dT = m.G1
	if dT == 0 {
		goto A
	}
	W = aj
	X = aU
B:
	dU = m.G1
	if dU == 0 {
		goto C
	}
	ak = W
D:
	dV = m.G1
	b8 = 0
	if base.B2i32(dV == b8)|base.B2i32(h == b8) != 0 {
		goto E
	}
	ca = ah
F:
	cb = ak
	Y = ca
G:
	dY = m.G1
	if dY == 0 {
		goto H
	}
	al = cb
	S = ai
I:
	dZ = m.G1
	if dZ == 0 {
		goto J
	}
	T = al
	Z = X
	aa = Y
K:
	d0 = m.G1
	if d0 == 0 {
		goto L
	}
	ab = G
	ac = V
M:
	d1 = m.G1
	if d1|ab == 0 {
		am = ac >> 1
		goto N
	}
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(h == 1) != 0 {
		goto O
	}
	ce = ac
P:
	am = ce
N:
	d5 = m.G1
	if d5 == 0 {
		goto Q
	}
	d6 = m.G1
	if d6 == 0 {
		bL = ab
		bM = T
		bN = Z
		aR = g
		bO = am
		bP = aa
		bQ = H
		bR = S
		bS = I
		bT = J
		bU = K
		bV = L
		bW = N
		goto b
	}
	O = ab
	cf = T
	cg = Z
	ch = am
	c = aa
R:
	d7 = m.G1
	if d7 == 0 {
		goto S
	}
	cl = cf
	cm = cg
	cn = ch
	l = S
	co = I
	i = J
	n = K
	j = L
	o = N
T:
	cp = cl
	cq = cm
	cr = g
	aY = cn
	cs = H
	k = co
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = m.G1
	if eb != 0 {
		goto V
	}
	ct = aY<<2 + O
W:
	D = ct
	cu = cq
	P = cr
	Q = aY
	cv = cs
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = m.G1
	if ec == 0 {
		goto Y
	}
	ad = cu
	an = cv
Z:
	ed = m.G1
	if ed|an == 0 {
		ao = ad >> 1
		goto aa
	}
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(h == 2) != 0 {
		goto ab
	}
	cx = ad
ac:
	ao = cx
aa:
	eh = m.G1
	if eh != 0 {
		goto ad
	}
	ae = base.B2i32(n&base.B2i32(ao == l) == 0)
ae:
	ei = m.G1
	if ei == 0 {
		goto af
	}
	a0 = ao
	ap = P
	a1 = ae
ag:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(h == 3) != 0 {
		goto ah
	}
ai:
	eR = m.G1
	if eR == 0 {
		goto aj
	}
	cG = a0
	a5 = ap
	a6 = a1
ak:
	eS = m.G1
	if eS == 0 {
		goto al
	}
	a7 = cG
	F = a5
	U = a6
c:
	eT = m.G1
	if eT == 0 {
		goto am
	}
	as = D
	at = a7
	au = Q
an:
	eU = m.G1
	if eU == 0 {
		goto ao
	}
	a8 = as
	a9 = at
	cJ = F
	ba = au
	bb = U
ap:
	eV = m.G1
	if eV == 0 {
		goto aq
	}
	av = cJ
ar:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(h == 4) != 0 {
		goto as
	}
at:
	fs = m.G1
	if fs == 0 {
		goto au
	}
	cR = a8
	ax = a9
	ay = av
	af = ba
	az = bb
av:
	ft = m.G1
	if ft == 0 {
		goto aw
	}
	bg = cR
	bh = af
	bi = k
ax:
	fx = m.G1
	if fx == 0 {
		bK = O
		aE = bg
		aF = ax
		aG = ay
		aH = bh
		aI = c
		aJ = az
		aK = l
		aL = bi
		aM = i
		aN = n
		aO = j
		aP = o
		goto d
	}
	bj = O
	bk = bg
	bl = ax
	cU = ay
	bm = bh
	bn = c
	bo = az
	bp = l
	bq = bi
	br = i
	bs = n
	bt = j
	bu = o
ay:
	fy = m.G1
	if fy == 0 {
		goto az
	}
	aB = cU
aA:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(h == 5) != 0 {
		goto aB
	}
aC:
	f5 = m.G1
	if f5 == 0 {
		goto aD
	}
	by = bj
	bz = bk
	bA = bl
	aD = aB
	bB = bm
	bC = bn
	bD = bo
	bE = bp
	bF = bq
	bG = br
	bH = bs
	bI = bt
	bJ = bu
aE:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(h == 6) != 0 {
		goto aF
	}
aG:
	f8 = m.G1
	if f8 == 0 {
		goto aH
	}
	bK = by
	aE = bz
	aF = bA
	aG = aD
	aH = bB
	aI = bC
	aJ = bD
	aK = bE
	aL = bF
	aM = bG
	aN = bH
	aO = bI
	aP = bJ
d:
	f9 = m.G1
	if f9 == 0 {
		goto aI
	}
	aQ = bK
aJ:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(h == 7) != 0 {
		goto aK
	}
aL:
	bL = aQ
	bM = aE
	bN = aF
	aR = aG
	bO = aH
	bP = aI
	bQ = aJ
	bR = aK
	bS = aL
	bT = aM
	bU = aN
	bV = aO
	bW = aP
b:
	ge = m.G1
	if ge == 0 {
		goto aM
	}
	bY = bL
aN:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(h == 8) != 0 {
		goto aO
	}
aP:
	gP = m.G1
	if gP == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	gZ = m.G1
	if gZ == 1 {
		goto t
	}
	da = c9
	goto r
u:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 56
	dv = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(d)))
	dx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dE = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+40))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dH = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dI = *(*int32)(unsafe.Add(a, uint32(d)+52))
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = dJ
	b4 = dx
	aU = dy
	g = dw
	V = dA
	ah = dz
	H = dD
	b5 = dB
	ai = dC
	I = dE
	J = dF
	K = dG
	L = dH
	N = dI
	goto v
a:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = C
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 4
	gV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = B
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 56
	c9 = 0
	goto e
w:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	h = dQ
	goto x
y:
	dS = m.G0
	b6 = dS - 16
	m.G0 = b6
	aj = base.B2i32(g <= 1)
	R = b6
	goto z
A:
	if aj != 0 {
		by = G
		bz = aj
		bA = aU
		aD = g
		bB = V
		bC = ah
		bD = H
		bE = ai
		bF = I
		bG = J
		bH = K
		bI = L
		bJ = N
		goto aE
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	W = b7
	X = base.B2i32(b7&1 == 0)
	goto B
C:
	if X == 0 {
		cb = W
		Y = W >> 1
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = W
	ak = R + 8
	goto D
E:
	b9 = 1
	aV = 0
	m.StepsLeft = b - 1
	dW = Fn7413(m, ak, b9, aV, aV)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == b9 {
		p = G
		q = ak
		r = X
		s = g
		t = V
		u = ah
		v = H
		w = ai
		x = I
		y = J
		z = K
		A = L
		B = N
		C = aV
		goto a
	}
	ca = dW
	goto F
H:
	al = base.B2i32(0 <= Y)
	S = -1
	goto I
J:
	if al != 0 {
		O = G
		cf = al
		cg = X
		ch = V
		c = Y
		goto R
	}
	T = G + 4
	Z = g - 1
	aa = 0 - Y
	goto K
L:
	cc = *(*int32)(unsafe.Add(a, uint32(T)))
	ab = base.B2i32(cc&1 == 0)
	ac = cc
	goto M
O:
	m.StepsLeft = b - 1
	d3 = Fn5895(m, ac)
	a = m.M
	b = m.StepsLeft
	cd = 1
	d4 = m.G1
	if d4 == cd {
		p = ab
		q = T
		r = Z
		s = g
		t = ac
		u = aa
		v = H
		w = S
		x = I
		y = J
		z = K
		A = L
		B = N
		C = cd
		goto a
	}
	ce = d3
	goto P
Q:
	*(*int32)(unsafe.Add(a, _consts[25])) = 58
	bj = 1
	bk = T
	bl = Z
	cU = g
	bm = am
	bn = aa
	bo = H
	bp = S
	bq = I
	br = J
	bs = K
	bt = L
	bu = N
	goto ay
S:
	ci = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ci
	d8 = *(*int32)(unsafe.Add(a, _consts[65]))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8+36)))
	ea = *(*int32)(unsafe.Add(a, uint32(ci+28)))
	if d9 == ea {
		goto aR
	}
	aW = S
aS:
	cj = base.B2i32(aW != -1)
	aX = 1
	ck = c << 2
	cl = ck
	cm = cj
	cn = aX
	l = aW
	co = aX
	i = ck + 18725000
	n = cj & base.B2i32(c != 0)
	j = g - aX
	o = base.B2i32(19 < uint32(c))
	goto T
aR:
	aW = 42
	goto aS
V:
	ct = cp
	goto W
Y:
	cw = *(*int32)(unsafe.Add(a, uint32(D)))
	ad = cw
	an = base.B2i32(cw&1 == 0)
	goto Z
ab:
	m.StepsLeft = b - 1
	ef = Fn5895(m, ad)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		p = O
		q = D
		r = ad
		s = P
		t = Q
		u = c
		v = an
		w = l
		x = k
		y = i
		z = n
		A = j
		B = o
		C = 2
		goto a
	}
	cx = ef
	goto ac
ad:
	ae = an
	goto ae
af:
	if ae != 0 {
		cG = ao
		a5 = P
		a6 = ae
		goto ak
	}
	if o != 0 {
		goto aT
	}
	if int32(1)<<(uint(c)%32)&527248 != 0 {
		*(*int32)(unsafe.Add(a, _consts[25])) = 58
		a7 = -1
		F = P
		U = ae
		goto c
	}
aT:
	if 65 <= uint32(c) {
		goto aU
	}
	switch c - 9 {
	case 0, 10:
		goto aV
	default:
	}
	cy = c << 2
	ej = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[66]))) = 0
	E = ej
f:
	if 65 <= uint32(c) {
		goto aW
	}
	switch c - 9 {
	case 0, 10:
		goto aX
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[66]))) = E
g:
	aZ = base.B2i32(E == 4135)
	if E == 4135 {
		cR = D
		ax = E
		ay = P
		af = Q
		az = aZ
		goto av
	}
	ek = base.B2i32(E == 4136)
	if E == 4136 {
		a7 = ek
		F = P
		U = aZ
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = 58
	el = *(*int32)(unsafe.Add(a, _consts[25]))
	a0 = 0
	ap = el
	a1 = aZ
	goto ag
aU:
	*(*int32)(unsafe.Add(a, _consts[25])) = 28
	E = 4143
	goto f
aV:
	*(*int32)(unsafe.Add(a, _consts[25])) = 28
	E = 4143
	goto f
aW:
	*(*int32)(unsafe.Add(a, _consts[25])) = 28
	goto g
aX:
	*(*int32)(unsafe.Add(a, _consts[25])) = 28
	goto g
ah:
	cz = 0
	en = m.G1
	if en == 2 {
		goto aY
	}
	aq = ap
	a2 = cz
aZ:
	eu = m.G1
	if eu == 2 {
		goto a0
	}
	a3 = cz
a1:
	eB = m.G1
	cB = 0
	if base.B2i32(eB == cB)|base.B2i32(a3 == cB) != 0 {
		goto a2
	}
	a4 = aq
a3:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(a3 == 1) != 0 {
		goto a4
	}
a5:
	eG = m.G1
	if eG == 0 {
		goto a6
	}
a7:
	eQ = m.G1
	if eQ == 1 {
		p = O
		q = D
		r = a0
		s = ap
		t = Q
		u = c
		v = a1
		w = l
		x = k
		y = i
		z = n
		A = j
		B = o
		C = 3
		goto a
	}
	goto ai
aY:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 8
	er = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(cA)))
	et = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	aq = es
	a2 = et
	goto aZ
h:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = cE
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cD
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = a2
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 8
	goto a7
a0:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	a3 = eA
	goto a1
a2:
	m.StepsLeft = b - 1
	eC = Fn4086(m, aq, a2)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		cD = aq
		cE = 0
		goto h
	}
	a4 = eC
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn4116(m, a4)
	a = m.M
	b = m.StepsLeft
	cC = 1
	eF = m.G1
	if eF == cC {
		cD = a4
		cE = cC
		goto h
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, _consts[25])) = 58
	a8 = D
	a9 = 1
	cJ = a5
	ba = Q
	bb = a6
	goto ap
am:
	cH = D + 4
	ar = Q + 1
	cI = base.B2i32(ar != F)
	if ar != F {
		D = cH
		cu = cI
		P = F
		Q = ar
		cv = U
		goto X
	}
	as = cH
	at = cI
	au = ar
	goto an
ao:
	if k != 0 {
		bL = k
		bM = as
		bN = at
		aR = F
		bO = au
		bP = c
		bQ = U
		bR = l
		bS = k
		bT = i
		bU = n
		bV = j
		bW = o
		goto b
	}
	bK = k
	aE = as
	aF = at
	aG = F
	aH = au
	aI = c
	aJ = U
	aK = l
	aL = k
	aM = i
	aN = n
	aO = j
	aP = o
	goto d
aq:
	eW = *(*int32)(unsafe.Add(a, _consts[25]))
	av = eW
	goto ar
as:
	cK = 0
	eY = m.G1
	if eY == 2 {
		goto a8
	}
	aw = av
	bc = cK
a9:
	e5 = m.G1
	if e5 == 2 {
		goto ba
	}
	bd = cK
bb:
	fc = m.G1
	cM = 0
	if base.B2i32(fc == cM)|base.B2i32(bd == cM) != 0 {
		goto bc
	}
	be = aw
bd:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(bd == 1) != 0 {
		goto be
	}
bf:
	fh = m.G1
	if fh == 0 {
		goto bg
	}
bh:
	fr = m.G1
	if fr == 1 {
		p = O
		q = a8
		r = a9
		s = av
		t = ba
		u = c
		v = bb
		w = l
		x = k
		y = i
		z = n
		A = j
		B = o
		C = 4
		goto a
	}
	goto at
a8:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 8
	e2 = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(cL)))
	e4 = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	aw = e3
	bc = e4
	goto a9
i:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = cP
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cO
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = bc
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 8
	goto bh
ba:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	bd = fb
	goto bb
bc:
	m.StepsLeft = b - 1
	fd = Fn4086(m, aw, bc)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		cO = aw
		cP = 0
		goto i
	}
	be = fd
	goto bd
be:
	m.StepsLeft = b - 1
	Fn4116(m, be)
	a = m.M
	b = m.StepsLeft
	cN = 1
	fg = m.G1
	if fg == cN {
		cO = be
		cP = cN
		goto i
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	fu = *(*int32)(unsafe.Add(a, uint32(i)))
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = fu + bf
	aA = 0
	fv = 18725260
	fw = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = fw + bf
	cS = af + bf
	cT = base.B2i32(base.B2i32(af == j) == aA)
	if base.B2i32(af == j) == aA {
		cp = cT
		cq = ax
		cr = ay
		aY = cS
		cs = az
		k = aA
		goto U
	}
	bg = cT
	bh = cS
	bi = aA
	goto ax
az:
	fz = *(*int32)(unsafe.Add(a, _consts[25]))
	aB = fz
	goto aA
aB:
	cV = 0
	fB = m.G1
	if fB == 2 {
		goto bi
	}
	aC = aB
	bv = cV
bj:
	fI = m.G1
	if fI == 2 {
		goto bk
	}
	bw = cV
bl:
	fP = m.G1
	cX = 0
	if base.B2i32(fP == cX)|base.B2i32(bw == cX) != 0 {
		goto bm
	}
	bx = aC
bn:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(bw == 1) != 0 {
		goto bo
	}
bp:
	fU = m.G1
	if fU == 0 {
		goto bq
	}
br:
	f4 = m.G1
	if f4 == 1 {
		p = bj
		q = bk
		r = bl
		s = aB
		t = bm
		u = bn
		v = bo
		w = bp
		x = bq
		y = br
		z = bs
		A = bt
		B = bu
		C = 5
		goto a
	}
	goto aC
bi:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 8
	fF = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(cW)))
	fH = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	aC = fG
	bv = fH
	goto bj
j:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = c0
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = cZ
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = bv
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 8
	goto br
bk:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	bw = fO
	goto bl
bm:
	m.StepsLeft = b - 1
	fQ = Fn4086(m, aC, bv)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		cZ = aC
		c0 = 0
		goto j
	}
	bx = fQ
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn4116(m, bx)
	a = m.M
	b = m.StepsLeft
	cY = 1
	fT = m.G1
	if fT == cY {
		cZ = bx
		c0 = cY
		goto j
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.StepsLeft = b - 1
	Fn8595(m, aD, 2, -1)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		p = by
		q = bz
		r = bA
		s = aD
		t = bB
		u = bC
		v = bD
		w = bE
		x = bF
		y = bG
		z = bH
		A = bI
		B = bJ
		C = 6
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	ga = *(*int32)(unsafe.Add(a, _consts[65]))
	gb = *(*int32)(unsafe.Add(a, uint32(ga+36)))
	aQ = gb
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn8118(m, aQ)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		p = aQ
		q = aE
		r = aF
		s = aG
		t = aH
		u = aI
		v = aJ
		w = aK
		x = aL
		y = aM
		z = aN
		A = aO
		B = aP
		C = 7
		goto a
	}
	goto aL
aM:
	gf = m.G0
	c2 = 16
	bX = gf - c2
	m.G0 = bX
	c3 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = c3
	gg = *(*int32)(unsafe.Add(a, uint32(c3+28)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg+8)))
	m.G0 = bX + c2
	bY = gh
	goto aN
aO:
	gj = m.G1
	if gj == 2 {
		goto bs
	}
	aS = bY
bt:
	gr = m.G1
	if gr == 2 {
		goto bu
	}
	bZ = 0
bv:
	gy = m.G1
	c4 = 0
	if base.B2i32(gy == c4)|base.B2i32(bZ == c4) != 0 {
		goto bw
	}
	b0 = aS
bx:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(bZ == 1) != 0 {
		goto by
	}
k:
	gO = m.G1
	if gO == 1 {
		p = bY
		q = bM
		r = bN
		s = aR
		t = bO
		u = bP
		v = bQ
		w = bR
		x = bS
		y = bT
		z = bU
		A = bV
		B = bW
		C = 8
		goto a
	}
	goto aP
bs:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	aS = gq
	goto bt
l:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = c6
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	c7 = 4
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + c7
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = c5
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + c7
	goto k
bu:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	bZ = gx
	goto bv
bw:
	m.StepsLeft = b - 1
	gz = Fn4015(m, aS, 18088112)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		c5 = aS
		c6 = 0
		goto l
	}
	b0 = gz
	goto bx
by:
	b1 = 1
	m.StepsLeft = b - 1
	gC = Fn8007(m, b0, b1)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == b1 {
		c5 = b0
		c6 = b1
		goto l
	}
	goto k
aQ:
	m.G0 = R + 16
	c8 = 1
	c9 = aR<<(uint(c8)%32) - c8
	goto e
s:
	m.StepsLeft = b
	return da
}
func Fn7123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var u, el, em, en, eo, ep, k, eq, er, es, et, eu, ev, ew, ex, ey int32
	var ez, eA, eB, eC, Y, f, br, cp, bs, cq, ay, az, bt, bu, bv, aA int32
	var aB, eD, eE, eF, eG, eH, eI, eJ, w, eK, cr, bw, bx, by, e, eL int32
	var eM, cs, ct, aC, eN, cu, cv, eO, eP, bz, aD, bA, h, i, v, eQ int32
	var cw, t, g, x, aE, Z, bB, L, eR, eS, aF, eT, cx, eU, eV, j int32
	var eW, aG, eX, aH, eY, aI, eZ, y, aJ, N, e0, bC, e1, e2, e3, e4 int32
	var e5, aa, e6, e7, e8, e9, fa, fb, P, aK, bD, aL, cy, cz, fc, fd int32
	var fe, ff, fg, fh, fi, cA, fj, fk, cB, aM, l, fl, cC, cD, fm, cE int32
	var bE, bF, bG, fn, cF, fo, fp, bH, fq, fr, fs, bI, ft, fu, fv, fw int32
	var fx, fy, fz, ab, fA, fB, fC, cG, cH, fD, cI, fE, aN, aO, fF, bJ int32
	var fG, fH, fI, fJ, fK, ac, fL, fM, fN, fO, fP, fQ, Q, aP, bK, aQ int32
	var cJ, cK, fR, fS, fT, fU, fV, fW, fX, cL, fY, fZ, cM, aR, n, f0 int32
	var cN, cO, f1, cP, bL, bM, bN, f2, cQ, f3, f4, bO, f5, f6, f7, bP int32
	var f8, f9, ga, gb, gc, gd, ge, ad, gf, gg, gh, cR, gi, cS, gj, aS int32
	var ae, gk, bQ, gl, gm, gn, gp, gq, af, gr, gs, gt, gu, gv, gw, R int32
	var aT, bR, aU, cT, cU, gx, gy, gz, gA, gB, gC, gD, cV, gE, gF, cW int32
	var aV, o, gG, cX, cY, gH, cZ, bS, bT, bU, gI, c0, gJ, gK, bV, gL int32
	var gM, gN, bW, gO, gP, gQ, gR, gS, gT, gU, ag, gV, gW, gX, c1, gY int32
	var aW, gZ, c2, aX, aY, g0, bX, g1, g2, g3, g4, g5, ah, g6, g7, g8 int32
	var g9, ha, hb, S, aZ, bY, a0, c3, c4, hc, hd, he, hf, hg, hh, hi int32
	var c5, hj, hk, c6, a1, p, hl, c7, c8, hm, c9, bZ, b0, b1, hn, da int32
	var ho, hp, b2, hq, hr, hs, b3, ht, hu, hv, hw, hx, hy, hz, ai, hA int32
	var hB, hC, db, hD, dc, hE, aj, T, a2, b4, U, hF, b5, aq, a3, ak int32
	var hG, b6, hH, hI, hJ, hK, hL, al, hM, hN, hO, hP, hQ, hR, V, a4 int32
	var b7, a5, dd, de, hS, hT, hU, hV, hW, hX, hY, df, hZ, h0, dg, a6 int32
	var q, h1, dh, di, h2, dj, b8, b9, ca, h3, dk, h4, h5, cb, h6, h7 int32
	var h8, cc, h9, ia, ib, ic, id, ie, ig, am, ih, ii, ij, dl, ik, a7 int32
	var il, a8, ar, im, cd, in, io, ip, iq, ir, an, is, it, iu, iv, iw int32
	var ix, W, a9, ce, ba, dm, dn, iy, iz, iA, iB, iC, iD, iE, do, iF int32
	var iG, dp, bb, r, iH, dq, dr, iI, ds, cf, cg, ch, iJ, dt, iK, iL int32
	var ci, iM, iN, iO, cj, iP, iQ, iR, iS, iT, iU, iV, ao, iW, iX, iY int32
	var du, iZ, dv, i0, bc, ck, dw, dx, dy, i1, dz, dA, dB, cl, as, at int32
	var au, X, i2, i3, dC, i4, bd, dD, dE, i5, i6, i7, dF, be, i8, dG int32
	var dH, dI, dJ, av, bf, bg, bh, bi, bj, i9, bk, dK, dL, dM, dN, dO int32
	var dP, ja, bl, dQ, bm, dR, dS, dT, dU, aw, dV, dW, dX, dY, dZ, cm int32
	var jb, d0, c, O, ap, cn, d1, d2, bn, jc, jd, d3, je, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, jf, eh, ei, b, co, bo int32
	var bp, jg, ej, jh, ji, jj, ax, jk, bq, jl, jm, ek, jn, z, A, B int32
	var C, D, E, F, G, H, I, J, K, jo, jp, jq, jr, js, jt, s int32
	var ju, jv, jw int32
	u = 0
	el = m.G1
	if el == 2 {
		goto v
	}
	Y = l0
	f = l1
	br = l2
	cp = u
	bs = u
	cq = u
	ay = u
	az = u
	bt = u
	bu = u
	bv = u
	aA = u
	aB = u
w:
	eD = m.G1
	if eD == 2 {
		goto x
	}
	w = u
y:
	eK = m.G1
	if eK == 0 {
		goto z
	}
	bx = br
	by = cp
	e = cq
A:
	eL = m.G1
	if eL == 0 {
		goto B
	}
	bz = bx
	aD = by
	bA = bs
	h = bt
	i = bu
	v = bv
C:
	eQ = m.G1
	if eQ == 0 {
		goto D
	}
	cw = aD
	t = aB
E:
	g = bz
	x = cw
	aE = bA
	Z = ay
	bB = az
	L = aA
F:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	eR = m.G1
	if eR == 0 {
		goto G
	}
	aF = bB
H:
	eT = m.G1
	cx = 0
	if base.B2i32(eT == cx)|base.B2i32(w == cx) != 0 {
		goto I
	}
	j = aE
J:
	eW = m.G1
	if eW != 0 {
		goto K
	}
	aG = base.B2i32(uint32(j) < 128)
L:
	eX = m.G1
	if eX == 0 {
		goto M
	}
	aH = aG
N:
	eY = m.G1
	if eY == 0 {
		goto O
	}
	y = x
	aJ = Z
	N = aH
P:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(w == 1) != 0 {
		goto Q
	}
	cI = aJ
R:
	fE = m.G1
	if fE == 0 {
		goto S
	}
	aN = cI
	aO = L
T:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(w == 2) != 0 {
		goto U
	}
	cS = aN
V:
	gj = m.G1
	if gj == 0 {
		goto W
	}
	aS = cS
	ae = aO
X:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(w == 3) != 0 {
		goto Y
	}
	aW = aS
Z:
	gZ = m.G1
	if gZ == 0 {
		goto aa
	}
	aX = y
	aY = j
ab:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(w == 4) != 0 {
		goto ac
	}
	dc = aX
ad:
	hE = m.G1
	if hE == 0 {
		cl = aY
		as = aW
		at = N
		au = ae
		X = N
		goto d
	}
	aj = dc
	T = aY
	a2 = aW
	b4 = N
	U = ae
e:
	hF = m.G1
	if hF == 0 {
		goto ae
	}
	aq = aj
	a3 = a2
	ak = b4
af:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(w == 5) != 0 {
		goto ag
	}
	a7 = a3
ah:
	il = m.G1
	if il == 0 {
		goto ai
	}
	a8 = aq
	ar = T
aj:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(w == 6) != 0 {
		goto ak
	}
	dv = a8
al:
	i0 = m.G1
	if i0 == 0 {
		cl = ar
		as = a7
		at = ak
		au = U
		X = ak
		goto d
	}
	bc = dv
	ck = ar
	dw = a7
	dx = ak
	dy = U
am:
	i1 = m.G1
	if i1 != 0 {
		goto an
	}
	dz = e + 96 + bc
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(ck)
	dA = dz
	dB = bc + 1
ao:
	cl = ck
	as = dw
	at = dA
	au = dy
	X = dB
d:
	i2 = m.G1
	i3 = m.G1
	if i3 != 0 {
		goto ap
	}
	dC = *(*int32)(unsafe.Add(a, uint32(i+8)))
	i4 = *(*int32)(unsafe.Add(a, uint32(v)))
	bd = dC
	dD = base.B2i32(dC == i4)
aq:
	if dD != 0 {
		goto ar
	}
	dE = 1
as:
	if dE != 0 {
		goto at
	}
	be = bd
au:
	i8 = m.G1
	if i8 == 0 {
		goto av
	}
	dI = g
	dJ = at
aw:
	av = dI
	bf = X
	bg = be
	bh = as
	bi = dJ
	bj = au
f:
	i9 = m.G1
	if i9 == 0 {
		dU = av
		aw = bf
		dV = bg
		dW = bh
		dX = bi
		dY = bj
		dZ = t
		cm = base.B2i32(uint32(av) < uint32(h))
		goto ax
	}
	bk = av
	dK = bf
	dL = bg
	dM = bh
	dN = bi
	dO = bj
	dP = t
ay:
	ja = m.G1
	if ja != 0 {
		goto az
	}
	bl = h - bk
	dQ = 47
	if bl < dQ {
		goto aA
	}
	bm = dQ
aB:
	if bm != 0 {
		goto aC
	}
aD:
	dR = bm
	dS = bl
	dT = base.B2i32(47 < bl)
aE:
	dU = bk
	aw = dR
	dV = dS
	dW = dM
	dX = dN
	dY = dO
	dZ = dP
	cm = dT
ax:
	jb = m.G1
	if jb == 0 {
		goto aF
	}
	d7 = dU
	d8 = aw
	d9 = dV
	ea = dW
	eb = dX
	ec = h
	ed = i
	ee = cm
	ef = dY
	eg = dZ
aG:
	jf = m.G1
	if jf == 0 {
		goto aH
	}
	co = f
	bo = d7
	bp = d9
aI:
	jg = m.G1
	if co != 0 {
		goto aJ
	}
	ej = 1
aK:
	if ej == 0 {
		bq = bo
		goto g
	}
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(w == 8) != 0 {
		goto aL
	}
	ax = bo
aM:
	jk = m.G1
	if jk == 0 {
		goto aN
	}
aO:
	bq = ax
g:
	jl = m.G1
	if jl == 0 {
		goto aP
	}
aQ:
	ek = bq
aR:
	jn = m.G1
	if jn == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 52
	ep = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(k)))
	er = *(*int32)(unsafe.Add(a, uint32(k)+8))
	es = *(*int32)(unsafe.Add(a, uint32(k)+12))
	et = *(*int32)(unsafe.Add(a, uint32(k)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ew = *(*int32)(unsafe.Add(a, uint32(k)+28))
	ex = *(*int32)(unsafe.Add(a, uint32(k)+32))
	ey = *(*int32)(unsafe.Add(a, uint32(k)+36))
	ez = *(*int32)(unsafe.Add(a, uint32(k)+40))
	eA = *(*int32)(unsafe.Add(a, uint32(k)+44))
	eB = *(*int32)(unsafe.Add(a, uint32(k)+48))
	eC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Y = eq
	f = eC
	br = er
	cp = es
	bs = et
	cq = eu
	ay = ew
	az = ev
	bt = ex
	bu = ey
	bv = eA
	aA = ez
	aB = eB
	goto w
c:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = K
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 4
	jt = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(s))) = Y
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = J
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 52
	m.StepsLeft = d
	return 0
x:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	w = eJ
	goto y
z:
	cr = m.G0
	bw = cr - 160
	m.G0 = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+92)) = br
	bx = base.B2i32(uint32(f+220) < 6)
	by = cr
	e = bw
	goto A
B:
	if bx == 0 {
		goto aT
	}
aU:
	cs = *(*int32)(unsafe.Add(a, uint32(e)+92))
	ct = 4
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = cs + ct
	aC = *(*int32)(unsafe.Add(a, uint32(cs)))
	eN = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	cu = *(*int32)(unsafe.Add(a, uint32(aC)))
	cv = cu + 12
	eO = *(*int32)(unsafe.Add(a, uint32(cv)))
	eP = *(*int32)(unsafe.Add(a, uint32(aC+ct)))
	bz = eP
	aD = base.B2i32(eO < 2)
	bA = aC
	h = eN
	i = cu
	v = cv
	goto C
aT:
	eM = base.B2i32(f != -223)
	if f != -223 {
		d7 = eM
		d8 = by
		d9 = bs
		ea = ay
		eb = az
		ec = bt
		ed = bu
		ee = bv
		ef = aA
		eg = aB
		goto aG
	}
	goto aU
D:
	if aD != 0 {
		bk = bz
		dK = aD
		dL = bA
		dM = ay
		dN = az
		dO = aA
		dP = aB
		goto ay
	}
	cw = 0
	t = i + 20
	goto E
G:
	if uint32(h) <= uint32(g) {
		av = g
		bf = x
		bg = aE
		bh = Z
		bi = bB
		bj = L
		goto f
	}
	eS = *(*int32)(unsafe.Add(a, uint32(t)))
	aF = eS
	goto H
I:
	m.StepsLeft = d - 1
	eU = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, g, h, i)
	a = m.M
	d = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		z = f
		A = g
		B = x
		C = aE
		D = Z
		E = aF
		F = h
		G = i
		H = v
		I = L
		J = t
		K = 0
		goto c
	}
	j = eU
	goto J
K:
	aG = aF
	goto L
M:
	if aG != 0 {
		bc = x
		ck = j
		dw = Z
		dx = aG
		dy = L
		goto am
	}
	aH = base.B2i32(uint32(j) < 65536)
	goto N
O:
	if aH != 0 {
		aj = x
		T = j
		a2 = Z
		b4 = aH
		U = L
		goto e
	}
	aI = x + 10
	eZ = base.B2i32(47 < aI)
	if 47 < aI {
		aj = x
		T = j
		a2 = eZ
		b4 = aI
		U = L
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = int32(uint32(j) >> 24)
	y = e + 96 + x
	aJ = e + 48
	N = aI
	goto P
Q:
	bC = 0
	e1 = m.G1
	if e1 == 2 {
		goto aV
	}
	P = y
	aK = 5
	bD = 16782976
	aL = aJ
	cy = bC
	cz = bC
aW:
	fc = m.G1
	if fc == 2 {
		goto aX
	}
	cA = bC
aY:
	fj = m.G1
	if fj == 0 {
		goto aZ
	}
	aM = cy
	l = cz
a0:
	fl = m.G1
	if fl == 0 {
		goto a1
	}
	bF = aK
	bG = aM
a2:
	fn = m.G1
	cF = 0
	if base.B2i32(fn == cF)|base.B2i32(cA == cF) != 0 {
		goto a3
	}
	bH = bG
a4:
	fq = m.G1
	if fq == 0 {
		goto a5
	}
a6:
	bI = bH
h:
	ft = m.G1
	if ft == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cH = 1
	fD = m.G1
	if fD == cH {
		z = f
		A = g
		B = y
		C = j
		D = aJ
		E = N
		F = h
		G = i
		H = v
		I = L
		J = t
		K = cH
		goto c
	}
	cI = cG
	goto R
aV:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 24
	e5 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	e7 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	fb = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	P = e6
	aK = e7
	bD = e8
	aL = e9
	cy = fb
	cz = fa
	goto aW
a8:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = 0
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = P
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = bG
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 24
	cG = 0
	goto i
aX:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	cA = fi
	goto aY
aZ:
	fk = m.G0
	cB = fk - 32
	m.G0 = cB
	aM = base.B2i32(P == 0)
	l = cB
	goto a0
a1:
	if aM == 0 {
		goto a9
	}
	cD = aM
ba:
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = P
	fm = 520
	*(*uint16)(unsafe.Add(a, uint32(l)+12)) = uint16(fm)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 4149
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = cE
	if P != 0 {
		goto bb
	}
	bE = cE
bc:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = bE
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bE
	bF = l + 4
	bG = cD
	goto a2
a9:
	cC = -1
	if aK <= 0 {
		bI = cC
		goto h
	}
	cD = cC
	goto ba
bb:
	bE = aK - 1
	goto bc
a3:
	m.StepsLeft = d - 1
	fo = Fn7437(m, bF, bD, aL)
	a = m.M
	d = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		goto a8
	}
	bH = fo
	goto a4
a5:
	if P == 0 {
		bI = bH
		goto h
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fs = 0
	*(*uint8)(unsafe.Add(a, uint32(fr))) = uint8(fs)
	goto a6
a7:
	m.G0 = l + 32
	cG = bI
	goto i
S:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = int32(uint32(j)>>16) & 255
	aN = y + 4
	aO = e + 32
	goto T
U:
	bJ = 0
	fG = m.G1
	if fG == 2 {
		goto bd
	}
	Q = aN
	aP = 3
	bK = 16783014
	aQ = aO
	cJ = bJ
	cK = bJ
be:
	fR = m.G1
	if fR == 2 {
		goto bf
	}
	cL = bJ
bg:
	fY = m.G1
	if fY == 0 {
		goto bh
	}
	aR = cJ
	n = cK
bi:
	f0 = m.G1
	if f0 == 0 {
		goto bj
	}
	bM = aP
	bN = aR
bk:
	f2 = m.G1
	cQ = 0
	if base.B2i32(f2 == cQ)|base.B2i32(cL == cQ) != 0 {
		goto bl
	}
	bO = bN
bm:
	f5 = m.G1
	if f5 == 0 {
		goto bn
	}
bo:
	bP = bO
j:
	f8 = m.G1
	if f8 == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gi = m.G1
	if gi == 1 {
		z = f
		A = g
		B = y
		C = j
		D = aN
		E = N
		F = h
		G = i
		H = v
		I = aO
		J = t
		K = 2
		goto c
	}
	cS = cR
	goto V
bd:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 24
	fK = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(ac)))
	fM = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	Q = fL
	aP = fM
	bK = fN
	aQ = fO
	cJ = fQ
	cK = fP
	goto be
bq:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = 0
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = Q
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = bN
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 24
	cR = 0
	goto k
bf:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	cL = fX
	goto bg
bh:
	fZ = m.G0
	cM = fZ - 32
	m.G0 = cM
	aR = base.B2i32(Q == 0)
	n = cM
	goto bi
bj:
	if aR == 0 {
		goto br
	}
	cO = aR
bs:
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = Q
	f1 = 520
	*(*uint16)(unsafe.Add(a, uint32(n)+12)) = uint16(f1)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 4149
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = cP
	if Q != 0 {
		goto bt
	}
	bL = cP
bu:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = bL
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bL
	bM = n + 4
	bN = cO
	goto bk
br:
	cN = -1
	if aP <= 0 {
		bP = cN
		goto j
	}
	cO = cN
	goto bs
bt:
	bL = aP - 1
	goto bu
bl:
	m.StepsLeft = d - 1
	f3 = Fn7437(m, bM, bK, aQ)
	a = m.M
	d = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		goto bq
	}
	bO = f3
	goto bm
bn:
	if Q == 0 {
		bP = bO
		goto j
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f7 = 0
	*(*uint8)(unsafe.Add(a, uint32(f6))) = uint8(f7)
	goto bo
bp:
	m.G0 = n + 32
	cR = bP
	goto k
W:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = int32(uint32(j)>>8) & 255
	aS = y + 6
	ae = e + 16
	goto X
Y:
	bQ = 0
	gl = m.G1
	if gl == 2 {
		goto bv
	}
	R = aS
	aT = 3
	bR = 16783014
	aU = ae
	cT = bQ
	cU = bQ
bw:
	gx = m.G1
	if gx == 2 {
		goto bx
	}
	cV = bQ
by:
	gE = m.G1
	if gE == 0 {
		goto bz
	}
	aV = cT
	o = cU
bA:
	gG = m.G1
	if gG == 0 {
		goto bB
	}
	bT = aT
	bU = aV
bC:
	gI = m.G1
	c0 = 0
	if base.B2i32(gI == c0)|base.B2i32(cV == c0) != 0 {
		goto bD
	}
	bV = bU
bE:
	gL = m.G1
	if gL == 0 {
		goto bF
	}
bG:
	bW = bV
l:
	gO = m.G1
	if gO == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gY = m.G1
	if gY == 1 {
		z = f
		A = g
		B = y
		C = j
		D = aS
		E = N
		F = h
		G = i
		H = v
		I = ae
		J = t
		K = 3
		goto c
	}
	aW = c1
	goto Z
bv:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 24
	gq = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = *(*int32)(unsafe.Add(a, uint32(af)))
	gs = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(af)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(af)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(af)+16))
	gw = *(*int32)(unsafe.Add(a, uint32(af)+20))
	R = gr
	aT = gs
	bR = gt
	aU = gu
	cT = gw
	cU = gv
	goto bw
bI:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = 0
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = R
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = bU
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 24
	c1 = 0
	goto m
bx:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	cV = gD
	goto by
bz:
	gF = m.G0
	cW = gF - 32
	m.G0 = cW
	aV = base.B2i32(R == 0)
	o = cW
	goto bA
bB:
	if aV == 0 {
		goto bJ
	}
	cY = aV
bK:
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = R
	gH = 520
	*(*uint16)(unsafe.Add(a, uint32(o)+12)) = uint16(gH)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 4149
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = cZ
	if R != 0 {
		goto bL
	}
	bS = cZ
bM:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = bS
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bS
	bT = o + 4
	bU = cY
	goto bC
bJ:
	cX = -1
	if aT <= 0 {
		bW = cX
		goto l
	}
	cY = cX
	goto bK
bL:
	bS = aT - 1
	goto bM
bD:
	m.StepsLeft = d - 1
	gJ = Fn7437(m, bT, bR, aU)
	a = m.M
	d = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		goto bI
	}
	bV = gJ
	goto bE
bF:
	if R == 0 {
		bW = bV
		goto l
	}
	gM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gN = 0
	*(*uint8)(unsafe.Add(a, uint32(gM))) = uint8(gN)
	goto bG
bH:
	m.G0 = o + 32
	c1 = bW
	goto m
aa:
	c2 = j & 255
	*(*int32)(unsafe.Add(a, uint32(e))) = c2
	aX = y + 8
	aY = c2
	goto ab
ac:
	bX = 0
	g1 = m.G1
	if g1 == 2 {
		goto bN
	}
	S = aX
	aZ = 3
	bY = 16783014
	a0 = e
	c3 = bX
	c4 = bX
bO:
	hc = m.G1
	if hc == 2 {
		goto bP
	}
	c5 = bX
bQ:
	hj = m.G1
	if hj == 0 {
		goto bR
	}
	a1 = c3
	p = c4
bS:
	hl = m.G1
	if hl == 0 {
		goto bT
	}
	b0 = aZ
	b1 = a1
bU:
	hn = m.G1
	da = 0
	if base.B2i32(hn == da)|base.B2i32(c5 == da) != 0 {
		goto bV
	}
	b2 = b1
bW:
	hq = m.G1
	if hq == 0 {
		goto bX
	}
bY:
	b3 = b2
n:
	ht = m.G1
	if ht == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hD = m.G1
	if hD == 1 {
		z = f
		A = g
		B = aX
		C = aY
		D = aW
		E = N
		F = h
		G = i
		H = v
		I = ae
		J = t
		K = 4
		goto c
	}
	dc = db
	goto ad
bN:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 24
	g5 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(g5)))
	g6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	g7 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	hb = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	S = g6
	aZ = g7
	bY = g8
	a0 = g9
	c3 = hb
	c4 = ha
	goto bO
b0:
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = 0
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 4
	hz = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = S
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = b1
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 24
	db = 0
	goto o
bP:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 4
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	c5 = hi
	goto bQ
bR:
	hk = m.G0
	c6 = hk - 32
	m.G0 = c6
	a1 = base.B2i32(S == 0)
	p = c6
	goto bS
bT:
	if a1 == 0 {
		goto b1
	}
	c8 = a1
b2:
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = S
	hm = 520
	*(*uint16)(unsafe.Add(a, uint32(p)+12)) = uint16(hm)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 4149
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = c9
	if S != 0 {
		goto b3
	}
	bZ = c9
b4:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = bZ
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bZ
	b0 = p + 4
	b1 = c8
	goto bU
b1:
	c7 = -1
	if aZ <= 0 {
		b3 = c7
		goto n
	}
	c8 = c7
	goto b2
b3:
	bZ = aZ - 1
	goto b4
bV:
	m.StepsLeft = d - 1
	ho = Fn7437(m, b0, bY, a0)
	a = m.M
	d = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		goto b0
	}
	b2 = ho
	goto bW
bX:
	if S == 0 {
		b3 = b2
		goto n
	}
	hr = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hs = 0
	*(*uint8)(unsafe.Add(a, uint32(hr))) = uint8(hs)
	goto bY
bZ:
	m.G0 = p + 32
	db = b3
	goto o
ae:
	b5 = aj + 6
	if 47 < b5 {
		av = g
		bf = aj
		bg = T
		bh = a2
		bi = b5
		bj = U
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = int32(uint32(T)>>8) & 255
	aq = e + 96 + aj
	a3 = e + 80
	ak = b5
	goto af
ag:
	b6 = 0
	hH = m.G1
	if hH == 2 {
		goto b5
	}
	V = aq
	a4 = 5
	b7 = 16782976
	a5 = a3
	dd = b6
	de = b6
b6:
	hS = m.G1
	if hS == 2 {
		goto b7
	}
	df = b6
b8:
	hZ = m.G1
	if hZ == 0 {
		goto b9
	}
	a6 = dd
	q = de
ca:
	h1 = m.G1
	if h1 == 0 {
		goto cb
	}
	b9 = a4
	ca = a6
cc:
	h3 = m.G1
	dk = 0
	if base.B2i32(h3 == dk)|base.B2i32(df == dk) != 0 {
		goto cd
	}
	cb = ca
ce:
	h6 = m.G1
	if h6 == 0 {
		goto cf
	}
cg:
	cc = cb
p:
	h9 = m.G1
	if h9 == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ik = m.G1
	if ik == 1 {
		z = f
		A = g
		B = aq
		C = T
		D = a3
		E = ak
		F = h
		G = i
		H = v
		I = U
		J = t
		K = 5
		goto c
	}
	a7 = dl
	goto ah
b5:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 24
	hL = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = *(*int32)(unsafe.Add(a, uint32(al)))
	hN = *(*int32)(unsafe.Add(a, uint32(al)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(al)+8))
	hP = *(*int32)(unsafe.Add(a, uint32(al)+12))
	hQ = *(*int32)(unsafe.Add(a, uint32(al)+16))
	hR = *(*int32)(unsafe.Add(a, uint32(al)+20))
	V = hM
	a4 = hN
	b7 = hO
	a5 = hP
	dd = hR
	de = hQ
	goto b6
ci:
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = 0
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 4
	ig = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(am))) = V
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = ca
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + 24
	dl = 0
	goto q
b7:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 4
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	df = hY
	goto b8
b9:
	h0 = m.G0
	dg = h0 - 32
	m.G0 = dg
	a6 = base.B2i32(V == 0)
	q = dg
	goto ca
cb:
	if a6 == 0 {
		goto cj
	}
	di = a6
ck:
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = V
	h2 = 520
	*(*uint16)(unsafe.Add(a, uint32(q)+12)) = uint16(h2)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 4149
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = dj
	if V != 0 {
		goto cl
	}
	b8 = dj
cm:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = b8
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b8
	b9 = q + 4
	ca = di
	goto cc
cj:
	dh = -1
	if a4 <= 0 {
		cc = dh
		goto p
	}
	di = dh
	goto ck
cl:
	b8 = a4 - 1
	goto cm
cd:
	m.StepsLeft = d - 1
	h4 = Fn7437(m, b9, b7, a5)
	a = m.M
	d = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		goto ci
	}
	cb = h4
	goto ce
cf:
	if V == 0 {
		cc = cb
		goto p
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h8 = 0
	*(*uint8)(unsafe.Add(a, uint32(h7))) = uint8(h8)
	goto cg
ch:
	m.G0 = q + 32
	dl = cc
	goto q
ai:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = T & 255
	a8 = aq + 4
	ar = e - -64
	goto aj
ak:
	cd = 0
	in = m.G1
	if in == 2 {
		goto cn
	}
	W = a8
	a9 = 3
	ce = 16783014
	ba = ar
	dm = cd
	dn = cd
co:
	iy = m.G1
	if iy == 2 {
		goto cp
	}
	do = cd
cq:
	iF = m.G1
	if iF == 0 {
		goto cr
	}
	bb = dm
	r = dn
cs:
	iH = m.G1
	if iH == 0 {
		goto ct
	}
	cg = a9
	ch = bb
cu:
	iJ = m.G1
	dt = 0
	if base.B2i32(iJ == dt)|base.B2i32(do == dt) != 0 {
		goto cv
	}
	ci = ch
cw:
	iM = m.G1
	if iM == 0 {
		goto cx
	}
cy:
	cj = ci
r:
	iP = m.G1
	if iP == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iZ = m.G1
	if iZ == 1 {
		z = f
		A = g
		B = a8
		C = ar
		D = a7
		E = ak
		F = h
		G = i
		H = v
		I = U
		J = t
		K = 6
		goto c
	}
	dv = du
	goto al
cn:
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq - 24
	ir = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ir)))
	is = *(*int32)(unsafe.Add(a, uint32(an)))
	it = *(*int32)(unsafe.Add(a, uint32(an)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(an)+8))
	iv = *(*int32)(unsafe.Add(a, uint32(an)+12))
	iw = *(*int32)(unsafe.Add(a, uint32(an)+16))
	ix = *(*int32)(unsafe.Add(a, uint32(an)+20))
	W = is
	a9 = it
	ce = iu
	ba = iv
	dm = ix
	dn = iw
	goto co
cA:
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = 0
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 4
	iV = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = W
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = ch
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 24
	du = 0
	goto s
cp:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 4
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	do = iE
	goto cq
cr:
	iG = m.G0
	dp = iG - 32
	m.G0 = dp
	bb = base.B2i32(W == 0)
	r = dp
	goto cs
ct:
	if bb == 0 {
		goto cB
	}
	dr = bb
cC:
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = W
	iI = 520
	*(*uint16)(unsafe.Add(a, uint32(r)+12)) = uint16(iI)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 4149
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = ds
	if W != 0 {
		goto cD
	}
	cf = ds
cE:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = cf
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cf
	cg = r + 4
	ch = dr
	goto cu
cB:
	dq = -1
	if a9 <= 0 {
		cj = dq
		goto r
	}
	dr = dq
	goto cC
cD:
	cf = a9 - 1
	goto cE
cv:
	m.StepsLeft = d - 1
	iK = Fn7437(m, cg, ce, ba)
	a = m.M
	d = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		goto cA
	}
	ci = iK
	goto cw
cx:
	if W == 0 {
		cj = ci
		goto r
	}
	iN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iO = 0
	*(*uint8)(unsafe.Add(a, uint32(iN))) = uint8(iO)
	goto cy
cz:
	m.G0 = r + 32
	du = cj
	goto s
an:
	dA = dx
	dB = bc
	goto ao
ap:
	bd = cl
	dD = at
	goto aq
ar:
	dE = i2
	goto as
at:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(w == 7) != 0 {
		goto cF
	}
	dF = bd
cG:
	be = dF
	goto au
cF:
	m.StepsLeft = d - 1
	i6 = Fn7096(m, g, h, i)
	a = m.M
	d = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		z = f
		A = g
		B = X
		C = bd
		D = as
		E = at
		F = h
		G = i
		H = v
		I = au
		J = t
		K = 7
		goto c
	}
	dF = i6
	goto cG
av:
	dG = g + be
	dH = base.B2i32(X < 47)
	if X < 47 {
		g = dG
		x = X
		aE = be
		Z = as
		bB = dH
		L = au
		goto F
	}
	dI = dG
	dJ = dH
	goto aw
az:
	dR = dK
	dS = dL
	dT = v
	goto aE
aA:
	bm = bl
	goto aB
aC:
	base.MemoryCopy(m, e+96, bk, bm)
	goto aD
aF:
	if 0 <= f {
		goto cH
	}
	switch f + 403 {
	case 0:
		goto cI
	case 1:
		goto cJ
	case 2:
		goto cK
	case 3:
		goto cL
	default:
	case 177:
		goto cM
	case 178:
		goto cN
	case 179:
		goto cO
	case 180:
		goto cP
	case 182:
		goto cQ
	case 183:
		goto cR
	case 184:
		goto cS
	case 185:
		goto cT
	case 186:
		goto cU
	case 187:
		goto cV
	case 188:
		goto cW
	case 189:
		goto cX
	case 191:
		goto cY
	case 192:
		goto cZ
	case 193:
		goto c0
	case 194:
		goto c1
	case 195:
		goto c2
	case 197:
		goto c3
	case 198:
		goto c4
	case 200:
		goto c5
	case 201:
		goto c6
	case 202:
		goto c7
	case 203:
		goto c8
	case 279:
		goto c9
	case 280:
		goto da
	case 281:
		goto db
	case 282:
		goto dc
	case 284:
		goto dd
	case 285:
		goto de
	case 286:
		goto df
	case 287:
		goto dg
	case 289:
		goto dh
	case 290:
		goto di
	case 291:
		goto dj
	case 293:
		goto dk
	case 294:
		goto dl
	case 295:
		goto dm
	case 297:
		goto dn
	case 298:
		goto do
	case 299:
		goto dp
	case 300:
		goto dq
	case 301:
		goto dr
	case 303:
		goto ds
	case 373:
		goto dt
	case 382:
		goto du
	case 387:
		goto dv
	case 388:
		goto dw
	case 389:
		goto dx
	case 390:
		goto dy
	case 391:
		goto dz
	case 392:
		goto dA
	case 397:
		goto dB
	case 398:
		goto dC
	case 401:
		goto dD
	case 402:
		d0 = 16857765
		goto dE
	}
	d0 = 16885663
dE:
	c = d0
a:
	O = Y
	ap = c
t:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if cn != 37 {
		goto dF
	}
	d1 = ap + 1
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	if d2 != 110 {
		d4 = d2
		d5 = d1
		goto u
	}
	if aw != 0 {
		goto dG
	}
dH:
	bn = O + aw
	if cm != 0 {
		goto dI
	}
	d3 = bn
dJ:
	O = d3
	ap = ap + 2
	goto t
cH:
	c = 0
	goto a
cI:
	c = 16805624
	goto a
cJ:
	c = 16841878
	goto a
cK:
	c = 16867208
	goto a
cL:
	c = 16867017
	goto a
c0:
	c = 16901854
	goto a
cM:
	c = 16848031
	goto a
cN:
	c = 16854811
	goto a
cO:
	c = 16799350
	goto a
cP:
	c = 16777279
	goto a
cQ:
	c = 16843366
	goto a
cR:
	c = 16849540
	goto a
cS:
	c = 16940059
	goto a
cT:
	c = 16889545
	goto a
cU:
	c = 16889576
	goto a
cV:
	c = 16940003
	goto a
cW:
	c = 16940035
	goto a
cX:
	c = 16777635
	goto a
cY:
	c = 16867183
	goto a
cZ:
	c = 16801764
	goto a
c1:
	c = 16966292
	goto a
c2:
	c = 16877469
	goto a
c3:
	c = 16860110
	goto a
c4:
	c = 16901937
	goto a
c5:
	c = 16803413
	goto a
c6:
	c = 16883379
	goto a
c7:
	c = 16883347
	goto a
c8:
	c = 16830553
	goto a
c9:
	c = 16837434
	goto a
da:
	c = 16777244
	goto a
db:
	c = 16892367
	goto a
dc:
	c = 16874993
	goto a
dd:
	c = 16838125
	goto a
de:
	c = 16832414
	goto a
df:
	c = 16807570
	goto a
dg:
	c = 16807542
	goto a
dh:
	c = 16894811
	goto a
di:
	c = 16901567
	goto a
dj:
	c = 16803176
	goto a
dk:
	c = 16884080
	goto a
dl:
	c = 16782899
	goto a
dm:
	c = 16782927
	goto a
dn:
	c = 16848530
	goto a
do:
	c = 16909612
	goto a
dp:
	c = 16875508
	goto a
dq:
	c = 16803216
	goto a
dr:
	c = 16803159
	goto a
ds:
	c = 16890493
	goto a
dt:
	c = 16791000
	goto a
du:
	c = 16795926
	goto a
dv:
	c = 16825748
	goto a
dw:
	c = 16825725
	goto a
dx:
	c = 16964993
	goto a
dy:
	c = 16965019
	goto a
dz:
	c = 16964954
	goto a
dA:
	c = 16964926
	goto a
dB:
	c = 16964972
	goto a
dC:
	c = 16779170
	goto a
dD:
	c = 16841159
	goto a
u:
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(d4)
	d6 = 1
	O = O + d6
	ap = d5 + d6
	goto t
dK:
	je = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(je)
	ek = O - Y
	goto aR
dF:
	if cn == 0 {
		goto dK
	}
	d4 = cn
	d5 = ap
	goto u
dG:
	base.MemoryCopy(m, O, e+96, aw)
	goto dH
dI:
	jc = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	*(*uint8)(unsafe.Add(a, uint32(bn)+2)) = uint8(jc)
	jd = int32(*(*uint16)(unsafe.Add(a, _consts[69])))
	*(*uint16)(unsafe.Add(a, uint32(bn))) = uint16(jd)
	d3 = bn + 3
	goto dJ
aH:
	eh = 0
	if eh <= f {
		goto dL
	}
	switch f + 403 {
	case 0:
		goto dM
	case 1:
		goto dN
	case 2:
		goto dO
	case 3:
		goto dP
	default:
	case 177:
		goto dQ
	case 178:
		goto dR
	case 179:
		goto dS
	case 180:
		goto dT
	case 182:
		goto dU
	case 183:
		goto dV
	case 184:
		goto dW
	case 185:
		goto dX
	case 186:
		goto dY
	case 187:
		goto dZ
	case 188:
		goto d0
	case 189:
		goto d1
	case 191:
		goto d2
	case 192:
		goto d3
	case 193:
		goto d4
	case 194:
		goto d5
	case 195:
		goto d6
	case 197:
		goto d7
	case 198:
		goto d8
	case 200:
		goto d9
	case 201:
		goto ea
	case 202:
		goto eb
	case 203:
		goto ec
	case 279:
		goto ed
	case 280:
		goto ee
	case 281:
		goto ef
	case 282:
		goto eg
	case 284:
		goto eh
	case 285:
		goto ei
	case 286:
		goto ej
	case 287:
		goto ek
	case 289:
		goto el
	case 290:
		goto em
	case 291:
		goto en
	case 293:
		goto eo
	case 294:
		goto ep
	case 295:
		goto eq
	case 297:
		goto er
	case 298:
		goto es
	case 299:
		goto et
	case 300:
		goto eu
	case 301:
		goto ev
	case 303:
		goto ew
	case 373:
		goto ex
	case 382:
		goto ey
	case 387:
		goto ez
	case 388:
		goto eA
	case 389:
		goto eB
	case 390:
		goto eC
	case 391:
		goto eD
	case 392:
		goto eE
	case 397:
		goto eF
	case 398:
		goto eG
	case 401:
		goto eH
	case 402:
		ei = 16857765
		goto eI
	}
	ei = 16885663
eI:
	b = ei
b:
	co = base.B2i32(b == 0)
	bo = eh
	bp = b
	goto aI
dL:
	b = 0
	goto b
dM:
	b = 16805624
	goto b
dN:
	b = 16841878
	goto b
dO:
	b = 16867208
	goto b
dP:
	b = 16867017
	goto b
d4:
	b = 16901854
	goto b
dQ:
	b = 16848031
	goto b
dR:
	b = 16854811
	goto b
dS:
	b = 16799350
	goto b
dT:
	b = 16777279
	goto b
dU:
	b = 16843366
	goto b
dV:
	b = 16849540
	goto b
dW:
	b = 16940059
	goto b
dX:
	b = 16889545
	goto b
dY:
	b = 16889576
	goto b
dZ:
	b = 16940003
	goto b
d0:
	b = 16940035
	goto b
d1:
	b = 16777635
	goto b
d2:
	b = 16867183
	goto b
d3:
	b = 16801764
	goto b
d5:
	b = 16966292
	goto b
d6:
	b = 16877469
	goto b
d7:
	b = 16860110
	goto b
d8:
	b = 16901937
	goto b
d9:
	b = 16803413
	goto b
ea:
	b = 16883379
	goto b
eb:
	b = 16883347
	goto b
ec:
	b = 16830553
	goto b
ed:
	b = 16837434
	goto b
ee:
	b = 16777244
	goto b
ef:
	b = 16892367
	goto b
eg:
	b = 16874993
	goto b
eh:
	b = 16838125
	goto b
ei:
	b = 16832414
	goto b
ej:
	b = 16807570
	goto b
ek:
	b = 16807542
	goto b
el:
	b = 16894811
	goto b
em:
	b = 16901567
	goto b
en:
	b = 16803176
	goto b
eo:
	b = 16884080
	goto b
ep:
	b = 16782899
	goto b
eq:
	b = 16782927
	goto b
er:
	b = 16848530
	goto b
es:
	b = 16909612
	goto b
et:
	b = 16875508
	goto b
eu:
	b = 16803216
	goto b
ev:
	b = 16803159
	goto b
ew:
	b = 16890493
	goto b
ex:
	b = 16791000
	goto b
ey:
	b = 16795926
	goto b
ez:
	b = 16825748
	goto b
eA:
	b = 16825725
	goto b
eB:
	b = 16964993
	goto b
eC:
	b = 16965019
	goto b
eD:
	b = 16964954
	goto b
eE:
	b = 16964926
	goto b
eF:
	b = 16964972
	goto b
eG:
	b = 16779170
	goto b
eH:
	b = 16841159
	goto b
aJ:
	ej = jg
	goto aK
aL:
	m.StepsLeft = d - 1
	ji = Fn7102(m, bp)
	a = m.M
	d = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		z = co
		A = bo
		B = d8
		C = bp
		D = ea
		E = eb
		F = ec
		G = ed
		H = ee
		I = ef
		J = eg
		K = 8
		goto c
	}
	ax = ji
	goto aM
aN:
	if ax == 0 {
		bq = ax
		goto g
	}
	base.MemoryCopy(m, Y, bp, ax)
	goto aO
aP:
	jm = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+bq))) = uint8(jm)
	goto aQ
aS:
	m.G0 = e + 160
	m.StepsLeft = d
	return ek
}
func Fn7210(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, eO, eP, eQ, eR, eS, h, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, al, cJ, cK, cL, bf, cM, cN, bg, cO, bh, bi, bj int32
	var bk, e6, e7, e8, e9, fa, fb, fc, q, fd, fe, cP, am, n, ff, fg int32
	var fh, X, bl, fi, fj, cQ, bm, an, bn, bo, Y, bp, fk, cR, cS, ao int32
	var Z, bq, f, aa, d, ab, ap, ac, ad, fl, fm, aq, fn, cT, br, fo int32
	var fp, fq, fr, fs, bs, ft, fu, fv, ar, cU, cV, fw, fx, fy, fz, fA int32
	var fB, fC, cW, fD, cX, as, H, fE, cY, bt, bu, bv, fF, cZ, fG, fH int32
	var at, fI, fJ, c0, c1, c2, fK, c3, fL, c4, fM, fN, fO, fP, fQ, fR int32
	var bw, fS, fT, fU, c5, fV, c, fW, c6, fX, c7, bx, au, c8, fY, by int32
	var c9, da, db, dc, dd, j, k, r, de, o, s, df, dg, fZ, dh, av int32
	var p, l, f0, f1, f2, I, f3, di, ae, J, K, f4, dj, f5, f6, f7 int32
	var f8, f9, bz, ga, gb, gc, aw, bA, dk, gd, ge, gf, gg, gh, gi, gj int32
	var dl, gk, gl, bB, gm, dm, dn, gn, gp, do, gq, gr, gs, gt, gu, gv int32
	var gw, bC, gx, gy, gz, dp, dq, gA, L, gB, dr, ds, gC, dt, G, gD int32
	var du, gE, dv, gF, gG, gH, gI, gJ, bD, gK, gL, gM, bE, af, bF, gN int32
	var gO, gP, gQ, gR, gS, gT, bG, gU, gV, ax, gW, dw, dx, gX, gY, ay int32
	var gZ, g0, bH, g1, g2, dy, g3, dz, g4, dA, dB, dC, g5, g6, g7, g8 int32
	var g9, ha, bI, hb, hc, hd, dD, he, bJ, hf, az, hg, aA, hh, hi, hj int32
	var dE, dF, dG, hk, hl, hm, aB, ag, hn, dH, ho, hp, hq, hr, hs, bK int32
	var ht, hu, hv, aC, bL, bM, hw, hx, hy, hz, hA, hB, hC, hD, dI, dJ int32
	var hE, hF, dK, hG, hH, hI, hJ, hK, hL, hM, bN, hN, hO, hP, dL, hQ int32
	var aD, hR, hS, hT, hU, hV, hW, hX, hY, bO, hZ, h0, h1, h2, h3, h4 int32
	var h5, h6, dM, h7, h8, h9, ia, ib, ic, id, dN, ie, ig, ih, ii, ij int32
	var ik, il, bP, bQ, bR, aE, bS, im, dO, aF, ah, aG, bT, aH, in, bU int32
	var dP, ai, bV, bW, io, ip, aI, iq, aJ, ir, is, it, iu, iv, aK, iw int32
	var ix, iy, iz, aL, bX, bY, bZ, iA, iB, iC, iD, iE, iF, iG, b0, iH int32
	var iI, aM, iJ, dQ, dR, iK, iL, aj, iM, iN, iO, iP, b1, b2, b3, iQ int32
	var iR, dS, iS, dT, iT, dU, dV, dW, dX, dY, iU, iV, iW, iX, iY, iZ int32
	var aN, i0, i1, i2, dZ, i3, b4, i4, b5, d0, b6, N, aO, i5, i6, i7 int32
	var aP, b7, d1, i8, d2, d3, i9, aQ, aR, b8, ja, jb, jc, jd, je, jf int32
	var d4, jg, jh, aS, b9, ji, jj, jk, jl, jm, jn, jo, ca, jp, d5, O int32
	var jq, jr, js, jt, ju, P, jv, jw, jx, jy, jz, jA, Q, d6, d7, d8 int32
	var cb, cc, jB, jC, jD, jE, jF, jG, jH, aT, jI, jJ, cd, jK, aU, aV int32
	var R, jL, d9, jM, ea, jN, jO, ce, jP, S, jQ, eb, ec, ak, T, U int32
	var jR, aW, jS, jT, ed, jU, aX, jV, jW, cf, jX, aY, jY, ee, aZ, jZ int32
	var cg, ef, a0, ch, j0, j1, j2, eg, j3, eh, j4, ci, cj, ck, cl, cm int32
	var cn, j5, j6, j7, j8, j9, ka, V, kb, kc, kd, ei, ke, a1, kf, kg int32
	var ej, kh, ek, ki, el, em, kj, kk, kl, km, kn, ko, en, kp, kq, kr int32
	var eo, ks, co, kt, ep, eq, er, es, ku, et, a2, a3, a4, a5, W, a6 int32
	var a7, a8, a9, ba, bb, kv, eu, ev, kw, cp, cq, ew, cr, kx, cs, ky int32
	var kz, kA, kB, kC, ct, kD, kE, kF, e, ex, ey, kG, kH, kI, kJ, kK int32
	var kL, kM, bc, kN, ez, cu, t, kO, eA, eB, kP, cv, cw, eC, eD, cx int32
	var cy, kQ, eE, kR, kS, eF, eG, kT, eH, eI, bd, kU, kV, cz, kW, cA int32
	var kX, kY, eJ, eK, eL, eM, kZ, be, cB, cC, k0, k1, k2, cD, cE, cF int32
	var cG, k3, k4, k5, k6, k7, k8, cH, k9, la, lb, lc, ld, eN, cI, le int32
	var u, v, w, x, y, z, A, B, C, D, E, F, lf, lg, lh, li int32
	var lj, lk, i, ll, lm, ln int32
	g = 0
	eO = m.G1
	if eO == 2 {
		goto x
	}
	al = l0
	cJ = g
	cK = g
	cL = g
	bf = g
	cM = g
	cN = g
	bg = g
	cO = g
	bh = g
	bi = g
	bj = g
	bk = g
y:
	e6 = m.G1
	if e6 == 2 {
		goto z
	}
	q = g
A:
	fd = m.G1
	if fd == 0 {
		goto B
	}
	am = cJ
	n = cL
C:
	ff = m.G1
	if ff == 0 {
		goto D
	}
	an = al
	bn = cK
	bo = cM
	Y = cN
	bp = cO
E:
	fk = m.G1
	if an != 0 {
		goto F
	}
	cR = 1
G:
	if cR == 0 {
		a2 = an
		a3 = am
		a4 = bn
		a5 = bf
		W = bo
		a6 = bg
		a7 = bp
		a8 = bh
		a9 = bi
		ba = bj
		bb = bk
		goto b
	}
	cS = an
	ao = am
	Z = bn
	bq = bf
	f = bo
	aa = bg
	d = bp
	ab = bh
	ap = bi
	ac = bj
	ad = bk
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = m.G1
	if fl == 0 {
		goto I
	}
	aq = cS
J:
	fn = m.G1
	cT = 0
	if base.B2i32(fn == cT)|base.B2i32(q == cT) != 0 {
		goto K
	}
	c = bq
L:
	fW = m.G1
	if fW == 0 {
		goto M
	}
	da = aq
	db = ao
	dc = Z
	dd = aa
	j = ap
	k = ac
N:
	r = da
	de = db
	o = dc
	s = dd
	df = ab
	dg = ad
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fZ = m.G1
	if fZ == 0 {
		goto P
	}
	av = de
	p = df
	l = dg
Q:
	f0 = m.G1
	if f0 == 0 {
		goto R
	}
	ae = av
	J = s
	K = p
S:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(q == 1) != 0 {
		goto T
	}
	L = r
U:
	gB = m.G1
	if gB == 0 {
		goto V
	}
	G = o
W:
	gD = m.G1
	if G != 0 {
		goto X
	}
	du = 1
Y:
	if du != 0 {
		goto Z
	}
	az = L
aa:
	hg = m.G1
	if hg != 0 {
		goto ab
	}
	aA = G - c
ac:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(q == 3) != 0 {
		goto ad
	}
	dE = az
ae:
	dF = dE
	dG = aA
af:
	hk = m.G1
	if hk == 0 {
		goto ag
	}
	aB = dF
	ag = dG
ah:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(q == 4) != 0 {
		goto ai
	}
	aD = aB
aj:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(q == 5) != 0 {
		goto ak
	}
al:
	il = m.G1
	if il == 0 {
		goto am
	}
	bP = aD
	bQ = ag
	bR = G
	aE = J
	bS = K
f:
	im = m.G1
	if im != 0 {
		goto an
	}
	dO = aE
ao:
	aF = bP
	ah = dO
	aG = bR
	bT = aE
	aH = bS
g:
	in = m.G1
	if in == 0 {
		goto ap
	}
	bU = aF
	dP = ah
	ai = aG
	bV = bT
	bW = aH
aq:
	io = m.G1
	if io == 0 {
		goto ar
	}
	aI = dP
as:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(q == 6) != 0 {
		goto at
	}
	b4 = aI
au:
	i4 = m.G1
	if i4 == 0 {
		goto av
	}
aw:
	b5 = bU
	d0 = b4
	b6 = ai
	N = bV
	aO = bW
ax:
	i5 = m.G1
	if i5 == 0 {
		goto ay
	}
	aQ = b5
	aR = d0
	b8 = b6
az:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(q == 7) != 0 {
		goto aA
	}
	co = aQ
aB:
	kt = m.G1
	if kt == 0 {
		goto aC
	}
	eq = b8
	er = f
	es = d
aD:
	ku = m.G1
	if ku != 0 {
		goto aE
	}
	et = 0
aF:
	a2 = co
	a3 = aR
	a4 = eq
	a5 = c
	W = et
	a6 = N
	a7 = es
	a8 = aO
	a9 = j
	ba = k
	bb = l
b:
	kv = m.G1
	if kv == 0 {
		goto aG
	}
	cq = a2
	ew = a4
aH:
	cr = ew
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(q == 8) != 0 {
		goto aJ
	}
aK:
	ld = m.G1
	if ld == 0 {
		goto aL
	}
aM:
	cI = cq
h:
	le = m.G1
	if le == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 52
	eS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(h)))
	eU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(h)+20))
	eY = *(*int32)(unsafe.Add(a, uint32(h)+24))
	eZ = *(*int32)(unsafe.Add(a, uint32(h)+28))
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+44))
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+48))
	e5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = eT
	cJ = e5
	cK = eU
	cL = eV
	bf = eX
	cM = eW
	cN = eY
	bg = eZ
	cO = e0
	bh = e1
	bi = e2
	bj = e3
	bk = e4
	goto y
a:
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = F
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj + 4
	lk = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = E
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln + 52
	m.StepsLeft = b
	return 0
z:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	q = fc
	goto A
B:
	fe = m.G0
	cP = fe - 16
	m.G0 = cP
	am = base.B2i32(al <= 0)
	n = cP
	goto C
D:
	if am != 0 {
		cI = al
		goto h
	}
	fg = *(*int32)(unsafe.Add(a, _consts[70]))
	fh = *(*int32)(unsafe.Add(a, uint32(fg+20)))
	X = *(*int32)(unsafe.Add(a, uint32(fh+16)))
	bl = *(*int32)(unsafe.Add(a, uint32(X)))
	if bl&8192 != 0 {
		goto aO
	}
	fi = *(*int32)(unsafe.Add(a, uint32(X+20)))
	fj = *(*int32)(unsafe.Add(a, uint32(X+12)))
	cQ = fi
	bm = fj
aP:
	an = base.B2i32(bm <= 0)
	bn = bl
	bo = bm
	Y = X
	bp = cQ
	goto E
aO:
	cQ = X + 12
	bm = int32(uint32(bl)>>15) & 127
	goto aP
F:
	cR = fk
	goto G
I:
	fm = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = fm
	aq = n + 12
	goto J
K:
	br = 0
	fo = m.G1
	if fo == 2 {
		goto aQ
	}
	ar = aq
	cU = br
	cV = br
aR:
	fw = m.G1
	if fw == 2 {
		goto aS
	}
	cW = br
aT:
	fD = m.G1
	if fD == 0 {
		goto aU
	}
	as = cU
	H = cV
aV:
	fE = m.G1
	if fE == 0 {
		goto aW
	}
	bv = as
aX:
	fF = m.G1
	cZ = 0
	if base.B2i32(fF == cZ)|base.B2i32(cW == cZ) != 0 {
		goto aY
	}
	at = H
aZ:
	fI = m.G1
	if fI == 0 {
		goto a0
	}
	c0 = bv
a1:
	c1 = c0
	c2 = at
a2:
	fK = m.G1
	if fK == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fV = m.G1
	if fV == 1 {
		u = aq
		v = ao
		w = Z
		x = bq
		y = f
		z = aa
		A = d
		B = ab
		C = ap
		D = ac
		E = ad
		F = 0
		goto a
	}
	c = c5
	goto L
aQ:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 12
	fs = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(bs)))
	fu = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	ar = ft
	cU = fv
	cV = fu
	goto aR
a4:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = 0
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ar
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = bv
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 12
	c5 = 0
	goto i
aS:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	cW = fC
	goto aT
aU:
	cX = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = base.B2i32(cX == 0)
	H = cX
	goto aV
aW:
	if as != 0 {
		bu = as
		goto j
	}
	cY = H & 3
	if cY != 0 {
		bu = cY
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if bt&31 == 5 {
		c1 = bt
		c2 = H
		goto a2
	}
	bu = bt
j:
	bv = bu
	goto aX
aY:
	m.StepsLeft = b - 1
	fG = Fn6088(m, H, 5, 16860564, 3377)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		goto a4
	}
	at = fG
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(ar))) = at
	fJ = *(*int32)(unsafe.Add(a, uint32(at)))
	c0 = fJ
	goto a1
a3:
	c3 = c2 + 16
	if c1&8192 != 0 {
		goto a5
	}
	c4 = c3
a6:
	c5 = c4
	goto i
a5:
	fL = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = fL
	goto a6
M:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	fX = base.B2i32(c6 != 45)
	if c6 != 45 {
		a2 = fX
		a3 = ao
		a4 = Z
		a5 = c
		W = f
		a6 = aa
		a7 = d
		a8 = ab
		a9 = ap
		ba = ac
		bb = ad
		goto b
	}
	c7 = 1
	bx = f - c7
	au = c + c7
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	fY = base.B2i32(c8 != 45)
	if c8 != 45 {
		c9 = fY
		goto k
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if by != 0 {
		c9 = by
		goto k
	}
	a2 = au
	a3 = by
	a4 = Z
	a5 = c
	W = bx
	a6 = aa
	a7 = d
	a8 = ab
	a9 = bx
	ba = ac
	bb = ad
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 6
	da = au
	db = c9
	dc = au
	dd = 0
	j = bx
	k = d + 4
	goto N
P:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	av = 1
	p = dh
	l = dh - 45
	goto Q
R:
	switch l {
	case 0:
		aF = r
		ah = av
		aG = o
		bT = s
		aH = p
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto a7
	case 16:
		bU = r
		dP = av
		ai = o
		bV = s
		bW = p
		goto aq
	default:
	}
	f1 = base.B2i32(p == 95)
	if p == 95 {
		bP = r
		bQ = f1
		bR = o
		aE = s
		bS = p
		goto f
	}
	f2 = base.B2i32(p == 0)
	if p == 0 {
		b5 = r
		d0 = f2
		b6 = o
		N = s
		aO = p
		goto ax
	}
a7:
	I = base.I32_extend8_s(p)
	f3 = base.B2i32(4294967269 < uint32(I&-33-91))
	if 4294967269 < uint32(I&-33-91) {
		bP = r
		bQ = f3
		bR = o
		aE = s
		bS = I
		goto f
	}
	di = base.B2i32(4294967285 < uint32(I-58))
	if 4294967285 < uint32(I-58) {
		aF = r
		ah = s
		aG = o
		bT = di
		aH = I
		goto g
	}
	ae = s
	J = di
	K = I
	goto S
T:
	dj = 0
	f5 = m.G1
	if f5 == 2 {
		goto a8
	}
	aw = 16992897
	bA = 35
	dk = dj
a9:
	gd = m.G1
	if gd == 2 {
		goto ba
	}
	dl = dj
bb:
	gk = m.G1
	if gk == 0 {
		goto bc
	}
	bB = dk
bd:
	gm = m.G1
	dm = 0
	if base.B2i32(gm == dm)|base.B2i32(dl == dm) != 0 {
		goto be
	}
	do = aw
bf:
	gq = m.G1
	if gq == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dq = 1
	gA = m.G1
	if gA == dq {
		u = r
		v = ae
		w = o
		x = c
		y = f
		z = J
		A = d
		B = K
		C = j
		D = k
		E = l
		F = dq
		goto a
	}
	L = dp
	goto U
a8:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 12
	f9 = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(bz)))
	gb = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	aw = ga
	bA = gb
	dk = gc
	goto a9
bh:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = dn
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = aw
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = bB
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 12
	dp = 0
	goto l
ba:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	dl = gj
	goto bb
bc:
	gl = *(*int32)(unsafe.Add(a, _consts[2]))
	bB = gl
	goto bd
be:
	dn = 0
	m.StepsLeft = b - 1
	gn = Fn7546(m, bB, aw, bA, dn)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		goto bh
	}
	do = gn
	goto bf
bg:
	dp = do
	goto l
V:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = L
	dr = 61
	m.StepsLeft = b - 1
	ds = Fn9828(m, o, dr)
	a = m.M
	b = m.StepsLeft
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	if gC == dr {
		goto bi
	}
	dt = 0
bj:
	G = dt
	goto W
bi:
	dt = ds
	goto bj
X:
	du = gD
	goto Y
Z:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(q == 2) != 0 {
		goto bk
	}
	bJ = L
bl:
	hf = m.G1
	if hf == 0 {
		dF = bJ
		dG = ae
		goto af
	}
	az = bJ
	goto aa
bk:
	dv = 0
	gF = m.G1
	if gF == 2 {
		goto bm
	}
	bE = L
	af = c
	bF = dv
bn:
	gN = m.G1
	if gN == 2 {
		goto bo
	}
	bG = dv
bp:
	gU = m.G1
	if gU == 0 {
		goto bq
	}
	ax = bE
br:
	gW = m.G1
	dw = 0
	if base.B2i32(gW == dw)|base.B2i32(bG == dw) != 0 {
		goto bs
	}
bt:
	gY = m.G1
	if gY == 0 {
		goto bu
	}
	ay = ax
bv:
	gZ = m.G1
	if gZ == 0 {
		goto bw
	}
	bH = bF
bx:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(bG == 1) != 0 {
		goto by
	}
	dz = ay
bz:
	g4 = m.G1
	if g4 == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	he = m.G1
	if he == 1 {
		u = L
		v = ae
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
	bJ = dD
	goto bl
bm:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 12
	gJ = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(bD)))
	gL = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	bE = gK
	af = gL
	bF = gM
	goto bn
n:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = dC
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = dA
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = dB
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 12
	dD = 0
	goto m
bo:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	bG = gT
	goto bp
bq:
	if af != 0 {
		ay = bE
		goto bv
	}
	gV = *(*int32)(unsafe.Add(a, _consts[4]))
	ax = gV
	goto br
bs:
	dx = 0
	m.StepsLeft = b - 1
	Fn3987(m, ax, 16845219, dx)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		dA = ax
		dB = bF
		dC = dx
		goto n
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	m.StepsLeft = b - 1
	g0 = Fn9834(m, af)
	a = m.M
	b = m.StepsLeft
	bH = g0
	goto bx
by:
	m.StepsLeft = b - 1
	g2 = Fn7559(m, ay, af, bH)
	a = m.M
	b = m.StepsLeft
	dy = 1
	g3 = m.G1
	if g3 == dy {
		dA = ay
		dB = bH
		dC = dy
		goto n
	}
	dz = g2
	goto bz
bA:
	dD = dz
	goto m
ab:
	aA = ae
	goto ac
ad:
	m.StepsLeft = b - 1
	hi = Fn7559(m, az, c, aA)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		u = az
		v = aA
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
	dE = hi
	goto ae
ag:
	hl = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = hl
	hm = *(*int32)(unsafe.Add(a, _consts[71]))
	aB = hm
	ag = n + 4
	goto ah
ai:
	dH = 2
	ho = m.G1
	if ho == dH {
		goto bB
	}
	aC = dH
	bL = ag
	bM = aB
bC:
	hw = m.G1
	hx = m.G1
	if hx == 2 {
		goto bD
	}
	dI = 0
bE:
	if base.B2i32(hw == 0)|base.B2i32(dI == 0) != 0 {
		goto bF
	}
	dK = aC
bG:
	hG = m.G1
	if hG == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hQ = m.G1
	if hQ == 1 {
		u = aB
		v = ag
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
	aD = dL
	goto aj
bB:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 12
	hs = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = *(*int32)(unsafe.Add(a, uint32(bK)))
	hu = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	aC = ht
	bL = hu
	bM = hv
	goto bC
bI:
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = dJ
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 4
	hM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aC
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = bM
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 12
	dL = 0
	goto o
bD:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	dI = hD
	goto bE
bF:
	dJ = 0
	m.StepsLeft = b - 1
	hE = Fn6080(m, aC, bL, bM, dJ)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		goto bI
	}
	dK = hE
	goto bG
bH:
	dL = dK
	goto o
ak:
	hS = m.G1
	if hS == 2 {
		goto bJ
	}
	bO = aD
bK:
	hZ = m.G1
	h0 = m.G1
	if h0 == 2 {
		goto bL
	}
	dM = 0
bM:
	if base.B2i32(hZ == 0)|base.B2i32(dM == 0) != 0 {
		goto bN
	}
bO:
	h8 = m.G1
	if h8 == 0 {
		goto bP
	}
bQ:
	ik = m.G1
	if ik == 1 {
		u = aD
		v = ag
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
	goto al
bJ:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 4
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	bO = hY
	goto bK
bR:
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = 0
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	dN = 4
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + dN
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = bO
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + dN
	goto bQ
bL:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 4
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	dM = h6
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn4128(m, bO, 6, 10)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		goto bR
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	dO = bQ
	goto ao
ap:
	r = aF
	de = ah
	o = aG + 1
	s = ah
	df = aH
	dg = l
	goto O
ar:
	ip = 0
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(ip)
	aI = ai + 1
	goto as
at:
	aJ = 0
	ir = m.G1
	if ir == 2 {
		goto bS
	}
	aL = aI
	bX = aJ
	bY = aJ
	bZ = aJ
bT:
	iA = m.G1
	if iA == 2 {
		goto bU
	}
	b0 = aJ
bV:
	iH = m.G1
	if iH == 0 {
		goto bW
	}
	aM = aL
bX:
	iJ = m.G1
	dQ = 0
	if base.B2i32(iJ == dQ)|base.B2i32(b0 == dQ) != 0 {
		goto bY
	}
bZ:
	iL = m.G1
	if iL == 0 {
		goto b0
	}
	aj = aM
b1:
	iM = m.G1
	if iM == 0 {
		goto b2
	}
	b1 = bX
	b2 = bY
	b3 = bZ
b3:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(b0 == 1) != 0 {
		goto b4
	}
	dT = aj
b5:
	iT = m.G1
	if iT == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	i3 = m.G1
	if i3 == 1 {
		u = bU
		v = aI
		w = ai
		x = c
		y = f
		z = bV
		A = d
		B = bW
		C = j
		D = k
		E = l
		F = 6
		goto a
	}
	b4 = dZ
	goto au
bS:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 16
	iv = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(iv)))
	iw = *(*int32)(unsafe.Add(a, uint32(aK)))
	ix = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	iz = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aL = iw
	bX = iz
	bY = ix
	bZ = iy
	goto bT
q:
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = dY
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 4
	iZ = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = dU
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = dW
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = dX
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = dV
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 16
	dZ = 0
	goto p
bU:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 4
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	b0 = iG
	goto bV
bW:
	if aL != 0 {
		aj = aL
		goto b1
	}
	iI = *(*int32)(unsafe.Add(a, _consts[4]))
	aM = iI
	goto bX
bY:
	dR = 0
	m.StepsLeft = b - 1
	Fn3987(m, aM, 16845219, dR)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		dU = aM
		dV = bX
		dW = bY
		dX = bZ
		dY = dR
		goto q
	}
	goto bZ
b0:
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	iN = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	iO = Fn9834(m, aj)
	a = m.M
	b = m.StepsLeft
	iP = *(*int32)(unsafe.Add(a, _consts[72]))
	b1 = iO
	b2 = iP
	b3 = iN
	goto b3
b4:
	m.StepsLeft = b - 1
	iR = Fn7521(m, b3, aj, b1, b2)
	a = m.M
	b = m.StepsLeft
	dS = 1
	iS = m.G1
	if iS == dS {
		dU = aj
		dV = b1
		dW = b2
		dX = b3
		dY = dS
		goto q
	}
	dT = iR
	goto b5
b6:
	dZ = dT
	goto p
av:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b4
	goto aw
ay:
	i6 = 36
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(i6)
	i7 = base.B2i32(N == 0)
	if N == 0 {
		d2 = i7
		d3 = b6
		goto r
	}
	aP = b5
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	d1 = base.B2i32(b7 == 45)
	if d1 == 0 {
		goto b8
	}
	i8 = 95
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(i8)
b9:
	aP = aP + 1
	goto b7
r:
	i9 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aQ = i9
	aR = d2
	b8 = d3
	goto az
b8:
	if b7 != 0 {
		goto b9
	}
	d2 = d1
	d3 = b7
	goto r
aA:
	jb = m.G1
	if jb == 2 {
		goto ca
	}
	aS = c
	b9 = aQ
cb:
	ji = m.G1
	if ji == 2 {
		goto cc
	}
	ca = 0
cd:
	jp = m.G1
	d5 = 0
	if base.B2i32(jp == d5)|base.B2i32(ca == d5) != 0 {
		goto ce
	}
	a1 = aS
cf:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(ca == 1) != 0 {
		goto cg
	}
	ek = a1
ch:
	ki = m.G1
	if ki == 0 {
		eo = ek
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ks = m.G1
	if ks == 1 {
		u = aQ
		v = aR
		w = b8
		x = c
		y = f
		z = N
		A = d
		B = aO
		C = j
		D = k
		E = l
		F = 7
		goto a
	}
	co = eo
	goto aB
ca:
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je - 8
	jf = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(jf)))
	jg = *(*int32)(unsafe.Add(a, uint32(d4)))
	jh = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	aS = jg
	b9 = jh
	goto cb
t:
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = em
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 4
	ko = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(en))) = el
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = b9
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr + 8
	eo = 0
	goto s
cc:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 4
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	ca = jo
	goto cd
ce:
	O = 0
	jq = m.G1
	if jq == 2 {
		goto ci
	}
	Q = aS
	d6 = O
	d7 = O
	d8 = O
	cb = O
	cc = O
cj:
	jB = m.G1
	if jB == 2 {
		goto ck
	}
	aT = O
cl:
	jI = m.G1
	if jI == 0 {
		goto cm
	}
	aU = d6
	aV = d7
	R = d8
cn:
	jL = m.G1
	if aV != 0 {
		goto co
	}
	d9 = 1
cp:
	if d9 != 0 {
		goto cq
	}
	S = Q
cr:
	jQ = m.G1
	if jQ == 0 {
		goto cs
	}
	ak = aV
	T = cb
	U = cc
ct:
	jR = m.G1
	if jR == 0 {
		goto cu
	}
	aW = aU
cv:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(aT == 1) != 0 {
		goto cw
	}
	aX = aW
cx:
	jV = m.G1
	if jV == 0 {
		goto cy
	}
	cf = aX
cz:
	jX = m.G1
	if jX == 0 {
		goto cA
	}
	ee = cf
cB:
	aZ = ee
cC:
	jZ = m.G1
	if jZ == 0 {
		goto cD
	}
	ef = ak
cE:
	a0 = aZ
	ch = ef
u:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(aT == 2) != 0 {
		goto cF
	}
	eg = S
cG:
	j3 = m.G1
	if j3 == 0 {
		goto cH
	}
cI:
	eh = eg
cJ:
	j4 = m.G1
	if j4 == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ke = m.G1
	if ke == 1 {
		el = aS
		em = 0
		goto t
	}
	a1 = ei
	goto cf
ci:
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt - 24
	ju = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(ju)))
	jv = *(*int32)(unsafe.Add(a, uint32(P)))
	jw = *(*int32)(unsafe.Add(a, uint32(P)+8))
	jx = *(*int32)(unsafe.Add(a, uint32(P)+12))
	jy = *(*int32)(unsafe.Add(a, uint32(P)+16))
	jz = *(*int32)(unsafe.Add(a, uint32(P)+20))
	jA = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = jv
	d6 = jA
	d7 = jw
	d8 = jx
	cb = jy
	cc = jz
	goto cj
c:
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = cn
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 4
	ka = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(V))) = ci
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = cl
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = cm
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 24
	ei = 0
	goto v
ck:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 4
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	aT = jH
	goto cl
cm:
	jJ = m.G0
	cd = jJ - 16
	m.G0 = cd
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aU = cd
	aV = base.B2i32(jK != 36)
	R = cd
	goto cn
co:
	d9 = jL
	goto cp
cq:
	jM = m.G1
	ea = 0
	if base.B2i32(jM == ea)|base.B2i32(aT == ea) != 0 {
		goto cL
	}
	ce = Q
cM:
	jP = m.G1
	if jP == 0 {
		eh = ce
		goto cJ
	}
	S = ce
	goto cr
cL:
	m.StepsLeft = b - 1
	jN = Fn7934(m, Q)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		ci = Q
		cj = aU
		ck = aV
		cl = cb
		cm = cc
		cn = 0
		goto c
	}
	ce = jN
	goto cM
cs:
	m.StepsLeft = b - 1
	eb = Fn9834(m, S)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 0
	ec = eb + 1
	ak = base.B2i32(uint32(ec) < 1024)
	T = eb
	U = ec
	goto ct
cu:
	if ak != 0 {
		cf = aU
		goto cz
	}
	aW = R + 12
	goto cv
cw:
	m.StepsLeft = b - 1
	jT = Fn4944(m, aW, U, 0)
	a = m.M
	b = m.StepsLeft
	ed = 1
	jU = m.G1
	if jU == ed {
		ci = S
		cj = aW
		ck = ak
		cl = T
		cm = U
		cn = ed
		goto c
	}
	aX = jT
	goto cx
cy:
	jW = 36
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(jW)
	aZ = aX
	goto cC
cA:
	aY = cf - (U+15)&-16
	m.G0 = aY
	jY = 36
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(jY)
	if T == 0 {
		a0 = aY
		ch = ak
		goto u
	}
	ee = aY
	goto cB
cD:
	cg = aZ + 1
	if T == 0 {
		a0 = aZ
		ch = cg
		goto u
	}
	base.MemoryCopy(m, cg, S, T)
	ef = cg
	goto cE
cF:
	m.StepsLeft = b - 1
	j1 = Fn7933(m, a0, U)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		ci = S
		cj = a0
		ck = ch
		cl = T
		cm = U
		cn = 2
		goto c
	}
	eg = j1
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn4945(m, R+12)
	a = m.M
	b = m.StepsLeft
	goto cI
cK:
	m.G0 = R + 16
	ei = eh
	goto v
cg:
	m.StepsLeft = b - 1
	kg = Fn8460(m, a1, b9)
	a = m.M
	b = m.StepsLeft
	ej = 1
	kh = m.G1
	if kh == ej {
		el = a1
		em = ej
		goto t
	}
	ek = kg
	goto ch
aC:
	ep = base.B2i32(1 < f)
	if 1 < f {
		cS = co
		ao = aR
		Z = ep
		bq = c
		f = j
		aa = N
		d = k
		ab = aO
		ap = j
		ac = k
		ad = l
		goto H
	}
	eq = ep
	er = j
	es = k
	goto aD
aE:
	et = er
	goto aF
aG:
	eu = -1
	ev = *(*int32)(unsafe.Add(a, uint32(Y)))
	if ev&8192 != 0 {
		goto cN
	}
	kw = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	cp = kw
cO:
	if W == cp {
		cI = eu
		goto h
	}
	cq = eu
	ew = W - cp
	goto aH
cN:
	cp = int32(uint32(ev)>>15) & 127
	goto cO
aJ:
	cs = 0
	ky = m.G1
	if ky == 2 {
		goto cP
	}
	e = Y
	ex = cs
	ey = cs
cQ:
	kG = m.G1
	if kG == 2 {
		goto cR
	}
	bc = cs
cS:
	kN = m.G1
	if kN == 0 {
		goto cT
	}
	cu = ex
	t = ey
cU:
	kO = m.G1
	if kO == 0 {
		goto cV
	}
	cx = cu
	cy = t
cW:
	kQ = m.G1
	eE = 0
	if base.B2i32(kQ == eE)|base.B2i32(bc == eE) != 0 {
		goto cX
	}
cY:
	kS = m.G1
	if kS == 0 {
		goto d
	}
	eF = cx
	eG = cy
cZ:
	kT = m.G1
	if kT != 0 {
		goto c0
	}
	eH = e + 12
c1:
	eI = eF
	bd = eH
c2:
	kU = m.G1
	if kU == 0 {
		goto c3
	}
	cz = eI
c4:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(bc == 1) != 0 {
		goto c5
	}
	eJ = e
c6:
	eK = eJ
	eL = cz
	eM = bd
c7:
	kZ = m.G1
	if kZ == 0 {
		goto d
	}
	be = eK
	cB = eL
	cC = eM
w:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(bc == 2) != 0 {
		goto c8
	}
c9:
	k2 = m.G1
	if k2 == 0 {
		goto da
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	lc = m.G1
	if lc == 1 {
		u = cq
		v = a3
		w = cr
		x = a5
		y = W
		z = a6
		A = a7
		B = a8
		C = a9
		D = ba
		E = bb
		F = 8
		goto a
	}
	goto aK
cP:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 12
	kC = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(kC)))
	kD = *(*int32)(unsafe.Add(a, uint32(ct)))
	kE = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	e = kD
	ex = kE
	ey = kF
	goto cQ
e:
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = cG
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + 4
	k8 = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cD
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = cF
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + 12
	goto d
cR:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 4
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	bc = kM
	goto cS
cT:
	ez = *(*int32)(unsafe.Add(a, uint32(e)))
	cu = ez & 8192
	t = ez
	goto cU
cV:
	if cu == 0 {
		goto db
	}
	cv = t & 4161536
	if cv != 0 {
		eF = cv
		eG = t
		goto cZ
	}
	cw = cv
dc:
	if e == 0 {
		be = e
		cB = cw
		cC = t
		goto w
	}
	if t&2048|e&3 != 0 {
		be = e
		cB = cw
		cC = t
		goto w
	}
	eC = 2
	eD = base.B2i32(t&16415 != 16389)
	if t&16415 != 16389 {
		eK = e
		eL = eC
		eM = eD
		goto c7
	}
	cx = eC
	cy = eD
	goto cW
db:
	eA = *(*int32)(unsafe.Add(a, uint32(e+12)))
	eB = base.B2i32(eA == 0)
	if eA == 0 {
		cw = eB
		goto dc
	}
	kP = *(*int32)(unsafe.Add(a, uint32(e+20)))
	eI = eB
	bd = kP
	goto c2
cX:
	m.StepsLeft = b - 1
	Fn7558(m, e)
	a = m.M
	b = m.StepsLeft
	kR = m.G1
	if kR == 1 {
		cD = e
		cE = cx
		cF = cy
		cG = 0
		goto e
	}
	goto cY
c0:
	eH = eG
	goto c1
c3:
	kV = *(*int32)(unsafe.Add(a, uint32(bd)))
	cz = kV
	goto c4
c5:
	cA = 1
	m.StepsLeft = b - 1
	kX = Fn3076(m, e, cA)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == cA {
		cD = e
		cE = cz
		cF = bd
		cG = cA
		goto e
	}
	eJ = kX
	goto c6
c8:
	m.StepsLeft = b - 1
	Fn4097(m, be)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		cD = be
		cE = cB
		cF = cC
		cG = 2
		goto e
	}
	goto c9
da:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	eN = cr + 1
	if eN != 0 {
		cr = eN
		goto aI
	}
	goto aM
aN:
	m.G0 = n + 16
	m.StepsLeft = b
	return cI
}
func Fn7319(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cg, ch, ci, cj, ck, u, cl, cm, cn, co, cp, cq, cr, cs, d int32
	var e, bs, bt, y, bu, z, s, ct, cu, cv, cw, cx, cy, cz, f, cA int32
	var cB, bv, cC, at, A, c, cD, bw, cE, cF, aH, cG, B, cH, cI, bx int32
	var by, C, aI, D, cJ, S, bz, aJ, aK, aL, cK, bA, cL, cM, bB, bC int32
	var cN, H, cO, bD, au, cP, bE, bF, av, I, aM, T, aw, cQ, ax, aN int32
	var aO, cR, cS, cT, bG, cU, aP, cV, bH, bI, ay, E, g, cW, cX, bJ int32
	var bK, aQ, F, J, cY, U, bL, aR, aS, aT, cZ, c0, c1, bM, V, c2 int32
	var c3, aU, K, W, c4, c5, c6, bN, bO, t, aV, X, az, r, c7, aA int32
	var c8, bP, bQ, bR, bS, aW, bT, L, G, c9, Y, bU, aX, aY, aZ, da int32
	var db, dc, bV, Z, dd, de, bW, aB, df, dg, dh, bX, bY, N, a0, a1 int32
	var v, di, dj, bZ, b0, a2, O, aC, dk, aD, a3, a4, dl, dm, dn, b1 int32
	var do, b2, dp, b3, aa, aE, dq, dr, ds, b4, b5, b6, a5, a6, a7, a8 int32
	var a9, ba, dt, b7, ab, ac, ad, P, ae, af, ag, du, Q, ah, ai, aj int32
	var ak, al, am, dv, dw, dx, an, R, ao, ap, aq, ar, as, dy, dz, dA int32
	var bb, aF, bc, bd, be, bf, bg, bh, bi, dB, dC, dD, aG, bj, bk, bl int32
	var bm, bn, bo, bp, bq, dE, dF, dG, b8, br, b9, ca, cb, cc, cd, ce int32
	var cf, dH, dI, dJ, h, i, j, k, l, n, o, p, q, dK, dL, dM int32
	var dN, dO, dP, w, dQ, dR, dS int32
	x = 0
	cg = m.G1
	if cg == 2 {
		goto f
	}
	d = l0
	e = l1
	bs = x
	bt = x
	y = x
	bu = x
	z = x
	s = x
g:
	ct = m.G1
	if ct == 2 {
		goto h
	}
	f = x
i:
	cA = m.G1
	if cA == 0 {
		goto j
	}
	at = bs
	A = bt
	c = bu
k:
	cD = m.G1
	bw = 0
	if base.B2i32(cD == bw)|base.B2i32(f == bw) != 0 {
		goto l
	}
	aH = at
m:
	cG = m.G1
	if cG != 0 {
		goto n
	}
	B = base.B2i32(aH == 0)
o:
	cH = m.G1
	if cH == 0 {
		goto p
	}
	C = B
	aI = A
	D = y
q:
	cJ = m.G1
	if cJ == 0 {
		goto r
	}
	aK = aI
	aL = z
s:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
u:
	cM = m.G1
	if cM == 0 {
		goto v
	}
	bB = aK
	bC = aL
w:
	cN = m.G1
	if cN == 0 {
		goto x
	}
	av = C
	I = bB
	aM = D
	T = bC
	aw = s
y:
	cQ = m.G1
	if cQ == 0 {
		goto z
	}
	aO = aM
A:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
C:
	cT = m.G1
	if cT == 0 {
		goto D
	}
	bG = aO
E:
	cU = m.G1
	if cU == 0 {
		goto F
	}
	ay = av
	E = bG
	g = aw
G:
	cW = m.G1
	if cW == 0 {
		goto H
	}
	aQ = e
	F = ay
	J = I
I:
	cY = m.G1
	if cY == 0 {
		goto J
	}
	aS = aQ
	aT = T
K:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(f == 3) != 0 {
		goto L
	}
M:
	c1 = m.G1
	if c1 == 0 {
		goto N
	}
	bM = aS
	V = aT
O:
	c2 = m.G1
	if c2 == 0 {
		goto P
	}
	K = bM
	W = E
Q:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 4) != 0 {
		goto R
	}
S:
	c6 = m.G1
	if c6 == 0 {
		goto T
	}
	t = K
	aV = F
	X = J
	az = W
	r = V
U:
	c7 = m.G1
	if c7 != 0 {
		goto V
	}
	aA = base.B2i32(uint32(X) <= uint32(aV))
W:
	c8 = m.G1
	if c8 == 0 {
		goto X
	}
	aW = d
	bT = aA
	L = X
	G = az
Y:
	c9 = m.G1
	if c9 == 0 {
		goto Z
	}
	aY = aW
	aZ = bT
aa:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(f == 5) != 0 {
		goto ab
	}
ac:
	dc = m.G1
	if dc == 0 {
		goto ad
	}
	bV = aY
	Z = aZ
ae:
	dd = m.G1
	if dd == 0 {
		goto af
	}
	aB = bV
ag:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
ai:
	dh = m.G1
	if dh == 0 {
		goto aj
	}
	N = aB
	a0 = Z
	a1 = L
	v = G
ak:
	di = m.G1
	if di == 0 {
		goto al
	}
	a2 = t
	O = a0
	aC = a1
am:
	dk = m.G1
	if dk == 0 {
		goto an
	}
	a4 = a2
ao:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(f == 7) != 0 {
		goto ap
	}
aq:
	dn = m.G1
	if dn == 0 {
		goto ar
	}
	b1 = a4
as:
	do = m.G1
	if do == 0 {
		goto at
	}
	aa = b1
	aE = aC
au:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(f == 8) != 0 {
		goto av
	}
aw:
	ds = m.G1
	if ds == 0 {
		goto ax
	}
	b6 = N
ay:
	a5 = b6
	a6 = aa
	a7 = O
	a8 = aE
	a9 = v
	ba = r
e:
	dt = m.G1
	if dt != 0 {
		goto az
	}
	b7 = 2
aA:
	ab = a5
	ac = a6
	ad = a7
	P = b7
	ae = a9
	af = ba
	ag = g
b:
	du = m.G1
	if du == 0 {
		goto aB
	}
	Q = ab
	ah = ac
	ai = ad
	aj = P
	ak = ae
	al = af
	am = ag
c:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(f == 9) != 0 {
		goto aC
	}
aD:
	dx = m.G1
	if dx == 0 {
		goto aE
	}
	an = Q
	R = ah
	ao = ai
	ap = aj
	aq = ak
	ar = al
	as = am
d:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(f == 10) != 0 {
		goto aF
	}
aG:
	dA = m.G1
	if dA == 0 {
		goto aH
	}
	bb = an
	aF = R
	bc = ao
	bd = ap
	be = aq
	bf = c
	bg = f
	bh = ar
	bi = as
aI:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(bg == 11) != 0 {
		goto aJ
	}
aK:
	dD = m.G1
	if dD == 0 {
		goto aL
	}
	aG = bb
	bj = aF
	bk = bc
	bl = bd
	bm = be
	bn = bf
	bo = bg
	bp = bh
	bq = bi
aM:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(bo == 12) != 0 {
		goto aN
	}
aO:
	dG = m.G1
	if dG == 0 {
		goto aP
	}
	b8 = aG
	br = bj
	b9 = bk
	ca = bl
	cb = bm
	cc = bn
	cd = bo
	ce = bp
	cf = bq
aQ:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(cd == 13) != 0 {
		goto aR
	}
aS:
	dJ = m.G1
	if dJ == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 32
	ck = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(u)))
	cm = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(u)+12))
	co = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(u)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d = cl
	e = cs
	bs = cm
	bt = cn
	y = co
	bu = cp
	z = cq
	s = cr
	goto g
a:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = q
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = p
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 32
	m.StepsLeft = b
	return 0
h:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	f = cz
	goto i
j:
	cB = m.G0
	bv = cB - 16
	m.G0 = bv
	cC = *(*int32)(unsafe.Add(a, _consts[73]))
	at = cC
	A = 2
	c = bv
	goto k
l:
	m.StepsLeft = b - 1
	cE = Fn6069(m, e, at)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		h = d
		i = e
		j = at
		k = A
		l = y
		n = c
		o = z
		p = s
		q = 0
		goto a
	}
	aH = cE
	goto m
n:
	B = aH
	goto o
p:
	if B != 0 {
		ab = d
		ac = e
		ad = B
		P = A
		ae = y
		af = z
		ag = s
		goto b
	}
	if d == 0 {
		Q = d
		ah = e
		ai = B
		aj = A
		ak = y
		al = z
		am = s
		goto c
	}
	if d&3 != 0 {
		Q = d
		ah = e
		ai = B
		aj = A
		ak = y
		al = z
		am = s
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)))
	if cI&31 != 12 {
		Q = d
		ah = e
		ai = B
		aj = A
		ak = y
		al = z
		am = s
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d+16)))
	by = bx & -2
	C = by
	aI = by
	D = bx
	goto q
r:
	S = aI
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = base.B2i32(S == 18079964)
	if S == 18079964 {
		bB = S
		bC = bz
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(S+52)))
	if aJ != 0 {
		S = aJ
		goto aU
	}
	aK = aJ
	aL = bz
	goto s
t:
	m.StepsLeft = b - 1
	Fn4013(m, C, 18079964)
	a = m.M
	b = m.StepsLeft
	bA = 1
	cL = m.G1
	if cL == bA {
		h = d
		i = e
		j = C
		k = aK
		l = D
		n = c
		o = aL
		p = s
		q = bA
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	H = d + 20
	if D&1 != 0 {
		goto aV
	}
	cO = *(*int32)(unsafe.Add(a, uint32(H)))
	bD = cO
aW:
	au = *(*int32)(unsafe.Add(a, uint32(bD+12)))
	if e == 0 {
		an = d
		R = e
		ao = C
		ap = au
		aq = D
		ar = H
		as = s
		goto d
	}
	if e&3 != 0 {
		an = d
		R = e
		ao = C
		ap = au
		aq = D
		ar = H
		as = s
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(e)))
	if cP&31 != 12 {
		an = d
		R = e
		ao = C
		ap = au
		aq = D
		ar = H
		as = s
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bF = bE & -2
	av = bF
	I = au
	aM = bF
	T = H
	aw = bE
	goto y
aV:
	bD = H
	goto aW
z:
	ax = aM
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax == 18079964 {
		bG = ax
		goto E
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ax+52)))
	if aN != 0 {
		ax = aN
		goto aX
	}
	aO = aN
	goto A
B:
	m.StepsLeft = b - 1
	Fn4013(m, av, 18079964)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		h = d
		i = e
		j = av
		k = I
		l = aO
		n = c
		o = T
		p = aw
		q = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aP = e + 20
	if aw&1 != 0 {
		goto aY
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aP)))
	bH = cV
aZ:
	bI = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	ay = bI
	E = aP
	g = base.B2i32(uint32(bI) <= uint32(I))
	goto G
aY:
	bH = aP
	goto aZ
H:
	if g != 0 {
		t = e
		aV = ay
		X = I
		az = E
		r = T
		goto U
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if cX&31 != 12 {
		bb = d
		aF = e
		bc = ay
		bd = I
		be = E
		bf = c
		bg = f
		bh = T
		bi = g
		goto aI
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bK = bJ & -2
	aQ = bK
	F = bK
	J = bJ
	goto I
J:
	U = aQ
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = base.B2i32(U == 18079964)
	if U == 18079964 {
		bM = U
		V = bL
		goto O
	}
	aR = *(*int32)(unsafe.Add(a, uint32(U+52)))
	if aR != 0 {
		U = aR
		goto a0
	}
	aS = aR
	aT = bL
	goto K
L:
	m.StepsLeft = b - 1
	Fn4013(m, F, 18079964)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		h = d
		i = aS
		j = F
		k = J
		l = E
		n = c
		o = aT
		p = g
		q = 3
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if J&1 == 0 {
		goto a1
	}
	aU = E
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 6
	K = c + 8
	W = aU
	goto Q
a1:
	c3 = *(*int32)(unsafe.Add(a, uint32(E)))
	aU = c3
	goto a2
R:
	m.StepsLeft = b - 1
	Fn7298(m, d, 4103, K)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		h = d
		i = K
		j = F
		k = J
		l = W
		n = c
		o = V
		p = g
		q = 4
		goto a
	}
	goto S
T:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bO = base.B2i32(bN != 6)
	if bN != 6 {
		a5 = bO
		a6 = K
		a7 = F
		a8 = J
		a9 = W
		ba = V
		goto e
	}
	ab = bO
	ac = K
	ad = F
	P = -1
	ae = W
	af = V
	ag = g
	goto b
V:
	aA = aV
	goto W
X:
	if aA != 0 {
		N = d
		a0 = aA
		a1 = X
		v = az
		goto ak
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	bQ = base.B2i32(bP&31 != 12)
	if bP&31 != 12 {
		aG = d
		bj = t
		bk = bQ
		bl = X
		bm = az
		bn = c
		bo = f
		bp = r
		bq = g
		goto aM
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bS = bR & -2
	aW = bS
	bT = bQ
	L = bR
	G = bS
	goto Y
Z:
	Y = aW
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = base.B2i32(Y == 18079964)
	if Y == 18079964 {
		bV = Y
		Z = bU
		goto ae
	}
	aX = *(*int32)(unsafe.Add(a, uint32(Y+52)))
	if aX != 0 {
		Y = aX
		goto a3
	}
	aY = aX
	aZ = bU
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4013(m, G, 18079964)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		h = aY
		i = t
		j = aZ
		k = L
		l = G
		n = c
		o = r
		p = g
		q = 5
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	if L&1 != 0 {
		goto a4
	}
	de = *(*int32)(unsafe.Add(a, uint32(r)))
	bW = de
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 6
	aB = c + 8
	goto ag
a4:
	bW = r
	goto a5
ah:
	m.StepsLeft = b - 1
	Fn7298(m, t, 4103, aB)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		h = aB
		i = t
		j = Z
		k = L
		l = G
		n = c
		o = r
		p = g
		q = 6
		goto a
	}
	goto ai
aj:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bY = base.B2i32(bX != 6)
	if bX != 6 {
		a5 = bY
		a6 = t
		a7 = Z
		a8 = L
		a9 = G
		ba = r
		goto e
	}
	ab = bY
	ac = t
	ad = Z
	P = 3
	ae = G
	af = r
	ag = g
	goto b
al:
	dj = *(*int32)(unsafe.Add(a, uint32(t)))
	if dj&31 != 12 {
		b8 = N
		br = t
		b9 = a0
		ca = a1
		cb = v
		cc = c
		cd = f
		ce = r
		cf = g
		goto aQ
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(t+16)))
	b0 = bZ & -2
	a2 = b0
	O = bZ
	aC = b0
	goto am
an:
	aD = a2
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD == 18079964 {
		b1 = aD
		goto as
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(aD+52)))
	if a3 != 0 {
		aD = a3
		goto a6
	}
	a4 = a3
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4013(m, aC, 18079964)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		h = N
		i = a4
		j = O
		k = aC
		l = v
		n = c
		o = r
		p = g
		q = 7
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	b2 = 1
	if O&b2 != 0 {
		goto a7
	}
	dp = *(*int32)(unsafe.Add(a, uint32(v)))
	b3 = dp
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 6
	aa = c + 8
	aE = b2
	goto au
a7:
	b3 = v
	goto a8
av:
	m.StepsLeft = b - 1
	Fn7298(m, N, 4103, aa)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		h = N
		i = aa
		j = O
		k = aE
		l = v
		n = c
		o = r
		p = g
		q = 8
		goto a
	}
	goto aw
ax:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b5 = base.B2i32(b4 == 6)
	if b4 == 6 {
		ab = b5
		ac = aa
		ad = O
		P = aE
		ae = v
		af = r
		ag = g
		goto b
	}
	b6 = b5
	goto ay
az:
	b7 = a8
	goto aA
aB:
	m.G0 = c + 16
	m.StepsLeft = b
	return P
aC:
	m.StepsLeft = b - 1
	Fn4014(m, Q, 16796388)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		h = Q
		i = ah
		j = ai
		k = aj
		l = ak
		n = c
		o = al
		p = am
		q = 9
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.StepsLeft = b - 1
	Fn4014(m, R, 16796388)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		h = an
		i = R
		j = ao
		k = ap
		l = aq
		n = c
		o = ar
		p = as
		q = 10
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	m.StepsLeft = b - 1
	Fn4014(m, aF, 16796388)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		h = bb
		i = aF
		j = bc
		k = bd
		l = be
		n = bf
		o = bh
		p = bi
		q = 11
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	m.StepsLeft = b - 1
	Fn4014(m, aG, 16796388)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		h = aG
		i = bj
		j = bk
		k = bl
		l = bm
		n = bn
		o = bp
		p = bq
		q = 12
		goto a
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	m.StepsLeft = b - 1
	Fn4014(m, br, 16796388)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		h = b8
		i = br
		j = b9
		k = ca
		l = cb
		n = cc
		o = ce
		p = cf
		q = 13
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ba, bb, bc, bd, be, g, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var d, c, l, e, s, av, aw, O, h, bo, bp, bq, br, bs, bt, bu int32
	var ac, bv, ax, ad, n, bw, bx, ay, by, i, ae, P, bz, bA, bB, Q int32
	var az, R, bC, aA, aB, af, ag, bD, bE, bF, bG, E, bH, bI, S, bJ int32
	var bK, aC, F, ah, t, aD, bL, aE, bM, aF, bN, T, U, G, bO, V int32
	var ai, aj, o, u, aG, bP, aH, bQ, ak, bR, j, v, w, aI, aJ, aK int32
	var aL, x, H, I, J, p, bS, aM, bT, bU, K, bV, aN, f, bW, al int32
	var y, aO, bX, aP, bY, aQ, bZ, W, B, b0, aR, aS, am, X, aT, b1 int32
	var aU, b2, aV, aW, z, q, an, aX, b3, C, Y, L, Z, aa, b4, ab int32
	var ao, ap, aq, ar, b5, aY, D, as, b6, b7, aZ, b8, N, b9, a0, at int32
	var a1, r, ca, au, cb, a2, a3, cc, a4, a5, a6, a7, a8, a9, cd, ce int32
	var cf, cg, ch, ci, k, cj, ck, cl int32
	A = 0
	ba = m.G1
	if ba == 2 {
		goto w
	}
	d = l0
	c = l1
	l = l2
	e = l3
	s = A
	av = A
	aw = A
	O = A
	h = A
x:
	bo = m.G1
	if bo == 2 {
		goto y
	}
	ac = A
z:
	bv = m.G1
	if bv == 0 {
		goto A
	}
	ad = av
	n = aw
B:
	bw = m.G1
	if bw == 0 {
		goto C
	}
	E = ad
D:
	bH = m.G1
	if bH == 0 {
		goto E
	}
	S = E
F:
	bJ = m.G1
	if bJ == 0 {
		goto G
	}
	aK = s
	aL = S
	x = n
	H = O
	I = h
H:
	J = aK
	p = aL
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = m.G1
	aM = 0
	if base.B2i32(bS == aM)|base.B2i32(ac == aM) != 0 {
		goto I
	}
	K = J
J:
	bV = m.G1
	if bV == 0 {
		goto K
	}
	an = K
	aX = p
L:
	b3 = m.G1
	if b3 == 0 {
		r = an
		goto a
	}
	C = an
	Y = aX
	L = x
	Z = H
	aa = I
e:
	b4 = m.G1
	if b4 == 0 {
		goto M
	}
	ab = C
	ao = Y
	ap = L
	aq = Z
	ar = aa
g:
	b5 = m.G1
	if b5 == 0 {
		goto N
	}
	aY = ab
O:
	D = aY
	as = ap
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(ac == 1) != 0 {
		goto Q
	}
	N = as
R:
	b9 = m.G1
	if b9 == 0 {
		goto S
	}
	a1 = D
T:
	r = a1
a:
	ca = m.G1
	if ca == 0 {
		goto U
	}
V:
	au = r
h:
	cb = m.G1
	if cb != 0 {
		goto W
	}
	a2 = c - d
X:
	a3 = a2
Y:
	cc = m.G1
	if cc == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 36
	be = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = bf
	c = bn
	l = bg
	e = bh
	s = bj
	av = bi
	aw = bk
	O = bl
	h = bm
	goto x
i:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = a9
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = a5
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = a4
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = a6
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = a7
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = a8
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 36
	m.StepsLeft = b
	return 0
y:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	ac = bu
	goto z
A:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = base.B2i32(ax == 3145728)
	n = ax
	goto B
C:
	if ad != 0 {
		au = s
		goto h
	}
	if l == 0 {
		goto aa
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l+68)))
	ay = bx & 16777215
ab:
	if ay == 0 {
		goto ac
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l+12)))
	E = base.B2i32(bG != 1)
	goto D
aa:
	ay = 0
	goto ab
ac:
	if n == 2097152 {
		au = s
		goto h
	}
	if uint32(c) <= uint32(d) {
		goto ad
	}
	by = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if !(0 <= by) {
		*(*int32)(unsafe.Add(a, uint32(e))) = 2097152
		m.StepsLeft = b
		return c - d
	}
ad:
	i = c - d
	if i < 4 {
		ag = d
		goto f
	}
	ae = d & 3
	if ae == 0 {
		Q = d
		goto j
	}
	P = d - ae + 4
	switch ae - 2 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	bz = int32(*(*int8)(unsafe.Add(a, uint32(P-3))))
	if 0 <= bz {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2097152
	m.StepsLeft = b
	return i
f:
	switch c - ag - 1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1048576
	m.StepsLeft = b
	return i
j:
	az = c - 3
	if uint32(az) <= uint32(Q) {
		ag = Q
		goto f
	}
	R = Q
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(R)))
	aA = bC & -2139062144
	if aA != 0 {
		goto ah
	}
	af = R + 4
	if uint32(af) < uint32(az) {
		R = af
		goto ag
	}
	ag = af
	goto f
l:
	bB = int32(*(*int8)(unsafe.Add(a, uint32(P-1))))
	if 0 <= bB {
		Q = P
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2097152
	m.StepsLeft = b
	return i
k:
	bA = int32(*(*int8)(unsafe.Add(a, uint32(P-2))))
	if 0 <= bA {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2097152
	m.StepsLeft = b
	return i
ah:
	if int32(uint32(base.I32_ctz(aA))>>3)+R != 0 {
		goto ai
	}
	aB = 1048576
aj:
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	m.StepsLeft = b
	return i
ai:
	aB = 2097152
	goto aj
m:
	bF = int32(*(*int8)(unsafe.Add(a, uint32(c-1))))
	if 0 <= bF {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2097152
	m.StepsLeft = b
	return i
n:
	bE = int32(*(*int8)(unsafe.Add(a, uint32(c-2))))
	if 0 <= bE {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2097152
	m.StepsLeft = b
	return i
ae:
	bD = int32(*(*int8)(unsafe.Add(a, uint32(c-3))))
	if 0 <= bD {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2097152
	m.StepsLeft = b
	return i
E:
	if E != 0 {
		ab = s
		ao = E
		ap = n
		aq = O
		ar = h
		goto g
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l+71))))
	if bI&1 != 0 {
		ab = s
		ao = E
		ap = n
		aq = O
		ar = h
		goto g
	}
	S = base.B2i32(uint32(c) <= uint32(d))
	goto F
G:
	if S == 0 {
		goto ak
	}
	aC = S
al:
	F = c - d
	if F < 4 {
		aj = aC
		o = d
		u = h
		goto o
	}
	ah = d & 3
	if ah != 0 {
		goto am
	}
	T = d
an:
	U = c - 3
	if uint32(U) <= uint32(T) {
		aj = U
		o = T
		u = h
		goto o
	}
	G = T
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(G)))
	V = bO & -2139062144
	if V != 0 {
		goto ap
	}
	ai = G + 4
	if uint32(ai) < uint32(U) {
		G = ai
		goto ao
	}
	aj = U
	o = ai
	u = V
o:
	switch c - o - 1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto aq
	default:
		C = F
		Y = aj
		L = n
		Z = o
		aa = u
		goto e
	}
r:
	aK = aI
	aL = aJ
	x = c - 3
	H = c - 1
	I = c - 2
	goto H
ak:
	bK = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if bK < 0 {
		aI = s
		aJ = d
		goto r
	}
	aC = d
	goto al
b:
	if j == 0 {
		C = F
		Y = j
		L = n
		Z = v
		aa = w
		goto e
	}
	aI = F
	aJ = j
	goto r
am:
	t = d - ah + 4
	switch ah - 2 {
	case 0:
		goto ar
	case 1:
		goto as
	default:
	}
	aD = t - 3
	bL = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	if bL < 0 {
		j = aD
		v = t
		w = h
		goto b
	}
ar:
	aE = t - 2
	bM = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	if bM < 0 {
		j = aE
		v = t
		w = h
		goto b
	}
as:
	aF = t - 1
	bN = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	if bN < 0 {
		j = aF
		v = t
		w = h
		goto b
	}
	T = t
	goto an
ap:
	j = G + int32(uint32(base.I32_ctz(V))>>3)
	v = G
	w = V
	goto b
p:
	ak = c - 1
	bR = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	if 0 <= bR {
		C = F
		Y = ak
		L = n
		Z = o
		aa = u
		goto e
	}
	j = ak
	v = o
	w = u
	goto b
q:
	aH = c - 2
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	if bQ < 0 {
		j = aH
		v = o
		w = u
		goto b
	}
	goto p
aq:
	aG = c - 3
	bP = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	if bP < 0 {
		j = aG
		v = o
		w = u
		goto b
	}
	goto q
I:
	m.StepsLeft = b - 1
	bT = Fn3603(m, p, c, l)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		a4 = J
		a5 = p
		a6 = x
		a7 = H
		a8 = I
		a9 = 0
		goto i
	}
	K = bT
	goto J
K:
	if K <= 0 {
		goto at
	}
	f = K + p
	if f == c {
		r = f
		goto a
	}
	if uint32(c) <= uint32(f) {
		goto s
	}
	bW = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 <= bW {
		goto s
	}
	if f != 0 {
		J = f
		p = f
		goto d
	}
	r = f
	goto a
at:
	if K == -1 {
		goto au
	}
	aN = 0
av:
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	m.StepsLeft = b
	return p - d
au:
	aN = 3145728
	goto av
s:
	if c-f < 4 {
		X = f
		goto t
	}
	al = f & 3
	if al != 0 {
		goto aw
	}
	W = f
ax:
	if uint32(x) <= uint32(W) {
		X = W
		goto t
	}
	B = W
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(B)))
	aR = b0 & -2139062144
	if aR != 0 {
		goto az
	}
	am = B + 4
	if uint32(am) < uint32(x) {
		B = am
		goto ay
	}
	X = am
t:
	switch c - X - 1 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto aA
	default:
		r = X
		goto a
	}
c:
	if q != 0 {
		J = z
		p = q
		goto d
	}
	an = z
	aX = q
	goto L
aw:
	y = f - al + 4
	switch al - 2 {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
	}
	aO = y - 3
	bX = int32(*(*int8)(unsafe.Add(a, uint32(aO))))
	if bX < 0 {
		z = y
		q = aO
		goto c
	}
aB:
	aP = y - 2
	bY = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	if bY < 0 {
		z = y
		q = aP
		goto c
	}
aC:
	aQ = y - 1
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(aQ))))
	if bZ < 0 {
		z = y
		q = aQ
		goto c
	}
	W = y
	goto ax
az:
	aS = B + int32(uint32(base.I32_ctz(aR))>>3)
	if aS != 0 {
		J = B
		p = aS
		goto d
	}
	r = B
	goto a
u:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	aW = base.B2i32(0 <= aV)
	if 0 <= aV {
		r = aW
		goto a
	}
	z = aW
	q = H
	goto c
v:
	aU = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	b2 = base.B2i32(aU < 0)
	if aU < 0 {
		z = b2
		q = I
		goto c
	}
	goto u
aA:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	b1 = base.B2i32(aT < 0)
	if aT < 0 {
		z = b1
		q = x
		goto c
	}
	goto v
M:
	if L == 2097152 {
		a3 = C
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1048576
	m.StepsLeft = b
	return C
N:
	if uint32(c) <= uint32(d) {
		r = ab
		goto a
	}
	aY = d
	goto O
Q:
	m.StepsLeft = b - 1
	b7 = Fn3603(m, D, c, l)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	b8 = m.G1
	if b8 == aZ {
		a4 = D
		a5 = ao
		a6 = as
		a7 = aq
		a8 = ar
		a9 = aZ
		goto i
	}
	N = b7
	goto R
S:
	if N <= 0 {
		goto aD
	}
	at = D + N
	if uint32(at) < uint32(c) {
		D = at
		as = N
		goto P
	}
	a1 = at
	goto T
aD:
	if N == -1 {
		goto aE
	}
	a0 = 0
aF:
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	m.StepsLeft = b
	return D - d
aE:
	a0 = 3145728
	goto aF
U:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2097152
	goto V
W:
	a2 = au
	goto X
Z:
	m.StepsLeft = b
	return a3
}
func Fn8222(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, b1, b2, b3, b4, b5, u, b6, b7, b8, b9, ca, cb, c, d, B int32
	var a5, a6, i, cc, cd, ce, cf, cg, ch, ci, f, cj, ck, a7, I, g int32
	var cl, W, a8, a9, X, cm, ba, cn, v, bb, bc, Y, aw, bd, ax, ay int32
	var co, be, J, cp, bf, cq, cr, bg, bh, bi, bj, Z, cs, aa, ct, cu int32
	var cv, cw, cx, cy, ab, cz, cA, cB, cC, ac, az, aA, aB, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, bk, bl, cL, cM, bm, cN, cO, cP, cQ, cR, cS int32
	var cT, ad, cU, cV, cW, bn, bo, cX, E, cY, cZ, F, bp, c0, bq, c1 int32
	var c2, c3, c4, c5, c6, c7, w, c8, c9, da, db, dc, dd, de, br, df int32
	var bs, dg, dh, di, bt, dj, dk, bu, bv, dl, dm, dn, do, dp, dq, bw int32
	var dr, ds, dt, du, dv, bx, dw, G, dx, by, aC, bz, dy, K, x, y int32
	var dz, bA, dA, dB, bB, dC, bC, bD, bE, bF, aD, dD, bG, dE, dF, L int32
	var dG, bH, N, ae, af, bI, dH, ag, dI, dJ, dK, dL, dM, dN, bJ, dO int32
	var dP, aE, aF, dQ, dR, dS, dT, dU, dV, dW, dX, bK, dY, dZ, d0, d1 int32
	var d2, d3, d4, d5, bL, d6, d7, d8, d9, ea, ah, ai, aG, aH, eb, ec int32
	var ed, aI, ee, O, P, Q, R, ef, bM, aJ, aK, aL, eg, eh, aj, ei int32
	var ej, ek, bN, aM, aN, aO, el, em, ak, en, eo, ep, bO, bP, aP, aQ int32
	var eq, er, al, am, es, et, eu, aR, aS, an, ao, ev, ew, ap, aq, ex int32
	var ey, ez, bQ, aT, aU, aV, eA, eB, ar, eC, eD, eE, bR, bS, bT, bU int32
	var eF, eG, aW, eH, eI, eJ, j, k, l, n, o, eK, eL, eM, eN, eO int32
	var eP, z, eQ, eR, eS int32
	var eT, e, h, bV, H, as, A, S, aX, aY, at, T, aZ, bW, p float64
	var eU, q, C, bX, bY, eV, D, s, eW, bZ, t, au, a0, U, a1, a2 int64
	var a3, av, a4, b0, r int64
	V = 0
	b1 = m.G1
	if b1 == 2 {
		goto k
	}
	c = l0
	d = l1
	B = l2
	a5 = V
	a6 = V
	i = V
	q = 0
	e = float64(0)
l:
	cc = m.G1
	if cc == 2 {
		goto m
	}
	f = V
n:
	cj = m.G1
	if cj == 0 {
		goto o
	}
	I = a5
	g = a6
p:
	cl = m.G1
	if cl == 0 {
		goto q
	}
	X = I
r:
	cm = m.G1
	if cm == 0 {
		goto s
	}
	J = X
t:
	cp = m.G1
	bf = 0
	if base.B2i32(cp == bf)|base.B2i32(f == bf) != 0 {
		goto u
	}
	D = q
v:
	cr = m.G1
	if cr == 0 {
		goto w
	}
	Z = J
	s = D
c:
	cs = m.G1
	if cs == 0 {
		goto x
	}
	aa = Z
y:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	E = aa
A:
	cY = m.G1
	cZ = m.G1
	if cZ != 0 {
		goto B
	}
	F = base.B2i32(E == 10)
C:
	if F != 0 {
		goto D
	}
	bp = 1
E:
	if bp == 0 {
		N = d
		ae = E
		af = F
		au = s
		goto f
	}
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	G = E
G:
	dx = m.G1
	if dx == 0 {
		goto H
	}
	K = d
	x = G
	y = F
I:
	dz = m.G1
	if dz|y == 0 {
		goto J
	}
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
	bZ = s
L:
	bB = K
	t = bZ
M:
	dC = m.G1
	if dC == 0 {
		goto N
	}
	aD = bB
O:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(f == 4) != 0 {
		goto P
	}
	L = aD
Q:
	dG = m.G1
	if dG == 0 {
		goto R
	}
	N = L
	ae = x
	af = y
	au = t
f:
	if B != 0 {
		goto S
	}
	bI = 16877069
T:
	dH = m.G1
	if dH != 0 {
		goto U
	}
	ag = bI
V:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(f == 5) != 0 {
		goto W
	}
X:
	ea = m.G1
	if ea == 0 {
		goto Y
	}
	ah = ag
	ai = N
	aG = ae
	aH = af
	a0 = au
Z:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 6) != 0 {
		goto aa
	}
	aI = ai
ab:
	ee = m.G1
	if ee == 0 {
		goto ac
	}
ad:
	O = ah
	P = aI
	Q = aG
	R = aH
	U = a0
	S = e
b:
	ef = m.G1
	if ef == 0 {
		goto ae
	}
	bM = O
	aJ = P
	aK = Q
	aL = R
	a1 = U
	aX = S
af:
	eg = m.G1
	if eg == 0 {
		goto ag
	}
	aj = bM
ah:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(f == 7) != 0 {
		goto ai
	}
aj:
	ek = m.G1
	if ek == 0 {
		goto ak
	}
	bN = aj
	aM = aJ
	aN = aK
	aO = aL
	a2 = a1
	aY = aX
al:
	el = m.G1
	if el == 0 {
		goto am
	}
	ak = bN
an:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(f == 8) != 0 {
		goto ao
	}
ap:
	ep = m.G1
	if ep == 0 {
		goto aq
	}
	bO = ak
	bP = aM
	aP = aN
	aQ = aO
	a3 = a2
	at = aY
ar:
	eq = m.G1
	if eq == 0 {
		goto as
	}
	al = bO
	am = bP
at:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(f == 9) != 0 {
		goto au
	}
av:
	eu = m.G1
	if eu == 0 {
		goto aw
	}
	aR = al
	aS = am
	an = aP
	ao = aQ
	av = a3
	T = at
g:
	ev = m.G1
	if ev == 0 {
		goto ax
	}
	ap = aR
	aq = aS
ay:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(f == 10) != 0 {
		goto az
	}
aA:
	ez = m.G1
	if ez == 0 {
		goto aB
	}
	bQ = ap
	aT = aq
	aU = an
	aV = ao
	a4 = av
	aZ = T
aC:
	eA = m.G1
	if eA == 0 {
		goto aD
	}
	ar = bQ
aE:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 11) != 0 {
		goto aF
	}
aG:
	eE = m.G1
	if eE == 0 {
		goto aH
	}
	bR = ar
	bS = aT
	bT = aU
	bU = aV
	b0 = a4
	bW = aZ
aI:
	eF = m.G1
	if eF == 0 {
		goto aJ
	}
	aW = bR
aK:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(f == 12) != 0 {
		goto aL
	}
aM:
	eJ = m.G1
	if eJ == 0 {
		goto aN
	}
	m.StepsLeft = b
	return
k:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 40
	b5 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	eT = *(*float64)(unsafe.Add(a, uint32(u)+20))
	eU = *(*int64)(unsafe.Add(a, uint32(u)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(u)+36))
	cb = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = b6
	d = cb
	B = b7
	a5 = b8
	a6 = b9
	i = ca
	q = eU
	e = eT
	goto l
a:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = o
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = g
	*(*float64)(unsafe.Add(a, uint32(z)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(z)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = n
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 40
	m.StepsLeft = b
	return
m:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	f = ci
	goto n
o:
	ck = m.G0
	a7 = ck + -64
	m.G0 = a7
	I = base.B2i32(d&1 == 0)
	g = a7
	goto p
q:
	if I != 0 {
		X = base.B2i32(d == 0)
		goto r
	}
	W = d >> 1
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_s(W)
	if B != 0 {
		goto aO
	}
	a9 = W
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	O = c
	P = a9
	Q = I
	R = i
	U = q
	S = e
	goto b
aO:
	a8 = base.B2i32(W < 0)
	if W < 0 {
		bM = c
		aJ = a8
		aK = I
		aL = i
		a1 = q
		aX = e
		goto af
	}
	a9 = a8
	goto aP
s:
	if X != 0 {
		Z = X
		s = q
		goto c
	}
	ba = d & 2
	if ba != 0 {
		Z = ba
		s = q
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	v = cn&31 - 4
	switch v {
	case 0:
		goto aQ
	default:
		Z = v
		s = q
		goto c
	case 6:
	}
	J = v
	goto t
aQ:
	h = *(*float64)(unsafe.Add(a, uint32(d+12)))
	if B != 0 {
		goto aR
	}
aS:
	bc = base.F64_ne(h, h)
	if bc != 0 {
		bO = c
		bP = bc
		aP = v
		aQ = i
		a3 = q
		at = h
		goto ar
	}
	Y = g + 48
	C = base.I64_reinterpret_f64(h)
	aw = base.I32_wrap_i64(int64(uint64(C)>>52)) & 2047
	bd = aw - 1023
	if 1075 <= uint32(aw) {
		goto aT
	}
	if uint32(aw) <= 1022 {
		goto aU
	}
	bX = base.I64_extend_i32_u(bd)
	if C<<(uint(bX)%64)&4503599627370495 == 0 {
		goto aV
	}
	bY = int64(-4503599627370496) >> (uint(bX) % 64) & C
	*(*int64)(unsafe.Add(a, uint32(Y))) = bY
	bV = base.F64_sub(h, base.F64_reinterpret_i64(bY))
aW:
	H = bV
d:
	as = *(*float64)(unsafe.Add(a, uint32(g)+48))
	if base.F64_ge(H, float64(0)) != 0 {
		goto aX
	}
	ay = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(H, float64(-1e+09)), float64(0.5)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ay
	if ay <= 0 {
		A = as
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1000000000 - ay
	A = base.F64_add(as, float64(-1))
e:
	co = base.B2i32(base.F64_ge(A, float64(-9.223372036854776e+18)) == 0)
	if base.F64_ge(A, float64(-9.223372036854776e+18)) == 0 {
		aR = c
		aS = co
		an = v
		ao = i
		av = q
		T = h
		goto g
	}
	be = base.B2i32(base.F64_lt(A, float64(9.223372036854776e+18)) == 0)
	if base.F64_lt(A, float64(9.223372036854776e+18)) == 0 {
		aR = c
		aS = be
		an = v
		ao = i
		av = q
		T = h
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_trunc_sat_f64_s(A)
	O = c
	P = be
	Q = v
	R = i
	U = q
	S = h
	goto b
aR:
	bb = base.F64_lt(h, float64(0))
	if bb != 0 {
		bN = c
		aM = bb
		aN = v
		aO = i
		a2 = q
		aY = h
		goto al
	}
	goto aS
aT:
	*(*float64)(unsafe.Add(a, uint32(Y))) = h
	if base.B2i32(bd == 1024)&base.B2i32(C&4503599627370495 != 0) != 0 {
		bV = h
		goto aW
	}
	H = base.F64_reinterpret_i64(C & int64(-9223372036854775807-1))
	goto d
aU:
	*(*int64)(unsafe.Add(a, uint32(Y))) = C & int64(-9223372036854775807-1)
	H = h
	goto d
aV:
	*(*float64)(unsafe.Add(a, uint32(Y))) = h
	H = base.F64_reinterpret_i64(C & int64(-9223372036854775807-1))
	goto d
aX:
	ax = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(H, float64(1e+09)), float64(0.5)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ax
	if ax < 1000000000 {
		A = as
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ax - 1000000000
	A = base.F64_add(as, float64(1))
	goto e
u:
	m.StepsLeft = b - 1
	eV = Fn5922(m, d)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		j = c
		k = d
		l = J
		n = i
		r = q
		p = e
		o = 0
		goto a
	}
	D = eV
	goto v
w:
	*(*int64)(unsafe.Add(a, uint32(c))) = D
	bg = 0
	bh = base.B2i32(B == bg)
	if bh == bg {
		goto aY
	}
	bj = bh
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	O = c
	P = bj
	Q = J
	R = i
	U = D
	S = e
	goto b
aY:
	bi = base.B2i32(D < 0)
	if D < 0 {
		bQ = c
		aT = bi
		aU = J
		aV = i
		a4 = D
		aZ = e
		goto aC
	}
	bj = bi
	goto aZ
x:
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = 3
	aa = g + 60
	goto y
z:
	cu = m.G1
	if cu == 2 {
		goto a0
	}
	ac = d
	az = 3713
	aA = 1
	aB = aa
a1:
	cD = m.G1
	cE = m.G1
	if cE == 2 {
		goto a2
	}
	bk = 0
a3:
	if base.B2i32(cD == 0)|base.B2i32(bk == 0) != 0 {
		goto a4
	}
	bm = ac
a5:
	cN = m.G1
	if cN == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bo = 1
	cX = m.G1
	if cX == bo {
		j = c
		k = d
		l = aa
		n = i
		r = s
		p = e
		o = bo
		goto a
	}
	E = bn
	goto A
a0:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 16
	cy = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(ab)))
	cA = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = cz
	az = cA
	aA = cB
	aB = cC
	goto a1
a7:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = bl
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aB
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 16
	bn = 0
	goto h
a2:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	bk = cK
	goto a3
a4:
	bl = 0
	m.StepsLeft = b - 1
	cL = Fn8631(m, ac, az, aA, aB, 10, bl)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto a7
	}
	bm = cL
	goto a5
a6:
	bn = bm
	goto h
B:
	F = i
	goto C
D:
	bp = cY
	goto E
F:
	bq = 0
	c1 = m.G1
	if c1 == 2 {
		goto a8
	}
	w = E
a9:
	c8 = m.G1
	if c8 == 2 {
		goto ba
	}
	br = bq
bb:
	df = m.G1
	if df != 0 {
		goto bc
	}
	bs = base.B2i32(w == 0)
bd:
	dg = m.G1
	if dg == 0 {
		goto be
	}
bf:
	di = m.G1
	bt = 0
	if base.B2i32(di == bt)|base.B2i32(br == bt) != 0 {
		goto bg
	}
	bu = w
bh:
	bv = bu
bi:
	dl = m.G1
	if dl == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dw = m.G1
	if dw == 1 {
		j = c
		k = d
		l = E
		n = F
		r = s
		p = e
		o = 2
		goto a
	}
	G = bx
	goto G
a8:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	w = c7
	goto a9
bk:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = 0
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	bw = 4
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + bw
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = w
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + bw
	bx = 0
	goto i
ba:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	br = de
	goto bb
bc:
	bs = bq
	goto bd
be:
	if bs != 0 {
		goto j
	}
	if w&3 != 0 {
		goto j
	}
	dh = *(*int32)(unsafe.Add(a, uint32(w)))
	if dh&31 == 7 {
		bv = w
		goto bi
	}
j:
	goto bf
bg:
	m.StepsLeft = b - 1
	dj = Fn6090(m, w, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto bk
	}
	bu = dj
	goto bh
bj:
	bx = bv
	goto i
H:
	if G == 2 {
		N = d
		ae = G
		af = F
		au = s
		goto f
	}
	by = 0
	m.StepsLeft = b - 1
	aC = Fn3081(m, G, by)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = aC
	bz = 1
	m.StepsLeft = b - 1
	dy = Fn3081(m, G, bz)
	a = m.M
	b = m.StepsLeft
	K = aC
	x = dy
	y = base.B2i32(aC&bz == by)
	goto I
J:
	bA = K >> 1
	bB = bA
	t = base.I64_extend_i32_s(bA)
	goto M
K:
	m.StepsLeft = b - 1
	eW = Fn5922(m, K)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		j = c
		k = K
		l = x
		n = y
		r = s
		p = e
		o = 3
		goto a
	}
	bZ = eW
	goto L
N:
	*(*int64)(unsafe.Add(a, uint32(c))) = t
	bC = 0
	bD = base.B2i32(B == bC)
	if bD == bC {
		goto bl
	}
	bF = bD
bm:
	*(*int32)(unsafe.Add(a, uint32(g))) = 2000000001
	aD = bF
	goto O
bl:
	bE = base.B2i32(t < 0)
	if t < 0 {
		bR = c
		bS = bE
		bT = x
		bU = y
		b0 = t
		bW = e
		goto aI
	}
	bF = bE
	goto bm
P:
	bG = 1
	m.StepsLeft = b - 1
	dE = Fn8619(m, x, 42, bG, g)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == bG {
		j = c
		k = aD
		l = x
		n = y
		r = t
		p = e
		o = 4
		goto a
	}
	L = dE
	goto Q
R:
	if L&1 == 0 {
		ah = c
		ai = L
		aG = x
		aH = y
		a0 = t
		goto Z
	}
	bH = L >> 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bH
	O = c
	P = bH
	Q = x
	R = y
	U = t
	S = e
	goto b
S:
	bI = 16850568
	goto T
U:
	ag = c
	goto V
W:
	dJ = m.G1
	if dJ == 2 {
		goto bn
	}
	aE = N
	aF = ag
bo:
	dQ = m.G1
	dR = m.G1
	if dR == 2 {
		goto bp
	}
	bK = 0
bq:
	if base.B2i32(dQ == 0)|base.B2i32(bK == 0) != 0 {
		goto br
	}
bs:
	dZ = m.G1
	if dZ == 0 {
		goto bt
	}
bu:
	d9 = m.G1
	if d9 == 1 {
		j = ag
		k = N
		l = ae
		n = af
		r = au
		p = e
		o = 5
		goto a
	}
	goto X
bn:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 8
	dN = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(bJ)))
	dP = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	aE = dO
	aF = dP
	goto bo
bv:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aE
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = aF
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 8
	goto bu
bp:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	bK = dX
	goto bq
br:
	m.StepsLeft = b - 1
	Fn4031(m, aE, aF, 16787813)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto bv
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.StepsLeft = b - 1
	ec = Fn5895(m, ai)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		j = ah
		k = ai
		l = aG
		n = aH
		r = a0
		p = e
		o = 6
		goto a
	}
	aI = ec
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aI
	goto ad
ae:
	m.G0 = g - -64
	m.StepsLeft = b
	return
ag:
	eh = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = eh
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3987(m, aj, 16866015, 0)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		j = aj
		k = aJ
		l = aK
		n = aL
		r = a1
		p = aX
		o = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	em = *(*int32)(unsafe.Add(a, _consts[4]))
	ak = em
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3987(m, ak, 16866015, 0)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		j = ak
		k = aM
		l = aN
		n = aO
		r = a2
		p = aY
		o = 8
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = at
	er = *(*int32)(unsafe.Add(a, _consts[45]))
	al = er
	am = g + 16
	goto at
au:
	m.StepsLeft = b - 1
	Fn3987(m, al, 16884150, am)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		j = al
		k = am
		l = aP
		n = aQ
		r = a3
		p = at
		o = 9
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = T
	ew = *(*int32)(unsafe.Add(a, _consts[45]))
	ap = ew
	aq = g + 32
	goto ay
az:
	m.StepsLeft = b - 1
	Fn3987(m, ap, 16884150, aq)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		j = ap
		k = aq
		l = an
		n = ao
		r = av
		p = T
		o = 10
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	eB = *(*int32)(unsafe.Add(a, _consts[4]))
	ar = eB
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn3987(m, ar, 16866015, 0)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		j = ar
		k = aT
		l = aU
		n = aV
		r = a4
		p = aZ
		o = 11
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	eG = *(*int32)(unsafe.Add(a, _consts[4]))
	aW = eG
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn3987(m, aW, 16866015, 0)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		j = aW
		k = bS
		l = bT
		n = bU
		r = b0
		p = bW
		o = 12
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8420(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, d8, d9, ea, eb, ec, z, ed, ee, ef, eg, eh, ei, ej, d, x int32
	var bW, bX, ab, N, A, ek, el, em, en, eo, ep, eq, e, er, bY, aW int32
	var aX, c, es, bZ, et, eu, ev, ac, ew, aY, b0, aZ, ex, a0, ey, ez int32
	var eA, eB, eC, b1, eD, eE, b2, b3, eF, eG, eH, eI, eJ, eK, eL, b4 int32
	var eM, eN, b5, eO, ad, ae, eP, eQ, b6, af, eR, b7, eS, eT, b8, a1 int32
	var eU, eV, eW, eX, eY, eZ, e0, b9, e1, e2, e3, ca, cb, e4, v, e5 int32
	var e6, cc, cd, e7, G, ag, e8, ah, e9, fa, ai, O, P, fb, fc, fd int32
	var aj, fe, ce, ff, cf, cg, ak, H, al, am, fg, ch, ci, cj, ck, a2 int32
	var q, p, r, fh, fi, I, fj, an, fk, fl, ao, fm, cl, fn, Q, fo int32
	var fp, fq, fr, fs, ap, ft, fu, fv, fw, aq, cm, cn, co, fx, fy, fz int32
	var fA, fB, fC, fD, cp, fE, fF, a3, cq, cr, cs, ct, cu, fG, ar, fH int32
	var cv, as, cw, at, fI, cx, fJ, cy, cz, cA, cB, cC, fK, a4, a5, fL int32
	var cD, fM, fN, fO, fP, fQ, fR, fS, fT, au, fU, fV, fW, fX, fY, cE int32
	var av, J, fZ, cF, f0, f1, f2, f3, f4, R, f5, f6, f7, f8, f9, aw int32
	var a6, ax, a7, a8, ga, gb, gc, gd, ge, gf, gg, a9, gh, cG, gi, gj int32
	var ba, gk, gl, bb, gm, gn, cH, gp, cI, gq, cJ, cK, cL, gr, gs, gt int32
	var gu, gv, gw, S, gx, gy, gz, cM, gA, ay, gB, gC, cN, bc, gD, az int32
	var gE, bd, gF, gG, gH, gI, gJ, cO, gK, gL, aA, cP, gM, gN, gO, gP int32
	var gQ, gR, gS, cQ, gT, cR, B, cS, gU, gV, gW, cT, gX, gY, be, gZ int32
	var cU, g0, g1, g2, g3, g4, g5, g6, cV, g7, g8, g9, cW, ha, bf, hb int32
	var T, bg, cX, cY, hc, hd, cZ, y, aB, K, bh, he, c0, hf, hg, hh int32
	var hi, hj, c1, hk, hl, aC, c2, hm, bi, hn, ho, hp, hq, hr, hs, ht int32
	var hu, c3, hv, hw, bj, hx, c4, hy, hz, bk, hA, hB, hC, hD, hE, hF int32
	var c5, hG, hH, hI, c6, hJ, s, hK, c7, aD, o, hL, c8, c9, da, t int32
	var bl, bm, hM, bn, hN, hO, db, u, aE, bo, hP, dc, bp, L, bq, aF int32
	var aG, U, hQ, hR, hS, aH, hT, dd, de, aI, C, w, hU, hV, aJ, hW int32
	var df, hX, hY, hZ, h0, h1, dg, h2, h3, D, dh, h4, h5, h6, h7, h8 int32
	var h9, ia, di, ib, ic, br, id, ie, bs, ig, dj, dk, ih, ii, dl, dm int32
	var ij, ik, il, im, in, io, ip, dn, iq, ir, is, do, it, V, iu, iv int32
	var iw, ix, iy, iz, iA, iB, iC, aK, iD, iE, iF, iG, iH, iI, iJ, iK int32
	var dp, iL, iM, iN, iO, iP, iQ, iR, dq, iS, iT, iU, iV, iW, dr, iX int32
	var ds, iY, iZ, aL, i0, dt, i1, W, i2, i3, i4, i5, i6, aM, i7, i8 int32
	var i9, ja, aN, du, dv, dw, jb, jc, jd, je, jf, jg, jh, dx, ji, jj int32
	var bt, dy, dz, dA, dB, dC, jk, aO, jl, dD, aP, dE, aQ, jm, dF, jn int32
	var dG, dH, dI, dJ, dK, jo, bu, bv, jp, dL, jq, jr, js, jt, ju, jv int32
	var jw, jx, aR, jy, jz, jA, jB, jC, jD, dM, X, Y, jE, dN, jF, jG int32
	var jH, jI, jJ, Z, jK, jL, jM, jN, jO, bw, bx, aS, by, bz, jP, jQ int32
	var jR, jS, jT, jU, jV, bA, jW, dO, jX, jY, bB, jZ, j0, bC, j1, j2 int32
	var dP, j3, j4, dQ, dR, dS, j5, j6, j7, j8, j9, ka, aa, kb, kc, kd int32
	var ke, kf, kg, dT, dU, dV, dW, dX, kh, aT, ki, kj, bD, kk, dY, kl int32
	var bE, bF, bG, bH, bI, km, bJ, bK, bL, bM, bN, kn, ko, aU, kp, kq int32
	var kr, dZ, bO, bP, bQ, bR, bS, bT, bU, ks, kt, aV, ku, kv, kw, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, kx, ky, bV, kz, kA, kB, f, g, h int32
	var i, j, k, l, n, kC, kD, kE, kF, kG, kH, E, kI, kJ, kK int32
	_ = j2
	F = 0
	d8 = m.G1
	if d8 == 2 {
		goto C
	}
	d = l0
	x = l1
	bW = F
	bX = F
	ab = F
	N = F
	A = F
D:
	ek = m.G1
	if ek == 2 {
		goto E
	}
	e = F
F:
	er = m.G1
	if er == 0 {
		goto G
	}
	aX = bW
	c = bX
H:
	es = m.G1
	bZ = 0
	if base.B2i32(es == bZ)|base.B2i32(e == bZ) != 0 {
		goto I
	}
J:
	eu = m.G1
	if eu == 0 {
		goto K
	}
	ac = aX
L:
	ew = m.G1
	if ew == 0 {
		goto M
	}
	aZ = ac
N:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(e == 1) != 0 {
		goto O
	}
	v = aZ
P:
	e5 = m.G1
	if e5 == 0 {
		goto Q
	}
	G = ab
	ag = N
R:
	e8 = m.G1
	if e8 == 0 {
		goto S
	}
	ai = v
	O = ag
	P = A
T:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(e == 2) != 0 {
		goto U
	}
	aj = ai
V:
	fe = m.G1
	if fe == 0 {
		goto W
	}
	cf = aj
	cg = G
X:
	ak = cf
	H = cg
	al = O
	am = P
b:
	fg = m.G1
	if fg != 0 {
		goto Y
	}
	ch = d + 16
	if H != 0 {
		goto Z
	}
	ci = ch
aa:
	cj = ch
	ck = ci
ab:
	a2 = cj
	q = al
	p = am
	r = ck
d:
	fh = m.G1
	if fh == 0 {
		goto ac
	}
	I = a2
ad:
	fj = m.G1
	if fj == 0 {
		goto ae
	}
	an = x
af:
	fk = m.G1
	if fk == 0 {
		goto ag
	}
	ao = an
ah:
	fm = m.G1
	if ao != 0 {
		goto ai
	}
	cl = 1
aj:
	if cl != 0 {
		goto ak
	}
al:
	fY = m.G1
	if fY == 0 {
		goto am
	}
	av = ao
	J = I
an:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(e == 4) != 0 {
		goto ao
	}
	ay = av
ap:
	gB = m.G1
	if gB == 0 {
		goto aq
	}
	cN = ay
	bc = J
ar:
	gD = m.G1
	if gD != 0 {
		goto as
	}
	az = c + 4
at:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(e == 5) != 0 {
		goto au
	}
	bf = az
av:
	hb = m.G1
	if hb == 0 {
		goto aw
	}
	y = bf
	aB = bc
	K = r
	bh = q
ax:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(e == 6) != 0 {
		goto ay
	}
	s = p
az:
	hK = m.G1
	if hK == 0 {
		goto aA
	}
	aD = aB
	o = bh
aB:
	hL = m.G1
	if hL == 0 {
		goto aC
	}
	da = aD
aD:
	t = y
	bl = da
	bm = K
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = m.G1
	if hM == 0 {
		goto aF
	}
	aF = t
	aG = bl
	U = bm
aG:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(e == 7) != 0 {
		goto aH
	}
	aH = aG
aI:
	hT = m.G1
	if hT == 0 {
		goto aJ
	}
	de = aH
aK:
	aI = aF
	C = de
	w = U
c:
	hU = m.G1
	if hU == 0 {
		goto aL
	}
	aJ = aI
aM:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(e == 8) != 0 {
		goto aN
	}
	V = aJ
aO:
	iu = m.G1
	if iu == 0 {
		goto aP
	}
aQ:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(e == 9) != 0 {
		goto aR
	}
	ds = V
aS:
	iY = m.G1
	if iY == 0 {
		goto aT
	}
	aL = ds
aU:
	i0 = m.G1
	if aL != 0 {
		goto aV
	}
	dt = 1
aW:
	if dt != 0 {
		goto aX
	}
aY:
	jC = m.G1
	if jC == 0 {
		goto aZ
	}
	X = aL
	Y = C
a0:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(e == 11) != 0 {
		goto a1
	}
a2:
	kf = m.G1
	if kf == 0 {
		goto a3
	}
a4:
	dT = X
	dU = Y
	dV = w
	dW = o
	dX = s
a5:
	kh = m.G1
	if kh == 0 {
		goto a6
	}
a7:
	bE = dT
	bF = dU
	bG = dV
	bH = dW
	bI = dX
e:
	km = m.G1
	if km == 0 {
		goto a8
	}
	bJ = bE
	bK = bF
	bL = bG
	bM = bH
	bN = bI
a9:
	kn = m.G1
	if kn == 0 {
		goto ba
	}
	aU = d
bb:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(e == 12) != 0 {
		goto bc
	}
bd:
	kr = m.G1
	if kr == 0 {
		goto be
	}
	dZ = aU
	bO = bJ
	bP = bK
	bQ = c
	bR = bL
	bS = e
	bT = bM
	bU = bN
bf:
	ks = m.G1
	if ks == 0 {
		goto bg
	}
	aV = dZ
bh:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(bS == 13) != 0 {
		goto bi
	}
bj:
	kw = m.G1
	if kw == 0 {
		goto bk
	}
	d0 = aV
	d1 = bO
	d2 = bP
	d3 = bQ
	d4 = bR
	d5 = bS
	d6 = bT
	d7 = bU
bl:
	kx = m.G1
	if kx == 0 {
		goto bm
	}
	bV = d0
bn:
	kz = m.G1
	if base.B2i32(kz == 0)|base.B2i32(d5 == 14) != 0 {
		goto bo
	}
bp:
	kB = m.G1
	if kB == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 28
	ec = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(z)))
	ee = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(z)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(z)+20))
	ei = *(*int32)(unsafe.Add(a, uint32(z)+24))
	ej = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d = ed
	x = ej
	bW = ee
	bX = ef
	ab = eg
	N = eh
	A = ei
	goto D
a:
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = n
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 4
	kH = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = l
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK + 28
	m.StepsLeft = b
	return 0
E:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	e = eq
	goto F
G:
	bY = m.G0
	aW = bY - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = x
	aX = bY
	c = aW
	goto H
I:
	m.StepsLeft = b - 1
	Fn3395(m, d)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		f = d
		g = x
		h = aX
		i = c
		j = ab
		k = N
		l = A
		n = 0
		goto a
	}
	goto J
K:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ac = base.B2i32(ev&1 == 0)
	goto L
M:
	if ac == 0 {
		goto br
	}
	b0 = ac
bs:
	a2 = b0
	q = N
	p = A
	r = d + 16
	goto d
bt:
	aZ = aY
	goto N
br:
	aY = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if aY != 0 {
		goto bt
	}
	b0 = aY
	goto bs
O:
	a0 = 0
	ey = m.G1
	if ey == 2 {
		goto bu
	}
	b2 = a0
	b3 = a0
bv:
	eF = m.G1
	if eF == 2 {
		goto bw
	}
	b4 = a0
bx:
	eM = m.G1
	if eM == 0 {
		goto by
	}
	ad = b2
	ae = b3
bz:
	eP = m.G1
	if eP == 0 {
		goto bA
	}
	af = ad
bB:
	eR = m.G1
	b7 = 0
	if base.B2i32(eR == b7)|base.B2i32(b4 == b7) != 0 {
		goto bC
	}
	b8 = af
bD:
	a1 = b8
f:
	eU = m.G1
	if eU == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cb = 1
	e4 = m.G1
	if e4 == cb {
		f = d
		g = x
		h = aZ
		i = c
		j = ab
		k = N
		l = A
		n = cb
		goto a
	}
	v = ca
	goto P
bu:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 8
	eC = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(b1)))
	eE = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	b2 = eD
	b3 = eE
	goto bv
bF:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = 0
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = af
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = ae
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 8
	ca = 0
	goto g
bw:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	b4 = eL
	goto bx
by:
	eN = m.G0
	b5 = eN - 16
	m.G0 = b5
	eO = *(*int32)(unsafe.Add(a, _consts[48]))
	ad = eO
	ae = b5
	goto bz
bA:
	if ad == 0 {
		goto bG
	}
	eQ = *(*int32)(unsafe.Add(a, _consts[49]))
	if eQ == 0 {
		a1 = ad
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = b6
	af = b6
	goto bB
bG:
	a1 = 18707968
	goto f
bC:
	m.StepsLeft = b - 1
	eS = Fn8859(m, af)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		goto bF
	}
	b8 = eS
	goto bD
bE:
	m.G0 = ae + 16
	ca = a1
	goto g
Q:
	if v == 0 {
		goto h
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(v+72))))
	if e6 != 0 {
		goto h
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(v+73))))
	if cc == 0 {
		a2 = v
		q = cc
		p = A
		r = d + 16
		goto d
	}
h:
	cd = 0
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	G = cd
	ag = base.B2i32(e7&1 == cd)
	goto R
S:
	if ag != 0 {
		ak = v
		H = G
		al = ag
		am = A
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+96)))
	e9 = base.B2i32(ah == 0)
	if ah == 0 {
		ak = v
		H = G
		al = ah
		am = e9
		goto b
	}
	fa = *(*int32)(unsafe.Add(a, uint32(v)))
	ai = fa
	O = ah
	P = c + 8
	goto T
U:
	m.StepsLeft = b - 1
	fc = Fn7458(m, O, ai, P)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		f = d
		g = x
		h = ai
		i = c
		j = G
		k = O
		l = P
		n = 2
		goto a
	}
	aj = fc
	goto V
W:
	ce = base.B2i32(aj == 0)
	if aj == 0 {
		ak = ce
		H = G
		al = O
		am = P
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cf = ce
	cg = ff
	goto X
Y:
	cj = ak
	ck = H
	goto ab
Z:
	ci = H
	goto aa
ac:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(r+78))))
	I = fi & 1
	goto ad
ae:
	if I != 0 {
		bJ = x
		bK = I
		bL = r
		bM = q
		bN = p
		goto a9
	}
	an = base.B2i32(x != 2)
	goto af
ag:
	if an != 0 {
		cN = an
		bc = I
		goto ar
	}
	fl = *(*int32)(unsafe.Add(a, _consts[60]))
	ao = fl
	goto ah
ai:
	cl = fm
	goto aj
ak:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(e == 3) != 0 {
		goto bH
	}
bI:
	goto al
bH:
	Q = 0
	fo = m.G1
	if fo == 2 {
		goto bJ
	}
	aq = c
	cm = Q
	cn = Q
	co = Q
bK:
	fx = m.G1
	if fx == 2 {
		goto bL
	}
	cp = Q
bM:
	fE = m.G1
	if fE == 0 {
		goto bN
	}
	cv = Q
	as = cm
	cw = cn
	at = co
bO:
	fI = m.G1
	if fI == 0 {
		goto bP
	}
	a5 = cw
bQ:
	fL = m.G1
	cD = 0
	if base.B2i32(fL == cD)|base.B2i32(cp == cD) != 0 {
		goto bR
	}
i:
	fN = m.G1
	if fN == 0 {
		goto bS
	}
j:
	fX = m.G1
	if fX == 1 {
		f = d
		g = ao
		h = I
		i = c
		j = r
		k = q
		l = p
		n = 3
		goto a
	}
	goto bI
bJ:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 16
	fs = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(ap)))
	fu = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = ft
	cm = fw
	cn = fu
	co = fv
	goto bK
bT:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = 0
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aq
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = as
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 16
	goto j
bL:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	cp = fD
	goto bM
bN:
	fF = m.G0
	a3 = fF - 16
	m.G0 = a3
	cq = *(*int32)(unsafe.Add(a, _consts[65]))
	cr = *(*int32)(unsafe.Add(a, _consts[60]))
	if cr != 0 {
		ar = cr
		goto k
	}
	cs = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = cs
	ct = 0
	cu = *(*int32)(unsafe.Add(a, uint32(cs+28)))
	if cu == ct {
		ar = ct
		goto k
	}
	fG = *(*int32)(unsafe.Add(a, uint32(cu+12)))
	ar = fG
k:
	fH = *(*int32)(unsafe.Add(a, uint32(cq+44)))
	cv = base.B2i32(ar != fH)
	as = a3
	cw = ar
	at = cq
	goto bO
bP:
	if cv == 0 {
		goto bU
	}
	cz = *(*int32)(unsafe.Add(a, _consts[60]))
	if cz != 0 {
		a4 = cz
		goto l
	}
	cA = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = cA
	cB = 0
	cC = *(*int32)(unsafe.Add(a, uint32(cA+28)))
	if cC == cB {
		a4 = cB
		goto l
	}
	fK = *(*int32)(unsafe.Add(a, uint32(cC+12)))
	a4 = fK
l:
	a5 = a4
	goto bQ
bU:
	cx = at + 48
	fJ = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = fJ + 1
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy
	*(*int32)(unsafe.Add(a, uint32(aq))) = cy
	goto i
bR:
	m.StepsLeft = b - 1
	Fn9080(m, a5, at, aq)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		goto bT
	}
	goto i
bS:
	m.G0 = as + 16
	goto j
am:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	cE = c + 8
	av = cE
	J = cE
	goto an
ao:
	cF = 0
	f0 = m.G1
	if f0 == 2 {
		goto bV
	}
	aw = 4637
	a6 = d
	ax = av
	a7 = J
	a8 = cF
bW:
	ga = m.G1
	if ga == 2 {
		goto bX
	}
	a9 = cF
bY:
	gh = m.G1
	cG = 0
	if base.B2i32(gh == cG)|base.B2i32(a9 == cG) != 0 {
		goto bZ
	}
	ba = ax
b0:
	gk = m.G1
	if gk == 0 {
		goto b1
	}
	bb = a8
b2:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(a9 == 1) != 0 {
		goto b3
	}
	cI = aw
b4:
	gq = m.G1
	if gq == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gA = m.G1
	if gA == 1 {
		f = d
		g = av
		h = J
		i = c
		j = r
		k = q
		l = p
		n = 4
		goto a
	}
	ay = cM
	goto ap
bV:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 20
	f4 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(R)))
	f6 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	f9 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aw = f5
	a6 = f9
	ax = f6
	a7 = f7
	a8 = f8
	goto bW
n:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = cL
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aw
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = cK
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 20
	cM = 0
	goto m
bX:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	a9 = gg
	goto bY
bZ:
	m.StepsLeft = b - 1
	gi = Fn4494(m, ax)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		cJ = ax
		cK = a8
		cL = 0
		goto n
	}
	ba = gi
	goto b0
b1:
	m.StepsLeft = b - 1
	gl = Fn4147(m)
	a = m.M
	b = m.StepsLeft
	bb = gl
	goto b2
b3:
	m.StepsLeft = b - 1
	gn = Fn8121(m, aw, a6, ba, a7, 0, bb)
	a = m.M
	b = m.StepsLeft
	cH = 1
	gp = m.G1
	if gp == cH {
		cJ = ba
		cK = bb
		cL = cH
		goto n
	}
	cI = gn
	goto b4
b5:
	cM = cI
	goto m
aq:
	gC = *(*int32)(unsafe.Add(a, _consts[60]))
	if gC == 0 {
		dT = ay
		dU = J
		dV = r
		dW = q
		dX = p
		goto a5
	}
	bE = ay
	bF = J
	bG = r
	bH = q
	bI = p
	goto e
as:
	az = cN
	goto at
au:
	bd = 0
	gF = m.G1
	if gF == 2 {
		goto b6
	}
	aA = az
	cP = bd
b7:
	gM = m.G1
	if gM == 2 {
		goto b8
	}
	cQ = bd
b9:
	gT = m.G1
	if gT == 0 {
		goto ca
	}
	B = cP
	cS = bd
cb:
	gU = m.G1
	if gU == 0 {
		goto cc
	}
cd:
	gW = m.G1
	cT = 0
	if base.B2i32(gW == cT)|base.B2i32(cQ == cT) != 0 {
		goto ce
	}
	be = B
cf:
	gZ = m.G1
	if gZ == 0 {
		goto cg
	}
ch:
	cU = be
ci:
	g0 = m.G1
	if g0 == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ha = m.G1
	if ha == 1 {
		f = d
		g = az
		h = bc
		i = c
		j = r
		k = q
		l = p
		n = 5
		goto a
	}
	bf = cW
	goto av
b6:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 8
	gJ = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(cO)))
	gL = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	aA = gK
	cP = gL
	goto b7
ck:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = 0
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = aA
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = B
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 8
	cW = 0
	goto o
b8:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	cQ = gS
	goto b9
ca:
	cR = *(*int32)(unsafe.Add(a, uint32(aA)))
	B = cR
	cS = base.B2i32(cR == 0)
	goto cb
cc:
	if cS != 0 {
		goto p
	}
	if B&3 != 0 {
		goto p
	}
	gV = *(*int32)(unsafe.Add(a, uint32(B)))
	if gV&31 == 5 {
		cU = B
		goto ci
	}
p:
	goto cd
ce:
	m.StepsLeft = b - 1
	gX = Fn6088(m, B, 5, 16860564, 3377)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		goto ck
	}
	be = gX
	goto cf
cg:
	*(*int32)(unsafe.Add(a, uint32(aA))) = be
	goto ch
cj:
	cW = cU
	goto o
aw:
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if bg == 0 {
		dZ = d
		bO = bf
		bP = bg
		bQ = c
		bR = T
		bS = e
		bT = q
		bU = p
		goto bf
	}
	cX = T + 16
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	hc = base.B2i32(cY&32 == 0)
	if cY&32 == 0 {
		goto cl
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = hd
cm:
	y = cZ
	aB = bg
	K = T
	bh = hc
	goto ax
cl:
	cZ = cX
	goto cm
ay:
	c0 = 0
	hf = m.G1
	if hf == 2 {
		goto cn
	}
	aC = K
	c2 = c0
co:
	hm = m.G1
	if hm != 0 {
		goto cp
	}
	bi = 0
cq:
	hn = m.G1
	ho = m.G1
	if ho == 2 {
		goto cr
	}
	c3 = c0
cs:
	if base.B2i32(hn == 0)|base.B2i32(c3 == 0) != 0 {
		goto ct
	}
	bj = aC
cu:
	hx = m.G1
	if hx == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hJ = m.G1
	if hJ == 1 {
		f = d
		g = y
		h = aB
		i = c
		j = K
		k = bh
		l = p
		n = 6
		goto a
	}
	s = c6
	goto az
cw:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = 0
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = aC
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = bi
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 8
	c6 = 0
	goto q
cn:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 8
	hj = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = *(*int32)(unsafe.Add(a, uint32(c1)))
	hl = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	aC = hk
	c2 = hl
	goto co
cp:
	bi = c2
	goto cq
cr:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 4
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	c3 = hu
	goto cs
ct:
	m.StepsLeft = b - 1
	hv = Fn3562(m, aC)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		goto cw
	}
	bj = hv
	goto cu
cv:
	if bj < 0 {
		bk = bi
		goto r
	}
	c4 = bj & 16777215
	hy = *(*int32)(unsafe.Add(a, _consts[74]))
	if hy <= c4 {
		bk = 0
		goto r
	}
	hz = *(*int32)(unsafe.Add(a, uint32(c4<<4)+uint32(_consts[75])))
	bk = hz
r:
	c6 = bk
	goto q
aA:
	c7 = y + aB
	aD = base.B2i32(uint32(c7) <= uint32(y))
	o = c7
	goto aB
aC:
	if aD != 0 {
		aI = y
		C = aD
		w = K
		goto c
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	c9 = base.B2i32(c8 == 0)
	if c8 == 0 {
		aI = y
		C = c9
		w = K
		goto c
	}
	da = c9
	goto aD
aF:
	if uint32(o) <= uint32(t) {
		d0 = d
		d1 = t
		d2 = bl
		d3 = c
		d4 = bm
		d5 = e
		d6 = o
		d7 = s
		goto bl
	}
	bn = t + 2
	if uint32(o) < uint32(bn) {
		u = t
		goto s
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if hN != 58 {
		u = t
		goto s
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	if hO == 58 {
		goto cx
	}
	db = t
cy:
	u = db
s:
	if uint32(o) <= uint32(u) {
		L = u
		bq = bn
		goto t
	}
	aE = u
	bo = o - u
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if hP == 58 {
		L = aE
		bq = bo
		goto t
	}
	dc = 1
	bp = bo - dc
	if bp != 0 {
		aE = aE + dc
		bo = bp
		goto cz
	}
	L = o
	bq = bp
t:
	if L == u {
		aI = L
		C = u
		w = bq
		goto c
	}
	aF = L
	aG = u
	U = L - u
	goto aG
cx:
	db = bn
	goto cy
aH:
	m.StepsLeft = b - 1
	hR = Fn7929(m, aG, U, s, 0)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		f = d
		g = aF
		h = aG
		i = c
		j = U
		k = o
		l = s
		n = 7
		goto a
	}
	aH = hR
	goto aI
aJ:
	dd = base.B2i32(aH == 10)
	if aH == 10 {
		t = aF
		bl = dd
		bm = U
		goto aE
	}
	de = dd
	goto aK
aL:
	hV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = hV
	goto aM
aN:
	df = 0
	hX = m.G1
	if hX == 2 {
		goto cA
	}
	D = aJ
	dh = df
cB:
	h4 = m.G1
	if h4 == 2 {
		goto cC
	}
	di = df
cD:
	ib = m.G1
	if ib == 0 {
		goto cE
	}
	br = dh
cF:
	id = m.G1
	if id == 0 {
		goto cG
	}
	bs = br
cH:
	ig = m.G1
	dj = 0
	if base.B2i32(ig == dj)|base.B2i32(di == dj) != 0 {
		goto cI
	}
	dl = D
cJ:
	dm = dl
cK:
	ij = m.G1
	if ij == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	it = m.G1
	if it == 1 {
		f = d
		g = aJ
		h = C
		i = c
		j = w
		k = o
		l = s
		n = 8
		goto a
	}
	V = do
	goto aO
cA:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 8
	h1 = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(h1)))
	h2 = *(*int32)(unsafe.Add(a, uint32(dg)))
	h3 = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	D = h2
	dh = h3
	goto cB
cM:
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(il))) = 0
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 4
	ip = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = D
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = bs
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 8
	do = 0
	goto u
cC:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 4
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	di = ia
	goto cD
cE:
	ic = *(*int32)(unsafe.Add(a, uint32(D)))
	br = base.B2i32(ic&18432 == 2048)
	goto cF
cG:
	if br != 0 {
		dm = D
		goto cK
	}
	m.StepsLeft = b - 1
	ie = Fn6051(m, D)
	a = m.M
	b = m.StepsLeft
	bs = ie
	goto cH
cI:
	dk = 1
	m.StepsLeft = b - 1
	ih = Fn7526(m, bs, D, dk)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == dk {
		goto cM
	}
	dl = ih
	goto cJ
cL:
	do = dm
	goto u
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	goto aQ
aR:
	iw = m.G1
	if iw == 2 {
		goto cN
	}
	aK = V
cO:
	iD = m.G1
	iE = m.G1
	if iE == 2 {
		goto cP
	}
	dp = 0
cQ:
	if base.B2i32(iD == 0)|base.B2i32(dp == 0) != 0 {
		goto cR
	}
cS:
	iM = m.G1
	if iM == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iX = m.G1
	if iX == 1 {
		f = d
		g = V
		h = C
		i = c
		j = w
		k = o
		l = s
		n = 9
		goto a
	}
	ds = dr
	goto aS
cN:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 4
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	aK = iC
	goto cO
cU:
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = 0
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	dq = 4
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + dq
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = aK
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + dq
	dr = 0
	goto v
cP:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 4
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	dp = iK
	goto cQ
cR:
	m.StepsLeft = b - 1
	Fn6624(m, aK)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		goto cU
	}
	goto cS
cT:
	dr = aK
	goto v
aT:
	iZ = *(*int32)(unsafe.Add(a, _consts[60]))
	aL = iZ
	goto aU
aV:
	dt = i0
	goto aW
aX:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(e == 10) != 0 {
		goto cV
	}
cW:
	goto aY
cV:
	W = 0
	i2 = m.G1
	if i2 == 2 {
		goto cX
	}
	aN = c
	du = W
	dv = W
	dw = W
cY:
	jb = m.G1
	if jb == 2 {
		goto cZ
	}
	dx = W
c0:
	ji = m.G1
	if ji == 0 {
		goto c1
	}
	dD = W
	aP = du
	dE = dv
	aQ = dw
c2:
	jm = m.G1
	if jm == 0 {
		goto c3
	}
	bv = dE
c4:
	jp = m.G1
	dL = 0
	if base.B2i32(jp == dL)|base.B2i32(dx == dL) != 0 {
		goto c5
	}
w:
	jr = m.G1
	if jr == 0 {
		goto c6
	}
x:
	jB = m.G1
	if jB == 1 {
		f = d
		g = aL
		h = C
		i = c
		j = w
		k = o
		l = s
		n = 10
		goto a
	}
	goto cW
cX:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 16
	i6 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(i6)))
	i7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	i8 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	ja = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aN = i7
	du = ja
	dv = i8
	dw = i9
	goto cY
c7:
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = 0
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 4
	jx = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aN
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = aP
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 16
	goto x
cZ:
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je - 4
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	dx = jh
	goto c0
c1:
	jj = m.G0
	bt = jj - 16
	m.G0 = bt
	dy = *(*int32)(unsafe.Add(a, _consts[65]))
	dz = *(*int32)(unsafe.Add(a, _consts[60]))
	if dz != 0 {
		aO = dz
		goto y
	}
	dA = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = dA
	dB = 0
	dC = *(*int32)(unsafe.Add(a, uint32(dA+28)))
	if dC == dB {
		aO = dB
		goto y
	}
	jk = *(*int32)(unsafe.Add(a, uint32(dC+12)))
	aO = jk
y:
	jl = *(*int32)(unsafe.Add(a, uint32(dy+44)))
	dD = base.B2i32(aO != jl)
	aP = bt
	dE = aO
	aQ = dy
	goto c2
c3:
	if dD == 0 {
		goto c8
	}
	dH = *(*int32)(unsafe.Add(a, _consts[60]))
	if dH != 0 {
		bu = dH
		goto z
	}
	dI = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = dI
	dJ = 0
	dK = *(*int32)(unsafe.Add(a, uint32(dI+28)))
	if dK == dJ {
		bu = dJ
		goto z
	}
	jo = *(*int32)(unsafe.Add(a, uint32(dK+12)))
	bu = jo
z:
	bv = bu
	goto c4
c8:
	dF = aQ + 48
	jn = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = jn + 1
	*(*int32)(unsafe.Add(a, uint32(dF))) = dG
	*(*int32)(unsafe.Add(a, uint32(aN))) = dG
	goto w
c5:
	m.StepsLeft = b - 1
	Fn9080(m, bv, aQ, aN)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		goto c7
	}
	goto w
c6:
	m.G0 = aP + 16
	goto x
aZ:
	jD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = jD
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	dM = c + 8
	X = dM
	Y = dM
	goto a0
a1:
	dN = 0
	jF = m.G1
	if jF == 2 {
		goto c9
	}
	bw = 4637
	bx = d
	aS = X
	by = Y
	bz = dN
da:
	jP = m.G1
	if jP == 2 {
		goto db
	}
	bA = dN
dc:
	jW = m.G1
	dO = 0
	if base.B2i32(jW == dO)|base.B2i32(bA == dO) != 0 {
		goto dd
	}
	bB = aS
de:
	jZ = m.G1
	if jZ == 0 {
		goto df
	}
	bC = bz
dg:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(bA == 1) != 0 {
		goto dh
	}
di:
	j4 = m.G1
	if j4 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ke = m.G1
	if ke == 1 {
		f = d
		g = X
		h = Y
		i = c
		j = w
		k = o
		l = s
		n = 11
		goto a
	}
	goto a2
c9:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 20
	jJ = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jK = *(*int32)(unsafe.Add(a, uint32(Z)))
	jL = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	jM = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	jN = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	jO = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bw = jK
	bx = jO
	aS = jL
	by = jM
	bz = jN
	goto da
B:
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = dS
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 4
	ka = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bw
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = dQ
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = dR
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 20
	goto A
db:
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS - 4
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	bA = jV
	goto dc
dd:
	m.StepsLeft = b - 1
	jX = Fn4494(m, aS)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		dQ = aS
		dR = bz
		dS = 0
		goto B
	}
	bB = jX
	goto de
df:
	m.StepsLeft = b - 1
	j0 = Fn4147(m)
	a = m.M
	b = m.StepsLeft
	bC = j0
	goto dg
dh:
	m.StepsLeft = b - 1
	j2 = Fn8121(m, bw, bx, bB, by, 0, bC)
	a = m.M
	b = m.StepsLeft
	dP = 1
	j3 = m.G1
	if j3 == dP {
		dQ = bB
		dR = bC
		dS = dP
		goto B
	}
	goto di
a3:
	kg = *(*int32)(unsafe.Add(a, _consts[60]))
	if kg != 0 {
		bE = X
		bF = Y
		bG = w
		bH = o
		bI = s
		goto e
	}
	goto a4
a6:
	aT = *(*int32)(unsafe.Add(a, _consts[65]))
	ki = *(*int32)(unsafe.Add(a, uint32(aT+184)))
	kj = *(*int32)(unsafe.Add(a, uint32(aT+44)))
	if ki == kj {
	}
	bD = aT + 48
	kk = *(*int32)(unsafe.Add(a, uint32(bD)))
	dY = kk - 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = dY
	*(*int32)(unsafe.Add(a, uint32(c))) = dY
	kl = *(*int32)(unsafe.Add(a, uint32(bD)))
	if kl == 0 {
		goto dj
	}
dk:
	goto a7
dj:
	*(*int32)(unsafe.Add(a, uint32(aT+44))) = 0
	goto dk
a8:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
ba:
	ko = *(*int32)(unsafe.Add(a, _consts[14]))
	aU = ko
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn3987(m, aU, 16877517, 0)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		f = aU
		g = bJ
		h = bK
		i = c
		j = bL
		k = bM
		l = bN
		n = 12
		goto a
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	kt = *(*int32)(unsafe.Add(a, _consts[4]))
	aV = kt
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn3987(m, aV, 16877719, 0)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		f = aV
		g = bO
		h = bP
		i = bQ
		j = bR
		k = bT
		l = bU
		n = 13
		goto a
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	ky = *(*int32)(unsafe.Add(a, _consts[4]))
	bV = ky
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn3987(m, bV, 16842344, 0)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		f = bV
		g = d1
		h = d2
		i = d3
		j = d4
		k = d6
		l = d7
		n = 14
		goto a
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, dg, dh, di, dj, dk, h, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, e, c, z, ah, ai, b4, N, b5, O, P, dv, dw, dx, dy, dz int32
	var dA, dB, j, dC, dD, aj, ak, A, dE, b6, dF, dG, a8, dH, a9, ba int32
	var bb, bc, al, dI, dJ, b7, dK, am, dL, dM, an, b8, d, b9, ao, Q int32
	var ap, F, dN, aq, dO, dP, dQ, bd, dR, dS, be, dT, ar, R, dU, bf int32
	var bg, ca, cb, bh, G, dV, bi, dW, dX, dY, dZ, d0, cc, d1, d2, cd int32
	var ce, d3, d4, d5, d6, d7, d8, d9, cf, ea, eb, cg, ec, as, at, ed int32
	var ee, ch, au, ef, ci, eg, eh, cj, bj, ei, ej, ek, el, em, en, eo int32
	var ck, ep, eq, er, cl, es, n, et, eu, cm, ev, cn, H, av, ew, aw int32
	var ex, ey, S, ax, T, ez, eA, eB, ay, eC, co, eD, cp, cq, I, az int32
	var aA, aB, cr, eE, cs, aC, aD, aE, aF, aG, eF, bk, ct, cu, bl, f int32
	var U, V, W, eG, X, eH, eI, eJ, aH, B, eK, aI, eL, eM, eN, eO int32
	var eP, Y, eQ, eR, eS, eT, eU, k, l, cv, cw, cx, eV, eW, eX, eY int32
	var eZ, e0, e1, aJ, e2, e3, cy, C, bm, e4, e5, e6, bn, e7, e8, bo int32
	var e9, fa, fb, aK, bp, bq, fc, cz, fd, fe, aL, ff, fg, aM, fh, fi int32
	var cA, fj, br, fk, fl, fm, fn, fo, bs, bt, bu, fp, fq, fr, fs, ft int32
	var fu, Z, fv, fw, fx, fy, fz, fA, fB, D, fC, cB, fD, bv, bw, cC int32
	var cD, cE, fE, cF, cG, aN, bx, fF, fG, cH, aO, fH, fI, fJ, fK, fL int32
	var fM, by, fN, fO, fP, aP, bz, bA, fQ, fR, fS, fT, fU, fV, fW, bB int32
	var fX, cI, fY, fZ, bC, f0, cJ, f1, f2, cK, cL, f3, f4, f5, f6, f7 int32
	var f8, bD, f9, ga, gb, gc, gd, cM, bE, bF, bG, ge, gf, bH, cN, cO int32
	var gg, gh, cP, cQ, cR, bI, aQ, aR, aS, gi, gj, gk, gl, gm, gn, aa int32
	var gp, gq, gr, gs, gt, aT, cS, cT, J, aU, gu, gv, gw, gx, gy, gz int32
	var gA, bJ, gB, gC, aV, E, aW, gD, cU, gE, gF, bK, gG, gH, gI, aX int32
	var gJ, bL, ab, gK, bM, cV, gL, gM, bN, cW, gN, gO, bO, cX, gP, gQ int32
	var cY, aY, gR, bP, bQ, bR, bS, cZ, gS, gT, gU, gV, gW, gX, aZ, gY int32
	var gZ, g0, g1, ac, bT, a0, a1, g2, g3, g4, g5, g6, g7, g8, a2, g9 int32
	var ha, c0, hb, c1, hc, hd, a3, he, hf, c2, hg, bU, hh, hi, hj, bV int32
	var bW, bX, hk, hl, hm, hn, ho, hp, a4, hq, hr, hs, c3, ht, hu, hv int32
	var c4, c5, c6, c7, hw, hx, hy, hz, hA, hB, ad, hC, hD, hE, hF, a5 int32
	var ae, a6, af, hG, c8, bY, K, hH, hI, hJ, hK, bZ, b0, c9, da, hL int32
	var hM, hN, hO, b1, db, dc, hP, hQ, dd, hR, hS, hT, hU, o, p, q int32
	var r, s, t, u, v, w, hV, hW, hX, hY, hZ, h0, i, h1, h2, h3 int32
	var h4, x, L, ag, de, b2, a7, b3, h5, df, y int64
	_ = hS
	g = 0
	dg = m.G1
	if dg == 2 {
		goto x
	}
	e = l0
	c = l1
	z = l2
	ah = g
	ai = g
	b4 = g
	N = g
	b5 = g
	O = g
	P = g
	x = 0
y:
	dv = m.G1
	if dv == 2 {
		goto z
	}
	j = g
A:
	dC = m.G1
	if dC == 0 {
		goto B
	}
	ak = b4
	A = b5
C:
	dE = m.G1
	b6 = 0
	if base.B2i32(dE == b6)|base.B2i32(j == b6) != 0 {
		goto D
	}
	a8 = ak
E:
	dH = m.G1
	if dH == 0 {
		goto F
	}
	bc = ah
	al = a8
G:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(j == 1) != 0 {
		goto H
	}
	am = bc
I:
	dL = m.G1
	dM = m.G1
	if dM != 0 {
		goto J
	}
	an = base.B2i32(am == 0)
K:
	if an != 0 {
		goto L
	}
	b8 = 1
M:
	if b8 != 0 {
		goto N
	}
	cu = am
	bl = an
	f = al
	U = N
	V = O
	W = P
O:
	eG = m.G1
	if eG != 0 {
		goto P
	}
	X = base.B2i32(f == 0)
Q:
	eH = m.G1
	if eH == 0 {
		goto R
	}
	aH = e
	B = bl
S:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(j == 5) != 0 {
		goto T
	}
U:
	fz = m.G1
	if fz == 0 {
		goto V
	}
	aN = aH
	bx = B
W:
	fF = m.G1
	if fF == 0 {
		goto X
	}
	aO = c
Y:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(j == 6) != 0 {
		goto Z
	}
aa:
	gd = m.G1
	if gd == 0 {
		goto ab
	}
	cM = aN
	bE = aO
	bF = X
	bG = bx
	ag = x
ac:
	ge = m.G1
	if ge == 0 {
		goto ad
	}
	cR = cM
ae:
	bI = cR
	aQ = bE
	aR = bF
	aS = bG
	b2 = ag
af:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(j == 7) != 0 {
		goto ag
	}
ah:
	a5 = bI
	ae = aQ
	a6 = aR
	af = aS
	a7 = b2
c:
	hG = m.G1
	if hG == 0 {
		goto ai
	}
	bY = a5
	K = a6
aj:
	hH = m.G1
	if hH == 0 {
		goto ak
	}
	df = a7
al:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(j == 8) != 0 {
		goto am
	}
b:
	hU = m.G1
	if hU == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 48
	dk = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	dm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	do = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dr = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ds = *(*int32)(unsafe.Add(a, uint32(h)+32))
	dt = *(*int32)(unsafe.Add(a, uint32(h)+36))
	h4 = *(*int64)(unsafe.Add(a, uint32(h)+40))
	du = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = dl
	c = du
	z = dm
	ah = dn
	ai = do
	b4 = dp
	N = dr
	b5 = dq
	O = ds
	P = dt
	x = h4
	goto y
a:
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = w
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 4
	h0 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = v
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = y
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 48
	m.StepsLeft = b
	return 0
z:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	j = dB
	goto A
B:
	dD = m.G0
	aj = dD - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = 10
	ak = aj + 8
	A = aj
	goto C
D:
	m.StepsLeft = b - 1
	dF = Fn8560(m, e, c, ak)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		o = e
		p = c
		q = ah
		r = ai
		s = ak
		t = N
		u = O
		v = P
		y = x
		w = 0
		goto a
	}
	a8 = dF
	goto E
F:
	if a8 == 0 {
		goto ao
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if a9 != 0 {
		ba = a9
		bb = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	ba = a9
	bb = e
h:
	bc = ba
	al = bb
	goto G
ao:
	ba = ah
	bb = 0
	goto h
H:
	m.StepsLeft = b - 1
	dJ = Fn8561(m, e)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	dK = m.G1
	if dK == b7 {
		o = e
		p = c
		q = bc
		r = ai
		s = al
		t = N
		u = O
		v = P
		y = x
		w = b7
		goto a
	}
	am = dJ
	goto I
J:
	an = ai
	goto K
L:
	b8 = dL
	goto M
N:
	d = am
	b9 = an
	ao = al
	Q = N
	ap = O
	F = P
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = m.G1
	if dN != 0 {
		goto aq
	}
	aq = A + 8
ar:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(j == 2) != 0 {
		goto as
	}
	bd = aq
at:
	dR = m.G1
	if dR == 0 {
		goto au
	}
	ar = bd
	R = ao
av:
	dU = m.G1
	if dU == 0 {
		goto aw
	}
	bh = ar
	G = ap
ax:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(j == 3) != 0 {
		goto ay
	}
	n = Q
az:
	et = m.G1
	if et == 0 {
		goto aA
	}
	H = bh
	av = F
aB:
	ew = m.G1
	if ew == 0 {
		goto aC
	}
	S = n
	ax = G
	T = av
aD:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(j == 4) != 0 {
		goto aE
	}
	ay = ax
aF:
	eC = m.G1
	if eC == 0 {
		goto aG
	}
	cp = H
	cq = ay
aH:
	I = cp
	az = S
	aA = cq
	aB = T
d:
	if I != 0 {
		goto aI
	}
	cr = d + 16
aJ:
	eE = m.G1
	if eE != 0 {
		goto aK
	}
	cs = cr
aL:
	aC = I
	aD = az
	aE = aA
	aF = aB
	aG = cs
i:
	eF = m.G1
	if eF == 0 {
		goto aM
	}
	ct = aG
aN:
	cu = ct
	bl = aC
	f = R
	U = aD
	V = aE
	W = aF
	goto O
aq:
	aq = b9
	goto ar
as:
	m.StepsLeft = b - 1
	dP = Fn8560(m, d, c, aq)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		o = e
		p = c
		q = d
		r = aq
		s = ao
		t = Q
		u = ap
		v = F
		y = x
		w = 2
		goto a
	}
	bd = dP
	goto at
au:
	if bd == 0 {
		be = ao
		goto j
	}
	dS = *(*int32)(unsafe.Add(a, uint32(z)))
	if dS != 0 {
		be = d
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	be = d
j:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ar = base.B2i32(dT&1 == 0)
	R = be
	goto av
aw:
	if ar == 0 {
		goto aO
	}
	ca = ar
	cb = ap
aP:
	aC = ca
	aD = Q
	aE = cb
	aF = F
	aG = d + 16
	goto i
aQ:
	bh = bg
	G = bf
	goto ax
aO:
	bf = d + 96
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bg != 0 {
		goto aQ
	}
	ca = bg
	cb = bf
	goto aP
ay:
	bi = 0
	dW = m.G1
	if dW == 2 {
		goto aR
	}
	cd = bi
	ce = bi
aS:
	d3 = m.G1
	if d3 == 2 {
		goto aT
	}
	cf = bi
aU:
	ea = m.G1
	if ea == 0 {
		goto aV
	}
	as = cd
	at = ce
aW:
	ed = m.G1
	if ed == 0 {
		goto aX
	}
	au = as
aY:
	ef = m.G1
	ci = 0
	if base.B2i32(ef == ci)|base.B2i32(cf == ci) != 0 {
		goto aZ
	}
	cj = au
a0:
	bj = cj
k:
	ei = m.G1
	if ei == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	es = m.G1
	if es == 1 {
		o = e
		p = c
		q = d
		r = bh
		s = R
		t = Q
		u = G
		v = F
		y = x
		w = 3
		goto a
	}
	n = cl
	goto az
aR:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 8
	d0 = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	d2 = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	cd = d1
	ce = d2
	goto aS
a2:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = au
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = at
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 8
	cl = 0
	goto l
aT:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	cf = d9
	goto aU
aV:
	eb = m.G0
	cg = eb - 16
	m.G0 = cg
	ec = *(*int32)(unsafe.Add(a, _consts[48]))
	as = ec
	at = cg
	goto aW
aX:
	if as == 0 {
		goto a3
	}
	ee = *(*int32)(unsafe.Add(a, _consts[49]))
	if ee == 0 {
		bj = as
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = ch
	au = ch
	goto aY
a3:
	bj = 18707968
	goto k
aZ:
	m.StepsLeft = b - 1
	eg = Fn8859(m, au)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		goto a2
	}
	cj = eg
	goto a0
a1:
	m.G0 = at + 16
	cl = bj
	goto l
aA:
	if n == 0 {
		goto m
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(n+72))))
	if eu != 0 {
		goto m
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(n+73))))
	if cm == 0 {
		aC = cm
		aD = n
		aE = G
		aF = F
		aG = d + 16
		goto i
	}
m:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cn = 0
	H = cn
	av = base.B2i32(ev&1 == cn)
	goto aB
aC:
	if av != 0 {
		I = H
		az = n
		aA = G
		aB = av
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	ex = base.B2i32(aw == 0)
	if aw == 0 {
		I = H
		az = n
		aA = aw
		aB = ex
		goto d
	}
	ey = *(*int32)(unsafe.Add(a, uint32(n)))
	S = ey
	ax = aw
	T = A + 12
	goto aD
aE:
	m.StepsLeft = b - 1
	eA = Fn7458(m, ax, S, T)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		o = e
		p = c
		q = d
		r = H
		s = R
		t = S
		u = ax
		v = T
		y = x
		w = 4
		goto a
	}
	ay = eA
	goto aF
aG:
	co = base.B2i32(ay == 0)
	if ay == 0 {
		I = H
		az = S
		aA = co
		aB = T
		goto d
	}
	eD = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cp = eD
	cq = co
	goto aH
aI:
	cr = I
	goto aJ
aK:
	cs = d
	goto aL
aM:
	bk = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	if bk != 0 {
		d = bk
		b9 = aC
		ao = R
		Q = aD
		ap = aE
		F = aF
		goto ap
	}
	ct = bk
	goto aN
P:
	X = cu
	goto Q
R:
	if X != 0 {
		aN = e
		bx = bl
		goto W
	}
	eI = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(z)))
	aH = eJ
	B = eI
	goto S
T:
	aI = 0
	eL = m.G1
	if eL == 2 {
		goto a4
	}
	k = aH
	l = f
	cv = aI
	cw = aI
	cx = aI
a5:
	eV = m.G1
	if eV == 2 {
		goto a6
	}
	aJ = aI
a7:
	e2 = m.G1
	if e2 == 0 {
		goto a8
	}
	C = cw
	bm = cx
a9:
	e4 = m.G1
	if e4 == 0 {
		goto ba
	}
	aK = k
	bp = cv
	bq = bm
bb:
	fc = m.G1
	cz = 0
	if base.B2i32(fc == cz)|base.B2i32(aJ == cz) != 0 {
		goto bc
	}
	aL = aK
bd:
	ff = m.G1
	if ff == 0 {
		goto be
	}
	aM = l
bf:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(aJ == 1) != 0 {
		goto bg
	}
	br = aM
bh:
	fk = m.G1
	if fk == 0 {
		goto bi
	}
bj:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(aJ == 2) != 0 {
		goto bk
	}
bl:
	fn = m.G1
	if fn == 0 {
		goto bm
	}
e:
	fo = m.G1
	if fo == 0 {
		goto bn
	}
n:
	fy = m.G1
	if fy == 1 {
		o = aH
		p = c
		q = X
		r = B
		s = f
		t = U
		u = V
		v = W
		y = x
		w = 5
		goto a
	}
	goto U
a4:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 20
	eP = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	eR = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	k = eQ
	l = eR
	cv = eU
	cw = eS
	cx = eT
	goto a5
f:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = bu
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bs
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = bp
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 20
	goto n
a6:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	aJ = e1
	goto a7
a8:
	e3 = m.G0
	cy = e3 - 16
	m.G0 = cy
	C = cy
	bm = base.B2i32(k == 0)
	goto a9
ba:
	if bm != 0 {
		goto e
	}
	if k == l {
		goto e
	}
	if k&3 != 0 {
		bn = k
		goto o
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if e5&31 != 28 {
		bn = k
		goto o
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	bn = e6
o:
	if l&3 != 0 {
		bo = l
		goto p
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if e7&31 != 28 {
		bo = l
		goto p
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	bo = e8
p:
	if bn == bo {
		goto e
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	fa = Fn4004(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fb = Fn8563(m, k)
	a = m.M
	b = m.StepsLeft
	aK = fb
	bp = fa
	bq = e9
	goto bb
bc:
	m.StepsLeft = b - 1
	fd = Fn8432(m, aK)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		bs = aK
		bt = l
		bu = 0
		goto f
	}
	aL = fd
	goto bd
be:
	m.StepsLeft = b - 1
	fg = Fn8563(m, l)
	a = m.M
	b = m.StepsLeft
	aM = fg
	goto bf
bg:
	m.StepsLeft = b - 1
	fi = Fn8432(m, aM)
	a = m.M
	b = m.StepsLeft
	cA = 1
	fj = m.G1
	if fj == cA {
		bs = aL
		bt = aM
		bu = cA
		goto f
	}
	br = fi
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(C))) = bp
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn3987(m, bq, 16993885, C)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		bs = aL
		bt = br
		bu = 2
		goto f
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	m.G0 = C + 16
	goto n
V:
	if f&3 != 0 {
		D = f
		goto q
	}
	fA = *(*int32)(unsafe.Add(a, uint32(f)))
	if fA&31 != 28 {
		D = f
		goto q
	}
	fB = *(*int32)(unsafe.Add(a, uint32(f+4)))
	D = fB
q:
	L = *(*int64)(unsafe.Add(a, uint32(D+80)))
	fC = base.B2i32(L != 0)
	if L != 0 {
		cM = fC
		bE = c
		bF = D
		bG = B
		ag = L
		goto ac
	}
	cB = *(*int32)(unsafe.Add(a, _consts[60]))
	if cB != 0 {
		a5 = cB
		ae = c
		a6 = D
		af = B
		a7 = L
		goto c
	}
	fD = m.G0
	bv = 16
	bw = fD - bv
	m.G0 = bw
	cC = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(cC+28)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+12)))
	fE = *(*int32)(unsafe.Add(a, uint32(cD+bv)))
	cF = *(*int32)(unsafe.Add(a, uint32(fE+32)))
	m.G0 = bw + bv
	cG = base.B2i32(cF == cE)
	if cF == cE {
		a5 = cG
		ae = c
		a6 = D
		af = B
		a7 = L
		goto c
	}
	bI = cG
	aQ = c
	aR = D
	aS = B
	b2 = L
	goto af
X:
	if c&1 != 0 {
		goto bo
	}
	m.StepsLeft = b - 1
	fG = Fn7939(m, c)
	a = m.M
	b = m.StepsLeft
	cH = fG
bp:
	aO = cH
	goto Y
bo:
	cH = c<<8 | 14
	goto bp
Z:
	fI = m.G1
	if fI == 2 {
		goto bq
	}
	aP = 16819966
	bz = aN
	bA = aO
br:
	fQ = m.G1
	if fQ == 2 {
		goto bs
	}
	bB = 0
bt:
	fX = m.G1
	cI = 0
	if base.B2i32(fX == cI)|base.B2i32(bB == cI) != 0 {
		goto bu
	}
	bC = aP
bv:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(bB == 1) != 0 {
		goto bw
	}
bx:
	f2 = m.G1
	if f2 == 0 {
		goto by
	}
bz:
	gc = m.G1
	if gc == 1 {
		o = aN
		p = aO
		q = X
		r = bx
		s = f
		t = U
		u = V
		v = W
		y = x
		w = 6
		goto a
	}
	goto aa
bq:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 12
	fM = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(by)))
	fO = *(*int32)(unsafe.Add(a, uint32(by)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(by)+8))
	aP = fN
	bz = fO
	bA = fP
	goto br
r:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = cL
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = cK
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = bA
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 12
	goto bz
bs:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	bB = fW
	goto bt
bu:
	m.StepsLeft = b - 1
	fY = Fn7532(m, aP)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		cK = aP
		cL = 0
		goto r
	}
	bC = fY
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn4115(m, bC, bz, bA)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	f1 = m.G1
	if f1 == cJ {
		cK = bC
		cL = cJ
		goto r
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	gf = m.G0
	bH = gf - 16
	m.G0 = bH
	cN = *(*int32)(unsafe.Add(a, _consts[60]))
	if cN != 0 {
		goto bA
	}
	cO = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = cO
	gg = *(*int32)(unsafe.Add(a, uint32(cO+28)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg+12)))
	cP = gh
bB:
	de = *(*int64)(unsafe.Add(a, uint32(cP+8)))
	m.G0 = bH + 16
	cQ = base.B2i32(ag == de)
	if ag == de {
		a5 = cQ
		ae = bE
		a6 = bF
		af = bG
		a7 = ag
		goto c
	}
	cR = cQ
	goto ae
bA:
	cP = cN
	goto bB
ag:
	gj = m.G1
	if gj == 2 {
		goto bC
	}
	aT = aS
	cS = g
	cT = g
	J = aQ
	aU = aR
bD:
	gu = m.G1
	if gu == 2 {
		goto bE
	}
	bJ = g
bF:
	gB = m.G1
	if gB == 0 {
		goto bG
	}
	E = cS
	aW = cT
bH:
	gD = m.G1
	cU = 0
	if base.B2i32(gD == cU)|base.B2i32(bJ == cU) != 0 {
		goto bI
	}
	bK = aT
bJ:
	gG = m.G1
	if gG == 0 {
		goto bK
	}
	bR = bK
	bS = aW
	cZ = J
bL:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(bJ == 1) != 0 {
		goto bM
	}
bN:
	hu = m.G1
	if hu == 0 {
		goto bO
	}
bP:
	hv = m.G1
	if hv == 0 {
		goto bQ
	}
s:
	hF = m.G1
	if hF == 1 {
		o = bI
		p = aQ
		q = aR
		r = aS
		s = f
		t = U
		u = V
		v = W
		y = b2
		w = 7
		goto a
	}
	goto ah
bC:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 20
	gn = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(aa)))
	gq = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	gs = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	aT = gt
	cS = gq
	cT = gr
	J = gs
	aU = gp
	goto bD
t:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = c7
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aU
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = c6
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = c5
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 20
	goto s
bE:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	bJ = gA
	goto bF
bG:
	gC = m.G0
	aV = gC - 16
	m.G0 = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = 2
	E = aV
	aW = aV + 12
	goto bH
bI:
	m.StepsLeft = b - 1
	gE = Fn6696(m, aU, aT, aW)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		c4 = aT
		c5 = aW
		c6 = J
		c7 = 0
		goto t
	}
	bK = gE
	goto bJ
bK:
	if bK != 0 {
		goto bP
	}
	gH = *(*int32)(unsafe.Add(a, _consts[76]))
	gI = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aX = 0
	gJ = m.G0
	bL = gJ - 16
	if 174 < uint32(J) {
		goto bR
	}
	ab = J
bS:
	if ab == 0 {
		bP = aX
		goto u
	}
	gK = *(*int32)(unsafe.Add(a, _consts[77]))
	if uint32(gK) <= uint32(ab) {
		bP = aX
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = bM
	cV = bM + 20
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(bM+16))))
	if gL&1 == 0 {
		goto bT
	}
	bN = cV
bU:
	cW = int32(uint32(ab) >> 9)
	gN = *(*int32)(unsafe.Add(a, uint32(bN)))
	if uint32(gN) <= uint32(cW) {
		aY = aX
		goto v
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bN+4)))
	bO = *(*int32)(unsafe.Add(a, uint32(gO+cW<<2)))
	if bO == 0 {
		aY = aX
		goto v
	}
	cX = bO + 20
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(bO+16))))
	if gP&1 != 0 {
		goto bV
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = gQ
bW:
	aY = cY + ab&511<<3 + 8
v:
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = bL + 12
	if aY == 0 {
		goto bX
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	bP = gR
u:
	bQ = bP
bY:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(E))) = bQ
	bR = gH
	bS = gI
	cZ = bQ
	goto bL
bR:
	ab = int32(uint32(J) >> 4)
	goto bS
bT:
	gM = *(*int32)(unsafe.Add(a, uint32(cV)))
	bN = gM
	goto bU
bV:
	cY = cX
	goto bW
bX:
	bQ = 0
	goto bY
bM:
	gT = m.G1
	if gT == 2 {
		goto bZ
	}
	ac = bR
	bT = bS
	a0 = 16820932
	a1 = E
b0:
	g2 = m.G1
	if g2 == 2 {
		goto b1
	}
	a2 = 0
b2:
	g9 = m.G1
	if g9 == 0 {
		goto b3
	}
b4:
	hb = m.G1
	c1 = 0
	if base.B2i32(hb == c1)|base.B2i32(a2 == c1) != 0 {
		goto b5
	}
	a3 = a0
b6:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(a2 == 1) != 0 {
		goto b7
	}
	bU = ac
b8:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(a2 == 2) != 0 {
		goto b9
	}
ca:
	hj = m.G1
	if hj == 0 {
		goto cb
	}
cc:
	c3 = 1
	ht = m.G1
	if ht == c3 {
		c4 = bR
		c5 = bS
		c6 = cZ
		c7 = c3
		goto t
	}
	goto bN
bZ:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 16
	gX = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	gZ = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	ac = gY
	bT = gZ
	a0 = g0
	a1 = g1
	goto b0
g:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = bX
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = bV
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = a1
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 16
	goto cc
b1:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	a2 = g8
	goto b2
b3:
	ha = m.G0
	c0 = ha - 16
	m.G0 = c0
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = a1
	goto b4
b5:
	m.StepsLeft = b - 1
	hc = Fn7442(m, a0, a1)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		bV = ac
		bW = a0
		bX = 0
		goto g
	}
	a3 = hc
	goto b6
b7:
	m.StepsLeft = b - 1
	hf = Fn3991(m, ac, a3)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	hg = m.G1
	if hg == c2 {
		bV = ac
		bW = a3
		bX = c2
		goto g
	}
	bU = hf
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn6656(m, bU, bT)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		bV = bU
		bW = a3
		bX = 2
		goto g
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	m.G0 = E + 16
	goto s
ai:
	c8 = *(*int32)(unsafe.Add(a, uint32(z)))
	bY = base.B2i32(c8 == 0)
	K = c8
	goto aj
ak:
	if bY != 0 {
		goto b
	}
	if K == f {
		goto b
	}
	hI = *(*int32)(unsafe.Add(a, uint32(K)))
	if hI&31 != 2 {
		goto b
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(K+80)))
	if b3 == 0 {
		goto cd
	}
	hO = m.G0
	b1 = hO - 16
	m.G0 = b1
	db = *(*int32)(unsafe.Add(a, _consts[60]))
	if db != 0 {
		goto ce
	}
	dc = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = dc
	hP = *(*int32)(unsafe.Add(a, uint32(dc+28)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP+12)))
	dd = hQ
cf:
	h5 = *(*int64)(unsafe.Add(a, uint32(dd+8)))
	m.G0 = b1 + 16
	if base.B2i32(b3 == h5) == 0 {
		goto b
	}
w:
	df = b3
	goto al
cd:
	hJ = *(*int32)(unsafe.Add(a, _consts[60]))
	if hJ != 0 {
		goto w
	}
	hK = m.G0
	bZ = 16
	b0 = hK - bZ
	m.G0 = b0
	c9 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(c9+28)))
	hL = *(*int32)(unsafe.Add(a, uint32(da+12)))
	hM = *(*int32)(unsafe.Add(a, uint32(da+bZ)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM+32)))
	m.G0 = b0 + bZ
	if base.B2i32(hN == hL) == 0 {
		goto b
	}
	goto w
ce:
	dd = db
	goto cf
am:
	m.StepsLeft = b - 1
	hS = Fn8483(m, K, ae, 10)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		o = bY
		p = ae
		q = K
		r = af
		s = f
		t = U
		u = V
		v = W
		y = df
		w = 8
		goto a
	}
	goto b
an:
	m.G0 = A + 16
	m.StepsLeft = b
	return af
}
func Fn8646(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bM, bN, bO, bP, bQ, k, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, l, f, aK, aL, aM, aN, aO, aP, aQ, aR, aS, am int32
	var aT, b4, b5, b6, b7, b8, b9, ca, p, cb, cc, aU, cd, an, ce, ao int32
	var cf, aV, B, q, C, D, cg, ch, ap, aW, ci, aX, L, aY, F, aZ int32
	var cj, a0, a1, a2, aq, a3, a4, ar, a5, a6, ck, a7, as, cl, at, cm int32
	var a8, G, H, N, au, r, av, cn, O, P, co, a9, cp, cq, aw, cr int32
	var cs, ct, ba, bb, bc, Q, bd, d, cu, be, bf, I, ax, g, cv, ay int32
	var az, cw, cx, aA, cy, bg, aB, cz, cA, aC, bh, bi, R, J, K, cB int32
	var cC, bj, cD, S, cE, cF, cG, bk, bl, bm, T, U, j, i, cH, bn int32
	var cI, bo, cJ, bp, cK, V, h, c, cL, W, cM, cN, cO, cP, cQ, X int32
	var cR, cS, cT, cU, Y, bq, br, bs, cV, cW, cX, cY, cZ, c0, c1, aD int32
	var c2, c3, aE, c4, Z, E, aF, c5, bt, c6, c7, aG, c8, c9, bu, da int32
	var db, dc, dd, de, bv, bw, df, dg, dh, di, dj, dk, aa, dl, dm, dn int32
	var bx, do, aH, dp, dq, ab, e, dr, ds, by, aI, dt, bz, du, ac, dv int32
	var dw, ad, bA, dx, dy, dz, ae, dA, dB, dC, af, dD, dE, bB, dF, bC int32
	var dG, ag, bD, dH, bE, dI, dJ, ah, dK, bF, ai, dL, dM, bG, dN, dO int32
	var aj, bH, dP, dQ, dR, ak, dS, bI, dT, dU, al, dV, dW, bJ, dX, bK int32
	var dY, dZ, aJ, d0, bL, d1, d2, s, t, u, v, w, x, y, z, A int32
	var d3, d4, d5, d6, d7, d8, n, d9, ea, eb int32
	var ec, ed, ee int64
	o = 0
	bM = m.G1
	if bM == 2 {
		goto i
	}
	l = l0
	f = l1
	aK = o
	aL = o
	aM = o
	aN = o
	aO = o
	aP = o
	aQ = o
	aR = o
	aS = o
	am = o
	aT = o
j:
	b4 = m.G1
	if b4 == 2 {
		goto k
	}
	p = o
l:
	cb = m.G1
	if cb == 0 {
		goto m
	}
	aV = aL
	B = aM
	q = aP
	C = aQ
	D = aS
n:
	cg = m.G1
	if cg == 0 {
		goto o
	}
	G = aK
	H = aV
	N = aN
	au = aO
	r = aR
	av = aT
p:
	cn = m.G1
	if cn == 0 {
		goto q
	}
	O = N
	P = au
r:
	co = m.G1
	a9 = 0
	if base.B2i32(co == a9)|base.B2i32(p == a9) != 0 {
		goto s
	}
	aw = P
t:
	cr = m.G1
	if cr == 0 {
		goto u
	}
	bb = G
	bc = aw
v:
	Q = bb
	bd = O
	d = bc
w:
	cu = m.G1
	if cu == 0 {
		goto x
	}
	I = H
	ax = bd
	g = am
y:
	cv = m.G1
	if cv == 0 {
		goto z
	}
	R = I
	J = B
	K = ax
A:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(p == 1) != 0 {
		goto B
	}
	S = R
C:
	cE = m.G1
	if cE == 0 {
		goto D
	}
	bl = S
	bm = q
E:
	T = bl
	U = J
	j = K
	i = bm
c:
	cH = m.G1
	if cH == 0 {
		goto F
	}
	V = Q
	h = T
	c = U
G:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(p == 2) != 0 {
		goto H
	}
	aH = V
I:
	dp = m.G1
	if dp == 0 {
		goto J
	}
	ab = aH
	e = C
K:
	dr = m.G1
	if dr == 0 {
		goto L
	}
	aI = ab
M:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(p == 3) != 0 {
		goto N
	}
O:
	ac = aI
d:
	dv = m.G1
	dw = m.G1
	if dw != 0 {
		goto P
	}
	ad = base.B2i32(h&266 == 0)
Q:
	if ad != 0 {
		goto R
	}
	bA = 1
S:
	if bA != 0 {
		goto T
	}
U:
	dz = m.G1
	if dz != 0 {
		goto V
	}
	ae = base.B2i32(h&16384 == 0)
W:
	dA = m.G1
	if dA == 0 {
		goto X
	}
	af = ae
Y:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(p == 5) != 0 {
		goto Z
	}
aa:
	bB = af
ab:
	dF = m.G1
	bC = 1
	dG = m.G1
	if dG != 0 {
		goto ac
	}
	ag = base.B2i32(h&bC == 0)
ad:
	if ag != 0 {
		goto ae
	}
	bD = bC
af:
	if bD != 0 {
		goto ag
	}
ah:
	dJ = m.G1
	if dJ != 0 {
		goto ai
	}
	ah = base.B2i32(h&1024 == 0)
aj:
	dK = m.G1
	if dK == 0 {
		goto ak
	}
	ai = ah
al:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(p == 7) != 0 {
		goto am
	}
an:
	bG = ai
ao:
	dN = m.G1
	dO = m.G1
	if dO != 0 {
		goto ap
	}
	aj = base.B2i32(h&2048 == 0)
aq:
	if aj != 0 {
		goto ar
	}
	bH = 1
as:
	if bH != 0 {
		goto at
	}
au:
	dR = m.G1
	if dR != 0 {
		goto av
	}
	ak = base.B2i32(h&532 == 0)
aw:
	dS = m.G1
	if dS == 0 {
		goto ax
	}
	al = ak
ay:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(p == 9) != 0 {
		goto az
	}
aA:
	bJ = al
aB:
	dX = m.G1
	if dX == 0 {
		goto aC
	}
	aJ = i
aD:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(p == 10) != 0 {
		goto aE
	}
b:
	d2 = m.G1
	if d2 == 0 {
		goto aF
	}
aG:
	m.StepsLeft = b
	return
i:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 52
	bQ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	bS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(k)+32))
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+36))
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+40))
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+44))
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+48))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = bR
	f = b3
	aK = bS
	aL = bT
	aM = bU
	aN = bV
	aO = bW
	aP = bX
	aQ = bY
	aR = bZ
	aS = b0
	am = b1
	aT = b2
	goto j
a:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = A
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = av
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 52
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
	p = ca
	goto l
m:
	cc = m.G0
	aU = cc - 16
	m.G0 = aU
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	an = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if an != 0 {
		goto aH
	}
	ao = 0
aI:
	cf = *(*int32)(unsafe.Add(a, uint32(ao+20)))
	aV = an
	B = ao
	q = cf & 20351
	C = cd
	D = aU
	goto n
aH:
	ce = *(*int32)(unsafe.Add(a, uint32(an+12)))
	ao = ce
	goto aI
o:
	if q == 0 {
		goto aJ
	}
aK:
	ap = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aW = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	ci = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = C - ci
	L = aX >> 2
	aY = 0
	F = *(*int32)(unsafe.Add(a, uint32(aW+60)))
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	switch aZ {
	case 0:
		at = aY
		goto e
	case 1:
		goto aL
	default:
	}
	cj = *(*int32)(unsafe.Add(a, uint32(F+4)))
	a0 = F + (cj+aZ<<3+15)&-8
	if L <= 53 {
		goto aM
	}
	aq = L - 54
	a3 = a0 + int32(uint32(aq)>>9)*80
	a4 = a3 + 48
	ar = int32(uint32(aq)>>6) & 7
	if ar != 0 {
		goto aN
	}
	a6 = 0
aO:
	ee = *(*int64)(unsafe.Add(a, uint32(a4+ar<<3+16)))
	ck = *(*int32)(unsafe.Add(a, uint32(a4)))
	a7 = base.I32_wrap_i64(base.I64_popcnt(ee<<(uint(base.I64_extend_i32_u(aq^-1))%64))) + (ck + a6)
aP:
	as = F + a7<<3
aQ:
	if as == 0 {
		at = aY
		goto e
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(as+4))))
	at = cl
e:
	cm = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	a8 = 0
	G = q
	H = ap
	N = base.B2i32(cm == a8)
	au = a8
	r = at
	av = aX
	goto p
aJ:
	ch = *(*int32)(unsafe.Add(a, uint32(B+60)))
	if ch == 0 {
		goto b
	}
	goto aK
aL:
	as = F + 8
	goto aQ
aM:
	a1 = 9
	a2 = base.I32_div_s(L, a1)
	ec = *(*int64)(unsafe.Add(a, uint32(a0+a2<<3)))
	a7 = base.I32_wrap_i64(int64(uint64(ec)>>(uint(base.I64_extend_i32_u((L-a2*a1)*7))%64))) & 127
	goto aP
aN:
	ed = *(*int64)(unsafe.Add(a, uint32(a3+56)))
	a5 = 9
	a6 = base.I32_wrap_i64(int64(uint64(ed)>>(uint(base.I64_extend_i32_u(ar*a5-a5))%64))) & 511
	goto aO
q:
	if N != 0 {
		Q = G
		bd = N
		d = au
		goto w
	}
	O = D + 12
	P = B + 36
	goto r
s:
	m.StepsLeft = b - 1
	cp = Fn7458(m, P, H, O)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		s = G
		t = H
		u = B
		v = O
		w = P
		x = q
		y = C
		z = am
		A = 0
		goto a
	}
	aw = cp
	goto t
u:
	if aw != 0 {
		goto aR
	}
	ba = G
aS:
	bb = ba
	bc = H
	goto v
aR:
	cs = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+4)))
	ba = q | ct
	goto aS
x:
	be = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	I = be
	ax = bf
	g = int32(uint32(bf)>>6) & 1
	goto y
z:
	if g == 0 {
		goto aT
	}
	if ax&2 == 0 {
		goto aU
	}
	bg = I
aV:
	aB = *(*int32)(unsafe.Add(a, uint32(bg-8)))
	cz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if cz&126976 == 24576 {
		aC = aB
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	aC = cA
f:
	bh = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+24)))
	if bi == 0 {
		goto aW
	}
	R = B + 36
	J = D + 8
	K = bh
	goto A
aT:
	T = I
	U = B
	j = 0
	i = q
	goto c
aU:
	ay = I
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay-8)))
	if az != 0 {
		goto aY
	}
aZ:
	cx = *(*int32)(unsafe.Add(a, uint32(ay-4)))
	aA = cx & -4
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if cy&2 == 0 {
		ay = aA
		goto aX
	}
	bg = aA
	goto aV
aY:
	cw = *(*int32)(unsafe.Add(a, uint32(az)))
	if cw&126976 == 24576 {
		aC = az
		goto f
	}
	goto aZ
aW:
	T = bi
	U = B
	j = 0
	i = q
	goto c
B:
	m.StepsLeft = b - 1
	cC = Fn7458(m, R, K, J)
	a = m.M
	b = m.StepsLeft
	bj = 1
	cD = m.G1
	if cD == bj {
		s = Q
		t = R
		u = J
		v = K
		w = d
		x = q
		y = C
		z = g
		A = bj
		goto a
	}
	S = cC
	goto C
D:
	cF = base.B2i32(S == 0)
	if S == 0 {
		T = cF
		U = J
		j = K
		i = q
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(cG+4)))
	bl = bk
	bm = q | bk
	goto E
F:
	bn = Q & r
	if g|bn == 0 {
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l+72)))
	if cI != 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if bo != 0 {
		goto a0
	}
	bp = 0
a1:
	cK = *(*int32)(unsafe.Add(a, uint32(C)))
	V = cK
	h = bn
	c = bp + 16
	goto G
a0:
	cJ = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	bp = cJ
	goto a1
H:
	W = 0
	cM = m.G1
	if cM == 2 {
		goto a2
	}
	Y = V
	bq = W
	br = W
	bs = W
a3:
	cV = m.G1
	if cV == 2 {
		goto a4
	}
	aD = W
a5:
	c2 = m.G1
	if c2 == 0 {
		goto a6
	}
	Z = bq
	E = br
	aF = bs
a7:
	c5 = m.G1
	bt = 0
	if base.B2i32(c5 == bt)|base.B2i32(aD == bt) != 0 {
		goto a8
	}
	aG = Z
a9:
	c8 = m.G1
	if c8 == 0 {
		goto ba
	}
bb:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(aD == 1) != 0 {
		goto bc
	}
bd:
	db = m.G1
	if db == 0 {
		goto be
	}
bf:
	dc = m.G1
	if dc == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	do = m.G1
	if do == 1 {
		s = V
		t = h
		u = c
		v = j
		w = d
		x = i
		y = C
		z = g
		A = 2
		goto a
	}
	aH = bx
	goto I
a2:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 16
	cQ = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(X)))
	cS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Y = cR
	bq = cU
	br = cS
	bs = cT
	goto a3
h:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = bw
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aF
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 16
	bx = 0
	goto g
a4:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	aD = c1
	goto a5
a6:
	c3 = m.G0
	aE = c3 - 16
	m.G0 = aE
	c4 = *(*int32)(unsafe.Add(a, _consts[79]))
	Z = c4
	E = aE
	aF = aE + 12
	goto a7
a8:
	m.StepsLeft = b - 1
	c6 = Fn7458(m, Z, Y, aF)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		bv = Z
		bw = 0
		goto h
	}
	aG = c6
	goto a9
ba:
	if aG != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn4007(m, 16835068, E)
	a = m.M
	b = m.StepsLeft
	bu = 1
	da = m.G1
	if da == bu {
		bv = aG
		bw = bu
		goto h
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	dd = *(*int32)(unsafe.Add(a, uint32(E)+12))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	m.G0 = E + 16
	bx = de
	goto g
J:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[80]))))
	ab = base.B2i32(r&256 == 0)
	e = dq
	goto K
L:
	if ab != 0 {
		ac = ab
		goto d
	}
	ds = base.B2i32(g == 0)
	if g == 0 {
		ac = ds
		goto d
	}
	by = base.B2i32(i&8 == 0)
	if i&8 == 0 {
		ac = by
		goto d
	}
	aI = by
	goto M
N:
	bz = 8
	m.StepsLeft = b - 1
	Fn8971(m, l, f, e, bz, bz, c, j, 10)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		s = aI
		t = h
		u = c
		v = j
		w = d
		x = i
		y = e
		z = g
		A = 3
		goto a
	}
	goto O
P:
	ad = ac
	goto Q
R:
	bA = dv
	goto S
T:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(p == 4) != 0 {
		goto bh
	}
bi:
	goto U
bh:
	m.StepsLeft = b - 1
	Fn8971(m, l, f, e, r, 266, c, d, 10)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		s = ad
		t = h
		u = c
		v = j
		w = d
		x = i
		y = e
		z = g
		A = 4
		goto a
	}
	goto bi
V:
	ae = ad
	goto W
X:
	if ae != 0 {
		bB = ae
		goto ab
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB-12)))
	af = dC
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn8971(m, l, f, e, r, 16384, c, d, af)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		s = af
		t = h
		u = c
		v = j
		w = d
		x = i
		y = e
		z = g
		A = 5
		goto a
	}
	goto aa
ac:
	ag = bB
	goto ad
ae:
	bD = dF
	goto af
ag:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(p == 6) != 0 {
		goto bj
	}
bk:
	goto ah
bj:
	bE = 1
	m.StepsLeft = b - 1
	Fn8971(m, l, f, e, r, bE, c, d, 10)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == bE {
		s = ag
		t = h
		u = c
		v = j
		w = d
		x = i
		y = e
		z = g
		A = 6
		goto a
	}
	goto bk
ai:
	ah = ag
	goto aj
ak:
	if ah != 0 {
		bG = ah
		goto ao
	}
	bF = 1
	ai = av>>(uint(bF)%32) | bF
	goto al
am:
	m.StepsLeft = b - 1
	Fn8971(m, l, f, e, r, 1024, c, d, ai)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		s = ai
		t = h
		u = c
		v = j
		w = d
		x = i
		y = e
		z = g
		A = 7
		goto a
	}
	goto an
ap:
	aj = bG
	goto aq
ar:
	bH = dN
	goto as
at:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(p == 8) != 0 {
		goto bl
	}
bm:
	goto au
bl:
	m.StepsLeft = b - 1
	Fn8971(m, l, f, e, r, 2048, c, d, 10)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		s = aj
		t = h
		u = c
		v = j
		w = d
		x = i
		y = e
		z = g
		A = 8
		goto a
	}
	goto bm
av:
	ak = aj
	goto aw
ax:
	if ak != 0 {
		bJ = ak
		goto aB
	}
	bI = 4
	dT = *(*int32)(unsafe.Add(a, uint32(f+bI)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT-bI)))
	al = dU
	goto ay
az:
	m.StepsLeft = b - 1
	Fn8971(m, l, f, e, r, 532, c, d, al)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		s = al
		t = h
		u = c
		v = j
		w = d
		x = i
		y = e
		z = g
		A = 9
		goto a
	}
	goto aA
aC:
	if r&512 == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	if i&16 == 0 {
		goto b
	}
	bK = 4
	dY = *(*int32)(unsafe.Add(a, uint32(f+bK)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY-bK)))
	aJ = dZ
	goto aD
aE:
	bL = 16
	m.StepsLeft = b - 1
	Fn8971(m, l, f, e, bL, bL, c, j, aJ)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		s = bJ
		t = h
		u = c
		v = j
		w = d
		x = aJ
		y = e
		z = g
		A = 10
		goto a
	}
	goto b
aF:
	m.G0 = D + 16
	goto aG
}
func Fn9049(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, dt, du, dv, dw, dx, x, dy, dz, dA, dB, dC, dD, dE, d, b4 int32
	var b5, L, y, b6, W, dF, dG, dH, dI, dJ, dK, dL, c, dM, dN, b7 int32
	var b8, au, av, e, dO, bc, dP, b9, dQ, dR, N, ca, dS, cb, dT, X int32
	var cc, dU, dV, aw, cd, bd, O, be, Y, ce, bf, cf, cg, ax, ay, ch int32
	var ci, dW, cj, ck, cl, az, Z, aA, dX, bg, cm, dY, dZ, P, cn, d0 int32
	var co, d1, aB, cp, aC, aD, bh, d2, bi, cq, d3, cr, aE, z, aa, t int32
	var Q, d4, ab, d5, cs, d6, d7, d8, d9, ea, ct, eb, ec, aF, bj, ed int32
	var bk, ee, ef, eg, eh, ei, ej, ek, el, cu, em, en, cv, eo, ep, eq int32
	var er, es, et, eu, cw, ev, ew, ex, cx, ey, bl, ez, aG, bm, eA, eB int32
	var cy, eC, bn, eD, bo, bp, bq, br, bs, eE, eF, cz, eG, cA, cB, cC int32
	var ac, ad, A, R, B, eH, bt, eI, u, C, o, cD, cE, eJ, eK, cF int32
	var cG, eL, cH, cI, cJ, D, E, F, bu, aH, eM, bv, ae, eN, bw, cK int32
	var eO, eP, bx, cL, eQ, eR, by, cM, eS, eT, cN, aI, eU, bz, aJ, cO int32
	var af, ag, bA, aK, eV, eW, eX, bB, eY, p, aL, aM, aN, S, aO, eZ int32
	var cP, cQ, e0, e1, T, cR, e2, cS, e3, cT, cU, e4, e5, G, v, ah int32
	var ai, e6, e7, cV, cW, e8, cX, aj, U, e9, ak, fa, fb, fc, fd, fe int32
	var ff, cY, fg, fh, aP, bC, fi, bD, fj, fk, fl, fm, fn, fo, fp, fq int32
	var cZ, fr, fs, c0, ft, fu, fv, fw, fx, fy, fz, c1, fA, fB, fC, c2 int32
	var fD, bE, fE, bF, bG, fF, fG, fH, c3, aQ, aR, al, am, fI, c4, an int32
	var V, H, I, fJ, fK, ao, ap, aq, fL, aS, bH, aT, bI, fM, fN, fO int32
	var c5, bJ, bK, n, r, J, s, fP, fQ, bL, fR, fS, fT, fU, fV, aU int32
	var fW, fX, fY, fZ, ar, aV, bM, aW, f0, f1, f2, f3, f4, f5, f6, aX int32
	var f7, c6, f8, f9, aY, ga, gb, c7, gc, bN, gd, ge, gf, c8, gg, bO int32
	var bP, bQ, gh, gi, gj, gk, gl, gm, aZ, gn, gp, gq, c9, gr, a0, gs int32
	var a1, gt, da, gu, gv, gw, gx, gy, a2, gz, gA, gB, gC, bR, bS, as int32
	var db, gD, gE, gF, gG, gH, gI, gJ, dc, gK, gL, bT, bU, gM, dd, gN int32
	var gO, de, gP, gQ, gR, gS, gT, gU, gV, a3, gW, gX, gY, df, gZ, q int32
	var g0, a4, g1, a5, g2, dg, g3, g4, g5, g6, g7, a6, g8, g9, ha, hb int32
	var bV, bW, at, dh, hc, hd, he, hf, hg, hh, hi, di, hj, hk, bX, bY int32
	var hl, dj, hm, hn, dk, ho, hp, hq, hr, hs, ht, hu, a7, hv, hw, hx int32
	var dl, hy, dm, bZ, hz, hA, hB, a8, hC, hD, dn, do, hE, hF, hG, hH int32
	var hI, hJ, dp, hK, hL, hM, hN, hO, a9, hP, hQ, hR, hS, b0, b1, ba int32
	var dq, hT, hU, hV, hW, hX, hY, hZ, dr, h0, h1, b2, b3, h2, ds, h3 int32
	var h4, h5, h6, h7, h8, h9, ia, ib, bb, ic, id, ie, ig, ih, f, g int32
	var h, i, j, k, l, ii, ij, ik, il, im, in, K, io, ip, iq int32
	_, _ = hF, h3
	w = 0
	dt = m.G1
	if dt == 2 {
		goto w
	}
	d = l0
	b4 = w
	b5 = w
	L = w
	y = w
	b6 = w
	W = w
x:
	dF = m.G1
	if dF == 2 {
		goto y
	}
	c = w
z:
	dM = m.G1
	if dM == 0 {
		goto A
	}
	au = b4
	av = b5
	e = b6
B:
	dO = m.G1
	if dO == 0 {
		goto C
	}
	az = au
	Z = av
	aA = W
D:
	dX = m.G1
	if dX == 0 {
		goto E
	}
	aE = az
	z = Z
	aa = L
	t = y
	Q = aA
F:
	d4 = m.G1
	if d4 == 0 {
		goto G
	}
	ab = aE
H:
	d5 = m.G1
	cs = 0
	if base.B2i32(d5 == cs)|base.B2i32(c == cs) != 0 {
		goto I
	}
	bl = aa
J:
	ez = m.G1
	if ez == 0 {
		ac = ab
		ad = z
		A = bl
		R = t
		B = Q
		goto c
	}
	aG = ab
	bm = bl
K:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(c == 1) != 0 {
		goto L
	}
	bn = bm
M:
	eD = m.G1
	if eD == 0 {
		ac = aG
		ad = z
		A = bn
		R = t
		B = Q
		goto c
	}
	bo = aG
	bp = z
	bq = bn
	br = t
	bs = Q
j:
	eE = m.G1
	if eE == 0 {
		goto N
	}
	cA = bo
	cB = bq
	cC = bs
O:
	ac = cA
	ad = bp
	A = cB
	R = br
	B = cC
c:
	eH = m.G1
	if eH == 0 {
		goto P
	}
	af = d
	ag = ac
	bA = ad
	aK = R
Q:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(c == 2) != 0 {
		goto R
	}
	bB = bA
S:
	eY = m.G1
	if eY == 0 {
		bJ = af
		bK = ag
		n = bB
		r = A
		J = aK
		s = B
		goto T
	}
	p = af
	aL = ag
	aM = bB
	aN = A
	S = aK
	aO = B
f:
	eZ = m.G1
	if eZ == 0 {
		goto U
	}
	G = aL
	v = aM
	ah = aN
	ai = aO
V:
	e6 = m.G1
	if e6 == 0 {
		goto W
	}
	aj = ah
	U = S
X:
	e9 = m.G1
	if e9 == 0 {
		goto Y
	}
	ak = v
Z:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(c == 3) != 0 {
		goto aa
	}
	bE = aj
ab:
	fE = m.G1
	if fE == 0 {
		aQ = G
		aR = ak
		al = bE
		am = U
		goto g
	}
	bF = ak
	bG = bE
ac:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(c == 4) != 0 {
		goto ad
	}
	c3 = bG
ae:
	aQ = G
	aR = bF
	al = c3
	am = U
g:
	fI = m.G1
	if fI == 0 {
		goto af
	}
	aS = p
	bH = aQ
	aT = aR
	bI = am
ag:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(c == 5) != 0 {
		goto ah
	}
	c5 = aT
ai:
	bJ = aS
	bK = bH
	n = c5
	r = al
	J = bI
	s = ai
T:
	fP = m.G1
	if fP == 0 {
		goto aj
	}
ak:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(c == 6) != 0 {
		goto al
	}
	a0 = bJ
am:
	gs = m.G1
	if gs == 0 {
		goto an
	}
	a1 = bK
ao:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(c == 7) != 0 {
		goto ap
	}
	q = a0
aq:
	g0 = m.G1
	if g0 != 0 {
		goto ar
	}
	a4 = base.B2i32(r == 0)
as:
	g1 = m.G1
	if g1 == 0 {
		goto at
	}
	a5 = a4
au:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(c == 8) != 0 {
		goto av
	}
	dm = a5
aw:
	bZ = dm
ax:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(c == 9) != 0 {
		goto ay
	}
	a8 = bZ
az:
	hC = m.G1
	hD = m.G1
	if hD != 0 {
		goto aA
	}
	dn = base.B2i32(n != 2)
aB:
	if dn != 0 {
		goto aC
	}
	do = 1
aD:
	if do != 0 {
		goto aE
	}
aF:
	hI = m.G1
	if hI == 0 {
		goto aG
	}
aH:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(c == 11) != 0 {
		goto aI
	}
k:
	ih = m.G1
	if ih == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 28
	dx = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(x)))
	dz = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dD = *(*int32)(unsafe.Add(a, uint32(x)+24))
	dE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	d = dy
	b4 = dE
	b5 = dz
	L = dA
	y = dB
	b6 = dC
	W = dD
	goto x
a:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = l
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(K))) = f
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = k
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 28
	m.StepsLeft = b
	return 0
y:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	c = dL
	goto z
A:
	dN = m.G0
	b7 = dN - 48
	m.G0 = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	au = base.B2i32(b8 == 0)
	av = b8
	e = b7
	goto B
C:
	if au != 0 {
		p = d
		aL = au
		aM = av
		aN = L
		S = y
		aO = W
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(av+8)))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	b9 = dP & 15
	switch b9 {
	case 0:
		goto aK
	case 1:
		ck = W
	default:
		p = d
		aL = b9
		aM = bc
		aN = L
		S = y
		aO = W
		goto f
	}
aL:
	cl = *(*int32)(unsafe.Add(a, uint32(d+4)))
	az = base.B2i32(cl == 0)
	Z = cl
	aA = ck
	goto D
aK:
	dQ = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ+4)))
	N = *(*int32)(unsafe.Add(a, uint32(dR+28)))
	ca = *(*int32)(unsafe.Add(a, uint32(N)))
	if N == 0 {
		goto l
	}
	if N&3 != 0 {
		goto l
	}
	if ca&31 == 5 {
		X = N
		goto aM
	}
l:
	if ca&8192 != 0 {
		goto aN
	}
	dS = *(*int32)(unsafe.Add(a, uint32(N+20)))
	cb = dS
aO:
	dT = *(*int32)(unsafe.Add(a, uint32(cb)))
	X = dT
aM:
	cc = X + 16
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if dU&32 != 0 {
		goto aP
	}
	aw = cc
aQ:
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if cd == 0 {
		goto aR
	}
	bd = 18089881
	O = aw
	be = 9
	Y = cd
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if Y != ce {
		ax = O
		ay = Y
		goto h
	}
	if ce == 0 {
		ax = O
		ay = Y
		goto h
	}
	if be == 0 {
		ax = O
		ay = Y
		goto h
	}
	bf = 1
	cf = O + bf
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if cg != 0 {
		bd = bd + bf
		O = cf
		be = be - bf
		Y = cg
		goto aS
	}
	ax = cf
	ay = 0
h:
	ch = ax
	ci = ay
aT:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	cj = ci - dW
	if cj != 0 {
		p = d
		aL = cj
		aM = aw
		aN = L
		S = y
		aO = X
		goto f
	}
	ck = X
	goto aL
aN:
	cb = N + 12
	goto aO
aP:
	dV = *(*int32)(unsafe.Add(a, uint32(cc)))
	aw = dV
	goto aQ
aR:
	ch = aw
	ci = 0
	goto aT
E:
	if az != 0 {
		bo = az
		bp = Z
		bq = L
		br = y
		bs = aA
		goto j
	}
	bg = d + 8
	cm = *(*int32)(unsafe.Add(a, uint32(bg)))
	dY = base.B2i32(cm == 0)
	if cm == 0 {
		bo = dY
		bp = Z
		bq = bg
		br = y
		bs = aA
		goto j
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	P = *(*int32)(unsafe.Add(a, uint32(dZ+28)))
	cn = *(*int32)(unsafe.Add(a, uint32(P)))
	if P == 0 {
		goto m
	}
	if P&3 != 0 {
		goto m
	}
	if cn&31 == 5 {
		aB = P
		goto aU
	}
m:
	if cn&8192 != 0 {
		goto aV
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(P+20)))
	co = d0
aW:
	d1 = *(*int32)(unsafe.Add(a, uint32(co)))
	aB = d1
aU:
	cp = 4
	aC = *(*int32)(unsafe.Add(a, uint32(d+cp)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+cp)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bh == 0 {
		goto aX
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = base.B2i32(cr == bh)
	z = bh
	aa = cr
	t = aC
	Q = aB
	goto F
aV:
	co = P + 12
	goto aW
aX:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(aD+84))))
	bi = d2 & 31
	if bi != 0 {
		cq = aD + 36
		d3 = *(*int32)(unsafe.Add(a, uint32(cq)))
		ac = cq
		ad = bi
		A = d3
		R = aC
		B = aB
		goto c
	}
	ac = aD
	ad = bi
	A = 0
	R = aC
	B = aB
	goto c
G:
	if aE != 0 {
		aG = aE
		bm = aa
		goto K
	}
	ab = (z - aa) >> 2
	goto H
I:
	d6 = m.G1
	if d6 == 2 {
		goto aY
	}
	aF = t
	bj = ab
aZ:
	ed = m.G1
	if ed != 0 {
		goto a0
	}
	bk = bj - 1
a1:
	ee = m.G1
	ef = m.G1
	if ef == 2 {
		goto a2
	}
	cu = 0
a3:
	if base.B2i32(ee == 0)|base.B2i32(cu == 0) != 0 {
		goto a4
	}
	cv = aF
a5:
	eo = m.G1
	if eo == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ey = m.G1
	if ey == 1 {
		f = d
		g = ab
		h = z
		i = aa
		j = t
		k = Q
		l = 0
		goto a
	}
	bl = cx
	goto J
a7:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aF
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = bk
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 8
	cx = 0
	goto n
aY:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 8
	ea = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(ct)))
	ec = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	aF = eb
	bj = ec
	goto aZ
a0:
	bk = bj
	goto a1
a2:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	cu = el
	goto a3
a4:
	m.StepsLeft = b - 1
	em = Fn5668(m, aF, bk)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto a7
	}
	cv = em
	goto a5
a6:
	cx = cv
	goto n
L:
	m.StepsLeft = b - 1
	eB = Fn5668(m, t, 0)
	a = m.M
	b = m.StepsLeft
	cy = 1
	eC = m.G1
	if eC == cy {
		f = d
		g = aG
		h = z
		i = bm
		j = t
		k = Q
		l = cy
		goto a
	}
	bn = eB
	goto M
N:
	eF = *(*int32)(unsafe.Add(a, _consts[65]))
	cz = eF + 556
	eG = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = cz
	cB = 0
	cC = eG
	goto O
P:
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if bt == 0 {
		goto a8
	}
	u = *(*int32)(unsafe.Add(a, uint32(bt+16)))
	C = *(*int32)(unsafe.Add(a, uint32(bt+8)))
	o = *(*int32)(unsafe.Add(a, uint32(C+36)))
	cD = 0
	cE = base.B2i32(o == cD)
	if cE == cD {
		goto a9
	}
	cJ = cE
ba:
	D = u
	E = C
	F = cJ
b:
	bu = *(*int32)(unsafe.Add(a, uint32(E+32)))
	aH = 0
	eM = m.G0
	bv = eM - 16
	if 174 < uint32(bu) {
		goto bb
	}
	ae = bu
bc:
	if ae == 0 {
		bz = aH
		goto o
	}
	eN = *(*int32)(unsafe.Add(a, _consts[77]))
	if uint32(eN) <= uint32(ae) {
		bz = aH
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = bw
	cK = bw + 20
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(bw+16))))
	if eO&1 == 0 {
		goto bd
	}
	bx = cK
be:
	cL = int32(uint32(ae) >> 9)
	eQ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if uint32(eQ) <= uint32(cL) {
		aI = aH
		goto p
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	by = *(*int32)(unsafe.Add(a, uint32(eR+cL<<2)))
	if by == 0 {
		aI = aH
		goto p
	}
	cM = by + 20
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(by+16))))
	if eS&1 != 0 {
		goto bf
	}
	eT = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = eT
bg:
	aI = cN + ae&511<<3 + 8
p:
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = bv + 12
	if aI == 0 {
		goto bh
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	bz = eU
o:
	aJ = bz
bi:
	if aJ != 0 {
		goto bj
	}
	cO = 2
bk:
	af = D
	ag = cO
	bA = aJ
	aK = F
	goto Q
a8:
	eI = *(*int32)(unsafe.Add(a, 8))
	D = 2
	E = eI
	F = R
	goto b
a9:
	eJ = base.B2i32(o == u)
	if o == u {
		D = o
		E = C
		F = eJ
		goto b
	}
	eK = base.B2i32(u == 0)
	if u == 0 {
		D = o
		E = C
		F = eK
		goto b
	}
	cF = u & 3
	if cF != 0 {
		D = o
		E = C
		F = cF
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	eL = base.B2i32(cG&8223 != 8194)
	if cG&8223 != 8194 {
		D = o
		E = C
		F = eL
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(u+68)))
	cI = base.B2i32(cH != o)
	if cH != o {
		D = o
		E = C
		F = cI
		goto b
	}
	cJ = cI
	goto ba
bb:
	ae = int32(uint32(bu) >> 4)
	goto bc
bd:
	eP = *(*int32)(unsafe.Add(a, uint32(cK)))
	bx = eP
	goto be
bf:
	cN = cM
	goto bg
bh:
	aJ = 0
	goto bi
bj:
	cO = aJ
	goto bk
R:
	m.StepsLeft = b - 1
	eW = Fn9041(m, af, ag)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		f = af
		g = ag
		h = bA
		i = A
		j = aK
		k = B
		l = 2
		goto a
	}
	bB = eW
	goto S
U:
	cP = 4
	cQ = p + cP
	e0 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0+cP)))
	T = *(*int32)(unsafe.Add(a, uint32(e1+28)))
	cR = *(*int32)(unsafe.Add(a, uint32(T)))
	if T == 0 {
		goto q
	}
	if T&3 != 0 {
		goto q
	}
	if cR&31 == 5 {
		cT = T
		goto bl
	}
q:
	if cR&8192 != 0 {
		goto bm
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(T+20)))
	cS = e2
bn:
	e3 = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = e3
bl:
	cU = *(*int32)(unsafe.Add(a, uint32(cQ)))
	e4 = *(*int32)(unsafe.Add(a, uint32(cU+4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	G = cU
	v = e5
	ah = e4
	ai = cT
	goto V
bm:
	cS = T + 12
	goto bn
W:
	if v != 0 {
		cX = *(*int32)(unsafe.Add(a, uint32(ah)))
		aj = cX
		U = base.B2i32(cX == v)
		goto X
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+84))))
	cV = e7 & 31
	if cV != 0 {
		cW = ah + 36
		e8 = *(*int32)(unsafe.Add(a, uint32(cW)))
		aQ = cW
		aR = v
		al = e8
		am = S
		goto g
	}
	aQ = cV
	aR = v
	al = 0
	am = S
	goto g
Y:
	if U != 0 {
		bF = v
		bG = aj
		goto ac
	}
	ak = (v - aj) >> 2
	goto Z
aa:
	fb = m.G1
	if fb == 2 {
		goto bo
	}
	aP = G
	bC = ak
bp:
	fi = m.G1
	if fi != 0 {
		goto bq
	}
	bD = bC - 1
br:
	fj = m.G1
	fk = m.G1
	if fk == 2 {
		goto bs
	}
	cZ = 0
bt:
	if base.B2i32(fj == 0)|base.B2i32(cZ == 0) != 0 {
		goto bu
	}
	c0 = aP
bv:
	ft = m.G1
	if ft == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fD = m.G1
	if fD == 1 {
		f = p
		g = G
		h = ak
		i = aj
		j = U
		k = ai
		l = 3
		goto a
	}
	bE = c2
	goto ab
bx:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = 0
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = aP
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = bD
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 8
	c2 = 0
	goto r
bo:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 8
	ff = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(cY)))
	fh = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	aP = fg
	bC = fh
	goto bp
bq:
	bD = bC
	goto br
bs:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	cZ = fq
	goto bt
bu:
	m.StepsLeft = b - 1
	fr = Fn5668(m, aP, bD)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		goto bx
	}
	c0 = fr
	goto bv
bw:
	c2 = c0
	goto r
ad:
	m.StepsLeft = b - 1
	fG = Fn5668(m, G, 0)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		f = p
		g = G
		h = bF
		i = bG
		j = U
		k = ai
		l = 4
		goto a
	}
	c3 = fG
	goto ae
af:
	c4 = 2
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if an == 0 {
		ao = an
		ap = c4
		aq = am
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if V == 0 {
		ao = an
		ap = c4
		aq = V
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(an+16)))
	I = *(*int32)(unsafe.Add(a, uint32(V+36)))
	if I == 0 {
		ao = I
		ap = H
		aq = V
		goto d
	}
	if I == H {
		goto e
	}
	if H == 0 {
		goto e
	}
	if H&3 != 0 {
		goto e
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if fJ&8223 != 8194 {
		goto e
	}
	fK = *(*int32)(unsafe.Add(a, uint32(H+68)))
	if fK == I {
		ao = I
		ap = H
		aq = V
		goto d
	}
e:
	ao = I
	ap = I
	aq = V
d:
	fL = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aS = fL
	bH = ao
	aT = ap
	bI = aq
	goto ag
ah:
	m.StepsLeft = b - 1
	fN = Fn9069(m, aT, aS)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		f = aS
		g = bH
		h = aT
		i = al
		j = bI
		k = ai
		l = 5
		goto a
	}
	c5 = fN
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = n
	goto ak
al:
	bL = 0
	fR = m.G1
	if fR == 2 {
		goto by
	}
	ar = s
	aV = n
	bM = bL
	aW = bL
bz:
	f0 = m.G1
	if f0 == 2 {
		goto bA
	}
	aX = bL
bB:
	f7 = m.G1
	c6 = 0
	if base.B2i32(f7 == c6)|base.B2i32(aX == c6) != 0 {
		goto bC
	}
	aY = bM
bD:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(aX == 1) != 0 {
		goto bE
	}
	bN = aW
bF:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(aX == 2) != 0 {
		goto bG
	}
	c8 = ar
bH:
	gg = m.G1
	if gg == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gr = m.G1
	if gr == 1 {
		f = bJ
		g = bK
		h = n
		i = r
		j = J
		k = s
		l = 6
		goto a
	}
	a0 = c9
	goto am
by:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 16
	fV = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(aU)))
	fX = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ar = fW
	aV = fZ
	bM = fX
	aW = fY
	goto bz
i:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = bQ
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ar
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = bP
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 16
	c9 = 0
	goto s
bA:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	aX = f6
	goto bB
bC:
	m.StepsLeft = b - 1
	f8 = Fn3562(m, ar)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		bO = bM
		bP = aW
		bQ = 0
		goto i
	}
	aY = f8
	goto bD
bE:
	m.StepsLeft = b - 1
	gb = Fn3562(m, aV)
	a = m.M
	b = m.StepsLeft
	c7 = 1
	gc = m.G1
	if gc == c7 {
		bO = aY
		bP = aW
		bQ = c7
		goto i
	}
	bN = gb
	goto bF
bG:
	m.StepsLeft = b - 1
	ge = Fn3595(m, ar, aV, aY, bN)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		bO = aY
		bP = bN
		bQ = 2
		goto i
	}
	c8 = ge
	goto bH
bI:
	c9 = c8
	goto s
an:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = s
	a1 = e + 32
	goto ao
ap:
	da = 0
	gu = m.G1
	if gu == 2 {
		goto bJ
	}
	bR = a0
	bS = 16996600
	as = a1
	db = da
bK:
	gD = m.G1
	if gD == 2 {
		goto bL
	}
	dc = da
bM:
	gK = m.G1
	if gK == 0 {
		goto bN
	}
	bU = db
bO:
	gM = m.G1
	dd = 0
	if base.B2i32(gM == dd)|base.B2i32(dc == dd) != 0 {
		goto bP
	}
	de = as
bQ:
	gP = m.G1
	if gP == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	gZ = m.G1
	if gZ == 1 {
		f = a0
		g = a1
		h = n
		i = r
		j = J
		k = s
		l = 7
		goto a
	}
	q = df
	goto aq
bJ:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 16
	gy = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = *(*int32)(unsafe.Add(a, uint32(a2)))
	gA = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	bR = gz
	bS = gA
	as = gB
	db = gC
	goto bK
bS:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = 0
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 4
	gV = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = bR
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = bU
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 16
	df = 0
	goto t
bL:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	dc = gJ
	goto bM
bN:
	gL = m.G0
	bT = gL - 16
	m.G0 = bT
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = as
	bU = bT
	goto bO
bP:
	m.StepsLeft = b - 1
	gN = Fn7433(m, bR, bS, as)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		goto bS
	}
	de = gN
	goto bQ
bR:
	m.G0 = bU + 16
	df = de
	goto t
ar:
	a4 = a1
	goto as
at:
	if a4 != 0 {
		bZ = a4
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	a5 = e + 16
	goto au
av:
	dg = 0
	g3 = m.G1
	if g3 == 2 {
		goto bT
	}
	bV = q
	bW = 16904502
	at = a5
	dh = dg
bU:
	hc = m.G1
	if hc == 2 {
		goto bV
	}
	di = dg
bW:
	hj = m.G1
	if hj == 0 {
		goto bX
	}
	bY = dh
bY:
	hl = m.G1
	dj = 0
	if base.B2i32(hl == dj)|base.B2i32(di == dj) != 0 {
		goto bZ
	}
	dk = at
b0:
	ho = m.G1
	if ho == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hy = m.G1
	if hy == 1 {
		f = q
		g = a5
		h = n
		i = r
		j = J
		k = s
		l = 8
		goto a
	}
	dm = dl
	goto aw
bT:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 16
	g7 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	g9 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	bV = g8
	bW = g9
	at = ha
	dh = hb
	goto bU
b2:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = 0
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = bV
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = bY
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 16
	dl = 0
	goto u
bV:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 4
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	di = hi
	goto bW
bX:
	hk = m.G0
	bX = hk - 16
	m.G0 = bX
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = at
	bY = bX
	goto bY
bZ:
	m.StepsLeft = b - 1
	hm = Fn7434(m, bV, bW, at)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		goto b2
	}
	dk = hm
	goto b0
b1:
	m.G0 = bY + 16
	dl = dk
	goto u
ay:
	m.StepsLeft = b - 1
	hA = Fn7559(m, q, 16986466, 4)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		f = q
		g = bZ
		h = n
		i = r
		j = J
		k = s
		l = 9
		goto a
	}
	a8 = hA
	goto az
aA:
	dn = a8
	goto aB
aC:
	do = hC
	goto aD
aE:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(c == 10) != 0 {
		goto b3
	}
b4:
	hH = m.G1
	if hH == 0 {
		goto k
	}
	goto aF
b3:
	m.StepsLeft = b - 1
	hF = Fn7559(m, q, 16891679, 14)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		f = q
		g = a8
		h = n
		i = r
		j = J
		k = s
		l = 10
		goto a
	}
	goto b4
aG:
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	goto aH
aI:
	dp = 0
	hK = m.G1
	if hK == 2 {
		goto b5
	}
	b0 = q
	b1 = 16979693
	ba = e
	dq = dp
b6:
	hT = m.G1
	if hT == 2 {
		goto b7
	}
	dr = dp
b8:
	h0 = m.G1
	if h0 == 0 {
		goto b9
	}
	b3 = dq
ca:
	h2 = m.G1
	ds = 0
	if base.B2i32(h2 == ds)|base.B2i32(dr == ds) != 0 {
		goto cb
	}
cc:
	h5 = m.G1
	if h5 == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ig = m.G1
	if ig == 1 {
		f = q
		g = a8
		h = n
		i = r
		j = J
		k = s
		l = 11
		goto a
	}
	goto k
b5:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 16
	hO = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(a9)))
	hQ = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	b0 = hP
	b1 = hQ
	ba = hR
	dq = hS
	goto b6
ce:
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = 0
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 4
	ib = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = b0
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = b3
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 16
	goto v
b7:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 4
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	dr = hZ
	goto b8
b9:
	h1 = m.G0
	b2 = h1 - 16
	m.G0 = b2
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = ba
	b3 = b2
	goto ca
cb:
	m.StepsLeft = b - 1
	h3 = Fn7434(m, b0, b1, ba)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		goto ce
	}
	goto cc
cd:
	m.G0 = b3 + 16
	goto v
aJ:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = e + 44
	m.G0 = e + 48
	m.StepsLeft = b
	return q
}
func Fn9442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, bl, bm, bn, bo, bp, d, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, g, j, k, o, v, aB, aC, O, P, aD, Q, R int32
	var S, bD, bE, bF, bG, bH, bI, bJ, x, bK, bL, aE, bM, y, b, z int32
	var bN, aF, bO, bP, bQ, aG, T, U, V, q, bR, aH, bS, bT, A, w int32
	var W, r, s, bU, bV, bW, h, aI, bX, bY, B, bZ, b0, b1, C, aJ int32
	var aK, b2, b3, b4, t, aL, X, aM, b5, aN, Y, D, b6, aO, b7, b8 int32
	var aP, aQ, b9, aR, aS, Z, aT, aU, aa, E, F, G, H, I, ab, ac int32
	var J, ad, ae, K, ca, cb, cc, cd, ce, cf, l, cg, ch, ci, cj, ck int32
	var cl, cm, cn, af, aV, L, ag, ah, ai, aj, ak, co, cp, cq, cr, cs int32
	var ct, cu, aW, cv, aX, p, aY, cw, cx, al, aZ, a0, N, cy, a1, cz int32
	var cA, a2, i, cB, cC, cD, cE, cF, cG, cH, cI, n, cJ, cK, cL, a3 int32
	var a4, cM, am, cN, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, cO int32
	var bg, cP, cQ, cR, cS, cT, cU, cV, bh, cW, cX, cY, cZ, c0, c1, c2 int32
	var bi, c3, c4, u, an, c5, bj, c6, c7, c8, c9, da, db, dc, dd, bk int32
	var de, df, dg, dh, di, dj, dk, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, dl, dm, dn, do, dp, dq, e, dr, ds, dt int32
	var du, dv, dw, dx, dy, dz, dA, dB int64
	_ = c6
	f = 0
	bl = m.G1
	if bl == 2 {
		goto h
	}
	g = l0
	j = l1
	k = l2
	o = l3
	v = l4
	aB = f
	aC = f
	O = f
	P = f
	aD = f
	Q = f
	R = f
	S = f
i:
	bD = m.G1
	if bD == 2 {
		goto j
	}
	x = f
k:
	bK = m.G1
	if bK == 0 {
		goto l
	}
	y = aB
	b = aC
	z = aD
m:
	bN = m.G1
	aF = 0
	if base.B2i32(bN == aF)|base.B2i32(x == aF) != 0 {
		goto n
	}
o:
	bP = m.G1
	if bP == 0 {
		goto p
	}
	T = z
	U = Q
	V = R
	q = S
q:
	bR = m.G1
	if bR == 0 {
		goto r
	}
	E = g
	F = j
	G = k
	H = o
	I = v
	ab = y
	ac = O
	J = P
	ad = T
	ae = U
	K = V
s:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(x == 1) != 0 {
		goto t
	}
	am = ac
u:
	cN = m.G1
	if cN == 0 {
		goto v
	}
	a5 = E
	a6 = F
	a7 = G
	a8 = H
	a9 = I
	ba = ab
	bb = am
	bc = J
	bd = ad
	be = ae
	bf = K
w:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(x == 2) != 0 {
		goto x
	}
y:
	dk = m.G1
	if dk == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 52
	bp = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+32))
	by = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = bq
	j = bC
	k = br
	o = bs
	v = bt
	aB = bu
	aC = bv
	O = bw
	P = bx
	aD = by
	Q = bz
	R = bA
	S = bB
	goto i
c:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = aA
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = az
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 52
	m.StepsLeft = c
	return 0
j:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	x = bJ
	goto k
l:
	bL = m.G0
	aE = bL + -64
	m.G0 = aE
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	y = bM
	b = aE
	z = g + 156
	goto m
n:
	m.StepsLeft = c - 1
	Fn9251(m, z, y, k)
	a = m.M
	c = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		ao = g
		ap = j
		aq = k
		ar = o
		as = v
		at = y
		au = O
		av = P
		aw = z
		ax = Q
		ay = R
		az = S
		aA = 0
		goto c
	}
	goto o
p:
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	T = base.B2i32(aG == 0)
	U = 4
	V = aG
	q = bQ
	goto q
r:
	if T == 0 {
		goto A
	}
	X = U
B:
	aM = g + 28
	b5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	Y = *(*int32)(unsafe.Add(a, uint32(g+172)))
	D = *(*int32)(unsafe.Add(a, uint32(j+4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if q == 68 {
		goto C
	}
	aQ = 8
	b9 = *(*int32)(unsafe.Add(a, uint32(j+aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(o+aQ)))
	aS = aR
	Z = b9 - D
	aT = aR - D
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	aU = D - Y
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aU
	aa = *(*int32)(unsafe.Add(a, uint32(o+4)))
	du = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS - aa
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa - Y
	dw = *(*int64)(unsafe.Add(a, uint32(k)))
	dx = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dw
	E = X
	F = b + 32
	G = b + 24
	H = b + 16
	I = b + 8
	ab = Y
	ac = aa
	J = b6
	ad = Z
	ae = X
	K = aN
	goto s
A:
	aH = 4
	bS = *(*int32)(unsafe.Add(a, uint32(k+aH)))
	bT = base.B2i32(q == 68)
	A = bS
	w = aH
	W = V
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	r = *(*int32)(unsafe.Add(a, uint32(A)))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	bU = base.B2i32(s == 142)
	if s == 142 {
		h = w
		goto d
	}
	if s != 86 {
		goto F
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	if bW&16 != 0 {
		h = w
		goto d
	}
e:
	h = w & 65531
d:
	if q == 68 {
		t = h
		goto b
	}
	switch s - 48 {
	case 0:
		goto G
	case 1:
		goto a
	default:
	}
	if bU == 0 {
		a5 = g
		a6 = j
		a7 = k
		a8 = o
		a9 = v
		ba = s
		bb = A
		bc = r
		bd = bT
		be = h
		bf = W
		goto w
	}
	aI = r + 2
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	bY = bX | 18
	*(*uint16)(unsafe.Add(a, uint32(aI))) = uint16(bY)
	t = h
b:
	aL = W - 1
	if aL != 0 {
		A = A + 4
		w = t
		W = aL
		goto E
	}
	X = t
	goto B
F:
	if s != 48 {
		goto e
	}
	if v == 0 {
		goto e
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	if bV&4 == 0 {
		goto e
	}
	h = w
	goto d
a:
	t = h & 65533
	goto b
G:
	B = *(*int32)(unsafe.Add(a, uint32(r+24)))
	if B == 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(B+16)))
	if bZ != 1 {
		goto a
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(B+2))))
	if b0&8 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(B+20)))
	C = *(*int32)(unsafe.Add(a, uint32(b1)))
	if C == 0 {
		goto a
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if aJ != 86 {
		goto H
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(C+2))))
	if b4&32 != 0 {
		t = h
		goto b
	}
	goto a
H:
	if aJ != 142 {
		goto a
	}
	aK = C + 2
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	b3 = b2 | 18
	*(*uint16)(unsafe.Add(a, uint32(aK))) = uint16(b3)
	t = h
	goto b
C:
	aO = 8
	b7 = *(*int32)(unsafe.Add(a, uint32(o+aO)))
	b8 = *(*int32)(unsafe.Add(a, uint32(j+aO)))
	aP = b8 - D
	aS = b7
	Z = aP
	aT = aP
	goto D
t:
	cb = m.G1
	if cb == 2 {
		goto I
	}
	af = I
	aV = f
	L = J
	ag = K
	ah = E
	ai = F
	aj = G
	ak = H
J:
	co = m.G1
	if co == 2 {
		goto K
	}
	aW = f
L:
	cv = m.G1
	if cv == 0 {
		goto M
	}
	p = aV
	aY = f
N:
	cw = m.G1
	if cw == 0 {
		goto O
	}
P:
	cy = m.G1
	a1 = 0
	if base.B2i32(cy == a1)|base.B2i32(aW == a1) != 0 {
		goto Q
	}
	a2 = p
R:
	i = a2
S:
	cB = m.G1
	if cB == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a4 = 1
	cM = m.G1
	if cM == a4 {
		ao = E
		ap = F
		aq = G
		ar = H
		as = I
		at = ab
		au = ac
		av = J
		aw = ad
		ax = ae
		ay = K
		az = q
		aA = a4
		goto c
	}
	am = a3
	goto u
I:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 32
	cf = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(l)))
	ch = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(l)+28))
	cm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(l)+24))
	af = cn
	aV = cl
	L = cg
	ag = cm
	ah = ch
	ai = ci
	aj = cj
	ak = ck
	goto J
U:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = p
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 32
	a3 = 0
	goto f
K:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aW = cu
	goto L
M:
	aX = *(*int32)(unsafe.Add(a, uint32(L)))
	p = aX
	aY = base.B2i32(aX == 0)
	goto N
O:
	if aY != 0 {
		goto g
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p+4)))
	al = *(*int32)(unsafe.Add(a, uint32(p+8)))
	aZ = cx - al
	a0 = p + al
	N = (-12 - a0) & 3
	if uint32(aZ) < uint32(N) {
		goto g
	}
	if !(uint32(aZ-N) < 40) {
		*(*int32)(unsafe.Add(a, uint32(p+8))) = N + al + 40
		i = N + (a0 + 12)
		goto S
	}
g:
	goto P
Q:
	m.StepsLeft = c - 1
	cz = Fn9176(m, L, 40, 4)
	a = m.M
	c = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto U
	}
	a2 = cz
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ag
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(ah)
	cC = 88
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cC)
	dy = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dB
	a3 = i
	goto f
v:
	m.G0 = b - -64
	m.StepsLeft = c
	return am
x:
	bg = 0
	cP = m.G1
	if cP == 2 {
		goto V
	}
	bh = bg
W:
	cW = m.G1
	if cW == 2 {
		goto X
	}
	bi = bg
Y:
	c3 = m.G1
	if c3 == 0 {
		goto Z
	}
	an = bh
aa:
	c5 = m.G1
	bj = 0
	if base.B2i32(c5 == bj)|base.B2i32(bi == bj) != 0 {
		goto ab
	}
ac:
	c8 = m.G1
	if c8 == 0 {
		goto ad
	}
ae:
	dj = m.G1
	if dj == 1 {
		ao = a5
		ap = a6
		aq = a7
		ar = a8
		as = a9
		at = ba
		au = bb
		av = bc
		aw = bd
		ax = be
		ay = bf
		az = q
		aA = 2
		goto c
	}
	goto y
V:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	bh = cV
	goto W
af:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	bk = 4
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + bk
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = an
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + bk
	goto ae
X:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	bi = c2
	goto Y
Z:
	c4 = m.G0
	u = c4 - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 5033
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 16807989
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 16908559
	*(*int32)(unsafe.Add(a, uint32(u))) = 16981821
	an = u
	goto aa
ab:
	m.StepsLeft = c - 1
	c6 = Fn9803(m, 18692832, 17010756, an)
	a = m.M
	c = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto af
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, by, bz, bA, bB, bC, l, bD, bE, bF, bG, bH, bI, bJ, bK, d int32
	var g, k, e, ay, az, aA, E, bL, bM, bN, bO, bP, bQ, bR, r, bS int32
	var bT, aB, bU, b, F, o, bV, aC, bW, bX, bY, G, bZ, s, S, H int32
	var p, aD, T, aE, aF, aG, aH, b0, aI, aJ, b1, U, aK, aL, aM, b2 int32
	var aN, b3, V, aO, aP, b4, b5, b6, aQ, aR, aS, b7, b8, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, I, J, K, L, N, O, P, b9, ca, cb int32
	var cc, cd, ce, h, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, Q, a2 int32
	var W, X, Y, Z, aa, ab, ac, ad, cp, cq, cr, cs, ct, cu, cv, a3 int32
	var cw, a4, q, a5, cx, cy, ae, a6, a7, R, cz, a8, cA, cB, a9, f int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, i, cK, cL, cM, ba, bb, cN, af int32
	var cO, ag, ah, ai, aj, ak, al, am, cP, bc, cQ, cR, cS, cT, cU, cV int32
	var cW, bd, cX, cY, cZ, c0, c1, c2, c3, be, c4, c5, t, an, c6, bf int32
	var c7, c8, c9, da, db, dc, dd, de, bg, df, dg, dh, di, dj, dk, dl int32
	var ao, ap, aq, ar, as, at, au, dm, bh, dn, do, dp, dq, dr, ds, dt int32
	var bi, du, dv, dw, dx, dy, dz, dA, bj, dB, dC, u, av, dD, bk, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, bl, dM, dN, dO, dP, dQ, dR, dS, bm int32
	var bn, bo, bp, bq, br, bs, dT, bt, dU, dV, dW, dX, dY, dZ, d0, bu int32
	var d1, d2, d3, d4, d5, d6, d7, bv, d8, d9, v, aw, ea, bw, eb, ec int32
	var ed, ee, ef, eg, eh, ei, bx, ej, ek, el, em, en, eo, ep, w, x int32
	var y, z, A, B, C, D, eq, er, es, et, eu, ev, n, ew, ex, ey int32
	var ax, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI int64
	_, _, _ = c7, dE, eb
	j = 0
	by = m.G1
	if by == 2 {
		goto d
	}
	d = l0
	g = l1
	k = l2
	e = l3
	ay = j
	az = j
	aA = j
	E = j
e:
	bL = m.G1
	if bL == 2 {
		goto f
	}
	r = j
g:
	bS = m.G1
	if bS == 0 {
		goto h
	}
	b = ay
	F = az
	o = aA
i:
	bV = m.G1
	aC = 0
	if base.B2i32(bV == aC)|base.B2i32(r == aC) != 0 {
		goto j
	}
k:
	bX = m.G1
	if bX == 0 {
		goto l
	}
	G = F
m:
	bZ = m.G1
	if bZ == 0 {
		goto n
	}
	I = d
	J = g
	K = k
	L = e
	N = G
	O = o
	P = E
o:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(r == 1) != 0 {
		goto p
	}
	af = I
q:
	cO = m.G1
	if cO == 0 {
		goto r
	}
	ag = af
	ah = J
	ai = K
	aj = L
	ak = N
	al = O
	am = P
s:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(r == 2) != 0 {
		goto t
	}
u:
	dl = m.G1
	if dl == 0 {
		goto v
	}
	ao = ag
	ap = ah
	aq = ai
	ar = aj
	as = ak
	at = al
	au = am
w:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(r == 3) != 0 {
		goto x
	}
y:
	dS = m.G1
	if dS == 0 {
		goto z
	}
	bm = ao
	bn = ap
	bo = aq
	bp = ar
	bq = as
	br = at
	bs = au
A:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(r == 4) != 0 {
		goto B
	}
C:
	ep = m.G1
	if ep == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 32
	bC = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = bD
	g = bK
	k = bE
	e = bF
	ay = bG
	az = bH
	aA = bI
	E = bJ
	goto e
a:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = D
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = C
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 32
	m.StepsLeft = c
	return 0
f:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	r = bR
	goto g
h:
	bT = m.G0
	aB = bT - 80
	m.G0 = aB
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	b = aB
	F = d + 156
	o = bU
	goto i
j:
	m.StepsLeft = c - 1
	Fn9251(m, F, o, g)
	a = m.M
	c = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		w = d
		x = g
		y = k
		z = e
		A = F
		B = o
		C = E
		D = 0
		goto a
	}
	goto k
l:
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	G = base.B2i32(bY == 0)
	goto m
n:
	if G != 0 {
		ag = d
		ah = g
		ai = k
		aj = e
		ak = G
		al = o
		am = E
		goto s
	}
	ax = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	s = base.I32_wrap_i64(int64(uint64(ax) >> 32))
	S = base.I32_wrap_i64(ax)
	H = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if H != 0 {
		goto E
	}
	aF = g
	aG = o
F:
	if k != 0 {
		goto G
	}
	aN = d + 28
	b3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	V = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(s+S<<2-4)))
	aP = 8
	b4 = *(*int32)(unsafe.Add(a, uint32(aO+aP)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	b6 = *(*int32)(unsafe.Add(a, uint32(s)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b6+aP)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(b5+(b4-aQ))<<32 | base.I64_extend_i32_u(aQ)
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto H
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	b8 = *(*int32)(unsafe.Add(a, uint32(d+172)))
	aT = b7
	aU = aR
	aV = b8
	aW = V
I:
	aX = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aY = aT - aX
	aZ = aU
	a0 = aW
	a1 = aX - aV
J:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a1
	ez = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = eD
	I = b + 32
	J = b + 24
	K = aZ
	L = b + 16
	N = b + 8
	O = a0
	P = H
	goto o
E:
	p = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if uint32(S) < uint32(p) {
		ao = d
		ap = p
		aq = k
		ar = e
		as = s
		at = o
		au = H
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	if p != 0 {
		goto K
	}
	aD = 0
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	T = S + (p ^ -1)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	if T != 0 {
		goto M
	}
	aE = 0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	aF = p
	aG = T
	goto F
K:
	aD = s
	goto L
M:
	aE = s + p<<2 + 4
	goto N
G:
	if e == 0 {
		bm = d
		bn = aF
		bo = k
		bp = e
		bq = s
		br = aG
		bs = H
		goto A
	}
	aH = d + 28
	b0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	aJ = 8
	b1 = *(*int32)(unsafe.Add(a, uint32(k+aJ)))
	U = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b1 - U
	aK = *(*int32)(unsafe.Add(a, uint32(e+aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(d+172)))
	aM = U - aL
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(aM) | base.I64_extend_i32_u(aK-U)<<32
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = aK
	aU = b2
	aV = aL
	aW = aI
	goto I
H:
	aS = 0
	aY = aS
	aZ = aR
	a0 = V
	a1 = aS
	goto J
p:
	ca = m.G1
	if ca == 2 {
		goto O
	}
	Q = K
	a2 = j
	W = O
	X = I
	Y = J
	Z = P
	aa = L
	ab = N
	ac = b
	ad = j
P:
	cp = m.G1
	if cp == 2 {
		goto Q
	}
	a3 = j
R:
	cw = m.G1
	if cw == 0 {
		goto S
	}
	q = a2
	a5 = j
T:
	cx = m.G1
	if cx == 0 {
		goto U
	}
V:
	cz = m.G1
	a8 = 0
	if base.B2i32(cz == a8)|base.B2i32(a3 == a8) != 0 {
		goto W
	}
	a9 = q
X:
	f = a9
Y:
	cC = m.G1
	if cC == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bb = 1
	cN = m.G1
	if cN == bb {
		w = I
		x = J
		y = K
		z = L
		A = N
		B = O
		C = P
		D = bb
		goto a
	}
	af = ba
	goto q
O:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 40
	ce = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(h)))
	cg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cl = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cm = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cn = *(*int32)(unsafe.Add(a, uint32(h)+36))
	co = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Q = cf
	a2 = cn
	W = co
	X = ch
	Y = ci
	Z = cj
	aa = ck
	ab = cl
	ac = cm
	ad = cg
	goto P
aa:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = q
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 40
	ba = 0
	goto b
Q:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	a3 = cv
	goto R
S:
	a4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	q = a4
	a5 = base.B2i32(a4 == 0)
	goto T
U:
	if a5 != 0 {
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(q+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(q+8)))
	a6 = cy - ae
	a7 = q + ae
	R = (-12 - a7) & 3
	if uint32(a6) < uint32(R) {
		goto c
	}
	if !(uint32(a6-R) < 52) {
		*(*int32)(unsafe.Add(a, uint32(q+8))) = R + ae + 52
		f = R + (a7 + 12)
		goto Y
	}
c:
	goto V
W:
	m.StepsLeft = c - 1
	cA = Fn9176(m, Q, 52, 4)
	a = m.M
	c = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto aa
	}
	a9 = cA
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = W
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(ad)
	cD = 105
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(cD)
	eE = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(f)+44)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = eI
	ba = f
	goto b
r:
	m.G0 = b + 80
	m.StepsLeft = c
	return af
t:
	bc = 0
	cQ = m.G1
	if cQ == 2 {
		goto ab
	}
	bd = bc
ac:
	cX = m.G1
	if cX == 2 {
		goto ad
	}
	be = bc
ae:
	c4 = m.G1
	if c4 == 0 {
		goto af
	}
	an = bd
ag:
	c6 = m.G1
	bf = 0
	if base.B2i32(c6 == bf)|base.B2i32(be == bf) != 0 {
		goto ah
	}
ai:
	c9 = m.G1
	if c9 == 0 {
		goto aj
	}
ak:
	dk = m.G1
	if dk == 1 {
		w = ag
		x = ah
		y = ai
		z = aj
		A = ak
		B = al
		C = am
		D = 2
		goto a
	}
	goto u
ab:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	bd = cW
	goto ac
al:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	bg = 4
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + bg
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = an
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + bg
	goto ak
ad:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	be = c3
	goto ae
af:
	c5 = m.G0
	t = c5 - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 5708
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 16869214
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 16908559
	*(*int32)(unsafe.Add(a, uint32(t))) = 16950790
	an = t
	goto ag
ah:
	m.StepsLeft = c - 1
	c7 = Fn9803(m, 18692832, 17010756, an)
	a = m.M
	c = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto al
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bh = 0
	dn = m.G1
	if dn == 2 {
		goto am
	}
	bi = bh
an:
	du = m.G1
	if du == 2 {
		goto ao
	}
	bj = bh
ap:
	dB = m.G1
	if dB == 0 {
		goto aq
	}
	av = bi
ar:
	dD = m.G1
	bk = 0
	if base.B2i32(dD == bk)|base.B2i32(bj == bk) != 0 {
		goto as
	}
at:
	dG = m.G1
	if dG == 0 {
		goto au
	}
av:
	dR = m.G1
	if dR == 1 {
		w = ao
		x = ap
		y = aq
		z = ar
		A = as
		B = at
		C = au
		D = 3
		goto a
	}
	goto y
am:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bi = dt
	goto an
aw:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	bl = 4
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + bl
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = av
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + bl
	goto av
ao:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bj = dA
	goto ap
aq:
	dC = m.G0
	u = dC - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 235
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 16890312
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 16858130
	*(*int32)(unsafe.Add(a, uint32(u))) = 16864039
	av = u
	goto ar
as:
	m.StepsLeft = c - 1
	dE = Fn9803(m, 18692832, 17010756, av)
	a = m.M
	c = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto aw
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bt = 0
	dU = m.G1
	if dU == 2 {
		goto ax
	}
	bu = bt
ay:
	d1 = m.G1
	if d1 == 2 {
		goto az
	}
	bv = bt
aA:
	d8 = m.G1
	if d8 == 0 {
		goto aB
	}
	aw = bu
aC:
	ea = m.G1
	bw = 0
	if base.B2i32(ea == bw)|base.B2i32(bv == bw) != 0 {
		goto aD
	}
aE:
	ed = m.G1
	if ed == 0 {
		goto aF
	}
aG:
	eo = m.G1
	if eo == 1 {
		w = bm
		x = bn
		y = bo
		z = bp
		A = bq
		B = br
		C = bs
		D = 4
		goto a
	}
	goto C
ax:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	bu = d0
	goto ay
aH:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bx = 4
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + bx
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = aw
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + bx
	goto aG
az:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bv = d7
	goto aA
aB:
	d9 = m.G0
	v = d9 - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 5720
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 16869214
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 16908559
	*(*int32)(unsafe.Add(a, uint32(v))) = 16971286
	aw = v
	goto aC
aD:
	m.StepsLeft = c - 1
	eb = Fn9803(m, 18692832, 17010756, aw)
	a = m.M
	c = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto aH
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, cQ, cR, cS, cT, cU, h, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, X, b, e, k, g, S, bx, by, bz, bA, bB int32
	var aS, G, H, c9, da, db, dc, dd, de, df, l, dg, dh, bC, bD, bE int32
	var di, aT, T, p, f, U, dj, af, aU, bF, ag, aV, dk, dl, d, Y int32
	var bG, dm, dn, bH, bI, do, dp, dq, bJ, dr, ds, bK, dt, aW, du, dv int32
	var bL, dw, dx, dy, dz, dA, dB, I, n, bM, bN, bO, bP, aX, aY, aZ int32
	var dC, bQ, dD, dE, dF, bR, j, ah, J, q, dG, dH, bS, bT, V, dI int32
	var bU, bV, ai, K, aj, dJ, bW, dK, bX, dL, ak, al, am, an, ao, dM int32
	var dN, bY, dO, a0, dP, bZ, b0, dQ, b1, b2, b3, Z, b4, a1, b5, L int32
	var N, dR, b6, b7, a2, aa, b8, dS, dT, r, a3, O, s, ab, dU, dV int32
	var dW, ap, dX, ac, ad, ae, dY, dZ, d0, b9, ca, aq, d1, ar, as, d2 int32
	var d3, cb, a4, at, d4, au, d5, a5, d6, a6, cc, d7, cd, a7, av, aw int32
	var ax, d8, d9, ce, cf, a8, ea, eb, a9, ec, cg, ba, ch, ed, ci, ee int32
	var bb, cj, ef, eg, eh, ay, az, aA, aB, aC, aD, ei, aE, ej, ek, el int32
	var em, en, P, eo, ep, eq, er, es, et, eu, ev, aF, bc, bd, be, bf int32
	var bg, ck, bh, ew, ex, ey, ez, eA, eB, eC, cl, eD, cm, R, cn, eE int32
	var eF, bi, co, cp, aG, eG, cq, eH, eI, cr, t, eJ, eK, eL, eM, eN int32
	var eO, eP, eQ, Q, eR, eS, eT, cs, eU, bj, eV, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, eW, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, eX, ct, eY, eZ, e0, e1, e2, e3, e4, cu, e5, e6, e7, e8 int32
	var e9, fa, fb, cv, fc, fd, bv, fe, cw, cx, ff, fg, fh, fi, fj, fk int32
	var fl, fm, cy, fn, fo, fp, fq, fr, fs, ft, cz, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, fu, cK, fv, fw, fx, fy, fz, fA, fB, cL, fC int32
	var fD, fE, fF, fG, fH, fI, cM, fJ, fK, W, bw, fL, cN, fM, fN, fO int32
	var fP, fQ, fR, fS, fT, cO, fU, fV, fW, fX, fY, fZ, f0, u, v, w int32
	var x, y, z, A, B, C, D, E, F, f1, f2, f3, f4, f5, f6, i int32
	var f7, f8, f9 int32
	var ga, cP, gb, gc, gd, ge, gf, gg, gh int64
	_, _ = ff, fM
	o = 0
	cQ = m.G1
	if cQ == 2 {
		goto m
	}
	X = l0
	b = l1
	e = l2
	k = l3
	g = l4
	S = l5
	bx = o
	by = o
	bz = o
	bA = o
	bB = o
	aS = o
	G = o
	H = o
n:
	c9 = m.G1
	if c9 == 2 {
		goto o
	}
	l = o
p:
	dg = m.G1
	if dg == 0 {
		goto q
	}
	aT = bx
	T = by
	p = bz
	f = bA
	U = bB
r:
	dj = m.G1
	if dj == 0 {
		goto s
	}
	aX = aT
	aY = T
	aZ = aS
t:
	dC = m.G1
	bQ = 0
	if base.B2i32(dC == bQ)|base.B2i32(l == bQ) != 0 {
		goto u
	}
v:
	dE = m.G1
	if dE == 0 {
		goto w
	}
	bR = U
x:
	j = aX
	ah = aY
	J = bR
	q = aZ
e:
	dG = m.G1
	if dG == 0 {
		goto y
	}
	V = ah
z:
	dI = m.G1
	if dI == 0 {
		goto A
	}
	ai = V
	K = p
	aj = J
B:
	dJ = m.G1
	if dJ == 0 {
		goto C
	}
	ak = ai
	al = aj
	am = q
	an = G
	ao = H
D:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(l == 1) != 0 {
		goto E
	}
	a0 = ak
F:
	dP = m.G1
	if dP == 0 {
		goto G
	}
	b1 = K
	b2 = al
	b3 = am
H:
	Z = a0
	b4 = b1
	a1 = b2
	b5 = b3
	L = an
	N = ao
I:
	dR = m.G1
	if dR == 0 {
		goto J
	}
	r = k
	a3 = j
	O = b4
	s = a1
	ab = b5
K:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(l == 2) != 0 {
		goto L
	}
M:
	dW = m.G1
	if dW != 0 {
		goto N
	}
	ap = base.B2i32(O == 0)
O:
	dX = m.G1
	if dX == 0 {
		goto P
	}
	ac = ap
	ad = Z
	ae = ab
Q:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(l == 3) != 0 {
		goto R
	}
S:
	d0 = m.G1
	if d0 == 0 {
		cb = ac
		a4 = ad
		at = ae
		goto T
	}
	b9 = ac
	ca = ad
	aq = ae
U:
	d1 = m.G1
	if d1 == 0 {
		goto V
	}
	ar = b9
	as = ca
W:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(l == 4) != 0 {
		goto X
	}
Y:
	cb = ar
	a4 = as
	at = aq
T:
	d4 = m.G1
	if d4 == 0 {
		goto Z
	}
	a7 = cb
	av = a4
	aw = O
	ax = at
aa:
	d8 = m.G1
	if d8 == 0 {
		goto ab
	}
	a8 = aw
ac:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(l == 5) != 0 {
		goto ad
	}
ae:
	a9 = a8
g:
	ec = m.G1
	if ec == 0 {
		goto af
	}
	ay = b
	az = e
	aA = r
	aB = g
	aC = a7
	aD = a9
ag:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(l == 6) != 0 {
		goto ah
	}
	bj = ay
ai:
	eV = m.G1
	if eV == 0 {
		goto aj
	}
ak:
	aH = bj
	aI = az
	aJ = aA
	aK = aB
	aL = aC
	aM = av
	aN = aD
	aO = s
	aP = ax
	aQ = L
	aR = N
f:
	eW = m.G1
	if eW == 0 {
		goto al
	}
	bk = aH
	bl = aI
	bm = aJ
	bn = aK
	bo = aL
	bp = aM
	bq = aN
	br = aO
	bs = aP
	bt = aQ
	bu = aR
am:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(l == 7) != 0 {
		goto an
	}
ao:
	ft = m.G1
	if ft == 0 {
		goto ap
	}
	cz = bk
	cA = bl
	cB = bm
	cC = bn
	cD = bo
	cE = bp
	cF = bq
	cG = br
	cH = bs
	cI = bt
	cJ = bu
aq:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(l == 8) != 0 {
		goto ar
	}
as:
	f0 = m.G1
	if f0 == 0 {
		goto at
	}
	m.StepsLeft = c
	return
m:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 56
	cU = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(h)))
	cW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+44))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+48))
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+52))
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	X = cV
	b = c8
	e = cW
	k = cX
	g = cY
	S = cZ
	bx = c0
	by = c1
	bz = c2
	bA = c3
	bB = c4
	aS = c5
	G = c6
	H = c7
	goto n
a:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = F
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = E
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 56
	m.StepsLeft = c
	return
o:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	l = df
	goto p
q:
	dh = m.G0
	bC = dh - 48
	m.G0 = bC
	bD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(b+196)))
	di = *(*int32)(unsafe.Add(a, uint32(bE*12)+uint32(_consts[82])))
	aT = base.B2i32(6 < uint32(bD))
	T = di
	p = bD
	f = bC
	U = bE
	goto r
s:
	if aT != 0 {
		ag = aS
		goto h
	}
	af = 1
	aU = base.B2i32(af<<(uint(p)%32)&92 == 0)
	if af<<(uint(p)%32)&92 == 0 {
		ag = aU
		goto h
	}
	bF = base.B2i32(6 < uint32(T))
	if 6 < uint32(T) {
		bN = af
		bO = bF
		bP = aU
		goto i
	}
	j = af
	ah = bF
	J = U
	q = aU
	goto e
i:
	aX = bN
	aY = bO
	aZ = bP
	goto t
h:
	aV = 0
	dk = base.B2i32(uint32(T) < 7)
	if uint32(T) < 7 {
		j = aV
		ah = dk
		J = U
		q = ag
		goto e
	}
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	d = dl
	Y = 0
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	switch bG - 107 {
	case 0:
		goto au
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 23, 24, 25, 27, 28, 29, 30, 31, 32, 33, 34, 35, 37, 38, 39, 40, 41, 42, 43, 44:
		I = Y
		goto c
	case 22:
		goto av
	case 26:
		goto aw
	case 36:
		goto ax
	case 45:
		goto ay
	default:
	}
	switch bG - 17 {
	case 0:
		goto az
	default:
		I = Y
	case 2:
		goto aA
	}
c:
	n = I
b:
	bM = base.B2i32(n == 0)
	if n == 0 {
		j = aV
		ah = bM
		J = U
		q = ag
		goto e
	}
	bN = aV
	bO = bM
	bP = ag
	goto i
aw:
	dB = *(*int32)(unsafe.Add(a, uint32(d+24)))
	I = base.B2i32(dB != 0)
	goto c
av:
	dA = *(*int32)(unsafe.Add(a, uint32(d+16)))
	d = dA
	goto j
ay:
	dy = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if dy != 0 {
		I = Y
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(d+32)))
	n = base.B2i32(dz != 0)
	goto b
ax:
	dv = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if dv != 0 {
		I = Y
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if bL == 0 {
		goto aB
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(bL))))
	n = base.B2i32(dx != 14)
	goto b
aA:
	bH = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if bH != 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d+68)))
	if bI != 0 {
		goto aC
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if dp == 0 {
		goto d
	}
aD:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if dq&16 != 0 {
		goto d
	}
	bJ = 1
	dr = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if dr == 0 {
		I = bJ
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if ds != 0 {
		I = bJ
		goto c
	}
d:
	bK = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if bK == 0 {
		goto aE
	}
	if bH != 0 {
		goto aF
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if dt != 0 {
		goto aG
	}
	aW = 0
	du = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if du == aW {
		d = bK
		Y = aW
		goto j
	}
	I = aW
	goto c
au:
	dn = *(*int32)(unsafe.Add(a, uint32(d+16)))
	n = base.B2i32(dn != 0)
	goto b
az:
	dm = *(*int32)(unsafe.Add(a, uint32(d+16)))
	n = base.B2i32(dm != 0)
	goto b
aC:
	do = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	if do == 12 {
		goto aD
	}
	goto d
aE:
	n = 0
	goto b
aF:
	n = 0
	goto b
aG:
	n = 0
	goto b
aB:
	dw = *(*int32)(unsafe.Add(a, uint32(d+32)))
	n = base.B2i32(dw != 0)
	goto b
u:
	m.StepsLeft = c - 1
	Fn9471(m, b, g, S)
	a = m.M
	c = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		u = b
		v = e
		w = k
		x = g
		y = aX
		z = aY
		A = p
		B = U
		C = aZ
		D = G
		E = H
		F = 0
		goto a
	}
	goto v
w:
	dF = *(*int32)(unsafe.Add(a, uint32(b+196)))
	bR = dF
	goto x
y:
	dH = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(X))) = dH
	if k != 0 {
		goto aH
	}
	bS = 6
aI:
	if j != 0 {
		goto aJ
	}
	bT = 0
aK:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bT
	V = k & j
	goto z
aH:
	bS = 0
	goto aI
aJ:
	bT = bS
	goto aK
A:
	if V != 0 {
		aH = b
		aI = e
		aJ = k
		aK = g
		aL = j
		aM = V
		aN = p
		aO = J
		aP = q
		aQ = G
		aR = H
		goto f
	}
	if p == 6 {
		aH = b
		aI = e
		aJ = k
		aK = g
		aL = j
		aM = V
		aN = p
		aO = J
		aP = q
		aQ = G
		aR = H
		goto f
	}
	if J != 99 {
		aH = b
		aI = e
		aJ = k
		aK = g
		aL = j
		aM = V
		aN = p
		aO = J
		aP = q
		aQ = G
		aR = H
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+320)))
	bV = *(*int32)(unsafe.Add(a, uint32(b+324)))
	ai = base.B2i32(bU == bV-1)
	K = bV
	aj = bU
	goto B
C:
	if ai == 0 {
		goto aL
	}
	if 268435456 <= uint32(K) {
		bk = b
		bl = e
		bm = k
		bn = g
		bo = j
		bp = ai
		bq = K
		br = aj
		bs = q
		bt = G
		bu = H
		goto am
	}
	bX = b + 316
	dL = *(*int32)(unsafe.Add(a, uint32(bX)))
	ak = b + 16
	al = bX
	am = dL
	an = K << 4
	ao = K << 3
	goto D
aL:
	bW = b + 316
	dK = *(*int32)(unsafe.Add(a, uint32(bW)))
	Z = dK
	b4 = bW
	a1 = aj
	b5 = q
	L = G
	N = H
	goto I
E:
	m.StepsLeft = c - 1
	dN = Fn9373(m, ak, am, an, ao)
	a = m.M
	c = m.StepsLeft
	bY = 1
	dO = m.G1
	if dO == bY {
		u = b
		v = e
		w = k
		x = g
		y = j
		z = ak
		A = K
		B = al
		C = am
		D = an
		E = ao
		F = bY
		goto a
	}
	a0 = dN
	goto F
G:
	bZ = b + 324
	*(*int32)(unsafe.Add(a, uint32(bZ))) = K << 1
	*(*int32)(unsafe.Add(a, uint32(al))) = a0
	b0 = b + 320
	dQ = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = b0
	b2 = dQ
	b3 = bZ
	goto H
J:
	b6 = k | j
	b7 = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(b+320))) = b7
	a2 = b + 328
	ga = *(*int64)(unsafe.Add(a, uint32(a2)))
	aa = b7<<3 + Z
	b8 = 0
	*(*uint16)(unsafe.Add(a, uint32(aa)+6)) = uint16(b8)
	*(*uint8)(unsafe.Add(a, uint32(aa)+5)) = uint8(b8)
	*(*int32)(unsafe.Add(a, uint32(aa))) = 33
	cP = 8589934592
	*(*uint8)(unsafe.Add(a, uint32(aa)+4)) = uint8(base.B2i32(ga&cP == 0))
	gb = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(a2))) = gb | cP
	dS = *(*int32)(unsafe.Add(a, uint32(b+204)))
	dT = *(*int32)(unsafe.Add(a, uint32(b+200)))
	r = dT
	a3 = aa
	O = b6
	s = dS
	ab = b6 | g&4
	goto K
L:
	m.StepsLeft = c - 1
	Fn9365(m, b)
	a = m.M
	c = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		u = b
		v = e
		w = r
		x = g
		y = a3
		z = Z
		A = O
		B = s
		C = ab
		D = L
		E = N
		F = 2
		goto a
	}
	goto M
N:
	ap = a3
	goto O
P:
	if ap != 0 {
		b9 = ap
		ca = Z
		aq = ab
		goto U
	}
	ac = f + 24
	ad = ab | 16
	ae = (S + 2) & 65535
	goto Q
R:
	m.StepsLeft = c - 1
	Fn9400(m, ac, b, 2, ad, 259, ae)
	a = m.M
	c = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		u = b
		v = e
		w = r
		x = g
		y = ac
		z = ad
		A = O
		B = s
		C = ae
		D = L
		E = N
		F = 3
		goto a
	}
	goto S
V:
	ar = f + 24
	as = (S + 2) & 65535
	goto W
X:
	m.StepsLeft = c - 1
	Fn9400(m, ar, b, 14, aq, 259, as)
	a = m.M
	c = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		u = b
		v = e
		w = r
		x = g
		y = ar
		z = as
		A = O
		B = s
		C = aq
		D = L
		E = N
		F = 4
		goto a
	}
	goto Y
Z:
	au = *(*int32)(unsafe.Add(a, uint32(b+320)))
	if au == 0 {
		cz = b
		cA = e
		cB = r
		cC = g
		cD = au
		cE = a4
		cF = O
		cG = s
		cH = at
		cI = L
		cJ = N
		goto aq
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b+316)))
	a5 = d5 + au<<3
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+4))))
	if d6 == 1 {
		goto aM
	}
	cc = at
aN:
	*(*int32)(unsafe.Add(a, uint32(b+320))) = au - 1
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cd = base.B2i32(d7 != 8)
	a7 = cd
	av = a5
	aw = base.B2i32(cd&O == 0)
	ax = cc
	goto aa
aM:
	a6 = b + 328
	gc = *(*int64)(unsafe.Add(a, uint32(a6)))
	gd = int64(*(*uint32)(unsafe.Add(a, uint32(a5))))
	*(*int64)(unsafe.Add(a, uint32(a6))) = gc & base.I64_rotl(int64(-2), gd)
	cc = a6
	goto aN
ab:
	if aw != 0 {
		a9 = aw
		goto g
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b+196)))
	ce = *(*int32)(unsafe.Add(a, uint32(d9*12)+uint32(_consts[82])))
	cf = base.B2i32(uint32(ce) < 7)
	if uint32(ce) < 7 {
		a9 = cf
		goto g
	}
	a8 = cf
	goto ac
ad:
	m.StepsLeft = c - 1
	Fn9471(m, b, g, S)
	a = m.M
	c = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		u = b
		v = e
		w = r
		x = g
		y = a7
		z = av
		A = a8
		B = s
		C = ax
		D = L
		E = N
		F = 5
		goto a
	}
	goto ae
af:
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ch = b + 28
	ed = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = ed + 1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = s - r
	ee = *(*int32)(unsafe.Add(a, uint32(b+172)))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = r - ee
	bb = 8
	cj = *(*int32)(unsafe.Add(a, uint32(cg+bb)))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = cj
	ef = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	eg = *(*int32)(unsafe.Add(a, uint32(ba+bb)))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = ef + (eg - cj)
	eh = *(*int32)(unsafe.Add(a, uint32(b)))
	ge = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = gf
	ay = eh
	az = cg
	aA = f + 16
	aB = f + bb
	aC = ba
	aD = ci
	goto ag
ah:
	aE = 0
	ej = m.G1
	if ej == 2 {
		goto aO
	}
	aF = ay
	bc = aD
	bd = aA
	be = az
	bf = aB
	bg = aC
	ck = aE
	bh = aE
aP:
	ew = m.G1
	if ew == 2 {
		goto aQ
	}
	cl = aE
aR:
	eD = m.G1
	if eD == 0 {
		goto aS
	}
	R = ck
	cn = aE
aT:
	eE = m.G1
	if eE == 0 {
		goto aU
	}
aV:
	eG = m.G1
	cq = 0
	if base.B2i32(eG == cq)|base.B2i32(cl == cq) != 0 {
		goto aW
	}
	cr = R
aX:
	t = cr
aY:
	eJ = m.G1
	if eJ == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eU = m.G1
	if eU == 1 {
		u = ay
		v = az
		w = aA
		x = aB
		y = aC
		z = av
		A = aD
		B = s
		C = ax
		D = L
		E = N
		F = 6
		goto a
	}
	bj = cs
	goto ai
aO:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 32
	en = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(P)))
	ep = *(*int32)(unsafe.Add(a, uint32(P)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(P)+12))
	er = *(*int32)(unsafe.Add(a, uint32(P)+16))
	es = *(*int32)(unsafe.Add(a, uint32(P)+20))
	et = *(*int32)(unsafe.Add(a, uint32(P)+24))
	eu = *(*int32)(unsafe.Add(a, uint32(P)+28))
	ev = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aF = eo
	bc = ev
	bd = eq
	be = er
	bf = es
	bg = et
	ck = eu
	bh = ep
	goto aP
a0:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = 0
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aF
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = bf
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = bg
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = R
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 32
	cs = 0
	goto k
aQ:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	cl = eC
	goto aR
aS:
	cm = *(*int32)(unsafe.Add(a, uint32(aF)))
	R = cm
	cn = base.B2i32(cm == 0)
	goto aT
aU:
	if cn != 0 {
		goto l
	}
	eF = *(*int32)(unsafe.Add(a, uint32(R+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(R+8)))
	co = eF - bi
	cp = R + bi
	aG = (-12 - cp) & 3
	if uint32(co) < uint32(aG) {
		goto l
	}
	if !(uint32(co-aG) < 32) {
		*(*int32)(unsafe.Add(a, uint32(R+8))) = aG + bi + 32
		t = aG + (cp + 12)
		goto aY
	}
l:
	goto aV
aW:
	m.StepsLeft = c - 1
	eH = Fn9176(m, aF, 32, 4)
	a = m.M
	c = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		goto a0
	}
	cr = eH
	goto aX
aZ:
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = bg
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bc
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(bh)
	eK = 129
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(eK)
	gg = *(*int64)(unsafe.Add(a, uint32(bf)))
	*(*int64)(unsafe.Add(a, uint32(t)+20)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = gh
	cs = t
	goto k
aj:
	*(*int32)(unsafe.Add(a, uint32(X))) = bj
	goto ak
al:
	m.G0 = f + 48
	m.StepsLeft = c
	return
an:
	ct = 0
	eY = m.G1
	if eY == 2 {
		goto a1
	}
	cu = ct
a2:
	e5 = m.G1
	if e5 == 2 {
		goto a3
	}
	cv = ct
a4:
	fc = m.G1
	if fc == 0 {
		goto a5
	}
	bv = cu
a6:
	fe = m.G1
	cw = 0
	if base.B2i32(fe == cw)|base.B2i32(cv == cw) != 0 {
		goto a7
	}
a8:
	fh = m.G1
	if fh == 0 {
		goto a9
	}
ba:
	fs = m.G1
	if fs == 1 {
		u = bk
		v = bl
		w = bm
		x = bn
		y = bo
		z = bp
		A = bq
		B = br
		C = bs
		D = bt
		E = bu
		F = 7
		goto a
	}
	goto ao
a1:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	cu = e4
	goto a2
bb:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = 0
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	cy = 4
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + cy
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = bv
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + cy
	goto ba
a3:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	cv = fb
	goto a4
a5:
	fd = *(*int32)(unsafe.Add(a, _consts[83]))
	bv = fd
	goto a6
a7:
	cx = 1
	m.StepsLeft = c - 1
	ff = Fn9808(m, 17001922, 33, cx, bv)
	a = m.M
	c = m.StepsLeft
	fg = m.G1
	if fg == cx {
		goto bb
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	cK = 0
	fv = m.G1
	if fv == 2 {
		goto bc
	}
	cL = cK
bd:
	fC = m.G1
	if fC == 2 {
		goto be
	}
	cM = cK
bf:
	fJ = m.G1
	if fJ == 0 {
		goto bg
	}
	bw = cL
bh:
	fL = m.G1
	cN = 0
	if base.B2i32(fL == cN)|base.B2i32(cM == cN) != 0 {
		goto bi
	}
bj:
	fO = m.G1
	if fO == 0 {
		goto bk
	}
bl:
	fZ = m.G1
	if fZ == 1 {
		u = cz
		v = cA
		w = cB
		x = cC
		y = cD
		z = cE
		A = cF
		B = cG
		C = cH
		D = cI
		E = cJ
		F = 8
		goto a
	}
	goto as
bc:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	cL = fB
	goto bd
bm:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = 0
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	cO = 4
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + cO
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = bw
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + cO
	goto bl
be:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	cM = fI
	goto bf
bg:
	fK = m.G0
	W = fK - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 8071
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 16832832
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 16908559
	*(*int32)(unsafe.Add(a, uint32(W))) = 16950715
	bw = W
	goto bh
bi:
	m.StepsLeft = c - 1
	fM = Fn9803(m, 18692832, 17010756, bw)
	a = m.M
	c = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		goto bm
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9522(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, cG, cH, cI, cJ, cK, s, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, e, S, bl, bm, bn, aa, ab, t, u, v, cV, cW, cX, cY, cZ int32
	var c0, c1, f, c2, c3, bo, bp, c4, T, U, d, c5, bq, c6, br, c7 int32
	var c8, bs, c9, bt, bu, A, ac, y, B, da, bv, bw, aG, V, db, bx int32
	var dc, dd, W, de, df, dg, aH, dh, b, z, aI, di, dj, dk, by, bz int32
	var dl, dm, L, aJ, N, ad, dn, do, bA, dp, ae, af, ag, ah, dq, dr int32
	var ds, dt, du, dv, ai, dw, dx, dy, dz, aj, aK, aL, aM, dA, dB, dC int32
	var dD, dE, dF, dG, dH, bB, bC, dI, dJ, bD, dK, dL, dM, dN, dO, dP int32
	var dQ, ak, dR, dS, dT, bE, dU, aN, dV, bF, bG, bH, g, aO, al, E int32
	var dW, dX, dY, dZ, aP, bI, d0, aQ, aR, aS, d1, d2, bJ, d3, aT, d4 int32
	var bK, d5, bL, am, aU, an, aV, d6, d7, bM, F, bN, bO, d8, d9, bP int32
	var bQ, ea, bR, ao, G, H, eb, bS, ec, ed, ee, ef, eg, bT, eh, ei int32
	var ap, X, ej, ek, el, em, en, eo, ep, bU, eq, er, bV, es, et, bW int32
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, bX, eE, eF, eG, bY, eH int32
	var Y, eI, eJ, O, eK, eL, eM, Z, eN, eO, eP, aq, eQ, ar, as, eR int32
	var eS, aW, at, eT, au, eU, eV, eW, bZ, P, aX, av, aY, aZ, a0, aw int32
	var ax, C, eX, eY, b0, eZ, b1, ay, e0, az, e1, e2, b2, e3, e4, e5 int32
	var b3, b4, aA, a1, a2, aB, aC, e6, aD, e7, e8, e9, fa, fb, I, fc int32
	var fd, fe, ff, fg, fh, fi, aE, a3, a4, a5, a6, b5, a7, fj, fk, fl int32
	var fm, fn, fo, fp, b6, fq, b7, J, b8, fr, fs, a8, b9, ca, aF, ft int32
	var cb, fu, fv, cc, D, fw, fx, fy, fz, fA, fB, fC, fD, K, fE, fF int32
	var fG, cd, fH, ce, a9, cf, cg, ch, ci, cj, ck, cl, cm, fI, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, fJ, cn, fK, fL, fM, fN, fO, fP, fQ int32
	var co, fR, fS, fT, fU, fV, fW, fX, cp, fY, fZ, Q, bj, f0, cq, f1 int32
	var f2, f3, f4, f5, f6, f7, f8, cr, f9, ga, gb, gc, gd, ge, gf, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, gg, cB, gh, gi, gj, gk, gl, gm int32
	var gn, cC, gp, gq, gr, gs, gt, gu, gv, cD, gw, gx, R, bk, gy, cE int32
	var gz, gA, gB, gC, gD, gE, gF, gG, cF, gH, gI, gJ, gK, gL, gM, gN int32
	var h, i, j, k, l, n, o, p, q, r, gO, gP, gQ, gR, gS, gT int32
	var w, gU, gV, gW int32
	var gX, gY, gZ, g0, g1 int64
	_, _ = f1, gz
	x = 0
	cG = m.G1
	if cG == 2 {
		goto g
	}
	e = l0
	S = l1
	bl = x
	bm = x
	bn = x
	aa = x
	ab = x
	t = x
	u = x
	v = x
h:
	cV = m.G1
	if cV == 2 {
		goto i
	}
	f = x
j:
	c2 = m.G1
	if c2 == 0 {
		goto k
	}
	T = bl
	U = bm
	d = bn
l:
	c5 = m.G1
	if T != 0 {
		goto m
	}
	bq = 1
n:
	if bq != 0 {
		goto o
	}
	ba = e
	bb = S
	bc = T
	bd = U
	be = aa
	bf = ab
	bg = t
	bh = u
	bi = v
p:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(f == 11) != 0 {
		goto q
	}
r:
	gf = m.G1
	if gf == 0 {
		goto s
	}
	cs = ba
	ct = bb
	cu = bc
	cv = bd
	cw = be
	cx = bf
	cy = bg
	cz = bh
	cA = bi
t:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(f == 12) != 0 {
		goto u
	}
v:
	gN = m.G1
	if gN == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 40
	cK = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	cM = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(s)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(s)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(s)+32))
	cT = *(*int32)(unsafe.Add(a, uint32(s)+36))
	cU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = cL
	S = cU
	bl = cM
	bm = cN
	bn = cO
	aa = cP
	ab = cQ
	t = cR
	u = cS
	v = cT
	goto h
a:
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = r
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 4
	gT = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = q
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 40
	m.StepsLeft = c
	return 0
i:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	f = c1
	goto j
k:
	c3 = m.G0
	bo = c3 - 48
	m.G0 = bo
	bp = e + 196
	c4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	T = base.B2i32(c4 != 166)
	U = bp
	d = bo
	goto l
m:
	bq = c5
	goto n
o:
	c6 = m.G1
	br = 0
	if base.B2i32(c6 == br)|base.B2i32(f == br) != 0 {
		goto x
	}
y:
	c8 = m.G1
	if c8 == 0 {
		goto z
	}
	A = T
	ac = U
	y = aa
	B = ab
A:
	da = m.G1
	if da == 0 {
		goto B
	}
	aG = S
	V = ac
C:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(f == 1) != 0 {
		goto D
	}
E:
	dd = m.G1
	if dd != 0 {
		goto F
	}
	W = d + 16
G:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
	aH = e
I:
	dh = m.G1
	if dh == 0 {
		a9 = aH
		cf = W
		cg = A
		ch = V
		ci = y
		cj = B
		ck = t
		cl = u
		cm = v
		goto J
	}
	b = aH
	z = W
	aI = V
K:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(f == 3) != 0 {
		goto L
	}
M:
	dk = m.G1
	if dk == 0 {
		goto N
	}
	L = A
	aJ = aI
	N = y
	ad = B
O:
	dn = m.G1
	if dn == 0 {
		goto P
	}
	ae = aJ
	af = t
	ag = u
	ah = v
Q:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(f == 4) != 0 {
		goto R
	}
	aN = ae
S:
	dV = m.G1
	if dV == 0 {
		goto T
	}
	bG = af
U:
	bH = L
	g = aN
	aO = bG
	al = ag
	E = ah
V:
	dW = m.G1
	if dW == 0 {
		goto W
	}
	aQ = bH
	aR = N
	aS = ad
X:
	d1 = m.G1
	if d1 == 0 {
		goto Y
	}
	am = aQ
	aU = aR
	an = aS
	aV = aO
Z:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(f == 5) != 0 {
		goto aa
	}
ab:
	bM = am
	F = aU
	bN = an
	bO = aV
ac:
	d8 = m.G1
	if d8 == 0 {
		goto ad
	}
	ao = bM
	G = bN
	H = bO
ae:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 6) != 0 {
		goto af
	}
	Y = ao
ag:
	eI = m.G1
	if eI == 0 {
		goto ah
	}
	O = al
ai:
	eK = m.G1
	if eK == 0 {
		goto aj
	}
	Z = Y
ak:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(f == 7) != 0 {
		goto al
	}
	aq = z
am:
	eQ = m.G1
	if eQ == 0 {
		goto an
	}
	ar = aq
	as = Z
ao:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(f == 8) != 0 {
		goto ap
	}
aq:
	aW = ar
	at = as
b:
	eT = m.G1
	if eT != 0 {
		goto ar
	}
	au = d + 40
as:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(f == 9) != 0 {
		goto at
	}
	bZ = g
au:
	P = b
	aX = au
	av = at
	aY = F
	aZ = G
	a0 = H
	aw = O
	ax = E
	C = bZ
av:
	eX = m.G1
	if eX == 0 {
		goto aw
	}
	aA = P
	a1 = aX
	a2 = aY
	aB = aZ
	aC = a0
ax:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(f == 10) != 0 {
		goto ay
	}
	ce = aA
az:
	a9 = ce
	cf = a1
	cg = av
	ch = C
	ci = a2
	cj = aB
	ck = aC
	cl = aw
	cm = ax
J:
	fI = m.G1
	if fI == 0 {
		goto aA
	}
	ba = a9
	bb = cf
	bc = cg
	bd = ch
	be = ci
	bf = cj
	bg = ck
	bh = cl
	bi = cm
	goto p
x:
	m.StepsLeft = c - 1
	Fn9365(m, e)
	a = m.M
	c = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		h = e
		i = S
		j = T
		k = U
		l = aa
		n = ab
		o = t
		p = u
		q = v
		r = 0
		goto a
	}
	goto y
z:
	bs = e + 192
	c9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c9
	bt = e + 184
	gX = *(*int64)(unsafe.Add(a, uint32(bt)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gX
	bu = *(*int32)(unsafe.Add(a, uint32(U)))
	A = bs
	ac = base.B2i32(bu == 69)
	y = bu
	B = bt
	goto A
B:
	if ac != 0 {
		b = e
		z = S
		aI = ac
		goto K
	}
	bv = 0
	bw = base.B2i32(y != 95)
	if y != 95 {
		P = e
		aX = bw
		av = A
		aY = y
		aZ = B
		a0 = t
		aw = u
		ax = v
		C = bv
		goto av
	}
	aG = bw
	V = bv
	goto C
D:
	m.StepsLeft = c - 1
	Fn9365(m, e)
	a = m.M
	c = m.StepsLeft
	bx = 1
	dc = m.G1
	if dc == bx {
		h = e
		i = aG
		j = A
		k = V
		l = y
		n = B
		o = t
		p = u
		q = v
		r = bx
		goto a
	}
	goto E
F:
	W = aG
	goto G
H:
	m.StepsLeft = c - 1
	df = Fn9519(m, e, W, B)
	a = m.M
	c = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		h = e
		i = W
		j = A
		k = V
		l = y
		n = B
		o = t
		p = u
		q = v
		r = 2
		goto a
	}
	aH = df
	goto I
L:
	m.StepsLeft = c - 1
	Fn9365(m, b)
	a = m.M
	c = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		h = b
		i = z
		j = A
		k = aI
		l = y
		n = B
		o = t
		p = u
		q = v
		r = 3
		goto a
	}
	goto M
N:
	by = *(*int32)(unsafe.Add(a, uint32(b+188)))
	bz = b + 32
	dl = *(*int32)(unsafe.Add(a, uint32(bz)))
	dm = *(*int32)(unsafe.Add(a, uint32(A)))
	L = dm
	aJ = base.B2i32(by != dl)
	N = by
	ad = bz
	goto O
P:
	if aJ != 0 {
		goto aB
	}
	do = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if do == L {
		bA = b + 40
		dp = *(*int32)(unsafe.Add(a, uint32(bA)))
		bH = bA
		g = dp
		aO = t
		al = u
		E = v
		goto V
	}
aB:
	ae = b + 4
	af = b + 40
	ag = b + 364
	ah = L - N
	goto Q
R:
	dr = m.G1
	if dr == 2 {
		goto aC
	}
	aj = ae
	aK = ag
	aL = N
	aM = ah
aD:
	dA = m.G1
	dB = m.G1
	if dB == 2 {
		goto aE
	}
	bB = 0
aF:
	if base.B2i32(dA == 0)|base.B2i32(bB == 0) != 0 {
		goto aG
	}
	bD = aj
aH:
	dK = m.G1
	if dK == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dU = m.G1
	if dU == 1 {
		h = b
		i = z
		j = L
		k = ae
		l = N
		n = ad
		o = af
		p = ag
		q = ah
		r = 4
		goto a
	}
	aN = bE
	goto S
aC:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 16
	dv = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(ai)))
	dx = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = dw
	aK = dx
	aL = dy
	aM = dz
	goto aD
aJ:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = bC
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aM
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 16
	bE = 0
	goto c
aE:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bB = dH
	goto aF
aG:
	bC = 0
	m.StepsLeft = c - 1
	dI = Fn9215(m, aj, aK, aL, aM, bC)
	a = m.M
	c = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		goto aJ
	}
	bD = dI
	goto aH
aI:
	bE = bD
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(af))) = aN
	bF = b + 36
	*(*int32)(unsafe.Add(a, uint32(bF))) = L
	*(*int32)(unsafe.Add(a, uint32(ad))) = N
	bG = bF
	goto U
W:
	dX = *(*int32)(unsafe.Add(a, uint32(b+308)))
	if uint32(g) < uint32(dX) {
		goto aK
	}
	aP = 0
aL:
	bI = *(*int32)(unsafe.Add(a, uint32(b+288)))
	d0 = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	aQ = bI
	aR = aP
	aS = base.B2i32(uint32(aP) < uint32(d0))
	goto X
aK:
	dY = *(*int32)(unsafe.Add(a, uint32(b+304)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+g<<2)))
	aP = dZ
	goto aL
Y:
	if aS == 0 {
		goto aM
	}
aN:
	bK = *(*int32)(unsafe.Add(a, uint32(b+188)))
	d5 = *(*int32)(unsafe.Add(a, uint32(b+172)))
	bL = *(*int32)(unsafe.Add(a, uint32(b+192)))
	am = bL - bK
	aU = 0
	an = bK - d5
	aV = bL
	goto Z
aM:
	d2 = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	bJ = *(*int32)(unsafe.Add(a, uint32(b+292)))
	d3 = *(*int32)(unsafe.Add(a, uint32(bJ+aR*24+16)))
	aT = d2 - d3
	d4 = base.B2i32(aT != -1)
	if aT != -1 {
		bM = d4
		F = aT
		bN = bJ
		bO = aO
		goto ac
	}
	goto aN
aa:
	m.StepsLeft = c - 1
	Fn9358(m, b, g, an, am, 0)
	a = m.M
	c = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		h = b
		i = z
		j = am
		k = g
		l = aU
		n = an
		o = aV
		p = al
		q = E
		r = 5
		goto a
	}
	goto ab
ad:
	d9 = *(*int32)(unsafe.Add(a, uint32(b+192)))
	bP = *(*int32)(unsafe.Add(a, uint32(b+188)))
	bQ = d9 - bP
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bQ
	ea = *(*int32)(unsafe.Add(a, uint32(b+172)))
	bR = bP - ea
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bR
	ao = b + 364
	G = bQ
	H = bR
	goto ae
af:
	bS = 0
	ec = m.G1
	if ec == 2 {
		goto aO
	}
	ap = ao
	X = g
aP:
	ej = m.G1
	if ej == 2 {
		goto aQ
	}
	bU = bS
aR:
	eq = m.G1
	er = m.G1
	if er != 0 {
		goto aS
	}
	bV = base.B2i32(X == 0)
aT:
	if eq|bV == 0 {
		goto aU
	}
aV:
	et = m.G1
	bW = 0
	if base.B2i32(et == bW)|base.B2i32(bU == bW) != 0 {
		goto aW
	}
aX:
	ev = m.G1
	if ev == 0 {
		goto aY
	}
aZ:
	ew = m.G1
	if ew == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eH = m.G1
	if eH == 1 {
		h = b
		i = z
		j = ao
		k = g
		l = F
		n = G
		o = H
		p = al
		q = E
		r = 6
		goto a
	}
	Y = bY
	goto ag
aO:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 8
	eg = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(bT)))
	ei = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	ap = eh
	X = ei
	goto aP
a1:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = 0
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = ap
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = X
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 8
	bY = 0
	goto d
aQ:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bU = ep
	goto aR
aS:
	bV = bS
	goto aT
aU:
	es = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	if uint32(X) <= uint32(es) {
		goto aZ
	}
	goto aV
aW:
	m.StepsLeft = c - 1
	Fn9747(m, 16864085, 16908573, 310, 16793404)
	a = m.M
	c = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		goto a1
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	ex = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	bY = ex + X<<3 - 8
	goto d
ah:
	eJ = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	O = base.B2i32(eJ == 0)
	goto ai
aj:
	if O == 0 {
		goto a2
	}
a3:
	Z = b + 16
	goto ak
a2:
	eL = *(*int32)(unsafe.Add(a, uint32(Y)))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(eL))))
	if eM == 95 {
		aW = z
		at = Y
		goto b
	}
	goto a3
al:
	m.StepsLeft = c - 1
	eO = Fn9211(m, Z, z, g)
	a = m.M
	c = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		h = b
		i = z
		j = Z
		k = g
		l = F
		n = G
		o = H
		p = O
		q = E
		r = 7
		goto a
	}
	aq = eO
	goto am
an:
	if aq != 0 {
		aW = aq
		at = Z
		goto b
	}
	ar = b + 4
	as = b + 276
	goto ao
ap:
	m.StepsLeft = c - 1
	Fn9221(m, ar, as, H, G, 221)
	a = m.M
	c = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		h = b
		i = ar
		j = as
		k = g
		l = F
		n = G
		o = H
		p = O
		q = E
		r = 8
		goto a
	}
	goto aq
ar:
	au = aW
	goto as
at:
	m.StepsLeft = c - 1
	eV = Fn9466(m, b, au, g, F)
	a = m.M
	c = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		h = b
		i = au
		j = at
		k = g
		l = F
		n = G
		o = H
		p = O
		q = E
		r = 9
		goto a
	}
	bZ = eV
	goto au
aw:
	eY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if eY != 166 {
		cs = P
		ct = aX
		cu = av
		cv = C
		cw = aY
		cx = aZ
		cy = a0
		cz = aw
		cA = ax
		goto t
	}
	b0 = P + 28
	eZ = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = eZ + 1
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e0 = *(*int32)(unsafe.Add(a, uint32(P+172)))
	az = ay - e0
	e1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if C == 0 {
		goto a4
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	e4 = *(*int32)(unsafe.Add(a, uint32(C+12)))
	e5 = *(*int32)(unsafe.Add(a, uint32(C+8)))
	b3 = e3 - ay
	b4 = e4 + (e5 - az)
a5:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = b4
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = b3
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = az
	gY = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = gZ
	aA = d + 8
	a1 = ay
	a2 = az
	aB = b1
	aC = e1
	goto ax
a4:
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b2 = e2 - ay
	b3 = b2
	b4 = b2
	goto a5
ay:
	aD = 0
	e7 = m.G1
	if e7 == 2 {
		goto a6
	}
	aE = aC
	a3 = aB
	a4 = aA
	a5 = C
	a6 = d
	b5 = aD
	a7 = aD
a7:
	fj = m.G1
	if fj == 2 {
		goto a8
	}
	b6 = aD
a9:
	fq = m.G1
	if fq == 0 {
		goto ba
	}
	J = b5
	b8 = aD
bb:
	fr = m.G1
	if fr == 0 {
		goto bc
	}
bd:
	ft = m.G1
	cb = 0
	if base.B2i32(ft == cb)|base.B2i32(b6 == cb) != 0 {
		goto be
	}
	cc = J
bf:
	D = cc
bg:
	fw = m.G1
	if fw == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fH = m.G1
	if fH == 1 {
		h = aA
		i = a1
		j = av
		k = C
		l = a2
		n = aB
		o = aC
		p = aw
		q = ax
		r = 10
		goto a
	}
	ce = cd
	goto az
a6:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 28
	fb = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(I)))
	fd = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(I)+20))
	fh = *(*int32)(unsafe.Add(a, uint32(I)+24))
	fi = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aE = fc
	a3 = fi
	a4 = fe
	a5 = ff
	a6 = fg
	b5 = fh
	a7 = fd
	goto a7
bi:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = 0
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aE
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = a5
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = a6
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = J
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 28
	cd = 0
	goto e
a8:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	b6 = fp
	goto a9
ba:
	b7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	J = b7
	b8 = base.B2i32(b7 == 0)
	goto bb
bc:
	if b8 != 0 {
		goto f
	}
	fs = *(*int32)(unsafe.Add(a, uint32(J+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(J+8)))
	b9 = fs - a8
	ca = J + a8
	aF = (-12 - ca) & 3
	if uint32(b9) < uint32(aF) {
		goto f
	}
	if !(uint32(b9-aF) < 28) {
		*(*int32)(unsafe.Add(a, uint32(J+8))) = aF + a8 + 28
		D = aF + (ca + 12)
		goto bg
	}
f:
	goto bd
be:
	m.StepsLeft = c - 1
	fu = Fn9176(m, aE, 28, 4)
	a = m.M
	c = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		goto bi
	}
	cc = fu
	goto bf
bh:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = a5
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = a3
	*(*uint16)(unsafe.Add(a, uint32(D)+2)) = uint16(a7)
	fx = 9
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(fx)
	g0 = *(*int64)(unsafe.Add(a, uint32(a6)))
	*(*int64)(unsafe.Add(a, uint32(D)+20)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = g1
	cd = D
	goto e
aA:
	m.G0 = d + 48
	m.StepsLeft = c
	return a9
q:
	cn = 0
	fK = m.G1
	if fK == 2 {
		goto bj
	}
	co = cn
bk:
	fR = m.G1
	if fR == 2 {
		goto bl
	}
	cp = cn
bm:
	fY = m.G1
	if fY == 0 {
		goto bn
	}
	bj = co
bo:
	f0 = m.G1
	cq = 0
	if base.B2i32(f0 == cq)|base.B2i32(cp == cq) != 0 {
		goto bp
	}
bq:
	f3 = m.G1
	if f3 == 0 {
		goto br
	}
bs:
	ge = m.G1
	if ge == 1 {
		h = ba
		i = bb
		j = bc
		k = bd
		l = be
		n = bf
		o = bg
		p = bh
		q = bi
		r = 11
		goto a
	}
	goto r
bj:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	co = fQ
	goto bk
bt:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = 0
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	cr = 4
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + cr
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = bj
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + cr
	goto bs
bl:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	cp = fX
	goto bm
bn:
	fZ = m.G0
	Q = fZ - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = 17589
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 16787185
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 16908559
	*(*int32)(unsafe.Add(a, uint32(Q))) = 16921318
	bj = Q
	goto bo
bp:
	m.StepsLeft = c - 1
	f1 = Fn9803(m, 18692832, 17010756, bj)
	a = m.M
	c = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		goto bt
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cB = 0
	gh = m.G1
	if gh == 2 {
		goto bu
	}
	cC = cB
bv:
	gp = m.G1
	if gp == 2 {
		goto bw
	}
	cD = cB
bx:
	gw = m.G1
	if gw == 0 {
		goto by
	}
	bk = cC
bz:
	gy = m.G1
	cE = 0
	if base.B2i32(gy == cE)|base.B2i32(cD == cE) != 0 {
		goto bA
	}
bB:
	gB = m.G1
	if gB == 0 {
		goto bC
	}
bD:
	gM = m.G1
	if gM == 1 {
		h = cs
		i = ct
		j = cu
		k = cv
		l = cw
		n = cx
		o = cy
		p = cz
		q = cA
		r = 12
		goto a
	}
	goto v
bu:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	cC = gn
	goto bv
bE:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = 0
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	cF = 4
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + cF
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = bk
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + cF
	goto bD
bw:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 4
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	cD = gv
	goto bx
by:
	gx = m.G0
	R = gx - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 2752
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 16869263
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 16908559
	*(*int32)(unsafe.Add(a, uint32(R))) = 16921280
	bk = R
	goto bz
bA:
	m.StepsLeft = c - 1
	gz = Fn9803(m, 18692832, 17010756, bk)
	a = m.M
	c = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		goto bE
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ak, bL, bM, bN, bO, bP, E, bQ, bR, bS, bT, bU, bV, bW, bX, b int32
	var a3, H, I, e, a4, aJ, aK, bY, bZ, b0, b1, b2, b3, b4, h, b5 int32
	var b6, b7, r, al, b8, a5, b9, ca, f, cb, a6, cc, am, D, a7, cd int32
	var ce, cf, a8, cg, a9, i, ch, ci, ba, an, aL, cj, ck, cl, cm, ao int32
	var cn, ap, co, F, Z, cp, aq, aa, N, cq, ar, s, bb, t, cr, bc int32
	var cs, bd, ct, be, cu, bf, cv, bg, cw, bh, cx, bi, aM, cy, aN, aO int32
	var aP, bj, cz, bk, bl, bm, bn, aQ, aR, bo, aS, bp, bq, aT, aU, aV int32
	var cA, br, cB, cC, ab, O, as, d, J, ac, cD, cE, cF, P, cG, cH int32
	var cI, cJ, Q, at, K, cK, cL, cM, ad, cN, bs, bt, cO, bu, cP, cQ int32
	var R, au, av, S, aw, cR, cS, cT, ae, cU, bv, bw, aW, cV, cW, cX int32
	var T, ax, ay, af, L, cY, cZ, c0, ag, c1, bx, by, c2, bz, c3, c4 int32
	var U, az, aA, V, aB, c5, c6, c7, ah, c8, bA, aX, c9, bB, da, db int32
	var W, aC, aD, X, Y, dc, dd, de, ai, df, bC, bD, aE, dg, dh, di int32
	var aF, aG, aH, aI, dj, dk, dl, aY, dm, bE, j, k, l, g, n, o int32
	var p, q, dn, aj, bF, bG, bH, aZ, a0, bI, bJ, do, dp, dq, a1, a2 int32
	var dr, ds, dt, bK, du, u, v, w, x, y, z, A, B, C, dv, dw int32
	var dx, dy, dz, dA, G, dB, dC, dD int32
	ak = 0
	bL = m.G1
	if bL == 2 {
		goto d
	}
	b = l0
	a3 = l1
	H = l2
	I = l3
	e = l4
	a4 = ak
	aJ = ak
	aK = ak
e:
	bY = m.G1
	if bY == 2 {
		goto f
	}
	h = ak
g:
	b5 = m.G1
	if b5 == 0 {
		goto h
	}
	r = a3
	al = a4
i:
	b8 = m.G1
	a5 = 0
	if base.B2i32(b8 == a5)|base.B2i32(h == a5) != 0 {
		goto j
	}
	f = aJ
k:
	cb = m.G1
	if cb == 0 {
		goto l
	}
	am = al
	D = aK
m:
	if uint32(r) < uint32(I) {
		goto n
	}
	a7 = 0
o:
	cd = m.G1
	if cd|D == 0 {
		i = a7
		goto p
	}
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(h == 1) != 0 {
		goto q
	}
	a9 = I
r:
	i = a9
p:
	ch = m.G1
	if ch == 0 {
		goto s
	}
	an = H
	aL = am
t:
	cj = m.G1
	if cj == 0 {
		goto u
	}
	ab = r
	O = an
	as = i
	d = aL
	J = f
	ac = D
v:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	P = as
x:
	cG = m.G1
	if cG == 0 {
		goto y
	}
	Q = ab
	at = e
	K = ac
z:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(h == 3) != 0 {
		goto A
	}
	ad = at
B:
	cN = m.G1
	if cN == 0 {
		goto C
	}
	R = Q
	au = O
	av = P
	S = ad
	aw = J
D:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(h == 4) != 0 {
		goto E
	}
	ae = au
F:
	cU = m.G1
	if cU == 0 {
		goto G
	}
	T = R
	ax = ae
	ay = av
	af = aw
	L = K
H:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(h == 5) != 0 {
		goto I
	}
	ag = S
J:
	c1 = m.G1
	if c1 == 0 {
		goto K
	}
	U = T
	az = ax
	aA = ay
	V = ag
	aB = af
L:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(h == 6) != 0 {
		goto M
	}
	ah = az
N:
	c8 = m.G1
	if c8 == 0 {
		goto O
	}
	W = U
	aC = ah
	aD = aA
	X = aB
	Y = L
P:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(h == 7) != 0 {
		goto Q
	}
	ai = V
R:
	df = m.G1
	if df == 0 {
		goto S
	}
	aF = W
	aG = aC
	aH = aD
	aI = ai
T:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(h == 8) != 0 {
		goto U
	}
	aY = b
V:
	dm = m.G1
	if dm != 0 {
		goto W
	}
	bE = aY + aH
X:
	j = aY
	k = aF
	l = aG
	g = bE
	n = aI
	o = d
	p = X
	q = Y
a:
	dn = m.G1
	if dn == 0 {
		goto Y
	}
	aj = j
	bF = k
	bG = l
	bH = g
	aZ = n
	a0 = o
	bI = p
	bJ = q
Z:
	do = m.G1
	if do == 0 {
		goto aa
	}
	a1 = bF
	a2 = bG
ab:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(h == 9) != 0 {
		goto ac
	}
	bK = aj
ad:
	du = m.G1
	if du == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 32
	bP = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(E)))
	bR = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(E)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(E)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(E)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(E)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	b = bQ
	a3 = bX
	H = bR
	I = bS
	e = bT
	a4 = bU
	aJ = bV
	aK = bW
	goto e
b:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = C
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(G))) = u
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = B
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 32
	m.StepsLeft = c
	return 0
f:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	h = b4
	goto g
h:
	b6 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	b7 = *(*int32)(unsafe.Add(a, uint32(H)))
	r = b7
	al = b6
	goto i
j:
	m.StepsLeft = c - 1
	b9 = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, r, I, b)
	a = m.M
	c = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		u = b
		v = r
		w = H
		x = I
		y = e
		z = al
		A = aJ
		B = aK
		C = 0
		goto b
	}
	f = b9
	goto k
l:
	a6 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	cc = *(*int32)(unsafe.Add(a, uint32(b+12)))
	am = a6
	D = base.B2i32(a6 != cc)
	goto m
n:
	a7 = am
	goto o
q:
	m.StepsLeft = c - 1
	cf = Fn7096(m, r, I, b)
	a = m.M
	c = m.StepsLeft
	a8 = 1
	cg = m.G1
	if cg == a8 {
		u = b
		v = r
		w = H
		x = I
		y = e
		z = am
		A = f
		B = D
		C = a8
		goto b
	}
	a9 = cf
	goto r
s:
	ci = *(*int32)(unsafe.Add(a, uint32(H)))
	ba = ci + i
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	an = base.B2i32(125152 < uint32(f-65))
	aL = ba
	goto t
u:
	if an != 0 {
		aa = an
		N = aL
		goto c
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>13)&524286)+uint32(_consts[84]))))
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>6)&254)+uint32(_consts[84]))))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(f&127<<1)+uint32(_consts[85]))))
	ao = ck + (cl + cm)
	cn = base.B2i32(3205 < uint32(ao))
	if 3205 < uint32(ao) {
		aa = ao
		N = cn
		goto c
	}
	ap = int32(*(*int16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[86]))))
	co = base.B2i32(ap < 0)
	if ap < 0 {
		aa = ap
		N = co
		goto c
	}
	F = ap * 20
	Z = F + 18537776
	cp = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[87])))
	if cp != f {
		aa = F
		N = Z
		goto c
	}
	aq = F + 18537780
	if aq != 0 {
		goto af
	}
	aa = aq
	N = Z
c:
	cq = base.B2i32(i <= 0)
	if i <= 0 {
		j = cq
		k = r
		l = aa
		g = i
		n = e
		o = N
		p = f
		q = D
		goto a
	}
	ar = i & 7
	if 8 <= uint32(i) {
		goto ag
	}
	bk = r
	bl = e
	bm = N
ah:
	bn = ar
	aQ = bk
	aR = bl
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(bo)
	aS = 1
	bp = aR + aS
	bq = aQ + aS
	aT = bn - aS
	if aT != 0 {
		bn = aT
		aQ = bq
		aR = bp
		goto ai
	}
	j = aT
	k = bq
	l = bo
	g = i
	n = bp
	o = bm
	p = f
	q = D
	goto a
af:
	aU = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[88])))
	aV = aU & 7
	switch aV {
	case 0:
		j = b
		k = aU
		l = aq
		g = aV
		n = e
		o = Z
		p = f
		q = D
		goto a
	case 1:
		aj = b
		bF = aU
		bG = aq
		bH = aV
		aZ = e
		a0 = Z
		bI = f
		bJ = D
		goto Z
	default:
	}
	cA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[89])))
	br = b + 28
	cB = *(*int32)(unsafe.Add(a, uint32(br)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[88]))))
	ab = cC
	O = F + 18537780
	as = cA
	d = Z
	J = br
	ac = cB
	goto v
ag:
	s = r
	bb = i & 2147483640
	t = e
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(cr)
	bc = 1
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(s+bc))))
	*(*uint8)(unsafe.Add(a, uint32(t+bc))) = uint8(cs)
	bd = 2
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(s+bd))))
	*(*uint8)(unsafe.Add(a, uint32(t+bd))) = uint8(ct)
	be = 3
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(s+be))))
	*(*uint8)(unsafe.Add(a, uint32(t+be))) = uint8(cu)
	bf = 4
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(s+bf))))
	*(*uint8)(unsafe.Add(a, uint32(t+bf))) = uint8(cv)
	bg = 5
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(s+bg))))
	*(*uint8)(unsafe.Add(a, uint32(t+bg))) = uint8(cw)
	bh = 6
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(s+bh))))
	*(*uint8)(unsafe.Add(a, uint32(t+bh))) = uint8(cx)
	bi = 7
	aM = t + bi
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(s+bi))))
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(cy)
	aN = 8
	aO = s + aN
	aP = t + aN
	bj = bb - aN
	if bj != 0 {
		s = aO
		bb = bj
		t = aP
		goto aj
	}
	cz = base.B2i32(ar == 0)
	if ar == 0 {
		j = ar
		k = aO
		l = cz
		g = i
		n = aP
		o = aM
		p = f
		q = D
		goto a
	}
	bk = aO
	bl = aP
	bm = aM
	goto ah
w:
	m.StepsLeft = c - 1
	cE = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, as, e, b)
	a = m.M
	c = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		u = b
		v = ab
		w = O
		x = as
		y = e
		z = d
		A = J
		B = ac
		C = 2
		goto b
	}
	P = cE
	goto x
y:
	cH = base.B2i32(ab&6 == 0)
	if ab&6 == 0 {
		j = b
		k = cH
		l = O
		g = P
		n = e
		o = d
		p = J
		q = ac
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cJ = *(*int32)(unsafe.Add(a, uint32(J)))
	Q = P + e
	at = cJ
	K = cI
	goto z
A:
	m.StepsLeft = c - 1
	cL = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, K, Q, b)
	a = m.M
	c = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		u = b
		v = Q
		w = O
		x = P
		y = at
		z = d
		A = J
		B = K
		C = 3
		goto b
	}
	ad = cL
	goto B
C:
	bs = P + ad
	bt = *(*int32)(unsafe.Add(a, uint32(O)))
	cO = base.B2i32(uint32(bt&7) < 3)
	if uint32(bt&7) < 3 {
		j = b
		k = Q
		l = cO
		g = bs
		n = ad
		o = d
		p = J
		q = K
		goto a
	}
	bu = b + 28
	cP = *(*int32)(unsafe.Add(a, uint32(bu)))
	cQ = *(*int32)(unsafe.Add(a, uint32(d+16)))
	R = Q + ad
	au = cQ
	av = bs
	S = bu
	aw = cP
	goto D
E:
	m.StepsLeft = c - 1
	cS = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, au, R, b)
	a = m.M
	c = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		u = b
		v = R
		w = au
		x = av
		y = S
		z = d
		A = aw
		B = K
		C = 4
		goto b
	}
	ae = cS
	goto F
G:
	bv = ae + av
	bw = 4
	aW = d + bw
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if cV&bw == 0 {
		j = b
		k = R
		l = ae
		g = bv
		n = S
		o = d
		p = aW
		q = K
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d+20)))
	cX = *(*int32)(unsafe.Add(a, uint32(S)))
	T = R + ae
	ax = cX
	ay = bv
	af = aW
	L = cW
	goto H
I:
	m.StepsLeft = c - 1
	cZ = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, L, T, b)
	a = m.M
	c = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		u = b
		v = T
		w = ax
		x = ay
		y = S
		z = d
		A = af
		B = L
		C = 5
		goto b
	}
	ag = cZ
	goto J
K:
	bx = ay + ag
	by = *(*int32)(unsafe.Add(a, uint32(af)))
	c2 = base.B2i32(uint32(by&7) < 5)
	if uint32(by&7) < 5 {
		j = b
		k = T
		l = c2
		g = bx
		n = ag
		o = d
		p = af
		q = L
		goto a
	}
	bz = b + 28
	c3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	c4 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	U = T + ag
	az = c4
	aA = bx
	V = bz
	aB = c3
	goto L
M:
	m.StepsLeft = c - 1
	c6 = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, az, U, b)
	a = m.M
	c = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		u = b
		v = U
		w = az
		x = aA
		y = V
		z = d
		A = aB
		B = L
		C = 6
		goto b
	}
	ah = c6
	goto N
O:
	bA = ah + aA
	aX = d + 4
	c9 = *(*int32)(unsafe.Add(a, uint32(aX)))
	bB = 6
	if c9&bB != bB {
		j = b
		k = U
		l = ah
		g = bA
		n = V
		o = d
		p = aX
		q = L
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(d+28)))
	db = *(*int32)(unsafe.Add(a, uint32(V)))
	W = U + ah
	aC = db
	aD = bA
	X = aX
	Y = da
	goto P
Q:
	m.StepsLeft = c - 1
	dd = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, Y, W, b)
	a = m.M
	c = m.StepsLeft
	de = m.G1
	if de == 1 {
		u = b
		v = W
		w = aC
		x = aD
		y = V
		z = d
		A = X
		B = Y
		C = 7
		goto b
	}
	ai = dd
	goto R
S:
	bC = aD + ai
	bD = *(*int32)(unsafe.Add(a, uint32(X)))
	aE = 7
	dg = base.B2i32(bD&aE != aE)
	if bD&aE != aE {
		j = b
		k = W
		l = dg
		g = bC
		n = ai
		o = d
		p = X
		q = Y
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b+28)))
	di = *(*int32)(unsafe.Add(a, uint32(d+32)))
	aF = W + ai
	aG = di
	aH = bC
	aI = dh
	goto T
U:
	m.StepsLeft = c - 1
	dk = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, aG, aF, b)
	a = m.M
	c = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		u = b
		v = aF
		w = aG
		x = aH
		y = aI
		z = d
		A = X
		B = Y
		C = 8
		goto b
	}
	aY = dk
	goto V
W:
	bE = aH
	goto X
Y:
	m.StepsLeft = c
	return g
aa:
	dp = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	dq = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	a1 = dq
	a2 = dp
	goto ab
ac:
	m.StepsLeft = c - 1
	ds = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, a1, aZ, aj)
	a = m.M
	c = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		u = aj
		v = a1
		w = a2
		x = bH
		y = aZ
		z = a0
		A = bI
		B = bJ
		C = 9
		goto b
	}
	bK = ds
	goto ad
ae:
	m.StepsLeft = c
	return bK
}
