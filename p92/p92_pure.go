package p92

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p82"
	"unsafe"
)

func Fn114(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, dA, dB, dC, dD, dE, x, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, d, y, bX, aE, O, C, g, P, h, i, j, dQ, dR, dS int32
	var dT, dU, dV, dW, e, dX, T, dY, aF, ad, aG, dZ, bY, d0, bZ, d1 int32
	var d2, d3, b0, aH, d4, b1, b2, ae, be, Q, d5, af, b3, bf, bg, bh int32
	var d6, b4, d7, d8, b5, ag, d9, b6, ea, N, eb, b7, bi, c, ec, ed int32
	var ee, D, ef, b8, aI, E, eg, b9, ca, bj, bk, U, eh, cb, aJ, R int32
	var ei, ej, cc, ek, aK, el, em, en, cd, bl, eo, ep, aL, eq, ce, er int32
	var V, es, et, eu, ev, ew, W, ex, ey, ez, eA, eB, eC, S, cf, cg int32
	var ch, aM, bm, eD, eE, eF, eG, eH, eI, eJ, ah, eK, eL, bn, eM, ci int32
	var aN, aO, bo, eN, cj, eO, eP, H, eQ, ck, bp, eR, eS, cl, eT, ai int32
	var eU, eV, eW, cm, cn, aP, co, cp, eX, eY, eZ, cq, bq, e0, e1, e2 int32
	var e3, e4, aQ, aR, aS, aT, e5, e6, e7, e8, e9, fa, X, fb, fc, fd int32
	var cr, fe, aj, ff, aU, fg, I, aV, aW, fh, cs, ct, cu, cv, fi, aX int32
	var f, J, z, F, K, fj, aY, fk, ak, fl, fm, fn, fo, fp, al, fq int32
	var fr, fs, ft, fu, aZ, cw, cx, cy, cz, fv, fw, fx, fy, fz, fA, fB int32
	var a0, fC, fD, cA, cB, cC, br, fE, fF, am, an, ao, a1, fG, cD, a2 int32
	var fH, cE, fI, fJ, ap, fK, cF, Y, cG, fL, cH, a3, fM, fN, cI, fO int32
	var Z, fP, bs, fQ, a4, fR, fS, bt, fT, fU, cJ, fV, bu, bv, bw, bx int32
	var fW, fX, fY, fZ, f0, f1, aq, f2, f3, f4, cK, f5, aa, f6, f7, a5 int32
	var G, f8, f9, ga, cL, gb, cM, cN, gc, gd, by, cO, ge, gf, bz, cP int32
	var cQ, a6, a7, gg, gh, gi, bA, ab, ac, gj, bB, bC, gk, gl, gm, cR int32
	var cS, gn, gp, a8, gq, a9, bD, gr, gs, gt, gu, cT, cU, cV, cW, gv int32
	var cX, ba, ar, bb, gw, bE, gx, gy, gz, gA, gB, bF, gC, gD, gE, bG int32
	var L, cY, gF, gG, gH, gI, gJ, gK, gL, bH, gM, gN, bI, cZ, bc, gO int32
	var gP, gQ, c0, gR, gS, bJ, gT, bd, gU, gV, c1, gW, c2, gX, c3, c4 int32
	var gY, gZ, g0, g1, g2, g3, bK, g4, g5, g6, c5, g7, c6, g8, g9, c7 int32
	var as, bL, c8, c9, da, db, dc, dd, de, ha, df, hb, hc, at, hd, dg int32
	var dh, di, dj, dk, dl, dm, dn, do, dp, he, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, hf, hg, hh, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, hi, hj, hk, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, hl, hm int32
	var bW, hn, ho, hp, k, l, n, o, p, q, r, s, t, u, v, w int32
	var hq, hr, hs, ht, hu, hv, A, hw, hx, hy int32
	B = 0
	dA = m.G1
	if dA == 2 {
		goto n
	}
	d = l0
	y = l1
	bX = B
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
	bY = 1
w:
	if bY != 0 {
		goto x
	}
	aH = aG
y:
	d4 = m.G1
	if d4 == 0 {
		goto z
	}
	ae = ad
	be = aH
	Q = O
A:
	d5 = m.G1
	if d5 == 0 {
		goto B
	}
	bg = be
	bh = P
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
	b5 = bg
	ag = bh
G:
	d9 = m.G1
	if d9 == 0 {
		goto H
	}
	bi = ae
	c = b5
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
	aI = bi
	E = C
M:
	eg = m.G1
	if eg == 0 {
		goto N
	}
	bj = aI
	bk = Q
	U = ag
O:
	eh = m.G1
	if eh == 0 {
		goto P
	}
	aJ = bj
	R = bk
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
	cd = aK
U:
	bl = cd
f:
	eo = m.G1
	if eo == 0 {
		goto V
	}
	aL = bl
W:
	eq = m.G1
	if aL != 0 {
		goto X
	}
	ce = 1
Y:
	if ce != 0 {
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
	a5 = aa
	G = aX
ak:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(e == 6) != 0 {
		goto al
	}
	cL = a5
am:
	gb = m.G1
	if gb == 0 {
		goto an
	}
	a6 = cL
	a7 = E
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
	bA = a6
	ab = G
	ac = a7
as:
	gj = m.G1
	if gj == 0 {
		goto at
	}
	bC = bA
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
	a9 = bC
	bD = ab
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
	cT = bD
aC:
	cU = a9
	cV = cT
	cW = ac
aD:
	gv = m.G1
	if gv != 0 {
		goto aE
	}
	cX = 0
aF:
	ba = cX
	ar = cV
	bb = cW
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
	bL = ba
	c8 = ar
	c9 = bb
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
	di = bL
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
	bM = au
	bN = av
	bO = aw
	bP = ax
	bQ = ay
	bR = az
	bS = aA
	bT = aB
	bU = aC
	bV = aD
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
	dq = bM
	dr = bN
	ds = bO
	dt = bP
	du = bQ
	dv = bR
	dw = bS
	dx = bT
	dy = bU
	dz = bV
aW:
	hl = m.G1
	if hl == 0 {
		goto aX
	}
	bW = d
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
	bX = dG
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
	T = bX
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
	bY = dZ
	goto w
x:
	d0 = m.G1
	bZ = 0
	if base.B2i32(d0 == bZ)|base.B2i32(e == bZ) != 0 {
		goto a2
	}
a3:
	d2 = m.G1
	if d2 != 0 {
		goto a4
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)))
	b0 = d3
a5:
	aH = b0
	goto y
a2:
	m.StepsLeft = b - 1
	Fn9598(m, d)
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
	b0 = aG
	goto a5
z:
	if aH&31 != 12 {
		bM = y
		bN = ad
		bO = aH
		bP = O
		bQ = C
		bR = g
		bS = P
		bT = h
		bU = i
		bV = j
		goto aS
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b2 = b1 & -2
	ae = b2
	be = b2
	Q = b1
	goto A
B:
	af = be
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = base.B2i32(af == 25589584)
	if af == 25589584 {
		b5 = af
		ag = b3
		goto G
	}
	bf = *(*int32)(unsafe.Add(a, uint32(af)+52))
	if bf != 0 {
		af = bf
		goto a6
	}
	bg = bf
	bh = b3
	goto C
D:
	m.StepsLeft = b - 1
	Fn5139(m, ae, 25589584)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	d7 = m.G1
	if d7 == b4 {
		k = d
		l = y
		n = ae
		o = bg
		p = Q
		q = C
		r = g
		s = bh
		t = h
		u = i
		v = j
		w = b4
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	b6 = d + 20
	if Q&1 == 0 {
		goto a7
	}
	N = b6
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
	b7 = N + 328
	*(*int32)(unsafe.Add(a, uint32(N)+44)) = b7
	bi = b7
	c = N
	goto I
a7:
	ea = *(*int32)(unsafe.Add(a, uint32(b6)))
	N = ea
	goto a8
J:
	m.StepsLeft = b - 1
	ed = Fn126(m, y)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		k = d
		l = y
		n = bi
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
	b8 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aI = base.B2i32(b8 == 0)
	E = b8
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
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bj = b9
	bk = ca
	U = base.B2i32(b9 != ca)
	goto O
P:
	if U != 0 {
		I = D
		aV = bj
		aW = bk
		goto ac
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+360))
	aJ = base.B2i32(cb == 0)
	R = cb
	goto Q
R:
	if aJ != 0 {
		bl = aJ
		goto f
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	cc = ej & 8
	if cc != 0 {
		bl = cc
		goto f
	}
	ek = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = ek
	goto S
T:
	m.StepsLeft = b - 1
	em = Fn9640(m, R, aK)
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
	cd = em
	goto U
V:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	aL = ep & 8
	goto W
X:
	ce = eq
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
	cf = V
	cg = V
	ch = V
	aM = V
	bm = V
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
	aN = cf
	aO = cg
	bo = ch
bg:
	eN = m.G1
	cj = 0
	if base.B2i32(eN == cj)|base.B2i32(ah == cj) != 0 {
		goto bh
	}
	H = aN
bi:
	eQ = m.G1
	if eQ == 0 {
		goto bj
	}
	bp = aO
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
	cm = 127
	cn = int32(uint32(eW)>>22) & cm
	aP = cn
	co = base.B2i32(cn != cm)
bo:
	if co != 0 {
		goto bp
	}
	cp = 1
bq:
	if cp != 0 {
		goto br
	}
	bq = aP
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
	aj = cr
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
	cf = eC
	cg = ey
	ch = ez
	aM = eA
	bm = eB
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
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = bm
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 24
	cr = 0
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
	bn = eL - 16
	m.G0 = bn
	m.StepsLeft = b - 1
	eM = Fn7656(m, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ci = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = ci
	aN = eM
	aO = ci
	bo = bn
	goto bg
bh:
	m.StepsLeft = b - 1
	eO = Fn5664(m, aO, aN, 8197, 24)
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
	ck = H + 12
	*(*int64)(unsafe.Add(a, uint32(ck))) = 0
	bp = ck
	goto bk
bl:
	m.StepsLeft = b - 1
	eS = Fn9559(m, H, S)
	a = m.M
	b = m.StepsLeft
	cl = 1
	eT = m.G1
	if eT == cl {
		aQ = H
		aR = bp
		aS = aM
		aT = cl
		goto b
	}
	ai = eS
	goto bm
bn:
	aP = bp
	co = bm
	goto bo
bp:
	cp = eU
	goto bq
br:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(ah == 2) != 0 {
		goto bw
	}
	cq = aP
bx:
	bq = cq
	goto bs
bw:
	m.StepsLeft = b - 1
	eY = Fn4623(m, S)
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
	cq = eY
	goto bx
bt:
	m.StepsLeft = b - 1
	Fn4654(m, ai, bq)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		aQ = H
		aR = bq
		aS = ai
		aT = 3
		goto b
	}
	goto bu
bv:
	e3 = *(*int32)(unsafe.Add(a, uint32(S)))
	e4 = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = e3&3145728 | e4&-3145729
	m.G0 = bo + 16
	cr = ai
	goto h
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = aU
	as = aU
	bL = 0
	c8 = R
	c9 = E
	da = g
	db = U
	dc = h
	dd = i
	de = j
	goto aK
ad:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ct = aW - cs
	cu = aW - aV
	cv = *(*int32)(unsafe.Add(a, uint32(c)+360))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+1)))
	aX = cv
	f = cu
	J = base.B2i32(fi&8 == 0)
	z = ct - cu
	F = ct
	K = cs
	goto ae
af:
	if J != 0 {
		bA = aV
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
	cw = ak
	cx = ak
	cy = ak
	cz = ak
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
	am = cw
	an = cx
	ao = cy
	a1 = cz
bD:
	fG = m.G1
	if fG == 0 {
		goto bE
	}
	a2 = aZ
bF:
	fH = m.G1
	cE = 0
	if base.B2i32(fH == cE)|base.B2i32(a0 == cE) != 0 {
		goto bG
	}
	ap = am
bH:
	fK = m.G1
	if fK == 0 {
		goto bI
	}
	Y = a2
	cG = ap
bJ:
	fL = m.G1
	if fL == 0 {
		goto bK
	}
	a3 = cG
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
	bs = an
bP:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(a0 == 2) != 0 {
		goto bQ
	}
	bt = Y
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
	cw = fu
	cx = fr
	cy = fs
	cz = ft
	goto bz
e:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = bx
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bu
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bw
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
	cA = fD - 16
	m.G0 = cA
	cB = aZ + 17
	cC = 24
	if uint32(cC) < uint32(cB) {
		goto bW
	}
	br = cC
bX:
	m.StepsLeft = b - 1
	fE = Fn5818(m, br)
	a = m.M
	b = m.StepsLeft
	fF = *(*int32)(unsafe.Add(a, _consts[1]))
	am = base.B2i32(fE == 0)
	an = br
	ao = cA
	a1 = fF
	goto bD
bW:
	br = cB
	goto bX
bE:
	if am != 0 {
		Y = aZ
		cG = am
		goto bJ
	}
	m.StepsLeft = b - 1
	cD = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = cD
	a2 = cD
	goto bF
bG:
	m.StepsLeft = b - 1
	fI = Fn5664(m, a2, a1, 5, an)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		bu = a2
		bv = am
		bw = an
		bx = 0
		goto e
	}
	ap = fI
	goto bH
bI:
	cF = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+16))) = uint8(cF)
	*(*int32)(unsafe.Add(a, uint32(ap+12))) = cF
	cJ = ap
	goto bU
bK:
	m.StepsLeft = b - 1
	cH = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = cH
	a3 = cH
	goto bL
bM:
	m.StepsLeft = b - 1
	fN = Fn5664(m, a3, a1, 8197, 24)
	a = m.M
	b = m.StepsLeft
	cI = 1
	fO = m.G1
	if fO == cI {
		bu = Y
		bv = a3
		bw = an
		bx = cI
		goto e
	}
	Z = fN
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(Z+20))) = Y
	*(*int64)(unsafe.Add(a, uint32(Z+12))) = 0
	bs = Z + 16
	goto bP
bQ:
	a4 = 1
	m.StepsLeft = b - 1
	fR = Fn5866(m, a4, Y, a4, a4)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == a4 {
		bu = Y
		bv = Z
		bw = bs
		bx = 2
		goto e
	}
	bt = fR
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	fU = 0
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(fU)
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
	f7 = *(*int32)(unsafe.Add(a, _consts[2]))
	a5 = f7
	G = aa
	goto ak
al:
	m.StepsLeft = b - 1
	f9 = Fn4656(m, G, a5)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		k = d
		l = I
		n = a5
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
	by = cN
bZ:
	cO = G + 16
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if ge&32 != 0 {
		goto b0
	}
	bz = cO
b1:
	if f != 0 {
		goto b2
	}
	cQ = by
b3:
	a6 = cQ
	a7 = bz
	goto ao
bY:
	gd = *(*int32)(unsafe.Add(a, uint32(cN)))
	by = gd
	goto bZ
b0:
	gf = *(*int32)(unsafe.Add(a, uint32(cO)))
	bz = gf
	goto b1
b2:
	cP = by + z
	base.MemoryCopy(m, bz, cP, f)
	cQ = cP
	goto b3
ap:
	m.StepsLeft = b - 1
	Fn9595(m, G, f)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		k = d
		l = I
		n = a6
		o = c
		p = G
		q = a7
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
	cU = a6
	cV = G
	cW = a7
	goto aD
at:
	bB = bA - K
	if uint32(F) < 512 {
		ba = bB
		ar = ab
		bb = ac
		goto g
	}
	if uint32(z) <= uint32(int32(uint32(F)>>1)) {
		ba = bB
		ar = ab
		bb = ac
		goto g
	}
	bC = bB
	goto au
av:
	m.StepsLeft = b - 1
	Fn9598(m, ab)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		k = d
		l = I
		n = bC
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
	a8 = cS
b5:
	if f != 0 {
		goto b6
	}
b7:
	gq = *(*int32)(unsafe.Add(a, uint32(c)+360))
	a9 = gq
	bD = a8
	goto ay
b4:
	gp = *(*int32)(unsafe.Add(a, uint32(cS)))
	a8 = gp
	goto b5
b6:
	base.MemoryCopy(m, a8, a8+z, f)
	goto b7
az:
	m.StepsLeft = b - 1
	Fn9595(m, a9, f)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		k = d
		l = I
		n = a9
		o = c
		p = bD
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
	bE = 0
	gx = m.G1
	if gx == 2 {
		goto b8
	}
	bG = ar
	L = I
	cY = bE
b9:
	gF = m.G1
	if gF == 2 {
		goto ca
	}
	bH = bE
cb:
	gM = m.G1
	if gM == 0 {
		goto cc
	}
	cZ = bE
	bc = cY
cd:
	gO = m.G1
	if gO == 0 {
		goto ce
	}
cf:
	gQ = m.G1
	c0 = 0
	if base.B2i32(gQ == c0)|base.B2i32(bH == c0) != 0 {
		goto cg
	}
	bJ = L
ch:
	gT = m.G1
	if gT == 0 {
		goto ci
	}
cj:
	bd = bJ
ck:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(bH == 1) != 0 {
		goto cl
	}
	c2 = bd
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
		n = ba
		o = c
		p = ar
		q = bb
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
	bF = *(*int32)(unsafe.Add(a, uint32(gB)))
	gC = *(*int32)(unsafe.Add(a, uint32(bF)))
	gD = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	bG = gC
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
	bK = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bG
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = bc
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
	bH = gL
	goto cb
cc:
	gN = m.G0
	bI = gN - 16
	m.G0 = bI
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = L
	cZ = base.B2i32(L == 0)
	bc = bI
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
		bd = L
		goto ck
	}
m:
	goto cf
cg:
	m.StepsLeft = b - 1
	gR = Fn7699(m, L, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		c3 = L
		c4 = 0
		goto l
	}
	bJ = gR
	goto ch
ci:
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = bJ
	goto cj
cl:
	m.StepsLeft = b - 1
	gV = Fn9688(m, bG, bd)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	gW = m.G1
	if gW == c1 {
		c3 = bd
		c4 = c1
		goto l
	}
	c2 = gV
	goto cm
cn:
	m.G0 = bc + 16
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
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bL + at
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
	Fn5243(m, d)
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
	Fn5140(m, d, 25217607)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		k = d
		l = bM
		n = bN
		o = bO
		p = bP
		q = bQ
		r = bR
		s = bS
		t = bT
		u = bU
		v = bV
		w = 12
		goto a
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	hm = *(*int32)(unsafe.Add(a, _consts[3]))
	bW = hm
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn5099(m, bW, 25168946, 0)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		k = bW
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
func Fn841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bT = Fn1788(m, b)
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
	b7 = Fn1788(m, b)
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
	cr = Fn1788(m, b)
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
	cB = Fn1788(m, b)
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
	cL = Fn1788(m, b)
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
func Fn1098(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var H, bk, bl, bm, bn, bo, j, bp, bq, br, bs, bt, bu, b, c, t int32
	var as, at, au, bv, bw, bx, by, bz, bA, bB, k, bC, bD, I, av, bE int32
	var u, l, e, bF, aw, bG, ax, bH, bI, J, bJ, bK, ay, az, bL, aA int32
	var S, bM, aB, aC, n, aD, bN, T, bO, U, bP, aE, V, o, bQ, bR int32
	var aF, bS, K, bT, aG, W, aH, aI, bU, aJ, g, aK, bV, X, aL, Y int32
	var v, bW, Z, bX, bY, aa, bZ, aM, b0, L, ab, ac, aN, b1, ad, aO int32
	var ae, aP, af, b2, b3, w, b4, b5, aQ, b6, b7, ag, b8, ah, aR, b9 int32
	var ca, ai, p, x, cb, aj, cc, cd, aS, N, y, h, ce, cf, cg, ak int32
	var ch, ci, O, cj, aT, ck, cl, cm, aU, cn, co, q, cp, aV, aW, cq int32
	var P, Q, al, aX, cr, am, aY, an, aZ, ao, cs, ct, z, cu, cv, a0 int32
	var cw, cx, ap, cy, aq, a1, a2, a3, ar, cz, cA, cB, cC, a4, a5, cD int32
	var cE, A, a6, cF, a7, a8, cG, cH, a9, ba, cI, cJ, bb, cK, R, cL int32
	var bc, bd, B, C, be, bf, bg, bh, cM, bi, f, cN, D, E, F, G int32
	var cO, cP, cQ, cR, cS, cT, r, cU, cV, cW int32
	var i, cX, cY, cZ, c0, bj, c1, s, c2, c3 int64
	H = 0
	bk = m.G1
	if bk == 2 {
		goto g
	}
	b = l0
	c = l1
	t = l2
	as = H
	at = H
	au = H
h:
	bv = m.G1
	if bv == 2 {
		goto i
	}
	k = H
j:
	bC = m.G1
	if bC == 0 {
		goto k
	}
	u = as
	l = at
	e = au
l:
	bF = m.G1
	if u != 0 {
		goto m
	}
	aw = 1
n:
	if aw != 0 {
		goto o
	}
	az = u
p:
	bL = m.G1
	if bL == 0 {
		goto q
	}
	S = az
r:
	bM = m.G1
	if t != 0 {
		goto s
	}
	aB = 1
t:
	if aB != 0 {
		goto u
	}
	aJ = t
	g = S
	aK = l
v:
	bV = m.G1
	if bV == 0 {
		goto w
	}
	Y = aJ
	v = aK
x:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
	aa = Y
z:
	bZ = m.G1
	if bZ == 0 {
		goto A
	}
	ai = aa
	p = g
	x = v
d:
	cb = m.G1
	if cb != 0 {
		goto B
	}
	aj = base.B2i32(x == 2)
C:
	cc = m.G1
	if cc == 0 {
		goto D
	}
	N = aj
	y = p
	h = x
E:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
	ak = N
G:
	ch = m.G1
	if ch == 0 {
		goto H
	}
	O = ak
I:
	cj = m.G1
	if O != 0 {
		goto J
	}
	aT = 1
K:
	if aT != 0 {
		goto L
	}
M:
	co = m.G1
	if co == 0 {
		goto N
	}
	A = y
	a6 = h
O:
	cF = m.G1
	if cF == 0 {
		goto P
	}
	bb = a6
Q:
	cK = m.G1
	if cK == 0 {
		goto R
	}
S:
	R = bb
c:
	cL = m.G1
	if cL == 0 {
		goto T
	}
	bg = R
U:
	bh = bg
V:
	cM = m.G1
	if cM != 0 {
		goto W
	}
	bi = 0
X:
	f = bi
a:
	cN = m.G1
	if cN == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 24
	bo = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	bq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	br = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b = bp
	c = bu
	t = bq
	as = br
	at = bs
	au = bt
	goto h
b:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = G
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = e
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 24
	m.StepsLeft = d
	return 0
i:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	k = bB
	goto j
k:
	bD = m.G0
	I = bD + -64
	m.G0 = I
	av = 0
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = av
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(b)+156))
	u = bE
	l = av
	e = I
	goto l
m:
	aw = bF
	goto n
o:
	bG = m.G1
	ax = 0
	if base.B2i32(bG == ax)|base.B2i32(k == ax) != 0 {
		goto Z
	}
	J = u
aa:
	bJ = m.G1
	if bJ == 0 {
		goto ab
	}
	ay = J
ac:
	az = ay
	goto p
Z:
	m.StepsLeft = d - 1
	bH = Fn1464(m, b)
	a = m.M
	d = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		D = t
		E = u
		F = l
		G = 0
		goto b
	}
	J = bH
	goto aa
ab:
	bK = base.B2i32(J == 0)
	if J == 0 {
		f = l
		goto a
	}
	ay = bK
	goto ac
q:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aA == 0 {
		f = l
		goto a
	}
	S = aA
	goto r
s:
	aB = bM
	goto t
u:
	aC = t
	n = S
	aD = l
ad:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bN = m.G1
	if bN == 0 {
		goto ae
	}
	V = aC
	o = aD
af:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(k == 1) != 0 {
		goto ag
	}
	K = V
ah:
	bT = m.G1
	if bT == 0 {
		goto ai
	}
	aH = K
	aI = n
aj:
	bU = m.G1
	if bU == 0 {
		f = o
		goto a
	}
	aJ = aH
	g = aI
	aK = o
	goto v
ae:
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	bO = base.B2i32(T != 6)
	if T != 6 {
		ai = bO
		p = n
		x = T
		goto d
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n + 40
	bP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aE = bP + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aE
	V = aE
	o = U
	goto af
ag:
	m.StepsLeft = d - 1
	bR = Fn1464(m, b)
	a = m.M
	d = m.StepsLeft
	aF = 1
	bS = m.G1
	if bS == aF {
		D = V
		E = n
		F = o
		G = aF
		goto b
	}
	K = bR
	goto ah
ai:
	aG = base.B2i32(K == 0)
	if K == 0 {
		f = o
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if W != 0 {
		aC = aG
		n = W
		aD = o
		goto ad
	}
	aH = aG
	aI = W
	goto aj
w:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	aL = base.B2i32(uint32(X-2) < 4)
	if uint32(X-2) < 4 {
		ai = aL
		p = g
		x = X
		goto d
	}
	Y = aL
	v = 0
	goto x
y:
	Z = 0
	m.StepsLeft = d - 1
	bX = Fn1105(m, b, Z, Z, Z)
	a = m.M
	d = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		D = Y
		E = g
		F = v
		G = 2
		goto b
	}
	aa = bX
	goto z
A:
	if aa == 0 {
		f = v
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+200))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if aM == b0 {
		goto ak
	}
	ah = aM
al:
	aR = 4
	*(*int32)(unsafe.Add(a, uint32(ah))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ah + aR
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 5
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = i
	cX = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cX
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b9
	cY = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = cY
	ca = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ca
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = i
	f = 1
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	f = v
	goto a
ak:
	L = b + 192
	ab = b + 200
	ac = b + 196
	aN = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	aO = b1 - ad
	if 1073741822 < aO {
		ag = aN
		goto e
	}
	ae = 1
	aP = aO << (uint(ae) % 32)
	if uint32(aP) <= uint32(ae) {
		goto an
	}
	af = aP
ao:
	if ad != 0 {
		goto ap
	}
	m.StepsLeft = d - 1
	b3 = Fn12767(m, af)
	a = m.M
	d = m.StepsLeft
	w = b3
aq:
	if w == 0 {
		ag = aN
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	b5 = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = w + (b4 - b5)
	aQ = 1
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	b7 = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = w + (b6-b7)<<(uint(aQ)%32)
	*(*int32)(unsafe.Add(a, uint32(L))) = w
	ag = aQ
e:
	if ag == 0 {
		goto am
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	ah = b8
	goto al
an:
	af = ae
	goto ao
ap:
	m.StepsLeft = d - 1
	b2 = Fn12773(m, ad, af)
	a = m.M
	d = m.StepsLeft
	w = b2
	goto aq
B:
	aj = ai
	goto C
D:
	if aj != 0 {
		A = p
		a6 = x
		goto O
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cZ
	cd = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cd
	aS = e + 32
	N = e + 44
	y = aS
	h = aS | 4
	goto E
F:
	m.StepsLeft = d - 1
	cf = Fn1105(m, b, N, y, h)
	a = m.M
	d = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		D = N
		E = y
		F = h
		G = 3
		goto b
	}
	ak = cf
	goto G
H:
	if ak == 0 {
		bh = h
		goto V
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+156))
	O = ci
	goto I
J:
	aT = cj
	goto K
L:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(k == 4) != 0 {
		goto ar
	}
	aU = O
as:
	cn = m.G1
	if aU|cn == 0 {
		R = h
		goto c
	}
	goto M
ar:
	m.StepsLeft = d - 1
	cl = Fn1464(m, b)
	a = m.M
	d = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		D = O
		E = y
		F = h
		G = 4
		goto b
	}
	aU = cl
	goto as
N:
	q = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if q == 0 {
		R = h
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(q)))
	if cp != 5 {
		goto at
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+200))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if aW == cq {
		goto au
	}
	aq = aW
av:
	a1 = 4
	*(*int32)(unsafe.Add(a, uint32(aq))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aq + a1
	a2 = 3
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+36))
	bj = *(*int64)(unsafe.Add(a, uint32(q)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ar
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	c1 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = c1
	cz = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cz
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bj
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a3
	cA = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cA
	*(*int64)(unsafe.Add(a, uint32(e))) = bj
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a3
	cB = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar
	cC = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ar
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a4 + 40
	a5 = 1
	cD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cD + a5
	cE = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = base.B2i32(cE == 2)
	f = a5
	goto a
at:
	aV = *(*int32)(unsafe.Add(a, uint32(q)+24))
	c0 = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25331788
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aV
	R = aV
	goto c
au:
	P = b + 192
	Q = b + 200
	al = b + 196
	aX = 0
	cr = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	aY = cr - am
	if 1073741822 < aY {
		ap = aX
		goto f
	}
	an = 1
	aZ = aY << (uint(an) % 32)
	if uint32(aZ) <= uint32(an) {
		goto aw
	}
	ao = aZ
ax:
	if am != 0 {
		goto ay
	}
	m.StepsLeft = d - 1
	ct = Fn12767(m, ao)
	a = m.M
	d = m.StepsLeft
	z = ct
az:
	if z == 0 {
		ap = aX
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(Q)))
	cv = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = z + (cu - cv)
	a0 = 1
	cw = *(*int32)(unsafe.Add(a, uint32(al)))
	cx = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(al))) = z + (cw-cx)<<(uint(a0)%32)
	*(*int32)(unsafe.Add(a, uint32(P))) = z
	ap = a0
f:
	if ap == 0 {
		bb = Q
		goto Q
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Q)))
	aq = cy
	goto av
aw:
	ao = an
	goto ax
ay:
	m.StepsLeft = d - 1
	cs = Fn12773(m, am, ao)
	a = m.M
	d = m.StepsLeft
	z = cs
	goto az
P:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 23
	a7 = 2
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a8
	s = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = s
	cG = *(*int32)(unsafe.Add(a, uint32(A)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cG
	c2 = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = c2
	cH = *(*int32)(unsafe.Add(a, uint32(A)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cH
	c3 = *(*int64)(unsafe.Add(a, uint32(A)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a9 + 40
	ba = 1
	cI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cI + ba
	cJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = base.B2i32(cJ == a7)
	f = ba
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto S
T:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if bc != 0 {
		goto aA
	}
aB:
	bd = *(*int32)(unsafe.Add(a, uint32(e)+36))
	B = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if bd != B {
		goto aC
	}
aD:
	if B != 0 {
		goto aE
	}
aF:
	bg = B
	goto U
aA:
	m.StepsLeft = d - 1
	Fn12770(m, bc)
	a = m.M
	d = m.StepsLeft
	goto aB
aC:
	C = bd - 8
aG:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if be != 0 {
		goto aH
	}
aI:
	bf = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if bf != 0 {
		goto aJ
	}
aK:
	if C != B {
		C = C - 8
		goto aG
	}
	goto aD
aH:
	m.StepsLeft = d - 1
	Fn12770(m, be)
	a = m.M
	d = m.StepsLeft
	goto aI
aJ:
	m.StepsLeft = d - 1
	Fn12770(m, bf)
	a = m.M
	d = m.StepsLeft
	goto aK
aE:
	m.StepsLeft = d - 1
	Fn12770(m, B)
	a = m.M
	d = m.StepsLeft
	goto aF
W:
	bi = bh
	goto X
Y:
	m.G0 = e - -64
	m.StepsLeft = d
	return f
}
func Fn1238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bK, bL, bM, bN, bO, y, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var c, e, j, H, n, aL, aM, I, aN, bY, bZ, b0, b1, b2, b3, b4 int32
	var p, b5, aO, aP, b6, J, o, K, b7, aQ, b8, b9, aR, ca, cb, U int32
	var cc, ap, aS, L, cd, ce, aT, aU, N, E, C, cf, cg, V, ch, ci int32
	var cj, g, ck, cl, aV, aq, cm, W, cn, co, cp, cq, cr, X, cs, ct int32
	var cu, cv, O, aW, aX, aY, cw, cx, cy, cz, cA, cB, cC, ar, cD, as int32
	var cE, cF, cG, Y, at, au, cH, aZ, cI, cJ, av, cK, cL, Z, cM, a0 int32
	var cN, a1, cO, a2, cP, a3, a4, a5, cQ, cR, cS, cT, cU, cV, aa, cW int32
	var cX, cY, a6, cZ, q, c0, c1, c2, ab, c3, a7, c4, c5, d, c6, a8 int32
	var a9, c7, ba, c8, bb, aw, ac, P, c9, bc, da, db, dc, dd, de, bd int32
	var df, dg, ad, be, dh, ax, di, dj, dk, dl, dm, dn, do, dp, bf, dq int32
	var dr, ay, ds, bg, dt, du, az, dv, dw, dx, dy, dz, dA, bh, dB, dC int32
	var dD, bi, dE, aA, dF, ae, af, dG, Q, dH, dI, dJ, dK, dL, ag, dM int32
	var dN, dO, dP, R, bj, bk, bl, dQ, dR, dS, dT, dU, dV, dW, bm, dX int32
	var dY, aB, aC, bn, z, aD, ah, bo, dZ, d0, aE, d1, bp, d2, d3, d4 int32
	var d5, bq, br, d6, d7, d8, d9, ea, eb, ec, ai, ed, ee, ef, bs, eg int32
	var bt, eh, bu, ei, bv, ej, f, A, h, S, F, D, ek, aj, el, aF int32
	var em, ak, bw, en, aG, aH, eo, ep, al, aI, eq, er, es, k, et, bx int32
	var eu, ev, am, T, ew, ex, an, ey, ez, eA, i, eB, by, bz, bA, bB int32
	var eC, eD, aJ, aK, bC, eE, bD, eF, eG, l, eH, eI, bE, ao, eJ, r int32
	var s, t, u, v, w, x, eK, eL, eM, eN, eO, eP, B, eQ, eR, eS int32
	var bF, eT, eU, bG, eV, eW, bH, eX, eY, bI, eZ, e0, bJ, e1, e2 int64
	_ = d2
	G = 0
	bK = m.G1
	if bK == 2 {
		goto j
	}
	c = l0
	e = l1
	j = l2
	H = l3
	n = l4
	aL = G
	aM = G
	I = G
	aN = G
k:
	bY = m.G1
	if bY == 2 {
		goto l
	}
	p = G
m:
	b5 = m.G1
	if b5 == 0 {
		goto n
	}
	J = aL
	o = aM
	K = aN
o:
	b7 = m.G1
	aQ = 0
	if base.B2i32(b7 == aQ)|base.B2i32(p == aQ) != 0 {
		goto p
	}
q:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(p == 1) != 0 {
		goto r
	}
s:
	cb = m.G1
	if cb != 0 {
		goto t
	}
	U = base.B2i32(e == 0)
u:
	cc = m.G1
	if cc == 0 {
		goto v
	}
	N = U
	E = J
	C = I
w:
	cf = m.G1
	if cf == 0 {
		goto x
	}
	V = N
y:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(p == 2) != 0 {
		goto z
	}
	g = V
A:
	ck = m.G1
	if ck == 0 {
		goto B
	}
	aq = g
C:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(p == 3) != 0 {
		goto D
	}
	q = E
E:
	c0 = m.G1
	if c0 == 0 {
		goto F
	}
	ab = aq
G:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(p == 4) != 0 {
		goto H
	}
	d = ab
I:
	c6 = m.G1
	if c6 == 0 {
		goto J
	}
	aw = e
	ac = j
	P = C
K:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(p == 5) != 0 {
		goto L
	}
	aA = c
M:
	dF = m.G1
	if dF == 0 {
		goto N
	}
	ae = aA
	af = aw
O:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(p == 6) != 0 {
		goto P
	}
	bt = ae
Q:
	eh = m.G1
	if eh == 0 {
		goto R
	}
	f = bt
	A = af
	h = ac
	S = d
	F = q
	D = P
b:
	ek = m.G1
	if ek != 0 {
		goto S
	}
	aj = base.B2i32(h == 0)
T:
	el = m.G1
	if el == 0 {
		goto U
	}
	al = aj
	aI = F
V:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(p == 7) != 0 {
		goto W
	}
	k = al
X:
	et = m.G1
	if et == 0 {
		goto Y
	}
	am = k
	T = aI
c:
	ew = m.G1
	if ew == 0 {
		goto Z
	}
	an = am
aa:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(p == 8) != 0 {
		goto ab
	}
	i = T
ac:
	eB = m.G1
	if eB == 0 {
		goto ad
	}
	aJ = h
	aK = an
	bC = D
ae:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(p == 9) != 0 {
		goto af
	}
	l = aK
ag:
	eH = m.G1
	if eH == 0 {
		goto ah
	}
ai:
	ao = l
d:
	eJ = m.G1
	if eJ == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 36
	bO = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(y)))
	bQ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(y)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(y)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(y)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(y)+32))
	bX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = bP
	e = bX
	j = bQ
	H = bR
	n = bS
	aL = bT
	aM = bU
	I = bV
	aN = bW
	goto k
a:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = x
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(B))) = r
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = K
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 36
	m.StepsLeft = b
	return 0
l:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	p = b4
	goto m
n:
	aO = m.G0
	aP = aO - 32
	m.G0 = aP
	b6 = *(*int32)(unsafe.Add(a, uint32(H)))
	J = aO
	o = aP
	K = b6
	goto o
p:
	m.StepsLeft = b - 1
	Fn1202(m, c, e)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		r = c
		s = e
		t = j
		u = H
		v = J
		w = I
		x = 0
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn1202(m, c, j)
	a = m.M
	b = m.StepsLeft
	aR = 1
	ca = m.G1
	if ca == aR {
		r = c
		s = e
		t = j
		u = H
		v = J
		w = I
		x = aR
		goto a
	}
	goto s
t:
	U = H
	goto u
v:
	if U != 0 {
		f = c
		A = e
		h = j
		S = U
		F = J
		D = I
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = base.B2i32(ap&32512 != 17920)
	if ap&32512 != 17920 {
		goto ak
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cd = base.B2i32(L == 0)
	if L == 0 {
		f = c
		A = e
		h = j
		S = cd
		F = L
		D = aS
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	aT = L
	aU = ce
al:
	N = int32(uint32(aU)>>8)&127 - 68
	E = aT
	C = aS
	goto w
ak:
	aT = e
	aU = ap
	goto al
x:
	switch N {
	case 0:
		aq = N
		goto C
	case 1:
	default:
		f = c
		A = e
		h = j
		S = N
		F = E
		D = C
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+204))
	V = cg
	goto y
z:
	m.StepsLeft = b - 1
	ci = Fn7443(m, V, 57, 36, 4)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		r = c
		s = e
		t = j
		u = V
		v = E
		w = C
		x = 2
		goto a
	}
	g = ci
	goto A
B:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = bF
	*(*int64)(unsafe.Add(a, uint32(g+12))) = bF
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 14592
	eT = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = eU
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = e
	cl = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = cl&32767 | K<<15
	aV = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = aV + 1
	ao = g
	goto d
D:
	W = 0
	cn = m.G1
	if cn == 2 {
		goto am
	}
	O = E
	aW = W
	aX = W
	aY = W
an:
	cw = m.G1
	if cw == 2 {
		goto ao
	}
	ar = W
ap:
	cD = m.G1
	if cD == 0 {
		goto aq
	}
	Y = aW
	at = aX
	au = aY
ar:
	cH = m.G1
	aZ = 0
	if base.B2i32(cH == aZ)|base.B2i32(ar == aZ) != 0 {
		goto as
	}
	av = Y
at:
	cK = m.G1
	if cK == 0 {
		goto au
	}
	Z = O
av:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(ar == 1) != 0 {
		goto aw
	}
	a2 = Z
ax:
	cP = m.G1
	if cP == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cZ = m.G1
	if cZ == 1 {
		r = c
		s = e
		t = j
		u = aq
		v = E
		w = C
		x = 3
		goto a
	}
	q = a6
	goto E
am:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 16
	cr = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(X)))
	ct = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(X)+4))
	O = cs
	aW = cv
	aX = ct
	aY = cu
	goto an
f:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = a5
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = a3
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = au
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 16
	a6 = 0
	goto e
ao:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	ar = cC
	goto ap
aq:
	as = *(*int32)(unsafe.Add(a, uint32(O+24)))
	cE = *(*int32)(unsafe.Add(a, uint32(as+12)))
	cF = *(*int32)(unsafe.Add(a, uint32(as+8)))
	cG = *(*int32)(unsafe.Add(a, uint32(as+4)))
	Y = cG
	at = cE
	au = cF
	goto ar
as:
	m.StepsLeft = b - 1
	cI = Fn9579(m, at, au, Y)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		a3 = O
		a4 = Y
		a5 = 0
		goto f
	}
	av = cI
	goto at
au:
	cL = *(*int32)(unsafe.Add(a, uint32(O+28)))
	Z = cL
	goto av
aw:
	a0 = 0
	m.StepsLeft = b - 1
	cN = Fn8847(m, av, Z, a0, a0)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cO = m.G1
	if cO == a1 {
		a3 = Z
		a4 = av
		a5 = a1
		goto f
	}
	a2 = cN
	goto ax
ay:
	a6 = a2
	goto e
F:
	c1 = base.B2i32(q == 2)
	if q == 2 {
		f = c
		A = e
		h = j
		S = c1
		F = q
		D = C
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+204))
	ab = c2
	goto G
H:
	a7 = 4
	m.StepsLeft = b - 1
	c4 = Fn7443(m, ab, 57, 36, a7)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		r = c
		s = e
		t = j
		u = ab
		v = q
		w = C
		x = a7
		goto a
	}
	d = c4
	goto I
J:
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = bG
	*(*int64)(unsafe.Add(a, uint32(d+12))) = bG
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 14592
	eV = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = eW
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a8
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = a9 + 1
	c7 = *(*int32)(unsafe.Add(a, uint32(n)))
	ba = c7 << 15
	c8 = *(*int32)(unsafe.Add(a, uint32(d)))
	bb = ba | c8&32767
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	aw = bb
	ac = ba
	P = a8
	goto K
L:
	bc = 0
	da = m.G1
	if da == 2 {
		goto az
	}
	ad = q
	be = bc
aA:
	dh = m.G1
	if dh != 0 {
		goto aB
	}
	ax = 0
aC:
	di = m.G1
	dj = m.G1
	if dj == 2 {
		goto aD
	}
	bf = bc
aE:
	if base.B2i32(di == 0)|base.B2i32(bf == 0) != 0 {
		goto aF
	}
	ay = ad
aG:
	ds = m.G1
	if ds == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dE = m.G1
	if dE == 1 {
		r = c
		s = aw
		t = ac
		u = d
		v = q
		w = P
		x = 5
		goto a
	}
	aA = bi
	goto M
aI:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = ax
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 8
	bi = 0
	goto g
az:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 8
	de = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(bd)))
	dg = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	ad = df
	be = dg
	goto aA
aB:
	ax = be
	goto aC
aD:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	bf = dp
	goto aE
aF:
	m.StepsLeft = b - 1
	dq = Fn4623(m, ad)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto aI
	}
	ay = dq
	goto aG
aH:
	if ay < 0 {
		az = ax
		goto h
	}
	bg = ay & 16777215
	dt = *(*int32)(unsafe.Add(a, _consts[4]))
	if dt <= bg {
		az = 0
		goto h
	}
	du = *(*int32)(unsafe.Add(a, uint32(bg<<4)+uint32(_consts[5])))
	az = du
h:
	bi = az
	goto g
N:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 826
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aA
	ae = q + 20
	af = o + 8
	goto O
P:
	Q = 0
	dH = m.G1
	if dH == 2 {
		goto aJ
	}
	R = ae
	bj = Q
	bk = Q
	bl = Q
aK:
	dQ = m.G1
	if dQ == 2 {
		goto aL
	}
	bm = Q
aM:
	dX = m.G1
	if dX == 0 {
		goto aN
	}
	z = bj
	aD = bk
	ah = bl
	bo = Q
aO:
	dZ = m.G1
	if dZ == 0 {
		goto aP
	}
	aE = R
aQ:
	d1 = m.G1
	bp = 0
	if base.B2i32(d1 == bp)|base.B2i32(bm == bp) != 0 {
		goto aR
	}
aS:
	d4 = m.G1
	if d4 == 0 {
		goto aT
	}
	bq = ah
aU:
	br = bq
aV:
	d6 = m.G1
	if d6 == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eg = m.G1
	if eg == 1 {
		r = ae
		s = af
		t = ac
		u = d
		v = q
		w = P
		x = 6
		goto a
	}
	bt = bs
	goto Q
aJ:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 16
	dL = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(ag)))
	dN = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	R = dM
	bj = dN
	bk = dP
	bl = dO
	goto aK
aX:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = 0
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aE
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aD
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 16
	bs = 0
	goto i
aL:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bm = dW
	goto aM
aN:
	dY = m.G0
	aB = dY - 32
	m.G0 = aB
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = aC
	bn = *(*int32)(unsafe.Add(a, uint32(R+68)))
	z = aB
	aD = bn
	ah = aC
	bo = base.B2i32(bn == aC)
	goto aO
aP:
	if bo != 0 {
		br = ah
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 827
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = R
	d0 = *(*int32)(unsafe.Add(a, uint32(R+60)))
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = d0
	aE = z + 12
	goto aQ
aR:
	m.StepsLeft = b - 1
	d2 = Fn9485(m, aD, 4321, aE)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto aX
	}
	goto aS
aT:
	d5 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	bq = d5
	goto aU
aW:
	m.G0 = z + 32
	bs = br
	goto i
R:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = o + 28
	bu = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bu != 0 {
		goto aY
	}
	bv = P
aZ:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bv
	ej = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ej&32767 | K<<15
	ao = d
	goto d
aY:
	ei = *(*int32)(unsafe.Add(a, uint32(bu)+32))
	bv = ei
	goto aZ
S:
	aj = S
	goto T
U:
	if aj != 0 {
		am = aj
		T = F
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	em = base.B2i32(aF&32512 != 17920)
	if aF&32512 != 17920 {
		goto a0
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bw = base.B2i32(ak == 0)
	if ak == 0 {
		am = ak
		T = bw
		goto c
	}
	en = *(*int32)(unsafe.Add(a, uint32(ak)))
	aG = bw
	aH = en
a1:
	eo = base.B2i32(aH&32512 != 17664)
	if aH&32512 != 17664 {
		am = eo
		T = aG
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(f)+204))
	al = ep
	aI = aG
	goto V
a0:
	aG = em
	aH = aF
	goto a1
W:
	m.StepsLeft = b - 1
	er = Fn7443(m, al, 58, 32, 4)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		r = f
		s = A
		t = h
		u = al
		v = aI
		w = D
		x = 7
		goto a
	}
	k = er
	goto X
Y:
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(k+4))) = bH
	*(*int64)(unsafe.Add(a, uint32(k+12))) = bH
	*(*int32)(unsafe.Add(a, uint32(k+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(k))) = 14848
	eX = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = eY
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = h
	bx = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bx
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = bx + 1
	eu = *(*int32)(unsafe.Add(a, uint32(k)))
	ev = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(k))) = eu&32767 | ev<<15
	ao = k
	goto d
Z:
	ex = *(*int32)(unsafe.Add(a, uint32(f)+204))
	an = ex
	goto aa
ab:
	m.StepsLeft = b - 1
	ez = Fn7443(m, an, 43, 36, 4)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		r = f
		s = A
		t = h
		u = an
		v = T
		w = D
		x = 8
		goto a
	}
	i = ez
	goto ac
ad:
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(i+4))) = bI
	*(*int64)(unsafe.Add(a, uint32(i+12))) = bI
	*(*int32)(unsafe.Add(a, uint32(i+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = 11008
	eZ = *(*int64)(unsafe.Add(a, uint32(h)+12))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(h)+4))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = e0
	by = *(*int32)(unsafe.Add(a, uint32(f)+208))
	bz = 1
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = by + bz
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = bz
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = by
	bB = bA << 15
	eC = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bB | eC&32767
	eD = *(*int32)(unsafe.Add(a, uint32(f)+204))
	aJ = eD
	aK = bB
	bC = bA
	goto ae
af:
	bD = 36
	m.StepsLeft = b - 1
	eF = Fn7443(m, aJ, bD, bD, 4)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		r = f
		s = A
		t = aJ
		u = aK
		v = i
		w = bC
		x = 9
		goto a
	}
	l = eF
	goto ag
ah:
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(l+4))) = bJ
	*(*int64)(unsafe.Add(a, uint32(l+12))) = bJ
	*(*int32)(unsafe.Add(a, uint32(l+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(l))) = 9216
	e1 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = e2
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = 143
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = A
	eI = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = eI&32767 | K<<15
	bE = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = bE
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = bE + 1
	goto ai
aj:
	m.G0 = o + 32
	m.StepsLeft = b
	return ao
}
func Fn2049(m *base.Module, l0 int32, l1 int32) {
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
	Fn2056(m, b, e)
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
	Fn2008(m, q, v)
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
	Fn2010(m, q, 0, s, aq)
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
	dn = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn2010(m, b, 0, a8, a9)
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
	Fn2010(m, b, 0, bg, bh)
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
	Fn2010(m, b, 0, 5, bn)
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
	Fn2008(m, b, d)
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
	Fn2010(m, b, 0, h, bz)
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
	bD = *(*int32)(unsafe.Add(a, _consts[7]))
	eb = base.B2i32(t == bD)
	if t == bD {
		i = d
		P = eb
		E = x
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, _consts[8]))
	ec = base.B2i32(t == bE)
	if t == bE {
		i = d
		P = ec
		E = x
		goto c
	}
	ed = *(*int32)(unsafe.Add(a, _consts[9]))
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
	ex = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = c - 1
	aA = Fn4056(m, ex, az)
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
	Fn5129(m, 25184161, N)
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
	e8 = Fn10563(m, bT, am, aG, al, aE)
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
	fd = Fn10564(m, aI, O, aH)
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
	Fn2056(m, b, E)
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
	Fn2008(m, b, i)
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
	Fn2010(m, b, 0, r, b5)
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
func Fn2394(m *base.Module, l0 int32) int32 {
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
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cg = *(*int32)(unsafe.Add(a, uint32(g)+40))
	ch = *(*int32)(unsafe.Add(a, uint32(g)+44))
	ci = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = b8
	a2 = cj
	a3 = ci
	a4 = b9
	a5 = ca
	a6 = cb
	a7 = cc
	a8 = cd
	a9 = ce
	ba = cf
	bb = cg
	bc = ch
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
	cL = Fn2395(m, ap)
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
	Fn2355(m, Z)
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
	cU = *(*int32)(unsafe.Add(a, _consts[11]))
	cV = *(*int32)(unsafe.Add(a, uint32(h)+228))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+52))
	as = cW
	at = cU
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
	Fn2355(m, au)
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
	dg = *(*int32)(unsafe.Add(a, _consts[11]))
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
	Fn2355(m, az)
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
func Fn2636(m *base.Module, l0 int32, l1 int32) int32 {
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
	cQ = *(*int32)(unsafe.Add(a, _consts[12]))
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
	bQ = *(*int32)(unsafe.Add(a, _consts[13]))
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
	bV = *(*int32)(unsafe.Add(a, _consts[14]))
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
	b3 = *(*int32)(unsafe.Add(a, _consts[14]))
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
	b9 = *(*int32)(unsafe.Add(a, _consts[13]))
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
	ce = *(*int32)(unsafe.Add(a, _consts[14]))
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
	cm = *(*int32)(unsafe.Add(a, _consts[14]))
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
	cy = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_s(cy + 2)
	cz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 128
	cA = *(*int32)(unsafe.Add(a, _consts[14]))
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
	cJ = *(*int32)(unsafe.Add(a, _consts[14]))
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
	Fn2637(m, c)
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
	cZ = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cZ
	D = 2314
	goto b
aD:
	c1 = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c1
	bn = 2058
	goto aE
aF:
	m.G0 = b + 160
	m.StepsLeft = d
	return D
}
func Fn3017(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, a8, a9, ba, bb, bc, n, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var e, c, h, aD, N, aE, aF, O, P, bm, bn, bo, bp, bq, br, bs int32
	var i, bt, bu, aG, aH, W, j, E, bv, bw, Q, bx, aI, by, aJ, aK int32
	var bz, bA, bB, aL, bC, aM, an, bD, o, J, k, l, bE, bF, f, bG int32
	var bH, bI, bJ, bK, bL, bM, F, p, bN, aN, bO, bP, bQ, g, bR, bS int32
	var bT, bU, bV, bW, K, z, bX, aO, bY, ao, bZ, aP, ap, aQ, R, X int32
	var Y, b0, aR, aq, b1, aS, b2, ar, b3, aT, as, G, b4, aU, at, S int32
	var b5, b6, Z, b7, b8, b9, d, ca, aV, aW, cb, cc, cd, aX, aY, aa int32
	var ce, ab, au, av, cf, cg, ch, ci, aZ, a0, aw, T, cj, a1, a2, a3 int32
	var ax, a4, ck, a5, a6, ac, U, ad, cl, cm, cn, A, H, B, C, co int32
	var cp, ae, cq, cr, I, ay, af, ag, ah, ai, cs, ct, cu, aj, az, cv int32
	var cw, cx, V, ak, a7, aA, aB, aC, al, cy, cz, am, cA, cB, cC, cD int32
	var cE, q, r, s, t, u, v, w, x, cF, cG, cH, cI, cJ, cK, y int32
	var cL, cM, cN int32
	var L int64
	D = 0
	a8 = m.G1
	if a8 == 2 {
		goto k
	}
	e = l0
	c = l1
	h = l2
	aD = D
	N = D
	aE = D
	aF = D
	O = D
	P = D
l:
	bm = m.G1
	if bm == 2 {
		goto m
	}
	i = D
n:
	bt = m.G1
	if bt == 0 {
		goto o
	}
	W = aD
	j = aE
	E = aF
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
	Q = W
r:
	bx = m.G1
	if Q != 0 {
		goto s
	}
	aI = 1
t:
	if aI != 0 {
		goto u
	}
v:
	bB = m.G1
	if bB == 0 {
		goto w
	}
	o = Q
	J = N
	k = O
	l = P
x:
	bE = m.G1
	if bE == 0 {
		goto y
	}
	R = h
	X = o
	Y = J
z:
	b0 = m.G1
	if b0 == 0 {
		goto A
	}
	aq = R
B:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(i == 1) != 0 {
		goto C
	}
D:
	ar = aq
g:
	b3 = m.G1
	if b3 == 0 {
		goto E
	}
	as = ar
	G = X
F:
	b4 = m.G1
	if b4 == 0 {
		goto G
	}
	at = as
	S = Y
H:
	b5 = m.G1
	if b5 == 0 {
		goto I
	}
	Z = at
J:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(i == 2) != 0 {
		goto K
	}
	d = Z
L:
	ca = m.G1
	if ca == 0 {
		goto M
	}
	au = c
	av = S
N:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(i == 3) != 0 {
		goto O
	}
P:
	ch = m.G1
	if ch == 0 {
		goto Q
	}
	aZ = av
R:
	a0 = au
	aw = d
	T = aZ
S:
	cj = m.G1
	if cj == 0 {
		goto T
	}
	a2 = a0
U:
	a3 = a2
	ax = aw
	a4 = T
V:
	ck = m.G1
	if ck == 0 {
		goto W
	}
	a6 = a3
X:
	ac = a6
	U = ax
	ad = a4
h:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(i == 4) != 0 {
		goto Y
	}
Z:
	cn = m.G1
	if cn == 0 {
		goto e
	}
	A = ac
	H = U
	B = G
	C = ad
b:
	co = m.G1
	if co == 0 {
		goto aa
	}
	ae = H
ab:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(i == 5) != 0 {
		goto ac
	}
ad:
	I = A
	ay = ae
	af = B
	ag = C
	ah = k
	ai = l
i:
	cs = m.G1
	if cs == 0 {
		goto ae
	}
	aj = e
	az = ay
af:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(i == 6) != 0 {
		goto ag
	}
ah:
	cx = m.G1
	if cx == 0 {
		goto e
	}
	V = aj
	ak = I
	a7 = az
	aA = af
	aB = ag
	aC = ah
	al = ai
ai:
	cy = m.G1
	if cy == 0 {
		goto aj
	}
	am = a7
ak:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(i == 7) != 0 {
		goto al
	}
am:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(i == 8) != 0 {
		goto an
	}
e:
	cE = m.G1
	if cE == 0 {
		goto ao
	}
ap:
	m.StepsLeft = b
	return
k:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 36
	bc = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	be = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+32))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = bd
	c = bl
	h = be
	aD = bf
	N = bg
	aE = bh
	aF = bi
	O = bj
	P = bk
	goto l
a:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = x
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(y))) = q
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = w
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 36
	m.StepsLeft = b
	return
m:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	i = bs
	goto n
o:
	bu = m.G0
	aG = bu - 32
	m.G0 = aG
	aH = *(*int32)(unsafe.Add(a, uint32(e)+268))
	W = base.B2i32(aH == 0)
	j = aH
	E = aG
	goto p
q:
	if W != 0 {
		I = c
		ay = h
		af = W
		ag = N
		ah = O
		ai = P
		goto i
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+242)))
	Q = base.B2i32(bw != 1)
	goto r
s:
	aI = bx
	goto t
u:
	by = m.G1
	aJ = 0
	if base.B2i32(by == aJ)|base.B2i32(i == aJ) != 0 {
		goto aq
	}
ar:
	bA = m.G1
	if bA == 0 {
		I = c
		ay = h
		af = Q
		ag = N
		ah = O
		ai = P
		goto i
	}
	goto v
aq:
	aK = 0
	m.StepsLeft = b - 1
	Fn2362(m, e, 25195901, aK)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		q = e
		r = c
		s = h
		t = Q
		u = N
		v = O
		w = P
		x = aK
		goto a
	}
	goto ar
w:
	aL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bC = int32(*(*int16)(unsafe.Add(a, uint32(j)+34)))
	aM = 12
	an = aL + bC*aM
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(an-4))))
	o = bD
	J = aL
	k = an
	l = an - aM
	goto x
y:
	if o != 0 {
		A = c
		H = h
		B = o
		C = J
		goto b
	}
	if h == 0 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch bF - 6 {
	case 0:
		goto as
	case 1:
		goto at
	default:
		A = c
		H = h
		B = o
		C = J
		goto b
	}
j:
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ao | bZ
	aP = k - 2
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	aQ = ap | ao
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(aQ)
	R = aQ
	X = base.B2i32(ap&1 == 0)
	Y = ap
	goto z
as:
	g = *(*int32)(unsafe.Add(a, uint32(h)))
	if g == 0 {
		A = c
		H = g
		B = o
		C = J
		goto b
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bR&223 != 83 {
		K = g
		z = 115
		goto d
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bS&223 != 84 {
		goto au
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if bT&223 != 79 {
		goto av
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if bU&223 != 82 {
		goto aw
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bV&223 != 69 {
		goto ax
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if bW&223 == 68 {
		goto ay
	}
	K = g + 5
	z = 100
d:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[15]))))
	bY = base.B2i32(z != aO)
	if z != aO {
		A = c
		H = bY
		B = o
		C = z
		goto b
	}
ay:
	ao = 64
	goto j
f:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(j)+36)))
	bQ = bP - 1
	*(*uint16)(unsafe.Add(a, uint32(j)+36)) = uint16(bQ)
	ao = 32
	goto j
at:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == 0 {
		A = c
		H = f
		B = o
		C = J
		goto b
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bG&223 != 86 {
		F = f
		p = 118
		goto c
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bH&223 != 73 {
		goto az
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if bI&223 != 82 {
		goto aA
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if bJ&223 != 84 {
		goto aB
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bK&223 != 85 {
		goto aC
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if bL&223 != 65 {
		goto aD
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if bM&223 == 76 {
		goto f
	}
	F = f + 6
	p = 108
c:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[15]))))
	bO = base.B2i32(p != aN)
	if p != aN {
		A = c
		H = bO
		B = o
		C = p
		goto b
	}
	goto f
az:
	F = f + 1
	p = 105
	goto c
aA:
	F = f + 2
	p = 114
	goto c
aB:
	F = f + 3
	p = 116
	goto c
aC:
	F = f + 4
	p = 117
	goto c
aD:
	F = f + 5
	p = 97
	goto c
au:
	K = g + 1
	z = 116
	goto d
av:
	K = g + 2
	z = 111
	goto d
aw:
	K = g + 3
	z = 114
	goto d
ax:
	K = g + 4
	z = 101
	goto d
A:
	if X != 0 {
		ar = R
		goto g
	}
	aR = base.B2i32(R&96 == 0)
	if R&96 == 0 {
		ar = aR
		goto g
	}
	aq = aR
	goto B
C:
	m.StepsLeft = b - 1
	Fn2362(m, e, 25304610, 0)
	a = m.M
	b = m.StepsLeft
	aS = 1
	b2 = m.G1
	if b2 == aS {
		q = e
		r = c
		s = aq
		t = X
		u = Y
		v = k
		w = l
		x = aS
		goto a
	}
	goto D
E:
	aT = 0
	as = aT
	G = base.B2i32(c == aT)
	goto F
G:
	if G != 0 {
		ac = c
		U = as
		ad = Y
		goto h
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	at = base.B2i32(aU == 60)
	S = aU
	goto H
I:
	if at != 0 {
		b6 = *(*int32)(unsafe.Add(a, uint32(e)))
		Z = b6
		goto J
	}
	a0 = c
	aw = c
	T = S
	goto S
K:
	m.StepsLeft = b - 1
	b8 = Fn2318(m, Z, 52)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		q = e
		r = c
		s = Z
		t = G
		u = S
		v = k
		w = l
		x = 2
		goto a
	}
	d = b8
	goto L
M:
	if d == 0 {
		V = e
		ak = c
		a7 = d
		aA = G
		aB = S
		aC = k
		al = l
		goto ai
	}
	L = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(d))) = L
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = L
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aV
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = L
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aW
	cb = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+34)) = uint16(cb)
	cc = 173
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cc)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cd & 4194824
	aX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aV < aX {
		goto aE
	}
	aa = aW
aF:
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(ce)+140))
	if aa <= ab {
		a3 = ab
		ax = d
		a4 = aa
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab
	au = ab
	av = aa
	goto N
aE:
	aY = aX + 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aY
	aa = aY
	goto aF
O:
	m.StepsLeft = b - 1
	Fn2362(m, e, 25361032, E)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		q = e
		r = au
		s = d
		t = G
		u = av
		v = k
		w = l
		x = 3
		goto a
	}
	goto P
Q:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aZ = ci
	goto R
T:
	a1 = base.B2i32(T&255 == 72)
	if T&255 == 72 {
		ac = a1
		U = aw
		ad = T
		goto h
	}
	a2 = a1
	goto U
W:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(k-7))))
	*(*uint8)(unsafe.Add(a, uint32(ax)+1)) = uint8(a5)
	a6 = a5
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3112(m, e, j, l, U)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		q = e
		r = ac
		s = U
		t = G
		u = ad
		v = k
		w = l
		x = 4
		goto a
	}
	goto Z
aa:
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = cp
	ae = E + 16
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2362(m, e, 25372746, ae)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		q = e
		r = A
		s = ae
		t = B
		u = C
		v = k
		w = l
		x = 5
		goto a
	}
	goto ad
ae:
	ct = base.B2i32(I == 0)
	if I == 0 {
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = cu
	az = ct
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2291(m, aj, I)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		q = aj
		r = I
		s = az
		t = af
		u = ag
		v = ah
		w = ai
		x = 6
		goto a
	}
	goto ah
aj:
	cz = *(*int32)(unsafe.Add(a, uint32(V)))
	am = cz
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2291(m, am, ak)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		q = V
		r = ak
		s = am
		t = aA
		u = aB
		v = aC
		w = al
		x = 7
		goto a
	}
	goto am
an:
	m.StepsLeft = b - 1
	Fn3112(m, V, j, al, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		q = V
		r = ak
		s = am
		t = aA
		u = aB
		v = aC
		w = al
		x = 8
		goto a
	}
	goto e
ao:
	m.G0 = E + 32
	goto ap
}
func Fn3039(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bH, bI, bJ, bK, bL, u, bM, bN, bO, bP, bQ, bR, e, f, aN int32
	var aO, r, aP, bS, bT, bU, bV, bW, bX, bY, g, bZ, b0, aQ, b1, b2 int32
	var O, c, y, b3, aR, ai, b4, aS, aT, b5, b6, b7, b8, P, b9, ca int32
	var Q, cb, cc, cd, aU, aj, aV, ak, ce, al, cf, cg, ch, ci, cj, R int32
	var ck, cl, cm, h, am, an, cn, co, cp, cq, cr, cs, ct, ao, cu, aW int32
	var cv, cw, S, cx, cy, cz, cA, cB, aX, cC, aY, ap, cD, aZ, cE, cF int32
	var a0, a1, z, cG, a2, cH, a3, a4, a5, cI, cJ, cK, cL, cM, cN, T int32
	var cO, cP, cQ, a6, a7, cR, aq, cS, a8, cT, ar, cU, cV, as, a9, at int32
	var cW, cX, cY, ba, au, U, cZ, av, c0, c1, c2, c3, c4, V, c5, c6 int32
	var c7, i, aw, ax, c8, c9, da, db, dc, dd, de, ay, df, bb, dg, dh int32
	var W, di, dj, dk, dl, dm, bc, dn, bd, az, do, be, dp, dq, bf, bg int32
	var A, dr, bh, ds, bi, bj, bk, dt, du, dv, dw, dx, dy, X, dz, dA int32
	var dB, bl, dC, aA, dD, bm, B, dE, dF, Y, dG, dH, Z, dI, dJ, dK int32
	var v, dL, dM, dN, C, dO, dP, dQ, s, dR, dS, aa, dT, dU, dV, aB int32
	var dW, dX, dY, aC, dZ, d0, d1, D, d2, bn, aD, d3, d4, ab, d5, d6 int32
	var d7, bo, E, ac, d8, bp, F, G, d9, ea, aE, eb, ec, ed, p, d int32
	var t, ee, ef, eg, eh, ei, ej, ad, ek, aF, el, em, en, eo, ep, H int32
	var eq, er, es, et, eu, ae, I, aG, af, bq, ev, ew, ex, ey, ez, eA int32
	var eB, br, eC, eD, bs, q, bt, eE, bu, aH, eF, bv, eG, eH, eI, eJ int32
	var eK, eL, eM, eN, eO, eP, eQ, J, eR, eS, eT, bw, eU, K, eV, eW int32
	var eX, bx, eY, eZ, ag, L, ah, aI, e0, e1, e2, aJ, e3, e4, e5, e6 int32
	var e7, by, e8, bz, aK, e9, fa, fb, bA, bB, N, fc, bC, fd, j, k int32
	var l, n, o, fe, ff, fg, fh, fi, fj, w, fk, fl, fm int32
	var fn, aL, fo, aM, bD, bE, bF, bG int64
	_, _, _ = dX, d0, eg
	x = 0
	bH = m.G1
	if bH == 2 {
		goto o
	}
	e = l0
	f = l1
	aN = x
	aO = x
	r = x
	aP = x
p:
	bS = m.G1
	if bS == 2 {
		goto q
	}
	g = x
r:
	bZ = m.G1
	if bZ == 0 {
		goto s
	}
	O = aN
	c = aO
	y = aP
t:
	b3 = m.G1
	if O != 0 {
		goto u
	}
	aR = 1
v:
	ai = 0
	b4 = m.G1
	if base.B2i32(b4 == ai)|base.B2i32(g == ai) != 0 {
		goto w
	}
	aS = ai
x:
	if aS != 0 {
		goto y
	}
z:
	b6 = m.G1
	if b6 == 0 {
		goto A
	}
	P = O
B:
	b9 = m.G1
	if b9 == 0 {
		goto C
	}
	Q = P
D:
	cb = m.G1
	if cb == 0 {
		goto E
	}
	ak = Q
F:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(g == 1) != 0 {
		goto G
	}
	aq = ak
H:
	cS = m.G1
	if cS == 0 {
		E = aq
		ac = r
		goto h
	}
	a8 = aq
I:
	cT = m.G1
	if cT == 0 {
		goto J
	}
	au = a8
	U = r
K:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(g == 2) != 0 {
		goto L
	}
	aA = au
M:
	dD = m.G1
	if dD == 0 {
		E = aA
		ac = U
		goto h
	}
	bm = aA
	B = U
N:
	dE = m.G1
	if dE == 0 {
		goto O
	}
	Y = bm
P:
	dG = m.G1
	if dG == 0 {
		goto Q
	}
	Z = Y
R:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(g == 3) != 0 {
		goto S
	}
	v = Z
T:
	dL = m.G1
	if dL == 0 {
		goto U
	}
	C = B
V:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(g == 4) != 0 {
		goto W
	}
	s = v
X:
	dR = m.G1
	if dR == 0 {
		goto Y
	}
	aa = C
Z:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
	aB = aa
ab:
	dW = m.G1
	if dW == 0 {
		goto ac
	}
	bn = s
	aD = aB
ad:
	d3 = m.G1
	if d3 == 0 {
		goto ae
	}
	ab = bn
af:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 6) != 0 {
		goto ag
	}
	bo = ab
ah:
	E = bo
	ac = aD
h:
	d8 = m.G1
	if E != 0 {
		goto ai
	}
	bp = 1
aj:
	if bp == 0 {
		p = e
		d = E
		t = ac
		goto e
	}
	F = E
	G = ac
f:
	d9 = m.G1
	if d9 == 0 {
		goto ak
	}
	aE = e
al:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(g == 7) != 0 {
		goto am
	}
an:
	ed = m.G1
	if ed == 0 {
		goto b
	}
	p = aE
	d = F
	t = G
e:
	ee = m.G1
	if ee == 0 {
		goto ao
	}
ap:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(g == 8) != 0 {
		goto aq
	}
ar:
	ei = m.G1
	if ei == 0 {
		goto as
	}
	ad = p
at:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(g == 9) != 0 {
		goto au
	}
	K = ad
av:
	eV = m.G1
	if eV == 0 {
		goto aw
	}
	L = f
	ah = d
	aI = t
ax:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(g == 10) != 0 {
		goto ay
	}
	aJ = K
az:
	e3 = m.G1
	if e3 == 0 {
		goto aA
	}
	aK = aJ
aB:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(g == 11) != 0 {
		goto aC
	}
aD:
	fb = m.G1
	if fb == 0 {
		goto aE
	}
b:
	fd = m.G1
	if fd == 0 {
		goto aF
	}
aG:
	m.StepsLeft = b
	return
o:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 24
	bL = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(u)))
	bN = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = bM
	f = bR
	aN = bN
	aO = bO
	r = bP
	aP = bQ
	goto p
a:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = o
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = y
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 24
	m.StepsLeft = b
	return
q:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	g = bY
	goto r
s:
	b0 = m.G0
	aQ = b0 - 16
	m.G0 = aQ
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+276))
	O = base.B2i32(b2 == 0)
	c = b1
	y = aQ
	goto t
u:
	aR = b3
	goto v
w:
	aS = aR
	goto x
y:
	aT = 0
	m.StepsLeft = b - 1
	Fn2362(m, e, 25218425, aT)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		j = e
		k = f
		l = O
		n = r
		o = aT
		goto a
	}
	goto z
A:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+27)))
	b8 = b7 | 8
	*(*uint16)(unsafe.Add(a, uint32(e)+27)) = uint16(b8)
	P = base.B2i32(c == 0)
	goto B
C:
	if P != 0 {
		bm = P
		B = r
		goto N
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c)+332)))
	Q = base.B2i32(143 < uint32(ca))
	goto D
E:
	if Q != 0 {
		a8 = Q
		goto I
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+328))
	if cc == 0 {
		goto aH
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if aj != 0 {
		F = aj
		G = r
		goto f
	}
	aV = aj
aI:
	ak = aV
	goto F
aH:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+348))
	aU = cd + 1
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = aU
	aV = aU
	goto aI
G:
	al = 0
	cf = m.G1
	if cf == 2 {
		goto aJ
	}
	h = c
	aL = 144
	am = al
	an = al
aK:
	cn = m.G1
	if cn == 2 {
		goto aL
	}
	ao = al
aM:
	cu = m.G1
	aW = 0
	if base.B2i32(cu == aW)|base.B2i32(ao == aW) != 0 {
		goto aN
	}
	S = am
aO:
	cx = m.G1
	if cx == 0 {
		goto aP
	}
	ap = an
aQ:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(ao == 1) != 0 {
		goto aR
	}
aS:
	cF = m.G1
	if cF == 0 {
		goto aT
	}
c:
	cH = m.G1
	if cH == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a7 = 1
	cR = m.G1
	if cR == a7 {
		j = e
		k = f
		l = ak
		n = r
		o = a7
		goto a
	}
	aq = a6
	goto H
aJ:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 20
	cj = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(R)))
	cl = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(R)+16))
	fn = *(*int64)(unsafe.Add(a, uint32(R)+4))
	h = ck
	aL = fn
	am = cl
	an = cm
	goto aK
j:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = a5
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(T))) = h
	*(*int64)(unsafe.Add(a, uint32(T)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = a4
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 20
	a6 = 0
	goto i
aL:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	ao = ct
	goto aM
aN:
	m.StepsLeft = b - 1
	cv = Fn2302(m, aL)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		a3 = am
		a4 = an
		a5 = 0
		goto j
	}
	S = cv
	goto aO
aP:
	if S != 0 {
		goto c
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(h)+83)))
	if cy != 0 {
		goto c
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(h)+84)))
	if cz != 0 {
		goto c
	}
	cA = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+83)) = uint8(cA)
	cB = *(*int32)(unsafe.Add(a, uint32(h)+220))
	if 0 < cB {
		goto aV
	}
aW:
	aX = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+332)) = uint16(aX)
	cC = *(*int32)(unsafe.Add(a, uint32(h)+328))
	*(*int32)(unsafe.Add(a, uint32(h)+328)) = cC + 1
	aY = *(*int32)(unsafe.Add(a, uint32(h)+288))
	if aY == aX {
		goto c
	}
	ap = aY
	goto aQ
aV:
	*(*int32)(unsafe.Add(a, uint32(h)+320)) = 1
	goto aW
aR:
	m.StepsLeft = b - 1
	Fn2362(m, ap, 25167818, 0)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cE = m.G1
	if cE == aZ {
		a3 = S
		a4 = ap
		a5 = aZ
		goto j
	}
	goto aS
aT:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+288))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = 7
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+164))
	if a1 == 0 {
		goto c
	}
	z = a1
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 7
	cG = *(*int32)(unsafe.Add(a, uint32(z)+40))
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = cG + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+164))
	if a2 != 0 {
		z = a2
		goto aX
	}
	goto c
aU:
	a6 = S
	goto i
J:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if ar != 0 {
		goto aY
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+356))
	a9 = 0
	at = base.B2i32(as == a9)
	if at == a9 {
		goto aZ
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+352))
	ba = cY + 1
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = ba
	au = ba
	U = at
	goto K
aY:
	cU = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = cV + 1
	p = e
	d = ar
	t = r
	goto e
aZ:
	cW = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = cX + 1
	p = e
	d = as
	t = at
	goto e
L:
	av = 0
	c0 = m.G1
	if c0 == 2 {
		goto a0
	}
	i = c
	aM = 144
	aw = av
	ax = av
a1:
	c8 = m.G1
	if c8 == 2 {
		goto a2
	}
	ay = av
a3:
	df = m.G1
	bb = 0
	if base.B2i32(df == bb)|base.B2i32(ay == bb) != 0 {
		goto a4
	}
	W = aw
a5:
	di = m.G1
	if di == 0 {
		goto a6
	}
	az = ax
a7:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(ay == 1) != 0 {
		goto a8
	}
a9:
	dq = m.G1
	if dq == 0 {
		goto ba
	}
d:
	ds = m.G1
	if ds == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dC = m.G1
	if dC == 1 {
		j = e
		k = f
		l = au
		n = U
		o = 2
		goto a
	}
	aA = bl
	goto M
a0:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 20
	c4 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(V)))
	c6 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	fo = *(*int64)(unsafe.Add(a, uint32(V)+4))
	i = c5
	aM = fo
	aw = c6
	ax = c7
	goto a1
l:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = bk
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(X))) = i
	*(*int64)(unsafe.Add(a, uint32(X)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bj
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 20
	bl = 0
	goto k
a2:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	ay = de
	goto a3
a4:
	m.StepsLeft = b - 1
	dg = Fn2302(m, aM)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		bi = aw
		bj = ax
		bk = 0
		goto l
	}
	W = dg
	goto a5
a6:
	if W != 0 {
		goto d
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+83)))
	if dj != 0 {
		goto d
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+84)))
	if dk != 0 {
		goto d
	}
	dl = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+83)) = uint8(dl)
	dm = *(*int32)(unsafe.Add(a, uint32(i)+220))
	if 0 < dm {
		goto bc
	}
bd:
	bc = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+332)) = uint16(bc)
	dn = *(*int32)(unsafe.Add(a, uint32(i)+328))
	*(*int32)(unsafe.Add(a, uint32(i)+328)) = dn + 1
	bd = *(*int32)(unsafe.Add(a, uint32(i)+288))
	if bd == bc {
		goto d
	}
	az = bd
	goto a7
bc:
	*(*int32)(unsafe.Add(a, uint32(i)+320)) = 1
	goto bd
a8:
	m.StepsLeft = b - 1
	Fn2362(m, az, 25167818, 0)
	a = m.M
	b = m.StepsLeft
	be = 1
	dp = m.G1
	if dp == be {
		bi = W
		bj = az
		bk = be
		goto l
	}
	goto a9
ba:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+288))
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = 7
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+164))
	if bg == 0 {
		goto d
	}
	A = bg
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 7
	dr = *(*int32)(unsafe.Add(a, uint32(A)+40))
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = dr + 1
	bh = *(*int32)(unsafe.Add(a, uint32(A)+164))
	if bh != 0 {
		A = bh
		goto be
	}
	goto d
bb:
	bl = W
	goto k
O:
	dF = *(*int32)(unsafe.Add(a, _consts[16]))
	Y = base.B2i32(dF == 0)
	goto P
Q:
	if Y != 0 {
		bn = Y
		aD = B
		goto ad
	}
	dH = *(*int32)(unsafe.Add(a, _consts[18]))
	Z = dH
	goto R
S:
	m.StepsLeft = b - 1
	dJ = m.T0[Z].(func(*base.Module, int32) int32)(m, 144)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		j = e
		k = f
		l = Z
		n = B
		o = 3
		goto a
	}
	v = dJ
	goto T
U:
	dM = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(dM) <= 143 {
		goto bf
	}
bg:
	bD = *(*int64)(unsafe.Add(a, _consts[20]))
	if bD <= 0 {
		goto g
	}
	bE = base.I64_extend_i32_s(v)
	bF = int64(*(*uint32)(unsafe.Add(a, _consts[21])))
	if bD-bE <= bF {
		goto bh
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = 0
g:
	dN = *(*int32)(unsafe.Add(a, _consts[17]))
	C = dN
	goto V
bf:
	*(*int32)(unsafe.Add(a, _consts[19])) = 144
	goto bg
bh:
	*(*int32)(unsafe.Add(a, _consts[22])) = 1
	bG = *(*int64)(unsafe.Add(a, _consts[23]))
	if bG == 0 {
		goto g
	}
	if bF < bG-bE {
		goto g
	}
	F = v
	G = B
	goto f
W:
	m.StepsLeft = b - 1
	dP = m.T0[C].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		j = e
		k = f
		l = v
		n = C
		o = 4
		goto a
	}
	s = dP
	goto X
Y:
	if s == 0 {
		F = s
		G = C
		goto f
	}
	dS = *(*int32)(unsafe.Add(a, _consts[24]))
	aa = dS
	goto Z
aa:
	m.StepsLeft = b - 1
	dU = m.T0[aa].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		j = e
		k = f
		l = s
		n = aa
		o = 5
		goto a
	}
	aB = dU
	goto ab
ac:
	dX = 28492568
	dY = *(*int32)(unsafe.Add(a, _consts[21]))
	aC = dY + aB
	*(*int32)(unsafe.Add(a, _consts[21])) = aC
	dZ = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(dZ) < uint32(aC) {
		goto bi
	}
bj:
	d0 = 28492604
	d1 = *(*int32)(unsafe.Add(a, _consts[26]))
	D = d1 + 1
	*(*int32)(unsafe.Add(a, _consts[26])) = D
	d2 = *(*int32)(unsafe.Add(a, _consts[27]))
	if uint32(D) <= uint32(d2) {
		p = e
		d = s
		t = D
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = D
	p = e
	d = s
	t = D
	goto e
bi:
	*(*int32)(unsafe.Add(a, _consts[25])) = aC
	goto bj
ae:
	d4 = *(*int32)(unsafe.Add(a, _consts[17]))
	ab = d4
	goto af
ag:
	m.StepsLeft = b - 1
	d6 = m.T0[ab].(func(*base.Module, int32) int32)(m, 144)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		j = e
		k = f
		l = ab
		n = aD
		o = 6
		goto a
	}
	bo = d6
	goto ah
ai:
	bp = d8
	goto aj
ak:
	ea = base.B2i32(f == 0)
	if f == 0 {
		goto b
	}
	aE = ea
	goto al
am:
	m.StepsLeft = b - 1
	Fn2539(m, c, f)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		j = aE
		k = f
		l = F
		n = G
		o = 7
		goto a
	}
	goto an
ao:
	base.MemoryFill(m, d, int32(0), int32(144))
	*(*int32)(unsafe.Add(a, uint32(p)+176)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	goto ap
aq:
	m.StepsLeft = b - 1
	eg = Fn3150(m, p, 1510, d)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		j = p
		k = f
		l = d
		n = t
		o = 8
		goto a
	}
	goto ar
as:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if ej != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	ad = d + 104
	goto at
au:
	aF = 0
	el = m.G1
	if el == 2 {
		goto bk
	}
	ae = 40
	I = ad
	aG = 25224267
	af = y
	bq = aF
bl:
	ev = m.G1
	if ev == 2 {
		goto bm
	}
	br = aF
bn:
	eC = m.G1
	if eC == 0 {
		goto bo
	}
	q = bq
	bt = aF
bp:
	eE = m.G1
	if eE == 0 {
		goto bq
	}
	aH = ae
br:
	eF = m.G1
	bv = 0
	if base.B2i32(eF == bv)|base.B2i32(br == bv) != 0 {
		goto bs
	}
bt:
	eH = m.G1
	if eH == 0 {
		goto bu
	}
m:
	eK = m.G1
	if eK == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eU = m.G1
	if eU == 1 {
		j = ad
		k = f
		l = d
		n = t
		o = 9
		goto a
	}
	K = bw
	goto av
bk:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 20
	ep = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(H)))
	er = *(*int32)(unsafe.Add(a, uint32(H)+4))
	es = *(*int32)(unsafe.Add(a, uint32(H)+8))
	et = *(*int32)(unsafe.Add(a, uint32(H)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ae = eq
	I = er
	aG = es
	af = et
	bq = eu
	goto bl
bw:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = 0
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aH
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = q
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 20
	bw = 0
	goto n
bm:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	br = eB
	goto bn
bo:
	eD = m.G0
	bs = eD - 32
	m.G0 = bs
	q = bs
	bt = base.B2i32(ae <= 0)
	goto bp
bq:
	if bt != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(q)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ae
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bu
	*(*uint16)(unsafe.Add(a, uint32(q)+28)) = uint16(bu)
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = I
	aH = q + 8
	goto br
bs:
	m.StepsLeft = b - 1
	Fn2307(m, aH, aG, af)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		goto bw
	}
	goto bt
bu:
	eI = *(*int32)(unsafe.Add(a, uint32(q)+24))
	eJ = 0
	*(*uint8)(unsafe.Add(a, uint32(I+eI))) = uint8(eJ)
	goto m
bv:
	m.G0 = q + 32
	bw = I
	goto n
aw:
	eW = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(eW)
	eX = 663
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(eX)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = f
	bx = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bx
	eY = 151
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(eY)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = d + 48
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(eZ)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ag
	L = bx
	ah = ag + 40
	aI = ag
	goto ax
ay:
	m.StepsLeft = b - 1
	e1 = Fn2595(m, ah, K, L)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		j = K
		k = L
		l = ah
		n = aI
		o = 10
		goto a
	}
	aJ = e1
	goto az
aA:
	if aJ != L {
		goto b
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if e4 != 0 {
		goto b
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if e5 != 0 {
		goto b
	}
	e6 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(e6)
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < e7 {
		goto bx
	}
by:
	by = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(by)
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = e8 + 1
	bz = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if bz == by {
		goto b
	}
	aK = bz
	goto aB
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 1
	goto by
aC:
	m.StepsLeft = b - 1
	Fn2362(m, aK, 25167818, 0)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		j = aK
		k = L
		l = ah
		n = aI
		o = 11
		goto a
	}
	goto aD
aE:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = 7
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+164))
	if bB == 0 {
		goto b
	}
	N = bB
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 7
	fc = *(*int32)(unsafe.Add(a, uint32(N)+40))
	*(*int32)(unsafe.Add(a, uint32(N)+40)) = fc + 1
	bC = *(*int32)(unsafe.Add(a, uint32(N)+164))
	if bC != 0 {
		N = bC
		goto bz
	}
	goto b
aF:
	m.G0 = y + 16
	goto aG
}
func Fn3650(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ba = 0
	ab = z
	ac = z
	ad = z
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
	ce = bb
	H = ab
	I = ac
	f = bk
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
		co = ax
		b9 = j
		ca = i
		cb = X
		goto aO
	}
	a1 = g
	a2 = V
	a3 = W
	a4 = C
	Y = ax
	a5 = j
	a6 = i
	a7 = X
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
	co = Y
	b9 = a5
	ca = a6
	cb = a7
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
	ba = gd
	ab = cz
	ac = cB
	ad = cA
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
	cP = Fn2366(m, af, 25189929, -1, bi, -1)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == bi {
		k = af
		l = Z
		n = ae
		o = aa
		t = ba
		p = ab
		q = ac
		r = ad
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
		Y = bb
		a5 = ab
		a6 = ac
		a7 = ad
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
	c1 = Fn2366(m, ai, 25306697, -1, ay, -1)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == ay {
		k = ai
		l = R
		n = A
		o = G
		t = av
		p = H
		q = I
		r = f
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
		c6 = *(*int32)(unsafe.Add(a, _consts[16]))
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
	c8 = *(*int32)(unsafe.Add(a, _consts[24]))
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
		t = aw
		p = H
		q = I
		r = f
		s = 2
		goto a
	}
	aA = da
	goto M
N:
	dd = 28492568
	de = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = de - aA
	df = 28492604
	dg = *(*int32)(unsafe.Add(a, _consts[26]))
	bn = dg - 1
	*(*int32)(unsafe.Add(a, _consts[26])) = bn
	bo = bn
	goto O
Q:
	di = *(*int32)(unsafe.Add(a, _consts[28]))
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
		t = aw
		p = H
		q = I
		r = f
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
	if dK|bw == 0 {
		goto a4
	}
h:
	dV = m.G1
	if dV == 1 {
		k = g
		l = h
		n = S
		o = T
		t = x
		p = H
		q = I
		r = f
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
	dI = Fn2982(m, K, bv)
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
	d3 = Fn2311(m, y, bD)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == bD {
		k = g
		l = h
		n = y
		o = aJ
		t = D
		p = aK
		q = aL
		r = f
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
		t = D
		p = aR
		q = i
		r = f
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
	er = Fn2311(m, ar, as)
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
	Fn2991(m, c, i, w)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		k = g
		l = h
		n = L
		o = w
		t = D
		p = j
		q = i
		r = f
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
	if e2|bU == 0 {
		goto bo
	}
j:
	fd = m.G1
	if fd == 1 {
		k = g
		l = h
		n = U
		o = w
		t = E
		p = j
		q = i
		r = f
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
	e0 = Fn2982(m, N, bT)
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
	Fn3644(m, c, at)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		k = g
		l = h
		n = at
		o = C
		t = E
		p = j
		q = i
		r = f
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
		ce = E
		H = j
		I = i
		f = au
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
		Y = bd
		a5 = j
		a6 = i
		a7 = X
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
	if fH|b5 == 0 {
		goto bw
	}
k:
	fS = m.G1
	if fS == 1 {
		k = g
		l = V
		n = W
		o = C
		t = ax
		p = j
		q = i
		r = X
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
	fF = Fn2982(m, O, b4)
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
	Fn2988(m, c, cc, cc)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		k = a8
		l = b6
		n = b7
		o = b8
		t = co
		p = b9
		q = ca
		r = cb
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
func Fn3949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	var bX, aN, bY, bZ, a7, aO, N, b0, b1, an, b2, b3, a8, b4, O, b5 int32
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
	a0 = 25340650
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
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[29]))))
	if aJ == ae {
		goto av
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[15]))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[15]))))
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
	bR = *(*int32)(unsafe.Add(a, _consts[30]))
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
	bU = Fn2296(m)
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
	bZ = *(*int32)(unsafe.Add(a, _consts[16]))
	a7 = 0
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
	b1 = *(*int32)(unsafe.Add(a, _consts[18]))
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
	b6 = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(b6) <= 147 {
		goto ax
	}
ay:
	bq = *(*int64)(unsafe.Add(a, _consts[20]))
	if bq <= 0 {
		ao = C
		goto e
	}
	a9 = 0
	aV = base.I64_extend_i32_s(O)
	aW = int64(*(*uint32)(unsafe.Add(a, _consts[21])))
	ba = base.B2i32(aW < bq-aV)
	if ba == a9 {
		goto az
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = 0
	ao = ba
e:
	b9 = *(*int32)(unsafe.Add(a, _consts[17]))
	ap = b9
	aq = ao
	goto A
ax:
	*(*int32)(unsafe.Add(a, _consts[19])) = 148
	goto ay
az:
	*(*int32)(unsafe.Add(a, _consts[22])) = 1
	aE = *(*int64)(unsafe.Add(a, _consts[23]))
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
		ce = *(*int32)(unsafe.Add(a, _consts[24]))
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
	cj = 28492568
	ck = *(*int32)(unsafe.Add(a, _consts[21]))
	aQ = ck + aP
	*(*int32)(unsafe.Add(a, _consts[21])) = aQ
	cl = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(cl) < uint32(aQ) {
		goto aA
	}
aB:
	cm = 28492604
	cn = *(*int32)(unsafe.Add(a, _consts[26]))
	D = cn + 1
	*(*int32)(unsafe.Add(a, _consts[26])) = D
	bb = *(*int32)(unsafe.Add(a, _consts[27]))
	bc = base.B2i32(uint32(D) <= uint32(bb))
	if uint32(D) <= uint32(bb) {
		av = D
		c = x
		aw = bc
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = D
	av = D
	c = x
	aw = bc
	goto c
aA:
	*(*int32)(unsafe.Add(a, _consts[25])) = aQ
	goto aB
J:
	cp = *(*int32)(unsafe.Add(a, _consts[17]))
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
	cM = *(*int32)(unsafe.Add(a, _consts[16]))
	aB = base.B2i32(cM == bl)
	aC = bl
	goto af
ag:
	if aB != 0 {
		bo = aB
		bp = F
		goto am
	}
	cO = *(*int32)(unsafe.Add(a, _consts[24]))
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
	cT = 28492568
	cU = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = cU - aT
	cV = 28492604
	cW = *(*int32)(unsafe.Add(a, _consts[26]))
	bm = cW - 1
	*(*int32)(unsafe.Add(a, _consts[26])) = bm
	bn = bm
	goto al
an:
	cY = *(*int32)(unsafe.Add(a, _consts[28]))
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
func Fn3962(m *base.Module, l0 int32, l1 int32) int32 {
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
	bN = Fn2323(m, 25201237, ac)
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
	bT = Fn3723(m, ae, 25369819, ad)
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
	bZ = Fn2349(m, af, z, -1, 128, aU, ag, aU)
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
	b2 = *(*int32)(unsafe.Add(a, _consts[16]))
	ah = base.B2i32(b2 == 0)
	goto z
A:
	if ah != 0 {
		aZ = ah
		H = C
		goto G
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[24]))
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
	b9 = 28492568
	aV = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = aV - au
	ca = 28492604
	cb = *(*int32)(unsafe.Add(a, _consts[26]))
	aW = cb - 1
	*(*int32)(unsafe.Add(a, _consts[26])) = aW
	aX = aW
	aY = aV
	goto F
H:
	cd = *(*int32)(unsafe.Add(a, _consts[28]))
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
	ci = Fn2350(m, A)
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
	dr = Fn2351(m, A, 0)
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
	cu = Fn2356(m, d)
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
	cz = Fn2356(m, d)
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
	cD = Fn2323(m, 25201477, h)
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
	cH = Fn2356(m, 0)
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
	cL = Fn3745(m, e)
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
	cQ = Fn2356(m, d)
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
	cU = *(*int32)(unsafe.Add(a, _consts[30]))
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
	cZ = Fn2296(m)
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
	c4 = Fn2302(m, Y)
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
	dc = Fn2356(m, d)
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
func Fn4047(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, bs, bt, bu, bv, bw, K, bx, by, bz, bA, bB, b, T, aH, aI int32
	var aJ, bC, bD, bE, bF, bG, bH, bI, h, bJ, bK, aK, an, bL, U, V int32
	var x, d, L, aL, bM, j, ao, bN, aM, bO, ap, aN, aO, bP, bQ, aP int32
	var W, aQ, bR, e, aq, bS, aR, bT, bU, aS, aT, aU, C, k, aV, bV int32
	var N, ar, X, Y, bW, aW, bX, bY, O, f, bZ, Z, P, aa, b0, aX int32
	var b1, aY, b2, b3, b4, b5, aZ, as, a0, b6, at, a1, b7, a2, b8, b9 int32
	var y, a3, ab, ac, ca, cb, cc, cd, ce, cf, a4, cg, ch, l, ad, ci int32
	var cj, ck, cl, cm, cn, co, a5, cp, ae, a6, cq, au, a7, cr, a8, cs int32
	var ct, av, a9, ba, aw, bb, cu, bc, ax, cv, bd, cw, cx, cy, cz, cA int32
	var cB, cC, be, cD, cE, cF, cG, cH, n, z, g, cI, af, D, Q, cJ int32
	var bf, cK, cL, cM, cN, cO, R, w, E, cP, bg, ay, cQ, cR, ag, az int32
	var A, cS, F, bh, cT, ah, bi, cU, cV, bj, cW, cX, aA, aB, ai, bk int32
	var cY, aC, bl, cZ, c0, bm, c1, c2, aD, bn, bo, aj, bp, c3, bq, ak int32
	var aE, c4, c5, B, G, H, I, c6, br, aF, aG, al, c7, c8, am, c9 int32
	var da, db, i, o, p, q, dc, dd, de, r, s, t, u, v, df, dg int32
	var dh, di, dj, dk, S, dl, dm, dn int32
	J = 0
	bs = m.G1
	if bs == 2 {
		goto p
	}
	b = l0
	T = l1
	aH = J
	aI = J
	aJ = J
q:
	bC = m.G1
	if bC == 2 {
		goto r
	}
	h = J
s:
	bJ = m.G1
	if bJ == 0 {
		goto t
	}
	V = T
	x = aH
	d = aI
	L = aJ
	aL = J
u:
	bM = m.G1
	if bM == 0 {
		goto v
	}
	j = V
	ao = aL
w:
	bN = m.G1
	if bN == 0 {
		goto x
	}
	W = x
	aQ = ao
y:
	bR = m.G1
	if bR == 0 {
		goto z
	}
	C = j
	k = W
	aV = aQ
A:
	bV = m.G1
	if bV == 0 {
		goto B
	}
	X = C
	Y = d
C:
	bW = m.G1
	aW = 0
	if base.B2i32(bW == aW)|base.B2i32(h == aW) != 0 {
		goto D
	}
E:
	bY = m.G1
	if bY == 0 {
		goto F
	}
	O = X
	f = Y
G:
	bZ = m.G1
	if bZ == 0 {
		goto H
	}
	P = O
	aa = k
I:
	b0 = m.G1
	if P != 0 {
		goto J
	}
	aX = 1
K:
	if aX != 0 {
		goto L
	}
M:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(h == 2) != 0 {
		goto N
	}
O:
	b5 = m.G1
	if b5 == 0 {
		goto P
	}
	ab = P
	ac = aa
Q:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(h == 3) != 0 {
		goto R
	}
S:
	cH = m.G1
	if cH == 0 {
		B = b
		G = ab
		H = ac
		I = f
		goto c
	}
	n = ab
	z = ac
	g = f
d:
	cI = m.G1
	if cI == 0 {
		goto T
	}
	D = n
	Q = z
U:
	cJ = m.G1
	if D != 0 {
		goto V
	}
	bf = 1
W:
	if bf != 0 {
		goto X
	}
Y:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 5) != 0 {
		goto Z
	}
aa:
	cO = m.G1
	if cO == 0 {
		ag = D
		az = Q
		A = g
		goto h
	}
	R = D
	w = Q
	E = g
ab:
	cP = m.G1
	if cP == 0 {
		goto ac
	}
	ay = R
ad:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(h == 6) != 0 {
		goto ae
	}
af:
	ag = ay
	az = w
	A = E
h:
	cS = m.G1
	if cS == 0 {
		goto ag
	}
	ak = ag
	aE = az
ah:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(h == 7) != 0 {
		goto ai
	}
aj:
	B = b
	G = ak
	H = aE
	I = A
c:
	c6 = m.G1
	if c6 == 0 {
		goto ak
	}
	br = B
	aF = G
	aG = H
	al = I
al:
	c7 = m.G1
	if c7 == 0 {
		goto am
	}
	am = br
an:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(h == 8) != 0 {
		goto ao
	}
ap:
	db = m.G1
	if db == 0 {
		goto aq
	}
	i = am
	o = aF
	p = aG
	q = al
b:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(h == 9) != 0 {
		goto ar
	}
as:
	de = m.G1
	if de == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 20
	bw = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	by = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(K)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(K)+16))
	b = bx
	T = by
	aH = bz
	aI = bA
	aJ = bB
	goto q
a:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = v
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(S))) = r
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = L
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 20
	m.StepsLeft = c
	return 0
r:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	h = bI
	goto s
t:
	bK = m.G0
	aK = bK - 16
	m.G0 = aK
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if an&8192 != 0 {
		goto au
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b+12)))
	U = bL
av:
	V = base.B2i32(536870911-T < U)
	x = an
	d = U + T
	L = aK
	aL = U
	goto u
au:
	U = int32(uint32(an)>>15) & 127
	goto av
v:
	if V != 0 {
		br = b
		aF = V
		aG = x
		al = d
		goto al
	}
	j = b & 3
	ao = base.B2i32(x&4096 == 0)
	goto w
x:
	if ao != 0 {
		R = j
		w = x
		E = d
		goto ab
	}
	if b == 0 {
		goto e
	}
	if j != 0 {
		goto e
	}
	if x&31 != 26 {
		goto e
	}
	if x&127002 == 53274 {
		goto e
	}
	if x&131072 != 0 {
		goto aw
	}
	aM = 1610612736
ax:
	ap = aM
ay:
	aN = 66584576
	aO = base.B2i32(ap&aN == aN)
	if aO == 0 {
		goto az
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(bP+16))))
	aP = bQ - 12
aA:
	W = base.B2i32(d <= int32(uint32(aP)>>2))
	aQ = aO
	goto y
e:
	bO = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ap = bO
	goto ay
aw:
	aM = 1879048193
	goto ax
az:
	aP = int32(uint32(ap)>>17) & 508
	goto aA
z:
	if W != 0 {
		n = j
		z = W
		g = d
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if e == 0 {
		n = j
		z = e
		g = d
		goto d
	}
	if e&3 != 0 {
		n = j
		z = e
		g = d
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq&2048 != 0 {
		n = j
		z = e
		g = d
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if bS != 1 {
		n = j
		z = e
		g = d
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if aq&8192 != 0 {
		goto aB
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e+20)))
	bU = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aS = aR - bT
	aT = bU
aC:
	aU = 0
	C = base.B2i32(j == aU) & base.B2i32(b != aU)
	k = e
	aV = base.B2i32(aT < d+aS>>2)
	goto A
aB:
	aS = aR - e - 12
	aT = int32(uint32(aq)>>15) & 127
	goto aC
B:
	if aV != 0 {
		O = C
		f = d
		goto G
	}
	if C == 0 {
		i = b
		o = C
		p = k
		q = d
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N&2048 != 0 {
		i = b
		o = C
		p = k
		q = N
		goto b
	}
	ar = base.B2i32(N&16415 == 16389)
	if ar != 0 {
		X = ar
		Y = N
		goto C
	}
	B = k
	G = ar
	H = k
	I = N
	goto c
D:
	m.StepsLeft = c - 1
	Fn9598(m, b)
	a = m.M
	c = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		r = b
		s = X
		t = k
		u = Y
		v = 0
		goto a
	}
	goto E
F:
	B = k
	G = X
	H = k
	I = Y
	goto c
H:
	if O == 0 {
		i = b
		o = O
		p = k
		q = f
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if Z&2048 != 0 {
		i = b
		o = O
		p = Z
		q = f
		goto b
	}
	P = base.B2i32(Z&16415 != 16389)
	aa = Z
	goto I
J:
	aX = b0
	goto K
L:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(h == 1) != 0 {
		goto aD
	}
aE:
	goto M
aD:
	m.StepsLeft = c - 1
	Fn9598(m, b)
	a = m.M
	c = m.StepsLeft
	aY = 1
	b2 = m.G1
	if b2 == aY {
		r = b
		s = P
		t = aa
		u = f
		v = aY
		goto a
	}
	goto aE
N:
	m.StepsLeft = c - 1
	Fn4019(m, b)
	a = m.M
	c = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		r = b
		s = P
		t = aa
		u = f
		v = 2
		goto a
	}
	goto O
P:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if aZ&8192 != 0 {
		goto aF
	}
	if aZ&16777216 != 0 {
		goto aG
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	y = b9
i:
	a3 = base.B2i32(f <= y-y>>6)
	if f <= y-y>>6 {
		B = b
		G = a3
		H = y
		I = f
		goto c
	}
	ab = a3
	ac = y
	goto Q
aF:
	if b == 0 {
		goto f
	}
	if b&3 != 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if as&31 != 26 {
		goto f
	}
	if as&127002 == 53274 {
		goto f
	}
	if as&131072 != 0 {
		goto aH
	}
	a0 = 1610612736
aI:
	at = a0
aJ:
	a1 = 66584576
	if at&a1 != a1 {
		goto aK
	}
	m.StepsLeft = c - 1
	b7 = Fn5660(m, b)
	a = m.M
	c = m.StepsLeft
	a2 = b7 - 12
aL:
	y = int32(uint32(a2) >> 2)
	goto i
f:
	b6 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	at = b6
	goto aJ
aH:
	a0 = 1879048193
	goto aI
aK:
	a2 = int32(uint32(at)>>17) & 508
	goto aL
aG:
	b8 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	y = b8
	goto i
R:
	cb = m.G1
	if cb == 2 {
		goto aM
	}
	l = b
	ad = f
aN:
	ci = m.G1
	if ci == 2 {
		goto aO
	}
	a5 = 0
aP:
	cp = m.G1
	if cp == 0 {
		goto aQ
	}
	ax = ad
aR:
	cv = m.G1
	bd = 0
	if base.B2i32(cv == bd)|base.B2i32(a5 == bd) != 0 {
		goto aS
	}
j:
	cG = m.G1
	if cG == 1 {
		r = b
		s = ab
		t = ac
		u = f
		v = 3
		goto a
	}
	goto S
aM:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 8
	cf = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(a4)))
	ch = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	l = cg
	ad = ch
	goto aN
aT:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(be))) = l
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = ax
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 8
	goto j
aO:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	a5 = co
	goto aP
aQ:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if ae&8192 != 0 {
		goto aU
	}
	if ae&16777216 != 0 {
		goto aV
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l+16)))
	av = ct
k:
	a9 = base.I32_div_s(av, int32(2))
	ba = 16
	if ba < a9 {
		goto aW
	}
	aw = ba
aX:
	bb = 536870911 - ad
	cu = base.I32_div_s(bb, int32(2))
	if aw < bb {
		goto aY
	}
	bc = cu
aZ:
	ax = bc + ad
	goto aR
aU:
	if l == 0 {
		goto g
	}
	if l&3 != 0 {
		goto g
	}
	if ae&31 != 26 {
		goto g
	}
	if ae&131072 != 0 {
		goto a0
	}
	a6 = 1610612736
a1:
	au = a6
a2:
	a7 = 66584576
	if au&a7 != a7 {
		goto a3
	}
	m.StepsLeft = c - 1
	cr = Fn5660(m, l)
	a = m.M
	c = m.StepsLeft
	a8 = cr - 12
a4:
	av = int32(uint32(a8) >> 2)
	goto k
g:
	cq = *(*int32)(unsafe.Add(a, uint32(l+8)))
	au = cq
	goto a2
a0:
	a6 = 1879048193
	goto a1
a3:
	a8 = int32(uint32(au)>>17) & 508
	goto a4
aV:
	cs = *(*int32)(unsafe.Add(a, uint32(l+12)))
	av = cs
	goto k
aW:
	aw = a9
	goto aX
aY:
	bc = aw
	goto aZ
aS:
	m.StepsLeft = c - 1
	Fn4044(m, l, ax)
	a = m.M
	c = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto aT
	}
	goto j
T:
	if b == 0 {
		i = b
		o = n
		p = z
		q = g
		goto b
	}
	if n != 0 {
		i = b
		o = n
		p = z
		q = g
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if af&2048 != 0 {
		i = b
		o = n
		p = af
		q = g
		goto b
	}
	D = base.B2i32(af&16415 != 16389)
	Q = af
	goto U
V:
	bf = cJ
	goto W
X:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(h == 4) != 0 {
		goto a5
	}
a6:
	goto Y
a5:
	m.StepsLeft = c - 1
	Fn9598(m, b)
	a = m.M
	c = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		r = b
		s = D
		t = Q
		u = g
		v = 4
		goto a
	}
	goto a6
Z:
	m.StepsLeft = c - 1
	Fn4019(m, b)
	a = m.M
	c = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		r = b
		s = D
		t = Q
		u = g
		v = 5
		goto a
	}
	goto aa
ac:
	if b == 0 {
		i = b
		o = R
		p = w
		q = E
		goto b
	}
	if w&2048|R != 0 {
		i = b
		o = R
		p = w
		q = E
		goto b
	}
	bg = base.B2i32(w&16415 != 16389)
	if w&16415 != 16389 {
		ag = bg
		az = w
		A = E
		goto h
	}
	ay = bg
	goto ad
ae:
	m.StepsLeft = c - 1
	Fn9598(m, b)
	a = m.M
	c = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		r = b
		s = ay
		t = w
		u = E
		v = 6
		goto a
	}
	goto af
ag:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F&8192 != 0 {
		goto a7
	}
	if F&16777216 != 0 {
		goto a8
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aA = F
	aB = cX
l:
	if A <= aB {
		B = b
		G = ag
		H = aA
		I = A
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai&8192 != 0 {
		goto a9
	}
	if ai&16777216 != 0 {
		goto ba
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aD = c2
m:
	bn = base.I32_div_s(aD, int32(2))
	bo = 16
	if bo < bn {
		goto bb
	}
	aj = bo
bc:
	bp = 536870911 - A
	c3 = base.I32_div_s(bp, int32(2))
	if aj < bp {
		goto bd
	}
	bq = c3
be:
	ak = A + bq
	aE = aj
	goto ah
a7:
	if b&3 != 0 {
		goto n
	}
	if F&31 != 26 {
		goto n
	}
	if F&131072 != 0 {
		goto bf
	}
	bh = 1610612736
bg:
	ah = bh
bh:
	bi = 66584576
	if ah&bi != bi {
		goto bi
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(cU+16))))
	bj = cV - 12
bj:
	aA = ah
	aB = int32(uint32(bj) >> 2)
	goto l
n:
	cT = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ah = cT
	goto bh
bf:
	bh = 1879048193
	goto bg
bi:
	bj = int32(uint32(ah)>>17) & 508
	goto bj
a8:
	cW = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aA = F
	aB = cW
	goto l
a9:
	if b&3 != 0 {
		goto o
	}
	if ai&31 != 26 {
		goto o
	}
	if ai&131072 != 0 {
		goto bk
	}
	bk = 1610612736
bl:
	aC = bk
bm:
	bl = 66584576
	if aC&bl != bl {
		goto bn
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(cZ+16))))
	bm = c0 - 12
bo:
	aD = int32(uint32(bm) >> 2)
	goto m
o:
	cY = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aC = cY
	goto bm
bk:
	bk = 1879048193
	goto bl
bn:
	bm = int32(uint32(aC)>>17) & 508
	goto bo
ba:
	c1 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aD = c1
	goto m
bb:
	aj = bn
	goto bc
bd:
	bq = aj
	goto be
ai:
	m.StepsLeft = c - 1
	Fn4044(m, b, ak)
	a = m.M
	c = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		r = b
		s = ak
		t = aE
		u = A
		v = 7
		goto a
	}
	goto aj
ak:
	m.G0 = L + 16
	m.StepsLeft = c
	return B
am:
	*(*int32)(unsafe.Add(a, uint32(L))) = al
	c8 = *(*int32)(unsafe.Add(a, _consts[31]))
	am = c8
	goto an
ao:
	m.StepsLeft = c - 1
	Fn5099(m, am, 25253059, L)
	a = m.M
	c = m.StepsLeft
	da = m.G1
	if da == 1 {
		r = am
		s = aF
		t = aG
		u = al
		v = 8
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	m.StepsLeft = c - 1
	Fn5243(m, i)
	a = m.M
	c = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		r = i
		s = o
		t = p
		u = q
		v = 9
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cH = *(*int32)(unsafe.Add(a, _consts[32]))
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
	cJ = Fn4236(m, Z, H, G)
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
	cW = Fn4333(m, ag, ah)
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
	c1 = *(*int32)(unsafe.Add(a, _consts[32]))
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
	c3 = Fn4236(m, aj, h, 0)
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
	Fn4253(m, l)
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
	dd = *(*int32)(unsafe.Add(a, _consts[33]))
	be = dd
	goto H
I:
	m.StepsLeft = b - 1
	Fn5099(m, be, 25252915, 0)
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
func Fn4472(m *base.Module, l0 int32) int32 {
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
	dI = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(B)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(B)+20))
	dL = *(*int32)(unsafe.Add(a, uint32(B)+24))
	dM = *(*int32)(unsafe.Add(a, uint32(B)+28))
	dN = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d = dH
	bT = dO
	V = dN
	F = dI
	r = dJ
	bU = dK
	al = dL
	bf = dM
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
	d4 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bY = d3
	bZ = d7
	b0 = d4
	bh = d6
	am = d5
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
	eh = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	ei = Fn5818(m, 24)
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
	el = Fn5665(m, X, 8199, 24)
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
	m.StepsLeft = b - 1
	b4 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = b4
	ar = b4
	goto aI
aJ:
	m.StepsLeft = b - 1
	eq = Fn5664(m, ar, aq, 7, 24)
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
	eu = Fn5762(m, 0, 4)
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
	e2 = *(*int32)(unsafe.Add(a, _consts[35]))
	at = e2
	au = cg
	goto a3
a4:
	if at == 0 {
		goto ba
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[36]))
	if e4 == 0 {
		bs = at
		goto k
	}
	m.StepsLeft = b - 1
	ch = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = ch
	av = ch
	goto a5
ba:
	bs = 28502544
	goto k
a6:
	m.StepsLeft = b - 1
	e6 = Fn11228(m, av)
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
	fq = Fn9464(m, aa, ay, ab)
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
	fQ = *(*int32)(unsafe.Add(a, _consts[35]))
	aF = fQ
	aG = cB
	goto bj
bk:
	if aF == 0 {
		goto bq
	}
	fS = *(*int32)(unsafe.Add(a, _consts[36]))
	if fS == 0 {
		bx = aF
		goto n
	}
	m.StepsLeft = b - 1
	cC = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = cC
	aH = cC
	goto bl
bq:
	bx = 28502544
	goto n
bm:
	m.StepsLeft = b - 1
	fU = Fn11228(m, aH)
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
	ge = Fn9464(m, ad, aK, ae)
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
	gH = *(*int32)(unsafe.Add(a, _consts[35]))
	aS = gH
	aT = cY
	goto ci
cj:
	if aS == 0 {
		goto cp
	}
	gJ = *(*int32)(unsafe.Add(a, _consts[36]))
	if gJ == 0 {
		bH = aS
		goto s
	}
	m.StepsLeft = b - 1
	cZ = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = cZ
	aU = cZ
	goto ck
cp:
	bH = 28502544
	goto s
cl:
	m.StepsLeft = b - 1
	gL = Fn11228(m, aU)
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
	g6 = Fn9464(m, ag, aX, ah)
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
	hg = Fn4046(m, e, a3)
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
	hC = *(*int32)(unsafe.Add(a, _consts[35]))
	a5 = hC
	a6 = do
	goto cy
cz:
	if a5 == 0 {
		goto cF
	}
	hE = *(*int32)(unsafe.Add(a, _consts[36]))
	if hE == 0 {
		bN = a5
		goto v
	}
	m.StepsLeft = b - 1
	dp = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = dp
	a7 = dp
	goto cA
cF:
	bN = 28502544
	goto v
cB:
	m.StepsLeft = b - 1
	hG = Fn11228(m, a7)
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
	h0 = Fn9464(m, aj, ba, ak)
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
func Fn5179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, er, es, et, eu, ev, z, ew, ex, ey, ez, eA, eB, eC, eD, eE int32
	var d, p, c, ci, al, am, cj, ck, cl, eF, eG, eH, eI, eJ, eK, eL int32
	var e, eM, eN, cm, a0, cn, co, R, eO, eP, an, q, ao, L, eQ, cp int32
	var cq, eR, eS, eT, eU, eV, a1, eW, eX, eY, S, a2, cr, eZ, e0, e1 int32
	var e2, e3, e4, e5, cs, e6, T, e7, ct, cu, e8, e9, ap, fa, cv, fb int32
	var fc, aq, fd, fe, ff, fg, fh, fi, a3, fj, fk, fl, a4, fm, t, fn int32
	var fo, cw, a5, cx, fp, w, fq, a6, fr, fs, ft, fu, fv, a7, fw, fx int32
	var fy, U, cy, cz, fz, fA, fB, fC, fD, fE, fF, cA, fG, fH, fI, a8 int32
	var a9, fJ, cB, cC, fK, fL, cD, fM, fN, fO, fP, fQ, fR, fS, ba, fT int32
	var fU, fV, cE, cF, fW, ar, fX, V, fY, fZ, f0, bb, f1, bc, f2, f3 int32
	var f4, f5, f6, bd, f7, f8, f9, W, cG, cH, ga, gb, gc, gd, ge, gf int32
	var gg, cI, gh, gi, gj, be, bf, gk, cJ, cK, gl, gm, cL, gn, gp, gq int32
	var gr, gs, gt, gu, bg, gv, gw, gx, cM, gy, as, gz, X, gA, gB, gC int32
	var bh, gD, bi, gE, gF, gG, gH, gI, bj, gJ, gK, gL, Y, cN, cO, gM int32
	var gN, gO, gP, gQ, gR, gS, cP, gT, gU, gV, bk, bl, gW, cQ, cR, gX int32
	var gY, cS, gZ, g0, g1, g2, g3, g4, g5, bm, g6, g7, g8, cT, g9, at int32
	var ha, s, hb, hc, hd, bn, he, bo, hf, hg, hh, hi, hj, bp, hk, hl int32
	var hm, H, cU, cV, hn, ho, hp, hq, hr, hs, ht, bq, hu, hv, cW, br int32
	var au, hw, hx, av, hy, cX, hz, hA, bs, hB, hC, aw, hD, cY, hE, hF int32
	var bt, hG, cZ, c0, c1, c2, hH, hI, hJ, hK, hL, hM, bu, hN, hO, hP int32
	var hQ, hR, c3, Z, hS, hT, ax, u, hU, c4, hV, hW, hX, hY, hZ, bv int32
	var h0, h1, h2, aa, bw, c5, h3, h4, h5, h6, h7, h8, h9, c6, ia, ab int32
	var ib, c7, c8, ic, id, ay, ie, c9, ig, ih, az, ii, ij, ik, il, im int32
	var in, bx, io, ip, iq, by, ir, ac, is, x, it, iu, iv, da, bz, db int32
	var iw, ix, ad, ae, iy, aA, iz, iA, iB, iC, iD, C, iE, iF, iG, iH int32
	var iI, iJ, iK, iL, bA, bB, bC, bD, bE, dc, dd, de, iM, iN, iO, iP int32
	var iQ, iR, iS, df, iT, iU, bF, bG, iV, iW, dg, aB, bH, bI, bJ, iX int32
	var dh, iY, iZ, di, i0, i1, i2, i3, i4, i5, i6, D, i7, i8, i9, dj int32
	var ja, bK, jb, r, bL, y, jc, aC, jd, dk, je, dl, bM, dm, jf, dn int32
	var do, A, aD, jg, bN, jh, ji, jj, jk, jl, dp, jm, jn, N, dq, jo int32
	var jp, jq, jr, js, jt, ju, bO, jv, dr, aE, ds, jw, aF, jx, dt, jy int32
	var jz, bP, jA, af, du, jB, jC, bQ, jD, jE, dv, jF, dw, jG, dx, dy int32
	var dz, jH, jI, jJ, jK, jL, jM, dA, jN, jO, jP, bR, jQ, E, jR, dB int32
	var jS, jT, I, jU, bS, jV, jW, jX, jY, jZ, aG, j0, j1, j2, j3, bT int32
	var aH, dC, dD, j4, j5, j6, j7, j8, j9, ka, dE, kb, kc, bU, bV, aI int32
	var kd, dF, ke, kf, dG, kg, kh, dH, ki, kj, kk, kl, km, kn, aJ, ko int32
	var kp, kq, dI, kr, J, ks, kt, bW, ku, kv, kw, kx, ky, aK, kz, kA int32
	var kB, kC, O, aL, dJ, dK, kD, kE, kF, kG, kH, kI, kJ, bX, kK, kL int32
	var dL, ag, K, kM, kN, dM, kO, kP, dN, aM, kQ, dO, kR, kS, bY, bZ int32
	var kT, dP, kU, kV, dQ, dR, dS, dT, kW, kX, kY, kZ, k0, k1, aN, k2 int32
	var k3, k4, dU, k5, dV, k6, ah, dW, b0, k7, dX, dY, b1, b2, b3, k8 int32
	var dZ, d0, d1, P, k9, d2, ai, la, lb, aO, aP, Q, lc, b4, ld, le int32
	var lf, lg, lh, aQ, li, lj, lk, ll, aR, b5, b6, b7, lm, ln, lo, lp int32
	var lq, lr, ls, lt, d3, d4, lu, lv, d5, lw, lx, ly, lz, lA, lB, lC int32
	var aS, lD, lE, lF, d6, lG, v, lH, aT, lI, lJ, d7, d8, lK, b8, b9 int32
	var lL, d9, lM, lN, lO, lP, lQ, lR, lS, F, lT, lU, lV, lW, lX, lY int32
	var lZ, ea, l3, eb, l4, l5, l6, ec, l7, l8, ed, ee, l9, ma, mb, mc int32
	var md, me, ef, mf, mg, mh, mi, mj, eg, mk, eh, aj, ml, aU, mm, mn int32
	var mo, ei, ej, ek, ca, el, em, mp, ak, aV, aW, aX, aY, mq, cb, mr int32
	var ms, mt, mu, mv, cc, mw, mx, my, aZ, cd, ce, mz, mA, mB, mC, mD int32
	var mE, mF, cf, mG, en, mH, mI, cg, mJ, eo, mK, mL, ep, eq, mM, mN int32
	var mO, mP, mQ, mR, ch, mS, mT, mU, mV, mW, f, g, h, i, j, k int32
	var l, n, o, mX, mY, mZ, m0, m1, m2, B, m3, m4, m5 int32
	G = 0
	er = m.G1
	if er == 2 {
		goto E
	}
	d = l0
	p = l1
	c = l2
	ci = G
	al = G
	am = G
	cj = G
	ck = G
	cl = G
F:
	eF = m.G1
	if eF == 2 {
		goto G
	}
	e = G
H:
	eM = m.G1
	if eM == 0 {
		goto I
	}
	an = ci
	q = cj
	ao = ck
	L = cl
J:
	eQ = m.G1
	cp = 0
	if base.B2i32(eQ == cp)|base.B2i32(e == cp) != 0 {
		goto K
	}
	t = ao
L:
	fn = m.G1
	if fn == 0 {
		goto M
	}
	w = an
N:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(e == 1) != 0 {
		goto O
	}
	ar = al
P:
	fX = m.G1
	if fX != 0 {
		goto Q
	}
	V = L + 12
R:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(e == 2) != 0 {
		goto S
	}
	bb = ar
T:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(e == 3) != 0 {
		goto U
	}
	as = bb
V:
	gz = m.G1
	if gz != 0 {
		goto W
	}
	X = L + 12
X:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(e == 4) != 0 {
		goto Y
	}
	bh = as
Z:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(e == 5) != 0 {
		goto aa
	}
	at = bh
ab:
	ha = m.G1
	if ha != 0 {
		goto ac
	}
	s = L + 12
ad:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(e == 6) != 0 {
		goto ae
	}
	bn = at
af:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(e == 7) != 0 {
		goto ag
	}
ah:
	hR = m.G1
	if hR == 0 {
		goto ai
	}
	ax = w
	u = bn
aj:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(e == 8) != 0 {
		goto ak
	}
	ac = ax
al:
	is = m.G1
	if is != 0 {
		goto am
	}
	x = base.B2i32(t == 0)
an:
	it = m.G1
	if it == 0 {
		goto ao
	}
	ad = ac
	ae = q
ap:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(e == 9) != 0 {
		goto aq
	}
	bK = c
ar:
	jb = m.G1
	if jb == 0 {
		ej = d
		ek = p
		ca = bK
		el = ad
		em = ae
		goto as
	}
	r = bK
	bL = ad
	y = ae
l:
	jc = m.G1
	if jc != 0 {
		goto at
	}
	aC = base.B2i32(d <= 0)
au:
	jd = m.G1
	if jd == 0 {
		goto av
	}
	A = p
	aD = aC
aw:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(e == 10) != 0 {
		goto ax
	}
	E = aD
ay:
	jR = m.G1
	if jR == 0 {
		goto az
	}
	I = d
aA:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(e == 11) != 0 {
		goto aB
	}
	J = E
aC:
	ks = m.G1
	if ks == 0 {
		goto aD
	}
aE:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(e == 12) != 0 {
		goto aF
	}
	dV = I
aG:
	k6 = m.G1
	if k6 == 0 {
		goto aH
	}
	ah = dV
	dW = A
	b0 = J
aI:
	k7 = m.G1
	if k7 == 0 {
		goto aJ
	}
	dY = dW
aK:
	b1 = ah
	b2 = dY
	b3 = b0
m:
	k8 = m.G1
	if k8 != 0 {
		goto aL
	}
	dZ = 0
aM:
	d0 = b1
	d1 = b2
	P = dZ
aN:
	k9 = m.G1
	if k9 == 0 {
		goto aO
	}
	aO = d0
	aP = d1
	Q = y
aP:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(e == 13) != 0 {
		goto aQ
	}
	v = r
aR:
	lH = m.G1
	if lH != 0 {
		goto aS
	}
	aT = base.B2i32(v == 10)
aT:
	lI = m.G1
	if lI == 0 {
		goto aU
	}
	b9 = aO
aV:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(e == 14) != 0 {
		goto aW
	}
	eh = b9
aX:
	aj = eh
n:
	ml = m.G1
	if ml != 0 {
		goto aY
	}
	aU = base.B2i32(P&-3 != 0)
aZ:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(e == 15) != 0 {
		goto a0
	}
	ei = v
a1:
	ej = aj
	ek = aU
	ca = ei
	el = P
	em = Q
as:
	mp = m.G1
	if mp == 0 {
		goto a2
	}
	ak = ej
	aV = ek
	aW = ca
	aX = el
	aY = em
e:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(e == 16) != 0 {
		goto a3
	}
a4:
	mW = m.G1
	if mW == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 36
	ev = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(z)))
	ex = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(z)+16))
	eA = *(*int32)(unsafe.Add(a, uint32(z)+20))
	eB = *(*int32)(unsafe.Add(a, uint32(z)+24))
	eC = *(*int32)(unsafe.Add(a, uint32(z)+28))
	eD = *(*int32)(unsafe.Add(a, uint32(z)+32))
	eE = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d = ew
	p = eE
	c = ex
	ci = ey
	al = ez
	am = eA
	cj = eB
	ck = eC
	cl = eD
	goto F
a:
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = o
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 4
	m2 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = L
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 + 36
	m.StepsLeft = b
	return 0
G:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	e = eL
	goto H
I:
	eN = m.G0
	cm = eN - 16
	m.G0 = cm
	a0 = 0
	cn = base.B2i32(c == a0) | base.B2i32(c&3 != a0)
	if cn == a0 {
		goto a6
	}
	switch c {
	case 0:
		R = 28518452
		goto b
	default:
	case 2:
		goto a7
	case 6:
		goto a8
	}
	if c&1 != 0 {
		goto a9
	}
	co = 28520028
ba:
	R = co
b:
	eO = *(*int32)(unsafe.Add(a, _consts[37]))
	eP = *(*int32)(unsafe.Add(a, uint32(R)))
	an = eP
	q = cn
	ao = eO
	L = cm
	goto J
a6:
	R = c + 4
	goto b
a8:
	R = 28518448
	goto b
a7:
	R = 28518444
	goto b
a9:
	co = 28518380
	goto ba
K:
	cq = 0
	eR = m.G1
	if eR == 2 {
		goto bb
	}
	S = an
	a2 = ao
	cr = cq
bc:
	eZ = m.G1
	if eZ == 2 {
		goto bd
	}
	cs = cq
be:
	e6 = m.G1
	if e6 == 0 {
		goto bf
	}
	T = cr
bg:
	e7 = m.G1
	ct = 0
	if base.B2i32(e7 == ct)|base.B2i32(cs == ct) != 0 {
		goto bh
	}
	ap = S
bi:
	fa = m.G1
	if fa == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fm = m.G1
	if fm == 1 {
		f = d
		g = p
		h = c
		i = an
		j = al
		k = am
		l = q
		n = ao
		o = 0
		goto a
	}
	t = a4
	goto L
bb:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 12
	eV = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(a1)))
	eX = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	S = eW
	a2 = eX
	cr = eY
	goto bc
bk:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = cu
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = S
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = T
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 12
	a4 = 0
	goto f
bd:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	cs = e5
	goto be
bf:
	if S != 0 {
		T = 0
		goto bg
	}
	a4 = 1
	goto f
bh:
	cu = 0
	m.StepsLeft = b - 1
	e8 = Fn10906(m, S, a2, cu)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		goto bk
	}
	ap = e8
	goto bi
bj:
	if ap == 0 {
		aq = T
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	if cv == 0 {
		aq = T
		goto g
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if fb&15 == 7 {
		aq = T
		goto g
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = int32(uint32(fc)>>20) & 1
g:
	a4 = aq
	goto f
M:
	fo = m.G0
	cw = 16
	a5 = fo - cw
	m.G0 = a5
	m.StepsLeft = b - 1
	cx = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = cx
	fp = *(*int32)(unsafe.Add(a, uint32(cx+76)))
	m.G0 = a5 + cw
	w = fp
	goto N
O:
	a6 = 0
	fr = m.G1
	if fr == 2 {
		goto bl
	}
	U = 25183972
	cy = a6
	cz = a6
bm:
	fz = m.G1
	if fz == 2 {
		goto bn
	}
	cA = a6
bo:
	fG = m.G1
	if fG == 0 {
		goto bp
	}
	a8 = cy
	a9 = cz
bq:
	fJ = m.G1
	cB = 0
	if base.B2i32(fJ == cB)|base.B2i32(cA == cB) != 0 {
		goto br
	}
	cD = U
bs:
	fM = m.G1
	if fM == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cF = 1
	fW = m.G1
	if fW == cF {
		f = d
		g = p
		h = c
		i = w
		j = al
		k = am
		l = q
		n = t
		o = cF
		goto a
	}
	ar = cE
	goto P
bl:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 12
	fv = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(a7)))
	fx = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	U = fw
	cy = fy
	cz = fx
	goto bm
bu:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = cC
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = U
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = a8
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 12
	cE = 0
	goto o
bn:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	cA = fF
	goto bo
bp:
	m.StepsLeft = b - 1
	fH = Fn12754(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fI = Fn4676(m)
	a = m.M
	b = m.StepsLeft
	a8 = fH
	a9 = fI
	goto bq
br:
	cC = 0
	m.StepsLeft = b - 1
	fK = Fn10026(m, U, a8, a9, cC)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		goto bu
	}
	cD = fK
	goto bs
bt:
	cE = cD
	goto o
Q:
	V = am
	goto R
S:
	m.StepsLeft = b - 1
	fZ = Fn5315(m, 2539, ar, V)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		f = d
		g = p
		h = c
		i = w
		j = ar
		k = V
		l = q
		n = t
		o = 2
		goto a
	}
	bb = fZ
	goto T
U:
	bc = 0
	f2 = m.G1
	if f2 == 2 {
		goto bv
	}
	W = 25237242
	cG = bc
	cH = bc
bw:
	ga = m.G1
	if ga == 2 {
		goto bx
	}
	cI = bc
by:
	gh = m.G1
	if gh == 0 {
		goto bz
	}
	be = cG
	bf = cH
bA:
	gk = m.G1
	cJ = 0
	if base.B2i32(gk == cJ)|base.B2i32(cI == cJ) != 0 {
		goto bB
	}
	cL = W
bC:
	gn = m.G1
	if gn == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gy = m.G1
	if gy == 1 {
		f = d
		g = p
		h = c
		i = w
		j = bb
		k = V
		l = q
		n = t
		o = 3
		goto a
	}
	as = cM
	goto V
bv:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 12
	f6 = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	f8 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	W = f7
	cG = f9
	cH = f8
	goto bw
bE:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = cK
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = W
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = be
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 12
	cM = 0
	goto p
bx:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	cI = gg
	goto by
bz:
	m.StepsLeft = b - 1
	gi = Fn12754(m, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gj = Fn4676(m)
	a = m.M
	b = m.StepsLeft
	be = gi
	bf = gj
	goto bA
bB:
	cK = 0
	m.StepsLeft = b - 1
	gl = Fn10026(m, W, be, bf, cK)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		goto bE
	}
	cL = gl
	goto bC
bD:
	cM = cL
	goto p
W:
	X = V
	goto X
Y:
	m.StepsLeft = b - 1
	gB = Fn5315(m, 2539, as, X)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		f = d
		g = p
		h = c
		i = w
		j = as
		k = X
		l = q
		n = t
		o = 4
		goto a
	}
	bh = gB
	goto Z
aa:
	bi = 0
	gE = m.G1
	if gE == 2 {
		goto bF
	}
	Y = 25176141
	cN = bi
	cO = bi
bG:
	gM = m.G1
	if gM == 2 {
		goto bH
	}
	cP = bi
bI:
	gT = m.G1
	if gT == 0 {
		goto bJ
	}
	bk = cN
	bl = cO
bK:
	gW = m.G1
	cQ = 0
	if base.B2i32(gW == cQ)|base.B2i32(cP == cQ) != 0 {
		goto bL
	}
	cS = Y
bM:
	gZ = m.G1
	if gZ == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	g9 = m.G1
	if g9 == 1 {
		f = d
		g = p
		h = c
		i = w
		j = bh
		k = X
		l = q
		n = t
		o = 5
		goto a
	}
	at = cT
	goto ab
bF:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 12
	gI = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(bj)))
	gK = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	Y = gJ
	cN = gL
	cO = gK
	goto bG
bO:
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = cR
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 4
	g5 = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = Y
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = bk
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 12
	cT = 0
	goto q
bH:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	cP = gS
	goto bI
bJ:
	m.StepsLeft = b - 1
	gU = Fn12754(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gV = Fn4676(m)
	a = m.M
	b = m.StepsLeft
	bk = gU
	bl = gV
	goto bK
bL:
	cR = 0
	m.StepsLeft = b - 1
	gX = Fn10026(m, Y, bk, bl, cR)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		goto bO
	}
	cS = gX
	goto bM
bN:
	cT = cS
	goto q
ac:
	s = X
	goto ad
ae:
	m.StepsLeft = b - 1
	hc = Fn5315(m, 2539, at, s)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		f = d
		g = p
		h = c
		i = w
		j = at
		k = s
		l = q
		n = t
		o = 6
		goto a
	}
	bn = hc
	goto af
ag:
	bo = 0
	hf = m.G1
	if hf == 2 {
		goto bP
	}
	H = w
	cU = bo
	cV = bo
bQ:
	hn = m.G1
	if hn == 2 {
		goto bR
	}
	bq = bo
bS:
	hu = m.G1
	if hu == 0 {
		goto bT
	}
	br = cU
	au = cV
bU:
	hw = m.G1
	if hw == 0 {
		goto bV
	}
	av = br
bW:
	hy = m.G1
	cX = 0
	if base.B2i32(hy == cX)|base.B2i32(bq == cX) != 0 {
		goto bX
	}
	bs = av
bY:
	hB = m.G1
	if hB == 0 {
		goto bZ
	}
	aw = H
b0:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(bq == 1) != 0 {
		goto b1
	}
b2:
	hF = m.G1
	if hF == 0 {
		goto b3
	}
	bt = aw
r:
	hG = m.G1
	if hG == 0 {
		goto b4
	}
s:
	hQ = m.G1
	if hQ == 1 {
		f = d
		g = p
		h = c
		i = w
		j = bn
		k = s
		l = q
		n = t
		o = 7
		goto a
	}
	goto ah
bP:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 12
	hj = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = *(*int32)(unsafe.Add(a, uint32(bp)))
	hl = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	H = hk
	cU = hm
	cV = hl
	goto bQ
t:
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = c2
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 4
	hM = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = c0
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = au
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 12
	goto s
bR:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	bq = ht
	goto bS
bT:
	hv = m.G0
	cW = hv - 16
	m.G0 = cW
	br = base.B2i32(H == 2)
	au = cW
	goto bU
bV:
	if br != 0 {
		bt = H
		goto r
	}
	hx = *(*int32)(unsafe.Add(a, _consts[38]))
	av = hx
	goto bW
bX:
	m.StepsLeft = b - 1
	hz = Fn7675(m, H, av)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		c0 = H
		c1 = av
		c2 = 0
		goto t
	}
	bs = hz
	goto bY
bZ:
	if bs != 0 {
		bt = H
		goto r
	}
	hC = *(*int32)(unsafe.Add(a, _consts[39]))
	aw = hC
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn5099(m, aw, 25377961, 0)
	a = m.M
	b = m.StepsLeft
	cY = 1
	hE = m.G1
	if hE == cY {
		c0 = aw
		c1 = bs
		c2 = cY
		goto t
	}
	goto b2
b3:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	m.StepsLeft = b - 1
	cZ = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = cZ
	*(*int32)(unsafe.Add(a, uint32(cZ+76))) = bt
	m.G0 = au + 16
	goto s
ai:
	if q == 0 {
		goto b5
	}
	switch c {
	case 0:
		Z = 28518452
		goto c
	default:
	case 2:
		goto b6
	case 6:
		goto b7
	}
	if c&1 != 0 {
		goto b8
	}
	c3 = 28520028
b9:
	Z = c3
c:
	hS = *(*int32)(unsafe.Add(a, _consts[37]))
	hT = *(*int32)(unsafe.Add(a, uint32(Z)))
	ax = hT
	u = hS
	goto aj
b5:
	Z = c + 4
	goto c
b7:
	Z = 28518448
	goto c
b6:
	Z = 28518444
	goto c
b8:
	c3 = 28518380
	goto b9
ak:
	c4 = 0
	hV = m.G1
	if hV == 2 {
		goto ca
	}
	aa = ax
	bw = u
	c5 = c4
cb:
	h3 = m.G1
	if h3 == 2 {
		goto cc
	}
	c6 = c4
cd:
	ia = m.G1
	if ia == 0 {
		goto ce
	}
	ab = c5
cf:
	ib = m.G1
	c7 = 0
	if base.B2i32(ib == c7)|base.B2i32(c6 == c7) != 0 {
		goto cg
	}
	ay = aa
ch:
	ie = m.G1
	if ie == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ir = m.G1
	if ir == 1 {
		f = d
		g = p
		h = c
		i = ax
		j = u
		k = s
		l = q
		n = t
		o = 8
		goto a
	}
	ac = by
	goto al
ca:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 12
	hZ = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h0 = *(*int32)(unsafe.Add(a, uint32(bv)))
	h1 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	aa = h0
	bw = h1
	c5 = h2
	goto cb
cj:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = c8
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = aa
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = ab
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 12
	by = 0
	goto h
cc:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 4
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	c6 = h9
	goto cd
ce:
	if aa != 0 {
		ab = 0
		goto cf
	}
	by = 1
	goto h
cg:
	c8 = 0
	m.StepsLeft = b - 1
	ic = Fn10906(m, aa, bw, c8)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		goto cj
	}
	ay = ic
	goto ch
ci:
	if ay == 0 {
		az = ab
		goto i
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	if c9 == 0 {
		az = ab
		goto i
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	if ig&15 == 7 {
		az = ab
		goto i
	}
	ih = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = int32(uint32(ih)>>20) & 1
i:
	by = az
	goto h
am:
	x = t
	goto an
ao:
	if x != 0 {
		r = c
		bL = ac
		y = q
		goto l
	}
	if ac != 0 {
		r = c
		bL = ac
		y = q
		goto l
	}
	iu = *(*int32)(unsafe.Add(a, _consts[37]))
	iv = m.G0
	da = 16
	bz = iv - da
	m.G0 = bz
	m.StepsLeft = b - 1
	db = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = db
	iw = *(*int32)(unsafe.Add(a, uint32(db+8)))
	m.StepsLeft = b - 1
	ix = Fn10861(m, iw)
	a = m.M
	b = m.StepsLeft
	m.G0 = bz + da
	ad = iu
	ae = base.B2i32(ix != 0)
	goto ap
aq:
	aA = 0
	iz = m.G1
	if iz == 2 {
		goto ck
	}
	bA = c
	bB = ad
	bC = d
	bD = p
	bE = ae
	dc = aA
	dd = aA
	de = aA
cl:
	iM = m.G1
	if iM == 2 {
		goto cm
	}
	df = aA
cn:
	iT = m.G1
	if iT == 0 {
		goto co
	}
	aB = bE
	bH = dc
	bI = dd
	bJ = de
cp:
	iX = m.G1
	dh = 0
	if base.B2i32(iX == dh)|base.B2i32(df == dh) != 0 {
		goto cq
	}
	di = aB
cr:
	i0 = m.G1
	if i0 == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ja = m.G1
	if ja == 1 {
		f = d
		g = p
		h = c
		i = ad
		j = u
		k = s
		l = ae
		n = x
		o = 9
		goto a
	}
	bK = dj
	goto ar
ck:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 32
	iD = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(C)))
	iF = *(*int32)(unsafe.Add(a, uint32(C)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(C)+8))
	iH = *(*int32)(unsafe.Add(a, uint32(C)+12))
	iI = *(*int32)(unsafe.Add(a, uint32(C)+16))
	iJ = *(*int32)(unsafe.Add(a, uint32(C)+20))
	iK = *(*int32)(unsafe.Add(a, uint32(C)+24))
	iL = *(*int32)(unsafe.Add(a, uint32(C)+28))
	bA = iE
	bB = iF
	bC = iG
	bD = iH
	bE = iI
	dc = iL
	dd = iJ
	de = iK
	goto cl
ct:
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = 0
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 4
	i6 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = bI
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = bJ
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = bH
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 32
	dj = 0
	goto u
cm:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 4
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	df = iS
	goto cn
co:
	iU = m.G0
	bF = iU - 16
	m.G0 = bF
	bG = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = bG
	iV = *(*int32)(unsafe.Add(a, uint32(bG+8)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV+12)))
	if bE != 0 {
		goto cu
	}
	dg = 1
cv:
	aB = dg
	bH = iW
	bI = bF
	bJ = bG
	goto cp
cu:
	dg = 4
	goto cv
cq:
	m.StepsLeft = b - 1
	iY = Fn11102(m, bJ, bA, bB, bC, bD, aB, bH)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		goto ct
	}
	di = iY
	goto cr
cs:
	m.G0 = bI + 16
	dj = di
	goto u
at:
	aC = bL
	goto au
av:
	if aC != 0 {
		ah = d
		dW = p
		b0 = aC
		goto aI
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d<<2+p-4)))
	je = m.G0
	dl = 16
	bM = je - dl
	m.G0 = bM
	m.StepsLeft = b - 1
	dm = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = dm
	jf = *(*int32)(unsafe.Add(a, uint32(dm+8)))
	m.StepsLeft = b - 1
	dn = Fn10861(m, jf)
	a = m.M
	b = m.StepsLeft
	m.G0 = bM + dl
	do = base.B2i32(dn == 0)
	if dn == 0 {
		ak = d
		aV = do
		aW = r
		aX = dk
		aY = y
		goto e
	}
	A = do
	aD = dk
	goto aw
ax:
	bN = 0
	jh = m.G1
	if jh == 2 {
		goto cw
	}
	N = aD
	dq = bN
cx:
	jo = m.G1
	if jo == 2 {
		goto cy
	}
	bO = bN
cz:
	jv = m.G1
	if jv == 0 {
		goto cA
	}
	aE = dq
	ds = bN
cB:
	jw = m.G1
	if jw == 0 {
		goto cC
	}
	aF = aE
cD:
	jx = m.G1
	dt = 0
	if base.B2i32(jx == dt)|base.B2i32(bO == dt) != 0 {
		goto cE
	}
	bP = N
cF:
	jA = m.G1
	if jA == 0 {
		goto cG
	}
	af = bP
	du = aF
cH:
	jB = m.G1
	if jB == 0 {
		goto cI
	}
	bQ = du
cJ:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(bO == 1) != 0 {
		goto cK
	}
	dw = af
cL:
	jG = m.G1
	if jG == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	jQ = m.G1
	if jQ == 1 {
		f = d
		g = A
		h = r
		i = aD
		j = u
		k = s
		l = y
		n = x
		o = 10
		goto a
	}
	E = bR
	goto ay
cw:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 8
	jl = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(jl)))
	jm = *(*int32)(unsafe.Add(a, uint32(dp)))
	jn = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	N = jm
	dq = jn
	goto cx
v:
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = dz
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 4
	jM = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dx
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = dy
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + 8
	bR = 0
	goto j
cy:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 4
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	bO = ju
	goto cz
cA:
	dr = *(*int32)(unsafe.Add(a, uint32(N)))
	aE = dr
	ds = dr & 32768
	goto cB
cC:
	if ds != 0 {
		af = N
		du = aE
		goto cH
	}
	aF = int32(uint32(aE)>>16) & 15
	goto cD
cE:
	m.StepsLeft = b - 1
	jy = Fn6033(m, N, aF)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		dx = N
		dy = aF
		dz = 0
		goto v
	}
	bP = jy
	goto cF
cG:
	bR = bP
	goto j
cI:
	jC = *(*int32)(unsafe.Add(a, uint32(af+28)))
	bQ = jC
	goto cJ
cK:
	m.StepsLeft = b - 1
	jE = Fn6033(m, af, bQ)
	a = m.M
	b = m.StepsLeft
	dv = 1
	jF = m.G1
	if jF == dv {
		dx = af
		dy = bQ
		dz = dv
		goto v
	}
	dw = jE
	goto cL
cM:
	bR = dw
	goto j
az:
	dB = d - 1
	if dB != 0 {
		ak = dB
		aV = A
		aW = r
		aX = E
		aY = y
		goto e
	}
	jS = base.B2i32(E == 2)
	if E == 2 {
		b1 = jS
		b2 = A
		b3 = E
		goto m
	}
	jT = *(*int32)(unsafe.Add(a, _consts[41]))
	I = jT
	goto aA
aB:
	bS = 0
	jV = m.G1
	if jV == 2 {
		goto cN
	}
	bT = E
	aH = I
	dC = bS
	dD = bS
cO:
	j4 = m.G1
	if j4 == 2 {
		goto cP
	}
	dE = bS
cQ:
	kb = m.G1
	if kb == 0 {
		goto cR
	}
	bV = dC
	aI = dD
cS:
	kd = m.G1
	dF = 0
	if base.B2i32(kd == dF)|base.B2i32(dE == dF) != 0 {
		goto cT
	}
	dG = aH
cU:
	kg = m.G1
	if kg == 0 {
		goto cV
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	kr = m.G1
	if kr == 1 {
		f = I
		g = A
		h = r
		i = E
		j = u
		k = s
		l = y
		n = x
		o = 11
		goto a
	}
	J = dI
	goto aC
cN:
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY - 16
	jZ = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	j1 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	j2 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	j3 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	bT = j0
	aH = j1
	dC = j3
	dD = j2
	goto cO
cW:
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = 0
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km + 4
	kn = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bT
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bV
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq + 16
	dI = 0
	goto w
cP:
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 - 4
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	dE = ka
	goto cQ
cR:
	kc = m.G0
	bU = kc - 16
	m.G0 = bU
	bV = bU + 12
	aI = bU
	goto cS
cT:
	m.StepsLeft = b - 1
	ke = Fn6050(m, bT, aH, bV)
	a = m.M
	b = m.StepsLeft
	kf = m.G1
	if kf == 1 {
		goto cW
	}
	dG = ke
	goto cU
cV:
	kh = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	m.G0 = aI + 16
	if dG != 0 {
		goto cX
	}
	dH = 2
cY:
	dI = dH
	goto w
cX:
	dH = kh
	goto cY
aD:
	switch J {
	case 0, 6:
		d0 = I
		d1 = A
		P = J
		goto aN
	default:
	case 2:
		b1 = I
		b2 = A
		b3 = J
		goto m
	}
	goto aE
aF:
	bW = 0
	ku = m.G1
	if ku == 2 {
		goto cZ
	}
	O = J
	aL = 25183962
	dJ = bW
	dK = bW
c0:
	kD = m.G1
	if kD == 2 {
		goto c1
	}
	bX = bW
c2:
	kK = m.G1
	if kK == 0 {
		goto c3
	}
	ag = dJ
	K = dK
c4:
	kM = m.G1
	if kM == 0 {
		goto c5
	}
	kN = m.G1
	dM = 0
	if base.B2i32(kN == dM)|base.B2i32(bX == dM) != 0 {
		goto c6
	}
c7:
	kP = m.G1
	if kP != 0 {
		goto c8
	}
	dN = base.B2i32(O != 2)
c9:
	aM = dN
x:
	kQ = m.G1
	if kQ == 0 {
		goto da
	}
	dO = aM
db:
	kR = m.G1
	if kR == 0 {
		goto dc
	}
	bY = O
	bZ = aL
dd:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(bX == 1) != 0 {
		goto de
	}
df:
	kV = m.G1
	if kV == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	k5 = m.G1
	if k5 == 1 {
		f = I
		g = A
		h = r
		i = J
		j = u
		k = s
		l = y
		n = x
		o = 12
		goto a
	}
	dV = dU
	goto aG
cZ:
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx - 16
	ky = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(ky)))
	kz = *(*int32)(unsafe.Add(a, uint32(aK)))
	kA = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	kC = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	O = kz
	aL = kA
	dJ = kC
	dK = kB
	goto c0
z:
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = dT
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 + 4
	k1 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = dQ
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = dR
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = dS
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 + 16
	dU = 0
	goto y
c1:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 4
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	bX = kJ
	goto c2
c3:
	kL = m.G0
	dL = kL - 32
	m.G0 = dL
	ag = 1
	K = dL
	goto c4
c5:
	switch O {
	case 0:
		goto dh
	default:
	case 6:
		aM = ag
		goto x
	}
	dO = ag
	goto db
dh:
	aM = 0
	goto x
c6:
	m.StepsLeft = b - 1
	Fn5117(m, 27770480, K)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		dQ = O
		dR = aL
		dS = ag
		dT = 0
		goto z
	}
	goto c7
c8:
	dN = ag
	goto c9
da:
	m.G0 = K + 32
	dU = aM
	goto y
dc:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = O
	kS = *(*int32)(unsafe.Add(a, _consts[3]))
	bY = kS
	bZ = K + 16
	goto dd
de:
	m.StepsLeft = b - 1
	Fn5099(m, bY, 27770480, bZ)
	a = m.M
	b = m.StepsLeft
	dP = 1
	kU = m.G1
	if kU == dP {
		dQ = bY
		dR = bZ
		dS = dO
		dT = dP
		goto z
	}
	goto df
dg:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	dX = base.B2i32(ah < 0)
	if ah < 0 {
		ak = ah
		aV = dX
		aW = r
		aX = b0
		aY = y
		goto e
	}
	dY = dX
	goto aK
aL:
	dZ = b3
	goto aM
aO:
	if y == 0 {
		goto di
	}
	switch r {
	case 0:
		ai = 28518452
		goto d
	default:
	case 2:
		goto dj
	case 6:
		goto dk
	}
	if r&1 != 0 {
		goto dl
	}
	d2 = 28520028
dm:
	ai = d2
d:
	la = *(*int32)(unsafe.Add(a, uint32(ai)))
	lb = *(*int32)(unsafe.Add(a, _consts[42]))
	aO = 2
	aP = lb
	Q = la
	goto aP
di:
	ai = r + 4
	goto d
dk:
	ai = 28518448
	goto d
dj:
	ai = 28518444
	goto d
dl:
	d2 = 28518380
	goto dm
aQ:
	b4 = 0
	ld = m.G1
	if ld == 2 {
		goto dn
	}
	aR = r
	b5 = aP
	b6 = b4
	b7 = b4
do:
	lm = m.G1
	ln = m.G1
	if ln == 2 {
		goto dp
	}
	d3 = b4
dq:
	if base.B2i32(lm == 0)|base.B2i32(d3 == 0) != 0 {
		goto dr
	}
	d5 = aR
ds:
	lw = m.G1
	if lw == 0 {
		goto dt
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	lG = m.G1
	if lG == 1 {
		f = aO
		g = aP
		h = r
		i = P
		j = u
		k = s
		l = Q
		n = x
		o = 13
		goto a
	}
	v = d6
	goto aR
dn:
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg - 16
	lh = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(lh)))
	li = *(*int32)(unsafe.Add(a, uint32(aQ)))
	lj = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	ll = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	aR = li
	b5 = lj
	b6 = lk
	b7 = ll
	goto do
du:
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = d4
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + 4
	lC = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = b7
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + 16
	d6 = 0
	goto A
dp:
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq - 4
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	d3 = lt
	goto dq
dr:
	d4 = 0
	m.StepsLeft = b - 1
	lu = Fn10930(m, aR, b5, b6, b7, 10, d4)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		goto du
	}
	d5 = lu
	goto ds
dt:
	d6 = d5
	goto A
aS:
	aT = aP
	goto aT
aU:
	if aT != 0 {
		aj = aO
		goto n
	}
	lJ = base.B2i32(v == 0)
	if v == 0 {
		b8 = lJ
		goto k
	}
	d7 = v & 3
	if d7 != 0 {
		b8 = d7
		goto k
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(v)))
	lK = base.B2i32(d8&31 != 5)
	if d8&31 != 5 {
		b8 = lK
		goto k
	}
	aj = v
	goto n
k:
	b9 = b8
	goto aV
aW:
	d9 = 0
	lM = m.G1
	if lM == 2 {
		goto dv
	}
	F = v
dw:
	lT = m.G1
	if lT == 2 {
		goto dx
	}
	ea = d9
dy:
	l3 = m.G1
	if l3 != 0 {
		goto dz
	}
	eb = base.B2i32(F == 0)
dA:
	l4 = m.G1
	if l4 == 0 {
		goto dB
	}
dC:
	l6 = m.G1
	ec = 0
	if base.B2i32(l6 == ec)|base.B2i32(ea == ec) != 0 {
		goto dD
	}
	ed = F
dE:
	ee = ed
dF:
	l9 = m.G1
	if l9 == 0 {
		goto dG
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	mk = m.G1
	if mk == 1 {
		f = b9
		g = aT
		h = v
		i = P
		j = u
		k = s
		l = Q
		n = x
		o = 14
		goto a
	}
	eh = eg
	goto aX
dv:
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP - 4
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	F = lS
	goto dw
dH:
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = 0
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	ef = 4
	*(*int32)(unsafe.Add(a, uint32(mc))) = me + ef
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = F
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj + ef
	eg = 0
	goto B
dx:
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW - 4
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	ea = lZ
	goto dy
dz:
	eb = d9
	goto dA
dB:
	if eb != 0 {
		goto C
	}
	if F&3 != 0 {
		goto C
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if l5&31 == 5 {
		ee = F
		goto dF
	}
C:
	goto dC
dD:
	m.StepsLeft = b - 1
	l7 = Fn7702(m, F, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		goto dH
	}
	ed = l7
	goto dE
dG:
	eg = ee
	goto B
aY:
	aU = aT
	goto aZ
a0:
	m.StepsLeft = b - 1
	mn = Fn5261(m, Q, aj, aU)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		f = aj
		g = aU
		h = v
		i = P
		j = u
		k = s
		l = Q
		n = x
		o = 15
		goto a
	}
	ei = mn
	goto a1
a2:
	m.G0 = L + 16
	m.StepsLeft = b
	return ca
a3:
	cb = 0
	mr = m.G1
	if mr == 2 {
		goto dI
	}
	aZ = ak
	cd = cb
	ce = cb
dJ:
	mz = m.G1
	if mz == 2 {
		goto dK
	}
	cf = cb
dL:
	mG = m.G1
	en = 0
	if base.B2i32(mG == en)|base.B2i32(cf == en) != 0 {
		goto dM
	}
	cg = aZ
dN:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(cf == 1) != 0 {
		goto dO
	}
dP:
	mL = m.G1
	if mL == 0 {
		goto dQ
	}
dR:
	mV = m.G1
	if mV == 1 {
		f = ak
		g = aV
		h = aW
		i = aX
		j = u
		k = s
		l = aY
		n = x
		o = 16
		goto a
	}
	goto a4
dI:
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu - 12
	mv = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(mv)))
	mw = *(*int32)(unsafe.Add(a, uint32(cc)))
	mx = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	my = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	aZ = mw
	cd = mx
	ce = my
	goto dJ
D:
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = eq
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ + 4
	mR = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ep
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = ce
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU + 12
	goto dR
dK:
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC - 4
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	cf = mF
	goto dL
dM:
	m.StepsLeft = b - 1
	mH = Fn10881(m, aZ, cd, ce)
	a = m.M
	b = m.StepsLeft
	mI = m.G1
	if mI == 1 {
		ep = aZ
		eq = 0
		goto D
	}
	cg = mH
	goto dN
dO:
	m.StepsLeft = b - 1
	Fn5273(m, cg)
	a = m.M
	b = m.StepsLeft
	eo = 1
	mK = m.G1
	if mK == eo {
		ep = cg
		eq = eo
		goto D
	}
	goto dP
dQ:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, eo, ep, eq, er, es, u, et, eu, ev, ew, ex, ey, ez, eA, eB int32
	var G, r, v, B, bZ, W, b0, X, Y, eC, eD, eE, eF, eG, eH, eI int32
	var d, eJ, eK, b1, H, o, eL, b2, eM, b3, b4, eN, eO, aQ, eP, p int32
	var eQ, b5, eR, eS, eT, eU, eV, b6, eW, eX, C, b7, eY, eZ, e0, e1 int32
	var e2, e3, e4, b8, e5, e6, aR, e7, e8, aS, e9, b9, ca, fa, fb, cb int32
	var cc, fc, fd, fe, ff, fg, fh, fi, cd, fj, fk, fl, ce, cf, fm, z int32
	var fn, cg, fo, ch, fp, ci, Z, I, e, fq, cj, ck, aa, aT, fr, cl int32
	var fs, ft, ab, fu, cm, cn, co, s, aU, f, fv, cp, fw, cq, ac, fx int32
	var fy, fz, ad, fA, fB, ae, fC, cr, fD, cs, fE, af, fF, fG, fH, ag int32
	var fI, ct, cu, ah, fJ, fK, fL, aV, fM, aW, ai, fN, fO, fP, aj, aX int32
	var fQ, fR, fS, fT, fU, fV, aY, fW, fX, fY, ak, aZ, a0, fZ, f0, f1 int32
	var f2, f3, f4, f5, a1, f6, cv, f7, f8, a2, f9, cw, ga, gb, cx, cy int32
	var gc, gd, ge, gf, gg, gh, a3, gi, gj, gk, gl, gm, cz, cA, c, gn int32
	var gp, al, gq, am, gr, cB, an, gs, a4, E, cC, cD, cE, cF, a5, cG int32
	var cH, cI, a6, cJ, cK, gt, J, cL, cM, cN, cO, gu, gv, a7, ao, ap int32
	var gw, cP, gx, gy, gz, gA, gB, aq, gC, gD, gE, gF, ar, a8, a9, cQ int32
	var gG, gH, gI, gJ, gK, gL, gM, cR, gN, gO, ba, gP, cS, gQ, gR, cT int32
	var gS, gT, gU, gV, gW, gX, gY, as, gZ, g0, g1, cU, g2, F, g3, cV int32
	var g4, g5, bb, at, A, g6, g7, g8, bc, g9, au, ha, hb, hc, av, aw int32
	var hd, he, hf, hg, hh, hi, bd, hj, hk, hl, ax, be, bf, hm, hn, ho int32
	var hp, hq, hr, hs, bg, ht, cW, hu, hv, bh, hw, cX, hx, hy, cY, cZ int32
	var hz, hA, hB, hC, hD, hE, bi, hF, hG, hH, hI, hJ, t, c0, hK, hL int32
	var K, c1, hM, c2, hN, hO, hP, hQ, hR, c3, hS, hT, ay, c4, hU, bj int32
	var hV, hW, hX, hY, hZ, h0, h1, h2, c5, h3, h4, bk, h5, c6, h6, h7 int32
	var bl, h8, h9, ia, ib, ic, id, c7, ie, ig, ih, c8, ii, az, ij, c9 int32
	var bm, ik, il, im, L, in, da, io, db, ip, iq, ir, is, it, bn, iu int32
	var iv, iw, aA, bo, bp, ix, iy, iz, iA, iB, iC, iD, iE, dc, dd, iF int32
	var iG, de, iH, iI, iJ, iK, iL, iM, iN, bq, iO, iP, iQ, df, iR, dg int32
	var aB, iS, iT, iU, iV, iW, iX, dh, iY, iZ, N, O, i0, i1, i2, i3 int32
	var i4, i5, i6, br, i7, di, i8, dj, dk, i9, ja, bs, jb, aC, jc, jd int32
	var bt, je, jf, dl, jg, dm, jh, dn, do, dp, ji, jj, jk, jl, jm, jn int32
	var dq, jo, jp, jq, bu, jr, dr, q, bv, js, ds, bw, P, jt, dt, ju int32
	var aD, jv, jw, jx, jy, jz, aE, jA, jB, jC, jD, w, du, dv, bx, jE int32
	var jF, jG, jH, jI, jJ, jK, by, jL, jM, dw, dx, aF, bz, jN, dy, bA int32
	var jO, dz, jP, jQ, bB, jR, dA, jS, jT, jU, jV, dB, aG, bC, bD, jW int32
	var jX, dC, jY, bE, jZ, j0, dD, dE, dF, dG, j1, j2, j3, j4, j5, j6 int32
	var aH, j7, j8, j9, dH, ka, dI, aI, kb, bF, kc, dJ, dK, dL, kd, ke int32
	var bG, aJ, kf, kg, kh, ki, kj, kk, dM, kl, km, Q, R, kn, ko, kp int32
	var kq, kr, ks, kt, bH, ku, dN, kv, dO, dP, kw, kx, bI, ky, aK, kz int32
	var kA, bJ, kB, kC, dQ, kD, dR, kE, dS, dT, dU, kF, kG, kH, kI, kJ int32
	var kK, dV, kL, kM, kN, bK, kO, dW, kP, dX, bL, S, kQ, dY, kR, aL int32
	var kS, kT, kU, kV, kW, aM, kX, kY, kZ, k0, x, dZ, d0, bM, k1, k2 int32
	var k3, k4, k5, k6, k7, bN, k8, k9, d1, d2, aN, bO, la, d3, bP, lb int32
	var d4, lc, ld, bQ, le, d5, lf, lg, lh, li, d6, aO, bR, bS, lj, lk int32
	var d7, ll, bT, lm, ln, d8, d9, ea, eb, lo, lp, lq, lr, ls, lt, aP int32
	var lu, lv, lw, ec, lx, ed, bU, ly, lz, bV, lA, lB, lC, lD, lE, lF int32
	var ee, lG, lH, T, U, lI, lJ, lK, lL, lM, lN, lO, bW, lP, ef, lQ int32
	var eg, eh, lR, lS, ei, lT, bX, lU, lV, bY, lW, lX, ej, lY, lZ, ek int32
	var el, em, l4, l5, l6, l7, l8, l9, en, ma, mb, mc, md, me, V, mf int32
	var g, h, i, j, k, l, n, mg, mh, mi, mj, mk, ml, y, mm, mn int32
	var mo int32
	_ = lX
	D = 0
	eo = m.G1
	if eo == 2 {
		goto C
	}
	G = l0
	r = l1
	v = l2
	B = l3
	bZ = D
	W = D
	b0 = D
	X = D
	Y = D
D:
	eC = m.G1
	if eC == 2 {
		goto E
	}
	d = D
F:
	eJ = m.G1
	if eJ == 0 {
		goto G
	}
	H = bZ
	o = b0
H:
	eL = m.G1
	if H != 0 {
		goto I
	}
	b2 = 1
J:
	if b2 != 0 {
		goto K
	}
	p = G
L:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(d == 1) != 0 {
		goto M
	}
	z = H
N:
	fn = m.G1
	if fn == 0 {
		goto O
	}
	Z = W
	I = X
	e = Y
P:
	fq = m.G1
	if fq == 0 {
		goto Q
	}
	aa = z
	aT = Z
R:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(d == 2) != 0 {
		goto S
	}
	ab = aa
T:
	fu = m.G1
	if fu == 0 {
		goto U
	}
	cn = aT
	co = I
V:
	s = ab
	aU = cn
	f = co
i:
	fv = m.G1
	if fv == 0 {
		goto W
	}
	ac = aU
X:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(d == 3) != 0 {
		goto Y
	}
	ad = ac
Z:
	fA = m.G1
	if fA == 0 {
		goto aa
	}
	ae = ad
ab:
	fC = m.G1
	if fC == 0 {
		goto ac
	}
	af = ae
ad:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(d == 4) != 0 {
		goto ae
	}
	ag = af
af:
	fI = m.G1
	if fI == 0 {
		goto ag
	}
	cu = ag
ah:
	ah = cu
j:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(d == 5) != 0 {
		goto ai
	}
	aV = p
aj:
	fM = m.G1
	if fM == 0 {
		V = aV
		goto b
	}
	aW = aV
	ai = ah
k:
	fN = m.G1
	if fN == 0 {
		goto ak
	}
	aj = aW
	aX = r
al:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(d == 6) != 0 {
		goto am
	}
an:
	gm = m.G1
	if gm == 0 {
		goto ao
	}
	cz = aj
	cA = aX
	c = ai
ap:
	gn = m.G1
	if gn == 0 {
		goto aq
	}
	ao = cz
	ap = cA
ar:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(d == 7) != 0 {
		goto as
	}
	F = ao
at:
	g3 = m.G1
	if g3 == 0 {
		goto au
	}
	at = ap
	A = s
av:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(d == 8) != 0 {
		goto aw
	}
	bc = at
ax:
	g9 = m.G1
	if g9 != 0 {
		goto ay
	}
	au = base.B2i32(0 <= bc)
az:
	ha = m.G1
	if ha == 0 {
		goto aA
	}
	av = F
	aw = au
aB:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(d == 9) != 0 {
		goto aC
	}
aD:
	hJ = m.G1
	if hJ == 0 {
		goto aE
	}
	t = av
	c0 = aw
aF:
	hK = m.G1
	hL = m.G1
	if hL != 0 {
		goto aG
	}
	K = base.B2i32(v == 0)
aH:
	if K != 0 {
		goto aI
	}
	c1 = 1
aJ:
	if c1 == 0 {
		q = t
		bv = K
		goto l
	}
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(d == 10) != 0 {
		goto aK
	}
	az = K
aL:
	ij = m.G1
	if ij == 0 {
		goto aM
	}
	bm = az
aN:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(d == 11) != 0 {
		goto aO
	}
	L = bm
aP:
	in = m.G1
	if L != 0 {
		goto aQ
	}
	da = 1
aR:
	if da != 0 {
		goto aS
	}
	aB = t
aT:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(d == 13) != 0 {
		goto aU
	}
	dr = L
aV:
	q = aB
	bv = dr
l:
	js = m.G1
	if js == 0 {
		goto aW
	}
	bw = bv
	P = A
aX:
	jt = m.G1
	if P != 0 {
		goto aY
	}
	dt = 1
aZ:
	if dt != 0 {
		goto a0
	}
	aI = P
a1:
	kb = m.G1
	if kb != 0 {
		goto a2
	}
	bF = base.B2i32(aI != 3145728)
a3:
	kc = m.G1
	if kc == 0 {
		goto a4
	}
	aJ = bF
a5:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(d == 15) != 0 {
		goto a6
	}
	dW = aJ
a7:
	kP = m.G1
	if kP == 0 {
		goto a8
	}
	bL = dW
	S = aI
a9:
	kQ = m.G1
	if S != 0 {
		goto ba
	}
	dY = 1
bb:
	if dY != 0 {
		goto bc
	}
	bU = S
bd:
	ly = m.G1
	if ly == 0 {
		goto be
	}
	bV = bL
bf:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(d == 17) != 0 {
		goto bg
	}
e:
	me = m.G1
	if me == 0 {
		goto bh
	}
bi:
	V = q
b:
	mf = m.G1
	if mf == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 36
	es = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(u)))
	eu = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ex = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ey = *(*int32)(unsafe.Add(a, uint32(u)+24))
	ez = *(*int32)(unsafe.Add(a, uint32(u)+28))
	eA = *(*int32)(unsafe.Add(a, uint32(u)+32))
	eB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	G = et
	r = eB
	v = eu
	B = ev
	bZ = ex
	W = ew
	b0 = ey
	X = ez
	Y = eA
	goto D
a:
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = n
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + 4
	ml = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = l
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo + 36
	m.StepsLeft = b
	return 0
E:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	d = eI
	goto F
G:
	eK = m.G0
	b1 = eK - 160
	m.G0 = b1
	H = base.B2i32(B != 1)
	o = b1
	goto H
I:
	b2 = eL
	goto J
K:
	eM = m.G1
	b3 = 0
	if base.B2i32(eM == b3)|base.B2i32(d == b3) != 0 {
		goto bk
	}
	aQ = G
bl:
	eP = m.G1
	if eP == 0 {
		V = aQ
		goto b
	}
	p = aQ
	goto L
bk:
	b4 = 1
	m.StepsLeft = b - 1
	eN = Fn5489(m, G, r, v, b4)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == b4 {
		g = G
		h = r
		i = H
		j = W
		k = X
		l = Y
		n = 0
		goto a
	}
	aQ = eN
	goto bl
M:
	b5 = 0
	eR = m.G1
	if eR == 2 {
		goto bm
	}
	C = r
	b7 = b5
bn:
	eY = m.G1
	if eY == 2 {
		goto bo
	}
	b8 = b5
bp:
	e5 = m.G1
	if e5 == 0 {
		goto bq
	}
	aR = b7
br:
	e7 = m.G1
	if e7 == 0 {
		goto bs
	}
	aS = aR
bt:
	e9 = m.G1
	b9 = 0
	if base.B2i32(e9 == b9)|base.B2i32(b8 == b9) != 0 {
		goto bu
	}
	cb = C
bv:
	cc = cb
bw:
	fc = m.G1
	if fc == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cf = 1
	fm = m.G1
	if fm == cf {
		g = p
		h = r
		i = H
		j = W
		k = X
		l = Y
		n = cf
		goto a
	}
	z = ce
	goto N
bm:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 8
	eV = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(b6)))
	eX = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	C = eW
	b7 = eX
	goto bn
by:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = 0
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = C
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = aS
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 8
	ce = 0
	goto m
bo:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	b8 = e4
	goto bp
bq:
	e6 = *(*int32)(unsafe.Add(a, uint32(C)))
	aR = base.B2i32(e6&18432 == 2048)
	goto br
bs:
	if aR != 0 {
		cc = C
		goto bw
	}
	m.StepsLeft = b - 1
	e8 = Fn7656(m, C)
	a = m.M
	b = m.StepsLeft
	aS = e8
	goto bt
bu:
	ca = 1
	m.StepsLeft = b - 1
	fa = Fn9561(m, aS, C, ca)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == ca {
		goto by
	}
	cb = fa
	goto bv
bx:
	ce = cc
	goto m
O:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = z
	cg = z + 16
	fo = *(*int32)(unsafe.Add(a, uint32(z)))
	ch = fo & 8192
	if ch != 0 {
		goto bz
	}
	ci = cg
bA:
	Z = ci
	I = ch
	e = base.B2i32(p == 2)
	goto P
bz:
	fp = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = fp
	goto bA
Q:
	if e != 0 {
		s = z
		aU = Z
		f = I
		goto i
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ck = base.B2i32(cj == 47)
	if cj == 47 {
		s = z
		aU = ck
		f = I
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = p
	aa = o + 8
	aT = ck
	goto R
S:
	cl = 2
	m.StepsLeft = b - 1
	fs = Fn5490(m, cl, aa)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		g = p
		h = r
		i = aa
		j = aT
		k = I
		l = e
		n = cl
		goto a
	}
	ab = fs
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ab
	cm = *(*int32)(unsafe.Add(a, uint32(ab)))
	cn = cm
	co = cm & 8192
	goto V
W:
	cp = s + 16
	if f != 0 {
		goto bB
	}
	cq = cp
bC:
	ac = cq
	goto X
bB:
	fw = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = fw
	goto bC
Y:
	m.StepsLeft = b - 1
	fy = Fn12621(m, ac, 0)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		g = p
		h = r
		i = s
		j = ac
		k = f
		l = e
		n = 3
		goto a
	}
	ad = fy
	goto Z
aa:
	if ad != 0 {
		cz = p
		cA = r
		c = ad
		goto ap
	}
	fB = *(*int32)(unsafe.Add(a, _consts[12]))
	ae = base.B2i32(fB == 58)
	goto ab
ac:
	if ae != 0 {
		ah = ae
		goto j
	}
	cr = *(*int32)(unsafe.Add(a, _consts[12]))
	fD = base.B2i32(cr == 54)
	if cr == 54 {
		ah = fD
		goto j
	}
	cs = *(*int32)(unsafe.Add(a, _consts[12]))
	fE = base.B2i32(cs != 44)
	if cs != 44 {
		aW = p
		ai = fE
		goto k
	}
	af = o + 8
	goto ad
ae:
	m.StepsLeft = b - 1
	fG = Fn5467(m, s, af)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		g = p
		h = r
		i = s
		j = af
		k = f
		l = e
		n = 4
		goto a
	}
	ag = fG
	goto af
ag:
	ct = base.B2i32(ag < 0)
	if ag < 0 {
		aW = p
		ai = ct
		goto k
	}
	cu = ct
	goto ah
ai:
	m.StepsLeft = b - 1
	fK = Fn5489(m, p, r, v, B)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		g = p
		h = r
		i = s
		j = ah
		k = f
		l = e
		n = 5
		goto a
	}
	aV = fK
	goto aj
ak:
	fO = base.B2i32(B == 0)
	if B == 0 {
		V = 2
		goto b
	}
	fP = *(*int32)(unsafe.Add(a, _consts[12]))
	aj = fP
	aX = fO
	goto al
am:
	fR = m.G1
	if fR == 2 {
		goto bD
	}
	ak = 25241962
	aZ = aj
	a0 = s
bE:
	fZ = m.G1
	if fZ == 2 {
		goto bF
	}
	a1 = 0
bG:
	f6 = m.G1
	cv = 0
	if base.B2i32(f6 == cv)|base.B2i32(a1 == cv) != 0 {
		goto bH
	}
	a2 = ak
bI:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(a1 == 1) != 0 {
		goto bJ
	}
bK:
	gb = m.G1
	if gb == 0 {
		goto bL
	}
bM:
	gl = m.G1
	if gl == 1 {
		g = aj
		h = aX
		i = s
		j = ai
		k = f
		l = e
		n = 6
		goto a
	}
	goto an
bD:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 12
	fV = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(aY)))
	fX = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	ak = fW
	aZ = fX
	a0 = fY
	goto bE
n:
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = cy
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 4
	gh = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = cx
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = a0
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 12
	goto bM
bF:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	a1 = f5
	goto bG
bH:
	m.StepsLeft = b - 1
	f7 = Fn5235(m, ak, aZ, a0)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		cx = ak
		cy = 0
		goto n
	}
	a2 = f7
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn5273(m, a2)
	a = m.M
	b = m.StepsLeft
	cw = 1
	ga = m.G1
	if ga == cw {
		cx = a2
		cy = cw
		goto n
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	if c&3 == 0 {
		E = c
		goto c
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gp == 0 {
		goto bN
	}
	al = c + 1
	if al&3 == 0 {
		E = al
		goto c
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if gq == 0 {
		J = al
		goto d
	}
	am = c + 2
	if am&3 == 0 {
		E = am
		goto c
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if gr == 0 {
		J = am
		goto d
	}
	cB = 3
	an = c + cB
	if an&cB == 0 {
		E = an
		goto c
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if gs == 0 {
		J = an
		goto d
	}
	a4 = c + 4
	if a4&3 != 0 {
		J = a4
		goto d
	}
	E = a4
c:
	cC = E - 5
	cD = E - 4
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = 4
	cF = cC + cE
	a5 = cD + cE
	cG = *(*int32)(unsafe.Add(a, uint32(a5)))
	cH = -2139062144
	if (16843008-cG|cG)&cH == cH {
		cC = cF
		cD = a5
		goto bO
	}
	cI = cF
	a6 = a5
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = 1
	cK = cI + cJ
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if gt != 0 {
		cI = cK
		a6 = a6 + cJ
		goto bP
	}
	J = cK
d:
	cL = J - c
bQ:
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[43]))
	if cN < cM {
		a7 = cM
		goto o
	}
	cO = cN & 16777215
	gu = *(*int32)(unsafe.Add(a, _consts[4]))
	if gu <= cO {
		a7 = 0
		goto o
	}
	gv = *(*int32)(unsafe.Add(a, uint32(cO<<4)+uint32(_consts[5])))
	a7 = gv
o:
	ao = cL
	ap = a7
	goto ar
bN:
	cL = 0
	goto bQ
as:
	cP = 0
	gx = m.G1
	if gx == 2 {
		goto bR
	}
	ar = c
	a8 = ao
	a9 = ap
	cQ = cP
bS:
	gG = m.G1
	if gG == 2 {
		goto bT
	}
	cR = cP
bU:
	gN = m.G1
	if gN == 0 {
		goto bV
	}
	ba = cQ
bW:
	gP = m.G1
	cS = 0
	if base.B2i32(gP == cS)|base.B2i32(cR == cS) != 0 {
		goto bX
	}
	cT = ar
bY:
	gS = m.G1
	if gS == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g2 = m.G1
	if g2 == 1 {
		g = ao
		h = ap
		i = s
		j = c
		k = f
		l = e
		n = 7
		goto a
	}
	F = cU
	goto at
bR:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 16
	gB = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(gB)))
	gC = *(*int32)(unsafe.Add(a, uint32(aq)))
	gD = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = gC
	a8 = gD
	a9 = gE
	cQ = gF
	goto bS
b0:
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = 0
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 4
	gY = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = ba
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 16
	cU = 0
	goto p
bT:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 4
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	cR = gM
	goto bU
bV:
	gO = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = gO
	goto bW
bX:
	m.StepsLeft = b - 1
	gQ = Fn9554(m, ba, ar, a8, a9)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		goto b0
	}
	cT = gQ
	goto bY
bZ:
	cU = cT
	goto p
au:
	m.StepsLeft = b - 1
	Fn12771(m, c)
	a = m.M
	b = m.StepsLeft
	cV = F + 16
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if g4&32 != 0 {
		goto b1
	}
	bb = cV
b2:
	*(*int32)(unsafe.Add(a, uint32(o)+156)) = bb
	*(*int32)(unsafe.Add(a, uint32(o)+152)) = o + 8
	at = o + 152
	A = bb
	goto av
b1:
	g5 = *(*int32)(unsafe.Add(a, uint32(cV)))
	bb = g5
	goto b2
aw:
	m.StepsLeft = b - 1
	g7 = Fn10232(m, 2704, at, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		g = F
		h = at
		i = A
		j = c
		k = f
		l = e
		n = 8
		goto a
	}
	bc = g7
	goto ax
ay:
	au = bc
	goto az
aA:
	if au != 0 {
		t = F
		c0 = au
		goto aF
	}
	if B == 0 {
		V = 2
		goto b
	}
	hb = *(*int32)(unsafe.Add(a, _consts[12]))
	hc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	av = hb
	aw = hc
	goto aB
aC:
	he = m.G1
	if he == 2 {
		goto b3
	}
	ax = 25241962
	be = av
	bf = aw
b4:
	hm = m.G1
	if hm == 2 {
		goto b5
	}
	bg = 0
b6:
	ht = m.G1
	cW = 0
	if base.B2i32(ht == cW)|base.B2i32(bg == cW) != 0 {
		goto b7
	}
	bh = ax
b8:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(bg == 1) != 0 {
		goto b9
	}
ca:
	hy = m.G1
	if hy == 0 {
		goto cb
	}
cc:
	hI = m.G1
	if hI == 1 {
		g = av
		h = aw
		i = A
		j = c
		k = f
		l = e
		n = 9
		goto a
	}
	goto aD
b3:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 12
	hi = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = *(*int32)(unsafe.Add(a, uint32(bd)))
	hk = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	ax = hj
	be = hk
	bf = hl
	goto b4
q:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = cZ
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 4
	hE = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = cY
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = bf
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 12
	goto cc
b5:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	bg = hs
	goto b6
b7:
	m.StepsLeft = b - 1
	hu = Fn5235(m, ax, be, bf)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		cY = ax
		cZ = 0
		goto q
	}
	bh = hu
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn5273(m, bh)
	a = m.M
	b = m.StepsLeft
	cX = 1
	hx = m.G1
	if hx == cX {
		cY = bh
		cZ = cX
		goto q
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	K = c0
	goto aH
aI:
	c1 = hK
	goto aJ
aK:
	c2 = 0
	hN = m.G1
	if hN == 2 {
		goto cd
	}
	ay = t
	c4 = c2
ce:
	hU = m.G1
	if hU != 0 {
		goto cf
	}
	bj = 0
cg:
	hV = m.G1
	hW = m.G1
	if hW == 2 {
		goto ch
	}
	c5 = c2
ci:
	if base.B2i32(hV == 0)|base.B2i32(c5 == 0) != 0 {
		goto cj
	}
	bk = ay
ck:
	h5 = m.G1
	if h5 == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ii = m.G1
	if ii == 1 {
		g = t
		h = K
		i = A
		j = c
		k = f
		l = e
		n = 10
		goto a
	}
	az = c8
	goto aL
cm:
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = 0
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 4
	id = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = ay
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = bj
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 8
	c8 = 0
	goto r
cd:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 8
	hR = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(c3)))
	hT = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	ay = hS
	c4 = hT
	goto ce
cf:
	bj = c4
	goto cg
ch:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 4
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	c5 = h2
	goto ci
cj:
	m.StepsLeft = b - 1
	h3 = Fn4623(m, ay)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		goto cm
	}
	bk = h3
	goto ck
cl:
	if bk < 0 {
		bl = bj
		goto s
	}
	c6 = bk & 16777215
	h6 = *(*int32)(unsafe.Add(a, _consts[4]))
	if h6 <= c6 {
		bl = 0
		goto s
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(c6<<4)+uint32(_consts[5])))
	bl = h7
s:
	c8 = bl
	goto r
aM:
	c9 = base.B2i32(az == v)
	if az == v {
		q = t
		bv = c9
		goto l
	}
	bm = c9
	goto aN
aO:
	m.StepsLeft = b - 1
	il = Fn9575(m, t)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		g = t
		h = bm
		i = A
		j = c
		k = f
		l = e
		n = 11
		goto a
	}
	L = il
	goto aP
aQ:
	da = in
	goto aR
aS:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(d == 12) != 0 {
		goto cn
	}
	dg = t
co:
	aB = dg
	goto aT
cn:
	db = 0
	ip = m.G1
	if ip == 2 {
		goto cp
	}
	aA = t
	bo = db
	bp = v
cq:
	ix = m.G1
	iy = m.G1
	if iy == 2 {
		goto cr
	}
	dc = db
cs:
	if base.B2i32(ix == 0)|base.B2i32(dc == 0) != 0 {
		goto ct
	}
	de = aA
cu:
	iH = m.G1
	if iH == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iR = m.G1
	if iR == 1 {
		g = t
		h = L
		i = A
		j = c
		k = f
		l = e
		n = 12
		goto a
	}
	dg = df
	goto co
cp:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 12
	it = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(it)))
	iu = *(*int32)(unsafe.Add(a, uint32(bn)))
	iv = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	aA = iu
	bo = iv
	bp = iw
	goto cq
cw:
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = dd
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 4
	iN = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = aA
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = bp
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 12
	df = 0
	goto t
cr:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 4
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	dc = iE
	goto cs
ct:
	dd = 0
	m.StepsLeft = b - 1
	iF = Fn9590(m, aA, bo, bp, dd, 2)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		goto cw
	}
	de = iF
	goto cu
cv:
	df = de
	goto t
aU:
	iT = m.G1
	if iT == 2 {
		goto cx
	}
	N = aB
	O = v
cy:
	i0 = m.G1
	if i0 == 2 {
		goto cz
	}
	br = 0
cA:
	i7 = m.G1
	if O != 0 {
		goto cB
	}
	di = 1
cC:
	if di != 0 {
		goto cD
	}
	aC = N
cE:
	jc = m.G1
	if jc == 0 {
		goto cF
	}
	bt = O
cG:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(br == 1) != 0 {
		goto cH
	}
	dm = aC
cI:
	jh = m.G1
	if jh == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	jr = m.G1
	if jr == 1 {
		g = aB
		h = L
		i = A
		j = c
		k = f
		l = e
		n = 13
		goto a
	}
	dr = bu
	goto aV
cx:
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW - 8
	iX = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(iX)))
	iY = *(*int32)(unsafe.Add(a, uint32(dh)))
	iZ = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	N = iY
	O = iZ
	goto cy
u:
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = dp
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 4
	jn = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = dn
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = do
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 8
	bu = 0
	goto f
cz:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 4
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	br = i6
	goto cA
cB:
	di = i7
	goto cC
cD:
	i8 = m.G1
	dj = 0
	if base.B2i32(i8 == dj)|base.B2i32(br == dj) != 0 {
		goto cK
	}
	bs = N
cL:
	jb = m.G1
	if jb == 0 {
		goto cM
	}
	aC = bs
	goto cE
cK:
	dk = 0
	m.StepsLeft = b - 1
	i9 = Fn4656(m, N, dk)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		dn = N
		do = O
		dp = dk
		goto u
	}
	bs = i9
	goto cL
cM:
	bu = bs
	goto f
cF:
	jd = *(*int32)(unsafe.Add(a, uint32(O+68)))
	bt = jd & 16777215
	goto cG
cH:
	m.StepsLeft = b - 1
	jf = Fn4656(m, aC, bt)
	a = m.M
	b = m.StepsLeft
	dl = 1
	jg = m.G1
	if jg == dl {
		dn = aC
		do = bt
		dp = dl
		goto u
	}
	dm = jf
	goto cI
cJ:
	bu = dm
	goto f
aW:
	ds = *(*int32)(unsafe.Add(a, uint32(q)))
	bw = ds
	P = ds & 3145728
	goto aX
aY:
	dt = jt
	goto aZ
a0:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(d == 14) != 0 {
		goto cN
	}
	dI = P
cO:
	aI = dI
	goto a1
cN:
	aD = 0
	jv = m.G1
	if jv == 2 {
		goto cP
	}
	w = q
	du = aD
	dv = aD
	bx = aD
cQ:
	jE = m.G1
	if jE == 2 {
		goto cR
	}
	by = aD
cS:
	jL = m.G1
	if jL == 0 {
		goto cT
	}
	aF = du
	bz = dv
cU:
	jN = m.G1
	if aF != 0 {
		goto cV
	}
	dy = 1
cW:
	bA = 0
	jO = m.G1
	if base.B2i32(jO == bA)|base.B2i32(by == bA) != 0 {
		goto cX
	}
	dz = bA
cY:
	if dz != 0 {
		goto cZ
	}
	bB = bz
c0:
	jR = m.G1
	if jR == 0 {
		goto c1
	}
	aG = aF
	bC = bB
	bD = bx
c2:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(by == 1) != 0 {
		goto c3
	}
	bE = aG
c4:
	jZ = m.G1
	if jZ == 0 {
		goto c5
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ka = m.G1
	if ka == 1 {
		g = q
		h = bw
		i = P
		j = c
		k = f
		l = e
		n = 14
		goto a
	}
	dI = dH
	goto cO
cP:
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy - 16
	jz = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(jz)))
	jA = *(*int32)(unsafe.Add(a, uint32(aE)))
	jB = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	jC = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	jD = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	w = jA
	du = jD
	dv = jB
	bx = jC
	goto cQ
w:
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = dG
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 4
	j6 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = w
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = dE
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = dF
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 16
	dH = 0
	goto v
cR:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 4
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	by = jK
	goto cS
cT:
	jM = *(*int32)(unsafe.Add(a, uint32(w)))
	dw = 127
	dx = int32(uint32(jM)>>22) & dw
	aF = base.B2i32(dx != dw)
	bz = dx
	goto cU
cV:
	dy = jN
	goto cW
cX:
	dz = dy
	goto cY
cZ:
	m.StepsLeft = b - 1
	jP = Fn4623(m, w)
	a = m.M
	b = m.StepsLeft
	jQ = m.G1
	if jQ == 1 {
		dD = aF
		dE = bz
		dF = bx
		dG = 0
		goto w
	}
	bB = jP
	goto c0
c1:
	dA = w + 16
	m.StepsLeft = b - 1
	jS = Fn4630(m, bB)
	a = m.M
	b = m.StepsLeft
	jT = *(*int32)(unsafe.Add(a, uint32(w+12)))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if jU&32 != 0 {
		goto c6
	}
	dB = dA
c7:
	aG = dB
	bC = jS
	bD = jT
	goto c2
c6:
	jV = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = jV
	goto c7
c3:
	m.StepsLeft = b - 1
	jX = Fn9573(m, aG, bD, bC)
	a = m.M
	b = m.StepsLeft
	dC = 1
	jY = m.G1
	if jY == dC {
		dD = aG
		dE = bC
		dF = bD
		dG = dC
		goto w
	}
	bE = jX
	goto c4
c5:
	j0 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j0&-3145729 | bE
	dH = bE
	goto v
a2:
	bF = bw
	goto a3
a4:
	if bF != 0 {
		goto e
	}
	dJ = 0
	dK = *(*int32)(unsafe.Add(a, _consts[43]))
	if dK < dJ {
		bG = dJ
		goto x
	}
	dL = dK & 16777215
	kd = *(*int32)(unsafe.Add(a, _consts[4]))
	if kd <= dL {
		bG = 0
		goto x
	}
	ke = *(*int32)(unsafe.Add(a, uint32(dL<<4)+uint32(_consts[5])))
	bG = ke
x:
	aJ = bG
	goto a5
a6:
	kg = m.G1
	if kg == 2 {
		goto c8
	}
	Q = q
	R = aJ
c9:
	kn = m.G1
	if kn == 2 {
		goto da
	}
	bH = 0
db:
	ku = m.G1
	if R != 0 {
		goto dc
	}
	dN = 1
dd:
	if dN != 0 {
		goto de
	}
	aK = Q
df:
	kz = m.G1
	if kz == 0 {
		goto dg
	}
	bJ = R
dh:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(bH == 1) != 0 {
		goto di
	}
	dR = aK
dj:
	kE = m.G1
	if kE == 0 {
		goto dk
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	kO = m.G1
	if kO == 1 {
		g = q
		h = aJ
		i = aI
		j = c
		k = f
		l = e
		n = 15
		goto a
	}
	dW = bK
	goto a7
c8:
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj - 8
	kk = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(kk)))
	kl = *(*int32)(unsafe.Add(a, uint32(dM)))
	km = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	Q = kl
	R = km
	goto c9
y:
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = dU
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ + 4
	kK = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dS
	*(*int32)(unsafe.Add(a, uint32(dV)+4)) = dT
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + 8
	bK = 0
	goto g
da:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 4
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	bH = kt
	goto db
dc:
	dN = ku
	goto dd
de:
	kv = m.G1
	dO = 0
	if base.B2i32(kv == dO)|base.B2i32(bH == dO) != 0 {
		goto dl
	}
	bI = Q
dm:
	ky = m.G1
	if ky == 0 {
		goto dn
	}
	aK = bI
	goto df
dl:
	dP = 0
	m.StepsLeft = b - 1
	kw = Fn4656(m, Q, dP)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		dS = Q
		dT = R
		dU = dP
		goto y
	}
	bI = kw
	goto dm
dn:
	bK = bI
	goto g
dg:
	kA = *(*int32)(unsafe.Add(a, uint32(R+68)))
	bJ = kA & 16777215
	goto dh
di:
	m.StepsLeft = b - 1
	kC = Fn4656(m, aK, bJ)
	a = m.M
	b = m.StepsLeft
	dQ = 1
	kD = m.G1
	if kD == dQ {
		dS = aK
		dT = bJ
		dU = dQ
		goto y
	}
	dR = kC
	goto dj
dk:
	bK = dR
	goto g
a8:
	dX = *(*int32)(unsafe.Add(a, uint32(q)))
	bL = dX
	S = dX & 3145728
	goto a9
ba:
	dY = kQ
	goto bb
bc:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(d == 16) != 0 {
		goto do
	}
	ed = S
dp:
	bU = ed
	goto bd
do:
	aL = 0
	kS = m.G1
	if kS == 2 {
		goto dq
	}
	x = q
	dZ = aL
	d0 = aL
	bM = aL
dr:
	k1 = m.G1
	if k1 == 2 {
		goto ds
	}
	bN = aL
dt:
	k8 = m.G1
	if k8 == 0 {
		goto du
	}
	aN = dZ
	bO = d0
dv:
	la = m.G1
	if aN != 0 {
		goto dw
	}
	d3 = 1
dx:
	bP = 0
	lb = m.G1
	if base.B2i32(lb == bP)|base.B2i32(bN == bP) != 0 {
		goto dy
	}
	d4 = bP
dz:
	if d4 != 0 {
		goto dA
	}
	bQ = bO
dB:
	le = m.G1
	if le == 0 {
		goto dC
	}
	aO = aN
	bR = bQ
	bS = bM
dD:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(bN == 1) != 0 {
		goto dE
	}
	bT = aO
dF:
	lm = m.G1
	if lm == 0 {
		goto dG
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	lx = m.G1
	if lx == 1 {
		g = q
		h = bL
		i = S
		j = c
		k = f
		l = e
		n = 16
		goto a
	}
	ed = ec
	goto dp
dq:
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV - 16
	kW = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(kW)))
	kX = *(*int32)(unsafe.Add(a, uint32(aM)))
	kY = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	kZ = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	k0 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	x = kX
	dZ = k0
	d0 = kY
	bM = kZ
	goto dr
A:
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = eb
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls + 4
	lt = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = x
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = ea
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw + 16
	ec = 0
	goto z
ds:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 4
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	bN = k7
	goto dt
du:
	k9 = *(*int32)(unsafe.Add(a, uint32(x)))
	d1 = 127
	d2 = int32(uint32(k9)>>22) & d1
	aN = base.B2i32(d2 != d1)
	bO = d2
	goto dv
dw:
	d3 = la
	goto dx
dy:
	d4 = d3
	goto dz
dA:
	m.StepsLeft = b - 1
	lc = Fn4623(m, x)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		d8 = aN
		d9 = bO
		ea = bM
		eb = 0
		goto A
	}
	bQ = lc
	goto dB
dC:
	d5 = x + 16
	m.StepsLeft = b - 1
	lf = Fn4630(m, bQ)
	a = m.M
	b = m.StepsLeft
	lg = *(*int32)(unsafe.Add(a, uint32(x+12)))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if lh&32 != 0 {
		goto dH
	}
	d6 = d5
dI:
	aO = d6
	bR = lf
	bS = lg
	goto dD
dH:
	li = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = li
	goto dI
dE:
	m.StepsLeft = b - 1
	lk = Fn9573(m, aO, bS, bR)
	a = m.M
	b = m.StepsLeft
	d7 = 1
	ll = m.G1
	if ll == d7 {
		d8 = aO
		d9 = bR
		ea = bS
		eb = d7
		goto A
	}
	bT = lk
	goto dF
dG:
	ln = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ln&-3145729 | bT
	ec = bT
	goto z
be:
	if bU != 3145728 {
		goto e
	}
	lz = *(*int32)(unsafe.Add(a, _consts[44]))
	bV = lz
	goto bf
bg:
	lB = m.G1
	if lB == 2 {
		goto dJ
	}
	T = q
	U = bV
dK:
	lI = m.G1
	if lI == 2 {
		goto dL
	}
	bW = 0
dM:
	lP = m.G1
	if U != 0 {
		goto dN
	}
	ef = 1
dO:
	if ef != 0 {
		goto dP
	}
	bX = T
dQ:
	lU = m.G1
	if lU == 0 {
		goto dR
	}
	bY = U
dS:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(bW == 1) != 0 {
		goto dT
	}
dU:
	lZ = m.G1
	if lZ == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	md = m.G1
	if md == 1 {
		g = q
		h = bV
		i = bU
		j = c
		k = f
		l = e
		n = 17
		goto a
	}
	goto e
dJ:
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE - 8
	lF = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(lF)))
	lG = *(*int32)(unsafe.Add(a, uint32(ee)))
	lH = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	T = lG
	U = lH
	goto dK
B:
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = em
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 + 4
	l9 = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ek
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = el
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc + 8
	goto h
dL:
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL - 4
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	bW = lO
	goto dM
dN:
	ef = lP
	goto dO
dP:
	lQ = m.G1
	eg = 0
	if base.B2i32(lQ == eg)|base.B2i32(bW == eg) != 0 {
		goto dV
	}
	ei = T
dW:
	lT = m.G1
	if lT == 0 {
		goto h
	}
	bX = ei
	goto dQ
dV:
	eh = 0
	m.StepsLeft = b - 1
	lR = Fn4656(m, T, eh)
	a = m.M
	b = m.StepsLeft
	lS = m.G1
	if lS == 1 {
		ek = T
		el = U
		em = eh
		goto B
	}
	ei = lR
	goto dW
dR:
	lV = *(*int32)(unsafe.Add(a, uint32(U+68)))
	bY = lV & 16777215
	goto dS
dT:
	m.StepsLeft = b - 1
	lX = Fn4656(m, bX, bY)
	a = m.M
	b = m.StepsLeft
	ej = 1
	lY = m.G1
	if lY == ej {
		ek = bX
		el = bY
		em = ej
		goto B
	}
	goto dU
bh:
	*(*int32)(unsafe.Add(a, uint32(o)+152)) = o + 4
	goto bi
bj:
	m.G0 = o + 160
	m.StepsLeft = b
	return V
}
func Fn5939(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var P, aR, aS, aT, aU, aV, aW, aX, b, aY, aZ, a0, a1, a2, a3, a4 int32
	var f, a5, a6, j, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, bl, Q, R, S, T, U, V, W, X, Y, Z, bm, g, bn int32
	var aa, ab, q, ac, bo, bp, r, bq, ad, ae, s, af, br, bs, t, bt int32
	var ag, ah, u, ai, bu, bv, v, bw, aj, ak, w, al, bx, by, x, k int32
	var y, bz, e, am, an, ao, z, ap, bA, bB, aq, A, ar, bC, B, bD int32
	var bE, bF, bG, bH, C, bI, as, bJ, bK, D, at, bL, au, av, aw, ax int32
	var ay, bM, bN, E, bO, bP, bQ, F, bR, az, aA, aB, bS, bT, G, aC int32
	var aD, bU, aE, H, bV, aF, l, bW, bX, bY, bZ, b0, n, b1, b2, b3 int32
	var b4, h, aG, aH, aI, b5, b6, b7, b8, b9, ca, cb, aJ, cc, cd, i int32
	var I, ce, cf, aK, cg, d, J, K, ch, o, L, ci, aL, cj, ck, N int32
	var O, cl, aM, aN, cm, cn, co, cp, cq, cr, cs, ct, cu, p, cv, cw int32
	var cx, cy, cz, aO, cA, cB, cC, cD, cE, cF, cG, aP, cH, cI, cJ, cK int32
	var cL int32
	var aQ int64
	_ = bO
	P = 0
	aR = m.G1
	if aR == 2 {
		goto j
	}
	b = l0
k:
	aY = m.G1
	if aY == 2 {
		goto l
	}
	f = P
m:
	a5 = m.G1
	if a5 == 0 {
		goto n
	}
	G = b
	aC = P
	aD = f
o:
	bU = m.G1
	if aC != 0 {
		goto p
	}
	aE = 1
q:
	H = 0
	bV = m.G1
	if base.B2i32(bV == H)|base.B2i32(aD == H) != 0 {
		goto r
	}
	aF = H
s:
	if aF != 0 {
		goto t
	}
u:
	cz = m.G1
	if cz == 0 {
		goto v
	}
w:
	m.StepsLeft = c
	return
j:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	b = aX
	goto k
x:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aP = 4
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + aP
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = G
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + aP
	m.StepsLeft = c
	return
l:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	f = a4
	goto m
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(b+560)))
	if a6 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+572)))
	if j == 0 {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b+392)))
	a8 = *(*int32)(unsafe.Add(a, uint32(b+400)))
	a9 = *(*int32)(unsafe.Add(a, uint32(b+396)))
	ba = *(*int32)(unsafe.Add(a, uint32(b+304)))
	bb = *(*int32)(unsafe.Add(a, uint32(b+312)))
	bc = *(*int32)(unsafe.Add(a, uint32(b+308)))
	bd = *(*int32)(unsafe.Add(a, uint32(b+216)))
	be = *(*int32)(unsafe.Add(a, uint32(b+224)))
	bf = *(*int32)(unsafe.Add(a, uint32(b+220)))
	bg = *(*int32)(unsafe.Add(a, uint32(b+128)))
	bh = *(*int32)(unsafe.Add(a, uint32(b+136)))
	bi = *(*int32)(unsafe.Add(a, uint32(b+132)))
	bj = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bk = *(*int32)(unsafe.Add(a, uint32(b+48)))
	bl = *(*int32)(unsafe.Add(a, uint32(b+44)))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(b+376))))
	R = int32(*(*int16)(unsafe.Add(a, uint32(b+288))))
	S = int32(*(*int16)(unsafe.Add(a, uint32(b+200))))
	T = int32(*(*int16)(unsafe.Add(a, uint32(b+112))))
	U = int32(*(*int16)(unsafe.Add(a, uint32(b+24))))
	V = *(*int32)(unsafe.Add(a, uint32(b+460)))
	W = *(*int32)(unsafe.Add(a, uint32(b+372)))
	X = *(*int32)(unsafe.Add(a, uint32(b+284)))
	Y = *(*int32)(unsafe.Add(a, uint32(b+196)))
	Z = *(*int32)(unsafe.Add(a, uint32(b+108)))
	*(*int32)(unsafe.Add(a, uint32(j+88))) = V + (W + (X + (Y + Z)))
	*(*int32)(unsafe.Add(a, uint32(j+96))) = U*Z + T*Y + S*X + R*W + Q*V
	*(*int32)(unsafe.Add(a, uint32(j+92))) = U*(bj-(bk+bl)) + T*(bg-(bh+bi)) + S*(bd-(be+bf)) + R*(ba-(bb+bc)) + (a7-(a8+a9))*Q
c:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b+17))))
	if bm&16 == 0 {
		goto y
	}
z:
	*(*int64)(unsafe.Add(a, uint32(b+52))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(b+784)))
	if g == 0 {
		goto d
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if bn != 1 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b+140))) = 0
A:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if bq != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b+228))) = 0
B:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if bt != 1 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b+316))) = 0
C:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if bw != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b+404))) = 0
	k = b
	y = f
D:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(k+12))))
	if bz != 0 {
		A = k
		ar = y
		goto E
	}
	e = k
	am = y
F:
	an = e + 428
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if ao != 0 {
		goto G
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e+452)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bB
H:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(e+1320))) = aq
	*(*int32)(unsafe.Add(a, uint32(e+452))) = aq
	A = e
	ar = am
E:
	bC = *(*int32)(unsafe.Add(a, _consts[45]))
	if bC == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[46]))
	bD = *(*int32)(unsafe.Add(a, _consts[47]))
	if bD == 0 {
		goto I
	}
J:
	bF = *(*int32)(unsafe.Add(a, uint32(B+584)))
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, _consts[48]))
	if bG != 0 {
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if bH&1 != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(B+32)))
	if C != 0 {
		goto K
	}
L:
	as = *(*int32)(unsafe.Add(a, _consts[50]))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(A+17))))
	if bJ&16 != 0 {
		goto M
	}
	bN = m.G0
	E = bN - 16
	m.G0 = E
	bO = 28526916
	bP = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = int32(int64(bP) | int64(int32(1)<<(uint(as)%32)))
	bQ = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = c - 1
	F = Fn11174(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = F
	if F == 0 {
		goto N
	}
	az = F
O:
	aA = 16
	aB = az + aA
	bS = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bS | 4
	m.G0 = E + aA
a:
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	G = A
	aC = base.B2i32(bT&4 == 0)
	aD = ar
	goto o
y:
	m.StepsLeft = c - 1
	Fn5791(m, b)
	a = m.M
	c = m.StepsLeft
	goto z
g:
	aj = b + 340
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak != 0 {
		goto P
	}
	by = *(*int32)(unsafe.Add(a, uint32(b+364)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = by
Q:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b+1320))) = x
	*(*int32)(unsafe.Add(a, uint32(b+364))) = x
	*(*int64)(unsafe.Add(a, uint32(b+404))) = 0
	if g == x {
		e = b
		am = f
		goto F
	}
	k = b
	y = f
	goto D
f:
	ag = b + 252
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah != 0 {
		goto R
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b+276)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bv
S:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b+1320))) = v
	*(*int32)(unsafe.Add(a, uint32(b+276))) = v
	*(*int64)(unsafe.Add(a, uint32(b+316))) = 0
	if g == v {
		goto g
	}
	goto C
e:
	ad = b + 164
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae != 0 {
		goto T
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b+188)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bs
U:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b+1320))) = t
	*(*int32)(unsafe.Add(a, uint32(b+188))) = t
	*(*int64)(unsafe.Add(a, uint32(b+228))) = 0
	if g == t {
		goto f
	}
	goto B
d:
	aa = b + 76
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab != 0 {
		goto V
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b+100)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bp
W:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b+1320))) = r
	*(*int32)(unsafe.Add(a, uint32(b+100))) = r
	*(*int64)(unsafe.Add(a, uint32(b+140))) = 0
	if g == r {
		goto e
	}
	goto A
V:
	q = ab
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q+40)))
	if ac != 0 {
		q = ac
		goto X
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b+100)))
	*(*int32)(unsafe.Add(a, uint32(q+40))) = bo
	goto W
T:
	s = ae
Y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = *(*int32)(unsafe.Add(a, uint32(s+40)))
	if af != 0 {
		s = af
		goto Y
	}
	br = *(*int32)(unsafe.Add(a, uint32(b+188)))
	*(*int32)(unsafe.Add(a, uint32(s+40))) = br
	goto U
R:
	u = ah
Z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u+40)))
	if ai != 0 {
		u = ai
		goto Z
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b+276)))
	*(*int32)(unsafe.Add(a, uint32(u+40))) = bu
	goto S
P:
	w = ak
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	al = *(*int32)(unsafe.Add(a, uint32(w+40)))
	if al != 0 {
		w = al
		goto aa
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+364)))
	*(*int32)(unsafe.Add(a, uint32(w+40))) = bx
	goto Q
G:
	z = ao
ab:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(z+40)))
	if ap != 0 {
		z = ap
		goto ab
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e+452)))
	*(*int32)(unsafe.Add(a, uint32(z+40))) = bA
	goto H
I:
	bE = *(*int32)(unsafe.Add(a, uint32(B+24)))
	if bE != 1 {
		goto a
	}
	goto J
K:
	bI = *(*int32)(unsafe.Add(a, uint32(C+332)))
	if bI != 0 {
		goto a
	}
	goto L
M:
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(bK+20)))
	at = D + 244
	bL = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = int32(int64(bL) | int64(int32(1)<<(uint(as)%32)))
	au = *(*int32)(unsafe.Add(a, uint32(D+228)))
	if au == 0 {
		goto ac
	}
	ax = au
ad:
	ay = ax + 16
	bM = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bM | 4
h:
	goto a
ac:
	av = *(*int32)(unsafe.Add(a, uint32(D+232)))
	if av == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av+24)))
	if aw == 0 {
		goto h
	}
	ax = aw
	goto ad
N:
	m.StepsLeft = c - 1
	bR = Fn8417(m, bQ)
	a = m.M
	c = m.StepsLeft
	az = bR
	goto O
p:
	aE = bU
	goto q
r:
	aF = aE
	goto s
t:
	l = 0
	bW = m.G1
	if bW == 2 {
		goto ae
	}
	h = 67108864
	aG = l
	aH = l
	aI = l
af:
	b5 = m.G1
	if b5 == 2 {
		goto ag
	}
	aJ = l
ah:
	cc = m.G1
	if cc == 0 {
		goto ai
	}
	d = aG
	J = aH
	K = aI
aj:
	ch = m.G1
	if ch == 0 {
		goto ak
	}
	N = h
	O = K
al:
	cl = m.G1
	aM = 0
	if base.B2i32(cl == aM)|base.B2i32(aJ == aM) != 0 {
		goto am
	}
b:
	cn = m.G1
	if cn == 0 {
		goto an
	}
i:
	cy = m.G1
	if cy == 1 {
		goto x
	}
	goto u
ae:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 16
	b0 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	h = b1
	aG = b2
	aH = b4
	aI = b3
	goto af
ao:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aN
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = J
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	goto i
ag:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aJ = cb
	goto ah
ai:
	cd = m.G0
	i = cd - 48
	m.G0 = i
	I = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	ce = *(*int32)(unsafe.Add(a, _consts[47]))
	if ce == I {
		goto ap
	}
	aK = I
aq:
	cg = *(*int32)(unsafe.Add(a, _consts[53]))
	d = i
	J = aK
	K = base.B2i32(cg&h == 0)
	goto aj
ap:
	m.StepsLeft = c - 1
	Fn11519(m, i+4)
	a = m.M
	c = m.StepsLeft
	cf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aK = cf
	goto aq
ak:
	if K != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	o = Fn11174(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	L = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if L == 0 {
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(o+28)))
	aL = *(*int32)(unsafe.Add(a, uint32(ci+16)))
	cj = *(*int32)(unsafe.Add(a, uint32(aL+524)))
	if cj&h == 0 {
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(L+12)))
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ck
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 0
	N = d + 4
	O = aL + 520
	goto al
am:
	aN = 0
	m.StepsLeft = c - 1
	Fn11539(m, N, O, aN)
	a = m.M
	c = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto ao
	}
	goto b
an:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	co = *(*int32)(unsafe.Add(a, _consts[47]))
	if co == 0 {
		goto ar
	}
as:
	m.G0 = d + 48
	goto i
ar:
	m.StepsLeft = c - 1
	Fn11520(m, d+4)
	a = m.M
	c = m.StepsLeft
	goto as
v:
	aO = G + 16
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	cB = cA & 65532
	*(*uint16)(unsafe.Add(a, uint32(aO))) = uint16(cB)
	goto w
}
func Fn6393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, fa, fb, fc, fd, fe, p, ff, fg, fh, fi, fj, fk, fl, fm, fn int32
	var q, S, T, I, br, cF, cG, az, cH, fo, fp, fq, fr, fs, ft, fu int32
	var c, fv, fw, cI, bs, o, fx, cJ, fy, aA, J, fz, cK, cL, bt, fA int32
	var fB, fC, fD, fE, U, fF, fG, fH, fI, fJ, bu, aB, bv, cM, cN, fK int32
	var fL, fM, fN, fO, fP, fQ, cO, fR, fS, bw, bx, aC, fT, cP, fU, fV int32
	var cQ, fW, fX, cR, fY, fZ, f0, f1, f2, f3, V, f4, f5, f6, cS, f7 int32
	var l, f8, f9, aD, ga, by, gb, gc, gd, ge, gf, W, gg, gh, gi, gj int32
	var gk, bz, aE, bA, cT, cU, gl, gm, gn, gp, gq, gr, gs, cV, gt, gu int32
	var bB, bC, aF, gv, cW, gw, gx, cX, gy, gz, cY, gA, gB, gC, gD, gE int32
	var gF, X, gG, gH, gI, cZ, c0, gJ, Y, gK, gL, aG, gM, bD, gN, gO int32
	var gP, gQ, gR, Z, gS, gT, gU, gV, gW, bE, aH, bF, c1, c2, gX, gY int32
	var gZ, g0, g1, g2, g3, c3, g4, g5, bG, bH, aI, g6, c4, g7, g8, c5 int32
	var g9, ha, c6, hb, hc, hd, he, hf, hg, aa, hh, hi, hj, c7, hk, k int32
	var hl, aJ, hm, c8, aK, c9, da, db, dc, aL, v, ab, n, hn, ho, dd int32
	var de, df, dg, hp, bI, dh, di, bJ, hq, hr, hs, K, ht, ac, hu, dj int32
	var dk, hv, hw, bK, aM, hx, dl, hy, hz, hA, hB, hC, dm, hD, hE, aN int32
	var dn, hF, hG, hH, hI, hJ, hK, hL, do, hM, hN, dp, ad, hO, hP, bL int32
	var dq, hQ, bM, dr, bN, hR, ds, hS, hT, bO, hU, hV, hW, hX, hY, hZ int32
	var h0, dt, h1, h2, h3, du, h4, dv, dw, aO, h5, bP, bQ, h6, aP, h7 int32
	var h8, h9, ia, ib, ae, ic, id, ie, ig, ih, af, L, dx, dy, bR, ii int32
	var ij, ik, il, im, in, io, aQ, ip, iq, dz, ir, is, bS, w, it, aR int32
	var iu, dA, iv, iw, aS, ix, iy, aT, iz, iA, dB, iB, bT, iC, iD, iE int32
	var bU, bV, bW, iF, dC, iG, iH, iI, bX, bY, bZ, b0, b1, iJ, iK, iL int32
	var iM, iN, iO, ag, iP, iQ, iR, iS, b2, b3, r, iT, aU, aV, iU, dD int32
	var iV, iW, iX, dE, x, iY, dF, N, ah, iZ, i0, dG, i1, i2, i3, i4 int32
	var i5, i6, i7, y, i8, i9, ja, jb, jc, jd, je, dH, jf, dI, jg, jh int32
	var ji, dJ, jj, jk, dK, dL, jl, jm, jn, jo, jp, jq, dM, jr, js, jt int32
	var ju, jv, dN, jw, O, jx, aW, jy, aX, jz, aY, jA, jB, jC, jD, jE int32
	var b4, jF, jG, jH, ai, dO, dP, jI, jJ, jK, jL, jM, jN, jO, aj, jP int32
	var jQ, dQ, dR, D, dS, ak, jR, jS, jT, dT, jU, jV, b5, jW, aZ, jX int32
	var al, jY, jZ, dU, j0, a0, j1, dV, j2, a1, j3, j4, j5, b6, j6, b7 int32
	var j7, j8, j9, a2, a3, a4, ka, kb, kc, kd, ke, kf, b8, kg, kh, ki int32
	var dW, kj, P, kk, dX, kl, b9, am, an, km, kn, ko, dY, a5, Q, kp int32
	var dZ, s, z, E, A, B, kq, d0, d1, ca, kr, d2, ks, kt, ku, kv int32
	var kw, kx, ky, C, kz, kA, kB, kC, kD, kE, kF, d3, kG, d4, kH, kI int32
	var kJ, d5, kK, kL, d6, d7, kM, kN, kO, kP, kQ, kR, d8, kS, kT, kU int32
	var kV, kW, d9, kX, a6, kY, a7, kZ, a8, k0, a9, k1, k2, k3, k4, k5 int32
	var cb, k6, k7, k8, ao, ea, eb, k9, la, lb, lc, ld, le, lf, ap, lg int32
	var lh, ec, ed, F, ee, aq, li, lj, lk, ef, ll, lm, cc, ln, ba, lo int32
	var ar, lp, lq, eg, lr, bb, ls, eh, lt, bc, lu, lv, lw, cd, lx, ce int32
	var ly, lz, lA, bd, be, bf, lB, lC, lD, lE, lF, lG, cf, lH, lI, lJ int32
	var ei, lK, as, lL, lM, bg, lN, ej, lO, lP, lQ, lR, lS, ek, lT, lU int32
	var bh, el, lV, cg, lW, lX, lY, lZ, l4, l5, l6, l7, em, l8, l9, ch int32
	var ma, en, mb, mc, ci, md, me, mf, mg, mh, mi, eo, mj, mk, ml, ep int32
	var mm, at, mn, mo, mp, cj, bi, mq, mr, ms, au, mt, mu, av, eq, mv int32
	var ck, mw, mx, my, mz, mA, er, mB, mC, es, et, mD, mE, mF, mG, mH int32
	var mI, mJ, eu, mK, mL, bj, mM, cl, ev, mN, mO, cm, cn, bk, mP, ew int32
	var mQ, mR, co, mS, ex, mT, mU, ey, bl, mV, mW, mX, mY, mZ, m0, m1 int32
	var ez, m2, m3, m4, cp, m5, eA, t, m6, m7, cq, eB, eC, m8, m9, cr int32
	var cs, aw, eD, eE, eF, eG, eH, eI, eJ, eK, eL, ct, na, eM, eN, ax int32
	var eO, eP, bm, eQ, eR, nb, nc, ay, eS, nd, cu, ne, nf, ng, nh, ni int32
	var eT, nj, nk, eU, eV, nl, nm, nn, no, np, nq, nr, eW, ns, nt, bn int32
	var nu, cv, eX, nv, nw, cw, cx, bo, nx, eY, ny, nz, cy, nA, eZ, nB int32
	var nC, e0, bp, nD, nE, nF, nG, nH, nI, nJ, e1, nK, nL, nM, cz, nN int32
	var e2, G, nO, nP, cA, e3, e4, nQ, nR, cB, cC, R, e5, e6, cD, e7 int32
	var e8, cE, nS, e9, bq, nT, d, e, f, g, h, i, j, nU, nV, nW int32
	var nX, nY, nZ, u, n0, n1, n2 int32
	_ = iG
	H = 0
	fa = m.G1
	if fa == 2 {
		goto L
	}
	q = l0
	S = l1
	T = l2
	I = l3
	br = H
	cF = H
	cG = H
	az = H
	cH = H
M:
	fo = m.G1
	if fo == 2 {
		goto N
	}
	c = H
O:
	fv = m.G1
	if fv == 0 {
		goto P
	}
	bs = cF
	o = cG
Q:
	fx = m.G1
	if fx == 0 {
		goto R
	}
	aA = bs
	J = cH
S:
	fz = m.G1
	cK = 0
	if base.B2i32(fz == cK)|base.B2i32(c == cK) != 0 {
		goto T
	}
	l = aA
U:
	f8 = m.G1
	if f8 == 0 {
		goto V
	}
	aD = br
W:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(c == 1) != 0 {
		goto X
	}
	Y = aD
Y:
	gK = m.G1
	if gK == 0 {
		goto Z
	}
	aG = az
aa:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(c == 2) != 0 {
		goto ab
	}
	k = q
ac:
	hl = m.G1
	if hl != 0 {
		goto ad
	}
	aJ = Y - 2
ae:
	hm = m.G1
	if hm == 0 {
		goto af
	}
	aL = I
	v = Y
	ab = aJ
	n = J
ag:
	hn = m.G1
	if hn == 0 {
		goto ah
	}
	bJ = aL
ai:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(c == 3) != 0 {
		goto aj
	}
	K = bJ
ak:
	ht = m.G1
	if ht != 0 {
		goto al
	}
	ac = base.B2i32(K < 0)
am:
	hu = m.G1
	if hu == 0 {
		goto an
	}
	aM = K
ao:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(c == 4) != 0 {
		goto ap
	}
	dv = l
aq:
	dw = aM
	aO = dv
ar:
	h5 = m.G1
	if h5 == 0 {
		goto as
	}
	bQ = dw
at:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(c == 5) != 0 {
		goto au
	}
av:
	b2 = bQ
	b3 = aO
	r = ac
k:
	iT = m.G1
	if iT == 0 {
		goto aw
	}
	aU = b2
	aV = b3
ax:
	iU = m.G1
	if aU != 0 {
		goto ay
	}
	dD = 1
az:
	if dD != 0 {
		goto aA
	}
	x = aV
aB:
	iY = m.G1
	if iY == 0 {
		goto aC
	}
	N = aU
	ah = v
aD:
	iZ = m.G1
	if iZ == 0 {
		goto aE
	}
aF:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(c == 7) != 0 {
		goto aG
	}
	O = ah
aH:
	jx = m.G1
	if jx == 0 {
		goto aI
	}
	aW = N
aJ:
	jy = m.G1
	if jy == 0 {
		goto aK
	}
	aX = aW
aL:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(c == 8) != 0 {
		goto aM
	}
	P = O
aN:
	kk = m.G1
	if kk == 0 {
		goto aO
	}
	am = aX
	an = P
d:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(c == 9) != 0 {
		goto aP
	}
	dY = an
aQ:
	a5 = am
	Q = dY
l:
	kp = m.G1
	if kp == 0 {
		goto aR
	}
	s = a5
	z = Q
	E = x
	A = r
	B = n
aS:
	kq = m.G1
	if kq == 0 {
		goto aT
	}
	ca = k
aU:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(c == 10) != 0 {
		goto aV
	}
	a6 = ca
aW:
	kY = m.G1
	if kY == 0 {
		goto aX
	}
	a7 = a6
aY:
	kZ = m.G1
	if kZ == 0 {
		goto aZ
	}
	a8 = a7
a0:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(c == 11) != 0 {
		goto a1
	}
	as = E
a2:
	lL = m.G1
	if lL == 0 {
		goto a3
	}
	bg = a8
a4:
	lN = m.G1
	if base.B2i32(lN == 0)|base.B2i32(c == 12) != 0 {
		goto a5
	}
	at = bg
a6:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(c == 13) != 0 {
		goto a7
	}
a8:
	mp = m.G1
	if mp == 0 {
		cE = at
		goto m
	}
	cj = at
	bi = as
a9:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(c == 14) != 0 {
		goto ba
	}
	au = bi
bb:
	mt = m.G1
	mu = m.G1
	if mu != 0 {
		goto bc
	}
	av = au
bd:
	if av != 0 {
		goto be
	}
	eq = 1
bf:
	if eq != 0 {
		goto bg
	}
	t = av
bh:
	m6 = m.G1
	if m6 == 0 {
		goto bi
	}
	eH = t
	eI = s
	eJ = z
	eK = au
	eL = A
	ct = B
bj:
	na = m.G1
	if na == 0 {
		goto bk
	}
	eN = eH
bl:
	ax = eN
	eO = eI
	eP = eJ
	bm = eK
	eQ = eL
	eR = ct
bm:
	nb = m.G1
	nc = m.G1
	if nc != 0 {
		goto bn
	}
	ay = bm
bo:
	if ay != 0 {
		goto bp
	}
	eS = 1
bq:
	if eS != 0 {
		goto br
	}
	G = ay
bs:
	nO = m.G1
	if nO == 0 {
		goto bt
	}
	e8 = ax
bu:
	cE = e8
m:
	nS = m.G1
	if nS != 0 {
		goto bv
	}
	e9 = 1
bw:
	bq = e9
e:
	nT = m.G1
	if nT == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 36
	fe = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(p)))
	fg = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(p)+20))
	fk = *(*int32)(unsafe.Add(a, uint32(p)+24))
	fl = *(*int32)(unsafe.Add(a, uint32(p)+28))
	fm = *(*int32)(unsafe.Add(a, uint32(p)+32))
	fn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = ff
	S = fn
	T = fg
	I = fh
	br = fi
	cF = fj
	cG = fk
	az = fl
	cH = fm
	goto M
a:
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = j
	nW = m.G2
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = nY + 4
	nZ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = i
	n0 = m.G2
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = n2 + 36
	m.StepsLeft = b
	return 0
N:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	c = fu
	goto O
P:
	fw = m.G0
	cI = fw - 16
	m.G0 = cI
	bs = base.B2i32(q != 2)
	o = cI
	goto Q
R:
	cJ = 0
	if bs == cJ {
		bq = cJ
		goto e
	}
	fy = *(*int32)(unsafe.Add(a, _consts[54]))
	aA = fy
	J = 0
	goto S
T:
	cL = 2
	bt = 0
	fA = m.G1
	if fA == cL {
		goto by
	}
	bu = q
	aB = aA
	bv = cL
	cM = bt
	cN = bt
bz:
	fK = m.G1
	if fK == 2 {
		goto bA
	}
	cO = bt
bB:
	fR = m.G1
	if fR == 0 {
		goto bC
	}
	bx = cM
	aC = cN
bD:
	fT = m.G1
	cP = 0
	if base.B2i32(fT == cP)|base.B2i32(cO == cP) != 0 {
		goto bE
	}
	cQ = aB
bF:
	fW = m.G1
	if fW == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f7 = m.G1
	if f7 == 1 {
		d = q
		e = I
		f = br
		g = aA
		h = az
		i = J
		j = 0
		goto a
	}
	l = cS
	goto U
by:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 20
	fE = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(U)))
	fG = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(U)+16))
	bu = fF
	aB = fG
	bv = fH
	cM = fJ
	cN = fI
	goto bz
bH:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = 0
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bu
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bx
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 20
	cS = 0
	goto n
bA:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	cO = fQ
	goto bB
bC:
	fS = m.G0
	bw = fS - 16
	m.G0 = bw
	bx = bw + 12
	aC = bw
	goto bD
bE:
	m.StepsLeft = b - 1
	fU = Fn6050(m, bu, aB, bx)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		goto bH
	}
	cQ = fU
	goto bF
bG:
	fX = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	m.G0 = aC + 16
	if cQ != 0 {
		goto bI
	}
	cR = bv
bJ:
	cS = cR
	goto n
bI:
	cR = fX
	goto bJ
V:
	f9 = *(*int32)(unsafe.Add(a, _consts[55]))
	aD = f9
	goto W
X:
	by = 0
	gb = m.G1
	if gb == 2 {
		goto bK
	}
	bz = q
	aE = aD
	bA = 10
	cT = by
	cU = by
bL:
	gl = m.G1
	if gl == 2 {
		goto bM
	}
	cV = by
bN:
	gt = m.G1
	if gt == 0 {
		goto bO
	}
	bC = cT
	aF = cU
bP:
	gv = m.G1
	cW = 0
	if base.B2i32(gv == cW)|base.B2i32(cV == cW) != 0 {
		goto bQ
	}
	cX = aE
bR:
	gy = m.G1
	if gy == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	c0 = 1
	gJ = m.G1
	if gJ == c0 {
		d = q
		e = I
		f = aD
		g = l
		h = az
		i = J
		j = c0
		goto a
	}
	Y = cZ
	goto Y
bK:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 20
	gf = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(W)))
	gh = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(W)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(W)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(W)+16))
	bz = gg
	aE = gh
	bA = gi
	cT = gk
	cU = gj
	goto bL
bT:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = 0
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bz
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bC
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 20
	cZ = 0
	goto o
bM:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	cV = gs
	goto bN
bO:
	gu = m.G0
	bB = gu - 16
	m.G0 = bB
	bC = bB + 12
	aF = bB
	goto bP
bQ:
	m.StepsLeft = b - 1
	gw = Fn6050(m, bz, aE, bC)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		goto bT
	}
	cX = gw
	goto bR
bS:
	gz = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	m.G0 = aF + 16
	if cX != 0 {
		goto bU
	}
	cY = bA
bV:
	cZ = cY
	goto o
bU:
	cY = gz
	goto bV
Z:
	gL = *(*int32)(unsafe.Add(a, _consts[56]))
	aG = gL
	goto aa
ab:
	bD = 0
	gN = m.G1
	if gN == 2 {
		goto bW
	}
	bE = q
	aH = aG
	bF = 10
	c1 = bD
	c2 = bD
bX:
	gX = m.G1
	if gX == 2 {
		goto bY
	}
	c3 = bD
bZ:
	g4 = m.G1
	if g4 == 0 {
		goto b0
	}
	bH = c1
	aI = c2
b1:
	g6 = m.G1
	c4 = 0
	if base.B2i32(g6 == c4)|base.B2i32(c3 == c4) != 0 {
		goto b2
	}
	c5 = aH
b3:
	g9 = m.G1
	if g9 == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hk = m.G1
	if hk == 1 {
		d = q
		e = I
		f = Y
		g = l
		h = aG
		i = J
		j = 2
		goto a
	}
	k = c7
	goto ac
bW:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 20
	gR = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(Z)))
	gT = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	gW = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	bE = gS
	aH = gT
	bF = gU
	c1 = gW
	c2 = gV
	goto bX
b5:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = 0
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bE
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = bH
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 20
	c7 = 0
	goto p
bY:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	c3 = g3
	goto bZ
b0:
	g5 = m.G0
	bG = g5 - 16
	m.G0 = bG
	bH = bG + 12
	aI = bG
	goto b1
b2:
	m.StepsLeft = b - 1
	g7 = Fn6050(m, bE, aH, bH)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		goto b5
	}
	c5 = g7
	goto b3
b4:
	ha = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	m.G0 = aI + 16
	if c5 != 0 {
		goto b6
	}
	c6 = bF
b7:
	c7 = c6
	goto p
b6:
	c6 = ha
	goto b7
ad:
	aJ = aG
	goto ae
af:
	switch aJ {
	case 0, 8:
		goto b8
	default:
		da = Y
		db = aJ
		dc = J
	}
b9:
	aL = base.B2i32(l == 2)
	v = da
	ab = db
	n = dc
	goto ag
b8:
	c8 = 1
	aK = 10
	c9 = base.B2i32(k == aK)
	if k == aK {
		s = I
		z = aK
		E = l
		A = c9
		B = c8
		goto aS
	}
	da = aK
	db = c9
	dc = c8
	goto b9
ah:
	if aL != 0 {
		b2 = aL
		b3 = l
		r = ab
		goto k
	}
	ho = m.G0
	dd = *(*int32)(unsafe.Add(a, _consts[47]))
	if dd != 0 {
		bI = dd
		goto q
	}
	de = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(ho-16)+12)) = de
	df = 0
	dg = *(*int32)(unsafe.Add(a, uint32(de+28)))
	if dg == df {
		bI = df
		goto q
	}
	hp = *(*int32)(unsafe.Add(a, uint32(dg+12)))
	bI = hp
q:
	dh = *(*int32)(unsafe.Add(a, uint32(bI+312)))
	di = base.B2i32(dh == 2)
	if dh == 2 {
		b2 = di
		b3 = l
		r = ab
		goto k
	}
	bJ = di
	goto ai
aj:
	m.StepsLeft = b - 1
	hr = Fn4621(m, l)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		d = k
		e = bJ
		f = v
		g = l
		h = ab
		i = n
		j = 3
		goto a
	}
	K = hr
	goto ak
al:
	ac = ab
	goto am
an:
	if ac != 0 {
		dw = K
		aO = l
		goto ar
	}
	dj = 0
	if K < dj {
		bK = dj
		goto r
	}
	dk = K & 16777215
	hv = *(*int32)(unsafe.Add(a, _consts[4]))
	if hv <= dk {
		bK = 0
		goto r
	}
	hw = *(*int32)(unsafe.Add(a, uint32(dk<<4)+uint32(_consts[5])))
	bK = hw
r:
	aM = bK
	goto ao
ap:
	dl = 0
	hy = m.G1
	if hy == 2 {
		goto ca
	}
	aN = aM
	dn = dl
cb:
	hF = m.G1
	if hF == 2 {
		goto cc
	}
	do = dl
cd:
	hM = m.G1
	if hM == 0 {
		goto ce
	}
	ad = dn
cf:
	hO = m.G1
	if hO == 0 {
		goto cg
	}
	bN = aN
ch:
	hR = m.G1
	ds = 0
	if base.B2i32(hR == ds)|base.B2i32(do == ds) != 0 {
		goto ci
	}
cj:
	hT = m.G1
	if hT == 0 {
		goto ck
	}
	bO = bN
s:
	hU = m.G1
	if hU == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	h4 = m.G1
	if h4 == 1 {
		d = k
		e = aM
		f = v
		g = l
		h = ac
		i = n
		j = 4
		goto a
	}
	dv = du
	goto aq
ca:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 8
	hC = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(hC)))
	hD = *(*int32)(unsafe.Add(a, uint32(dm)))
	hE = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	aN = hD
	dn = hE
	goto cb
cm:
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = 0
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 4
	h0 = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = bN
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = ad
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 8
	du = 0
	goto t
cc:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 4
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	do = hL
	goto cd
ce:
	hN = m.G0
	dp = hN - 16
	m.G0 = dp
	ad = dp
	goto cf
cg:
	if aN == 0 {
		goto cn
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aN+68)))
	bL = hP & 16777215
	dq = base.B2i32(255 < uint32(bL))
	if dq == 0 {
		goto co
	}
	dr = dq
cp:
	*(*int32)(unsafe.Add(a, uint32(ad))) = bL
	bN = dr
	goto ch
cn:
	bO = 2
	goto s
co:
	hQ = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	bM = Fn4056(m, hQ, bL)
	a = m.M
	b = m.StepsLeft
	if bM != 2 {
		bO = bM
		goto s
	}
	dr = bM
	goto cp
ci:
	m.StepsLeft = b - 1
	Fn5129(m, 25184161, ad)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		goto cm
	}
	goto cj
ck:
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	m.G0 = ad + 16
	du = bO
	goto t
as:
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	if n != 0 {
		goto cq
	}
	bP = 25241827
cr:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bP
	bQ = bP
	goto at
cq:
	bP = 25242003
	goto cr
au:
	aP = 0
	h7 = m.G1
	if h7 == 2 {
		goto cs
	}
	af = 25289344
	L = o
	dx = aP
	dy = aP
	bR = aP
ct:
	ii = m.G1
	if ii == 2 {
		goto cu
	}
	aQ = aP
cv:
	ip = m.G1
	if ip == 0 {
		goto cw
	}
	bS = dx
	w = dy
cx:
	it = m.G1
	if it == 0 {
		goto cy
	}
	aR = bS
cz:
	iu = m.G1
	dA = 0
	if base.B2i32(iu == dA)|base.B2i32(aQ == dA) != 0 {
		goto cA
	}
	aS = aR
cB:
	ix = m.G1
	if ix == 0 {
		goto cC
	}
	aT = bR
cD:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(aQ == 1) != 0 {
		goto cE
	}
	bT = L
cF:
	iC = m.G1
	if iC == 0 {
		goto cG
	}
	bU = af
	bV = bT
	bW = aS
cH:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(aQ == 2) != 0 {
		goto cI
	}
u:
	iI = m.G1
	if iI == 0 {
		goto cJ
	}
v:
	iS = m.G1
	if iS == 1 {
		d = k
		e = bQ
		f = v
		g = aO
		h = ac
		i = n
		j = 5
		goto a
	}
	goto av
cs:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 20
	ib = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ib)))
	ic = *(*int32)(unsafe.Add(a, uint32(ae)))
	id = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ie = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ig = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	ih = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = ic
	L = ih
	dx = id
	dy = ie
	bR = ig
	goto ct
f:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = b1
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 4
	iO = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bX
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = b0
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 20
	goto v
cu:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	aQ = io
	goto cv
cw:
	iq = m.G0
	dz = iq - 16
	m.G0 = dz
	m.StepsLeft = b - 1
	ir = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	bS = base.B2i32(is == 2)
	w = dz
	goto cx
cy:
	if bS != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = L
	aR = w + 8
	goto cz
cA:
	m.StepsLeft = b - 1
	iv = Fn11179(m, aR)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		bX = af
		bY = L
		bZ = aR
		b0 = bR
		b1 = 0
		goto f
	}
	aS = iv
	goto cB
cC:
	iy = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aT = iy
	goto cD
cE:
	m.StepsLeft = b - 1
	iA = Fn5107(m, 0, aS, aT, af, L)
	a = m.M
	b = m.StepsLeft
	dB = 1
	iB = m.G1
	if iB == dB {
		bX = af
		bY = L
		bZ = aS
		b0 = aT
		b1 = dB
		goto f
	}
	bT = iA
	goto cF
cG:
	iD = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bT
	iE = *(*int32)(unsafe.Add(a, _consts[58]))
	bU = iD
	bV = iE
	bW = w + 12
	goto cH
cI:
	dC = 1
	m.StepsLeft = b - 1
	iG = Fn11034(m, bU, bV, dC, bW)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == dC {
		bX = bU
		bY = bV
		bZ = bW
		b0 = aT
		b1 = 2
		goto f
	}
	goto u
cJ:
	m.G0 = w + 16
	goto v
aw:
	aU = base.B2i32(v&-9 == 2)
	aV = 0
	goto ax
ay:
	dD = iU
	goto az
aA:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(c == 6) != 0 {
		goto cK
	}
	dE = aV
cL:
	x = dE
	goto aB
cK:
	m.StepsLeft = b - 1
	iW = Fn4627(m, v)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		d = k
		e = aU
		f = v
		g = aV
		h = r
		i = n
		j = 6
		goto a
	}
	dE = iW
	goto cL
aC:
	dF = 2
	N = k - dF
	ah = dF
	goto aD
aE:
	switch N {
	case 0:
		a5 = N
		Q = ah
		goto l
	default:
	case 8:
		eH = k
		eI = N
		eJ = ah
		eK = x
		eL = r
		ct = n
		goto bj
	}
	goto aF
aG:
	dG = 0
	i1 = m.G1
	if i1 == 2 {
		goto cM
	}
	y = k
cN:
	i8 = m.G1
	if i8 == 2 {
		goto cO
	}
	dH = dG
cP:
	jf = m.G1
	if jf != 0 {
		goto cQ
	}
	dI = base.B2i32(y == 0)
cR:
	jg = m.G1
	if jg == 0 {
		goto cS
	}
cT:
	ji = m.G1
	dJ = 0
	if base.B2i32(ji == dJ)|base.B2i32(dH == dJ) != 0 {
		goto cU
	}
	dK = y
cV:
	dL = dK
cW:
	jl = m.G1
	if jl == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	jw = m.G1
	if jw == 1 {
		d = k
		e = N
		f = ah
		g = x
		h = r
		i = n
		j = 7
		goto a
	}
	O = dN
	goto aH
cM:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 4
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	y = i7
	goto cN
cY:
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = 0
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	dM = 4
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + dM
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(js))) = y
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + dM
	dN = 0
	goto w
cO:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 4
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	dH = je
	goto cP
cQ:
	dI = dG
	goto cR
cS:
	if dI != 0 {
		goto x
	}
	if y&3 != 0 {
		goto x
	}
	jh = *(*int32)(unsafe.Add(a, uint32(y)))
	if jh&31 == 5 {
		dL = y
		goto cW
	}
x:
	goto cT
cU:
	m.StepsLeft = b - 1
	jj = Fn7702(m, y, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		goto cY
	}
	dK = jj
	goto cV
cX:
	dN = dL
	goto w
aI:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = O
	aW = base.B2i32(O == 2)
	goto aJ
aK:
	if aW != 0 {
		am = aW
		an = O
		goto d
	}
	aX = o + 12
	goto aL
aM:
	aY = 0
	jA = m.G1
	if jA == 2 {
		goto cZ
	}
	ai = aX
	dO = aY
	dP = aY
c0:
	jI = m.G1
	if jI == 2 {
		goto c1
	}
	aj = aY
c2:
	jP = m.G1
	if jP == 0 {
		goto c3
	}
	D = dO
	dS = aY
	ak = dP
c4:
	jR = m.G1
	if jR == 0 {
		goto c5
	}
c6:
	jT = m.G1
	dT = 0
	if base.B2i32(jT == dT)|base.B2i32(aj == dT) != 0 {
		goto c7
	}
	b5 = D
c8:
	jW = m.G1
	if jW == 0 {
		goto c9
	}
da:
	aZ = b5
db:
	jX = m.G1
	if jX != 0 {
		goto dc
	}
	al = ak + 12
dd:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(aj == 1) != 0 {
		goto de
	}
	a0 = aZ
df:
	j1 = m.G1
	if j1 == 0 {
		goto dg
	}
	a1 = a0
dh:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(aj == 2) != 0 {
		goto di
	}
dj:
	j5 = m.G1
	if j5 == 0 {
		goto dk
	}
	b6 = a1
dl:
	j6 = m.G1
	if j6 == 0 {
		goto dm
	}
	b7 = b6
dn:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(aj == 3) != 0 {
		goto do
	}
dp:
	j9 = m.G1
	if j9 == 0 {
		goto dq
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	kj = m.G1
	if kj == 1 {
		d = k
		e = aX
		f = O
		g = x
		h = r
		i = n
		j = 8
		goto a
	}
	P = dW
	goto aN
cZ:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 12
	jE = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(jE)))
	jF = *(*int32)(unsafe.Add(a, uint32(b4)))
	jG = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	ai = jF
	dO = jG
	dP = jH
	goto c0
b:
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = a4
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 4
	kf = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = a2
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = ak
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 12
	dW = 0
	goto y
c1:
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL - 4
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	aj = jO
	goto c2
c3:
	jQ = m.G0
	dQ = jQ - 16
	m.G0 = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(ai)))
	D = dR
	dS = base.B2i32(dR == 0)
	ak = dQ
	goto c4
c5:
	if dS != 0 {
		goto z
	}
	if D&3 != 0 {
		goto z
	}
	jS = *(*int32)(unsafe.Add(a, uint32(D)))
	if jS&31 == 5 {
		aZ = D
		goto db
	}
z:
	goto c6
c7:
	m.StepsLeft = b - 1
	jU = Fn7699(m, D, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		a2 = ai
		a3 = D
		a4 = 0
		goto b
	}
	b5 = jU
	goto c8
c9:
	*(*int32)(unsafe.Add(a, uint32(ai))) = b5
	goto da
dc:
	al = ai
	goto dd
de:
	m.StepsLeft = b - 1
	jZ = Fn9659(m, aZ, al)
	a = m.M
	b = m.StepsLeft
	dU = 1
	j0 = m.G1
	if j0 == dU {
		a2 = al
		a3 = aZ
		a4 = dU
		goto b
	}
	a0 = jZ
	goto df
dg:
	if a0 != 0 {
		b6 = a0
		goto dl
	}
	dV = *(*int32)(unsafe.Add(a, _consts[3]))
	j2 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if j2 != 0 {
		b7 = dV
		goto dn
	}
	a1 = dV
	goto dh
di:
	m.StepsLeft = b - 1
	Fn5099(m, a1, 25258388, 0)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		a2 = al
		a3 = a1
		a4 = 2
		goto b
	}
	goto dj
dk:
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	m.G0 = ak + 16
	dW = b6
	goto y
do:
	m.StepsLeft = b - 1
	Fn5099(m, b7, 25221314, 0)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		a2 = al
		a3 = b7
		a4 = 3
		goto b
	}
	goto dp
dq:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	kl = base.B2i32(dX != 45)
	if dX != 45 {
		am = kl
		an = P
		goto d
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(P+1))))
	if b9 != 0 {
		am = b9
		an = P
		goto d
	}
	a5 = b9
	Q = 2
	goto l
aP:
	m.StepsLeft = b - 1
	kn = Fn4627(m, k)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		d = k
		e = am
		f = an
		g = x
		h = r
		i = n
		j = 9
		goto a
	}
	dY = kn
	goto aQ
aR:
	if Q == x {
		goto dr
	}
	dZ = Q
ds:
	ax = dZ
	eO = a5
	eP = Q
	bm = x
	eQ = r
	eR = n
	goto bm
dr:
	dZ = 2
	goto ds
aT:
	d0 = 0
	d1 = base.B2i32(E != 2)
	if d1 == d0 {
		bq = d0
		goto e
	}
	ca = d1
	goto aU
aV:
	d2 = 0
	ks = m.G1
	if ks == 2 {
		goto dt
	}
	C = E
du:
	kz = m.G1
	if kz == 2 {
		goto dv
	}
	d3 = d2
dw:
	kG = m.G1
	if kG != 0 {
		goto dx
	}
	d4 = base.B2i32(C == 0)
dy:
	kH = m.G1
	if kH == 0 {
		goto dz
	}
dA:
	kJ = m.G1
	d5 = 0
	if base.B2i32(kJ == d5)|base.B2i32(d3 == d5) != 0 {
		goto dB
	}
	d6 = C
dC:
	d7 = d6
dD:
	kM = m.G1
	if kM == 0 {
		goto dE
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	kX = m.G1
	if kX == 1 {
		d = ca
		e = s
		f = z
		g = E
		h = A
		i = B
		j = 10
		goto a
	}
	a6 = d9
	goto aW
dt:
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv - 4
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	C = ky
	goto du
dF:
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = 0
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	d8 = 4
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + d8
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = C
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW + d8
	d9 = 0
	goto A
dv:
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC - 4
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	d3 = kF
	goto dw
dx:
	d4 = d2
	goto dy
dz:
	if d4 != 0 {
		goto B
	}
	if C&3 != 0 {
		goto B
	}
	kI = *(*int32)(unsafe.Add(a, uint32(C)))
	if kI&31 == 5 {
		d7 = C
		goto dD
	}
B:
	goto dA
dB:
	m.StepsLeft = b - 1
	kK = Fn7702(m, C, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		goto dF
	}
	d6 = kK
	goto dC
dE:
	d9 = d7
	goto A
aX:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = a6
	a7 = base.B2i32(a6 == 2)
	goto aY
aZ:
	if a7 != 0 {
		cj = a7
		bi = E
		goto a9
	}
	a8 = o + 12
	goto a0
a1:
	a9 = 0
	k1 = m.G1
	if k1 == 2 {
		goto dG
	}
	ao = a8
	ea = a9
	eb = a9
dH:
	k9 = m.G1
	if k9 == 2 {
		goto dI
	}
	ap = a9
dJ:
	lg = m.G1
	if lg == 0 {
		goto dK
	}
	F = ea
	ee = a9
	aq = eb
dL:
	li = m.G1
	if li == 0 {
		goto dM
	}
dN:
	lk = m.G1
	ef = 0
	if base.B2i32(lk == ef)|base.B2i32(ap == ef) != 0 {
		goto dO
	}
	cc = F
dP:
	ln = m.G1
	if ln == 0 {
		goto dQ
	}
dR:
	ba = cc
dS:
	lo = m.G1
	if lo != 0 {
		goto dT
	}
	ar = aq + 12
dU:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(ap == 1) != 0 {
		goto dV
	}
	bb = ba
dW:
	ls = m.G1
	if ls == 0 {
		goto dX
	}
	bc = bb
dY:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(ap == 2) != 0 {
		goto dZ
	}
d0:
	lw = m.G1
	if lw == 0 {
		goto d1
	}
	cd = bc
d2:
	lx = m.G1
	if lx == 0 {
		goto d3
	}
	ce = cd
d4:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(ap == 3) != 0 {
		goto d5
	}
d6:
	lA = m.G1
	if lA == 0 {
		goto d7
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	lK = m.G1
	if lK == 1 {
		d = a8
		e = s
		f = z
		g = E
		h = A
		i = B
		j = 11
		goto a
	}
	as = ei
	goto a2
dG:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 12
	k5 = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(k5)))
	k6 = *(*int32)(unsafe.Add(a, uint32(cb)))
	k7 = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	ao = k6
	ea = k7
	eb = k8
	goto dH
c:
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = bf
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + 4
	lG = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = bd
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = aq
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ + 12
	ei = 0
	goto C
dI:
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc - 4
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	ap = lf
	goto dJ
dK:
	lh = m.G0
	ec = lh - 16
	m.G0 = ec
	ed = *(*int32)(unsafe.Add(a, uint32(ao)))
	F = ed
	ee = base.B2i32(ed == 0)
	aq = ec
	goto dL
dM:
	if ee != 0 {
		goto D
	}
	if F&3 != 0 {
		goto D
	}
	lj = *(*int32)(unsafe.Add(a, uint32(F)))
	if lj&31 == 5 {
		ba = F
		goto dS
	}
D:
	goto dN
dO:
	m.StepsLeft = b - 1
	ll = Fn7699(m, F, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	lm = m.G1
	if lm == 1 {
		bd = ao
		be = F
		bf = 0
		goto c
	}
	cc = ll
	goto dP
dQ:
	*(*int32)(unsafe.Add(a, uint32(ao))) = cc
	goto dR
dT:
	ar = ao
	goto dU
dV:
	m.StepsLeft = b - 1
	lq = Fn9659(m, ba, ar)
	a = m.M
	b = m.StepsLeft
	eg = 1
	lr = m.G1
	if lr == eg {
		bd = ar
		be = ba
		bf = eg
		goto c
	}
	bb = lq
	goto dW
dX:
	if bb != 0 {
		cd = bb
		goto d2
	}
	eh = *(*int32)(unsafe.Add(a, _consts[3]))
	lt = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if lt != 0 {
		ce = eh
		goto d4
	}
	bc = eh
	goto dY
dZ:
	m.StepsLeft = b - 1
	Fn5099(m, bc, 25258388, 0)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		bd = ar
		be = bc
		bf = 2
		goto c
	}
	goto d0
d1:
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	m.G0 = aq + 16
	ei = cd
	goto C
d5:
	m.StepsLeft = b - 1
	Fn5099(m, ce, 25221314, 0)
	a = m.M
	b = m.StepsLeft
	lz = m.G1
	if lz == 1 {
		bd = ar
		be = ce
		bf = 3
		goto c
	}
	goto d6
d7:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	lM = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bg = lM
	goto a4
a5:
	ej = 0
	lO = m.G1
	if lO == 2 {
		goto d8
	}
	bh = bg
	el = ej
d9:
	lV = m.G1
	if lV != 0 {
		goto ea
	}
	cg = 0
eb:
	lW = m.G1
	lX = m.G1
	if lX == 2 {
		goto ec
	}
	em = ej
ed:
	if base.B2i32(lW == 0)|base.B2i32(em == 0) != 0 {
		goto ee
	}
	ch = bh
ef:
	ma = m.G1
	if ma == 0 {
		goto eg
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	mm = m.G1
	if mm == 1 {
		d = bg
		e = s
		f = z
		g = as
		h = A
		i = B
		j = 12
		goto a
	}
	at = ep
	goto a6
eh:
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(me))) = 0
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh + 4
	mi = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = bh
	*(*int32)(unsafe.Add(a, uint32(eo)+4)) = cg
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + 8
	ep = 0
	goto E
d8:
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR - 8
	lS = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(lS)))
	lT = *(*int32)(unsafe.Add(a, uint32(ek)))
	lU = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	bh = lT
	el = lU
	goto d9
ea:
	cg = el
	goto eb
ec:
	lY = m.G2
	lZ = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l4 - 4
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	em = l7
	goto ed
ee:
	m.StepsLeft = b - 1
	l8 = Fn4623(m, bh)
	a = m.M
	b = m.StepsLeft
	l9 = m.G1
	if l9 == 1 {
		goto eh
	}
	ch = l8
	goto ef
eg:
	if ch < 0 {
		ci = cg
		goto F
	}
	en = ch & 16777215
	mb = *(*int32)(unsafe.Add(a, _consts[4]))
	if mb <= en {
		ci = 0
		goto F
	}
	mc = *(*int32)(unsafe.Add(a, uint32(en<<4)+uint32(_consts[5])))
	ci = mc
F:
	ep = ci
	goto E
a7:
	m.StepsLeft = b - 1
	Fn6394(m, as, at, S, T, s)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		d = at
		e = s
		f = z
		g = as
		h = A
		i = B
		j = 13
		goto a
	}
	goto a8
ba:
	m.StepsLeft = b - 1
	mr = Fn4627(m, bi)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		d = cj
		e = s
		f = z
		g = bi
		h = A
		i = B
		j = 14
		goto a
	}
	au = mr
	goto bb
bc:
	av = cj
	goto bd
be:
	eq = mt
	goto bf
bg:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(c == 15) != 0 {
		goto ei
	}
	eA = av
ej:
	t = eA
	goto bh
ei:
	ck = 0
	mw = m.G1
	if mw == 2 {
		goto ek
	}
	es = ck
	et = ck
el:
	mD = m.G1
	if mD == 2 {
		goto em
	}
	eu = ck
en:
	mK = m.G1
	if mK == 0 {
		goto eo
	}
	bj = et
ep:
	mM = m.G1
	if mM == 0 {
		goto eq
	}
	cn = es
	bk = bj
er:
	mP = m.G1
	ew = 0
	if base.B2i32(mP == ew)|base.B2i32(eu == ew) != 0 {
		goto es
	}
	co = cn
et:
	mS = m.G1
	if mS == 0 {
		goto eu
	}
	ey = bk
ev:
	bl = ey
g:
	mV = m.G1
	if mV == 0 {
		goto ew
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m5 = m.G1
	if m5 == 1 {
		d = av
		e = s
		f = z
		g = au
		h = A
		i = B
		j = 15
		goto a
	}
	eA = cp
	goto ej
ek:
	mx = m.G2
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = mz - 8
	mA = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(mA)))
	mB = *(*int32)(unsafe.Add(a, uint32(er)))
	mC = *(*int32)(unsafe.Add(a, uint32(er)+4))
	es = mC
	et = mB
	goto el
ex:
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = 0
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 + 4
	m1 = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = bk
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = cn
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 + 8
	cp = 0
	goto h
em:
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG - 4
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	eu = mJ
	goto en
eo:
	mL = *(*int32)(unsafe.Add(a, _consts[59]))
	bj = mL
	goto ep
eq:
	if bj != 0 {
		bl = bj
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, _consts[60]))
	if !(0 <= cl) {
		cn = cl
		bk = 0
		goto er
	}
	ev = cl & 16777215
	mN = *(*int32)(unsafe.Add(a, _consts[4]))
	if ev < mN {
		goto ey
	}
	cm = 0
ez:
	*(*int32)(unsafe.Add(a, _consts[59])) = cm
	cp = cm
	goto h
ey:
	mO = *(*int32)(unsafe.Add(a, uint32(ev<<4)+uint32(_consts[5])))
	cm = mO
	goto ez
es:
	m.StepsLeft = b - 1
	mQ = Fn4678(m)
	a = m.M
	b = m.StepsLeft
	mR = m.G1
	if mR == 1 {
		goto ex
	}
	co = mQ
	goto et
eu:
	if co < 0 {
		bl = bk
		goto g
	}
	ex = co & 16777215
	mT = *(*int32)(unsafe.Add(a, _consts[4]))
	if mT <= ex {
		bl = 0
		goto g
	}
	mU = *(*int32)(unsafe.Add(a, uint32(ex<<4)+uint32(_consts[5])))
	ey = mU
	goto ev
ew:
	cp = bl
	goto h
bi:
	m7 = *(*int32)(unsafe.Add(a, _consts[44]))
	if m7 == t {
		goto eA
	}
	cq = *(*int32)(unsafe.Add(a, _consts[61]))
	if cq != 0 {
		cs = cq
		goto G
	}
	eB = *(*int32)(unsafe.Add(a, _consts[62]))
	if eB < 0 {
		cs = cq
		goto G
	}
	eC = eB & 16777215
	m8 = *(*int32)(unsafe.Add(a, _consts[4]))
	if eC < m8 {
		goto eB
	}
	cr = 0
eC:
	*(*int32)(unsafe.Add(a, _consts[61])) = cr
	cs = cr
G:
	aw = cs
eD:
	switch aw {
	case 0, 2:
		goto H
	default:
	}
	if t == aw {
		goto H
	}
	eF = aw
	eG = t
eE:
	*(*int32)(unsafe.Add(a, uint32(S))) = eF
	*(*int32)(unsafe.Add(a, uint32(T))) = eG
	cE = t
	goto m
H:
	if t == aw {
		goto eF
	}
	eD = 0
eG:
	if au != 0 {
		goto eH
	}
	eE = eD
eI:
	eF = eE
	eG = 0
	goto eE
eA:
	aw = 0
	goto eD
eB:
	m9 = *(*int32)(unsafe.Add(a, uint32(eC<<4)+uint32(_consts[5])))
	cr = m9
	goto eC
eF:
	eD = t
	goto eG
eH:
	eE = t
	goto eI
bk:
	eM = 0
	if ct != 0 {
		bq = eM
		goto e
	}
	eN = eM
	goto bl
bn:
	ay = eP
	goto bo
bp:
	eS = nb
	goto bq
br:
	nd = m.G1
	if base.B2i32(nd == 0)|base.B2i32(c == 16) != 0 {
		goto eJ
	}
	e2 = ay
eK:
	G = e2
	goto bs
eJ:
	cu = 0
	ne = m.G1
	if ne == 2 {
		goto eL
	}
	eU = cu
	eV = cu
eM:
	nl = m.G1
	if nl == 2 {
		goto eN
	}
	eW = cu
eO:
	ns = m.G1
	if ns == 0 {
		goto eP
	}
	bn = eV
eQ:
	nu = m.G1
	if nu == 0 {
		goto eR
	}
	cx = eU
	bo = bn
eS:
	nx = m.G1
	eY = 0
	if base.B2i32(nx == eY)|base.B2i32(eW == eY) != 0 {
		goto eT
	}
	cy = cx
eU:
	nA = m.G1
	if nA == 0 {
		goto eV
	}
	e0 = bo
eW:
	bp = e0
i:
	nD = m.G1
	if nD == 0 {
		goto eX
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	nN = m.G1
	if nN == 1 {
		d = ax
		e = eO
		f = ay
		g = bm
		h = eQ
		i = eR
		j = 16
		goto a
	}
	e2 = cz
	goto eK
eL:
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh - 8
	ni = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(ni)))
	nj = *(*int32)(unsafe.Add(a, uint32(eT)))
	nk = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	eU = nk
	eV = nj
	goto eM
eY:
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = 0
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 4
	nJ = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = bo
	*(*int32)(unsafe.Add(a, uint32(e1)+4)) = cx
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM + 8
	cz = 0
	goto j
eN:
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no - 4
	np = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	eW = nr
	goto eO
eP:
	nt = *(*int32)(unsafe.Add(a, _consts[59]))
	bn = nt
	goto eQ
eR:
	if bn != 0 {
		bp = bn
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, _consts[60]))
	if !(0 <= cv) {
		cx = cv
		bo = 0
		goto eS
	}
	eX = cv & 16777215
	nv = *(*int32)(unsafe.Add(a, _consts[4]))
	if eX < nv {
		goto eZ
	}
	cw = 0
e0:
	*(*int32)(unsafe.Add(a, _consts[59])) = cw
	cz = cw
	goto j
eZ:
	nw = *(*int32)(unsafe.Add(a, uint32(eX<<4)+uint32(_consts[5])))
	cw = nw
	goto e0
eT:
	m.StepsLeft = b - 1
	ny = Fn4678(m)
	a = m.M
	b = m.StepsLeft
	nz = m.G1
	if nz == 1 {
		goto eY
	}
	cy = ny
	goto eU
eV:
	if cy < 0 {
		bp = bo
		goto i
	}
	eZ = cy & 16777215
	nB = *(*int32)(unsafe.Add(a, _consts[4]))
	if nB <= eZ {
		bp = 0
		goto i
	}
	nC = *(*int32)(unsafe.Add(a, uint32(eZ<<4)+uint32(_consts[5])))
	e0 = nC
	goto eW
eX:
	cz = bp
	goto j
bt:
	nP = *(*int32)(unsafe.Add(a, _consts[44]))
	if nP == G {
		goto e1
	}
	if ax != 0 {
		R = ax
		goto I
	}
	cA = *(*int32)(unsafe.Add(a, _consts[61]))
	if cA != 0 {
		cC = cA
		goto J
	}
	e3 = *(*int32)(unsafe.Add(a, _consts[62]))
	if e3 < 0 {
		cC = cA
		goto J
	}
	e4 = e3 & 16777215
	nQ = *(*int32)(unsafe.Add(a, _consts[4]))
	if e4 < nQ {
		goto e2
	}
	cB = 0
e3:
	*(*int32)(unsafe.Add(a, _consts[61])) = cB
	cC = cB
J:
	R = cC
I:
	switch R {
	case 0, 2:
		goto K
	default:
	}
	if R == G {
		goto K
	}
	cD = R
	e7 = G
e4:
	*(*int32)(unsafe.Add(a, uint32(S))) = cD
	*(*int32)(unsafe.Add(a, uint32(T))) = e7
	e8 = cD
	goto bu
e1:
	R = 0
	goto I
e2:
	nR = *(*int32)(unsafe.Add(a, uint32(e4<<4)+uint32(_consts[5])))
	cB = nR
	goto e3
K:
	if R == G {
		goto e5
	}
	e5 = 0
e6:
	if bm != 0 {
		goto e7
	}
	e6 = e5
e8:
	cD = e6
	e7 = 0
	goto e4
e5:
	e5 = G
	goto e6
e7:
	e6 = G
	goto e8
bv:
	e9 = cE
	goto bw
bx:
	m.G0 = o + 16
	m.StepsLeft = b
	return bq
}
func Fn6693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, dT, dU, dV, dW, dX, x, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var q, P, c, D, cr, Y, Z, aX, y, d7, d8, d9, ea, eb, ec, ed int32
	var e, ee, ef, cs, f, eg, ct, eh, ei, ej, ek, el, em, en, aa, eo int32
	var ep, eq, er, es, et, eu, ev, cu, ew, ex, cv, ey, ez, eA, eB, eC int32
	var eD, cw, eE, eF, eG, eH, eI, cx, eJ, d, eK, eL, cy, eM, u, eN int32
	var ab, E, eO, eP, eQ, aY, eR, ac, eS, F, cz, cA, s, aZ, eT, eU int32
	var a0, cB, cC, eV, eW, a1, Q, p, eX, cD, eY, eZ, e0, G, e1, cE int32
	var a2, e2, e3, e4, B, e5, ad, H, e6, e7, e8, ae, e9, fa, cF, cG int32
	var cH, a3, r, t, fb, af, fc, fd, fe, ff, fg, ag, fh, fi, fj, fk int32
	var a4, cI, cJ, cK, fl, fm, fn, fo, fp, fq, fr, a5, fs, ft, a6, a7 int32
	var fu, cL, a8, cM, cN, cO, fv, cP, R, a9, S, ah, ba, ai, fw, fx int32
	var cQ, fy, fz, fA, cR, cS, bb, aj, bc, fB, ak, bd, be, fC, cT, fD int32
	var fE, cU, fF, cV, bf, fG, bg, cW, fH, cX, al, fI, cY, cZ, c0, c1 int32
	var fJ, fK, fL, fM, fN, fO, am, fP, fQ, fR, T, fS, an, fT, ao, U int32
	var fU, fV, fW, ap, fX, fY, aq, v, fZ, f0, f1, bh, f2, f3, f4, bi int32
	var f5, f6, c2, bj, f7, c3, f8, f9, ga, gb, gc, gd, ge, A, gf, gg int32
	var gh, gi, gj, gk, gl, bk, gm, bl, gn, gp, c4, c5, c6, bm, gq, c7 int32
	var gr, gs, gt, c8, gu, gv, c9, gw, gx, gy, gz, gA, da, gB, gC, gD int32
	var gE, gF, db, gG, bn, gH, dc, gI, bo, I, gJ, dd, gK, gL, gM, gN int32
	var gO, gP, gQ, ar, gR, gS, gT, gU, gV, gW, gX, as, gY, de, gZ, df int32
	var g0, g1, at, g2, dg, dh, g3, g4, bp, g5, di, g6, g7, g8, bq, g9 int32
	var ha, hb, br, bs, hc, hd, he, hf, hg, dj, hh, hi, hj, hk, hl, hm int32
	var hn, dk, bt, ho, au, hp, hq, hr, hs, ht, av, hu, hv, hw, hx, aw int32
	var bu, dl, bv, hy, hz, hA, hB, hC, hD, hE, ax, hF, hG, ay, hH, dm int32
	var bw, J, K, L, hI, w, hJ, dn, do, az, V, aA, bx, hK, aB, by int32
	var bz, hL, dp, hM, hN, bA, hO, dq, hP, aC, hQ, bB, dr, ds, bC, dt int32
	var du, dv, hR, dw, bD, bE, bF, hS, hT, aD, hU, dx, hV, hW, W, aE int32
	var aF, aG, hX, hY, hZ, bG, bH, bI, bJ, bK, h0, h1, h2, h3, h4, h5 int32
	var aH, h6, h7, h8, dy, h9, bL, ia, bM, X, ib, dz, aI, aJ, bN, ic int32
	var bO, id, ie, ig, ih, ii, N, ij, ik, il, im, in, io, bP, bQ, bR int32
	var aK, dA, dB, ip, iq, ir, is, it, iu, iv, dC, iw, ix, bS, dD, bT int32
	var bU, iy, dE, iz, iA, dF, iB, iC, iD, iE, iF, iG, iH, O, iI, iJ int32
	var iK, dG, iL, dH, bV, aL, bW, bX, bY, bZ, iM, dI, b0, b1, b2, b3 int32
	var b4, iN, iO, aM, iP, iQ, iR, b5, aN, aO, aP, aQ, aR, iS, iT, aS int32
	var iU, iV, iW, dJ, b6, b7, b8, b9, ca, iX, iY, aT, iZ, i0, i1, dK int32
	var cb, cc, cd, ce, cf, i2, i3, aU, i4, i5, i6, dL, cg, ch, ci, cj int32
	var ck, i7, i8, aV, i9, ja, jb, dM, cl, cm, cn, co, cp, jc, jd, aW int32
	var je, jf, jg, dN, dO, dP, dQ, dR, dS, jh, ji, cq, jj, jk, jl, g int32
	var h, i, j, k, l, n, o, jm, jn, jo, jp, jq, jr, z, js, jt int32
	var ju int32
	C = 0
	dT = m.G1
	if dT == 2 {
		goto q
	}
	q = l0
	P = l1
	c = l2
	D = l3
	cr = C
	Y = C
	Z = C
	aX = C
	y = C
r:
	d7 = m.G1
	if d7 == 2 {
		goto s
	}
	e = C
t:
	ee = m.G1
	if ee == 0 {
		goto u
	}
	f = cr
v:
	eg = m.G1
	ct = 0
	if base.B2i32(eg == ct)|base.B2i32(e == ct) != 0 {
		goto w
	}
	d = aX
x:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
	u = P
z:
	eN = m.G1
	if eN == 0 {
		goto A
	}
	ab = Y
	E = Z
B:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	aY = ab
D:
	eR = m.G1
	if eR != 0 {
		goto E
	}
	ac = base.B2i32(aY == 0)
F:
	eS = m.G1
	if eS == 0 {
		goto G
	}
	s = ac
	aZ = E
H:
	eT = m.G1
	if eT == 0 {
		goto I
	}
	Q = aZ
	p = y
J:
	eX = m.G1
	cD = 0
	if p&base.B2i32(eX == cD) == cD {
		goto K
	}
	a3 = q
	r = u
	t = Q
L:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(e == 6) != 0 {
		goto M
	}
	an = a3
N:
	fT = m.G1
	if fT == 0 {
		goto O
	}
	ao = an
	U = s
P:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(e == 7) != 0 {
		goto Q
	}
	ap = ao
R:
	fX = m.G1
	if fX == 0 {
		goto S
	}
	aq = ap
	v = U
T:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(e == 8) != 0 {
		goto U
	}
	bh = aq
V:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(e == 9) != 0 {
		goto W
	}
	bi = bh
X:
	f5 = m.G1
	if f5 == 0 {
		goto Y
	}
	bj = bi
Z:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(e == 10) != 0 {
		goto aa
	}
	bn = bj
ab:
	gH = m.G1
	if gH == 0 {
		goto ac
	}
	bo = bn
	I = c
ad:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(e == 11) != 0 {
		goto ae
	}
af:
	hn = m.G1
	if hn == 0 {
		goto ag
	}
	bt = bo
ah:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(e == 12) != 0 {
		goto ai
	}
	bL = bt
aj:
	ia = m.G1
	if ia == 0 {
		goto ak
	}
	aI = bL
	aJ = r
	bN = I
al:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(e == 13) != 0 {
		goto am
	}
	dH = aJ
an:
	bV = aI
	aL = dH
	bW = bN
	bX = v
	bY = t
	bZ = p
h:
	iM = m.G1
	if iM == 0 {
		goto ao
	}
	dI = bV
	b0 = aL
	b1 = bW
	b2 = bX
	b3 = bY
	b4 = bZ
ap:
	iN = m.G1
	if iN == 0 {
		goto aq
	}
	aM = dI
ar:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(e == 14) != 0 {
		goto as
	}
at:
	iR = m.G1
	if iR == 0 {
		goto au
	}
	b5 = aM
	aN = b0
	aO = b1
	aP = b2
	aQ = b3
	aR = b4
i:
	iS = m.G1
	if iS == 0 {
		goto av
	}
	aS = b5
aw:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(e == 15) != 0 {
		goto ax
	}
ay:
	iW = m.G1
	if iW == 0 {
		goto az
	}
	dJ = aS
	b6 = aN
	b7 = aO
	b8 = aP
	b9 = aQ
	ca = aR
aA:
	iX = m.G1
	if iX == 0 {
		goto aB
	}
	aT = dJ
aC:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(e == 16) != 0 {
		goto aD
	}
aE:
	i1 = m.G1
	if i1 == 0 {
		goto aF
	}
	dK = aT
	cb = b6
	cc = b7
	cd = b8
	ce = b9
	cf = ca
aG:
	i2 = m.G1
	if i2 == 0 {
		goto aH
	}
	aU = dK
aI:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(e == 17) != 0 {
		goto aJ
	}
aK:
	i6 = m.G1
	if i6 == 0 {
		goto aL
	}
	dL = aU
	cg = cb
	ch = cc
	ci = cd
	cj = ce
	ck = cf
aM:
	i7 = m.G1
	if i7 == 0 {
		goto aN
	}
	aV = dL
aO:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(e == 18) != 0 {
		goto aP
	}
aQ:
	jb = m.G1
	if jb == 0 {
		goto aR
	}
	dM = aV
	cl = cg
	cm = ch
	cn = ci
	co = cj
	cp = ck
aS:
	jc = m.G1
	if jc == 0 {
		goto aT
	}
	aW = dM
aU:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(e == 19) != 0 {
		goto aV
	}
aW:
	jg = m.G1
	if jg == 0 {
		goto aX
	}
	dN = aW
	dO = cl
	dP = cm
	dQ = cn
	dR = co
	dS = cp
aY:
	jh = m.G1
	if jh == 0 {
		goto aZ
	}
	cq = dN
a0:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(e == 20) != 0 {
		goto a1
	}
a2:
	jl = m.G1
	if jl == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 36
	dX = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(x)))
	dZ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	d3 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	d4 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	d5 = *(*int32)(unsafe.Add(a, uint32(x)+32))
	d6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	q = dY
	P = d6
	c = dZ
	D = d0
	cr = d1
	Y = d2
	Z = d3
	aX = d4
	y = d5
	goto r
a:
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = o
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 4
	jr = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = n
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 36
	m.StepsLeft = b
	return 0
s:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	e = ed
	goto t
u:
	ef = m.G0
	cs = ef - 48
	m.G0 = cs
	f = cs
	goto v
w:
	eh = m.G1
	if eh == 2 {
		goto a4
	}
	aa = P
a5:
	eo = m.G1
	ep = m.G1
	if ep == 2 {
		goto a6
	}
	cu = 0
a7:
	if base.B2i32(eo == 0)|base.B2i32(cu == 0) != 0 {
		goto a8
	}
	cv = aa
a9:
	ey = m.G1
	if ey == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eJ = m.G1
	if eJ == 1 {
		g = q
		h = P
		i = c
		j = Y
		k = Z
		l = aX
		n = y
		o = 0
		goto a
	}
	d = cx
	goto x
a4:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	aa = en
	goto a5
bb:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = 0
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	cw = 4
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + cw
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = aa
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + cw
	cx = 0
	goto j
a6:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	cu = ev
	goto a7
a8:
	m.StepsLeft = b - 1
	ew = Fn7699(m, aa, 11, 25314182, 3441)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		goto bb
	}
	cv = ew
	goto a9
ba:
	cx = cv
	goto j
y:
	m.StepsLeft = b - 1
	eL = Fn6684(m, q)
	a = m.M
	b = m.StepsLeft
	cy = 1
	eM = m.G1
	if eM == cy {
		g = q
		h = P
		i = c
		j = Y
		k = Z
		l = d
		n = y
		o = cy
		goto a
	}
	u = eL
	goto z
A:
	ab = f + 32
	E = f + 12
	goto B
C:
	m.StepsLeft = b - 1
	eP = Fn6674(m, u, ab, E)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		g = q
		h = u
		i = c
		j = ab
		k = E
		l = d
		n = y
		o = 2
		goto a
	}
	aY = eP
	goto D
E:
	ac = aY
	goto F
G:
	if ac != 0 {
		dI = q
		b0 = u
		b1 = c
		b2 = ac
		b3 = E
		b4 = y
		goto ap
	}
	F = c + D
	if uint32(F) < uint32(c) {
		b5 = q
		aN = u
		aO = c
		aP = F
		aQ = E
		aR = y
		goto i
	}
	cz = *(*int32)(unsafe.Add(a, uint32(u+4)))
	cA = base.B2i32(uint32(cz) < uint32(F))
	if uint32(cz) < uint32(F) {
		b5 = q
		aN = u
		aO = c
		aP = F
		aQ = cA
		aR = y
		goto i
	}
	s = F
	aZ = cA
	goto H
I:
	if D == 0 {
		goto bc
	}
	eU = m.G0
	a0 = eU - 16
	m.G0 = a0
	m.StepsLeft = b - 1
	cB = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(cB+28)))
	eV = *(*int32)(unsafe.Add(a, uint32(cC+248)))
	if eV == 0 {
		goto bd
	}
	a1 = 2
be:
	m.G0 = a0 + 16
	Q = a1
	p = base.B2i32(a1 == 2)
	goto J
bc:
	bV = q
	aL = 1
	bW = c
	bX = s
	bY = aZ
	bZ = y
	goto h
bd:
	eW = *(*int32)(unsafe.Add(a, uint32(cC+244)))
	a1 = eW
	goto be
K:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(e == 3) != 0 {
		goto bf
	}
	G = u
bg:
	e1 = m.G1
	if e1 == 0 {
		goto bh
	}
	a2 = Q
bi:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(e == 4) != 0 {
		goto bj
	}
	B = G
bk:
	e5 = m.G1
	if e5 == 0 {
		goto bl
	}
	ad = q
	H = a2
bm:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(e == 5) != 0 {
		goto bn
	}
	ae = ad
bo:
	e9 = m.G1
	if e9 == 0 {
		goto bp
	}
	cH = ae
bq:
	a3 = cH
	r = B
	t = H
	goto L
bf:
	m.StepsLeft = b - 1
	eZ = Fn9241(m, Q, d, q, c, D)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		g = q
		h = u
		i = c
		j = s
		k = Q
		l = d
		n = p
		o = 3
		goto a
	}
	G = eZ
	goto bg
bh:
	cE = base.B2i32(G != 10)
	if G != 10 {
		bV = q
		aL = G
		bW = c
		bX = s
		bY = cE
		bZ = p
		goto h
	}
	a2 = cE
	goto bi
bj:
	m.StepsLeft = b - 1
	e3 = Fn6684(m, q)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		g = q
		h = G
		i = c
		j = s
		k = a2
		l = d
		n = p
		o = 4
		goto a
	}
	B = e3
	goto bk
bl:
	ad = f + 32
	H = f + 12
	goto bm
bn:
	m.StepsLeft = b - 1
	e7 = Fn6674(m, B, ad, H)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		g = ad
		h = B
		i = c
		j = s
		k = H
		l = d
		n = p
		o = 5
		goto a
	}
	ae = e7
	goto bo
bp:
	fa = base.B2i32(ae == 0)
	if ae == 0 {
		dJ = fa
		b6 = B
		b7 = c
		b8 = s
		b9 = H
		ca = p
		goto aA
	}
	cF = *(*int32)(unsafe.Add(a, uint32(B+4)))
	cG = base.B2i32(uint32(cF) < uint32(s))
	if uint32(cF) < uint32(s) {
		dK = cG
		cb = B
		cc = c
		cd = s
		ce = H
		cf = p
		goto aG
	}
	cH = cG
	goto bq
M:
	af = 0
	fc = m.G1
	if fc == 2 {
		goto br
	}
	a4 = r
	cI = af
	cJ = af
	cK = af
bs:
	fl = m.G1
	if fl == 2 {
		goto bt
	}
	a5 = af
bu:
	fs = m.G1
	if fs == 0 {
		goto bv
	}
	a6 = cI
	a7 = cK
bw:
	fu = m.G1
	if a7 != 0 {
		goto bx
	}
	cL = 1
by:
	if cL == 0 {
		al = a6
		goto c
	}
	a8 = a4
	cM = a6
	cN = cJ
	cO = a7
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = m.G1
	if fv == 0 {
		goto bA
	}
	S = a8
	ah = cM
	ba = cN
	ai = cO
bB:
	fw = m.G1
	if fw == 0 {
		goto bC
	}
bD:
	fx = m.G1
	cQ = 0
	if base.B2i32(fx == cQ)|base.B2i32(a5 == cQ) != 0 {
		goto bE
	}
bF:
	fz = m.G1
	if fz == 0 {
		goto bG
	}
bH:
	fA = m.G1
	if fA == 0 {
		goto bI
	}
	bb = ah
	aj = ba
	bc = ai
bJ:
	fB = m.G1
	if fB == 0 {
		goto bK
	}
	be = bb
bL:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(a5 == 1) != 0 {
		goto bM
	}
bN:
	fE = m.G1
	if fE == 0 {
		goto bO
	}
	cU = be
bP:
	fF = m.G1
	if fF == 0 {
		goto bQ
	}
	cX = cU
bR:
	al = cX
c:
	fI = m.G1
	if fI == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	fS = m.G1
	if fS == 1 {
		g = a3
		h = r
		i = c
		j = s
		k = t
		l = d
		n = p
		o = 6
		goto a
	}
	an = T
	goto N
br:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 16
	fg = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(ag)))
	fi = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	a4 = fh
	cI = fi
	cJ = fk
	cK = fj
	goto bs
k:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = c1
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(am))) = S
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = cZ
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 16
	T = 0
	goto b
bt:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	a5 = fr
	goto bu
bv:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(a4+8))))
	a6 = 1
	a7 = ft & 128
	goto bw
bx:
	cL = fu
	goto by
bA:
	cP = 0
	R = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	if R == 2 {
		al = cP
		goto c
	}
	if R == 0 {
		goto bT
	}
	if R&3 != 0 {
		goto bU
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if a9&2048 != 0 {
		goto bV
	}
	S = R
	ah = cP
	ba = a9
	ai = a9&31 - 5
	goto bB
bT:
	T = 1
	goto b
bU:
	T = 1
	goto b
bV:
	T = 1
	goto b
bC:
	switch ai {
	case 0:
		al = ah
		goto c
	default:
	case 7:
		goto bH
	}
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn5140(m, S, 25219230)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		cY = ah
		cZ = ba
		c0 = ai
		c1 = 0
		goto k
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	cR = *(*int32)(unsafe.Add(a, uint32(S+16)))
	cS = cR & -2
	bb = cS
	aj = cR
	bc = cS
	goto bJ
bK:
	ak = bb
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == 27762592 {
		cU = ak
		goto bP
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ak+52)))
	if bd != 0 {
		ak = bd
		goto bW
	}
	be = bd
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn5139(m, bc, 27762592)
	a = m.M
	b = m.StepsLeft
	cT = 1
	fD = m.G1
	if fD == cT {
		cY = be
		cZ = aj
		c0 = bc
		c1 = cT
		goto k
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	cV = S + 20
	bf = 1
	if aj&bf == 0 {
		goto bX
	}
	bg = cV
bY:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(bg+8))))
	fH = base.B2i32(cW&128 == 0)
	if cW&128 == 0 {
		a8 = bg
		cM = bf
		cN = aj
		cO = fH
		goto bz
	}
	cX = bf
	goto bR
bX:
	fG = *(*int32)(unsafe.Add(a, uint32(cV)))
	bg = fG
	goto bY
bS:
	T = al
	goto b
O:
	if an != 0 {
		dL = an
		cg = r
		ch = c
		ci = s
		cj = t
		ck = p
		goto aM
	}
	ao = f + 32
	U = f + 12
	goto P
Q:
	m.StepsLeft = b - 1
	fV = Fn6674(m, r, ao, U)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		g = ao
		h = r
		i = c
		j = U
		k = t
		l = d
		n = p
		o = 7
		goto a
	}
	ap = fV
	goto R
S:
	fY = base.B2i32(ap == 0)
	if ap == 0 {
		dM = fY
		cl = r
		cm = c
		cn = U
		co = t
		cp = p
		goto aS
	}
	aq = f + 28
	v = f + 24
	goto T
U:
	m.StepsLeft = b - 1
	f0 = Fn6674(m, r, aq, v)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		g = aq
		h = r
		i = c
		j = v
		k = t
		l = d
		n = p
		o = 8
		goto a
	}
	bh = f0
	goto V
W:
	m.StepsLeft = b - 1
	f3 = Fn6361(m, d)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		g = bh
		h = r
		i = c
		j = v
		k = t
		l = d
		n = p
		o = 9
		goto a
	}
	bi = f3
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = D
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	c2 = c + f6
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c2
	bj = c2
	goto Z
aa:
	c3 = 0
	f8 = m.G1
	if f8 == 2 {
		goto bZ
	}
	A = d
b0:
	gf = m.G1
	if gf == 2 {
		goto b1
	}
	bk = c3
b2:
	gm = m.G1
	if gm != 0 {
		goto b3
	}
	bl = base.B2i32(A == 0)
b4:
	gn = m.G1
	gp = m.G1
	if gp != 0 {
		goto b5
	}
	if bl != 0 {
		goto d
	}
	if A&3 != 0 {
		goto d
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if c4&2048 != 0 {
		goto d
	}
	c5 = base.B2i32(c4&16415 != 16389)
b6:
	if c5 != 0 {
		goto b7
	}
	c6 = 1
b8:
	bm = 0
	gq = m.G1
	if base.B2i32(gq == bm)|base.B2i32(bk == bm) != 0 {
		goto b9
	}
	c7 = bm
ca:
	if c7 != 0 {
		goto cb
	}
cc:
	gs = m.G1
	if gs == 0 {
		goto cd
	}
d:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(bk == 1) != 0 {
		goto ce
	}
cf:
	gv = m.G1
	if gv == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gG = m.G1
	if gG == 1 {
		g = bj
		h = r
		i = c
		j = v
		k = t
		l = d
		n = p
		o = 10
		goto a
	}
	bn = db
	goto ab
bZ:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	A = ge
	goto b0
m:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = c9
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	da = 4
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + da
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = A
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + da
	db = 0
	goto l
b1:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	bk = gl
	goto b2
b3:
	bl = c3
	goto b4
b5:
	c5 = bl
	goto b6
b7:
	c6 = gn
	goto b8
b9:
	c7 = c6
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn9598(m, A)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		c9 = 0
		goto m
	}
	goto cc
cd:
	db = A
	goto l
ce:
	m.StepsLeft = b - 1
	Fn5243(m, A)
	a = m.M
	b = m.StepsLeft
	c8 = 1
	gu = m.G1
	if gu == c8 {
		c9 = c8
		goto m
	}
	goto cf
cg:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	dc = bn + 12
	gI = *(*int32)(unsafe.Add(a, uint32(dc)))
	bo = dc
	I = gI
	goto ad
ae:
	dd = 0
	gK = m.G1
	if gK == 2 {
		goto ch
	}
	ar = I
ci:
	gR = m.G1
	if gR == 2 {
		goto cj
	}
	as = dd
ck:
	gY = m.G1
	if gY != 0 {
		goto cl
	}
	de = base.B2i32(ar == 0)
cm:
	gZ = m.G1
	if gZ == 0 {
		goto cn
	}
	at = ar
co:
	g2 = m.G1
	dg = 0
	if base.B2i32(g2 == dg)|base.B2i32(as == dg) != 0 {
		goto cp
	}
cq:
	g4 = m.G1
	if g4 == 0 {
		goto cr
	}
	bp = at
cs:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(as == 1) != 0 {
		goto ct
	}
cu:
	g7 = m.G1
	if g7 == 0 {
		goto cv
	}
	bq = bp
cw:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(as == 2) != 0 {
		goto cx
	}
cy:
	hb = m.G1
	if hb == 0 {
		goto cz
	}
n:
	hm = m.G1
	if hm == 1 {
		g = bo
		h = r
		i = I
		j = v
		k = t
		l = d
		n = p
		o = 11
		goto a
	}
	goto af
ch:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	ar = gQ
	goto ci
e:
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = bs
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	dj = 4
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + dj
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = br
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + dj
	goto n
cj:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	as = gX
	goto ck
cl:
	de = dd
	goto cm
cn:
	if de != 0 {
		g1 = *(*int32)(unsafe.Add(a, _consts[63]))
		at = g1
		goto co
	}
	df = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	g0 = base.B2i32(df < 0)
	if df < 0 {
		bp = g0
		goto cs
	}
	goto n
cp:
	dh = 0
	m.StepsLeft = b - 1
	Fn5099(m, at, 25238697, dh)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		br = at
		bs = dh
		goto e
	}
	goto cq
cr:
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	m.StepsLeft = b - 1
	Fn10227(m)
	a = m.M
	b = m.StepsLeft
	di = 1
	g6 = m.G1
	if g6 == di {
		br = bp
		bs = di
		goto e
	}
	goto cu
cv:
	g8 = *(*int32)(unsafe.Add(a, _consts[63]))
	bq = g8
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn5099(m, bq, 27762368, 0)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		br = bq
		bs = 2
		goto e
	}
	goto cy
cz:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 3358
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = I
	dk = f + 12
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = dk
	bt = dk
	goto ah
ai:
	au = 0
	hp = m.G1
	if hp == 2 {
		goto cA
	}
	aw = r
	bu = au
	dl = au
	bv = au
cB:
	hy = m.G1
	if hy == 2 {
		goto cC
	}
	ax = au
cD:
	hF = m.G1
	if hF == 0 {
		goto cE
	}
	ay = dl
cF:
	hH = m.G1
	if ay != 0 {
		goto cG
	}
	dm = 1
cH:
	if dm != 0 {
		goto cI
	}
	bC = aw
	dt = bu
	du = ay
	dv = bv
cJ:
	hR = m.G1
	if hR == 0 {
		goto cK
	}
	dw = bC
	bD = dt
	bE = du
	bF = dv
cL:
	hS = m.G1
	if hS == 0 {
		goto cM
	}
	aD = dw
cN:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(ax == 1) != 0 {
		goto cO
	}
cP:
	hW = m.G1
	if hW == 0 {
		goto cQ
	}
	W = aD
	aE = bD
	aF = bE
	aG = bF
f:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(ax == 2) != 0 {
		goto cR
	}
cS:
	hZ = m.G1
	if hZ == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h9 = m.G1
	if h9 == 1 {
		g = bt
		h = r
		i = I
		j = v
		k = t
		l = d
		n = p
		o = 12
		goto a
	}
	bL = dy
	goto aj
cA:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 16
	ht = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(av)))
	hv = *(*int32)(unsafe.Add(a, uint32(av)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(av)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = hu
	bu = hx
	dl = hv
	bv = hw
	goto cB
g:
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = bK
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 4
	h5 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bG
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bH
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 16
	dy = 0
	goto o
cC:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	ax = hE
	goto cD
cE:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(aw+9))))
	ay = base.B2i32(hG&2 == 0)
	goto cF
cG:
	dm = hH
	goto cH
cI:
	bw = aw
	J = bu
	K = ay
	L = bv
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = m.G1
	if hI == 0 {
		goto cV
	}
	az = bw
	V = J
	aA = K
	bx = L
cW:
	hK = m.G1
	if hK == 0 {
		goto cX
	}
	bz = bx
cY:
	hL = m.G1
	dp = 0
	if base.B2i32(hL == dp)|base.B2i32(ax == dp) != 0 {
		goto cZ
	}
c0:
	hN = m.G1
	if hN == 0 {
		goto c1
	}
	bA = bz
c2:
	hO = m.G1
	if hO == 0 {
		goto c3
	}
	dr = az
	ds = aA
c4:
	bC = dr
	dt = V
	du = ds
	dv = bA
	goto cJ
cV:
	w = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	if w == 2 {
		dw = w
		bD = J
		bE = K
		bF = L
		goto cL
	}
	if w == 0 {
		W = w
		aE = J
		aF = K
		aG = L
		goto f
	}
	if w&3 != 0 {
		W = w
		aE = J
		aF = K
		aG = L
		goto f
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if hJ&31 != 12 {
		W = w
		aE = J
		aF = K
		aG = L
		goto f
	}
	dn = *(*int32)(unsafe.Add(a, uint32(w+16)))
	do = dn & -2
	az = w
	V = dn
	aA = do
	bx = do
	goto cW
cX:
	aB = bx
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB == 27762592 {
		bA = aB
		goto c2
	}
	by = *(*int32)(unsafe.Add(a, uint32(aB+52)))
	if by != 0 {
		aB = by
		goto c5
	}
	bz = by
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn5139(m, aA, 27762592)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		bG = az
		bH = V
		bI = aA
		bJ = bz
		bK = 0
		goto g
	}
	goto c0
c1:
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	dq = az + 20
	if V&1 == 0 {
		goto c6
	}
	aC = dq
c7:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(aC+9))))
	bB = hQ & 2
	if bB != 0 {
		bw = aC
		J = V
		K = bB
		L = bA
		goto cU
	}
	dr = aC
	ds = bB
	goto c4
c6:
	hP = *(*int32)(unsafe.Add(a, uint32(dq)))
	aC = hP
	goto c7
cK:
	dy = bC
	goto o
cM:
	hT = *(*int32)(unsafe.Add(a, _consts[64]))
	aD = hT
	goto cN
cO:
	m.StepsLeft = b - 1
	Fn5099(m, aD, 25377408, 0)
	a = m.M
	b = m.StepsLeft
	dx = 1
	hV = m.G1
	if hV == dx {
		bG = aD
		bH = bD
		bI = bE
		bJ = bF
		bK = dx
		goto g
	}
	goto cP
cQ:
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	m.StepsLeft = b - 1
	Fn5140(m, W, 25219230)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		bG = W
		bH = aE
		bI = aF
		bJ = aG
		bK = 2
		goto g
	}
	goto cS
cT:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bM = bL + 16
	X = *(*int32)(unsafe.Add(a, uint32(bM)))
	ib = base.B2i32(X == -1)
	if X == -1 {
		dN = ib
		dO = bM
		dP = X
		dQ = v
		dR = t
		dS = p
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = X + 1
	dz = f + 32
	aI = dz
	aJ = dz
	bN = X
	goto al
am:
	bO = 0
	id = m.G1
	if id == 2 {
		goto c8
	}
	bP = 3359
	bQ = aI
	bR = 3360
	aK = aJ
	dA = bO
	dB = bO
c9:
	ip = m.G1
	if ip == 2 {
		goto da
	}
	dC = bO
db:
	iw = m.G1
	if iw == 0 {
		goto dc
	}
	bT = dA
	bU = dB
dd:
	iy = m.G1
	dE = 0
	if base.B2i32(iy == dE)|base.B2i32(dC == dE) != 0 {
		goto de
	}
	dF = aK
df:
	iB = m.G1
	if iB == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iL = m.G1
	if iL == 1 {
		g = aI
		h = aJ
		i = bN
		j = v
		k = t
		l = d
		n = p
		o = 13
		goto a
	}
	dH = dG
	goto an
c8:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 24
	ii = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ii)))
	ij = *(*int32)(unsafe.Add(a, uint32(N)))
	ik = *(*int32)(unsafe.Add(a, uint32(N)+4))
	il = *(*int32)(unsafe.Add(a, uint32(N)+8))
	im = *(*int32)(unsafe.Add(a, uint32(N)+12))
	in = *(*int32)(unsafe.Add(a, uint32(N)+16))
	io = *(*int32)(unsafe.Add(a, uint32(N)+20))
	bP = ij
	bQ = ik
	bR = il
	aK = im
	dA = io
	dB = in
	goto c9
dh:
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = 0
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 4
	iH = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bP
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = bU
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = bT
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 24
	dG = 0
	goto p
da:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 4
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	dC = iv
	goto db
dc:
	ix = m.G0
	bS = ix - 16
	m.G0 = bS
	m.StepsLeft = b - 1
	dD = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = dD
	bT = dD
	bU = bS
	goto dd
de:
	m.StepsLeft = b - 1
	iz = Fn5316(m, bT, bP, bQ, bR, aK)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		goto dh
	}
	dF = iz
	goto df
dg:
	m.G0 = bU + 16
	dG = dF
	goto p
ao:
	m.G0 = f + 48
	m.StepsLeft = b
	return aL
aq:
	iO = *(*int32)(unsafe.Add(a, _consts[64]))
	aM = iO
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5099(m, aM, 25377597, 0)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		g = aM
		h = b0
		i = b1
		j = b2
		k = b3
		l = d
		n = b4
		o = 14
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	iT = *(*int32)(unsafe.Add(a, _consts[3]))
	aS = iT
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5099(m, aS, 25376680, 0)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		g = aS
		h = aN
		i = aO
		j = aP
		k = aQ
		l = d
		n = aR
		o = 15
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	iY = *(*int32)(unsafe.Add(a, _consts[64]))
	aT = iY
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5099(m, aT, 25377597, 0)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == 1 {
		g = aT
		h = b6
		i = b7
		j = b8
		k = b9
		l = d
		n = ca
		o = 16
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	i3 = *(*int32)(unsafe.Add(a, _consts[3]))
	aU = i3
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5099(m, aU, 25376680, 0)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		g = aU
		h = cb
		i = cc
		j = cd
		k = ce
		l = d
		n = cf
		o = 17
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	i8 = *(*int32)(unsafe.Add(a, _consts[65]))
	aV = i8
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5099(m, aV, 25377206, 0)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		g = aV
		h = cg
		i = ch
		j = ci
		k = cj
		l = d
		n = ck
		o = 18
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	jd = *(*int32)(unsafe.Add(a, _consts[64]))
	aW = jd
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn5099(m, aW, 25377502, 0)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		g = aW
		h = cl
		i = cm
		j = cn
		k = co
		l = d
		n = cp
		o = 19
		goto a
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	ji = *(*int32)(unsafe.Add(a, _consts[66]))
	cq = ji
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn5099(m, cq, 25376316, 0)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		g = cq
		h = dO
		i = dP
		j = dQ
		k = dR
		l = d
		n = dS
		o = 20
		goto a
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6697(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, dM, dN, dO, dP, dQ, u, dR, dS, dT, dU, dV, dW, dX, dY, dZ int32
	var r, N, c, E, cm, V, aV, B, z, d0, d1, d2, d3, d4, d5, d6 int32
	var f, d7, d8, cn, e, d9, co, ea, eb, ec, ed, ee, ef, eg, W, eh int32
	var ei, ej, ek, el, em, en, eo, cp, ep, eq, cq, er, es, et, eu, ev int32
	var ew, cr, ex, ey, ez, eA, eB, cs, eC, d, eD, eE, ct, eF, v, eG int32
	var X, eH, eI, eJ, aW, eK, Y, eL, F, cu, cv, t, aX, eM, eN, aY int32
	var cw, cx, eO, eP, aZ, p, q, eQ, cy, eR, eS, eT, O, eU, eV, eW int32
	var eX, C, eY, Z, eZ, e0, e1, aa, e2, e3, cz, cA, cB, a0, s, e4 int32
	var ab, e5, e6, e7, e8, e9, ac, fa, fb, fc, fd, a1, cC, cD, cE, fe int32
	var ff, fg, fh, fi, fj, fk, a2, fl, fm, a3, a4, fn, cF, a5, cG, cH int32
	var cI, fo, cJ, P, a6, Q, ad, a7, ae, fp, fq, cK, fr, fs, ft, cL int32
	var cM, a8, af, a9, fu, ag, ba, bb, fv, cN, fw, fx, cO, fy, cP, bc int32
	var fz, bd, cQ, fA, cR, ah, fB, cS, cT, cU, cV, fC, fD, fE, fF, fG int32
	var fH, ai, fI, fJ, fK, R, fL, aj, fM, ak, fN, fO, fP, al, fQ, fR int32
	var am, w, fS, fT, fU, be, fV, fW, fX, bf, fY, fZ, cW, bg, f0, cX int32
	var f1, f2, f3, f4, f5, f6, f7, A, f8, f9, ga, gb, gc, gd, ge, bh int32
	var gf, bi, gg, gh, cY, cZ, c0, bj, gi, c1, gj, gk, gl, c2, gm, gn int32
	var c3, gp, gq, gr, gs, gt, c4, gu, gv, gw, gx, gy, c5, gz, bk, gA int32
	var c6, gB, an, G, gC, c7, gD, gE, gF, gG, gH, gI, gJ, ao, gK, gL int32
	var gM, gN, gO, gP, gQ, ap, gR, c8, gS, c9, gT, gU, aq, gV, da, db int32
	var gW, gX, bl, gY, dc, gZ, g0, g1, bm, g2, g3, g4, bn, bo, g5, g6 int32
	var g7, g8, g9, dd, ha, hb, hc, hd, he, hf, hg, hh, ar, hi, hj, hk int32
	var hl, hm, as, hn, ho, hp, hq, at, bp, de, bq, hr, hs, ht, hu, hv int32
	var hw, hx, au, hy, hz, av, hA, df, br, H, I, J, hB, x, hC, dg int32
	var dh, aw, S, ax, bs, hD, ay, bt, bu, hE, di, hF, hG, bv, hH, dj int32
	var hI, az, hJ, bw, dk, dl, bx, dm, dn, do, hK, dp, by, bz, bA, hL int32
	var hM, aA, hN, dq, hO, hP, T, aB, aC, aD, hQ, hR, hS, bB, bC, bD int32
	var bE, bF, hT, hU, hV, hW, hX, hY, aE, hZ, h0, h1, dr, h2, bG, h3 int32
	var bH, U, h4, ds, aF, aG, bI, h5, bJ, h6, h7, h8, h9, ia, K, ib int32
	var ic, id, ie, ig, ih, bK, bL, bM, aH, dt, du, ii, ij, ik, il, im int32
	var in, io, dv, ip, iq, bN, dw, bO, bP, ir, dx, is, it, dy, iu, iv int32
	var iw, ix, iy, iz, iA, L, iB, iC, iD, dz, iE, dA, bQ, aI, bR, bS int32
	var bT, bU, iF, dB, bV, bW, bX, bY, bZ, iG, iH, aJ, iI, iJ, iK, b0 int32
	var aK, aL, aM, aN, aO, iL, iM, aP, iN, iO, iP, dC, b1, b2, b3, b4 int32
	var b5, iQ, iR, aQ, iS, iT, iU, dD, b6, b7, b8, b9, ca, iV, iW, aR int32
	var iX, iY, iZ, dE, cb, cc, cd, ce, cf, i0, i1, aS, i2, i3, i4, dF int32
	var cg, ch, ci, cj, ck, i5, i6, aT, i7, i8, i9, dG, dH, dI, dJ, dK int32
	var dL, ja, jb, cl, jc, jd, je, g, h, i, j, k, l, n, o, jf int32
	var jg, jh, ji, jj, jk, y, jl, jm, jn int32
	var jo, aU int64
	D = 0
	dM = m.G1
	if dM == 2 {
		goto q
	}
	r = l0
	N = l1
	aU = l2
	c = l3
	E = l4
	cm = D
	V = D
	aV = D
	B = D
	z = D
r:
	d0 = m.G1
	if d0 == 2 {
		goto s
	}
	f = D
t:
	d7 = m.G1
	if d7 == 0 {
		goto u
	}
	e = cm
v:
	d9 = m.G1
	co = 0
	if base.B2i32(d9 == co)|base.B2i32(f == co) != 0 {
		goto w
	}
	d = aV
x:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	v = N
z:
	eG = m.G1
	if eG != 0 {
		goto A
	}
	X = e + 32
B:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	aW = X
D:
	eK = m.G1
	if eK != 0 {
		goto E
	}
	Y = base.B2i32(aW == 0)
F:
	eL = m.G1
	if eL == 0 {
		goto G
	}
	t = Y
	aX = B
H:
	eM = m.G1
	if eM == 0 {
		goto I
	}
	p = aX
	q = z
J:
	eQ = m.G1
	cy = 0
	if q&base.B2i32(eQ == cy) == cy {
		goto K
	}
	a0 = r
	s = v
L:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(f == 6) != 0 {
		goto M
	}
	aj = a0
N:
	fM = m.G1
	if fM == 0 {
		goto O
	}
	ak = aj
P:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(f == 7) != 0 {
		goto Q
	}
	al = ak
R:
	fQ = m.G1
	if fQ == 0 {
		goto S
	}
	am = al
	w = t
T:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(f == 8) != 0 {
		goto U
	}
	be = am
V:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(f == 9) != 0 {
		goto W
	}
	bf = be
X:
	fY = m.G1
	if fY == 0 {
		goto Y
	}
	bg = bf
Z:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(f == 10) != 0 {
		goto aa
	}
	bk = bg
ab:
	gA = m.G1
	if gA == 0 {
		goto ac
	}
	an = bk
	G = c
ad:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(f == 11) != 0 {
		goto ae
	}
af:
	hg = m.G1
	if hg == 0 {
		goto ag
	}
ah:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(f == 12) != 0 {
		goto ai
	}
	bG = an
aj:
	h3 = m.G1
	if h3 == 0 {
		goto ak
	}
	aF = bG
	aG = s
	bI = G
al:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(f == 13) != 0 {
		goto am
	}
	dA = aG
an:
	bQ = aF
	aI = dA
	bR = bI
	bS = w
	bT = p
	bU = q
h:
	iF = m.G1
	if iF == 0 {
		goto ao
	}
	dB = bQ
	bV = aI
	bW = bR
	bX = bS
	bY = bT
	bZ = bU
ap:
	iG = m.G1
	if iG == 0 {
		goto aq
	}
	aJ = dB
ar:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(f == 14) != 0 {
		goto as
	}
at:
	iK = m.G1
	if iK == 0 {
		goto au
	}
	b0 = aJ
	aK = bV
	aL = bW
	aM = bX
	aN = bY
	aO = bZ
i:
	iL = m.G1
	if iL == 0 {
		goto av
	}
	aP = b0
aw:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(f == 15) != 0 {
		goto ax
	}
ay:
	iP = m.G1
	if iP == 0 {
		goto az
	}
	dC = aP
	b1 = aK
	b2 = aL
	b3 = aM
	b4 = aN
	b5 = aO
aA:
	iQ = m.G1
	if iQ == 0 {
		goto aB
	}
	aQ = dC
aC:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(f == 16) != 0 {
		goto aD
	}
aE:
	iU = m.G1
	if iU == 0 {
		goto aF
	}
	dD = aQ
	b6 = b1
	b7 = b2
	b8 = b3
	b9 = b4
	ca = b5
aG:
	iV = m.G1
	if iV == 0 {
		goto aH
	}
	aR = dD
aI:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(f == 17) != 0 {
		goto aJ
	}
aK:
	iZ = m.G1
	if iZ == 0 {
		goto aL
	}
	dE = aR
	cb = b6
	cc = b7
	cd = b8
	ce = b9
	cf = ca
aM:
	i0 = m.G1
	if i0 == 0 {
		goto aN
	}
	aS = dE
aO:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(f == 18) != 0 {
		goto aP
	}
aQ:
	i4 = m.G1
	if i4 == 0 {
		goto aR
	}
	dF = aS
	cg = cb
	ch = cc
	ci = cd
	cj = ce
	ck = cf
aS:
	i5 = m.G1
	if i5 == 0 {
		goto aT
	}
	aT = dF
aU:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(f == 19) != 0 {
		goto aV
	}
aW:
	i9 = m.G1
	if i9 == 0 {
		goto aX
	}
	dG = aT
	dH = cg
	dI = ch
	dJ = ci
	dK = cj
	dL = ck
aY:
	ja = m.G1
	if ja == 0 {
		goto aZ
	}
	cl = dG
a0:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(f == 20) != 0 {
		goto a1
	}
a2:
	je = m.G1
	if je == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 44
	dQ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(u)))
	jo = *(*int64)(unsafe.Add(a, uint32(u)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dU = *(*int32)(unsafe.Add(a, uint32(u)+24))
	dV = *(*int32)(unsafe.Add(a, uint32(u)+28))
	dW = *(*int32)(unsafe.Add(a, uint32(u)+32))
	dX = *(*int32)(unsafe.Add(a, uint32(u)+36))
	dY = *(*int32)(unsafe.Add(a, uint32(u)+40))
	dZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	r = dR
	N = dZ
	aU = jo
	c = dS
	E = dT
	cm = dU
	V = dV
	aV = dW
	B = dX
	z = dY
	goto r
a:
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = o
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 4
	jk = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = n
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 44
	m.StepsLeft = b
	return 0
s:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	f = d6
	goto t
u:
	d8 = m.G0
	cn = d8 - 48
	m.G0 = cn
	e = cn
	goto v
w:
	ea = m.G1
	if ea == 2 {
		goto a4
	}
	W = N
a5:
	eh = m.G1
	ei = m.G1
	if ei == 2 {
		goto a6
	}
	cp = 0
a7:
	if base.B2i32(eh == 0)|base.B2i32(cp == 0) != 0 {
		goto a8
	}
	cq = W
a9:
	er = m.G1
	if er == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eC = m.G1
	if eC == 1 {
		g = r
		h = N
		i = c
		j = V
		k = aV
		l = B
		n = z
		o = 0
		goto a
	}
	d = cs
	goto x
a4:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	W = eg
	goto a5
bb:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = 0
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	cr = 4
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + cr
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = W
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + cr
	cs = 0
	goto j
a6:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	cp = eo
	goto a7
a8:
	m.StepsLeft = b - 1
	ep = Fn7699(m, W, 11, 25314182, 3441)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		goto bb
	}
	cq = ep
	goto a9
ba:
	cs = cq
	goto j
y:
	m.StepsLeft = b - 1
	eE = Fn6684(m, r)
	a = m.M
	b = m.StepsLeft
	ct = 1
	eF = m.G1
	if eF == ct {
		g = r
		h = N
		i = c
		j = V
		k = d
		l = B
		n = z
		o = ct
		goto a
	}
	v = eE
	goto z
A:
	X = V
	goto B
C:
	m.StepsLeft = b - 1
	eI = Fn6674(m, v, e, X)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		g = r
		h = v
		i = c
		j = X
		k = d
		l = B
		n = z
		o = 2
		goto a
	}
	aW = eI
	goto D
E:
	Y = aW
	goto F
G:
	if Y != 0 {
		dB = r
		bV = v
		bW = c
		bX = Y
		bY = B
		bZ = z
		goto ap
	}
	F = c + E
	if uint32(F) < uint32(c) {
		b0 = r
		aK = v
		aL = c
		aM = F
		aN = B
		aO = z
		goto i
	}
	cu = *(*int32)(unsafe.Add(a, uint32(v+4)))
	cv = base.B2i32(uint32(cu) < uint32(F))
	if uint32(cu) < uint32(F) {
		b0 = r
		aK = v
		aL = c
		aM = F
		aN = cv
		aO = z
		goto i
	}
	t = F
	aX = cv
	goto H
I:
	if E == 0 {
		goto bc
	}
	eN = m.G0
	aY = eN - 16
	m.G0 = aY
	m.StepsLeft = b - 1
	cw = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(cw+28)))
	eO = *(*int32)(unsafe.Add(a, uint32(cx+248)))
	if eO == 0 {
		goto bd
	}
	aZ = 2
be:
	m.G0 = aY + 16
	p = aZ
	q = base.B2i32(aZ == 2)
	goto J
bc:
	bQ = r
	aI = 1
	bR = c
	bS = t
	bT = aX
	bU = z
	goto h
bd:
	eP = *(*int32)(unsafe.Add(a, uint32(cx+244)))
	aZ = eP
	goto be
K:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(f == 3) != 0 {
		goto bf
	}
	O = v
bg:
	eU = m.G1
	if base.B2i32(eU == 0)&base.B2i32(O != 10) != 0 {
		bQ = r
		aI = O
		bR = c
		bS = t
		bT = p
		bU = q
		goto h
	}
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(f == 4) != 0 {
		goto bh
	}
	C = O
bi:
	eY = m.G1
	if eY != 0 {
		goto bj
	}
	Z = e + 32
bk:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(f == 5) != 0 {
		goto bl
	}
	aa = Z
bm:
	e2 = m.G1
	if e2 == 0 {
		goto bn
	}
	cB = aa
bo:
	a0 = cB
	s = C
	goto L
bf:
	m.StepsLeft = b - 1
	eS = Fn9243(m, p, d, aU, r, c, E)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		g = r
		h = v
		i = c
		j = t
		k = d
		l = p
		n = q
		o = 3
		goto a
	}
	O = eS
	goto bg
bh:
	m.StepsLeft = b - 1
	eW = Fn6684(m, r)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		g = r
		h = O
		i = c
		j = t
		k = d
		l = p
		n = q
		o = 4
		goto a
	}
	C = eW
	goto bi
bj:
	Z = r
	goto bk
bl:
	m.StepsLeft = b - 1
	e0 = Fn6674(m, C, e, Z)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		g = Z
		h = C
		i = c
		j = t
		k = d
		l = p
		n = q
		o = 5
		goto a
	}
	aa = e0
	goto bm
bn:
	e3 = base.B2i32(aa == 0)
	if aa == 0 {
		dC = e3
		b1 = C
		b2 = c
		b3 = t
		b4 = p
		b5 = q
		goto aA
	}
	cz = *(*int32)(unsafe.Add(a, uint32(C+4)))
	cA = base.B2i32(uint32(cz) < uint32(t))
	if uint32(cz) < uint32(t) {
		dD = cA
		b6 = C
		b7 = c
		b8 = t
		b9 = p
		ca = q
		goto aG
	}
	cB = cA
	goto bo
M:
	ab = 0
	e5 = m.G1
	if e5 == 2 {
		goto bp
	}
	a1 = s
	cC = ab
	cD = ab
	cE = ab
bq:
	fe = m.G1
	if fe == 2 {
		goto br
	}
	a2 = ab
bs:
	fl = m.G1
	if fl == 0 {
		goto bt
	}
	a3 = cC
	a4 = cE
bu:
	fn = m.G1
	if a4 != 0 {
		goto bv
	}
	cF = 1
bw:
	if cF == 0 {
		ah = a3
		goto c
	}
	a5 = a1
	cG = a3
	cH = cD
	cI = a4
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = m.G1
	if fo == 0 {
		goto by
	}
	Q = a5
	ad = cG
	a7 = cH
	ae = cI
bz:
	fp = m.G1
	if fp == 0 {
		goto bA
	}
bB:
	fq = m.G1
	cK = 0
	if base.B2i32(fq == cK)|base.B2i32(a2 == cK) != 0 {
		goto bC
	}
bD:
	fs = m.G1
	if fs == 0 {
		goto bE
	}
bF:
	ft = m.G1
	if ft == 0 {
		goto bG
	}
	a8 = ad
	af = a7
	a9 = ae
bH:
	fu = m.G1
	if fu == 0 {
		goto bI
	}
	bb = a8
bJ:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(a2 == 1) != 0 {
		goto bK
	}
bL:
	fx = m.G1
	if fx == 0 {
		goto bM
	}
	cO = bb
bN:
	fy = m.G1
	if fy == 0 {
		goto bO
	}
	cR = cO
bP:
	ah = cR
c:
	fB = m.G1
	if fB == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	fL = m.G1
	if fL == 1 {
		g = a0
		h = s
		i = c
		j = t
		k = d
		l = p
		n = q
		o = 6
		goto a
	}
	aj = R
	goto N
bp:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 16
	e9 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(ac)))
	fb = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	a1 = fa
	cC = fb
	cD = fd
	cE = fc
	goto bq
k:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = cV
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = Q
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = cU
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = cT
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 16
	R = 0
	goto b
br:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	a2 = fk
	goto bs
bt:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(a1+8))))
	a3 = 1
	a4 = fm & 128
	goto bu
bv:
	cF = fn
	goto bw
by:
	cJ = 0
	P = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	if P == 2 {
		ah = cJ
		goto c
	}
	if P == 0 {
		goto bR
	}
	if P&3 != 0 {
		goto bS
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if a6&2048 != 0 {
		goto bT
	}
	Q = P
	ad = cJ
	a7 = a6
	ae = a6&31 - 5
	goto bz
bR:
	R = 1
	goto b
bS:
	R = 1
	goto b
bT:
	R = 1
	goto b
bA:
	switch ae {
	case 0:
		ah = ad
		goto c
	default:
	case 7:
		goto bF
	}
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn5140(m, Q, 25219230)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		cS = ad
		cT = a7
		cU = ae
		cV = 0
		goto k
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	cL = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	cM = cL & -2
	a8 = cM
	af = cL
	a9 = cM
	goto bH
bI:
	ag = a8
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == 27762592 {
		cO = ag
		goto bN
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ag+52)))
	if ba != 0 {
		ag = ba
		goto bU
	}
	bb = ba
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn5139(m, a9, 27762592)
	a = m.M
	b = m.StepsLeft
	cN = 1
	fw = m.G1
	if fw == cN {
		cS = bb
		cT = af
		cU = a9
		cV = cN
		goto k
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	cP = Q + 20
	bc = 1
	if af&bc == 0 {
		goto bV
	}
	bd = cP
bW:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bd+8))))
	fA = base.B2i32(cQ&128 == 0)
	if cQ&128 == 0 {
		a5 = bd
		cG = bc
		cH = af
		cI = fA
		goto bx
	}
	cR = bc
	goto bP
bV:
	fz = *(*int32)(unsafe.Add(a, uint32(cP)))
	bd = fz
	goto bW
bQ:
	R = ah
	goto b
O:
	if aj != 0 {
		dE = aj
		cb = s
		cc = c
		cd = t
		ce = p
		cf = q
		goto aM
	}
	ak = e + 32
	goto P
Q:
	m.StepsLeft = b - 1
	fO = Fn6674(m, s, e, ak)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		g = ak
		h = s
		i = c
		j = t
		k = d
		l = p
		n = q
		o = 7
		goto a
	}
	al = fO
	goto R
S:
	fR = base.B2i32(al == 0)
	if al == 0 {
		dF = fR
		cg = s
		ch = c
		ci = t
		cj = p
		ck = q
		goto aS
	}
	am = e + 28
	w = e + 24
	goto T
U:
	m.StepsLeft = b - 1
	fT = Fn6674(m, s, am, w)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		g = am
		h = s
		i = c
		j = w
		k = d
		l = p
		n = q
		o = 8
		goto a
	}
	be = fT
	goto V
W:
	m.StepsLeft = b - 1
	fW = Fn6361(m, d)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		g = be
		h = s
		i = c
		j = w
		k = d
		l = p
		n = q
		o = 9
		goto a
	}
	bf = fW
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	fZ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cW = c + fZ
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cW
	bg = cW
	goto Z
aa:
	cX = 0
	f1 = m.G1
	if f1 == 2 {
		goto bX
	}
	A = d
bY:
	f8 = m.G1
	if f8 == 2 {
		goto bZ
	}
	bh = cX
b0:
	gf = m.G1
	if gf != 0 {
		goto b1
	}
	bi = base.B2i32(A == 0)
b2:
	gg = m.G1
	gh = m.G1
	if gh != 0 {
		goto b3
	}
	if bi != 0 {
		goto d
	}
	if A&3 != 0 {
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, uint32(A)))
	if cY&2048 != 0 {
		goto d
	}
	cZ = base.B2i32(cY&16415 != 16389)
b4:
	if cZ != 0 {
		goto b5
	}
	c0 = 1
b6:
	bj = 0
	gi = m.G1
	if base.B2i32(gi == bj)|base.B2i32(bh == bj) != 0 {
		goto b7
	}
	c1 = bj
b8:
	if c1 != 0 {
		goto b9
	}
ca:
	gk = m.G1
	if gk == 0 {
		goto cb
	}
d:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(bh == 1) != 0 {
		goto cc
	}
cd:
	gn = m.G1
	if gn == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gz = m.G1
	if gz == 1 {
		g = bg
		h = s
		i = c
		j = w
		k = d
		l = p
		n = q
		o = 10
		goto a
	}
	bk = c5
	goto ab
bX:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	A = f7
	goto bY
m:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = c3
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	c4 = 4
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + c4
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = A
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + c4
	c5 = 0
	goto l
bZ:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	bh = ge
	goto b0
b1:
	bi = cX
	goto b2
b3:
	cZ = bi
	goto b4
b5:
	c0 = gg
	goto b6
b7:
	c1 = c0
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn9598(m, A)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		c3 = 0
		goto m
	}
	goto ca
cb:
	c5 = A
	goto l
cc:
	m.StepsLeft = b - 1
	Fn5243(m, A)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	gm = m.G1
	if gm == c2 {
		c3 = c2
		goto m
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	c6 = bk + 12
	gB = *(*int32)(unsafe.Add(a, uint32(c6)))
	an = c6
	G = gB
	goto ad
ae:
	c7 = 0
	gD = m.G1
	if gD == 2 {
		goto cf
	}
	ao = G
cg:
	gK = m.G1
	if gK == 2 {
		goto ch
	}
	ap = c7
ci:
	gR = m.G1
	if gR != 0 {
		goto cj
	}
	c8 = base.B2i32(ao == 0)
ck:
	gS = m.G1
	if gS == 0 {
		goto cl
	}
	aq = ao
cm:
	gV = m.G1
	da = 0
	if base.B2i32(gV == da)|base.B2i32(ap == da) != 0 {
		goto cn
	}
co:
	gX = m.G1
	if gX == 0 {
		goto cp
	}
	bl = aq
cq:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(ap == 1) != 0 {
		goto cr
	}
cs:
	g0 = m.G1
	if g0 == 0 {
		goto ct
	}
	bm = bl
cu:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(ap == 2) != 0 {
		goto cv
	}
cw:
	g4 = m.G1
	if g4 == 0 {
		goto cx
	}
n:
	hf = m.G1
	if hf == 1 {
		g = an
		h = s
		i = G
		j = w
		k = d
		l = p
		n = q
		o = 11
		goto a
	}
	goto af
cf:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	ao = gJ
	goto cg
e:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = bo
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	dd = 4
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + dd
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = bn
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + dd
	goto n
ch:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	ap = gQ
	goto ci
cj:
	c8 = c7
	goto ck
cl:
	if c8 != 0 {
		gU = *(*int32)(unsafe.Add(a, _consts[63]))
		aq = gU
		goto cm
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	gT = base.B2i32(c9 < 0)
	if c9 < 0 {
		bl = gT
		goto cq
	}
	goto n
cn:
	db = 0
	m.StepsLeft = b - 1
	Fn5099(m, aq, 25238697, db)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		bn = aq
		bo = db
		goto e
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	m.StepsLeft = b - 1
	Fn10227(m)
	a = m.M
	b = m.StepsLeft
	dc = 1
	gZ = m.G1
	if gZ == dc {
		bn = bl
		bo = dc
		goto e
	}
	goto cs
ct:
	g1 = *(*int32)(unsafe.Add(a, _consts[63]))
	bm = g1
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn5099(m, bm, 27762368, 0)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		bn = bm
		bo = 2
		goto e
	}
	goto cw
cx:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 3361
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = e
	goto ah
ai:
	ar = 0
	hi = m.G1
	if hi == 2 {
		goto cy
	}
	at = s
	bp = ar
	de = ar
	bq = ar
cz:
	hr = m.G1
	if hr == 2 {
		goto cA
	}
	au = ar
cB:
	hy = m.G1
	if hy == 0 {
		goto cC
	}
	av = de
cD:
	hA = m.G1
	if av != 0 {
		goto cE
	}
	df = 1
cF:
	if df != 0 {
		goto cG
	}
	bx = at
	dm = bp
	dn = av
	do = bq
cH:
	hK = m.G1
	if hK == 0 {
		goto cI
	}
	dp = bx
	by = dm
	bz = dn
	bA = do
cJ:
	hL = m.G1
	if hL == 0 {
		goto cK
	}
	aA = dp
cL:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(au == 1) != 0 {
		goto cM
	}
cN:
	hP = m.G1
	if hP == 0 {
		goto cO
	}
	T = aA
	aB = by
	aC = bz
	aD = bA
f:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(au == 2) != 0 {
		goto cP
	}
cQ:
	hS = m.G1
	if hS == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h2 = m.G1
	if h2 == 1 {
		g = an
		h = s
		i = G
		j = w
		k = d
		l = p
		n = q
		o = 12
		goto a
	}
	bG = dr
	goto aj
cy:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 16
	hm = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(as)))
	ho = *(*int32)(unsafe.Add(a, uint32(as)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(as)+8))
	hq = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = hn
	bp = hq
	de = ho
	bq = hp
	goto cz
g:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = bF
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bB
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bC
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 16
	dr = 0
	goto o
cA:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	au = hx
	goto cB
cC:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(at+9))))
	av = base.B2i32(hz&2 == 0)
	goto cD
cE:
	df = hA
	goto cF
cG:
	br = at
	H = bp
	I = av
	J = bq
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hB = m.G1
	if hB == 0 {
		goto cT
	}
	aw = br
	S = H
	ax = I
	bs = J
cU:
	hD = m.G1
	if hD == 0 {
		goto cV
	}
	bu = bs
cW:
	hE = m.G1
	di = 0
	if base.B2i32(hE == di)|base.B2i32(au == di) != 0 {
		goto cX
	}
cY:
	hG = m.G1
	if hG == 0 {
		goto cZ
	}
	bv = bu
c0:
	hH = m.G1
	if hH == 0 {
		goto c1
	}
	dk = aw
	dl = ax
c2:
	bx = dk
	dm = S
	dn = dl
	do = bv
	goto cH
cT:
	x = *(*int32)(unsafe.Add(a, uint32(br+12)))
	if x == 2 {
		dp = x
		by = H
		bz = I
		bA = J
		goto cJ
	}
	if x == 0 {
		T = x
		aB = H
		aC = I
		aD = J
		goto f
	}
	if x&3 != 0 {
		T = x
		aB = H
		aC = I
		aD = J
		goto f
	}
	hC = *(*int32)(unsafe.Add(a, uint32(x)))
	if hC&31 != 12 {
		T = x
		aB = H
		aC = I
		aD = J
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(x+16)))
	dh = dg & -2
	aw = x
	S = dg
	ax = dh
	bs = dh
	goto cU
cV:
	ay = bs
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay == 27762592 {
		bv = ay
		goto c0
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ay+52)))
	if bt != 0 {
		ay = bt
		goto c3
	}
	bu = bt
	goto cW
cX:
	m.StepsLeft = b - 1
	Fn5139(m, ax, 27762592)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		bB = aw
		bC = S
		bD = ax
		bE = bu
		bF = 0
		goto g
	}
	goto cY
cZ:
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	dj = aw + 20
	if S&1 == 0 {
		goto c4
	}
	az = dj
c5:
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(az+9))))
	bw = hJ & 2
	if bw != 0 {
		br = az
		H = S
		I = bw
		J = bv
		goto cS
	}
	dk = az
	dl = bw
	goto c2
c4:
	hI = *(*int32)(unsafe.Add(a, uint32(dj)))
	az = hI
	goto c5
cI:
	dr = bx
	goto o
cK:
	hM = *(*int32)(unsafe.Add(a, _consts[64]))
	aA = hM
	goto cL
cM:
	m.StepsLeft = b - 1
	Fn5099(m, aA, 25377408, 0)
	a = m.M
	b = m.StepsLeft
	dq = 1
	hO = m.G1
	if hO == dq {
		bB = aA
		bC = by
		bD = bz
		bE = bA
		bF = dq
		goto g
	}
	goto cN
cO:
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	m.StepsLeft = b - 1
	Fn5140(m, T, 25219230)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		bB = T
		bC = aB
		bD = aC
		bE = aD
		bF = 2
		goto g
	}
	goto cQ
cR:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bH = bG + 16
	U = *(*int32)(unsafe.Add(a, uint32(bH)))
	h4 = base.B2i32(U == -1)
	if U == -1 {
		dG = h4
		dH = bH
		dI = U
		dJ = w
		dK = p
		dL = q
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = U + 1
	ds = e + 32
	aF = ds
	aG = ds
	bI = U
	goto al
am:
	bJ = 0
	h6 = m.G1
	if h6 == 2 {
		goto c6
	}
	bK = 3359
	bL = aF
	bM = 3360
	aH = aG
	dt = bJ
	du = bJ
c7:
	ii = m.G1
	if ii == 2 {
		goto c8
	}
	dv = bJ
c9:
	ip = m.G1
	if ip == 0 {
		goto da
	}
	bO = dt
	bP = du
db:
	ir = m.G1
	dx = 0
	if base.B2i32(ir == dx)|base.B2i32(dv == dx) != 0 {
		goto dc
	}
	dy = aH
dd:
	iu = m.G1
	if iu == 0 {
		goto de
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iE = m.G1
	if iE == 1 {
		g = aF
		h = aG
		i = bI
		j = w
		k = d
		l = p
		n = q
		o = 13
		goto a
	}
	dA = dz
	goto an
c6:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 24
	ia = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ia)))
	ib = *(*int32)(unsafe.Add(a, uint32(K)))
	ic = *(*int32)(unsafe.Add(a, uint32(K)+4))
	id = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ie = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ig = *(*int32)(unsafe.Add(a, uint32(K)+16))
	ih = *(*int32)(unsafe.Add(a, uint32(K)+20))
	bK = ib
	bL = ic
	bM = id
	aH = ie
	dt = ih
	du = ig
	goto c7
df:
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = 0
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 4
	iA = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bK
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = bP
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bO
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 24
	dz = 0
	goto p
c8:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	dv = io
	goto c9
da:
	iq = m.G0
	bN = iq - 16
	m.G0 = bN
	m.StepsLeft = b - 1
	dw = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = dw
	bO = dw
	bP = bN
	goto db
dc:
	m.StepsLeft = b - 1
	is = Fn5316(m, bO, bK, bL, bM, aH)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		goto df
	}
	dy = is
	goto dd
de:
	m.G0 = bP + 16
	dz = dy
	goto p
ao:
	m.G0 = e + 48
	m.StepsLeft = b
	return aI
aq:
	iH = *(*int32)(unsafe.Add(a, _consts[64]))
	aJ = iH
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5099(m, aJ, 25377597, 0)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		g = aJ
		h = bV
		i = bW
		j = bX
		k = d
		l = bY
		n = bZ
		o = 14
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	iM = *(*int32)(unsafe.Add(a, _consts[3]))
	aP = iM
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5099(m, aP, 25376680, 0)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		g = aP
		h = aK
		i = aL
		j = aM
		k = d
		l = aN
		n = aO
		o = 15
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	iR = *(*int32)(unsafe.Add(a, _consts[64]))
	aQ = iR
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5099(m, aQ, 25377597, 0)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		g = aQ
		h = b1
		i = b2
		j = b3
		k = d
		l = b4
		n = b5
		o = 16
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	iW = *(*int32)(unsafe.Add(a, _consts[3]))
	aR = iW
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5099(m, aR, 25376680, 0)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		g = aR
		h = b6
		i = b7
		j = b8
		k = d
		l = b9
		n = ca
		o = 17
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	i1 = *(*int32)(unsafe.Add(a, _consts[65]))
	aS = i1
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5099(m, aS, 25377206, 0)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		g = aS
		h = cb
		i = cc
		j = cd
		k = d
		l = ce
		n = cf
		o = 18
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	i6 = *(*int32)(unsafe.Add(a, _consts[64]))
	aT = i6
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn5099(m, aT, 25377502, 0)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		g = aT
		h = cg
		i = ch
		j = ci
		k = d
		l = cj
		n = ck
		o = 19
		goto a
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	jb = *(*int32)(unsafe.Add(a, _consts[66]))
	cl = jb
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn5099(m, cl, 25376316, 0)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		g = cl
		h = dH
		i = dI
		j = dJ
		k = d
		l = dK
		n = dL
		o = 20
		goto a
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bn, bo, bp, bq, br, q, bs, bt, bu, bv, bw, bx, by, bz, e int32
	var g, c, f, ax, A, ay, s, bA, bB, bC, bD, bE, bF, bG, h, bH int32
	var bI, az, aA, I, d, bJ, bK, bL, bM, B, bN, aB, bO, aC, bP, bQ int32
	var t, bR, bS, bT, aD, bU, aE, bV, bW, J, K, L, bX, ak, bY, bZ int32
	var u, b0, al, aF, am, an, ao, b1, ap, aG, aH, N, O, C, b2, b3 int32
	var b4, aq, b5, aI, P, ar, b6, Q, aJ, aK, aL, aM, b7, b8, R, S int32
	var D, b9, aN, ca, cb, i, cc, E, aO, aP, cd, ce, as, aQ, T, cf int32
	var U, aR, F, cg, aS, ch, ci, aT, aU, aV, aW, cj, ck, cl, V, W int32
	var X, cm, aX, cn, co, G, cp, aY, aZ, a0, cq, Y, Z, cr, cs, a1 int32
	var a2, ct, a3, cu, a4, a5, at, aa, cv, a6, cw, cx, v, cy, a7, a8 int32
	var a9, ba, ab, ac, cz, cA, cB, ad, cC, cD, bb, bc, bd, be, cE, cF int32
	var cG, cH, ae, af, ag, cI, bf, cJ, cK, H, cL, au, bg, bh, w, x int32
	var y, cM, bi, cN, cO, ah, av, aw, cP, bj, cQ, cR, ai, cS, bk, bl int32
	var aj, cT, j, k, l, n, o, p, cU, cV, cW, cX, cY, cZ, r, c0 int32
	var c1, c2 int32
	var bm int64
	z = 0
	bn = m.G1
	if bn == 2 {
		goto e
	}
	e = l0
	g = l1
	c = l2
	f = l3
	ax = z
	A = z
	ay = z
	s = z
f:
	bA = m.G1
	if bA == 2 {
		goto g
	}
	h = z
h:
	bH = m.G1
	if bH == 0 {
		goto i
	}
	I = ax
	d = ay
j:
	bJ = m.G1
	if bJ == 0 {
		goto k
	}
	B = I
l:
	bN = m.G1
	if B != 0 {
		goto m
	}
	aB = 1
n:
	if aB == 0 {
		am = B
		an = A
		ao = s
		goto d
	}
	bO = m.G1
	aC = 0
	if base.B2i32(bO == aC)|base.B2i32(h == aC) != 0 {
		goto o
	}
	t = A
p:
	bR = m.G1
	if bR == 0 {
		goto q
	}
	J = B
	K = t
	L = s
r:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	u = K
t:
	b0 = m.G1
	if b0 == 0 {
		goto u
	}
	am = J
	an = u
	ao = L
d:
	b1 = m.G1
	if b1 == 0 {
		goto v
	}
	N = am
	O = an
	C = ao
w:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	aq = N
y:
	b5 = m.G1
	if b5 == 0 {
		goto z
	}
	P = aq
	ar = O
A:
	b6 = m.G1
	if b6 == 0 {
		goto B
	}
	R = P
	S = ar
	D = C
C:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
	i = S
E:
	cc = m.G1
	if cc == 0 {
		goto F
	}
	as = R
	aQ = i
	T = D
G:
	cf = m.G1
	if cf == 0 {
		goto H
	}
	aU = as
	aV = aQ
	aW = T
I:
	cj = m.G1
	if cj == 0 {
		goto J
	}
	V = aU
	W = aV
	X = aW
K:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(h == 4) != 0 {
		goto L
	}
	G = V
M:
	cp = m.G1
	if cp == 0 {
		goto N
	}
	Y = G
	Z = X
O:
	cr = m.G1
	if cr == 0 {
		goto P
	}
	at = Y
	aa = W
Q:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(h == 5) != 0 {
		goto R
	}
	v = aa
S:
	cy = m.G1
	if cy == 0 {
		goto T
	}
	ab = at
	ac = v
U:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(h == 6) != 0 {
		goto V
	}
	ad = ab
W:
	cC = m.G1
	if cC == 0 {
		goto X
	}
	bb = ad
Y:
	bc = bb
	bd = ac
	be = Z
Z:
	cE = m.G1
	if cE == 0 {
		goto aa
	}
	ae = bc
	af = bd
	ag = be
ab:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(h == 7) != 0 {
		goto ac
	}
	H = af
ad:
	cL = m.G1
	if cL == 0 {
		goto ae
	}
	bh = ae
af:
	w = bh
	x = H
	y = ag
b:
	cM = m.G1
	if cM == 0 {
		goto ag
	}
	ah = c
	av = f
	aw = x
ah:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(h == 8) != 0 {
		goto ai
	}
	ai = ah
aj:
	cS = m.G1
	if cS == 0 {
		goto ak
	}
al:
	aj = aw
c:
	cT = m.G1
	if cT == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 32
	br = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(q)+24))
	by = *(*int32)(unsafe.Add(a, uint32(q)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = bs
	g = bz
	c = bt
	f = bu
	ax = bw
	A = bv
	ay = bx
	s = by
	goto f
a:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = p
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = o
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 32
	m.StepsLeft = b
	return 0
g:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	h = bG
	goto h
i:
	bI = m.G0
	az = bI - 48
	m.G0 = az
	aA = *(*int32)(unsafe.Add(a, uint32(c+28)))
	I = base.B2i32(base.B2i32(aA&14 == 10)&base.B2i32(174 < uint32(aA)) == 0)
	d = az
	goto j
k:
	if I != 0 {
		aU = I
		aV = A
		aW = s
		goto I
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+100)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	B = base.B2i32(bM&1 == 0)
	goto l
m:
	aB = bN
	goto n
o:
	m.StepsLeft = b - 1
	bP = Fn7032(m, c)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		j = c
		k = f
		l = B
		n = A
		o = s
		p = 0
		goto a
	}
	t = bP
	goto p
q:
	bS = base.B2i32(t == 0)
	if t == 0 {
		am = bS
		an = t
		ao = s
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aD = bT + 84
	bU = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = bU + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	bV = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	J = bV
	K = bW >> 15
	L = aE
	goto r
s:
	ak = 1
	m.StepsLeft = b - 1
	bY = Fn6813(m, e, K, J, 11, ak, d)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == ak {
		j = c
		k = f
		l = J
		n = K
		o = L
		p = ak
		goto a
	}
	u = bY
	goto t
u:
	al = g + 12
	aF = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(u+8))) = aF
	*(*int32)(unsafe.Add(a, uint32(al))) = u
	*(*int32)(unsafe.Add(a, uint32(aF+4))) = u
	w = al
	x = u
	y = L
	goto b
v:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ap
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bm
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ap
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bm
	aG = d + 32
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aG
	aH = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aH
	N = aH
	O = ap
	C = aG
	goto w
x:
	m.StepsLeft = b - 1
	b3 = Fn7033(m, e, c, C, N)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		j = c
		k = f
		l = N
		n = O
		o = C
		p = 2
		goto a
	}
	aq = b3
	goto y
z:
	if aq == 0 {
		aj = O
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+36))
	P = aI
	ar = base.B2i32(aI == 0)
	goto A
B:
	if ar == 0 {
		goto an
	}
	aM = C
ao:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	b8 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	R = b8
	S = b7 >> 15
	D = aM
	goto C
an:
	Q = P
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	aK = base.B2i32(aJ&-2 == 2)
	if aJ&-2 == 2 {
		as = P
		aQ = Q
		T = aK
		goto G
	}
	aL = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if aL != 0 {
		Q = aL
		goto ap
	}
	aM = aK
	goto ao
D:
	aN = 0
	m.StepsLeft = b - 1
	ca = Fn6810(m, e, S, R, 14, aN, aN)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		j = c
		k = f
		l = R
		n = S
		o = D
		p = 3
		goto a
	}
	i = ca
	goto E
F:
	E = g + 12
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(aO+4))) = i
	*(*int32)(unsafe.Add(a, uint32(i+8))) = aO
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aP == 0 {
		w = E
		x = i
		y = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = aP
	cd = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(E))) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(ce+8))) = i
	w = E
	x = i
	y = D
	goto b
H:
	U = g + 12
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(aR+4))) = as
	F = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(U))) = F
	cg = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(cg+8))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aS == 0 {
		w = F
		x = U
		y = T
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(F+4))) = aS
	ch = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(U))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aT = ci + 8
	*(*int32)(unsafe.Add(a, uint32(aT))) = F
	w = F
	x = aT
	y = T
	goto b
J:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	cl = *(*int32)(unsafe.Add(a, uint32(c+20)))
	V = cl
	W = 0
	X = ck >> 15
	goto K
L:
	aX = 0
	m.StepsLeft = b - 1
	cn = Fn6810(m, e, X, V, 8, aX, aX)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		j = c
		k = f
		l = V
		n = W
		o = X
		p = 4
		goto a
	}
	G = cn
	goto M
N:
	aY = g + 12
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(G+8))) = aZ
	*(*int32)(unsafe.Add(a, uint32(aY))) = G
	a0 = aZ + 4
	*(*int32)(unsafe.Add(a, uint32(a0))) = G
	cq = *(*int32)(unsafe.Add(a, uint32(c+24)))
	Y = cq
	Z = a0
	goto O
P:
	if Y != 0 {
		ab = Y
		ac = W
		goto U
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e+8)))
	a1 = cs - -64
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a2 != 0 {
		goto aq
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e+4)))
	a3 = ct + 36
	cu = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = a3
	a5 = cu
ar:
	at = a4
	aa = a5
	goto Q
aq:
	a4 = a1
	a5 = a2
	goto ar
R:
	a6 = 0
	m.StepsLeft = b - 1
	cw = Fn6810(m, e, aa, -1, 14, a6, a6)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		j = c
		k = f
		l = at
		n = aa
		o = Z
		p = 5
		goto a
	}
	v = cw
	goto S
T:
	a7 = v + 8
	a8 = g + 12
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9
	*(*int32)(unsafe.Add(a, uint32(a8))) = v
	ba = a9 + 4
	*(*int32)(unsafe.Add(a, uint32(ba))) = v
	bc = ba
	bd = v
	be = a7
	goto Z
V:
	m.StepsLeft = b - 1
	cA = Fn6820(m, e, g, ab, 0)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		j = c
		k = f
		l = ab
		n = ac
		o = Z
		p = 6
		goto a
	}
	ad = cA
	goto W
X:
	cD = base.B2i32(ad == 0)
	if ad == 0 {
		aj = ac
		goto c
	}
	bb = cD
	goto Y
aa:
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	cG = *(*int32)(unsafe.Add(a, uint32(c+20)))
	cH = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ae = cH
	af = cG
	ag = cF >> 15
	goto ab
ac:
	bf = 0
	m.StepsLeft = b - 1
	cJ = Fn6877(m, e, ag, af, ae, 3, bf, 9, bf)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		j = c
		k = f
		l = ae
		n = af
		o = ag
		p = 7
		goto a
	}
	H = cJ
	goto ad
ae:
	au = g + 12
	bg = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = bg
	*(*int32)(unsafe.Add(a, uint32(au))) = H
	*(*int32)(unsafe.Add(a, uint32(bg+4))) = H
	bh = au
	goto af
ag:
	bi = 1
	if f == 0 {
		aj = bi
		goto c
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	cO = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ah = cO
	av = cN >> 15
	aw = bi
	goto ah
ai:
	bj = 0
	m.StepsLeft = b - 1
	cQ = Fn6810(m, e, av, ah, 9, bj, bj)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		j = ah
		k = av
		l = w
		n = aw
		o = y
		p = 8
		goto a
	}
	ai = cQ
	goto aj
ak:
	bk = g + 12
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(ai+8))) = bl
	*(*int32)(unsafe.Add(a, uint32(bk))) = ai
	*(*int32)(unsafe.Add(a, uint32(bl+4))) = ai
	goto al
am:
	m.G0 = d + 48
	m.StepsLeft = b
	return aj
}
func Fn7030(m *base.Module, l0 int32, l1 int32) int32 {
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
	eu = Fn9579(m, bs, br, aE)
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
	eL = Fn8834(m, H)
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
	bw = 25388721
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
	fh = Fn7186(m, an)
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
	fj = Fn5098(m, bB, bC, aK, -1, cR, bw, ao)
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
	Fn5669(m, an, N)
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
	Fn5331(m, N)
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
	fI = Fn9688(m, aO, H)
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
	gb = Fn9579(m, bT, bS, aS)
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
	gt = Fn8834(m, E)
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
	gy = Fn9688(m, as, E)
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
	b4 = 25388721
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
	g3 = Fn7186(m, at)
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
	g5 = Fn5098(m, b9, ca, aZ, -1, di, b4, au)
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
	Fn5669(m, at, P)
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
	Fn5331(m, P)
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
	hu = Fn7030(m, av, aw)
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
	hB = Fn9553(m, ay)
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
	hI = Fn6813(m, aA, a9, a8, 7, dq, G)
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
	Fn5669(m, bb, Q)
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
	hV = Fn6820(m, bd, be, U, 0)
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
func Fn7160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	cS = Fn5838(m, aa)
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
	dd = *(*int32)(unsafe.Add(a, _consts[3]))
	aC = dd
	aD = ad
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5099(m, aC, 25350671, aD)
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
	dJ = *(*int32)(unsafe.Add(a, _consts[3]))
	aK = dJ
	aL = af
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5099(m, aK, 25350671, aL)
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
	ef = *(*int32)(unsafe.Add(a, _consts[3]))
	aR = ef
	aS = ai
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5099(m, aR, 25350627, aS)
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
	eL = *(*int32)(unsafe.Add(a, _consts[3]))
	aX = eL
	aY = aj
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5099(m, aX, 25350671, aY)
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
func Fn7276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, dh, di, dj, dk, dl, x, dm, dn, do, dp, dq, dr, ds, dt, du int32
	var dv, dw, f, e, d, G, H, t, bA, bB, bC, bD, bE, dx, dy, dz int32
	var dA, dB, dC, dD, i, dE, dF, bF, dG, aa, dH, ab, dI, bG, ac, dJ int32
	var aP, I, bH, bI, bJ, bK, aQ, bL, bM, bN, aR, bO, bP, dK, O, aS int32
	var dL, ad, dM, ae, dN, bQ, af, dO, aT, J, bR, bS, bT, bU, aU, bV int32
	var bW, bX, aV, bY, bZ, dP, P, b0, b1, b2, b3, aW, ag, dQ, dR, b4 int32
	var dS, dT, b5, dU, dV, b6, c, ah, g, ai, aX, dW, dX, aY, dY, aZ int32
	var dZ, aj, d0, b7, Q, d1, d2, d3, d4, d5, ak, d6, d7, d8, d9, al int32
	var b8, b9, ca, ea, eb, ec, ed, ee, ef, eg, cb, eh, ei, a0, cc, cd int32
	var ce, cf, cg, ej, am, ek, ch, an, ci, ao, el, cj, em, ck, cl, cm int32
	var cn, co, en, a1, a2, eo, cp, a3, ep, eq, er, es, et, eu, ev, ew int32
	var ap, ex, ey, ez, eA, eB, aq, eC, eD, A, eE, cq, eF, eG, a4, eH int32
	var cr, eI, cs, ar, eJ, a5, eK, eL, eM, eN, eO, K, eP, eQ, eR, eS int32
	var eT, eU, a6, a7, a8, a9, ct, cu, eV, eW, eX, eY, eZ, e0, e1, cv int32
	var e2, e3, ba, cw, bb, bc, e4, cx, e5, e6, e7, e8, e9, fa, fb, fc int32
	var fd, L, fe, ff, fg, cy, fh, cz, fi, cA, cB, as, u, fj, fk, fl int32
	var at, fm, fn, fo, au, h, fp, cC, fq, fr, R, fs, cD, ft, bd, fu int32
	var fv, fw, fx, fy, be, fz, fA, fB, z, cE, cF, fC, fD, fE, fF, fG int32
	var fH, fI, bf, fJ, fK, cG, cH, fL, fM, fN, bg, S, fO, fP, fQ, bh int32
	var fR, bi, fS, av, fT, cI, fU, fV, aw, fW, fX, cJ, bj, fY, fZ, cK int32
	var f0, f1, f2, cL, cM, f3, f4, f5, f6, f7, f8, bk, f9, ga, gb, cN int32
	var gc, cO, ax, gd, ge, cP, gf, gg, gh, gi, gj, ay, gk, gl, gm, gn int32
	var bl, bm, az, cQ, gp, gq, gr, gs, gt, gu, gv, cR, gw, gx, T, bn int32
	var bo, gy, cS, bp, gz, gA, cT, gB, gC, gD, gE, gF, gG, gH, aA, gI int32
	var gJ, gK, cU, gL, cV, gM, U, gN, cW, bq, cX, cY, aB, D, gO, gP int32
	var gQ, br, gR, gS, gT, aC, gU, cZ, gV, gW, gX, gY, gZ, c0, g0, g1 int32
	var aD, c1, g2, g3, g4, g5, g6, g7, g8, c2, g9, ha, bs, hb, c3, bt int32
	var hc, hd, c4, he, hf, hg, hh, hi, hj, hk, c5, hl, hm, hn, c6, ho int32
	var j, hp, c7, hq, hr, aE, hs, c8, bu, c9, v, w, V, ht, hu, hv int32
	var B, hw, hx, hy, hz, W, hA, hB, hC, hD, aF, hE, hF, da, N, X int32
	var hG, hH, hI, Y, hJ, db, hK, hL, hM, hN, aG, aH, aI, hO, hP, hQ int32
	var hR, dc, hS, bv, aJ, aK, hT, hU, hV, hW, hX, dd, E, Z, hY, bw int32
	var aL, bx, by, bz, aM, de, aN, aO, df, dg, C, hZ, k, l, n, o int32
	var p, q, r, s, h0, h1, h2, h3, h4, h5, y, h6, h7, h8 int32
	_, _, _, _, _ = e5, fZ, hL, hP, hU
	F = 0
	dh = m.G1
	if dh == 2 {
		goto C
	}
	f = l0
	e = l1
	d = l2
	G = l3
	H = l4
	t = l5
	bA = F
	bB = F
	bC = F
	bD = F
	bE = F
D:
	dx = m.G1
	if dx == 2 {
		goto E
	}
	i = F
F:
	dE = m.G1
	if dE == 0 {
		goto G
	}
	c = bA
	ah = bB
	g = bC
	ai = bD
	aX = bE
H:
	dW = m.G1
	if dW == 0 {
		goto I
	}
	aY = ah
J:
	dY = m.G1
	if dY == 0 {
		goto K
	}
	aj = aY
L:
	d0 = m.G1
	b7 = 0
	if base.B2i32(d0 == b7)|base.B2i32(i == b7) != 0 {
		goto M
	}
N:
	eB = m.G1
	if eB == 0 {
		goto O
	}
	cs = aj
P:
	ar = cs
j:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(i == 1) != 0 {
		goto Q
	}
R:
	cz = ar
S:
	fi = m.G1
	if fi == 0 {
		goto T
	}
	as = G
	u = cz
U:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(i == 2) != 0 {
		goto V
	}
	at = as
W:
	fm = m.G1
	if fm == 0 {
		goto X
	}
	au = at
	h = H
Y:
	fp = m.G1
	if fp == 0 {
		goto Z
	}
	R = au
aa:
	fs = m.G1
	if R != 0 {
		goto ab
	}
	cD = 1
ac:
	if cD != 0 {
		goto ad
	}
	ax = R
ae:
	gd = m.G1
	if gd == 0 {
		goto af
	}
ag:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(i == 4) != 0 {
		goto ah
	}
	cV = f
ai:
	gM = m.G1
	if gM == 0 {
		goto aj
	}
	cX = cV
	cY = ax
ak:
	aB = cX
	D = cY
k:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(i == 5) != 0 {
		goto al
	}
	br = aB
am:
	gR = m.G1
	if gR == 0 {
		goto an
	}
	aC = br
ao:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(i == 6) != 0 {
		goto ap
	}
	j = d
aq:
	hp = m.G1
	if hp == 0 {
		goto ar
	}
	v = aC
	w = e
	V = D
as:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(i == 7) != 0 {
		goto at
	}
	B = g
au:
	hw = m.G1
	if hw == 0 {
		goto av
	}
aw:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(i == 8) != 0 {
		goto ax
	}
	W = V
ay:
	hA = m.G1
	if hA == 0 {
		goto az
	}
aA:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(i == 9) != 0 {
		goto aB
	}
	aF = W
aC:
	hE = m.G1
	if hE == 0 {
		goto aD
	}
	N = aF
	X = B
aE:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(i == 10) != 0 {
		goto aF
	}
	Y = v
aG:
	hJ = m.G1
	if Y != 0 {
		goto aH
	}
	db = 1
aI:
	if db == 0 {
		aG = Y
		aH = N
		aI = X
		goto l
	}
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(i == 11) != 0 {
		goto aJ
	}
aK:
	hN = m.G1
	if hN == 0 {
		C = N
		goto b
	}
	aG = Y
	aH = N
	aI = X
l:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(i == 12) != 0 {
		goto aL
	}
aM:
	hR = m.G1
	if hR == 0 {
		goto aN
	}
	bv = aG
	aJ = aH
	aK = aI
m:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(i == 13) != 0 {
		goto aO
	}
aP:
	hW = m.G1
	if hW == 0 {
		goto aQ
	}
	E = j
	Z = aJ
c:
	hY = m.G1
	if hY == 0 {
		goto aR
	}
	dg = Z
aS:
	C = dg
b:
	hZ = m.G1
	if hZ == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 44
	dl = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(x)))
	dn = *(*int32)(unsafe.Add(a, uint32(x)+8))
	do = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dr = *(*int32)(unsafe.Add(a, uint32(x)+24))
	ds = *(*int32)(unsafe.Add(a, uint32(x)+28))
	dt = *(*int32)(unsafe.Add(a, uint32(x)+32))
	du = *(*int32)(unsafe.Add(a, uint32(x)+36))
	dv = *(*int32)(unsafe.Add(a, uint32(x)+40))
	dw = *(*int32)(unsafe.Add(a, uint32(x)+4))
	f = dm
	e = dw
	d = dn
	G = do
	H = dp
	t = dq
	bA = dr
	bB = ds
	bC = dt
	bD = du
	bE = dv
	goto D
a:
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = s
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 4
	h5 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = ai
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = aX
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 44
	m.StepsLeft = b
	return 0
E:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	i = dD
	goto F
G:
	dF = m.G0
	bF = dF + -64
	m.G0 = bF
	if t != 0 {
		goto aU
	}
aV:
	if e&3 == 0 {
		I = e
		goto d
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dG == 0 {
		goto aW
	}
	aa = e + 1
	if aa&3 == 0 {
		I = aa
		goto d
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if dH == 0 {
		O = aa
		goto e
	}
	ab = e + 2
	if ab&3 == 0 {
		I = ab
		goto d
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if dI == 0 {
		O = ab
		goto e
	}
	bG = 3
	ac = e + bG
	if ac&bG == 0 {
		I = ac
		goto d
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if dJ == 0 {
		O = ac
		goto e
	}
	aP = e + 4
	if aP&3 != 0 {
		O = aP
		goto e
	}
	I = aP
d:
	bH = I - 5
	bI = I - 4
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = 4
	bK = bH + bJ
	aQ = bI + bJ
	bL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bM = -2139062144
	if (16843008-bL|bL)&bM == bM {
		bH = bK
		bI = aQ
		goto aX
	}
	bN = bK
	aR = aQ
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = 1
	bP = bN + bO
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if dK != 0 {
		bN = bP
		aR = aR + bO
		goto aY
	}
	O = bP
e:
	aS = O - e
aZ:
	if d != 0 {
		goto a0
	}
	b2 = aS
	b3 = 0
a1:
	aW = *(*int32)(unsafe.Add(a, uint32(f+36)))
	ag = *(*int32)(unsafe.Add(a, uint32(f+32)))
	dQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if dQ&12288 != 4096 {
		goto h
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if dR&12288 != 4096 {
		goto h
	}
	b4 = 16
	dS = *(*int32)(unsafe.Add(a, uint32(aW+b4)))
	dT = *(*int32)(unsafe.Add(a, uint32(ag+b4)))
	if dS != dT {
		goto h
	}
	b5 = 12
	dU = *(*int32)(unsafe.Add(a, uint32(aW+b5)))
	dV = *(*int32)(unsafe.Add(a, uint32(ag+b5)))
	if dU == dV {
		b6 = 6
		goto a2
	}
h:
	b6 = 0
a2:
	c = bF
	ah = b6
	g = b2
	ai = b3
	aX = ag
	goto H
aU:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	goto aV
aW:
	aS = 0
	goto aZ
a0:
	if d&3 == 0 {
		J = d
		goto f
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dL == 0 {
		goto a3
	}
	ad = d + 1
	if ad&3 == 0 {
		J = ad
		goto f
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if dM == 0 {
		P = ad
		goto g
	}
	ae = d + 2
	if ae&3 == 0 {
		J = ae
		goto f
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if dN == 0 {
		P = ae
		goto g
	}
	bQ = 3
	af = d + bQ
	if af&bQ == 0 {
		J = af
		goto f
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if dO == 0 {
		P = af
		goto g
	}
	aT = d + 4
	if aT&3 != 0 {
		P = aT
		goto g
	}
	J = aT
f:
	bR = J - 5
	bS = J - 4
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = 4
	bU = bR + bT
	aU = bS + bT
	bV = *(*int32)(unsafe.Add(a, uint32(aU)))
	bW = -2139062144
	if (16843008-bV|bV)&bW == bW {
		bR = bU
		bS = aU
		goto a4
	}
	bX = bU
	aV = aU
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = 1
	bZ = bX + bY
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if dP != 0 {
		bX = bZ
		aV = aV + bY
		goto a5
	}
	P = bZ
g:
	b0 = P - d
a6:
	if G != 0 {
		goto a7
	}
	b1 = 115
a8:
	b2 = aS - b0
	b3 = b1
	goto a1
a3:
	b0 = 0
	goto a6
a7:
	b1 = 114
	goto a8
I:
	if ah != 0 {
		cz = ah
		goto S
	}
	dX = *(*int32)(unsafe.Add(a, _consts[47]))
	aY = base.B2i32(dX == 0)
	goto J
K:
	if aY != 0 {
		aj = c + 20
		goto L
	}
	aZ = f + 56
	dZ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dZ + 1
	ar = aZ
	goto j
M:
	Q = 0
	d1 = m.G1
	if d1 == 2 {
		goto a9
	}
	al = aj
	b8 = Q
	b9 = Q
	ca = Q
ba:
	ea = m.G1
	if ea == 2 {
		goto bb
	}
	cb = Q
bc:
	eh = m.G1
	if eh == 0 {
		goto bd
	}
	ch = Q
	an = b8
	ci = b9
	ao = ca
be:
	el = m.G1
	if el == 0 {
		goto bf
	}
	a2 = ci
bg:
	eo = m.G1
	cp = 0
	if base.B2i32(eo == cp)|base.B2i32(cb == cp) != 0 {
		goto bh
	}
n:
	eq = m.G1
	if eq == 0 {
		goto bi
	}
o:
	eA = m.G1
	if eA == 1 {
		k = f
		l = e
		n = d
		o = G
		p = H
		q = aj
		r = g
		s = 0
		goto a
	}
	goto N
a9:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 16
	d5 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	d7 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = d6
	b8 = d9
	b9 = d7
	ca = d8
	goto ba
bj:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = a3
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = al
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = an
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 16
	goto o
bb:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	cb = eg
	goto bc
bd:
	ei = m.G0
	a0 = ei - 16
	m.G0 = a0
	cc = *(*int32)(unsafe.Add(a, _consts[46]))
	cd = *(*int32)(unsafe.Add(a, _consts[47]))
	if cd != 0 {
		am = cd
		goto p
	}
	m.StepsLeft = b - 1
	ce = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = ce
	cf = 0
	cg = *(*int32)(unsafe.Add(a, uint32(ce+28)))
	if cg == cf {
		am = cf
		goto p
	}
	ej = *(*int32)(unsafe.Add(a, uint32(cg+12)))
	am = ej
p:
	ek = *(*int32)(unsafe.Add(a, uint32(cc+44)))
	ch = base.B2i32(am != ek)
	an = a0
	ci = am
	ao = cc
	goto be
bf:
	if ch == 0 {
		goto bk
	}
	cl = *(*int32)(unsafe.Add(a, _consts[47]))
	if cl != 0 {
		a1 = cl
		goto q
	}
	m.StepsLeft = b - 1
	cm = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = cm
	cn = 0
	co = *(*int32)(unsafe.Add(a, uint32(cm+28)))
	if co == cn {
		a1 = cn
		goto q
	}
	en = *(*int32)(unsafe.Add(a, uint32(co+12)))
	a1 = en
q:
	a2 = a1
	goto bg
bk:
	cj = ao + 48
	em = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = em + 1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ck
	*(*int32)(unsafe.Add(a, uint32(al))) = ck
	goto n
bh:
	a3 = 0
	m.StepsLeft = b - 1
	Fn11518(m, a2, ao, a3, a3, al)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto bj
	}
	goto n
bi:
	m.G0 = an + 16
	goto o
O:
	aq = f + 56
	eC = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = eC + 1
	eD = *(*int32)(unsafe.Add(a, _consts[47]))
	if eD != 0 {
		ar = aq
		goto j
	}
	A = *(*int32)(unsafe.Add(a, _consts[46]))
	eE = *(*int32)(unsafe.Add(a, uint32(A+184)))
	cq = *(*int32)(unsafe.Add(a, uint32(A+44)))
	if eE != cq {
		goto r
	}
	eF = *(*int32)(unsafe.Add(a, uint32(A+188)))
	eG = *(*int32)(unsafe.Add(a, uint32(A+48)))
	if eF != eG {
		goto r
	}
	m.StepsLeft = b - 1
	Fn10133(m, A, cq)
	a = m.M
	b = m.StepsLeft
r:
	a4 = A + 48
	eH = *(*int32)(unsafe.Add(a, uint32(a4)))
	cr = eH - 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = cr
	*(*int32)(unsafe.Add(a, uint32(c+20))) = cr
	eI = *(*int32)(unsafe.Add(a, uint32(a4)))
	if eI == 0 {
		goto bl
	}
bm:
	cs = aq
	goto P
bl:
	*(*int32)(unsafe.Add(a, uint32(A+44))) = 0
	m.StepsLeft = b - 1
	Fn10115(m, A+40)
	a = m.M
	b = m.StepsLeft
	goto bm
Q:
	a5 = 0
	eK = m.G1
	if eK == 2 {
		goto bn
	}
	a6 = 3531
	a7 = f
	a8 = 3530
	a9 = f
	ct = a5
	cu = a5
bo:
	eV = m.G1
	if eV == 2 {
		goto bp
	}
	cv = a5
bq:
	e2 = m.G1
	if e2 == 0 {
		goto br
	}
	bb = ct
	bc = cu
bs:
	e4 = m.G1
	cx = 0
	if base.B2i32(e4 == cx)|base.B2i32(cv == cx) != 0 {
		goto bt
	}
bu:
	e7 = m.G1
	if e7 == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cy = 1
	fh = m.G1
	if fh == cy {
		k = f
		l = e
		n = d
		o = G
		p = H
		q = ar
		r = g
		s = cy
		goto a
	}
	goto R
bn:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 24
	eO = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(K)))
	eQ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(K)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(K)+16))
	eU = *(*int32)(unsafe.Add(a, uint32(K)+20))
	a6 = eP
	a7 = eQ
	a8 = eR
	a9 = eS
	ct = eU
	cu = eT
	goto bo
bw:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = 0
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(L))) = a6
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bb
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 24
	goto s
bp:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	cv = e1
	goto bq
br:
	e3 = m.G0
	ba = e3 - 16
	m.G0 = ba
	m.StepsLeft = b - 1
	cw = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = cw
	bb = cw
	bc = ba
	goto bs
bt:
	m.StepsLeft = b - 1
	e5 = Fn5316(m, bb, a6, a7, a8, a9)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		goto bw
	}
	goto bu
bv:
	m.G0 = bc + 16
	goto s
T:
	cA = *(*int32)(unsafe.Add(a, uint32(f+48)))
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cB
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cB
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cA
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	as = c + 20
	u = cA
	goto U
V:
	m.StepsLeft = b - 1
	fk = Fn7275(m, as)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		k = f
		l = e
		n = d
		o = as
		p = H
		q = u
		r = g
		s = 2
		goto a
	}
	at = fk
	goto W
X:
	if at != 0 {
		C = at
		goto b
	}
	fn = *(*int32)(unsafe.Add(a, uint32(f+52)))
	fo = *(*int32)(unsafe.Add(a, uint32(c)+56))
	au = fo
	h = fn
	goto Y
Z:
	if au != 0 {
		aB = f
		D = au
		goto k
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	fq = base.B2i32(cC == 47)
	if cC == 47 {
		aB = f
		D = fq
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	fr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	R = fr
	goto aa
ab:
	cD = fs
	goto ac
ad:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(i == 3) != 0 {
		goto bx
	}
	cO = R
by:
	ax = cO
	goto ae
bx:
	bd = 0
	fu = m.G1
	if fu == 2 {
		goto bz
	}
	z = f
	cE = bd
	cF = bd
bA:
	fC = m.G1
	if fC == 2 {
		goto bB
	}
	bf = bd
bC:
	fJ = m.G1
	if fJ == 0 {
		goto bD
	}
	bg = cE
	S = cF
bE:
	fO = m.G1
	if fO == 0 {
		goto bF
	}
	bh = bg
bG:
	fR = m.G1
	if fR == 0 {
		goto bH
	}
	av = bh
bI:
	fT = m.G1
	cI = 0
	if base.B2i32(fT == cI)|base.B2i32(bf == cI) != 0 {
		goto bJ
	}
bK:
	fV = m.G1
	if fV == 0 {
		goto bL
	}
	cJ = av
bM:
	bj = cJ
t:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(bf == 1) != 0 {
		goto bN
	}
u:
	f1 = m.G1
	if f1 == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	gc = m.G1
	if gc == 1 {
		k = f
		l = e
		n = d
		o = R
		p = h
		q = u
		r = g
		s = 3
		goto a
	}
	cO = cN
	goto by
bz:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 12
	fy = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(be)))
	fA = *(*int32)(unsafe.Add(a, uint32(be)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(be)+8))
	z = fz
	cE = fA
	cF = fB
	goto bA
w:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = cM
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = z
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = S
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 12
	cN = 0
	goto v
bB:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	bf = fI
	goto bC
bD:
	fK = m.G0
	cG = 16
	cH = fK - cG
	m.G0 = cH
	fL = *(*int32)(unsafe.Add(a, uint32(z+cG)))
	fM = *(*int32)(unsafe.Add(a, uint32(z+12)))
	m.StepsLeft = b - 1
	fN = Fn4024(m, fL, fM)
	a = m.M
	b = m.StepsLeft
	bg = base.B2i32(fN&-3 == 0)
	S = cH
	goto bE
bF:
	if bg == 0 {
		goto bP
	}
bQ:
	fQ = *(*int32)(unsafe.Add(a, _consts[47]))
	bh = base.B2i32(fQ == 0)
	goto bG
bP:
	fP = *(*int32)(unsafe.Add(a, uint32(z+20)))
	if fP == 0 {
		goto u
	}
	goto bQ
bH:
	if bh != 0 {
		av = S + 12
		goto bI
	}
	bi = z + 56
	fS = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = fS + 1
	bj = bi
	goto t
bJ:
	m.StepsLeft = b - 1
	Fn11517(m, av)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		cL = av
		cM = 0
		goto w
	}
	goto bK
bL:
	aw = z + 56
	fW = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = fW + 1
	fX = *(*int32)(unsafe.Add(a, _consts[47]))
	if fX != 0 {
		bj = aw
		goto t
	}
	m.StepsLeft = b - 1
	Fn11521(m, S+12)
	a = m.M
	b = m.StepsLeft
	cJ = aw
	goto bM
bN:
	m.StepsLeft = b - 1
	fZ = Fn5317(m, 3529, z, 3530, z)
	a = m.M
	b = m.StepsLeft
	cK = 1
	f0 = m.G1
	if f0 == cK {
		cL = bj
		cM = cK
		goto w
	}
	goto u
bO:
	f2 = *(*int32)(unsafe.Add(a, uint32(z+24)))
	m.G0 = S + 16
	cN = f2
	goto v
af:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ax
	goto ag
ah:
	cP = 0
	gf = m.G1
	if gf == 2 {
		goto bR
	}
	bl = h
	bm = 3532
	az = c
	cQ = cP
bS:
	gp = m.G1
	if gp == 2 {
		goto bT
	}
	cR = cP
bU:
	gw = m.G1
	if gw == 0 {
		goto bV
	}
	bn = bm
	bo = cQ
bW:
	gy = m.G1
	cS = 0
	if base.B2i32(gy == cS)|base.B2i32(cR == cS) != 0 {
		goto bX
	}
	cT = az
bY:
	gB = m.G1
	if gB == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	gL = m.G1
	if gL == 1 {
		k = f
		l = e
		n = d
		o = ax
		p = h
		q = u
		r = g
		s = 4
		goto a
	}
	cV = cU
	goto ai
bR:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 16
	gj = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = *(*int32)(unsafe.Add(a, uint32(ay)))
	gl = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	bl = gk
	bm = gl
	az = gm
	cQ = gn
	goto bS
b0:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = bp
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bl
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bo
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 16
	cU = 0
	goto x
bT:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 4
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	cR = gv
	goto bU
bV:
	gx = m.G0
	T = gx - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bm
	bn = T + 8
	bo = T
	goto bW
bX:
	bp = 0
	m.StepsLeft = b - 1
	gz = Fn9484(m, bl, 4482, bp, bn, bp)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		goto b0
	}
	cT = gz
	goto bY
bZ:
	m.G0 = bo + 16
	cU = cT
	goto x
aj:
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gN = base.B2i32(t == 0)
	if t == 0 {
		bq = gN
		goto y
	}
	cW = base.B2i32(U == 0)
	if U == 0 {
		bq = cW
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	E = d
	Z = cW
	goto c
y:
	if U != 0 {
		E = d
		Z = bq
		goto c
	}
	cX = U
	cY = bq
	goto ak
al:
	m.StepsLeft = b - 1
	gP = Fn9466(m, h, e, c)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		k = aB
		l = e
		n = d
		o = D
		p = h
		q = u
		r = g
		s = 5
		goto a
	}
	br = gP
	goto am
an:
	if br != 0 {
		goto b1
	}
	if d == 0 {
		goto z
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if gT == 0 {
		goto z
	}
	C = 0
	goto b
b1:
	if t == 0 {
		E = d
		Z = D
		goto c
	}
	gS = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(t))) = gS
	E = d
	Z = D
	goto c
z:
	aC = g + 3
	goto ao
ap:
	cZ = 0
	gV = m.G1
	if gV == 2 {
		goto b2
	}
	aD = aC
	c1 = cZ
b3:
	g2 = m.G1
	if g2 == 2 {
		goto b4
	}
	c2 = cZ
b5:
	g9 = m.G1
	if g9 == 0 {
		goto b6
	}
	bs = c1
b7:
	hb = m.G1
	c3 = 0
	if base.B2i32(hb == c3)|base.B2i32(c2 == c3) != 0 {
		goto b8
	}
	c4 = aD
b9:
	he = m.G1
	if he == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ho = m.G1
	if ho == 1 {
		k = aC
		l = e
		n = d
		o = D
		p = h
		q = u
		r = g
		s = 6
		goto a
	}
	j = c6
	goto aq
b2:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 8
	gZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(c0)))
	g1 = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	aD = g0
	c1 = g1
	goto b3
cb:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = bt
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = aD
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = bs
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 8
	c6 = 0
	goto A
b4:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	c2 = g8
	goto b5
b6:
	m.StepsLeft = b - 1
	ha = Fn4641(m)
	a = m.M
	b = m.StepsLeft
	bs = ha
	goto b7
b8:
	bt = 0
	m.StepsLeft = b - 1
	hc = Fn9554(m, bt, bt, aD, bs)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		goto cb
	}
	c4 = hc
	goto b9
ca:
	c6 = c4
	goto A
ar:
	c7 = j + 16
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if hq&32 != 0 {
		goto cc
	}
	aE = c7
cd:
	hs = base.B2i32(g == 0)
	if g == 0 {
		bu = hs
		goto B
	}
	c8 = base.B2i32(g == 0)
	if g == 0 {
		bu = c8
		goto B
	}
	base.MemoryCopy(m, aE, e, g)
	bu = c8
B:
	c9 = aE + g
	*(*int32)(unsafe.Add(a, uint32(c9))) = 6451758
	v = aE
	w = c9
	V = bu
	goto as
cc:
	hr = *(*int32)(unsafe.Add(a, uint32(c7)))
	aE = hr
	goto cd
at:
	m.StepsLeft = b - 1
	hu = Fn9466(m, h, v, c)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		k = v
		l = w
		n = j
		o = V
		p = h
		q = u
		r = g
		s = 7
		goto a
	}
	B = hu
	goto au
av:
	if B != 0 {
		bv = v
		aJ = V
		aK = B
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 7303982
	goto aw
ax:
	m.StepsLeft = b - 1
	hy = Fn9466(m, h, v, c)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		k = v
		l = w
		n = j
		o = V
		p = h
		q = u
		r = B
		s = 8
		goto a
	}
	W = hy
	goto ay
az:
	if W != 0 {
		bv = v
		aJ = W
		aK = B
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 7303982
	goto aA
aB:
	m.StepsLeft = b - 1
	hC = Fn9466(m, h, v, c)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		k = v
		l = w
		n = j
		o = W
		p = h
		q = u
		r = B
		s = 9
		goto a
	}
	aF = hC
	goto aC
aD:
	if aF != 0 {
		aG = v
		aH = aF
		aI = B
		goto l
	}
	hF = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(hF)
	da = int32(*(*uint16)(unsafe.Add(a, _consts[68])))
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(da)
	N = 0
	X = da
	goto aE
aF:
	m.StepsLeft = b - 1
	hH = Fn9466(m, h, v, c)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		k = v
		l = w
		n = j
		o = N
		p = h
		q = u
		r = X
		s = 10
		goto a
	}
	Y = hH
	goto aG
aH:
	db = hJ
	goto aI
aJ:
	m.StepsLeft = b - 1
	hL = Fn9557(m, j, 0)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		k = Y
		l = w
		n = j
		o = N
		p = h
		q = u
		r = X
		s = 11
		goto a
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	hP = Fn9557(m, j, 0)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		k = aG
		l = w
		n = j
		o = aH
		p = h
		q = u
		r = aI
		s = 12
		goto a
	}
	goto aM
aN:
	dc = 115
	if t == 0 {
		C = dc
		goto b
	}
	hS = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(t))) = hS
	C = dc
	goto b
aO:
	m.StepsLeft = b - 1
	hU = Fn9557(m, j, 0)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		k = bv
		l = w
		n = j
		o = aJ
		p = h
		q = u
		r = aK
		s = 13
		goto a
	}
	goto aP
aQ:
	if t != 0 {
		goto ce
	}
cf:
	if aK != 0 {
		goto cg
	}
	dd = 115
ch:
	C = dd
	goto b
ce:
	hX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(t))) = hX
	goto cf
cg:
	dd = 114
	goto ch
aR:
	if E == 0 {
		goto ci
	}
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aL == 0 {
		aN = bw
		aO = aL
		goto i
	}
	if bw != aL {
		aN = bw
		aO = aL
		goto i
	}
	bx = E + 1
	by = 25300381
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if aM == 0 {
		aN = bz
		aO = aM
		goto i
	}
	de = 1
	if bz == aM {
		bx = bx + de
		by = by + de
		goto cj
	}
	aN = bz
	aO = aM
i:
	if aO-aN != 0 {
		goto ck
	}
	df = 114
cl:
	dg = df
	goto aS
ci:
	C = 117
	goto b
ck:
	df = 115
	goto cl
aT:
	m.G0 = c - -64
	m.StepsLeft = b
	return C
}
func Fn7333(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, dn, do, dp, dq, dr, z, ds, dt, du, dv, dw, dx, dy, dz, r int32
	var d, s, aD, bC, aE, bD, x, dA, dB, dC, dD, dE, dF, dG, e, dH int32
	var bE, bF, aF, t, dI, bG, bH, dJ, dK, dL, dM, dN, dO, dP, A, dQ int32
	var dR, dS, dT, dU, dV, dW, bI, dX, bJ, dY, dZ, d0, bK, d1, d2, bL int32
	var bM, d3, d4, d5, d6, d7, d8, bN, d9, ea, eb, ec, ed, bO, ee, u int32
	var ef, y, aG, eg, eh, R, ei, aH, ej, ek, el, em, en, S, eo, ep int32
	var eq, er, aI, T, bP, bQ, es, et, eu, ev, ew, ex, ey, bR, ez, eA int32
	var aJ, bS, aK, aL, eB, bT, bU, eC, eD, bV, eE, eF, eG, eH, eI, eJ int32
	var eK, U, eL, eM, eN, bW, bX, eO, V, eP, eQ, W, eR, aM, eS, eT int32
	var eU, eV, eW, X, eX, eY, eZ, e0, aN, Y, bY, bZ, e1, e2, e3, e4 int32
	var e5, e6, e7, b0, e8, e9, aO, b1, aP, aQ, fa, b2, b3, fb, fc, b4 int32
	var fd, fe, ff, fg, fh, fi, fj, Z, fk, fl, fm, b5, fn, aa, fo, fp int32
	var ab, fq, aR, fr, fs, ft, fu, fv, ac, fw, fx, fy, fz, ad, aS, aT int32
	var aU, fA, fB, fC, fD, fE, fF, fG, fH, b6, b7, fI, fJ, b8, fK, fL int32
	var fM, fN, fO, fP, fQ, ae, fR, fS, fT, b9, fU, ca, fV, cb, af, fW int32
	var ag, fX, fY, fZ, f0, f1, G, f2, f3, f4, f5, f6, aV, aW, ah, cc int32
	var cd, f7, f8, f9, ga, gb, gc, gd, ce, ge, gf, aX, cf, gg, gh, gi int32
	var aY, aZ, gj, cg, gk, gl, ch, gm, gn, gp, gq, gr, gs, gt, H, gu int32
	var gv, gw, ci, gx, I, gy, cj, gz, ck, gA, J, cl, c, a0, f, a1 int32
	var gB, cm, gC, gD, gE, gF, gG, cn, gH, gI, ai, a2, gJ, gK, gL, gM int32
	var gN, gO, gP, gQ, co, gR, gS, cp, gT, gU, gV, gW, gX, gY, gZ, cq int32
	var g0, g1, g2, cr, g3, cs, g4, ct, g5, a3, p, g6, cu, g7, g8, g9 int32
	var ha, hb, cv, hc, hd, a4, a5, he, hf, hg, hh, hi, hj, hk, hl, cw int32
	var hm, hn, ho, hp, hq, hr, hs, ht, cx, hu, hv, hw, hx, hy, cy, hz int32
	var cz, hA, hB, aj, hC, cA, hD, hE, hF, hG, hH, cB, hI, hJ, a6, a7 int32
	var hK, hL, hM, hN, hO, hP, hQ, hR, cC, hS, hT, hU, hV, hW, hX, hY int32
	var hZ, cD, h0, h1, h2, h3, h4, cE, h5, cF, cG, h6, a8, cH, a9, ak int32
	var K, h7, cI, ba, h8, h9, ia, bb, ib, cJ, ic, cK, cL, L, cM, id int32
	var cN, v, ie, ig, ih, E, ii, ij, ik, w, il, im, cO, cP, cQ, cR int32
	var in, bc, io, al, ip, cS, am, bd, iq, an, ir, is, it, iu, iv, N int32
	var iw, ix, iy, iz, iA, O, F, cT, cU, be, iB, iC, iD, iE, iF, iG int32
	var iH, ao, iI, iJ, cV, iK, iL, bf, B, iM, ap, iN, cW, iO, iP, aq int32
	var iQ, iR, ar, iS, iT, cX, iU, bg, iV, iW, iX, bh, bi, bj, iY, cY int32
	var iZ, i0, i1, bk, bl, bm, bn, bo, i2, i3, i4, i5, i6, i7, P, i8 int32
	var i9, ja, jb, bp, Q, jc, cZ, c0, c1, as, jd, je, jf, at, jg, bq int32
	var jh, ji, br, jj, jk, jl, c2, jm, jn, bs, jo, c3, c4, jp, bt, jq int32
	var c5, jr, c6, js, jt, bu, ju, c7, jv, c8, jw, jx, bv, jy, c9, jz int32
	var au, av, aw, ax, ay, az, aA, jA, da, jB, jC, jD, jE, jF, jG, jH int32
	var db, jI, jJ, jK, jL, jM, jN, jO, dc, jP, jQ, bw, jR, dd, de, jS int32
	var jT, jU, jV, jW, jX, jY, df, jZ, j0, j1, j2, j3, j4, j5, q, bx int32
	var aB, aC, by, bz, bA, j6, dg, j7, j8, dh, j9, di, dj, ka, kb, dk int32
	var kc, kd, ke, bB, kf, kg, kh, g, h, i, j, k, l, n, o, ki int32
	var kj, kk, kl, km, kn, C, ko, kp, kq int32
	var dl, dm int64
	_, _, _ = hm, hS, iZ
	D = 0
	dn = m.G1
	if dn == 2 {
		goto t
	}
	r = l0
	d = l1
	s = l2
	aD = D
	bC = D
	aE = D
	bD = D
	x = D
u:
	dA = m.G1
	if dA == 2 {
		goto v
	}
	e = D
w:
	dH = m.G1
	if dH == 0 {
		goto x
	}
	aF = bC
	t = bD
y:
	dI = m.G1
	bG = 0
	if base.B2i32(dI == bG)|base.B2i32(e == bG) != 0 {
		goto z
	}
	u = aE
A:
	ef = m.G1
	if ef == 0 {
		goto B
	}
	y = aD
	aG = aF
C:
	eg = m.G1
	if eg == 0 {
		goto D
	}
	R = aG
E:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 1) != 0 {
		goto F
	}
	V = R
G:
	eP = m.G1
	if eP == 0 {
		goto H
	}
	W = V
I:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(e == 2) != 0 {
		goto J
	}
	aa = W
K:
	fo = m.G1
	if fo == 0 {
		goto L
	}
	ab = aa
M:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(e == 3) != 0 {
		goto N
	}
	ca = ab
O:
	fV = m.G1
	if fV != 0 {
		goto P
	}
	cb = r
Q:
	af = cb
R:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
	I = y
T:
	gy = m.G1
	if gy == 0 {
		goto U
	}
	c = r
	a0 = I
	f = af
	a1 = x
V:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(e == 5) != 0 {
		goto W
	}
	cs = a0
X:
	g4 = m.G1
	if g4 == 0 {
		goto Y
	}
	a3 = cs
	p = a1
Z:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(e == 6) != 0 {
		goto aa
	}
ab:
	hy = m.G1
	if hy == 0 {
		goto ac
	}
	cz = a3
ad:
	hA = m.G1
	if hA == 0 {
		goto ae
	}
	aj = cz
af:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(e == 7) != 0 {
		goto ag
	}
ah:
	h4 = m.G1
	if h4 == 0 {
		goto ai
	}
	cF = aj
aj:
	cG = cF
ak:
	h6 = m.G1
	if h6 == 0 {
		goto al
	}
	a9 = s
	ak = cG
	K = u
am:
	h7 = m.G1
	if h7 == 0 {
		goto an
	}
	ba = a9
ao:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(e == 8) != 0 {
		goto ap
	}
	bb = ba
aq:
	ib = m.G1
	if ib == 0 {
		L = bb
		cM = K
		goto ar
	}
	cJ = bb
as:
	ic = m.G1
	if ic == 0 {
		goto at
	}
	cL = K
au:
	L = cJ
	cM = cL
ar:
	id = m.G1
	if id == 0 {
		goto av
	}
	v = cM
aw:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(e == 9) != 0 {
		goto ax
	}
	E = ak
ay:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(e == 10) != 0 {
		goto az
	}
	w = L
aA:
	il = m.G1
	if il == 0 {
		goto aB
	}
	al = E
aC:
	ip = m.G1
	if ip == 0 {
		goto aD
	}
	am = w
	bd = al
aE:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(e == 11) != 0 {
		goto aF
	}
aG:
	bp = am
	Q = bd
c:
	jc = m.G1
	if jc == 0 {
		goto aH
	}
	as = bp
aI:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(e == 12) != 0 {
		goto aJ
	}
	at = d
aK:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(e == 13) != 0 {
		goto aL
	}
	br = at
aM:
	jj = m.G1
	if jj == 0 {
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
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(e == 14) != 0 {
		goto aO
	}
aP:
	j5 = m.G1
	if j5 == 0 {
		goto aQ
	}
	q = au
	bx = av
	aB = aw
	aC = ax
	by = ay
	bz = az
	bA = aA
e:
	j6 = m.G1
	if j6 == 0 {
		goto aR
	}
	bB = q
aS:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(e == 15) != 0 {
		goto aT
	}
aU:
	kh = m.G1
	if kh == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 32
	dr = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(z)))
	dt = *(*int32)(unsafe.Add(a, uint32(z)+8))
	du = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dx = *(*int32)(unsafe.Add(a, uint32(z)+24))
	dy = *(*int32)(unsafe.Add(a, uint32(z)+28))
	dz = *(*int32)(unsafe.Add(a, uint32(z)+4))
	r = ds
	d = dz
	s = dt
	aD = dv
	bC = du
	aE = dw
	bD = dx
	x = dy
	goto u
a:
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = o
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km + 4
	kn = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = n
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq + 32
	m.StepsLeft = b
	return 0
v:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	e = dG
	goto w
x:
	bE = m.G0
	bF = bE - 48
	m.G0 = bF
	aF = bE
	t = bF
	goto y
z:
	bH = 0
	dJ = m.G1
	if dJ == 2 {
		goto aW
	}
	A = r
aX:
	dQ = m.G1
	if dQ == 2 {
		goto aY
	}
	bI = bH
aZ:
	dX = m.G1
	if dX != 0 {
		goto a0
	}
	bJ = base.B2i32(A == 0)
a1:
	dY = m.G1
	if dY == 0 {
		goto a2
	}
a3:
	d0 = m.G1
	bK = 0
	if base.B2i32(d0 == bK)|base.B2i32(bI == bK) != 0 {
		goto a4
	}
	bL = A
a5:
	bM = bL
a6:
	d3 = m.G1
	if d3 == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ee = m.G1
	if ee == 1 {
		g = r
		h = d
		i = s
		j = aD
		k = aF
		l = aE
		n = x
		o = 0
		goto a
	}
	u = bO
	goto A
aW:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	A = dP
	goto aX
a8:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = 0
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	bN = 4
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + bN
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = A
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + bN
	bO = 0
	goto f
aY:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bI = dW
	goto aZ
a0:
	bJ = bH
	goto a1
a2:
	if bJ != 0 {
		goto g
	}
	if A&3 != 0 {
		goto g
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if dZ&31 == 5 {
		bM = A
		goto a6
	}
g:
	goto a3
a4:
	m.StepsLeft = b - 1
	d1 = Fn7702(m, A, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		goto a8
	}
	bL = d1
	goto a5
a7:
	bO = bM
	goto f
B:
	y = base.B2i32(u != 2)
	aG = u
	goto C
D:
	if y != 0 {
		af = aG
		goto R
	}
	eh = *(*int32)(unsafe.Add(a, _consts[70]))
	R = eh
	goto E
F:
	aH = 0
	ej = m.G1
	if ej == 2 {
		goto a9
	}
	aI = r
	T = R
	bP = aH
	bQ = aH
ba:
	es = m.G1
	if es == 2 {
		goto bb
	}
	bR = aH
bc:
	ez = m.G1
	if ez == 0 {
		goto bd
	}
	aK = bP
	aL = bQ
be:
	eB = m.G1
	bT = 0
	if base.B2i32(eB == bT)|base.B2i32(bR == bT) != 0 {
		goto bf
	}
	bV = T
bg:
	eE = m.G1
	if eE == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bX = 1
	eO = m.G1
	if eO == bX {
		g = r
		h = d
		i = s
		j = y
		k = R
		l = u
		n = x
		o = bX
		goto a
	}
	V = bW
	goto G
a9:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 16
	en = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(S)))
	ep = *(*int32)(unsafe.Add(a, uint32(S)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(S)+8))
	er = *(*int32)(unsafe.Add(a, uint32(S)+12))
	aI = eo
	T = ep
	bP = er
	bQ = eq
	goto ba
bi:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = bU
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aI
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aK
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 16
	bW = 0
	goto h
bb:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bR = ey
	goto bc
bd:
	eA = m.G0
	aJ = eA - 16
	m.G0 = aJ
	bS = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bS
	aK = bS
	aL = aJ
	goto be
bf:
	bU = 0
	m.StepsLeft = b - 1
	eC = Fn10928(m, aK, aI, T, bU)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		goto bi
	}
	bV = eC
	goto bg
bh:
	m.G0 = aL + 16
	bW = bV
	goto h
H:
	if V == 0 {
		au = r
		av = d
		aw = s
		ax = y
		ay = V
		az = u
		aA = x
		goto d
	}
	eQ = *(*int32)(unsafe.Add(a, _consts[71]))
	W = eQ
	goto I
J:
	aM = 0
	eS = m.G1
	if eS == 2 {
		goto bj
	}
	aN = r
	Y = W
	bY = aM
	bZ = aM
bk:
	e1 = m.G1
	if e1 == 2 {
		goto bl
	}
	b0 = aM
bm:
	e8 = m.G1
	if e8 == 0 {
		goto bn
	}
	aP = bY
	aQ = bZ
bo:
	fa = m.G1
	b2 = 0
	if base.B2i32(fa == b2)|base.B2i32(b0 == b2) != 0 {
		goto bp
	}
	b4 = Y
bq:
	fd = m.G1
	if fd == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fn = m.G1
	if fn == 1 {
		g = r
		h = d
		i = s
		j = y
		k = W
		l = u
		n = x
		o = 2
		goto a
	}
	aa = b5
	goto K
bj:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 16
	eW = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(X)))
	eY = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	aN = eX
	Y = eY
	bY = e0
	bZ = eZ
	goto bk
bs:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = b3
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aN
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aP
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 16
	b5 = 0
	goto i
bl:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	b0 = e7
	goto bm
bn:
	e9 = m.G0
	aO = e9 - 16
	m.G0 = aO
	b1 = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = b1
	aP = b1
	aQ = aO
	goto bo
bp:
	b3 = 0
	m.StepsLeft = b - 1
	fb = Fn10928(m, aP, aN, Y, b3)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		goto bs
	}
	b4 = fb
	goto bq
br:
	m.G0 = aQ + 16
	b5 = b4
	goto i
L:
	if aa == 0 {
		au = r
		av = d
		aw = s
		ax = y
		ay = aa
		az = u
		aA = x
		goto d
	}
	fp = *(*int32)(unsafe.Add(a, _consts[72]))
	ab = fp
	goto M
N:
	aR = 0
	fr = m.G1
	if fr == 2 {
		goto bt
	}
	ad = r
	aS = ab
	aT = aR
	aU = aR
bu:
	fA = m.G1
	fB = m.G1
	if fB == 2 {
		goto bv
	}
	b6 = aR
bw:
	if base.B2i32(fA == 0)|base.B2i32(b6 == 0) != 0 {
		goto bx
	}
	b8 = ad
by:
	fK = m.G1
	if fK == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fU = m.G1
	if fU == 1 {
		g = r
		h = d
		i = s
		j = y
		k = ab
		l = u
		n = x
		o = 3
		goto a
	}
	ca = b9
	goto O
bt:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 16
	fv = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(ac)))
	fx = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = fw
	aS = fx
	aT = fy
	aU = fz
	goto bu
bA:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = b7
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aU
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 16
	b9 = 0
	goto j
bv:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	b6 = fH
	goto bw
bx:
	b7 = 0
	m.StepsLeft = b - 1
	fI = Fn10930(m, ad, aS, aT, aU, 10, b7)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		goto bA
	}
	b8 = fI
	goto by
bz:
	b9 = b8
	goto j
P:
	cb = ca
	goto Q
S:
	ag = 0
	fX = m.G1
	if fX == 2 {
		goto bB
	}
	aV = ag
	aW = 132
	ah = 27769264
	cc = ag
	cd = ag
bC:
	f7 = m.G1
	if f7 == 2 {
		goto bD
	}
	ce = ag
bE:
	ge = m.G1
	if ge == 0 {
		goto bF
	}
	aY = cc
	aZ = cd
bG:
	gj = m.G1
	cg = 0
	if base.B2i32(gj == cg)|base.B2i32(ce == cg) != 0 {
		goto bH
	}
	ch = ah
bI:
	gm = m.G1
	if gm == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gx = m.G1
	if gx == 1 {
		g = r
		h = d
		i = s
		j = y
		k = af
		l = u
		n = x
		o = 4
		goto a
	}
	I = ci
	goto T
bB:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 20
	f1 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(G)))
	f3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	aV = f2
	aW = f3
	ah = f4
	cc = f6
	cd = f5
	goto bC
bK:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = 0
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aY
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 20
	ci = 0
	goto k
bD:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ce = gd
	goto bE
bF:
	gf = m.G0
	aX = gf - 16
	m.G0 = aX
	m.StepsLeft = b - 1
	cf = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = cf
	gg = *(*int32)(unsafe.Add(a, uint32(cf+28)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg+12)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh+328)))
	aY = gi
	aZ = aX
	goto bG
bH:
	m.StepsLeft = b - 1
	gk = Fn5676(m, aY, aV, aW, ah)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		goto bK
	}
	ch = gk
	goto bI
bJ:
	m.G0 = aZ + 16
	ci = ch
	goto k
U:
	cj = I + 20
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(I+16))))
	ck = gz & 1
	if ck == 0 {
		goto bL
	}
	J = cj
bM:
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = I
	cl = J + 20
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = af
	c = J
	a0 = cl
	f = J + 24
	a1 = ck
	goto V
bL:
	gA = *(*int32)(unsafe.Add(a, uint32(cj)))
	J = gA
	goto bM
W:
	cm = 0
	gC = m.G1
	if gC == 2 {
		goto bN
	}
	ai = f
	a2 = cm
bO:
	gJ = m.G1
	gK = m.G1
	if gK == 2 {
		goto bP
	}
	co = cm
bQ:
	if base.B2i32(gJ == 0)|base.B2i32(co == 0) != 0 {
		goto bR
	}
	cp = ai
bS:
	gT = m.G1
	if gT == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	g3 = m.G1
	if g3 == 1 {
		g = c
		h = d
		i = s
		j = a0
		k = f
		l = u
		n = a1
		o = 5
		goto a
	}
	cs = cr
	goto X
bN:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 8
	gG = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(cn)))
	gI = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	ai = gH
	a2 = gI
	goto bO
bU:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = 0
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = ai
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = a2
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 8
	cr = 0
	goto l
bP:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	co = gQ
	goto bQ
bR:
	m.StepsLeft = b - 1
	gR = Fn9448(m, ai, 27875776, a2)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		goto bU
	}
	cp = gR
	goto bS
bT:
	cr = cp
	goto l
Y:
	ct = c + 124
	g5 = 1
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(g5)
	a3 = ct
	p = c + 48
	goto Z
aa:
	cu = 0
	g7 = m.G1
	if g7 == 2 {
		goto bV
	}
	a4 = p
	a5 = cu
bW:
	he = m.G1
	hf = m.G1
	if hf == 2 {
		goto bX
	}
	cw = cu
bY:
	if base.B2i32(he == 0)|base.B2i32(cw == 0) != 0 {
		goto bZ
	}
m:
	hx = m.G1
	if hx == 1 {
		g = c
		h = d
		i = s
		j = a3
		k = f
		l = u
		n = p
		o = 6
		goto a
	}
	goto ab
bV:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 8
	hb = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(cv)))
	hd = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	a4 = hc
	a5 = hd
	goto bW
b0:
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = 0
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 4
	ht = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = a4
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = a5
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 8
	goto m
bX:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	cw = hl
	goto bY
bZ:
	m.StepsLeft = b - 1
	hm = Fn9448(m, a4, 27761632, a5)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		goto b0
	}
	goto m
ac:
	cy = c + 125
	hz = 1
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(hz)
	cz = cy
	goto ad
ae:
	if s == 0 {
		goto b1
	}
b2:
	aj = c + 72
	goto af
b1:
	hB = base.B2i32(d&-3 == 0)
	if d&-3 == 0 {
		cG = hB
		goto ak
	}
	goto b2
ag:
	cA = 0
	hD = m.G1
	if hD == 2 {
		goto b3
	}
	a6 = aj
	a7 = cA
b4:
	hK = m.G1
	hL = m.G1
	if hL == 2 {
		goto b5
	}
	cC = cA
b6:
	if base.B2i32(hK == 0)|base.B2i32(cC == 0) != 0 {
		goto b7
	}
n:
	h3 = m.G1
	if h3 == 1 {
		g = c
		h = d
		i = s
		j = aj
		k = f
		l = u
		n = p
		o = 7
		goto a
	}
	goto ah
b3:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 8
	hH = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = *(*int32)(unsafe.Add(a, uint32(cB)))
	hJ = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	a6 = hI
	a7 = hJ
	goto b4
b8:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = 0
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 4
	hZ = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = a6
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = a7
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 8
	goto n
b5:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 4
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	cC = hR
	goto b6
b7:
	m.StepsLeft = b - 1
	hS = Fn9448(m, a6, 27761632, a7)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		goto b8
	}
	goto n
ai:
	cE = c + 126
	h5 = 1
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(h5)
	cF = cE
	goto aj
al:
	*(*uint8)(unsafe.Add(a, uint32(c+128))) = uint8(s)
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = a8
	cH = c + 96
	*(*int32)(unsafe.Add(a, uint32(cH))) = a8
	a9 = a8
	ak = cH
	K = base.B2i32(u != 2)
	goto am
an:
	if K != 0 {
		cJ = a9
		goto as
	}
	cI = c + 8
	*(*int32)(unsafe.Add(a, uint32(cI))) = 1024
	ba = cI
	goto ao
ap:
	m.StepsLeft = b - 1
	h9 = Fn5838(m, 1024)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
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
	bb = h9
	goto aq
at:
	cK = c + 8
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = cK
	goto au
av:
	cN = c + 4
	*(*int32)(unsafe.Add(a, uint32(cN))) = L
	v = cN
	goto aw
ax:
	m.StepsLeft = b - 1
	ig = Fn7330(m, c)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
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
	E = ig
	goto ay
az:
	m.StepsLeft = b - 1
	ij = Fn7330(m, c)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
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
	w = ij
	goto aA
aB:
	if E != 4 {
		q = c
		bx = d
		aB = w
		aC = E
		by = f
		bz = v
		bA = p
		goto e
	}
	if 9 <= uint32(w) {
		q = c
		bx = d
		aB = w
		aC = E
		by = f
		bz = v
		bA = p
		goto e
	}
	im = m.G0
	cO = *(*int32)(unsafe.Add(a, _consts[47]))
	if cO != 0 {
		bc = cO
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(im-16)+12)) = cP
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, uint32(cP+28)))
	if cR == cQ {
		bc = cQ
		goto o
	}
	in = *(*int32)(unsafe.Add(a, uint32(cR+12)))
	bc = in
o:
	io = *(*int32)(unsafe.Add(a, uint32(bc+312)))
	al = base.B2i32(io&-3 == 0)
	goto aC
aD:
	if al != 0 {
		bp = w
		Q = al
		goto c
	}
	cS = base.B2i32(w == 8)
	if w == 8 {
		bp = w
		Q = cS
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 4
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = 34359738372
	am = t + 16
	bd = cS
	goto aE
aF:
	an = 0
	ir = m.G1
	if ir == 2 {
		goto b9
	}
	O = 25236063
	F = am
	cT = an
	cU = an
	be = an
ca:
	iB = m.G1
	if iB == 2 {
		goto cb
	}
	ao = an
cc:
	iI = m.G1
	if iI == 0 {
		goto cd
	}
	bf = cT
	B = cU
ce:
	iM = m.G1
	if iM == 0 {
		goto cf
	}
	ap = bf
cg:
	iN = m.G1
	cW = 0
	if base.B2i32(iN == cW)|base.B2i32(ao == cW) != 0 {
		goto ch
	}
	aq = ap
ci:
	iQ = m.G1
	if iQ == 0 {
		goto cj
	}
	ar = be
ck:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(ao == 1) != 0 {
		goto cl
	}
	bg = F
cm:
	iV = m.G1
	if iV == 0 {
		goto cn
	}
	bh = O
	bi = bg
	bj = aq
co:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(ao == 2) != 0 {
		goto cp
	}
p:
	i1 = m.G1
	if i1 == 0 {
		goto cq
	}
q:
	jb = m.G1
	if jb == 1 {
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
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 20
	iv = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(iv)))
	iw = *(*int32)(unsafe.Add(a, uint32(N)))
	ix = *(*int32)(unsafe.Add(a, uint32(N)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(N)+12))
	iz = *(*int32)(unsafe.Add(a, uint32(N)+16))
	iA = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = iw
	F = iA
	cT = ix
	cU = iy
	be = iz
	goto ca
b:
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = bo
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 4
	i7 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bk
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = bn
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 20
	goto q
cb:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 4
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	ao = iH
	goto cc
cd:
	iJ = m.G0
	cV = iJ - 16
	m.G0 = cV
	m.StepsLeft = b - 1
	iK = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	bf = base.B2i32(iL == 2)
	B = cV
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
	iO = Fn11179(m, ap)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		bk = O
		bl = F
		bm = ap
		bn = be
		bo = 0
		goto b
	}
	aq = iO
	goto ci
cj:
	iR = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ar = iR
	goto ck
cl:
	m.StepsLeft = b - 1
	iT = Fn5107(m, 0, aq, ar, O, F)
	a = m.M
	b = m.StepsLeft
	cX = 1
	iU = m.G1
	if iU == cX {
		bk = O
		bl = F
		bm = aq
		bn = ar
		bo = cX
		goto b
	}
	bg = iT
	goto cm
cn:
	iW = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bg
	iX = *(*int32)(unsafe.Add(a, _consts[58]))
	bh = iW
	bi = iX
	bj = B + 12
	goto co
cp:
	cY = 1
	m.StepsLeft = b - 1
	iZ = Fn11034(m, bh, bi, cY, bj)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == cY {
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
	cZ = base.B2i32(d == 2)
	if cZ == 0 {
		goto cr
	}
	c1 = cZ
cs:
	as = c1
	goto aI
cr:
	c0 = c + 96
	*(*int32)(unsafe.Add(a, uint32(c0))) = d
	c1 = c0
	goto cs
aJ:
	m.StepsLeft = b - 1
	je = Fn7330(m, c)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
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
	at = je
	goto aK
aL:
	bq = 0
	m.StepsLeft = b - 1
	jh = Fn7340(m, c, bq, bq, bq, 2, at)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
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
	br = jh
	goto aM
aN:
	jk = *(*int32)(unsafe.Add(a, uint32(c+4)))
	jl = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn5863(m, jk, jl)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 0
	dl = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = dl
	*(*int64)(unsafe.Add(a, uint32(v))) = dl
	c2 = c + 124
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if jm != 1 {
		goto r
	}
	jn = *(*int32)(unsafe.Add(a, uint32(f+20)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 5 <= uint32(bs) {
		goto ct
	}
	c3 = 0
cu:
	m.StepsLeft = b - 1
	Fn5863(m, jn, int32(int64(c3)+int64(int32(12)<<(uint(bs)%32))))
	a = m.M
	b = m.StepsLeft
	c4 = 0
	*(*uint8)(unsafe.Add(a, uint32(c2))) = uint8(c4)
	jp = *(*int32)(unsafe.Add(a, uint32(p+20)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if 5 <= uint32(bt) {
		goto cv
	}
	c5 = c4
cw:
	m.StepsLeft = b - 1
	Fn5863(m, jp, int32(int64(c5)+int64(int32(12)<<(uint(bt)%32))))
	a = m.M
	b = m.StepsLeft
	jr = 0
	*(*uint8)(unsafe.Add(a, uint32(c+125))) = uint8(jr)
	c6 = c + 126
	js = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if js == 1 {
		goto cx
	}
cy:
	c8 = c + 127
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if jw != 1 {
		goto r
	}
	jx = *(*int32)(unsafe.Add(a, uint32(c+120)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c+100))))
	if 5 <= uint32(bv) {
		goto cz
	}
	c9 = 0
cA:
	m.StepsLeft = b - 1
	Fn5863(m, jx, int32(int64(c9)+int64(int32(12)<<(uint(bv)%32))))
	a = m.M
	b = m.StepsLeft
	jz = 0
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(jz)
r:
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = t + 44
	m.G0 = t + 48
	m.StepsLeft = b
	return br
ct:
	jo = *(*int32)(unsafe.Add(a, uint32(bs<<3)+uint32(_consts[73])))
	c3 = jo << 2
	goto cu
cv:
	jq = *(*int32)(unsafe.Add(a, uint32(bt<<3)+uint32(_consts[73])))
	c5 = jq << 2
	goto cw
cx:
	jt = *(*int32)(unsafe.Add(a, uint32(c+92)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c+72))))
	if 5 <= uint32(bu) {
		goto cB
	}
	c7 = 0
cC:
	m.StepsLeft = b - 1
	Fn5863(m, jt, int32(int64(c7)+int64(int32(12)<<(uint(bu)%32))))
	a = m.M
	b = m.StepsLeft
	jv = 0
	*(*uint8)(unsafe.Add(a, uint32(c6))) = uint8(jv)
	goto cy
cB:
	ju = *(*int32)(unsafe.Add(a, uint32(bu<<3)+uint32(_consts[73])))
	c7 = ju << 2
	goto cC
cz:
	jy = *(*int32)(unsafe.Add(a, uint32(bv<<3)+uint32(_consts[73])))
	c9 = jy << 2
	goto cA
aO:
	da = 0
	jB = m.G1
	if jB == 2 {
		goto cD
	}
	db = da
cE:
	jI = m.G1
	if jI == 2 {
		goto cF
	}
	dc = da
cG:
	jP = m.G1
	if jP == 0 {
		goto cH
	}
	bw = db
cI:
	jR = m.G1
	dd = 0
	if base.B2i32(jR == dd)|base.B2i32(dc == dd) != 0 {
		goto cJ
	}
cK:
	jT = m.G1
	if jT == 0 {
		goto cL
	}
cM:
	j4 = m.G1
	if j4 == 1 {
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
cD:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 4
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	db = jH
	goto cE
cN:
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = de
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	df = 4
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + df
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = bw
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 + df
	goto cM
cF:
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL - 4
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	dc = jO
	goto cG
cH:
	jQ = *(*int32)(unsafe.Add(a, _consts[39]))
	bw = jQ
	goto cI
cJ:
	de = 0
	m.StepsLeft = b - 1
	Fn5099(m, bw, 25293539, de)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		goto cN
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	dg = q + 4
	j7 = *(*int32)(unsafe.Add(a, uint32(dg)))
	j8 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	m.StepsLeft = b - 1
	Fn5863(m, j7, j8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q+20))) = 0
	dm = 0
	*(*int64)(unsafe.Add(a, uint32(q+12))) = dm
	*(*int64)(unsafe.Add(a, uint32(dg))) = dm
	dh = q + 124
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if j9 != 1 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn9460(m, q+24)
	a = m.M
	b = m.StepsLeft
	di = 0
	*(*uint8)(unsafe.Add(a, uint32(dh))) = uint8(di)
	m.StepsLeft = b - 1
	Fn9460(m, q+48)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(q+125))) = uint8(di)
	dj = q + 126
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if ka == 1 {
		goto cO
	}
cP:
	dk = q + 127
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if kc != 1 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn9460(m, q+100)
	a = m.M
	b = m.StepsLeft
	kd = 0
	*(*uint8)(unsafe.Add(a, uint32(dk))) = uint8(kd)
s:
	*(*int64)(unsafe.Add(a, uint32(t))) = 34359738372
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aB
	ke = *(*int32)(unsafe.Add(a, _consts[39]))
	bB = ke
	goto aS
cO:
	m.StepsLeft = b - 1
	Fn9460(m, q+72)
	a = m.M
	b = m.StepsLeft
	kb = 0
	*(*uint8)(unsafe.Add(a, uint32(dj))) = uint8(kb)
	goto cP
aT:
	m.StepsLeft = b - 1
	Fn5099(m, bB, 25235970, t)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		g = bB
		h = bx
		i = aB
		j = aC
		k = by
		l = bz
		n = bA
		o = 15
		goto a
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, eH, eI, eJ, eK, eL, y, eM, eN, eO, eP, eQ, eR, eS, eT, eU int32
	var eV, eW, eX, eY, I, J, P, ad, cr, ae, cs, af, ag, ah, a1, ai int32
	var aj, eZ, e0, e1, e2, e3, e4, e5, h, e6, e7, ct, ak, z, e8, e9 int32
	var fa, al, e, fb, cu, fc, fd, a2, fe, cv, i, d, a3, K, a4, cw int32
	var Q, R, G, ff, a5, cx, fg, am, g, c, f, fh, fi, a6, fj, fk int32
	var an, S, T, fl, fm, fn, fo, fp, fq, a7, fr, fs, ft, ao, a8, a9 int32
	var fu, fv, fw, fx, fy, fz, fA, fB, cy, fC, fD, cz, fE, fF, fG, fH int32
	var fI, fJ, fK, ba, fL, fM, fN, cA, cB, fO, bb, fP, ap, fQ, fR, cC int32
	var fS, cD, fT, cE, A, v, w, x, fU, fV, bc, fW, fX, fY, fZ, f0 int32
	var bd, f1, f2, f3, L, cF, cG, f4, f5, f6, f7, f8, f9, ga, be, gb int32
	var gc, gd, aq, bf, ge, cH, cI, gf, gg, U, gh, gi, gj, cJ, cK, gk int32
	var gl, cL, gm, cM, cN, gn, cO, cP, gp, gq, gr, gs, gt, gu, bg, gv int32
	var gw, gx, cQ, gy, bh, gz, bi, gA, gB, gC, gD, gE, gF, cR, gG, ar int32
	var gH, gI, gJ, gK, gL, gM, gN, cS, gO, gP, cT, bj, gQ, cU, gR, gS int32
	var cV, gT, gU, gV, gW, gX, gY, gZ, cW, g0, g1, g2, cX, g3, bk, g4 int32
	var bl, g5, as, g6, g7, g8, g9, ha, at, hb, hc, hd, he, H, cY, cZ int32
	var c0, hf, hg, hh, hi, hj, hk, hl, bm, hm, hn, ho, hp, au, bn, bo int32
	var hq, c1, hr, hs, V, ht, hu, hv, c2, c3, hw, hx, c4, hy, c5, c6 int32
	var hz, c7, c8, hA, hB, hC, hD, hE, hF, av, hG, hH, hI, c9, hJ, bp int32
	var hK, bq, hL, hM, hN, br, hO, bs, hP, bt, hQ, hR, hS, hT, hU, bu int32
	var hV, hW, hX, bv, da, db, hY, hZ, h0, h1, h2, h3, h4, dc, h5, bw int32
	var h6, h7, h8, aw, bx, by, h9, dd, ia, ib, ax, ic, id, ie, ig, ih int32
	var ii, ij, ik, bz, il, im, in, bA, io, bB, ip, bC, iq, ay, ir, is int32
	var it, iu, iv, az, iw, ix, iy, iz, W, de, df, dg, iA, iB, iC, iD int32
	var iE, iF, iG, bD, iH, bE, iI, iJ, iK, aA, bF, bG, iL, dh, iM, iN int32
	var bH, iO, iP, aB, iQ, di, iR, dj, iS, dk, iT, dl, dm, dn, iU, iV int32
	var iW, iX, iY, iZ, aC, i0, i1, i2, do, i3, bI, i4, bJ, i5, i6, i7 int32
	var i8, i9, ja, jb, jc, bK, jd, je, jf, jg, jh, ji, jj, dp, jk, bL int32
	var dq, aD, jl, dr, jm, jn, ds, jo, jp, jq, jr, js, jt, dt, ju, jv int32
	var jw, jx, jy, bM, jz, bN, jA, bO, jB, jC, jD, jE, jF, jG, jH, jI int32
	var bP, jJ, jK, jL, jM, jN, jO, jP, du, jQ, jR, aE, jS, dv, jT, jU int32
	var dw, jV, jW, jX, jY, jZ, j0, dx, j1, j2, j3, j4, j5, dy, j6, bQ int32
	var j7, bR, j8, bS, j9, ka, kb, kc, kd, bT, ke, kf, kg, bU, dz, dA int32
	var kh, ki, kj, kk, kl, km, kn, bV, ko, bW, kp, kq, kr, aF, aG, bX int32
	var ks, dB, kt, ku, X, kv, kw, kx, dC, dD, ky, kz, dE, kA, kB, dF int32
	var dG, kC, kD, kE, kF, kG, kH, bY, kI, kJ, kK, dH, kL, bZ, kM, N int32
	var kN, b0, kO, kP, kQ, kR, kS, dI, kT, kU, dJ, dK, kV, kW, kX, kY int32
	var kZ, k0, k1, dL, k2, k3, dM, k4, aH, Y, k5, k6, dN, k7, k8, k9 int32
	var la, lb, lc, ld, le, lf, dO, lg, lh, li, dP, lj, aI, lk, ll, lm int32
	var ln, lo, lp, lq, dQ, lr, ls, b1, aJ, lt, lu, lv, lw, lx, ly, lz int32
	var dR, lA, lB, dS, lC, dT, lD, lE, lF, lG, lH, lI, lJ, lK, dU, lL int32
	var lM, lN, lO, lP, b2, b3, lQ, b4, lR, lS, lT, lU, lV, b5, lW, lX int32
	var lY, b6, dV, dW, lZ, l3, l4, l5, l6, l7, l8, b7, l9, b8, ma, mb int32
	var mc, aK, aL, b9, md, dX, me, mf, Z, mg, mh, mi, dY, dZ, mj, mk int32
	var d0, ml, mm, d1, d2, mn, mo, mp, mq, mr, ms, ca, mt, mu, mv, d3 int32
	var mw, d4, F, D, mx, my, aM, mz, cb, mA, mB, mC, mD, mE, aa, mF int32
	var mG, mH, mI, mJ, aN, aO, aP, ab, d5, mK, mL, mM, mN, mO, mP, mQ int32
	var cc, mR, mS, d6, mT, mU, O, d7, mV, mW, d8, d9, mX, mY, cd, mZ int32
	var m0, m1, ce, cf, cg, m2, ch, m3, m4, m5, ea, eb, ec, ed, ee, m6 int32
	var m7, m8, m9, na, nb, ac, nc, nd, ne, nf, ci, ef, eg, cj, ck, cl int32
	var ng, nh, ni, aQ, aR, nj, nk, nl, eh, aS, aT, aU, aV, aW, aX, aY int32
	var nm, ei, cm, ej, ek, el, em, en, eo, ep, nn, cn, co, no, cp, np int32
	var eq, er, aZ, es, et, eu, ev, ew, ex, ey, ez, eA, nq, nr, a0, ns int32
	var nt, nu, B, nv, eB, eC, nw, nx, j, k, l, n, o, p, q, r int32
	var s, t, u, ny, nz, nA, nB, nC, nD, C, nE, nF, nG int32
	var nH, eD, eE, eF, cq float64
	var eG, nI, nJ int64
	_, _, _ = kz, mk, m3
	E = 0
	eH = m.G1
	if eH == 2 {
		goto w
	}
	I = l0
	J = l1
	P = l2
	ad = E
	cr = E
	ae = E
	cs = E
	af = E
	ag = E
	ah = E
	a1 = E
	ai = E
	aj = E
x:
	eZ = m.G1
	if eZ == 2 {
		goto y
	}
	h = E
z:
	e6 = m.G1
	if e6 == 0 {
		goto A
	}
	ak = cr
	z = cs
B:
	e8 = m.G1
	if e8 == 0 {
		goto C
	}
	al = ak
	e = a1
D:
	fb = m.G1
	cu = 0
	if base.B2i32(fb == cu)|base.B2i32(h == cu) != 0 {
		goto E
	}
	a2 = al
F:
	fe = m.G1
	if fe == 0 {
		goto G
	}
	cv = a2
	i = ai
H:
	d = I
	a3 = ad
	K = cv
	a4 = ae
	cw = af
	Q = ag
	R = ah
	G = aj
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = m.G1
	if ff == 0 {
		goto J
	}
	am = a3
	g = K
	c = a4
	f = cw
K:
	fh = m.G1
	if fh == 0 {
		goto L
	}
	an = am
	S = Q
	T = R
M:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(h == 1) != 0 {
		goto N
	}
	bb = an
O:
	fP = m.G1
	if fP != 0 {
		goto P
	}
	ap = base.B2i32(bb == 0)
Q:
	fQ = m.G1
	if fQ == 0 {
		goto R
	}
	A = ap
	v = S
	w = T
	x = G
S:
	fU = m.G1
	if fU == 0 {
		goto T
	}
U:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(h == 2) != 0 {
		goto V
	}
	bh = A
W:
	gz = m.G1
	if gz == 0 {
		F = d
		D = bh
		goto b
	}
	bi = bh
X:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(h == 3) != 0 {
		goto Y
	}
	bk = bi
Z:
	g4 = m.G1
	if g4 == 0 {
		F = d
		D = bk
		goto b
	}
	bl = bk
aa:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(h == 4) != 0 {
		goto ab
	}
	bp = bl
ac:
	hK = m.G1
	if hK == 0 {
		F = d
		D = bp
		goto b
	}
	bq = bp
ad:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(h == 5) != 0 {
		goto ae
	}
	br = bq
af:
	hO = m.G1
	if hO == 0 {
		F = d
		D = br
		goto b
	}
	bs = br
ag:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(h == 6) != 0 {
		goto ah
	}
	bB = bs
ai:
	ip = m.G1
	if ip == 0 {
		F = d
		D = bB
		goto b
	}
	bC = bB
aj:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(h == 7) != 0 {
		goto ak
	}
	bI = bC
al:
	i4 = m.G1
	if i4 == 0 {
		F = d
		D = bI
		goto b
	}
	bJ = bI
am:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(h == 8) != 0 {
		goto an
	}
	bN = bJ
ao:
	jA = m.G1
	if jA == 0 {
		F = d
		D = bN
		goto b
	}
	bO = bN
ap:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(h == 9) != 0 {
		goto aq
	}
	bQ = bO
ar:
	j7 = m.G1
	if j7 == 0 {
		F = d
		D = bQ
		goto b
	}
	bR = bQ
as:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(h == 10) != 0 {
		goto at
	}
	bZ = bR
au:
	kM = m.G1
	if kM == 0 {
		F = d
		D = bZ
		goto b
	}
	N = bZ
av:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(h == 11) != 0 {
		goto aw
	}
	aI = d
ax:
	lk = m.G1
	if lk == 0 {
		goto ay
	}
az:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(h == 12) != 0 {
		goto aA
	}
aB:
	lP = m.G1
	if lP == 0 {
		goto aC
	}
	b2 = aI
	b3 = N
aD:
	lQ = m.G1
	if base.B2i32(lQ == 0)|base.B2i32(h == 13) != 0 {
		goto aE
	}
	d4 = b3
aF:
	F = b2
	D = d4
b:
	mx = m.G1
	if mx == 0 {
		goto aG
	}
	aM = c
aH:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(h == 14) != 0 {
		goto aI
	}
aJ:
	ci = F
	ef = D
	eg = aM
	cj = v
	ck = w
	cl = x
aK:
	ng = m.G1
	if ng == 0 {
		goto aL
	}
	aQ = ef
	aR = eg
aM:
	nj = m.G1
	if base.B2i32(nj == 0)|base.B2i32(h == 15) != 0 {
		goto aN
	}
	eh = f
aO:
	aS = ci
	aT = aQ
	aU = aR
	aV = eh
	aW = cj
	aX = ck
	aY = cl
e:
	nm = m.G1
	if g != 0 {
		goto aP
	}
	ei = 1
aQ:
	if ei == 0 {
		d = aS
		a3 = aT
		K = g
		a4 = aU
		cw = aV
		Q = aW
		R = aX
		G = aY
		goto I
	}
	cm = aS
	ej = aT
	ek = g
	el = aU
	em = aV
	en = aW
	eo = aX
	ep = aY
aR:
	nn = m.G1
	if nn == 0 {
		goto aS
	}
	er = ek
aT:
	aZ = cm
	es = ej
	et = er
	eu = el
	ev = em
	ew = en
	ex = eo
	ey = e
	ez = i
	eA = ep
aU:
	nq = m.G1
	if nq == 0 {
		goto aV
	}
	a0 = et
aW:
	ns = m.G1
	if base.B2i32(ns == 0)|base.B2i32(h == 16) != 0 {
		goto aX
	}
	B = a0
aY:
	nv = m.G1
	if nv == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 52
	eL = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(y)))
	eN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(y)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(y)+20))
	eR = *(*int32)(unsafe.Add(a, uint32(y)+24))
	eS = *(*int32)(unsafe.Add(a, uint32(y)+28))
	eT = *(*int32)(unsafe.Add(a, uint32(y)+32))
	eU = *(*int32)(unsafe.Add(a, uint32(y)+36))
	eV = *(*int32)(unsafe.Add(a, uint32(y)+40))
	eW = *(*int32)(unsafe.Add(a, uint32(y)+44))
	eX = *(*int32)(unsafe.Add(a, uint32(y)+48))
	eY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	I = eM
	J = eY
	P = eN
	ad = eP
	cr = eO
	ae = eQ
	cs = eR
	af = eS
	ag = eT
	ah = eU
	a1 = eV
	ai = eW
	aj = eX
	goto x
a:
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = u
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC + 4
	nD = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(C))) = j
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = J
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
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG + 52
	m.StepsLeft = b
	return 0
y:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	h = e5
	goto z
A:
	e7 = m.G0
	ct = e7 - 32
	m.G0 = ct
	ak = base.B2i32(J == 0)
	z = ct
	goto B
C:
	if ak != 0 {
		aZ = I
		es = ad
		et = ak
		eu = ae
		ev = af
		ew = ag
		ex = ah
		ey = a1
		ez = ai
		eA = aj
		goto aU
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(J+28)))
	fa = base.I32_div_s(e9, int32(2))
	al = fa
	e = I + 212
	goto D
E:
	m.StepsLeft = b - 1
	fc = Fn9450(m, 27866396, al)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		j = I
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
	a2 = fc
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	cv = J
	i = I + 148
	goto H
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(K+32)))
	if a5 == 0 {
		cm = d
		ej = a3
		ek = a5
		el = a4
		em = K
		en = Q
		eo = R
		ep = G
		goto aR
	}
	cx = *(*int32)(unsafe.Add(a, uint32(K+24)))
	fg = *(*int32)(unsafe.Add(a, uint32(a5+32)))
	am = base.B2i32(cx == 0)
	g = fg
	c = cx
	f = K
	goto K
L:
	if am != 0 {
		aS = d
		aT = am
		aU = c
		aV = f
		aW = Q
		aX = R
		aY = G
		goto e
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c)))
	switch int32(uint32(fi)>>8)&127 - 59 {
	case 0, 1, 2, 3, 4, 9, 42, 50, 51, 52:
		a6 = 1
		goto a0
	default:
	}
	a6 = 0
a0:
	fj = base.B2i32(a6 == 0)
	if a6 == 0 {
		aS = d
		aT = fj
		aU = c
		aV = f
		aW = Q
		aX = R
		aY = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = c
	fk = *(*int32)(unsafe.Add(a, uint32(e)))
	an = fk
	S = z + 28
	T = z + 24
	goto M
N:
	fm = m.G1
	if fm == 2 {
		goto a1
	}
	ao = an
	a8 = S
	a9 = T
a2:
	fu = m.G1
	fv = m.G1
	if fv == 2 {
		goto a3
	}
	cy = 0
a4:
	if base.B2i32(fu == 0)|base.B2i32(cy == 0) != 0 {
		goto a5
	}
	cz = ao
a6:
	fE = m.G1
	if fE == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cB = 1
	fO = m.G1
	if fO == cB {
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
		u = cB
		goto a
	}
	bb = cA
	goto O
a1:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 12
	fq = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(a7)))
	fs = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	ao = fr
	a8 = fs
	a9 = ft
	goto a2
a8:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = 0
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = ao
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = a9
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 12
	cA = 0
	goto f
a3:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	cy = fB
	goto a4
a5:
	m.StepsLeft = b - 1
	fC = Fn9478(m, ao, a8, a9)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		goto a8
	}
	cz = fC
	goto a6
a7:
	cA = cz
	goto f
P:
	ap = bb
	goto Q
R:
	if ap != 0 {
		ci = d
		ef = ap
		eg = c
		cj = S
		ck = T
		cl = G
		goto aK
	}
	fR = *(*int32)(unsafe.Add(a, uint32(c)))
	cC = int32(uint32(fR)>>8) & 127
	fS = *(*int32)(unsafe.Add(a, uint32(i)))
	cD = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if cD != 0 {
		goto a9
	}
	cE = -1
ba:
	A = cC
	v = cE
	w = fS
	x = cC - 59
	goto S
a9:
	fT = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = fT >> 15
	goto ba
T:
	switch x {
	case 0:
	case 1:
		bi = A
		goto X
	case 2:
		bl = A
		goto aa
	case 3:
		bq = A
		goto ad
	case 4:
		b2 = d
		b3 = A
		goto aD
	default:
		N = A
		goto av
	case 9:
		bC = A
		goto aj
	case 42:
		bs = A
		goto ag
	case 50:
		bJ = A
		goto am
	case 51:
		bR = A
		goto as
	case 52:
		bO = A
		goto ap
	}
	goto U
V:
	bc = 0
	fW = m.G1
	if fW == 2 {
		goto bb
	}
	L = c
	cF = bc
	cG = bc
bc:
	f4 = m.G1
	if f4 == 2 {
		goto bd
	}
	be = bc
be:
	gb = m.G1
	if gb == 0 {
		goto bf
	}
	aq = cF
	bf = cG
bg:
	ge = m.G1
	cH = 0
	if base.B2i32(ge == cH)|base.B2i32(be == cH) != 0 {
		goto bh
	}
	U = aq
bi:
	gh = m.G1
	gi = m.G1
	if gi != 0 {
		goto bj
	}
	gj = *(*int32)(unsafe.Add(a, uint32(L+28)))
	cJ = base.B2i32(gj == 0)
bk:
	if cJ != 0 {
		goto bl
	}
	cK = 1
bm:
	if cK != 0 {
		goto bn
	}
	cN = U
bo:
	gn = m.G1
	if gn == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gy = m.G1
	if gy == 1 {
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
	bh = cQ
	goto W
bb:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 12
	f0 = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(f0)))
	f1 = *(*int32)(unsafe.Add(a, uint32(bd)))
	f2 = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	L = f1
	cF = f3
	cG = f2
	goto bc
h:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = cP
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = L
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = bf
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 12
	cQ = 0
	goto g
bd:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	be = ga
	goto be
bf:
	gc = *(*int32)(unsafe.Add(a, uint32(L+32)))
	gd = *(*int32)(unsafe.Add(a, uint32(L+24)))
	aq = gd
	bf = gc
	goto bg
bh:
	cI = 0
	m.StepsLeft = b - 1
	gf = Fn4269(m, aq, bf, cI)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		cO = aq
		cP = cI
		goto h
	}
	U = gf
	goto bi
bj:
	cJ = L
	goto bk
bl:
	cK = gh
	goto bm
bn:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(be == 1) != 0 {
		goto bq
	}
	cM = U
br:
	cN = cM
	goto bo
bq:
	m.StepsLeft = b - 1
	gl = Fn9191(m, U)
	a = m.M
	b = m.StepsLeft
	cL = 1
	gm = m.G1
	if gm == cL {
		cO = U
		cP = cL
		goto h
	}
	cM = gl
	goto br
bp:
	cQ = cN
	goto g
Y:
	gB = m.G1
	if gB == 2 {
		goto bs
	}
	ar = c
	eD = float64(0)
bt:
	gH = m.G1
	if gH == 2 {
		goto bu
	}
	cS = 0
bv:
	gO = m.G1
	if gO == 0 {
		goto bw
	}
	bj = ar
	cq = eD
bx:
	gQ = m.G1
	cU = 0
	if base.B2i32(gQ == cU)|base.B2i32(cS == cU) != 0 {
		goto by
	}
	cV = bj
bz:
	gT = m.G1
	if gT == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	g3 = m.G1
	if g3 == 1 {
		j = d
		k = bi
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
	bk = cX
	goto Z
bs:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 12
	gF = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(cR)))
	nH = *(*float64)(unsafe.Add(a, uint32(cR)+4))
	ar = gG
	eD = nH
	goto bt
bB:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = 0
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = bj
	*(*float64)(unsafe.Add(a, uint32(cW)+4)) = cq
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 12
	cX = 0
	goto i
bu:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	cS = gN
	goto bv
bw:
	gP = *(*int32)(unsafe.Add(a, uint32(ar+24)))
	m.StepsLeft = b - 1
	eE = Fn10618(m, gP, 0)
	a = m.M
	b = m.StepsLeft
	cT = *(*int32)(unsafe.Add(a, uint32(ar+28)))
	if cT != 0 {
		goto bC
	}
	eF = eE
bD:
	bj = cT
	cq = eF
	goto bx
bC:
	eF = base.F64_neg(eE)
	goto bD
by:
	m.StepsLeft = b - 1
	gR = Fn7468(m, cq)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		goto bB
	}
	cV = gR
	goto bz
bA:
	cX = cV
	goto i
ab:
	as = 0
	g6 = m.G1
	if g6 == 2 {
		goto bE
	}
	H = c
	cY = as
	cZ = as
	c0 = as
bF:
	hf = m.G1
	if hf == 2 {
		goto bG
	}
	bm = as
bH:
	hm = m.G1
	if hm == 0 {
		goto bI
	}
	au = cY
	bn = cZ
	bo = c0
bJ:
	hq = m.G1
	c1 = 0
	if base.B2i32(hq == c1)|base.B2i32(bm == c1) != 0 {
		goto bK
	}
	V = au
bL:
	ht = m.G1
	hu = m.G1
	if hu != 0 {
		goto bM
	}
	hv = *(*int32)(unsafe.Add(a, uint32(H+28)))
	c2 = base.B2i32(hv == 0)
bN:
	if c2 != 0 {
		goto bO
	}
	c3 = 1
bP:
	if c3 != 0 {
		goto bQ
	}
	c6 = V
bR:
	hz = m.G1
	if hz == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hJ = m.G1
	if hJ == 1 {
		j = d
		k = bl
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
	bp = c9
	goto ac
bE:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 16
	ha = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(ha)))
	hb = *(*int32)(unsafe.Add(a, uint32(at)))
	hc = *(*int32)(unsafe.Add(a, uint32(at)+8))
	hd = *(*int32)(unsafe.Add(a, uint32(at)+12))
	he = *(*int32)(unsafe.Add(a, uint32(at)+4))
	H = hb
	cY = he
	cZ = hc
	c0 = hd
	goto bF
k:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = c8
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(av))) = H
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bo
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 16
	c9 = 0
	goto j
bG:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	bm = hl
	goto bH
bI:
	hn = *(*int32)(unsafe.Add(a, uint32(H+32)))
	ho = *(*int32)(unsafe.Add(a, uint32(H+36)))
	hp = *(*int32)(unsafe.Add(a, uint32(H+24)))
	au = hp
	bn = hn
	bo = ho
	goto bJ
bK:
	m.StepsLeft = b - 1
	hr = Fn9194(m, au, bn, bo)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		c7 = au
		c8 = 0
		goto k
	}
	V = hr
	goto bL
bM:
	c2 = H
	goto bN
bO:
	c3 = ht
	goto bP
bQ:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(bm == 1) != 0 {
		goto bT
	}
	c5 = V
bU:
	c6 = c5
	goto bR
bT:
	m.StepsLeft = b - 1
	hx = Fn9191(m, V)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	hy = m.G1
	if hy == c4 {
		c7 = V
		c8 = c4
		goto k
	}
	c5 = hx
	goto bU
bS:
	c9 = c6
	goto j
ae:
	m.StepsLeft = b - 1
	hM = Fn9195(m, c)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		j = d
		k = bq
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
	br = hM
	goto af
ah:
	bt = 0
	hQ = m.G1
	if hQ == 2 {
		goto bV
	}
	bv = c
	da = bt
	db = bt
bW:
	hY = m.G1
	if hY == 2 {
		goto bX
	}
	dc = bt
bY:
	h5 = m.G1
	if h5 == 0 {
		goto bZ
	}
	aw = bv
	bx = da
	by = db
b0:
	h9 = m.G1
	dd = 0
	if base.B2i32(h9 == dd)|base.B2i32(dc == dd) != 0 {
		goto b1
	}
	ax = aw
b2:
	ic = m.G1
	if ic == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	io = m.G1
	if io == 1 {
		j = d
		k = bs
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
	bB = bA
	goto ai
bV:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 12
	hU = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, uint32(bu)))
	hW = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	bv = hV
	da = hX
	db = hW
	goto bW
b4:
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = 0
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + 4
	ik = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = aw
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = bx
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 12
	bA = 0
	goto c
bX:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 4
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	dc = h4
	goto bY
bZ:
	bw = *(*int32)(unsafe.Add(a, uint32(bv+24)))
	h6 = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	h7 = *(*int32)(unsafe.Add(a, uint32(bw+8)))
	h8 = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	aw = h8
	bx = h7
	by = h6
	goto b0
b1:
	m.StepsLeft = b - 1
	ia = Fn10025(m, by, bx, aw)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		goto b4
	}
	ax = ia
	goto b2
b3:
	if ax&1 == 0 {
		m.StepsLeft = b - 1
		id = Fn10035(m, ax)
		a = m.M
		b = m.StepsLeft
		bA = id
		goto c
	}
	bA = ax<<8 | 14
	goto c
ak:
	ay = 0
	ir = m.G1
	if ir == 2 {
		goto b5
	}
	W = c
	de = ay
	df = ay
	dg = ay
b6:
	iA = m.G1
	if iA == 2 {
		goto b7
	}
	bD = ay
b8:
	iH = m.G1
	if iH == 0 {
		goto b9
	}
	aA = de
	bF = df
	bG = dg
ca:
	iL = m.G1
	dh = 0
	if base.B2i32(iL == dh)|base.B2i32(bD == dh) != 0 {
		goto cb
	}
	bH = aA
cc:
	iO = m.G1
	if iO == 0 {
		goto cd
	}
	aB = W
ce:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(bD == 1) != 0 {
		goto cf
	}
	dk = aB
cg:
	iT = m.G1
	if iT == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	i3 = m.G1
	if i3 == 1 {
		j = d
		k = bC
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
	bI = do
	goto al
b5:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 16
	iv = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(iv)))
	iw = *(*int32)(unsafe.Add(a, uint32(az)))
	ix = *(*int32)(unsafe.Add(a, uint32(az)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(az)+12))
	iz = *(*int32)(unsafe.Add(a, uint32(az)+4))
	W = iw
	de = iz
	df = ix
	dg = iy
	goto b6
m:
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = dn
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 4
	iZ = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = dl
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = dm
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bG
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 16
	do = 0
	goto l
b7:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 4
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	bD = iG
	goto b8
b9:
	bE = *(*int32)(unsafe.Add(a, uint32(W+24)))
	iI = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	iJ = *(*int32)(unsafe.Add(a, uint32(bE+8)))
	iK = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	aA = iK
	bF = iI
	bG = iJ
	goto ca
cb:
	m.StepsLeft = b - 1
	iM = Fn9579(m, bF, bG, aA)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		dl = W
		dm = aA
		dn = 0
		goto m
	}
	bH = iM
	goto cc
cd:
	iP = *(*int32)(unsafe.Add(a, uint32(W+28)))
	aB = iP
	goto ce
cf:
	di = 0
	m.StepsLeft = b - 1
	iR = Fn8847(m, bH, aB, di, di)
	a = m.M
	b = m.StepsLeft
	dj = 1
	iS = m.G1
	if iS == dj {
		dl = aB
		dm = bH
		dn = dj
		goto m
	}
	dk = iR
	goto cg
ch:
	do = dk
	goto l
an:
	i6 = m.G1
	if i6 == 2 {
		goto ci
	}
	bK = c
cj:
	jd = m.G1
	if jd == 2 {
		goto ck
	}
	dp = 0
cl:
	jk = m.G1
	if jk == 0 {
		goto cm
	}
	aD = bK
cn:
	jl = m.G1
	dr = 0
	if base.B2i32(jl == dr)|base.B2i32(dp == dr) != 0 {
		goto co
	}
	ds = aD
cp:
	jo = m.G1
	if jo == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	jz = m.G1
	if jz == 1 {
		j = d
		k = bJ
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
	bN = bM
	goto ao
ci:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 4
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	bK = jc
	goto cj
cr:
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = 0
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	dt = 4
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + dt
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = aD
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy + dt
	bM = 0
	goto d
ck:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 4
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	dp = jj
	goto cl
cm:
	bL = *(*int32)(unsafe.Add(a, uint32(bK+4)))
	if !(0 <= bL+1073741824) {
		aD = bL
		goto cn
	}
	dq = 1
	bM = bL<<(uint(dq)%32) | dq
	goto d
co:
	m.StepsLeft = b - 1
	jm = Fn4257(m, aD)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		goto cr
	}
	ds = jm
	goto cp
cq:
	bM = ds
	goto d
aq:
	jC = m.G1
	if jC == 2 {
		goto cs
	}
	bP = c
ct:
	jJ = m.G1
	if jJ == 2 {
		goto cu
	}
	du = 0
cv:
	jQ = m.G1
	if jQ == 0 {
		goto cw
	}
	aE = bP
cx:
	jS = m.G1
	dv = 0
	if base.B2i32(jS == dv)|base.B2i32(du == dv) != 0 {
		goto cy
	}
	dw = aE
cz:
	jV = m.G1
	if jV == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	j6 = m.G1
	if j6 == 1 {
		j = d
		k = bO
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
	bQ = dy
	goto ar
cs:
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF - 4
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	bP = jI
	goto ct
cB:
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = 0
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	dx = 4
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + dx
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = aE
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + dx
	dy = 0
	goto n
cu:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 4
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	du = jP
	goto cv
cw:
	jR = *(*int32)(unsafe.Add(a, uint32(bP+24)))
	aE = jR
	goto cx
cy:
	m.StepsLeft = b - 1
	jT = Fn4618(m, aE)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		goto cB
	}
	dw = jT
	goto cz
cA:
	dy = dw
	goto n
at:
	bS = 0
	j9 = m.G1
	if j9 == 2 {
		goto cC
	}
	bU = c
	dz = bS
	dA = bS
cD:
	kh = m.G1
	if kh == 2 {
		goto cE
	}
	bV = bS
cF:
	ko = m.G1
	if ko == 0 {
		goto cG
	}
	aF = bU
	aG = dz
	bX = dA
cH:
	ks = m.G1
	dB = 0
	if base.B2i32(ks == dB)|base.B2i32(bV == dB) != 0 {
		goto cI
	}
	X = aF
cJ:
	kv = m.G1
	kw = m.G1
	if kw != 0 {
		goto cK
	}
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(X)+2)))
	dC = kx & 48
cL:
	if dC != 0 {
		goto cM
	}
	dD = 1
cN:
	if dD != 0 {
		goto cO
	}
cP:
	kB = m.G1
	if kB == 0 {
		goto cQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	kL = m.G1
	if kL == 1 {
		j = d
		k = bR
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
	bZ = dH
	goto au
cC:
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc - 12
	kd = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(kd)))
	ke = *(*int32)(unsafe.Add(a, uint32(bT)))
	kf = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	kg = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	bU = ke
	dz = kg
	dA = kf
	goto cD
p:
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = dG
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 4
	kH = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = dF
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = bX
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK + 12
	dH = 0
	goto o
cE:
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk - 4
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	bV = kn
	goto cF
cG:
	bW = *(*int32)(unsafe.Add(a, uint32(bU+24)))
	kp = *(*int32)(unsafe.Add(a, uint32(bW+12)))
	kq = *(*int32)(unsafe.Add(a, uint32(bW+8)))
	kr = *(*int32)(unsafe.Add(a, uint32(bW+4)))
	aF = kr
	aG = kp
	bX = kq
	goto cH
cI:
	m.StepsLeft = b - 1
	kt = Fn9746(m, aG, bX, aF)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		dF = aF
		dG = 0
		goto p
	}
	X = kt
	goto cJ
cK:
	dC = aG
	goto cL
cM:
	dD = kv
	goto cN
cO:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(bV == 1) != 0 {
		goto cR
	}
cS:
	goto cP
cR:
	m.StepsLeft = b - 1
	kz = Fn9574(m, X)
	a = m.M
	b = m.StepsLeft
	dE = 1
	kA = m.G1
	if kA == dE {
		dF = X
		dG = dE
		goto p
	}
	goto cS
cQ:
	dH = X
	goto o
aw:
	b0 = 0
	kO = m.G1
	if kO == 2 {
		goto cT
	}
	dJ = b0
	dK = b0
cU:
	kV = m.G1
	if kV == 2 {
		goto cV
	}
	dL = b0
cW:
	k2 = m.G1
	if k2 == 0 {
		goto cX
	}
	aH = dJ
	Y = dK
cY:
	k5 = m.G1
	if k5 == 0 {
		goto cZ
	}
c0:
	k6 = m.G1
	dN = 0
	if base.B2i32(k6 == dN)|base.B2i32(dL == dN) != 0 {
		goto c1
	}
c2:
	k8 = m.G1
	if k8 == 0 {
		goto c3
	}
c4:
	k9 = m.G1
	if k9 == 0 {
		goto c5
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	lj = m.G1
	if lj == 1 {
		j = d
		k = N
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
	aI = dP
	goto ax
cT:
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR - 8
	kS = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(kS)))
	kT = *(*int32)(unsafe.Add(a, uint32(dI)))
	kU = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	dJ = kU
	dK = kT
	goto cU
c6:
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = 0
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 4
	lf = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = Y
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = aH
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 8
	dP = 0
	goto q
cV:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 4
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	dL = k1
	goto cW
cX:
	k3 = m.G0
	dM = k3 - 16
	m.G0 = dM
	m.StepsLeft = b - 1
	k4 = Fn7441(m, N)
	a = m.M
	b = m.StepsLeft
	aH = k4
	Y = dM
	goto cY
cZ:
	if aH != 0 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = N
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn5129(m, 25297726, Y)
	a = m.M
	b = m.StepsLeft
	k7 = m.G1
	if k7 == 1 {
		goto c6
	}
	goto c2
c3:
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	m.G0 = Y + 16
	dP = aH
	goto q
ay:
	*(*int32)(unsafe.Add(a, uint32(z))) = aI
	goto az
aA:
	lm = m.G1
	if lm == 2 {
		goto c7
	}
	b1 = 25207590
	aJ = z
c8:
	lt = m.G1
	if lt == 2 {
		goto c9
	}
	dR = 0
da:
	lA = m.G1
	if lA == 0 {
		goto db
	}
dc:
	lC = m.G1
	dT = 0
	if base.B2i32(lC == dT)|base.B2i32(dR == dT) != 0 {
		goto dd
	}
de:
	lE = m.G1
	if lE == 0 {
		goto df
	}
dg:
	lO = m.G1
	if lO == 1 {
		j = aI
		k = N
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
	goto aB
c7:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 8
	lq = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(lq)))
	lr = *(*int32)(unsafe.Add(a, uint32(dQ)))
	ls = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	b1 = lr
	aJ = ls
	goto c8
dh:
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = 0
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ + 4
	lK = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = b1
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = aJ
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN + 8
	goto dg
c9:
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw - 4
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	dR = lz
	goto da
db:
	lB = m.G0
	dS = lB - 16
	m.G0 = dS
	*(*int32)(unsafe.Add(a, uint32(dS)+12)) = aJ
	goto dc
dd:
	m.StepsLeft = b - 1
	Fn5127(m, b1, aJ)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == 1 {
		goto dh
	}
	goto de
df:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	b4 = 0
	lR = m.G1
	if lR == 2 {
		goto di
	}
	b6 = c
	dV = b4
	dW = b4
dj:
	lZ = m.G1
	if lZ == 2 {
		goto dk
	}
	b7 = b4
dl:
	l9 = m.G1
	if l9 == 0 {
		goto dm
	}
	aK = b6
	aL = dV
	b9 = dW
dn:
	md = m.G1
	dX = 0
	if base.B2i32(md == dX)|base.B2i32(b7 == dX) != 0 {
		goto do
	}
	Z = aK
dp:
	mg = m.G1
	mh = m.G1
	if mh != 0 {
		goto dq
	}
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	dY = mi & 48
dr:
	if dY != 0 {
		goto ds
	}
	dZ = 1
dt:
	if dZ != 0 {
		goto du
	}
dv:
	mm = m.G1
	if mm == 0 {
		goto dw
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	mw = m.G1
	if mw == 1 {
		j = b2
		k = b3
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
	d4 = d3
	goto aF
di:
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU - 12
	lV = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(lV)))
	lW = *(*int32)(unsafe.Add(a, uint32(b5)))
	lX = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	lY = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	b6 = lW
	dV = lY
	dW = lX
	goto dj
s:
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = d2
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 4
	ms = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = d1
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = b9
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv + 12
	d3 = 0
	goto r
dk:
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 - 4
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	b7 = l8
	goto dl
dm:
	b8 = *(*int32)(unsafe.Add(a, uint32(b6+24)))
	ma = *(*int32)(unsafe.Add(a, uint32(b8+12)))
	mb = *(*int32)(unsafe.Add(a, uint32(b8+8)))
	mc = *(*int32)(unsafe.Add(a, uint32(b8+4)))
	aK = mc
	aL = ma
	b9 = mb
	goto dn
do:
	m.StepsLeft = b - 1
	me = Fn9746(m, aL, b9, aK)
	a = m.M
	b = m.StepsLeft
	mf = m.G1
	if mf == 1 {
		d1 = aK
		d2 = 0
		goto s
	}
	Z = me
	goto dp
dq:
	dY = aL
	goto dr
ds:
	dZ = mg
	goto dt
du:
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(b7 == 1) != 0 {
		goto dx
	}
dy:
	goto dv
dx:
	m.StepsLeft = b - 1
	mk = Fn9574(m, Z)
	a = m.M
	b = m.StepsLeft
	d0 = 1
	ml = m.G1
	if ml == d0 {
		d1 = Z
		d2 = d0
		goto s
	}
	goto dy
dw:
	d3 = Z
	goto r
aG:
	my = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = my >> 15
	aM = z + 16
	goto aH
aI:
	cb = 0
	mA = m.G1
	if mA == 2 {
		goto dz
	}
	aN = w
	aO = v
	aP = 25296375
	ab = aM
	d5 = cb
dA:
	mK = m.G1
	if mK == 2 {
		goto dB
	}
	cc = cb
dC:
	mR = m.G1
	if mR == 0 {
		goto dD
	}
	O = d5
	d7 = cb
dE:
	mV = m.G1
	if mV == 0 {
		goto dF
	}
dG:
	mW = m.G1
	d8 = 0
	if base.B2i32(mW == d8)|base.B2i32(cc == d8) != 0 {
		goto dH
	}
	cd = ab
dI:
	mZ = m.G1
	if mZ == 0 {
		goto dJ
	}
	ce = aN
	cf = aO
	cg = aP
dK:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(cc == 1) != 0 {
		goto dL
	}
t:
	m5 = m.G1
	if m5 == 0 {
		goto dM
	}
u:
	nf = m.G1
	if nf == 1 {
		j = F
		k = D
		l = g
		n = aM
		o = f
		p = v
		q = w
		r = e
		s = i
		t = x
		u = 14
		goto a
	}
	goto aJ
dz:
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD - 20
	mE = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(mE)))
	mF = *(*int32)(unsafe.Add(a, uint32(aa)))
	mG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	mH = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	mI = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	mJ = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	aN = mF
	aO = mG
	aP = mH
	ab = mI
	d5 = mJ
	goto dA
v:
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = ee
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na + 4
	nb = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ea
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = eb
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ec
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = ed
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = O
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne + 20
	goto u
dB:
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - 4
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	cc = mQ
	goto dC
dD:
	mS = m.G0
	d6 = mS - 16
	m.G0 = d6
	m.StepsLeft = b - 1
	mT = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	O = d6
	d7 = base.B2i32(mU == 2)
	goto dE
dF:
	if d7 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ab
	goto dG
dH:
	d9 = 0
	m.StepsLeft = b - 1
	mX = Fn5107(m, d9, aN, aO, aP, ab)
	a = m.M
	b = m.StepsLeft
	mY = m.G1
	if mY == 1 {
		ea = aN
		eb = aO
		ec = aP
		ed = ab
		ee = d9
		goto v
	}
	cd = mX
	goto dI
dJ:
	m0 = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cd
	m1 = *(*int32)(unsafe.Add(a, _consts[58]))
	ce = m1
	cf = O + 12
	cg = m0
	goto dK
dL:
	ch = 1
	m.StepsLeft = b - 1
	m3 = Fn11034(m, cg, ce, ch, cf)
	a = m.M
	b = m.StepsLeft
	m4 = m.G1
	if m4 == ch {
		ea = ce
		eb = cf
		ec = cg
		ed = cd
		ee = ch
		goto v
	}
	goto t
dM:
	m.G0 = O + 16
	goto u
aL:
	nh = *(*int32)(unsafe.Add(a, uint32(e)))
	ni = *(*int32)(unsafe.Add(a, uint32(z)+28))
	aQ = ni
	aR = nh
	goto aM
aN:
	m.StepsLeft = b - 1
	nk = Fn9467(m, aR, aQ, f)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		j = ci
		k = aQ
		l = g
		n = aR
		o = f
		p = cj
		q = ck
		r = e
		s = i
		t = cl
		u = 15
		goto a
	}
	eh = nk
	goto aO
aP:
	ei = nm
	goto aQ
aS:
	cn = cm + 212
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	no = *(*int32)(unsafe.Add(a, uint32(co+20)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if 5 <= uint32(cp) {
		goto dN
	}
	eq = 0
dO:
	m.StepsLeft = b - 1
	Fn5863(m, no, int32(int64(eq)+int64(int32(12)<<(uint(cp)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, co, 24)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	er = cn
	goto aT
dN:
	np = *(*int32)(unsafe.Add(a, uint32(cp<<3)+uint32(_consts[73])))
	eq = np << 2
	goto dO
aV:
	nr = *(*int32)(unsafe.Add(a, uint32(aZ+204)))
	a0 = nr
	goto aW
aX:
	m.StepsLeft = b - 1
	nt = Fn7443(m, a0, 45, 32, 4)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == 1 {
		j = aZ
		k = es
		l = a0
		n = eu
		o = ev
		p = ew
		q = ex
		r = ey
		s = ez
		t = eA
		u = 16
		goto a
	}
	B = nt
	goto aY
aZ:
	eG = 0
	*(*int64)(unsafe.Add(a, uint32(B+4))) = eG
	*(*int64)(unsafe.Add(a, uint32(B+12))) = eG
	*(*int32)(unsafe.Add(a, uint32(B+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(B))) = 11520
	nI = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(B+12))) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(B+4))) = nJ
	*(*int32)(unsafe.Add(a, uint32(B+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(B+24))) = J
	eB = aZ + 208
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(B+20))) = eC
	*(*int32)(unsafe.Add(a, uint32(eB))) = eC + 1
	nw = *(*int32)(unsafe.Add(a, uint32(B)))
	nx = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(B))) = nw&32767 | nx<<15
	m.G0 = z + 32
	m.StepsLeft = b
	return B
}
func Fn7919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aY, aZ, a0, a1, a2, l, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, A, n, e, E, am, T, U, V, I, an, bd, be, bf, bg, bh int32
	var bi, bj, p, bk, ao, bl, J, h, bm, ap, bn, bo, d, bp, W, aq int32
	var bq, ar, br, bs, K, X, f, bt, bu, as, bv, g, bw, at, au, bx int32
	var av, aw, by, bz, L, Y, bA, bB, bC, i, bD, ax, bE, bF, ay, Z int32
	var bG, bH, bI, B, bJ, bK, N, bL, az, bM, bN, j, bO, aA, bP, bQ int32
	var bR, O, bS, bT, bU, c, bV, aB, aC, bW, bX, aD, bY, bZ, H, b0 int32
	var aE, b1, b2, b3, aa, b4, ab, b5, b6, P, b7, b8, b9, k, ca, ac int32
	var cb, cc, aF, aG, aH, aI, Q, ad, cd, ae, ce, aJ, af, ag, cf, cg int32
	var ch, ah, ci, cj, ck, R, cl, aK, q, r, s, t, u, v, w, x int32
	var cm, cn, co, cp, cq, cr, o, cs, ct, cu int32
	var aL, cv, cw, ai, C, aM, cx, aN, aj, aO, cy, aP, ak, aQ, cz, aR int64
	var S, aS, cA, aT, al, aU, cB, cC, aV, aW, F, G, aX, cD, cE, cF int64
	var y, z int64
	D = 0
	aL = 0
	aY = m.G1
	if aY == 2 {
		goto b
	}
	A = l0
	n = l1
	e = l2
	E = l3
	am = D
	T = D
	U = D
	V = D
	I = D
	an = D
	ai = aL
	C = aL
c:
	bd = m.G1
	if bd == 2 {
		goto d
	}
	p = D
e:
	bk = m.G1
	if bk == 0 {
		goto f
	}
	J = am
	h = an
g:
	bm = m.G1
	ap = 0
	if base.B2i32(bm == ap)|base.B2i32(p == ap) != 0 {
		goto h
	}
	d = V
i:
	bp = m.G1
	if bp == 0 {
		goto j
	}
	K = J
	X = T
	f = U
	aj = ai
k:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(p == 1) != 0 {
		goto l
	}
	g = X
m:
	bw = m.G1
	if bw == 0 {
		goto n
	}
	L = K
	Y = I
	ak = aj
o:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(p == 2) != 0 {
		goto p
	}
	i = L
q:
	bD = m.G1
	if bD == 0 {
		goto r
	}
	Z = Y
	S = ak
s:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(p == 3) != 0 {
		goto t
	}
	B = Z
u:
	bJ = m.G1
	if bJ == 0 {
		goto v
	}
	N = i
w:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(p == 4) != 0 {
		goto x
	}
	j = N
y:
	bO = m.G1
	if bO == 0 {
		goto z
	}
	O = g
	al = S
A:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(p == 5) != 0 {
		goto B
	}
	c = O
C:
	bV = m.G1
	if bV == 0 {
		goto D
	}
	H = j
	F = al
	G = C
E:
	b0 = m.G1
	if H != 0 {
		goto F
	}
	aE = 1
G:
	if aE != 0 {
		goto H
	}
	ab = H
I:
	b5 = m.G1
	if b5 == 0 {
		goto J
	}
	P = n
K:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(p == 7) != 0 {
		goto L
	}
	k = ab
M:
	ca = m.G1
	if ca == 0 {
		goto N
	}
	aG = P
	aH = h
O:
	aI = aG
	Q = k
	ad = aH
P:
	cd = m.G1
	if cd == 0 {
		goto Q
	}
	af = aI
	ag = f
R:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(p == 8) != 0 {
		goto S
	}
	ah = af
T:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(p == 9) != 0 {
		goto U
	}
	R = e
V:
	cl = m.G1
	if cl == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 56
	a2 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+36))
	cv = *(*int64)(unsafe.Add(a, uint32(l)+40))
	cw = *(*int64)(unsafe.Add(a, uint32(l)+48))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	A = a3
	n = bc
	e = a4
	E = a5
	am = a6
	T = a7
	U = a8
	V = a9
	I = bb
	an = ba
	ai = cv
	C = cw
	goto c
a:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = x
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = v
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = z
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 56
	m.StepsLeft = b
	return 0
d:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	p = bj
	goto e
f:
	ao = A + 204
	bl = *(*int32)(unsafe.Add(a, uint32(ao)))
	J = bl
	h = ao
	goto g
h:
	m.StepsLeft = b - 1
	bn = Fn7443(m, J, 48, 28, 4)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		q = n
		r = J
		s = T
		t = U
		u = V
		v = I
		w = h
		y = ai
		z = C
		x = 0
		goto a
	}
	d = bn
	goto i
j:
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = aM
	*(*int64)(unsafe.Add(a, uint32(d+12))) = aM
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 12288
	cx = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d+12))) = cx
	aN = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d+4))) = aN
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 42
	W = A + 208
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(d+20))) = aq
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = bq << 15
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ar | br&32767
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	K = bs
	X = ar
	f = W
	aj = aN
	goto k
l:
	m.StepsLeft = b - 1
	bu = Fn7443(m, K, 43, 36, 4)
	a = m.M
	b = m.StepsLeft
	as = 1
	bv = m.G1
	if bv == as {
		q = n
		r = K
		s = X
		t = f
		u = d
		v = I
		w = h
		y = aj
		z = C
		x = as
		goto a
	}
	g = bu
	goto m
n:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = aO
	*(*int64)(unsafe.Add(a, uint32(g+12))) = aO
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 11008
	cy = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(g+12))) = cy
	aP = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(g+4))) = aP
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	au = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = at + au
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(g+28))) = au
	av = 0
	*(*int32)(unsafe.Add(a, uint32(g+24))) = av
	*(*int32)(unsafe.Add(a, uint32(g+32))) = av
	*(*int32)(unsafe.Add(a, uint32(g+20))) = at
	aw = bx << 15
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aw | by&32767
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	L = bz
	Y = aw
	ak = aP
	goto o
p:
	m.StepsLeft = b - 1
	bB = Fn7443(m, L, 48, 28, 4)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		q = n
		r = L
		s = g
		t = f
		u = d
		v = Y
		w = h
		y = ak
		z = C
		x = 2
		goto a
	}
	i = bB
	goto q
r:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(i+4))) = aQ
	*(*int64)(unsafe.Add(a, uint32(i+12))) = aQ
	*(*int32)(unsafe.Add(a, uint32(i+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = 12288
	cz = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(i+12))) = cz
	aR = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(i+4))) = aR
	*(*int32)(unsafe.Add(a, uint32(i+24))) = 134
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(i+20))) = ax
	*(*int32)(unsafe.Add(a, uint32(f))) = ax + 1
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = bE&32767 | bF<<15
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	Z = ay
	S = aR
	goto s
t:
	m.StepsLeft = b - 1
	bH = Fn7901(m, A, g, i)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		q = n
		r = i
		s = g
		t = f
		u = d
		v = Z
		w = h
		y = S
		z = C
		x = 3
		goto a
	}
	B = bH
	goto u
v:
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	N = bK
	goto w
x:
	az = 4
	m.StepsLeft = b - 1
	bM = Fn7443(m, N, 48, 28, az)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		q = n
		r = N
		s = g
		t = f
		u = d
		v = B
		w = h
		y = S
		z = C
		x = az
		goto a
	}
	j = bM
	goto y
z:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(j+4))) = aS
	*(*int64)(unsafe.Add(a, uint32(j+12))) = aS
	*(*int32)(unsafe.Add(a, uint32(j+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = 12288
	cA = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(j+12))) = cA
	aT = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(j+4))) = aT
	*(*int32)(unsafe.Add(a, uint32(j+24))) = 38
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(j+20))) = aA
	*(*int32)(unsafe.Add(a, uint32(f))) = aA + 1
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bP&32767 | bQ<<15
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	O = bR
	al = aT
	goto A
B:
	m.StepsLeft = b - 1
	bT = Fn7443(m, O, 79, 52, 4)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		q = n
		r = j
		s = O
		t = f
		u = d
		v = B
		w = h
		y = al
		z = C
		x = 5
		goto a
	}
	c = bT
	goto C
D:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = aU
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aU
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 20224
	cB = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(c+12))) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(c+4))) = cC
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aB + 1
	*(*int32)(unsafe.Add(a, uint32(c+28))) = j
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(c+24))) = aC
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aB
	bW = *(*int32)(unsafe.Add(a, uint32(E)))
	aV = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(c+36))) = aV
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bX&32767 | bW<<15
	aW = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(c+44))) = aW
	aD = c + 32
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	bZ = bY & 254
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(bZ)
	H = base.B2i32(n == aC)
	F = aV
	G = aW
	goto E
F:
	aE = b0
	goto G
H:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(p == 6) != 0 {
		goto X
	}
	aa = H
Y:
	b4 = m.G1
	if b4 == 0 {
		aI = n
		Q = aa
		ad = h
		goto P
	}
	ab = aa
	goto I
X:
	m.StepsLeft = b - 1
	b2 = Fn8018(m, A, n, d, E)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		q = n
		r = H
		s = c
		t = f
		u = d
		v = B
		w = h
		y = F
		z = G
		x = 6
		goto a
	}
	aa = b2
	goto Y
J:
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	P = b6
	goto K
L:
	m.StepsLeft = b - 1
	b8 = Fn7443(m, P, 78, 44, 4)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		q = P
		r = ab
		s = c
		t = f
		u = d
		v = B
		w = h
		y = F
		z = G
		x = 7
		goto a
	}
	k = b8
	goto M
N:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(k+4))) = aX
	*(*int64)(unsafe.Add(a, uint32(k+12))) = aX
	*(*int32)(unsafe.Add(a, uint32(k+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(k))) = 19968
	cD = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(k+12))) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(k+4))) = cE
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ac + 1
	*(*int32)(unsafe.Add(a, uint32(k+24))) = d
	*(*int32)(unsafe.Add(a, uint32(k+20))) = ac
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(k))) = cb&32767 | cc<<15
	*(*int64)(unsafe.Add(a, uint32(k+28))) = F
	aF = k + 36
	*(*int64)(unsafe.Add(a, uint32(aF))) = G
	aG = aF
	aH = ac
	goto O
Q:
	ae = c + 32
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	aJ = ce | 1
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(aJ)
	af = aJ
	ag = ae
	goto R
S:
	m.StepsLeft = b - 1
	cg = Fn7916(m, A, B, e)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		q = af
		r = Q
		s = c
		t = ag
		u = d
		v = B
		w = ad
		y = F
		z = G
		x = 8
		goto a
	}
	ah = cg
	goto T
U:
	m.StepsLeft = b - 1
	cj = Fn7917(m, A, Q, ah, E)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		q = ah
		r = Q
		s = c
		t = ag
		u = d
		v = B
		w = ad
		y = F
		z = G
		x = 9
		goto a
	}
	R = cj
	goto V
W:
	if R != 0 {
		goto Z
	}
aa:
	m.StepsLeft = b
	return c
Z:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = R
	aK = 4
	cF = *(*int64)(unsafe.Add(a, uint32(R+aK)))
	*(*int64)(unsafe.Add(a, uint32(c+aK))) = cF
	goto aa
}
func Fn7999(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, dN, dO, dP, dQ, dR, i, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var d, c, cq, cr, bg, F, G, cs, H, d1, d2, d3, d4, d5, d6, d7 int32
	var q, d8, d9, ct, cu, cv, I, l, e, cw, ea, bh, eb, bi, J, ec int32
	var bj, ed, bk, cx, ee, bl, K, bm, ef, bn, bo, cy, eg, bp, cz, cA int32
	var cB, bq, eh, am, L, cC, ei, br, cD, ej, cE, cF, ek, bs, cG, el int32
	var cH, bt, em, cI, cJ, en, eo, bu, A, an, N, cK, cL, cM, bv, ao int32
	var ep, bw, O, eq, bx, cN, er, es, by, cO, et, eu, bz, cP, ev, ew int32
	var cQ, ap, ex, bA, aq, cR, ey, ez, cS, eA, cT, cU, bB, eB, cV, bC int32
	var bD, bE, bF, ar, eC, cW, eD, eE, as, cX, bG, bH, bI, at, au, eF int32
	var av, aw, B, cY, ax, cZ, c0, c1, c2, c3, n, bJ, r, s, ay, P int32
	var Q, eG, bK, eH, az, bL, eI, bM, bN, bO, c4, eJ, aA, bP, c5, eK int32
	var c6, bQ, c7, c8, c9, bR, da, db, eL, dc, aB, bS, eM, eN, eO, bT int32
	var dd, eP, bU, de, eQ, df, aC, dg, eR, dh, di, C, R, aD, D, E int32
	var t, u, eS, eT, S, eU, dj, eV, eW, eX, dk, eY, aE, aF, eZ, e0 int32
	var e1, aG, aH, T, aI, dl, aJ, aK, aL, aM, aN, e2, dm, U, V, bV int32
	var aO, aP, aQ, W, X, Y, Z, e3, aR, aS, v, dn, bW, do, dp, dq int32
	var dr, aa, w, bX, o, x, aT, ab, p, ac, ad, e4, bY, e5, aU, bZ int32
	var e6, b0, b1, b2, ds, e7, aV, b3, e8, dt, aW, ae, du, b4, b5, af int32
	var b6, ag, b7, b8, e9, dv, aX, b9, fa, fb, fc, ca, dw, fd, cb, dx int32
	var fe, dy, ah, cc, aY, cd, ce, cf, aZ, cg, a0, ch, ci, ff, y, z int32
	var dz, ai, dA, a1, dB, j, dC, dD, fg, a2, fh, cj, aj, fi, ck, dE int32
	var fj, fk, cl, dF, fl, fm, cm, dG, fn, fo, dH, a3, fp, cn, a4, co int32
	var fq, fr, dI, fs, a5, dJ, ft, cp, fu, dK, dL, fv, fw, ak, al, fx int32
	var dM, f, g, fy, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, fz, fA int32
	var fB, fC, fD, fE, k, fF, fG, fH int32
	h = 0
	dN = m.G1
	if dN == 2 {
		goto y
	}
	d = l0
	c = l1
	cq = h
	cr = h
	bg = h
	F = h
	G = h
	cs = h
	H = h
z:
	d1 = m.G1
	if d1 == 2 {
		goto A
	}
	q = h
B:
	d8 = m.G1
	if d8 == 0 {
		goto C
	}
	I = cq
	l = cr
	e = cs
	cw = h
D:
	ea = m.G1
	if ea == 0 {
		goto E
	}
	bi = I
	J = bg
F:
	ec = m.G1
	if ec == 0 {
		goto G
	}
	bC = c
	bD = bi
	bE = l
	bF = J
	ar = F
H:
	eC = m.G1
	cW = 0
	if base.B2i32(eC == cW)|base.B2i32(q == cW) != 0 {
		goto I
	}
J:
	eE = m.G1
	if eE == 0 {
		f = ar
		g = e
		goto a
	}
	as = bC
	cX = bD
	bG = bE
	bH = bF
	bI = ar
	at = G
	au = H
K:
	eF = m.G1
	if eF == 0 {
		goto L
	}
	c0 = cX
	c1 = bG
	c2 = bH
	c3 = bI
M:
	n = as
	bJ = c0
	r = c1
	s = c2
	ay = c3
	P = at
	Q = au
j:
	eG = m.G1
	if eG == 0 {
		goto N
	}
	bQ = n
	c7 = bJ
	c8 = r
	c9 = s
	bR = ay
	da = P
	db = Q
O:
	eL = m.G1
	if eL == 0 {
		goto P
	}
	dh = c8
	di = db
Q:
	C = bQ
	R = c7
	aD = dh
	D = c9
	E = bR
	t = da
	u = di
d:
	eS = m.G1
	if eS == 0 {
		goto R
	}
	S = aD
S:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(q == 1) != 0 {
		goto T
	}
U:
	eW = m.G1
	if eW == 0 {
		goto V
	}
	aE = C
	aF = R
W:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(q == 2) != 0 {
		goto X
	}
Y:
	e1 = m.G1
	if e1 == 0 {
		goto Z
	}
	aG = d
	aH = aE
	T = aF
	aI = S
	dl = D
	aJ = E
	aK = t
	aL = e
	aM = u
	aN = q
aa:
	e2 = m.G1
	if e2 == 0 {
		goto ab
	}
	U = aG
	V = aH
	bV = T
	aO = aI
	aP = dl
	aQ = aJ
	W = aK
	X = aL
	Y = aM
	Z = aN
k:
	e3 = m.G1
	if e3 == 0 {
		goto ac
	}
	do = bV
	dp = aO
	dq = aP
	dr = aQ
ad:
	aa = U
	w = V
	bX = do
	o = dp
	x = dq
	aT = dr
	ab = W
	p = X
	ac = Y
	ad = Z
l:
	e4 = m.G1
	if e4 == 0 {
		goto ae
	}
	aW = aa
	ae = w
	du = bX
	b4 = o
	b5 = x
	af = aT
	b6 = ab
	ag = p
	b7 = ac
	b8 = ad
af:
	e9 = m.G1
	if e9 == 0 {
		goto ag
	}
	cc = aW
	aY = ae
	cd = du
	ce = b4
	cf = b5
	aZ = af
	cg = b6
	a0 = ag
	ch = b7
	ci = b8
m:
	ff = m.G1
	if base.B2i32(ff == 0)&base.B2i32(aY == 3889) != 0 {
		ak = aZ
		al = a0
		goto b
	}
	y = cc
	z = aY
	dz = cd
	ai = ce
	dA = cf
	a1 = aZ
	dB = cg
	j = a0
	dC = ch
	dD = ci
ah:
	fg = m.G1
	if fg == 0 {
		goto ai
	}
	dK = dz
	dL = ai
aj:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(dD == 3) != 0 {
		goto ak
	}
al:
	ak = a1
	al = j
b:
	fx = m.G1
	if fx != 0 {
		goto am
	}
	dM = 1
an:
	f = dM
	g = al
a:
	fy = m.G1
	if fy == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 36
	dR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(i)))
	dT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dY = *(*int32)(unsafe.Add(a, uint32(i)+24))
	dZ = *(*int32)(unsafe.Add(a, uint32(i)+28))
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	d = dS
	c = dT
	cq = dU
	cr = dV
	bg = dW
	F = dX
	G = d0
	cs = dY
	H = dZ
	goto z
c:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = bf
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ba
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bb
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = bd
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = be
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = bc
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 36
	m.StepsLeft = b
	return 0
A:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	q = d7
	goto B
C:
	d9 = m.G0
	ct = d9 - 16
	m.G0 = ct
	cu = *(*int32)(unsafe.Add(a, uint32(d+128)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+4)))
	I = cu
	l = cv
	e = ct
	cw = base.B2i32(uint32(cv) < 2)
	goto D
E:
	if cw != 0 {
		aG = d
		aH = c
		T = I
		aI = l
		dl = bg
		aJ = F
		aK = G
		aL = e
		aM = H
		aN = q
		goto aa
	}
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	eb = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if eb == 0 {
		U = d
		V = c
		bV = I
		aO = l
		aP = bh
		aQ = F
		W = G
		X = e
		Y = H
		Z = q
		goto k
	}
	bi = base.B2i32(uint32(bh) < 2)
	J = bh
	goto F
G:
	if bi != 0 {
		K = F
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if bj <= 0 {
		K = bj
		goto n
	}
	ed = *(*int32)(unsafe.Add(a, uint32(J)))
	bk = ed
	cx = bj
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bk)))
	if ee == c {
		cM = J
		goto o
	}
	bl = cx - 1
	if bl != 0 {
		bk = bk + 4
		cx = bl
		goto ap
	}
	K = bl
n:
	bm = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if 0 < bm {
		goto aq
	}
	cz = l
	cA = bm
ar:
	cB = *(*int32)(unsafe.Add(a, uint32(d+128)))
	bq = *(*int32)(unsafe.Add(a, uint32(cB+4)))
	if 2 <= uint32(bq) {
		goto as
	}
	cI = bq
at:
	cJ = 0
	if cI != 1 {
		bu = cJ
		goto e
	}
	if uint32(c) < 3904 {
		goto p
	}
	if c&14 != 0 {
		goto p
	}
	if 4294967285 < uint32(int32(uint32(c)>>4)-253) {
		bu = cJ
		goto e
	}
p:
	en = *(*int32)(unsafe.Add(a, uint32(d+236)))
	m.StepsLeft = b - 1
	eo = Fn6833(m, c, en)
	a = m.M
	b = m.StepsLeft
	A = eo
q:
	an = d + 128
	N = *(*int32)(unsafe.Add(a, uint32(an)))
	if A != 0 {
		C = c
		R = A
		aD = cz
		D = cA
		E = K
		t = an
		u = N
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(N)))
	cL = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if cL != 0 {
		as = c
		cX = A
		bG = cL
		bH = cK
		bI = K
		at = an
		au = N
		goto K
	}
	n = c
	bJ = A
	r = 0
	s = cK
	ay = K
	P = an
	Q = N
	goto j
o:
	bv = 1
	if c == 3889 {
		f = bv
		g = e
		goto a
	}
	if uint32(c) < 175 {
		goto f
	}
	if c&14 != 0 {
		goto f
	}
	ao = 0
	ep = m.G0
	bw = ep - 16
	if 174 < uint32(c) {
		goto au
	}
	O = c
av:
	if O == 0 {
		bA = ao
		goto r
	}
	eq = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(eq) <= uint32(O) {
		bA = ao
		goto r
	}
	bx = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = bx
	cN = bx + 20
	er = int32(*(*uint8)(unsafe.Add(a, uint32(bx+16))))
	if er&1 == 0 {
		goto aw
	}
	by = cN
ax:
	cO = int32(uint32(O) >> 9)
	et = *(*int32)(unsafe.Add(a, uint32(by)))
	if uint32(et) <= uint32(cO) {
		ap = ao
		goto s
	}
	eu = *(*int32)(unsafe.Add(a, uint32(by+4)))
	bz = *(*int32)(unsafe.Add(a, uint32(eu+cO<<2)))
	if bz == 0 {
		ap = ao
		goto s
	}
	cP = bz + 20
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(bz+16))))
	if ev&1 == 0 {
		goto ay
	}
	cQ = cP
az:
	ap = cQ + O&511<<3 + 8
s:
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = bw + 12
	if ap == 0 {
		goto aA
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	bA = ex
r:
	aq = bA
aB:
	if aq == 0 {
		goto f
	}
	cR = aq + 16
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	if ey&32 != 0 {
		goto aC
	}
	cS = cR
aD:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if eA == 95 {
		f = bv
		g = e
		goto a
	}
f:
	cT = *(*int32)(unsafe.Add(a, uint32(d+144)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(e))) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(d+40)))
	bB = *(*int32)(unsafe.Add(a, uint32(d+36)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cU - bB
	eB = *(*int32)(unsafe.Add(a, uint32(d+48)))
	cV = eB - bB
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cV
	bC = cV
	bD = bB
	bE = cU
	bF = cM
	ar = bv
	goto H
aq:
	ef = *(*int32)(unsafe.Add(a, uint32(l)))
	bn = ef
	bo = bm
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = *(*int32)(unsafe.Add(a, uint32(bn)))
	eg = base.B2i32(cy == c)
	if cy == c {
		cM = bo
		goto o
	}
	bp = bo - 1
	if bp != 0 {
		bn = bn + 4
		bo = bp
		goto aE
	}
	cz = eg
	cA = bp
	goto ar
e:
	A = bu
	goto q
aF:
	bu = 1
	goto e
as:
	eh = *(*int32)(unsafe.Add(a, uint32(cB)))
	am = bq
	L = eh
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(L) < 2 {
		goto t
	}
	cC = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if cC <= 0 {
		goto t
	}
	ei = *(*int32)(unsafe.Add(a, uint32(L)))
	br = ei
	cD = cC
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = *(*int32)(unsafe.Add(a, uint32(br)))
	if c == ej {
		goto aI
	}
	cE = cD - 1
	if cE != 0 {
		br = br + 4
		cD = cE
		goto aH
	}
t:
	cF = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if 0 < cF {
		goto aJ
	}
aK:
	bt = *(*int32)(unsafe.Add(a, uint32(am+12)))
	em = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if 1 < uint32(bt) {
		am = bt
		L = em
		goto aG
	}
	cI = bt
	goto at
aI:
	A = 1
	goto q
aJ:
	ek = *(*int32)(unsafe.Add(a, uint32(am)))
	bs = 0
	cG = cF
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = *(*int32)(unsafe.Add(a, uint32(bs+ek)))
	if el == c {
		goto aF
	}
	cH = cG - 1
	if cH != 0 {
		bs = bs + 4
		cG = cH
		goto aL
	}
	goto aK
au:
	O = int32(uint32(c) >> 4)
	goto av
aw:
	es = *(*int32)(unsafe.Add(a, uint32(cN)))
	by = es
	goto ax
ay:
	ew = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = ew
	goto az
aA:
	aq = 0
	goto aB
aC:
	ez = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = ez
	goto aD
I:
	m.StepsLeft = b - 1
	Fn7851(m, d, e, 25268150)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		a6 = d
		a7 = bC
		a8 = bD
		a9 = bE
		ba = bF
		bb = ar
		bc = G
		bd = e
		be = H
		bf = 0
		goto c
	}
	goto J
L:
	av = bG
	aw = bH
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(av+12)))
	if uint32(B) < 2 {
		goto aN
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	if B != 0 {
		av = B
		aw = cY
		goto aM
	}
	n = as
	bJ = B
	r = 0
	s = cY
	ay = bI
	P = at
	Q = au
	goto j
aN:
	ax = 1
	cZ = base.B2i32(B == ax)
	if B == ax {
		bQ = as
		c7 = cZ
		c8 = av
		c9 = aw
		bR = ax
		da = at
		db = au
		goto O
	}
	c0 = cZ
	c1 = av
	c2 = aw
	c3 = ax
	goto M
N:
	if uint32(s) < 2 {
		bN = ay
		goto u
	}
	bK = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bK <= 0 {
		bN = bK
		goto u
	}
	eH = *(*int32)(unsafe.Add(a, uint32(s)))
	az = eH
	bL = bK
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = *(*int32)(unsafe.Add(a, uint32(az)))
	if eI == n {
		C = n
		R = az
		aD = r
		D = s
		E = bL
		t = P
		u = Q
		goto d
	}
	bM = bL - 1
	if bM != 0 {
		az = az + 4
		bL = bM
		goto aO
	}
	bN = bM
u:
	if uint32(r) < 2 {
		ak = bN
		al = e
		goto b
	}
	bO = 1
	c4 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if c4 <= 0 {
		f = bO
		g = e
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(r)))
	aA = eJ
	bP = c4
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	eK = base.B2i32(c5 == n)
	if c5 == n {
		C = n
		R = aA
		aD = eK
		D = bP
		E = bO
		t = P
		u = Q
		goto d
	}
	c6 = bP - 1
	if c6 != 0 {
		aA = aA + 4
		bP = c6
		goto aP
	}
	f = bO
	g = e
	goto a
P:
	dc = *(*int32)(unsafe.Add(a, uint32(d+236)))
	aB = 0
	if dc == aB {
		aC = aB
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(dc+4)))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(bS+86))))
	if eM&32 != 0 {
		goto aQ
	}
	bT = bS
aR:
	dd = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	if dd == 0 {
		aC = aB
		goto g
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bT+24)))
	bU = eP
	de = dd
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if bQ != eQ {
		goto aT
	}
	aC = 1
g:
	if aC == 0 {
		f = bR
		g = e
		goto a
	}
	dg = d + 128
	eR = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = dg
	di = eR
	goto Q
aQ:
	eN = *(*int32)(unsafe.Add(a, uint32(bS+108)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN+4)))
	bT = eO
	goto aR
aT:
	df = de - 1
	if df != 0 {
		bU = bU + 4
		de = df
		goto aS
	}
	aC = aB
	goto g
R:
	eT = *(*int32)(unsafe.Add(a, uint32(u+4)))
	S = eT
	goto S
T:
	m.StepsLeft = b - 1
	Fn8000(m, d, 13972, 25194606, S, C)
	a = m.M
	b = m.StepsLeft
	dj = 1
	eV = m.G1
	if eV == dj {
		a6 = d
		a7 = C
		a8 = R
		a9 = S
		ba = D
		bb = E
		bc = t
		bd = e
		be = u
		bf = dj
		goto c
	}
	goto U
V:
	eX = *(*int32)(unsafe.Add(a, uint32(t)))
	dk = *(*int32)(unsafe.Add(a, uint32(eX+8)))
	if dk != 0 {
		eY = *(*int32)(unsafe.Add(a, uint32(d+144)))
		aE = eY | -2147483648
		aF = dk
		goto W
	}
	f = 0
	g = e
	goto a
X:
	m.StepsLeft = b - 1
	Fn8000(m, d, 13974, 25289184, aF, aE)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		a6 = d
		a7 = aE
		a8 = aF
		a9 = S
		ba = D
		bb = E
		bc = t
		bd = e
		be = u
		bf = 2
		goto c
	}
	goto Y
Z:
	f = 0
	g = e
	goto a
ab:
	dm = *(*int32)(unsafe.Add(a, uint32(T)))
	if aI != 0 {
		U = aG
		V = aH
		bV = T
		aO = aI
		aP = dm
		aQ = aJ
		W = aK
		X = aL
		Y = aM
		Z = aN
		goto k
	}
	aa = aG
	w = aH
	bX = T
	o = 0
	x = dm
	aT = aJ
	ab = aK
	p = aL
	ac = aM
	ad = aN
	goto l
ac:
	aR = aO
	aS = aP
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(aR+12)))
	if uint32(v) < 2 {
		goto aV
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	if v != 0 {
		aR = v
		aS = dn
		goto aU
	}
	aa = U
	w = V
	bX = v
	o = 0
	x = dn
	aT = aQ
	ab = W
	p = X
	ac = Y
	ad = Z
	goto l
aV:
	bW = 1
	if v == bW {
		aW = U
		ae = V
		du = v
		b4 = aR
		b5 = aS
		af = bW
		b6 = W
		ag = X
		b7 = Y
		b8 = Z
		goto af
	}
	do = v
	dp = aR
	dq = aS
	dr = bW
	goto ad
ae:
	if uint32(x) < 2 {
		b1 = aT
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if bY <= 0 {
		b1 = bY
		goto v
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(x)))
	aU = e5
	bZ = bY
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if e6 == w {
		cc = aa
		aY = w
		cd = aU
		ce = o
		cf = x
		aZ = bZ
		cg = ab
		a0 = p
		ch = ac
		ci = ad
		goto m
	}
	b0 = bZ - 1
	if b0 != 0 {
		aU = aU + 4
		bZ = b0
		goto aW
	}
	b1 = b0
v:
	if uint32(o) < 2 {
		ak = b1
		al = p
		goto b
	}
	b2 = 1
	ds = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if ds <= 0 {
		f = b2
		g = p
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(o)))
	aV = e7
	b3 = ds
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if e8 == w {
		cc = aa
		aY = w
		cd = aV
		ce = o
		cf = b3
		aZ = b2
		cg = ab
		a0 = p
		ch = ac
		ci = ad
		goto m
	}
	dt = b3 - 1
	if dt != 0 {
		aV = aV + 4
		b3 = dt
		goto aX
	}
	f = b2
	g = p
	goto a
ag:
	dv = *(*int32)(unsafe.Add(a, uint32(aW+236)))
	aX = 0
	if dv == aX {
		ah = aX
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(dv+4)))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(b9+86))))
	if fa&32 != 0 {
		goto aY
	}
	ca = b9
aZ:
	dw = *(*int32)(unsafe.Add(a, uint32(ca+8)))
	if dw == 0 {
		ah = aX
		goto h
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ca+24)))
	cb = fd
	dx = dw
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = *(*int32)(unsafe.Add(a, uint32(cb)))
	if ae != fe {
		goto a1
	}
	ah = 1
h:
	if ae == 3889 {
		f = af
		g = ag
		goto a
	}
	if ah != 0 {
		y = aW
		z = ae
		dz = ah
		ai = b4
		dA = b5
		a1 = af
		dB = b6
		j = ag
		dC = b7
		dD = b8
		goto ah
	}
	f = af
	g = ag
	goto a
aY:
	fb = *(*int32)(unsafe.Add(a, uint32(b9+108)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb+4)))
	ca = fc
	goto aZ
a1:
	dy = dx - 1
	if dy != 0 {
		cb = cb + 4
		dx = dy
		goto a0
	}
	ah = aX
	goto h
ai:
	if uint32(z) < 175 {
		a5 = ai
		goto i
	}
	if z&14 != 0 {
		a5 = ai
		goto i
	}
	a2 = 0
	fh = m.G0
	cj = fh - 16
	if 174 < uint32(z) {
		goto a2
	}
	aj = z
a3:
	if aj == 0 {
		cn = a2
		goto w
	}
	fi = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(fi) <= uint32(aj) {
		cn = a2
		goto w
	}
	ck = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = ck
	dE = ck + 20
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(ck+16))))
	if fj&1 == 0 {
		goto a4
	}
	cl = dE
a5:
	dF = int32(uint32(aj) >> 9)
	fl = *(*int32)(unsafe.Add(a, uint32(cl)))
	if uint32(fl) <= uint32(dF) {
		a3 = a2
		goto x
	}
	fm = *(*int32)(unsafe.Add(a, uint32(cl+4)))
	cm = *(*int32)(unsafe.Add(a, uint32(fm+dF<<2)))
	if cm == 0 {
		a3 = a2
		goto x
	}
	dG = cm + 20
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(cm+16))))
	if fn&1 == 0 {
		goto a6
	}
	dH = dG
a7:
	a3 = dH + aj&511<<3 + 8
x:
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = cj + 12
	if a3 == 0 {
		goto a8
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	cn = fp
w:
	a4 = cn
a9:
	if a4 == 0 {
		a5 = ai
		goto i
	}
	co = a4 + 16
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+1)))
	if fq&32 != 0 {
		goto ba
	}
	dI = co
bb:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	if fs == 95 {
		ak = a1
		al = j
		goto b
	}
	a5 = co
i:
	dJ = *(*int32)(unsafe.Add(a, uint32(y+144)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dJ
	*(*int32)(unsafe.Add(a, uint32(j))) = dJ
	ft = *(*int32)(unsafe.Add(a, uint32(y+40)))
	cp = *(*int32)(unsafe.Add(a, uint32(y+36)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ft - cp
	fu = *(*int32)(unsafe.Add(a, uint32(y+48)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = fu - cp
	dK = cp
	dL = a5
	goto aj
a2:
	aj = int32(uint32(z) >> 4)
	goto a3
a4:
	fk = *(*int32)(unsafe.Add(a, uint32(dE)))
	cl = fk
	goto a5
a6:
	fo = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = fo
	goto a7
a8:
	a4 = 0
	goto a9
ba:
	fr = *(*int32)(unsafe.Add(a, uint32(co)))
	dI = fr
	goto bb
ak:
	m.StepsLeft = b - 1
	Fn7851(m, y, j, 25268150)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		a6 = y
		a7 = z
		a8 = dK
		a9 = dL
		ba = dA
		bb = a1
		bc = dB
		bd = j
		be = dC
		bf = 3
		goto c
	}
	goto al
am:
	dM = ak
	goto an
ao:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
}
func Fn8242(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, a4, a5, a6, a7, a8, av, a9, ba, aj, W, bb, bc, bd, be, bf int32
	var bg, bh, c, bi, aw, bj, bk, bl, j, bm, bn, ax, bo, o, bp, bq int32
	var br, bs, bt, bu, ak, bv, bw, bx, al, am, X, by, bz, bA, bB, bC int32
	var bD, bE, an, bF, ay, bG, bH, Y, bI, az, bJ, bK, aA, aB, bL, bM int32
	var bN, bO, bP, bQ, ao, bR, bS, bT, aC, bU, p, bV, bW, aD, bX, bY int32
	var bZ, b0, b1, b2, b3, g, b4, b5, b6, b7, b8, b9, ca, ap, cb, aE int32
	var cc, cd, ce, q, aF, Z, aG, cf, aH, cg, ch, ci, aI, cj, ck, aJ int32
	var cl, cm, cn, co, cp, aK, cq, cr, cs, ct, cu, cv, cw, r, aL, k int32
	var cx, aa, ab, cy, cz, cA, cB, cC, cD, aM, cE, cF, aq, ac, cG, cH int32
	var cI, cJ, cK, cL, cM, ar, cN, aN, cO, cP, as, cQ, aO, aP, cR, aQ int32
	var aR, cS, cT, cU, cV, cW, cX, aS, cY, cZ, c0, c1, c2, c3, s, c4 int32
	var aT, c5, c6, t, c7, c8, c9, da, u, db, dc, dd, v, de, df, dg int32
	var dh, w, di, dj, dk, x, dl, dm, dn, do, y, dp, dq, dr, z, ds int32
	var dt, du, dv, A, dw, dx, dy, B, dz, aU, dA, dB, dC, C, dD, dE int32
	var dF, D, dG, dH, dI, dJ, E, dK, dL, dM, F, dN, aV, dO, dP, dQ int32
	var G, dR, aW, dS, dT, H, dU, dV, dW, dX, I, dY, dZ, d0, J, d1 int32
	var aX, d2, d3, d4, K, d5, d6, d7, L, d8, aY, d9, ea, eb, N, ec int32
	var ed, ee, O, ef, eg, eh, ei, P, ej, ek, el, ad, em, en, eo, ae int32
	var ep, eq, er, es, et, Q, eu, ev, ew, ex, ey, h, af, ag, aZ, at int32
	var ez, eA, eB, eC, eD, eE, eF, l, eG, eH, i, eI, a0, eJ, eK, n int32
	var eL, a1, eM, eN, eO, eP, ah, eQ, eR, eS, au, eT, a2, eU, R, S int32
	var T, U, eV, eW, eX, eY, eZ, e0, V, e1, e2, e3, e4, d, e, f int32
	var e5, e6, e7, e8, e9, fa, a3, fb, fc, fd int32
	ai = 0
	a4 = m.G1
	if a4 == 2 {
		goto m
	}
	aj = ai
	W = ai
n:
	bb = m.G1
	if bb == 2 {
		goto o
	}
	c = ai
p:
	bi = m.G1
	aw = 0
	if base.B2i32(bi == aw)|base.B2i32(c == aw) != 0 {
		goto q
	}
r:
	bk = m.G1
	if bk == 0 {
		goto s
	}
	j = aj
t:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(c == 1) != 0 {
		goto u
	}
	o = W
v:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(c == 2) != 0 {
		goto w
	}
	p = j
x:
	bV = m.G1
	if bV == 0 {
		goto y
	}
z:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(c == 3) != 0 {
		goto A
	}
B:
	cw = m.G1
	if cw == 0 {
		goto C
	}
	aa = p
	ab = o
D:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(c == 4) != 0 {
		goto E
	}
F:
	c2 = m.G1
	if c2 == 0 {
		goto G
	}
	s = aa
H:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(c == 5) != 0 {
		goto I
	}
	t = ab
J:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(c == 6) != 0 {
		goto K
	}
L:
	c9 = m.G1
	if c9 == 0 {
		goto M
	}
	u = s
N:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(c == 7) != 0 {
		goto O
	}
	v = t
P:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(c == 8) != 0 {
		goto Q
	}
R:
	dg = m.G1
	if dg == 0 {
		goto S
	}
	w = u
T:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(c == 9) != 0 {
		goto U
	}
	x = v
V:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(c == 10) != 0 {
		goto W
	}
X:
	dn = m.G1
	if dn == 0 {
		goto Y
	}
	y = w
Z:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(c == 11) != 0 {
		goto aa
	}
	z = x
ab:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(c == 12) != 0 {
		goto ac
	}
ad:
	du = m.G1
	if du == 0 {
		goto ae
	}
	A = y
af:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(c == 13) != 0 {
		goto ag
	}
	B = z
ah:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(c == 14) != 0 {
		goto ai
	}
aj:
	dB = m.G1
	if dB == 0 {
		goto ak
	}
	C = A
al:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(c == 15) != 0 {
		goto am
	}
	D = B
an:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(c == 16) != 0 {
		goto ao
	}
ap:
	dI = m.G1
	if dI == 0 {
		goto aq
	}
	E = C
ar:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(c == 17) != 0 {
		goto as
	}
	F = D
at:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(c == 18) != 0 {
		goto au
	}
av:
	dP = m.G1
	if dP == 0 {
		goto aw
	}
	G = E
ax:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(c == 19) != 0 {
		goto ay
	}
	H = F
az:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(c == 20) != 0 {
		goto aA
	}
aB:
	dW = m.G1
	if dW == 0 {
		goto aC
	}
	I = G
aD:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(c == 21) != 0 {
		goto aE
	}
	J = H
aF:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(c == 22) != 0 {
		goto aG
	}
aH:
	d3 = m.G1
	if d3 == 0 {
		goto aI
	}
	K = I
aJ:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(c == 23) != 0 {
		goto aK
	}
	L = J
aL:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(c == 24) != 0 {
		goto aM
	}
aN:
	ea = m.G1
	if ea == 0 {
		goto aO
	}
	N = K
aP:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(c == 25) != 0 {
		goto aQ
	}
	O = L
aR:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(c == 26) != 0 {
		goto aS
	}
aT:
	eh = m.G1
	if eh == 0 {
		goto aU
	}
	P = N
aV:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(c == 27) != 0 {
		goto aW
	}
	ad = O
aX:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(c == 28) != 0 {
		goto aY
	}
aZ:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(c == 29) != 0 {
		goto a0
	}
a1:
	m.StepsLeft = b
	return
m:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 8
	a8 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(av)))
	ba = *(*int32)(unsafe.Add(a, uint32(av)+4))
	aj = a9
	W = ba
	goto n
a:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = f
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = d
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = e
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 8
	m.StepsLeft = b
	return
o:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	c = bh
	goto p
q:
	m.StepsLeft = b - 1
	Fn5787(m, 28518780)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		d = aj
		e = W
		f = 0
		goto a
	}
	goto r
s:
	bl = *(*int32)(unsafe.Add(a, _consts[78]))
	j = bl
	goto t
u:
	m.StepsLeft = b - 1
	bn = Fn10027(m, 25252541, 7)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bo = m.G1
	if bo == ax {
		d = j
		e = W
		f = ax
		goto a
	}
	o = bn
	goto v
w:
	bq = m.G1
	if bq == 2 {
		goto a2
	}
	al = j
	am = o
	X = j
a3:
	by = m.G1
	if by == 2 {
		goto a4
	}
	an = 0
a5:
	bF = m.G1
	ay = 0
	if base.B2i32(bF == ay)|base.B2i32(an == ay) != 0 {
		goto a6
	}
	Y = X
a7:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(an == 1) != 0 {
		goto a8
	}
a9:
	bK = m.G1
	if bK == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bU = m.G1
	if bU == 1 {
		d = j
		e = o
		f = 2
		goto a
	}
	p = aC
	goto x
a2:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 12
	bu = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(ak)))
	bw = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	al = bv
	am = bw
	X = bx
	goto a3
g:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aB
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = al
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aA
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 12
	aC = 0
	goto f
a4:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	an = bE
	goto a5
a6:
	m.StepsLeft = b - 1
	bG = Fn4453(m, al, am, X)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		aA = X
		aB = 0
		goto g
	}
	Y = bG
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn11152(m, Y)
	a = m.M
	b = m.StepsLeft
	az = 1
	bJ = m.G1
	if bJ == az {
		aA = Y
		aB = az
		goto g
	}
	goto a9
ba:
	aC = Y
	goto f
y:
	*(*int32)(unsafe.Add(a, _consts[79])) = p
	goto z
A:
	aD = 0
	bX = m.G1
	if bX == 2 {
		goto bb
	}
	g = p
bc:
	b4 = m.G1
	if b4 == 2 {
		goto bd
	}
	ap = aD
be:
	cb = m.G1
	if cb != 0 {
		goto bf
	}
	aE = base.B2i32(g == 0)
bg:
	cc = m.G1
	if cc == 0 {
		goto bh
	}
bi:
	cf = m.G1
	aH = 0
	if base.B2i32(cf == aH)|base.B2i32(ap == aH) != 0 {
		goto bj
	}
bk:
	ch = m.G1
	if ch == 0 {
		goto h
	}
d:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(ap == 1) != 0 {
		goto bl
	}
bm:
	ck = m.G1
	if ck == 0 {
		goto bn
	}
h:
	cv = m.G1
	if cv == 1 {
		d = p
		e = o
		f = 3
		goto a
	}
	goto B
bb:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	g = b3
	goto bc
i:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aJ
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aK = 4
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + aK
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = g
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + aK
	goto h
bd:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	ap = ca
	goto be
bf:
	aE = aD
	goto bg
bh:
	if aE != 0 {
		goto d
	}
	if g&3 != 0 {
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	if cd&31 != 2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g+68))) = -1
	ce = *(*int32)(unsafe.Add(a, uint32(g)))
	q = ce
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = q | 131072
	if q != aF {
		goto bp
	}
bq:
	goto bi
bp:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if q == Z {
		goto br
	}
	aG = Z
bs:
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if q != Z {
		q = Z
		goto bo
	}
	goto bq
br:
	aG = aF
	goto bs
bj:
	m.StepsLeft = b - 1
	Fn4422(m, g, 5049, -1)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aJ = 0
		goto i
	}
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn5102(m, g, 2)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cj = m.G1
	if cj == aI {
		aJ = aI
		goto i
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	r = *(*int32)(unsafe.Add(a, _consts[79]))
	if r == 0 {
		goto j
	}
	if r&3 != 0 {
		goto j
	}
	k = r + 4
c:
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = cx
	ab = k
	goto D
j:
	switch r {
	case 0:
		k = 28518452
		goto c
	default:
	case 2:
		goto bt
	case 6:
		goto bu
	}
	if r&1 != 0 {
		goto bv
	}
	aL = 28520028
bw:
	k = aL
	goto c
bu:
	k = 28518448
	goto c
bt:
	k = 28518444
	goto c
bv:
	aL = 28518380
	goto bw
E:
	cz = m.G1
	if cz == 2 {
		goto bx
	}
	aq = aa
	ac = 25172560
by:
	cG = m.G1
	if cG == 2 {
		goto bz
	}
	ar = 0
bA:
	cN = m.G1
	aN = 0
	if base.B2i32(cN == aN)|base.B2i32(ar == aN) != 0 {
		goto bB
	}
	as = ac
bC:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(ar == 1) != 0 {
		goto bD
	}
k:
	c1 = m.G1
	if c1 == 1 {
		d = aa
		e = ab
		f = 4
		goto a
	}
	goto F
bx:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 8
	cD = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(aM)))
	cF = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aq = cE
	ac = cF
	goto by
l:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = aR
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aq
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aQ
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 8
	goto k
bz:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	ar = cM
	goto bA
bB:
	m.StepsLeft = b - 1
	cO = Fn10028(m, ac)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		aQ = ac
		aR = 0
		goto l
	}
	as = cO
	goto bC
bD:
	aO = 0
	m.StepsLeft = b - 1
	Fn10996(m, aq, as, 7, aO, aO)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cR = m.G1
	if cR == aP {
		aQ = as
		aR = aP
		goto l
	}
	goto k
G:
	c3 = *(*int32)(unsafe.Add(a, _consts[79]))
	s = c3
	goto H
I:
	aT = 5
	m.StepsLeft = b - 1
	c5 = Fn10027(m, 25266642, aT)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		d = s
		e = ab
		f = aT
		goto a
	}
	t = c5
	goto J
K:
	m.StepsLeft = b - 1
	Fn4500(m, s, t, 3934, 0)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		d = s
		e = t
		f = 6
		goto a
	}
	goto L
M:
	da = *(*int32)(unsafe.Add(a, _consts[79]))
	u = da
	goto N
O:
	m.StepsLeft = b - 1
	dc = Fn10027(m, 25222269, 3)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		d = u
		e = t
		f = 7
		goto a
	}
	v = dc
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4500(m, u, v, 3935, 0)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		d = u
		e = v
		f = 8
		goto a
	}
	goto R
S:
	dh = *(*int32)(unsafe.Add(a, _consts[79]))
	w = dh
	goto T
U:
	m.StepsLeft = b - 1
	dj = Fn10027(m, 25241139, 4)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		d = w
		e = v
		f = 9
		goto a
	}
	x = dj
	goto V
W:
	m.StepsLeft = b - 1
	Fn4500(m, w, x, 3936, -1)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		d = w
		e = x
		f = 10
		goto a
	}
	goto X
Y:
	do = *(*int32)(unsafe.Add(a, _consts[79]))
	y = do
	goto Z
aa:
	m.StepsLeft = b - 1
	dq = Fn10027(m, 25198809, 15)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		d = y
		e = x
		f = 11
		goto a
	}
	z = dq
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4500(m, y, z, 3937, 0)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		d = y
		e = z
		f = 12
		goto a
	}
	goto ad
ae:
	dv = *(*int32)(unsafe.Add(a, _consts[79]))
	A = dv
	goto af
ag:
	m.StepsLeft = b - 1
	dx = Fn10027(m, 25185836, 18)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		d = A
		e = z
		f = 13
		goto a
	}
	B = dx
	goto ah
ai:
	aU = 1
	m.StepsLeft = b - 1
	Fn4500(m, A, B, 3938, aU)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == aU {
		d = A
		e = B
		f = 14
		goto a
	}
	goto aj
ak:
	dC = *(*int32)(unsafe.Add(a, _consts[79]))
	C = dC
	goto al
am:
	m.StepsLeft = b - 1
	dE = Fn10027(m, 25184843, 18)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		d = C
		e = B
		f = 15
		goto a
	}
	D = dE
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4500(m, C, D, 3939, 2)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		d = C
		e = D
		f = 16
		goto a
	}
	goto ap
aq:
	dJ = *(*int32)(unsafe.Add(a, _consts[79]))
	E = dJ
	goto ar
as:
	m.StepsLeft = b - 1
	dL = Fn10027(m, 25331167, 23)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		d = E
		e = D
		f = 17
		goto a
	}
	F = dL
	goto at
au:
	aV = 1
	m.StepsLeft = b - 1
	Fn4500(m, E, F, 3940, aV)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == aV {
		d = E
		e = F
		f = 18
		goto a
	}
	goto av
aw:
	dQ = *(*int32)(unsafe.Add(a, _consts[79]))
	G = dQ
	goto ax
ay:
	aW = 19
	m.StepsLeft = b - 1
	dS = Fn10027(m, 25193492, aW)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		d = G
		e = F
		f = aW
		goto a
	}
	H = dS
	goto az
aA:
	m.StepsLeft = b - 1
	Fn4500(m, G, H, 3941, 0)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		d = G
		e = H
		f = 20
		goto a
	}
	goto aB
aC:
	dX = *(*int32)(unsafe.Add(a, _consts[79]))
	I = dX
	goto aD
aE:
	m.StepsLeft = b - 1
	dZ = Fn10027(m, 25185755, 22)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		d = I
		e = H
		f = 21
		goto a
	}
	J = dZ
	goto aF
aG:
	aX = 1
	m.StepsLeft = b - 1
	Fn4500(m, I, J, 3942, aX)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == aX {
		d = I
		e = J
		f = 22
		goto a
	}
	goto aH
aI:
	d4 = *(*int32)(unsafe.Add(a, _consts[79]))
	K = d4
	goto aJ
aK:
	m.StepsLeft = b - 1
	d6 = Fn10027(m, 25331115, 27)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		d = K
		e = J
		f = 23
		goto a
	}
	L = d6
	goto aL
aM:
	aY = 1
	m.StepsLeft = b - 1
	Fn4500(m, K, L, 3943, aY)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == aY {
		d = K
		e = L
		f = 24
		goto a
	}
	goto aN
aO:
	eb = *(*int32)(unsafe.Add(a, _consts[79]))
	N = eb
	goto aP
aQ:
	m.StepsLeft = b - 1
	ed = Fn10027(m, 25215346, 8)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		d = N
		e = L
		f = 25
		goto a
	}
	O = ed
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn4500(m, N, O, 3944, 0)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		d = N
		e = O
		f = 26
		goto a
	}
	goto aT
aU:
	ei = *(*int32)(unsafe.Add(a, _consts[79]))
	P = ei
	goto aV
aW:
	m.StepsLeft = b - 1
	ek = Fn10027(m, 25232535, 15)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		d = P
		e = O
		f = 27
		goto a
	}
	ad = ek
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn4500(m, P, ad, 3945, 0)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		d = P
		e = ad
		f = 28
		goto a
	}
	goto aZ
a0:
	ae = 0
	ep = m.G1
	if ep == 2 {
		goto bE
	}
	h = 25252533
	af = 3946
	ag = ae
	aZ = ae
	at = ae
bF:
	ez = m.G1
	if ez == 2 {
		goto bG
	}
	l = ae
bH:
	eG = m.G1
	if eG == 0 {
		goto bI
	}
	i = aZ
bJ:
	eI = m.G1
	a0 = 0
	if base.B2i32(eI == a0)|base.B2i32(l == a0) != 0 {
		goto bK
	}
	n = at
bL:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(l == 1) != 0 {
		goto bM
	}
bN:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(l == 2) != 0 {
		goto bO
	}
	ah = i
bP:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(l == 3) != 0 {
		goto bQ
	}
	au = h
bR:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(l == 4) != 0 {
		goto bS
	}
e:
	e4 = m.G1
	if e4 == 1 {
		d = P
		e = ad
		f = 29
		goto a
	}
	goto a1
bE:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 20
	et = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(Q)))
	ev = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	h = eu
	af = ey
	ag = ev
	aZ = ew
	at = ex
	goto bF
b:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = U
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(V))) = R
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = T
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 20
	goto e
bG:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	l = eF
	goto bH
bI:
	eH = *(*int32)(unsafe.Add(a, _consts[80]))
	i = eH
	goto bJ
bK:
	m.StepsLeft = b - 1
	eJ = Fn10028(m, h)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		R = h
		S = i
		T = at
		U = 0
		goto b
	}
	n = eJ
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn10995(m, i, n, af, ag, 2)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	eM = m.G1
	if eM == a1 {
		R = h
		S = i
		T = n
		U = a1
		goto b
	}
	goto bN
bO:
	m.StepsLeft = b - 1
	eO = Fn4464(m, i, 0, 10)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		R = h
		S = i
		T = n
		U = 2
		goto b
	}
	ah = eO
	goto bP
bQ:
	m.StepsLeft = b - 1
	eR = Fn10028(m, h)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		R = h
		S = ah
		T = n
		U = 3
		goto b
	}
	au = eR
	goto bR
bS:
	a2 = 1
	m.StepsLeft = b - 1
	Fn10995(m, ah, au, af, ag, a2)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == a2 {
		R = au
		S = ah
		T = n
		U = 4
		goto b
	}
	goto e
	goto e
}
func Fn8354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, dL, dM, dN, dO, dP, t, dQ, dR, dS, dT, dU, C, D, bJ, w int32
	var bK, dV, dW, dX, dY, dZ, d0, d1, f, d2, d3, bL, c, Q, d4, bM int32
	var d5, bN, bO, d, aB, e, d6, d7, bP, bQ, d8, aC, bR, bS, d9, bT int32
	var aD, bU, ea, aE, bV, bW, eb, aF, ec, bX, R, x, ed, bY, aG, ee int32
	var ef, eg, eh, ei, S, ej, ek, el, em, aH, E, bZ, b0, en, eo, ep int32
	var eq, er, es, et, b1, eu, ev, aI, ew, T, aJ, U, ex, b2, ey, ez int32
	var aK, eA, b3, b4, eB, eC, eD, eE, eF, eG, V, eH, eI, eJ, b5, eK int32
	var W, eL, b6, aL, b7, b8, eM, aM, b9, ca, eN, cb, cc, aN, cd, ce int32
	var eO, cf, cg, aO, ch, ci, eP, cj, ck, X, cl, q, aP, cm, cn, eQ int32
	var co, cp, aQ, cq, cr, eR, cs, ct, Y, cu, r, aR, cv, aS, eS, aT int32
	var cw, aU, aV, aW, F, G, eT, cx, eU, eV, eW, eX, eY, aX, eZ, e0 int32
	var e1, H, aY, cy, e2, e3, e4, e5, e6, e7, e8, aZ, e9, fa, Z, cz int32
	var fb, cA, cB, fc, fd, fe, ff, a0, fg, cC, fh, fi, cD, cE, fj, fk int32
	var fl, fm, fn, fo, a1, fp, fq, fr, cF, fs, ft, aa, ab, fu, ac, fv int32
	var ad, fw, fx, fy, fz, fA, I, fB, fC, fD, fE, fF, a2, ae, cG, a3 int32
	var cH, fG, fH, fI, fJ, fK, fL, fM, a4, fN, cI, a5, a6, a7, fO, cJ int32
	var fP, fQ, y, fR, cK, fS, fT, cL, a8, fU, cM, fV, fW, cN, cO, cP int32
	var fX, fY, fZ, f0, f1, f2, J, f3, f4, f5, cQ, f6, af, f7, f8, f9 int32
	var ga, gb, gc, cR, gd, ge, ag, a9, gf, gg, gh, gi, gj, gk, gl, ba int32
	var gm, cS, gn, gp, bb, gq, cT, gr, gs, cU, cV, gt, gu, gv, gw, gx int32
	var gy, cW, gz, gA, gB, gC, gD, ah, bc, bd, be, gE, cX, gF, gG, gH int32
	var gI, gJ, bf, gK, gL, gM, ai, bg, bh, gN, gO, gP, gQ, gR, gS, gT int32
	var bi, gU, cY, gV, gW, bj, gX, cZ, gY, gZ, c0, c1, g0, g1, g2, g3 int32
	var g4, g5, bk, g6, g7, g8, g9, ha, aj, c2, ak, c3, hb, hc, hd, al int32
	var K, he, am, hf, hg, hh, hi, hj, L, hk, hl, hm, hn, ho, bl, an int32
	var c4, bm, c5, hp, hq, hr, hs, ht, hu, hv, bn, hw, c6, bo, bp, bq int32
	var hx, c7, hy, hz, z, hA, c8, hB, hC, c9, br, hD, da, hE, hF, db int32
	var dc, dd, hG, hH, hI, hJ, hK, hL, N, hM, hN, hO, de, hP, ao, hQ int32
	var hR, hS, hT, hU, hV, df, hW, hX, ap, bs, hY, hZ, h0, h1, h2, h3 int32
	var h4, bt, h5, dg, h6, h7, bu, h8, dh, h9, ia, di, dj, ib, ic, id int32
	var ie, ig, ih, dk, ii, ij, ik, il, im, bv, bw, bx, by, in, aq, ar int32
	var O, u, io, bz, dl, dm, ip, dn, P, bA, iq, ir, as, is, it, iu int32
	var iv, iw, at, ix, iy, iz, do, dp, dq, iA, iB, iC, iD, iE, iF, iG int32
	var bB, iH, iI, bC, dr, iJ, au, av, bD, iK, ds, iL, iM, s, iN, bE int32
	var iO, iP, iQ, dt, iR, iS, du, dv, dw, iT, iU, iV, iW, iX, iY, aw int32
	var iZ, i0, i1, dx, i2, bF, i3, dy, i4, ax, bG, bH, i5, i6, i7, dz int32
	var dA, i8, g, h, i, j, k, i9, ja, jb, jc, jd, je, v, jf, jg int32
	var jh int32
	var ji, l, dB, A, ay, jj, bI, dC, n float64
	var jk, o, dD, dE, dF, jl, dG, dH, dI, az, dJ, dK, B, p int64
	aA = 0
	dL = m.G1
	if dL == 2 {
		goto t
	}
	C = l0
	D = l1
	bJ = l2
	w = aA
	bK = aA
	l = float64(0)
	o = 0
u:
	dV = m.G1
	if dV == 2 {
		goto v
	}
	f = aA
w:
	d2 = m.G1
	if d2 == 0 {
		goto x
	}
	c = bJ
	Q = bK
y:
	d4 = m.G1
	if d4 == 0 {
		goto z
	}
	d = C
	aB = D
	e = Q
A:
	d6 = m.G1
	if d6 == 0 {
		goto B
	}
	aD = aB
	bU = w
C:
	ea = m.G1
	if ea == 0 {
		goto D
	}
	R = aD
	x = bU
E:
	ed = m.G1
	bY = 0
	if base.B2i32(ed == bY)|base.B2i32(f == bY) != 0 {
		goto F
	}
	W = R
G:
	eL = m.G1
	if eL == 0 {
		goto H
	}
	b7 = W
	b8 = x
I:
	eM = m.G1
	if eM == 0 {
		goto J
	}
	F = b7
	G = b8
e:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(f == 1) != 0 {
		goto K
	}
L:
	ft = m.G1
	if ft == 0 {
		goto M
	}
	aa = F
	ab = G
N:
	fu = m.G1
	if fu == 0 {
		goto O
	}
	ac = d
P:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(f == 2) != 0 {
		goto Q
	}
	af = ac
R:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(f == 3) != 0 {
		goto S
	}
T:
	gD = m.G1
	if gD == 0 {
		goto U
	}
	ah = af
	bc = aa
	bd = ab
	be = e
V:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(f == 4) != 0 {
		goto W
	}
X:
	ha = m.G1
	if ha == 0 {
		goto Y
	}
	aj = ah
	c2 = bc
	ak = bd
	c3 = be
Z:
	hb = m.G1
	if hb == 0 {
		goto aa
	}
	al = c2
	K = c3
ab:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(f == 5) != 0 {
		goto ac
	}
	ao = aj
ad:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(f == 6) != 0 {
		goto ae
	}
af:
	im = m.G1
	if im == 0 {
		goto ag
	}
	bv = ao
	bw = al
	bx = ak
	by = K
g:
	in = m.G1
	if in != 0 {
		goto ah
	}
	dJ = 1000000000
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dJ
	dK = dJ
	dB = float64(1000)
ai:
	aq = bv
	ar = bw
	O = bx
	u = by
	B = dK
	A = dB
f:
	io = m.G1
	if io == 0 {
		goto aj
	}
	P = aq
	bA = ar
ak:
	iq = m.G1
	if iq == 0 {
		goto al
	}
	ay = A
am:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(f == 7) != 0 {
		goto an
	}
	bF = P
ao:
	i3 = m.G1
	if i3 == 0 {
		dA = bF
		goto ap
	}
	dy = bF
	dC = ay
aq:
	i4 = m.G1
	if i4 == 0 {
		goto ar
	}
	ax = dy
	bG = bA
	bH = O
as:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(f == 8) != 0 {
		goto at
	}
	dz = ax
au:
	dA = dz
ap:
	i8 = m.G1
	if i8 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 36
	dP = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(t)))
	dR = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ji = *(*float64)(unsafe.Add(a, uint32(t)+20))
	jk = *(*int64)(unsafe.Add(a, uint32(t)+28))
	dU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	C = dQ
	D = dU
	bJ = dR
	w = dS
	bK = dT
	l = ji
	o = jk
	goto u
a:
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = k
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 4
	je = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = j
	*(*float64)(unsafe.Add(a, uint32(v)+20)) = n
	*(*int64)(unsafe.Add(a, uint32(v)+28)) = p
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 36
	m.StepsLeft = b
	return 0
v:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	f = d1
	goto w
x:
	d3 = m.G0
	bL = d3 - 96
	m.G0 = bL
	c = bL
	Q = base.B2i32(uint32(C-3) <= 4294967293)
	goto y
z:
	if Q != 0 {
		ah = C
		bc = D
		bd = w
		be = Q
		goto V
	}
	bM = 2
	if C == bM {
		goto aw
	}
	bN = bM
ax:
	bO = *(*int32)(unsafe.Add(a, uint32(D)))
	d = bO
	aB = base.B2i32(bO&255 == 14)
	e = bN
	goto A
aw:
	d5 = *(*int32)(unsafe.Add(a, uint32(D+4)))
	bN = d5
	goto ax
B:
	if aB == 0 {
		goto ay
	}
az:
	aC = *(*int32)(unsafe.Add(a, _consts[81]))
	bR = 0
	bS = base.B2i32(aC&1 == bR)
	if bS == bR {
		goto aA
	}
	m.StepsLeft = b - 1
	d9 = Fn10035(m, aC)
	a = m.M
	b = m.StepsLeft
	bT = d9
aB:
	aD = base.B2i32(bT != d)
	bU = bS
	goto C
ay:
	d7 = base.B2i32(d == 0)
	if d == 0 {
		F = d7
		G = w
		goto e
	}
	bP = d & 3
	if bP != 0 {
		F = bP
		G = w
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	d8 = base.B2i32(bQ&31 != 20)
	if bQ&31 != 20 {
		F = d8
		G = w
		goto e
	}
	goto az
aA:
	bT = aC<<8 | 14
	goto aB
D:
	if aD != 0 {
		goto aC
	}
	bX = 28457844
aD:
	R = bX
	x = c + 32
	goto E
aC:
	aE = *(*int32)(unsafe.Add(a, _consts[82]))
	bV = 0
	bW = base.B2i32(aE&1 == bV)
	if bW == bV {
		goto aE
	}
	m.StepsLeft = b - 1
	eb = Fn10035(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = eb
aF:
	ec = base.B2i32(aF != d)
	if aF != d {
		b7 = ec
		b8 = bW
		goto I
	}
	bX = 28457840
	goto aD
aE:
	aF = aE<<8 | 14
	goto aF
F:
	aG = 0
	ee = m.G1
	if ee == 2 {
		goto aG
	}
	aH = R
	E = x
	bZ = aG
	b0 = aG
aH:
	en = m.G1
	if en == 2 {
		goto aI
	}
	b1 = aG
aJ:
	eu = m.G1
	if eu == 0 {
		goto aK
	}
	T = aH
	aJ = bZ
	U = b0
aL:
	ex = m.G1
	b2 = 0
	if base.B2i32(ex == b2)|base.B2i32(b1 == b2) != 0 {
		goto aM
	}
	aK = T
aN:
	eA = m.G1
	if eA == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eK = m.G1
	if eK == 1 {
		g = d
		h = R
		i = x
		j = e
		n = l
		p = o
		k = 0
		goto a
	}
	W = b5
	goto G
aG:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 16
	ei = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(S)))
	ek = *(*int32)(unsafe.Add(a, uint32(S)+4))
	el = *(*int32)(unsafe.Add(a, uint32(S)+8))
	em = *(*int32)(unsafe.Add(a, uint32(S)+12))
	aH = ej
	E = ek
	bZ = em
	b0 = el
	goto aH
aP:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = 0
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(V))) = T
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aJ
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 16
	b5 = 0
	goto h
aI:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	b1 = et
	goto aJ
aK:
	ev = m.G0
	aI = ev - 16
	m.G0 = aI
	ew = *(*int32)(unsafe.Add(a, uint32(aH)))
	T = ew
	aJ = aI + 8
	U = aI
	goto aL
aM:
	m.StepsLeft = b - 1
	ey = Fn12525(m, T, aJ)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		goto aP
	}
	aK = ey
	goto aN
aO:
	if aK != 0 {
		goto aQ
	}
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = b3
	dD = *(*int64)(unsafe.Add(a, uint32(U)+8))
	dE = 1000000000
	dF = base.I64_div_u_s(dD, dE)
	*(*int64)(unsafe.Add(a, uint32(E))) = dF
	jl = dD - dF*dE
	*(*uint32)(unsafe.Add(a, uint32(E)+8)) = uint32(jl)
	b4 = b3
aR:
	m.G0 = U + 16
	b5 = b4
	goto h
aQ:
	*(*int32)(unsafe.Add(a, _consts[12])) = aK
	b4 = -1
	goto aR
H:
	b6 = base.B2i32(W == -1)
	if W == -1 {
		aj = d
		c2 = b6
		ak = x
		c3 = e
		goto Z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aL
	dG = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = dG
	dH = 1000000000
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dH
	aq = aL
	ar = b6
	O = x
	u = e
	B = dH
	A = base.F64_add(base.F64_mul(base.F64_convert_i64_s(dG), float64(1e+09)), base.F64_convert_i32_s(aL))
	goto f
J:
	aM = *(*int32)(unsafe.Add(a, _consts[83]))
	b9 = 0
	ca = base.B2i32(aM&1 == b9)
	if ca == b9 {
		goto aS
	}
	m.StepsLeft = b - 1
	eN = Fn10035(m, aM)
	a = m.M
	b = m.StepsLeft
	cb = eN
aT:
	cc = base.B2i32(cb != d)
	if cc == 0 {
		goto aU
	}
	aN = *(*int32)(unsafe.Add(a, _consts[84]))
	cd = 0
	ce = base.B2i32(aN&1 == cd)
	if ce == cd {
		goto aV
	}
	m.StepsLeft = b - 1
	eO = Fn10035(m, aN)
	a = m.M
	b = m.StepsLeft
	cf = eO
aW:
	cg = base.B2i32(cf != d)
	if cg == 0 {
		goto aX
	}
	aO = *(*int32)(unsafe.Add(a, _consts[85]))
	ch = 0
	ci = base.B2i32(aO&1 == ch)
	if ci == ch {
		goto aY
	}
	m.StepsLeft = b - 1
	eP = Fn10035(m, aO)
	a = m.M
	b = m.StepsLeft
	cj = eP
aZ:
	ck = base.B2i32(cj != d)
	if ck == 0 {
		goto a0
	}
	aP = *(*int32)(unsafe.Add(a, _consts[86]))
	cm = 0
	cn = base.B2i32(aP&1 == cm)
	if cn == cm {
		goto a1
	}
	m.StepsLeft = b - 1
	eQ = Fn10035(m, aP)
	a = m.M
	b = m.StepsLeft
	co = eQ
a2:
	cp = base.B2i32(co != d)
	if cp == 0 {
		goto a3
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[87]))
	cq = 0
	cr = base.B2i32(aQ&1 == cq)
	if cr == cq {
		goto a4
	}
	m.StepsLeft = b - 1
	eR = Fn10035(m, aQ)
	a = m.M
	b = m.StepsLeft
	cs = eR
a5:
	ct = base.B2i32(cs != d)
	if ct == 0 {
		goto a6
	}
	aR = *(*int32)(unsafe.Add(a, _consts[88]))
	cv = 0
	aS = base.B2i32(aR&1 == cv)
	if aS == cv {
		goto a7
	}
	m.StepsLeft = b - 1
	eS = Fn10035(m, aR)
	a = m.M
	b = m.StepsLeft
	aT = eS
a8:
	cw = base.B2i32(aT != d)
	if aT != d {
		aa = cw
		ab = aS
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 1
	aU = d
	aV = cw
	aW = aS
	az = 1000000000
i:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = az
	aq = aU
	ar = aV
	O = aW
	u = e
	B = az
	A = float64(1)
	goto f
aS:
	cb = aM<<8 | 14
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 1000
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	bv = d
	bw = cc
	bx = ca
	by = e
	goto g
aV:
	cf = aN<<8 | 14
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 1
	dI = 1000000000
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dI
	aq = d
	ar = cg
	O = ce
	u = e
	B = dI
	A = float64(1e+09)
	goto f
aY:
	cj = aO<<8 | 14
	goto aZ
a0:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 1
	X = int32(*(*int16)(unsafe.Add(a, _consts[89])))
	if X != 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 28
	q = -1
b:
	aU = q
	aV = ck
	aW = ci
	az = base.I64_extend_i32_s(q)
	goto i
a9:
	if -2 < X {
		goto ba
	}
	switch X&255 - 1 {
	case 0:
		cl = 200809
		goto bb
	case 1:
		goto bc
	default:
	case 3:
		goto bd
	case 5, 6:
		goto be
	case 9:
		goto bf
	case 10:
		goto bg
	}
ba:
	cl = X
bb:
	q = cl
	goto b
bf:
	q = 0
	goto b
be:
	q = 1
	goto b
bg:
	q = 2147483647
	goto b
bd:
	q = 65536
	goto b
bc:
	q = 131072
	goto b
a1:
	co = aP<<8 | 14
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 1000
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	bv = d
	bw = cp
	bx = cn
	by = e
	goto g
a4:
	cs = aQ<<8 | 14
	goto a5
a6:
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 1
	Y = int32(*(*int16)(unsafe.Add(a, _consts[89])))
	if Y != 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 28
	r = -1
c:
	aU = r
	aV = ct
	aW = cr
	az = base.I64_extend_i32_s(r)
	goto i
bh:
	if -2 < Y {
		goto bi
	}
	switch Y&255 - 1 {
	case 0:
		cu = 200809
		goto bj
	case 1:
		goto bk
	default:
	case 3:
		goto bl
	case 5, 6:
		goto bm
	case 9:
		goto bn
	case 10:
		goto bo
	}
bi:
	cu = Y
bj:
	r = cu
	goto c
bn:
	r = 0
	goto c
bm:
	r = 1
	goto c
bo:
	r = 2147483647
	goto c
bl:
	r = 65536
	goto c
bk:
	r = 131072
	goto c
a7:
	aT = aR<<8 | 14
	goto a8
K:
	cx = 0
	eU = m.G1
	if eU == 2 {
		goto bp
	}
	H = d
	aY = 20
	cy = cx
bq:
	e2 = m.G1
	if e2 == 2 {
		goto br
	}
	aZ = cx
bs:
	e9 = m.G1
	fa = m.G1
	if fa != 0 {
		goto bt
	}
	Z = base.B2i32(H != 10)
bu:
	if Z != 0 {
		goto bv
	}
	cz = 1
bw:
	if cz != 0 {
		goto bx
	}
by:
	fe = m.G1
	if fe == 0 {
		goto bz
	}
	a0 = Z
bA:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(aZ == 1) != 0 {
		goto bB
	}
bC:
	fi = m.G1
	if fi == 0 {
		goto bD
	}
bE:
	cF = 1
	fs = m.G1
	if fs == cF {
		g = d
		h = F
		i = G
		j = e
		n = l
		p = o
		k = cF
		goto a
	}
	goto L
bp:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 12
	eY = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	e0 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	H = eZ
	aY = e0
	cy = e1
	goto bq
j:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = cE
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = H
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = cD
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 12
	goto bE
br:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	aZ = e8
	goto bs
bt:
	Z = cy
	goto bu
bv:
	cz = e9
	goto bw
bx:
	fb = m.G1
	cA = 0
	if base.B2i32(fb == cA)|base.B2i32(aZ == cA) != 0 {
		goto bF
	}
bG:
	fd = m.G1
	if fd == 0 {
		goto bH
	}
	goto by
bF:
	cB = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25281270, cB)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		cD = Z
		cE = cB
		goto j
	}
	goto bG
bH:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	m.StepsLeft = b - 1
	ff = Fn5143(m, H)
	a = m.M
	b = m.StepsLeft
	a0 = ff
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn5142(m, H, a0, aY)
	a = m.M
	b = m.StepsLeft
	cC = 1
	fh = m.G1
	if fh == cC {
		cD = a0
		cE = cC
		goto j
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	ac = c + 16
	goto P
Q:
	ad = 0
	fw = m.G1
	if fw == 2 {
		goto bI
	}
	a2 = 25366830
	ae = ac
	cG = ad
	a3 = ad
	cH = ad
bJ:
	fG = m.G1
	if fG == 2 {
		goto bK
	}
	a4 = ad
bL:
	fN = m.G1
	if fN == 0 {
		goto bM
	}
	a6 = cG
	a7 = cH
bN:
	fO = m.G1
	cJ = 0
	if base.B2i32(fO == cJ)|base.B2i32(a4 == cJ) != 0 {
		goto bO
	}
	y = a6
bP:
	fR = m.G1
	if fR == 0 {
		goto bQ
	}
	a8 = a3
bR:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(a4 == 1) != 0 {
		goto bS
	}
bT:
	fW = m.G1
	if fW == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f6 = m.G1
	if f6 == 1 {
		g = ac
		h = aa
		i = ab
		j = e
		n = l
		p = o
		k = 2
		goto a
	}
	af = cQ
	goto R
bI:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 20
	fA = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(I)))
	fC = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a2 = fB
	ae = fF
	cG = fC
	a3 = fD
	cH = fE
	goto bJ
l:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = cP
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(J))) = a2
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cO
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = a7
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 20
	cQ = 0
	goto k
bK:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	a4 = fM
	goto bL
bM:
	cI = m.G0
	a5 = cI - 16
	m.G0 = a5
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = ae
	a6 = cI
	a7 = a5
	goto bN
bO:
	m.StepsLeft = b - 1
	fP = Fn9592(m, 120)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		cN = a6
		cO = a3
		cP = 0
		goto l
	}
	y = fP
	goto bP
bQ:
	cK = y + 16
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if fS&32 != 0 {
		goto bV
	}
	cL = cK
bW:
	a8 = cL
	goto bR
bV:
	fT = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = fT
	goto bW
bS:
	m.StepsLeft = b - 1
	Fn9443(m, y, a8, a2, ae)
	a = m.M
	b = m.StepsLeft
	cM = 1
	fV = m.G1
	if fV == cM {
		cN = y
		cO = a8
		cP = cM
		goto l
	}
	goto bT
bU:
	m.G0 = a7 + 16
	cQ = y
	goto k
S:
	f8 = m.G1
	if f8 == 2 {
		goto bX
	}
	ag = 28
	a9 = af
bY:
	gf = m.G1
	if gf == 2 {
		goto bZ
	}
	ba = 0
b0:
	gm = m.G1
	cS = 0
	if base.B2i32(gm == cS)|base.B2i32(ba == cS) != 0 {
		goto b1
	}
	bb = ag
b2:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(ba == 1) != 0 {
		goto b3
	}
b4:
	gs = m.G1
	if gs == 0 {
		goto b5
	}
b6:
	gC = m.G1
	if gC == 1 {
		g = af
		h = aa
		i = ab
		j = e
		n = l
		p = o
		k = 3
		goto a
	}
	goto T
bX:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 8
	gc = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(cR)))
	ge = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	ag = gd
	a9 = ge
	goto bY
m:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = cV
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cU
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = a9
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 8
	goto b6
bZ:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	ba = gl
	goto b0
b1:
	m.StepsLeft = b - 1
	gn = Fn5227(m, ag, a9)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		cU = ag
		cV = 0
		goto m
	}
	bb = gn
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn5273(m, bb)
	a = m.M
	b = m.StepsLeft
	cT = 1
	gr = m.G1
	if gr == cT {
		cU = bb
		cV = cT
		goto m
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	cX = 2
	gF = m.G1
	if gF == cX {
		goto b7
	}
	ai = ah
	bg = 1
	bh = cX
b8:
	gN = m.G1
	if gN == 2 {
		goto b9
	}
	bi = 0
ca:
	gU = m.G1
	cY = 0
	if base.B2i32(gU == cY)|base.B2i32(bi == cY) != 0 {
		goto cb
	}
	bj = ai
cc:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(bi == 1) != 0 {
		goto cd
	}
ce:
	gZ = m.G1
	if gZ == 0 {
		goto cf
	}
cg:
	g9 = m.G1
	if g9 == 1 {
		g = ah
		h = bc
		i = bd
		j = be
		n = l
		p = o
		k = 4
		goto a
	}
	goto X
b7:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 12
	gJ = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(bf)))
	gL = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	ai = gK
	bg = gL
	bh = gM
	goto b8
n:
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = c1
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 4
	g5 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = c0
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bh
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 12
	goto cg
b9:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	bi = gT
	goto ca
cb:
	m.StepsLeft = b - 1
	gV = Fn10881(m, ai, bg, bh)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		c0 = ai
		c1 = 0
		goto n
	}
	bj = gV
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn5273(m, bj)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	gY = m.G1
	if gY == cZ {
		c0 = bj
		c1 = cZ
		goto n
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	hc = 28757620
	hd = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	al = hc
	K = hd
	goto ab
ac:
	am = 0
	hf = m.G1
	if hf == 2 {
		goto ch
	}
	bl = 25366830
	an = c
	c4 = am
	bm = am
	c5 = am
ci:
	hp = m.G1
	if hp == 2 {
		goto cj
	}
	bn = am
ck:
	hw = m.G1
	if hw == 0 {
		goto cl
	}
	bp = c4
	bq = c5
cm:
	hx = m.G1
	c7 = 0
	if base.B2i32(hx == c7)|base.B2i32(bn == c7) != 0 {
		goto cn
	}
	z = bp
co:
	hA = m.G1
	if hA == 0 {
		goto cp
	}
	br = bm
cq:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(bn == 1) != 0 {
		goto cr
	}
cs:
	hF = m.G1
	if hF == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hP = m.G1
	if hP == 1 {
		g = aj
		h = al
		i = ak
		j = K
		n = l
		p = o
		k = 5
		goto a
	}
	ao = de
	goto ad
ch:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 20
	hj = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = *(*int32)(unsafe.Add(a, uint32(L)))
	hl = *(*int32)(unsafe.Add(a, uint32(L)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(L)+12))
	hn = *(*int32)(unsafe.Add(a, uint32(L)+16))
	ho = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bl = hk
	an = ho
	c4 = hl
	bm = hm
	c5 = hn
	goto ci
p:
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = dd
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 4
	hL = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bl
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = dc
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = bq
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 20
	de = 0
	goto o
cj:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 4
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	bn = hv
	goto ck
cl:
	c6 = m.G0
	bo = c6 - 16
	m.G0 = bo
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = an
	bp = c6
	bq = bo
	goto cm
cn:
	m.StepsLeft = b - 1
	hy = Fn9592(m, 120)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		db = bp
		dc = bm
		dd = 0
		goto p
	}
	z = hy
	goto co
cp:
	c8 = z + 16
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if hB&32 != 0 {
		goto cu
	}
	c9 = c8
cv:
	br = c9
	goto cq
cu:
	hC = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = hC
	goto cv
cr:
	m.StepsLeft = b - 1
	Fn9443(m, z, br, bl, an)
	a = m.M
	b = m.StepsLeft
	da = 1
	hE = m.G1
	if hE == da {
		db = z
		dc = br
		dd = da
		goto p
	}
	goto cs
ct:
	m.G0 = bq + 16
	de = z
	goto o
ae:
	hR = m.G1
	if hR == 2 {
		goto cw
	}
	ap = K
	bs = ao
cx:
	hY = m.G1
	if hY == 2 {
		goto cy
	}
	bt = 0
cz:
	h5 = m.G1
	dg = 0
	if base.B2i32(h5 == dg)|base.B2i32(bt == dg) != 0 {
		goto cA
	}
	bu = ap
cB:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(bt == 1) != 0 {
		goto cC
	}
cD:
	ia = m.G1
	if ia == 0 {
		goto cE
	}
cF:
	il = m.G1
	if il == 1 {
		g = ao
		h = al
		i = ak
		j = K
		n = l
		p = o
		k = 6
		goto a
	}
	goto af
cw:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 8
	hV = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(hV)))
	hW = *(*int32)(unsafe.Add(a, uint32(df)))
	hX = *(*int32)(unsafe.Add(a, uint32(df)+4))
	ap = hW
	bs = hX
	goto cx
q:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = dj
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = di
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = bs
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 8
	goto cF
cy:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 4
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	bt = h4
	goto cz
cA:
	m.StepsLeft = b - 1
	h6 = Fn5227(m, ap, bs)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		di = ap
		dj = 0
		goto q
	}
	bu = h6
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn5273(m, bu)
	a = m.M
	b = m.StepsLeft
	dh = 1
	h9 = m.G1
	if h9 == dh {
		di = bu
		dj = dh
		goto q
	}
	goto cD
cE:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	dK = o
	dB = l
	goto ai
aj:
	bz = *(*int32)(unsafe.Add(a, _consts[90]))
	dl = 0
	dm = base.B2i32(bz&1 == dl)
	if dm == dl {
		goto cG
	}
	m.StepsLeft = b - 1
	ip = Fn10035(m, bz)
	a = m.M
	b = m.StepsLeft
	dn = ip
cH:
	P = base.B2i32(dn != u)
	bA = dm
	goto ak
cG:
	dn = bz<<8 | 14
	goto cH
al:
	if P != 0 {
		dy = P
		dC = A
		goto aq
	}
	ay = base.F64_div(base.F64_convert_i64_s(B), A)
	goto am
an:
	as = 0
	is = m.G1
	if is == 2 {
		goto cI
	}
	bI = ay
	do = as
	dp = as
	dq = as
cJ:
	iA = m.G1
	if iA == 2 {
		goto cK
	}
	bB = as
cL:
	iH = m.G1
	if iH == 0 {
		goto cM
	}
	au = do
	av = dp
	bD = dq
cN:
	iK = m.G1
	ds = 0
	if base.B2i32(iK == ds)|base.B2i32(bB == ds) != 0 {
		goto cO
	}
	s = au
cP:
	iN = m.G1
	if iN == 0 {
		goto cQ
	}
	bE = av
cR:
	iO = m.G1
	if iO == 0 {
		goto cS
	}
cT:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(bB == 1) != 0 {
		goto cU
	}
d:
	iS = m.G1
	if iS == 0 {
		goto cV
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	i2 = m.G1
	if i2 == 1 {
		g = P
		h = bA
		i = O
		j = u
		n = ay
		p = B
		k = 7
		goto a
	}
	bF = dx
	goto ao
cI:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 20
	iw = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(iw)))
	jj = *(*float64)(unsafe.Add(a, uint32(at)))
	ix = *(*int32)(unsafe.Add(a, uint32(at)+12))
	iy = *(*int32)(unsafe.Add(a, uint32(at)+16))
	iz = *(*int32)(unsafe.Add(a, uint32(at)+8))
	bI = jj
	do = iz
	dp = ix
	dq = iy
	goto cJ
s:
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = dw
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 4
	iY = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*float64)(unsafe.Add(a, uint32(aw))) = bI
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = du
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = dv
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = bD
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 20
	dx = 0
	goto r
cK:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 4
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	bB = iG
	goto cL
cM:
	iI = m.G0
	bC = iI - 16
	m.G0 = bC
	m.StepsLeft = b - 1
	dr = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = dr
	iJ = *(*int32)(unsafe.Add(a, _consts[91]))
	au = dr
	av = iJ
	bD = bC
	goto cN
cO:
	m.StepsLeft = b - 1
	iL = Fn5664(m, au, av, 4, 20)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		du = au
		dv = av
		dw = 0
		goto s
	}
	s = iL
	goto cP
cQ:
	*(*float64)(unsafe.Add(a, uint32(s+12))) = bI
	bE = base.B2i32(s == 0)
	goto cR
cS:
	if bE != 0 {
		goto d
	}
	if s&3 != 0 {
		goto d
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if iP&8 != 0 {
		goto d
	}
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn10641(m, s)
	a = m.M
	b = m.StepsLeft
	dt = 1
	iR = m.G1
	if iR == dt {
		du = s
		dv = bE
		dw = dt
		goto s
	}
	goto d
cV:
	m.G0 = bD + 16
	dx = s
	goto r
ar:
	ax = c + 80
	bG = c - -64
	bH = c + 48
	goto as
at:
	m.StepsLeft = b - 1
	i6 = Fn8370(m, ax, bG, bH, u)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		g = ax
		h = bG
		i = bH
		j = u
		n = dC
		p = B
		k = 8
		goto a
	}
	dz = i6
	goto au
av:
	m.G0 = c + 96
	m.StepsLeft = b
	return dA
}
func Fn9027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bD = 25171766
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
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 4479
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
	fo = Fn9441(m, bF, bD, aL)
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
	bK = 25171804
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
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 4479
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
	f3 = Fn9441(m, bM, bK, aQ)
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
	bR = 25171804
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
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 4479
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
	gJ = Fn9441(m, bT, bR, aU)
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
	bY = 25171804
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
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 4479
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
	ho = Fn9441(m, b0, bY, a0)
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
	b7 = 25171766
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
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 4479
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
	h4 = Fn9441(m, b9, b7, a5)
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
	ce = 25171804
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
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 4479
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
	iK = Fn9441(m, cg, ce, ba)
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
	i6 = Fn8988(m, g, h, i)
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
		d0 = 25248222
		goto dE
	}
	d0 = 25276375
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
	c = 25194977
	goto a
cJ:
	c = 25232274
	goto a
cK:
	c = 25257774
	goto a
cL:
	c = 25257583
	goto a
c0:
	c = 25292770
	goto a
cM:
	c = 25238431
	goto a
cN:
	c = 25245268
	goto a
cO:
	c = 25188391
	goto a
cP:
	c = 25165887
	goto a
cQ:
	c = 25233762
	goto a
cR:
	c = 25239946
	goto a
cS:
	c = 25332067
	goto a
cT:
	c = 25280257
	goto a
cU:
	c = 25280288
	goto a
cV:
	c = 25332011
	goto a
cW:
	c = 25332043
	goto a
cX:
	c = 25166243
	goto a
cY:
	c = 25257749
	goto a
cZ:
	c = 25191089
	goto a
c1:
	c = 25358413
	goto a
c2:
	c = 25268074
	goto a
c3:
	c = 25250567
	goto a
c4:
	c = 25292853
	goto a
c5:
	c = 25192738
	goto a
c6:
	c = 25274075
	goto a
c7:
	c = 25274043
	goto a
c8:
	c = 25220052
	goto a
c9:
	c = 25227816
	goto a
da:
	c = 25165852
	goto a
db:
	c = 25283130
	goto a
dc:
	c = 25265582
	goto a
dd:
	c = 25228521
	goto a
de:
	c = 25221986
	goto a
df:
	c = 25196923
	goto a
dg:
	c = 25196895
	goto a
dh:
	c = 25285618
	goto a
di:
	c = 25292483
	goto a
dj:
	c = 25192501
	goto a
dk:
	c = 25274776
	goto a
dl:
	c = 25171689
	goto a
dm:
	c = 25171717
	goto a
dn:
	c = 25238936
	goto a
do:
	c = 25300539
	goto a
dp:
	c = 25266106
	goto a
dq:
	c = 25192541
	goto a
dr:
	c = 25192484
	goto a
ds:
	c = 25281205
	goto a
dt:
	c = 25179857
	goto a
du:
	c = 25184967
	goto a
dv:
	c = 25215247
	goto a
dw:
	c = 25215224
	goto a
dx:
	c = 25357114
	goto a
dy:
	c = 25357140
	goto a
dz:
	c = 25357075
	goto a
dA:
	c = 25357047
	goto a
dB:
	c = 25357093
	goto a
dC:
	c = 25167870
	goto a
dD:
	c = 25231555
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
	jc = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	*(*uint8)(unsafe.Add(a, uint32(bn)+2)) = uint8(jc)
	jd = int32(*(*uint16)(unsafe.Add(a, _consts[93])))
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
		ei = 25248222
		goto eI
	}
	ei = 25276375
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
	b = 25194977
	goto b
dN:
	b = 25232274
	goto b
dO:
	b = 25257774
	goto b
dP:
	b = 25257583
	goto b
d4:
	b = 25292770
	goto b
dQ:
	b = 25238431
	goto b
dR:
	b = 25245268
	goto b
dS:
	b = 25188391
	goto b
dT:
	b = 25165887
	goto b
dU:
	b = 25233762
	goto b
dV:
	b = 25239946
	goto b
dW:
	b = 25332067
	goto b
dX:
	b = 25280257
	goto b
dY:
	b = 25280288
	goto b
dZ:
	b = 25332011
	goto b
d0:
	b = 25332043
	goto b
d1:
	b = 25166243
	goto b
d2:
	b = 25257749
	goto b
d3:
	b = 25191089
	goto b
d5:
	b = 25358413
	goto b
d6:
	b = 25268074
	goto b
d7:
	b = 25250567
	goto b
d8:
	b = 25292853
	goto b
d9:
	b = 25192738
	goto b
ea:
	b = 25274075
	goto b
eb:
	b = 25274043
	goto b
ec:
	b = 25220052
	goto b
ed:
	b = 25227816
	goto b
ee:
	b = 25165852
	goto b
ef:
	b = 25283130
	goto b
eg:
	b = 25265582
	goto b
eh:
	b = 25228521
	goto b
ei:
	b = 25221986
	goto b
ej:
	b = 25196923
	goto b
ek:
	b = 25196895
	goto b
el:
	b = 25285618
	goto b
em:
	b = 25292483
	goto b
en:
	b = 25192501
	goto b
eo:
	b = 25274776
	goto b
ep:
	b = 25171689
	goto b
eq:
	b = 25171717
	goto b
er:
	b = 25238936
	goto b
es:
	b = 25300539
	goto b
et:
	b = 25266106
	goto b
eu:
	b = 25192541
	goto b
ev:
	b = 25192484
	goto b
ew:
	b = 25281205
	goto b
ex:
	b = 25179857
	goto b
ey:
	b = 25184967
	goto b
ez:
	b = 25215247
	goto b
eA:
	b = 25215224
	goto b
eB:
	b = 25357114
	goto b
eC:
	b = 25357140
	goto b
eD:
	b = 25357075
	goto b
eE:
	b = 25357047
	goto b
eF:
	b = 25357093
	goto b
eG:
	b = 25167870
	goto b
eH:
	b = 25231555
	goto b
aJ:
	ej = jg
	goto aK
aL:
	m.StepsLeft = d - 1
	ji = Fn8996(m, 27901888, bp)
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
func Fn10310(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, b3, b4, b5, b6, b7, u, b8, b9, ca, cb, cc, cd, aL, z, aM int32
	var A, n, o, ce, cf, cg, ch, ci, cj, ck, d, cl, cm, r, ad, cn int32
	var co, aN, ae, aO, cp, cq, B, c, cr, aP, cs, aQ, ct, cu, cv, cw int32
	var cx, cy, cz, L, cA, cB, cC, cD, cE, cF, cG, cH, aR, cI, cJ, aS int32
	var cK, cL, cM, cN, cO, cP, aT, cQ, cR, cS, cT, cU, aU, cV, l, cW int32
	var cX, cY, N, cZ, aV, c0, c1, aW, e, C, c2, aX, c3, aY, c4, c5 int32
	var af, c6, O, c7, D, c8, c9, aZ, ag, da, db, dc, dd, a0, s, de int32
	var df, dg, P, dh, di, dj, a1, dk, dl, a2, a3, dm, a4, dn, a5, do int32
	var dp, dq, dr, a6, ds, dt, Q, ah, a7, a8, a9, ai, du, dv, ba, dw int32
	var aj, ak, E, R, S, t, dx, dy, dz, q, dA, dB, bb, dC, dD, dE int32
	var dF, dG, bc, dH, dI, T, bd, dJ, dK, al, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, be, dT, dU, bf, dV, dW, dX, dY, dZ, d0, d1, bg, d2, d3 int32
	var d4, bh, d5, p, d6, F, d7, d8, U, d9, G, ea, eb, ec, ed, ee int32
	var V, ef, eg, eh, ei, H, bi, bj, bk, ej, ek, el, em, en, eo, ep int32
	var bl, eq, er, bm, bn, bo, bp, es, bq, br, bs, et, eu, ev, am, bt int32
	var an, ao, ap, bu, bv, aq, ew, bw, ex, ey, ez, eA, eB, eC, eD, eE int32
	var W, eF, eG, eH, bx, eI, ar, eJ, eK, X, by, eL, bz, bA, as, at int32
	var eM, eN, eO, au, eP, eQ, eR, bB, bC, bD, v, av, I, w, eS, bE int32
	var eT, aw, eU, bF, ax, ay, bG, eV, J, eW, eX, Y, eY, eZ, e0, Z int32
	var az, e1, e2, e3, bH, e4, e5, bI, bJ, e6, bK, e7, bL, e8, e9, fa int32
	var fb, bM, fc, fd, aA, fe, ff, aa, K, fg, fh, ab, fi, fj, fk, bN int32
	var aB, fl, fm, bO, bP, aC, bQ, bR, bS, fn, bT, aD, aE, aF, aG, fo int32
	var fp, ac, fq, fr, fs, bU, bV, bW, aH, bX, ft, fu, fv, aI, fw, fx int32
	var fy, fz, fA, fB, fC, fD, aJ, fE, fF, fG, fH, fI, fJ, fK, bY, fL int32
	var bZ, fM, aK, fN, b0, b1, fO, fP, fQ, fR, fS, fT, fU, b2, fV, fW int32
	var fX, fY, fZ, f0, f1, f, g, h, i, j, k, f2, f3, f4, f5, f6 int32
	var f7, x, f8, f9, ga int32
	y = 0
	b3 = m.G1
	if b3 == 2 {
		goto j
	}
	aL = l0
	z = l1
	aM = y
	A = y
	n = y
	o = y
k:
	ce = m.G1
	if ce == 2 {
		goto l
	}
	d = y
m:
	cl = m.G1
	if cl == 0 {
		goto n
	}
	B = aL
	c = aM
o:
	cr = m.G1
	if B != 0 {
		goto p
	}
	aP = 1
q:
	if aP != 0 {
		goto r
	}
	bT = B
	aD = z
	aE = A
	aF = n
	aG = o
s:
	fo = m.G1
	if fo == 0 {
		goto t
	}
	ac = bT
u:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(d == 11) != 0 {
		goto v
	}
w:
	fs = m.G1
	if fs == 0 {
		goto x
	}
	bU = ac
	bV = aD
	bW = aE
	aH = aF
	bX = aG
y:
	ft = m.G1
	if ft == 0 {
		goto z
	}
	aI = bU
A:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(d == 12) != 0 {
		goto B
	}
C:
	f1 = m.G1
	if f1 == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 24
	b7 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aL = b8
	z = cd
	aM = b9
	A = ca
	n = cb
	o = cc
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
	x = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = j
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 24
	m.StepsLeft = b
	return 0
l:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	d = ck
	goto m
n:
	cm = m.G0
	r = cm - 48
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = 10
	ad = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = ad
	cn = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = cn
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = 2
	co = m.G0
	aN = 16
	ae = co - aN
	m.G0 = ae
	m.StepsLeft = b - 1
	aO = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aO
	cp = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	m.StepsLeft = b - 1
	cq = Fn10862(m, cp)
	a = m.M
	b = m.StepsLeft
	m.G0 = ae + aN
	B = base.B2i32(base.B2i32(cq != 0) == 0)
	c = r
	goto o
p:
	aP = cr
	goto q
r:
	cs = m.G1
	aQ = 0
	if base.B2i32(cs == aQ)|base.B2i32(d == aQ) != 0 {
		goto E
	}
	l = z
F:
	cW = m.G1
	if cW == 0 {
		goto G
	}
	N = B
H:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(d == 1) != 0 {
		goto I
	}
J:
	c1 = m.G1
	if c1 == 0 {
		goto K
	}
	e = N
	C = A
L:
	c2 = m.G1
	if C != 0 {
		goto M
	}
	aX = 1
N:
	if aX != 0 {
		goto O
	}
	O = l
P:
	c7 = m.G1
	if c7 != 0 {
		goto Q
	}
	D = e & -3
R:
	c8 = m.G1
	if c8 == 0 {
		goto S
	}
	ag = O
T:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(d == 3) != 0 {
		goto U
	}
V:
	dc = m.G1
	if dc == 0 {
		goto W
	}
	a0 = ag
X:
	s = a0
b:
	de = m.G1
	if de == 0 {
		goto Y
	}
	P = e
Z:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(d == 4) != 0 {
		goto aa
	}
	a1 = P
ab:
	dk = m.G1
	if dk == 0 {
		goto ac
	}
	ak = a1
	E = s
	R = D
	S = n
	t = o
ad:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(d == 5) != 0 {
		goto ae
	}
	q = ak
af:
	dA = m.G1
	if dA == 0 {
		goto ag
	}
ah:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(d == 6) != 0 {
		goto ai
	}
	p = R
aj:
	d6 = m.G1
	if d6 != 0 {
		goto ak
	}
	F = base.B2i32(p == 0)
al:
	d7 = m.G1
	if d7 == 0 {
		goto am
	}
	U = E
an:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(d == 7) != 0 {
		goto ao
	}
	ar = F
ap:
	eJ = m.G1
	if eJ == 0 {
		goto aq
	}
	X = U
	by = ar
ar:
	eL = m.G1
	if eL == 0 {
		goto as
	}
	as = q
	at = by
at:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(d == 8) != 0 {
		goto au
	}
	au = as
av:
	eP = m.G1
	if eP == 0 {
		goto aw
	}
	bB = au
	bC = at
	bD = t
ax:
	v = bB
	av = X
	I = bC
	w = bD
ay:
	eS = m.G1
	if eS == 0 {
		goto az
	}
	Z = v
	az = av
aA:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(d == 9) != 0 {
		goto aB
	}
	bH = Z
aC:
	e4 = m.G1
	if e4 == 0 {
		goto aD
	}
	aa = bH
	K = az
aE:
	fg = m.G1
	if fg == 0 {
		goto aF
	}
	ab = aa
aG:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(d == 10) != 0 {
		goto aH
	}
	bN = ab
aI:
	aB = bN
aJ:
	fl = m.G1
	if fl == 0 {
		goto aK
	}
	bO = K
aL:
	bP = aB
	aC = bO
	bQ = p
	bR = I
	bS = w
aM:
	fn = m.G1
	if fn == 0 {
		goto aN
	}
	bT = bP
	aD = aC
	aE = bQ
	aF = bR
	aG = bS
	goto s
E:
	ct = m.G1
	if ct == 2 {
		goto aO
	}
	L = z
aP:
	cA = m.G1
	cB = m.G1
	if cB == 2 {
		goto aQ
	}
	aR = 0
aR:
	if base.B2i32(cA == 0)|base.B2i32(aR == 0) != 0 {
		goto aS
	}
	aS = L
aT:
	cK = m.G1
	if cK == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cV = m.G1
	if cV == 1 {
		f = B
		g = z
		h = A
		i = n
		j = o
		k = 0
		goto a
	}
	l = aU
	goto F
aO:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	L = cz
	goto aP
aV:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	aT = 4
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + aT
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = L
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + aT
	aU = 0
	goto e
aQ:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aR = cH
	goto aR
aS:
	m.StepsLeft = b - 1
	cI = Fn7699(m, L, 8, 25247948, 3409)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto aV
	}
	aS = cI
	goto aT
aU:
	aU = aS
	goto e
G:
	if l == 0 {
		goto f
	}
	if l&3 != 0 {
		goto f
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if cX&8 == 0 {
		goto g
	}
f:
	cY = *(*int32)(unsafe.Add(a, uint32(l)))
	if cY<<7>>31&6 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 2
g:
	N = c + 44
	goto H
I:
	m.StepsLeft = b - 1
	Fn6021(m, l, 4810, N)
	a = m.M
	b = m.StepsLeft
	aV = 1
	c0 = m.G1
	if c0 == aV {
		f = N
		g = l
		h = A
		i = n
		j = o
		k = aV
		goto a
	}
	goto J
K:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	e = aW
	C = base.B2i32(aW != 10)
	goto L
M:
	aX = c2
	goto N
O:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(d == 2) != 0 {
		goto aW
	}
	af = l
aX:
	c6 = m.G1
	if c6 == 0 {
		bP = e
		aC = af
		bQ = C
		bR = n
		bS = o
		goto aM
	}
	O = af
	goto P
aW:
	aY = 2
	m.StepsLeft = b - 1
	c4 = Fn11114(m, aY)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		f = e
		g = l
		h = C
		i = n
		j = o
		k = aY
		goto a
	}
	af = c4
	goto aX
Q:
	D = C
	goto R
S:
	if D == 0 {
		goto aY
	}
	if e == 0 {
		goto aZ
	}
	if e&3 != 0 {
		goto a0
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(e)))
	aZ = base.B2i32(c9&2079 == 8)
	if aZ == 0 {
		goto a1
	}
	ag = aZ
	goto T
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = O
	s = O
	goto b
aZ:
	s = e
	goto b
a0:
	s = e
	goto b
a1:
	s = e
	goto b
U:
	m.StepsLeft = b - 1
	Fn10641(m, e)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		f = e
		g = ag
		h = D
		i = n
		j = o
		k = 3
		goto a
	}
	goto V
W:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a0 = dd
	goto X
Y:
	df = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dg = *(*int32)(unsafe.Add(a, uint32(df+184)))
	P = dg
	goto Z
aa:
	m.StepsLeft = b - 1
	di = Fn4046(m, P, s)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		f = P
		g = s
		h = D
		i = n
		j = o
		k = 4
		goto a
	}
	a1 = di
	goto ab
ac:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(dl+180)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3&8192 != 0 {
		goto a2
	}
	dm = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	a4 = dm
a3:
	if a4 != 0 {
		goto a4
	}
a5:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(dt+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 10
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ah
	a7 = 12
	a8 = *(*int32)(unsafe.Add(a, uint32(Q+a7)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(Q+28)))
	ai = *(*int32)(unsafe.Add(a, uint32(a9+16)))
	du = *(*int32)(unsafe.Add(a, uint32(ai+44)))
	dv = *(*int32)(unsafe.Add(a, uint32(a9+a7)))
	ba = base.B2i32(du != dv)
	if ba == ah {
		goto a6
	}
	aj = ah
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aj
	ak = aj
	E = Q
	R = ba
	S = ai
	t = a8
	goto ad
a2:
	a4 = int32(uint32(a3)>>15) & 127
	goto a3
a4:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a5 = dn + 160
	do = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	dp = do & 127
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(dp)
	dq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dr = *(*int32)(unsafe.Add(a, uint32(dq+24)))
	a6 = dr + 16
	ds = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = ds | 2
	goto a5
a6:
	dw = *(*int32)(unsafe.Add(a, uint32(ai+48)))
	aj = dw
	goto a7
ae:
	m.StepsLeft = b - 1
	dy = Fn5838(m, 98328)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		f = ak
		g = E
		h = R
		i = S
		j = t
		k = 5
		goto a
	}
	q = dy
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[94]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	goto ah
ai:
	bb = 0
	dC = m.G1
	if dC == 2 {
		goto a8
	}
	T = q
	bd = bb
a9:
	dJ = m.G0
	dK = m.G1
	if dK != 0 {
		goto ba
	}
	al = dJ
bb:
	dL = m.G1
	dM = m.G1
	if dM == 2 {
		goto bc
	}
	be = bb
bd:
	if base.B2i32(dL == 0)|base.B2i32(be == 0) != 0 {
		goto be
	}
	bf = T
bf:
	dV = m.G1
	if dV == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d5 = m.G1
	if d5 == 1 {
		f = q
		g = E
		h = R
		i = S
		j = t
		k = 6
		goto a
	}
	p = bh
	goto aj
bh:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = 0
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = T
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = al
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 8
	bh = 0
	goto h
a8:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 8
	dG = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(bc)))
	dI = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	T = dH
	bd = dI
	goto a9
ba:
	al = bd
	goto bb
bc:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	be = dS
	goto bd
be:
	m.StepsLeft = b - 1
	dT = Fn12435(m, T)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		goto bh
	}
	bf = dT
	goto bf
bg:
	m.G0 = al
	bh = bf
	goto h
ak:
	F = S
	goto al
am:
	if F != 0 {
		X = E
		by = F
		goto ar
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	U = d8
	goto an
ao:
	G = 0
	ea = m.G1
	if ea == 2 {
		goto bi
	}
	H = U
	bi = G
	bj = G
	bk = G
bj:
	ej = m.G1
	if ej == 2 {
		goto bk
	}
	bl = G
bl:
	eq = m.G1
	er = m.G1
	if er != 0 {
		goto bm
	}
	bm = 12
	bn = *(*int32)(unsafe.Add(a, uint32(H+bm)))
	bo = 16
	bp = bn + bo
	es = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(H+28)))
	bs = *(*int32)(unsafe.Add(a, uint32(br+bo)))
	et = *(*int32)(unsafe.Add(a, uint32(bs+44)))
	eu = *(*int32)(unsafe.Add(a, uint32(br+bm)))
	if et == eu {
		goto bn
	}
	am = bq
bo:
	bt = *(*int32)(unsafe.Add(a, uint32(bn+20)))
	an = es
	ao = bt
	ap = am
	bu = base.B2i32(am == bt)
bp:
	if bu != 0 {
		goto bq
	}
	bv = 1
br:
	aq = 0
	ew = m.G1
	if base.B2i32(ew == aq)|base.B2i32(bl == aq) != 0 {
		goto bs
	}
	bw = aq
bt:
	if bw != 0 {
		goto bu
	}
bv:
	ey = m.G1
	if ey == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eI = m.G1
	if eI == 1 {
		f = q
		g = U
		h = p
		i = F
		j = t
		k = 7
		goto a
	}
	ar = bx
	goto ap
bi:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 16
	ee = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(V)))
	eg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(V)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(V)+12))
	H = ef
	bi = ei
	bj = eg
	bk = eh
	goto bj
bx:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = 0
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(W))) = H
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = an
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 16
	bx = 0
	goto i
bk:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bl = ep
	goto bl
bm:
	an = bi
	ao = bj
	ap = bk
	bu = G
	goto bp
bn:
	ev = *(*int32)(unsafe.Add(a, uint32(bs+48)))
	am = ev
	goto bo
bq:
	bv = eq
	goto br
bs:
	bw = bv
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn11525(m, H, ao, ap)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		goto bx
	}
	goto bv
bw:
	bx = an
	goto i
aq:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	v = q
	av = eK
	I = ar
	w = t
	goto ay
as:
	bz = X + 12
	bA = c + 4
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	as = bz
	at = bA
	goto at
au:
	m.StepsLeft = b - 1
	eN = Fn11114(m, 2)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		f = as
		g = X
		h = p
		i = at
		j = t
		k = 8
		goto a
	}
	au = eN
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = au
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bB = eR
	bC = 0
	bD = eQ
	goto ax
az:
	bE = av + 12
	*(*int32)(unsafe.Add(a, uint32(bE))) = w
	eT = m.G0
	aw = eT - 16
	m.G0 = aw
	if v == 0 {
		goto d
	}
	eU = *(*int32)(unsafe.Add(a, _consts[46]))
	if eU != 0 {
		goto by
	}
	m.StepsLeft = b - 1
	Fn12770(m, v)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = aw + 16
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ+184)))
	Z = e0
	az = bE
	goto aA
by:
	bF = *(*int32)(unsafe.Add(a, _consts[47]))
	if bF == 0 {
		goto bz
	}
	J = bF
bA:
	if J == 0 {
		Y = J
		goto c
	}
	eW = *(*int32)(unsafe.Add(a, _consts[95]))
	if eW != 0 {
		Y = J
		goto c
	}
	eX = *(*int32)(unsafe.Add(a, uint32(J+328)))
	m.StepsLeft = b - 1
	Fn5763(m, eX, v)
	a = m.M
	b = m.StepsLeft
	goto d
c:
	m.StepsLeft = b - 1
	eY = Fn5645(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5763(m, eY, v)
	a = m.M
	b = m.StepsLeft
	goto d
bz:
	m.StepsLeft = b - 1
	ax = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = ax
	ay = 0
	if ax == ay {
		Y = ay
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	if bG == 0 {
		Y = ay
		goto c
	}
	eV = *(*int32)(unsafe.Add(a, uint32(bG+12)))
	J = eV
	goto bA
aB:
	m.StepsLeft = b - 1
	e2 = Fn4049(m, Z)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		f = Z
		g = az
		h = p
		i = I
		j = w
		k = 9
		goto a
	}
	bH = e2
	goto aC
aD:
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bI = *(*int32)(unsafe.Add(a, uint32(e5+180)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if bJ&8192 != 0 {
		goto bB
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	bK = e6
bC:
	if bK != 0 {
		goto bD
	}
bE:
	fd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aA = *(*int32)(unsafe.Add(a, uint32(fd+24)))
	fe = *(*int32)(unsafe.Add(a, uint32(aA+20)))
	ff = *(*int32)(unsafe.Add(a, uint32(aA+16)))
	aa = base.B2i32((fe^-1)&ff == 0)
	K = aA
	goto aE
bB:
	bK = int32(uint32(bJ)>>15) & 127
	goto bC
bD:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bL = e7 + 160
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	e9 = e8 & 127
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(e9)
	fa = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fb = *(*int32)(unsafe.Add(a, uint32(fa+24)))
	bM = fb + 16
	fc = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = fc | 2
	goto bE
aF:
	if aa != 0 {
		aB = aa
		goto aJ
	}
	fh = *(*int32)(unsafe.Add(a, uint32(K+28)))
	ab = fh
	goto aG
aH:
	m.StepsLeft = b - 1
	fj = Fn10111(m, ab, 0)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		f = ab
		g = K
		h = p
		i = I
		j = w
		k = 10
		goto a
	}
	bN = fj
	goto aI
aK:
	if p != 0 {
		bU = aB
		bV = K
		bW = p
		aH = I
		bX = w
		goto y
	}
	fm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bO = fm
	goto aL
aN:
	m.G0 = c + 48
	m.StepsLeft = b
	return aC
t:
	fp = *(*int32)(unsafe.Add(a, _consts[3]))
	ac = fp
	goto u
v:
	m.StepsLeft = b - 1
	Fn5099(m, ac, 25347963, 0)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		f = ac
		g = aD
		h = aE
		i = aF
		j = aG
		k = 11
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	fu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fv = *(*int32)(unsafe.Add(a, uint32(fu+24)))
	aI = fv
	goto A
B:
	fx = m.G1
	if fx == 2 {
		goto bF
	}
	aJ = aI
bG:
	fE = m.G1
	if fE == 2 {
		goto bH
	}
	bY = 0
bI:
	fL = m.G1
	if fL == 0 {
		goto bJ
	}
	aK = aJ
bK:
	fN = m.G1
	b0 = 0
	if base.B2i32(fN == b0)|base.B2i32(bY == b0) != 0 {
		goto bL
	}
bM:
	fP = m.G1
	if fP == 0 {
		goto bN
	}
bO:
	f0 = m.G1
	if f0 == 1 {
		f = aI
		g = bV
		h = bW
		i = aH
		j = bX
		k = 12
		goto a
	}
	goto C
bF:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	aJ = fD
	goto bG
bP:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	b2 = 4
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + b2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = aK
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + b2
	goto bO
bH:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	bY = fK
	goto bI
bJ:
	bZ = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	*(*int32)(unsafe.Add(a, uint32(bZ+16))) = aH
	fM = *(*int32)(unsafe.Add(a, uint32(bZ+8)))
	aK = fM
	goto bK
bL:
	b1 = 1
	m.StepsLeft = b - 1
	Fn12436(m, aK, b1)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == b1 {
		goto bP
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10416(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = 0
	e = float64(0)
	i = V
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
		au = s
		af = F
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
	au = t
	af = y
f:
	if B != 0 {
		goto S
	}
	bI = 25267674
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
	a0 = au
	aH = af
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
	U = a0
	S = e
	R = aH
b:
	ef = m.G1
	if ef == 0 {
		goto ae
	}
	bM = O
	aJ = P
	aK = Q
	a1 = U
	aX = S
	aL = R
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
	a2 = a1
	aY = aX
	aO = aL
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
	a3 = a2
	at = aY
	aQ = aO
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
	av = a3
	T = at
	ao = aQ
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
	a4 = av
	aZ = T
	aV = ao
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
	b0 = a4
	bW = aZ
	bU = aV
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
	q = eU
	e = eT
	i = ca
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
	U = q
	S = e
	R = i
	goto b
aO:
	a8 = base.B2i32(W < 0)
	if W < 0 {
		bM = c
		aJ = a8
		aK = I
		a1 = q
		aX = e
		aL = i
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
		a3 = q
		at = h
		aQ = i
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
		av = q
		T = h
		ao = i
		goto g
	}
	be = base.B2i32(base.F64_lt(A, float64(9.223372036854776e+18)) == 0)
	if base.F64_lt(A, float64(9.223372036854776e+18)) == 0 {
		aR = c
		aS = be
		an = v
		av = q
		T = h
		ao = i
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_trunc_sat_f64_s(A)
	O = c
	P = be
	Q = v
	U = q
	S = h
	R = i
	goto b
aR:
	bb = base.F64_lt(h, float64(0))
	if bb != 0 {
		bN = c
		aM = bb
		aN = v
		a2 = q
		aY = h
		aO = i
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
	eV = Fn7512(m, d)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		j = c
		k = d
		l = J
		r = q
		p = e
		n = i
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
	U = D
	S = e
	R = i
	goto b
aY:
	bi = base.B2i32(D < 0)
	if D < 0 {
		bQ = c
		aT = bi
		aU = J
		a4 = D
		aZ = e
		aV = i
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
		r = s
		p = e
		n = i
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
	cL = Fn10930(m, ac, az, aA, aB, 10, bl)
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
		r = s
		p = e
		n = F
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
	dj = Fn7702(m, w, 7, 25170190, 3361)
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
		au = s
		af = F
		goto f
	}
	by = 0
	m.StepsLeft = b - 1
	aC = Fn4056(m, G, by)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = aC
	bz = 1
	m.StepsLeft = b - 1
	dy = Fn4056(m, G, bz)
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
	eW = Fn7512(m, K)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		j = c
		k = K
		l = x
		r = s
		p = e
		n = y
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
		b0 = t
		bW = e
		bU = y
		goto aI
	}
	bF = bE
	goto bm
P:
	bG = 1
	m.StepsLeft = b - 1
	dE = Fn10915(m, x, 42, bG, g)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == bG {
		j = c
		k = aD
		l = x
		r = t
		p = e
		n = y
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
		a0 = t
		aH = y
		goto Z
	}
	bH = L >> 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bH
	O = c
	P = bH
	Q = x
	U = t
	S = e
	R = y
	goto b
S:
	bI = 25241006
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
		r = au
		p = e
		n = af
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
	Fn5162(m, aE, aF, 25176626)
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
	ec = Fn7484(m, ai)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		j = ah
		k = ai
		l = aG
		r = a0
		p = e
		n = aH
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
	eh = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = eh
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5099(m, aj, 25256581, 0)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		j = aj
		k = aJ
		l = aK
		r = a1
		p = aX
		n = aL
		o = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	em = *(*int32)(unsafe.Add(a, _consts[3]))
	ak = em
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5099(m, ak, 25256581, 0)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		j = ak
		k = aM
		l = aN
		r = a2
		p = aY
		n = aO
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
	er = *(*int32)(unsafe.Add(a, _consts[33]))
	al = er
	am = g + 16
	goto at
au:
	m.StepsLeft = b - 1
	Fn5099(m, al, 25274846, am)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		j = al
		k = am
		l = aP
		r = a3
		p = at
		n = aQ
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
	ew = *(*int32)(unsafe.Add(a, _consts[33]))
	ap = ew
	aq = g + 32
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5099(m, ap, 25274846, aq)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		j = ap
		k = aq
		l = an
		r = av
		p = T
		n = ao
		o = 10
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	eB = *(*int32)(unsafe.Add(a, _consts[3]))
	ar = eB
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn5099(m, ar, 25256581, 0)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		j = ar
		k = aT
		l = aU
		r = a4
		p = aZ
		n = aV
		o = 11
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	eG = *(*int32)(unsafe.Add(a, _consts[3]))
	aW = eG
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5099(m, aW, 25256581, 0)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		j = aW
		k = bS
		l = bT
		r = b0
		p = bW
		n = bU
		o = 12
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10441(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, dK, dL, dM, dN, dO, A, dP, dQ, dR, dS, dT, dU, dV, P, b6 int32
	var v, b7, as, at, bc, dW, dX, dY, dZ, d0, d1, d2, e, d3, b8, b9 int32
	var bd, f, d4, ca, V, d5, d6, d7, d8, d9, W, ea, eb, ec, ed, ee int32
	var w, X, Y, cb, cc, ef, eg, eh, ei, ej, ek, el, au, em, en, cd int32
	var Q, Z, eo, ep, ce, cf, be, aa, ab, eq, av, bf, bg, er, cg, es int32
	var et, ch, eu, ci, ev, aw, ew, ac, ad, ae, ex, cj, ey, ez, ck, cl int32
	var cm, eA, eB, eC, bh, eD, eE, eF, bi, bj, bk, bl, eG, eH, eI, eJ int32
	var eK, eL, af, eM, eN, eO, cn, eP, d, eQ, eR, ax, eS, eT, co, eU int32
	var c, eV, ay, ag, s, eW, eX, eY, az, eZ, cp, cq, bm, e0, cr, e1 int32
	var e2, e3, e4, e5, bn, e6, cs, e7, e8, e9, fa, fb, fc, fd, ct, fe int32
	var cu, ff, aA, fg, cv, cw, fh, fi, x, fj, cx, cy, cz, fk, cA, fl int32
	var fm, fn, fo, fp, fq, fr, bo, fs, ft, fu, bp, fv, bq, fw, cB, fx int32
	var cC, t, fy, aB, fz, ah, fA, cD, fB, cE, fC, fD, br, fE, cF, fF int32
	var cG, ai, aj, fG, aC, fH, cH, fI, fJ, fK, fL, fM, aD, fN, fO, fP int32
	var fQ, bs, bt, ak, cI, fR, fS, fT, fU, fV, fW, fX, cJ, fY, fZ, bu int32
	var bv, f0, cK, f1, f2, cL, f3, f4, f5, f6, f7, f8, f9, aE, ga, gb int32
	var gc, cM, gd, cN, ge, bw, gf, gg, aF, gh, cO, aG, gi, cP, gj, cQ int32
	var aH, aI, aJ, aK, gk, gl, gm, bx, gn, R, by, bz, aL, gp, cR, gq int32
	var gr, cS, gs, cT, cU, cV, cW, aM, I, bA, J, gt, bB, gu, gv, gw int32
	var gx, gy, aN, gz, gA, gB, gC, r, B, cX, cY, gD, gE, gF, gG, gH int32
	var gI, gJ, al, gK, gL, bC, aO, aP, gM, cZ, c0, c1, bD, gN, c2, gO int32
	var gP, bE, gQ, u, aQ, gR, am, gS, gT, aR, gU, bF, gV, gW, bG, gX int32
	var K, gY, gZ, g0, bH, g1, g2, g3, c3, bI, g4, aS, aT, aU, aV, g5 int32
	var g6, g7, g8, g9, ha, aW, hb, hc, hd, c4, he, q, hf, hg, c5, c6 int32
	var hh, c7, hi, c8, hj, c9, da, L, C, y, D, hk, bJ, hl, hm, hn int32
	var ho, hp, bK, hq, hr, hs, z, db, bL, ht, hu, hv, hw, hx, hy, hz int32
	var bM, hA, hB, dc, dd, hC, bN, bO, hD, de, bP, hE, hF, N, hG, bQ int32
	var hH, hI, hJ, hK, df, hL, dg, dh, hM, di, dj, dk, hN, hO, hP, hQ int32
	var hR, hS, bR, hT, hU, hV, bS, hW, aX, hX, hY, hZ, dl, bT, S, aY int32
	var E, h0, h1, an, h2, dm, h3, h4, h5, dn, h6, do, h7, h8, h9, ao int32
	var T, ia, dp, ib, ic, id, bU, ie, aZ, ig, dq, ih, ii, U, dr, ij int32
	var a0, ik, il, im, in, ds, ap, io, dt, du, bV, ip, dv, dw, iq, a1 int32
	var a2, a3, ir, dx, is, it, iu, iv, iw, a4, ix, iy, iz, iA, bW, bX int32
	var a5, dy, iB, iC, iD, iE, iF, iG, iH, dz, iI, iJ, bY, bZ, iK, dA int32
	var iL, iM, iN, iO, iP, iQ, iR, iS, iT, a6, iU, iV, iW, iX, iY, b0 int32
	var dB, iZ, dC, i0, i1, i2, i3, i4, a7, i5, i6, i7, i8, b1, b2, a8 int32
	var dD, i9, ja, jb, jc, jd, je, jf, dE, jg, jh, b3, b4, ji, dF, jj int32
	var jk, jl, jm, jn, jo, jp, jq, jr, a9, js, jt, ju, jv, jw, g, h int32
	var i, j, k, l, n, jx, jy, jz, jA, jB, jC, F, jD, jE, jF int32
	var jG, aq, dG, jH, dH, ba, bb, ar, jI, jJ, O, dI, dJ, G, b5, p int64
	var o int64
	_, _ = iL, jj
	H = 0
	dK = m.G1
	if dK == 2 {
		goto v
	}
	P = l0
	b6 = H
	v = H
	b7 = H
	as = H
	aq = 0
	at = H
	bc = H
w:
	dW = m.G1
	if dW == 2 {
		goto x
	}
	e = H
y:
	d3 = m.G1
	if d3 == 0 {
		goto z
	}
	bd = b6
	f = b7
A:
	d4 = m.G1
	ca = 0
	if base.B2i32(d4 == ca)|base.B2i32(e == ca) != 0 {
		goto B
	}
	d = bc
C:
	eQ = m.G1
	if eQ == 0 {
		goto D
	}
	ax = bd
E:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(e == 1) != 0 {
		goto F
	}
	c = as
G:
	eV = m.G1
	if eV == 0 {
		goto H
	}
	ay = P
	ag = ax
	s = at
I:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(e == 2) != 0 {
		goto J
	}
K:
	eY = m.G1
	if eY == 0 {
		goto L
	}
	az = ay
	ba = aq
M:
	eZ = m.G1
	if eZ == 0 {
		goto N
	}
	bm = az
	ar = ba
O:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(e == 3) != 0 {
		goto P
	}
	bq = bm
Q:
	fw = m.G1
	if fw == 0 {
		t = bq
		p = ar
		goto l
	}
	cB = bq
	b5 = ar
R:
	fx = m.G1
	if fx != 0 {
		goto S
	}
	cC = base.I32_wrap_i64(b5)
T:
	t = cC
	p = b5
l:
	fy = m.G1
	if fy != 0 {
		goto U
	}
	aB = base.B2i32(t == 1)
V:
	fz = m.G1
	if fz == 0 {
		goto W
	}
	ah = aB
X:
	fA = m.G1
	if ah != 0 {
		goto Y
	}
	cD = 1
Z:
	if cD != 0 {
		goto aa
	}
	cF = ah
ab:
	fF = m.G1
	if fF == 0 {
		goto ac
	}
	ai = cF
	aj = v
ad:
	fG = m.G1
	if fG == 0 {
		goto ae
	}
	aC = t
af:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(e == 5) != 0 {
		goto ag
	}
	cN = aC
ah:
	ge = m.G1
	if ge == 0 {
		goto ai
	}
	aH = cN
	aI = ai
	aJ = aj
	aK = s
aj:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(e == 6) != 0 {
		goto ak
	}
	bx = aH
al:
	gn = m.G1
	if gn == 0 {
		bT = bx
		S = aI
		aY = aJ
		E = aK
		goto m
	}
	R = bx
	by = aI
	bz = aJ
	aL = aK
am:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(e == 7) != 0 {
		goto an
	}
	cS = by
ao:
	gs = m.G1
	if gs == 0 {
		goto ap
	}
	cV = cS
	cW = bz
aq:
	aM = R
	I = cV
	bA = cW
	J = aL
ar:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(e == 8) != 0 {
		goto as
	}
	q = bA
at:
	hf = m.G1
	if hf == 0 {
		goto au
	}
	c9 = aM
	da = q
av:
	L = c9
	C = I
	y = da
	D = J
b:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(e == 9) != 0 {
		goto aw
	}
	aX = L
ax:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(e == 10) != 0 {
		goto ay
	}
	dl = aX
az:
	bT = dl
	S = C
	aY = y
	E = D
m:
	h0 = m.G1
	if h0 == 0 {
		goto aA
	}
	an = bT
aB:
	h2 = m.G1
	if an != 0 {
		goto aC
	}
	dm = 1
aD:
	if dm != 0 {
		goto aE
	}
	do = an
aF:
	h7 = m.G1
	if h7 == 0 {
		goto aG
	}
	ao = do
	T = aY
aH:
	ia = m.G1
	if ao != 0 {
		goto aI
	}
	dp = 1
aJ:
	if dp != 0 {
		goto aK
	}
	aZ = ao
aL:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(e == 13) != 0 {
		goto aM
	}
	U = aZ
aN:
	dr = 1
	ij = m.G1
	if ij != 0 {
		goto aO
	}
	a0 = base.B2i32(U&dr == 0)
aP:
	ik = m.G1
	if a0|ik == 0 {
		ap = U >> (uint(dr) % 32)
		goto aQ
	}
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(e == 14) != 0 {
		goto aR
	}
	ds = U
aS:
	ap = ds
aQ:
	io = m.G1
	if io == 0 {
		goto aT
	}
	a1 = ap
	a2 = a0
	a3 = T
aU:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(e == 15) != 0 {
		goto aV
	}
aW:
	iY = m.G1
	if iY == 0 {
		goto aX
	}
	dB = a1
aY:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(e == 16) != 0 {
		goto aZ
	}
d:
	jw = m.G1
	if jw == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 36
	dO = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(A)))
	dQ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(A)+16))
	jG = *(*int64)(unsafe.Add(a, uint32(A)+20))
	dS = *(*int32)(unsafe.Add(a, uint32(A)+28))
	dT = *(*int32)(unsafe.Add(a, uint32(A)+32))
	dU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(A)+8))
	P = dP
	b6 = dU
	v = dV
	b7 = dQ
	as = dR
	aq = jG
	at = dS
	bc = dT
	goto w
a:
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = n
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 4
	jC = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(F))) = g
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(F)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = l
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF + 36
	m.StepsLeft = b
	return 0
x:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	e = d2
	goto y
z:
	b8 = m.G0
	b9 = b8 - 80
	m.G0 = b9
	bd = b8
	f = b9
	goto A
B:
	V = 0
	d5 = m.G1
	if d5 == 2 {
		goto a1
	}
	w = P
	X = V
	Y = V
	cb = V
	cc = V
a2:
	ef = m.G1
	if ef == 2 {
		goto a3
	}
	au = V
a4:
	em = m.G1
	if em == 0 {
		goto a5
	}
	Q = cb
	Z = cc
a6:
	eo = m.G1
	if eo == 0 {
		goto a7
	}
	be = X
	aa = Y
	ab = Q
a8:
	eq = m.G1
	if eq == 0 {
		goto a9
	}
	bg = be
ba:
	er = m.G1
	cg = 0
	if base.B2i32(er == cg)|base.B2i32(au == cg) != 0 {
		goto bb
	}
bc:
	et = m.G1
	if et == 0 {
		goto bd
	}
	ch = bg
be:
	eu = m.G1
	if eu == 0 {
		goto bf
	}
	ac = ch
	ad = aa
	ae = ab
e:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(au == 1) != 0 {
		goto bg
	}
bh:
	ez = m.G1
	if ez == 0 {
		goto bi
	}
	ck = ac
	cl = ad
	cm = ae
bj:
	eA = m.G1
	if eA == 0 {
		goto bk
	}
	bh = ck
bl:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(au == 2) != 0 {
		goto bm
	}
bn:
	eF = m.G1
	if eF == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eP = m.G1
	if eP == 1 {
		g = P
		h = bd
		i = v
		j = as
		o = aq
		k = at
		l = bc
		n = 0
		goto a
	}
	d = cn
	goto C
a1:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 20
	d9 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(W)))
	eb = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(W)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(W)+16))
	w = ea
	X = eb
	Y = ee
	cb = ec
	cc = ed
	goto a2
f:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = bl
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(af))) = w
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = bj
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 20
	cn = 0
	goto n
a3:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	au = el
	goto a4
a5:
	en = m.G0
	cd = en - 16
	m.G0 = cd
	Q = base.B2i32(w == 0)
	Z = cd
	goto a6
a7:
	if Q != 0 {
		ac = X
		ad = Y
		ae = Q
		goto e
	}
	if w&3 != 0 {
		ac = X
		ad = Y
		ae = Q
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(w)))
	if ep&31 != 12 {
		ac = X
		ad = Y
		ae = Q
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(w+16)))
	cf = ce & -2
	be = cf
	aa = ce
	ab = cf
	goto a8
a9:
	av = be
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av == 27878816 {
		ch = av
		goto be
	}
	bf = *(*int32)(unsafe.Add(a, uint32(av+52)))
	if bf != 0 {
		av = bf
		goto bp
	}
	bg = bf
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn5139(m, ab, 27878816)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		bi = bg
		bj = aa
		bk = ab
		bl = 0
		goto f
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	ci = w + 20
	if aa&1 == 0 {
		goto bq
	}
	aw = ci
br:
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(aw+28))))
	if ew&14336 == 6144 {
		ck = aw
		cl = aa
		cm = ab
		goto bj
	}
	m.G0 = Z + 16
	cn = aw
	goto n
bq:
	ev = *(*int32)(unsafe.Add(a, uint32(ci)))
	aw = ev
	goto br
bg:
	m.StepsLeft = b - 1
	Fn5140(m, w, 25267674)
	a = m.M
	b = m.StepsLeft
	cj = 1
	ey = m.G1
	if ey == cj {
		bi = ac
		bj = ad
		bk = ae
		bl = cj
		goto f
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	eB = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	eC = Fn7656(m, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z))) = eC
	bh = eB
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn5099(m, bh, 25387154, Z)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		bi = bh
		bj = cl
		bk = cm
		bl = 2
		goto f
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	eR = *(*int32)(unsafe.Add(a, _consts[96]))
	ax = eR
	goto E
F:
	m.StepsLeft = b - 1
	eT = Fn10486(m, 25310963, 17, P, ax)
	a = m.M
	b = m.StepsLeft
	co = 1
	eU = m.G1
	if eU == co {
		g = P
		h = ax
		i = v
		j = as
		o = aq
		k = at
		l = d
		n = co
		goto a
	}
	c = eT
	goto G
H:
	dG = 2000000001
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = dG
	jH = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = jH
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = dG
	ay = f + 48
	ag = f + 56
	s = f + 72
	goto I
J:
	m.StepsLeft = b - 1
	Fn10487(m, s, ag, ay)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		g = ay
		h = ag
		i = v
		j = c
		o = aq
		k = s
		l = d
		n = 2
		goto a
	}
	goto K
L:
	dH = *(*int64)(unsafe.Add(a, uint32(f)+72))
	az = base.B2i32(dH&1 == 0)
	ba = dH
	goto M
N:
	if az != 0 {
		cB = az
		b5 = ba
		goto R
	}
	bb = ba >> 1
	cp = base.B2i32(2147483647 < uint64(bb+1073741824))
	if cp != 0 {
		bm = cp
		ar = bb
		goto O
	}
	cq = 1
	t = base.I32_wrap_i64(bb)<<(uint(cq)%32) | cq
	p = bb
	goto l
P:
	cr = 0
	e1 = m.G1
	if e1 == 2 {
		goto bs
	}
	O = ar
	cs = cr
	dI = 0
bt:
	e7 = m.G1
	if e7 == 2 {
		goto bu
	}
	ct = cr
bv:
	fe = m.G1
	if fe == 0 {
		goto bw
	}
	aA = cs
	G = dI
bx:
	fg = m.G1
	cv = 0
	if base.B2i32(fg == cv)|base.B2i32(ct == cv) != 0 {
		goto by
	}
	x = aA
bz:
	fj = m.G1
	if fj == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fv = m.G1
	if fv == 1 {
		g = bm
		h = ag
		i = v
		j = c
		o = ar
		k = s
		l = d
		n = 3
		goto a
	}
	bq = bp
	goto Q
bs:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 20
	e5 = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(e5)))
	jI = *(*int64)(unsafe.Add(a, uint32(bn)))
	jJ = *(*int64)(unsafe.Add(a, uint32(bn)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	O = jI
	cs = e6
	dI = jJ
	goto bt
bB:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = 0
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int64)(unsafe.Add(a, uint32(bo))) = O
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(bo)+12)) = G
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 20
	bp = 0
	goto g
bu:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	ct = fd
	goto bv
bw:
	if !(uint64(O+1073741824) <= 2147483647) {
		dJ = O >> 63
		ff = *(*int32)(unsafe.Add(a, _consts[32]))
		aA = ff
		G = dJ ^ O - dJ
		goto bx
	}
	cu = 1
	bp = base.I32_wrap_i64(O)<<(uint(cu)%32) | cu
	goto g
by:
	cw = 1
	m.StepsLeft = b - 1
	fh = Fn4236(m, aA, 2, cw)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == cw {
		goto bB
	}
	x = fh
	goto bz
bA:
	cx = *(*int32)(unsafe.Add(a, uint32(x)))
	if cx&16384 != 0 {
		goto bC
	}
	fk = *(*int32)(unsafe.Add(a, uint32(x+16)))
	*(*int64)(unsafe.Add(a, uint32(fk))) = G
	if 4294967296 <= uint64(G) {
		goto bD
	}
	cA = base.B2i32(base.I32_wrap_i64(G) != 0)
bE:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = cA
bF:
	if O < 0 {
		goto bG
	}
bH:
	bp = x
	goto g
bC:
	*(*int64)(unsafe.Add(a, uint32(x+12))) = G
	if base.I32_wrap_i64(G) != 0 {
		goto bI
	}
	cy = 0
bJ:
	if 4294967296 <= uint64(G) {
		goto bK
	}
	cz = cy
bL:
	*(*int32)(unsafe.Add(a, uint32(x))) = cx&-16744449 | cz
	goto bF
bI:
	cy = 32768
	goto bJ
bK:
	cz = 65536
	goto bL
bD:
	cA = 2
	goto bE
bG:
	fl = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = fl & -8193
	goto bH
S:
	cC = cB
	goto T
U:
	aB = ag
	goto V
W:
	if aB != 0 {
		bT = t
		S = aB
		aY = v
		E = s
		goto m
	}
	ah = t & 1
	goto X
Y:
	cD = fA
	goto Z
aa:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(e == 4) != 0 {
		goto bM
	}
	br = ah
bN:
	fE = m.G1
	if fE == 0 {
		aM = t
		I = br
		bA = v
		J = s
		goto ar
	}
	cF = br
	goto ab
bM:
	cE = 1
	m.StepsLeft = b - 1
	fC = Fn9599(m, c, 25385208, cE)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == cE {
		g = t
		h = ah
		i = v
		j = c
		o = p
		k = s
		l = d
		n = 4
		goto a
	}
	br = fC
	goto bN
ac:
	cG = t >> 1
	ai = base.B2i32(999999999 < cG)
	aj = cG
	goto ad
ae:
	if ai != 0 {
		R = t
		by = ai
		bz = aj
		aL = s
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aj
	aC = f + 32
	goto af
ag:
	cH = 0
	fI = m.G1
	if fI == 2 {
		goto bO
	}
	bs = c
	bt = 25284501
	ak = aC
	cI = cH
bP:
	fR = m.G1
	if fR == 2 {
		goto bQ
	}
	cJ = cH
bR:
	fY = m.G1
	if fY == 0 {
		goto bS
	}
	bv = cI
bT:
	f0 = m.G1
	cK = 0
	if base.B2i32(f0 == cK)|base.B2i32(cJ == cK) != 0 {
		goto bU
	}
	cL = ak
bV:
	f3 = m.G1
	if f3 == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gd = m.G1
	if gd == 1 {
		g = aC
		h = ai
		i = aj
		j = c
		o = p
		k = s
		l = d
		n = 5
		goto a
	}
	cN = cM
	goto ah
bO:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 16
	fM = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(aD)))
	fO = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	bs = fN
	bt = fO
	ak = fP
	cI = fQ
	goto bP
bX:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = 0
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bs
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bv
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 16
	cM = 0
	goto o
bQ:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	cJ = fX
	goto bR
bS:
	fZ = m.G0
	bu = fZ - 16
	m.G0 = bu
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = ak
	bv = bu
	goto bT
bU:
	m.StepsLeft = b - 1
	f1 = Fn9438(m, bs, bt, ak)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		goto bX
	}
	cL = f1
	goto bV
bW:
	m.G0 = bv + 16
	cM = cL
	goto o
ai:
	bw = c + 16
	gf = *(*int32)(unsafe.Add(a, uint32(c)))
	gg = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aF = gg
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gf&8192 != 0 {
		goto bZ
	}
	cO = bw
b0:
	aG = aF - 1
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(cO+aG))))
	cP = base.B2i32(gi != 48)
	if cP == 0 {
		goto b1
	}
	cQ = cP
b2:
	aH = aG + 1
	aI = bw
	aJ = cQ
	aK = aG
	goto aj
bZ:
	gh = *(*int32)(unsafe.Add(a, uint32(bw)))
	cO = gh
	goto b0
b1:
	gj = base.B2i32(0 < aF)
	if 0 < aF {
		aF = aG
		goto bY
	}
	cQ = gj
	goto b2
ak:
	m.StepsLeft = b - 1
	gl = Fn9557(m, c, aH)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		g = aH
		h = aI
		i = aJ
		j = c
		o = p
		k = aK
		l = d
		n = 6
		goto a
	}
	bx = gl
	goto al
an:
	cR = 1
	m.StepsLeft = b - 1
	gq = Fn9599(m, c, 25385208, cR)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == cR {
		g = R
		h = by
		i = bz
		j = c
		o = p
		k = aL
		l = d
		n = 7
		goto a
	}
	cS = gq
	goto ao
ap:
	cT = 3
	cU = base.B2i32(R&-2 == 2000000000)
	if R&-2 == 2000000000 {
		L = R
		C = cU
		y = cT
		D = aL
		goto b
	}
	cV = cU
	cW = cT
	goto aq
as:
	bB = 0
	gu = m.G1
	if gu == 2 {
		goto b3
	}
	r = aM
	B = 2000000001
	cX = bB
	cY = bB
b4:
	gD = m.G1
	if gD == 2 {
		goto b5
	}
	al = bB
b6:
	gK = m.G1
	if gK == 0 {
		goto b7
	}
	aO = cX
	aP = cY
b8:
	gM = m.G1
	if gM == 0 {
		goto b9
	}
	bD = aO
ca:
	gN = m.G1
	c2 = 0
	if base.B2i32(gN == c2)|base.B2i32(al == c2) != 0 {
		goto cb
	}
	bE = B
cc:
	gQ = m.G1
	if gQ == 0 {
		bI = bE
		goto p
	}
	u = bE
	aQ = bD
h:
	gR = m.G1
	if gR != 0 {
		goto cd
	}
	am = base.B2i32(u == 0)
ce:
	gS = m.G1
	if gS == 0 {
		goto cf
	}
	aR = u
cg:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(al == 1) != 0 {
		goto ch
	}
	bG = aR
ci:
	gX = m.G1
	if gX == 0 {
		bI = bG
		goto p
	}
	K = bG
i:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(al == 2) != 0 {
		goto cj
	}
	bH = r
ck:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(al == 3) != 0 {
		goto cl
	}
	c3 = K
cm:
	bI = c3
p:
	g4 = m.G1
	if g4 == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	he = m.G1
	if he == 1 {
		g = aM
		h = I
		i = bA
		j = c
		o = p
		k = J
		l = d
		n = 8
		goto a
	}
	q = c4
	goto at
b3:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 16
	gy = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = *(*int32)(unsafe.Add(a, uint32(aN)))
	gA = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	gC = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	r = gz
	B = gC
	cX = gA
	cY = gB
	goto b4
c:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = aV
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aS
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = aP
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 16
	c4 = 0
	goto q
b5:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	al = gJ
	goto b6
b7:
	gL = m.G0
	bC = gL - 16
	m.G0 = bC
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = B
	aO = base.B2i32(r == 0)
	aP = bC
	goto b8
b9:
	if aO != 0 {
		u = B
		aQ = aO
		goto h
	}
	cZ = r & 3
	if cZ != 0 {
		u = B
		aQ = cZ
		goto h
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(r)))
	c1 = base.B2i32(c0&31 != 14)
	if c0&31 != 14 {
		u = B
		aQ = c1
		goto h
	}
	bD = c1
	goto ca
cb:
	m.StepsLeft = b - 1
	gO = Fn4546(m, r, B)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		aS = r
		aT = B
		aU = bD
		aV = 0
		goto c
	}
	bE = gO
	goto cc
cd:
	am = aQ
	goto ce
cf:
	if am != 0 {
		K = u
		goto i
	}
	if u&3 != 0 {
		K = u
		goto i
	}
	gT = *(*int32)(unsafe.Add(a, uint32(u)))
	if gT&31 != 4 {
		K = u
		goto i
	}
	aR = aP + 12
	goto cg
ch:
	bF = 1
	m.StepsLeft = b - 1
	gV = Fn11034(m, r, 3729, bF, aR)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == bF {
		aS = r
		aT = aR
		aU = am
		aV = bF
		goto c
	}
	bG = gV
	goto ci
cj:
	m.StepsLeft = b - 1
	gZ = Fn7697(m, r, 15, 25242123, 25221437)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		aS = r
		aT = K
		aU = am
		aV = 2
		goto c
	}
	bH = gZ
	goto ck
cl:
	m.StepsLeft = b - 1
	g2 = Fn8708(m, bH, K)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		aS = bH
		aT = K
		aU = am
		aV = 3
		goto c
	}
	c3 = g2
	goto cm
cn:
	m.G0 = aP + 16
	c4 = bI
	goto q
au:
	hg = base.B2i32(q == 0)
	if q == 0 {
		L = hg
		C = I
		y = q
		D = J
		goto b
	}
	c5 = q & 3
	if c5 != 0 {
		L = c5
		C = I
		y = q
		D = J
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(q)))
	hh = base.B2i32(c6&31 != 15)
	if c6&31 != 15 {
		L = hh
		C = I
		y = q
		D = J
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(q+16)))
	hi = base.B2i32(c7 != 3)
	if c7 != 3 {
		L = hi
		C = I
		y = q
		D = J
		goto b
	}
	c8 = q + 12
	hj = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = c8
	da = hj
	goto av
aw:
	bJ = 0
	hl = m.G1
	if hl == 2 {
		goto co
	}
	z = y
	db = bJ
	bL = bJ
cp:
	ht = m.G1
	if ht == 2 {
		goto cq
	}
	bM = bJ
cr:
	hA = m.G1
	if hA == 0 {
		goto cs
	}
	bO = db
ct:
	hD = m.G1
	de = 0
	if base.B2i32(hD == de)|base.B2i32(bM == de) != 0 {
		goto cu
	}
	N = bO
cv:
	hG = m.G1
	if hG != 0 {
		goto cw
	}
	bQ = base.B2i32(N == 0)
cx:
	hH = m.G1
	if hH == 0 {
		goto cy
	}
cz:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(bM == 1) != 0 {
		goto cA
	}
	dg = N
cB:
	dh = dg
cC:
	hM = m.G1
	if hM == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hW = m.G1
	if hW == 1 {
		g = L
		h = C
		i = y
		j = c
		o = p
		k = D
		l = d
		n = 9
		goto a
	}
	aX = bS
	goto ax
co:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 12
	hp = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(bK)))
	hr = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	z = hq
	db = hs
	bL = hr
	goto cp
r:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = dk
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = z
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = dj
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 12
	bS = 0
	goto j
cq:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 4
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	bM = hz
	goto cr
cs:
	hB = base.B2i32(z == 0)
	if z == 0 {
		bN = hB
		goto k
	}
	dc = z & 3
	if dc != 0 {
		bN = dc
		goto k
	}
	dd = *(*int32)(unsafe.Add(a, uint32(z)))
	hC = base.B2i32(dd&31 != 5)
	if dd&31 != 5 {
		bN = hC
		goto k
	}
	bS = z
	goto j
k:
	bO = bN
	goto ct
cu:
	bP = 0
	m.StepsLeft = b - 1
	hE = Fn10915(m, z, 3473, bP, bP)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		di = bO
		dj = bL
		dk = bP
		goto r
	}
	N = hE
	goto cv
cw:
	bQ = bL
	goto cx
cy:
	if bQ != 0 {
		goto s
	}
	if N&3 != 0 {
		goto s
	}
	hI = *(*int32)(unsafe.Add(a, uint32(N)))
	if hI&31 == 5 {
		dh = N
		goto cC
	}
s:
	goto cz
cA:
	m.StepsLeft = b - 1
	hK = Fn7672(m, z)
	a = m.M
	b = m.StepsLeft
	df = 1
	hL = m.G1
	if hL == df {
		di = N
		dj = bQ
		dk = df
		goto r
	}
	dg = hK
	goto cB
cD:
	bS = dh
	goto j
ay:
	m.StepsLeft = b - 1
	hY = Fn9693(m, c, aX)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		g = aX
		h = C
		i = y
		j = c
		o = p
		k = D
		l = d
		n = 10
		goto a
	}
	dl = hY
	goto az
aA:
	h1 = int32(*(*uint16)(unsafe.Add(a, uint32(d+28))))
	an = base.B2i32(h1&14336 != 2048)
	goto aB
aC:
	dm = h2
	goto aD
aE:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(e == 11) != 0 {
		goto cE
	}
	dn = an
cF:
	h6 = m.G1
	if h6 == 0 {
		goto d
	}
	do = dn
	goto aF
cE:
	m.StepsLeft = b - 1
	h4 = Fn9599(m, c, 25327821, 4)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		g = an
		h = S
		i = aY
		j = c
		o = p
		k = E
		l = d
		n = 11
		goto a
	}
	dn = h4
	goto cF
aG:
	h8 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	h9 = *(*int32)(unsafe.Add(a, _consts[97]))
	ao = h9
	T = h8
	goto aH
aI:
	dp = ia
	goto aJ
aK:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(e == 12) != 0 {
		goto cG
	}
	bU = ao
cH:
	ie = m.G1
	if ie == 0 {
		goto cI
	}
cJ:
	aZ = bU
	goto aL
cG:
	m.StepsLeft = b - 1
	ic = Fn10027(m, 25282755, 5)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		g = ao
		h = S
		i = T
		j = c
		o = p
		k = E
		l = d
		n = 12
		goto a
	}
	bU = ic
	goto cH
cI:
	*(*int32)(unsafe.Add(a, _consts[97])) = bU
	goto cJ
aM:
	dq = 0
	m.StepsLeft = b - 1
	ih = Fn10915(m, T, aZ, dq, dq)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		g = aZ
		h = S
		i = T
		j = c
		o = p
		k = E
		l = d
		n = 13
		goto a
	}
	U = ih
	goto aN
aO:
	a0 = S
	goto aP
aR:
	m.StepsLeft = b - 1
	im = Fn7484(m, U)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		g = U
		h = a0
		i = T
		j = c
		o = p
		k = E
		l = d
		n = 14
		goto a
	}
	ds = im
	goto aS
aT:
	if ap < 0 {
		goto cK
	}
	dt = 43
cL:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = dt
	du = ap >> 31
	bV = du ^ ap - du
	ip = base.I32_div_s(bV, int32(3600))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ip
	dv = 60
	dw = base.I32_div_s(bV, dv)
	iq = base.I32_rem_s(dw, dv)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = iq
	a1 = bV
	a2 = f + 16
	a3 = dw
	goto aU
cK:
	dt = 45
	goto cL
aV:
	dx = 0
	is = m.G1
	if is == 2 {
		goto cM
	}
	bW = c
	bX = 25294811
	a5 = a2
	dy = dx
cN:
	iB = m.G1
	if iB == 2 {
		goto cO
	}
	dz = dx
cP:
	iI = m.G1
	if iI == 0 {
		goto cQ
	}
	bZ = dy
cR:
	iK = m.G1
	dA = 0
	if base.B2i32(iK == dA)|base.B2i32(dz == dA) != 0 {
		goto cS
	}
cT:
	iN = m.G1
	if iN == 0 {
		goto cU
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iX = m.G1
	if iX == 1 {
		g = a1
		h = a2
		i = a3
		j = c
		o = p
		k = E
		l = d
		n = 15
		goto a
	}
	goto aW
cM:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 16
	iw = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(iw)))
	ix = *(*int32)(unsafe.Add(a, uint32(a4)))
	iy = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	iz = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	iA = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	bW = ix
	bX = iy
	a5 = iz
	dy = iA
	goto cN
cV:
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = 0
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 4
	iT = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = bW
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = bZ
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 16
	goto t
cO:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 4
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	dz = iH
	goto cP
cQ:
	iJ = m.G0
	bY = iJ - 16
	m.G0 = bY
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = a5
	bZ = bY
	goto cR
cS:
	m.StepsLeft = b - 1
	iL = Fn9438(m, bW, bX, a5)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		goto cV
	}
	goto cT
cU:
	m.G0 = bZ + 16
	goto t
aX:
	b0 = a1 - a3*60
	if b0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b0
	dB = b0
	goto aY
aZ:
	dC = 0
	i0 = m.G1
	if i0 == 2 {
		goto cW
	}
	b1 = c
	b2 = 25294818
	a8 = f
	dD = dC
cX:
	i9 = m.G1
	if i9 == 2 {
		goto cY
	}
	dE = dC
cZ:
	jg = m.G1
	if jg == 0 {
		goto c0
	}
	b4 = dD
c1:
	ji = m.G1
	dF = 0
	if base.B2i32(ji == dF)|base.B2i32(dE == dF) != 0 {
		goto c2
	}
c3:
	jl = m.G1
	if jl == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jv = m.G1
	if jv == 1 {
		g = dB
		h = a2
		i = a3
		j = c
		o = p
		k = E
		l = d
		n = 16
		goto a
	}
	goto d
cW:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 16
	i4 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i5 = *(*int32)(unsafe.Add(a, uint32(a7)))
	i6 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	i8 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	b1 = i5
	b2 = i6
	a8 = i7
	dD = i8
	goto cX
c5:
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = 0
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 4
	jr = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = b1
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = b4
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 16
	goto u
cY:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 4
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	dE = jf
	goto cZ
c0:
	jh = m.G0
	b3 = jh - 16
	m.G0 = b3
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = a8
	b4 = b3
	goto c1
c2:
	m.StepsLeft = b - 1
	jj = Fn9438(m, b1, b2, a8)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		goto c5
	}
	goto c3
c4:
	m.G0 = b4 + 16
	goto u
a0:
	m.G0 = f + 80
	m.StepsLeft = b
	return c
}
func Fn10955(m *base.Module, l0 int32, l1 int32) {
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
	var cC, bj, cD, S, cE, cF, cG, bk, bl, bm, T, j, U, i, cH, bn int32
	var cI, bo, cJ, bp, cK, V, h, c, cL, W, cM, cN, cO, cP, cQ, X int32
	var cR, cS, cT, cU, Y, bq, br, bs, cV, cW, cX, cY, cZ, c0, c1, aD int32
	var c2, c3, aE, c4, E, Z, aF, c5, bt, c6, c7, aG, c8, c9, bu, da int32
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
	B = aN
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
	N = aM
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
	J = ax
	K = B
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
	j = J
	U = K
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
	aM = bV
	aN = bU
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
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = u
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
	cp = Fn9464(m, P, H, O)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		s = G
		t = H
		u = O
		v = B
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
	J = bh
	K = D + 8
	goto A
aT:
	T = I
	j = 0
	U = B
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
	j = 0
	U = B
	i = q
	goto c
B:
	m.StepsLeft = b - 1
	cC = Fn9464(m, R, J, K)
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
		j = J
		U = K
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
	E = bq
	Z = br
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
		u = j
		v = c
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
	cS = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = cR
	bq = cU
	br = cT
	bs = cS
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
	c4 = *(*int32)(unsafe.Add(a, _consts[98]))
	E = aE
	Z = c4
	aF = aE + 12
	goto a7
a8:
	m.StepsLeft = b - 1
	c6 = Fn9464(m, Z, Y, aF)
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
	Fn5129(m, 25224675, E)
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
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[99]))))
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
	Fn11386(m, l, f, e, bz, bz, c, j, 10)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		s = aI
		t = h
		u = j
		v = c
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
	Fn11386(m, l, f, e, r, 266, c, d, 10)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		s = ad
		t = h
		u = j
		v = c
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
	Fn11386(m, l, f, e, r, 16384, c, d, af)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		s = af
		t = h
		u = j
		v = c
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
	Fn11386(m, l, f, e, r, bE, c, d, 10)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == bE {
		s = ag
		t = h
		u = j
		v = c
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
	Fn11386(m, l, f, e, r, 1024, c, d, ai)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		s = ai
		t = h
		u = j
		v = c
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
	Fn11386(m, l, f, e, r, 2048, c, d, 10)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		s = aj
		t = h
		u = j
		v = c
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
	Fn11386(m, l, f, e, r, 532, c, d, al)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		s = al
		t = h
		u = j
		v = c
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
	Fn11386(m, l, f, e, bL, bL, c, j, aJ)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		s = bJ
		t = h
		u = j
		v = c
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
func Fn11471(m *base.Module, l0 int32) int32 {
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
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if cd == 0 {
		goto aR
	}
	bd = 27884137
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
	em = Fn7199(m, aF, bk)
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
	eB = Fn7199(m, t, 0)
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
	eF = *(*int32)(unsafe.Add(a, _consts[46]))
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
	eN = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(eN) <= uint32(ae) {
		bz = aH
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, _consts[77]))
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
	if eS&1 == 0 {
		goto bf
	}
	cN = cM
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
	eT = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = eT
	goto bg
bh:
	aJ = 0
	goto bi
bj:
	cO = aJ
	goto bk
R:
	m.StepsLeft = b - 1
	eW = Fn11459(m, af, ag)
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
	fr = Fn7199(m, aP, bD)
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
	fG = Fn7199(m, G, 0)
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
	fN = Fn11503(m, aT, aS)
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
	f8 = Fn4623(m, ar)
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
	gb = Fn4623(m, aV)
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
	ge = Fn4660(m, ar, aV, aY, bN)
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
	bS = 25388721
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
	gN = Fn9437(m, bR, bS, as)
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
	bW = 25295418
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
	hm = Fn9438(m, bV, bW, at)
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
	hA = Fn9599(m, q, 25378587, 4)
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
	hF = Fn9599(m, q, 25282428, 14)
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
	b1 = 25371814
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
	h3 = Fn9438(m, b0, b1, ba)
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
func Fn11741(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, Y, Z, aa, ab, ac, f, ad, ae, af, ag, ah, ai, n, c, u int32
	var z, A, B, aj, ak, al, am, an, ao, ap, v, aq, w, C, d, g int32
	var o, ar, h, D, e, i, p, E, as, at, x, F, G, q, au, H int32
	var av, aw, I, l, ax, J, ay, K, az, L, r, s, t, aA, N, aB int32
	var aC, aD, aE, aF, aG, aH, O, aI, aJ, aK, aL, aM, aN, aO, P, aP int32
	var aQ, y, aR, Q, R, aS, aT, aU, aV, aW, aX, aY, aZ, S, a0, a1 int32
	var a2, a3, a4, T, a5, a6, U, V, W, X, a7, a8, a9, ba, bb, bc int32
	var j, bd, be, bf int32
	_ = aS
	k = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	n = l0
	c = l1
	u = l2
	z = k
	A = k
	B = k
e:
	aj = m.G1
	if aj == 2 {
		goto f
	}
	v = k
g:
	aq = m.G1
	if aq == 0 {
		goto h
	}
	d = z
	g = A
	o = B
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	e = d
	i = g
	p = o
	E = k
k:
	as = m.G1
	if as == 0 {
		goto l
	}
m:
	au = m.G1
	H = 0
	if base.B2i32(au == H)|base.B2i32(v == H) != 0 {
		goto n
	}
	I = e
o:
	l = I
p:
	ax = m.G1
	if ax == 0 {
		goto q
	}
	r = l
	s = i
	t = p
a:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(v == 1) != 0 {
		goto r
	}
s:
	a6 = m.G1
	if a6 == 0 {
		goto t
	}
	m.StepsLeft = b
	return
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 24
	ac = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = ad
	c = ai
	u = ae
	z = af
	A = ag
	B = ah
	goto e
b:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = X
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = W
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 24
	m.StepsLeft = b
	return
f:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	v = ap
	goto g
h:
	w = *(*int32)(unsafe.Add(a, uint32(c+4)))
	C = int32(uint32(w) >> 1)
	d = w
	g = base.B2i32(uint32(C^-1) < uint32(w))
	o = C
	goto i
j:
	if g != 0 {
		r = d
		s = g
		t = o
		goto a
	}
	h = d + o
	if uint32(h) <= uint32(d) {
		r = d
		s = g
		t = h
		goto a
	}
	if 1073741824 <= uint32(h) {
		r = d
		s = g
		t = h
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	e = D
	i = h << 2
	p = h
	E = base.B2i32(D == 0)
	goto k
l:
	if E != 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(e+4)))
	x = *(*int32)(unsafe.Add(a, uint32(e+8)))
	F = at - x
	G = e + x
	q = (-12 - G) & 3
	if uint32(F) < uint32(q) {
		goto c
	}
	if !(uint32(F-q) < uint32(i)) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = q + (i + x)
		l = q + (G + 12)
		goto p
	}
c:
	goto m
n:
	m.StepsLeft = b - 1
	av = Fn11646(m, n, i, 4)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		U = e
		V = i
		W = p
		X = 0
		goto b
	}
	I = av
	goto o
q:
	J = c + 8
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	K = ay << 2
	if K != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = p
	*(*int32)(unsafe.Add(a, uint32(J))) = l
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
	*(*int32)(unsafe.Add(a, uint32(l+L<<2))) = u
	m.StepsLeft = b
	return
u:
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	base.MemoryCopy(m, l, az, K)
	goto v
r:
	N = 0
	aB = m.G1
	if aB == 2 {
		goto w
	}
	O = N
x:
	aI = m.G1
	if aI == 2 {
		goto y
	}
	P = N
z:
	aP = m.G1
	if aP == 0 {
		goto A
	}
	y = O
B:
	aR = m.G1
	Q = 0
	if base.B2i32(aR == Q)|base.B2i32(P == Q) != 0 {
		goto C
	}
D:
	aU = m.G1
	if aU == 0 {
		goto E
	}
F:
	T = 1
	a5 = m.G1
	if a5 == T {
		U = r
		V = s
		W = t
		X = T
		goto b
	}
	goto s
w:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	O = aH
	goto x
G:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	S = 4
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + S
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = y
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + S
	goto F
y:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	P = aO
	goto z
A:
	aQ = *(*int32)(unsafe.Add(a, _consts[101]))
	y = aQ
	goto B
C:
	R = 1
	m.StepsLeft = b - 1
	aS = Fn12712(m, 25394043, 33, R, y)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == R {
		goto G
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, dg, dh, di, dj, dk, g, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, Q, d, ab, al, bR, bS, a0, bT, bU, am, h, dw, dx, dy int32
	var dz, dA, dB, dC, k, dD, dE, bV, dF, dG, dH, b, l, n, e, dI int32
	var bW, dJ, dK, an, ac, dL, a1, dM, dN, bX, dO, bY, bZ, R, ao, F int32
	var dP, B, b0, a2, b1, b2, b3, dQ, b4, b5, dR, b6, b7, dS, b8, dT int32
	var a3, b9, dU, ca, cb, cc, cd, a4, ce, dV, ap, ad, ae, af, aq, ar int32
	var as, dW, at, dX, dY, dZ, d0, d1, G, d2, d3, d4, d5, d6, d7, d8 int32
	var au, a5, a6, a7, a8, a9, cf, d9, ea, eb, ec, ed, ee, ef, cg, eg int32
	var ch, H, ci, eh, ei, ba, cj, ck, av, ej, cl, ek, el, cm, C, em int32
	var en, eo, ep, eq, er, es, et, I, eu, ev, ew, cn, ex, aw, ey, f int32
	var D, ax, ag, ah, J, E, ez, ai, K, eA, eB, eC, bb, aj, eD, co int32
	var bc, cp, bd, eE, cq, cr, cs, ct, eF, be, bf, S, ay, az, L, T int32
	var U, eG, aA, ak, eH, eI, eJ, eK, cu, eL, eM, aB, aC, aD, aE, aF int32
	var eN, bg, eO, eP, eQ, eR, eS, V, eT, eU, eV, eW, eX, eY, aG, bh int32
	var bi, bj, bk, cv, eZ, e0, e1, e2, e3, e4, e5, cw, e6, cx, N, cy int32
	var e7, e8, bl, cz, cA, aH, e9, cB, fa, fb, cC, O, fc, fd, fe, ff int32
	var fg, fh, fi, fj, W, fk, fl, fm, cD, fn, cE, fo, fp, cF, cG, aI int32
	var aJ, cH, cI, fq, aK, aL, aM, aN, fr, aO, fs, ft, fu, fv, fw, o int32
	var fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, aP, bm, bn, bo, bp, bq int32
	var br, bs, bt, cJ, fH, fI, fJ, fK, fL, fM, fN, cK, fO, cL, P, cM int32
	var fP, fQ, bu, cN, cO, aQ, fR, cP, fS, fT, cQ, i, fU, fV, fW, fX int32
	var fY, fZ, f0, f1, p, f2, f3, f4, cR, f5, bv, f6, f7, cS, cT, cU int32
	var cV, cW, cX, cY, cZ, c0, f8, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var f9, c1, ga, gb, gc, gd, ge, gf, gg, c2, gh, gi, gj, gk, gl, gm int32
	var gn, c3, gp, gq, X, bF, gr, c4, gs, gt, gu, gv, gw, gx, gy, gz int32
	var c5, gA, gB, gC, gD, gE, gF, gG, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, gH, c6, gI, gJ, gK, gL, gM, gN, gO, c7, gP, gQ, gR, gS, gT int32
	var gU, gV, c8, gW, gX, Y, bG, gY, c9, gZ, g0, g1, g2, g3, g4, g5 int32
	var g6, da, g7, g8, g9, ha, hb, hc, hd, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, he, db, hf, hg, hh, hi, hj, hk, hl, dc, hm, hn, ho, hp int32
	var hq, hr, hs, dd, ht, hu, Z, bQ, hv, de, hw, hx, hy, hz, hA, hB int32
	var hC, hD, df, hE, hF, hG, hH, hI, hJ, hK, q, r, s, t, u, v int32
	var w, x, y, z, hL, hM, hN, hO, hP, hQ, j, hR, hS, hT int32
	var aa, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8 int64
	var h9 int64
	_, _, _ = gs, gZ, hw
	A = 0
	dg = m.G1
	if dg == 2 {
		goto m
	}
	Q = l0
	d = l1
	ab = l2
	al = l3
	bR = A
	bS = A
	a0 = A
	bT = A
	bU = A
	am = A
	h = A
n:
	dw = m.G1
	if dw == 2 {
		goto o
	}
	k = A
p:
	dD = m.G1
	if dD == 0 {
		goto q
	}
	b = bR
	l = bS
	n = bT
	e = bU
r:
	dI = m.G1
	bW = 0
	if base.B2i32(dI == bW)|base.B2i32(k == bW) != 0 {
		goto s
	}
t:
	dK = m.G1
	if dK == 0 {
		goto u
	}
	an = al
	ac = a0
v:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(k == 1) != 0 {
		goto w
	}
	bX = ab
x:
	dO = m.G1
	if dO == 0 {
		goto y
	}
	R = bX
	ao = an
	F = am
z:
	dP = m.G1
	if dP == 0 {
		goto A
	}
	ap = d
	ad = R
	ae = ao
	af = l
	aq = ac
	ar = n
	as = F
B:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
	aw = ap
D:
	ey = m.G1
	if ey == 0 {
		goto E
	}
	f = aw
	D = ad
	ax = ae
	ag = af
	ah = aq
	J = ar
	E = as
c:
	ez = m.G1
	if ez == 0 {
		goto F
	}
	be = D
	bf = ax
	S = ag
	ay = ah
	az = J
	L = e
	T = E
	U = h
G:
	eG = m.G1
	if eG == 0 {
		goto H
	}
	aA = be
	ak = bf
I:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(k == 3) != 0 {
		goto J
	}
K:
	eJ = m.G1
	if eJ == 0 {
		goto L
	}
	aB = f
	aC = aA
	aD = ak
	aE = S
	aF = az
M:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(k == 4) != 0 {
		goto N
	}
	cE = aC
O:
	fo = m.G1
	if fo == 0 {
		goto P
	}
	cF = aD
Q:
	cG = aB
	aI = cE
	aJ = cF
	cH = aE
	cI = aF
R:
	fq = m.G1
	if fq == 0 {
		goto S
	}
	aK = cG
	aL = cH
	aM = ay
	aN = cI
T:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(k == 5) != 0 {
		goto U
	}
	bv = aK
V:
	f6 = m.G1
	if f6 == 0 {
		goto W
	}
X:
	cS = bv
	cT = aI
	cU = aJ
	cV = aL
	cW = aM
	cX = aN
	cY = L
	cZ = T
	c0 = U
Y:
	f8 = m.G1
	if f8 == 0 {
		goto Z
	}
	bw = cS
	bx = cT
	by = cU
	bz = cV
	bA = cW
	bB = cX
	bC = cY
	bD = cZ
	bE = c0
aa:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(k == 6) != 0 {
		goto ab
	}
ac:
	gG = m.G1
	if gG == 0 {
		goto ad
	}
	aR = bw
	aS = bx
	aT = by
	aU = bz
	aV = bA
	aW = bB
	aX = bC
	aY = bD
	aZ = bE
d:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(k == 7) != 0 {
		goto ae
	}
af:
	hd = m.G1
	if hd == 0 {
		goto ag
	}
	bH = aR
	bI = aS
	bJ = aT
	bK = aU
	bL = aV
	bM = aW
	bN = aX
	bO = aY
	bP = aZ
e:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(k == 8) != 0 {
		goto ah
	}
ai:
	hK = m.G1
	if hK == 0 {
		goto aj
	}
	m.StepsLeft = c
	return
m:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 44
	dk = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(g)))
	dm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	do = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(g)+24))
	dr = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ds = *(*int32)(unsafe.Add(a, uint32(g)+32))
	dt = *(*int32)(unsafe.Add(a, uint32(g)+36))
	du = *(*int32)(unsafe.Add(a, uint32(g)+40))
	dv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Q = dl
	d = dv
	ab = dm
	al = dn
	bR = do
	bS = dp
	a0 = dq
	bT = dr
	bU = ds
	am = dt
	h = du
	goto n
a:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = z
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = y
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 44
	m.StepsLeft = c
	return
o:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	k = dC
	goto p
q:
	dE = m.G0
	bV = dE - 128
	m.G0 = bV
	dF = *(*int32)(unsafe.Add(a, uint32(d+204)))
	dG = *(*int32)(unsafe.Add(a, uint32(d+200)))
	dH = *(*int32)(unsafe.Add(a, uint32(d+196)))
	b = bV
	l = dH
	n = dF
	e = dG
	goto r
s:
	m.StepsLeft = c - 1
	Fn12017(m, d)
	a = m.M
	c = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		q = d
		r = ab
		s = al
		t = l
		u = a0
		v = n
		w = e
		x = am
		y = h
		z = 0
		goto a
	}
	goto t
u:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	an = (al + 1) & 65535
	ac = b - -64
	goto v
w:
	a1 = 1
	m.StepsLeft = c - 1
	dM = Fn12089(m, d, ac, a1, ab, an)
	a = m.M
	c = m.StepsLeft
	dN = m.G1
	if dN == a1 {
		q = d
		r = ab
		s = an
		t = l
		u = ac
		v = n
		w = e
		x = am
		y = h
		z = a1
		goto a
	}
	bX = dM
	goto x
y:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = bY
	ao = bY | bZ
	F = bZ
	goto z
A:
	if ao != 0 {
		f = d
		D = R
		ax = ao
		ag = l
		ah = ac
		J = n
		E = F
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b0 = 0
	a2 = base.B2i32(B == b0)
	if a2 == b0 {
		goto ak
	}
	if l != 103 {
		bH = d
		bI = R
		bJ = B
		bK = l
		bL = a2
		bM = n
		bN = e
		bO = F
		bP = h
		goto e
	}
	b3 = d + 28
	dQ = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = dQ + 1
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	b5 = n - e
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b5
	dR = *(*int32)(unsafe.Add(a, uint32(d+172)))
	b6 = e - dR
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b6
	cb = b6
	cc = b4
	cd = a2
	a4 = b5
	ce = F
al:
	dV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cb
	hU = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = hV
	ap = dV
	ad = b + 8
	ae = B
	af = cc
	aq = cd
	ar = a4
	as = ce
	goto B
am:
	b7 = d + 28
	dS = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = dS + 1
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	dT = *(*int32)(unsafe.Add(a, uint32(d+172)))
	a3 = e - dT
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a3
	b9 = *(*int32)(unsafe.Add(a, uint32(B+8)))
	dU = *(*int32)(unsafe.Add(a, uint32(B+12)))
	ca = b9 + dU - a3
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ca
	cb = a3
	cc = b8
	cd = ca
	a4 = n - e
	ce = b9
	goto al
ak:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	b2 = base.B2i32(b1 != 14)
	if b1 != 14 {
		f = d
		D = R
		ax = B
		ag = l
		ah = b2
		J = n
		E = F
		goto c
	}
	if l == 103 {
		goto am
	}
	bH = d
	bI = R
	bJ = B
	bK = l
	bL = b2
	bM = n
	bN = e
	bO = F
	bP = h
	goto e
C:
	at = 0
	dX = m.G1
	if dX == 2 {
		goto an
	}
	au = ap
	a5 = af
	a6 = at
	a7 = ad
	a8 = b
	a9 = ae
	cf = at
ao:
	d9 = m.G1
	if d9 == 2 {
		goto ap
	}
	cg = at
aq:
	eg = m.G1
	if eg == 0 {
		goto ar
	}
	H = cf
	ci = at
as:
	eh = m.G1
	if eh == 0 {
		goto at
	}
au:
	ej = m.G1
	cl = 0
	if base.B2i32(ej == cl)|base.B2i32(cg == cl) != 0 {
		goto av
	}
	cm = H
aw:
	C = cm
ax:
	em = m.G1
	if em == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ex = m.G1
	if ex == 1 {
		q = ap
		r = ad
		s = ae
		t = af
		u = aq
		v = ar
		w = e
		x = as
		y = h
		z = 2
		goto a
	}
	aw = cn
	goto D
an:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 28
	d1 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(G)))
	d3 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(G)+20))
	d7 = *(*int32)(unsafe.Add(a, uint32(G)+24))
	d8 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	au = d2
	a5 = d8
	a6 = d3
	a7 = d4
	a8 = d5
	a9 = d6
	cf = d7
	goto ao
az:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = 0
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(I))) = au
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = a9
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = H
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 28
	cn = 0
	goto f
ap:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	cg = ef
	goto aq
ar:
	ch = *(*int32)(unsafe.Add(a, uint32(au)))
	H = ch
	ci = base.B2i32(ch == 0)
	goto as
at:
	if ci != 0 {
		goto g
	}
	ei = *(*int32)(unsafe.Add(a, uint32(H+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(H+8)))
	cj = ei - ba
	ck = H + ba
	av = (-12 - ck) & 3
	if uint32(cj) < uint32(av) {
		goto g
	}
	if !(uint32(cj-av) < 28) {
		*(*int32)(unsafe.Add(a, uint32(H+8))) = av + ba + 28
		C = av + (ck + 12)
		goto ax
	}
g:
	goto au
av:
	m.StepsLeft = c - 1
	ek = Fn11646(m, au, 28, 4)
	a = m.M
	c = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto az
	}
	cm = ek
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = a9
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = a5
	*(*uint16)(unsafe.Add(a, uint32(C)+2)) = uint16(a6)
	en = 59
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(en)
	hW = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = hX
	cn = C
	goto f
E:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = aw
	cS = aw
	cT = ad
	cU = ae
	cV = af
	cW = aq
	cX = ar
	cY = e
	cZ = as
	c0 = h
	goto Y
F:
	if ag != 103 {
		bw = f
		bx = D
		by = ax
		bz = ag
		bA = ah
		bB = J
		bC = e
		bD = E
		bE = h
		goto aa
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+96))
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if K != 0 {
		goto aA
	}
	if ai != 0 {
		goto aB
	}
	if E != 0 {
		goto aC
	}
	if D == 0 {
		aR = f
		aS = D
		aT = K
		aU = ai
		aV = ah
		aW = J
		aX = e
		aY = E
		aZ = h
		goto d
	}
	co = D
	bc = b - -64
	cp = 1
aD:
	bd = f + 28
	eE = *(*int32)(unsafe.Add(a, uint32(bd)))
	cq = eE + 1
	*(*int32)(unsafe.Add(a, uint32(bd))) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(f+172)))
	cs = e - cr
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J - e
	ct = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ct + (cr + (co - e))
	eF = *(*int32)(unsafe.Add(a, uint32(f)))
	be = 0
	bf = K
	S = bd
	ay = bc
	az = ct
	L = eF
	T = cp
	U = cq
	goto G
b:
	eD = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	co = eD
	bc = aj
	cp = base.B2i32(E == 0)
	goto aD
h:
	bb = K + 8
	if bb == 0 {
		aR = f
		aS = D
		aT = K
		aU = ai
		aV = bb
		aW = J
		aX = e
		aY = E
		aZ = h
		goto d
	}
	aj = bb
	goto b
aA:
	if ai == 0 {
		goto h
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eB = *(*int32)(unsafe.Add(a, uint32(K+12)))
	eC = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if uint32(ai+eA) <= uint32(eB+eC) {
		goto h
	}
	aj = b + 92
	goto b
aB:
	aj = b + 92
	goto b
aC:
	aj = b + 80
	goto b
H:
	if T != 0 {
		cG = f
		aI = be
		aJ = bf
		cH = S
		cI = az
		goto R
	}
	aA = f + 156
	ak = b + 72
	goto I
J:
	m.StepsLeft = c - 1
	Fn11755(m, aA, L, ak)
	a = m.M
	c = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		q = f
		r = aA
		s = ak
		t = S
		u = ay
		v = az
		w = L
		x = T
		y = U
		z = 3
		goto a
	}
	goto K
L:
	eK = *(*int32)(unsafe.Add(a, uint32(S)))
	cu = eK + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = cu
	eL = *(*int32)(unsafe.Add(a, uint32(f)))
	hY = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hZ
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(b)+88)))
	aB = eL
	aC = cu
	aD = eM
	aE = b + 56
	aF = b + 48
	goto M
N:
	bg = 0
	eO = m.G1
	if eO == 2 {
		goto aE
	}
	aG = aB
	bh = aC
	bi = aD
	bj = aE
	bk = aF
	cv = bg
aF:
	eZ = m.G1
	if eZ == 2 {
		goto aG
	}
	cw = bg
aH:
	e6 = m.G1
	if e6 == 0 {
		goto aI
	}
	N = cv
	cy = bg
aJ:
	e7 = m.G1
	if e7 == 0 {
		goto aK
	}
aL:
	e9 = m.G1
	cB = 0
	if base.B2i32(e9 == cB)|base.B2i32(cw == cB) != 0 {
		goto aM
	}
	cC = N
aN:
	O = cC
aO:
	fc = m.G1
	if fc == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fn = m.G1
	if fn == 1 {
		q = aB
		r = aC
		s = aD
		t = aE
		u = ay
		v = aF
		w = L
		x = T
		y = U
		z = 4
		goto a
	}
	cE = cD
	goto O
aE:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 24
	eS = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(V)))
	eU = *(*int32)(unsafe.Add(a, uint32(V)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(V)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(V)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(V)+20))
	eY = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aG = eT
	bh = eY
	bi = eU
	bj = eV
	bk = eW
	cv = eX
	goto aF
aQ:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = 0
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aG
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bk
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = N
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 24
	cD = 0
	goto i
aG:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	cw = e5
	goto aH
aI:
	cx = *(*int32)(unsafe.Add(a, uint32(aG)))
	N = cx
	cy = base.B2i32(cx == 0)
	goto aJ
aK:
	if cy != 0 {
		goto j
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(N+4)))
	bl = *(*int32)(unsafe.Add(a, uint32(N+8)))
	cz = e8 - bl
	cA = N + bl
	aH = (-12 - cA) & 3
	if uint32(cz) < uint32(aH) {
		goto j
	}
	if !(uint32(cz-aH) < 24) {
		*(*int32)(unsafe.Add(a, uint32(N+8))) = aH + bl + 24
		O = aH + (cA + 12)
		goto aO
	}
j:
	goto aL
aM:
	m.StepsLeft = c - 1
	fa = Fn11646(m, aG, 24, 4)
	a = m.M
	c = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		goto aQ
	}
	cC = fa
	goto aN
aP:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bh
	*(*uint16)(unsafe.Add(a, uint32(O)+2)) = uint16(bi)
	fd = 5
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(fd)
	h0 = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(bj)))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = h1
	cD = O
	goto i
P:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cF = fp
	goto Q
S:
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h5
	aK = b + 40
	aL = b + 32
	aM = b + 16
	aN = b + 24
	goto T
U:
	aO = 0
	fs = m.G1
	if fs == 2 {
		goto aR
	}
	aP = L
	bm = U
	bn = aO
	bo = aK
	bp = aL
	bq = aN
	br = aI
	bs = aM
	bt = aJ
	cJ = aO
aS:
	fH = m.G1
	if fH == 2 {
		goto aT
	}
	cK = aO
aU:
	fO = m.G1
	if fO == 0 {
		goto aV
	}
	P = cJ
	cM = aO
aW:
	fP = m.G1
	if fP == 0 {
		goto aX
	}
aY:
	fR = m.G1
	cP = 0
	if base.B2i32(fR == cP)|base.B2i32(cK == cP) != 0 {
		goto aZ
	}
	cQ = P
a0:
	i = cQ
a1:
	fU = m.G1
	if fU == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f5 = m.G1
	if f5 == 1 {
		q = aK
		r = aI
		s = aJ
		t = aL
		u = aM
		v = aN
		w = L
		x = T
		y = U
		z = 5
		goto a
	}
	bv = cR
	goto V
aR:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 40
	fw = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(o)))
	fy = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(o)+16))
	fB = *(*int32)(unsafe.Add(a, uint32(o)+20))
	fC = *(*int32)(unsafe.Add(a, uint32(o)+24))
	fD = *(*int32)(unsafe.Add(a, uint32(o)+28))
	fE = *(*int32)(unsafe.Add(a, uint32(o)+32))
	fF = *(*int32)(unsafe.Add(a, uint32(o)+36))
	fG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aP = fx
	bm = fG
	bn = fy
	bo = fz
	bp = fA
	bq = fB
	br = fC
	bs = fD
	bt = fE
	cJ = fF
	goto aS
a3:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = 0
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aP
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bp
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = bq
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = br
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = bs
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = bt
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = P
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 40
	cR = 0
	goto k
aT:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	cK = fN
	goto aU
aV:
	cL = *(*int32)(unsafe.Add(a, uint32(aP)))
	P = cL
	cM = base.B2i32(cL == 0)
	goto aW
aX:
	if cM != 0 {
		goto l
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(P+4)))
	bu = *(*int32)(unsafe.Add(a, uint32(P+8)))
	cN = fQ - bu
	cO = P + bu
	aQ = (-12 - cO) & 3
	if uint32(cN) < uint32(aQ) {
		goto l
	}
	if !(uint32(cN-aQ) < 48) {
		*(*int32)(unsafe.Add(a, uint32(P+8))) = aQ + bu + 48
		i = aQ + (cO + 12)
		goto a1
	}
l:
	goto aY
aZ:
	m.StepsLeft = c - 1
	fS = Fn11646(m, aP, 48, 4)
	a = m.M
	c = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		goto a3
	}
	cQ = fS
	goto a0
a2:
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = bt
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = br
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bm
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(bn)
	fV = 143
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(fV)
	h6 = *(*int64)(unsafe.Add(a, uint32(bs)))
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(bq)))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(bp)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(bo)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = h9
	cR = i
	goto k
W:
	*(*int32)(unsafe.Add(a, uint32(Q))) = bv
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = f7
	goto X
Z:
	m.G0 = b + 128
	m.StepsLeft = c
	return
ab:
	c1 = 0
	ga = m.G1
	if ga == 2 {
		goto a4
	}
	c2 = c1
a5:
	gh = m.G1
	if gh == 2 {
		goto a6
	}
	c3 = c1
a7:
	gp = m.G1
	if gp == 0 {
		goto a8
	}
	bF = c2
a9:
	gr = m.G1
	c4 = 0
	if base.B2i32(gr == c4)|base.B2i32(c3 == c4) != 0 {
		goto ba
	}
bb:
	gu = m.G1
	if gu == 0 {
		goto bc
	}
bd:
	gF = m.G1
	if gF == 1 {
		q = bw
		r = bx
		s = by
		t = bz
		u = bA
		v = bB
		w = bC
		x = bD
		y = bE
		z = 6
		goto a
	}
	goto ac
a4:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	c2 = gg
	goto a5
be:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = 0
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	c5 = 4
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + c5
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = bF
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + c5
	goto bd
a6:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	c3 = gn
	goto a7
a8:
	gq = m.G0
	X = gq - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = 6677
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 25260062
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 25299486
	*(*int32)(unsafe.Add(a, uint32(X))) = 25312071
	bF = X
	goto a9
ba:
	m.StepsLeft = c - 1
	gs = Fn12706(m, 28487104, 25402922, bF)
	a = m.M
	c = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		goto be
	}
	goto bb
bc:
	m.StepsLeft = c - 1
	Fn12559(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	c6 = 0
	gI = m.G1
	if gI == 2 {
		goto bf
	}
	c7 = c6
bg:
	gP = m.G1
	if gP == 2 {
		goto bh
	}
	c8 = c6
bi:
	gW = m.G1
	if gW == 0 {
		goto bj
	}
	bG = c7
bk:
	gY = m.G1
	c9 = 0
	if base.B2i32(gY == c9)|base.B2i32(c8 == c9) != 0 {
		goto bl
	}
bm:
	g1 = m.G1
	if g1 == 0 {
		goto bn
	}
bo:
	hc = m.G1
	if hc == 1 {
		q = aR
		r = aS
		s = aT
		t = aU
		u = aV
		v = aW
		w = aX
		x = aY
		y = aZ
		z = 7
		goto a
	}
	goto af
bf:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 4
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	c7 = gO
	goto bg
bp:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = 0
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	da = 4
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + da
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = bG
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + da
	goto bo
bh:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	c8 = gV
	goto bi
bj:
	gX = m.G0
	Y = gX - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = 6680
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = 25260062
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = 25299486
	*(*int32)(unsafe.Add(a, uint32(Y))) = 25374044
	bG = Y
	goto bk
bl:
	m.StepsLeft = c - 1
	gZ = Fn12706(m, 28487104, 25402922, bG)
	a = m.M
	c = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		goto bp
	}
	goto bm
bn:
	m.StepsLeft = c - 1
	Fn12559(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	db = 0
	hf = m.G1
	if hf == 2 {
		goto bq
	}
	dc = db
br:
	hm = m.G1
	if hm == 2 {
		goto bs
	}
	dd = db
bt:
	ht = m.G1
	if ht == 0 {
		goto bu
	}
	bQ = dc
bv:
	hv = m.G1
	de = 0
	if base.B2i32(hv == de)|base.B2i32(dd == de) != 0 {
		goto bw
	}
bx:
	hy = m.G1
	if hy == 0 {
		goto by
	}
bz:
	hJ = m.G1
	if hJ == 1 {
		q = bH
		r = bI
		s = bJ
		t = bK
		u = bL
		v = bM
		w = bN
		x = bO
		y = bP
		z = 8
		goto a
	}
	goto ai
bq:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	dc = hl
	goto br
bA:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = 0
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	df = 4
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + df
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = bQ
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + df
	goto bz
bs:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	dd = hs
	goto bt
bu:
	hu = m.G0
	Z = hu - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = 4350
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 25260083
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 25299486
	*(*int32)(unsafe.Add(a, uint32(Z))) = 25312033
	bQ = Z
	goto bv
bw:
	m.StepsLeft = c - 1
	hw = Fn12706(m, 28487104, 25402922, bQ)
	a = m.M
	c = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		goto bA
	}
	goto bx
by:
	m.StepsLeft = c - 1
	Fn12559(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, cQ, cR, cS, cT, cU, h, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, X, b, e, k, g, S, bx, by, bz, bA, bB int32
	var aS, G, H, c9, da, db, dc, dd, de, df, l, dg, dh, bC, bD, di int32
	var bE, aT, T, p, f, U, dj, af, aU, bF, ag, aV, dk, dl, d, Y int32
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
	var bg, bh, ck, ew, ex, ey, ez, eA, eB, eC, cl, eD, cm, R, cn, eE int32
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
	bD = *(*int32)(unsafe.Add(a, uint32(b+196)))
	di = *(*int32)(unsafe.Add(a, uint32(bD*12)+uint32(_consts[102])))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aT = base.B2i32(6 < uint32(bE))
	T = di
	p = bE
	f = bC
	U = bD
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
	Fn12174(m, b, g, S)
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
	dN = Fn12026(m, ak, am, an, ao, 4)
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
	Fn12017(m, b)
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
	Fn12057(m, ac, b, 2, ad, 259, ae)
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
	Fn12057(m, ar, b, 14, aq, 259, as)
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
	ce = *(*int32)(unsafe.Add(a, uint32(d9*12)+uint32(_consts[102])))
	cf = base.B2i32(uint32(ce) < 7)
	if uint32(ce) < 7 {
		a9 = cf
		goto g
	}
	a8 = cf
	goto ac
ad:
	m.StepsLeft = c - 1
	Fn12174(m, b, g, S)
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
	bd = aE
	be = aA
	bf = az
	bg = aB
	bh = aC
	ck = aE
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
	bd = ep
	be = eq
	bf = er
	bg = es
	bh = et
	ck = eu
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
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = bf
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = bg
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = bh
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
	eH = Fn11646(m, aF, 32, 4)
	a = m.M
	c = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		goto a0
	}
	cr = eH
	goto aX
aZ:
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = bh
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bf
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bc
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(bd)
	eK = 129
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(eK)
	gg = *(*int64)(unsafe.Add(a, uint32(bg)))
	*(*int64)(unsafe.Add(a, uint32(t)+20)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(be)))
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
	fd = *(*int32)(unsafe.Add(a, _consts[101]))
	bv = fd
	goto a6
a7:
	cx = 1
	m.StepsLeft = c - 1
	ff = Fn12712(m, 25394043, 33, cx, bv)
	a = m.M
	c = m.StepsLeft
	fg = m.G1
	if fg == cx {
		goto bb
	}
	goto a8
a9:
	m.StepsLeft = c - 1
	Fn12559(m)
	a = m.M
	c = m.StepsLeft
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
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 25222413
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 25299486
	*(*int32)(unsafe.Add(a, uint32(W))) = 25342775
	bw = W
	goto bh
bi:
	m.StepsLeft = c - 1
	fM = Fn12706(m, 28487104, 25402922, bw)
	a = m.M
	c = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		goto bm
	}
	goto bj
bk:
	m.StepsLeft = c - 1
	Fn12559(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12233(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cG, cH, cI, cJ, cK, s, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, e, S, bl, bm, bn, aa, ab, t, u, v, cV, cW, cX, cY, cZ int32
	var c0, c1, f, c2, c3, bo, bp, c4, T, U, d, c5, bq, c6, br, c7 int32
	var c8, bs, c9, bt, bu, A, ac, y, B, da, bv, bw, aG, V, db, bx int32
	var dc, dd, W, de, df, dg, aH, dh, c, z, aI, di, dj, dk, by, bz int32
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
	var fd, fe, ff, fg, fh, fi, aE, a3, a4, a5, a6, a7, b5, fj, fk, fl int32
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
	m.StepsLeft = b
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
	c = aH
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
	P = c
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
	m.StepsLeft = b - 1
	Fn12017(m, e)
	a = m.M
	b = m.StepsLeft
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
		c = e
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
	m.StepsLeft = b - 1
	Fn12017(m, e)
	a = m.M
	b = m.StepsLeft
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
	m.StepsLeft = b - 1
	df = Fn12230(m, e, W, B)
	a = m.M
	b = m.StepsLeft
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
	m.StepsLeft = b - 1
	Fn12017(m, c)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		h = c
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
	by = *(*int32)(unsafe.Add(a, uint32(c+188)))
	bz = c + 32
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
	do = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if do == L {
		bA = c + 40
		dp = *(*int32)(unsafe.Add(a, uint32(bA)))
		bH = bA
		g = dp
		aO = t
		al = u
		E = v
		goto V
	}
aB:
	ae = c + 4
	af = c + 40
	ag = c + 364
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
		h = c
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
	m.StepsLeft = b - 1
	dI = Fn11700(m, aj, aK, aL, aM, bC)
	a = m.M
	b = m.StepsLeft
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
	bF = c + 36
	*(*int32)(unsafe.Add(a, uint32(bF))) = L
	*(*int32)(unsafe.Add(a, uint32(ad))) = N
	bG = bF
	goto U
W:
	dX = *(*int32)(unsafe.Add(a, uint32(c+308)))
	if uint32(g) < uint32(dX) {
		goto aK
	}
	aP = 0
aL:
	bI = *(*int32)(unsafe.Add(a, uint32(c+288)))
	d0 = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	aQ = bI
	aR = aP
	aS = base.B2i32(uint32(aP) < uint32(d0))
	goto X
aK:
	dY = *(*int32)(unsafe.Add(a, uint32(c+304)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+g<<2)))
	aP = dZ
	goto aL
Y:
	if aS == 0 {
		goto aM
	}
aN:
	bK = *(*int32)(unsafe.Add(a, uint32(c+188)))
	d5 = *(*int32)(unsafe.Add(a, uint32(c+172)))
	bL = *(*int32)(unsafe.Add(a, uint32(c+192)))
	am = bL - bK
	aU = 0
	an = bK - d5
	aV = bL
	goto Z
aM:
	d2 = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	bJ = *(*int32)(unsafe.Add(a, uint32(c+292)))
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
	m.StepsLeft = b - 1
	Fn12009(m, c, g, an, am, 0)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		h = c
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
	d9 = *(*int32)(unsafe.Add(a, uint32(c+192)))
	bP = *(*int32)(unsafe.Add(a, uint32(c+188)))
	bQ = d9 - bP
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bQ
	ea = *(*int32)(unsafe.Add(a, uint32(c+172)))
	bR = bP - ea
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bR
	ao = c + 364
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
		h = c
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
	m.StepsLeft = b - 1
	Fn12616(m, 25254638, 25299500, 310, 25182324)
	a = m.M
	b = m.StepsLeft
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
	Z = c + 16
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
	m.StepsLeft = b - 1
	eO = Fn11694(m, Z, z, g)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		h = c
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
	ar = c + 4
	as = c + 276
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn11712(m, ar, as, H, G, 221)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		h = c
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
	m.StepsLeft = b - 1
	eV = Fn12169(m, c, au, g, F)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		h = c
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
	a4 = aD
	a5 = aA
	a6 = C
	a7 = d
	b5 = aD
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
	a4 = fd
	a5 = fe
	a6 = ff
	a7 = fg
	b5 = fh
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
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = a7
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
	m.StepsLeft = b - 1
	fu = Fn11646(m, aE, 28, 4)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		goto bi
	}
	cc = fu
	goto bf
bh:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = a3
	*(*uint16)(unsafe.Add(a, uint32(D)+2)) = uint16(a4)
	fx = 9
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(fx)
	g0 = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(D)+20)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(a5)))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = g1
	cd = D
	goto e
aA:
	m.G0 = d + 48
	m.StepsLeft = b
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
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 25175998
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 25299486
	*(*int32)(unsafe.Add(a, uint32(Q))) = 25312660
	bj = Q
	goto bo
bp:
	m.StepsLeft = b - 1
	f1 = Fn12706(m, 28487104, 25402922, bj)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		goto bt
	}
	goto bq
br:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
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
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 25259829
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 25299486
	*(*int32)(unsafe.Add(a, uint32(R))) = 25312622
	bk = R
	goto bz
bA:
	m.StepsLeft = b - 1
	gz = Fn12706(m, 28487104, 25402922, bk)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		goto bE
	}
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	cf = Fn8988(m, r, I, b)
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
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>13)&524286)+uint32(_consts[103]))))
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>6)&254)+uint32(_consts[103]))))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(f&127<<1)+uint32(_consts[104]))))
	ao = ck + (cl + cm)
	cn = base.B2i32(3205 < uint32(ao))
	if 3205 < uint32(ao) {
		aa = ao
		N = cn
		goto c
	}
	ap = int32(*(*int16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[105]))))
	co = base.B2i32(ap < 0)
	if ap < 0 {
		aa = ap
		N = co
		goto c
	}
	F = ap * 20
	Z = F + 28332032
	cp = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[106])))
	if cp != f {
		aa = F
		N = Z
		goto c
	}
	aq = F + 28332036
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
	aU = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[107])))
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
	cA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[108])))
	br = b + 28
	cB = *(*int32)(unsafe.Add(a, uint32(br)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[107]))))
	ab = cC
	O = F + 28332036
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
func Fn12727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, cC, cD, cE, cF, cG, e, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, ac, aM, d, q, r, bo, bp, bq, br, aN int32
	var bs, bt, aO, aP, aQ, cW, cX, cY, cZ, c0, c1, c2, t, c3, bu, aR int32
	var bv, aS, bw, b, x, c4, ad, bx, c5, by, bz, aT, c6, bA, aU, bB int32
	var aV, aW, ae, c7, c8, c9, bC, bD, bE, bF, bG, bH, u, p, g, aX int32
	var l, v, af, n, w, ag, bI, bJ, da, U, db, ah, dc, bK, dd, de int32
	var aY, bL, bM, V, df, bN, bO, dg, aZ, ai, o, dh, W, X, di, bP int32
	var dj, dk, a0, bQ, dl, aj, dm, dn, a1, bR, do, a2, bS, bT, dp, bU int32
	var ak, a3, bV, bW, bX, bY, bZ, b0, b1, b2, y, al, a4, am, a5, an int32
	var a6, ao, dq, Y, b3, ap, b4, b5, b6, b7, b8, b9, ca, Z, z, aa int32
	var cb, cc, aq, a7, a8, ar, as, a9, dr, at, au, ds, dt, du, ba, dv int32
	var dw, dx, bb, cd, ce, cf, cg, av, s, j, h, k, aw, ax, ay, dy int32
	var bc, dz, A, bd, ch, ci, cj, be, dA, bf, ck, cl, bg, cm, cn, dB int32
	var B, az, aA, aB, C, D, dC, co, dD, dE, cp, cq, cr, aC, bh, aD int32
	var dF, cs, dG, dH, dI, dJ, bi, aE, bj, bk, aF, bl, dK, ct, cu, cv int32
	var aG, bm, aH, aI, E, aJ, dL, cw, cx, cy, cz, cA, F, ab, G, aK int32
	var aL, dM, bn, dN, cB, dO, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, dP, dQ, dR, dS, dT, dU, f, dV, dW, dX int32
	i = 0
	cC = m.G1
	if cC == 2 {
		goto h
	}
	ac = l0
	aM = l1
	d = l2
	q = l3
	r = l4
	bo = i
	bp = i
	bq = i
	br = i
	aN = i
	bs = i
	bt = i
	aO = i
	aP = i
	aQ = i
i:
	cW = m.G1
	if cW == 2 {
		goto j
	}
	t = i
k:
	c3 = m.G1
	if c3 == 0 {
		goto l
	}
	aS = aM
	bw = bo
	b = bp
	x = bq
m:
	c4 = m.G1
	if c4 == 0 {
		goto n
	}
	aU = aS
	bB = bw
	aV = br
	aW = bs
	ae = bt
o:
	c7 = m.G1
	if c7 == 0 {
		goto p
	}
	bD = aU
	bE = bB
	bF = x
	bG = aV
	bH = aW
	u = aQ
q:
	p = ac
	g = bD
	aX = bE
	l = bF
	v = bG
	af = aN
	n = bH
	w = ae
	ag = aO
	bI = aP
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bJ = 3
	da = m.G1
	if da != 0 {
		goto s
	}
	U = base.B2i32(l&bJ != bJ)
t:
	db = m.G1
	if db == 0 {
		goto u
	}
	ah = aX
v:
	dc = m.G1
	bK = 0
	if base.B2i32(dc == bK)|base.B2i32(t == bK) != 0 {
		goto w
	}
x:
	de = m.G1
	if de == 0 {
		goto y
	}
	V = ah
z:
	df = m.G1
	if df == 0 {
		goto A
	}
	aZ = af
	ai = ag
	o = U
B:
	dh = m.G1
	if dh == 0 {
		goto C
	}
	W = aZ
	X = ai
D:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(t == 1) != 0 {
		goto E
	}
F:
	dk = m.G1
	if dk == 0 {
		a1 = W
		bR = X
		goto G
	}
	a0 = W
	bQ = X
H:
	dl = m.G1
	if dl != 0 {
		goto I
	}
	aj = b + 16
J:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(t == 2) != 0 {
		goto K
	}
L:
	a1 = a0
	bR = aj
G:
	do = m.G1
	if do != 0 {
		goto M
	}
	a2 = base.B2i32(g != 1)
	if a2 == 0 {
		goto N
	}
	dp = base.B2i32(31 < uint32(o))
	if 31 < uint32(o) {
		goto O
	}
	bU = V
P:
	if 31 < uint32(o) {
		goto Q
	}
	ak = o
R:
	if 31 < uint32(o) {
		goto S
	}
	a3 = l
T:
	bV = int32(uint32(a3) >> (uint(32-ak) % 32))
	bW = int32(int64(bU<<(uint(ak)%32)) | int64(bV))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bW
	bX = bW
	bY = a3 << (uint(ak) % 32)
	bZ = bV
	b0 = dp
	b1 = a2
	b2 = 1
U:
	y = bX
	al = bY
	a4 = bZ
	am = a1
	a5 = b0
	an = b1
	a6 = o
	ao = b2
d:
	dq = m.G1
	if dq == 0 {
		goto V
	}
	b5 = p
	b6 = al
	b7 = a4
	b8 = a5
	b9 = w
	ca = a6
W:
	Z = b5
	z = ao
	aa = y
	cb = b6
	cc = b7
	aq = am
	a7 = b8
	a8 = b9
	ar = an
	as = ca
	a9 = u
X:
	dr = m.G1
	if dr == 0 {
		goto Y
	}
	at = cb
	au = cc
Z:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(t == 3) != 0 {
		goto aa
	}
ab:
	du = m.G1
	if du == 0 {
		goto ac
	}
	ce = Z
	cf = at
	cg = au
	av = a9
ad:
	s = ce
	j = z
	h = aa
	k = cf
	aw = cg
	ax = a7
	ay = a8
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dy = m.G1
	if dy != 0 {
		goto ae
	}
	bc = base.B2i32(1 < j)
af:
	dz = m.G1
	if dz == 0 {
		goto ag
	}
	B = j
	az = h
	aA = k
	aB = bc
	C = ax
	D = ay
ah:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(t == 4) != 0 {
		goto ai
	}
aj:
	dE = m.G1
	if dE == 0 {
		goto ak
	}
	aC = az
	bh = aA
	aD = aB
al:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(t == 5) != 0 {
		goto am
	}
an:
	dH = m.G1
	if dH == 0 {
		goto ao
	}
	bi = B
	aE = aC
	bj = bh
	bk = aD
	aF = C
	bl = D
e:
	dK = m.G1
	if dK != 0 {
		goto ap
	}
	ct = aE
	cu = aF - 32
	cv = 0
aq:
	aG = bi
	bm = aE
	aH = ct
	aI = aF
	E = cu
	aJ = cv
f:
	dL = m.G1
	if dL == 0 {
		goto ar
	}
	cy = aG
	cz = bm
	cA = aH
as:
	F = cy
	ab = cz
	G = cA
	aK = aI
	aL = E
at:
	dM = m.G1
	if dM == 0 {
		goto au
	}
c:
	dO = m.G1
	if dO == 0 {
		goto av
	}
aw:
	m.StepsLeft = c
	return
h:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 60
	cG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	cI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+48))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+52))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+56))
	ac = cH
	aM = cI
	d = cJ
	q = cK
	r = cL
	bo = cM
	bp = cN
	bq = cO
	br = cP
	aN = cV
	bs = cQ
	bt = cR
	aO = cS
	aP = cT
	aQ = cU
	goto i
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = T
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = N
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 60
	m.StepsLeft = c
	return
j:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	t = c2
	goto k
l:
	bu = m.G0
	aR = bu - 208
	m.G0 = aR
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = 1
	bv = aM * d
	aS = base.B2i32(bv == 0)
	bw = bu
	b = aR
	x = bv
	goto m
n:
	if aS != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	ad = b + 16
ax:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bx = ad + 8
	c5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	by = ad + 4
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	aT = c5 + d + bz
	*(*int32)(unsafe.Add(a, uint32(bx))) = aT
	c6 = base.B2i32(uint32(aT) < uint32(x))
	if uint32(aT) < uint32(x) {
		ad = by
		goto ax
	}
	bA = x - d
	aU = base.B2i32(0 < bA)
	bB = c6
	aV = bx
	aW = bz
	ae = bA
	goto o
p:
	if aU != 0 {
		c8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
		c9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
		bC = 1
		bD = bC
		bE = c8
		bF = bC
		bG = c9
		bH = 0
		u = ac + ae
		goto q
	}
	Z = ac
	z = 1
	aa = 0
	cb = x
	cc = aV
	aq = aN
	a7 = aW
	a8 = ae
	ar = aO
	as = aP
	a9 = aQ
	goto X
s:
	U = bI
	goto t
u:
	if U != 0 {
		V = aX
		goto z
	}
	ah = b + 16
	goto v
w:
	m.StepsLeft = c - 1
	Fn12728(m, p, d, q, r, g, ah)
	a = m.M
	c = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		H = p
		I = g
		J = ah
		K = l
		L = v
		N = af
		O = n
		P = w
		Q = ag
		R = U
		S = u
		T = 0
		goto a
	}
	goto x
y:
	aY = 2
	bL = int32(uint32(n) >> (uint(aY) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bL
	bM = n << 30
	y = bL
	al = bM | int32(uint32(l)>>(uint(aY)%32))
	a4 = bM
	am = af
	a5 = n
	an = ag
	a6 = U
	ao = g + aY
	goto d
A:
	bN = g - 1
	bO = bN << 2
	dg = *(*int32)(unsafe.Add(a, uint32(bO+(b+16))))
	aZ = bO
	ai = base.B2i32(uint32(dg) < uint32(w))
	o = bN
	goto B
C:
	if ai != 0 {
		a0 = aZ
		bQ = ai
		goto H
	}
	W = b + 16
	X = b + 8
	goto D
E:
	m.StepsLeft = c - 1
	Fn12729(m, p, d, q, r, X, g, 0, W)
	a = m.M
	c = m.StepsLeft
	bP = 1
	dj = m.G1
	if dj == bP {
		H = p
		I = g
		J = V
		K = l
		L = v
		N = W
		O = n
		P = w
		Q = X
		R = o
		S = u
		T = bP
		goto a
	}
	goto F
I:
	aj = bQ
	goto J
K:
	m.StepsLeft = c - 1
	Fn12728(m, p, d, q, r, g, aj)
	a = m.M
	c = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		H = p
		I = g
		J = V
		K = l
		L = v
		N = a0
		O = n
		P = w
		Q = aj
		R = o
		S = u
		T = 2
		goto a
	}
	goto L
M:
	bX = V
	bY = l
	bZ = v
	b0 = n
	b1 = bR
	b2 = g
	goto U
N:
	bS = 1
	bT = n<<(uint(bS)%32) | int32(uint32(l)>>31)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bT
	y = bT
	al = l << (uint(bS) % 32)
	a4 = v
	am = a1
	a5 = n
	an = a2
	a6 = o
	ao = 0
	goto d
O:
	bU = v
	goto P
Q:
	ak = g - 33
	goto R
S:
	a3 = 0
	goto T
V:
	Y = al | 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	b3 = w - d
	ap = p + d
	b4 = base.B2i32(uint32(ap) < uint32(u))
	if uint32(ap) < uint32(u) {
		p = ap
		g = ao
		aX = y
		l = Y
		v = Y
		af = am
		n = y
		w = b3
		ag = an
		bI = b4
		goto r
	}
	b5 = ap
	b6 = Y
	b7 = Y
	b8 = y
	b9 = b3
	ca = b4
	goto W
Y:
	at = b + 16
	au = b + 8
	goto Z
aa:
	m.StepsLeft = c - 1
	Fn12729(m, Z, d, q, r, au, z, 0, at)
	a = m.M
	c = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		H = Z
		I = z
		J = aa
		K = at
		L = au
		N = aq
		O = a7
		P = a8
		Q = ar
		R = as
		S = a9
		T = 3
		goto a
	}
	goto ab
ac:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dv = base.B2i32(z != 1)
	if z != 1 {
		bb = dv
		goto g
	}
	dw = base.B2i32(ba != 1)
	if ba != 1 {
		bb = dw
		goto g
	}
	dx = base.B2i32(aa == 0)
	if aa == 0 {
		goto c
	}
	bb = dx
g:
	cd = 0 - d
	ce = cd + Z
	cf = ba
	cg = bb
	av = cd
	goto ad
ae:
	bc = aw
	goto af
ag:
	if bc != 0 {
		bf = 2
		ck = int32(uint32(k) >> 30)
		cl = h<<(uint(bf)%32) | ck
		bg = 1
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32(cl) >> (uint(bg) % 32))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = k<<(uint(bg)%32)&2147483646 | ck<<31 ^ 3
		cm = b + 16
		cn = j - bf
		dB = *(*int32)(unsafe.Add(a, uint32(cm+cn<<(uint(bf)%32))))
		B = cn
		az = j - bg
		aA = b + 8
		aB = s - dB
		C = cm
		D = cl
		goto ah
	}
	A = base.I32_ctz(k - 1)
	if A == 0 {
		goto ay
	}
	be = 32
	dA = base.B2i32(uint32(be) <= uint32(A))
	if uint32(be) <= uint32(A) {
		bi = j
		aE = h
		bj = k
		bk = dA
		aF = be
		bl = A
		goto e
	}
	aG = j
	bm = h
	aH = k
	aI = A
	E = A
	aJ = h
	goto f
ay:
	bd = base.I32_ctz(h)
	ch = 0
	ci = base.B2i32(bd == ch)
	if ci != ch {
		cj = 0
		aG = j
		bm = h
		aH = k
		aI = cj
		E = cj
		aJ = h
		goto f
	}
	bi = j
	aE = h
	bj = k
	bk = ci
	aF = bd + 32
	bl = bd
	goto e
ai:
	co = 1
	m.StepsLeft = c - 1
	Fn12729(m, aB, d, q, r, aA, az, co, C)
	a = m.M
	c = m.StepsLeft
	dD = m.G1
	if dD == co {
		H = s
		I = B
		J = az
		K = aA
		L = aB
		N = aq
		O = C
		P = D
		Q = ar
		R = as
		S = av
		T = 4
		goto a
	}
	goto aj
ak:
	cp = D & -2
	cq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cp | int32(uint32(cq)>>31)
	cr = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cq<<(uint(cr)%32) | cr
	aC = b + 8
	bh = cp
	aD = b + 16
	goto al
am:
	cs = 1
	m.StepsLeft = c - 1
	Fn12729(m, s, d, q, r, aC, B, cs, aD)
	a = m.M
	c = m.StepsLeft
	dG = m.G1
	if dG == cs {
		H = s
		I = B
		J = aC
		K = bh
		L = aD
		N = aq
		O = C
		P = D
		Q = ar
		R = as
		S = av
		T = 5
		goto a
	}
	goto an
ao:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = B
	ab = dI
	G = dJ
	aK = C
	aL = D
	goto at
ap:
	ct = bj
	cu = bl
	cv = bk
	goto aq
ar:
	cw = int32(uint32(aJ) >> (uint(E) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cw
	cx = int32(int64(aJ<<(uint(32-E)%32)) | int64(int32(uint32(aH)>>(uint(E)%32))))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cx
	cy = aG + aI
	cz = cw
	cA = cx
	goto as
au:
	bn = s + av
	dN = base.B2i32(F != 1)
	if F != 1 {
		s = bn
		j = F
		h = ab
		k = G
		aw = dN
		ax = aK
		ay = aL
		goto b
	}
	cB = base.B2i32(G != 1)
	if G != 1 {
		s = bn
		j = F
		h = ab
		k = G
		aw = cB
		ax = aK
		ay = aL
		goto b
	}
	if ab != 0 {
		s = bn
		j = F
		h = ab
		k = G
		aw = cB
		ax = aK
		ay = aL
		goto b
	}
	goto c
av:
	m.G0 = b + 208
	goto aw
}
