package p107

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p97"
	"math"
	"unsafe"
)

func Fn314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a6, cg, ch, ci, cj, ck, J, cl, cm, cn, co, o, q, a7, i, cp int32
	var cq, cr, cs, ct, cu, cv, c, cw, cx, K, cy, k, cz, cA, a8, a9 int32
	var cB, cC, cD, cE, cF, al, cG, cH, cI, L, am, an, cJ, cK, cL, cM int32
	var cN, cO, cP, ao, cQ, ba, cR, cS, ap, cT, bb, cU, cV, bc, bd, cW int32
	var cX, cY, cZ, c0, c1, aq, c2, c3, c4, c5, c6, c7, w, c8, c9, be int32
	var da, ar, db, bf, N, dc, dd, O, de, df, dg, j, dh, di, x, dj int32
	var bg, dk, dl, dm, as, dn, at, do, dp, P, dq, au, dr, ds, dt, du int32
	var dv, Q, dw, dx, dy, dz, av, R, bh, bi, dA, dB, dC, dD, dE, dF int32
	var dG, bj, dH, dI, aw, ax, S, dJ, bk, dK, dL, bl, dM, dN, bm, dO int32
	var dP, dQ, dR, dS, dT, T, dU, dV, dW, bn, dX, ay, dY, dZ, y, l int32
	var d0, bo, d1, bp, d2, d3, az, d4, aA, d5, d6, U, d7, aB, d8, d9 int32
	var ea, eb, ec, V, ed, ee, ef, eg, aC, W, bq, br, eh, ei, ej, ek int32
	var el, em, en, bs, eo, ep, aD, aE, X, eq, bt, er, es, bu, et, eu int32
	var bv, ev, ew, ex, ey, ez, eA, Y, eB, eC, eD, bw, eE, Z, eF, n int32
	var eG, eH, eI, z, eJ, A, eK, aa, eL, B, eM, eN, eO, eP, eQ, C int32
	var eR, eS, eT, eU, eV, D, r, bx, by, aF, eW, eX, eY, eZ, e0, e1 int32
	var e2, ab, e3, e4, bz, e5, e6, aG, p, e7, ac, e8, bA, e9, fa, ad int32
	var fb, fc, ae, fd, fe, bB, ff, aH, fg, fh, fi, aI, aJ, aK, fj, bC int32
	var fk, fl, fm, aL, aM, aN, aO, aP, fn, fo, fp, fq, fr, fs, E, ft int32
	var fu, fv, fw, fx, aQ, fy, aR, bD, bE, bF, bG, s, t, af, u, fz int32
	var bH, fA, fB, fC, fD, fE, fF, fG, bI, fH, fI, fJ, fK, fL, fM, fN int32
	var bJ, fO, fP, bK, aS, fQ, bL, bM, fR, fS, fT, fU, fV, fW, bN, fX int32
	var fY, fZ, f0, f1, f2, f3, aT, ag, f4, f5, F, v, G, H, f6, f7 int32
	var I, f8, bO, f9, aU, ga, gb, gc, gd, ge, bP, gf, gg, aV, aW, gh int32
	var gi, gj, gk, gl, gm, gn, ah, gp, bQ, gq, gr, bR, gs, gt, gu, bS int32
	var ai, bT, bU, gv, gw, bV, gx, bW, gy, gz, gA, bX, aj, gB, gC, bY int32
	var bZ, gD, gE, gF, aX, aY, gG, gH, gI, gJ, gK, gL, b0, gM, gN, gO int32
	var gP, gQ, gR, b1, gS, gT, gU, gV, gW, gX, gY, aZ, gZ, g0, g1, g2 int32
	var g3, g4, g5, a0, g6, g7, g8, b2, a1, b3, b4, a2, g9, b5, b6, ha int32
	var hb, b7, hc, hd, b8, b9, he, hf, hg, hh, hi, ca, hj, hk, hl, hm int32
	var hn, ho, hp, a3, a4, cb, hq, cc, cd, ce, cf, hr, hs, a5, ht, hu int32
	var hv, d, e, f, g, h, hw, hx, hy, hz, hA, hB, ak, hC, hD, hE int32
	_, _ = fk, gE
	a6 = 0
	cg = m.G1
	if cg == 2 {
		goto p
	}
	o = l0
	q = l1
	a7 = l2
	i = a6
q:
	cp = m.G1
	if cp == 2 {
		goto r
	}
	c = a6
s:
	cw = m.G1
	if cw == 0 {
		goto t
	}
	K = a7
u:
	cy = m.G1
	if cy == 0 {
		goto v
	}
	k = K
w:
	cz = m.G1
	if cz == 0 {
		goto x
	}
y:
	cA = m.G1
	a8 = 0
	if base.B2i32(cA == a8)|base.B2i32(c == a8) != 0 {
		goto z
	}
A:
	c6 = m.G1
	if c6 == 0 {
		goto B
	}
C:
	c7 = m.G1
	if c7 != 0 {
		goto D
	}
	w = 0
E:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(c == 1) != 0 {
		goto F
	}
	ar = q
G:
	db = m.G1
	if db == 0 {
		s = w
		t = ar
		af = k
		u = i
		goto e
	}
	bf = w
	N = ar
H:
	dc = m.G1
	if dc == 0 {
		goto I
	}
	O = bf
J:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(c == 2) != 0 {
		goto K
	}
	j = O
L:
	dh = m.G1
	if dh == 0 {
		goto M
	}
	x = N
N:
	dj = m.G1
	if x != 0 {
		goto O
	}
	bg = 1
P:
	if bg != 0 {
		goto Q
	}
	at = x
R:
	do = m.G1
	if do == 0 {
		goto S
	}
	P = at
T:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(c == 4) != 0 {
		goto U
	}
	ay = P
V:
	dY = m.G1
	if dY == 0 {
		goto W
	}
	y = ay
	l = k
X:
	d0 = m.G1
	if y != 0 {
		goto Y
	}
	bo = 1
Z:
	if bo != 0 {
		goto aa
	}
	aA = y
ab:
	d5 = m.G1
	if d5 == 0 {
		goto ac
	}
	U = aA
ad:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(c == 6) != 0 {
		goto ae
	}
	Z = U
af:
	eF = m.G1
	if eF != 0 {
		goto ag
	}
	n = Z & -3
ah:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(c == 7) != 0 {
		goto ai
	}
	z = Z
aj:
	eJ = m.G1
	if eJ != 0 {
		goto ak
	}
	A = base.B2i32(l == 0)
al:
	eK = m.G1
	if eK == 0 {
		goto am
	}
	aa = A
an:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(c == 8) != 0 {
		goto ao
	}
ap:
	fx = m.G1
	if fx == 0 {
		s = aa
		t = z
		af = l
		u = n
		goto e
	}
	aQ = aa
f:
	fy = m.G1
	if fy == 0 {
		goto aq
	}
	bF = aQ
	bG = l
ar:
	s = bF
	t = z
	af = bG
	u = n
e:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(c == 9) != 0 {
		goto as
	}
at:
	f3 = m.G1
	if f3 == 0 {
		goto au
	}
	ag = af
av:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(c == 10) != 0 {
		goto aw
	}
ax:
	F = s
	v = t
	G = ag
	H = u
g:
	f6 = m.G1
	if f6 == 0 {
		goto ay
	}
	I = F
az:
	f8 = m.G1
	if I != 0 {
		goto aA
	}
	bO = 1
aB:
	if bO != 0 {
		goto aC
	}
aD:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(c == 12) != 0 {
		goto aE
	}
aF:
	hp = m.G1
	if hp == 0 {
		goto aG
	}
aH:
	cb = I
aI:
	hq = m.G1
	if hq == 0 {
		goto aJ
	}
	cc = cb
	cd = v
	ce = G
	cf = H
aK:
	hr = m.G1
	if hr == 0 {
		goto aL
	}
	a5 = cc
aM:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(c == 13) != 0 {
		goto aN
	}
aO:
	hv = m.G1
	if hv == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 16
	ck = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(J)))
	cm = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(J)+12))
	co = *(*int32)(unsafe.Add(a, uint32(J)+4))
	o = cl
	q = co
	a7 = cm
	i = cn
	goto q
a:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = h
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = d
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = g
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 16
	m.StepsLeft = b
	return 0
r:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	c = cv
	goto s
t:
	cx = *(*int32)(unsafe.Add(a, _consts[0]))
	K = base.B2i32(cx == 0)
	goto u
v:
	if K != 0 {
		cc = o
		cd = q
		ce = K
		cf = i
		goto aK
	}
	k = base.B2i32(o < 0)
	goto w
x:
	if k != 0 {
		goto aQ
	}
	switch o {
	case 0:
		goto C
	case 1:
		bf = o
		N = q
		goto H
	default:
	}
aQ:
	goto y
z:
	a9 = 0
	cB = m.G1
	if cB == 2 {
		goto aR
	}
	L = o
	am = a9
	an = 1
aS:
	cJ = m.G1
	if cJ == 2 {
		goto aT
	}
	ao = a9
aU:
	cQ = m.G1
	ba = 0
	if base.B2i32(cQ == ba)|base.B2i32(ao == ba) != 0 {
		goto aV
	}
	ap = L
aW:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(ao == 1) != 0 {
		goto aX
	}
aY:
	cV = m.G1
	if cV == 0 {
		goto aZ
	}
a0:
	c5 = m.G1
	if c5 == 1 {
		d = o
		e = q
		f = k
		g = i
		h = 0
		goto a
	}
	goto A
aR:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 12
	cF = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(al)))
	cH = *(*int32)(unsafe.Add(a, uint32(al)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(al)+8))
	L = cG
	am = cH
	an = cI
	goto aS
h:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = bd
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bc
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = an
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 12
	goto a0
aT:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	ao = cP
	goto aU
aV:
	m.StepsLeft = b - 1
	cR = Fn10800(m, L, am, an)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		bc = L
		bd = 0
		goto h
	}
	ap = cR
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5210(m, ap)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cU = m.G1
	if cU == bb {
		bc = ap
		bd = bb
		goto h
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	w = o
	goto E
F:
	m.StepsLeft = b - 1
	c9 = Fn315(m, w)
	a = m.M
	b = m.StepsLeft
	be = 1
	da = m.G1
	if da == be {
		d = w
		e = q
		f = k
		g = i
		h = be
		goto a
	}
	ar = c9
	goto G
I:
	dd = *(*int32)(unsafe.Add(a, uint32(N)))
	O = dd
	goto J
K:
	m.StepsLeft = b - 1
	df = Fn7620(m, O, 8, 25247368, 25246883)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		d = O
		e = N
		f = k
		g = i
		h = 2
		goto a
	}
	j = df
	goto L
M:
	di = *(*int32)(unsafe.Add(a, _consts[2]))
	x = di
	goto N
O:
	bg = dj
	goto P
Q:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(c == 3) != 0 {
		goto a1
	}
	as = x
a2:
	dn = m.G1
	if dn == 0 {
		goto a3
	}
a4:
	at = as
	goto R
a1:
	m.StepsLeft = b - 1
	dl = Fn9946(m, 25221892, 4)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		d = j
		e = x
		f = k
		g = i
		h = 3
		goto a
	}
	as = dl
	goto a2
a3:
	*(*int32)(unsafe.Add(a, _consts[2])) = as
	goto a4
S:
	m.StepsLeft = b - 1
	dp = Fn9954(m, at)
	a = m.M
	b = m.StepsLeft
	P = dp
	goto T
U:
	au = 0
	dr = m.G1
	if dr == 2 {
		goto a5
	}
	av = j
	R = P
	bh = au
	bi = au
a6:
	dA = m.G1
	if dA == 2 {
		goto a7
	}
	bj = au
a8:
	dH = m.G1
	if dH == 0 {
		goto a9
	}
	ax = bh
	S = bi
ba:
	dJ = m.G1
	bk = 0
	if base.B2i32(dJ == bk)|base.B2i32(bj == bk) != 0 {
		goto bb
	}
	bl = R
bc:
	dM = m.G1
	if dM == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dX = m.G1
	if dX == 1 {
		d = j
		e = P
		f = k
		g = i
		h = 4
		goto a
	}
	ay = bn
	goto V
a5:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 16
	dv = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(Q)))
	dx = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	av = dw
	R = dx
	bh = dz
	bi = dy
	goto a6
be:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(T))) = av
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ax
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 16
	bn = 0
	goto i
a7:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	bj = dG
	goto a8
a9:
	dI = m.G0
	aw = dI - 16
	m.G0 = aw
	ax = aw + 12
	S = aw
	goto ba
bb:
	m.StepsLeft = b - 1
	dK = Fn5973(m, av, R, ax)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		goto be
	}
	bl = dK
	goto bc
bd:
	dN = *(*int32)(unsafe.Add(a, uint32(S)+12))
	m.G0 = S + 16
	if bl != 0 {
		goto bf
	}
	bm = 2
bg:
	bn = bm
	goto i
bf:
	bm = dN
	goto bg
W:
	dZ = *(*int32)(unsafe.Add(a, _consts[3]))
	y = dZ
	l = ay & -3
	goto X
Y:
	bo = d0
	goto Z
aa:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(c == 5) != 0 {
		goto bh
	}
	az = y
bi:
	d4 = m.G1
	if d4 == 0 {
		goto bj
	}
bk:
	aA = az
	goto ab
bh:
	bp = 5
	m.StepsLeft = b - 1
	d2 = Fn9946(m, 25220968, bp)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		d = j
		e = y
		f = l
		g = i
		h = bp
		goto a
	}
	az = d2
	goto bi
bj:
	*(*int32)(unsafe.Add(a, _consts[3])) = az
	goto bk
ac:
	m.StepsLeft = b - 1
	d6 = Fn9954(m, aA)
	a = m.M
	b = m.StepsLeft
	U = d6
	goto ad
ae:
	aB = 0
	d8 = m.G1
	if d8 == 2 {
		goto bl
	}
	aC = j
	W = U
	bq = aB
	br = aB
bm:
	eh = m.G1
	if eh == 2 {
		goto bn
	}
	bs = aB
bo:
	eo = m.G1
	if eo == 0 {
		goto bp
	}
	aE = bq
	X = br
bq:
	eq = m.G1
	bt = 0
	if base.B2i32(eq == bt)|base.B2i32(bs == bt) != 0 {
		goto br
	}
	bu = W
bs:
	et = m.G1
	if et == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eE = m.G1
	if eE == 1 {
		d = j
		e = U
		f = l
		g = i
		h = 6
		goto a
	}
	Z = bw
	goto af
bl:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 16
	ec = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(V)))
	ee = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(V)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(V)+12))
	aC = ed
	W = ee
	bq = eg
	br = ef
	goto bm
bu:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aC
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aE
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 16
	bw = 0
	goto j
bn:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	bs = en
	goto bo
bp:
	ep = m.G0
	aD = ep - 16
	m.G0 = aD
	aE = aD + 12
	X = aD
	goto bq
br:
	m.StepsLeft = b - 1
	er = Fn5973(m, aC, W, aE)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		goto bu
	}
	bu = er
	goto bs
bt:
	eu = *(*int32)(unsafe.Add(a, uint32(X)+12))
	m.G0 = X + 16
	if bu != 0 {
		goto bv
	}
	bv = 2
bw:
	bw = bv
	goto j
bv:
	bv = eu
	goto bw
ag:
	n = i
	goto ah
ai:
	m.StepsLeft = b - 1
	eH = Fn315(m, j)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		d = j
		e = Z
		f = l
		g = n
		h = 7
		goto a
	}
	z = eH
	goto aj
ak:
	A = j
	goto al
am:
	if A != 0 {
		aQ = A
		goto f
	}
	if n != 0 {
		aQ = A
		goto f
	}
	aa = 0
	goto an
ao:
	B = 0
	eM = m.G1
	if eM == 2 {
		goto bx
	}
	D = 25220955
	r = B
	bx = B
	by = B
	aF = B
by:
	eW = m.G1
	if eW == 2 {
		goto bz
	}
	ab = B
bA:
	e3 = m.G1
	if e3 == 0 {
		goto bB
	}
	aG = bx
	p = by
bC:
	e7 = m.G1
	if e7 == 0 {
		goto bD
	}
	ac = aG
bE:
	e8 = m.G1
	bA = 0
	if base.B2i32(e8 == bA)|base.B2i32(ab == bA) != 0 {
		goto bF
	}
	ad = ac
bG:
	fb = m.G1
	if fb == 0 {
		goto bH
	}
	ae = aF
bI:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(ab == 1) != 0 {
		goto bJ
	}
	aH = r
bK:
	fg = m.G1
	if fg == 0 {
		goto bL
	}
	aI = D
	aJ = aH
	aK = ad
bM:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(ab == 2) != 0 {
		goto bN
	}
k:
	fm = m.G1
	if fm == 0 {
		goto bO
	}
l:
	fw = m.G1
	if fw == 1 {
		d = aa
		e = z
		f = l
		g = n
		h = 8
		goto a
	}
	goto ap
bx:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 20
	eQ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(C)))
	eS = *(*int32)(unsafe.Add(a, uint32(C)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(C)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = eR
	r = eV
	bx = eS
	by = eT
	aF = eU
	goto by
b:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = aP
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aL
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aO
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 20
	goto l
bz:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	ab = e2
	goto bA
bB:
	e4 = m.G0
	bz = e4 - 16
	m.G0 = bz
	m.StepsLeft = b - 1
	e5 = Fn10976(m)
	a = m.M
	b = m.StepsLeft
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	aG = base.B2i32(e6 == 2)
	p = bz
	goto bC
bD:
	if aG != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = r
	ac = p + 8
	goto bE
bF:
	m.StepsLeft = b - 1
	e9 = Fn11098(m, ac)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		aL = D
		aM = r
		aN = ac
		aO = aF
		aP = 0
		goto b
	}
	ad = e9
	goto bG
bH:
	fc = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ae = fc
	goto bI
bJ:
	m.StepsLeft = b - 1
	fe = Fn5044(m, 0, ad, ae, D, r)
	a = m.M
	b = m.StepsLeft
	bB = 1
	ff = m.G1
	if ff == bB {
		aL = D
		aM = r
		aN = ad
		aO = ae
		aP = bB
		goto b
	}
	aH = fe
	goto bK
bL:
	fh = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aH
	fi = *(*int32)(unsafe.Add(a, _consts[5]))
	aI = fh
	aJ = fi
	aK = p + 12
	goto bM
bN:
	bC = 1
	m.StepsLeft = b - 1
	fk = Fn10953(m, aI, aJ, bC, aK)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == bC {
		aL = aI
		aM = aJ
		aN = aK
		aO = ae
		aP = 2
		goto b
	}
	goto k
bO:
	m.G0 = p + 16
	goto l
aq:
	aR = 0
	bD = base.B2i32(l == aR)
	bE = base.B2i32(n == aR)
	if n == aR {
		F = bD
		v = z
		G = bE
		H = n
		goto g
	}
	bF = bD
	bG = bE
	goto ar
as:
	bH = 0
	fA = m.G1
	if fA == 2 {
		goto bP
	}
	bI = bH
bQ:
	fH = m.G1
	if fH == 2 {
		goto bR
	}
	bJ = bH
bS:
	fO = m.G1
	if fO == 0 {
		goto bT
	}
	aS = bI
bU:
	fQ = m.G1
	bL = 0
	if base.B2i32(fQ == bL)|base.B2i32(bJ == bL) != 0 {
		goto bV
	}
c:
	f2 = m.G1
	if f2 == 1 {
		d = s
		e = t
		f = af
		g = u
		h = 9
		goto a
	}
	goto at
bP:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	bI = fG
	goto bQ
bW:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = bM
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	bN = 4
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + bN
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = aS
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + bN
	goto c
bR:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	bJ = fN
	goto bS
bT:
	fP = *(*int32)(unsafe.Add(a, _consts[6]))
	bK = *(*int32)(unsafe.Add(a, uint32(fP+560)))
	if bK&-3 == 0 {
		goto c
	}
	aS = bK
	goto bU
bV:
	bM = 0
	m.StepsLeft = b - 1
	Fn5944(m, aS, 4697, bM)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		goto bW
	}
	goto c
au:
	aT = *(*int32)(unsafe.Add(a, _consts[7]))
	if aT == 2 {
		F = s
		v = t
		G = aT
		H = u
		goto g
	}
	ag = aT
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5944(m, ag, 234, 2)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		d = s
		e = t
		f = ag
		g = u
		h = 10
		goto a
	}
	goto ax
ay:
	if F != 0 {
		cb = F
		goto aI
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[0]))
	I = base.B2i32(f7 != 2)
	goto az
aA:
	bO = f8
	goto aB
aC:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(c == 11) != 0 {
		goto bX
	}
bY:
	gQ = m.G1
	if gQ == 0 {
		goto bZ
	}
b0:
	goto aD
bX:
	aU = 0
	ga = m.G1
	if ga == 2 {
		goto b1
	}
	aV = aU
	aW = aU
b2:
	gh = m.G1
	if gh == 2 {
		goto b3
	}
	ah = aU
b4:
	gp = m.G1
	bQ = 0
	if base.B2i32(gp == bQ)|base.B2i32(ah == bQ) != 0 {
		goto b5
	}
	bR = aV
b6:
	gs = m.G1
	gt = m.G1
	if gt != 0 {
		goto b7
	}
	gu = *(*int32)(unsafe.Add(a, _consts[6]))
	bS = *(*int32)(unsafe.Add(a, uint32(gu+572)))
	ai = bS
	bT = base.B2i32(bS&2 == 0)
b8:
	if bT != 0 {
		goto b9
	}
	bU = 1
ca:
	if bU != 0 {
		goto cb
	}
	aj = ai
cc:
	gB = m.G1
	gC = m.G1
	if gC != 0 {
		goto cd
	}
	bY = base.B2i32(aj&4 == 0)
ce:
	if bY != 0 {
		goto cf
	}
	bZ = 1
cg:
	if bZ != 0 {
		goto ch
	}
m:
	gP = m.G1
	if gP == 1 {
		d = I
		e = v
		f = G
		g = H
		h = 11
		goto a
	}
	goto bY
b1:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 8
	ge = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(bP)))
	gg = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	aV = gf
	aW = gg
	goto b2
d:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = aY
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aX
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = aW
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 8
	goto m
b3:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	ah = gn
	goto b4
b5:
	m.StepsLeft = b - 1
	gq = Fn11455(m, 4763)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		aX = aV
		aY = 0
		goto d
	}
	bR = gq
	goto b6
b7:
	ai = bR
	bT = aW
	goto b8
b9:
	bU = gs
	goto ca
cb:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(ah == 1) != 0 {
		goto ci
	}
	bW = ai
cj:
	gy = m.G1
	if gy != 0 {
		goto ck
	}
	gz = *(*int32)(unsafe.Add(a, _consts[6]))
	gA = *(*int32)(unsafe.Add(a, uint32(gz+572)))
	bX = gA
cl:
	aj = bX
	goto cc
ci:
	m.StepsLeft = b - 1
	gw = Fn11455(m, 4764)
	a = m.M
	b = m.StepsLeft
	bV = 1
	gx = m.G1
	if gx == bV {
		aX = ai
		aY = bV
		goto d
	}
	bW = gw
	goto cj
ck:
	bX = bW
	goto cl
cd:
	bY = aj
	goto ce
cf:
	bZ = gB
	goto cg
ch:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(ah == 2) != 0 {
		goto cm
	}
cn:
	goto m
cm:
	m.StepsLeft = b - 1
	gE = Fn11455(m, 4765)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		aX = aj
		aY = 2
		goto d
	}
	goto cn
bZ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 1
	goto b0
aE:
	b1 = 0
	gS = m.G1
	if gS == 2 {
		goto co
	}
	aZ = b1
cp:
	gZ = m.G1
	if gZ == 2 {
		goto cq
	}
	a0 = b1
cr:
	g6 = m.G1
	g7 = m.G1
	if g7 != 0 {
		goto cs
	}
	g8 = *(*int32)(unsafe.Add(a, _consts[6]))
	b2 = *(*int32)(unsafe.Add(a, uint32(g8+560)))
	a1 = b2
	b3 = base.B2i32(b2&-3 == 0)
ct:
	if b3 != 0 {
		goto cu
	}
	b4 = 1
cv:
	a2 = 0
	g9 = m.G1
	if base.B2i32(g9 == a2)|base.B2i32(a0 == a2) != 0 {
		goto cw
	}
	b5 = a2
cx:
	if b5 != 0 {
		goto cy
	}
cz:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(a0 == 1) != 0 {
		goto cA
	}
cB:
	hd = m.G1
	if hd == 0 {
		goto cC
	}
n:
	ho = m.G1
	if ho == 1 {
		d = I
		e = v
		f = G
		g = H
		h = 12
		goto a
	}
	goto aF
co:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 4
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	aZ = gY
	goto cp
o:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = b9
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	ca = 4
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + ca
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = a1
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + ca
	goto n
cq:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	a0 = g5
	goto cr
cs:
	a1 = aZ
	b3 = aZ
	goto ct
cu:
	b4 = g6
	goto cv
cw:
	b5 = b4
	goto cx
cy:
	b6 = 0
	m.StepsLeft = b - 1
	Fn5944(m, a1, 4697, b6)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		b9 = b6
		goto o
	}
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn7118(m)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	hc = m.G1
	if hc == b7 {
		b9 = b7
		goto o
	}
	goto cB
cC:
	b8 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(b8+568))) = 2
	*(*int64)(unsafe.Add(a, uint32(b8+560))) = 8589934592
	goto n
aG:
	a3 = 2
	*(*int32)(unsafe.Add(a, _consts[8])) = a3
	*(*int32)(unsafe.Add(a, _consts[7])) = a3
	*(*int32)(unsafe.Add(a, _consts[9])) = a3
	a4 = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = a4
	*(*int32)(unsafe.Add(a, _consts[11])) = a4
	*(*int32)(unsafe.Add(a, _consts[0])) = a4
	goto aH
aJ:
	m.StepsLeft = b
	return v
aL:
	hs = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = hs
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5036(m, a5, 25291255, 0)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		d = a5
		e = cd
		f = ce
		g = cf
		h = 13
		goto a
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn462(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, a4, a5, a6, a7, a8, v, a9, ba, bb, bc, bd, be, f, aG, C int32
	var D, j, E, bf, bg, bh, bi, bj, bk, bl, i, bm, w, bn, bo, aH int32
	var aI, V, an, W, bp, F, aJ, ao, ap, aq, bq, aK, br, bs, ar, as int32
	var bt, aL, bu, at, bv, bw, X, Y, d, bx, au, by, bz, bA, bB, bC int32
	var G, bD, bE, bF, bG, bH, av, aw, Z, aM, aN, bI, bJ, bK, bL, bM int32
	var bN, bO, aO, bP, bQ, ax, aP, bR, bS, bT, ay, az, bU, aQ, bV, bW int32
	var aR, bX, bY, bZ, b0, b1, b2, b3, H, b4, b5, b6, aS, aT, b7, c int32
	var b8, aU, e, aa, k, x, b9, ca, l, cb, aV, aW, aA, ab, ac, cc int32
	var ad, aB, aC, cd, ce, cf, aX, cg, ch, ae, aY, y, I, ci, cj, g int32
	var ck, aZ, a0, aD, af, ag, cl, ah, aE, aF, cm, cn, co, a1, cp, cq int32
	var h, cr, z, J, K, L, N, O, cs, ct, cu, P, Q, A, R, S int32
	var T, cv, cw, cx, ai, aj, U, ak, al, am, cy, cz, cA, n, o, p int32
	var q, r, s, t, cB, cC, cD, cE, cF, cG, B, cH, cI, cJ int32
	var cK, cL, cM, a2, cN, cO, cP, a3 int64
	u = 0
	a4 = m.G1
	if a4 == 2 {
		goto f
	}
	f = l0
	aG = u
	C = u
	D = u
	j = u
	E = u
g:
	bf = m.G1
	if bf == 2 {
		goto h
	}
	i = u
i:
	bm = m.G1
	if bm != 0 {
		goto j
	}
	w = base.B2i32(f == 0)
k:
	bn = m.G1
	if bn == 0 {
		goto l
	}
	V = w
	an = C
	W = D
m:
	bp = m.G1
	if bp == 0 {
		goto n
	}
	ap = an
	aq = E
o:
	bq = m.G1
	aK = 0
	if base.B2i32(bq == aK)|base.B2i32(i == aK) != 0 {
		goto p
	}
q:
	bs = m.G1
	if bs == 0 {
		goto r
	}
	ar = ap
	as = aq
s:
	bt = m.G1
	if bt == 0 {
		goto t
	}
	X = f
	Y = V
	d = W
u:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	c = ar
w:
	b8 = m.G1
	if b8 == 0 {
		goto x
	}
	e = X
	aa = Y
	k = j
	x = as
y:
	b9 = m.G1
	if b9 == 0 {
		goto z
	}
	aA = aa
	ab = k
	ac = x
A:
	cc = m.G1
	if cc == 0 {
		goto B
	}
	aC = aA
C:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(i == 2) != 0 {
		goto D
	}
E:
	cf = m.G1
	if cf == 0 {
		goto F
	}
	aX = aC
G:
	cg = m.G1
	if cg == 0 {
		goto H
	}
	aY = aX
	y = ab
	I = ac
I:
	ci = m.G1
	if ci == 0 {
		goto J
	}
	aD = aY
	af = y
	ag = I
K:
	cl = m.G1
	if cl == 0 {
		goto L
	}
	aF = aD
M:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
O:
	co = m.G1
	if co == 0 {
		goto P
	}
	a1 = aF
Q:
	cp = m.G1
	if cp == 0 {
		goto R
	}
	z = e
	J = a1
	K = c
	L = d
	N = af
	O = ag
b:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(i == 4) != 0 {
		goto S
	}
T:
	cu = m.G1
	if cu == 0 {
		goto U
	}
	P = z
	Q = J
	A = K
	R = L
	S = N
	T = O
c:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(i == 5) != 0 {
		goto V
	}
W:
	cx = m.G1
	if cx == 0 {
		goto X
	}
	ai = P
	aj = Q
	U = A
	ak = R
	al = S
	am = T
d:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(i == 6) != 0 {
		goto Y
	}
Z:
	cA = m.G1
	if cA == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 24
	a8 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(v)+20))
	be = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = a9
	aG = be
	C = ba
	D = bb
	j = bc
	E = bd
	goto g
a:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = t
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(B))) = n
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = s
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 24
	m.StepsLeft = b
	return 0
h:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	i = bl
	goto i
j:
	w = aG
	goto k
l:
	if w != 0 {
		z = f
		J = w
		K = C
		L = D
		N = j
		O = E
		goto b
	}
	if f&3 != 0 {
		z = f
		J = w
		K = C
		L = D
		N = j
		O = E
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if bo&31 != 12 {
		z = f
		J = w
		K = C
		L = D
		N = j
		O = E
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aI = aH & -2
	V = aH
	an = aI
	W = aI
	goto m
n:
	F = an
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = base.B2i32(F == 25600628)
	if F == 25600628 {
		ar = F
		as = aJ
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if ao != 0 {
		F = ao
		goto ab
	}
	ap = ao
	aq = aJ
	goto o
p:
	m.StepsLeft = b - 1
	Fn5076(m, W, 25600628)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		n = f
		o = V
		p = ap
		q = W
		r = j
		s = aq
		t = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aL = f + 20
	if V&1 == 0 {
		goto ac
	}
	at = aL
ad:
	bv = *(*int32)(unsafe.Add(a, uint32(at)))
	bw = *(*int32)(unsafe.Add(a, _consts[12]))
	X = bw
	Y = bv
	d = at
	goto u
ac:
	bu = *(*int32)(unsafe.Add(a, uint32(aL)))
	at = bu
	goto ad
v:
	au = 0
	by = m.G1
	if by == 2 {
		goto ae
	}
	av = X
	aw = 36
	Z = 25600628
	aM = au
	aN = au
af:
	bI = m.G1
	if bI == 2 {
		goto ag
	}
	aO = au
ah:
	bP = m.G1
	if bP == 0 {
		goto ai
	}
	ay = aM
	az = aN
aj:
	bU = m.G1
	aQ = 0
	if base.B2i32(bU == aQ)|base.B2i32(aO == aQ) != 0 {
		goto ak
	}
	aR = Z
al:
	bX = m.G1
	if bX == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aT = 1
	b7 = m.G1
	if b7 == aT {
		n = X
		o = Y
		p = ar
		q = d
		r = j
		s = as
		t = aT
		goto a
	}
	c = aS
	goto w
ae:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 20
	bC = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	bE = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(G)+16))
	av = bD
	aw = bE
	Z = bF
	aM = bH
	aN = bG
	goto af
an:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(H))) = av
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = ay
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 20
	aS = 0
	goto e
ag:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aO = bO
	goto ah
ai:
	bQ = m.G0
	ax = bQ - 16
	m.G0 = ax
	m.StepsLeft = b - 1
	aP = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = aP
	bR = *(*int32)(unsafe.Add(a, uint32(aP+28)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+328)))
	ay = bT
	az = ax
	goto aj
ak:
	m.StepsLeft = b - 1
	bV = Fn5613(m, ay, av, aw, Z)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto an
	}
	aR = bV
	goto al
am:
	m.G0 = az + 16
	aS = aR
	goto e
x:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = c + 20
	aa = Y & 128
	k = aU & 1
	x = aU
	goto y
z:
	if aa != 0 {
		aY = aa
		y = k
		I = x
		goto I
	}
	if k == 0 {
		goto ao
	}
	l = e
ap:
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 5335732447000657921
	*(*int64)(unsafe.Add(a, uint32(l))) = 1
	if c == 0 {
		P = e
		Q = l
		A = c
		R = d
		S = k
		T = x
		goto c
	}
	if c&3 != 0 {
		P = e
		Q = l
		A = c
		R = d
		S = k
		T = x
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if cb&31 != 12 {
		P = e
		Q = l
		A = c
		R = d
		S = k
		T = x
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = aV & -2
	aA = aW
	ab = aV
	ac = aW
	goto A
ao:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	l = ca
	goto ap
B:
	ad = aA
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 25600628 {
		aX = ad
		goto G
	}
	aB = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	if aB != 0 {
		ad = aB
		goto aq
	}
	aC = aB
	goto C
D:
	m.StepsLeft = b - 1
	Fn5076(m, ac, 25600628)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		n = e
		o = aC
		p = c
		q = d
		r = ab
		s = ac
		t = 2
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if ab&1 == 0 {
		goto ar
	}
	ae = e
as:
	cK = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = cM
	m.StepsLeft = b
	return c
ar:
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = ch
	goto as
J:
	if y == 0 {
		goto at
	}
	g = e
au:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 5335732447000657921
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = a2
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = a2
	*(*int64)(unsafe.Add(a, uint32(g))) = 131
	if c == 0 {
		ai = e
		aj = g
		U = c
		ak = d
		al = y
		am = I
		goto d
	}
	if c&3 != 0 {
		ai = e
		aj = g
		U = c
		ak = d
		al = y
		am = I
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if ck&31 != 12 {
		ai = e
		aj = g
		U = c
		ak = d
		al = y
		am = I
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = aZ & -2
	aD = a0
	af = aZ
	ag = a0
	goto K
at:
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	g = cj
	goto au
L:
	ah = aD
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 25600628 {
		a1 = ah
		goto Q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ah)+52))
	if aE != 0 {
		ah = aE
		goto av
	}
	aF = aE
	goto M
N:
	m.StepsLeft = b - 1
	Fn5076(m, ag, 25600628)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		n = e
		o = aF
		p = c
		q = d
		r = af
		s = ag
		t = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if af&1 == 0 {
		goto aw
	}
	h = e
ax:
	cN = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cP
	a3 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(h))) = a3
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	cr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(h))) = base.I32_wrap_i64(a3) | 10
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cr & 66977792
	m.StepsLeft = b
	return c
aw:
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	h = cq
	goto ax
S:
	m.StepsLeft = b - 1
	Fn5077(m, z, 25261270)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		n = z
		o = J
		p = K
		q = L
		r = N
		s = O
		t = 4
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	Fn5077(m, A, 25261270)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		n = P
		o = Q
		p = A
		q = R
		r = S
		s = T
		t = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = b - 1
	Fn5077(m, U, 25261270)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		n = ai
		o = aj
		p = U
		q = ak
		r = al
		s = am
		t = 6
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn648(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aX, aY, aZ, a0, a1, h, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, S, F, ay, az, T, G, o, p, k, l, bc, bd, be, bf, bg int32
	var bh, bi, n, bj, bk, ae, U, c, bl, aA, aB, aC, bm, bn, aD, bo int32
	var d, V, bp, af, bq, br, ag, bs, aE, bt, aF, bu, f, W, H, bv int32
	var bw, bx, g, by, I, bz, bA, aG, aH, X, ah, Y, bB, J, aI, ai int32
	var aj, ak, bC, bD, bE, aJ, aK, bF, aL, bG, D, bH, bI, al, bJ, e int32
	var Z, q, K, L, N, bK, bL, bM, bN, bO, bP, bQ, aM, aN, aO, bR int32
	var am, aP, an, bS, E, aa, bT, aQ, aR, O, ab, bU, aS, ao, r, s int32
	var bV, bW, bX, ac, bY, bZ, ad, aT, aU, ap, b0, aV, aW, P, Q, R int32
	var b1, aq, ar, as, at, au, av, aw, ax, b2, b3, b4, t, u, v, w int32
	var x, y, z, A, B, C, b5, b6, b7, b8, b9, ca, i, cb, cc, cd int32
	j = 0
	aX = m.G1
	if aX == 2 {
		goto d
	}
	S = l0
	F = l1
	ay = j
	az = j
	T = j
	G = j
	o = j
	p = j
	k = j
	l = j
e:
	bc = m.G1
	if bc == 2 {
		goto f
	}
	n = j
g:
	bj = m.G1
	if bj == 0 {
		goto h
	}
	U = ay
	c = az
i:
	bl = m.G1
	aA = 0
	if base.B2i32(bl == aA)|base.B2i32(n == aA) != 0 {
		goto j
	}
k:
	bn = m.G1
	if bn == 0 {
		goto l
	}
	d = S
	V = U
m:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(n == 1) != 0 {
		goto n
	}
o:
	br = m.G1
	if br == 0 {
		goto p
	}
	f = F
	W = V
	H = T
q:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(n == 2) != 0 {
		goto r
	}
	g = G
s:
	by = m.G1
	if by != 0 {
		goto t
	}
	I = g & 3
u:
	bz = m.G1
	if bz == 0 {
		goto v
	}
	X = I
	ah = H
	Y = o
w:
	bB = m.G1
	if bB == 0 {
		goto x
	}
	aj = ah
	ak = p
y:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(n == 3) != 0 {
		goto z
	}
A:
	bE = m.G1
	if bE == 0 {
		goto B
	}
	aJ = aj
	aK = ak
C:
	bF = m.G1
	if bF == 0 {
		goto D
	}
	e = X
	Z = aJ
	q = Y
	K = aK
	L = k
	N = l
E:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(n == 4) != 0 {
		goto F
	}
G:
	bM = m.G1
	if bM == 0 {
		goto H
	}
	am = d
	aP = f
	an = Z
I:
	bS = m.G1
	if bS == 0 {
		goto J
	}
	ao = am
	r = aP
	s = an
K:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(n == 5) != 0 {
		goto L
	}
	ac = ao
M:
	bY = m.G1
	if bY == 0 {
		goto N
	}
	aT = ac
	aU = r
	ap = s
O:
	b0 = m.G1
	if b0 == 0 {
		goto P
	}
Q:
	P = aT
	Q = aU
	R = ap
b:
	b1 = m.G1
	if b1 == 0 {
		goto R
	}
	aq = P
	ar = Q
	as = e
	at = R
	au = q
	av = K
	aw = L
	ax = N
c:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(n == 6) != 0 {
		goto S
	}
T:
	b4 = m.G1
	if b4 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 40
	a1 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	S = a2
	F = bb
	ay = a3
	az = a4
	T = a5
	G = a6
	o = a7
	p = a8
	k = a9
	l = ba
	goto e
a:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = C
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = B
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 40
	m.StepsLeft = b
	return 0
f:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	n = bi
	goto g
h:
	bk = m.G0
	ae = bk - 32
	m.G0 = ae
	U = ae + 24
	c = ae
	goto i
j:
	aB = 0
	aC = 1
	m.StepsLeft = b - 1
	Fn626(m, U, S, aB, aC)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == aC {
		t = S
		u = F
		v = U
		w = T
		x = G
		y = o
		z = p
		A = k
		B = l
		C = aB
		goto a
	}
	goto k
l:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	bo = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bo
	d = aD
	V = c + 24
	goto m
n:
	af = 1
	m.StepsLeft = b - 1
	Fn626(m, V, F, 0, af)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == af {
		t = d
		u = F
		v = V
		w = T
		x = G
		y = o
		z = p
		A = k
		B = l
		C = af
		goto a
	}
	goto o
p:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	bs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bs
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aF = 9
	bu = base.I32_div_u_s((aE+bt)*aF+8, aF)
	f = ag
	W = bu
	H = aE
	goto q
r:
	m.StepsLeft = b - 1
	bw = Fn627(m, W)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		t = d
		u = f
		v = W
		w = H
		x = G
		y = o
		z = p
		A = k
		B = l
		C = 2
		goto a
	}
	g = bw
	goto s
t:
	I = W
	goto u
v:
	if I != 0 {
		aq = d
		ar = f
		as = I
		at = H
		au = o
		av = p
		aw = k
		ax = l
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if bA&31 != 12 {
		aq = d
		ar = f
		as = I
		at = H
		au = o
		av = p
		aw = k
		ax = l
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aH = aG & -2
	X = aH
	ah = aH
	Y = aG
	goto w
x:
	J = ah
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = base.B2i32(J == 25612400)
	if J == 25612400 {
		aJ = J
		aK = aI
		goto C
	}
	ai = *(*int32)(unsafe.Add(a, uint32(J)+52))
	if ai != 0 {
		J = ai
		goto V
	}
	aj = ai
	ak = aI
	goto y
z:
	m.StepsLeft = b - 1
	Fn5076(m, X, 25612400)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		t = d
		u = f
		v = X
		w = aj
		x = g
		y = Y
		z = ak
		A = k
		B = l
		C = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aL = g + 20
	if Y&1 == 0 {
		goto W
	}
	D = aL
X:
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 0
	bH = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+12)) = uint16(bH)
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	al = 16
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = D
	Z = bJ
	q = D + al
	K = bI
	L = d + al
	N = f + al
	goto E
W:
	bG = *(*int32)(unsafe.Add(a, uint32(aL)))
	D = bG
	goto X
F:
	m.StepsLeft = b - 1
	Fn647(m, Z, K, L, N, q)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		t = d
		u = f
		v = e
		w = Z
		x = g
		y = q
		z = K
		A = L
		B = N
		C = 4
		goto a
	}
	goto G
H:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bN + bO
	bP = int32(*(*int16)(unsafe.Add(a, uint32(d)+12)))
	bQ = int32(*(*int16)(unsafe.Add(a, uint32(f)+12)))
	aM = bP * bQ
	if aM <= 0 {
		goto Y
	}
	aN = 2
Z:
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(aN)
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = aO + bR
	aP = aO
	an = aM
	goto I
Y:
	aN = -2
	goto Z
J:
	E = am
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		aT = E
		aU = E
		ap = an
		goto O
	}
	aa = E - 1
	bT = *(*int32)(unsafe.Add(a, uint32(q+aa<<2)))
	if bT == 0 {
		E = aa
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	aQ = 1
	aR = e + 12
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = aQ - 1
	ab = aR + 4
	bU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bU == 0 {
		aQ = O
		aR = ab
		goto ab
	}
	if O == 0 {
		P = aa
		Q = O
		R = ab
		goto b
	}
	aS = aa + O + 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aS
	ao = aS
	r = O
	s = ab
	goto K
L:
	m.StepsLeft = b - 1
	bW = Fn632(m, e, r)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		t = ao
		u = r
		v = e
		w = s
		x = g
		y = q
		z = K
		A = L
		B = N
		C = 5
		goto a
	}
	ac = bW
	goto M
N:
	if ac == 0 {
		P = ac
		Q = r
		R = s
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = bZ << 2
	if ad == 0 {
		P = ad
		Q = r
		R = s
		goto b
	}
	base.MemoryCopy(m, q, s, ad)
	P = ad
	Q = r
	R = s
	goto b
P:
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 1
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aV
	if ap <= aV {
		goto ac
	}
	aW = 1
ad:
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(aW)
	goto Q
ac:
	aW = -1
	goto ad
R:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 8
	m.G0 = c + 32
	m.StepsLeft = b
	return g
S:
	m.StepsLeft = b - 1
	Fn5077(m, g, 25241816)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		t = aq
		u = ar
		v = as
		w = at
		x = g
		y = au
		z = av
		A = aw
		B = ax
		C = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn767(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, cG, cH, cI, cJ, cK, x, cL, cM, cN, cO, cP, cQ, n, a8, ar int32
	var a9, o, f, cR, cS, cT, cU, cV, cW, cX, e, cY, ba, bb, as, r int32
	var cZ, bc, P, c0, c1, c2, c3, c4, Q, c5, c6, c7, c8, t, bd, be int32
	var bf, c9, da, db, dc, dd, de, df, bg, dg, dh, at, bh, C, di, dj int32
	var au, R, av, aw, dk, bi, dl, dm, S, dn, bj, do, dp, ax, dq, dr int32
	var ds, dt, du, dv, T, dw, dx, dy, bk, dz, d, dA, dB, U, dC, V int32
	var dD, bl, W, dE, ay, y, bm, bn, bo, bp, az, bq, br, bs, aA, bt int32
	var bu, dF, D, bv, X, dG, E, dH, dI, dJ, dK, dL, F, dM, dN, dO int32
	var dP, dQ, Y, bw, bx, by, bz, dR, dS, dT, dU, dV, dW, dX, Z, dY int32
	var dZ, bA, bB, bC, aB, d0, d1, G, H, I, aa, d2, bD, ab, d3, bE int32
	var d4, d5, J, d6, bF, z, bG, d7, bH, ac, d8, d9, bI, ea, A, eb int32
	var aC, ec, ad, ed, ee, aD, ef, eg, bJ, eh, aE, aF, aG, aH, ei, ej int32
	var ek, el, em, en, K, eo, ep, eq, bK, bL, er, c, es, bM, et, eu int32
	var ev, bN, ew, ex, ey, ez, eA, aI, eB, eC, eD, aJ, L, aK, eE, eF int32
	var eG, eH, eI, eJ, eK, aL, eL, eM, ae, eN, bO, bP, eO, eP, af, eQ int32
	var eR, aM, eS, eT, bQ, eU, bR, eV, bS, bT, bU, eW, eX, eY, eZ, e0 int32
	var e1, aN, e2, e3, e4, bV, e5, aO, e6, e7, e8, aP, e9, bW, fa, fb int32
	var fc, fd, fe, ff, fg, p, fh, fi, fj, fk, fl, fm, fn, bX, fo, bY int32
	var fp, fq, bZ, b0, fr, b1, fs, ft, b2, ag, fu, fv, fw, fx, fy, fz int32
	var b3, fA, fB, fC, fD, fE, b4, fF, ah, fG, fH, N, fI, b5, fJ, fK int32
	var aQ, fL, ai, fM, aR, fN, fO, fP, fQ, fR, b6, fS, fT, aj, b7, fU int32
	var fV, fW, fX, fY, fZ, f0, b8, f1, b9, u, ca, f2, f3, f4, cb, f5 int32
	var f6, aS, f7, cc, f8, f9, ga, gb, gc, gd, ge, cd, gf, gg, gh, ce int32
	var gi, cf, gj, aT, cg, gk, gl, ch, ci, q, ak, v, gm, O, gn, al int32
	var gp, gq, gr, gs, gt, am, gu, gv, gw, gx, an, aU, cj, ck, gy, gz int32
	var gA, gB, gC, gD, gE, cl, gF, gG, gH, aV, aW, gI, cm, gJ, gK, cn int32
	var gL, gM, gN, gO, gP, gQ, gR, ao, gS, gT, gU, co, gV, w, gW, cp int32
	var gX, gY, aX, cq, cr, aY, aZ, ap, cs, ct, cu, cv, gZ, a0, g0, cw int32
	var g1, cx, g2, a1, cy, a2, cz, a3, g3, g4, a4, cA, g5, a5, aq, g6 int32
	var g7, g8, a6, g9, cB, ha, hb, cC, hc, cD, cE, cF, hd, he, a7, hf int32
	var hg, hh, g, h, i, j, k, l, hi, hj, hk, hl, hm, hn, B, ho int32
	var hp, hq int32
	_ = et
	s = 0
	cG = m.G1
	if cG == 2 {
		goto r
	}
	n = l0
	a8 = s
	ar = s
	a9 = s
	o = s
	f = s
s:
	cR = m.G1
	if cR == 2 {
		goto t
	}
	e = s
u:
	cY = m.G1
	if cY == 0 {
		goto v
	}
	as = a8
	r = a9
w:
	cZ = m.G1
	bc = 0
	if base.B2i32(cZ == bc)|base.B2i32(e == bc) != 0 {
		goto x
	}
	d = as
y:
	dA = m.G1
	if dA == 0 {
		goto z
	}
	X = ar
A:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
	c = X
C:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
E:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	aO = d
G:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	aP = aO
I:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(e == 5) != 0 {
		goto J
	}
	ah = n
K:
	fG = m.G1
	if fG == 0 {
		goto L
	}
	N = aP
M:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(e == 6) != 0 {
		goto N
	}
	aQ = ah
O:
	fL = m.G1
	if fL == 0 {
		goto P
	}
	ai = aQ
Q:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(e == 7) != 0 {
		goto R
	}
	cf = ai
S:
	gj = m.G1
	if gj == 0 {
		goto T
	}
	q = cf
	ak = N
	v = o
U:
	gm = m.G1
	if gm == 0 {
		goto V
	}
	O = ak
W:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(e == 8) != 0 {
		goto X
	}
	w = f
Y:
	gW = m.G1
	if gW == 0 {
		goto Z
	}
	a5 = q
	aq = O
aa:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(e == 9) != 0 {
		goto ab
	}
	a6 = a5
ac:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(e == 10) != 0 {
		goto ad
	}
	cC = a6
ae:
	hc = m.G1
	if hc == 0 {
		goto af
	}
	cD = cC
	cE = aq
	cF = w
ag:
	hd = m.G1
	if hd == 0 {
		goto ah
	}
	a7 = cD
ai:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(e == 11) != 0 {
		goto aj
	}
ak:
	hh = m.G1
	if hh == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 24
	cK = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(x)))
	cM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	n = cL
	a8 = cQ
	ar = cM
	a9 = cN
	o = cO
	f = cP
	goto s
a:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = l
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = k
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 24
	m.StepsLeft = b
	return 0
t:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	e = cX
	goto u
v:
	ba = m.G0
	bb = ba - 16
	m.G0 = bb
	as = ba
	r = bb
	goto w
x:
	P = 0
	c0 = m.G1
	if c0 == 2 {
		goto am
	}
	t = n
	bd = P
	be = P
	bf = P
an:
	c9 = m.G1
	if c9 == 2 {
		goto ao
	}
	bg = P
ap:
	dg = m.G1
	if dg == 0 {
		goto aq
	}
	au = t
	R = bd
	av = be
	aw = bf
ar:
	dk = m.G1
	bi = 0
	if base.B2i32(dk == bi)|base.B2i32(bg == bi) != 0 {
		goto as
	}
	S = R
at:
	dn = m.G1
	if dn == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dz = m.G1
	if dz == 1 {
		g = n
		h = as
		i = ar
		j = o
		k = f
		l = 0
		goto a
	}
	d = bk
	goto y
am:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 16
	c4 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	c6 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	t = c5
	bd = c6
	be = c8
	bf = c7
	goto an
av:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(T))) = au
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = av
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 16
	bk = 0
	goto g
ao:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bg = df
	goto ap
aq:
	dh = m.G0
	at = dh - 16
	m.G0 = at
	if t == 0 {
		goto h
	}
	if t&3 != 0 {
		goto h
	}
	C = t + 4
b:
	di = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	dj = Fn7578(m, di)
	a = m.M
	b = m.StepsLeft
	au = 0
	R = dj
	av = at + 15
	aw = at
	goto ar
h:
	switch t {
	case 0:
		C = 28506244
		goto b
	default:
	case 2:
		goto aw
	case 6:
		goto ax
	}
	if t&1 != 0 {
		goto ay
	}
	bh = 28507740
az:
	C = bh
	goto b
ax:
	C = 28506240
	goto b
aw:
	C = 28506236
	goto b
ay:
	bh = 28506172
	goto az
as:
	m.StepsLeft = b - 1
	dl = Fn10559(m, R, av, 4920)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto av
	}
	S = dl
	goto at
au:
	if S == 2 {
		ax = au
		goto i
	}
	bj = S + 16
	do = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if do&32 == 0 {
		ax = bj
		goto i
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bj)))
	ax = dp
i:
	m.G0 = aw + 16
	bk = ax
	goto g
z:
	if d&3 == 0 {
		y = d
		goto c
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dB == 0 {
		goto aA
	}
	U = d + 1
	if U&3 == 0 {
		y = U
		goto c
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if dC == 0 {
		D = U
		goto d
	}
	V = d + 2
	if V&3 == 0 {
		y = V
		goto c
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if dD == 0 {
		D = V
		goto d
	}
	bl = 3
	W = d + bl
	if W&bl == 0 {
		y = W
		goto c
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if dE == 0 {
		D = W
		goto d
	}
	ay = d + 4
	if ay&3 != 0 {
		D = ay
		goto d
	}
	y = ay
c:
	bm = y - 5
	bn = y - 4
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = 4
	bp = bm + bo
	az = bn + bo
	bq = *(*int32)(unsafe.Add(a, uint32(az)))
	br = -2139062144
	if (16843008-bq|bq)&br == br {
		bm = bp
		bn = az
		goto aB
	}
	bs = bp
	aA = az
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = 1
	bu = bs + bt
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if dF != 0 {
		bs = bu
		aA = aA + bt
		goto aC
	}
	D = bu
d:
	bv = D - d
aD:
	X = bv + 69
	goto A
aA:
	bv = 0
	goto aD
B:
	E = 0
	dH = m.G1
	if dH == 2 {
		goto aE
	}
	Y = X
	bw = E
	bx = E
	by = E
	bz = E
aF:
	dR = m.G1
	if dR == 2 {
		goto aG
	}
	Z = E
aH:
	dY = m.G1
	if dY == 0 {
		goto aI
	}
	G = bw
	H = bx
	I = by
	aa = bz
aJ:
	d2 = m.G1
	if d2 == 0 {
		goto aK
	}
	ab = Y
aL:
	d3 = m.G1
	bE = 0
	if base.B2i32(d3 == bE)|base.B2i32(Z == bE) != 0 {
		goto aM
	}
	J = G
aN:
	d6 = m.G1
	if d6 == 0 {
		goto aO
	}
	z = ab
	bG = J
aP:
	d7 = m.G1
	if d7 == 0 {
		goto aQ
	}
	ac = bG
aR:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(Z == 1) != 0 {
		goto aS
	}
	A = ac
aT:
	eb = m.G1
	if eb == 0 {
		goto aU
	}
	aC = H
aV:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(Z == 2) != 0 {
		goto aW
	}
	aD = z
aX:
	ef = m.G1
	if ef == 0 {
		goto aY
	}
aZ:
	bJ = A
a0:
	eh = m.G1
	if eh == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bL = 1
	er = m.G1
	if er == bL {
		g = n
		h = d
		i = X
		j = o
		k = f
		l = bL
		goto a
	}
	c = bK
	goto C
aE:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 20
	dL = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(F)))
	dN = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(F)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Y = dM
	bw = dQ
	bx = dN
	by = dO
	bz = dP
	goto aF
e:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = aH
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aE
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aa
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 20
	bK = 0
	goto j
aG:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	Z = dX
	goto aH
aI:
	dZ = m.G0
	bA = dZ - 16
	m.G0 = bA
	bB = Y + 17
	bC = 24
	if uint32(bC) < uint32(bB) {
		goto a2
	}
	aB = bC
a3:
	m.StepsLeft = b - 1
	d0 = Fn5755(m, aB)
	a = m.M
	b = m.StepsLeft
	d1 = *(*int32)(unsafe.Add(a, _consts[13]))
	G = base.B2i32(d0 == 0)
	H = aB
	I = bA
	aa = d1
	goto aJ
a2:
	aB = bB
	goto a3
aK:
	if G != 0 {
		z = Y
		bG = G
		goto aP
	}
	m.StepsLeft = b - 1
	bD = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bD
	ab = bD
	goto aL
aM:
	m.StepsLeft = b - 1
	d4 = Fn5601(m, ab, aa, 5, H)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		aE = ab
		aF = G
		aG = H
		aH = 0
		goto e
	}
	J = d4
	goto aN
aO:
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(J+16))) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(J+12))) = bF
	bJ = J
	goto a0
aQ:
	m.StepsLeft = b - 1
	bH = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bH
	ac = bH
	goto aR
aS:
	m.StepsLeft = b - 1
	d9 = Fn5601(m, ac, aa, 8197, 24)
	a = m.M
	b = m.StepsLeft
	bI = 1
	ea = m.G1
	if ea == bI {
		aE = z
		aF = ac
		aG = H
		aH = bI
		goto e
	}
	A = d9
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(A+20))) = z
	*(*int64)(unsafe.Add(a, uint32(A+12))) = 0
	aC = A + 16
	goto aV
aW:
	ad = 1
	m.StepsLeft = b - 1
	ed = Fn5803(m, ad, z, ad, ad)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == ad {
		aE = z
		aF = A
		aG = aC
		aH = 2
		goto e
	}
	aD = ed
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	eg = 0
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(eg)
	goto aZ
a1:
	m.G0 = I + 16
	bK = bJ
	goto j
D:
	bM = 2
	m.StepsLeft = b - 1
	et = Fn9518(m, c, 25332956, bM)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		g = n
		h = d
		i = c
		j = o
		k = f
		l = bM
		goto a
	}
	goto E
F:
	bN = 0
	ew = m.G1
	if ew == 2 {
		goto a4
	}
	aJ = c
	L = d
	aK = bN
a5:
	eE = m.G1
	if eE == 2 {
		goto a6
	}
	aL = bN
a7:
	eL = m.G1
	if eL == 0 {
		goto a8
	}
	ae = aJ
a9:
	eN = m.G1
	bO = 0
	if base.B2i32(eN == bO)|base.B2i32(aL == bO) != 0 {
		goto ba
	}
bb:
	eP = m.G1
	if eP == 0 {
		goto bc
	}
	af = ae
bd:
	eQ = m.G1
	if eQ == 0 {
		goto be
	}
	aM = aK
bf:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(aL == 1) != 0 {
		goto bg
	}
	bR = af
bh:
	eV = m.G1
	if eV == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e5 = m.G1
	if e5 == 1 {
		g = n
		h = d
		i = c
		j = o
		k = f
		l = 3
		goto a
	}
	aO = bV
	goto G
a4:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 12
	eA = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(aI)))
	eC = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	aJ = eB
	L = eC
	aK = eD
	goto a5
l:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = bU
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = bS
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = bT
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 12
	bV = 0
	goto k
a6:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	aL = eK
	goto a7
a8:
	if L != 0 {
		af = aJ
		goto bd
	}
	eM = *(*int32)(unsafe.Add(a, _consts[14]))
	ae = eM
	goto a9
ba:
	bP = 0
	m.StepsLeft = b - 1
	Fn5036(m, ae, 25235067, bP)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		bS = ae
		bT = aK
		bU = bP
		goto l
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	m.StepsLeft = b - 1
	eR = Fn12676(m, L)
	a = m.M
	b = m.StepsLeft
	aM = eR
	goto bf
bg:
	m.StepsLeft = b - 1
	eT = Fn9518(m, af, L, aM)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	eU = m.G1
	if eU == bQ {
		bS = af
		bT = aM
		bU = bQ
		goto l
	}
	bR = eT
	goto bh
bi:
	bV = bR
	goto k
H:
	m.StepsLeft = b - 1
	e7 = Fn9518(m, c, 25384109, 2)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		g = n
		h = aO
		i = c
		j = o
		k = f
		l = 4
		goto a
	}
	aP = e7
	goto I
J:
	bW = 0
	fa = m.G1
	if fa == 2 {
		goto bj
	}
	p = n
bk:
	fh = m.G1
	if fh == 2 {
		goto bl
	}
	bX = bW
bm:
	fo = m.G1
	if fo != 0 {
		goto bn
	}
	bY = base.B2i32(p == 0)
bo:
	fp = m.G1
	if fp == 0 {
		goto bp
	}
bq:
	fr = m.G1
	b1 = 0
	if base.B2i32(fr == b1)|base.B2i32(bX == b1) != 0 {
		goto br
	}
	b2 = p
bs:
	ag = b2
f:
	fu = m.G1
	if fu == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fF = m.G1
	if fF == 1 {
		g = n
		h = aP
		i = c
		j = o
		k = f
		l = 5
		goto a
	}
	ah = b4
	goto K
bj:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	p = fg
	goto bk
bu:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = 0
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	b3 = 4
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + b3
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = p
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + b3
	b4 = 0
	goto m
bl:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	bX = fn
	goto bm
bn:
	bY = bW
	goto bo
bp:
	if bY != 0 {
		ag = p
		goto f
	}
	if p&3 != 0 {
		ag = p
		goto f
	}
	fq = *(*int32)(unsafe.Add(a, uint32(p)))
	bZ = fq & 31
	if int32(1)<<(uint(bZ)%32)&1098768 != 0 {
		goto bv
	}
	b0 = 0
bw:
	if b0 != 0 {
		ag = p
		goto f
	}
	goto bq
bv:
	b0 = base.B2i32(uint32(bZ) <= 20)
	goto bw
br:
	m.StepsLeft = b - 1
	fs = Fn7587(m, p, 2)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		goto bu
	}
	b2 = fs
	goto bs
bt:
	b4 = ag
	goto m
L:
	fH = *(*int32)(unsafe.Add(a, _consts[15]))
	N = fH
	goto M
N:
	b5 = 0
	m.StepsLeft = b - 1
	fJ = Fn10834(m, ah, N, b5, b5)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		g = ah
		h = N
		i = c
		j = o
		k = f
		l = 6
		goto a
	}
	aQ = fJ
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aQ
	ai = r + 12
	goto Q
R:
	aR = 0
	fN = m.G1
	if fN == 2 {
		goto bx
	}
	aj = ai
	b7 = aR
by:
	fU = m.G1
	if fU == 2 {
		goto bz
	}
	b8 = aR
bA:
	f1 = m.G1
	if f1 == 0 {
		goto bB
	}
	u = b7
	ca = aR
bC:
	f2 = m.G1
	if f2 == 0 {
		goto bD
	}
bE:
	f4 = m.G1
	cb = 0
	if base.B2i32(f4 == cb)|base.B2i32(b8 == cb) != 0 {
		goto bF
	}
	aS = u
bG:
	f7 = m.G1
	if f7 == 0 {
		goto bH
	}
bI:
	cc = aS
bJ:
	f8 = m.G1
	if f8 == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gi = m.G1
	if gi == 1 {
		g = ai
		h = N
		i = c
		j = o
		k = f
		l = 7
		goto a
	}
	cf = ce
	goto S
bx:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 8
	fR = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(b6)))
	fT = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	aj = fS
	b7 = fT
	goto by
bL:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = 0
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aj
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = u
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 8
	ce = 0
	goto n
bz:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	b8 = f0
	goto bA
bB:
	b9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	u = b9
	ca = base.B2i32(b9 == 0)
	goto bC
bD:
	if ca != 0 {
		goto o
	}
	if u&3 != 0 {
		goto o
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if f3&31 == 5 {
		cc = u
		goto bJ
	}
o:
	goto bE
bF:
	m.StepsLeft = b - 1
	f5 = Fn7622(m, u, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		goto bL
	}
	aS = f5
	goto bG
bH:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aS
	goto bI
bK:
	ce = cc
	goto n
T:
	aT = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cg = aT + 16
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+1)))
	if gk&32 != 0 {
		goto bM
	}
	ch = cg
bN:
	ci = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	q = ci
	ak = base.B2i32(1073741824 <= uint32(ci))
	v = ch
	goto U
bM:
	gl = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = gl
	goto bN
V:
	if ak != 0 {
		cD = q
		cE = ak
		cF = f
		goto ag
	}
	O = q << 1
	goto W
X:
	al = 0
	gp = m.G1
	if gp == 2 {
		goto bO
	}
	an = al
	aU = O
	cj = al
	ck = al
bP:
	gy = m.G1
	if gy == 2 {
		goto bQ
	}
	cl = al
bR:
	gF = m.G1
	if gF == 0 {
		goto bS
	}
	aV = cj
	aW = ck
bT:
	gI = m.G1
	cm = 0
	if base.B2i32(gI == cm)|base.B2i32(cl == cm) != 0 {
		goto bU
	}
	cn = an
bV:
	gL = m.G1
	if gL == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gV = m.G1
	if gV == 1 {
		g = q
		h = O
		i = c
		j = v
		k = f
		l = 8
		goto a
	}
	w = co
	goto Y
bO:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 16
	gt = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(am)))
	gv = *(*int32)(unsafe.Add(a, uint32(am)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(am)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = gu
	aU = gv
	cj = gx
	ck = gw
	goto bP
bX:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = 0
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aV
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 16
	co = 0
	goto p
bQ:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	cl = gE
	goto bR
bS:
	gG = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	gH = Fn4613(m)
	a = m.M
	b = m.StepsLeft
	aV = gG
	aW = gH
	goto bT
bU:
	m.StepsLeft = b - 1
	gJ = Fn9473(m, aV, an, aU, aW)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		goto bX
	}
	cn = gJ
	goto bV
bW:
	co = cn
	goto p
Z:
	cp = w + 16
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if gX&32 != 0 {
		goto bY
	}
	aX = cp
bZ:
	if q == 0 {
		a4 = O
		goto q
	}
	cq = 0
	if q != 1 {
		goto b0
	}
	a2 = cq
b1:
	cz = aX + a2<<1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+v))))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(a3&15)+uint32(_consts[16]))))
	*(*uint8)(unsafe.Add(a, uint32(cz)+1)) = uint8(g3)
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a3)>>4))+uint32(_consts[16]))))
	*(*uint8)(unsafe.Add(a, uint32(cz))) = uint8(g4)
	a4 = a3
q:
	cA = r + 12
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cA
	g5 = *(*int32)(unsafe.Add(a, uint32(cA)))
	a5 = g5
	aq = a4
	goto aa
bY:
	gY = *(*int32)(unsafe.Add(a, uint32(cp)))
	aX = gY
	goto bZ
b0:
	cr = 1
	aY = cq
	aZ = s
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = aX + aZ
	cs = 1
	ct = aY + v
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	cv = 15
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(cu&cv)+uint32(_consts[16]))))
	*(*uint8)(unsafe.Add(a, uint32(ap+cs))) = uint8(gZ)
	a0 = 4
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cu)>>(uint(a0)%32)))+uint32(_consts[16]))))
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(g0)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ct+cs))))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(cw&cv)+uint32(_consts[16]))))
	*(*uint8)(unsafe.Add(a, uint32(ap+3))) = uint8(g1)
	cx = 2
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cw)>>(uint(a0)%32)))+uint32(_consts[16]))))
	*(*uint8)(unsafe.Add(a, uint32(ap+cx))) = uint8(g2)
	a1 = aY + cx
	cy = aZ + a0
	if q<<(uint(cr)%32)&2147483644 != cy {
		aY = a1
		aZ = cy
		goto b2
	}
	if q&cr == 0 {
		a4 = a1
		goto q
	}
	a2 = a1
	goto b1
ab:
	m.StepsLeft = b - 1
	g7 = Fn9607(m, c, w)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		g = a5
		h = aq
		i = c
		j = v
		k = w
		l = 9
		goto a
	}
	a6 = g7
	goto ac
ad:
	cB = 1
	m.StepsLeft = b - 1
	ha = Fn9518(m, c, 25332089, cB)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == cB {
		g = a6
		h = aq
		i = c
		j = v
		k = w
		l = 10
		goto a
	}
	cC = ha
	goto ae
af:
	m.G0 = r + 16
	m.StepsLeft = b
	return c
ah:
	he = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = he
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5036(m, a7, 25248527, 0)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		g = a7
		h = cE
		i = c
		j = v
		k = cF
		l = 11
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1964(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, fg, fh, fi, fj, fk, p, fl, fm, fn, fo, fp, fq, fr, fs, ft int32
	var C, c9, da, bV, U, u, db, dc, q, fu, fv, fw, fx, fy, fz, fA int32
	var c, fB, fC, dd, de, df, r, aH, V, aI, fD, dg, dh, aJ, W, X int32
	var fE, di, fF, dj, D, fG, fH, fI, fJ, fK, Y, fL, fM, fN, fO, fP int32
	var aK, dk, dl, dm, dn, fQ, fR, fS, fT, fU, fV, fW, aL, fX, fY, do int32
	var dp, dq, bW, fZ, f0, Z, aa, ab, aM, f1, dr, aN, f2, ds, f3, f4 int32
	var ac, f5, dt, E, du, f6, dv, aO, f7, f8, dw, f9, F, ga, bX, gb int32
	var aP, gc, gd, bY, ge, gf, dx, gg, bZ, b0, b1, b2, gh, gi, gj, gk int32
	var gl, gm, ad, gn, gp, gq, dy, gr, b3, gs, ae, gt, dz, v, G, H int32
	var gu, dA, aQ, aR, gv, b4, gw, gx, gy, gz, gA, af, gB, gC, gD, gE int32
	var gF, w, aS, b5, dB, b6, gG, gH, gI, gJ, gK, gL, gM, aT, gN, gO int32
	var aU, aV, aW, gP, dC, gQ, gR, aX, gS, dD, gT, gU, gV, b7, aY, b8 int32
	var aZ, gW, gX, dE, gY, a0, gZ, g0, dF, g1, b9, ca, cb, cc, g2, g3 int32
	var g4, g5, g6, g7, ag, g8, g9, ha, dG, dH, hb, cd, hc, a1, ce, hd int32
	var cf, he, hf, hg, hh, hi, a2, hj, hk, hl, hm, a3, cg, dI, dJ, hn int32
	var ho, hp, hq, hr, hs, ht, dK, hu, hv, hw, ch, ci, hx, dL, hy, hz int32
	var dM, hA, hB, hC, hD, hE, hF, hG, a4, hH, hI, hJ, dN, hK, dO, ah int32
	var a5, a6, a7, a8, hL, hM, dP, hN, hO, cj, hP, n, ck, cl, cm, cn int32
	var hQ, I, hR, hS, hT, hU, hV, ai, hW, hX, hY, hZ, h0, dQ, dR, dS int32
	var co, a9, h1, h2, h3, h4, h5, h6, h7, ba, h8, h9, dT, ia, ib, aj int32
	var bb, bc, ic, dU, id, dV, ie, ig, cp, ih, bd, ii, dW, be, ij, ik int32
	var dX, il, ak, im, dY, dZ, cq, cr, in, io, ip, d0, iq, d1, ir, cs int32
	var ct, cu, cv, is, it, iu, iv, iw, ix, al, iy, iz, iA, d2, iB, l int32
	var iC, d3, d4, d5, bf, x, am, an, iD, d6, iE, J, iF, iG, iH, iI int32
	var iJ, ao, iK, iL, iM, iN, iO, bg, d7, d8, d9, ea, iP, iQ, iR, iS int32
	var iT, iU, iV, bh, iW, iX, eb, ec, ed, cw, iY, iZ, ap, aq, ar, bi int32
	var i0, ee, bj, i1, ef, i2, i3, as, i4, eg, K, eh, i5, ei, bk, i6 int32
	var i7, ej, i8, L, i9, cx, ja, bl, jb, jc, cy, jd, je, ek, jf, cz int32
	var cA, cB, cC, jg, jh, ji, jj, jk, jl, at, jm, jn, jo, el, jp, cD int32
	var jq, au, jr, em, y, N, O, js, en, bm, bn, jt, cE, ju, jv, jw int32
	var jx, jy, av, jz, jA, jB, jC, jD, z, bo, cF, eo, cG, jE, jF, jG int32
	var jH, jI, jJ, jK, bp, jL, jM, bq, br, bs, jN, ep, jO, jP, bt, jQ int32
	var eq, jR, jS, jT, cH, bu, cI, bv, jU, jV, er, jW, bw, jX, jY, es int32
	var jZ, cJ, cK, cL, cM, j0, j1, j2, j3, j4, j5, aw, j6, j7, j8, et int32
	var j9, cN, ka, bx, cO, kb, cP, kc, kd, ke, kf, kg, by, kh, ki, kj int32
	var kk, bz, cQ, eu, ev, kl, km, kn, ko, kp, kq, kr, ew, ks, kt, ku int32
	var cR, cS, kv, ex, kw, kx, ey, ky, kz, kA, kB, kC, kD, kE, bA, kF int32
	var kG, kH, ez, kI, eA, ax, bB, bC, bD, A, kJ, kK, kL, eB, kM, kN int32
	var eC, cT, eD, eE, eF, bE, kO, cU, eG, eH, s, bF, B, ay, kP, eI int32
	var kQ, P, kR, kS, kT, kU, kV, az, kW, kX, kY, kZ, k0, bG, eJ, eK int32
	var eL, eM, k1, k2, k3, k4, k5, k6, k7, bH, k8, k9, eN, eO, eP, cV int32
	var la, lb, aA, aB, aC, bI, lc, eQ, bJ, ld, eR, le, lf, aD, lg, eS int32
	var Q, eT, lh, eU, bK, li, lj, eV, lk, R, ll, cW, lm, bL, ln, lo int32
	var cX, lp, lq, eW, lr, cY, cZ, c0, c1, ls, lt, lu, lv, lw, lx, aE int32
	var ly, lz, lA, eX, lB, c2, lC, bM, lD, eY, S, T, lE, eZ, lF, e0 int32
	var lG, lH, lI, lJ, lK, e1, lL, lM, aF, e2, lN, lO, lP, lQ, lR, lS int32
	var lT, e3, lU, lV, c3, lW, e4, lX, lY, e5, lZ, l1, l2, l3, l4, l5 int32
	var l6, e6, l7, l8, l9, e7, ma, c4, mb, aG, mc, bN, md, c5, me, mf int32
	var mg, mh, mi, bO, mj, mk, ml, mm, bP, c6, e8, e9, mn, mo, mp, mq int32
	var mr, ms, mt, fa, mu, mv, mw, c7, c8, mx, fb, my, mz, fc, mA, mB int32
	var mC, mD, mE, mF, mG, bQ, mH, mI, mJ, fd, mK, fe, bR, bS, bT, bU int32
	var mL, mM, mN, mO, mP, ff, mQ, d, e, f, g, h, i, j, k, mR int32
	var mS, mT, mU, mV, mW, t, mX, mY, mZ int32
	_ = mM
	o = 0
	fg = m.G1
	if fg == 2 {
		goto u
	}
	C = l0
	c9 = o
	da = o
	bV = o
	U = o
	u = o
	db = o
	dc = o
	q = o
v:
	fu = m.G1
	if fu == 2 {
		goto w
	}
	c = o
x:
	fB = m.G1
	if fB == 0 {
		goto y
	}
	r = c9
	aH = da
	V = db
	aI = dc
z:
	fD = m.G1
	if fD == 0 {
		goto A
	}
	aJ = C
	W = aH
	X = bV
B:
	fE = m.G1
	if X != 0 {
		goto C
	}
	di = 1
D:
	if di != 0 {
		goto E
	}
	ae = aJ
F:
	gt = m.G1
	if gt == 0 {
		goto G
	}
	v = W
	G = X
	H = U
H:
	gu = m.G1
	if gu == 0 {
		goto I
	}
	aQ = ae
	aR = r
J:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(c == 1) != 0 {
		goto K
	}
	cd = aQ
L:
	hc = m.G1
	if hc == 0 {
		ah = cd
		a5 = aR
		a6 = v
		a7 = G
		a8 = H
		goto h
	}
	a1 = cd
	ce = aR
M:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(c == 2) != 0 {
		goto N
	}
	dO = a1
O:
	ah = dO
	a5 = ce
	a6 = v
	a7 = G
	a8 = H
h:
	hL = m.G1
	if hL == 0 {
		goto P
	}
Q:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(c == 3) != 0 {
		goto R
	}
	cj = a8
S:
	hP = m.G1
	if hP == 0 {
		ff = cj
		goto T
	}
	n = ah
	ck = a5
	cl = a6
	cm = a7
	cn = cj
U:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(c == 4) != 0 {
		goto V
	}
	l = cn
W:
	iC = m.G1
	if iC == 0 {
		goto X
	}
	bf = ck
	x = cl
	am = cm
	an = u
Y:
	iD = m.G1
	if an != 0 {
		goto Z
	}
	d6 = 1
aa:
	if d6 != 0 {
		goto ab
	}
	au = bf
ac:
	jr = m.G1
	if jr == 0 {
		goto ad
	}
	y = am
	N = an
	O = q
ae:
	js = m.G1
	if js == 0 {
		goto af
	}
	bm = au
	bn = x
ag:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(c == 6) != 0 {
		goto ah
	}
	cN = bm
ai:
	ka = m.G1
	if ka == 0 {
		ax = cN
		bB = bn
		bC = y
		bD = N
		A = O
		goto i
	}
	bx = cN
	cO = bn
aj:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(c == 7) != 0 {
		goto ak
	}
	eA = bx
al:
	ax = eA
	bB = cO
	bC = y
	bD = N
	A = O
i:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(c == 8) != 0 {
		goto am
	}
	eB = ax
an:
	kM = m.G1
	if kM == 0 {
		goto ao
	}
	eC = n
ap:
	cT = eC
	eD = eB
	eE = bB
	eF = bC
	bE = bD
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kO = m.G1
	if kO == 0 {
		goto ar
	}
	s = cT
	bF = eD
	B = eE
	ay = eF
as:
	kP = m.G1
	if ay != 0 {
		goto at
	}
	eI = 1
au:
	if eI != 0 {
		goto av
	}
	bM = bF
aw:
	lD = m.G1
	if lD == 0 {
		goto ax
	}
	S = ay
	T = bE
ay:
	lE = m.G1
	if T != 0 {
		goto az
	}
	eZ = 1
aA:
	if eZ != 0 {
		goto aB
	}
	aG = bM
aC:
	mc = m.G1
	if mc != 0 {
		goto aD
	}
	bN = B - aG
aE:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(c == 11) != 0 {
		goto aF
	}
	fe = aG
aG:
	bR = fe
	bS = bN
	bT = S
	bU = T
j:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(c == 12) != 0 {
		goto aH
	}
aI:
	mO = m.G1
	if mO == 0 {
		goto aJ
	}
aK:
	ff = l
T:
	mQ = m.G1
	if mQ == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 36
	fk = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(p)))
	fm = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fp = *(*int32)(unsafe.Add(a, uint32(p)+20))
	fq = *(*int32)(unsafe.Add(a, uint32(p)+24))
	fr = *(*int32)(unsafe.Add(a, uint32(p)+28))
	fs = *(*int32)(unsafe.Add(a, uint32(p)+32))
	ft = *(*int32)(unsafe.Add(a, uint32(p)+4))
	C = fl
	c9 = ft
	da = fm
	bV = fn
	U = fo
	u = fp
	db = fq
	dc = fr
	q = fs
	goto v
a:
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = k
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 4
	mW = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = aI
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = j
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + 36
	m.StepsLeft = b
	return 0
w:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	c = fA
	goto x
y:
	fC = m.G0
	dd = fC - 16
	m.G0 = dd
	de = *(*int32)(unsafe.Add(a, uint32(C)+32))
	df = C + 8
	r = de
	aH = base.B2i32(de != df)
	V = dd
	aI = df
	goto z
A:
	if aH != 0 {
		n = C
		ck = r
		cl = aH
		cm = bV
		cn = U
		goto U
	}
	dg = *(*int32)(unsafe.Add(a, uint32(C)))
	dh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aJ = dg
	W = dh
	X = base.B2i32(dg != dh)
	goto B
C:
	di = fE
	goto D
E:
	fF = m.G1
	dj = 0
	if base.B2i32(fF == dj)|base.B2i32(c == dj) != 0 {
		goto aM
	}
	b3 = aJ
aN:
	gs = m.G1
	if gs == 0 {
		ah = b3
		a5 = r
		a6 = W
		a7 = X
		a8 = U
		goto h
	}
	ae = b3
	goto F
aM:
	D = 0
	fG = m.G1
	if fG == 2 {
		goto aO
	}
	aK = D
	dk = D
	dl = D
	dm = D
	dn = D
aP:
	fQ = m.G1
	if fQ == 2 {
		goto aQ
	}
	aL = D
aR:
	fX = m.G1
	if fX == 0 {
		goto aS
	}
	Z = dk
	aa = dl
	ab = dm
	aM = dn
aT:
	f1 = m.G1
	if f1 == 0 {
		goto aU
	}
	aN = aK
aV:
	f2 = m.G1
	ds = 0
	if base.B2i32(f2 == ds)|base.B2i32(aL == ds) != 0 {
		goto aW
	}
	ac = Z
aX:
	f5 = m.G1
	if f5 == 0 {
		goto aY
	}
	E = aN
	du = ac
aZ:
	f6 = m.G1
	if f6 == 0 {
		goto a0
	}
	aO = du
a1:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(aL == 1) != 0 {
		goto a2
	}
	F = aO
a3:
	ga = m.G1
	if ga == 0 {
		goto a4
	}
	bX = aa
a5:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(aL == 2) != 0 {
		goto a6
	}
	bY = E
a7:
	ge = m.G1
	if ge == 0 {
		goto a8
	}
a9:
	dx = F
ba:
	gg = m.G1
	if gg == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gr = m.G1
	if gr == 1 {
		d = aJ
		e = r
		f = W
		g = X
		h = U
		i = u
		j = q
		k = 0
		goto a
	}
	b3 = dy
	goto aN
aO:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 20
	fK = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(Y)))
	fM = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aK = fL
	dk = fP
	dl = fM
	dm = fN
	dn = fO
	goto aP
b:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = b2
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bZ
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = aM
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 20
	dy = 0
	goto k
aQ:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	aL = fW
	goto aR
aS:
	fY = m.G0
	do = fY - 16
	m.G0 = do
	dp = aK + 17
	dq = 24
	if uint32(dq) < uint32(dp) {
		goto bc
	}
	bW = dq
bd:
	m.StepsLeft = b - 1
	fZ = Fn5755(m, bW)
	a = m.M
	b = m.StepsLeft
	f0 = *(*int32)(unsafe.Add(a, _consts[13]))
	Z = base.B2i32(fZ == 0)
	aa = bW
	ab = do
	aM = f0
	goto aT
bc:
	bW = dp
	goto bd
aU:
	if Z != 0 {
		E = aK
		du = Z
		goto aZ
	}
	m.StepsLeft = b - 1
	dr = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = dr
	aN = dr
	goto aV
aW:
	m.StepsLeft = b - 1
	f3 = Fn5601(m, aN, aM, 5, aa)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		bZ = aN
		b0 = Z
		b1 = aa
		b2 = 0
		goto b
	}
	ac = f3
	goto aX
aY:
	dt = 0
	*(*uint8)(unsafe.Add(a, uint32(ac+16))) = uint8(dt)
	*(*int32)(unsafe.Add(a, uint32(ac+12))) = dt
	dx = ac
	goto ba
a0:
	m.StepsLeft = b - 1
	dv = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = dv
	aO = dv
	goto a1
a2:
	m.StepsLeft = b - 1
	f8 = Fn5601(m, aO, aM, 8197, 24)
	a = m.M
	b = m.StepsLeft
	dw = 1
	f9 = m.G1
	if f9 == dw {
		bZ = E
		b0 = aO
		b1 = aa
		b2 = dw
		goto b
	}
	F = f8
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(F+20))) = E
	*(*int64)(unsafe.Add(a, uint32(F+12))) = 0
	bX = F + 16
	goto a5
a6:
	aP = 1
	m.StepsLeft = b - 1
	gc = Fn5803(m, aP, E, aP, aP)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == aP {
		bZ = E
		b0 = F
		b1 = bX
		b2 = 2
		goto b
	}
	bY = gc
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	gf = 0
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(gf)
	goto a9
bb:
	m.G0 = ab + 16
	dy = dx
	goto k
G:
	dz = *(*int32)(unsafe.Add(a, uint32(r)+16))
	v = W - ae
	G = base.B2i32(dz == 0)
	H = dz
	goto H
I:
	if G != 0 {
		a1 = ae
		ce = r
		goto M
	}
	dA = *(*int32)(unsafe.Add(a, uint32(r)))
	aQ = ae - dA
	aR = dA
	goto J
K:
	b4 = 0
	gw = m.G1
	if gw == 2 {
		goto be
	}
	w = H
	aS = aQ
	b5 = v
	dB = b4
	b6 = b4
bf:
	gG = m.G1
	if gG == 2 {
		goto bg
	}
	aT = b4
bh:
	gN = m.G1
	if gN == 0 {
		goto bi
	}
	aV = b5
	aW = dB
bj:
	gP = m.G1
	dC = 0
	if base.B2i32(gP == dC)|base.B2i32(aT == dC) != 0 {
		goto bk
	}
	aX = aS
bl:
	gS = m.G1
	if gS == 0 {
		goto bm
	}
	aY = aX
	b8 = aV
	aZ = b6
bn:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(aT == 1) != 0 {
		goto bo
	}
	a0 = b8
bp:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(aT == 2) != 0 {
		goto bq
	}
br:
	dF = a0
bs:
	g1 = m.G1
	if g1 == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dH = 1
	hb = m.G1
	if hb == dH {
		d = aQ
		e = aR
		f = v
		g = G
		h = H
		i = u
		j = q
		k = dH
		goto a
	}
	cd = dG
	goto L
be:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 20
	gA = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = *(*int32)(unsafe.Add(a, uint32(af)))
	gC = *(*int32)(unsafe.Add(a, uint32(af)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(af)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(af)+16))
	gF = *(*int32)(unsafe.Add(a, uint32(af)+4))
	w = gB
	aS = gF
	b5 = gC
	dB = gD
	b6 = gE
	goto bf
c:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = cc
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = w
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = cb
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 20
	dG = 0
	goto l
bg:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 4
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	aT = gM
	goto bh
bi:
	gO = m.G0
	aU = gO - 16
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = b5
	aV = aU + 12
	aW = aU
	goto bj
bk:
	m.StepsLeft = b - 1
	gQ = Fn9592(m, w, aS, aV)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		b9 = aS
		ca = aV
		cb = b6
		cc = 0
		goto c
	}
	aX = gQ
	goto bl
bm:
	if aX == 0 {
		goto bu
	}
	dD = w + 16
	gT = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if gU&32 != 0 {
		goto bv
	}
	b7 = dD
bw:
	aY = aX - b7
	b8 = b7
	aZ = gT
	goto bn
bu:
	dF = 2
	goto bs
bv:
	gV = *(*int32)(unsafe.Add(a, uint32(dD)))
	b7 = gV
	goto bw
bo:
	m.StepsLeft = b - 1
	gX = Fn9591(m, w, aY, aZ)
	a = m.M
	b = m.StepsLeft
	dE = 1
	gY = m.G1
	if gY == dE {
		b9 = aY
		ca = b8
		cb = aZ
		cc = dE
		goto c
	}
	a0 = gX
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn9571(m, a0, w)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		b9 = aY
		ca = a0
		cb = aZ
		cc = 2
		goto c
	}
	goto br
bt:
	m.G0 = aW + 16
	dG = dF
	goto l
N:
	cf = 0
	he = m.G1
	if he == 2 {
		goto bx
	}
	a3 = a1
	cg = v
	dI = cf
	dJ = cf
by:
	hn = m.G1
	if hn == 2 {
		goto bz
	}
	dK = cf
bA:
	hu = m.G1
	if hu == 0 {
		goto bB
	}
	ch = dI
	ci = dJ
bC:
	hx = m.G1
	dL = 0
	if base.B2i32(hx == dL)|base.B2i32(dK == dL) != 0 {
		goto bD
	}
	dM = a3
bE:
	hA = m.G1
	if hA == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hK = m.G1
	if hK == 1 {
		d = a1
		e = ce
		f = v
		g = G
		h = H
		i = u
		j = q
		k = 2
		goto a
	}
	dO = dN
	goto O
bx:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 16
	hi = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = *(*int32)(unsafe.Add(a, uint32(a2)))
	hk = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	a3 = hj
	cg = hk
	dI = hm
	dJ = hl
	goto by
bG:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = 0
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = ch
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 16
	dN = 0
	goto m
bz:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	dK = ht
	goto bA
bB:
	hv = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	hw = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	ch = hv
	ci = hw
	goto bC
bD:
	m.StepsLeft = b - 1
	hy = Fn9473(m, ch, a3, cg, ci)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		goto bG
	}
	dM = hy
	goto bE
bF:
	dN = dM
	goto m
P:
	*(*int32)(unsafe.Add(a, uint32(V))) = ah
	goto Q
R:
	dP = 1
	m.StepsLeft = b - 1
	hN = Fn3966(m, dP, V)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == dP {
		d = ah
		e = a5
		f = a6
		g = a7
		h = a8
		i = u
		j = q
		k = 3
		goto a
	}
	cj = hN
	goto S
V:
	I = 0
	hR = m.G1
	if hR == 2 {
		goto bH
	}
	dQ = I
	dR = I
	dS = I
	co = I
	a9 = I
bI:
	h1 = m.G1
	if h1 == 2 {
		goto bJ
	}
	ba = I
bK:
	h8 = m.G1
	if h8 == 0 {
		goto bL
	}
	aj = dQ
	bb = dR
	bc = dS
bM:
	ic = m.G1
	if bb != 0 {
		goto bN
	}
	dU = 1
bO:
	if dU != 0 {
		goto bP
	}
	bd = aj
bQ:
	ii = m.G1
	if ii == 0 {
		goto bR
	}
	be = bb
bS:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(ba == 1) != 0 {
		goto bT
	}
	ak = bd
bU:
	im = m.G1
	if im == 0 {
		goto bV
	}
	cq = be
	cr = a9
bW:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(ba == 2) != 0 {
		goto bX
	}
	d0 = co
bY:
	iq = m.G1
	if iq == 0 {
		goto bZ
	}
b0:
	d1 = ak
b1:
	ir = m.G1
	if ir == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	iB = m.G1
	if iB == 1 {
		d = n
		e = ck
		f = cl
		g = cm
		h = cn
		i = u
		j = q
		k = 4
		goto a
	}
	l = d2
	goto W
bH:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 20
	hV = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(hV)))
	hW = *(*int32)(unsafe.Add(a, uint32(ai)))
	hX = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	hY = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	hZ = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	h0 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dQ = hW
	dR = h0
	dS = hX
	co = hZ
	a9 = hY
	goto bI
d:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = cv
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 4
	ix = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(al))) = cs
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = cu
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = co
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 20
	d2 = 0
	goto n
bJ:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 4
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	ba = h7
	goto bK
bL:
	h9 = m.G0
	dT = h9 - 16
	m.G0 = dT
	ia = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	ib = Fn5755(m, 24)
	a = m.M
	b = m.StepsLeft
	aj = ia
	bb = base.B2i32(ib == 0)
	bc = dT
	goto bM
bN:
	dU = ic
	goto bO
bP:
	id = m.G1
	dV = 0
	if base.B2i32(id == dV)|base.B2i32(ba == dV) != 0 {
		goto b3
	}
	cp = aj
b4:
	ih = m.G1
	if ih == 0 {
		d1 = cp
		goto b1
	}
	bd = cp
	goto bQ
b3:
	m.StepsLeft = b - 1
	ie = Fn5602(m, aj, 8199, 24)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		cs = aj
		ct = bb
		cu = a9
		cv = 0
		goto d
	}
	cp = ie
	goto b4
bR:
	m.StepsLeft = b - 1
	dW = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = dW
	be = dW
	goto bS
bT:
	m.StepsLeft = b - 1
	ik = Fn5601(m, be, bd, 7, 24)
	a = m.M
	b = m.StepsLeft
	dX = 1
	il = m.G1
	if il == dX {
		cs = bd
		ct = be
		cu = a9
		cv = dX
		goto d
	}
	ak = ik
	goto bU
bV:
	dY = ak + 20
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = ak + 12
	*(*int64)(unsafe.Add(a, uint32(dZ))) = 0
	cq = dY
	cr = dZ
	goto bW
bX:
	m.StepsLeft = b - 1
	io = Fn5699(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		cs = ak
		ct = cq
		cu = cr
		cv = 2
		goto d
	}
	d0 = io
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	*(*int32)(unsafe.Add(a, uint32(cq))) = d0
	goto b0
b2:
	m.G0 = bc + 16
	d2 = d1
	goto n
X:
	d3 = *(*int32)(unsafe.Add(a, uint32(n)))
	d4 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	bf = d3
	x = d4
	am = d5
	an = base.B2i32(d3 != d5)
	goto Y
Z:
	d6 = iD
	goto aa
ab:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(c == 5) != 0 {
		goto b5
	}
	cD = bf
b6:
	jq = m.G1
	if jq == 0 {
		ax = cD
		bB = x
		bC = am
		bD = an
		A = q
		goto i
	}
	au = cD
	goto ac
b5:
	J = 0
	iF = m.G1
	if iF == 2 {
		goto b7
	}
	bg = J
	d7 = J
	d8 = J
	d9 = J
	ea = J
b8:
	iP = m.G1
	if iP == 2 {
		goto b9
	}
	bh = J
ca:
	iW = m.G1
	if iW == 0 {
		goto cb
	}
	ap = d7
	aq = d8
	ar = d9
	bi = ea
cc:
	i0 = m.G1
	if i0 == 0 {
		goto cd
	}
	bj = bg
ce:
	i1 = m.G1
	ef = 0
	if base.B2i32(i1 == ef)|base.B2i32(bh == ef) != 0 {
		goto cf
	}
	as = ap
cg:
	i4 = m.G1
	if i4 == 0 {
		goto ch
	}
	K = bj
	eh = as
ci:
	i5 = m.G1
	if i5 == 0 {
		goto cj
	}
	bk = eh
ck:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(bh == 1) != 0 {
		goto cl
	}
	L = bk
cm:
	i9 = m.G1
	if i9 == 0 {
		goto cn
	}
	cx = aq
co:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(bh == 2) != 0 {
		goto cp
	}
	cy = K
cq:
	jd = m.G1
	if jd == 0 {
		goto cr
	}
cs:
	ek = L
ct:
	jf = m.G1
	if jf == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	jp = m.G1
	if jp == 1 {
		d = n
		e = bf
		f = x
		g = am
		h = l
		i = an
		j = q
		k = 5
		goto a
	}
	cD = el
	goto b6
b7:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 20
	iJ = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iK = *(*int32)(unsafe.Add(a, uint32(ao)))
	iL = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	iM = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	iN = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	iO = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	bg = iK
	d7 = iO
	d8 = iL
	d9 = iM
	ea = iN
	goto b8
e:
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = cC
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 4
	jl = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(at))) = cz
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = bi
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 20
	el = 0
	goto o
b9:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 4
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	bh = iV
	goto ca
cb:
	iX = m.G0
	eb = iX - 16
	m.G0 = eb
	ec = bg + 17
	ed = 24
	if uint32(ed) < uint32(ec) {
		goto cv
	}
	cw = ed
cw:
	m.StepsLeft = b - 1
	iY = Fn5755(m, cw)
	a = m.M
	b = m.StepsLeft
	iZ = *(*int32)(unsafe.Add(a, _consts[13]))
	ap = base.B2i32(iY == 0)
	aq = cw
	ar = eb
	bi = iZ
	goto cc
cv:
	cw = ec
	goto cw
cd:
	if ap != 0 {
		K = bg
		eh = ap
		goto ci
	}
	m.StepsLeft = b - 1
	ee = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ee
	bj = ee
	goto ce
cf:
	m.StepsLeft = b - 1
	i2 = Fn5601(m, bj, bi, 5, aq)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		cz = bj
		cA = ap
		cB = aq
		cC = 0
		goto e
	}
	as = i2
	goto cg
ch:
	eg = 0
	*(*uint8)(unsafe.Add(a, uint32(as+16))) = uint8(eg)
	*(*int32)(unsafe.Add(a, uint32(as+12))) = eg
	ek = as
	goto ct
cj:
	m.StepsLeft = b - 1
	ei = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = ei
	bk = ei
	goto ck
cl:
	m.StepsLeft = b - 1
	i7 = Fn5601(m, bk, bi, 8197, 24)
	a = m.M
	b = m.StepsLeft
	ej = 1
	i8 = m.G1
	if i8 == ej {
		cz = K
		cA = bk
		cB = aq
		cC = ej
		goto e
	}
	L = i7
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(L+20))) = K
	*(*int64)(unsafe.Add(a, uint32(L+12))) = 0
	cx = L + 16
	goto co
cp:
	bl = 1
	m.StepsLeft = b - 1
	jb = Fn5803(m, bl, K, bl, bl)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == bl {
		cz = K
		cA = L
		cB = cx
		cC = 2
		goto e
	}
	cy = jb
	goto cq
cr:
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy
	je = 0
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(je)
	goto cs
cu:
	m.G0 = ar + 16
	el = ek
	goto o
ad:
	em = *(*int32)(unsafe.Add(a, uint32(x)+16))
	y = am - au
	N = em
	O = base.B2i32(em == 0)
	goto ae
af:
	if O != 0 {
		bx = au
		cO = x
		goto aj
	}
	en = *(*int32)(unsafe.Add(a, uint32(x)))
	bm = au - en
	bn = en
	goto ag
ah:
	cE = 0
	ju = m.G1
	if ju == 2 {
		goto cx
	}
	z = N
	bo = bm
	cF = y
	eo = cE
	cG = cE
cy:
	jE = m.G1
	if jE == 2 {
		goto cz
	}
	bp = cE
cA:
	jL = m.G1
	if jL == 0 {
		goto cB
	}
	br = cF
	bs = eo
cC:
	jN = m.G1
	ep = 0
	if base.B2i32(jN == ep)|base.B2i32(bp == ep) != 0 {
		goto cD
	}
	bt = bo
cE:
	jQ = m.G1
	if jQ == 0 {
		goto cF
	}
	bu = bt
	cI = br
	bv = cG
cG:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(bp == 1) != 0 {
		goto cH
	}
	bw = cI
cI:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(bp == 2) != 0 {
		goto cJ
	}
cK:
	es = bw
cL:
	jZ = m.G1
	if jZ == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	j9 = m.G1
	if j9 == 1 {
		d = n
		e = bm
		f = bn
		g = y
		h = l
		i = N
		j = O
		k = 6
		goto a
	}
	cN = et
	goto ai
cx:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 20
	jy = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(jy)))
	jz = *(*int32)(unsafe.Add(a, uint32(av)))
	jA = *(*int32)(unsafe.Add(a, uint32(av)+8))
	jB = *(*int32)(unsafe.Add(a, uint32(av)+12))
	jC = *(*int32)(unsafe.Add(a, uint32(av)+16))
	jD = *(*int32)(unsafe.Add(a, uint32(av)+4))
	z = jz
	bo = jD
	cF = jA
	eo = jB
	cG = jC
	goto cy
f:
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = cM
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 4
	j5 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = z
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = cL
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 20
	et = 0
	goto p
cz:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 4
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	bp = jK
	goto cA
cB:
	jM = m.G0
	bq = jM - 16
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = cF
	br = bq + 12
	bs = bq
	goto cC
cD:
	m.StepsLeft = b - 1
	jO = Fn9592(m, z, bo, br)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == 1 {
		cJ = bo
		cK = br
		cL = cG
		cM = 0
		goto f
	}
	bt = jO
	goto cE
cF:
	if bt == 0 {
		goto cN
	}
	eq = z + 16
	jR = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if jS&32 != 0 {
		goto cO
	}
	cH = eq
cP:
	bu = bt - cH
	cI = cH
	bv = jR
	goto cG
cN:
	es = 2
	goto cL
cO:
	jT = *(*int32)(unsafe.Add(a, uint32(eq)))
	cH = jT
	goto cP
cH:
	m.StepsLeft = b - 1
	jV = Fn9591(m, z, bu, bv)
	a = m.M
	b = m.StepsLeft
	er = 1
	jW = m.G1
	if jW == er {
		cJ = bu
		cK = cI
		cL = bv
		cM = er
		goto f
	}
	bw = jV
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn9571(m, bw, z)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		cJ = bu
		cK = bw
		cL = bv
		cM = 2
		goto f
	}
	goto cK
cM:
	m.G0 = bs + 16
	et = es
	goto p
ak:
	cP = 0
	kc = m.G1
	if kc == 2 {
		goto cQ
	}
	bz = bx
	cQ = y
	eu = cP
	ev = cP
cR:
	kl = m.G1
	if kl == 2 {
		goto cS
	}
	ew = cP
cT:
	ks = m.G1
	if ks == 0 {
		goto cU
	}
	cR = eu
	cS = ev
cV:
	kv = m.G1
	ex = 0
	if base.B2i32(kv == ex)|base.B2i32(ew == ex) != 0 {
		goto cW
	}
	ey = bz
cX:
	ky = m.G1
	if ky == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	kI = m.G1
	if kI == 1 {
		d = n
		e = bx
		f = cO
		g = y
		h = l
		i = N
		j = O
		k = 7
		goto a
	}
	eA = ez
	goto al
cQ:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 16
	kg = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = *(*int32)(unsafe.Add(a, uint32(by)))
	ki = *(*int32)(unsafe.Add(a, uint32(by)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(by)+8))
	kk = *(*int32)(unsafe.Add(a, uint32(by)+12))
	bz = kh
	cQ = ki
	eu = kk
	ev = kj
	goto cR
cZ:
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = 0
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 4
	kE = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = cR
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH + 16
	ez = 0
	goto q
cS:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 4
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ew = kr
	goto cT
cU:
	kt = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	ku = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	cR = kt
	cS = ku
	goto cV
cW:
	m.StepsLeft = b - 1
	kw = Fn9473(m, cR, bz, cQ, cS)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		goto cZ
	}
	ey = kw
	goto cX
cY:
	ez = ey
	goto q
am:
	m.StepsLeft = b - 1
	kK = Fn3984(m, l, ax)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		d = n
		e = ax
		f = bB
		g = bC
		h = l
		i = bD
		j = A
		k = 8
		goto a
	}
	eB = kK
	goto an
ao:
	kN = *(*int32)(unsafe.Add(a, uint32(n)+32))
	eC = kN
	goto ap
ar:
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(cU)))
	s = cU
	bF = eH
	B = eG
	ay = base.B2i32(eG != eH)
	goto as
at:
	eI = kP
	goto au
av:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(c == 9) != 0 {
		goto c0
	}
	c2 = bF
c1:
	lC = m.G1
	if lC == 0 {
		bR = c2
		bS = B
		bT = ay
		bU = bE
		goto j
	}
	bM = c2
	goto aw
c0:
	P = 0
	kR = m.G1
	if kR == 2 {
		goto c2
	}
	bG = P
	eJ = P
	eK = P
	eL = P
	eM = P
c3:
	k1 = m.G1
	if k1 == 2 {
		goto c4
	}
	bH = P
c5:
	k8 = m.G1
	if k8 == 0 {
		goto c6
	}
	aA = eJ
	aB = eK
	aC = eL
	bI = eM
c7:
	lc = m.G1
	if lc == 0 {
		goto c8
	}
	bJ = bG
c9:
	ld = m.G1
	eR = 0
	if base.B2i32(ld == eR)|base.B2i32(bH == eR) != 0 {
		goto da
	}
	aD = aA
db:
	lg = m.G1
	if lg == 0 {
		goto dc
	}
	Q = bJ
	eT = aD
dd:
	lh = m.G1
	if lh == 0 {
		goto de
	}
	bK = eT
df:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(bH == 1) != 0 {
		goto dg
	}
	R = bK
dh:
	ll = m.G1
	if ll == 0 {
		goto di
	}
	cW = aB
dj:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(bH == 2) != 0 {
		goto dk
	}
	cX = Q
dl:
	lp = m.G1
	if lp == 0 {
		goto dm
	}
dn:
	eW = R
do:
	lr = m.G1
	if lr == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	lB = m.G1
	if lB == 1 {
		d = s
		e = bF
		f = B
		g = ay
		h = l
		i = bE
		j = A
		k = 9
		goto a
	}
	c2 = eX
	goto c1
c2:
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU - 20
	kV = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(kV)))
	kW = *(*int32)(unsafe.Add(a, uint32(az)))
	kX = *(*int32)(unsafe.Add(a, uint32(az)+8))
	kY = *(*int32)(unsafe.Add(a, uint32(az)+12))
	kZ = *(*int32)(unsafe.Add(a, uint32(az)+16))
	k0 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	bG = kW
	eJ = k0
	eK = kX
	eL = kY
	eM = kZ
	goto c3
g:
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = c1
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw + 4
	lx = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = cY
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = bI
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA + 20
	eX = 0
	goto r
c4:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 4
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	bH = k7
	goto c5
c6:
	k9 = m.G0
	eN = k9 - 16
	m.G0 = eN
	eO = bG + 17
	eP = 24
	if uint32(eP) < uint32(eO) {
		goto dq
	}
	cV = eP
dr:
	m.StepsLeft = b - 1
	la = Fn5755(m, cV)
	a = m.M
	b = m.StepsLeft
	lb = *(*int32)(unsafe.Add(a, _consts[13]))
	aA = base.B2i32(la == 0)
	aB = cV
	aC = eN
	bI = lb
	goto c7
dq:
	cV = eO
	goto dr
c8:
	if aA != 0 {
		Q = bG
		eT = aA
		goto dd
	}
	m.StepsLeft = b - 1
	eQ = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = eQ
	bJ = eQ
	goto c9
da:
	m.StepsLeft = b - 1
	le = Fn5601(m, bJ, bI, 5, aB)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		cY = bJ
		cZ = aA
		c0 = aB
		c1 = 0
		goto g
	}
	aD = le
	goto db
dc:
	eS = 0
	*(*uint8)(unsafe.Add(a, uint32(aD+16))) = uint8(eS)
	*(*int32)(unsafe.Add(a, uint32(aD+12))) = eS
	eW = aD
	goto do
de:
	m.StepsLeft = b - 1
	eU = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = eU
	bK = eU
	goto df
dg:
	m.StepsLeft = b - 1
	lj = Fn5601(m, bK, bI, 8197, 24)
	a = m.M
	b = m.StepsLeft
	eV = 1
	lk = m.G1
	if lk == eV {
		cY = Q
		cZ = bK
		c0 = aB
		c1 = eV
		goto g
	}
	R = lj
	goto dh
di:
	*(*int32)(unsafe.Add(a, uint32(R+20))) = Q
	*(*int64)(unsafe.Add(a, uint32(R+12))) = 0
	cW = R + 16
	goto dj
dk:
	bL = 1
	m.StepsLeft = b - 1
	ln = Fn5803(m, bL, Q, bL, bL)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == bL {
		cY = Q
		cZ = R
		c0 = cW
		c1 = 2
		goto g
	}
	cX = ln
	goto dl
dm:
	*(*int32)(unsafe.Add(a, uint32(cW))) = cX
	lq = 0
	*(*uint8)(unsafe.Add(a, uint32(cX))) = uint8(lq)
	goto dn
dp:
	m.G0 = aC + 16
	eX = eW
	goto r
ax:
	eY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	S = eY
	T = base.B2i32(eY == 0)
	goto ay
az:
	eZ = lE
	goto aA
aB:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(c == 10) != 0 {
		goto ds
	}
	c4 = bM
dt:
	mb = m.G1
	if mb == 0 {
		bR = c4
		bS = B
		bT = S
		bU = T
		goto j
	}
	aG = c4
	goto aC
ds:
	e0 = 0
	lG = m.G1
	if lG == 2 {
		goto du
	}
	aF = S
	e2 = e0
dv:
	lN = m.G1
	if lN == 2 {
		goto dw
	}
	e3 = e0
dx:
	lU = m.G1
	if lU == 0 {
		goto dy
	}
	c3 = e2
dz:
	lW = m.G1
	e4 = 0
	if base.B2i32(lW == e4)|base.B2i32(e3 == e4) != 0 {
		goto dA
	}
	e5 = aF
dB:
	lZ = m.G1
	if lZ == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ma = m.G1
	if ma == 1 {
		d = s
		e = bM
		f = B
		g = S
		h = l
		i = T
		j = A
		k = 10
		goto a
	}
	c4 = e7
	goto dt
du:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 8
	lK = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(lK)))
	lL = *(*int32)(unsafe.Add(a, uint32(e1)))
	lM = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	aF = lL
	e2 = lM
	goto dv
dD:
	l1 = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 + 4
	l6 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = aF
	*(*int32)(unsafe.Add(a, uint32(e6)+4)) = c3
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 + 8
	e7 = 0
	goto s
dw:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 4
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	e3 = lT
	goto dx
dy:
	m.StepsLeft = b - 1
	lV = Fn7579(m, aF)
	a = m.M
	b = m.StepsLeft
	c3 = lV
	goto dz
dA:
	m.StepsLeft = b - 1
	lX = Fn9510(m, c3, aF)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == 1 {
		goto dD
	}
	e5 = lX
	goto dB
dC:
	e7 = e5
	goto s
aD:
	bN = B
	goto aE
aF:
	c5 = 0
	me = m.G1
	if me == 2 {
		goto dE
	}
	bP = aG
	c6 = bN
	e8 = c5
	e9 = c5
dF:
	mn = m.G1
	if mn == 2 {
		goto dG
	}
	fa = c5
dH:
	mu = m.G1
	if mu == 0 {
		goto dI
	}
	c7 = e8
	c8 = e9
dJ:
	mx = m.G1
	fb = 0
	if base.B2i32(mx == fb)|base.B2i32(fa == fb) != 0 {
		goto dK
	}
	fc = bP
dL:
	mA = m.G1
	if mA == 0 {
		goto dM
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	mK = m.G1
	if mK == 1 {
		d = s
		e = aG
		f = bN
		g = S
		h = l
		i = T
		j = A
		k = 11
		goto a
	}
	fe = fd
	goto aG
dE:
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh - 16
	mi = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(mi)))
	mj = *(*int32)(unsafe.Add(a, uint32(bO)))
	mk = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	ml = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	mm = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	bP = mj
	c6 = mk
	e8 = mm
	e9 = ml
	goto dF
dN:
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = 0
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF + 4
	mG = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bP
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = c6
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = c7
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ + 16
	fd = 0
	goto t
dG:
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq - 4
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	fa = mt
	goto dH
dI:
	mv = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	mw = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	c7 = mv
	c8 = mw
	goto dJ
dK:
	m.StepsLeft = b - 1
	my = Fn9473(m, c7, bP, c6, c8)
	a = m.M
	b = m.StepsLeft
	mz = m.G1
	if mz == 1 {
		goto dN
	}
	fc = my
	goto dL
dM:
	fd = fc
	goto t
aH:
	m.StepsLeft = b - 1
	mM = Fn3984(m, l, bR)
	a = m.M
	b = m.StepsLeft
	mN = m.G1
	if mN == 1 {
		d = s
		e = bR
		f = bS
		g = bT
		h = l
		i = bU
		j = A
		k = 12
		goto a
	}
	goto aI
aJ:
	mP = base.B2i32(s != aI)
	if s != aI {
		cT = s
		eD = mP
		eE = bS
		eF = bT
		bE = bU
		goto aq
	}
	goto aK
aL:
	m.G0 = V + 16
	m.StepsLeft = b
	return ff
}
func Fn2148(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, de, df, dg, dh, di, t, dj, dk, dl, dm, dn, c, d, bz, bA int32
	var bB, do, dp, dq, dr, ds, dt, du, f, dv, dw, aM, bC, bD, Y, n int32
	var Z, dx, dy, bE, q, dz, bF, aN, dA, bG, bH, dB, dC, dD, dE, dF int32
	var bI, dG, aO, dH, dI, dJ, dK, dL, dM, dN, bJ, dO, dP, bK, dQ, G int32
	var bL, bM, dR, bN, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, bO, d2 int32
	var d3, d4, d5, d6, A, d7, aa, d8, bP, d9, ea, eb, ec, ed, aP, ee int32
	var ef, eg, ab, H, bQ, eh, I, ei, ej, ek, el, em, en, eo, ep, bR int32
	var bS, bT, eq, er, bU, es, ac, et, eu, ev, ew, ex, ey, aQ, ez, eA int32
	var eB, bV, bW, eC, ad, eD, bX, aR, eE, bY, eF, eG, eH, eI, eJ, bZ int32
	var eK, aS, eL, eM, eN, eO, eP, eQ, eR, b0, eS, eT, b1, eU, J, b2 int32
	var b3, eV, b4, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, b5, e6, e7 int32
	var e8, e9, fa, B, K, fb, b6, fc, fd, fe, ff, fg, aT, fh, fi, e int32
	var b7, fj, fk, fl, fm, fn, fo, fp, C, fq, aU, fr, fs, b8, b9, aV int32
	var ft, ca, fu, fv, cb, fw, fx, D, fy, fz, cc, fA, fB, fC, fD, fE int32
	var fF, fG, fH, fI, cd, fJ, fK, ce, fL, L, N, fM, fN, fO, fP, fQ int32
	var fR, aW, fS, fT, fU, fV, fW, cf, fX, fY, fZ, f0, f1, cg, f2, aX int32
	var f3, f4, f5, f6, f7, f8, f9, ch, ga, gb, ci, gc, E, cj, ck, gd int32
	var cl, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, cm, gr, gs int32
	var gt, gu, gv, r, cn, gw, co, O, gx, gy, P, gz, cp, gA, gB, gC int32
	var ae, gD, af, cq, cr, cs, ct, aY, gE, ag, gF, aZ, gG, gH, gI, gJ int32
	var gK, a0, gL, gM, gN, ah, cu, cv, gO, gP, gQ, gR, gS, gT, gU, cw int32
	var gV, cx, ai, u, gW, cy, a1, a2, a3, gX, cz, gY, gZ, aj, g0, g1 int32
	var cA, cB, cC, g2, cD, g3, cE, g4, g5, g6, g7, g8, g9, a4, ha, hb int32
	var hc, cF, hd, ak, he, hf, hg, al, hh, hi, hj, hk, hl, hm, am, hn int32
	var ho, hp, hq, a5, a6, a7, a8, hr, hs, ht, hu, hv, hw, hx, hy, cG int32
	var cH, hz, hA, hB, hC, hD, hE, hF, an, hG, hH, hI, hJ, hK, cI, a9 int32
	var hL, ao, hM, ba, hN, hO, hP, hQ, hR, bb, hS, hT, hU, ap, cJ, cK int32
	var hV, hW, hX, hY, hZ, h0, h1, cL, h2, cM, aq, v, h3, cN, bc, bd int32
	var be, h4, cO, h5, h6, ar, h7, h8, cP, cQ, cR, h9, cS, ia, cT, ib int32
	var ic, id, ie, ig, ih, bf, ii, ij, ik, cU, il, as, im, in, io, at int32
	var ip, iq, ir, is, it, iu, au, iv, iw, ix, iy, bg, bh, bi, bj, iz int32
	var iA, iB, iC, iD, iE, iF, iG, cV, cW, iH, iI, iJ, iK, iL, iM, iN int32
	var av, iO, iP, iQ, iR, iS, s, Q, iT, iU, iV, iW, iX, cX, cY, iY int32
	var aw, R, ax, iZ, ay, i0, i1, i2, i3, i4, az, i5, i6, i7, i8, bk int32
	var cZ, c0, c1, i9, ja, jb, jc, jd, je, jf, c2, jg, jh, bl, ji, aA int32
	var bm, bn, bo, jj, c3, jk, jl, aB, jm, c4, jn, jo, bp, jp, jq, jr int32
	var js, jt, ju, aC, jv, jw, jx, c5, jy, aD, jz, jA, jB, jC, aE, bq int32
	var br, jD, c6, jE, jF, jG, jH, jI, jJ, jK, bs, jL, jM, jN, jO, jP int32
	var jQ, jR, c7, jS, jT, c8, jU, aF, c9, da, jV, db, jW, jX, jY, jZ int32
	var j0, j1, j2, j3, j4, dc, j5, j6, j7, j8, j9, ka, kb, g, h, i int32
	var j, kc, kd, ke, kf, kg, kh, w, ki, kj, kk int32
	var kl, p, aG, km, aH, aI, kn, ko, kp, aJ, kq, aK, S, x, T, bt int64
	var k int64
	var kr, o, ks, y, kt, ku, bu, bv, kv, bw, bx, dd, kw, U, F, aL float64
	var kx, V, z, W, by, l float64
	X = 0
	de = m.G1
	if de == 2 {
		goto A
	}
	c = l0
	d = l1
	bz = X
	bA = X
	p = 0
	bB = X
	o = float64(0)
B:
	do = m.G1
	if do == 2 {
		goto C
	}
	f = X
D:
	dv = m.G1
	if dv == 0 {
		goto E
	}
	Y = bz
	n = bA
	Z = bB
F:
	dx = m.G1
	if dx == 0 {
		goto G
	}
	q = Y
H:
	dz = m.G1
	if dz == 0 {
		goto I
	}
	aN = d
	aG = p
J:
	dA = m.G1
	bG = 0
	if base.B2i32(dA == bG)|base.B2i32(f == bG) != 0 {
		goto K
	}
L:
	d6 = m.G1
	if d6 == 0 {
		goto b
	}
	A = aN
	aI = aG
M:
	d7 = m.G1
	if d7 != 0 {
		goto N
	}
	aa = n + 16
O:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(f == 1) != 0 {
		goto P
	}
	ad = aa
Q:
	eD = m.G1
	if eD == 0 {
		goto R
	}
	aR = ad
	aJ = aI
S:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(f == 2) != 0 {
		goto T
	}
U:
	fa = m.G1
	if fa == 0 {
		goto b
	}
	B = A
	K = aR
	S = aJ
k:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(f == 3) != 0 {
		goto V
	}
	aL = o
W:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(f == 4) != 0 {
		goto X
	}
Y:
	gv = m.G1
	if gv == 0 {
		goto b
	}
	r = B
	cn = K
	x = S
	z = aL
Z:
	gw = m.G1
	if gw == 0 {
		goto aa
	}
	P = cn
ab:
	gz = m.G1
	if P != 0 {
		goto ac
	}
	cp = 1
ad:
	if cp != 0 {
		goto ae
	}
	ct = r
	aY = P
af:
	gE = m.G1
	if gE != 0 {
		goto ag
	}
	ag = n + 28
ah:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(f == 6) != 0 {
		goto ai
	}
	ak = ag
aj:
	he = m.G1
	if he == 0 {
		goto ak
	}
	al = aY
al:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(f == 7) != 0 {
		goto am
	}
an:
	hK = m.G1
	if hK == 0 {
		goto b
	}
	cI = ak
	a9 = al
ao:
	hL = m.G1
	if hL != 0 {
		goto ap
	}
	ao = n + 28
aq:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(f == 8) != 0 {
		goto ar
	}
	as = ao
as:
	im = m.G1
	if im == 0 {
		goto at
	}
	at = a9
au:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(f == 9) != 0 {
		goto av
	}
aw:
	iS = m.G1
	if iS == 0 {
		goto b
	}
	s = as
	Q = at
	T = x
	W = z
l:
	iT = m.G1
	if iT == 0 {
		goto ax
	}
	R = c
	ax = s
ay:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(f == 10) != 0 {
		goto az
	}
	aD = ax
aA:
	jz = m.G1
	if jz == 0 {
		goto aB
	}
aC:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(f == 11) != 0 {
		goto aD
	}
aE:
	jC = m.G1
	if jC == 0 {
		goto aF
	}
	aE = R
	bq = aD
	br = Q
	bt = T
	by = W
m:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(f == 12) != 0 {
		goto aG
	}
b:
	kb = m.G1
	if kb == 0 {
		goto aH
	}
aI:
	m.StepsLeft = b
	return
A:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 36
	di = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(t)))
	dk = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(t)+12))
	kl = *(*int64)(unsafe.Add(a, uint32(t)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(t)+24))
	kr = *(*float64)(unsafe.Add(a, uint32(t)+28))
	dn = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = dj
	d = dn
	bz = dk
	bA = dl
	p = kl
	bB = dm
	o = kr
	goto B
a:
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = j
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 4
	kh = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = Z
	*(*float64)(unsafe.Add(a, uint32(w)+28)) = l
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 36
	m.StepsLeft = b
	return
C:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	f = du
	goto D
E:
	dw = m.G0
	aM = dw - 32
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+28)) = d
	bC = 0
	bD = base.B2i32(d == bC)
	Y = bD
	n = aM
	Z = bD | base.B2i32(d&3 != bC)
	goto F
G:
	if Z == 0 {
		goto aJ
	}
	switch base.I32_rotl(d, int32(31)) {
	case 0, 3, 5:
		s = d
		Q = Y
		T = p
		W = o
		goto l
	case 1:
		aE = c
		bq = d
		br = Y
		bt = p
		by = o
		goto m
	default:
	}
	bE = d&1 | 20
aK:
	q = bE - 4
	goto H
aJ:
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	bE = dy & 31
	goto aK
I:
	switch q {
	case 0:
		B = d
		K = q
		S = p
		goto k
	case 1:
		r = d
		cn = q
		x = p
		z = o
		goto Z
	default:
		s = d
		Q = q
		T = p
		W = o
		goto l
	case 6:
		A = d
		aI = p
		goto M
	case 13:
		aE = c
		bq = d
		br = q
		bt = p
		by = o
		goto m
	case 17:
	}
	bF = d >> 1
	aN = bF
	aG = base.I64_extend_i32_s(bF)
	goto J
K:
	bH = 0
	dB = m.G1
	if dB == 2 {
		goto aL
	}
	aO = c
	aH = aG
aM:
	dH = m.G1
	if dH == 2 {
		goto aN
	}
	bJ = bH
aO:
	dO = m.G1
	dP = m.G1
	if dP != 0 {
		goto aP
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aO)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+17)))
	G = bK
	bL = base.B2i32(dQ&144 == 0)
aQ:
	if bL != 0 {
		goto aR
	}
	bM = 1
aS:
	if bM != 0 {
		goto aT
	}
aU:
	dU = m.G1
	if dU == 0 {
		goto aV
	}
f:
	d5 = m.G1
	if d5 == 1 {
		g = c
		h = aN
		i = q
		k = aG
		l = o
		j = 0
		goto a
	}
	goto L
aL:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 12
	dF = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(bI)))
	km = *(*int64)(unsafe.Add(a, uint32(bI)+4))
	aO = dG
	aH = km
	goto aM
aW:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = 0
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = G
	*(*int64)(unsafe.Add(a, uint32(bO)+4)) = aH
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 12
	goto f
aN:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bJ = dN
	goto aO
aP:
	G = aO
	bL = bH
	goto aQ
aR:
	bM = dO
	goto aS
aT:
	dR = m.G1
	bN = 0
	if base.B2i32(dR == bN)|base.B2i32(bJ == bN) != 0 {
		goto aX
	}
aY:
	dT = m.G1
	if dT == 0 {
		goto f
	}
	goto aU
aX:
	m.StepsLeft = b - 1
	Fn2314(m, G, aH)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		goto aW
	}
	goto aY
aV:
	dV = 4
	*(*uint16)(unsafe.Add(a, uint32(G)+16)) = uint16(dV)
	*(*int64)(unsafe.Add(a, uint32(G))) = aH
	goto f
N:
	aa = q
	goto O
P:
	bP = 0
	d9 = m.G1
	if d9 == 2 {
		goto aZ
	}
	ab = A
	H = aa
	bQ = bP
a0:
	eh = m.G1
	if eh != 0 {
		goto a1
	}
	I = 0
a2:
	ei = m.G1
	ej = m.G1
	if ej == 2 {
		goto a3
	}
	bR = bP
a4:
	if base.B2i32(ei == 0)|base.B2i32(bR == 0) != 0 {
		goto a5
	}
	bU = ab
a6:
	es = m.G1
	if es == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bW = 1
	eC = m.G1
	if eC == bW {
		g = c
		h = A
		i = aa
		k = aI
		l = o
		j = bW
		goto a
	}
	ad = bV
	goto Q
a8:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = bT
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ab
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = I
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 12
	bV = 0
	goto n
aZ:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 12
	ed = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(aP)))
	ef = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ab = ee
	H = ef
	bQ = eg
	goto a0
a1:
	I = bQ
	goto a2
a3:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bR = ep
	goto a4
a5:
	bS = 1
	bT = 0
	m.StepsLeft = b - 1
	eq = Fn4199(m, ab, H, bS, 8, bT, 192)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == bS {
		goto a8
	}
	bU = eq
	goto a6
a7:
	switch bU + 2 {
	case 0, 4:
		ac = I
		goto g
	case 1:
		goto a9
	default:
	case 3:
		goto ba
	}
o:
	ac = 1
g:
	bV = ac
	goto n
a9:
	ko = *(*int64)(unsafe.Add(a, uint32(H)))
	if 0 <= ko {
		ac = I
		goto g
	}
	goto o
ba:
	kn = *(*int64)(unsafe.Add(a, uint32(H)))
	if 0 <= kn {
		goto o
	}
	ac = I
	goto g
R:
	bX = base.B2i32(ad == 0)
	if ad == 0 {
		B = A
		K = bX
		S = aI
		goto k
	}
	kp = *(*int64)(unsafe.Add(a, uint32(n)+16))
	aR = bX
	aJ = kp
	goto S
T:
	bY = 0
	eF = m.G1
	if eF == 2 {
		goto bb
	}
	aS = c
	aK = aJ
bc:
	eL = m.G1
	if eL == 2 {
		goto bd
	}
	b0 = bY
be:
	eS = m.G1
	eT = m.G1
	if eT != 0 {
		goto bf
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+17)))
	J = b1
	b2 = base.B2i32(eU&144 == 0)
bg:
	if b2 != 0 {
		goto bh
	}
	b3 = 1
bi:
	if b3 != 0 {
		goto bj
	}
bk:
	eY = m.G1
	if eY == 0 {
		goto bl
	}
h:
	e9 = m.G1
	if e9 == 1 {
		g = c
		h = A
		i = aR
		k = aJ
		l = o
		j = 2
		goto a
	}
	goto U
bb:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 12
	eJ = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	kq = *(*int64)(unsafe.Add(a, uint32(bZ)+4))
	aS = eK
	aK = kq
	goto bc
bm:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = 0
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = J
	*(*int64)(unsafe.Add(a, uint32(b5)+4)) = aK
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 12
	goto h
bd:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	b0 = eR
	goto be
bf:
	J = aS
	b2 = bY
	goto bg
bh:
	b3 = eS
	goto bi
bj:
	eV = m.G1
	b4 = 0
	if base.B2i32(eV == b4)|base.B2i32(b0 == b4) != 0 {
		goto bn
	}
bo:
	eX = m.G1
	if eX == 0 {
		goto h
	}
	goto bk
bn:
	m.StepsLeft = b - 1
	Fn2314(m, J, aK)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		goto bm
	}
	goto bo
bl:
	eZ = 4
	*(*uint16)(unsafe.Add(a, uint32(J)+16)) = uint16(eZ)
	*(*int64)(unsafe.Add(a, uint32(J))) = aK
	goto h
V:
	b6 = 0
	fc = m.G1
	if fc == 2 {
		goto bp
	}
	e = B
	b7 = b6
	y = float64(0)
bq:
	fj = m.G1
	if fj == 2 {
		goto br
	}
	C = b6
bs:
	fq = m.G1
	if fq != 0 {
		goto bt
	}
	aU = base.B2i32(e == 0)
bu:
	fr = m.G1
	if fr == 0 {
		goto bv
	}
	aV = aU
bw:
	ft = m.G1
	ca = 0
	if base.B2i32(ft == ca)|base.B2i32(C == ca) != 0 {
		goto bx
	}
by:
	fv = m.G1
	if fv == 0 {
		goto bz
	}
	cb = aV
bA:
	fw = m.G1
	if fw == 0 {
		goto bB
	}
	D = cb
bC:
	fy = m.G1
	if fy == 0 {
		goto bD
	}
bE:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(C == 1) != 0 {
		goto bF
	}
	bu = y
bG:
	fB = m.G1
	if fB == 0 {
		goto bH
	}
	bv = bu
bI:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(C == 2) != 0 {
		goto bJ
	}
	bw = bv
bK:
	fE = m.G1
	if fE == 0 {
		goto bL
	}
	bx = bw
bM:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(C == 3) != 0 {
		goto bN
	}
bO:
	fH = m.G1
	if fH == 0 {
		goto bP
	}
	dd = bx
bQ:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(C == 4) != 0 {
		goto bR
	}
	ce = e
bS:
	fL = m.G1
	if fL == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fV = m.G1
	if fV == 1 {
		g = c
		h = B
		i = K
		k = S
		l = o
		j = 3
		goto a
	}
	aL = F
	goto W
bp:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 16
	fg = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(aT)))
	ks = *(*float64)(unsafe.Add(a, uint32(aT)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	e = fh
	b7 = fi
	y = ks
	goto bq
d:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = N
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = e
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = L
	*(*float64)(unsafe.Add(a, uint32(aW)+8)) = U
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 16
	F = float64(0)
	goto c
br:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	C = fp
	goto bs
bt:
	aU = b7
	goto bu
bv:
	if aU == 0 {
		goto bU
	}
bV:
	b8 = 0
	b9 = base.B2i32(e&1 == b8)
	if b9 == b8 {
		goto bW
	}
	aV = b9
	goto bw
bU:
	fs = base.B2i32(e&3 == 0)
	if e&3 == 0 {
		cb = fs
		goto bA
	}
	goto bV
bW:
	F = base.F64_convert_i32_s(e >> 1)
	goto c
bx:
	m.StepsLeft = b - 1
	Fn5098(m, e, 25187701)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		L = aV
		U = y
		N = 0
		goto d
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	fx = *(*int32)(unsafe.Add(a, uint32(e)))
	D = fx&31 - 4
	goto bC
bD:
	switch D {
	case 0:
		goto bX
	case 1:
		bx = y
		goto bM
	default:
		dd = y
		goto bQ
	case 6:
	case 11:
		bv = y
		goto bI
	}
	goto bE
bX:
	kt = *(*float64)(unsafe.Add(a, uint32(e+12)))
	F = kt
	goto c
bF:
	m.StepsLeft = b - 1
	ku = Fn4233(m, e)
	a = m.M
	b = m.StepsLeft
	cc = 1
	fA = m.G1
	if fA == cc {
		L = D
		U = y
		N = cc
		goto d
	}
	bu = ku
	goto bG
bH:
	F = bu
	goto c
bJ:
	m.StepsLeft = b - 1
	kv = Fn7645(m, e)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		L = D
		U = bv
		N = 2
		goto d
	}
	bw = kv
	goto bK
bL:
	F = bw
	goto c
bN:
	m.StepsLeft = b - 1
	Fn5098(m, e, 25187701)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		L = D
		U = bx
		N = 3
		goto d
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	cd = 4
	m.StepsLeft = b - 1
	fJ = Fn7622(m, e, cd, 25187701, 3505)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		L = D
		U = dd
		N = cd
		goto d
	}
	ce = fJ
	goto bS
bT:
	kw = *(*float64)(unsafe.Add(a, uint32(ce+12)))
	F = kw
	goto c
X:
	cf = 0
	fX = m.G1
	if fX == 2 {
		goto bY
	}
	aX = c
	V = aL
bZ:
	f3 = m.G1
	if f3 == 2 {
		goto b0
	}
	ch = cf
b1:
	ga = m.G1
	gb = m.G1
	if gb != 0 {
		goto b2
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aX)))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+17)))
	E = ci
	cj = base.B2i32(gc&144 == 0)
b3:
	if cj != 0 {
		goto b4
	}
	ck = 1
b5:
	if ck != 0 {
		goto b6
	}
b7:
	gg = m.G1
	if gg == 0 {
		goto b8
	}
p:
	gi = m.G1
	if base.B2i32(gi == 0)&base.F64_eq(V, V) != 0 {
		goto b9
	}
q:
	gu = m.G1
	if gu == 1 {
		g = c
		h = B
		i = K
		k = S
		l = aL
		j = 4
		goto a
	}
	goto Y
bY:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 12
	f1 = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(cg)))
	kx = *(*float64)(unsafe.Add(a, uint32(cg)+4))
	aX = f2
	V = kx
	goto bZ
ca:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = 0
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = E
	*(*float64)(unsafe.Add(a, uint32(cm)+4)) = V
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 12
	goto q
b0:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ch = f9
	goto b1
b2:
	E = aX
	cj = cf
	goto b3
b4:
	ck = ga
	goto b5
b6:
	gd = m.G1
	cl = 0
	if base.B2i32(gd == cl)|base.B2i32(ch == cl) != 0 {
		goto cb
	}
cc:
	gf = m.G1
	if gf == 0 {
		goto p
	}
	goto b7
cb:
	m.StepsLeft = b - 1
	Fn2316(m, E)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		goto ca
	}
	goto cc
b8:
	gh = 1
	*(*uint16)(unsafe.Add(a, uint32(E)+16)) = uint16(gh)
	goto p
b9:
	gj = 8
	*(*uint16)(unsafe.Add(a, uint32(E)+16)) = uint16(gj)
	*(*float64)(unsafe.Add(a, uint32(E))) = V
	goto q
aa:
	if Z == 0 {
		goto cd
	}
	switch r {
	case 0:
		O = 28506244
		goto e
	default:
	case 2:
		goto ce
	case 6:
		goto cf
	}
	if r&1 != 0 {
		goto cg
	}
	co = 28507740
ch:
	O = co
e:
	gx = *(*int32)(unsafe.Add(a, uint32(O)))
	gy = *(*int32)(unsafe.Add(a, _consts[18]))
	P = base.B2i32(gx == gy)
	goto ab
cd:
	O = r + 4
	goto e
cf:
	O = 28506240
	goto e
ce:
	O = 28506236
	goto e
cg:
	co = 28506172
	goto ch
ac:
	cp = gz
	goto ad
ae:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(f == 5) != 0 {
		goto ci
	}
	ae = r
cj:
	gD = m.G1
	if gD == 0 {
		goto ck
	}
	cr = ae
	cs = P
cl:
	ct = cr
	aY = cs
	goto af
ci:
	m.StepsLeft = b - 1
	gB = Fn4561(m, r)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		g = c
		h = r
		i = P
		k = x
		l = z
		j = 5
		goto a
	}
	ae = gB
	goto cj
ck:
	af = 0
	cq = base.B2i32(af != ae)
	if af != ae {
		cI = cq
		a9 = af
		goto ao
	}
	cr = cq
	cs = af
	goto cl
ag:
	ag = ct
	goto ah
ai:
	aZ = 0
	gG = m.G1
	if gG == 2 {
		goto cm
	}
	ah = ag
	cu = aZ
	cv = aZ
cn:
	gO = m.G1
	if gO == 2 {
		goto co
	}
	cw = aZ
cp:
	gV = m.G1
	if gV == 0 {
		goto cq
	}
	ai = cu
	u = cv
cr:
	gW = m.G1
	if gW == 0 {
		goto cs
	}
	a3 = ai
ct:
	gX = m.G1
	cz = 0
	if base.B2i32(gX == cz)|base.B2i32(cw == cz) != 0 {
		goto cu
	}
	aj = u
cv:
	g0 = m.G1
	if g0 == 0 {
		goto cw
	}
	cA = a3
cx:
	cB = cA
	cC = aj
cy:
	g2 = m.G1
	if g2 == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hd = m.G1
	if hd == 1 {
		g = c
		h = ag
		i = aY
		k = x
		l = z
		j = 6
		goto a
	}
	ak = cF
	goto aj
cm:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 12
	gK = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(a0)))
	gM = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	ah = gL
	cu = gN
	cv = gM
	goto cn
cA:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = 0
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = ah
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a3
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 12
	cF = 0
	goto r
co:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	cw = gU
	goto cp
cq:
	cx = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = base.B2i32(cx == 0)
	u = cx
	goto cr
cs:
	if ai != 0 {
		a2 = ai
		goto s
	}
	cy = u & 3
	if cy != 0 {
		a2 = cy
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a1&31 == 5 {
		cB = a1
		cC = u
		goto cy
	}
	a2 = a1
s:
	a3 = a2
	goto ct
cu:
	m.StepsLeft = b - 1
	gY = Fn7622(m, u, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		goto cA
	}
	aj = gY
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj
	g1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	cA = g1
	goto cx
cz:
	cD = cC + 16
	if cB&8192 != 0 {
		goto cB
	}
	cE = cD
cC:
	cF = cE
	goto r
cB:
	g3 = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = g3
	goto cC
ak:
	hf = *(*int32)(unsafe.Add(a, uint32(n)+28))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+12))
	al = hg
	goto al
am:
	hi = m.G1
	if hi == 2 {
		goto cD
	}
	a5 = c
	a6 = ak
	a7 = al
	a8 = -1
cE:
	hr = m.G1
	hs = m.G1
	if hs == 2 {
		goto cF
	}
	cG = 0
cG:
	if base.B2i32(hr == 0)|base.B2i32(cG == 0) != 0 {
		goto cH
	}
t:
	hJ = m.G1
	if hJ == 1 {
		g = c
		h = ak
		i = al
		k = x
		l = z
		j = 7
		goto a
	}
	goto an
cD:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 16
	hm = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(am)))
	ho = *(*int32)(unsafe.Add(a, uint32(am)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(am)+8))
	hq = *(*int32)(unsafe.Add(a, uint32(am)+12))
	a5 = hn
	a6 = ho
	a7 = hp
	a8 = hq
	goto cE
cI:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = cH
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(an))) = a5
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a8
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 16
	goto t
cF:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	cG = hy
	goto cG
cH:
	cH = 0
	m.StepsLeft = b - 1
	Fn2400(m, a5, a6, a7, cH, a8)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		goto cI
	}
	goto t
ap:
	ao = cI
	goto aq
ar:
	ba = 0
	hN = m.G1
	if hN == 2 {
		goto cJ
	}
	ap = ao
	cJ = ba
	cK = ba
cK:
	hV = m.G1
	if hV == 2 {
		goto cL
	}
	cL = ba
cM:
	h2 = m.G1
	if h2 == 0 {
		goto cN
	}
	aq = cJ
	v = cK
cO:
	h3 = m.G1
	if h3 == 0 {
		goto cP
	}
	be = aq
cQ:
	h4 = m.G1
	cO = 0
	if base.B2i32(h4 == cO)|base.B2i32(cL == cO) != 0 {
		goto cR
	}
	ar = v
cS:
	h7 = m.G1
	if h7 == 0 {
		goto cT
	}
	cP = be
cU:
	cQ = cP
	cR = ar
cV:
	h9 = m.G1
	if h9 == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	il = m.G1
	if il == 1 {
		g = c
		h = ao
		i = a9
		k = x
		l = z
		j = 8
		goto a
	}
	as = cU
	goto as
cJ:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 12
	hR = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(bb)))
	hT = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	ap = hS
	cJ = hU
	cK = hT
	goto cK
cX:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = 0
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ap
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = be
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 12
	cU = 0
	goto u
cL:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 4
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	cL = h1
	goto cM
cN:
	cM = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = base.B2i32(cM == 0)
	v = cM
	goto cO
cP:
	if aq != 0 {
		bd = aq
		goto v
	}
	cN = v & 3
	if cN != 0 {
		bd = cN
		goto v
	}
	bc = *(*int32)(unsafe.Add(a, uint32(v)))
	if bc&31 == 5 {
		cQ = bc
		cR = v
		goto cV
	}
	bd = bc
v:
	be = bd
	goto cQ
cR:
	m.StepsLeft = b - 1
	h5 = Fn7622(m, v, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		goto cX
	}
	ar = h5
	goto cS
cT:
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar
	h8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	cP = h8
	goto cU
cW:
	cS = cR + 16
	if cQ&8192 != 0 {
		goto cY
	}
	cT = cS
cZ:
	cU = cT
	goto u
cY:
	ia = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = ia
	goto cZ
at:
	in = *(*int32)(unsafe.Add(a, uint32(n)+28))
	io = *(*int32)(unsafe.Add(a, uint32(in)+12))
	at = io
	goto au
av:
	iq = m.G1
	if iq == 2 {
		goto c0
	}
	bg = c
	bh = as
	bi = at
	bj = -1
c1:
	iz = m.G1
	iA = m.G1
	if iA == 2 {
		goto c2
	}
	cV = 0
c3:
	if base.B2i32(iz == 0)|base.B2i32(cV == 0) != 0 {
		goto c4
	}
w:
	iR = m.G1
	if iR == 1 {
		g = c
		h = as
		i = at
		k = x
		l = z
		j = 9
		goto a
	}
	goto aw
c0:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 16
	iu = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(iu)))
	iv = *(*int32)(unsafe.Add(a, uint32(au)))
	iw = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(au)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(au)+12))
	bg = iv
	bh = iw
	bi = ix
	bj = iy
	goto c1
c5:
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = 0
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 4
	iN = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bg
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bj
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 16
	goto w
c2:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 4
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	cV = iG
	goto c3
c4:
	cW = 1
	m.StepsLeft = b - 1
	Fn2400(m, bg, bh, bi, cW, bj)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == cW {
		goto c5
	}
	goto w
ax:
	iU = *(*int32)(unsafe.Add(a, _consts[1]))
	if s == 0 {
		goto x
	}
	if s&3 != 0 {
		goto x
	}
	iV = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aw = iV
i:
	R = iU
	ax = aw
	goto ay
x:
	switch s {
	case 0:
		cY = 28506244
		goto c6
	default:
	case 2:
		goto c7
	case 6:
		goto c8
	}
	if s&1 != 0 {
		goto c9
	}
	cX = 28507740
da:
	cY = cX
c6:
	iY = *(*int32)(unsafe.Add(a, uint32(cY)))
	aw = iY
	goto i
c8:
	iX = *(*int32)(unsafe.Add(a, _consts[19]))
	aw = iX
	goto i
c7:
	iW = *(*int32)(unsafe.Add(a, _consts[20]))
	aw = iW
	goto i
c9:
	cX = 28506172
	goto da
az:
	ay = 0
	i0 = m.G1
	if i0 == 2 {
		goto db
	}
	bk = ax
	cZ = ay
	c0 = ay
	c1 = ay
dc:
	i9 = m.G1
	if i9 == 2 {
		goto dd
	}
	c2 = ay
de:
	jg = m.G1
	if jg == 0 {
		goto df
	}
	aA = bk
	bm = cZ
	bn = c0
	bo = c1
dg:
	jj = m.G1
	c3 = 0
	if base.B2i32(jj == c3)|base.B2i32(c2 == c3) != 0 {
		goto dh
	}
	aB = aA
di:
	jm = m.G1
	if jm == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	jy = m.G1
	if jy == 1 {
		g = R
		h = ax
		i = Q
		k = T
		l = W
		j = 10
		goto a
	}
	aD = c5
	goto aA
db:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 16
	i4 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(i4)))
	i5 = *(*int32)(unsafe.Add(a, uint32(az)))
	i6 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(az)+8))
	i8 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	bk = i5
	cZ = i8
	c0 = i6
	c1 = i7
	goto dc
dk:
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = 0
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 4
	ju = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aA
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bm
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 16
	c5 = 0
	goto y
dd:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 4
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	c2 = jf
	goto de
df:
	jh = m.G0
	bl = jh - 16
	m.G0 = bl
	m.StepsLeft = b - 1
	ji = Fn7578(m, bk)
	a = m.M
	b = m.StepsLeft
	aA = ji
	bm = bl + 15
	bn = 0
	bo = bl
	goto dg
dh:
	m.StepsLeft = b - 1
	jk = Fn10559(m, aA, bm, 4920)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		goto dk
	}
	aB = jk
	goto di
dj:
	if aB == 2 {
		bp = bn
		goto z
	}
	c4 = aB + 16
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+1)))
	if jn&32 == 0 {
		bp = c4
		goto z
	}
	jo = *(*int32)(unsafe.Add(a, uint32(c4)))
	bp = jo
z:
	m.G0 = bo + 16
	c5 = bp
	goto y
aB:
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5036(m, R, 25202480, n)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		g = R
		h = aD
		i = Q
		k = T
		l = W
		j = 11
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	c6 = 0
	jE = m.G1
	if jE == 2 {
		goto dl
	}
	bs = aE
dm:
	jL = m.G1
	if jL == 2 {
		goto dn
	}
	c7 = c6
do:
	jS = m.G1
	jT = m.G1
	if jT != 0 {
		goto dp
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bs)))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+17)))
	aF = c8
	c9 = base.B2i32(jU&144 == 0)
dq:
	if c9 != 0 {
		goto dr
	}
	da = 1
ds:
	if da != 0 {
		goto dt
	}
du:
	jY = m.G1
	if jY == 0 {
		goto dv
	}
j:
	ka = m.G1
	if ka == 1 {
		g = aE
		h = bq
		i = br
		k = bt
		l = by
		j = 12
		goto a
	}
	goto b
dl:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 4
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	bs = jK
	goto dm
dw:
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = 0
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	dc = 4
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + dc
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = aF
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + dc
	goto j
dn:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 4
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	c7 = jR
	goto do
dp:
	aF = bs
	c9 = c6
	goto dq
dr:
	da = jS
	goto ds
dt:
	jV = m.G1
	db = 0
	if base.B2i32(jV == db)|base.B2i32(c7 == db) != 0 {
		goto dx
	}
dy:
	jX = m.G1
	if jX == 0 {
		goto j
	}
	goto du
dx:
	m.StepsLeft = b - 1
	Fn2316(m, aF)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		goto dw
	}
	goto dy
dv:
	jZ = 1
	*(*uint16)(unsafe.Add(a, uint32(aF)+16)) = uint16(jZ)
	goto j
aH:
	m.G0 = n + 32
	goto aI
}
func Fn2372(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aW, aX, aY, aZ, a0, u, a1, a2, a3, a4, a5, a6, y, am, an int32
	var ao, ap, aq, a7, a8, a9, ba, bb, bc, bd, f, be, ar, Z, G, bf int32
	var as, bg, aa, bh, at, au, e, g, h, c, av, ab, bi, H, bj, I int32
	var aw, ac, ad, i, bk, ax, bl, ae, bm, ay, bn, bo, J, bp, az, bq int32
	var aA, br, bs, bt, bu, aB, bv, bw, aC, aD, aE, k, bx, aF, by, af int32
	var bz, aG, aH, aI, z, aJ, d, bA, aK, K, l, bB, bC, L, bD, bE int32
	var N, bF, bG, bH, ag, bI, bJ, bK, bL, bM, aL, aM, aN, ah, bN, bO int32
	var O, bP, bQ, P, Q, bR, bS, bT, bU, bV, ai, aO, bW, A, v, B int32
	var j, aj, ak, bX, aP, w, R, bY, bZ, S, b0, b1, T, b2, b3, b4 int32
	var al, b5, b6, b7, b8, b9, aQ, aR, aS, ca, cb, U, cc, cd, aT, ce int32
	var cf, V, W, X, C, D, Y, cg, ch, ci, aU, cj, aV, E, ck, n int32
	var o, p, q, r, s, t, cl, cm, cn, co, cp, cq, x, cr, cs, ct int32
	_, _, _, _ = bJ, bL, b6, b8
	F = 0
	aW = m.G1
	if aW == 2 {
		goto e
	}
	y = l0
	am = l1
	an = l2
	ao = F
	ap = F
	aq = F
f:
	a7 = m.G1
	if a7 == 2 {
		goto g
	}
	f = F
h:
	be = m.G1
	if be == 0 {
		goto i
	}
	Z = ao
	G = ap
j:
	bf = m.G1
	if bf == 0 {
		goto k
	}
	at = Z
	au = aq
l:
	e = y
	g = am
	h = an
	c = at
	av = G
	ab = au
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = m.G1
	if bi != 0 {
		goto n
	}
	H = base.B2i32(h == 0)
o:
	bj = m.G1
	if bj == 0 {
		goto p
	}
	ad = H
	i = ab
q:
	bk = m.G1
	if bk == 0 {
		goto r
	}
	ae = ad
s:
	bm = m.G1
	ay = 0
	if base.B2i32(bm == ay)|base.B2i32(f == ay) != 0 {
		goto t
	}
	J = ae
u:
	bp = m.G1
	if J != 0 {
		goto v
	}
	az = 1
w:
	if az != 0 {
		goto x
	}
y:
	bv = m.G1
	if bv == 0 {
		goto z
	}
	aD = g
A:
	aE = aD
	k = J
B:
	bx = m.G1
	if bx == 0 {
		goto C
	}
	aG = e
	aH = c
D:
	aI = aG
	z = aE
	aJ = h
	d = aH
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = m.G1
	if bA == 0 {
		goto F
	}
	K = aI
	l = aJ
G:
	bB = m.G1
	if bB == 0 {
		goto H
	}
	L = K
I:
	bD = m.G1
	if bD == 0 {
		goto J
	}
	N = L
K:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(f == 2) != 0 {
		goto L
	}
	ag = z
M:
	bI = m.G1
	if bI == 0 {
		goto N
	}
	aM = N
O:
	aN = aM
	ah = ag
P:
	bN = m.G1
	if bN == 0 {
		goto Q
	}
	O = aN
R:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(f == 3) != 0 {
		goto S
	}
T:
	P = O
	Q = ah
U:
	bR = m.G1
	if bR == 0 {
		goto V
	}
W:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(f == 4) != 0 {
		goto X
	}
Y:
	bV = m.G1
	if bV == 0 {
		goto Z
	}
	aO = d
aa:
	bW = m.G1
	if bW == 0 {
		E = k
		goto b
	}
	A = P
	v = Q
	B = l
	j = aO
	aj = k
	ak = i
c:
	bX = m.G1
	if bX == 0 {
		goto ab
	}
	w = aj
	R = ak
ac:
	bY = m.G1
	if bY == 0 {
		goto ad
	}
	S = R
ae:
	b0 = m.G1
	if b0 == 0 {
		goto af
	}
	T = S
ag:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(f == 5) != 0 {
		goto ah
	}
	al = T
ai:
	b5 = m.G1
	if b5 == 0 {
		goto aj
	}
	aR = al
ak:
	aS = aR
al:
	ca = m.G1
	if ca == 0 {
		goto am
	}
	U = aS
an:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(f == 6) != 0 {
		goto ao
	}
ap:
	aT = U
aq:
	ce = m.G1
	if ce == 0 {
		goto ar
	}
as:
	V = A
	W = v
	X = B
	C = j
	D = w
	Y = aT
d:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 7) != 0 {
		goto at
	}
au:
	ci = m.G1
	if ci == 0 {
		goto av
	}
aw:
	cj = m.G1
	if cj != 0 {
		goto ax
	}
	aV = 0
ay:
	E = aV
b:
	ck = m.G1
	if ck == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 24
	a0 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	y = a1
	am = a6
	an = a2
	ao = a3
	ap = a4
	aq = a5
	goto f
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = t
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(x))) = n
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = s
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 24
	m.StepsLeft = b
	return 0
g:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	f = bd
	goto h
i:
	ar = 0
	Z = base.B2i32(y == ar)
	G = ar
	goto j
k:
	if Z != 0 {
		E = G
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bg
	aa = *(*int32)(unsafe.Add(a, uint32(as)+8))
	bh = base.B2i32(aa == 0)
	if aa == 0 {
		E = G
		goto b
	}
	at = aa
	au = bh
	goto l
n:
	H = av
	goto o
p:
	if H != 0 {
		A = e
		v = g
		B = h
		j = c
		aj = H
		ak = ab
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aw = I & 1
	if aw != 0 {
		A = e
		v = g
		B = h
		j = c
		aj = I
		ak = aw
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch ac {
	case 0, 2:
	default:
		V = e
		W = g
		X = h
		C = c
		D = I
		Y = ac
		goto d
	}
	ad = base.B2i32(I&64 == 0)
	i = ac
	goto q
r:
	if ad == 0 {
		goto aA
	}
	ax = base.B2i32(i != 2)
	if ax == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
aC:
	ae = ax
	goto s
aA:
	aE = g
	k = 2835
	goto B
aB:
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bl)
	goto aC
t:
	m.StepsLeft = b - 1
	bn = Fn2688(m, c)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		n = e
		o = g
		p = h
		q = c
		r = ae
		s = i
		t = 0
		goto a
	}
	J = bn
	goto u
v:
	az = bp
	goto w
x:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(f == 1) != 0 {
		goto aD
	}
aE:
	bs = m.G1
	if bs == 0 {
		goto aF
	}
	goto y
aD:
	m.StepsLeft = b - 1
	Fn2689(m, c)
	a = m.M
	b = m.StepsLeft
	aA = 1
	br = m.G1
	if br == aA {
		n = e
		o = g
		p = h
		q = c
		r = J
		s = i
		t = aA
		goto a
	}
	goto aE
aF:
	bt = 3
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bt)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aB = bu & 241
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aB)
	V = e
	W = g
	X = h
	C = c
	D = aB
	Y = i
	goto d
z:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aC = bw & 241
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aC)
	aD = aC
	goto A
C:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = by
	af = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	bz = base.B2i32(af == 0)
	if af == 0 {
		E = k
		goto b
	}
	aG = bz
	aH = af
	goto D
F:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = base.B2i32(aK == 0)
	l = aK
	goto G
H:
	if K != 0 {
		P = K
		Q = z
		goto U
	}
	bC = *(*int32)(unsafe.Add(a, _consts[21]))
	L = base.B2i32(bC == 0)
	goto I
J:
	if L != 0 {
		aN = L
		ah = z
		goto P
	}
	bE = *(*int32)(unsafe.Add(a, _consts[22]))
	N = bE
	goto K
L:
	m.StepsLeft = b - 1
	bG = m.T0[N].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		n = N
		o = z
		p = l
		q = d
		r = k
		s = i
		t = 2
		goto a
	}
	ag = bG
	goto M
N:
	bJ = 28480488
	bK = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = bK - ag
	bL = 28480524
	bM = *(*int32)(unsafe.Add(a, _consts[24]))
	aL = bM - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = aL
	aM = aL
	goto O
Q:
	bO = *(*int32)(unsafe.Add(a, _consts[25]))
	O = bO
	goto R
S:
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		n = O
		o = ah
		p = l
		q = d
		r = k
		s = i
		t = 3
		goto a
	}
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	bS = 4
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bS)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	goto W
X:
	m.StepsLeft = b - 1
	Fn2689(m, d)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		n = P
		o = Q
		p = l
		q = d
		r = k
		s = i
		t = 4
		goto a
	}
	goto Y
Z:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ai != 0 {
		aI = P
		z = Q
		aJ = l
		d = ai
		goto E
	}
	aO = ai
	goto aa
ab:
	aP = *(*int32)(unsafe.Add(a, uint32(j)+16))
	w = aP
	R = base.B2i32(aP == 0)
	goto ac
ad:
	if R != 0 {
		aT = R
		goto aq
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[21]))
	S = base.B2i32(bZ == 0)
	goto ae
af:
	if S != 0 {
		aS = S
		goto al
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[22]))
	T = b1
	goto ag
ah:
	m.StepsLeft = b - 1
	b3 = m.T0[T].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		n = A
		o = v
		p = B
		q = j
		r = w
		s = T
		t = 5
		goto a
	}
	al = b3
	goto ai
aj:
	b6 = 28480488
	b7 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = b7 - al
	b8 = 28480524
	b9 = *(*int32)(unsafe.Add(a, _consts[24]))
	aQ = b9 - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = aQ
	aR = aQ
	goto ak
am:
	cb = *(*int32)(unsafe.Add(a, _consts[25]))
	U = cb
	goto an
ao:
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		n = A
		o = v
		p = B
		q = j
		r = w
		s = U
		t = 6
		goto a
	}
	goto ap
ar:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = v
	cf = 4
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(cf)
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	goto as
at:
	m.StepsLeft = b - 1
	Fn2689(m, C)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		n = V
		o = W
		p = X
		q = C
		r = D
		s = Y
		t = 7
		goto a
	}
	goto au
av:
	aU = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if aU != 0 {
		e = V
		g = W
		h = X
		c = aU
		av = D
		ab = Y
		goto m
	}
	goto aw
ax:
	aV = D
	goto ay
az:
	m.StepsLeft = b
	return E
}
func Fn2472(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bs, bt, bu, bv, bw, n, bx, by, bz, bA, bB, bC, bD, c, ai int32
	var aG, aH, aI, aJ, r, bE, bF, bG, bH, bI, bJ, bK, d, bL, bM, aK int32
	var aL, aM, bN, H, e, s, f, bO, u, bP, aN, aO, bQ, bR, bS, bT int32
	var bU, aP, bV, t, bW, bX, bY, bZ, b0, b1, b2, aQ, b3, b4, b5, aR int32
	var aS, aj, b6, aT, b7, b8, b9, ca, cb, cc, cd, ce, cf, aU, cg, ch int32
	var ci, cj, ck, I, cl, cm, aV, cn, co, v, cp, cq, cr, aW, cs, ak int32
	var ct, aX, cu, cv, J, cw, cx, cy, aY, K, cz, L, cA, aZ, cB, a0 int32
	var cC, al, N, O, w, cD, am, P, a1, a2, an, a3, cE, ao, Q, R int32
	var cF, a4, cG, cH, cI, cJ, cK, S, cL, cM, cN, cO, ap, aq, x, a5 int32
	var cP, cQ, cR, cS, cT, cU, cV, a6, cW, cX, ar, as, cY, a7, cZ, c0 int32
	var a8, c1, c2, c3, c4, c5, c6, c7, T, c8, c9, da, a9, db, U, dc int32
	var dd, V, de, df, dg, ba, dh, y, W, at, di, dj, dk, dl, bb, X int32
	var dm, dn, do, dp, bc, Y, bd, z, A, dq, be, B, dr, ds, dt, Z int32
	var du, dv, p, dw, aa, ab, dx, bf, dy, dz, dA, dB, dC, ac, dD, dE int32
	var dF, dG, au, av, C, bg, dH, dI, dJ, dK, dL, dM, dN, bh, dO, dP int32
	var aw, ax, dQ, bi, dR, dS, bj, dT, dU, dV, dW, dX, dY, dZ, ad, d0 int32
	var d1, d2, bk, d3, ay, d4, ae, az, d5, d6, d7, aA, d8, af, d9, bl int32
	var ea, eb, ec, ed, ee, ag, ef, eg, eh, ei, aB, aC, D, bm, ej, ek int32
	var el, em, en, eo, ep, bn, eq, er, aD, aE, es, bo, et, eu, bp, ev int32
	var ew, ex, ey, ez, eA, eB, ah, eC, eD, eE, bq, eF, br, E, F, eG int32
	var g, h, i, j, k, l, eH, eI, eJ, eK, eL, eM, o, eN, eO, eP int32
	var eQ, G, eR, aF int64
	q = 0
	bs = m.G1
	if bs == 2 {
		goto g
	}
	c = l0
	G = l1
	ai = l2
	aG = q
	aH = q
	aI = q
	aJ = q
	r = q
h:
	bE = m.G1
	if bE == 2 {
		goto i
	}
	d = q
j:
	bL = m.G1
	if bL == 0 {
		goto k
	}
	H = aG
	e = aH
	s = aI
	f = aJ
l:
	bO = m.G1
	if bO == 0 {
		goto m
	}
	u = H
n:
	bP = m.G1
	aN = 0
	if base.B2i32(bP == aN)|base.B2i32(d == aN) != 0 {
		goto o
	}
p:
	ck = m.G1
	if ck == 0 {
		aV = u
		goto q
	}
	I = u
r:
	cl = m.G1
	if cl == 0 {
		goto s
	}
t:
	aV = I
q:
	cn = m.G1
	if cn == 0 {
		goto u
	}
	v = aV
v:
	cp = m.G1
	if cp == 0 {
		goto w
	}
x:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
	ak = v
z:
	ct = m.G1
	if ct == 0 {
		K = ak
		goto A
	}
	aX = ak
B:
	cu = m.G1
	if cu == 0 {
		goto C
	}
	J = aX
D:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(d == 2) != 0 {
		goto E
	}
	aY = J
F:
	K = aY
A:
	cz = m.G1
	if cz != 0 {
		goto G
	}
	L = base.B2i32(K != 100)
H:
	cA = m.G1
	if cA == 0 {
		goto I
	}
	al = K
	N = e
	O = L
	w = r
J:
	cD = m.G1
	if cD == 0 {
		goto K
	}
	ao = al
	Q = N
	R = O
L:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(d == 3) != 0 {
		goto M
	}
	U = Q
N:
	dc = m.G1
	if dc == 0 {
		goto O
	}
	V = ao
P:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(d == 4) != 0 {
		goto Q
	}
	ba = V
R:
	dh = m.G1
	if dh == 0 {
		goto S
	}
	y = ba
	W = U
	at = R
T:
	di = m.G1
	if di == 0 {
		goto U
	}
	Y = y
	bd = W
	z = at
	A = w
V:
	dq = m.G1
	if dq == 0 {
		goto W
	}
	B = bd
X:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(d == 5) != 0 {
		goto Y
	}
	Z = Y
Z:
	du = m.G1
	if du == 0 {
		goto aa
	}
	p = c
ab:
	dw = m.G1
	if dw == 0 {
		goto ac
	}
	aa = Z
	ab = B
ad:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(d == 6) != 0 {
		goto ae
	}
	ay = ab
af:
	d4 = m.G1
	if d4 == 0 {
		E = aa
		F = ay
		goto b
	}
	ae = aa
	az = ay
ag:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(d == 7) != 0 {
		goto ah
	}
	aA = az
ai:
	d8 = m.G1
	if d8 == 0 {
		goto aj
	}
	af = aA
ak:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(d == 8) != 0 {
		goto al
	}
	br = af
am:
	E = ae
	F = br
b:
	eG = m.G1
	if eG == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 36
	bw = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	by = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(n)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(n)+32))
	eQ = *(*int64)(unsafe.Add(a, uint32(n)+4))
	c = bx
	G = eQ
	ai = by
	aG = bz
	aH = bA
	aI = bB
	aJ = bC
	r = bD
	goto h
a:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = l
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = k
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 36
	m.StepsLeft = b
	return 0
i:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	d = bK
	goto j
k:
	bM = m.G0
	aK = bM - 48
	m.G0 = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+57)))
	H = aM
	e = aL
	s = base.B2i32(bN&144 == 0)
	f = aK
	goto l
m:
	if s != 0 {
		I = H
		goto r
	}
	u = H + 40
	goto n
o:
	aO = 0
	bQ = m.G1
	if bQ == 2 {
		goto ao
	}
	t = u
	aF = G
ap:
	bW = m.G1
	if bW == 2 {
		goto aq
	}
	aQ = aO
ar:
	b3 = m.G1
	b4 = m.G1
	if b4 != 0 {
		goto as
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	aR = base.B2i32(b5&144 == 0)
at:
	if aR != 0 {
		goto au
	}
	aS = 1
av:
	aj = 0
	b6 = m.G1
	if base.B2i32(b6 == aj)|base.B2i32(aQ == aj) != 0 {
		goto aw
	}
	aT = aj
ax:
	if aT != 0 {
		goto ay
	}
az:
	b8 = m.G1
	if b8 == 0 {
		goto aA
	}
c:
	cj = m.G1
	if cj == 1 {
		g = c
		h = u
		i = e
		j = s
		k = r
		l = 0
		goto a
	}
	goto p
ao:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 12
	bU = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(aP)))
	eR = *(*int64)(unsafe.Add(a, uint32(aP)+4))
	t = bV
	aF = eR
	goto ap
aB:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = t
	*(*int64)(unsafe.Add(a, uint32(aU)+4)) = aF
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 12
	goto c
aq:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aQ = b2
	goto ar
as:
	aR = aO
	goto at
au:
	aS = b3
	goto av
aw:
	aT = aS
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn2316(m, t)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto aB
	}
	goto az
aA:
	b9 = 4
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(b9)
	*(*int64)(unsafe.Add(a, uint32(t))) = aF
	goto c
s:
	cm = 4
	*(*uint16)(unsafe.Add(a, uint32(I)+56)) = uint16(cm)
	*(*int64)(unsafe.Add(a, uint32(I)+40)) = G
	goto t
u:
	co = *(*int32)(unsafe.Add(a, uint32(e)+32))
	v = base.B2i32(co < 5)
	goto v
w:
	if v != 0 {
		aX = v
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 4
	goto x
y:
	m.StepsLeft = b - 1
	cr = Fn2317(m, e)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cs = m.G1
	if cs == aW {
		g = c
		h = v
		i = e
		j = s
		k = r
		l = aW
		goto a
	}
	ak = cr
	goto z
C:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = cv
	goto D
E:
	m.StepsLeft = b - 1
	cx = Fn2299(m, J)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		g = c
		h = J
		i = e
		j = s
		k = r
		l = 2
		goto a
	}
	aY = cx
	goto F
G:
	L = s
	goto H
I:
	if L != 0 {
		Y = K
		bd = e
		z = L
		A = r
		goto V
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+96))
	a0 = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(a0)+54)))
	al = 25238951
	N = a0
	O = aZ
	w = base.B2i32(uint32(cC) <= uint32(aZ))
	goto J
K:
	if w == 0 {
		goto aC
	}
	an = al
	a3 = O
aD:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	ao = an
	Q = cE
	R = a3
	goto L
aC:
	am = N + O<<2 + 84
	P = *(*int32)(unsafe.Add(a, uint32(am)))
	if 11 < uint32(P) {
		y = P
		W = N
		at = am
		goto T
	}
	if P == 7 {
		goto aE
	}
	a1 = 25218560
aF:
	if P != 0 {
		goto aG
	}
	a2 = 25238951
aH:
	an = a2
	a3 = am
	goto aD
aE:
	a1 = 25241933
	goto aF
aG:
	a2 = a1
	goto aH
M:
	a4 = 0
	cG = m.G1
	if cG == 2 {
		goto aI
	}
	ap = Q
	aq = 25203266
	x = f
	a5 = a4
aJ:
	cP = m.G1
	if cP == 2 {
		goto aK
	}
	a6 = a4
aL:
	cW = m.G1
	if cW == 0 {
		goto aM
	}
	as = a5
aN:
	cY = m.G1
	a7 = 0
	if base.B2i32(cY == a7)|base.B2i32(a6 == a7) != 0 {
		goto aO
	}
	a8 = x
aP:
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
		g = c
		h = ao
		i = Q
		j = R
		k = w
		l = 3
		goto a
	}
	U = a9
	goto N
aI:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 16
	cK = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(S)))
	cM = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ap = cL
	aq = cM
	x = cN
	a5 = cO
	goto aJ
aR:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ap
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = as
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 16
	a9 = 0
	goto d
aK:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	a6 = cV
	goto aL
aM:
	cX = m.G0
	ar = cX - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = x
	as = ar
	goto aN
aO:
	m.StepsLeft = b - 1
	cZ = Fn2329(m, ap, aq, x)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto aR
	}
	a8 = cZ
	goto aP
aQ:
	m.G0 = as + 16
	a9 = a8
	goto d
O:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = dd
	goto P
Q:
	m.StepsLeft = b - 1
	df = Fn2305(m, V)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		g = c
		h = V
		i = U
		j = R
		k = w
		l = 4
		goto a
	}
	ba = df
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	E = 1
	F = U
	goto b
U:
	dj = int32(*(*int16)(unsafe.Add(a, uint32(W)+52)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj<<2+at)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dk
	if 128 <= uint32(y) {
		goto aS
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[26]))))
	bb = dl
aT:
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	X = *(*int32)(unsafe.Add(a, uint32(W)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	dm = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dn = 1
	*(*uint8)(unsafe.Add(a, uint32(dm)+11)) = uint8(dn)
	do = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	dp = do | 16
	*(*uint8)(unsafe.Add(a, uint32(X)+1)) = uint8(dp)
	bc = 0
	E = bc
	F = bc
	goto b
aS:
	bb = int32(uint32(y-12) >> 1)
	goto aT
W:
	be = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if be != 0 {
		B = be
		goto X
	}
	E = Y
	F = 0
	goto b
Y:
	m.StepsLeft = b - 1
	ds = Fn2305(m, B)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		g = c
		h = Y
		i = B
		j = z
		k = A
		l = 5
		goto a
	}
	Z = ds
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	dv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = dv
	goto ab
ac:
	if Z != 0 {
		ae = Z
		az = B
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = G
	aa = 1
	ab = f + 16
	goto ad
ae:
	bf = 0
	dy = m.G1
	if dy == 2 {
		goto aU
	}
	au = p
	av = 25283430
	C = ab
	bg = bf
aV:
	dH = m.G1
	if dH == 2 {
		goto aW
	}
	bh = bf
aX:
	dO = m.G1
	if dO == 0 {
		goto aY
	}
	ax = bg
aZ:
	dQ = m.G1
	bi = 0
	if base.B2i32(dQ == bi)|base.B2i32(bh == bi) != 0 {
		goto a0
	}
	bj = C
a1:
	dT = m.G1
	if dT == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d3 = m.G1
	if d3 == 1 {
		g = p
		h = aa
		i = ab
		j = z
		k = A
		l = 6
		goto a
	}
	ay = bk
	goto af
aU:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 16
	dC = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(ac)))
	dE = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	au = dD
	av = dE
	C = dF
	bg = dG
	goto aV
a3:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = 0
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = au
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ax
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 16
	bk = 0
	goto e
aW:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bh = dN
	goto aX
aY:
	dP = m.G0
	aw = dP - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = C
	ax = aw
	goto aZ
a0:
	m.StepsLeft = b - 1
	dR = Fn2329(m, au, av, C)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		goto a3
	}
	bj = dR
	goto a1
a2:
	m.G0 = ax + 16
	bk = bj
	goto e
ah:
	m.StepsLeft = b - 1
	d6 = Fn2322(m, p)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		g = p
		h = ae
		i = az
		j = z
		k = A
		l = 7
		goto a
	}
	aA = d6
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aA
	af = f + 32
	goto ak
al:
	bl = 0
	ea = m.G1
	if ea == 2 {
		goto a4
	}
	aB = p
	aC = 25208578
	D = af
	bm = bl
a5:
	ej = m.G1
	if ej == 2 {
		goto a6
	}
	bn = bl
a7:
	eq = m.G1
	if eq == 0 {
		goto a8
	}
	aE = bm
a9:
	es = m.G1
	bo = 0
	if base.B2i32(es == bo)|base.B2i32(bn == bo) != 0 {
		goto ba
	}
	bp = D
bb:
	ev = m.G1
	if ev == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eF = m.G1
	if eF == 1 {
		g = p
		h = ae
		i = af
		j = z
		k = A
		l = 8
		goto a
	}
	br = bq
	goto am
a4:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 16
	ee = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(ag)))
	eg = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	aB = ef
	aC = eg
	D = eh
	bm = ei
	goto a5
bd:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = 0
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aB
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aE
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 16
	bq = 0
	goto f
a6:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bn = ep
	goto a7
a8:
	er = m.G0
	aD = er - 16
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = D
	aE = aD
	goto a9
ba:
	m.StepsLeft = b - 1
	et = Fn2329(m, aB, aC, D)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		goto bd
	}
	bp = et
	goto bb
bc:
	m.G0 = aE + 16
	bq = bp
	goto f
an:
	*(*int32)(unsafe.Add(a, uint32(ai))) = F
	m.G0 = f + 48
	m.StepsLeft = b
	return E
}
func Fn2570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aG, aH, aI, aJ, aK, g, aL, aM, aN, aO, aP, aQ, aR, h, l int32
	var n, e, ac, ad, ae, aS, aT, aU, aV, aW, aX, aY, u, aZ, a0, af int32
	var A, ag, j, B, ah, C, D, E, ai, a1, a2, aj, v, F, ak, a3 int32
	var a4, al, am, an, ao, G, H, a5, ap, a6, o, p, c, d, a7, a8 int32
	var aq, ar, a9, ba, k, as, bb, bc, at, au, I, bd, be, q, bf, bg int32
	var av, w, J, K, r, bh, aw, bi, bj, ax, bk, bl, ay, L, N, az int32
	var bm, aA, bn, bo, bp, O, P, Q, aB, bq, x, R, br, aC, bs, bt int32
	var y, aD, S, s, bu, bv, bw, T, z, bx, by, U, bz, bA, bB, aE int32
	var aF, bC, f, bD, V, W, X, Y, Z, aa, ab, bE, bF, bG, bH, bI int32
	var bJ, i, bK, bL, bM int32
	t = 0
	aG = m.G1
	if aG == 2 {
		goto g
	}
	h = l0
	l = l1
	n = l2
	e = l3
	ac = t
	ad = t
	ae = t
h:
	aS = m.G1
	if aS == 2 {
		goto i
	}
	u = t
j:
	aZ = m.G1
	if aZ == 0 {
		goto k
	}
	o = l
	p = ac
	c = ad
	d = ae
l:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
	w = h
	J = o
	K = n
	r = p
n:
	bh = m.G1
	aw = 0
	if base.B2i32(bh == aw)|base.B2i32(u == aw) != 0 {
		goto o
	}
	ax = w
p:
	bk = m.G1
	if bk == 0 {
		goto q
	}
	ay = ax
	L = J
	N = K
	az = r
r:
	bm = m.G1
	if bm == 0 {
		goto s
	}
	x = ay
	R = az
t:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(u == 1) != 0 {
		goto u
	}
v:
	bt = m.G1
	if bt == 0 {
		goto w
	}
	y = x
	aD = L
	S = N
	s = R
x:
	bu = m.G1
	if bu == 0 {
		goto y
	}
	T = c
	z = d
z:
	bx = m.G1
	if bx == 0 {
		goto A
	}
	U = aD
B:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(u == 2) != 0 {
		goto C
	}
	aE = s
D:
	aF = aE
E:
	bC = m.G1
	if bC == 0 {
		goto F
	}
G:
	f = aF
a:
	bD = m.G1
	if bD == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 28
	aK = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = aL
	l = aR
	n = aM
	e = aN
	ac = aO
	ad = aP
	ae = aQ
	goto h
b:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ab
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aa
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 28
	m.StepsLeft = b
	return 0
i:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	u = aY
	goto j
k:
	if l == 0 {
		goto I
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if af <= 0 {
		f = 1
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ag = af - 1
	j = ag
	B = A + ag<<4
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if ah == 0 {
		goto c
	}
	C = ah
	D = l
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if E == ai {
		goto L
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[27]))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[27]))))
	if a1 != a2 {
		goto c
	}
M:
	aj = 1
	C = C + aj
	D = D + aj
	goto K
d:
	G = *(*int32)(unsafe.Add(a, uint32(ao+an<<4)+4))
	if G == 0 {
		goto N
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = a5
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ap)+64))
	o = n - 7
	p = a6
	c = H
	d = ap
	goto l
e:
	an = 0
	ao = am
	goto d
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	am = a0
	goto e
O:
	f = al
	goto a
c:
	if j != 0 {
		goto f
	}
	v = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[28]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l+v))))
	if F == ak {
		goto Q
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[27]))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[27]))))
	if a3 != a4 {
		goto f
	}
R:
	v = v + 1
	goto P
L:
	if E != 0 {
		goto M
	}
	if 0 <= j {
		an = j
		ao = A
		goto d
	}
	m.StepsLeft = b
	return 1
f:
	al = 1
	if 0 < j {
		j = j - al
		B = B - 16
		goto J
	}
	goto O
Q:
	if F == 0 {
		am = A
		goto e
	}
	goto R
N:
	m.StepsLeft = b
	return 1
m:
	switch o {
	case 0:
		goto S
	default:
		y = h
		aD = o
		S = n
		s = p
		goto x
	case 20:
		goto T
	case 21:
		goto U
	case 28:
		goto V
	case 31:
	case 35:
		ay = h
		L = o
		N = n
		az = p
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	at = bb - bc
	if as < at {
		goto W
	}
	au = as
X:
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	I = 0
	if 255 < uint32(k) {
		f = I
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(k)
	bd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	be = *(*int32)(unsafe.Add(a, uint32(c)+40))
	q = bd - be
	if k == q {
		f = I
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if bf&2 != 0 {
		f = I
		goto a
	}
	bg = base.B2i32(q < k)
	if q < k {
		goto Y
	}
	av = q
Z:
	w = c + 36
	J = q
	K = bg
	r = av
	goto n
V:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	m.StepsLeft = b
	return 0
U:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+232))
	if aq != 0 {
		goto aa
	}
	ar = d + 68
ab:
	a9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	m.StepsLeft = b
	return 0
T:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	m.StepsLeft = b
	return 0
S:
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	m.StepsLeft = b
	return 0
aa:
	ar = aq + 8
	goto ab
W:
	au = at
	goto X
Y:
	av = k
	goto Z
o:
	m.StepsLeft = b - 1
	bi = Fn2571(m, d, w, r)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		V = w
		W = J
		X = K
		Y = r
		Z = c
		aa = d
		ab = 0
		goto b
	}
	ax = bi
	goto p
q:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bl - r&65535
	m.StepsLeft = b
	return 0
s:
	aA = 0
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if bn != 0 {
		f = aA
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if bo != 0 {
		f = aA
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bp + 1
	O = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if O != 0 {
		goto ac
	}
	aB = O
ad:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+228))
	x = bq
	R = aB
	goto t
ac:
	P = O
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = 1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+48))
	if Q != 0 {
		P = Q
		goto ae
	}
	aB = Q
	goto ad
u:
	m.StepsLeft = b - 1
	Fn2572(m, x, 0)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bs = m.G1
	if bs == aC {
		V = x
		W = L
		X = N
		Y = R
		Z = c
		aa = d
		ab = aC
		goto b
	}
	goto v
w:
	m.StepsLeft = b
	return 0
y:
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	bw = *(*int32)(unsafe.Add(a, uint32(y)+480))
	T = bw
	z = bv
	goto z
A:
	if z == 0 {
		aF = 12
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(z)+40))
	U = by
	goto B
C:
	m.StepsLeft = b - 1
	bA = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, s, S, e)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		V = y
		W = U
		X = S
		Y = s
		Z = T
		aa = z
		ab = 2
		goto b
	}
	aE = bA
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(y)+480)) = T
	goto G
H:
	m.StepsLeft = b
	return f
}
func Fn2738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, aC, aD, aE, aF, aG, g, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var j, o, w, x, S, T, U, V, W, aQ, aR, aS, aT, aU, aV, aW int32
	var l, aX, X, aY, Y, Z, aa, ab, ac, y, C, e, N, D, ad, aZ int32
	var ae, a0, af, a1, a2, ag, ah, ai, aj, ak, E, a3, al, O, F, a4 int32
	var a5, G, a6, am, a7, b, d, h, a8, a9, ba, bb, bc, bd, be, bf int32
	var an, bg, bh, bi, bj, bk, H, bl, bm, I, bn, bo, bp, P, bq, br int32
	var bs, bt, bu, ao, ap, aq, bv, bw, J, bx, by, p, q, n, bz, ar int32
	var z, A, bA, as, bB, bC, bD, Q, bE, R, bF, bG, bH, at, B, bI int32
	var au, bJ, av, f, aw, bK, ax, bL, K, r, s, t, u, bM, bN, bO int32
	var bP, bQ, bR, i, bS, bT, bU int32
	var bV, ay, az, aA, v, L, aB int64
	_, _ = br, bt
	k = 0
	aC = m.G1
	if aC == 2 {
		goto d
	}
	j = l0
	o = l1
	w = l2
	x = l3
	S = k
	T = k
	U = k
	V = k
	ay = 0
	W = k
e:
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	l = k
g:
	aX = m.G1
	if aX != 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if 0 < o {
		goto i
	}
	Y = X
j:
	Z = w<<3 + 96
	az = base.I64_extend_i32_u(Z)
	if x != 0 {
		goto k
	}
	aA = az + 200
l:
	aa = o << 2
	ab = *(*int32)(unsafe.Add(a, uint32(j)+96))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+ab)))
	y = aa
	C = ab
	e = Y
	N = Z
	v = aA
	D = ac
	ad = base.B2i32(ac == 0)
m:
	aZ = m.G1
	ae = 0
	if ad&base.B2i32(aZ == ae) == ae {
		goto n
	}
	ak = y
	E = C
o:
	a3 = m.G1
	if a3 == 0 {
		goto p
	}
	O = ak
	F = D
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	G = O
s:
	a6 = m.G1
	if a6 == 0 {
		goto t
	}
	b = G
	d = E
	h = F
u:
	a8 = m.G1
	if a8 == 0 {
		goto v
	}
w:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
y:
	bh = m.G1
	if bh == 0 {
		p = b
		q = d
		n = h
		goto b
	}
c:
	bi = m.G1
	if bi == 0 {
		goto z
	}
	H = d
A:
	bl = m.G1
	if bl == 0 {
		goto B
	}
	I = H
C:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(l == 2) != 0 {
		goto D
	}
	P = I
E:
	bq = m.G1
	if bq == 0 {
		goto F
	}
	ap = P
G:
	aq = ap
H:
	bv = m.G1
	if bv == 0 {
		goto I
	}
	J = aq
J:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(l == 3) != 0 {
		goto K
	}
L:
	p = b
	q = J
	n = h
b:
	bz = m.G1
	if bz == 0 {
		goto M
	}
	z = p
	A = q
N:
	bA = m.G1
	if A != 0 {
		goto O
	}
	as = 1
P:
	if as != 0 {
		goto Q
	}
	R = z
R:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(l == 5) != 0 {
		goto S
	}
	at = R
T:
	B = at
U:
	bI = m.G1
	if bI == 0 {
		goto V
	}
	av = A
W:
	f = B
	aw = av
X:
	bK = m.G1
	if bK == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 44
	aG = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bV = *(*int64)(unsafe.Add(a, uint32(g)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+40))
	j = aH
	o = aI
	w = aJ
	x = aK
	S = aL
	T = aM
	U = aN
	V = aP
	ay = bV
	W = aO
	goto e
a:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = u
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = N
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 44
	m.StepsLeft = c
	return 0
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	l = aW
	goto g
h:
	y = S
	C = T
	e = U
	N = V
	v = ay
	D = W
	ad = k
	goto m
i:
	aY = *(*int32)(unsafe.Add(a, uint32(j)+20))
	Y = X + (aY-o)*40
	goto j
k:
	aA = az
	goto l
n:
	a0 = m.G1
	af = 0
	if base.B2i32(a0 == af)|base.B2i32(l == af) != 0 {
		goto Z
	}
aa:
	a2 = m.G1
	if a2 == 0 {
		goto ab
	}
	ai = y
	aj = C
ac:
	ak = ai
	E = aj
	goto o
Z:
	m.StepsLeft = c - 1
	Fn2705(m, j, D)
	a = m.M
	c = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		r = y
		s = C
		t = D
		u = 0
		goto a
	}
	goto aa
ab:
	ag = *(*int32)(unsafe.Add(a, uint32(j)+96))
	ah = ag + y
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = ah
	aj = ag
	goto ac
p:
	al = *(*int32)(unsafe.Add(a, uint32(e)+24))
	O = al
	F = base.B2i32(base.I64_extend_i32_s(al) < v)
	goto q
r:
	if F != 0 {
		G = base.B2i32(O <= 0)
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	f = a5
	aw = E
	goto X
t:
	if G != 0 {
		p = G
		q = E
		n = F
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b = a7
	d = am
	h = base.B2i32(am == 0)
	goto u
v:
	if h != 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(a9) <= uint32(b) {
		goto ad
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(ba) <= uint32(b) {
		goto ae
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(b) < uint32(bc)) {
		bd = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(b))) = bd
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = b
		p = b
		q = d
		n = h
		goto b
	}
ad:
	be = *(*int32)(unsafe.Add(a, uint32(d)+552))
	if be == 0 {
		goto c
	}
	goto w
ae:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = b
	p = b
	q = d
	n = h
	goto b
x:
	m.StepsLeft = c - 1
	Fn2242(m, d, b)
	a = m.M
	c = m.StepsLeft
	an = 1
	bg = m.G1
	if bg == an {
		r = b
		s = d
		t = h
		u = an
		goto a
	}
	goto y
z:
	bj = base.B2i32(b == 0)
	if b == 0 {
		p = b
		q = bj
		n = h
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, _consts[21]))
	H = base.B2i32(bk == 0)
	goto A
B:
	if H != 0 {
		aq = H
		goto H
	}
	bm = *(*int32)(unsafe.Add(a, _consts[22]))
	I = bm
	goto C
D:
	m.StepsLeft = c - 1
	bo = m.T0[I].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		r = b
		s = I
		t = h
		u = 2
		goto a
	}
	P = bo
	goto E
F:
	br = 28480488
	bs = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = bs - P
	bt = 28480524
	bu = *(*int32)(unsafe.Add(a, _consts[24]))
	ao = bu - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = ao
	ap = ao
	goto G
I:
	bw = *(*int32)(unsafe.Add(a, _consts[25]))
	J = bw
	goto J
K:
	m.StepsLeft = c - 1
	m.T0[J].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == 1 {
		r = b
		s = J
		t = h
		u = 3
		goto a
	}
	goto L
M:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+20))
	z = ar
	A = base.B2i32(ar == 0)
	goto N
O:
	as = bA
	goto P
Q:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(l == 4) != 0 {
		goto af
	}
	Q = z
ag:
	bE = m.G1
	if bE == 0 {
		B = Q
		goto U
	}
	R = Q
	goto R
af:
	m.StepsLeft = c - 1
	bC = Fn2267(m, z, v)
	a = m.M
	c = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		r = z
		s = A
		t = n
		u = 4
		goto a
	}
	Q = bC
	goto ag
S:
	m.StepsLeft = c - 1
	bG = Fn2251(m, v)
	a = m.M
	c = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		r = R
		s = A
		t = n
		u = 5
		goto a
	}
	at = bG
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = B
	if B != 0 {
		*(*uint32)(unsafe.Add(a, uint32(e)+24)) = uint32(v)
		bJ = *(*int32)(unsafe.Add(a, uint32(j)+96))
		av = bJ
		goto W
	}
	au = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = au
	m.StepsLeft = c
	return au
Y:
	ax = 2
	*(*int32)(unsafe.Add(a, uint32(aw+o<<(uint(ax)%32)))) = f
	L = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = L
	*(*uint16)(unsafe.Add(a, uint32(f)+52)) = uint16(w)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = f + w<<(uint(ax)%32) + 84
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(x)
	if x == 0 {
		goto ah
	}
ai:
	m.StepsLeft = c
	return f
ah:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = N + bL
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 0
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(K))) = aB
	goto ai
}
func Fn2916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, aU, aV, aW, aX, aY, e, aZ, a0, a1, a2, a3, a4, a5, a6, b int32
	var s, v, q, h, Z, A, w, a7, a8, a9, ba, bb, bc, bd, N, be int32
	var O, bf, B, bg, C, r, t, x, D, bh, bi, aa, bj, ab, bk, y int32
	var f, E, bl, bm, F, ac, P, ad, Q, ae, af, ag, ah, ai, aj, R int32
	var S, ak, al, k, l, n, T, am, an, ao, bn, ap, aq, bo, u, G int32
	var U, ar, bp, as, at, bq, o, H, br, au, bs, av, bt, bu, V, bv int32
	var d, bw, aw, bx, by, ax, ay, bz, az, I, W, bA, bB, aA, bC, aB int32
	var J, X, bD, bE, z, K, bF, bG, bH, bI, aC, aD, Y, aE, bJ, aF int32
	var aG, aH, bK, bL, bM, bN, aI, aJ, aK, bO, bP, bQ, bR, bS, bT, g int32
	var bU, bV, bW int32
	var aL, bX, bY, aM, aN, aO, aP, p, aQ, L, aR, aS, i, aT int64
	j = 0
	aL = 0
	aU = m.G1
	if aU == 2 {
		goto h
	}
	b = l0
	s = l1
	v = l2
	q = l3
	h = l4
	Z = j
	A = j
	aM = aL
	w = j
	aN = aL
i:
	a7 = m.G1
	if a7 == 2 {
		goto j
	}
	N = j
k:
	be = m.G1
	if be == 0 {
		goto l
	}
	O = Z
	aP = aM
	p = aN
m:
	bf = m.G1
	if bf == 0 {
		goto n
	}
	T = O
	am = A
	an = w
	ao = j
o:
	bn = m.G1
	if bn == 0 {
		goto p
	}
	u = T
	G = am
	L = aP
	U = an
	ar = ao
q:
	bp = m.G1
	if bp == 0 {
		goto r
	}
	o = G
	i = L
	H = U
s:
	br = m.G1
	if u != 0 {
		goto t
	}
	au = 1
u:
	if au != 0 {
		goto v
	}
	d = u
w:
	bw = m.G1
	if bw == 0 {
		goto x
	}
	W = H
y:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(N == 1) != 0 {
		goto z
	}
	aB = d
A:
	J = aB
	X = W
B:
	bD = m.G1
	if bD == 0 {
		goto C
	}
	z = J
	K = X
c:
	bF = m.G1
	if bF == 0 {
		goto D
	}
	aC = z
	aD = K
E:
	Y = aC
	aE = aD
F:
	bJ = m.G1
	if bJ == 0 {
		goto G
	}
f:
	bM = m.G1
	if bM == 0 {
		goto H
	}
a:
	m.StepsLeft = c
	return
h:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 48
	aY = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bX = *(*int64)(unsafe.Add(a, uint32(e)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bY = *(*int64)(unsafe.Add(a, uint32(e)+40))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = aZ
	s = a6
	v = a0
	q = a1
	h = a2
	Z = a3
	A = a4
	aM = bX
	w = a5
	aN = bY
	goto i
g:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = aK
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = aJ
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = p
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 48
	m.StepsLeft = c
	return
j:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	N = bd
	goto k
l:
	aO = base.I64_extend_i32_u(h)
	O = base.B2i32(q == 0)
	aP = aO
	p = aO - base.I64_extend_i32_u(v)
	goto m
n:
	if O != 0 {
		k = A
		l = w
		n = j
		goto b
	}
	if uint64(p) < 18446744073709551608 {
		k = A
		l = w
		n = j
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bg = base.B2i32(uint32(B&15) < 3)
	if uint32(B&15) < 3 {
		k = bg
		l = w
		n = j
		goto b
	}
	C = base.I32_wrap_i64(p)
	r = 0 - C
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	x = int32(uint32(B)>>4) - 12
	switch x {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		k = r
		l = t
		n = x
		goto b
	default:
	}
	D = 1
	bh = base.B2i32(D<<(uint(r)%32)&278 == 0)
	if D<<(uint(r)%32)&278 == 0 {
		k = bh
		l = t
		n = D
		goto b
	}
	y = D
	f = 1 - C
d:
	E = s + t
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))))
	bm = bl | B&15
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(bm)
	F = h - y
	if F != 0 {
		goto L
	}
M:
	if f&3 != 1 {
		goto N
	}
	ai = f
	aj = F
O:
	if uint32(f-2) < 3 {
		goto a
	}
	R = ai
	S = aj
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ak = 16711935
	*(*int32)(unsafe.Add(a, uint32(R+(E-4)))) = base.I32_rotr(S, int32(24))&ak | base.I32_rotr(S&ak, int32(8))
	al = R - 4
	if al != 1 {
		R = al
		S = 0
		goto P
	}
	goto a
b:
	T = base.B2i32(v == h)
	am = k
	an = l
	ao = n
	goto o
K:
	bk = base.B2i32(p != -4)
	if p != -4 {
		k = bk
		l = t
		n = x
		goto b
	}
	y = 5
	f = 9
	goto d
J:
	bj = base.B2i32(r&11 != 2)
	if r&11 != 2 {
		k = bj
		l = t
		n = x
		goto b
	}
	ab = 3
	y = ab
	f = ab - C
	goto d
I:
	bi = base.B2i32(int32(1)<<(uint(r)%32)&138 == 0)
	if int32(1)<<(uint(r)%32)&138 == 0 {
		k = bi
		l = t
		n = x
		goto b
	}
	aa = 2
	y = aa
	f = aa - C
	goto d
L:
	base.MemoryCopy(m, f+E, q+y, F)
	goto M
N:
	ac = 1
	P = f
	ad = (f - ac) & 3
	Q = F
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint8)(unsafe.Add(a, uint32(P+(E-ac)))) = uint8(Q)
	ae = int32(uint32(Q) >> 8)
	af = 1
	ag = P - af
	ah = ad - af
	if ah != 0 {
		P = ag
		ad = ah
		Q = ae
		goto Q
	}
	ai = ag
	aj = ae
	goto O
p:
	if T != 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aQ = p + base.I64_extend_i32_u(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(b)))
	u = bo
	G = aq
	L = aQ
	U = ap
	ar = base.B2i32(aQ <= base.I64_extend_i32_u(aq))
	goto q
r:
	if ar != 0 {
		Y = u
		aE = U
		goto F
	}
	as = G << 1
	if G != 0 {
		goto R
	}
	at = 100
S:
	aR = base.I64_extend_i32_u(at)
	if uint64(aR) < uint64(L) {
		goto T
	}
	aS = aR
U:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = bq
	i = aS
	H = as
	goto s
R:
	at = as
	goto S
T:
	aS = L + 100
	goto U
t:
	au = br
	goto u
v:
	bs = m.G1
	av = 0
	if base.B2i32(bs == av)|base.B2i32(N == av) != 0 {
		goto V
	}
	V = u
W:
	bv = m.G1
	if bv == 0 {
		J = V
		X = H
		goto B
	}
	d = V
	goto w
V:
	m.StepsLeft = c - 1
	bt = Fn2267(m, o, i)
	a = m.M
	c = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		aI = u
		aJ = H
		aK = 0
		goto g
	}
	V = bt
	goto W
x:
	aw = *(*int32)(unsafe.Add(a, uint32(o)+380))
	bx = base.B2i32(uint32(aw) <= uint32(d))
	if uint32(aw) <= uint32(d) {
		I = bx
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(o)+372))
	if uint32(by) <= uint32(d) {
		goto X
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)+376))
	bz = base.B2i32(uint32(d) < uint32(ay))
	if uint32(d) < uint32(ay) {
		I = bz
		goto e
	}
	aT = int64(*(*uint16)(unsafe.Add(a, uint32(o)+334)))
	az = base.B2i32(uint64(i) <= uint64(aT))
	if uint64(i) <= uint64(aT) {
		z = d
		K = az
		goto c
	}
	I = az
e:
	W = I
	goto y
X:
	ax = base.B2i32(129 <= uint64(i))
	if 129 <= uint64(i) {
		I = ax
		goto e
	}
	z = d
	K = ax
	goto c
z:
	m.StepsLeft = c - 1
	bB = Fn2268(m, o, d, i)
	a = m.M
	c = m.StepsLeft
	aA = 1
	bC = m.G1
	if bC == aA {
		aI = d
		aJ = W
		aK = aA
		goto g
	}
	aB = bB
	goto A
C:
	if J != 0 {
		z = J
		K = X
		goto c
	}
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(bE)
	goto a
D:
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(i)
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	aC = bI
	aD = bH
	goto E
G:
	aF = s + v
	aG = aE - aF
	if aG != 0 {
		goto Y
	}
Z:
	aH = base.I32_wrap_i64(p)
	bK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH + bK
	bL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bL + aH
	goto f
Y:
	base.MemoryCopy(m, s+Y+h, aF+Y, aG)
	goto Z
H:
	if q == 0 {
		goto a
	}
	if h == 0 {
		goto a
	}
	if h == 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, s+bN, q, h)
	goto a
}
func Fn2942(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aB, aC, aD, aE, aF, q, aG, aH, aI, aJ, aK, c, o, aa, ab int32
	var J, aL, aM, aN, aO, aP, aQ, aR, g, aS, aT, ac, K, x, aU, y int32
	var ad, L, ae, af, N, aV, ag, r, p, d, aW, ah, aX, ai, aY, aZ int32
	var O, a0, aj, a1, a2, z, a3, a4, A, a5, a6, ak, a7, s, a8, a9 int32
	var ba, B, bb, bc, bd, h, be, bf, C, bg, bh, bi, P, bj, bk, bl int32
	var Q, bm, bn, bo, t, bp, al, R, bq, br, D, bs, bt, bu, am, E int32
	var S, bv, e, u, bw, bx, by, bz, F, bA, an, G, bB, ao, T, bC int32
	var ap, aq, ar, as, f, at, U, bD, au, V, W, bE, bF, H, bG, bH int32
	var bI, bJ, av, X, bK, Y, bL, aw, I, bM, i, j, k, l, n, bN int32
	var bO, bP, bQ, bR, bS, v, bT, bU, bV int32
	var ax, ay, az, aA, Z, bW int64
	_, _ = bk, bn
	w = 0
	aB = m.G1
	if aB == 2 {
		goto f
	}
	c = l0
	o = l1
	aa = w
	ab = w
	J = w
g:
	aL = m.G1
	if aL == 2 {
		goto h
	}
	g = w
i:
	aS = m.G1
	if aS == 0 {
		goto j
	}
	K = aa
	x = ab
k:
	aU = m.G1
	if aU == 0 {
		goto l
	}
	r = K
	p = x
	d = J
m:
	aW = m.G1
	if r != 0 {
		goto n
	}
	ah = 1
o:
	if ah != 0 {
		goto p
	}
	aj = r
q:
	a1 = m.G1
	if a1 == 0 {
		goto r
	}
	z = aj
s:
	a3 = m.G1
	if a3 == 0 {
		goto t
	}
	A = z
u:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	s = A
w:
	a8 = m.G1
	if a8 == 0 {
		goto x
	}
	B = p
y:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	h = s
A:
	be = m.G1
	if be == 0 {
		goto B
	}
	C = B
C:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	P = C
E:
	bj = m.G1
	if bj == 0 {
		goto F
	}
	al = h
	R = P
G:
	bq = m.G1
	if bq == 0 {
		goto H
	}
	D = al
I:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
	am = D
K:
	E = am
	S = R
L:
	bv = m.G1
	if bv == 0 {
		goto M
	}
	e = E
	u = S
b:
	bw = m.G1
	if bw == 0 {
		goto N
	}
O:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(g == 5) != 0 {
		goto P
	}
Q:
	bz = m.G1
	if bz == 0 {
		goto R
	}
	ap = c
	aq = e
	ar = d
S:
	as = ap
	f = aq
	at = u
	U = ar
T:
	bD = m.G1
	if bD == 0 {
		goto U
	}
	V = as
	W = at
V:
	bE = m.G1
	if bE == 0 {
		goto W
	}
	H = V
X:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(g == 6) != 0 {
		goto Y
	}
Z:
	bI = m.G1
	if bI == 0 {
		goto aa
	}
	av = H
ab:
	X = av
ac:
	bK = m.G1
	if bK == 0 {
		goto ad
	}
	aw = U
ae:
	I = aw
c:
	bM = m.G1
	if bM == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 20
	aF = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = aG
	o = aK
	aa = aH
	ab = aI
	J = aJ
	goto g
a:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = n
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = l
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 20
	m.StepsLeft = b
	return 0
h:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	g = aR
	goto i
j:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(aT)+232))
	K = ac
	x = base.B2i32(ac == 0)
	goto k
l:
	if x != 0 {
		N = x
		goto e
	}
	y = K
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(y)+4))
	L = base.B2i32(ad == -429938)
	if ad == -429938 {
		goto ah
	}
	ae = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if ae != 0 {
		y = ae
		goto ag
	}
	N = L
e:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	r = base.B2i32(ag == 0)
	p = N
	d = ag
	goto m
ah:
	af = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if af != 0 {
		as = c
		f = af
		at = L
		U = J
		goto T
	}
	N = L
	goto e
n:
	ah = aW
	goto o
p:
	aX = m.G1
	ai = 0
	if base.B2i32(aX == ai)|base.B2i32(g == ai) != 0 {
		goto ai
	}
	O = r
aj:
	a0 = m.G1
	if a0 == 0 {
		E = O
		S = p
		goto L
	}
	aj = O
	goto q
ai:
	m.StepsLeft = b - 1
	aY = Fn2267(m, d, 24)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		i = c
		j = r
		k = p
		l = d
		n = 0
		goto a
	}
	O = aY
	goto aj
r:
	a2 = *(*int32)(unsafe.Add(a, _consts[21]))
	z = base.B2i32(a2 == 0)
	goto s
t:
	if z != 0 {
		al = z
		R = p
		goto G
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[30]))
	A = a4
	goto u
v:
	m.StepsLeft = b - 1
	a6 = m.T0[A].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	ak = 1
	a7 = m.G1
	if a7 == ak {
		i = c
		j = A
		k = p
		l = d
		n = ak
		goto a
	}
	s = a6
	goto w
x:
	a9 = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(a9) <= 23 {
		goto ak
	}
al:
	ax = *(*int64)(unsafe.Add(a, _consts[32]))
	if ax <= 0 {
		goto d
	}
	ay = base.I64_extend_i32_s(s)
	az = int64(*(*uint32)(unsafe.Add(a, _consts[23])))
	if ax-ay <= az {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 0
d:
	ba = *(*int32)(unsafe.Add(a, _consts[34]))
	B = ba
	goto y
ak:
	*(*int32)(unsafe.Add(a, _consts[31])) = 24
	goto al
am:
	*(*int32)(unsafe.Add(a, _consts[33])) = 1
	aA = *(*int64)(unsafe.Add(a, _consts[35]))
	if aA == 0 {
		goto d
	}
	if az < aA-ay {
		goto d
	}
	m.StepsLeft = b
	return 7
z:
	m.StepsLeft = b - 1
	bc = m.T0[B].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		i = c
		j = s
		k = B
		l = d
		n = 2
		goto a
	}
	h = bc
	goto A
B:
	if h != 0 {
		bf = *(*int32)(unsafe.Add(a, _consts[22]))
		C = bf
		goto C
	}
	m.StepsLeft = b
	return 7
D:
	m.StepsLeft = b - 1
	bh = m.T0[C].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		i = c
		j = h
		k = C
		l = d
		n = 3
		goto a
	}
	P = bh
	goto E
F:
	bk = 28480488
	bl = *(*int32)(unsafe.Add(a, _consts[23]))
	Q = bl + P
	*(*int32)(unsafe.Add(a, _consts[23])) = Q
	bm = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(bm) < uint32(Q) {
		goto an
	}
ao:
	bn = 28480524
	bo = *(*int32)(unsafe.Add(a, _consts[24]))
	t = bo + 1
	*(*int32)(unsafe.Add(a, _consts[24])) = t
	bp = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(t) <= uint32(bp) {
		e = h
		u = t
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = t
	e = h
	u = t
	goto b
an:
	*(*int32)(unsafe.Add(a, _consts[36])) = Q
	goto ao
H:
	br = *(*int32)(unsafe.Add(a, _consts[34]))
	D = br
	goto I
J:
	m.StepsLeft = b - 1
	bt = m.T0[D].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		i = c
		j = D
		k = R
		l = d
		n = 4
		goto a
	}
	am = bt
	goto K
M:
	if E != 0 {
		e = E
		u = S
		goto b
	}
	m.StepsLeft = b
	return 7
N:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = Z
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	goto O
P:
	m.StepsLeft = b - 1
	Fn2426(m, c, -429938, e, 1457)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		i = c
		j = e
		k = u
		l = d
		n = 5
		goto a
	}
	goto Q
R:
	F = 7
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(bA)+232))
	if an == 0 {
		I = F
		goto c
	}
	G = an
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if bB == -429938 {
		goto aq
	}
	ao = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if ao != 0 {
		G = ao
		goto ap
	}
	I = F
	goto c
aq:
	T = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bC = base.B2i32(T == 0)
	if T == 0 {
		I = F
		goto c
	}
	ap = bC
	aq = T
	ar = F
	goto S
U:
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	V = au
	W = base.B2i32(au < 4)
	goto V
W:
	if W != 0 {
		X = V
		goto ac
	}
	bF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = bF
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2944(m, H)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		i = H
		j = f
		k = W
		l = U
		n = 6
		goto a
	}
	goto Z
aa:
	bW = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bW
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bJ
	av = 3
	goto ab
ad:
	Y = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+38)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = X + Y
	bL = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = bL + Y
	*(*int32)(unsafe.Add(a, uint32(f+X<<2+8))) = o
	aw = 0
	goto ae
af:
	m.StepsLeft = b
	return I
}
func Fn2945(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aF, aG, aH, aI, aJ, k, aK, aL, aM, aN, aO, c, U, V, W int32
	var X, aP, aQ, aR, aS, aT, aU, aV, f, l, Y, Z, aa, aW, aX, ab int32
	var q, r, s, e, aY, ac, N, aZ, ad, a0, a1, ae, t, u, a2, af int32
	var a3, ag, a4, a5, ah, v, w, a6, ai, a7, a8, a9, aj, x, y, ba int32
	var ak, bb, bc, bd, al, d, z, be, A, bf, bg, bh, am, bi, an, ao int32
	var ap, B, bj, bk, bl, O, bm, bn, C, bo, bp, D, bq, br, bs, P int32
	var bt, bu, bv, bw, bx, aq, ar, as, by, bz, E, bA, bB, Q, bC, at int32
	var au, F, j, bD, bE, bF, av, bG, aw, ax, ay, G, bH, bI, bJ, R int32
	var n, bK, bL, H, bM, bN, I, bO, bP, bQ, S, bR, bS, az, bT, bU int32
	var aA, aB, aC, aD, T, bV, bW, J, bX, bY, K, L, bZ, aE, g, h int32
	var i, b0, b1, b2, b3, b4, b5, o, b6, b7, b8 int32
	_, _, _, _ = bu, bw, bS, bT
	p = 0
	aF = m.G1
	if aF == 2 {
		goto f
	}
	c = l0
	U = l1
	V = p
	W = p
	X = p
g:
	aP = m.G1
	if aP == 2 {
		goto h
	}
	f = p
i:
	l = U
	Y = V
	Z = W
	aa = X
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = m.G1
	if aW == 0 {
		goto k
	}
	q = l
	r = Y
	s = Z
	e = aa
l:
	aY = m.G1
	if s != 0 {
		goto m
	}
	ac = 1
n:
	N = 0
	aZ = m.G1
	if base.B2i32(aZ == N)|base.B2i32(f == N) != 0 {
		goto o
	}
	ad = N
p:
	if ad != 0 {
		goto q
	}
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
	t = r
	u = s
t:
	a2 = m.G1
	if u != 0 {
		goto u
	}
	af = 1
v:
	if af != 0 {
		goto w
	}
x:
	a5 = m.G1
	if a5 == 0 {
		goto y
	}
	v = t
	w = u
z:
	a6 = m.G1
	if w != 0 {
		goto A
	}
	ai = 1
B:
	if ai != 0 {
		goto C
	}
D:
	a9 = m.G1
	if a9 == 0 {
		goto E
	}
	x = v
	y = w
F:
	ba = m.G1
	if y != 0 {
		goto G
	}
	ak = 1
H:
	if ak != 0 {
		goto I
	}
J:
	bd = m.G1
	if bd == 0 {
		goto K
	}
	d = x
	z = y
L:
	be = m.G1
	if be == 0 {
		goto M
	}
	A = z
N:
	bf = m.G1
	if bf == 0 {
		goto O
	}
	B = A
P:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
R:
	bl = m.G1
	if bl == 0 {
		F = d
		j = B
		goto b
	}
	O = B
d:
	bm = m.G1
	if bm == 0 {
		goto S
	}
	C = O
T:
	bo = m.G1
	if bo == 0 {
		goto U
	}
	D = C
V:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(f == 5) != 0 {
		goto W
	}
	P = D
X:
	bt = m.G1
	if bt == 0 {
		goto Y
	}
	ar = P
Z:
	as = ar
aa:
	by = m.G1
	if by == 0 {
		goto ab
	}
	E = as
ac:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 6) != 0 {
		goto ad
	}
ae:
	Q = E
af:
	bC = m.G1
	if bC == 0 {
		goto ag
	}
	au = d
ah:
	F = au
	j = Q
b:
	bD = m.G1
	if bD == 0 {
		goto ai
	}
	G = F
aj:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
al:
	bJ = m.G1
	if bJ == 0 {
		K = G
		L = j
		goto c
	}
	R = G
	n = j
e:
	bK = m.G1
	if bK == 0 {
		goto am
	}
	H = R
an:
	bM = m.G1
	if bM == 0 {
		goto ao
	}
	I = H
ap:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 8) != 0 {
		goto aq
	}
	S = I
ar:
	bR = m.G1
	if bR == 0 {
		goto as
	}
	aB = S
	aC = n
at:
	aD = aB
	T = aC
au:
	bV = m.G1
	if bV == 0 {
		goto av
	}
	J = aD
aw:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 9) != 0 {
		goto ax
	}
ay:
	K = J
	L = T
c:
	bZ = m.G1
	if q != 0 {
		goto az
	}
	aE = 1
aA:
	if aE == 0 {
		l = q
		Y = K
		Z = L
		aa = e
		goto j
	}
	m.StepsLeft = b
	return
f:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 20
	aJ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aK
	U = aO
	V = aL
	W = aM
	X = aN
	goto g
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = i
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = e
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 20
	m.StepsLeft = b
	return
h:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	f = aV
	goto i
k:
	aX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	q = aX
	r = ab
	s = base.B2i32(ab == 0)
	e = l
	goto l
m:
	ac = aY
	goto n
o:
	ad = ac
	goto p
q:
	m.StepsLeft = b - 1
	Fn2488(m, c, r)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		g = r
		h = s
		i = 0
		goto a
	}
	goto r
s:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = ae
	u = base.B2i32(ae == 0)
	goto t
u:
	af = a2
	goto v
w:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(f == 1) != 0 {
		goto aB
	}
aC:
	goto x
aB:
	m.StepsLeft = b - 1
	Fn2243(m, c, t)
	a = m.M
	b = m.StepsLeft
	ag = 1
	a4 = m.G1
	if a4 == ag {
		g = t
		h = u
		i = ag
		goto a
	}
	goto aC
y:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = ah
	w = base.B2i32(ah == 0)
	goto z
A:
	ai = a6
	goto B
C:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(f == 2) != 0 {
		goto aD
	}
aE:
	goto D
aD:
	m.StepsLeft = b - 1
	Fn2488(m, c, v)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		g = v
		h = w
		i = 2
		goto a
	}
	goto aE
E:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = aj
	y = base.B2i32(aj == 0)
	goto F
G:
	ak = ba
	goto H
I:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(f == 3) != 0 {
		goto aF
	}
aG:
	goto J
aF:
	m.StepsLeft = b - 1
	Fn2243(m, c, x)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		g = x
		h = y
		i = 3
		goto a
	}
	goto aG
K:
	al = *(*int32)(unsafe.Add(a, uint32(e)+24))
	d = al
	z = base.B2i32(al == 0)
	goto L
M:
	if z != 0 {
		Q = z
		goto af
	}
	A = base.B2i32(c == 0)
	goto N
O:
	if A != 0 {
		O = A
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(bg) <= uint32(d) {
		goto aH
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(bh) <= uint32(d) {
		goto aI
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(d) < uint32(bi)) {
		an = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = an
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		F = d
		j = an
		goto b
	}
aH:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+552))
	ap = base.B2i32(ao == 0)
	if ao == 0 {
		O = ap
		goto d
	}
	B = ap
	goto P
aI:
	am = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	F = d
	j = am
	goto b
Q:
	m.StepsLeft = b - 1
	Fn2242(m, c, d)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		g = d
		h = B
		i = 4
		goto a
	}
	goto R
S:
	bn = *(*int32)(unsafe.Add(a, _consts[21]))
	C = base.B2i32(bn == 0)
	goto T
U:
	if C != 0 {
		as = C
		goto aa
	}
	bp = *(*int32)(unsafe.Add(a, _consts[22]))
	D = bp
	goto V
W:
	m.StepsLeft = b - 1
	br = m.T0[D].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		g = d
		h = D
		i = 5
		goto a
	}
	P = br
	goto X
Y:
	bu = 28480488
	bv = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = bv - P
	bw = 28480524
	bx = *(*int32)(unsafe.Add(a, _consts[24]))
	aq = bx - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = aq
	ar = aq
	goto Z
ab:
	bz = *(*int32)(unsafe.Add(a, _consts[25]))
	E = bz
	goto ac
ad:
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		g = d
		h = E
		i = 6
		goto a
	}
	goto ae
ag:
	at = base.B2i32(c == 0)
	if c == 0 {
		R = at
		n = Q
		goto e
	}
	au = at
	goto ah
ai:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(bE) <= uint32(e) {
		goto aJ
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(bF) <= uint32(e) {
		goto aK
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(e) < uint32(bG)) {
		aw = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = aw
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = e
		K = aw
		L = j
		goto c
	}
aJ:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+552))
	ay = base.B2i32(ax == 0)
	if ax == 0 {
		R = ay
		n = j
		goto e
	}
	G = ay
	goto aj
aK:
	av = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = e
	K = av
	L = j
	goto c
ak:
	m.StepsLeft = b - 1
	Fn2242(m, c, e)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		g = G
		h = j
		i = 7
		goto a
	}
	goto al
am:
	bL = *(*int32)(unsafe.Add(a, _consts[21]))
	H = base.B2i32(bL == 0)
	goto an
ao:
	if H != 0 {
		aD = H
		T = n
		goto au
	}
	bN = *(*int32)(unsafe.Add(a, _consts[22]))
	I = bN
	goto ap
aq:
	m.StepsLeft = b - 1
	bP = m.T0[I].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		g = I
		h = n
		i = 8
		goto a
	}
	S = bP
	goto ar
as:
	bS = 28480488
	az = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = az - S
	bT = 28480524
	bU = *(*int32)(unsafe.Add(a, _consts[24]))
	aA = bU - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = aA
	aB = aA
	aC = az
	goto at
av:
	bW = *(*int32)(unsafe.Add(a, _consts[25]))
	J = bW
	goto aw
ax:
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		g = J
		h = T
		i = 9
		goto a
	}
	goto ay
az:
	aE = bZ
	goto aA
}
func Fn2993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, an, ao, ap, aq, ar, n, as, at, au, av, aw, ax, ay, az, f int32
	var d, x, t, y, z, U, r, aA, aB, aC, aD, aE, aF, aG, g, aH int32
	var aI, A, V, aJ, W, aK, aL, N, aM, X, aN, aO, B, aP, aQ, C int32
	var aR, aS, Y, aT, u, aU, aV, aW, v, aX, aY, aZ, o, a0, a1, D int32
	var a2, a3, a4, O, a5, a6, a7, P, a8, a9, ba, Q, bb, R, Z, S int32
	var bc, bd, E, be, bf, bg, aa, ab, F, ac, bh, ad, e, T, s, bi int32
	var bj, p, ae, bk, bl, bm, bn, G, af, bo, bp, bq, br, H, ag, bs int32
	var bt, bu, bv, I, ah, bw, bx, by, bz, J, ai, bA, bB, bC, K, c int32
	var bD, h, i, j, k, l, bE, bF, bG, bH, bI, bJ, q, bK, bL, bM int32
	var aj, ak, al, am, w int64
	_, _ = a6, a9
	L = 0
	an = m.G1
	if an == 2 {
		goto e
	}
	f = l0
	d = l1
	x = l2
	t = l3
	y = l4
	z = l5
	U = L
	r = L
f:
	aA = m.G1
	if aA == 2 {
		goto g
	}
	g = L
h:
	aH = m.G1
	aI = m.G1
	if aI != 0 {
		goto i
	}
	A = base.B2i32(f == 0)
j:
	if A != 0 {
		goto k
	}
	V = 1
l:
	if V != 0 {
		goto m
	}
	X = A
n:
	aN = m.G1
	if aN == 0 {
		goto o
	}
	B = X
p:
	aP = m.G1
	if aP == 0 {
		goto q
	}
	C = B
r:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
	u = C
t:
	aU = m.G1
	if aU == 0 {
		goto u
	}
	v = r
v:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
	o = u
x:
	a0 = m.G1
	if a0 == 0 {
		goto y
	}
	D = f
z:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
	O = D
B:
	a5 = m.G1
	if a5 == 0 {
		goto C
	}
	R = O
	Z = o
	S = v
D:
	bc = m.G1
	if bc == 0 {
		goto E
	}
	E = Z
F:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
	aa = E
H:
	ab = R
	F = aa
	ac = S
I:
	bh = m.G1
	if F != 0 {
		goto J
	}
	ad = 1
K:
	if ad == 0 {
		K = d
		c = F
		goto b
	}
	e = ab
	T = F
	s = ac
d:
	bi = m.G1
	bj = m.G1
	if bj != 0 {
		goto L
	}
	p = base.B2i32(d == 0)
M:
	if p != 0 {
		goto N
	}
	ae = 1
O:
	if ae != 0 {
		goto P
	}
Q:
	bm = m.G1
	bn = m.G1
	if bn != 0 {
		goto R
	}
	G = base.B2i32(x == 0)
S:
	if G != 0 {
		goto T
	}
	af = 1
U:
	if af != 0 {
		goto V
	}
W:
	bq = m.G1
	br = m.G1
	if br != 0 {
		goto X
	}
	H = base.B2i32(t == 0)
Y:
	if H != 0 {
		goto Z
	}
	ag = 1
aa:
	if ag != 0 {
		goto ab
	}
ac:
	bu = m.G1
	bv = m.G1
	if bv != 0 {
		goto ad
	}
	I = base.B2i32(y == 0)
ae:
	if I != 0 {
		goto af
	}
	ah = 1
ag:
	if ah != 0 {
		goto ah
	}
ai:
	by = m.G1
	bz = m.G1
	if bz != 0 {
		goto aj
	}
	J = base.B2i32(z == 0)
ak:
	if J != 0 {
		goto al
	}
	ai = 1
am:
	if ai != 0 {
		goto an
	}
ao:
	bC = m.G1
	if bC == 0 {
		goto ap
	}
	K = J
	c = p
b:
	bD = m.G1
	if bD == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 32
	ar = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	at = *(*int32)(unsafe.Add(a, uint32(n)+8))
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	av = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+28))
	az = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = as
	d = az
	x = at
	t = au
	y = av
	z = aw
	U = ax
	r = ay
	goto f
a:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = l
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = k
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 32
	m.StepsLeft = b
	return 0
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	g = aG
	goto h
i:
	A = U
	goto j
k:
	V = aH
	goto l
m:
	aJ = m.G1
	W = 0
	if base.B2i32(aJ == W)|base.B2i32(g == W) != 0 {
		goto ar
	}
	N = A
as:
	aM = m.G1
	if aM == 0 {
		ab = f
		F = N
		ac = r
		goto I
	}
	X = N
	goto n
ar:
	m.StepsLeft = b - 1
	aK = Fn2267(m, f, 48)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		h = f
		i = d
		j = A
		k = r
		l = 0
		goto a
	}
	N = aK
	goto as
o:
	aO = *(*int32)(unsafe.Add(a, _consts[21]))
	B = base.B2i32(aO == 0)
	goto p
q:
	if B != 0 {
		R = f
		Z = B
		S = r
		goto D
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[30]))
	C = aQ
	goto r
s:
	m.StepsLeft = b - 1
	aS = m.T0[C].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	Y = 1
	aT = m.G1
	if aT == Y {
		h = f
		i = d
		j = C
		k = r
		l = Y
		goto a
	}
	u = aS
	goto t
u:
	aV = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(aV) <= 47 {
		goto at
	}
au:
	aj = *(*int64)(unsafe.Add(a, _consts[32]))
	if aj <= 0 {
		goto c
	}
	ak = base.I64_extend_i32_s(u)
	al = int64(*(*uint32)(unsafe.Add(a, _consts[23])))
	if aj-ak <= al {
		goto av
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 0
c:
	aW = *(*int32)(unsafe.Add(a, _consts[34]))
	v = aW
	goto v
at:
	*(*int32)(unsafe.Add(a, _consts[31])) = 48
	goto au
av:
	*(*int32)(unsafe.Add(a, _consts[33])) = 1
	am = *(*int64)(unsafe.Add(a, _consts[35]))
	if am == 0 {
		goto c
	}
	if al < am-ak {
		goto c
	}
	e = f
	T = u
	s = r
	goto d
w:
	m.StepsLeft = b - 1
	aY = m.T0[v].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		h = f
		i = d
		j = u
		k = v
		l = 2
		goto a
	}
	o = aY
	goto x
y:
	if o == 0 {
		e = f
		T = o
		s = v
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[22]))
	D = a1
	goto z
A:
	m.StepsLeft = b - 1
	a3 = m.T0[D].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		h = D
		i = d
		j = o
		k = v
		l = 3
		goto a
	}
	O = a3
	goto B
C:
	a6 = 28480488
	a7 = *(*int32)(unsafe.Add(a, _consts[23]))
	P = a7 + O
	*(*int32)(unsafe.Add(a, _consts[23])) = P
	a8 = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(a8) < uint32(P) {
		goto aw
	}
ax:
	a9 = 28480524
	ba = *(*int32)(unsafe.Add(a, _consts[24]))
	Q = ba + 1
	*(*int32)(unsafe.Add(a, _consts[24])) = Q
	bb = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(Q) <= uint32(bb) {
		K = d
		c = o
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = Q
	K = d
	c = o
	goto b
aw:
	*(*int32)(unsafe.Add(a, _consts[36])) = P
	goto ax
E:
	bd = *(*int32)(unsafe.Add(a, _consts[34]))
	E = bd
	goto F
G:
	m.StepsLeft = b - 1
	bf = m.T0[E].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		h = R
		i = d
		j = E
		k = S
		l = 4
		goto a
	}
	aa = bf
	goto H
J:
	ad = bh
	goto K
L:
	p = T
	goto M
N:
	ae = bi
	goto O
P:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(g == 5) != 0 {
		goto ay
	}
az:
	goto Q
ay:
	m.StepsLeft = b - 1
	Fn2488(m, e, d)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		h = e
		i = d
		j = p
		k = s
		l = 5
		goto a
	}
	goto az
R:
	G = d
	goto S
T:
	af = bm
	goto U
V:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(g == 6) != 0 {
		goto aA
	}
aB:
	goto W
aA:
	m.StepsLeft = b - 1
	Fn2243(m, e, x)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		h = e
		i = G
		j = p
		k = s
		l = 6
		goto a
	}
	goto aB
X:
	H = G
	goto Y
Z:
	ag = bq
	goto aa
ab:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 7) != 0 {
		goto aC
	}
aD:
	goto ac
aC:
	m.StepsLeft = b - 1
	Fn2488(m, e, t)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		h = e
		i = H
		j = p
		k = s
		l = 7
		goto a
	}
	goto aD
ad:
	I = H
	goto ae
af:
	ah = bu
	goto ag
ah:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 8) != 0 {
		goto aE
	}
aF:
	goto ai
aE:
	m.StepsLeft = b - 1
	Fn2243(m, e, y)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		h = e
		i = I
		j = p
		k = s
		l = 8
		goto a
	}
	goto aF
aj:
	J = I
	goto ak
al:
	ai = by
	goto am
an:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(g == 9) != 0 {
		goto aG
	}
aH:
	goto ao
aG:
	m.StepsLeft = b - 1
	Fn2945(m, e, z)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		h = e
		i = J
		j = p
		k = s
		l = 9
		goto a
	}
	goto aH
ap:
	m.StepsLeft = b
	return 0
aq:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(base.B2i32(t != 0))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	m.StepsLeft = b
	return c
}
func Fn3182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bG, bH, bI, bJ, bK, c, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, s, f, t, aA, F, aB, aC, G, aD, R int32
	var aE, aF, aG, aH, aI, b0, b1, b2, b3, b4, b5, b6, aJ, b7, b8, aK int32
	var aL, S, b9, aM, aN, i, aO, ca, cb, T, aP, j, U, w, cc, V int32
	var cd, W, aQ, X, Y, Z, aR, ce, cf, aS, k, aT, x, cg, ch, ci int32
	var cj, ck, cl, cm, aa, ab, ac, aU, cn, co, aV, y, ad, o, H, cp int32
	var aW, cq, aX, n, cr, ae, cs, af, aY, aZ, ct, I, ag, J, K, cu int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, ah, a9, ai, z, aj, ba, L int32
	var g, h, bb, ak, A, bc, bd, be, cv, cw, bf, al, u, cx, cy, B int32
	var cz, am, bg, bh, bi, an, cA, ao, cB, N, C, ap, bj, cC, cD, bk int32
	var bl, aq, bm, ar, O, as, cE, at, bn, cF, bo, D, E, cG, cH, bp int32
	var cI, cJ, bq, v, cK, br, p, cL, bs, bt, cM, bu, bv, P, Q, cN int32
	var bw, bx, by, q, r, l, cO, bz, cP, au, av, aw, ax, cQ, bA, bB int32
	var bC, ay, az, bD, bE, cR, bF, cS, cT, cU, cV, cW, cX, d, cY, cZ int32
	var c0 int32
	e = 0
	bG = m.G1
	if bG == 2 {
		goto k
	}
	s = l0
	f = l1
	t = l2
	aA = l3
	F = l4
	aB = e
	aC = e
	G = e
	aD = e
	R = e
	aE = e
	aF = e
	aG = e
	aH = e
	aI = e
l:
	b0 = m.G1
	if b0 == 2 {
		goto m
	}
	aJ = e
n:
	b7 = m.G1
	if b7 == 0 {
		goto o
	}
	ad = aB
	o = aE
	H = aF
p:
	cp = m.G1
	if cp == 0 {
		goto q
	}
	a1 = ad
	a2 = aC
	a3 = G
	a4 = aD
	a5 = R
	a6 = aG
	a7 = aH
	a8 = aI
r:
	ah = s
	a9 = f
	ai = t
	z = aA
	aj = F
	ba = a1
	L = a2
	g = a3
	h = a4
	bb = a5
	ak = o
	A = H
	bc = a6
	bd = a7
	be = a8
	cv = aJ
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = m.G1
	if cw == 0 {
		goto t
	}
	al = ba
	u = bb
u:
	cx = m.G1
	if cx == 0 {
		goto v
	}
	O = al
	as = L
w:
	cE = m.G1
	if cE == 0 {
		goto x
	}
	D = O
	E = as
y:
	cG = m.G1
	if cG == 0 {
		goto z
	}
A:
	cH = m.G1
	bp = 0
	if base.B2i32(cH == bp)|base.B2i32(cv == bp) != 0 {
		goto B
	}
C:
	cJ = m.G1
	if cJ != 0 {
		goto D
	}
	bq = 1
E:
	v = bq
f:
	cK = m.G1
	if cK == 0 {
		goto F
	}
	br = v
	p = E
G:
	cL = m.G1
	if cL == 0 {
		goto H
	}
	P = br
	Q = p
c:
	cN = m.G1
	if cN == 0 {
		goto I
	}
	bx = P
	by = g
J:
	q = bx
	r = Q
	l = by
b:
	cO = m.G1
	if cO == 0 {
		goto K
	}
L:
	cP = m.G1
	if cP == 0 {
		ay = aj
		az = l
		bD = ak
		bE = A
		goto M
	}
	au = aj
	av = l
	aw = ak
	ax = A
g:
	cQ = m.G1
	if cQ == 0 {
		goto N
	}
	bB = av
	bC = aw
O:
	ay = au
	az = bB
	bD = bC
	bE = ax
M:
	cR = m.G1
	if cR == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 60
	bK = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = bL
	f = bZ
	t = bM
	aA = bN
	F = bO
	aB = bP
	aC = bQ
	G = bR
	aD = bS
	R = bU
	aE = bT
	aF = bV
	aG = bW
	aH = bX
	aI = bY
	goto l
Q:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bc
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bd
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = be
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 60
	m.StepsLeft = b
	return 0
m:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aJ = b6
	goto n
o:
	b8 = m.G0
	aK = b8 - 16
	m.G0 = aK
	aL = *(*int32)(unsafe.Add(a, uint32(s)+112))
	if aL != 0 {
		goto R
	}
	S = s
S:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+27)))
	if b9&8 != 0 {
		goto T
	}
	i = 0
U:
	aO = *(*int32)(unsafe.Add(a, uint32(f)+56))
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	T = *(*int32)(unsafe.Add(a, uint32(cb)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(T)+48))
	if aP != 0 {
		goto V
	}
	x = aO
W:
	if i == 0 {
		goto X
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if cg == 151 {
		goto Y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if cj == ck {
		goto h
	}
	y = x
d:
	ad = base.B2i32(y == 0)
	o = y
	H = aK
	goto p
R:
	S = aL
	goto S
T:
	aM = *(*int32)(unsafe.Add(a, uint32(S)+176))
	if aM != 0 {
		goto Z
	}
	aN = 0
aa:
	i = aN
	goto U
Z:
	aN = aM + 8
	goto aa
V:
	j = aO
	U = aP
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(w)+10)))
	if cc != 0 {
		k = j
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(w)+28))
	cd = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if V != cd {
		k = j
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aQ != 0 {
		goto ac
	}
	if W != 0 {
		k = j
		goto a
	}
	if T == V {
		k = j
		goto a
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = j
	k = w
a:
	aT = *(*int32)(unsafe.Add(a, uint32(U)))
	if aT != 0 {
		j = k
		U = aT
		goto ab
	}
	x = k
	goto W
ac:
	if W == 0 {
		k = j
		goto a
	}
	X = W
	Y = aQ
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if Z == aR {
		goto af
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[27]))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[27]))))
	if ce != cf {
		k = j
		goto a
	}
ag:
	aS = 1
	X = X + aS
	Y = Y + aS
	goto ae
af:
	if Z != 0 {
		goto ag
	}
	if T != V {
		goto ad
	}
	k = j
	goto a
X:
	y = x
	goto d
h:
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aa = cl
	ab = cm
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if ac == aU {
		goto ai
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[27]))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[27]))))
	if cn == co {
		goto i
	}
	y = x
	goto d
Y:
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(f)+60))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ci
	goto h
i:
	aV = 1
	aa = aa + aV
	ab = ab + aV
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = x
	y = i
	goto d
ai:
	if ac == 0 {
		goto aj
	}
	goto i
q:
	if ad != 0 {
		au = F
		av = G
		aw = o
		ax = H
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+34)))
	aX = cq & 4
	if aX != 0 {
		J = aX
		K = R
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+56))
	cr = base.B2i32(n == 0)
	if n == 0 {
		J = cr
		K = n
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if ae != 0 {
		goto ak
	}
al:
	if n == o {
		au = F
		av = G
		aw = o
		ax = H
		goto g
	}
	I = o
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(I)+36))
	if ag == 0 {
		goto an
	}
	if ag != n {
		I = ag
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = 0
	J = I
	K = n
e:
	cu = base.B2i32(t == 129)
	if t == 129 {
		goto ao
	}
	a0 = 25319567
ap:
	a1 = cu
	a2 = J
	a3 = 0
	a4 = o
	a5 = K
	a6 = a0
	a7 = base.B2i32(t == 128)
	a8 = base.B2i32(t != 130)
	goto r
ak:
	cs = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	af = 0
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = af + 16
	aZ = *(*int32)(unsafe.Add(a, uint32(af+(cs+12))))
	ct = base.B2i32(ae != aZ)
	if ae != aZ {
		af = aY
		goto aq
	}
	if aY == 32 {
		J = ct
		K = n
		goto e
	}
	goto al
ao:
	a0 = 25319519
	goto ap
t:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	al = base.B2i32(bf != ai)
	u = bf
	goto u
v:
	if al != 0 {
		ar = L
		goto j
	}
	cy = base.B2i32(z == 0)
	if z == 0 {
		P = cy
		Q = L
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cz = base.B2i32(B == 0)
	if B == 0 {
		P = B
		Q = cz
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	bg = base.B2i32(am <= 0)
	if am <= 0 {
		ar = bg
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	bi = bg
	an = 0
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < bh {
		goto as
	}
	aq = bi
at:
	bm = an + 1
	if am != bm {
		bi = aq
		an = bm
		goto ar
	}
	ar = aq
j:
	O = base.B2i32(u != 151)
	as = ar
	goto w
as:
	cA = *(*int32)(unsafe.Add(a, uint32(an<<4+z)+12))
	ao = 0
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(B+4+ao<<2)))
	N = cB
	C = cA
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ap == bj {
		goto aw
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[27]))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[27]))))
	if cC != cD {
		goto ax
	}
ay:
	bk = 1
	N = N + bk
	C = C + bk
	goto av
az:
	aq = C
	goto at
ax:
	bl = ao + 1
	if bh != bl {
		ao = bl
		goto au
	}
	goto az
aw:
	if ap != 0 {
		goto ay
	}
	P = N
	Q = C
	goto c
x:
	if O != 0 {
		br = O
		p = as
		goto G
	}
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(ai)
	at = 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+43)))
	cF = base.B2i32(bn != at)
	if bn != at {
		goto aA
	}
	bo = at
aB:
	D = bo
	E = cF
	goto y
aA:
	bo = 2
	goto aB
z:
	if E != 0 {
		v = D
		goto f
	}
	if bd != 0 {
		v = D
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	goto A
B:
	m.StepsLeft = b - 1
	Fn2311(m, ah, 25198280, A)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto Q
	}
	goto C
D:
	bq = D
	goto E
F:
	*(*uint8)(unsafe.Add(a, uint32(h)+9)) = uint8(v)
	q = v
	r = E
	l = v | g
	goto b
H:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	bt = base.B2i32(bs == 0)
	if bs == 0 {
		q = bt
		r = p
		l = g
		goto b
	}
	if be != 0 {
		q = bt
		r = p
		l = g
		goto b
	}
	cM = base.B2i32(u != 128)
	if u != 128 {
		q = cM
		r = p
		l = g
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ah)+112))
	if bu != 0 {
		q = bu
		r = p
		l = g
		goto b
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	q = bv
	r = p
	l = g | bv
	goto b
I:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	bx = bw
	by = g | bw
	goto J
K:
	bz = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if bz != 0 {
		ba = q
		L = r
		g = l
		h = bz
		bb = u
		goto s
	}
	goto L
N:
	bA = 0
	bB = bA
	bC = bA
	goto O
P:
	if ay != 0 {
		goto aC
	}
aD:
	m.G0 = bE + 16
	if az != 0 {
		goto aE
	}
	bF = 0
aF:
	m.StepsLeft = b
	return bF
aC:
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	goto aD
aE:
	bF = bD
	goto aF
}
func Fn3321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, as, at, au, av, aw, i, ax, ay, az, aA, aB, aC, aD, aE, n int32
	var J, K, c, f, Z, aa, ab, aF, aG, aH, aI, aJ, aK, aL, o, aM int32
	var aN, ac, aO, d, L, aP, aQ, aR, ad, q, r, p, N, aS, ae, aT int32
	var af, O, aU, aV, g, aW, aX, A, aY, aZ, P, a0, ag, a1, a2, s int32
	var a3, Q, R, ah, ai, a4, a5, aj, S, B, ak, a6, C, a7, a8, a9 int32
	var al, k, l, D, ba, bb, E, bc, bd, F, be, bf, bg, am, e, T int32
	var bh, bi, bj, bk, h, bl, t, bm, U, V, an, W, ao, bn, ap, bo int32
	var G, H, bp, I, X, aq, ar, bq, br, bs, bt, u, v, w, x, y int32
	var bu, bv, bw, bx, by, bz, j, bA, bB, bC int32
	var Y, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, bT, bU int64
	_ = br
	z = 0
	as = m.G1
	if as == 2 {
		goto h
	}
	n = l0
	J = l1
	K = l2
	c = l3
	f = l4
	Z = z
	aa = z
	ab = z
i:
	aF = m.G1
	if aF == 2 {
		goto j
	}
	o = z
k:
	aM = m.G1
	if aM == 0 {
		goto l
	}
	d = Z
	L = aa
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	q = J
	r = K
	p = L
	N = ab
o:
	aS = m.G1
	if q != 0 {
		goto p
	}
	ae = 1
q:
	if ae != 0 {
		goto r
	}
	R = n
	ah = q
	ai = r
s:
	a4 = m.G1
	if a4 == 0 {
		goto t
	}
	S = R
	B = ah
	ak = ai
u:
	a6 = m.G1
	if a6 != 0 {
		goto v
	}
	C = d - -64
w:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(o == 2) != 0 {
		goto x
	}
	al = C
y:
	k = S
	l = B
	D = al
d:
	ba = m.G1
	if ba == 0 {
		goto z
	}
	E = D
A:
	bc = m.G1
	if bc == 0 {
		goto B
	}
	F = E
C:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(o == 3) != 0 {
		goto D
	}
	am = l
E:
	e = am
	T = F
F:
	bh = m.G1
	if bh == 0 {
		goto G
	}
	aq = T
	ar = f
H:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(o == 4) != 0 {
		goto I
	}
a:
	bt = m.G1
	if bt == 0 {
		goto J
	}
K:
	m.StepsLeft = b
	return
h:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 32
	aw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+28))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = ax
	J = aE
	K = ay
	c = az
	f = aA
	Z = aB
	aa = aC
	ab = aD
	goto i
b:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = y
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = N
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 32
	m.StepsLeft = b
	return
j:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	o = aL
	goto k
l:
	aN = m.G0
	ac = aN - 96
	m.G0 = ac
	aO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d = ac
	L = aO
	goto m
n:
	if L != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = *(*int32)(unsafe.Add(a, uint32(K<<4+J+8)))
	q = base.B2i32(ad == 0)
	r = ad
	p = aR
	N = aQ
	goto o
p:
	ae = aS
	goto q
r:
	aT = m.G1
	af = 0
	if base.B2i32(aT == af)|base.B2i32(o == af) != 0 {
		goto L
	}
	g = q
M:
	aW = m.G1
	if aW == 0 {
		goto N
	}
	A = r
O:
	aY = m.G1
	if aY == 0 {
		goto P
	}
	P = n
Q:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(o == 1) != 0 {
		goto R
	}
S:
	a2 = m.G1
	if a2 == 0 {
		goto a
	}
	s = P
T:
	a3 = m.G1
	if a3 == 0 {
		goto U
	}
	R = s
	ah = g
	ai = A
	goto s
L:
	O = 0
	m.StepsLeft = b - 1
	aU = Fn3070(m, p, r, O, O)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		u = n
		v = q
		w = r
		x = f
		y = O
		goto b
	}
	g = aU
	goto M
N:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(p)+83)))
	A = base.B2i32(aX == 0)
	goto O
P:
	if A != 0 {
		s = n
		goto T
	}
	aZ = base.B2i32(g == 0)
	if g == 0 {
		goto a
	}
	P = aZ
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2243(m, p, g)
	a = m.M
	b = m.StepsLeft
	ag = 1
	a1 = m.G1
	if a1 == ag {
		u = P
		v = g
		w = A
		x = f
		y = ag
		goto b
	}
	goto S
U:
	Q = base.B2i32(f <= 0)
	if f <= 0 {
		k = s
		l = g
		D = Q
		goto d
	}
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 1509
	if g != 0 {
		S = s
		B = g
		ak = Q
		goto u
	}
	k = s
	l = 0
	D = Q
	goto d
t:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+83)))
	if a5 != 0 {
		goto a
	}
	aj = 0
	k = R
	l = aj
	D = base.B2i32(f <= aj)
	goto d
v:
	C = ak
	goto w
x:
	m.StepsLeft = b - 1
	a8 = Fn2466(m, C, B)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		u = S
		v = B
		w = C
		x = f
		y = 2
		goto b
	}
	al = a8
	goto y
z:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	E = base.B2i32(bb != 114)
	goto A
B:
	if E != 0 {
		e = l
		T = E
		goto F
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = bd
	goto C
D:
	m.StepsLeft = b - 1
	bf = Fn3323(m, k, l, F)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		u = k
		v = l
		w = F
		x = f
		y = 3
		goto b
	}
	am = bf
	goto E
G:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bi
	bD = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bI
	bj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bj
	bJ = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bO
	bk = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bk
	bP = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = bU
	if 0 <= N {
		G = T
		H = f
		goto c
	}
	h = c
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bl | -2147483648
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch t - 114 {
	case 0, 59:
		goto W
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 56, 57:
		G = h
		H = t
		goto c
	case 25:
		goto X
	case 44, 55, 58:
		U = h
		goto e
	default:
	}
	if t != 36 {
		G = h
		H = t
		goto c
	}
W:
	bo = *(*int32)(unsafe.Add(a, uint32(h)+12))
	h = bo
	goto V
c:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if bp&1 == 0 {
		X = G
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if I == 0 {
		X = I
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(I)+72)) = c
	X = I
f:
	aq = X
	ar = H
	goto H
e:
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if V == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if an <= 0 {
		goto g
	}
	W = V + 8
	ao = an
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(W)))
	m.StepsLeft = b - 1
	Fn3328(m, bn, 1)
	a = m.M
	b = m.StepsLeft
	ap = ao - 1
	if ap != 0 {
		W = W + 16
		ao = ap
		goto Y
	}
g:
	G = U
	H = t
	goto c
X:
	bm = *(*int32)(unsafe.Add(a, uint32(h)+20))
	U = bm
	goto e
I:
	m.StepsLeft = b - 1
	br = Fn3099(m, k, 1482, e)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		u = k
		v = e
		w = aq
		x = ar
		y = 4
		goto b
	}
	goto a
J:
	m.G0 = d + 96
	goto K
}
func Fn3439(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aG, aH, aI, aJ, aK, g, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, s, e, c, T, U, V, z, W, X, Y, aV, aW, aX, aY, aZ int32
	var a0, a1, t, a2, a3, Z, a4, aa, a5, ab, A, d, h, k, p, q int32
	var a6, B, r, a7, a8, a9, ba, bb, ac, C, bc, ad, l, D, bd, be int32
	var ae, bf, af, bg, bh, E, bi, ag, bj, ah, bk, bl, ai, aj, bm, ak int32
	var u, F, bn, bo, al, bp, am, v, bq, w, br, an, n, bs, G, ao int32
	var bt, H, bu, bv, bw, bx, by, ap, aq, ar, I, bz, o, bA, as, at int32
	var J, bB, au, K, L, N, bC, bD, bE, av, aw, ax, bF, ay, az, aA int32
	var bG, bH, bI, O, P, Q, bJ, bK, bL, bM, bN, bO, i, bP, bQ, bR int32
	var bS, aB, R, x, aC, f, aD, y, aE, aF, S int64
	j = 0
	aG = m.G1
	if aG == 2 {
		goto h
	}
	s = l0
	e = l1
	c = l2
	T = j
	U = j
	V = j
	z = j
	W = j
	aB = 0
	X = j
	Y = j
i:
	aV = m.G1
	if aV == 2 {
		goto j
	}
	t = j
k:
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	A = T
	d = U
	h = V
	k = W
	p = X
	q = Y
m:
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
	l = A
	D = z
	x = aB
o:
	bd = m.G1
	if bd == 0 {
		goto p
	}
	f = x
q:
	be = m.G1
	if d != 0 {
		goto r
	}
	ae = 1
s:
	if ae != 0 {
		goto t
	}
	ag = l
u:
	bj = m.G1
	if bj == 0 {
		goto v
	}
	F = ag
w:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(t == 1) != 0 {
		goto x
	}
	am = F
y:
	v = am
z:
	bq = m.G1
	if bq == 0 {
		goto A
	}
	w = v
	y = f
b:
	br = m.G1
	if br != 0 {
		goto B
	}
	an = d
C:
	n = an
	aE = y
D:
	bs = m.G1
	if bs == 0 {
		goto E
	}
	H = d
F:
	bu = m.G1
	if bu == 0 {
		goto G
	}
H:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(t == 2) != 0 {
		goto I
	}
J:
	bx = m.G1
	if bx == 0 {
		goto K
	}
	ap = n
	aq = h
L:
	ar = ap
	I = aq
M:
	bz = m.G1
	if bz == 0 {
		goto N
	}
	ay = D
O:
	az = I
	aA = ay
P:
	bG = m.G1
	if bG == 0 {
		goto Q
	}
a:
	bI = m.G1
	if bI == 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
h:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 48
	aK = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bS = *(*int64)(unsafe.Add(a, uint32(g)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+40))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+44))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	s = aL
	e = aU
	c = aM
	T = aN
	U = aO
	V = aP
	z = aQ
	W = aR
	aB = bS
	X = aS
	Y = aT
	goto i
c:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = Q
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = q
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 48
	m.StepsLeft = b
	return
j:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	t = a1
	goto k
l:
	a3 = m.G0
	Z = a3 - 16
	m.G0 = Z
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)+136))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+28))
	A = base.B2i32(ab <= 0)
	d = a4
	h = ab
	k = aa
	p = a5
	q = Z
	goto m
n:
	if A == 0 {
		goto T
	}
	ad = z
U:
	R = base.I64_extend_i32_s(h)
	l = base.B2i32(R&(R-1) != 0)
	D = ad
	x = R
	goto o
T:
	B = 0
	r = d + 12
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(r-8)))
	if a7 == c {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r-4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if a8 != a9 {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	bb = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if ba != bb {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ac == 179 {
		goto d
	}
	az = B
	aA = ac
	goto P
W:
	ad = bc
	goto U
d:
	C = B + 1
	bc = base.B2i32(h != C)
	if h != C {
		B = C
		r = r + 20
		goto V
	}
	goto W
p:
	if l != 0 {
		w = l
		y = x
		goto b
	}
	if h != 0 {
		goto X
	}
	aC = 20
Y:
	f = aC
	goto q
X:
	aC = x * 40
	goto Y
r:
	ae = be
	goto s
t:
	bf = m.G1
	af = 0
	if base.B2i32(bf == af)|base.B2i32(t == af) != 0 {
		goto Z
	}
	E = l
aa:
	bi = m.G1
	if bi == 0 {
		v = E
		goto z
	}
	ag = E
	goto u
Z:
	m.StepsLeft = b - 1
	bg = Fn2267(m, k, f)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		O = l
		P = d
		S = f
		Q = 0
		goto c
	}
	E = bg
	goto aa
v:
	ah = *(*int32)(unsafe.Add(a, uint32(k)+380))
	bk = base.B2i32(uint32(ah) <= uint32(d))
	if uint32(ah) <= uint32(d) {
		u = bk
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(k)+372))
	if uint32(bl) <= uint32(d) {
		goto ab
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)+376))
	bm = base.B2i32(uint32(d) < uint32(aj))
	if uint32(d) < uint32(aj) {
		u = bm
		goto e
	}
	aD = int64(*(*uint16)(unsafe.Add(a, uint32(k)+334)))
	ak = base.B2i32(uint64(f) <= uint64(aD))
	if uint64(f) <= uint64(aD) {
		w = ak
		y = f
		goto b
	}
	u = ak
e:
	F = u
	goto w
ab:
	ai = base.B2i32(uint64(f) < 129)
	if uint64(f) < 129 {
		w = ai
		y = f
		goto b
	}
	u = ai
	goto e
x:
	m.StepsLeft = b - 1
	bo = Fn2268(m, k, d, f)
	a = m.M
	b = m.StepsLeft
	al = 1
	bp = m.G1
	if bp == al {
		O = F
		P = d
		S = f
		Q = al
		goto c
	}
	am = bo
	goto y
A:
	if v != 0 {
		n = v
		aE = f
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	goto a
B:
	an = w
	goto C
E:
	G = h*20 + n
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = ao
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(G))) = aF
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = n
	bt = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bt + 1
	if h < ao {
		goto a
	}
	H = base.B2i32(h <= p)
	goto F
G:
	if H != 0 {
		ar = n
		I = h
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	goto H
I:
	m.StepsLeft = b - 1
	Fn2311(m, s, 25195813, q)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		O = n
		P = H
		S = aE
		Q = 2
		goto c
	}
	goto J
K:
	by = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ap = by
	aq = p
	goto L
N:
	o = ar + I*20
	bA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(o))) = bA
	as = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = -1
	at = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	J = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if J == 0 {
		goto f
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bB == 179 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	if au <= 0 {
		goto f
	}
	K = 0
	L = J + 8
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bC != 168 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(N)+28))
	if as != bD {
		goto g
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(N)+32)))
	if at&65535 == bE {
		ax = K
		goto ad
	}
g:
	av = K + 1
	if av != au {
		K = av
		L = L + 16
		goto ac
	}
f:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aw + 1
	ax = aw
ad:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ax
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ay = bF
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	if aA&255 == 168 {
		goto ae
	}
af:
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(az)
	goto a
ae:
	bH = 170
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bH)
	goto af
R:
	m.G0 = q + 16
	goto S
}
func Fn3683(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, cS, cT, cU, cV, cW, h, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, J, aF, bh, E, o, bi, p, bj, K, bk, c7, c8, c9, da, db int32
	var dc, dd, q, de, df, bl, bm, dg, V, k, L, W, dh, bn, di, dj int32
	var u, dk, aG, dl, dm, X, dn, bo, do, dp, dq, Y, dr, bp, ds, dt int32
	var r, du, bq, g, Z, dv, N, dw, br, bs, dx, O, dy, dz, dA, dB int32
	var dC, P, dD, dE, dF, dG, dH, c, bt, bu, aH, aa, dI, dJ, dK, dL int32
	var dM, dN, dO, aI, dP, bv, s, ab, dQ, dR, F, ac, dS, aJ, dT, bw int32
	var bx, by, ad, ae, dU, bz, bA, dV, dW, aK, dX, bB, dY, dZ, d0, d1 int32
	var bC, d2, bD, bE, af, ag, aL, aM, d3, d4, d5, ah, bF, bG, aN, d6 int32
	var bH, d7, d8, d9, aO, ea, eb, bI, bJ, ec, bK, bL, bM, bN, bO, ed int32
	var ee, ef, eg, eh, ei, Q, ej, ek, el, G, em, aP, en, ai, aQ, eo int32
	var bP, aj, ep, eq, er, bQ, aR, ak, es, R, et, eu, ev, ew, ex, S int32
	var ey, ez, eA, eB, eC, d, bR, bS, aS, al, eD, eE, eF, eG, eH, eI int32
	var eJ, aT, eK, bT, t, am, eL, eM, H, an, eN, aU, eO, bU, bV, bW int32
	var ao, ap, eP, bX, bY, eQ, eR, aV, eS, bZ, eT, eU, eV, eW, b0, eX int32
	var b1, b2, aq, ar, aW, aX, eY, eZ, e0, as, b3, b4, aY, e1, b5, e2 int32
	var e3, e4, aZ, e5, e6, b6, b7, e7, b8, b9, ca, cb, cc, e8, e9, fa int32
	var fb, fc, fd, T, fe, ff, fg, I, fh, a0, fi, fj, fk, at, au, fl int32
	var a1, fm, a2, fn, a3, fo, fp, fq, fr, fs, cd, ft, fu, f, av, fv int32
	var fw, fx, fy, fz, fA, fB, ce, fC, fD, aw, cf, fE, fF, cg, ax, fG int32
	var ch, fH, a4, a5, a6, fI, ci, fJ, fK, cj, fL, fM, fN, fO, fP, fQ int32
	var fR, fS, ck, fT, fU, fV, a7, fW, cl, cm, fX, ay, fY, cn, fZ, co int32
	var cp, e, a8, cq, cr, cs, a9, ct, cu, cv, l, ba, cw, cx, cy, bb int32
	var cz, U, cA, az, cB, bc, cC, cD, bd, aA, cE, cF, cG, cH, cI, cJ int32
	var f0, cK, n, f1, aB, aC, cL, cM, be, aD, cN, cO, cP, bf, bg, f2 int32
	var f3, cQ, cR, f4, v, w, x, y, z, A, B, f5, f6, f7, f8, f9 int32
	var ga, i, gb, gc, gd int32
	var ge, aE, gf, C, D int64
	j = 0
	cS = m.G1
	if cS == 2 {
		goto n
	}
	J = l0
	aF = j
	bh = j
	E = j
	o = j
	bi = j
	p = j
	bj = j
	K = j
	bk = j
	aE = 0
o:
	c7 = m.G1
	if c7 == 2 {
		goto p
	}
	q = j
q:
	de = m.G1
	if de == 0 {
		goto r
	}
	V = bh
	k = bi
	L = bj
	W = bk
s:
	dh = m.G1
	bn = 0
	if base.B2i32(dh == bn)|base.B2i32(q == bn) != 0 {
		goto t
	}
	u = aF
u:
	dk = m.G1
	if dk != 0 {
		goto v
	}
	aG = u - 100
w:
	dl = m.G1
	if dl == 0 {
		goto x
	}
	X = aG
y:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(q == 1) != 0 {
		goto z
	}
	C = aE
A:
	dp = m.G1
	if dp == 0 {
		goto B
	}
	Y = X
C:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(q == 2) != 0 {
		goto D
	}
	r = K
E:
	du = m.G1
	if du == 0 {
		goto F
	}
	g = u
	Z = Y
G:
	dv = m.G1
	if dv|Z == 0 {
		goto H
	}
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(q == 3) != 0 {
		goto I
	}
	aP = Z
J:
	en = m.G1
	if en == 0 {
		ay = aP
		goto K
	}
	ai = aP
	aQ = E
g:
	eo = m.G1
	if eo == 0 {
		goto L
	}
	aj = aQ
M:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(q == 4) != 0 {
		goto N
	}
O:
	er = m.G1
	if er != 0 {
		goto P
	}
	bQ = 27711240
Q:
	aR = ai
	ak = bQ
R:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(q == 5) != 0 {
		goto S
	}
	a0 = aR
T:
	fi = m.G1
	if fi == 0 {
		goto U
	}
	at = ak
	au = p
V:
	fl = m.G1
	if fl|au == 0 {
		goto W
	}
	a2 = o
X:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(q == 6) != 0 {
		goto Y
	}
	cl = a2
Z:
	cm = cl
aa:
	fX = m.G1
	if fX == 0 {
		goto ab
	}
ac:
	ay = a0
K:
	fY = m.G1
	if fY == 0 {
		goto ad
	}
	cO = g
	cP = W
ae:
	bf = cO
	bg = cP
h:
	f2 = m.G1
	if f2 == 0 {
		goto af
	}
	cQ = bf
ag:
	cR = cQ
ah:
	f4 = m.G1
	if f4 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 48
	cW = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(h)))
	cY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	ge = *(*int64)(unsafe.Add(a, uint32(h)+40))
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = cX
	aF = c6
	bh = c5
	E = cY
	o = cZ
	bi = c0
	p = c1
	bj = c2
	K = c4
	bk = c3
	aE = ge
	goto o
b:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = B
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = A
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = D
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 48
	m.StepsLeft = b
	return 0
p:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	q = dd
	goto q
r:
	df = m.G0
	bl = df - 16
	m.G0 = bl
	bm = *(*int32)(unsafe.Add(a, uint32(J)+56))
	dg = *(*int32)(unsafe.Add(a, uint32(bm)))
	V = dg
	k = bm
	L = bl
	W = 3
	goto s
t:
	m.StepsLeft = b - 1
	di = Fn2299(m, V)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		v = aF
		w = V
		x = E
		y = o
		z = p
		A = K
		D = aE
		B = 0
		goto b
	}
	u = di
	goto u
v:
	aG = V
	goto w
x:
	switch aG {
	case 0:
	case 1:
		bf = u
		bg = W
		goto h
	default:
		cR = u
		goto ah
	}
	dm = *(*int32)(unsafe.Add(a, uint32(k)))
	X = dm
	goto y
z:
	m.StepsLeft = b - 1
	gf = Fn2300(m, X, 0)
	a = m.M
	b = m.StepsLeft
	bo = 1
	do = m.G1
	if do == bo {
		v = u
		w = X
		x = E
		y = o
		z = p
		A = K
		D = aE
		B = bo
		goto b
	}
	C = gf
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = C
	dq = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = dq
	goto C
D:
	bp = 1
	m.StepsLeft = b - 1
	ds = Fn2430(m, Y, bp)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == bp {
		v = u
		w = Y
		x = E
		y = o
		z = p
		A = K
		D = C
		B = 2
		goto b
	}
	r = ds
	goto E
F:
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	g = bq
	Z = base.B2i32(bq == 0)
	goto G
H:
	N = *(*int32)(unsafe.Add(a, uint32(g)+120))
	dw = base.B2i32(N == 0)
	if N == 0 {
		ai = dw
		aQ = N
		goto g
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(g)+144)))
	bs = base.B2i32(uint32(br) < 2)
	if uint32(br) < 2 {
		ai = bs
		aQ = N
		goto g
	}
	aR = bs
	ak = N + 40
	goto R
I:
	O = 0
	dy = m.G1
	if dy == 2 {
		goto aj
	}
	c = 27711240
	bt = O
	bu = O
	aH = O
	aa = O
ak:
	dI = m.G1
	if dI == 2 {
		goto al
	}
	aI = O
am:
	dP = m.G1
	if dP == 0 {
		goto an
	}
	s = bt
	ab = bu
ao:
	dQ = m.G1
	if dQ == 0 {
		goto ap
	}
	F = ab
	ac = aH
aq:
	dS = m.G1
	if dS == 0 {
		goto ar
	}
	ad = ac
	ae = aa
as:
	dU = m.G1
	bz = 0
	if base.B2i32(dU == bz)|base.B2i32(aI == bz) != 0 {
		goto at
	}
	aK = s
au:
	dX = m.G1
	if dX == 0 {
		goto av
	}
	bD = aK
	bE = F
aw:
	af = bD
	ag = bE
	aL = ad
	aM = ae
i:
	d3 = m.G1
	if d3 == 0 {
		goto ax
	}
	ah = af
	bF = ag
	bG = aL
	aN = aM
ay:
	d6 = m.G1
	if d6 == 0 {
		goto az
	}
aA:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(aI == 1) != 0 {
		goto aB
	}
	bI = aN
aC:
	bJ = bI
aD:
	ec = m.G1
	if ec == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	em = m.G1
	if em == 1 {
		v = g
		w = Z
		x = E
		y = o
		z = p
		A = r
		D = C
		B = 3
		goto b
	}
	aP = G
	goto J
aj:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 20
	dC = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(P)))
	dE = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(P)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	c = dD
	bt = dH
	bu = dE
	aH = dF
	aa = dG
	goto ak
j:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = bO
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = c
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = bN
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 20
	G = 0
	goto c
al:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	aI = dO
	goto am
an:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	s = bv
	ab = base.B2i32(bv&18 == 0)
	goto ao
ap:
	if ab != 0 {
		ah = s
		bF = ab
		bG = aH
		aN = aa
		goto ay
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = dR
	ac = base.B2i32(s&1024 == 0)
	goto aq
ar:
	if ac != 0 {
		af = s
		ag = F
		aL = ac
		aM = aa
		goto i
	}
	aJ = 0
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = dT + F
	if bw <= aJ {
		goto aF
	}
	by = bw
aG:
	ad = by
	ae = aJ
	goto as
aF:
	bx = 1
	if s&16 == 0 {
		af = s
		ag = F
		aL = bx
		aM = aJ
		goto i
	}
	by = bx
	goto aG
at:
	bA = 1
	m.StepsLeft = b - 1
	dV = Fn2312(m, c, ad, bA)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == bA {
		bK = s
		bL = F
		bM = ad
		bN = ae
		bO = 0
		goto j
	}
	aK = dV
	goto au
av:
	if aK != 0 {
		bJ = ae
		goto aD
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if bB != 0 {
		goto aH
	}
aI:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bC = d0 + d1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bC
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	bD = d2 & -1537
	bE = bC
	goto aw
aH:
	dY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryFill(m, dY+dZ, int32(0), bB)
	goto aI
ax:
	d4 = af | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(d4)
	if ag != 0 {
		d5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
		G = d5
		goto c
	}
	G = 0
	goto c
az:
	bH = 514
	if ah&bH != bH {
		goto aJ
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if d7 == 1 {
		d8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
		G = d8
		goto c
	}
aJ:
	if ah&1 == 0 {
		goto aA
	}
	G = 0
	goto c
aB:
	aO = 1
	m.StepsLeft = b - 1
	ea = Fn2260(m, c, aO)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == aO {
		bK = ah
		bL = bF
		bM = bG
		bN = aN
		bO = aO
		goto j
	}
	bI = ea
	goto aC
aE:
	G = bJ
	goto c
L:
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(bP)+64)) = 25
	aj = bP
	goto M
N:
	m.StepsLeft = b - 1
	Fn2319(m, aj, 25)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		v = g
		w = ai
		x = aj
		y = o
		z = p
		A = r
		D = C
		B = 4
		goto b
	}
	goto O
P:
	bQ = aj
	goto Q
S:
	R = 0
	et = m.G1
	if et == 2 {
		goto aK
	}
	d = ak
	bR = R
	bS = R
	aS = R
	al = R
aL:
	eD = m.G1
	if eD == 2 {
		goto aM
	}
	aT = R
aN:
	eK = m.G1
	if eK == 0 {
		goto aO
	}
	t = bR
	am = bS
aP:
	eL = m.G1
	if eL == 0 {
		goto aQ
	}
	H = am
	an = aS
aR:
	eN = m.G1
	if eN == 0 {
		goto aS
	}
	ao = an
	ap = al
aT:
	eP = m.G1
	bX = 0
	if base.B2i32(eP == bX)|base.B2i32(aT == bX) != 0 {
		goto aU
	}
	aV = t
aV:
	eS = m.G1
	if eS == 0 {
		goto aW
	}
	b1 = aV
	b2 = H
aX:
	aq = b1
	ar = b2
	aW = ao
	aX = ap
k:
	eY = m.G1
	if eY == 0 {
		goto aY
	}
	as = aq
	b3 = ar
	b4 = aW
	aY = aX
aZ:
	e1 = m.G1
	if e1 == 0 {
		goto a0
	}
a1:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(aT == 1) != 0 {
		goto a2
	}
	b6 = aY
a3:
	b7 = b6
a4:
	e7 = m.G1
	if e7 == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fh = m.G1
	if fh == 1 {
		v = g
		w = aR
		x = ak
		y = o
		z = p
		A = r
		D = C
		B = 5
		goto b
	}
	a0 = I
	goto T
aK:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 20
	ex = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(S)))
	ez = *(*int32)(unsafe.Add(a, uint32(S)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(S)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(S)+16))
	eC = *(*int32)(unsafe.Add(a, uint32(S)+4))
	d = ey
	bR = eC
	bS = ez
	aS = eA
	al = eB
	goto aL
l:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = cc
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(T))) = d
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ca
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = cb
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 20
	I = 0
	goto d
aM:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	aT = eJ
	goto aN
aO:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	t = bT
	am = base.B2i32(bT&18 == 0)
	goto aP
aQ:
	if am != 0 {
		as = t
		b3 = am
		b4 = aS
		aY = al
		goto aZ
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = eM
	an = base.B2i32(t&1024 == 0)
	goto aR
aS:
	if an != 0 {
		aq = t
		ar = H
		aW = an
		aX = al
		goto k
	}
	aU = 0
	eO = *(*int32)(unsafe.Add(a, uint32(d)))
	bU = eO + H
	if bU <= aU {
		goto a6
	}
	bW = bU
a7:
	ao = bW
	ap = aU
	goto aT
a6:
	bV = 1
	if t&16 == 0 {
		aq = t
		ar = H
		aW = bV
		aX = aU
		goto k
	}
	bW = bV
	goto a7
aU:
	bY = 1
	m.StepsLeft = b - 1
	eQ = Fn2312(m, d, ao, bY)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == bY {
		b8 = t
		b9 = H
		ca = ao
		cb = ap
		cc = 0
		goto l
	}
	aV = eQ
	goto aV
aW:
	if aV != 0 {
		b7 = ap
		goto a4
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if bZ != 0 {
		goto a8
	}
a9:
	eV = *(*int32)(unsafe.Add(a, uint32(d)))
	eW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b0 = eV + eW
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b0
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	b1 = eX & -1537
	b2 = b0
	goto aX
a8:
	eT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryFill(m, eT+eU, int32(0), bZ)
	goto a9
aY:
	eZ = aq | 16
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(eZ)
	if ar != 0 {
		e0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
		I = e0
		goto d
	}
	I = 0
	goto d
a0:
	b5 = 514
	if as&b5 != b5 {
		goto ba
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if e2 == 1 {
		e3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
		I = e3
		goto d
	}
ba:
	if as&1 == 0 {
		goto a1
	}
	I = 0
	goto d
a2:
	aZ = 1
	m.StepsLeft = b - 1
	e5 = Fn2260(m, d, aZ)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == aZ {
		b8 = as
		b9 = b3
		ca = b4
		cb = aY
		cc = aZ
		goto l
	}
	b6 = e5
	goto a3
a5:
	I = b7
	goto d
U:
	fj = *(*int32)(unsafe.Add(a, uint32(g)+36))
	fk = *(*int32)(unsafe.Add(a, uint32(g)))
	at = fk
	au = fj
	goto V
W:
	a1 = 0
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(at)+83)))
	if fm == a1 {
		cm = a1
		goto aa
	}
	a2 = a1
	goto X
Y:
	a3 = 0
	fo = m.G1
	if fo == 2 {
		goto bb
	}
	f = at
	av = au
bc:
	fv = m.G1
	if fv == 2 {
		goto bd
	}
	ce = a3
be:
	fC = m.G1
	if fC == 0 {
		goto bf
	}
	aw = a3
	cf = a3
bg:
	fE = m.G1
	if fE == 0 {
		goto bh
	}
	a6 = av
bi:
	fI = m.G1
	ci = 0
	if base.B2i32(fI == ci)|base.B2i32(ce == ci) != 0 {
		goto bj
	}
bk:
	fK = m.G1
	if fK == 0 {
		goto bl
	}
	cj = a6
bm:
	fL = m.G1
	if fL == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fW = m.G1
	if fW == 1 {
		v = g
		w = a0
		x = at
		y = a2
		z = au
		A = r
		D = C
		B = 6
		goto b
	}
	cl = a7
	goto Z
bb:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 8
	fs = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(cd)))
	fu = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	f = ft
	av = fu
	goto bc
bo:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = 0
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = f
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = a6
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 8
	a7 = 0
	goto e
bd:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	ce = fB
	goto be
bf:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	aw = fD
	cf = base.B2i32(av == 3082)
	goto bg
bh:
	if cf|aw&255 == 0 {
		cj = av
		goto bm
	}
	fF = base.B2i32(aw&255 == 0)
	if aw&255 == 0 {
		a5 = fF
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if cg != 0 {
		a5 = cg
		goto m
	}
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(f)+320)) = ax
	*(*uint8)(unsafe.Add(a, uint32(f)+83)) = uint8(ax)
	fG = *(*int32)(unsafe.Add(a, uint32(f)+328))
	ch = fG - 1
	*(*int32)(unsafe.Add(a, uint32(f)+328)) = ch
	if ch == ax {
		goto bp
	}
	a4 = ax
bq:
	*(*uint16)(unsafe.Add(a, uint32(f)+332)) = uint16(a4)
	a5 = a4
m:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 7
	a6 = a5
	goto bi
bp:
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(f)+334)))
	a4 = fH
	goto bq
bj:
	m.StepsLeft = b - 1
	Fn2319(m, f, 7)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		goto bo
	}
	goto bk
bl:
	a7 = 7
	goto e
bn:
	fM = *(*int32)(unsafe.Add(a, uint32(f)+72))
	a7 = cj & fM
	goto e
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = cm
	goto ac
ad:
	cn = 78
	fZ = base.B2i32(r <= 0)
	if r <= 0 {
		bf = fZ
		bg = cn
		goto h
	}
	co = 0
	cp = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if 2 <= cp {
		goto br
	}
	aD = ay
	cN = co
bs:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(k+cN<<2)+24)) = ay + r - aD
	cO = aD
	cP = cn
	goto ae
br:
	e = ay
	a8 = k + 24
	cq = 0
	cr = co
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	a9 = cs & 255
	if 0 <= cs {
		goto bu
	}
	ct = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	cu = ct & 255
	if 0 <= ct {
		goto bv
	}
	cv = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if 0 <= cv {
		goto bw
	}
	l = L + 8
	ba = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= ba {
		goto bx
	}
	cw = 255
	cx = ba & cw
	cy = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	bb = cy & cw
	if 0 <= cy {
		goto by
	}
	cz = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	U = (cz&127 | cx<<14) & 2080895
	if 0 <= cz {
		goto bz
	}
	cA = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	az = (bb<<14 | cA&127) & 2080895
	if 0 <= cA {
		goto bA
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	bc = cB | U<<14
	cC = base.I32_extend8_s(cB)
	if 0 <= cC {
		goto bB
	}
	cD = int32(*(*int8)(unsafe.Add(a, uint32(e)+5)))
	bd = cD&255 | az<<14
	aA = az | U<<7
	if 0 <= cD {
		goto bC
	}
	cE = int32(*(*int8)(unsafe.Add(a, uint32(e)+6)))
	cF = cE&255 | bc<<14
	if 0 <= cE {
		goto bD
	}
	cH = int32(*(*int8)(unsafe.Add(a, uint32(e)+7)))
	cI = cH&255 | bd<<14
	cJ = cF & 2080895
	if 0 <= cH {
		goto bE
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	cK = 15
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(cI<<8&532709120|(f0|cJ<<(uint(cK)%32))) | base.I64_extend_i32_u(int32(uint32(cC)>>3)&cK|aA<<4)<<32
	n = 9
a:
	f1 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	aB = n
	aC = f1 & 2147483647
f:
	cL = aC + cq
	*(*int32)(unsafe.Add(a, uint32(a8))) = cL
	cM = aB + e
	be = cr + 1
	if be < cp-1 {
		e = cM
		a8 = a8 + 4
		cq = cL
		cr = be
		goto bt
	}
	aD = cM
	cN = be
	goto bs
bu:
	aB = 1
	aC = a9
	goto f
bv:
	aB = 2
	aC = cu | a9<<7&16256
	goto f
bw:
	aB = 3
	aC = cv | (a9<<14&2080768 | cu<<7&16256)
	goto f
bx:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(ba) & 255
	n = 1
	goto a
by:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(cx<<7&16256 | bb)
	n = 2
	goto a
bz:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(U | bb<<7&16256)
	n = 3
	goto a
bA:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(az | U<<7)
	n = 4
	goto a
bB:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(bc|az<<7) | base.I64_extend_i32_u(int32(uint32(U)>>18))<<32
	n = 5
	goto a
bC:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(bd|bc<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aA)>>18))<<32
	n = 6
	goto a
bD:
	cG = 7
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(cF&-266354561|bd<<(uint(cG)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aA)>>11))<<32
	n = cG
	goto a
bE:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(cI&-266354561|cJ<<7) | base.I64_extend_i32_u(int32(uint32(aA)>>4))<<32
	n = 8
	goto a
af:
	f3 = *(*int32)(unsafe.Add(a, uint32(J)+60))
	*(*int32)(unsafe.Add(a, uint32(J)+60)) = bg | f3
	cQ = 0
	goto ag
ai:
	m.G0 = L + 16
	m.StepsLeft = b
	return cR
}
func Fn3699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, a9, ba, bb, bc, bd, f, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var i, v, w, ad, ae, af, ag, ah, ai, bn, bo, bp, bq, br, bs, bt int32
	var J, bu, aj, x, ak, al, K, am, c, L, y, bv, an, ao, ap, aq int32
	var ar, as, p, at, au, d, l, bw, n, r, bx, z, N, g, A, B int32
	var by, av, aw, C, bz, O, P, ax, Q, R, ay, bA, az, aA, D, E int32
	var s, S, F, aB, aC, e, aD, T, aE, G, aF, aG, U, aH, aI, aJ int32
	var t, V, bB, aK, aL, H, u, q, bC, aM, bD, bE, bF, W, bG, aN int32
	var aO, X, I, bH, aP, bI, Y, bJ, bK, bL, Z, aQ, aR, aS, bM, aT int32
	var aU, j, k, bN, aV, aW, aX, bO, bP, bQ, bR, bS, bT, h, bU, bV int32
	var bW int32
	var aY, aZ, a0, a1, bX, bY, bZ, b0, aa, b1, b2, b3, b4, ab, a2, a3 int64
	var a4, a5, b5, a6, b6, a7, ac, a8, b7 int64
	_, _, _ = bx, by, bz
	o = 0
	a9 = m.G1
	if a9 == 2 {
		goto f
	}
	i = l0
	v = l1
	w = l2
	ad = l3
	ae = o
	af = o
	ag = o
	ah = o
	ai = o
g:
	bn = m.G1
	if bn == 2 {
		goto h
	}
	J = o
i:
	bu = m.G1
	if bu == 0 {
		goto j
	}
	K = w
	am = ae
	c = ag
	L = ah
	y = ai
k:
	bv = m.G1
	if bv == 0 {
		goto l
	}
	ap = K
	aq = L
	ar = y
m:
	as = ap
	p = ad
	at = am
	au = af
	d = aq
	l = ar
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = m.G1
	if bw == 0 {
		goto o
	}
	H = as
	u = at
	q = au
p:
	bC = m.G1
	aM = 0
	if base.B2i32(bC == aM)|base.B2i32(J == aM) != 0 {
		goto q
	}
r:
	bE = m.G1
	if bE == 0 {
		goto s
	}
	W = H
t:
	bG = m.G1
	if bG == 0 {
		goto u
	}
	X = W
	I = u
v:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(J == 1) != 0 {
		goto w
	}
x:
	Y = I
b:
	bJ = m.G1
	if bJ == 0 {
		goto y
	}
	aT = d
	aU = l
z:
	j = aT
	k = aU
a:
	bN = m.G1
	if bN == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 36
	bd = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = be
	v = bm
	w = bf
	ad = bg
	ae = bh
	af = bi
	ag = bj
	ah = bk
	ai = bl
	goto g
c:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = aX
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = l
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 36
	m.StepsLeft = b
	return 0
h:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	J = bt
	goto i
j:
	aj = m.G0
	x = aj - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = w
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ak
	al = 0
	K = base.B2i32(w <= al)
	am = aj
	c = x
	L = ak
	y = al
	goto k
l:
	if K != 0 {
		j = L
		k = y
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if ao != 0 {
		j = an
		k = y
		goto a
	}
	ap = ao
	aq = an
	ar = 0
	goto m
o:
	n = 0
	r = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bx = base.B2i32(r <= n)
	if r <= n {
		Q = n
		R = n
		goto d
	}
	z = d + 36
	N = n
	g = n
	A = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(z-4)))
	if B != 0 {
		goto C
	}
	C = *(*int32)(unsafe.Add(a, uint32(z)))
	bz = base.B2i32(g < C)
	if g < C {
		goto D
	}
	O = g
E:
	if g < C {
		goto F
	}
	P = N
G:
	ax = A + 1
	if r != ax {
		z = z + 12
		N = P
		g = O
		A = ax
		goto B
	}
	Q = P
	R = O
d:
	if R < p {
		goto H
	}
	aL = Q
I:
	H = c + 8
	u = c + 12
	q = aL
	goto p
C:
	by = base.B2i32(g < B)
	if g < B {
		goto J
	}
	av = g
K:
	if g < B {
		goto L
	}
	aw = N
M:
	Q = aw
	R = av
	goto d
J:
	av = p
	goto K
L:
	aw = A
	goto M
D:
	O = C
	goto E
F:
	P = A
	goto G
H:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	bA = *(*int32)(unsafe.Add(a, uint32(ay)+40))
	if bA == 0 {
		j = d
		k = l
		goto a
	}
	if r <= n {
		j = d
		k = l
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)+156))
	if az <= 0 {
		j = d
		k = l
		goto a
	}
	aA = 0
	D = -1
	E = aA
	s = aA
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = d + 32 + E*12
	F = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if F <= 0 {
		t = D
		V = s
		goto e
	}
	aB = F & 3
	aC = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(F) < 4 {
		goto O
	}
	aZ = 0
	e = aC
	aD = 0
	a0 = aZ
	a1 = aZ
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int64)(unsafe.Add(a, uint32(e+208)))
	bY = *(*int64)(unsafe.Add(a, uint32(e+152)))
	bZ = *(*int64)(unsafe.Add(a, uint32(e+96)))
	b0 = *(*int64)(unsafe.Add(a, uint32(e+40)))
	aa = bX + (bY + (bZ + (b0 + a1)))
	b1 = *(*int64)(unsafe.Add(a, uint32(e+216)))
	b2 = *(*int64)(unsafe.Add(a, uint32(e+160)))
	b3 = *(*int64)(unsafe.Add(a, uint32(e+104)))
	b4 = *(*int64)(unsafe.Add(a, uint32(e+48)))
	ab = b1 + (b2 + (b3 + (b4 + a0)))
	T = aD + 4
	if T != F&2147483644 {
		e = e + 224
		aD = T
		a0 = ab
		a1 = aa
		goto P
	}
	if aB == 0 {
		ac = ab
		a8 = aa
		goto Q
	}
	aE = T
	a2 = ab
	a3 = aa
R:
	G = aC + aE*56 + 40
	aF = aB
	a4 = a2
	a5 = a3
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(G)))
	a6 = b5 + a5
	b6 = *(*int64)(unsafe.Add(a, uint32(G+8)))
	a7 = b6 + a4
	aG = aF - 1
	if aG != 0 {
		G = G + 56
		aF = aG
		a4 = a7
		a5 = a6
		goto S
	}
	ac = a7
	a8 = a6
Q:
	if ac <= 0 {
		t = D
		V = s
		goto e
	}
	b7 = base.I64_div_s(a8*100, ac)
	U = base.I32_wrap_i64(b7)
	aH = base.B2i32(az <= U) & base.B2i32(s < U)
	if aH != 0 {
		goto T
	}
	aI = D
U:
	if aH != 0 {
		goto V
	}
	aJ = s
W:
	t = aI
	V = aJ
e:
	bB = *(*int32)(unsafe.Add(a, uint32(S)))
	if bB == 0 {
		goto X
	}
Y:
	if t < 0 {
		j = d
		k = l
		goto a
	}
	aL = t
	goto I
O:
	aY = 0
	aE = 0
	a2 = aY
	a3 = aY
	goto R
T:
	aI = E
	goto U
V:
	aJ = U
	goto W
X:
	aK = E + 1
	if r != aK {
		D = t
		E = aK
		s = V
		goto N
	}
	goto Y
q:
	m.StepsLeft = b - 1
	Fn3701(m, i, H, q, u)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		aV = H
		aW = u
		aX = 0
		goto c
	}
	goto r
s:
	bF = *(*int32)(unsafe.Add(a, uint32(i)+44))
	W = bF
	goto t
u:
	if W != 0 {
		Y = u
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+q*12)+32))
	if aO != 0 {
		Y = aO
		goto b
	}
	X = aN
	I = q + 1
	goto v
w:
	m.StepsLeft = b - 1
	Fn3821(m, i, I, X)
	a = m.M
	b = m.StepsLeft
	aP = 1
	bI = m.G1
	if bI == aP {
		aV = X
		aW = I
		aX = aP
		goto c
	}
	goto x
y:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bK <= 0 {
		goto Z
	}
	Z = 1
	if p == Z {
		goto aa
	}
	aQ = p
ab:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+44))
	bM = base.B2i32(aS == 0)
	if aS == 0 {
		as = bM
		p = aQ
		at = Y
		au = q
		d = aR
		l = Z
		goto n
	}
	aT = aR
	aU = Z
	goto z
Z:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = bL
	k = 1
	goto a
aa:
	aQ = 2
	goto ab
A:
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	m.G0 = c + 16
	m.StepsLeft = b
	return k
}
func Fn3830(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aO, aP, aQ, aR, aS, r, aT, aU, aV, aW, aX, aY, aZ, f, s int32
	var i, C, ag, ah, ai, a0, a1, a2, a3, a4, a5, a6, g, a7, a8, aj int32
	var a9, V, A, ba, bb, c, D, bc, ak, W, bd, al, be, bf, h, bg int32
	var bh, E, bi, bj, bk, F, bl, am, bm, an, bn, G, bo, X, ao, bp int32
	var bq, ap, aq, br, bs, H, bt, bu, I, bv, bw, bx, Y, by, bz, bA int32
	var bB, bC, ar, as, at, bD, bE, J, bF, bG, bH, au, av, v, aw, bI int32
	var bJ, t, bK, ax, bL, bM, ay, bN, bO, K, bP, bQ, bR, az, bS, bT int32
	var L, bU, bV, bW, aA, bX, N, bY, w, O, d, bZ, aB, b0, b1, b2 int32
	var B, b3, b4, b5, P, b6, Z, b7, b8, b9, ca, aa, cb, cc, cd, ce int32
	var cf, aC, cg, ch, e, Q, ci, cj, ck, cl, cm, cn, co, aD, cp, cq int32
	var R, aE, cr, cs, aF, S, ct, aG, cu, ab, ac, ad, cv, aH, cw, cx int32
	var aI, cy, cz, cA, cB, cC, cD, cE, cF, aJ, cG, cH, cI, ae, cJ, aK int32
	var T, cK, cL, j, k, l, n, o, p, cM, cN, cO, cP, cQ, cR, u int32
	var cS, cT, cU int32
	var cV, af, aL, y, aM, U, x, cW, aN, q int64
	_, _ = bz, bB
	z = 0
	aO = m.G1
	if aO == 2 {
		goto f
	}
	f = l0
	s = l1
	i = l2
	C = z
	ag = z
	ah = z
	af = 0
	ai = z
g:
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	g = z
i:
	a7 = m.G1
	if a7 == 0 {
		goto j
	}
	V = ag
	A = ai
k:
	ba = m.G1
	if ba == 0 {
		goto l
	}
	c = V
	D = ah
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	W = D
	y = af
o:
	bd = m.G1
	al = 0
	if base.B2i32(bd == al)|base.B2i32(g == al) != 0 {
		goto p
	}
	h = W
q:
	bg = m.G1
	if bg == 0 {
		goto r
	}
	E = C
s:
	bi = m.G1
	if bi == 0 {
		goto t
	}
	F = E
u:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	G = F
w:
	bo = m.G1
	if bo == 0 {
		goto x
	}
	ao = G
y:
	bp = m.G1
	if bp == 0 {
		goto z
	}
	ap = ao
A:
	aq = ap
B:
	br = m.G1
	if br == 0 {
		goto C
	}
	H = aq
D:
	bt = m.G1
	if bt == 0 {
		goto E
	}
	I = H
F:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
	Y = I
H:
	by = m.G1
	if by == 0 {
		goto I
	}
	as = Y
J:
	at = as
K:
	bD = m.G1
	if bD == 0 {
		goto L
	}
	J = at
M:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(g == 3) != 0 {
		goto N
	}
O:
	bH = m.G1
	if bH == 0 {
		goto P
	}
	av = h
Q:
	v = J
	aw = av
	aM = y
R:
	bI = m.G1
	if bI == 0 {
		goto S
	}
	t = aw
	U = aM
T:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(g == 4) != 0 {
		goto U
	}
	ay = s
V:
	bN = m.G1
	if bN == 0 {
		goto W
	}
	K = ay
	x = U
X:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(g == 5) != 0 {
		goto Y
	}
	az = K
Z:
	bS = m.G1
	if bS == 0 {
		goto aa
	}
	L = az
ab:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(g == 6) != 0 {
		goto ac
	}
	aA = L
ad:
	bX = m.G1
	if bX == 0 {
		goto ae
	}
	w = aA
	O = i
	d = c
af:
	bZ = m.G1
	if O != 0 {
		goto ag
	}
	aB = 1
ah:
	if aB != 0 {
		goto ai
	}
aj:
	b2 = m.G1
	if b2 != 0 {
		goto ak
	}
	B = 0
al:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 8) != 0 {
		goto am
	}
	P = t
an:
	b6 = m.G1
	if b6 == 0 {
		goto ao
	}
ap:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(g == 9) != 0 {
		goto aq
	}
	aK = B
ar:
	T = aK
c:
	cK = m.G1
	if cK == 0 {
		goto as
	}
b:
	cL = m.G1
	if cL == 0 {
		goto at
	}
au:
	m.StepsLeft = b
	return
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 36
	aS = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	aU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cV = *(*int64)(unsafe.Add(a, uint32(r)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(r)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = aT
	s = aZ
	i = aU
	C = aV
	ag = aW
	ah = aX
	af = cV
	ai = aY
	goto g
a:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = p
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = o
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = A
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 36
	m.StepsLeft = b
	return
h:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	g = a6
	goto i
j:
	a8 = m.G0
	aj = a8 - 16
	m.G0 = aj
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	V = a9
	A = aj
	goto k
l:
	if V != 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)+96))
	c = f + 96
	D = bb
	goto m
n:
	if D != 0 {
		v = C
		aw = D
		aM = af
		goto R
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(A))) = aL
	W = ak
	y = aL
	goto o
p:
	m.StepsLeft = b - 1
	be = Fn2272(m, 25361855, A)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		j = s
		k = i
		l = C
		n = c
		o = W
		q = y
		p = 0
		goto a
	}
	h = be
	goto q
r:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+44))
	E = bh
	goto s
t:
	if E != 0 {
		ao = E
		goto y
	}
	if h != 0 {
		bj = *(*int32)(unsafe.Add(a, uint32(f)))
		bk = *(*int32)(unsafe.Add(a, uint32(bj)))
		F = bk
		goto u
	}
	T = 7
	goto c
v:
	am = 0
	m.StepsLeft = b - 1
	bm = Fn2298(m, F, h, -1, 165, am, c, am)
	a = m.M
	b = m.StepsLeft
	an = 1
	bn = m.G1
	if bn == an {
		j = s
		k = i
		l = F
		n = c
		o = h
		q = y
		p = an
		goto a
	}
	G = bm
	goto w
x:
	if G == 1 {
		goto av
	}
	X = G
aw:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = X
	aq = X
	goto B
av:
	X = 11
	goto aw
z:
	bq = base.B2i32(h == 0)
	if h == 0 {
		goto b
	}
	ap = bq
	goto A
C:
	bs = *(*int32)(unsafe.Add(a, _consts[21]))
	H = base.B2i32(bs == 0)
	goto D
E:
	if H != 0 {
		at = H
		goto K
	}
	bu = *(*int32)(unsafe.Add(a, _consts[22]))
	I = bu
	goto F
G:
	m.StepsLeft = b - 1
	bw = m.T0[I].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		j = s
		k = i
		l = I
		n = c
		o = h
		q = y
		p = 2
		goto a
	}
	Y = bw
	goto H
I:
	bz = 28480488
	bA = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = bA - Y
	bB = 28480524
	bC = *(*int32)(unsafe.Add(a, _consts[24]))
	ar = bC - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = ar
	as = ar
	goto J
L:
	bE = *(*int32)(unsafe.Add(a, _consts[25]))
	J = bE
	goto M
N:
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		j = s
		k = i
		l = J
		n = c
		o = h
		q = y
		p = 3
		goto a
	}
	goto O
P:
	au = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if au != 0 {
		goto b
	}
	av = au
	goto Q
S:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	t = bJ
	U = base.I64_extend_i32_s(s)
	goto T
U:
	ax = 1
	m.StepsLeft = b - 1
	bL = Fn2441(m, t, ax, U)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == ax {
		j = s
		k = i
		l = v
		n = c
		o = t
		q = U
		p = 4
		goto a
	}
	ay = bL
	goto V
W:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	K = bO
	x = base.I64_extend_i32_s(i)
	goto X
Y:
	m.StepsLeft = b - 1
	bQ = Fn2441(m, K, 2, x)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		j = K
		k = i
		l = v
		n = c
		o = t
		q = x
		p = 5
		goto a
	}
	az = bQ
	goto Z
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	L = bT
	goto ab
ac:
	m.StepsLeft = b - 1
	bV = Fn2299(m, L)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		j = L
		k = i
		l = v
		n = c
		o = t
		q = x
		p = 6
		goto a
	}
	aA = bV
	goto ad
ae:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N != 0 {
		cW = *(*int64)(unsafe.Add(a, uint32(N)+136))
		bY = *(*int32)(unsafe.Add(a, uint32(N)))
		w = bY
		O = base.B2i32(cW <= 0)
		d = N
		goto af
	}
	T = 0
	goto c
ag:
	aB = bZ
	goto ah
ai:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(g == 7) != 0 {
		goto ax
	}
ay:
	goto aj
ax:
	m.StepsLeft = b - 1
	Fn2308(m, w, d)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		j = w
		k = O
		l = v
		n = d
		o = t
		q = x
		p = 7
		goto a
	}
	goto ay
ak:
	B = O
	goto al
am:
	m.StepsLeft = b - 1
	b4 = Fn2309(m, d)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		j = w
		k = B
		l = v
		n = d
		o = t
		q = x
		p = 8
		goto a
	}
	P = b4
	goto an
ao:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = Z
	b7 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+151)) = uint8(b7)
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aN
	b8 = 65282
	*(*uint16)(unsafe.Add(a, uint32(d)+148)) = uint16(b8)
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = Z
	if P == Z {
		goto az
	}
aA:
	goto ap
az:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+83)))
	if b9 == 0 {
		T = B
		goto c
	}
	goto aA
aq:
	aa = 0
	cb = m.G1
	if cb == 2 {
		goto aB
	}
	e = w
	Q = P
aC:
	ci = m.G1
	if ci == 2 {
		goto aD
	}
	aD = aa
aE:
	cp = m.G1
	if cp == 0 {
		goto aF
	}
	R = aa
	aE = aa
aG:
	cr = m.G1
	if cr == 0 {
		goto aH
	}
	ad = Q
aI:
	cv = m.G1
	aH = 0
	if base.B2i32(cv == aH)|base.B2i32(aD == aH) != 0 {
		goto aJ
	}
aK:
	cx = m.G1
	if cx == 0 {
		goto aL
	}
	aI = ad
aM:
	cy = m.G1
	if cy == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cJ = m.G1
	if cJ == 1 {
		j = w
		k = B
		l = v
		n = d
		o = P
		q = x
		p = 9
		goto a
	}
	aK = ae
	goto ar
aB:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 8
	cf = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(aC)))
	ch = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	e = cg
	Q = ch
	goto aC
aO:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = ad
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 8
	ae = 0
	goto d
aD:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aD = co
	goto aE
aF:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	R = cq
	aE = base.B2i32(Q == 3082)
	goto aG
aH:
	if aE|R&255 == 0 {
		aI = Q
		goto aM
	}
	cs = base.B2i32(R&255 == 0)
	if R&255 == 0 {
		ac = cs
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if aF != 0 {
		ac = aF
		goto e
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = S
	*(*uint8)(unsafe.Add(a, uint32(e)+83)) = uint8(S)
	ct = *(*int32)(unsafe.Add(a, uint32(e)+328))
	aG = ct - 1
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = aG
	if aG == S {
		goto aP
	}
	ab = S
aQ:
	*(*uint16)(unsafe.Add(a, uint32(e)+332)) = uint16(ab)
	ac = ab
e:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 7
	ad = ac
	goto aI
aP:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(e)+334)))
	ab = cu
	goto aQ
aJ:
	m.StepsLeft = b - 1
	Fn2319(m, e, 7)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto aO
	}
	goto aK
aL:
	ae = 7
	goto d
aN:
	cz = *(*int32)(unsafe.Add(a, uint32(e)+72))
	ae = aI & cz
	goto d
as:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = T
	goto b
at:
	m.G0 = A + 16
	goto au
}
func Fn3889(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, a2, a3, a4, a5, a6, d, a7, a8, a9, ba, bb, bc, bd, be, e int32
	var c, w, am, an, ao, ap, N, bf, bg, bh, bi, bj, bk, bl, O, bm int32
	var bn, x, bo, y, bp, aq, z, bq, P, k, ar, as, at, au, Q, av int32
	var aw, ax, R, ay, az, br, p, S, T, A, bs, bt, bu, bv, U, V int32
	var q, bw, aA, bx, aB, by, bz, B, bA, W, bB, bC, bD, aC, bE, r int32
	var bF, C, bG, D, f, E, X, aD, F, Y, aE, aF, aG, aH, aI, l int32
	var n, Z, G, o, H, i, aJ, aK, aL, s, aa, ab, aM, aN, ac, I int32
	var bH, J, ad, ae, af, aO, aP, aQ, aR, aS, t, K, aT, h, bI, bJ int32
	var aU, aV, ag, ah, ai, bK, aW, L, aX, aj, aY, u, v, bL, aZ, a0 int32
	var bM, bN, bO, bP, bQ, bR, g, bS, bT, bU int32
	var bV, ak, al, a1 int64
	_, _ = bH, bJ
	j = 0
	a2 = m.G1
	if a2 == 2 {
		goto k
	}
	e = l0
	c = l1
	w = l2
	am = j
	an = j
	ao = j
	ap = j
	N = j
	ak = 0
l:
	bf = m.G1
	if bf == 2 {
		goto m
	}
	O = j
n:
	bm = m.G1
	if bm == 0 {
		goto o
	}
	T = am
	A = an
p:
	bs = m.G1
	if bs == 0 {
		goto q
	}
	U = T
	V = ao
	q = ap
r:
	bw = m.G1
	if q != 0 {
		goto s
	}
	aA = 1
t:
	if aA == 0 {
		W = q
		goto f
	}
	bx = m.G1
	aB = 0
	if base.B2i32(bx == aB)|base.B2i32(O == aB) != 0 {
		goto u
	}
	B = q
v:
	bA = m.G1
	if bA == 0 {
		goto w
	}
	W = B
f:
	bB = m.G1
	if bB != 0 {
		goto x
	}
	al = base.I64_extend_i32_u((U + A) << 2)
y:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(O == 1) != 0 {
		goto z
	}
	r = N
A:
	bF = m.G1
	if bF == 0 {
		goto B
	}
g:
	bL = m.G1
	if bL == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 40
	a6 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bV = *(*int64)(unsafe.Add(a, uint32(d)+32))
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = a7
	c = be
	w = a8
	am = a9
	an = ba
	ao = bb
	ap = bc
	N = bd
	ak = bV
	goto l
h:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = a0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aZ
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = N
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = a1
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 40
	m.StepsLeft = b
	return 0
m:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	O = bl
	goto n
o:
	if c&3 == 0 {
		k = c
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bn == 0 {
		goto D
	}
	x = c + 1
	if x&3 == 0 {
		k = x
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bo == 0 {
		p = x
		goto b
	}
	y = c + 2
	if y&3 == 0 {
		k = y
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bp == 0 {
		p = y
		goto b
	}
	aq = 3
	z = c + aq
	if z&aq == 0 {
		k = z
		goto a
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bq == 0 {
		p = z
		goto b
	}
	P = c + 4
	if P&3 != 0 {
		p = P
		goto b
	}
	k = P
a:
	ar = k - 5
	as = k - 4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = 4
	au = ar + at
	Q = as + at
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	aw = -2139062144
	if (16843008-av|av)&aw == aw {
		ar = au
		as = Q
		goto E
	}
	ax = au
	R = Q
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 1
	az = ax + ay
	br = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if br != 0 {
		ax = az
		R = R + ay
		goto F
	}
	p = az
b:
	S = p - c
G:
	T = base.B2i32(S <= 0)
	A = S
	goto p
D:
	S = 0
	goto G
q:
	if T != 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+144))
	bu = *(*int32)(unsafe.Add(a, _consts[38]))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+140))
	U = bv
	V = bt
	q = bu
	goto r
s:
	aA = bw
	goto t
u:
	m.StepsLeft = b - 1
	by = Fn2247(m)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		aZ = q
		a1 = ak
		a0 = 0
		goto h
	}
	B = by
	goto v
w:
	if B == 0 {
		W = B
		goto f
	}
	m.StepsLeft = b
	return 7
x:
	al = ak
	goto y
z:
	m.StepsLeft = b - 1
	bD = Fn2254(m, V, al)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bE = m.G1
	if bE == aC {
		aZ = W
		a1 = al
		a0 = aC
		goto h
	}
	r = bD
	goto A
B:
	if r == 0 {
		goto H
	}
	C = c + A
	bG = *(*int32)(unsafe.Add(a, uint32(e)+140))
	D = c
	f = bG
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = D + 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if uint32(X) < 192 {
		goto J
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[39]))))
	if uint32(C) <= uint32(E) {
		l = aD
		n = E
		goto i
	}
	F = E
	Y = aD
	aE = C - 1 - D
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aF&192 != 128 {
		l = Y
		n = F
		goto i
	}
	aG = aF&63 | Y<<6
	aH = 1
	aI = aE - aH
	if aI != 0 {
		F = F + aH
		Y = aG
		aE = aI
		goto K
	}
	l = aG
	n = C
i:
	Z = 65533
	if l&-2 == 65534 {
		H = n
		i = Z
		goto d
	}
	if uint32(l) < 128 {
		H = n
		i = Z
		goto d
	}
	if l&-2048 == 55296 {
		H = n
		i = Z
		goto d
	}
	G = n
	o = l
L:
	if uint32(o) <= 127 {
		goto M
	}
	if 1048575 < uint32(o) {
		goto N
	}
	H = G
	i = o
d:
	aJ = int32(uint32(i)>>15) & 131070
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+uint32(_consts[40]))))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+uint32(_consts[41]))))
	if uint32(aK) <= uint32(aL) {
		goto O
	}
	s = i & 65535
	aa = aL
	ab = aK
	aM = -1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = aa + ab
	ac = int32(uint32(aN) >> 1)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(aN&-2)+uint32(_consts[42]))))
	bH = base.B2i32(uint32(s) < uint32(I))
	if uint32(s) < uint32(I) {
		goto Q
	}
	J = ac
R:
	if uint32(s) < uint32(I) {
		goto S
	}
	ad = ac + 1
T:
	if uint32(s) < uint32(I) {
		goto U
	}
	ae = ab
V:
	if ad < ae {
		aa = ad
		ab = ae
		aM = J
		goto P
	}
	af = 0
	if J < af {
		t = af
		goto c
	}
	aO = J << 1
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+uint32(_consts[43]))))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+uint32(_consts[42]))))
	if uint32(int32(uint32(aP)>>5)+aQ) <= uint32(s) {
		t = af
		goto c
	}
	aR = aP & 31
	if aR != 30 {
		t = aR
		goto c
	}
	if (i-aQ)&1 != 0 {
		goto W
	}
	aS = 9
X:
	t = aS
c:
	K = H
	aT = t
	h = i
Y:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aT+(e+148)))))
	if bI == w {
		u = K
		v = f
		goto e
	}
	if 4294967246 <= uint32(h-818) {
		goto Z
	}
aa:
	ag = 0
	if f <= ag {
		L = ag
		goto j
	}
	ah = r
	ai = ag
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(h) < uint32(bK) {
		L = ai
		goto j
	}
	aW = ai + 1
	if f != aW {
		ah = ah + 4
		ai = aW
		goto ab
	}
	L = f
j:
	aX = 2
	aj = r + L<<(uint(aX)%32)
	aY = (f - L) << (uint(aX) % 32)
	if aY != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(aj))) = h
	u = K
	v = f + 1
e:
	if uint32(u) < uint32(C) {
		D = u
		f = v
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = r
	goto g
H:
	m.StepsLeft = b
	return 7
N:
	K = G
	aT = 0
	h = o
	goto Y
J:
	G = E
	o = X
	goto L
M:
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(w)
	u = G
	v = f
	goto e
O:
	t = 0
	goto c
Q:
	J = aM
	goto R
S:
	ad = aa
	goto T
U:
	ae = ac
	goto V
W:
	aS = 5
	goto X
Z:
	bJ = base.B2i32(uint32(h) < 800)
	if uint32(h) < 800 {
		goto ae
	}
	aU = 221688
af:
	if uint32(h) < 800 {
		goto ag
	}
	aV = -800
ah:
	if int32(uint32(aU)>>(uint(h+aV)%32))&1 != 0 {
		u = K
		v = f
		goto e
	}
	goto aa
ae:
	aU = 134389727
	goto af
ag:
	aV = -768
	goto ah
ac:
	base.MemoryCopy(m, aj+4, aj, aY)
	goto ad
C:
	m.StepsLeft = b
	return 0
}
func Fn4265(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, c0, c1, c2, c3, c4, A, c5, c6, c7, c8, c9, c, K, bH, bI int32
	var L, da, db, dc, dd, de, df, dg, g, dh, bJ, bK, aM, Z, di, bL int32
	var dj, dk, N, dl, B, bM, dm, al, am, aa, dn, an, do, dp, s, dq int32
	var aN, bN, dr, bO, aO, bP, bQ, bR, bS, aP, aQ, ds, dt, du, q, bT int32
	var t, dv, ab, dw, dx, u, dy, dz, dA, dB, dC, dD, bU, bV, O, bW int32
	var aR, dE, aS, dF, dG, dH, ao, dI, dJ, ap, dK, dL, dM, C, P, dN int32
	var bX, dO, dP, dQ, dR, dS, aq, dT, dU, dV, dW, aT, aU, aV, bY, dX int32
	var dY, dZ, d0, d1, d2, d3, aW, d4, d5, Q, ar, as, D, d6, bZ, b0 int32
	var d7, d8, d9, ea, aX, eb, aY, ec, ed, b1, ee, b2, b3, ef, eg, eh int32
	var ei, ej, ek, at, el, em, en, b4, eo, au, ep, b5, eq, er, es, et int32
	var eu, aZ, ev, ew, d, b6, ex, ey, ez, eA, eB, eC, eD, R, eE, a0 int32
	var eF, eG, b7, b8, a1, eH, b9, eI, eJ, ca, eK, eL, S, eM, eN, cb int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, cc, eX, eY, cd, eZ, ac, ad int32
	var e0, e1, e2, e3, e4, e5, a2, e6, e7, e8, e9, fa, T, E, v, w int32
	var fb, av, fc, fd, fe, ff, fg, aw, fh, fi, fj, ce, cf, cg, fk, fl int32
	var fm, fn, fo, fp, fq, a3, fr, fs, a4, ch, ft, ax, ay, a5, fu, ci int32
	var fv, fw, x, fx, a6, fy, fz, fA, cj, fB, fC, ck, cl, cm, fD, fE int32
	var fF, fG, fH, fI, az, fJ, fK, fL, cn, fM, ae, fN, aA, fO, fP, fQ int32
	var fR, fS, aB, fT, fU, fV, co, cp, cq, fW, fX, fY, fZ, f0, f1, f2 int32
	var a7, f3, f4, a8, cr, f5, aC, aD, a9, f6, cs, f7, f8, y, f9, ba int32
	var ga, gb, gc, ct, gd, ge, cu, cv, cw, gf, gg, gh, gi, gj, gk, aE int32
	var gl, gm, gn, cx, gp, aF, gq, cy, gr, gs, gt, gu, gv, aG, gw, gx int32
	var gy, bb, bc, cz, gz, gA, gB, gC, gD, gE, gF, bd, gG, gH, be, cA int32
	var cB, gI, aH, aI, bf, gJ, cC, gK, gL, z, gM, bg, gN, gO, gP, cD int32
	var gQ, gR, cE, cF, cG, gS, gT, gU, gV, gW, gX, aJ, gY, gZ, g0, cH int32
	var g1, bh, g2, cI, g3, g4, g5, g6, g7, bi, g8, g9, e, cJ, ha, hb int32
	var hc, hd, he, hf, hg, U, hh, bj, hi, hj, cK, cL, bk, hk, cM, hl int32
	var hm, cN, hn, ho, V, hp, hq, cO, hr, hs, ht, hu, hv, hw, hx, hy int32
	var hz, cP, hA, hB, cQ, hC, af, ag, hD, hE, hF, hG, hH, hI, bl, hJ int32
	var hK, hL, hM, hN, i, j, k, l, n, hO, hP, hQ, hR, hS, hT, F int32
	var hU, hV, hW int32
	var cR, hX, hY, aK, bm, hZ, f, bn, aL, h0, bo, G, h1, bp, cS, h float64
	var cT, h2, cU, bq, h3, ah, h4, br, W, h5, H, h6, h7, bs, bt, h8 float64
	var bu, bv, cV, h9, ai, X, bw, r, ia, bx, ib, by, ic, cW, bz, bA float64
	var bB, bC, id, I, ie, ig, bD, bE, ih, bF, bG, cX, ii, aj, Y, cY float64
	var J, o, p float64
	var cZ int64
	ak = 0
	cR = float64(0)
	c0 = m.G1
	if c0 == 2 {
		goto v
	}
	c = l0
	K = l1
	bH = ak
	aK = cR
	bm = cR
	bI = ak
	L = ak
w:
	da = m.G1
	if da == 2 {
		goto x
	}
	g = ak
y:
	dh = m.G1
	if dh == 0 {
		goto z
	}
	aM = bH
	Z = bI
A:
	di = m.G1
	bL = 0
	if base.B2i32(di == bL)|base.B2i32(g == bL) != 0 {
		goto B
	}
	f = bm
C:
	dk = m.G1
	if dk != 0 {
		goto D
	}
	N = base.B2i32(K&1 == 0)
E:
	dl = m.G1
	if dl == 0 {
		goto F
	}
	al = K
	am = N
	aL = aK
	aa = L
G:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(g == 1) != 0 {
		goto H
	}
	s = am
I:
	dq = m.G1
	if dq == 0 {
		goto J
	}
	aP = al
	aQ = aa
K:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 2) != 0 {
		goto L
	}
	bo = aL
M:
	du = m.G1
	if du == 0 {
		J = bo
		goto b
	}
	q = aP
	bT = s
	G = bo
	t = aQ
N:
	dv = m.G1
	if dv != 0 {
		goto O
	}
	ab = base.B2i32(q == 0)
P:
	dw = m.G1
	if dw == 0 {
		goto Q
	}
	u = ab
R:
	dy = m.G1
	if dy == 0 {
		goto S
	}
T:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(g == 3) != 0 {
		goto U
	}
	bp = G
V:
	dB = m.G1
	if dB == 0 {
		J = bp
		goto b
	}
	cS = bp
W:
	dC = m.G1
	if dC == 0 {
		goto X
	}
	aS = q
	ah = cS
Y:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(g == 4) != 0 {
		goto Z
	}
	ao = aS
aa:
	dI = m.G1
	if dI == 0 {
		goto ab
	}
	ap = u
ac:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(g == 5) != 0 {
		goto ad
	}
	br = ah
ae:
	dM = m.G1
	if dM == 0 {
		J = br
		goto b
	}
	C = ao
	P = ap
	W = br
k:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(g == 6) != 0 {
		goto af
	}
	au = c
ag:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(g == 7) != 0 {
		goto ah
	}
	bw = W
ai:
	fa = m.G1
	if fa == 0 {
		J = bw
		goto b
	}
	T = au
	E = C
	v = P
	r = bw
	w = t
g:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(g == 8) != 0 {
		goto aj
	}
	ae = T
ak:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(g == 9) != 0 {
		goto al
	}
	aF = E
am:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(g == 10) != 0 {
		goto an
	}
	bh = ae
ao:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(g == 11) != 0 {
		goto ap
	}
	cY = r
aq:
	J = cY
b:
	hN = m.G1
	if hN == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 36
	c4 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(A)))
	c6 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	hX = *(*float64)(unsafe.Add(a, uint32(A)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	hY = *(*float64)(unsafe.Add(a, uint32(A)+24))
	c8 = *(*int32)(unsafe.Add(a, uint32(A)+32))
	c9 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = c5
	K = c9
	bH = c6
	aK = hX
	bm = hY
	bI = c7
	L = c8
	goto w
a:
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = n
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 4
	hT = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(F))) = i
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(F)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = Z
	*(*float64)(unsafe.Add(a, uint32(F)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = l
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 36
	m.StepsLeft = b
	return float64(0)
x:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	g = dg
	goto y
z:
	bJ = m.G0
	bK = bJ - 16
	m.G0 = bK
	aM = bJ
	Z = bK
	goto A
B:
	m.StepsLeft = b - 1
	hZ = Fn4234(m, c)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		i = c
		j = K
		k = aM
		o = aK
		p = bm
		l = L
		n = 0
		goto a
	}
	f = hZ
	goto C
D:
	N = aM
	goto E
F:
	if N != 0 {
		q = K
		bT = N
		G = aK
		t = L
		goto N
	}
	B = K >> 1
	bn = base.F64_convert_i32_s(B)
	if B == 0 {
		T = c
		E = B
		v = N
		r = bn
		w = L
		goto g
	}
	if base.F64_ne(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		T = c
		E = B
		v = N
		r = bn
		w = L
		goto g
	}
	bM = B >> 31
	dm = *(*int32)(unsafe.Add(a, _consts[44]))
	al = B
	am = dm
	aL = bn
	aa = bM ^ B - bM
	goto G
H:
	an = 1
	m.StepsLeft = b - 1
	do = Fn4174(m, am, an, an)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == an {
		i = c
		j = al
		k = am
		o = aL
		p = f
		l = aa
		n = an
		goto a
	}
	s = do
	goto I
J:
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if aN&16384 != 0 {
		goto as
	}
	dr = *(*int32)(unsafe.Add(a, uint32(s+16)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = aa
	bO = aN
	aO = 1
at:
	*(*int32)(unsafe.Add(a, uint32(s+12))) = aO
	bP = 0
	bQ = base.B2i32(bP <= al)
	if bQ == bP {
		goto au
	}
	bS = bQ
av:
	aP = bS
	aQ = aO
	goto K
as:
	bN = aN&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(s))) = bN
	bO = bN
	aO = aa
	goto at
au:
	bR = bO & -8193
	*(*int32)(unsafe.Add(a, uint32(s))) = bR
	bS = bR
	goto av
L:
	m.StepsLeft = b - 1
	h0 = Fn4266(m, c, s)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		i = c
		j = aP
		k = s
		o = aL
		p = f
		l = aQ
		n = 2
		goto a
	}
	bo = h0
	goto M
O:
	ab = bT
	goto P
Q:
	if ab != 0 {
		C = q
		P = ab
		W = G
		goto k
	}
	if q&2 != 0 {
		C = q
		P = ab
		W = G
		goto k
	}
	dx = *(*int32)(unsafe.Add(a, uint32(q)))
	u = dx&31 - 4
	goto R
S:
	switch u {
	case 0:
		cS = G
		goto W
	default:
		C = q
		P = u
		W = G
		goto k
	case 6:
	}
	goto T
U:
	m.StepsLeft = b - 1
	h1 = Fn4266(m, c, q)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		i = c
		j = q
		k = u
		o = G
		p = f
		l = t
		n = 3
		goto a
	}
	bp = h1
	goto V
X:
	h = *(*float64)(unsafe.Add(a, uint32(q+12)))
	if base.F64_ne(h, h) != 0 {
		J = h
		goto b
	}
	if base.F64_eq(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aw
	}
	bU = base.F64_ne(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000)))
	if bU != 0 {
		T = c
		E = bU
		v = u
		r = h
		w = t
		goto g
	}
	bV = base.F64_eq(h, float64(0))
	if bV != 0 {
		T = c
		E = bV
		v = u
		r = h
		w = t
		goto g
	}
	O = Z + 12
	cZ = base.I64_reinterpret_f64(h)
	bW = 2047
	aR = base.I32_wrap_i64(int64(uint64(cZ)>>52)) & bW
	if aR != bW {
		goto ax
	}
	cU = h
ay:
	bq = cU
l:
	m.StepsLeft = b - 1
	h3 = Fn12606(m, bq, 53)
	a = m.M
	b = m.StepsLeft
	aS = O
	ah = h3
	goto Y
aw:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dD&32 != 0 {
		goto az
	}
	cT = float64(-1)
aA:
	J = base.F64_div(cT, h)
	goto b
az:
	cT = float64(1)
	goto aA
ax:
	if aR != 0 {
		*(*int32)(unsafe.Add(a, uint32(O))) = aR - 1022
		cU = base.F64_reinterpret_i64(cZ&-9218868437227405313 | 4602678819172646912)
		goto ay
	}
	if base.F64_eq(h, float64(0)) == 0 {
		m.StepsLeft = b - 1
		h2 = Fn12589(m, base.F64_mul(h, float64(1.8446744073709552e+19)), O)
		a = m.M
		b = m.StepsLeft
		dE = *(*int32)(unsafe.Add(a, uint32(O)))
		*(*int32)(unsafe.Add(a, uint32(O))) = dE + -64
		bq = h2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	bq = h
	goto l
Z:
	m.StepsLeft = b - 1
	dG = Fn4232(m, ah)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		i = c
		j = aS
		k = u
		o = ah
		p = f
		l = t
		n = 4
		goto a
	}
	ao = dG
	goto aa
ab:
	dJ = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ap = dJ - 53
	goto ac
ad:
	m.StepsLeft = b - 1
	h4 = Fn4267(m, c, ao, ap)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		i = c
		j = ao
		k = ap
		o = ah
		p = f
		l = t
		n = 5
		goto a
	}
	br = h4
	goto ae
af:
	bX = 0
	dO = m.G1
	if dO == 2 {
		goto aB
	}
	aT = c
	aU = C
	aV = 3729
	bY = bX
aC:
	dX = m.G1
	if dX == 2 {
		goto aD
	}
	aW = bX
aE:
	d4 = m.G1
	if d4 == 0 {
		goto aF
	}
	ar = aT
	as = aU
	D = bY
aG:
	d6 = m.G1
	bZ = 0
	if base.B2i32(d6 == bZ)|base.B2i32(aW == bZ) != 0 {
		goto aH
	}
aI:
	d8 = m.G1
	if d8 == 0 {
		goto aJ
	}
	aX = ar
aK:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(aW == 1) != 0 {
		goto aL
	}
	b1 = as
aM:
	ee = m.G1
	if ee == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eo = m.G1
	if eo == 1 {
		i = c
		j = C
		k = P
		o = W
		p = f
		l = t
		n = 6
		goto a
	}
	au = b4
	goto ag
aB:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 16
	dS = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(aq)))
	dU = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	aT = dT
	aU = dU
	aV = dV
	bY = dW
	goto aC
n:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = b3
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(at))) = b2
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = D
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 16
	b4 = 0
	goto m
aD:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	aW = d3
	goto aE
aF:
	d5 = m.G0
	Q = d5 - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aT
	ar = Q + 12
	as = Q + 8
	D = Q
	goto aG
aH:
	b0 = 1
	m.StepsLeft = b - 1
	Fn7386(m, ar, as, b0)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == b0 {
		b2 = ar
		b3 = 0
		goto n
	}
	goto aI
aJ:
	d9 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(D))) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aX = ea
	goto aK
aL:
	aY = 1
	m.StepsLeft = b - 1
	ec = Fn10834(m, aX, aV, aY, D)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == aY {
		b2 = aX
		b3 = aY
		goto n
	}
	b1 = ec
	goto aM
aN:
	m.G0 = D + 16
	b4 = b1
	goto m
ah:
	b5 = 0
	eq = m.G1
	if eq == 2 {
		goto aO
	}
	d = au
	b6 = b5
	H = float64(0)
aP:
	ex = m.G1
	if ex == 2 {
		goto aQ
	}
	R = b5
aR:
	eE = m.G1
	if eE != 0 {
		goto aS
	}
	a0 = base.B2i32(d == 0)
aT:
	eF = m.G1
	if eF == 0 {
		goto aU
	}
	a1 = a0
aV:
	eH = m.G1
	b9 = 0
	if base.B2i32(eH == b9)|base.B2i32(R == b9) != 0 {
		goto aW
	}
aX:
	eJ = m.G1
	if eJ == 0 {
		goto aY
	}
	ca = a1
aZ:
	eK = m.G1
	if eK == 0 {
		goto a0
	}
	S = ca
a1:
	eM = m.G1
	if eM == 0 {
		goto a2
	}
a3:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(R == 1) != 0 {
		goto a4
	}
	bs = H
a5:
	eP = m.G1
	if eP == 0 {
		goto a6
	}
	bt = bs
a7:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(R == 2) != 0 {
		goto a8
	}
	bu = bt
a9:
	eS = m.G1
	if eS == 0 {
		goto ba
	}
	bv = bu
bb:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(R == 3) != 0 {
		goto bc
	}
bd:
	eV = m.G1
	if eV == 0 {
		goto be
	}
	cV = bv
bf:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(R == 4) != 0 {
		goto bg
	}
	cd = d
bh:
	eZ = m.G1
	if eZ == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e9 = m.G1
	if e9 == 1 {
		i = au
		j = C
		k = P
		o = W
		p = f
		l = t
		n = 7
		goto a
	}
	bw = X
	goto ai
aO:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 16
	eu = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(aZ)))
	h5 = *(*float64)(unsafe.Add(a, uint32(aZ)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	d = ev
	b6 = ew
	H = h5
	goto aP
e:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = ad
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = d
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = ac
	*(*float64)(unsafe.Add(a, uint32(a2)+8)) = ai
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 16
	X = float64(0)
	goto c
aQ:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	R = eD
	goto aR
aS:
	a0 = b6
	goto aT
aU:
	if a0 == 0 {
		goto bj
	}
bk:
	b7 = 0
	b8 = base.B2i32(d&1 == b7)
	if b8 == b7 {
		goto bl
	}
	a1 = b8
	goto aV
bj:
	eG = base.B2i32(d&3 == 0)
	if d&3 == 0 {
		ca = eG
		goto aZ
	}
	goto bk
bl:
	X = base.F64_convert_i32_s(d >> 1)
	goto c
aW:
	m.StepsLeft = b - 1
	Fn5098(m, d, 25187701)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		ac = a1
		ai = H
		ad = 0
		goto e
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	eL = *(*int32)(unsafe.Add(a, uint32(d)))
	S = eL&31 - 4
	goto a1
a2:
	switch S {
	case 0:
		goto bm
	case 1:
		bv = H
		goto bb
	default:
		cV = H
		goto bf
	case 6:
	case 11:
		bt = H
		goto a7
	}
	goto a3
bm:
	h6 = *(*float64)(unsafe.Add(a, uint32(d+12)))
	X = h6
	goto c
a4:
	m.StepsLeft = b - 1
	h7 = Fn4233(m, d)
	a = m.M
	b = m.StepsLeft
	cb = 1
	eO = m.G1
	if eO == cb {
		ac = S
		ai = H
		ad = cb
		goto e
	}
	bs = h7
	goto a5
a6:
	X = bs
	goto c
a8:
	m.StepsLeft = b - 1
	h8 = Fn7645(m, d)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		ac = S
		ai = bt
		ad = 2
		goto e
	}
	bu = h8
	goto a9
ba:
	X = bu
	goto c
bc:
	m.StepsLeft = b - 1
	Fn5098(m, d, 25187701)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		ac = S
		ai = bv
		ad = 3
		goto e
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	cc = 4
	m.StepsLeft = b - 1
	eX = Fn7622(m, d, cc, 25187701, 3505)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		ac = S
		ai = cV
		ad = cc
		goto e
	}
	cd = eX
	goto bh
bi:
	h9 = *(*float64)(unsafe.Add(a, uint32(cd+12)))
	X = h9
	goto c
aj:
	av = 0
	fc = m.G1
	if fc == 2 {
		goto bn
	}
	bx = f
	ce = av
	cf = av
	cg = av
bo:
	fk = m.G1
	if fk == 2 {
		goto bp
	}
	a3 = av
bq:
	fr = m.G1
	if fr == 0 {
		goto br
	}
	ax = ce
	ay = cf
	a5 = cg
bs:
	fu = m.G1
	ci = 0
	if base.B2i32(fu == ci)|base.B2i32(a3 == ci) != 0 {
		goto bt
	}
	x = ax
bu:
	fx = m.G1
	if fx == 0 {
		goto bv
	}
	a6 = ay
bw:
	fy = m.G1
	if fy == 0 {
		goto bx
	}
by:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(a3 == 1) != 0 {
		goto bz
	}
h:
	fC = m.G1
	if fC == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fM = m.G1
	if fM == 1 {
		i = T
		j = E
		k = v
		o = r
		p = f
		l = w
		n = 8
		goto a
	}
	ae = cn
	goto ak
bn:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 20
	fg = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fg)))
	ia = *(*float64)(unsafe.Add(a, uint32(aw)))
	fh = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	bx = ia
	ce = fj
	cf = fh
	cg = fi
	goto bo
p:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = cm
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*float64)(unsafe.Add(a, uint32(az))) = bx
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = a5
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 20
	cn = 0
	goto o
bp:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	a3 = fq
	goto bq
br:
	fs = m.G0
	a4 = fs - 16
	m.G0 = a4
	m.StepsLeft = b - 1
	ch = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = ch
	ft = *(*int32)(unsafe.Add(a, _consts[45]))
	ax = ch
	ay = ft
	a5 = a4
	goto bs
bt:
	m.StepsLeft = b - 1
	fv = Fn5601(m, ax, ay, 4, 20)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		ck = ax
		cl = ay
		cm = 0
		goto p
	}
	x = fv
	goto bu
bv:
	*(*float64)(unsafe.Add(a, uint32(x+12))) = bx
	a6 = base.B2i32(x == 0)
	goto bw
bx:
	if a6 != 0 {
		goto h
	}
	if x&3 != 0 {
		goto h
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if fz&8 != 0 {
		goto h
	}
	goto by
bz:
	m.StepsLeft = b - 1
	Fn10560(m, x)
	a = m.M
	b = m.StepsLeft
	cj = 1
	fB = m.G1
	if fB == cj {
		ck = x
		cl = a6
		cm = cj
		goto p
	}
	goto h
bA:
	m.G0 = a5 + 16
	cn = x
	goto o
al:
	aA = 0
	fO = m.G1
	if fO == 2 {
		goto bB
	}
	by = r
	co = aA
	cp = aA
	cq = aA
bC:
	fW = m.G1
	if fW == 2 {
		goto bD
	}
	a7 = aA
bE:
	f3 = m.G1
	if f3 == 0 {
		goto bF
	}
	aC = co
	aD = cp
	a9 = cq
bG:
	f6 = m.G1
	cs = 0
	if base.B2i32(f6 == cs)|base.B2i32(a7 == cs) != 0 {
		goto bH
	}
	y = aC
bI:
	f9 = m.G1
	if f9 == 0 {
		goto bJ
	}
	ba = aD
bK:
	ga = m.G1
	if ga == 0 {
		goto bL
	}
bM:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(a7 == 1) != 0 {
		goto bN
	}
i:
	ge = m.G1
	if ge == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gp = m.G1
	if gp == 1 {
		i = ae
		j = E
		k = v
		o = r
		p = f
		l = w
		n = 9
		goto a
	}
	aF = cx
	goto am
bB:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 20
	fS = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(fS)))
	ib = *(*float64)(unsafe.Add(a, uint32(aB)))
	fT = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	fV = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	by = ib
	co = fV
	cp = fT
	cq = fU
	goto bC
r:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = cw
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*float64)(unsafe.Add(a, uint32(aE))) = by
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = cv
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = a9
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 20
	cx = 0
	goto q
bD:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	a7 = f2
	goto bE
bF:
	f4 = m.G0
	a8 = f4 - 16
	m.G0 = a8
	m.StepsLeft = b - 1
	cr = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = cr
	f5 = *(*int32)(unsafe.Add(a, _consts[45]))
	aC = cr
	aD = f5
	a9 = a8
	goto bG
bH:
	m.StepsLeft = b - 1
	f7 = Fn5601(m, aC, aD, 4, 20)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		cu = aC
		cv = aD
		cw = 0
		goto r
	}
	y = f7
	goto bI
bJ:
	*(*float64)(unsafe.Add(a, uint32(y+12))) = by
	ba = base.B2i32(y == 0)
	goto bK
bL:
	if ba != 0 {
		goto i
	}
	if y&3 != 0 {
		goto i
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if gb&8 != 0 {
		goto i
	}
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn10560(m, y)
	a = m.M
	b = m.StepsLeft
	ct = 1
	gd = m.G1
	if gd == ct {
		cu = y
		cv = ba
		cw = ct
		goto r
	}
	goto i
bO:
	m.G0 = a9 + 16
	cx = y
	goto q
an:
	cy = 0
	gr = m.G1
	if gr == 2 {
		goto bP
	}
	bb = ae
	bc = aF
	cW = float64(0)
	cz = cy
bQ:
	gz = m.G1
	if gz == 2 {
		goto bR
	}
	bd = cy
bS:
	gG = m.G1
	if gG == 0 {
		goto bT
	}
	aH = bb
	aI = bc
	bC = cW
	bf = cz
bU:
	gJ = m.G1
	cC = 0
	if base.B2i32(gJ == cC)|base.B2i32(bd == cC) != 0 {
		goto bV
	}
	z = aI
bW:
	gM = m.G1
	if gM == 0 {
		goto bX
	}
	bg = aH
bY:
	gN = m.G1
	if gN == 0 {
		goto bZ
	}
b0:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(bd == 1) != 0 {
		goto b1
	}
j:
	gR = m.G1
	if gR == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	g1 = m.G1
	if g1 == 1 {
		i = ae
		j = aF
		k = v
		o = r
		p = f
		l = w
		n = 10
		goto a
	}
	bh = cH
	goto ao
bP:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 20
	gv = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(aG)))
	ic = *(*float64)(unsafe.Add(a, uint32(aG)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	gy = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	bb = gw
	bc = gy
	cW = ic
	cz = gx
	goto bQ
t:
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = cG
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 4
	gX = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cE
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = cF
	*(*float64)(unsafe.Add(a, uint32(aJ)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = bf
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 20
	cH = 0
	goto s
bR:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	bd = gF
	goto bS
bT:
	gH = m.G0
	be = gH - 16
	m.G0 = be
	cA = 12
	bz = *(*float64)(unsafe.Add(a, uint32(bb+cA)))
	bA = *(*float64)(unsafe.Add(a, uint32(bc+cA)))
	if base.F64_ne(bA, float64(0)) != 0 {
		goto b3
	}
	if base.F64_eq(bz, float64(0)) != 0 {
		bB = math.Float64frombits(uint64(0x7ff8000000000000))
		goto u
	}
	bB = base.F64_mul(base.F64_mul(bz, base.F64_copysign(float64(1), bA)), math.Float64frombits(uint64(0x7ff0000000000000)))
u:
	m.StepsLeft = b - 1
	cB = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = cB
	gI = *(*int32)(unsafe.Add(a, _consts[45]))
	aH = cB
	aI = gI
	bC = bB
	bf = be
	goto bU
b3:
	bB = base.F64_div(bz, bA)
	goto u
bV:
	m.StepsLeft = b - 1
	gK = Fn5601(m, aH, aI, 4, 20)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		cE = aH
		cF = aI
		cG = 0
		goto t
	}
	z = gK
	goto bW
bX:
	*(*float64)(unsafe.Add(a, uint32(z+12))) = bC
	bg = base.B2i32(z == 0)
	goto bY
bZ:
	if bg != 0 {
		goto j
	}
	if z&3 != 0 {
		goto j
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if gO&8 != 0 {
		goto j
	}
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn10560(m, z)
	a = m.M
	b = m.StepsLeft
	cD = 1
	gQ = m.G1
	if gQ == cD {
		cE = bg
		cF = z
		cG = cD
		goto t
	}
	goto j
b2:
	m.G0 = bf + 16
	cH = z
	goto s
ap:
	cI = 0
	g3 = m.G1
	if g3 == 2 {
		goto b4
	}
	e = bh
	cJ = cI
	I = float64(0)
b5:
	ha = m.G1
	if ha == 2 {
		goto b6
	}
	U = cI
b7:
	hh = m.G1
	if hh != 0 {
		goto b8
	}
	bj = base.B2i32(e == 0)
b9:
	hi = m.G1
	if hi == 0 {
		goto ca
	}
	bk = bj
cb:
	hk = m.G1
	cM = 0
	if base.B2i32(hk == cM)|base.B2i32(U == cM) != 0 {
		goto cc
	}
cd:
	hm = m.G1
	if hm == 0 {
		goto ce
	}
	cN = bk
cf:
	hn = m.G1
	if hn == 0 {
		goto cg
	}
	V = cN
ch:
	hp = m.G1
	if hp == 0 {
		goto ci
	}
cj:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(U == 1) != 0 {
		goto ck
	}
	bD = I
cl:
	hs = m.G1
	if hs == 0 {
		goto cm
	}
	bE = bD
cn:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(U == 2) != 0 {
		goto co
	}
	bF = bE
cp:
	hv = m.G1
	if hv == 0 {
		goto cq
	}
	bG = bF
cr:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(U == 3) != 0 {
		goto cs
	}
ct:
	hy = m.G1
	if hy == 0 {
		goto cu
	}
	cX = bG
cv:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(U == 4) != 0 {
		goto cw
	}
	cQ = e
cx:
	hC = m.G1
	if hC == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	hM = m.G1
	if hM == 1 {
		i = bh
		j = aF
		k = v
		o = r
		p = f
		l = w
		n = 11
		goto a
	}
	cY = Y
	goto aq
b4:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 16
	g7 = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(g7)))
	g8 = *(*int32)(unsafe.Add(a, uint32(bi)))
	id = *(*float64)(unsafe.Add(a, uint32(bi)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	e = g8
	cJ = g9
	I = id
	goto b5
f:
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = ag
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 4
	hI = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = e
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = af
	*(*float64)(unsafe.Add(a, uint32(bl)+8)) = aj
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 16
	Y = float64(0)
	goto d
b6:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	U = hg
	goto b7
b8:
	bj = cJ
	goto b9
ca:
	if bj == 0 {
		goto cz
	}
cA:
	cK = 0
	cL = base.B2i32(e&1 == cK)
	if cL == cK {
		goto cB
	}
	bk = cL
	goto cb
cz:
	hj = base.B2i32(e&3 == 0)
	if e&3 == 0 {
		cN = hj
		goto cf
	}
	goto cA
cB:
	Y = base.F64_convert_i32_s(e >> 1)
	goto d
cc:
	m.StepsLeft = b - 1
	Fn5098(m, e, 25187701)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		af = bk
		aj = I
		ag = 0
		goto f
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	ho = *(*int32)(unsafe.Add(a, uint32(e)))
	V = ho&31 - 4
	goto ch
ci:
	switch V {
	case 0:
		goto cC
	case 1:
		bG = I
		goto cr
	default:
		cX = I
		goto cv
	case 6:
	case 11:
		bE = I
		goto cn
	}
	goto cj
cC:
	ie = *(*float64)(unsafe.Add(a, uint32(e+12)))
	Y = ie
	goto d
ck:
	m.StepsLeft = b - 1
	ig = Fn4233(m, e)
	a = m.M
	b = m.StepsLeft
	cO = 1
	hr = m.G1
	if hr == cO {
		af = V
		aj = I
		ag = cO
		goto f
	}
	bD = ig
	goto cl
cm:
	Y = bD
	goto d
co:
	m.StepsLeft = b - 1
	ih = Fn7645(m, e)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		af = V
		aj = bE
		ag = 2
		goto f
	}
	bF = ih
	goto cp
cq:
	Y = bF
	goto d
cs:
	m.StepsLeft = b - 1
	Fn5098(m, e, 25187701)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		af = V
		aj = bG
		ag = 3
		goto f
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	cP = 4
	m.StepsLeft = b - 1
	hA = Fn7622(m, e, cP, 25187701, 3505)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		af = V
		aj = cX
		ag = cP
		goto f
	}
	cQ = hA
	goto cx
cy:
	ii = *(*float64)(unsafe.Add(a, uint32(cQ+12)))
	Y = ii
	goto d
ar:
	m.G0 = Z + 16
	m.StepsLeft = b
	return J
}
func Fn4412(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ct, cu, cv, cw, cx, j, cy, cz, cA, cB, cC, cD, cE, cF, e int32
	var be, aF, U, V, bf, aG, aH, cG, cH, cI, cJ, cK, cL, cM, k, cN int32
	var bg, bh, aI, n, cO, bi, z, cP, cQ, cR, cS, cT, G, cU, cV, cW int32
	var cX, cY, bj, bk, bl, aJ, W, cZ, c0, c1, c2, c3, c4, c5, X, c6 int32
	var c7, bm, c8, c9, H, Y, Z, da, bn, db, bo, dc, dd, aK, de, aa int32
	var df, bp, ab, dg, dh, bq, di, I, dj, br, bs, aL, aM, dk, dl, dm int32
	var bt, dn, bu, do, aN, aO, aP, aQ, dp, dq, dr, ds, dt, du, J, dv int32
	var dw, dx, bv, dy, f, dz, bw, o, ac, p, dA, dB, ad, bx, aR, aS int32
	var dC, by, dD, dE, dF, dG, dH, bz, dI, dJ, ae, bA, dK, dL, dM, dN int32
	var dO, dP, dQ, aT, dR, dS, K, dT, bB, dU, bC, dV, dW, aU, dX, aV int32
	var dY, dZ, bD, d0, bE, d1, bF, bG, d2, d3, d4, d5, d6, d7, bH, d8 int32
	var d9, ea, bI, bJ, eb, bK, L, N, d, ec, aW, ed, ee, bL, c, bM int32
	var aX, af, O, ef, eg, aY, eh, aZ, bN, bO, a0, A, ei, a1, ej, ek int32
	var el, em, en, bP, eo, ep, bQ, bR, eq, er, es, et, eu, ev, ew, bS int32
	var ex, ey, bT, ez, ag, ah, eA, eB, bU, ai, eC, bV, eD, eE, bW, a2 int32
	var eF, eG, eH, eI, eJ, eK, eL, bX, eM, eN, eO, bY, eP, g, eQ, eR int32
	var eS, eT, bZ, B, aj, eU, ak, eV, eW, al, P, Q, eX, eY, eZ, am int32
	var e0, b0, e1, b1, b2, C, an, ao, ap, e2, b3, b4, b5, b6, aq, D int32
	var q, ar, e3, e4, as, e5, b7, e6, e7, b8, at, a3, e8, e9, fa, b9 int32
	var ca, a4, fb, fc, a5, fd, a6, cb, cc, a7, E, fe, a8, ff, fg, fh int32
	var fi, fj, cd, fk, fl, ce, cf, fm, fn, fo, fp, fq, fr, fs, cg, ft int32
	var fu, ch, fv, au, av, fw, fx, ci, aw, fy, cj, fz, fA, ck, a9, fB int32
	var fC, fD, fE, fF, fG, fH, cl, fI, fJ, fK, cm, fL, h, fM, fN, fO int32
	var fP, cn, F, ax, fQ, ay, fR, fS, az, R, S, fT, fU, fV, aA, fW int32
	var co, fX, cp, cq, T, aB, aC, aD, cr, fY, cs, ba, bb, bc, bd, fZ int32
	var aE, f0, f1, r, s, t, u, v, w, x, y, f2, f3, f4, f5, f6 int32
	var f7, l, f8, f9, ga int32
	i = 0
	ct = m.G1
	if ct == 2 {
		goto r
	}
	e = l0
	be = i
	aF = i
	U = i
	V = i
	bf = i
	aG = i
	aH = i
s:
	cG = m.G1
	if cG == 2 {
		goto t
	}
	k = i
u:
	cN = m.G1
	if cN == 0 {
		goto v
	}
	aI = be
	n = bf
w:
	cO = m.G1
	bi = 0
	if base.B2i32(cO == bi)|base.B2i32(k == bi) != 0 {
		goto x
	}
	f = aH
y:
	dz = m.G1
	if dz == 0 {
		goto z
	}
	o = aI
	ac = aF
	p = aG
A:
	dA = m.G1
	if dA == 0 {
		goto B
	}
	aR = o
	aS = ac
C:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(k == 1) != 0 {
		goto D
	}
	bK = p
E:
	L = aR
	N = aS
	d = bK
b:
	ec = m.G1
	if ec != 0 {
		goto F
	}
	aW = base.B2i32(e == 0)
G:
	ed = m.G1
	if ed == 0 {
		goto H
	}
	bL = aW
I:
	c = e
	bM = bL
	aX = N
	af = U
	O = V
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = m.G1
	if ef == 0 {
		goto K
	}
	aY = bM
L:
	eh = m.G1
	if eh == 0 {
		goto M
	}
	a0 = aY
	A = aX
N:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(k == 2) != 0 {
		goto O
	}
	g = af
P:
	eQ = m.G1
	if eQ == 0 {
		goto Q
	}
	B = a0
	aj = O
R:
	eU = m.G1
	if eU == 0 {
		goto S
	}
	al = A
	P = g
	Q = aj
T:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(k == 3) != 0 {
		goto U
	}
	am = al
V:
	e0 = m.G1
	if e0 == 0 {
		goto W
	}
	b1 = B
	b2 = am
X:
	C = b1
	an = b2
	ao = P
	ap = Q
d:
	e2 = m.G1
	if e2 != 0 {
		goto Y
	}
	b3 = c + 16
	if C != 0 {
		goto Z
	}
	b4 = b3
aa:
	b5 = b3
	b6 = b4
ab:
	aq = b5
	D = ao
	q = ap
	ar = b6
g:
	e3 = m.G1
	if e3 == 0 {
		goto ac
	}
	as = ar
ad:
	e5 = m.G1
	if e5 == 0 {
		goto ae
	}
	at = as
	a3 = aq
af:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(k == 4) != 0 {
		goto ag
	}
	b9 = at
ah:
	ca = b9
	a4 = a3
ai:
	fb = m.G1
	if fb == 0 {
		goto aj
	}
	a5 = ca
ak:
	fd = m.G1
	if fd == 0 {
		goto al
	}
	a7 = a5
	E = a4
am:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(k == 5) != 0 {
		goto an
	}
	h = D
ao:
	fM = m.G1
	if fM == 0 {
		goto ap
	}
	F = a7
	ax = q
aq:
	fQ = m.G1
	if fQ == 0 {
		goto ar
	}
	az = E
	R = h
	S = ax
as:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(k == 6) != 0 {
		goto at
	}
	aA = az
au:
	fW = m.G1
	if fW == 0 {
		goto av
	}
	cp = F
	cq = aA
aw:
	T = cp
	aB = cq
	aC = R
	aD = S
e:
	if T != 0 {
		goto ax
	}
	cr = c + 16
ay:
	fY = m.G1
	if fY != 0 {
		goto az
	}
	cs = cr
aA:
	ba = aB
	bb = aC
	bc = aD
	bd = cs
h:
	fZ = m.G1
	if fZ == 0 {
		goto aB
	}
c:
	f1 = m.G1
	if f1 == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 32
	cx = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	cz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = cy
	be = cF
	aF = cz
	U = cA
	V = cB
	bf = cC
	aG = cD
	aH = cE
	goto s
a:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = y
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = x
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 32
	m.StepsLeft = b
	return 0
t:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	k = cM
	goto u
v:
	bg = m.G0
	bh = bg - 16
	m.G0 = bh
	aI = bg
	n = bh
	goto w
x:
	z = 0
	cP = m.G1
	if cP == 2 {
		goto aD
	}
	bj = z
	bk = z
	bl = z
	aJ = z
	W = z
aE:
	cZ = m.G1
	if cZ == 2 {
		goto aF
	}
	X = z
aG:
	c6 = m.G1
	if c6 == 0 {
		goto aH
	}
	H = bj
	Y = bk
	Z = bl
aI:
	da = m.G1
	if Y != 0 {
		goto aJ
	}
	bn = 1
aK:
	if bn != 0 {
		goto aL
	}
	aa = H
aM:
	df = m.G1
	if df == 0 {
		goto aN
	}
	ab = Y
aO:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(X == 1) != 0 {
		goto aP
	}
	I = aa
aQ:
	dj = m.G1
	if dj == 0 {
		goto aR
	}
	aL = ab
	aM = W
aS:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(X == 2) != 0 {
		goto aT
	}
	bt = aJ
aU:
	dn = m.G1
	if dn == 0 {
		goto aV
	}
aW:
	bu = I
aX:
	do = m.G1
	if do == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dy = m.G1
	if dy == 1 {
		r = e
		s = aI
		t = aF
		u = U
		v = V
		w = aG
		x = aH
		y = 0
		goto a
	}
	f = bv
	goto y
aD:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 20
	cT = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(G)))
	cV = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(G)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bj = cU
	bk = cY
	bl = cV
	aJ = cX
	W = cW
	goto aE
f:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = aQ
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aN
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aJ
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 20
	bv = 0
	goto i
aF:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	X = c5
	goto aG
aH:
	c7 = m.G0
	bm = c7 - 16
	m.G0 = bm
	c8 = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	c9 = Fn5755(m, 24)
	a = m.M
	b = m.StepsLeft
	H = c8
	Y = base.B2i32(c9 == 0)
	Z = bm
	goto aI
aJ:
	bn = da
	goto aK
aL:
	db = m.G1
	bo = 0
	if base.B2i32(db == bo)|base.B2i32(X == bo) != 0 {
		goto aZ
	}
	aK = H
a0:
	de = m.G1
	if de == 0 {
		bu = aK
		goto aX
	}
	aa = aK
	goto aM
aZ:
	m.StepsLeft = b - 1
	dc = Fn5602(m, H, 8199, 24)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		aN = H
		aO = Y
		aP = W
		aQ = 0
		goto f
	}
	aK = dc
	goto a0
aN:
	m.StepsLeft = b - 1
	bp = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bp
	ab = bp
	goto aO
aP:
	m.StepsLeft = b - 1
	dh = Fn5601(m, ab, aa, 7, 24)
	a = m.M
	b = m.StepsLeft
	bq = 1
	di = m.G1
	if di == bq {
		aN = aa
		aO = ab
		aP = W
		aQ = bq
		goto f
	}
	I = dh
	goto aQ
aR:
	br = I + 20
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = I + 12
	*(*int64)(unsafe.Add(a, uint32(bs))) = 0
	aL = br
	aM = bs
	goto aS
aT:
	m.StepsLeft = b - 1
	dl = Fn5699(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		aN = I
		aO = aL
		aP = aM
		aQ = 2
		goto f
	}
	bt = dl
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	*(*int32)(unsafe.Add(a, uint32(aL))) = bt
	goto aW
aY:
	m.G0 = Z + 16
	bv = bu
	goto i
z:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	o = bw
	ac = base.B2i32(bw&31 != 3)
	p = 2
	goto A
B:
	if ac != 0 {
		L = o
		N = ac
		d = p
		goto b
	}
	dB = base.B2i32(e == 0)
	if e == 0 {
		L = o
		N = dB
		d = p
		goto b
	}
	ad = e & 3
	if ad != 0 {
		L = o
		N = ad
		d = p
		goto b
	}
	bx = base.B2i32(o&8192 == 0)
	if o&8192 == 0 {
		L = bx
		N = ad
		d = p
		goto b
	}
	aR = bx
	aS = ad
	goto C
D:
	by = 0
	dD = m.G1
	if dD == 2 {
		goto a1
	}
	ae = e
	bA = by
a2:
	dK = m.G1
	if dK == 2 {
		goto a3
	}
	aT = by
a4:
	dR = m.G1
	if dR == 0 {
		goto a5
	}
	K = bA
a6:
	dT = m.G1
	if K != 0 {
		goto a7
	}
	bB = 1
a8:
	if bB != 0 {
		goto a9
	}
	aV = K
ba:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(aT == 1) != 0 {
		goto bb
	}
	bE = ae
bc:
	d1 = m.G1
	if d1 == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bJ = 1
	eb = m.G1
	if eb == bJ {
		r = e
		s = aR
		t = aS
		u = U
		v = V
		w = p
		x = f
		y = bJ
		goto a
	}
	bK = bI
	goto E
a1:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 8
	dH = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(bz)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	ae = dI
	bA = dJ
	goto a2
k:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = bG
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ae
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = bF
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 8
	bI = 0
	goto j
a3:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	aT = dQ
	goto a4
a5:
	dS = *(*int32)(unsafe.Add(a, _consts[46]))
	K = dS
	goto a6
a7:
	bB = dT
	goto a8
a9:
	dU = m.G1
	bC = 0
	if base.B2i32(dU == bC)|base.B2i32(aT == bC) != 0 {
		goto be
	}
	aU = K
bf:
	dX = m.G1
	if dX == 0 {
		goto bg
	}
bh:
	aV = aU
	goto ba
be:
	m.StepsLeft = b - 1
	dV = Fn9946(m, 25302458, 17)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		bF = K
		bG = 0
		goto k
	}
	aU = dV
	goto bf
bg:
	*(*int32)(unsafe.Add(a, _consts[46])) = aU
	goto bh
bb:
	m.StepsLeft = b - 1
	dZ = Fn10646(m, ae, aV)
	a = m.M
	b = m.StepsLeft
	bD = 1
	d0 = m.G1
	if d0 == bD {
		bF = aV
		bG = bD
		goto k
	}
	bE = dZ
	goto bc
bd:
	bI = bE
	goto j
F:
	aW = L
	goto G
H:
	if aW != 0 {
		goto c
	}
	ee = base.B2i32(e == d)
	if e == d {
		goto c
	}
	bL = ee
	goto I
K:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aY = base.B2i32(eg&1 == 0)
	goto L
M:
	if aY == 0 {
		goto bi
	}
	bO = aX
bj:
	aq = bO
	D = af
	q = O
	ar = c + 16
	goto g
bk:
	a0 = bN
	A = aZ
	goto N
bi:
	aZ = c + 96
	bN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if bN != 0 {
		goto bk
	}
	bO = aZ
	goto bj
O:
	a1 = 0
	ej = m.G1
	if ej == 2 {
		goto bl
	}
	bQ = a1
	bR = a1
bm:
	eq = m.G1
	if eq == 2 {
		goto bn
	}
	bS = a1
bo:
	ex = m.G1
	if ex == 0 {
		goto bp
	}
	ag = bQ
	ah = bR
bq:
	eA = m.G1
	if eA == 0 {
		goto br
	}
	ai = ag
bs:
	eC = m.G1
	bV = 0
	if base.B2i32(eC == bV)|base.B2i32(bS == bV) != 0 {
		goto bt
	}
	bW = ai
bu:
	a2 = bW
l:
	eF = m.G1
	if eF == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eP = m.G1
	if eP == 1 {
		r = c
		s = a0
		t = A
		u = af
		v = O
		w = d
		x = f
		y = 2
		goto a
	}
	g = bY
	goto P
bl:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 8
	en = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(bP)))
	ep = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	bQ = eo
	bR = ep
	goto bm
bw:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = ai
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = ah
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 8
	bY = 0
	goto m
bn:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	bS = ew
	goto bo
bp:
	ey = m.G0
	bT = ey - 16
	m.G0 = bT
	ez = *(*int32)(unsafe.Add(a, _consts[47]))
	ag = ez
	ah = bT
	goto bq
br:
	if ag == 0 {
		goto bx
	}
	eB = *(*int32)(unsafe.Add(a, _consts[48]))
	if eB == 0 {
		a2 = ag
		goto l
	}
	m.StepsLeft = b - 1
	bU = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = bU
	ai = bU
	goto bs
bx:
	a2 = 28490368
	goto l
bt:
	m.StepsLeft = b - 1
	eD = Fn11147(m, ai)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		goto bw
	}
	bW = eD
	goto bu
bv:
	m.G0 = ah + 16
	bY = a2
	goto m
Q:
	if g == 0 {
		goto n
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(g+72))))
	if eR != 0 {
		goto n
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(g+73))))
	if eS == 0 {
		aq = A
		D = g
		q = O
		ar = c + 16
		goto g
	}
n:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bZ = 0
	B = bZ
	aj = base.B2i32(eT&1 == bZ)
	goto R
S:
	if aj != 0 {
		C = B
		an = A
		ao = g
		ap = aj
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(A)))
	eV = base.B2i32(ak == 0)
	if ak == 0 {
		C = B
		an = ak
		ao = g
		ap = eV
		goto d
	}
	eW = *(*int32)(unsafe.Add(a, uint32(g)))
	al = ak
	P = eW
	Q = n + 8
	goto T
U:
	m.StepsLeft = b - 1
	eY = Fn9383(m, al, P, Q)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		r = c
		s = B
		t = al
		u = P
		v = Q
		w = d
		x = f
		y = 3
		goto a
	}
	am = eY
	goto V
W:
	b0 = base.B2i32(am == 0)
	if am == 0 {
		C = B
		an = b0
		ao = P
		ap = Q
		goto d
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b1 = e1
	b2 = b0
	goto X
Y:
	b5 = an
	b6 = C
	goto ab
Z:
	b4 = C
	goto aa
ac:
	e4 = *(*int32)(unsafe.Add(a, uint32(ar+44)))
	as = base.B2i32(e4 != c)
	goto ad
ae:
	if as != 0 {
		ca = as
		a4 = aq
		goto ai
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	e6 = base.B2i32(b7&31 != 28)
	if b7&31 != 28 {
		goto by
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	b8 = e7
bz:
	at = b8
	a3 = e6
	goto af
by:
	b8 = c
	goto bz
ag:
	m.StepsLeft = b - 1
	e9 = Fn3984(m, f, at)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		r = c
		s = at
		t = a3
		u = D
		v = q
		w = d
		x = f
		y = 4
		goto a
	}
	b9 = e9
	goto ah
aj:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	a5 = base.B2i32(fc&1 == 0)
	goto ak
al:
	if a5 == 0 {
		goto bA
	}
	cc = a4
bB:
	ba = cc
	bb = D
	bc = q
	bd = c + 16
	goto h
bC:
	a7 = cb
	E = a6
	goto am
bA:
	a6 = c + 96
	cb = *(*int32)(unsafe.Add(a, uint32(a6)))
	if cb != 0 {
		goto bC
	}
	cc = a6
	goto bB
an:
	a8 = 0
	ff = m.G1
	if ff == 2 {
		goto bD
	}
	ce = a8
	cf = a8
bE:
	fm = m.G1
	if fm == 2 {
		goto bF
	}
	cg = a8
bG:
	ft = m.G1
	if ft == 0 {
		goto bH
	}
	au = ce
	av = cf
bI:
	fw = m.G1
	if fw == 0 {
		goto bJ
	}
	aw = au
bK:
	fy = m.G1
	cj = 0
	if base.B2i32(fy == cj)|base.B2i32(cg == cj) != 0 {
		goto bL
	}
	ck = aw
bM:
	a9 = ck
o:
	fB = m.G1
	if fB == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fL = m.G1
	if fL == 1 {
		r = c
		s = a7
		t = E
		u = D
		v = q
		w = d
		x = f
		y = 5
		goto a
	}
	h = cm
	goto ao
bD:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 8
	fj = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(cd)))
	fl = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	ce = fk
	cf = fl
	goto bE
bO:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = 0
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aw
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = av
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 8
	cm = 0
	goto p
bF:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	cg = fs
	goto bG
bH:
	fu = m.G0
	ch = fu - 16
	m.G0 = ch
	fv = *(*int32)(unsafe.Add(a, _consts[47]))
	au = fv
	av = ch
	goto bI
bJ:
	if au == 0 {
		goto bP
	}
	fx = *(*int32)(unsafe.Add(a, _consts[48]))
	if fx == 0 {
		a9 = au
		goto o
	}
	m.StepsLeft = b - 1
	ci = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = ci
	aw = ci
	goto bK
bP:
	a9 = 28490368
	goto o
bL:
	m.StepsLeft = b - 1
	fz = Fn11147(m, aw)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		goto bO
	}
	ck = fz
	goto bM
bN:
	m.G0 = av + 16
	cm = a9
	goto p
ap:
	if h == 0 {
		goto q
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(h+72))))
	if fN != 0 {
		goto q
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(h+73))))
	if fO == 0 {
		ba = E
		bb = h
		bc = q
		bd = c + 16
		goto h
	}
q:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cn = 0
	F = cn
	ax = base.B2i32(fP&1 == cn)
	goto aq
ar:
	if ax != 0 {
		T = F
		aB = E
		aC = h
		aD = ax
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	fR = base.B2i32(ay == 0)
	if ay == 0 {
		T = F
		aB = ay
		aC = h
		aD = fR
		goto e
	}
	fS = *(*int32)(unsafe.Add(a, uint32(h)))
	az = ay
	R = fS
	S = n + 12
	goto as
at:
	m.StepsLeft = b - 1
	fU = Fn9383(m, az, R, S)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		r = c
		s = F
		t = az
		u = R
		v = S
		w = d
		x = f
		y = 6
		goto a
	}
	aA = fU
	goto au
av:
	co = base.B2i32(aA == 0)
	if aA == 0 {
		T = F
		aB = co
		aC = R
		aD = S
		goto e
	}
	fX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cp = fX
	cq = co
	goto aw
ax:
	cr = T
	goto ay
az:
	cs = c
	goto aA
aB:
	aE = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	if aE == 0 {
		goto c
	}
	f0 = base.B2i32(aE != d)
	if aE != d {
		c = aE
		bM = f0
		aX = ba
		af = bb
		O = bc
		goto J
	}
	goto c
aC:
	m.G0 = n + 16
	m.StepsLeft = b
	return f
}
func Fn4813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, aG, aH, aI, aJ, aK, h, aL, aM, aN, aO, aP, aQ, aR, aS, d int32
	var N, f, e, ak, al, v, i, aT, aU, aV, aW, aX, aY, aZ, g, a0 int32
	var a1, am, t, y, a2, an, a3, H, O, P, Q, R, a4, ao, a5, z int32
	var A, B, a6, a7, ap, a8, u, a9, S, ba, T, U, bb, aq, ar, V int32
	var w, C, bc, as, bd, be, b, bf, bg, bh, at, W, bi, j, X, bj int32
	var au, av, D, E, F, G, bk, bl, I, bm, bn, bo, aw, Y, Z, aa int32
	var ab, bp, bq, J, br, bs, bt, ax, ac, ad, ae, af, bu, bv, K, bw int32
	var bx, by, ay, ag, ah, ai, aj, bz, bA, L, bB, bC, bD, az, aA, aB int32
	var aC, aD, aE, bE, bF, bG, k, l, n, o, p, q, r, bH, bI, bJ int32
	var bK, bL, bM, s, bN, bO, bP int32
	var aF int64
	x = 0
	aG = m.G1
	if aG == 2 {
		goto d
	}
	d = l0
	N = l1
	f = l2
	e = l3
	ak = x
	al = x
	v = x
	i = x
e:
	aT = m.G1
	if aT == 2 {
		goto f
	}
	g = x
g:
	a0 = m.G1
	if a0 == 0 {
		goto h
	}
	t = ak
	y = al
i:
	a2 = m.G1
	if a2 == 0 {
		goto j
	}
	Q = t
	R = v
k:
	a4 = m.G1
	ao = 0
	if base.B2i32(a4 == ao)|base.B2i32(g == ao) != 0 {
		goto l
	}
m:
	z = e
	A = Q
	B = R
c:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
	u = i
o:
	a9 = m.G1
	if a9 == 0 {
		goto p
	}
	V = z
	w = A
	C = B
q:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	b = V
s:
	bf = m.G1
	if bf == 0 {
		goto t
	}
	D = b
	E = w
	F = C
	G = u
b:
	bk = m.G1
	if bk == 0 {
		goto u
	}
	I = d
v:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(g == 3) != 0 {
		goto w
	}
x:
	bo = m.G1
	if bo == 0 {
		goto y
	}
	aw = I
	Y = D
	Z = E
	aa = F
	ab = G
z:
	bp = m.G1
	if bp == 0 {
		goto A
	}
	J = aw
B:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(g == 4) != 0 {
		goto C
	}
D:
	bt = m.G1
	if bt == 0 {
		goto E
	}
	ax = J
	ac = Y
	ad = Z
	ae = aa
	af = ab
F:
	bu = m.G1
	if bu == 0 {
		goto G
	}
	K = ax
H:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 5) != 0 {
		goto I
	}
J:
	by = m.G1
	if by == 0 {
		goto K
	}
	ay = K
	ag = ac
	ah = ad
	ai = ae
	aj = af
L:
	bz = m.G1
	if bz == 0 {
		goto M
	}
	L = ay
N:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 6) != 0 {
		goto O
	}
P:
	bD = m.G1
	if bD == 0 {
		goto Q
	}
	az = L
	aA = f
	aB = ag
	aC = ah
	aD = ai
	aE = aj
R:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(g == 7) != 0 {
		goto S
	}
T:
	bG = m.G1
	if bG == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 32
	aK = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = aL
	N = aS
	f = aM
	e = aN
	ak = aO
	al = aP
	v = aQ
	i = aR
	goto e
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = r
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = q
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 32
	m.StepsLeft = c
	return 0
f:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	g = aZ
	goto g
h:
	a1 = m.G0
	am = a1 - 16
	m.G0 = am
	t = e - 2
	y = am
	goto i
j:
	switch t {
	case 0:
		z = e
		A = t
		B = v
		goto c
	default:
	case 4, 8:
		goto V
	}
	if e == 0 {
		D = e
		E = t
		F = v
		G = i
		goto b
	}
	if e&3 != 0 {
		D = e
		E = t
		F = v
		G = i
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	O = base.B2i32(H&31 != 8)
	if H&31 != 8 {
		D = e
		E = H
		F = O
		G = i
		goto b
	}
	P = H & 2048
	if P != 0 {
		aw = d
		Y = e
		Z = P
		aa = O
		ab = i
		goto z
	}
	Q = P
	R = O
	goto k
V:
	an = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = an
	a3 = *(*int32)(unsafe.Add(a, uint32(an+60)))
	z = a3
	A = t
	B = v
	goto c
l:
	m.StepsLeft = c - 1
	Fn5944(m, e, 2325, 10)
	a = m.M
	c = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		k = d
		l = f
		n = e
		o = Q
		p = R
		q = i
		r = 0
		goto a
	}
	goto m
n:
	m.StepsLeft = c - 1
	a7 = Fn7590(m, z)
	a = m.M
	c = m.StepsLeft
	ap = 1
	a8 = m.G1
	if a8 == ap {
		k = d
		l = f
		n = z
		o = A
		p = B
		q = i
		r = ap
		goto a
	}
	u = a7
	goto o
p:
	S = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = S
	ba = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if ba != 0 {
		ax = d
		ac = S
		ad = A
		ae = B
		af = u
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(S+28)))
	U = T + 24
	bb = *(*int32)(unsafe.Add(a, uint32(U)))
	aq = *(*int32)(unsafe.Add(a, uint32(bb+12)))
	ar = base.B2i32(aq == 0)
	if aq == 0 {
		ay = d
		ag = ar
		ah = T
		ai = U
		aj = u
		goto L
	}
	V = ar
	w = T
	C = U
	goto q
r:
	as = 1
	m.StepsLeft = c - 1
	bd = Fn5614(m, as, 262448)
	a = m.M
	c = m.StepsLeft
	be = m.G1
	if be == as {
		k = d
		l = f
		n = V
		o = w
		p = C
		q = u
		r = 2
		goto a
	}
	b = bd
	goto s
t:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))))
	bh = bg&231 | f<<3
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = uint8(bh)
	at = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	W = b + 48
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	base.MemoryCopy(m, W, bi, int32(98440))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	m.StepsLeft = c - 1
	j = Fn12694(m, at, 12)
	a = m.M
	c = m.StepsLeft
	if j == 0 {
		az = d
		aA = j
		aB = b
		aC = w
		aD = C
		aE = u
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 0
	X = *(*int32)(unsafe.Add(a, _consts[51]))
	if X != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, _consts[51])) = j
	*(*int32)(unsafe.Add(a, uint32(j+8))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = j
	bj = *(*int32)(unsafe.Add(a, uint32(w+12)))
	au = bj + 280
	aF = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	*(*int64)(unsafe.Add(a, uint32(au))) = aF + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(W))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+56))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+20))) = b
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = 28498880
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	m.G0 = y + 16
	m.StepsLeft = c
	return d
W:
	*(*int32)(unsafe.Add(a, uint32(X+4))) = j
	goto X
u:
	bl = *(*int32)(unsafe.Add(a, _consts[57]))
	I = bl
	goto v
w:
	m.StepsLeft = c - 1
	Fn5036(m, I, 25247231, 0)
	a = m.M
	c = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		k = I
		l = f
		n = D
		o = E
		p = F
		q = G
		r = 3
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bq = *(*int32)(unsafe.Add(a, _consts[58]))
	J = bq
	goto B
C:
	m.StepsLeft = c - 1
	Fn5036(m, J, 25234897, 0)
	a = m.M
	c = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		k = J
		l = f
		n = Y
		o = Z
		p = aa
		q = ab
		r = 4
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	K = bv
	goto H
I:
	m.StepsLeft = c - 1
	Fn5036(m, K, 25279959, 0)
	a = m.M
	c = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		k = K
		l = f
		n = ac
		o = ad
		p = ae
		q = af
		r = 5
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bA = *(*int32)(unsafe.Add(a, _consts[59]))
	L = bA
	goto N
O:
	m.StepsLeft = c - 1
	Fn5036(m, L, 25293564, 0)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		k = L
		l = f
		n = ag
		o = ah
		p = ai
		q = aj
		r = 6
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = c - 1
	Fn5587(m)
	a = m.M
	c = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		k = az
		l = aA
		n = aB
		o = aC
		p = aD
		q = aE
		r = 7
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, c3, c4, c5, c6, c7, B, c8, c9, da, db, dc, o, p, d, bG int32
	var aF, dd, de, df, dg, dh, di, dj, c, dk, V, dl, bH, dm, dn, bI int32
	var aG, bJ, do, dp, bK, C, W, dq, bL, dr, bM, aH, ds, dt, du, dv int32
	var dw, bN, dx, dy, t, bO, dz, dA, dB, dC, dD, dE, dF, aI, dG, bP int32
	var X, bQ, dH, Y, dI, bR, dJ, dK, aJ, dL, D, bS, dM, dN, aK, dO int32
	var dP, bT, dQ, bU, dR, bV, bW, bX, dS, dT, dU, dV, dW, dX, bY, dY int32
	var dZ, d0, aL, d1, aM, d2, Z, bZ, b0, b1, E, aa, ab, d3, aN, d4 int32
	var d5, d6, d7, d8, ac, d9, ea, eb, ec, q, ad, b2, aO, ed, ee, ef int32
	var eg, eh, ei, ej, aP, ek, el, ae, em, b3, en, eo, n, ep, aQ, eq int32
	var er, b4, es, et, b5, eu, b6, b7, b8, ev, ew, ex, ey, ez, eA, af int32
	var eB, eC, eD, aR, b9, eE, aS, eF, F, ca, aT, cb, eG, cc, cd, ce int32
	var cf, aU, aV, aW, aX, eH, u, eI, eJ, eK, eL, eM, G, eN, eO, eP int32
	var eQ, eR, cg, ch, ci, aY, ag, eS, eT, eU, eV, eW, eX, eY, ah, eZ int32
	var e0, cj, e1, e2, H, ai, aj, e3, ck, e4, cl, e5, e6, aZ, e7, ak int32
	var e8, cm, al, e9, fa, cn, fb, I, fc, co, cp, a0, a1, fd, fe, ff int32
	var cq, fg, cr, fh, a2, a3, a4, a5, fi, fj, fk, fl, fm, fn, J, fo int32
	var fp, fq, cs, fr, ct, cu, j, v, l, fs, cv, ft, a6, fu, cw, am int32
	var an, K, fv, cx, fw, fx, fy, fz, cy, ao, fA, fB, cz, cA, a7, r int32
	var w, fC, ap, a8, a9, fD, fE, fF, cB, fG, cC, fH, aq, ar, fI, x int32
	var fJ, fK, fL, fM, fN, y, fO, fP, fQ, fR, fS, fT, k, cD, cE, as int32
	var ba, at, fU, fV, fW, fX, fY, fZ, f0, bb, f1, bc, f2, cF, cG, au int32
	var bd, f3, be, bf, bg, cH, f4, L, av, aw, ax, ay, f5, cI, f6, f7 int32
	var bh, f8, bi, bj, bk, bl, bm, f9, ga, cJ, gb, cK, az, gc, cL, cM int32
	var cN, cO, cP, cQ, gd, ge, gf, gg, gh, gi, z, gj, gk, gl, cR, gm int32
	var s, gn, aA, gp, bn, bo, gq, gr, bp, gs, aB, bq, br, bs, gt, cS int32
	var gu, gv, gw, gx, gy, bt, gz, gA, gB, aC, bu, bv, gC, gD, gE, gF int32
	var gG, gH, gI, bw, gJ, cT, gK, gL, bx, gM, cU, gN, gO, cV, cW, gP int32
	var gQ, gR, gS, gT, gU, by, gV, gW, gX, gY, gZ, bz, N, O, A, g0 int32
	var g1, g2, aD, g3, g4, g5, aE, g6, g7, g8, g9, ha, hb, hc, hd, bA int32
	var he, hf, hg, hh, hi, hj, hk, hl, cX, hm, hn, ho, hp, hq, hr, hs int32
	var cY, ht, hu, hv, hw, hx, hy, hz, P, Q, R, S, hA, hB, hC, bB int32
	var bC, bD, bE, hD, hE, hF, cZ, c0, c1, c2, hG, hH, bF, hI, hJ, hK int32
	var e, f, g, h, i, hL, hM, hN, hO, hP, hQ, T, hR, hS, hT int32
	U = 0
	c3 = m.G1
	if c3 == 2 {
		goto p
	}
	o = l0
	p = l1
	d = l2
	bG = U
	aF = U
q:
	dd = m.G1
	if dd == 2 {
		goto r
	}
	c = U
s:
	dk = m.G1
	if dk != 0 {
		goto t
	}
	V = base.B2i32(o <= 0)
u:
	dl = m.G1
	if dl == 0 {
		goto v
	}
	bK = U
	C = V
	W = aF
w:
	dq = m.G1
	bL = 0
	if bK&base.B2i32(dq == bL) == bL {
		goto x
	}
	E = o
	aa = C
	ab = W
y:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(c == 1) != 0 {
		goto z
	}
	aS = p
A:
	eF = m.G1
	if eF == 0 {
		cu = E
		j = aS
		v = aa
		l = ab
		goto B
	}
	F = E
	ca = aS
	aT = aa
	cb = ab
C:
	eG = m.G1
	if eG == 0 {
		goto D
	}
	ce = ca
	cf = cb
E:
	aU = F
	aV = ce
	aW = aT
	aX = cf
F:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(c == 2) != 0 {
		goto G
	}
	ct = aV
H:
	cu = aU
	j = ct
	v = aW
	l = aX
B:
	fs = m.G1
	if fs == 0 {
		goto I
	}
	an = cu
	K = v
J:
	fv = m.G1
	if K != 0 {
		goto K
	}
	cx = 1
L:
	if cx != 0 {
		goto M
	}
	ao = an
N:
	fA = m.G1
	if fA == 0 {
		goto O
	}
	a7 = ao
	r = K
	w = l
P:
	fC = m.G1
	if fC == 0 {
		goto Q
	}
	a9 = a7
R:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(c == 4) != 0 {
		goto S
	}
T:
	fF = m.G1
	if fF == 0 {
		goto U
	}
	cB = a9
V:
	fG = m.G1
	if fG == 0 {
		goto W
	}
	ar = cB
X:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(c == 5) != 0 {
		goto Y
	}
	s = w
Z:
	gn = m.G1
	if gn == 0 {
		goto aa
	}
	aA = ar
ab:
	gp = m.G1
	if gp == 0 {
		goto ac
	}
	bo = aA
ad:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(c == 6) != 0 {
		goto ae
	}
af:
	bp = bo
h:
	gs = m.G1
	if gs == 0 {
		goto ag
	}
	aB = bp
	bq = j
	br = r
	bs = s
ah:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(c == 7) != 0 {
		goto ai
	}
aj:
	gZ = m.G1
	if gZ == 0 {
		goto ak
	}
	bz = aB
	N = bq
	O = br
	A = bs
al:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(c == 8) != 0 {
		goto am
	}
	aD = bz
an:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(c == 9) != 0 {
		goto ao
	}
	aE = aD
ap:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(c == 10) != 0 {
		goto aq
	}
ar:
	hz = m.G1
	if hz == 0 {
		goto as
	}
	P = aE
	Q = N
	R = O
	S = A
b:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(c == 11) != 0 {
		goto at
	}
au:
	hC = m.G1
	if hC == 0 {
		goto av
	}
	bB = P
	bC = Q
	bD = R
	bE = S
aw:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(c == 12) != 0 {
		goto ax
	}
ay:
	hF = m.G1
	if hF == 0 {
		goto az
	}
	cZ = bB
	c0 = bC
	c1 = bD
	c2 = bE
aA:
	hG = m.G1
	if hG == 0 {
		goto aB
	}
	bF = cZ
aC:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(c == 13) != 0 {
		goto aD
	}
aE:
	hK = m.G1
	if hK == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 20
	c7 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(B)))
	c9 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	da = *(*int32)(unsafe.Add(a, uint32(B)+8))
	db = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(B)+16))
	o = c8
	p = c9
	d = da
	bG = dc
	aF = db
	goto q
a:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = i
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = e
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = g
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 20
	m.StepsLeft = b
	return 0
r:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	c = dj
	goto s
t:
	V = bG
	goto u
v:
	if V != 0 {
		F = o
		ca = p
		aT = V
		cb = aF
		goto C
	}
	bH = 2
	dm = *(*int32)(unsafe.Add(a, uint32(o<<(uint(bH)%32)+p-4)))
	dn = m.G0
	bI = 16
	aG = dn - bI
	m.G0 = aG
	m.StepsLeft = b - 1
	bJ = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bJ
	do = *(*int32)(unsafe.Add(a, uint32(bJ+8)))
	m.StepsLeft = b - 1
	dp = Fn10780(m, do)
	a = m.M
	b = m.StepsLeft
	m.G0 = aG + bI
	bK = base.B2i32(dp == 0)
	C = dm
	W = bH
	goto w
x:
	dr = m.G1
	bM = 0
	if base.B2i32(dr == bM)|base.B2i32(c == bM) != 0 {
		goto aG
	}
	aM = W
aH:
	d2 = m.G1
	if d2 == 0 {
		goto aI
	}
	b0 = o
	b1 = C
aJ:
	E = b0
	aa = b1
	ab = aM
	goto y
aG:
	aH = 0
	ds = m.G1
	if ds == 2 {
		goto aK
	}
	t = C
	bO = aH
aL:
	dz = m.G1
	if dz == 2 {
		goto aM
	}
	aI = aH
aN:
	dG = m.G1
	if dG == 0 {
		goto aO
	}
	X = bO
	bQ = aH
aP:
	dH = m.G1
	if dH == 0 {
		goto aQ
	}
	Y = X
aR:
	dI = m.G1
	bR = 0
	if base.B2i32(dI == bR)|base.B2i32(aI == bR) != 0 {
		goto aS
	}
	aJ = t
aT:
	dL = m.G1
	if dL == 0 {
		goto aU
	}
	D = aJ
	bS = Y
aV:
	dM = m.G1
	if dM == 0 {
		goto aW
	}
	aK = bS
aX:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(aI == 1) != 0 {
		goto aY
	}
	bU = D
aZ:
	dR = m.G1
	if dR == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d1 = m.G1
	if d1 == 1 {
		e = o
		f = p
		g = C
		h = W
		i = 0
		goto a
	}
	aM = aL
	goto aH
aK:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 8
	dw = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(bN)))
	dy = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	t = dx
	bO = dy
	goto aL
i:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bX
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bV
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = bW
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 8
	aL = 0
	goto c
aM:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	aI = dF
	goto aN
aO:
	bP = *(*int32)(unsafe.Add(a, uint32(t)))
	X = bP
	bQ = bP & 32768
	goto aP
aQ:
	if bQ != 0 {
		D = t
		bS = X
		goto aV
	}
	Y = int32(uint32(X)>>16) & 15
	goto aR
aS:
	m.StepsLeft = b - 1
	dJ = Fn5956(m, t, Y)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		bV = t
		bW = Y
		bX = 0
		goto i
	}
	aJ = dJ
	goto aT
aU:
	aL = aJ
	goto c
aW:
	dN = *(*int32)(unsafe.Add(a, uint32(D+28)))
	aK = dN
	goto aX
aY:
	m.StepsLeft = b - 1
	dP = Fn5956(m, D, aK)
	a = m.M
	b = m.StepsLeft
	bT = 1
	dQ = m.G1
	if dQ == bT {
		bV = D
		bW = aK
		bX = bT
		goto i
	}
	bU = dP
	goto aZ
a0:
	aL = bU
	goto c
aI:
	Z = o - 1
	bZ = base.B2i32(Z == 0)
	if Z == 0 {
		aU = Z
		aV = p
		aW = bZ
		aX = aM
		goto F
	}
	b0 = Z
	b1 = bZ
	goto aJ
z:
	aN = 0
	d4 = m.G1
	if d4 == 2 {
		goto a1
	}
	q = E
	ad = p
	b2 = aN
	aO = aN
a2:
	ed = m.G1
	if ed == 2 {
		goto a3
	}
	aP = aN
a4:
	ek = m.G1
	if ek == 0 {
		goto a5
	}
	ae = b2
a6:
	em = m.G1
	b3 = 0
	if base.B2i32(em == b3)|base.B2i32(aP == b3) != 0 {
		goto a7
	}
	n = ae
a8:
	ep = m.G1
	if ep != 0 {
		goto a9
	}
	aQ = base.B2i32(q <= 0)
ba:
	eq = m.G1
	if eq == 0 {
		goto bb
	}
bc:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(aP == 1) != 0 {
		goto bd
	}
be:
	et = m.G1
	if et == 0 {
		goto bf
	}
d:
	eu = m.G1
	if eu == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b9 = 1
	eE = m.G1
	if eE == b9 {
		e = E
		f = p
		g = aa
		h = ab
		i = b9
		goto a
	}
	aS = aR
	goto A
a1:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 16
	d8 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ea = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	q = d9
	ad = ec
	b2 = ea
	aO = eb
	goto a2
j:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = b8
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(af))) = q
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = b7
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 16
	aR = 0
	goto e
a3:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	aP = ej
	goto a4
a5:
	el = *(*int32)(unsafe.Add(a, _consts[17]))
	ae = el
	goto a6
a7:
	m.StepsLeft = b - 1
	en = Fn3964(m, ae, q)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		b6 = ae
		b7 = aO
		b8 = 0
		goto j
	}
	n = en
	goto a8
a9:
	aQ = aO
	goto ba
bb:
	if aQ != 0 {
		goto d
	}
	if ad == 0 {
		goto d
	}
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn3968(m, n, 0, q, ad, n)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	es = m.G1
	if es == b4 {
		b6 = n
		b7 = aQ
		b8 = b4
		goto j
	}
	goto be
bf:
	b5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if b5&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(n+12))) = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = b5&-4161537 | q<<15
	aR = n
	goto e
bg:
	aR = n
	goto e
D:
	cc = 2
	cd = base.B2i32(F < 0)
	if F < 0 {
		aB = F
		bq = cd
		br = aT
		bs = cc
		goto ah
	}
	ce = cd
	cf = cc
	goto E
G:
	u = 0
	eI = m.G1
	if eI == 2 {
		goto bh
	}
	cg = u
	ch = u
	ci = u
	aY = u
	ag = u
bi:
	eS = m.G1
	if eS == 2 {
		goto bj
	}
	ah = u
bk:
	eZ = m.G1
	if eZ == 0 {
		goto bl
	}
	H = cg
	ai = ch
	aj = ci
bm:
	e3 = m.G1
	if ai != 0 {
		goto bn
	}
	ck = 1
bo:
	if ck != 0 {
		goto bp
	}
	ak = H
bq:
	e8 = m.G1
	if e8 == 0 {
		goto br
	}
	al = ai
bs:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(ah == 1) != 0 {
		goto bt
	}
	I = ak
bu:
	fc = m.G1
	if fc == 0 {
		goto bv
	}
	a0 = al
	a1 = ag
bw:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(ah == 2) != 0 {
		goto bx
	}
	cq = aY
by:
	fg = m.G1
	if fg == 0 {
		goto bz
	}
bA:
	cr = I
bB:
	fh = m.G1
	if fh == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fr = m.G1
	if fr == 1 {
		e = aU
		f = aV
		g = aW
		h = aX
		i = 2
		goto a
	}
	ct = cs
	goto H
bh:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 20
	eM = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(G)))
	eO = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(G)+16))
	eR = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cg = eN
	ch = eR
	ci = eO
	aY = eQ
	ag = eP
	goto bi
f:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = a5
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(J))) = a2
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aY
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 20
	cs = 0
	goto k
bj:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	ah = eY
	goto bk
bl:
	e0 = m.G0
	cj = e0 - 16
	m.G0 = cj
	e1 = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	e2 = Fn5755(m, 24)
	a = m.M
	b = m.StepsLeft
	H = e1
	ai = base.B2i32(e2 == 0)
	aj = cj
	goto bm
bn:
	ck = e3
	goto bo
bp:
	e4 = m.G1
	cl = 0
	if base.B2i32(e4 == cl)|base.B2i32(ah == cl) != 0 {
		goto bD
	}
	aZ = H
bE:
	e7 = m.G1
	if e7 == 0 {
		cr = aZ
		goto bB
	}
	ak = aZ
	goto bq
bD:
	m.StepsLeft = b - 1
	e5 = Fn5602(m, H, 8199, 24)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		a2 = H
		a3 = ai
		a4 = ag
		a5 = 0
		goto f
	}
	aZ = e5
	goto bE
br:
	m.StepsLeft = b - 1
	cm = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = cm
	al = cm
	goto bs
bt:
	m.StepsLeft = b - 1
	fa = Fn5601(m, al, ak, 7, 24)
	a = m.M
	b = m.StepsLeft
	cn = 1
	fb = m.G1
	if fb == cn {
		a2 = ak
		a3 = al
		a4 = ag
		a5 = cn
		goto f
	}
	I = fa
	goto bu
bv:
	co = I + 20
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = I + 12
	*(*int64)(unsafe.Add(a, uint32(cp))) = 0
	a0 = co
	a1 = cp
	goto bw
bx:
	m.StepsLeft = b - 1
	fe = Fn5699(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		a2 = I
		a3 = a0
		a4 = a1
		a5 = 2
		goto f
	}
	cq = fe
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	*(*int32)(unsafe.Add(a, uint32(a0))) = cq
	goto bA
bC:
	m.G0 = aj + 16
	cs = cr
	goto k
I:
	if l != 2 {
		goto bF
	}
bG:
	fu = base.B2i32(d == 0)
	if d == 0 {
		P = fu
		Q = j
		R = v
		S = l
		goto b
	}
	cw = d & 3
	if cw != 0 {
		P = cw
		Q = j
		R = v
		S = l
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if am&2048 != 0 {
		P = am
		Q = j
		R = v
		S = l
		goto b
	}
	an = am
	K = base.B2i32(am&16415 != 16389)
	goto J
bF:
	cv = *(*int32)(unsafe.Add(a, uint32(l)))
	if cv&32768 == 0 {
		goto bH
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l+28)))
	a6 = ft
bI:
	if a6 != 0 {
		bz = a6
		N = j
		O = v
		A = l
		goto al
	}
	goto bG
bH:
	a6 = int32(uint32(cv)>>16) & 15
	goto bI
K:
	cx = fv
	goto L
M:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(c == 3) != 0 {
		goto bJ
	}
bK:
	fy = m.G1
	if fy != 0 {
		goto bL
	}
	fz = *(*int32)(unsafe.Add(a, uint32(d)))
	cy = fz
bM:
	ao = cy
	goto N
bJ:
	m.StepsLeft = b - 1
	Fn9517(m, d)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		e = an
		f = j
		g = K
		h = l
		i = 3
		goto a
	}
	goto bK
bL:
	cy = an
	goto bM
O:
	fB = base.B2i32(ao&31 != 12)
	if ao&31 != 12 {
		bB = fB
		bC = j
		bD = K
		bE = l
		goto aw
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cA = cz & -2
	a7 = cA
	r = cA
	w = cz
	goto P
Q:
	ap = a7
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap == 27747876 {
		cB = ap
		goto V
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ap+52)))
	if a8 != 0 {
		ap = a8
		goto bN
	}
	a9 = a8
	goto R
S:
	m.StepsLeft = b - 1
	Fn5076(m, r, 27747876)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		e = a9
		f = j
		g = r
		h = w
		i = 4
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	cC = d + 20
	if w&1 == 0 {
		goto bO
	}
	aq = cC
bP:
	if aq == 0 {
		cZ = aq
		c0 = j
		c1 = r
		c2 = w
		goto aA
	}
	ar = aq
	goto X
bO:
	fH = *(*int32)(unsafe.Add(a, uint32(cC)))
	aq = fH
	goto bP
Y:
	x = 0
	fJ = m.G1
	if fJ == 2 {
		goto bQ
	}
	k = j
	cD = x
	cE = x
	as = x
	ba = x
	at = x
bR:
	fU = m.G1
	if fU == 2 {
		goto bS
	}
	bb = x
bT:
	f1 = m.G1
	if f1 != 0 {
		goto bU
	}
	bc = base.B2i32(k == 0)
bV:
	f2 = m.G1
	if f2 == 0 {
		goto bW
	}
	au = bc
	bd = cE
bX:
	f3 = m.G1
	if f3 == 0 {
		goto bY
	}
	L = au
	av = bd
	aw = as
	ax = ba
	ay = at
bZ:
	f5 = m.G1
	cI = 0
	if base.B2i32(f5 == cI)|base.B2i32(bb == cI) != 0 {
		goto b0
	}
	bh = av
b1:
	f8 = m.G1
	if f8 == 0 {
		goto b2
	}
b3:
	bi = L
	bj = bh
	bk = aw
	bl = ax
	bm = ay
l:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(bb == 1) != 0 {
		goto b4
	}
	cK = k
b5:
	az = cK
g:
	gc = m.G1
	if gc == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gm = m.G1
	if gm == 1 {
		e = ar
		f = j
		g = r
		h = w
		i = 5
		goto a
	}
	s = cR
	goto Z
bQ:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 24
	fN = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fN)))
	fO = *(*int32)(unsafe.Add(a, uint32(y)))
	fP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fR = *(*int32)(unsafe.Add(a, uint32(y)+20))
	fS = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	k = fO
	cD = fT
	cE = fS
	as = fP
	ba = fQ
	at = fR
	goto bR
n:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = cQ
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = cM
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = cN
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = cO
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = cP
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 24
	cR = 0
	goto m
bS:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	bb = f0
	goto bT
bU:
	bc = cD
	goto bV
bW:
	if bc != 0 {
		az = k
		goto g
	}
	if k&3 != 0 {
		az = k
		goto g
	}
	cF = *(*int32)(unsafe.Add(a, uint32(k)))
	cG = cF & 2048
	if cG != 0 {
		az = k
		goto g
	}
	au = cF & 16789504
	bd = cG
	goto bX
bY:
	if au != 0 {
		bi = au
		bj = bd
		bk = as
		bl = ba
		bm = at
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(k+12)))
	bf = k + 16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bg <= be {
		bi = be
		bj = bg
		bk = as
		bl = bf
		bm = at
		goto l
	}
	cH = k + 20
	f4 = *(*int32)(unsafe.Add(a, uint32(cH)))
	L = be
	av = bg
	aw = f4
	ax = bf
	ay = cH
	goto bZ
b0:
	m.StepsLeft = b - 1
	f6 = Fn5798(m, aw, L, 4, av)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		cL = L
		cM = av
		cN = aw
		cO = ax
		cP = ay
		cQ = 0
		goto n
	}
	bh = f6
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(ax))) = L
	*(*int32)(unsafe.Add(a, uint32(ay))) = bh
	goto b3
b4:
	m.StepsLeft = b - 1
	ga = Fn7602(m, k)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	gb = m.G1
	if gb == cJ {
		cL = bi
		cM = bj
		cN = bk
		cO = bl
		cP = bm
		cQ = cJ
		goto n
	}
	cK = ga
	goto b5
b6:
	cR = az
	goto m
aa:
	*(*int32)(unsafe.Add(a, uint32(ar))) = s
	aA = base.B2i32(s == 0)
	goto ab
ac:
	if aA != 0 {
		bp = aA
		goto h
	}
	bn = s & 3
	if bn != 0 {
		bp = bn
		goto h
	}
	bo = bn
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5606(m, d, s)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		e = bo
		f = j
		g = r
		h = s
		i = 6
		goto a
	}
	goto af
ag:
	m.StepsLeft = b
	return d
ai:
	cS = 0
	gu = m.G1
	if gu == 2 {
		goto b7
	}
	aC = aB
	bu = cS
	bv = -1
b8:
	gC = m.G1
	if gC == 2 {
		goto b9
	}
	bw = cS
ca:
	gJ = m.G1
	cT = 0
	if base.B2i32(gJ == cT)|base.B2i32(bw == cT) != 0 {
		goto cb
	}
	bx = aC
cc:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(bw == 1) != 0 {
		goto cd
	}
ce:
	gO = m.G1
	if gO == 0 {
		goto cf
	}
cg:
	gY = m.G1
	if gY == 1 {
		e = aB
		f = bq
		g = br
		h = bs
		i = 7
		goto a
	}
	goto aj
b7:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 12
	gy = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = *(*int32)(unsafe.Add(a, uint32(bt)))
	gA = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	aC = gz
	bu = gA
	bv = gB
	goto b8
o:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = cW
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(by))) = cV
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = bv
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 12
	goto cg
b9:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	bw = gI
	goto ca
cb:
	m.StepsLeft = b - 1
	gK = Fn10800(m, aC, bu, bv)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		cV = aC
		cW = 0
		goto o
	}
	bx = gK
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn5210(m, bx)
	a = m.M
	b = m.StepsLeft
	cU = 1
	gN = m.G1
	if gN == cU {
		cV = bx
		cW = cU
		goto o
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.StepsLeft = b - 1
	g1 = Fn6001(m, A)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		e = bz
		f = N
		g = O
		h = A
		i = 8
		goto a
	}
	aD = g1
	goto an
ao:
	m.StepsLeft = b - 1
	g4 = Fn4451(m, 25226791, aD)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		e = aD
		f = N
		g = O
		h = A
		i = 9
		goto a
	}
	aE = g4
	goto ap
aq:
	g7 = m.G1
	if g7 == 2 {
		goto ch
	}
	bA = aE
ci:
	he = m.G1
	hf = m.G1
	if hf == 2 {
		goto cj
	}
	cX = 0
ck:
	if base.B2i32(he == 0)|base.B2i32(cX == 0) != 0 {
		goto cl
	}
cm:
	hn = m.G1
	if hn == 0 {
		goto cn
	}
co:
	hy = m.G1
	if hy == 1 {
		e = aE
		f = N
		g = O
		h = A
		i = 10
		goto a
	}
	goto ar
ch:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 4
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	bA = hd
	goto ci
cp:
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = 0
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	cY = 4
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + cY
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = bA
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + cY
	goto co
cj:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	cX = hl
	goto ck
cl:
	m.StepsLeft = b - 1
	Fn5234(m, bA, 6, 10)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		goto cp
	}
	goto cm
cn:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.StepsLeft = b - 1
	Fn5180(m, d)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		e = P
		f = Q
		g = R
		h = S
		i = 11
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn5077(m, d, 25185982)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		e = bB
		f = bC
		g = bD
		h = bE
		i = 12
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	hH = *(*int32)(unsafe.Add(a, _consts[14]))
	bF = hH
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5036(m, bF, 25185970, 0)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		e = bF
		f = c0
		g = c1
		h = c2
		i = 13
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aL, bS, bT, bU, bV, bW, v, bX, bY, bZ, b0, b1, b2, i, j, al int32
	var am, an, aM, b3, b4, b5, b6, b7, b8, b9, g, ca, cb, d, k, cc int32
	var ao, cd, aN, aO, aP, aQ, ce, cf, cg, ap, aq, e, t, c, ch, aR int32
	var ci, cj, w, ck, cl, aS, cm, cn, co, cp, cq, aT, cr, cs, P, aU int32
	var ct, cu, ar, cv, cw, cx, cy, cz, cA, cB, cC, aV, cD, cE, aW, cF int32
	var cG, cH, cI, cJ, cK, cL, aX, cM, cN, cO, aY, aZ, cP, Q, cQ, a0 int32
	var cR, f, cS, D, cT, cU, cV, cW, cX, R, cY, cZ, c0, c1, E, a1 int32
	var a2, a3, c2, c3, c4, c5, c6, c7, c8, a4, c9, da, a5, a6, a7, a8 int32
	var db, a9, ba, bb, dc, dd, de, as, bc, at, au, av, bd, be, aw, df int32
	var bf, dg, dh, di, dj, dk, dl, dm, dn, S, do, dp, dq, bg, dr, h int32
	var ds, dt, du, dv, dw, T, l, dx, F, dy, dz, dA, dB, dC, x, dD int32
	var dE, dF, dG, dH, dI, y, G, bh, bi, bj, bk, dJ, dK, dL, dM, dN int32
	var dO, dP, ax, dQ, bl, bm, ay, bn, U, bo, H, dR, dS, dT, V, dU int32
	var dV, dW, W, dX, dY, X, dZ, bp, bq, d0, d1, br, d2, bs, bt, d3 int32
	var bu, d4, d5, d6, bv, Y, d7, d8, bw, bx, d9, ea, eb, ec, ed, ee int32
	var z, ef, eg, eh, ei, ej, ek, by, bz, bA, bB, el, bC, Z, em, en int32
	var eo, aa, A, ep, eq, er, ab, es, bD, bE, et, eu, ac, ev, ew, ex int32
	var ey, ez, ad, ae, af, eA, eB, eC, az, eD, bF, aA, bG, eE, eF, bH int32
	var eG, aB, aC, bI, eH, I, J, ag, ah, ai, eI, eJ, eK, aD, eL, eM int32
	var bJ, bK, K, L, N, B, u, eN, eO, aj, eP, aE, eQ, bL, aF, aG int32
	var bM, eR, O, eS, eT, ak, eU, aH, eV, eW, aI, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, aJ, e5, e6, e7, e8, e9, fa, fb, bN, fc, bO, fd, aK int32
	var fe, bP, bQ, ff, fg, fh, fi, fj, fk, fl, bR, fm, fn, fo, fp, fq int32
	var fr, fs, ft, fu, n, o, p, q, r, s, fv, fw, fx, fy, fz, fA int32
	var C, fB, fC, fD int32
	_ = d0
	aL = 0
	bS = m.G1
	if bS == 2 {
		goto j
	}
	i = l0
	j = l1
	al = l2
	am = l3
	an = l4
	aM = aL
k:
	b3 = m.G1
	if b3 == 2 {
		goto l
	}
	g = aL
m:
	ca = m.G1
	if ca == 0 {
		goto n
	}
	aq = al
	e = am
	t = an
	c = aM
o:
	ch = m.G1
	aR = 0
	if base.B2i32(ch == aR)|base.B2i32(g == aR) != 0 {
		goto p
	}
	w = aq
q:
	ck = m.G1
	if ck == 0 {
		goto r
	}
s:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	Q = w
u:
	cQ = m.G1
	if cQ == 0 {
		goto v
	}
	f = Q
w:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	h = t
y:
	ds = m.G1
	if ds == 0 {
		goto z
	}
	T = i
	l = j
A:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
C:
	ej = m.G1
	if ej == 0 {
		goto D
	}
	bz = T
E:
	bA = bz
	bB = h
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = m.G1
	if el == 0 {
		goto G
	}
	aa = bA
	A = bB
H:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
	ab = aa
J:
	es = m.G1
	if es == 0 {
		goto K
	}
	bE = ab
L:
	et = m.G1
	if et == 0 {
		goto M
	}
	ac = bE
N:
	ev = m.G1
	if ev == 0 {
		goto O
	}
	ad = ac
	ae = l
	af = A
P:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(g == 5) != 0 {
		goto Q
	}
	az = ad
R:
	eD = m.G1
	if eD == 0 {
		goto S
	}
T:
	bF = az
	aA = ae
	bG = af
U:
	eE = m.G1
	if eE == 0 {
		goto V
	}
	aB = bF
	aC = aA
	bI = bG
W:
	eH = m.G1
	if eH == 0 {
		goto X
	}
	I = aB
	J = aC
	ag = f
	ah = e
	ai = bI
f:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(g == 6) != 0 {
		goto Y
	}
	aD = I
Z:
	eL = m.G1
	if eL == 0 {
		goto aa
	}
	bJ = ah
	bK = ai
ab:
	K = aD
	L = J
	N = ag
	B = bJ
	u = bK
b:
	eN = m.G1
	if eN == 0 {
		goto ac
	}
	aH = K
ad:
	eV = m.G1
	if eV == 0 {
		goto ae
	}
	aI = aH
af:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(g == 7) != 0 {
		goto ag
	}
ah:
	fs = m.G1
	if fs == 0 {
		goto ai
	}
aj:
	ft = m.G1
	if ft == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 24
	bW = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(v)))
	bY = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i = bX
	j = b2
	al = bY
	am = bZ
	an = b0
	aM = b1
	goto k
a:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = s
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(C))) = n
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = c
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 24
	m.StepsLeft = b
	return 0
l:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	g = b9
	goto m
n:
	cb = m.G0
	d = cb + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = an
	k = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = k
	cc = *(*int32)(unsafe.Add(a, uint32(k+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cc
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = am
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ao
	cd = *(*int32)(unsafe.Add(a, uint32(k+76)))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cd
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 10
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ao
	aN = 12
	aO = *(*int32)(unsafe.Add(a, uint32(k+aN)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(k+28)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+16)))
	ce = *(*int32)(unsafe.Add(a, uint32(aQ+44)))
	cf = *(*int32)(unsafe.Add(a, uint32(aP+aN)))
	if ce == cf {
		goto al
	}
	ap = ao
am:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ap
	aq = ap
	e = aO
	t = k
	c = d
	goto o
al:
	cg = *(*int32)(unsafe.Add(a, uint32(aQ+48)))
	ap = cg
	goto am
p:
	m.StepsLeft = b - 1
	ci = Fn5775(m, 98328)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		n = i
		o = j
		p = aq
		q = e
		r = t
		s = 0
		goto a
	}
	w = ci
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[60]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	goto s
t:
	aS = 0
	cm = m.G1
	if cm == 2 {
		goto an
	}
	P = w
	aU = aS
ao:
	ct = m.G0
	cu = m.G1
	if cu != 0 {
		goto ap
	}
	ar = ct
aq:
	cv = m.G1
	cw = m.G1
	if cw == 2 {
		goto ar
	}
	aV = aS
as:
	if base.B2i32(cv == 0)|base.B2i32(aV == 0) != 0 {
		goto at
	}
	aW = P
au:
	cF = m.G1
	if cF == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aZ = 1
	cP = m.G1
	if cP == aZ {
		n = i
		o = j
		p = w
		q = e
		r = t
		s = aZ
		goto a
	}
	Q = aY
	goto u
aw:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = P
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = ar
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 8
	aY = 0
	goto g
an:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 8
	cq = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(aT)))
	cs = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	P = cr
	aU = cs
	goto ao
ap:
	ar = aU
	goto aq
ar:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	aV = cC
	goto as
at:
	m.StepsLeft = b - 1
	cD = Fn12360(m, P)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		goto aw
	}
	aW = cD
	goto au
av:
	m.G0 = ar
	aY = aW
	goto g
v:
	if Q != 0 {
		cR = *(*int32)(unsafe.Add(a, uint32(c)+32))
		f = cR
		goto w
	}
	a0 = c + 8
	*(*int32)(unsafe.Add(a, uint32(t+12))) = a0
	I = i
	J = j
	ag = Q
	ah = a0
	ai = t
	goto f
x:
	D = 0
	cT = m.G1
	if cT == 2 {
		goto ax
	}
	E = f
	a1 = D
	a2 = D
	a3 = D
ay:
	c2 = m.G1
	if c2 == 2 {
		goto az
	}
	a4 = D
aA:
	c9 = m.G1
	da = m.G1
	if da != 0 {
		goto aB
	}
	a5 = 12
	a6 = *(*int32)(unsafe.Add(a, uint32(E+a5)))
	a7 = 16
	a8 = a6 + a7
	db = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(E+28)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+a7)))
	dc = *(*int32)(unsafe.Add(a, uint32(bb+44)))
	dd = *(*int32)(unsafe.Add(a, uint32(ba+a5)))
	if dc == dd {
		goto aC
	}
	as = a9
aD:
	bc = *(*int32)(unsafe.Add(a, uint32(a6+20)))
	at = db
	au = bc
	av = as
	bd = base.B2i32(as == bc)
aE:
	if bd != 0 {
		goto aF
	}
	be = 1
aG:
	aw = 0
	df = m.G1
	if base.B2i32(df == aw)|base.B2i32(a4 == aw) != 0 {
		goto aH
	}
	bf = aw
aI:
	if bf != 0 {
		goto aJ
	}
aK:
	dh = m.G1
	if dh == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dr = m.G1
	if dr == 1 {
		n = i
		o = j
		p = f
		q = e
		r = t
		s = 2
		goto a
	}
	h = bg
	goto y
ax:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 16
	cX = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(R)))
	cZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	E = cY
	a1 = c1
	a2 = cZ
	a3 = c0
	goto ay
aM:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(S))) = E
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = at
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 16
	bg = 0
	goto h
az:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	a4 = c8
	goto aA
aB:
	at = a1
	au = a2
	av = a3
	bd = D
	goto aE
aC:
	de = *(*int32)(unsafe.Add(a, uint32(bb+48)))
	as = de
	goto aD
aF:
	be = c9
	goto aG
aH:
	bf = be
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn11444(m, E, au, av)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto aM
	}
	goto aK
aL:
	bg = at
	goto h
z:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if dt == 0 {
		dv = *(*int32)(unsafe.Add(a, uint32(c)+52))
		dw = *(*int32)(unsafe.Add(a, uint32(c)+56))
		T = dw
		l = dv
		goto A
	}
	if h != 4 {
		K = i
		L = j
		N = f
		B = e
		u = h
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(du+76))) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	I = i
	J = j
	ag = f
	ah = e
	ai = h
	goto f
B:
	F = 0
	dy = m.G1
	if dy == 2 {
		goto aN
	}
	y = T
	G = l
	bh = F
	bi = F
	bj = F
	bk = F
aO:
	dJ = m.G1
	if dJ == 2 {
		goto aP
	}
	ax = F
aQ:
	dQ = m.G1
	if dQ == 0 {
		goto aR
	}
	ay = bh
	bn = bj
	U = bk
aS:
	bo = bi
	H = bn
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = m.G1
	if dR == 0 {
		goto aU
	}
	V = bo
aV:
	dU = m.G1
	if dU == 0 {
		goto aW
	}
	W = V
aX:
	dX = m.G1
	if dX == 0 {
		goto aY
	}
	X = W
aZ:
	dZ = m.G1
	bp = 0
	if base.B2i32(dZ == bp)|base.B2i32(ax == bp) != 0 {
		goto a0
	}
a1:
	br = X
a2:
	d2 = m.G1
	if d2 == 0 {
		goto a3
	}
	bt = br
a4:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(ax == 1) != 0 {
		goto a5
	}
a6:
	d5 = m.G1
	if d5 == 0 {
		goto a7
	}
	bv = H
a8:
	Y = bv
a9:
	d7 = m.G1
	if d7 == 0 {
		goto ba
	}
d:
	ei = m.G1
	if ei == 1 {
		n = T
		o = l
		p = f
		q = e
		r = h
		s = 3
		goto a
	}
	goto C
aN:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 24
	dC = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(x)))
	dE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(x)+20))
	y = dD
	G = dE
	bh = dI
	bi = dF
	bj = dG
	bk = dH
	goto aO
i:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = bx
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = ay
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 24
	goto d
aP:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	ax = dP
	goto aQ
aR:
	bl = y + 8
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if bm == G {
		goto d
	}
	ay = y + 20
	bn = bm
	U = bl
	goto aS
aU:
	dS = *(*int32)(unsafe.Add(a, uint32(H+16)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	V = base.B2i32(dT&2147418113 == 1431633921)
	goto aV
aW:
	if V != 0 {
		bt = V
		goto a4
	}
	dV = *(*int32)(unsafe.Add(a, uint32(y+16)))
	dW = *(*int32)(unsafe.Add(a, uint32(ay)))
	W = base.B2i32(dV&(dW^-1) == 0)
	goto aX
aY:
	if W != 0 {
		br = W
		goto a2
	}
	dY = *(*int32)(unsafe.Add(a, uint32(y+28)))
	X = dY
	goto aZ
a0:
	bq = 0
	m.StepsLeft = b - 1
	d0 = Fn10030(m, X, bq)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		bw = X
		bx = bq
		goto i
	}
	goto a1
a3:
	bs = H + 28
	*(*int32)(unsafe.Add(a, uint32(U))) = bs
	Y = bs
	goto a9
a5:
	m.StepsLeft = b - 1
	Fn11044(m)
	a = m.M
	b = m.StepsLeft
	bu = 1
	d4 = m.G1
	if d4 == bu {
		bw = bt
		bx = bu
		goto i
	}
	goto a6
a7:
	d6 = *(*int32)(unsafe.Add(a, uint32(U)))
	bv = d6
	goto a8
ba:
	d8 = base.B2i32(G != Y)
	if G != Y {
		bo = d8
		H = Y
		goto aT
	}
	goto d
D:
	ek = base.B2i32(h != 6)
	if h != 6 {
		K = ek
		L = l
		N = f
		B = e
		u = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	by = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = by
	bz = by
	goto E
G:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bC + 4
	Z = *(*int32)(unsafe.Add(a, uint32(bC)))
	em = base.B2i32(Z == 0)
	if Z == 0 {
		aB = em
		aC = l
		bI = Z
		goto W
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eo = *(*int32)(unsafe.Add(a, uint32(en+76)))
	aa = eo
	A = Z
	goto H
I:
	m.StepsLeft = b - 1
	eq = Fn7598(m, aa, A)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		n = aa
		o = l
		p = f
		q = e
		r = A
		s = 4
		goto a
	}
	ab = eq
	goto J
K:
	bD = base.B2i32(ab == 0)
	if ab == 0 {
		bA = bD
		bB = A
		goto F
	}
	bE = bD
	goto L
M:
	eu = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ac = base.B2i32(eu == 0)
	goto N
O:
	if ac != 0 {
		bF = ac
		aA = l
		bG = A
		goto U
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ex = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ey = *(*int32)(unsafe.Add(a, uint32(ex+76)))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ad = ez
	ae = ey
	af = ew
	goto P
Q:
	m.StepsLeft = b - 1
	eB = m.T0[af].(func(*base.Module, int32, int32) int32)(m, ad, ae)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		n = ad
		o = ae
		p = f
		q = e
		r = af
		s = 5
		goto a
	}
	az = eB
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = az
	goto T
V:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bH = eF + 76
	eG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(bH))) = eG
	K = bH
	L = aA
	N = f
	B = e
	u = 0
	goto b
X:
	K = aB
	L = aC
	N = f
	B = e
	u = 6
	goto b
Y:
	m.StepsLeft = b - 1
	eJ = m.T0[I].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		n = I
		o = J
		p = ag
		q = ah
		r = ai
		s = 6
		goto a
	}
	aD = eJ
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aD
	eM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bJ = eM
	bK = 0
	goto ab
ac:
	eO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(eO+12))) = B
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eP = m.G0
	aE = eP - 16
	m.G0 = aE
	if aj == 0 {
		goto e
	}
	eQ = *(*int32)(unsafe.Add(a, _consts[6]))
	if eQ != 0 {
		goto bb
	}
	m.StepsLeft = b - 1
	Fn12692(m, aj)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = aE + 16
	aH = base.B2i32(u == 0)
	goto ad
bb:
	bL = *(*int32)(unsafe.Add(a, _consts[61]))
	if bL == 0 {
		goto bc
	}
	O = bL
bd:
	if O == 0 {
		ak = O
		goto c
	}
	eS = *(*int32)(unsafe.Add(a, _consts[62]))
	if eS != 0 {
		ak = O
		goto c
	}
	eT = *(*int32)(unsafe.Add(a, uint32(O+328)))
	m.StepsLeft = b - 1
	Fn5700(m, eT, aj)
	a = m.M
	b = m.StepsLeft
	goto e
c:
	m.StepsLeft = b - 1
	eU = Fn5582(m, ak)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5700(m, eU, aj)
	a = m.M
	b = m.StepsLeft
	goto e
bc:
	m.StepsLeft = b - 1
	aF = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = aF
	aG = 0
	if aF == aG {
		ak = aG
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	if bM == 0 {
		ak = aG
		goto c
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bM+12)))
	O = eR
	goto bd
ae:
	if aH != 0 {
		goto aj
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aI = eW
	goto af
ag:
	eY = m.G1
	if eY == 2 {
		goto be
	}
	aJ = aI
bf:
	e5 = m.G1
	if e5 == 2 {
		goto bg
	}
	bN = 0
bh:
	fc = m.G1
	if fc == 0 {
		goto bi
	}
	aK = aJ
bj:
	fe = m.G1
	bP = 0
	if base.B2i32(fe == bP)|base.B2i32(bN == bP) != 0 {
		goto bk
	}
bl:
	fg = m.G1
	if fg == 0 {
		goto bm
	}
bn:
	fr = m.G1
	if fr == 1 {
		n = aI
		o = L
		p = N
		q = B
		r = u
		s = 7
		goto a
	}
	goto ah
be:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	aJ = e4
	goto bf
bo:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = 0
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	bR = 4
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + bR
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = aK
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + bR
	goto bn
bg:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	bN = fb
	goto bh
bi:
	bO = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	*(*int32)(unsafe.Add(a, uint32(bO+16))) = u
	fd = *(*int32)(unsafe.Add(a, uint32(bO+8)))
	aK = fd
	goto bj
bk:
	bQ = 1
	m.StepsLeft = b - 1
	Fn12361(m, aK, bQ)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == bQ {
		goto bo
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	fu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.G0 = c - -64
	m.StepsLeft = b
	return fu
}
func Fn6663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, cz, cA, cB, cC, cD, t, cE, cF, cG, cH, cI, cJ, r, s, n int32
	var bo, bp, R, cK, cL, cM, cN, cO, cP, cQ, f, cR, cS, bq, c, z int32
	var cT, br, cU, bs, cV, cW, e, cX, cY, S, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, T, c7, c8, c9, da, db, dc, dd, de, bt, df, dg, bu, dh int32
	var di, dj, dk, dl, dm, bv, dn, do, dp, dq, dr, bw, bx, ds, d, dt int32
	var by, du, dv, bz, bA, bB, A, B, dw, bC, dx, U, dy, dz, dA, dB int32
	var dC, V, dD, dE, dF, dG, az, bD, bE, bF, dH, dI, dJ, dK, dL, dM int32
	var dN, aA, dO, dP, aB, aC, dQ, bG, aD, bH, bI, bJ, dR, bK, C, aE int32
	var D, W, aF, X, dS, dT, bL, dU, dV, dW, bM, bN, aG, Y, aH, dX int32
	var Z, aI, aJ, dY, bO, dZ, d0, bP, d1, bQ, aK, d2, aL, bR, d3, bS int32
	var aa, d4, bT, bU, bV, bW, d5, d6, d7, d8, d9, ea, ab, eb, ec, ed int32
	var E, ee, ac, ef, ad, F, eg, eh, ei, ae, ej, ek, af, ag, el, em int32
	var en, bX, eo, ep, eq, G, H, ah, er, es, et, aM, eu, aN, aO, q int32
	var ev, ew, ex, p, ey, bY, ez, eA, aP, aQ, eB, eC, eD, bZ, eE, u int32
	var eF, ai, eG, eH, eI, eJ, eK, aj, eL, eM, eN, eO, o, I, b0, J int32
	var eP, eQ, eR, eS, eT, eU, eV, K, eW, v, eX, eY, b1, b2, aR, ak int32
	var L, eZ, al, aS, aT, e0, b3, e1, e2, b4, e3, b5, b6, e4, b7, am int32
	var aU, e5, e6, b8, e7, an, e8, aV, aW, N, O, P, e9, fa, fb, b9 int32
	var ca, cb, fc, fd, aX, fe, ff, fg, ao, ap, aq, ar, as, fh, fi, fj int32
	var fk, fl, fm, at, fn, fo, fp, cc, fq, au, fr, aY, fs, ft, fu, fv int32
	var fw, w, fx, fy, fz, fA, fB, fC, aZ, a0, a1, av, cd, ce, fD, fE int32
	var fF, fG, fH, fI, fJ, cf, fK, fL, a2, cg, a3, a4, fM, ch, fN, fO int32
	var ci, fP, fQ, fR, fS, fT, fU, fV, x, fW, fX, fY, cj, fZ, a5, f0 int32
	var f1, f2, f3, f4, f5, ck, f6, f7, a6, a7, f8, f9, ga, gb, gc, gd int32
	var ge, gf, cl, gg, gh, gi, gj, gk, gl, gm, cm, gn, gp, gq, gr, cn int32
	var co, a8, gs, aw, a9, ba, bb, bc, gt, gu, gv, gw, gx, gy, bd, gz int32
	var gA, gB, ax, be, bf, gC, gD, gE, gF, gG, gH, gI, bg, gJ, cp, gK int32
	var gL, bh, gM, cq, gN, gO, cr, cs, gP, gQ, gR, gS, gT, gU, bi, gV int32
	var gW, gX, gY, gZ, ct, bj, bk, bl, bm, g0, g1, ay, g2, g3, g4, cu int32
	var cv, cw, cx, cy, g5, g6, bn, g7, g8, g9, g, h, i, j, k, l int32
	var ha, hb, hc, hd, he, hf, y, hg, hh, hi int32
	Q = 0
	cz = m.G1
	if cz == 2 {
		goto l
	}
	r = l0
	s = l1
	n = l2
	bo = Q
	bp = Q
	R = Q
m:
	cK = m.G1
	if cK == 2 {
		goto n
	}
	f = Q
o:
	cR = m.G1
	if cR == 0 {
		goto p
	}
	c = bo
	z = bp
q:
	cT = m.G1
	if z != 0 {
		goto r
	}
	br = 1
s:
	if br != 0 {
		goto t
	}
	aw = r
	a9 = s
	ba = n
	bb = z
	bc = R
u:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(f == 11) != 0 {
		goto v
	}
w:
	gZ = m.G1
	if gZ == 0 {
		goto x
	}
	ct = aw
	bj = a9
	bk = ba
	bl = bb
	bm = bc
y:
	g0 = m.G1
	if g0 == 0 {
		goto z
	}
	ay = ct
A:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(f == 12) != 0 {
		goto B
	}
C:
	g4 = m.G1
	if g4 == 0 {
		goto D
	}
	cu = ay
	cv = bj
	cw = bk
	cx = bl
	cy = bm
E:
	g5 = m.G1
	if g5 == 0 {
		goto F
	}
	bn = cu
G:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(f == 13) != 0 {
		goto H
	}
I:
	g9 = m.G1
	if g9 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 24
	cD = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	cF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	r = cE
	s = cJ
	n = cF
	bo = cG
	bp = cH
	R = cI
	goto m
a:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = l
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = k
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 24
	m.StepsLeft = b
	return 0
n:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	f = cQ
	goto o
p:
	cS = m.G0
	bq = cS - 48
	m.G0 = bq
	c = bq
	z = base.B2i32(uint32(r-5) <= 4294967291)
	goto q
r:
	br = cT
	goto s
t:
	cU = m.G1
	bs = 0
	if base.B2i32(cU == bs)|base.B2i32(f == bs) != 0 {
		goto K
	}
	e = R
L:
	cX = m.G1
	if cX == 0 {
		goto M
	}
	S = z
N:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(f == 1) != 0 {
		goto O
	}
	d = S
P:
	dt = m.G1
	if dt == 0 {
		goto Q
	}
	A = r
	B = s
R:
	dw = m.G1
	if A != 0 {
		goto S
	}
	bC = 1
T:
	if bC != 0 {
		goto U
	}
	aN = A
	aO = B
	q = n
V:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 6) != 0 {
		goto W
	}
	p = aN
X:
	ey = m.G1
	if ey == 0 {
		goto Y
	}
	aQ = aO
Z:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(f == 7) != 0 {
		goto aa
	}
	bZ = aQ
ab:
	eE = m.G1
	if eE == 0 {
		goto ac
	}
	u = bZ
ad:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 8) != 0 {
		goto ae
	}
	au = q
af:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(f == 9) != 0 {
		goto ag
	}
	a5 = au
ah:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(f == 10) != 0 {
		goto ai
	}
aj:
	cn = p
	co = u
	a8 = a5
ak:
	gs = m.G1
	if gs == 0 {
		goto al
	}
	aw = cn
	a9 = co
	ba = a8
	bb = d
	bc = e
	goto u
K:
	m.StepsLeft = b - 1
	cV = Fn6607(m, n)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		g = r
		h = s
		i = n
		j = z
		k = R
		l = 0
		goto a
	}
	e = cV
	goto L
M:
	cY = *(*int32)(unsafe.Add(a, uint32(s)))
	S = cY
	goto N
O:
	c0 = m.G1
	if c0 == 2 {
		goto am
	}
	T = S
an:
	c7 = m.G1
	c8 = m.G1
	if c8 == 2 {
		goto ao
	}
	bt = 0
ap:
	if base.B2i32(c7 == 0)|base.B2i32(bt == 0) != 0 {
		goto aq
	}
	bu = T
ar:
	dh = m.G1
	if dh == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bx = 1
	ds = m.G1
	if ds == bx {
		g = r
		h = s
		i = n
		j = S
		k = e
		l = bx
		goto a
	}
	d = bw
	goto P
am:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	T = c6
	goto an
at:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bv = 4
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + bv
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = T
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + bv
	bw = 0
	goto f
ao:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	bt = de
	goto ap
aq:
	m.StepsLeft = b - 1
	df = Fn7622(m, T, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto at
	}
	bu = df
	goto ar
as:
	bw = bu
	goto f
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	by = d + 16
	du = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if du&32 != 0 {
		goto au
	}
	bz = by
av:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bz
	bA = s + 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r - 1
	bB = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bB
	A = base.B2i32(1048575 < uint32(bB))
	B = bA
	goto R
au:
	dv = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = dv
	goto av
S:
	bC = dw
	goto T
U:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 2) != 0 {
		goto aw
	}
	ac = A
ax:
	ef = m.G1
	if ef == 0 {
		goto ay
	}
	ad = ac
	F = B
az:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(f == 3) != 0 {
		goto aA
	}
	ae = ad
aB:
	ej = m.G1
	if ej == 0 {
		goto aC
	}
	af = ae
	ag = F
aD:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(f == 4) != 0 {
		goto aE
	}
	bX = af
aF:
	eo = m.G1
	if eo == 0 {
		goto aG
	}
	G = bX
	H = ag
	ah = n
aH:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(f == 5) != 0 {
		goto aI
	}
	aM = ah
aJ:
	eu = m.G1
	if eu == 0 {
		cn = G
		co = H
		a8 = aM
		goto ak
	}
	aN = G
	aO = H
	q = aM
	goto V
aw:
	U = 0
	dy = m.G1
	if dy == 2 {
		goto aK
	}
	az = e
	bD = U
	bE = U
	bF = U
aL:
	dH = m.G1
	if dH == 2 {
		goto aM
	}
	aA = U
aN:
	dO = m.G1
	if dO == 0 {
		goto aO
	}
	aB = bD
	aC = bF
aP:
	dQ = m.G1
	if aC != 0 {
		goto aQ
	}
	bG = 1
aR:
	if bG == 0 {
		aa = aB
		goto d
	}
	aD = az
	bH = aB
	bI = bE
	bJ = aC
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = m.G1
	if dR == 0 {
		goto aT
	}
	D = aD
	W = bH
	aF = bI
	X = bJ
aU:
	dS = m.G1
	if dS == 0 {
		goto aV
	}
aW:
	dT = m.G1
	bL = 0
	if base.B2i32(dT == bL)|base.B2i32(aA == bL) != 0 {
		goto aX
	}
aY:
	dV = m.G1
	if dV == 0 {
		goto aZ
	}
a0:
	dW = m.G1
	if dW == 0 {
		goto a1
	}
	aG = W
	Y = aF
	aH = X
a2:
	dX = m.G1
	if dX == 0 {
		goto a3
	}
	aJ = aG
a4:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(aA == 1) != 0 {
		goto a5
	}
a6:
	d0 = m.G1
	if d0 == 0 {
		goto a7
	}
	bP = aJ
a8:
	d1 = m.G1
	if d1 == 0 {
		goto a9
	}
	bS = bP
ba:
	aa = bS
d:
	d4 = m.G1
	if d4 == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ee = m.G1
	if ee == 1 {
		g = A
		h = B
		i = n
		j = d
		k = e
		l = 2
		goto a
	}
	ac = E
	goto ax
aK:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 16
	dC = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(V)))
	dE = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(V)+12))
	az = dD
	bD = dE
	bE = dG
	bF = dF
	goto aL
g:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bW
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = D
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bU
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 16
	E = 0
	goto b
aM:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	aA = dN
	goto aN
aO:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(az+8))))
	aB = 1
	aC = dP & 128
	goto aP
aQ:
	bG = dQ
	goto aR
aT:
	bK = 0
	C = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	if C == 2 {
		aa = bK
		goto d
	}
	if C == 0 {
		goto bc
	}
	if C&3 != 0 {
		goto bd
	}
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if aE&2048 != 0 {
		goto be
	}
	D = C
	W = bK
	aF = aE
	X = aE&31 - 5
	goto aU
bc:
	E = 1
	goto b
bd:
	E = 1
	goto b
be:
	E = 1
	goto b
aV:
	switch X {
	case 0:
		aa = W
		goto d
	default:
	case 7:
		goto a0
	}
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5077(m, D, 25218793)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		bT = W
		bU = aF
		bV = X
		bW = 0
		goto g
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	bM = *(*int32)(unsafe.Add(a, uint32(D+16)))
	bN = bM & -2
	aG = bN
	Y = bM
	aH = bN
	goto a2
a3:
	Z = aG
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 27750592 {
		bP = Z
		goto a8
	}
	aI = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if aI != 0 {
		Z = aI
		goto bf
	}
	aJ = aI
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn5076(m, aH, 27750592)
	a = m.M
	b = m.StepsLeft
	bO = 1
	dZ = m.G1
	if dZ == bO {
		bT = aJ
		bU = Y
		bV = aH
		bW = bO
		goto g
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	bQ = D + 20
	aK = 1
	if Y&aK == 0 {
		goto bg
	}
	aL = bQ
bh:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aL+8))))
	d3 = base.B2i32(bR&128 == 0)
	if bR&128 == 0 {
		aD = aL
		bH = aK
		bI = Y
		bJ = d3
		goto aS
	}
	bS = aK
	goto ba
bg:
	d2 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aL = d2
	goto bh
bb:
	E = aa
	goto b
ay:
	if ac != 0 {
		ct = ac
		bj = B
		bk = n
		bl = d
		bm = e
		goto y
	}
	ad = c + 36
	F = c + 32
	goto az
aA:
	m.StepsLeft = b - 1
	eh = Fn6597(m, e, ad, F)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		g = ad
		h = F
		i = n
		j = d
		k = e
		l = 3
		goto a
	}
	ae = eh
	goto aB
aC:
	ek = base.B2i32(ae == 0)
	if ae == 0 {
		cu = ek
		cv = F
		cw = n
		cx = d
		cy = e
		goto E
	}
	af = c + 36
	ag = c + 32
	goto aD
aE:
	m.StepsLeft = b - 1
	em = Fn6597(m, e, af, ag)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		g = af
		h = ag
		i = n
		j = d
		k = e
		l = 4
		goto a
	}
	bX = em
	goto aF
aG:
	ep = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	G = eq
	H = ep
	ah = c + 8
	goto aH
aI:
	m.StepsLeft = b - 1
	es = Fn6687(m, G, H, ah)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		g = G
		h = H
		i = ah
		j = d
		k = e
		l = 5
		goto a
	}
	aM = es
	goto aJ
W:
	m.StepsLeft = b - 1
	ew = Fn9531(m, d)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		g = aN
		h = aO
		i = q
		j = d
		k = e
		l = 6
		goto a
	}
	p = ew
	goto X
Y:
	bY = p + 16
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if ez&32 != 0 {
		goto bi
	}
	aP = bY
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aP
	aQ = aP
	goto Z
bi:
	eA = *(*int32)(unsafe.Add(a, uint32(bY)))
	aP = eA
	goto bj
aa:
	m.StepsLeft = b - 1
	eC = Fn6607(m, q)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		g = p
		h = aQ
		i = q
		j = d
		k = e
		l = 7
		goto a
	}
	bZ = eC
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 3376
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 8
	u = c + 36
	goto ad
ae:
	ai = 0
	eG = m.G1
	if eG == 2 {
		goto bk
	}
	o = q
	I = ai
	b0 = ai
	J = ai
bl:
	eP = m.G1
	if eP == 2 {
		goto bm
	}
	K = ai
bn:
	eW = m.G1
	if eW != 0 {
		goto bo
	}
	v = base.B2i32(o == 0)
bp:
	eX = m.G1
	if eX == 0 {
		goto bq
	}
	aR = I
	ak = v
	L = J
br:
	eZ = m.G1
	if eZ == 0 {
		goto bs
	}
	aT = aR
bt:
	e0 = m.G1
	b3 = 0
	if base.B2i32(e0 == b3)|base.B2i32(K == b3) != 0 {
		goto bu
	}
bv:
	e2 = m.G1
	if e2 == 0 {
		goto bw
	}
	b4 = aT
bx:
	e3 = m.G1
	if e3 == 0 {
		goto by
	}
	am = b4
	aU = ak
bz:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(K == 1) != 0 {
		goto bA
	}
	an = aU
bB:
	e8 = m.G1
	if e8 == 0 {
		goto bC
	}
	N = am
	O = an
	P = L
e:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(K == 2) != 0 {
		goto bD
	}
bE:
	fb = m.G1
	if fb == 0 {
		goto bF
	}
	b9 = N
	ca = O
	cb = P
bG:
	fc = m.G1
	if fc == 0 {
		goto bH
	}
	aX = o
bI:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(K == 3) != 0 {
		goto bJ
	}
bK:
	fg = m.G1
	if fg == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fq = m.G1
	if fq == 1 {
		g = p
		h = u
		i = q
		j = d
		k = e
		l = 8
		goto a
	}
	au = cc
	goto af
bk:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 16
	eK = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(aj)))
	eM = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	o = eL
	I = eO
	b0 = eN
	J = eM
	goto bl
c:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = as
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(at))) = ao
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = ar
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 16
	cc = 0
	goto h
bm:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	K = eV
	goto bn
bo:
	v = b0
	goto bp
bq:
	if v != 0 {
		N = I
		O = v
		P = J
		goto e
	}
	if o&3 != 0 {
		N = I
		O = v
		P = J
		goto e
	}
	eY = *(*int32)(unsafe.Add(a, uint32(o)))
	if eY&31 != 12 {
		N = I
		O = v
		P = J
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	b2 = b1 & -2
	aR = b2
	ak = b2
	L = b1
	goto br
bs:
	al = aR
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 27750592 {
		b4 = al
		goto bx
	}
	aS = *(*int32)(unsafe.Add(a, uint32(al+52)))
	if aS != 0 {
		al = aS
		goto bM
	}
	aT = aS
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn5076(m, ak, 27750592)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		ao = o
		ap = aT
		aq = ak
		ar = L
		as = 0
		goto c
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	b5 = o + 20
	b6 = L & 1
	if b6 != 0 {
		goto bN
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = e4
bO:
	am = b7
	aU = b6
	goto bz
bN:
	b7 = b5
	goto bO
bA:
	m.StepsLeft = b - 1
	e6 = Fn6593(m, am)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	e7 = m.G1
	if e7 == b8 {
		ao = o
		ap = am
		aq = aU
		ar = L
		as = b8
		goto c
	}
	an = e6
	goto bB
bC:
	aV = an + 16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW == -1 {
		b9 = aV
		ca = an
		cb = aW
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW + 1
	cc = o
	goto h
bD:
	m.StepsLeft = b - 1
	Fn5077(m, o, 25218793)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		ao = o
		ap = N
		aq = O
		ar = P
		as = 2
		goto c
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	fd = *(*int32)(unsafe.Add(a, _consts[63]))
	aX = fd
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn5036(m, aX, 25375482, 0)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		ao = aX
		ap = b9
		aq = ca
		ar = cb
		as = 3
		goto c
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	aY = 0
	fs = m.G1
	if fs == 2 {
		goto bP
	}
	aZ = 3377
	a0 = u
	a1 = 3306
	av = au
	cd = aY
	ce = aY
bQ:
	fD = m.G1
	if fD == 2 {
		goto bR
	}
	cf = aY
bS:
	fK = m.G1
	if fK == 0 {
		goto bT
	}
	a3 = cd
	a4 = ce
bU:
	fM = m.G1
	ch = 0
	if base.B2i32(fM == ch)|base.B2i32(cf == ch) != 0 {
		goto bV
	}
	ci = av
bW:
	fP = m.G1
	if fP == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fZ = m.G1
	if fZ == 1 {
		g = p
		h = u
		i = au
		j = d
		k = e
		l = 9
		goto a
	}
	a5 = cj
	goto ah
bP:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 24
	fw = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(w)))
	fy = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(w)+16))
	fC = *(*int32)(unsafe.Add(a, uint32(w)+20))
	aZ = fx
	a0 = fy
	a1 = fz
	av = fA
	cd = fC
	ce = fB
	goto bQ
bY:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = a4
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = a3
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 24
	cj = 0
	goto i
bR:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	cf = fJ
	goto bS
bT:
	fL = m.G0
	a2 = fL - 16
	m.G0 = a2
	m.StepsLeft = b - 1
	cg = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = cg
	a3 = cg
	a4 = a2
	goto bU
bV:
	m.StepsLeft = b - 1
	fN = Fn5253(m, a3, aZ, a0, a1, av)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		goto bY
	}
	ci = fN
	goto bW
bX:
	m.G0 = a4 + 16
	cj = ci
	goto i
ai:
	f1 = m.G1
	if f1 == 2 {
		goto bZ
	}
	a6 = d
	a7 = p
b0:
	f8 = m.G1
	f9 = m.G1
	if f9 == 2 {
		goto b1
	}
	cl = 0
b2:
	if base.B2i32(f8 == 0)|base.B2i32(cl == 0) != 0 {
		goto b3
	}
j:
	gr = m.G1
	if gr == 1 {
		g = p
		h = u
		i = a5
		j = d
		k = e
		l = 10
		goto a
	}
	goto aj
bZ:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 8
	f5 = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(ck)))
	f7 = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	a6 = f6
	a7 = f7
	goto b0
b4:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = 0
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = a6
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = a7
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 8
	goto j
b1:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	cl = gf
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn9533(m, a6, a7)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		goto b4
	}
	goto j
al:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 28
	m.G0 = c + 48
	m.StepsLeft = b
	return a8
v:
	gu = m.G1
	if gu == 2 {
		goto b5
	}
	ax = aw
	be = 1
	bf = 4
b6:
	gC = m.G1
	if gC == 2 {
		goto b7
	}
	bg = 0
b8:
	gJ = m.G1
	cp = 0
	if base.B2i32(gJ == cp)|base.B2i32(bg == cp) != 0 {
		goto b9
	}
	bh = ax
ca:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(bg == 1) != 0 {
		goto cb
	}
cc:
	gO = m.G1
	if gO == 0 {
		goto cd
	}
ce:
	gY = m.G1
	if gY == 1 {
		g = aw
		h = a9
		i = ba
		j = bb
		k = bc
		l = 11
		goto a
	}
	goto w
b5:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 12
	gy = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = *(*int32)(unsafe.Add(a, uint32(bd)))
	gA = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	ax = gz
	be = gA
	bf = gB
	goto b6
k:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = cs
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = cr
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = bf
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 12
	goto ce
b7:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	bg = gI
	goto b8
b9:
	m.StepsLeft = b - 1
	gK = Fn10800(m, ax, be, bf)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		cr = ax
		cs = 0
		goto k
	}
	bh = gK
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn5210(m, bh)
	a = m.M
	b = m.StepsLeft
	cq = 1
	gN = m.G1
	if gN == cq {
		cr = bh
		cs = cq
		goto k
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	g1 = *(*int32)(unsafe.Add(a, _consts[64]))
	ay = g1
	goto A
B:
	m.StepsLeft = b - 1
	Fn5036(m, ay, 25376372, 0)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		g = ay
		h = bj
		i = bk
		j = bl
		k = bm
		l = 12
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	g6 = *(*int32)(unsafe.Add(a, _consts[65]))
	bn = g6
	goto G
H:
	m.StepsLeft = b - 1
	Fn5036(m, bn, 25376668, 0)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		g = bn
		h = cv
		i = cw
		j = cx
		k = cy
		l = 13
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6712(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, b7, b8, b9, ca, cb, p, cc, cd, ce, cf, cg, ch, c, e, g int32
	var at, bc, F, ci, cj, ck, cl, cm, cn, co, f, cp, cq, bd, d, cr int32
	var be, G, cs, ct, cu, cv, cw, H, cx, cy, cz, cA, au, bf, bg, bh int32
	var cB, cC, cD, cE, cF, cG, cH, av, cI, cJ, aw, ax, cK, bi, ay, bj int32
	var bk, bl, cL, bm, r, az, s, I, aA, J, cM, cN, bn, cO, cP, cQ int32
	var bo, bp, aB, K, aC, cR, L, aD, aE, cS, bq, cT, cU, br, cV, bs int32
	var aF, cW, aG, bt, cX, bu, N, cY, bv, bw, bx, by, cZ, c0, c1, c2 int32
	var c3, c4, O, c5, c6, c7, t, c8, P, c9, Q, u, da, db, bz, dc int32
	var R, dd, de, S, T, df, dg, dh, bA, di, U, V, bB, v, w, dj int32
	var dk, dl, dm, dn, do, dp, dq, dr, W, ds, dt, du, dv, dw, dx, dy int32
	var dz, bC, bD, dA, dB, bE, dC, dD, dE, dF, dG, dH, bF, dI, dJ, dK int32
	var dL, dM, bG, dN, bH, o, dO, X, dP, dQ, dR, dS, dT, Y, dU, dV int32
	var dW, dX, aH, bI, bJ, bK, dY, dZ, d0, d1, d2, d3, d4, aI, d5, d6 int32
	var aJ, aK, d7, bL, aL, bM, bN, bO, d8, bP, x, aM, y, Z, aN, aa int32
	var d9, ea, bQ, eb, ec, ed, bR, bS, aO, ab, aP, ee, ac, aQ, aR, ef int32
	var bT, eg, eh, bU, ei, bV, aS, ej, aT, bW, ek, bX, ad, el, bY, bZ int32
	var b0, b1, em, en, eo, ep, eq, er, ae, es, et, eu, z, ev, af, ew int32
	var ag, A, ex, ey, ez, ah, eA, eB, ai, aj, eC, eD, eE, b2, eF, aU int32
	var B, ak, eG, eH, b3, aV, aW, aX, eI, eJ, al, eK, eL, eM, b4, aY int32
	var aZ, a0, eN, eO, am, eP, eQ, eR, a1, an, C, D, eS, eT, ao, eU int32
	var eV, eW, b5, a2, a3, a4, eX, eY, ap, eZ, e0, e1, b6, a5, a6, a7 int32
	var e2, e3, aq, e4, e5, e6, ar, a8, as, a9, e7, e8, ba, bb, e9, fa int32
	var fb, h, i, j, k, l, n, fc, fd, fe, ff, fg, fh, q, fi, fj int32
	var fk int32
	E = 0
	b7 = m.G1
	if b7 == 2 {
		goto k
	}
	c = l0
	e = l1
	g = l2
	at = E
	bc = E
	F = E
l:
	ci = m.G1
	if ci == 2 {
		goto m
	}
	f = E
n:
	cp = m.G1
	if cp == 0 {
		goto o
	}
	d = bc
p:
	cr = m.G1
	be = 0
	if base.B2i32(cr == be)|base.B2i32(f == be) != 0 {
		goto q
	}
	P = at
r:
	c9 = m.G1
	if c9 == 0 {
		goto s
	}
	Q = P
	u = F
t:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	R = Q
v:
	dd = m.G1
	if dd == 0 {
		goto w
	}
	S = R
	T = u
x:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	bA = S
z:
	di = m.G1
	if di == 0 {
		goto A
	}
	v = bA
	w = T
B:
	dj = m.G1
	if dj|v != 0 {
		goto C
	}
	o = g >> 1
D:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
	af = v
F:
	ew = m.G1
	if ew == 0 {
		goto G
	}
	ag = af
	A = w
H:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(f == 5) != 0 {
		goto I
	}
	ah = ag
J:
	eA = m.G1
	if eA == 0 {
		goto K
	}
	ai = ah
	aj = A
L:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 6) != 0 {
		goto M
	}
	b2 = c
N:
	eF = m.G1
	if eF == 0 {
		goto O
	}
	b3 = b2
	aV = o
	aW = ai
	aX = aj
P:
	eI = m.G1
	if eI == 0 {
		goto Q
	}
	al = b3
R:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(f == 7) != 0 {
		goto S
	}
T:
	eM = m.G1
	if eM == 0 {
		goto U
	}
	b4 = al
	aY = aV
	aZ = aW
	a0 = aX
V:
	eN = m.G1
	if eN == 0 {
		goto W
	}
	am = b4
X:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(f == 8) != 0 {
		goto Y
	}
Z:
	eR = m.G1
	if eR == 0 {
		goto aa
	}
	a1 = am
	an = aY
	C = aZ
	D = a0
f:
	eS = m.G1
	if eS == 0 {
		goto ab
	}
	ao = a1
ac:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(f == 9) != 0 {
		goto ad
	}
ae:
	eW = m.G1
	if eW == 0 {
		goto af
	}
	b5 = ao
	a2 = an
	a3 = C
	a4 = D
ag:
	eX = m.G1
	if eX == 0 {
		goto ah
	}
	ap = b5
ai:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(f == 10) != 0 {
		goto aj
	}
ak:
	e1 = m.G1
	if e1 == 0 {
		goto al
	}
	b6 = ap
	a5 = a2
	a6 = a3
	a7 = a4
am:
	e2 = m.G1
	if e2 == 0 {
		goto an
	}
	aq = b6
ao:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(f == 11) != 0 {
		goto ap
	}
aq:
	e6 = m.G1
	if e6 == 0 {
		goto ar
	}
	ar = aq
	a8 = a5
	as = a6
	a9 = a7
g:
	e7 = m.G1
	if e7 == 0 {
		goto as
	}
	ba = ar
	bb = e
at:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(f == 12) != 0 {
		goto au
	}
av:
	fb = m.G1
	if fb == 0 {
		goto aw
	}
	m.StepsLeft = b
	return
k:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 24
	cb = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(p)))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = cc
	e = ch
	g = cd
	at = ce
	bc = cf
	F = cg
	goto l
a:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = n
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = l
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 24
	m.StepsLeft = b
	return
m:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	f = co
	goto n
o:
	cq = m.G0
	bd = cq - 48
	m.G0 = bd
	d = bd
	goto p
q:
	G = 0
	cs = m.G1
	if cs == 2 {
		goto ax
	}
	au = c
	bf = G
	bg = G
	bh = G
ay:
	cB = m.G1
	if cB == 2 {
		goto az
	}
	av = G
aA:
	cI = m.G1
	if cI == 0 {
		goto aB
	}
	aw = bf
	ax = bh
aC:
	cK = m.G1
	if ax != 0 {
		goto aD
	}
	bi = 1
aE:
	if bi == 0 {
		N = aw
		goto d
	}
	ay = au
	bj = aw
	bk = bg
	bl = ax
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = m.G1
	if cL == 0 {
		goto aG
	}
	s = ay
	I = bj
	aA = bk
	J = bl
aH:
	cM = m.G1
	if cM == 0 {
		goto aI
	}
aJ:
	cN = m.G1
	bn = 0
	if base.B2i32(cN == bn)|base.B2i32(av == bn) != 0 {
		goto aK
	}
aL:
	cP = m.G1
	if cP == 0 {
		goto aM
	}
aN:
	cQ = m.G1
	if cQ == 0 {
		goto aO
	}
	aB = I
	K = aA
	aC = J
aP:
	cR = m.G1
	if cR == 0 {
		goto aQ
	}
	aE = aB
aR:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(av == 1) != 0 {
		goto aS
	}
aT:
	cU = m.G1
	if cU == 0 {
		goto aU
	}
	br = aE
aV:
	cV = m.G1
	if cV == 0 {
		goto aW
	}
	bu = br
aX:
	N = bu
d:
	cY = m.G1
	if cY == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c8 = m.G1
	if c8 == 1 {
		h = c
		i = e
		j = g
		k = at
		l = F
		n = 0
		goto a
	}
	P = t
	goto r
ax:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 16
	cw = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(H)))
	cy = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(H)+12))
	au = cx
	bf = cy
	bg = cA
	bh = cz
	goto ay
h:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = by
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(O))) = s
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bw
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 16
	t = 0
	goto b
az:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	av = cH
	goto aA
aB:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(au+8))))
	aw = 1
	ax = cJ & 128
	goto aC
aD:
	bi = cK
	goto aE
aG:
	bm = 0
	r = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	if r == 2 {
		N = bm
		goto d
	}
	if r == 0 {
		goto aZ
	}
	if r&3 != 0 {
		goto a0
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if az&2048 != 0 {
		goto a1
	}
	s = r
	I = bm
	aA = az
	J = az&31 - 5
	goto aH
aZ:
	t = 1
	goto b
a0:
	t = 1
	goto b
a1:
	t = 1
	goto b
aI:
	switch J {
	case 0:
		N = I
		goto d
	default:
	case 7:
		goto aN
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5077(m, s, 25218793)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		bv = I
		bw = aA
		bx = J
		by = 0
		goto h
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	bo = *(*int32)(unsafe.Add(a, uint32(s+16)))
	bp = bo & -2
	aB = bp
	K = bo
	aC = bp
	goto aP
aQ:
	L = aB
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 27750592 {
		br = L
		goto aV
	}
	aD = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if aD != 0 {
		L = aD
		goto a2
	}
	aE = aD
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5076(m, aC, 27750592)
	a = m.M
	b = m.StepsLeft
	bq = 1
	cT = m.G1
	if cT == bq {
		bv = aE
		bw = K
		bx = aC
		by = bq
		goto h
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	bs = s + 20
	aF = 1
	if K&aF == 0 {
		goto a3
	}
	aG = bs
a4:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aG+8))))
	cX = base.B2i32(bt&128 == 0)
	if bt&128 == 0 {
		ay = aG
		bj = aF
		bk = K
		bl = cX
		goto aF
	}
	bu = aF
	goto aX
a3:
	cW = *(*int32)(unsafe.Add(a, uint32(bs)))
	aG = cW
	goto a4
aY:
	t = N
	goto b
s:
	if P != 0 {
		b3 = c
		aV = g
		aW = P
		aX = F
		goto P
	}
	Q = d + 44
	u = d + 40
	goto t
u:
	m.StepsLeft = b - 1
	db = Fn6597(m, c, Q, u)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dc = m.G1
	if dc == bz {
		h = c
		i = e
		j = g
		k = Q
		l = u
		n = bz
		goto a
	}
	R = db
	goto v
w:
	de = base.B2i32(R == 0)
	if R == 0 {
		b4 = c
		aY = g
		aZ = de
		a0 = u
		goto V
	}
	S = d + 36
	T = d + 32
	goto x
y:
	m.StepsLeft = b - 1
	dg = Fn6597(m, c, S, T)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		h = c
		i = e
		j = g
		k = S
		l = T
		n = 2
		goto a
	}
	bA = dg
	goto z
A:
	U = *(*int32)(unsafe.Add(a, uint32(d)+32))
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	bB = V + 4
	if uint32(bB) < uint32(V) {
		a1 = c
		an = g
		C = V
		D = U
		goto f
	}
	if uint32(U) < uint32(bB) {
		a1 = c
		an = g
		C = V
		D = U
		goto f
	}
	v = base.B2i32(g&1 == 0)
	w = U
	goto B
C:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 3) != 0 {
		goto a5
	}
	bH = g
a6:
	o = bH
	goto D
a5:
	dl = m.G1
	if dl == 2 {
		goto a7
	}
	W = g
a8:
	ds = m.G1
	dt = m.G1
	if dt == 2 {
		goto a9
	}
	bC = 0
ba:
	if base.B2i32(ds == 0)|base.B2i32(bC == 0) != 0 {
		goto bb
	}
	bE = W
bc:
	dC = m.G1
	if dC == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dN = m.G1
	if dN == 1 {
		h = c
		i = e
		j = g
		k = v
		l = w
		n = 3
		goto a
	}
	bH = bG
	goto a6
a7:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	W = dr
	goto a8
be:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = bD
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bF = 4
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + bF
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = W
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + bF
	bG = 0
	goto i
a9:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bC = dz
	goto ba
bb:
	bD = 0
	m.StepsLeft = b - 1
	dA = Fn7433(m, W, bD)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto be
	}
	bE = dA
	goto bc
bd:
	bG = bE
	goto i
E:
	X = 0
	dP = m.G1
	if dP == 2 {
		goto bf
	}
	aH = c
	bI = X
	bJ = X
	bK = X
bg:
	dY = m.G1
	if dY == 2 {
		goto bh
	}
	aI = X
bi:
	d5 = m.G1
	if d5 == 0 {
		goto bj
	}
	aJ = bI
	aK = bK
bk:
	d7 = m.G1
	if aK != 0 {
		goto bl
	}
	bL = 1
bm:
	if bL == 0 {
		ad = aJ
		goto e
	}
	aL = aH
	bM = aJ
	bN = bJ
	bO = aK
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = m.G1
	if d8 == 0 {
		goto bo
	}
	y = aL
	Z = bM
	aN = bN
	aa = bO
bp:
	d9 = m.G1
	if d9 == 0 {
		goto bq
	}
br:
	ea = m.G1
	bQ = 0
	if base.B2i32(ea == bQ)|base.B2i32(aI == bQ) != 0 {
		goto bs
	}
bt:
	ec = m.G1
	if ec == 0 {
		goto bu
	}
bv:
	ed = m.G1
	if ed == 0 {
		goto bw
	}
	aO = Z
	ab = aN
	aP = aa
bx:
	ee = m.G1
	if ee == 0 {
		goto by
	}
	aR = aO
bz:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(aI == 1) != 0 {
		goto bA
	}
bB:
	eh = m.G1
	if eh == 0 {
		goto bC
	}
	bU = aR
bD:
	ei = m.G1
	if ei == 0 {
		goto bE
	}
	bX = bU
bF:
	ad = bX
e:
	el = m.G1
	if el == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ev = m.G1
	if ev == 1 {
		h = c
		i = e
		j = o
		k = v
		l = w
		n = 4
		goto a
	}
	af = z
	goto F
bf:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 16
	dT = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(Y)))
	dV = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aH = dU
	bI = dV
	bJ = dX
	bK = dW
	goto bg
j:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = b1
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = y
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bZ
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 16
	z = 0
	goto c
bh:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	aI = d4
	goto bi
bj:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aH+8))))
	aJ = 1
	aK = d6 & 128
	goto bk
bl:
	bL = d7
	goto bm
bo:
	bP = 0
	x = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	if x == 2 {
		ad = bP
		goto e
	}
	if x == 0 {
		goto bH
	}
	if x&3 != 0 {
		goto bI
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if aM&2048 != 0 {
		goto bJ
	}
	y = x
	Z = bP
	aN = aM
	aa = aM&31 - 5
	goto bp
bH:
	z = 1
	goto c
bI:
	z = 1
	goto c
bJ:
	z = 1
	goto c
bq:
	switch aa {
	case 0:
		ad = Z
		goto e
	default:
	case 7:
		goto bv
	}
	goto br
bs:
	m.StepsLeft = b - 1
	Fn5077(m, y, 25218793)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		bY = Z
		bZ = aN
		b0 = aa
		b1 = 0
		goto j
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	bR = *(*int32)(unsafe.Add(a, uint32(y+16)))
	bS = bR & -2
	aO = bS
	ab = bR
	aP = bS
	goto bx
by:
	ac = aO
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 27750592 {
		bU = ac
		goto bD
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ac+52)))
	if aQ != 0 {
		ac = aQ
		goto bK
	}
	aR = aQ
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn5076(m, aP, 27750592)
	a = m.M
	b = m.StepsLeft
	bT = 1
	eg = m.G1
	if eg == bT {
		bY = aR
		bZ = ab
		b0 = aP
		b1 = bT
		goto j
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	bV = y + 20
	aS = 1
	if ab&aS == 0 {
		goto bL
	}
	aT = bV
bM:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aT+8))))
	ek = base.B2i32(bW&128 == 0)
	if bW&128 == 0 {
		aL = aT
		bM = aS
		bN = ab
		bO = ek
		goto bn
	}
	bX = aS
	goto bF
bL:
	ej = *(*int32)(unsafe.Add(a, uint32(bV)))
	aT = ej
	goto bM
bG:
	z = ad
	goto c
G:
	if af != 0 {
		b5 = c
		a2 = o
		a3 = af
		a4 = w
		goto ag
	}
	ag = d + 44
	A = d + 40
	goto H
I:
	m.StepsLeft = b - 1
	ey = Fn6597(m, c, ag, A)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		h = c
		i = e
		j = o
		k = ag
		l = A
		n = 5
		goto a
	}
	ah = ey
	goto J
K:
	eB = base.B2i32(ah == 0)
	if ah == 0 {
		b6 = c
		a5 = o
		a6 = eB
		a7 = A
		goto am
	}
	ai = d + 36
	aj = d + 32
	goto L
M:
	m.StepsLeft = b - 1
	eD = Fn6597(m, c, ai, aj)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		h = c
		i = e
		j = o
		k = ai
		l = aj
		n = 6
		goto a
	}
	b2 = eD
	goto N
O:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+32))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = B + 4
	if uint32(ak) < uint32(B) {
		ar = B
		a8 = o
		as = aU
		a9 = ak
		goto g
	}
	if uint32(aU) < uint32(ak) {
		ar = B
		a8 = o
		as = aU
		a9 = ak
		goto g
	}
	eG = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(eG+B))) = o
	eH = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = eH + 4
	m.G0 = d + 48
	m.StepsLeft = b
	return
Q:
	eJ = *(*int32)(unsafe.Add(a, _consts[64]))
	al = eJ
	goto R
S:
	m.StepsLeft = b - 1
	Fn5036(m, al, 25376372, 0)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		h = al
		i = e
		j = aV
		k = aW
		l = aX
		n = 7
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	eO = *(*int32)(unsafe.Add(a, _consts[65]))
	am = eO
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5036(m, am, 25376668, 0)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		h = am
		i = e
		j = aY
		k = aZ
		l = a0
		n = 8
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
	eT = *(*int32)(unsafe.Add(a, _consts[14]))
	ao = eT
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5036(m, ao, 25358240, d)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		h = ao
		i = e
		j = an
		k = C
		l = D
		n = 9
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	eY = *(*int32)(unsafe.Add(a, _consts[64]))
	ap = eY
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5036(m, ap, 25376372, 0)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		h = ap
		i = e
		j = a2
		k = a3
		l = a4
		n = 10
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	e3 = *(*int32)(unsafe.Add(a, _consts[65]))
	aq = e3
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5036(m, aq, 25376668, 0)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		h = aq
		i = e
		j = a5
		k = a6
		l = a7
		n = 11
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = as
	e8 = *(*int32)(unsafe.Add(a, _consts[14]))
	ba = e8
	bb = d + 16
	goto at
au:
	m.StepsLeft = b - 1
	Fn5036(m, ba, 25358240, bb)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		h = ba
		i = bb
		j = a8
		k = as
		l = a9
		n = 12
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6714(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, b1, b2, b3, b4, b5, p, b6, b7, b8, b9, ca, cb, c, e, g int32
	var as, bb, F, cc, cd, ce, cf, cg, ch, ci, f, cj, ck, bc, d, cl int32
	var bd, G, cm, cn, co, cp, cq, H, cr, cs, ct, cu, at, be, bf, bg int32
	var cv, cw, cx, cy, cz, cA, cB, au, cC, cD, av, aw, cE, bh, ax, bi int32
	var bj, bk, cF, bl, r, ay, s, I, az, J, cG, cH, bm, cI, cJ, cK int32
	var bn, bo, aA, K, aB, cL, L, aC, aD, cM, bp, cN, cO, bq, cP, br int32
	var aE, cQ, aF, bs, cR, bt, N, cS, bu, bv, bw, bx, cT, cU, cV, cW int32
	var cX, cY, O, cZ, c0, c1, t, c2, P, c3, Q, u, c4, c5, by, c6 int32
	var R, c7, c8, S, T, c9, da, db, bz, dc, U, V, bA, v, w, dd int32
	var de, df, dg, bB, o, dh, W, di, dj, dk, dl, dm, X, dn, do, dp int32
	var dq, aG, bC, bD, bE, dr, ds, dt, du, dv, dw, dx, aH, dy, dz, aI int32
	var aJ, dA, bF, aK, bG, bH, bI, dB, bJ, x, aL, y, Y, aM, Z, dC int32
	var dD, bK, dE, dF, dG, bL, bM, aN, aa, aO, dH, ab, aP, aQ, dI, bN int32
	var dJ, dK, bO, dL, bP, aR, dM, aS, bQ, dN, bR, ac, dO, bS, bT, bU int32
	var bV, dP, dQ, dR, dS, dT, dU, ad, dV, dW, dX, z, dY, ae, dZ, af int32
	var A, d0, d1, d2, ag, d3, d4, ah, ai, d5, d6, d7, bW, d8, aT, B int32
	var aj, d9, ea, bX, aU, aV, aW, eb, ec, ak, ed, ee, ef, bY, aX, aY int32
	var aZ, eg, eh, al, ei, ej, ek, a0, am, C, D, el, em, an, en, eo int32
	var ep, bZ, a1, a2, a3, eq, er, ao, es, et, eu, b0, a4, a5, a6, ev int32
	var ew, ap, ex, ey, ez, aq, a7, ar, a8, eA, eB, a9, ba, eC, eD, eE int32
	var h, i, j, k, l, n, eF, eG, eH, eI, eJ, eK, q, eL, eM, eN int32
	E = 0
	b1 = m.G1
	if b1 == 2 {
		goto j
	}
	c = l0
	e = l1
	g = l2
	as = E
	bb = E
	F = E
k:
	cc = m.G1
	if cc == 2 {
		goto l
	}
	f = E
m:
	cj = m.G1
	if cj == 0 {
		goto n
	}
	d = bb
o:
	cl = m.G1
	bd = 0
	if base.B2i32(cl == bd)|base.B2i32(f == bd) != 0 {
		goto p
	}
	P = as
q:
	c3 = m.G1
	if c3 == 0 {
		goto r
	}
	Q = P
	u = F
s:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	R = Q
u:
	c7 = m.G1
	if c7 == 0 {
		goto v
	}
	S = R
	T = u
w:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	bz = S
y:
	dc = m.G1
	if dc == 0 {
		goto z
	}
	v = bz
	w = T
A:
	dd = m.G1
	if dd|v != 0 {
		goto B
	}
	o = g >> 1
C:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
	ae = v
E:
	dZ = m.G1
	if dZ == 0 {
		goto F
	}
	af = ae
	A = w
G:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
	ag = af
I:
	d3 = m.G1
	if d3 == 0 {
		goto J
	}
	ah = ag
	ai = A
K:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(f == 6) != 0 {
		goto L
	}
	bW = c
M:
	d8 = m.G1
	if d8 == 0 {
		goto N
	}
	bX = bW
	aU = o
	aV = ah
	aW = ai
O:
	eb = m.G1
	if eb == 0 {
		goto P
	}
	ak = bX
Q:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(f == 7) != 0 {
		goto R
	}
S:
	ef = m.G1
	if ef == 0 {
		goto T
	}
	bY = ak
	aX = aU
	aY = aV
	aZ = aW
U:
	eg = m.G1
	if eg == 0 {
		goto V
	}
	al = bY
W:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(f == 8) != 0 {
		goto X
	}
Y:
	ek = m.G1
	if ek == 0 {
		goto Z
	}
	a0 = al
	am = aX
	C = aY
	D = aZ
f:
	el = m.G1
	if el == 0 {
		goto aa
	}
	an = a0
ab:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(f == 9) != 0 {
		goto ac
	}
ad:
	ep = m.G1
	if ep == 0 {
		goto ae
	}
	bZ = an
	a1 = am
	a2 = C
	a3 = D
af:
	eq = m.G1
	if eq == 0 {
		goto ag
	}
	ao = bZ
ah:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(f == 10) != 0 {
		goto ai
	}
aj:
	eu = m.G1
	if eu == 0 {
		goto ak
	}
	b0 = ao
	a4 = a1
	a5 = a2
	a6 = a3
al:
	ev = m.G1
	if ev == 0 {
		goto am
	}
	ap = b0
an:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(f == 11) != 0 {
		goto ao
	}
ap:
	ez = m.G1
	if ez == 0 {
		goto aq
	}
	aq = ap
	a7 = a4
	ar = a5
	a8 = a6
g:
	eA = m.G1
	if eA == 0 {
		goto ar
	}
	a9 = aq
	ba = e
as:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 12) != 0 {
		goto at
	}
au:
	eE = m.G1
	if eE == 0 {
		goto av
	}
	m.StepsLeft = b
	return
j:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 24
	b5 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = b6
	e = cb
	g = b7
	as = b8
	bb = b9
	F = ca
	goto k
a:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = n
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = l
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 24
	m.StepsLeft = b
	return
l:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	f = ci
	goto m
n:
	ck = m.G0
	bc = ck - 48
	m.G0 = bc
	d = bc
	goto o
p:
	G = 0
	cm = m.G1
	if cm == 2 {
		goto aw
	}
	at = c
	be = G
	bf = G
	bg = G
ax:
	cv = m.G1
	if cv == 2 {
		goto ay
	}
	au = G
az:
	cC = m.G1
	if cC == 0 {
		goto aA
	}
	av = be
	aw = bg
aB:
	cE = m.G1
	if aw != 0 {
		goto aC
	}
	bh = 1
aD:
	if bh == 0 {
		N = av
		goto d
	}
	ax = at
	bi = av
	bj = bf
	bk = aw
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = m.G1
	if cF == 0 {
		goto aF
	}
	s = ax
	I = bi
	az = bj
	J = bk
aG:
	cG = m.G1
	if cG == 0 {
		goto aH
	}
aI:
	cH = m.G1
	bm = 0
	if base.B2i32(cH == bm)|base.B2i32(au == bm) != 0 {
		goto aJ
	}
aK:
	cJ = m.G1
	if cJ == 0 {
		goto aL
	}
aM:
	cK = m.G1
	if cK == 0 {
		goto aN
	}
	aA = I
	K = az
	aB = J
aO:
	cL = m.G1
	if cL == 0 {
		goto aP
	}
	aD = aA
aQ:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(au == 1) != 0 {
		goto aR
	}
aS:
	cO = m.G1
	if cO == 0 {
		goto aT
	}
	bq = aD
aU:
	cP = m.G1
	if cP == 0 {
		goto aV
	}
	bt = bq
aW:
	N = bt
d:
	cS = m.G1
	if cS == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c2 = m.G1
	if c2 == 1 {
		h = c
		i = e
		j = g
		k = as
		l = F
		n = 0
		goto a
	}
	P = t
	goto q
aw:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 16
	cq = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(H)))
	cs = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(H)+12))
	at = cr
	be = cs
	bf = cu
	bg = ct
	goto ax
h:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = bx
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(O))) = s
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bv
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 16
	t = 0
	goto b
ay:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	au = cB
	goto az
aA:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(at+8))))
	av = 1
	aw = cD & 128
	goto aB
aC:
	bh = cE
	goto aD
aF:
	bl = 0
	r = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	if r == 2 {
		N = bl
		goto d
	}
	if r == 0 {
		goto aY
	}
	if r&3 != 0 {
		goto aZ
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if ay&2048 != 0 {
		goto a0
	}
	s = r
	I = bl
	az = ay
	J = ay&31 - 5
	goto aG
aY:
	t = 1
	goto b
aZ:
	t = 1
	goto b
a0:
	t = 1
	goto b
aH:
	switch J {
	case 0:
		N = I
		goto d
	default:
	case 7:
		goto aM
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5077(m, s, 25218793)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		bu = I
		bv = az
		bw = J
		bx = 0
		goto h
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	bn = *(*int32)(unsafe.Add(a, uint32(s+16)))
	bo = bn & -2
	aA = bo
	K = bn
	aB = bo
	goto aO
aP:
	L = aA
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 27750592 {
		bq = L
		goto aU
	}
	aC = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if aC != 0 {
		L = aC
		goto a1
	}
	aD = aC
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5076(m, aB, 27750592)
	a = m.M
	b = m.StepsLeft
	bp = 1
	cN = m.G1
	if cN == bp {
		bu = aD
		bv = K
		bw = aB
		bx = bp
		goto h
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	br = s + 20
	aE = 1
	if K&aE == 0 {
		goto a2
	}
	aF = br
a3:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aF+8))))
	cR = base.B2i32(bs&128 == 0)
	if bs&128 == 0 {
		ax = aF
		bi = aE
		bj = K
		bk = cR
		goto aE
	}
	bt = aE
	goto aW
a2:
	cQ = *(*int32)(unsafe.Add(a, uint32(br)))
	aF = cQ
	goto a3
aX:
	t = N
	goto b
r:
	if P != 0 {
		bX = c
		aU = g
		aV = P
		aW = F
		goto O
	}
	Q = d + 44
	u = d + 40
	goto s
t:
	m.StepsLeft = b - 1
	c5 = Fn6597(m, c, Q, u)
	a = m.M
	b = m.StepsLeft
	by = 1
	c6 = m.G1
	if c6 == by {
		h = c
		i = e
		j = g
		k = Q
		l = u
		n = by
		goto a
	}
	R = c5
	goto u
v:
	c8 = base.B2i32(R == 0)
	if R == 0 {
		bY = c
		aX = g
		aY = c8
		aZ = u
		goto U
	}
	S = d + 36
	T = d + 32
	goto w
x:
	m.StepsLeft = b - 1
	da = Fn6597(m, c, S, T)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		h = c
		i = e
		j = g
		k = S
		l = T
		n = 2
		goto a
	}
	bz = da
	goto y
z:
	U = *(*int32)(unsafe.Add(a, uint32(d)+32))
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	bA = V + 4
	if uint32(bA) < uint32(V) {
		a0 = c
		am = g
		C = V
		D = U
		goto f
	}
	if uint32(U) < uint32(bA) {
		a0 = c
		am = g
		C = V
		D = U
		goto f
	}
	v = base.B2i32(g&1 == 0)
	w = U
	goto A
B:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 3) != 0 {
		goto a4
	}
	bB = g
a5:
	o = bB
	goto C
a4:
	m.StepsLeft = b - 1
	df = Fn7407(m, g)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		h = c
		i = e
		j = g
		k = v
		l = w
		n = 3
		goto a
	}
	bB = df
	goto a5
D:
	W = 0
	di = m.G1
	if di == 2 {
		goto a6
	}
	aG = c
	bC = W
	bD = W
	bE = W
a7:
	dr = m.G1
	if dr == 2 {
		goto a8
	}
	aH = W
a9:
	dy = m.G1
	if dy == 0 {
		goto ba
	}
	aI = bC
	aJ = bE
bb:
	dA = m.G1
	if aJ != 0 {
		goto bc
	}
	bF = 1
bd:
	if bF == 0 {
		ac = aI
		goto e
	}
	aK = aG
	bG = aI
	bH = bD
	bI = aJ
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = m.G1
	if dB == 0 {
		goto bf
	}
	y = aK
	Y = bG
	aM = bH
	Z = bI
bg:
	dC = m.G1
	if dC == 0 {
		goto bh
	}
bi:
	dD = m.G1
	bK = 0
	if base.B2i32(dD == bK)|base.B2i32(aH == bK) != 0 {
		goto bj
	}
bk:
	dF = m.G1
	if dF == 0 {
		goto bl
	}
bm:
	dG = m.G1
	if dG == 0 {
		goto bn
	}
	aN = Y
	aa = aM
	aO = Z
bo:
	dH = m.G1
	if dH == 0 {
		goto bp
	}
	aQ = aN
bq:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(aH == 1) != 0 {
		goto br
	}
bs:
	dK = m.G1
	if dK == 0 {
		goto bt
	}
	bO = aQ
bu:
	dL = m.G1
	if dL == 0 {
		goto bv
	}
	bR = bO
bw:
	ac = bR
e:
	dO = m.G1
	if dO == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dY = m.G1
	if dY == 1 {
		h = c
		i = e
		j = o
		k = v
		l = w
		n = 4
		goto a
	}
	ae = z
	goto E
a6:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 16
	dm = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(X)))
	do = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(X)+12))
	aG = dn
	bC = do
	bD = dq
	bE = dp
	goto a7
i:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bV
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = y
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bT
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 16
	z = 0
	goto c
a8:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	aH = dx
	goto a9
ba:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aG+8))))
	aI = 1
	aJ = dz & 128
	goto bb
bc:
	bF = dA
	goto bd
bf:
	bJ = 0
	x = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	if x == 2 {
		ac = bJ
		goto e
	}
	if x == 0 {
		goto by
	}
	if x&3 != 0 {
		goto bz
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if aL&2048 != 0 {
		goto bA
	}
	y = x
	Y = bJ
	aM = aL
	Z = aL&31 - 5
	goto bg
by:
	z = 1
	goto c
bz:
	z = 1
	goto c
bA:
	z = 1
	goto c
bh:
	switch Z {
	case 0:
		ac = Y
		goto e
	default:
	case 7:
		goto bm
	}
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn5077(m, y, 25218793)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		bS = Y
		bT = aM
		bU = Z
		bV = 0
		goto i
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	bL = *(*int32)(unsafe.Add(a, uint32(y+16)))
	bM = bL & -2
	aN = bM
	aa = bL
	aO = bM
	goto bo
bp:
	ab = aN
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 27750592 {
		bO = ab
		goto bu
	}
	aP = *(*int32)(unsafe.Add(a, uint32(ab+52)))
	if aP != 0 {
		ab = aP
		goto bB
	}
	aQ = aP
	goto bq
br:
	m.StepsLeft = b - 1
	Fn5076(m, aO, 27750592)
	a = m.M
	b = m.StepsLeft
	bN = 1
	dJ = m.G1
	if dJ == bN {
		bS = aQ
		bT = aa
		bU = aO
		bV = bN
		goto i
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	bP = y + 20
	aR = 1
	if aa&aR == 0 {
		goto bC
	}
	aS = bP
bD:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aS+8))))
	dN = base.B2i32(bQ&128 == 0)
	if bQ&128 == 0 {
		aK = aS
		bG = aR
		bH = aa
		bI = dN
		goto be
	}
	bR = aR
	goto bw
bC:
	dM = *(*int32)(unsafe.Add(a, uint32(bP)))
	aS = dM
	goto bD
bx:
	z = ac
	goto c
F:
	if ae != 0 {
		bZ = c
		a1 = o
		a2 = ae
		a3 = w
		goto af
	}
	af = d + 44
	A = d + 40
	goto G
H:
	m.StepsLeft = b - 1
	d1 = Fn6597(m, c, af, A)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		h = c
		i = e
		j = o
		k = af
		l = A
		n = 5
		goto a
	}
	ag = d1
	goto I
J:
	d4 = base.B2i32(ag == 0)
	if ag == 0 {
		b0 = c
		a4 = o
		a5 = d4
		a6 = A
		goto al
	}
	ah = d + 36
	ai = d + 32
	goto K
L:
	m.StepsLeft = b - 1
	d6 = Fn6597(m, c, ah, ai)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		h = c
		i = e
		j = o
		k = ah
		l = ai
		n = 6
		goto a
	}
	bW = d6
	goto M
N:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+32))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = B + 4
	if uint32(aj) < uint32(B) {
		aq = B
		a7 = o
		ar = aT
		a8 = aj
		goto g
	}
	if uint32(aT) < uint32(aj) {
		aq = B
		a7 = o
		ar = aT
		a8 = aj
		goto g
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d9+B))) = o
	ea = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ea + 4
	m.G0 = d + 48
	m.StepsLeft = b
	return
P:
	ec = *(*int32)(unsafe.Add(a, _consts[64]))
	ak = ec
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5036(m, ak, 25376372, 0)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		h = ak
		i = e
		j = aU
		k = aV
		l = aW
		n = 7
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	eh = *(*int32)(unsafe.Add(a, _consts[65]))
	al = eh
	goto W
X:
	m.StepsLeft = b - 1
	Fn5036(m, al, 25376668, 0)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		h = al
		i = e
		j = aX
		k = aY
		l = aZ
		n = 8
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
	em = *(*int32)(unsafe.Add(a, _consts[14]))
	an = em
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5036(m, an, 25358240, d)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		h = an
		i = e
		j = am
		k = C
		l = D
		n = 9
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	er = *(*int32)(unsafe.Add(a, _consts[64]))
	ao = er
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5036(m, ao, 25376372, 0)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		h = ao
		i = e
		j = a1
		k = a2
		l = a3
		n = 10
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ew = *(*int32)(unsafe.Add(a, _consts[65]))
	ap = ew
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5036(m, ap, 25376668, 0)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		h = ap
		i = e
		j = a4
		k = a5
		l = a6
		n = 11
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ar
	eB = *(*int32)(unsafe.Add(a, _consts[14]))
	a9 = eB
	ba = d + 16
	goto as
at:
	m.StepsLeft = b - 1
	Fn5036(m, a9, 25358240, ba)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		h = a9
		i = ba
		j = a7
		k = ar
		l = a8
		n = 12
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6720(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, b0, b1, b2, b3, b4, p, b5, b6, b7, b8, b9, ca, d, e, n int32
	var ar, ba, E, cb, cc, cd, ce, cf, cg, ch, f, ci, cj, bb, c, ck int32
	var bc, F, cl, cm, cn, co, cp, G, cq, cr, cs, ct, as, bd, be, bf int32
	var cu, cv, cw, cx, cy, cz, cA, at, cB, cC, au, av, cD, bg, aw, bh int32
	var bi, bj, cE, bk, s, ax, t, H, ay, I, cF, cG, bl, cH, cI, cJ int32
	var bm, bn, az, J, aA, cK, K, aB, aC, cL, bo, cM, cN, bp, cO, bq int32
	var aD, cP, aE, br, cQ, bs, L, cR, bt, bu, bv, bw, cS, cT, cU, cV int32
	var cW, cX, N, cY, cZ, c0, u, c1, O, c2, P, v, c3, c4, bx, c5 int32
	var Q, c6, c7, R, S, c8, c9, da, by, db, T, U, bz, q, o, dc int32
	var dd, de, V, df, dg, dh, di, dj, W, dk, dl, dm, dn, aF, bA, bB int32
	var bC, do, dp, dq, dr, ds, dt, du, aG, dv, dw, aH, aI, dx, bD, aJ int32
	var bE, bF, bG, dy, bH, w, aK, x, X, aL, Y, dz, dA, bI, dB, dC int32
	var dD, bJ, bK, aM, Z, aN, dE, aa, aO, aP, dF, bL, dG, dH, bM, dI int32
	var bN, aQ, dJ, aR, bO, dK, bP, ab, dL, bQ, bR, bS, bT, dM, dN, dO int32
	var dP, dQ, dR, ac, dS, dT, dU, y, dV, ad, dW, ae, z, dX, dY, dZ int32
	var af, d0, d1, ag, ah, d2, d3, d4, bU, d5, aS, A, ai, d6, bV, d7 int32
	var bW, aT, aU, aV, d8, d9, aj, ea, eb, ec, bX, aW, aX, aY, ed, ee int32
	var ak, ef, eg, eh, aZ, al, B, C, ei, ej, am, ek, el, em, bY, a0 int32
	var a1, a2, en, eo, an, ep, eq, er, bZ, a3, a4, a5, es, et, ao, eu int32
	var ev, ew, ap, aq, a6, a7, ex, ey, a8, a9, ez, eA, eB, g, h, i int32
	var j, k, l, eC, eD, eE, eF, eG, eH, r, eI, eJ, eK int32
	var eL, eM int64
	D = 0
	b0 = m.G1
	if b0 == 2 {
		goto j
	}
	d = l0
	e = l1
	n = l2
	ar = D
	ba = D
	E = D
k:
	cb = m.G1
	if cb == 2 {
		goto l
	}
	f = D
m:
	ci = m.G1
	if ci == 0 {
		goto n
	}
	c = ba
o:
	ck = m.G1
	bc = 0
	if base.B2i32(ck == bc)|base.B2i32(f == bc) != 0 {
		goto p
	}
	O = ar
q:
	c2 = m.G1
	if c2 == 0 {
		goto r
	}
	P = O
	v = E
s:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	Q = P
u:
	c6 = m.G1
	if c6 == 0 {
		goto v
	}
	R = Q
	S = v
w:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	by = R
y:
	db = m.G1
	if db == 0 {
		goto z
	}
	q = by
	o = S
A:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
	ad = n
E:
	dW = m.G1
	if dW == 0 {
		goto F
	}
	ae = ad
	z = q
G:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
	af = ae
I:
	d0 = m.G1
	if d0 == 0 {
		goto J
	}
	ag = af
	ah = z
K:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 6) != 0 {
		goto L
	}
	bU = d
M:
	d5 = m.G1
	if d5 == 0 {
		goto N
	}
	bW = bU
	aT = ag
	aU = ah
	aV = o
O:
	d8 = m.G1
	if d8 == 0 {
		goto P
	}
	aj = bW
Q:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(f == 7) != 0 {
		goto R
	}
S:
	ec = m.G1
	if ec == 0 {
		goto T
	}
	bX = aj
	aW = aT
	aX = aU
	aY = aV
U:
	ed = m.G1
	if ed == 0 {
		goto V
	}
	ak = bX
W:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(f == 8) != 0 {
		goto X
	}
Y:
	eh = m.G1
	if eh == 0 {
		goto Z
	}
	aZ = ak
	al = aW
	B = aX
	C = aY
f:
	ei = m.G1
	if ei == 0 {
		goto aa
	}
	am = aZ
ab:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(f == 9) != 0 {
		goto ac
	}
ad:
	em = m.G1
	if em == 0 {
		goto ae
	}
	bY = am
	a0 = al
	a1 = B
	a2 = C
af:
	en = m.G1
	if en == 0 {
		goto ag
	}
	an = bY
ah:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(f == 10) != 0 {
		goto ai
	}
aj:
	er = m.G1
	if er == 0 {
		goto ak
	}
	bZ = an
	a3 = a0
	a4 = a1
	a5 = a2
al:
	es = m.G1
	if es == 0 {
		goto am
	}
	ao = bZ
an:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(f == 11) != 0 {
		goto ao
	}
ap:
	ew = m.G1
	if ew == 0 {
		goto aq
	}
	ap = ao
	aq = a3
	a6 = a4
	a7 = a5
g:
	ex = m.G1
	if ex == 0 {
		goto ar
	}
	a8 = ap
	a9 = e
as:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(f == 12) != 0 {
		goto at
	}
au:
	eB = m.G1
	if eB == 0 {
		goto av
	}
	m.StepsLeft = b
	return
j:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 24
	b4 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(p)))
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = b5
	e = ca
	n = b6
	ar = b7
	ba = b8
	E = b9
	goto k
a:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = l
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = k
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 24
	m.StepsLeft = b
	return
l:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	f = ch
	goto m
n:
	cj = m.G0
	bb = cj + -64
	m.G0 = bb
	c = bb
	goto o
p:
	F = 0
	cl = m.G1
	if cl == 2 {
		goto aw
	}
	as = d
	bd = F
	be = F
	bf = F
ax:
	cu = m.G1
	if cu == 2 {
		goto ay
	}
	at = F
az:
	cB = m.G1
	if cB == 0 {
		goto aA
	}
	au = bd
	av = bf
aB:
	cD = m.G1
	if av != 0 {
		goto aC
	}
	bg = 1
aD:
	if bg == 0 {
		L = au
		goto d
	}
	aw = as
	bh = au
	bi = be
	bj = av
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = m.G1
	if cE == 0 {
		goto aF
	}
	t = aw
	H = bh
	ay = bi
	I = bj
aG:
	cF = m.G1
	if cF == 0 {
		goto aH
	}
aI:
	cG = m.G1
	bl = 0
	if base.B2i32(cG == bl)|base.B2i32(at == bl) != 0 {
		goto aJ
	}
aK:
	cI = m.G1
	if cI == 0 {
		goto aL
	}
aM:
	cJ = m.G1
	if cJ == 0 {
		goto aN
	}
	az = H
	J = ay
	aA = I
aO:
	cK = m.G1
	if cK == 0 {
		goto aP
	}
	aC = az
aQ:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(at == 1) != 0 {
		goto aR
	}
aS:
	cN = m.G1
	if cN == 0 {
		goto aT
	}
	bp = aC
aU:
	cO = m.G1
	if cO == 0 {
		goto aV
	}
	bs = bp
aW:
	L = bs
d:
	cR = m.G1
	if cR == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c1 = m.G1
	if c1 == 1 {
		g = d
		h = e
		i = n
		j = ar
		k = E
		l = 0
		goto a
	}
	O = u
	goto q
aw:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 16
	cp = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(G)))
	cr = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(G)+12))
	as = cq
	bd = cr
	be = ct
	bf = cs
	goto ax
h:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = bw
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(N))) = t
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bu
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 16
	u = 0
	goto b
ay:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	at = cA
	goto az
aA:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(as+8))))
	au = 1
	av = cC & 128
	goto aB
aC:
	bg = cD
	goto aD
aF:
	bk = 0
	s = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	if s == 2 {
		L = bk
		goto d
	}
	if s == 0 {
		goto aY
	}
	if s&3 != 0 {
		goto aZ
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if ax&2048 != 0 {
		goto a0
	}
	t = s
	H = bk
	ay = ax
	I = ax&31 - 5
	goto aG
aY:
	u = 1
	goto b
aZ:
	u = 1
	goto b
a0:
	u = 1
	goto b
aH:
	switch I {
	case 0:
		L = H
		goto d
	default:
	case 7:
		goto aM
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5077(m, t, 25218793)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		bt = H
		bu = ay
		bv = I
		bw = 0
		goto h
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	bm = *(*int32)(unsafe.Add(a, uint32(t+16)))
	bn = bm & -2
	az = bn
	J = bm
	aA = bn
	goto aO
aP:
	K = az
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 27750592 {
		bp = K
		goto aU
	}
	aB = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if aB != 0 {
		K = aB
		goto a1
	}
	aC = aB
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5076(m, aA, 27750592)
	a = m.M
	b = m.StepsLeft
	bo = 1
	cM = m.G1
	if cM == bo {
		bt = aC
		bu = J
		bv = aA
		bw = bo
		goto h
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	bq = t + 20
	aD = 1
	if J&aD == 0 {
		goto a2
	}
	aE = bq
a3:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aE+8))))
	cQ = base.B2i32(br&128 == 0)
	if br&128 == 0 {
		aw = aE
		bh = aD
		bi = J
		bj = cQ
		goto aE
	}
	bs = aD
	goto aW
a2:
	cP = *(*int32)(unsafe.Add(a, uint32(bq)))
	aE = cP
	goto a3
aX:
	u = L
	goto b
r:
	if O != 0 {
		bW = d
		aT = n
		aU = O
		aV = E
		goto O
	}
	P = c + 32
	v = c + 60
	goto s
t:
	m.StepsLeft = b - 1
	c4 = Fn6597(m, d, P, v)
	a = m.M
	b = m.StepsLeft
	bx = 1
	c5 = m.G1
	if c5 == bx {
		g = d
		h = e
		i = n
		j = P
		k = v
		l = bx
		goto a
	}
	Q = c4
	goto u
v:
	c7 = base.B2i32(Q == 0)
	if Q == 0 {
		bX = d
		aW = n
		aX = c7
		aY = v
		goto U
	}
	R = c + 52
	S = c + 48
	goto w
x:
	m.StepsLeft = b - 1
	c9 = Fn6597(m, d, R, S)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		g = d
		h = e
		i = n
		j = R
		k = S
		l = 2
		goto a
	}
	by = c9
	goto y
z:
	T = *(*int32)(unsafe.Add(a, uint32(c)+48))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	bz = U + 16
	if uint32(bz) < uint32(U) {
		aZ = d
		al = n
		B = U
		C = T
		goto f
	}
	if uint32(T) < uint32(bz) {
		aZ = d
		al = n
		B = U
		C = T
		goto f
	}
	q = c + 32
	o = T
	goto A
B:
	m.StepsLeft = b - 1
	Fn7437(m, q, n)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		g = d
		h = e
		i = n
		j = q
		k = o
		l = 3
		goto a
	}
	goto C
D:
	V = 0
	df = m.G1
	if df == 2 {
		goto a4
	}
	aF = d
	bA = V
	bB = V
	bC = V
a5:
	do = m.G1
	if do == 2 {
		goto a6
	}
	aG = V
a7:
	dv = m.G1
	if dv == 0 {
		goto a8
	}
	aH = bA
	aI = bC
a9:
	dx = m.G1
	if aI != 0 {
		goto ba
	}
	bD = 1
bb:
	if bD == 0 {
		ab = aH
		goto e
	}
	aJ = aF
	bE = aH
	bF = bB
	bG = aI
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = m.G1
	if dy == 0 {
		goto bd
	}
	x = aJ
	X = bE
	aL = bF
	Y = bG
be:
	dz = m.G1
	if dz == 0 {
		goto bf
	}
bg:
	dA = m.G1
	bI = 0
	if base.B2i32(dA == bI)|base.B2i32(aG == bI) != 0 {
		goto bh
	}
bi:
	dC = m.G1
	if dC == 0 {
		goto bj
	}
bk:
	dD = m.G1
	if dD == 0 {
		goto bl
	}
	aM = X
	Z = aL
	aN = Y
bm:
	dE = m.G1
	if dE == 0 {
		goto bn
	}
	aP = aM
bo:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(aG == 1) != 0 {
		goto bp
	}
bq:
	dH = m.G1
	if dH == 0 {
		goto br
	}
	bM = aP
bs:
	dI = m.G1
	if dI == 0 {
		goto bt
	}
	bP = bM
bu:
	ab = bP
e:
	dL = m.G1
	if dL == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dV = m.G1
	if dV == 1 {
		g = d
		h = e
		i = n
		j = q
		k = o
		l = 4
		goto a
	}
	ad = y
	goto E
a4:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 16
	dj = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(W)))
	dl = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(W)+12))
	aF = dk
	bA = dl
	bB = dn
	bC = dm
	goto a5
i:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = bT
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = x
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bR
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 16
	y = 0
	goto c
a6:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	aG = du
	goto a7
a8:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aF+8))))
	aH = 1
	aI = dw & 128
	goto a9
ba:
	bD = dx
	goto bb
bd:
	bH = 0
	w = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	if w == 2 {
		ab = bH
		goto e
	}
	if w == 0 {
		goto bw
	}
	if w&3 != 0 {
		goto bx
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if aK&2048 != 0 {
		goto by
	}
	x = w
	X = bH
	aL = aK
	Y = aK&31 - 5
	goto be
bw:
	y = 1
	goto c
bx:
	y = 1
	goto c
by:
	y = 1
	goto c
bf:
	switch Y {
	case 0:
		ab = X
		goto e
	default:
	case 7:
		goto bk
	}
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn5077(m, x, 25218793)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		bQ = X
		bR = aL
		bS = Y
		bT = 0
		goto i
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	bJ = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bK = bJ & -2
	aM = bK
	Z = bJ
	aN = bK
	goto bm
bn:
	aa = aM
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 27750592 {
		bM = aa
		goto bs
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aa+52)))
	if aO != 0 {
		aa = aO
		goto bz
	}
	aP = aO
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn5076(m, aN, 27750592)
	a = m.M
	b = m.StepsLeft
	bL = 1
	dG = m.G1
	if dG == bL {
		bQ = aP
		bR = Z
		bS = aN
		bT = bL
		goto i
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	bN = x + 20
	aQ = 1
	if Z&aQ == 0 {
		goto bA
	}
	aR = bN
bB:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aR+8))))
	dK = base.B2i32(bO&128 == 0)
	if bO&128 == 0 {
		aJ = aR
		bE = aQ
		bF = Z
		bG = dK
		goto bc
	}
	bP = aQ
	goto bu
bA:
	dJ = *(*int32)(unsafe.Add(a, uint32(bN)))
	aR = dJ
	goto bB
bv:
	y = ab
	goto c
F:
	if ad != 0 {
		bY = d
		a0 = ad
		a1 = q
		a2 = o
		goto af
	}
	ae = c + 60
	z = c + 56
	goto G
H:
	m.StepsLeft = b - 1
	dY = Fn6597(m, d, ae, z)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		g = d
		h = e
		i = ae
		j = z
		k = o
		l = 5
		goto a
	}
	af = dY
	goto I
J:
	d1 = base.B2i32(af == 0)
	if af == 0 {
		bZ = d
		a3 = d1
		a4 = z
		a5 = o
		goto al
	}
	ag = c + 52
	ah = c + 48
	goto K
L:
	m.StepsLeft = b - 1
	d3 = Fn6597(m, d, ag, ah)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		g = d
		h = e
		i = ag
		j = ah
		k = o
		l = 6
		goto a
	}
	bU = d3
	goto M
N:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = A + 16
	if uint32(ai) < uint32(A) {
		ap = A
		aq = aS
		a6 = ai
		a7 = o
		goto g
	}
	if uint32(aS) < uint32(ai) {
		ap = A
		aq = aS
		a6 = ai
		a7 = o
		goto g
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bV = d6 + A
	eL = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(bV))) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(bV)+8)) = eM
	d7 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d7 + 16
	m.G0 = c - -64
	m.StepsLeft = b
	return
P:
	d9 = *(*int32)(unsafe.Add(a, _consts[64]))
	aj = d9
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5036(m, aj, 25376372, 0)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		g = aj
		h = e
		i = aT
		j = aU
		k = aV
		l = 7
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ee = *(*int32)(unsafe.Add(a, _consts[65]))
	ak = ee
	goto W
X:
	m.StepsLeft = b - 1
	Fn5036(m, ak, 25376668, 0)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		g = ak
		h = e
		i = aW
		j = aX
		k = aY
		l = 8
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	ej = *(*int32)(unsafe.Add(a, _consts[14]))
	am = ej
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5036(m, am, 25358240, c)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		g = am
		h = e
		i = al
		j = B
		k = C
		l = 9
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	eo = *(*int32)(unsafe.Add(a, _consts[64]))
	an = eo
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5036(m, an, 25376372, 0)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		g = an
		h = e
		i = a0
		j = a1
		k = a2
		l = 10
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	et = *(*int32)(unsafe.Add(a, _consts[65]))
	ao = et
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5036(m, ao, 25376668, 0)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		g = ao
		h = e
		i = a3
		j = a4
		k = a5
		l = 11
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aq
	ey = *(*int32)(unsafe.Add(a, _consts[14]))
	a8 = ey
	a9 = c + 16
	goto as
at:
	m.StepsLeft = b - 1
	Fn5036(m, a8, 25358240, a9)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		g = a8
		h = a9
		i = aq
		j = a6
		k = a7
		l = 12
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6722(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, b0, b1, b2, b3, b4, p, b5, b6, b7, b8, b9, ca, d, e, n int32
	var ar, ba, E, cb, cc, cd, ce, cf, cg, ch, f, ci, cj, bb, c, ck int32
	var bc, F, cl, cm, cn, co, cp, G, cq, cr, cs, ct, as, bd, be, bf int32
	var cu, cv, cw, cx, cy, cz, cA, at, cB, cC, au, av, cD, bg, aw, bh int32
	var bi, bj, cE, bk, s, ax, t, H, ay, I, cF, cG, bl, cH, cI, cJ int32
	var bm, bn, az, J, aA, cK, K, aB, aC, cL, bo, cM, cN, bp, cO, bq int32
	var aD, cP, aE, br, cQ, bs, L, cR, bt, bu, bv, bw, cS, cT, cU, cV int32
	var cW, cX, N, cY, cZ, c0, u, c1, O, c2, P, v, c3, c4, bx, c5 int32
	var Q, c6, c7, R, S, c8, c9, da, by, db, T, U, bz, q, o, dc int32
	var dd, de, V, df, dg, dh, di, dj, W, dk, dl, dm, dn, aF, bA, bB int32
	var bC, do, dp, dq, dr, ds, dt, du, aG, dv, dw, aH, aI, dx, bD, aJ int32
	var bE, bF, bG, dy, bH, w, aK, x, X, aL, Y, dz, dA, bI, dB, dC int32
	var dD, bJ, bK, aM, Z, aN, dE, aa, aO, aP, dF, bL, dG, dH, bM, dI int32
	var bN, aQ, dJ, aR, bO, dK, bP, ab, dL, bQ, bR, bS, bT, dM, dN, dO int32
	var dP, dQ, dR, ac, dS, dT, dU, y, dV, ad, dW, ae, z, dX, dY, dZ int32
	var af, d0, d1, ag, ah, d2, d3, d4, bU, d5, aS, A, ai, d6, bV, d7 int32
	var bW, aT, aU, aV, d8, d9, aj, ea, eb, ec, bX, aW, aX, aY, ed, ee int32
	var ak, ef, eg, eh, aZ, al, B, C, ei, ej, am, ek, el, em, bY, a0 int32
	var a1, a2, en, eo, an, ep, eq, er, bZ, a3, a4, a5, es, et, ao, eu int32
	var ev, ew, ap, aq, a6, a7, ex, ey, a8, a9, ez, eA, eB, g, h, i int32
	var j, k, l, eC, eD, eE, eF, eG, eH, r, eI, eJ, eK int32
	var eL, eM int64
	D = 0
	b0 = m.G1
	if b0 == 2 {
		goto j
	}
	d = l0
	e = l1
	n = l2
	ar = D
	ba = D
	E = D
k:
	cb = m.G1
	if cb == 2 {
		goto l
	}
	f = D
m:
	ci = m.G1
	if ci == 0 {
		goto n
	}
	c = ba
o:
	ck = m.G1
	bc = 0
	if base.B2i32(ck == bc)|base.B2i32(f == bc) != 0 {
		goto p
	}
	O = ar
q:
	c2 = m.G1
	if c2 == 0 {
		goto r
	}
	P = O
	v = E
s:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	Q = P
u:
	c6 = m.G1
	if c6 == 0 {
		goto v
	}
	R = Q
	S = v
w:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	by = R
y:
	db = m.G1
	if db == 0 {
		goto z
	}
	q = by
	o = S
A:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
	ad = n
E:
	dW = m.G1
	if dW == 0 {
		goto F
	}
	ae = ad
	z = q
G:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
	af = ae
I:
	d0 = m.G1
	if d0 == 0 {
		goto J
	}
	ag = af
	ah = z
K:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 6) != 0 {
		goto L
	}
	bU = d
M:
	d5 = m.G1
	if d5 == 0 {
		goto N
	}
	bW = bU
	aT = ag
	aU = ah
	aV = o
O:
	d8 = m.G1
	if d8 == 0 {
		goto P
	}
	aj = bW
Q:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(f == 7) != 0 {
		goto R
	}
S:
	ec = m.G1
	if ec == 0 {
		goto T
	}
	bX = aj
	aW = aT
	aX = aU
	aY = aV
U:
	ed = m.G1
	if ed == 0 {
		goto V
	}
	ak = bX
W:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(f == 8) != 0 {
		goto X
	}
Y:
	eh = m.G1
	if eh == 0 {
		goto Z
	}
	aZ = ak
	al = aW
	B = aX
	C = aY
f:
	ei = m.G1
	if ei == 0 {
		goto aa
	}
	am = aZ
ab:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(f == 9) != 0 {
		goto ac
	}
ad:
	em = m.G1
	if em == 0 {
		goto ae
	}
	bY = am
	a0 = al
	a1 = B
	a2 = C
af:
	en = m.G1
	if en == 0 {
		goto ag
	}
	an = bY
ah:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(f == 10) != 0 {
		goto ai
	}
aj:
	er = m.G1
	if er == 0 {
		goto ak
	}
	bZ = an
	a3 = a0
	a4 = a1
	a5 = a2
al:
	es = m.G1
	if es == 0 {
		goto am
	}
	ao = bZ
an:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(f == 11) != 0 {
		goto ao
	}
ap:
	ew = m.G1
	if ew == 0 {
		goto aq
	}
	ap = ao
	aq = a3
	a6 = a4
	a7 = a5
g:
	ex = m.G1
	if ex == 0 {
		goto ar
	}
	a8 = ap
	a9 = e
as:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(f == 12) != 0 {
		goto at
	}
au:
	eB = m.G1
	if eB == 0 {
		goto av
	}
	m.StepsLeft = b
	return
j:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 24
	b4 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(p)))
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = b5
	e = ca
	n = b6
	ar = b7
	ba = b8
	E = b9
	goto k
a:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = l
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = k
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 24
	m.StepsLeft = b
	return
l:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	f = ch
	goto m
n:
	cj = m.G0
	bb = cj + -64
	m.G0 = bb
	c = bb
	goto o
p:
	F = 0
	cl = m.G1
	if cl == 2 {
		goto aw
	}
	as = d
	bd = F
	be = F
	bf = F
ax:
	cu = m.G1
	if cu == 2 {
		goto ay
	}
	at = F
az:
	cB = m.G1
	if cB == 0 {
		goto aA
	}
	au = bd
	av = bf
aB:
	cD = m.G1
	if av != 0 {
		goto aC
	}
	bg = 1
aD:
	if bg == 0 {
		L = au
		goto d
	}
	aw = as
	bh = au
	bi = be
	bj = av
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = m.G1
	if cE == 0 {
		goto aF
	}
	t = aw
	H = bh
	ay = bi
	I = bj
aG:
	cF = m.G1
	if cF == 0 {
		goto aH
	}
aI:
	cG = m.G1
	bl = 0
	if base.B2i32(cG == bl)|base.B2i32(at == bl) != 0 {
		goto aJ
	}
aK:
	cI = m.G1
	if cI == 0 {
		goto aL
	}
aM:
	cJ = m.G1
	if cJ == 0 {
		goto aN
	}
	az = H
	J = ay
	aA = I
aO:
	cK = m.G1
	if cK == 0 {
		goto aP
	}
	aC = az
aQ:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(at == 1) != 0 {
		goto aR
	}
aS:
	cN = m.G1
	if cN == 0 {
		goto aT
	}
	bp = aC
aU:
	cO = m.G1
	if cO == 0 {
		goto aV
	}
	bs = bp
aW:
	L = bs
d:
	cR = m.G1
	if cR == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c1 = m.G1
	if c1 == 1 {
		g = d
		h = e
		i = n
		j = ar
		k = E
		l = 0
		goto a
	}
	O = u
	goto q
aw:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 16
	cp = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(G)))
	cr = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(G)+12))
	as = cq
	bd = cr
	be = ct
	bf = cs
	goto ax
h:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = bw
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(N))) = t
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bu
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 16
	u = 0
	goto b
ay:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	at = cA
	goto az
aA:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(as+8))))
	au = 1
	av = cC & 128
	goto aB
aC:
	bg = cD
	goto aD
aF:
	bk = 0
	s = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	if s == 2 {
		L = bk
		goto d
	}
	if s == 0 {
		goto aY
	}
	if s&3 != 0 {
		goto aZ
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if ax&2048 != 0 {
		goto a0
	}
	t = s
	H = bk
	ay = ax
	I = ax&31 - 5
	goto aG
aY:
	u = 1
	goto b
aZ:
	u = 1
	goto b
a0:
	u = 1
	goto b
aH:
	switch I {
	case 0:
		L = H
		goto d
	default:
	case 7:
		goto aM
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5077(m, t, 25218793)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		bt = H
		bu = ay
		bv = I
		bw = 0
		goto h
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	bm = *(*int32)(unsafe.Add(a, uint32(t+16)))
	bn = bm & -2
	az = bn
	J = bm
	aA = bn
	goto aO
aP:
	K = az
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 27750592 {
		bp = K
		goto aU
	}
	aB = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if aB != 0 {
		K = aB
		goto a1
	}
	aC = aB
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5076(m, aA, 27750592)
	a = m.M
	b = m.StepsLeft
	bo = 1
	cM = m.G1
	if cM == bo {
		bt = aC
		bu = J
		bv = aA
		bw = bo
		goto h
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	bq = t + 20
	aD = 1
	if J&aD == 0 {
		goto a2
	}
	aE = bq
a3:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aE+8))))
	cQ = base.B2i32(br&128 == 0)
	if br&128 == 0 {
		aw = aE
		bh = aD
		bi = J
		bj = cQ
		goto aE
	}
	bs = aD
	goto aW
a2:
	cP = *(*int32)(unsafe.Add(a, uint32(bq)))
	aE = cP
	goto a3
aX:
	u = L
	goto b
r:
	if O != 0 {
		bW = d
		aT = n
		aU = O
		aV = E
		goto O
	}
	P = c + 32
	v = c + 60
	goto s
t:
	m.StepsLeft = b - 1
	c4 = Fn6597(m, d, P, v)
	a = m.M
	b = m.StepsLeft
	bx = 1
	c5 = m.G1
	if c5 == bx {
		g = d
		h = e
		i = n
		j = P
		k = v
		l = bx
		goto a
	}
	Q = c4
	goto u
v:
	c7 = base.B2i32(Q == 0)
	if Q == 0 {
		bX = d
		aW = n
		aX = c7
		aY = v
		goto U
	}
	R = c + 52
	S = c + 48
	goto w
x:
	m.StepsLeft = b - 1
	c9 = Fn6597(m, d, R, S)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		g = d
		h = e
		i = n
		j = R
		k = S
		l = 2
		goto a
	}
	by = c9
	goto y
z:
	T = *(*int32)(unsafe.Add(a, uint32(c)+48))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	bz = U + 16
	if uint32(bz) < uint32(U) {
		aZ = d
		al = n
		B = U
		C = T
		goto f
	}
	if uint32(T) < uint32(bz) {
		aZ = d
		al = n
		B = U
		C = T
		goto f
	}
	q = c + 32
	o = T
	goto A
B:
	m.StepsLeft = b - 1
	Fn7438(m, q, n)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		g = d
		h = e
		i = n
		j = q
		k = o
		l = 3
		goto a
	}
	goto C
D:
	V = 0
	df = m.G1
	if df == 2 {
		goto a4
	}
	aF = d
	bA = V
	bB = V
	bC = V
a5:
	do = m.G1
	if do == 2 {
		goto a6
	}
	aG = V
a7:
	dv = m.G1
	if dv == 0 {
		goto a8
	}
	aH = bA
	aI = bC
a9:
	dx = m.G1
	if aI != 0 {
		goto ba
	}
	bD = 1
bb:
	if bD == 0 {
		ab = aH
		goto e
	}
	aJ = aF
	bE = aH
	bF = bB
	bG = aI
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = m.G1
	if dy == 0 {
		goto bd
	}
	x = aJ
	X = bE
	aL = bF
	Y = bG
be:
	dz = m.G1
	if dz == 0 {
		goto bf
	}
bg:
	dA = m.G1
	bI = 0
	if base.B2i32(dA == bI)|base.B2i32(aG == bI) != 0 {
		goto bh
	}
bi:
	dC = m.G1
	if dC == 0 {
		goto bj
	}
bk:
	dD = m.G1
	if dD == 0 {
		goto bl
	}
	aM = X
	Z = aL
	aN = Y
bm:
	dE = m.G1
	if dE == 0 {
		goto bn
	}
	aP = aM
bo:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(aG == 1) != 0 {
		goto bp
	}
bq:
	dH = m.G1
	if dH == 0 {
		goto br
	}
	bM = aP
bs:
	dI = m.G1
	if dI == 0 {
		goto bt
	}
	bP = bM
bu:
	ab = bP
e:
	dL = m.G1
	if dL == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dV = m.G1
	if dV == 1 {
		g = d
		h = e
		i = n
		j = q
		k = o
		l = 4
		goto a
	}
	ad = y
	goto E
a4:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 16
	dj = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(W)))
	dl = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(W)+12))
	aF = dk
	bA = dl
	bB = dn
	bC = dm
	goto a5
i:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = bT
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = x
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bR
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 16
	y = 0
	goto c
a6:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	aG = du
	goto a7
a8:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aF+8))))
	aH = 1
	aI = dw & 128
	goto a9
ba:
	bD = dx
	goto bb
bd:
	bH = 0
	w = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	if w == 2 {
		ab = bH
		goto e
	}
	if w == 0 {
		goto bw
	}
	if w&3 != 0 {
		goto bx
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if aK&2048 != 0 {
		goto by
	}
	x = w
	X = bH
	aL = aK
	Y = aK&31 - 5
	goto be
bw:
	y = 1
	goto c
bx:
	y = 1
	goto c
by:
	y = 1
	goto c
bf:
	switch Y {
	case 0:
		ab = X
		goto e
	default:
	case 7:
		goto bk
	}
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn5077(m, x, 25218793)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		bQ = X
		bR = aL
		bS = Y
		bT = 0
		goto i
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	bJ = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bK = bJ & -2
	aM = bK
	Z = bJ
	aN = bK
	goto bm
bn:
	aa = aM
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 27750592 {
		bM = aa
		goto bs
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aa+52)))
	if aO != 0 {
		aa = aO
		goto bz
	}
	aP = aO
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn5076(m, aN, 27750592)
	a = m.M
	b = m.StepsLeft
	bL = 1
	dG = m.G1
	if dG == bL {
		bQ = aP
		bR = Z
		bS = aN
		bT = bL
		goto i
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	bN = x + 20
	aQ = 1
	if Z&aQ == 0 {
		goto bA
	}
	aR = bN
bB:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aR+8))))
	dK = base.B2i32(bO&128 == 0)
	if bO&128 == 0 {
		aJ = aR
		bE = aQ
		bF = Z
		bG = dK
		goto bc
	}
	bP = aQ
	goto bu
bA:
	dJ = *(*int32)(unsafe.Add(a, uint32(bN)))
	aR = dJ
	goto bB
bv:
	y = ab
	goto c
F:
	if ad != 0 {
		bY = d
		a0 = ad
		a1 = q
		a2 = o
		goto af
	}
	ae = c + 60
	z = c + 56
	goto G
H:
	m.StepsLeft = b - 1
	dY = Fn6597(m, d, ae, z)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		g = d
		h = e
		i = ae
		j = z
		k = o
		l = 5
		goto a
	}
	af = dY
	goto I
J:
	d1 = base.B2i32(af == 0)
	if af == 0 {
		bZ = d
		a3 = d1
		a4 = z
		a5 = o
		goto al
	}
	ag = c + 52
	ah = c + 48
	goto K
L:
	m.StepsLeft = b - 1
	d3 = Fn6597(m, d, ag, ah)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		g = d
		h = e
		i = ag
		j = ah
		k = o
		l = 6
		goto a
	}
	bU = d3
	goto M
N:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = A + 16
	if uint32(ai) < uint32(A) {
		ap = A
		aq = aS
		a6 = ai
		a7 = o
		goto g
	}
	if uint32(aS) < uint32(ai) {
		ap = A
		aq = aS
		a6 = ai
		a7 = o
		goto g
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bV = d6 + A
	eL = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(bV))) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(bV)+8)) = eM
	d7 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d7 + 16
	m.G0 = c - -64
	m.StepsLeft = b
	return
P:
	d9 = *(*int32)(unsafe.Add(a, _consts[64]))
	aj = d9
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5036(m, aj, 25376372, 0)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		g = aj
		h = e
		i = aT
		j = aU
		k = aV
		l = 7
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ee = *(*int32)(unsafe.Add(a, _consts[65]))
	ak = ee
	goto W
X:
	m.StepsLeft = b - 1
	Fn5036(m, ak, 25376668, 0)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		g = ak
		h = e
		i = aW
		j = aX
		k = aY
		l = 8
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	ej = *(*int32)(unsafe.Add(a, _consts[14]))
	am = ej
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5036(m, am, 25358240, c)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		g = am
		h = e
		i = al
		j = B
		k = C
		l = 9
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	eo = *(*int32)(unsafe.Add(a, _consts[64]))
	an = eo
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5036(m, an, 25376372, 0)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		g = an
		h = e
		i = a0
		j = a1
		k = a2
		l = 10
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	et = *(*int32)(unsafe.Add(a, _consts[65]))
	ao = et
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5036(m, ao, 25376668, 0)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		g = ao
		h = e
		i = a3
		j = a4
		k = a5
		l = 11
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aq
	ey = *(*int32)(unsafe.Add(a, _consts[14]))
	a8 = ey
	a9 = c + 16
	goto as
at:
	m.StepsLeft = b - 1
	Fn5036(m, a8, 25358240, a9)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		g = a8
		h = a9
		i = aq
		j = a6
		k = a7
		l = 12
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6724(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, cy, cz, cA, cB, cC, t, cD, cE, cF, cG, cH, cI, c, e, p int32
	var aD, bz, R, cJ, cK, cL, cM, cN, cO, cP, g, cQ, cR, bA, d, cS int32
	var bB, S, cT, cU, cV, cW, cX, T, cY, cZ, c0, c1, aE, bC, bD, bE int32
	var c2, c3, c4, c5, c6, c7, c8, aF, c9, da, aG, aH, db, bF, aI, bG int32
	var bH, bI, dc, bJ, z, aJ, A, U, aK, V, dd, de, bK, df, dg, dh int32
	var bL, bM, aL, W, aM, di, X, aN, aO, dj, bN, dk, dl, bO, dm, bP int32
	var aP, dn, aQ, bQ, do, bR, Y, dp, bS, bT, bU, bV, dq, dr, ds, dt int32
	var du, dv, Z, dw, dx, dy, B, dz, aa, dA, ab, C, dB, dC, bW, dD int32
	var ac, dE, dF, ad, ae, dG, dH, dI, bX, dJ, af, D, bY, E, q, dK int32
	var bZ, dL, dM, dN, dO, dP, aR, dQ, dR, f, b0, dS, dT, dU, dV, dW int32
	var dX, dY, w, dZ, aS, d0, d1, b1, b2, aT, d2, b3, d3, d4, b4, d5 int32
	var d6, x, d7, d8, b5, d9, ea, eb, ec, ed, ee, ef, eg, eh, b6, ei int32
	var ej, b7, ek, F, G, el, em, en, eo, ep, eq, aU, er, es, et, eu int32
	var ev, ag, ew, ex, ey, ez, eA, ah, eB, eC, eD, eE, aV, b8, b9, ca int32
	var eF, eG, eH, eI, eJ, eK, eL, aW, eM, eN, aX, aY, eO, cb, aZ, cc int32
	var cd, ce, eP, cf, H, a0, I, ai, a1, aj, eQ, eR, cg, eS, eT, eU int32
	var ch, ci, a2, ak, a3, eV, al, a4, a5, eW, cj, eX, eY, ck, eZ, cl int32
	var a6, e0, a7, cm, e1, cn, am, e2, co, cp, cq, cr, e3, e4, e5, e6 int32
	var e7, e8, an, e9, fa, fb, J, fc, ao, fd, ap, K, fe, ff, fg, aq int32
	var fh, fi, ar, as, fj, fk, fl, cs, fm, a8, L, at, fn, fo, ct, a9 int32
	var ba, bb, fp, fq, au, fr, fs, ft, cu, bc, bd, be, fu, fv, av, fw int32
	var fx, fy, bf, aw, N, O, fz, fA, ax, fB, fC, fD, cv, bg, bh, bi int32
	var fE, fF, ay, fG, fH, fI, cw, bj, bk, bl, fJ, fK, az, fL, fM, fN int32
	var aA, aB, bm, bn, fO, fP, bo, bp, fQ, fR, fS, h, i, j, k, l int32
	var n, fT, fU, fV, fW, fX, fY, u, fZ, f0, f1 int32
	var f2, r, f3, v, f4, f5, bq, br, f6, bs, bt, cx, f7, P, y, s float64
	var bu, bv, aC, bw, bx, by, o float64
	Q = 0
	cy = m.G1
	if cy == 2 {
		goto l
	}
	c = l0
	e = l1
	p = l2
	aD = Q
	bz = Q
	R = Q
	r = float64(0)
m:
	cJ = m.G1
	if cJ == 2 {
		goto n
	}
	g = Q
o:
	cQ = m.G1
	if cQ == 0 {
		goto p
	}
	d = bz
q:
	cS = m.G1
	bB = 0
	if base.B2i32(cS == bB)|base.B2i32(g == bB) != 0 {
		goto r
	}
	aa = aD
s:
	dA = m.G1
	if dA == 0 {
		goto t
	}
	ab = aa
	C = R
u:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	ac = ab
w:
	dE = m.G1
	if dE == 0 {
		goto x
	}
	ad = ac
	ae = C
y:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	bX = ad
A:
	dJ = m.G1
	if dJ == 0 {
		goto B
	}
	E = bX
	q = ae
C:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	s = r
E:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
	ao = p
G:
	fd = m.G1
	if fd == 0 {
		goto H
	}
	ap = ao
	K = E
I:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(g == 5) != 0 {
		goto J
	}
	aq = ap
K:
	fh = m.G1
	if fh == 0 {
		goto L
	}
	ar = aq
	as = K
M:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(g == 6) != 0 {
		goto N
	}
	cs = c
O:
	fm = m.G1
	if fm == 0 {
		goto P
	}
	ct = cs
	a9 = ar
	ba = as
	bb = q
	bu = s
Q:
	fp = m.G1
	if fp == 0 {
		goto R
	}
	au = ct
S:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(g == 7) != 0 {
		goto T
	}
U:
	ft = m.G1
	if ft == 0 {
		goto V
	}
	cu = au
	bc = a9
	bd = ba
	be = bb
	bv = bu
W:
	fu = m.G1
	if fu == 0 {
		goto X
	}
	av = cu
Y:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(g == 8) != 0 {
		goto Z
	}
aa:
	fy = m.G1
	if fy == 0 {
		goto ab
	}
	bf = av
	aw = bc
	N = bd
	O = be
	aC = bv
h:
	fz = m.G1
	if fz == 0 {
		goto ac
	}
	ax = bf
ad:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(g == 9) != 0 {
		goto ae
	}
af:
	fD = m.G1
	if fD == 0 {
		goto ag
	}
	cv = ax
	bg = aw
	bh = N
	bi = O
	bw = aC
ah:
	fE = m.G1
	if fE == 0 {
		goto ai
	}
	ay = cv
aj:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(g == 10) != 0 {
		goto ak
	}
al:
	fI = m.G1
	if fI == 0 {
		goto am
	}
	cw = ay
	bj = bg
	bk = bh
	bl = bi
	bx = bw
an:
	fJ = m.G1
	if fJ == 0 {
		goto ao
	}
	az = cw
ap:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(g == 11) != 0 {
		goto aq
	}
ar:
	fN = m.G1
	if fN == 0 {
		goto as
	}
	aA = az
	aB = bj
	bm = bk
	bn = bl
	by = bx
i:
	fO = m.G1
	if fO == 0 {
		goto at
	}
	bo = aA
	bp = e
au:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(g == 12) != 0 {
		goto av
	}
aw:
	fS = m.G1
	if fS == 0 {
		goto ax
	}
	m.StepsLeft = b
	return
l:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 32
	cC = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	cE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(t)+20))
	f2 = *(*float64)(unsafe.Add(a, uint32(t)+24))
	cI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = cD
	e = cI
	p = cE
	aD = cF
	bz = cG
	R = cH
	r = f2
	goto m
a:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = n
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = l
	*(*float64)(unsafe.Add(a, uint32(u)+24)) = o
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 32
	m.StepsLeft = b
	return
n:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	g = cP
	goto o
p:
	cR = m.G0
	bA = cR - 48
	m.G0 = bA
	d = bA
	goto q
r:
	S = 0
	cT = m.G1
	if cT == 2 {
		goto ay
	}
	aE = c
	bC = S
	bD = S
	bE = S
az:
	c2 = m.G1
	if c2 == 2 {
		goto aA
	}
	aF = S
aB:
	c9 = m.G1
	if c9 == 0 {
		goto aC
	}
	aG = bC
	aH = bE
aD:
	db = m.G1
	if aH != 0 {
		goto aE
	}
	bF = 1
aF:
	if bF == 0 {
		Y = aG
		goto f
	}
	aI = aE
	bG = aG
	bH = bD
	bI = aH
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = m.G1
	if dc == 0 {
		goto aH
	}
	A = aI
	U = bG
	aK = bH
	V = bI
aI:
	dd = m.G1
	if dd == 0 {
		goto aJ
	}
aK:
	de = m.G1
	bK = 0
	if base.B2i32(de == bK)|base.B2i32(aF == bK) != 0 {
		goto aL
	}
aM:
	dg = m.G1
	if dg == 0 {
		goto aN
	}
aO:
	dh = m.G1
	if dh == 0 {
		goto aP
	}
	aL = U
	W = aK
	aM = V
aQ:
	di = m.G1
	if di == 0 {
		goto aR
	}
	aO = aL
aS:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(aF == 1) != 0 {
		goto aT
	}
aU:
	dl = m.G1
	if dl == 0 {
		goto aV
	}
	bO = aO
aW:
	dm = m.G1
	if dm == 0 {
		goto aX
	}
	bR = bO
aY:
	Y = bR
f:
	dp = m.G1
	if dp == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dz = m.G1
	if dz == 1 {
		h = c
		i = e
		j = p
		k = aD
		l = R
		o = r
		n = 0
		goto a
	}
	aa = B
	goto s
ay:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 16
	cX = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(T)))
	cZ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	aE = cY
	bC = cZ
	bD = c1
	bE = c0
	goto az
j:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = bV
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = A
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bT
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 16
	B = 0
	goto c
aA:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	aF = c8
	goto aB
aC:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(aE+8))))
	aG = 1
	aH = da & 128
	goto aD
aE:
	bF = db
	goto aF
aH:
	bJ = 0
	z = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	if z == 2 {
		Y = bJ
		goto f
	}
	if z == 0 {
		goto a0
	}
	if z&3 != 0 {
		goto a1
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if aJ&2048 != 0 {
		goto a2
	}
	A = z
	U = bJ
	aK = aJ
	V = aJ&31 - 5
	goto aI
a0:
	B = 1
	goto c
a1:
	B = 1
	goto c
a2:
	B = 1
	goto c
aJ:
	switch V {
	case 0:
		Y = U
		goto f
	default:
	case 7:
		goto aO
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5077(m, A, 25218793)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		bS = U
		bT = aK
		bU = V
		bV = 0
		goto j
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	bL = *(*int32)(unsafe.Add(a, uint32(A+16)))
	bM = bL & -2
	aL = bM
	W = bL
	aM = bM
	goto aQ
aR:
	X = aL
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 27750592 {
		bO = X
		goto aW
	}
	aN = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if aN != 0 {
		X = aN
		goto a3
	}
	aO = aN
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5076(m, aM, 27750592)
	a = m.M
	b = m.StepsLeft
	bN = 1
	dk = m.G1
	if dk == bN {
		bS = aO
		bT = W
		bU = aM
		bV = bN
		goto j
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	bP = A + 20
	aP = 1
	if W&aP == 0 {
		goto a4
	}
	aQ = bP
a5:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+8))))
	do = base.B2i32(bQ&128 == 0)
	if bQ&128 == 0 {
		aI = aQ
		bG = aP
		bH = W
		bI = do
		goto aG
	}
	bR = aP
	goto aY
a4:
	dn = *(*int32)(unsafe.Add(a, uint32(bP)))
	aQ = dn
	goto a5
aZ:
	B = Y
	goto c
t:
	if aa != 0 {
		ct = c
		a9 = p
		ba = aa
		bb = R
		bu = r
		goto Q
	}
	ab = d + 44
	C = d + 40
	goto u
v:
	m.StepsLeft = b - 1
	dC = Fn6597(m, c, ab, C)
	a = m.M
	b = m.StepsLeft
	bW = 1
	dD = m.G1
	if dD == bW {
		h = c
		i = e
		j = p
		k = ab
		l = C
		o = r
		n = bW
		goto a
	}
	ac = dC
	goto w
x:
	dF = base.B2i32(ac == 0)
	if ac == 0 {
		cu = c
		bc = p
		bd = dF
		be = C
		bv = r
		goto W
	}
	ad = d + 36
	ae = d + 32
	goto y
z:
	m.StepsLeft = b - 1
	dH = Fn6597(m, c, ad, ae)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		h = c
		i = e
		j = p
		k = ad
		l = ae
		o = r
		n = 2
		goto a
	}
	bX = dH
	goto A
B:
	af = *(*int32)(unsafe.Add(a, uint32(d)+32))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	bY = D + 4
	if uint32(bY) < uint32(D) {
		bf = c
		aw = p
		N = D
		O = af
		aC = r
		goto h
	}
	if uint32(af) < uint32(bY) {
		bf = c
		aw = p
		N = D
		O = af
		aC = r
		goto h
	}
	E = D
	q = af
	goto C
D:
	bZ = 0
	dL = m.G1
	if dL == 2 {
		goto a6
	}
	f = p
	b0 = bZ
	v = float64(0)
a7:
	dS = m.G1
	if dS == 2 {
		goto a8
	}
	w = bZ
a9:
	dZ = m.G1
	if dZ != 0 {
		goto ba
	}
	aS = base.B2i32(f == 0)
bb:
	d0 = m.G1
	if d0 == 0 {
		goto bc
	}
	aT = aS
bd:
	d2 = m.G1
	b3 = 0
	if base.B2i32(d2 == b3)|base.B2i32(w == b3) != 0 {
		goto be
	}
bf:
	d4 = m.G1
	if d4 == 0 {
		goto bg
	}
	b4 = aT
bh:
	d5 = m.G1
	if d5 == 0 {
		goto bi
	}
	x = b4
bj:
	d7 = m.G1
	if d7 == 0 {
		goto bk
	}
bl:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(w == 1) != 0 {
		goto bm
	}
	bq = v
bn:
	ea = m.G1
	if ea == 0 {
		goto bo
	}
	br = bq
bp:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(w == 2) != 0 {
		goto bq
	}
	bs = br
br:
	ed = m.G1
	if ed == 0 {
		goto bs
	}
	bt = bs
bt:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(w == 3) != 0 {
		goto bu
	}
bv:
	eg = m.G1
	if eg == 0 {
		goto bw
	}
	cx = bt
bx:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(w == 4) != 0 {
		goto by
	}
	b7 = f
bz:
	ek = m.G1
	if ek == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	eu = m.G1
	if eu == 1 {
		h = c
		i = e
		j = p
		k = E
		l = q
		o = r
		n = 3
		goto a
	}
	s = y
	goto E
a6:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 16
	dP = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(aR)))
	f3 = *(*float64)(unsafe.Add(a, uint32(aR)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	f = dQ
	b0 = dR
	v = f3
	goto a7
d:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = G
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = f
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = F
	*(*float64)(unsafe.Add(a, uint32(aU)+8)) = P
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 16
	y = float64(0)
	goto b
a8:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	w = dY
	goto a9
ba:
	aS = b0
	goto bb
bc:
	if aS == 0 {
		goto bB
	}
bC:
	b1 = 0
	b2 = base.B2i32(f&1 == b1)
	if b2 == b1 {
		goto bD
	}
	aT = b2
	goto bd
bB:
	d1 = base.B2i32(f&3 == 0)
	if f&3 == 0 {
		b4 = d1
		goto bh
	}
	goto bC
bD:
	y = base.F64_convert_i32_s(f >> 1)
	goto b
be:
	m.StepsLeft = b - 1
	Fn5098(m, f, 25187701)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		F = aT
		P = v
		G = 0
		goto d
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	d6 = *(*int32)(unsafe.Add(a, uint32(f)))
	x = d6&31 - 4
	goto bj
bk:
	switch x {
	case 0:
		goto bE
	case 1:
		bt = v
		goto bt
	default:
		cx = v
		goto bx
	case 6:
	case 11:
		br = v
		goto bp
	}
	goto bl
bE:
	f4 = *(*float64)(unsafe.Add(a, uint32(f+12)))
	y = f4
	goto b
bm:
	m.StepsLeft = b - 1
	f5 = Fn4233(m, f)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	d9 = m.G1
	if d9 == b5 {
		F = x
		P = v
		G = b5
		goto d
	}
	bq = f5
	goto bn
bo:
	y = bq
	goto b
bq:
	m.StepsLeft = b - 1
	f6 = Fn7645(m, f)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		F = x
		P = br
		G = 2
		goto d
	}
	bs = f6
	goto br
bs:
	y = bs
	goto b
bu:
	m.StepsLeft = b - 1
	Fn5098(m, f, 25187701)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		F = x
		P = bt
		G = 3
		goto d
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	b6 = 4
	m.StepsLeft = b - 1
	ei = Fn7622(m, f, b6, 25187701, 3505)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		F = x
		P = cx
		G = b6
		goto d
	}
	b7 = ei
	goto bz
bA:
	f7 = *(*float64)(unsafe.Add(a, uint32(b7+12)))
	y = f7
	goto b
F:
	ag = 0
	ew = m.G1
	if ew == 2 {
		goto bF
	}
	aV = c
	b8 = ag
	b9 = ag
	ca = ag
bG:
	eF = m.G1
	if eF == 2 {
		goto bH
	}
	aW = ag
bI:
	eM = m.G1
	if eM == 0 {
		goto bJ
	}
	aX = b8
	aY = ca
bK:
	eO = m.G1
	if aY != 0 {
		goto bL
	}
	cb = 1
bM:
	if cb == 0 {
		am = aX
		goto g
	}
	aZ = aV
	cc = aX
	cd = b9
	ce = aY
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = m.G1
	if eP == 0 {
		goto bO
	}
	I = aZ
	ai = cc
	a1 = cd
	aj = ce
bP:
	eQ = m.G1
	if eQ == 0 {
		goto bQ
	}
bR:
	eR = m.G1
	cg = 0
	if base.B2i32(eR == cg)|base.B2i32(aW == cg) != 0 {
		goto bS
	}
bT:
	eT = m.G1
	if eT == 0 {
		goto bU
	}
bV:
	eU = m.G1
	if eU == 0 {
		goto bW
	}
	a2 = ai
	ak = a1
	a3 = aj
bX:
	eV = m.G1
	if eV == 0 {
		goto bY
	}
	a5 = a2
bZ:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(aW == 1) != 0 {
		goto b0
	}
b1:
	eY = m.G1
	if eY == 0 {
		goto b2
	}
	ck = a5
b3:
	eZ = m.G1
	if eZ == 0 {
		goto b4
	}
	cn = ck
b5:
	am = cn
g:
	e2 = m.G1
	if e2 == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fc = m.G1
	if fc == 1 {
		h = c
		i = e
		j = p
		k = E
		l = q
		o = s
		n = 4
		goto a
	}
	ao = J
	goto G
bF:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 16
	eA = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(ah)))
	eC = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aV = eB
	b8 = eC
	b9 = eE
	ca = eD
	goto bG
k:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = cr
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(an))) = I
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = cp
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 16
	J = 0
	goto e
bH:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	aW = eL
	goto bI
bJ:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(aV+8))))
	aX = 1
	aY = eN & 128
	goto bK
bL:
	cb = eO
	goto bM
bO:
	cf = 0
	H = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	if H == 2 {
		am = cf
		goto g
	}
	if H == 0 {
		goto b7
	}
	if H&3 != 0 {
		goto b8
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a0&2048 != 0 {
		goto b9
	}
	I = H
	ai = cf
	a1 = a0
	aj = a0&31 - 5
	goto bP
b7:
	J = 1
	goto e
b8:
	J = 1
	goto e
b9:
	J = 1
	goto e
bQ:
	switch aj {
	case 0:
		am = ai
		goto g
	default:
	case 7:
		goto bV
	}
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn5077(m, I, 25218793)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		co = ai
		cp = a1
		cq = aj
		cr = 0
		goto k
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	ch = *(*int32)(unsafe.Add(a, uint32(I+16)))
	ci = ch & -2
	a2 = ci
	ak = ch
	a3 = ci
	goto bX
bY:
	al = a2
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 27750592 {
		ck = al
		goto b3
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(al+52)))
	if a4 != 0 {
		al = a4
		goto ca
	}
	a5 = a4
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn5076(m, a3, 27750592)
	a = m.M
	b = m.StepsLeft
	cj = 1
	eX = m.G1
	if eX == cj {
		co = a5
		cp = ak
		cq = a3
		cr = cj
		goto k
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	cl = I + 20
	a6 = 1
	if ak&a6 == 0 {
		goto cb
	}
	a7 = cl
cc:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(a7+8))))
	e1 = base.B2i32(cm&128 == 0)
	if cm&128 == 0 {
		aZ = a7
		cc = a6
		cd = ak
		ce = e1
		goto bN
	}
	cn = a6
	goto b5
cb:
	e0 = *(*int32)(unsafe.Add(a, uint32(cl)))
	a7 = e0
	goto cc
b6:
	J = am
	goto e
H:
	if ao != 0 {
		cv = c
		bg = ao
		bh = E
		bi = q
		bw = s
		goto ah
	}
	ap = d + 44
	K = d + 40
	goto I
J:
	m.StepsLeft = b - 1
	ff = Fn6597(m, c, ap, K)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		h = c
		i = e
		j = ap
		k = K
		l = q
		o = s
		n = 5
		goto a
	}
	aq = ff
	goto K
L:
	fi = base.B2i32(aq == 0)
	if aq == 0 {
		cw = c
		bj = fi
		bk = K
		bl = q
		bx = s
		goto an
	}
	ar = d + 36
	as = d + 32
	goto M
N:
	m.StepsLeft = b - 1
	fk = Fn6597(m, c, ar, as)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		h = c
		i = e
		j = ar
		k = as
		l = q
		o = s
		n = 6
		goto a
	}
	cs = fk
	goto O
P:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	at = L + 4
	if uint32(at) < uint32(L) {
		aA = L
		aB = a8
		bm = at
		bn = q
		by = s
		goto i
	}
	if uint32(a8) < uint32(at) {
		aA = L
		aB = a8
		bm = at
		bn = q
		by = s
		goto i
	}
	fn = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*float32)(unsafe.Add(a, uint32(fn+L))) = base.F32_demote_f64(s)
	fo = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = fo + 4
	m.G0 = d + 48
	m.StepsLeft = b
	return
R:
	fq = *(*int32)(unsafe.Add(a, _consts[64]))
	au = fq
	goto S
T:
	m.StepsLeft = b - 1
	Fn5036(m, au, 25376372, 0)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		h = au
		i = e
		j = a9
		k = ba
		l = bb
		o = bu
		n = 7
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	fv = *(*int32)(unsafe.Add(a, _consts[65]))
	av = fv
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5036(m, av, 25376668, 0)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		h = av
		i = e
		j = bc
		k = bd
		l = be
		o = bv
		n = 8
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	fA = *(*int32)(unsafe.Add(a, _consts[14]))
	ax = fA
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5036(m, ax, 25358240, d)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		h = ax
		i = e
		j = aw
		k = N
		l = O
		o = aC
		n = 9
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	fF = *(*int32)(unsafe.Add(a, _consts[64]))
	ay = fF
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5036(m, ay, 25376372, 0)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		h = ay
		i = e
		j = bg
		k = bh
		l = bi
		o = bw
		n = 10
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	fK = *(*int32)(unsafe.Add(a, _consts[65]))
	az = fK
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5036(m, az, 25376668, 0)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		h = az
		i = e
		j = bj
		k = bk
		l = bl
		o = bx
		n = 11
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aB
	fP = *(*int32)(unsafe.Add(a, _consts[14]))
	bo = fP
	bp = d + 16
	goto au
av:
	m.StepsLeft = b - 1
	Fn5036(m, bo, 25358240, bp)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		h = bo
		i = bp
		j = aB
		k = bm
		l = bn
		o = by
		n = 12
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6726(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, cy, cz, cA, cB, cC, t, cD, cE, cF, cG, cH, cI, c, e, p int32
	var aD, bz, R, cJ, cK, cL, cM, cN, cO, cP, g, cQ, cR, bA, d, cS int32
	var bB, S, cT, cU, cV, cW, cX, T, cY, cZ, c0, c1, aE, bC, bD, bE int32
	var c2, c3, c4, c5, c6, c7, c8, aF, c9, da, aG, aH, db, bF, aI, bG int32
	var bH, bI, dc, bJ, z, aJ, A, U, aK, V, dd, de, bK, df, dg, dh int32
	var bL, bM, aL, W, aM, di, X, aN, aO, dj, bN, dk, dl, bO, dm, bP int32
	var aP, dn, aQ, bQ, do, bR, Y, dp, bS, bT, bU, bV, dq, dr, ds, dt int32
	var du, dv, Z, dw, dx, dy, B, dz, aa, dA, ab, C, dB, dC, bW, dD int32
	var ac, dE, dF, ad, ae, dG, dH, dI, bX, dJ, af, D, bY, E, q, dK int32
	var bZ, dL, dM, dN, dO, dP, aR, dQ, dR, f, b0, dS, dT, dU, dV, dW int32
	var dX, dY, w, dZ, aS, d0, d1, b1, b2, aT, d2, b3, d3, d4, b4, d5 int32
	var d6, x, d7, d8, b5, d9, ea, eb, ec, ed, ee, ef, eg, eh, b6, ei int32
	var ej, b7, ek, F, G, el, em, en, eo, ep, eq, aU, er, es, et, eu int32
	var ev, ag, ew, ex, ey, ez, eA, ah, eB, eC, eD, eE, aV, b8, b9, ca int32
	var eF, eG, eH, eI, eJ, eK, eL, aW, eM, eN, aX, aY, eO, cb, aZ, cc int32
	var cd, ce, eP, cf, H, a0, I, ai, a1, aj, eQ, eR, cg, eS, eT, eU int32
	var ch, ci, a2, ak, a3, eV, al, a4, a5, eW, cj, eX, eY, ck, eZ, cl int32
	var a6, e0, a7, cm, e1, cn, am, e2, co, cp, cq, cr, e3, e4, e5, e6 int32
	var e7, e8, an, e9, fa, fb, J, fc, ao, fd, ap, K, fe, ff, fg, aq int32
	var fh, fi, ar, as, fj, fk, fl, cs, fm, a8, L, at, fn, fo, ct, a9 int32
	var ba, bb, fp, fq, au, fr, fs, ft, cu, bc, bd, be, fu, fv, av, fw int32
	var fx, fy, bf, aw, N, O, fz, fA, ax, fB, fC, fD, cv, bg, bh, bi int32
	var fE, fF, ay, fG, fH, fI, cw, bj, bk, bl, fJ, fK, az, fL, fM, fN int32
	var aA, aB, bm, bn, fO, fP, bo, bp, fQ, fR, fS, h, i, j, k, l int32
	var n, fT, fU, fV, fW, fX, fY, u, fZ, f0, f1 int32
	var f2, r, f3, v, f4, f5, bq, br, f6, bs, bt, cx, f7, P, y, s float64
	var bu, bv, aC, bw, bx, by, o float64
	Q = 0
	cy = m.G1
	if cy == 2 {
		goto l
	}
	c = l0
	e = l1
	p = l2
	aD = Q
	bz = Q
	R = Q
	r = float64(0)
m:
	cJ = m.G1
	if cJ == 2 {
		goto n
	}
	g = Q
o:
	cQ = m.G1
	if cQ == 0 {
		goto p
	}
	d = bz
q:
	cS = m.G1
	bB = 0
	if base.B2i32(cS == bB)|base.B2i32(g == bB) != 0 {
		goto r
	}
	aa = aD
s:
	dA = m.G1
	if dA == 0 {
		goto t
	}
	ab = aa
	C = R
u:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	ac = ab
w:
	dE = m.G1
	if dE == 0 {
		goto x
	}
	ad = ac
	ae = C
y:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	bX = ad
A:
	dJ = m.G1
	if dJ == 0 {
		goto B
	}
	E = bX
	q = ae
C:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	s = r
E:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
	ao = p
G:
	fd = m.G1
	if fd == 0 {
		goto H
	}
	ap = ao
	K = E
I:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(g == 5) != 0 {
		goto J
	}
	aq = ap
K:
	fh = m.G1
	if fh == 0 {
		goto L
	}
	ar = aq
	as = K
M:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(g == 6) != 0 {
		goto N
	}
	cs = c
O:
	fm = m.G1
	if fm == 0 {
		goto P
	}
	ct = cs
	a9 = ar
	ba = as
	bb = q
	bu = s
Q:
	fp = m.G1
	if fp == 0 {
		goto R
	}
	au = ct
S:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(g == 7) != 0 {
		goto T
	}
U:
	ft = m.G1
	if ft == 0 {
		goto V
	}
	cu = au
	bc = a9
	bd = ba
	be = bb
	bv = bu
W:
	fu = m.G1
	if fu == 0 {
		goto X
	}
	av = cu
Y:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(g == 8) != 0 {
		goto Z
	}
aa:
	fy = m.G1
	if fy == 0 {
		goto ab
	}
	bf = av
	aw = bc
	N = bd
	O = be
	aC = bv
h:
	fz = m.G1
	if fz == 0 {
		goto ac
	}
	ax = bf
ad:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(g == 9) != 0 {
		goto ae
	}
af:
	fD = m.G1
	if fD == 0 {
		goto ag
	}
	cv = ax
	bg = aw
	bh = N
	bi = O
	bw = aC
ah:
	fE = m.G1
	if fE == 0 {
		goto ai
	}
	ay = cv
aj:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(g == 10) != 0 {
		goto ak
	}
al:
	fI = m.G1
	if fI == 0 {
		goto am
	}
	cw = ay
	bj = bg
	bk = bh
	bl = bi
	bx = bw
an:
	fJ = m.G1
	if fJ == 0 {
		goto ao
	}
	az = cw
ap:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(g == 11) != 0 {
		goto aq
	}
ar:
	fN = m.G1
	if fN == 0 {
		goto as
	}
	aA = az
	aB = bj
	bm = bk
	bn = bl
	by = bx
i:
	fO = m.G1
	if fO == 0 {
		goto at
	}
	bo = aA
	bp = e
au:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(g == 12) != 0 {
		goto av
	}
aw:
	fS = m.G1
	if fS == 0 {
		goto ax
	}
	m.StepsLeft = b
	return
l:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 32
	cC = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	cE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(t)+20))
	f2 = *(*float64)(unsafe.Add(a, uint32(t)+24))
	cI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = cD
	e = cI
	p = cE
	aD = cF
	bz = cG
	R = cH
	r = f2
	goto m
a:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = n
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = l
	*(*float64)(unsafe.Add(a, uint32(u)+24)) = o
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 32
	m.StepsLeft = b
	return
n:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	g = cP
	goto o
p:
	cR = m.G0
	bA = cR - 48
	m.G0 = bA
	d = bA
	goto q
r:
	S = 0
	cT = m.G1
	if cT == 2 {
		goto ay
	}
	aE = c
	bC = S
	bD = S
	bE = S
az:
	c2 = m.G1
	if c2 == 2 {
		goto aA
	}
	aF = S
aB:
	c9 = m.G1
	if c9 == 0 {
		goto aC
	}
	aG = bC
	aH = bE
aD:
	db = m.G1
	if aH != 0 {
		goto aE
	}
	bF = 1
aF:
	if bF == 0 {
		Y = aG
		goto f
	}
	aI = aE
	bG = aG
	bH = bD
	bI = aH
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = m.G1
	if dc == 0 {
		goto aH
	}
	A = aI
	U = bG
	aK = bH
	V = bI
aI:
	dd = m.G1
	if dd == 0 {
		goto aJ
	}
aK:
	de = m.G1
	bK = 0
	if base.B2i32(de == bK)|base.B2i32(aF == bK) != 0 {
		goto aL
	}
aM:
	dg = m.G1
	if dg == 0 {
		goto aN
	}
aO:
	dh = m.G1
	if dh == 0 {
		goto aP
	}
	aL = U
	W = aK
	aM = V
aQ:
	di = m.G1
	if di == 0 {
		goto aR
	}
	aO = aL
aS:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(aF == 1) != 0 {
		goto aT
	}
aU:
	dl = m.G1
	if dl == 0 {
		goto aV
	}
	bO = aO
aW:
	dm = m.G1
	if dm == 0 {
		goto aX
	}
	bR = bO
aY:
	Y = bR
f:
	dp = m.G1
	if dp == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dz = m.G1
	if dz == 1 {
		h = c
		i = e
		j = p
		k = aD
		l = R
		o = r
		n = 0
		goto a
	}
	aa = B
	goto s
ay:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 16
	cX = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(T)))
	cZ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	aE = cY
	bC = cZ
	bD = c1
	bE = c0
	goto az
j:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = bV
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = A
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bT
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 16
	B = 0
	goto c
aA:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	aF = c8
	goto aB
aC:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(aE+8))))
	aG = 1
	aH = da & 128
	goto aD
aE:
	bF = db
	goto aF
aH:
	bJ = 0
	z = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	if z == 2 {
		Y = bJ
		goto f
	}
	if z == 0 {
		goto a0
	}
	if z&3 != 0 {
		goto a1
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if aJ&2048 != 0 {
		goto a2
	}
	A = z
	U = bJ
	aK = aJ
	V = aJ&31 - 5
	goto aI
a0:
	B = 1
	goto c
a1:
	B = 1
	goto c
a2:
	B = 1
	goto c
aJ:
	switch V {
	case 0:
		Y = U
		goto f
	default:
	case 7:
		goto aO
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5077(m, A, 25218793)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		bS = U
		bT = aK
		bU = V
		bV = 0
		goto j
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	bL = *(*int32)(unsafe.Add(a, uint32(A+16)))
	bM = bL & -2
	aL = bM
	W = bL
	aM = bM
	goto aQ
aR:
	X = aL
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 27750592 {
		bO = X
		goto aW
	}
	aN = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if aN != 0 {
		X = aN
		goto a3
	}
	aO = aN
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5076(m, aM, 27750592)
	a = m.M
	b = m.StepsLeft
	bN = 1
	dk = m.G1
	if dk == bN {
		bS = aO
		bT = W
		bU = aM
		bV = bN
		goto j
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	bP = A + 20
	aP = 1
	if W&aP == 0 {
		goto a4
	}
	aQ = bP
a5:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+8))))
	do = base.B2i32(bQ&128 == 0)
	if bQ&128 == 0 {
		aI = aQ
		bG = aP
		bH = W
		bI = do
		goto aG
	}
	bR = aP
	goto aY
a4:
	dn = *(*int32)(unsafe.Add(a, uint32(bP)))
	aQ = dn
	goto a5
aZ:
	B = Y
	goto c
t:
	if aa != 0 {
		ct = c
		a9 = p
		ba = aa
		bb = R
		bu = r
		goto Q
	}
	ab = d + 44
	C = d + 40
	goto u
v:
	m.StepsLeft = b - 1
	dC = Fn6597(m, c, ab, C)
	a = m.M
	b = m.StepsLeft
	bW = 1
	dD = m.G1
	if dD == bW {
		h = c
		i = e
		j = p
		k = ab
		l = C
		o = r
		n = bW
		goto a
	}
	ac = dC
	goto w
x:
	dF = base.B2i32(ac == 0)
	if ac == 0 {
		cu = c
		bc = p
		bd = dF
		be = C
		bv = r
		goto W
	}
	ad = d + 36
	ae = d + 32
	goto y
z:
	m.StepsLeft = b - 1
	dH = Fn6597(m, c, ad, ae)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		h = c
		i = e
		j = p
		k = ad
		l = ae
		o = r
		n = 2
		goto a
	}
	bX = dH
	goto A
B:
	af = *(*int32)(unsafe.Add(a, uint32(d)+32))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	bY = D + 8
	if uint32(bY) < uint32(D) {
		bf = c
		aw = p
		N = D
		O = af
		aC = r
		goto h
	}
	if uint32(af) < uint32(bY) {
		bf = c
		aw = p
		N = D
		O = af
		aC = r
		goto h
	}
	E = D
	q = af
	goto C
D:
	bZ = 0
	dL = m.G1
	if dL == 2 {
		goto a6
	}
	f = p
	b0 = bZ
	v = float64(0)
a7:
	dS = m.G1
	if dS == 2 {
		goto a8
	}
	w = bZ
a9:
	dZ = m.G1
	if dZ != 0 {
		goto ba
	}
	aS = base.B2i32(f == 0)
bb:
	d0 = m.G1
	if d0 == 0 {
		goto bc
	}
	aT = aS
bd:
	d2 = m.G1
	b3 = 0
	if base.B2i32(d2 == b3)|base.B2i32(w == b3) != 0 {
		goto be
	}
bf:
	d4 = m.G1
	if d4 == 0 {
		goto bg
	}
	b4 = aT
bh:
	d5 = m.G1
	if d5 == 0 {
		goto bi
	}
	x = b4
bj:
	d7 = m.G1
	if d7 == 0 {
		goto bk
	}
bl:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(w == 1) != 0 {
		goto bm
	}
	bq = v
bn:
	ea = m.G1
	if ea == 0 {
		goto bo
	}
	br = bq
bp:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(w == 2) != 0 {
		goto bq
	}
	bs = br
br:
	ed = m.G1
	if ed == 0 {
		goto bs
	}
	bt = bs
bt:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(w == 3) != 0 {
		goto bu
	}
bv:
	eg = m.G1
	if eg == 0 {
		goto bw
	}
	cx = bt
bx:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(w == 4) != 0 {
		goto by
	}
	b7 = f
bz:
	ek = m.G1
	if ek == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	eu = m.G1
	if eu == 1 {
		h = c
		i = e
		j = p
		k = E
		l = q
		o = r
		n = 3
		goto a
	}
	s = y
	goto E
a6:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 16
	dP = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(aR)))
	f3 = *(*float64)(unsafe.Add(a, uint32(aR)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	f = dQ
	b0 = dR
	v = f3
	goto a7
d:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = G
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = f
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = F
	*(*float64)(unsafe.Add(a, uint32(aU)+8)) = P
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 16
	y = float64(0)
	goto b
a8:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	w = dY
	goto a9
ba:
	aS = b0
	goto bb
bc:
	if aS == 0 {
		goto bB
	}
bC:
	b1 = 0
	b2 = base.B2i32(f&1 == b1)
	if b2 == b1 {
		goto bD
	}
	aT = b2
	goto bd
bB:
	d1 = base.B2i32(f&3 == 0)
	if f&3 == 0 {
		b4 = d1
		goto bh
	}
	goto bC
bD:
	y = base.F64_convert_i32_s(f >> 1)
	goto b
be:
	m.StepsLeft = b - 1
	Fn5098(m, f, 25187701)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		F = aT
		P = v
		G = 0
		goto d
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	d6 = *(*int32)(unsafe.Add(a, uint32(f)))
	x = d6&31 - 4
	goto bj
bk:
	switch x {
	case 0:
		goto bE
	case 1:
		bt = v
		goto bt
	default:
		cx = v
		goto bx
	case 6:
	case 11:
		br = v
		goto bp
	}
	goto bl
bE:
	f4 = *(*float64)(unsafe.Add(a, uint32(f+12)))
	y = f4
	goto b
bm:
	m.StepsLeft = b - 1
	f5 = Fn4233(m, f)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	d9 = m.G1
	if d9 == b5 {
		F = x
		P = v
		G = b5
		goto d
	}
	bq = f5
	goto bn
bo:
	y = bq
	goto b
bq:
	m.StepsLeft = b - 1
	f6 = Fn7645(m, f)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		F = x
		P = br
		G = 2
		goto d
	}
	bs = f6
	goto br
bs:
	y = bs
	goto b
bu:
	m.StepsLeft = b - 1
	Fn5098(m, f, 25187701)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		F = x
		P = bt
		G = 3
		goto d
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	b6 = 4
	m.StepsLeft = b - 1
	ei = Fn7622(m, f, b6, 25187701, 3505)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		F = x
		P = cx
		G = b6
		goto d
	}
	b7 = ei
	goto bz
bA:
	f7 = *(*float64)(unsafe.Add(a, uint32(b7+12)))
	y = f7
	goto b
F:
	ag = 0
	ew = m.G1
	if ew == 2 {
		goto bF
	}
	aV = c
	b8 = ag
	b9 = ag
	ca = ag
bG:
	eF = m.G1
	if eF == 2 {
		goto bH
	}
	aW = ag
bI:
	eM = m.G1
	if eM == 0 {
		goto bJ
	}
	aX = b8
	aY = ca
bK:
	eO = m.G1
	if aY != 0 {
		goto bL
	}
	cb = 1
bM:
	if cb == 0 {
		am = aX
		goto g
	}
	aZ = aV
	cc = aX
	cd = b9
	ce = aY
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = m.G1
	if eP == 0 {
		goto bO
	}
	I = aZ
	ai = cc
	a1 = cd
	aj = ce
bP:
	eQ = m.G1
	if eQ == 0 {
		goto bQ
	}
bR:
	eR = m.G1
	cg = 0
	if base.B2i32(eR == cg)|base.B2i32(aW == cg) != 0 {
		goto bS
	}
bT:
	eT = m.G1
	if eT == 0 {
		goto bU
	}
bV:
	eU = m.G1
	if eU == 0 {
		goto bW
	}
	a2 = ai
	ak = a1
	a3 = aj
bX:
	eV = m.G1
	if eV == 0 {
		goto bY
	}
	a5 = a2
bZ:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(aW == 1) != 0 {
		goto b0
	}
b1:
	eY = m.G1
	if eY == 0 {
		goto b2
	}
	ck = a5
b3:
	eZ = m.G1
	if eZ == 0 {
		goto b4
	}
	cn = ck
b5:
	am = cn
g:
	e2 = m.G1
	if e2 == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fc = m.G1
	if fc == 1 {
		h = c
		i = e
		j = p
		k = E
		l = q
		o = s
		n = 4
		goto a
	}
	ao = J
	goto G
bF:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 16
	eA = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(ah)))
	eC = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aV = eB
	b8 = eC
	b9 = eE
	ca = eD
	goto bG
k:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = cr
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(an))) = I
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = cp
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 16
	J = 0
	goto e
bH:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	aW = eL
	goto bI
bJ:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(aV+8))))
	aX = 1
	aY = eN & 128
	goto bK
bL:
	cb = eO
	goto bM
bO:
	cf = 0
	H = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	if H == 2 {
		am = cf
		goto g
	}
	if H == 0 {
		goto b7
	}
	if H&3 != 0 {
		goto b8
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a0&2048 != 0 {
		goto b9
	}
	I = H
	ai = cf
	a1 = a0
	aj = a0&31 - 5
	goto bP
b7:
	J = 1
	goto e
b8:
	J = 1
	goto e
b9:
	J = 1
	goto e
bQ:
	switch aj {
	case 0:
		am = ai
		goto g
	default:
	case 7:
		goto bV
	}
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn5077(m, I, 25218793)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		co = ai
		cp = a1
		cq = aj
		cr = 0
		goto k
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	ch = *(*int32)(unsafe.Add(a, uint32(I+16)))
	ci = ch & -2
	a2 = ci
	ak = ch
	a3 = ci
	goto bX
bY:
	al = a2
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 27750592 {
		ck = al
		goto b3
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(al+52)))
	if a4 != 0 {
		al = a4
		goto ca
	}
	a5 = a4
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn5076(m, a3, 27750592)
	a = m.M
	b = m.StepsLeft
	cj = 1
	eX = m.G1
	if eX == cj {
		co = a5
		cp = ak
		cq = a3
		cr = cj
		goto k
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	cl = I + 20
	a6 = 1
	if ak&a6 == 0 {
		goto cb
	}
	a7 = cl
cc:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(a7+8))))
	e1 = base.B2i32(cm&128 == 0)
	if cm&128 == 0 {
		aZ = a7
		cc = a6
		cd = ak
		ce = e1
		goto bN
	}
	cn = a6
	goto b5
cb:
	e0 = *(*int32)(unsafe.Add(a, uint32(cl)))
	a7 = e0
	goto cc
b6:
	J = am
	goto e
H:
	if ao != 0 {
		cv = c
		bg = ao
		bh = E
		bi = q
		bw = s
		goto ah
	}
	ap = d + 44
	K = d + 40
	goto I
J:
	m.StepsLeft = b - 1
	ff = Fn6597(m, c, ap, K)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		h = c
		i = e
		j = ap
		k = K
		l = q
		o = s
		n = 5
		goto a
	}
	aq = ff
	goto K
L:
	fi = base.B2i32(aq == 0)
	if aq == 0 {
		cw = c
		bj = fi
		bk = K
		bl = q
		bx = s
		goto an
	}
	ar = d + 36
	as = d + 32
	goto M
N:
	m.StepsLeft = b - 1
	fk = Fn6597(m, c, ar, as)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		h = c
		i = e
		j = ar
		k = as
		l = q
		o = s
		n = 6
		goto a
	}
	cs = fk
	goto O
P:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	at = L + 8
	if uint32(at) < uint32(L) {
		aA = L
		aB = a8
		bm = at
		bn = q
		by = s
		goto i
	}
	if uint32(a8) < uint32(at) {
		aA = L
		aB = a8
		bm = at
		bn = q
		by = s
		goto i
	}
	fn = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*float64)(unsafe.Add(a, uint32(fn+L))) = s
	fo = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = fo + 8
	m.G0 = d + 48
	m.StepsLeft = b
	return
R:
	fq = *(*int32)(unsafe.Add(a, _consts[64]))
	au = fq
	goto S
T:
	m.StepsLeft = b - 1
	Fn5036(m, au, 25376372, 0)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		h = au
		i = e
		j = a9
		k = ba
		l = bb
		o = bu
		n = 7
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	fv = *(*int32)(unsafe.Add(a, _consts[65]))
	av = fv
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5036(m, av, 25376668, 0)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		h = av
		i = e
		j = bc
		k = bd
		l = be
		o = bv
		n = 8
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	fA = *(*int32)(unsafe.Add(a, _consts[14]))
	ax = fA
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5036(m, ax, 25358240, d)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		h = ax
		i = e
		j = aw
		k = N
		l = O
		o = aC
		n = 9
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	fF = *(*int32)(unsafe.Add(a, _consts[64]))
	ay = fF
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5036(m, ay, 25376372, 0)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		h = ay
		i = e
		j = bg
		k = bh
		l = bi
		o = bw
		n = 10
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	fK = *(*int32)(unsafe.Add(a, _consts[65]))
	az = fK
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5036(m, az, 25376668, 0)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		h = az
		i = e
		j = bj
		k = bk
		l = bl
		o = bx
		n = 11
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aB
	fP = *(*int32)(unsafe.Add(a, _consts[14]))
	bo = fP
	bp = d + 16
	goto au
av:
	m.StepsLeft = b - 1
	Fn5036(m, bo, 25358240, bp)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		h = bo
		i = bp
		j = aB
		k = bm
		l = bn
		o = by
		n = 12
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, a8, a9, ba, bb, bc, g, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var b, aj, F, ak, al, am, an, ao, ap, bm, bn, bo, bp, bq, br, bs int32
	var i, bt, bu, aq, ar, U, as, bv, at, V, bw, W, au, av, bx, aw int32
	var ax, ay, k, az, w, X, G, x, d, l, aA, by, H, bz, aB, bA int32
	var bB, aC, bC, bD, aD, aE, bE, aF, aG, aH, u, e, aI, bF, I, bG int32
	var aJ, bH, J, Y, bI, Z, bJ, bK, aK, bL, aL, aM, aN, y, j, aa int32
	var bM, aO, bN, bO, K, z, A, L, bP, bQ, bR, ab, bS, N, ac, aP int32
	var aQ, bT, bU, bV, aR, aS, aT, B, O, C, D, ad, bW, bX, E, bY int32
	var aU, bZ, b0, b1, b2, P, b3, b4, aV, aW, ae, af, ag, b5, b6, Q int32
	var R, b7, b8, aX, b9, ca, cb, cc, cd, aY, ce, cf, S, aZ, cg, ch int32
	var ci, cj, ck, cl, cm, a0, cn, co, T, cp, a1, ah, cq, cr, v, cs int32
	var a2, ct, a3, cu, cv, cw, cx, cy, cz, a4, cA, cB, cC, a5, cD, a6 int32
	var a7, ai, cE, cF, cG, cH, n, o, p, q, r, s, t, cI, cJ, cK int32
	var cL, cM, cN, h, cO, cP, cQ int32
	_, _ = bZ, cF
	f = 0
	a8 = m.G1
	if a8 == 2 {
		goto e
	}
	b = l0
	aj = l1
	F = l2
	ak = f
	al = f
	am = f
	an = f
	ao = f
	ap = f
f:
	bm = m.G1
	if bm == 2 {
		goto g
	}
	i = f
h:
	bt = m.G1
	if bt == 0 {
		goto i
	}
	k = aj
	az = f
	w = ak
	X = al
	G = am
	x = an
	d = ao
	l = ap
	aA = f
j:
	by = m.G1
	if by == 0 {
		goto k
	}
	H = X
l:
	bz = m.G1
	aB = 0
	if base.B2i32(bz == aB)|base.B2i32(i == aB) != 0 {
		goto m
	}
	aC = w
n:
	bC = m.G1
	if bC == 0 {
		goto o
	}
	aF = aC
	aG = H
	aH = x
p:
	u = aF
	e = aG
	aI = aH
q:
	bF = m.G1
	if bF != 0 {
		goto r
	}
	I = base.B2i32(l == 0)
s:
	bG = m.G1
	if bG == 0 {
		goto t
	}
	J = k
	Y = I
u:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	aK = J
w:
	bL = m.G1
	if bL == 0 {
		goto x
	}
	K = b
	z = aK
	A = u
	L = Y
y:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
	ab = K
A:
	bS = m.G1
	if bS == 0 {
		aV = ab
		aW = z
		ae = A
		af = L
		ag = l
		goto B
	}
	N = ab
	ac = z
	aP = A
	aQ = L
C:
	bT = m.G1
	if bT != 0 {
		goto D
	}
	bU = *(*int32)(unsafe.Add(a, uint32(N)))
	bV = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if bV != 0 {
		goto E
	}
	aR = -128
F:
	aS = int32(uint32(bU)>>5) & 64
	aT = aR | ac
G:
	B = N
	O = ac
	C = aP
	D = aS
	ad = aT
H:
	bW = m.G1
	if bW == 0 {
		goto I
	}
	E = ad
J:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(i == 3) != 0 {
		goto K
	}
L:
	b1 = m.G1
	if b1 == 0 {
		goto M
	}
	P = O
N:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(i == 4) != 0 {
		goto O
	}
P:
	aV = B
	aW = P
	ae = C
	af = E
	ag = D
B:
	b5 = m.G1
	if b5 == 0 {
		goto Q
	}
	Q = aV
	R = aW
R:
	b7 = m.G1
	if b7|R != 0 {
		goto S
	}
	a7 = 1
	ai = e<<(uint(a7)%32) | a7
T:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(i == 6) != 0 {
		goto U
	}
V:
	cH = m.G1
	if cH == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 36
	bc = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b = bd
	aj = be
	F = bf
	ak = bh
	al = bg
	am = bl
	an = bi
	ao = bj
	ap = bk
	goto f
a:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = t
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = G
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 36
	m.StepsLeft = c
	return 0
g:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	i = bs
	goto h
i:
	bu = m.G0
	aq = bu - 16
	m.G0 = aq
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	U = 0
	as = base.B2i32(b == U) | base.B2i32(b&3 != U)
	if as == U {
		goto X
	}
	at = 1
	V = base.I32_rotl(b, int32(31))
	if base.B2i32(uint32(V) <= 5)&(int32(base.Ui32(int32(43))>>(uint(V)%32))&at) == 0 {
		W = b&at | 20
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[66])))
	W = bw
c:
	au = 12
	av = ar + au
	bx = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(bx)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+au)))
	ay = ax & 3
	k = W
	az = base.B2i32(ay == 0)
	w = aw
	X = ax
	G = ar
	x = av
	d = aq
	l = as
	aA = ay
	goto j
X:
	bv = *(*int32)(unsafe.Add(a, uint32(b)))
	W = bv & 31
	goto c
k:
	if az != 0 {
		u = w
		e = X
		aI = x
		goto q
	}
	H = 4 - aA
	goto l
m:
	m.StepsLeft = c - 1
	bA = Fn9518(m, w, 27751047, H)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		n = b
		o = k
		p = w
		q = H
		r = x
		s = l
		t = 0
		goto a
	}
	aC = bA
	goto n
o:
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	aD = *(*int32)(unsafe.Add(a, uint32(bD)))
	aE = aD + 12
	bE = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = aD
	aG = bE
	aH = aE
	goto p
r:
	I = aI
	goto s
t:
	if I != 0 {
		N = b
		ac = k
		aP = u
		aQ = I
		goto C
	}
	aJ = base.B2i32(b&255 != 14)
	if aJ != 0 {
		bH = k | 224
		*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(bH)
		J = d + 9
		Y = aJ
		goto u
	}
	B = b
	O = k
	C = u
	D = 64
	ad = k
	goto H
v:
	Z = 1
	m.StepsLeft = c - 1
	bJ = Fn9518(m, u, J, Z)
	a = m.M
	c = m.StepsLeft
	bK = m.G1
	if bK == Z {
		n = b
		o = J
		p = u
		q = e
		r = Y
		s = l
		t = Z
		goto a
	}
	aK = bJ
	goto w
x:
	if uint32(b) < 128 {
		y = b
		j = 0
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(b)
	aL = int32(uint32(b) >> 8)
	if uint32(b) < 16384 {
		goto Y
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(aL)
	aM = int32(uint32(b) >> 16)
	if uint32(b) < 2097152 {
		goto Z
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aM)
	aN = int32(uint32(b) >> 24)
	if uint32(b) < 268435456 {
		goto aa
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(aN)
	y = 0
	j = 4
b:
	aa = 1
	bM = (y<<(uint(aa)%32) | aa) << (uint(j) % 32)
	*(*uint8)(unsafe.Add(a, uint32(d-j+14))) = uint8(bM)
	aO = j ^ -1
	bN = *(*int32)(unsafe.Add(a, uint32(G+12)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	K = bO
	z = aO + d + 15
	A = j + aa
	L = aO
	goto y
Y:
	y = aL
	j = 1
	goto b
Z:
	y = aM
	j = 2
	goto b
aa:
	y = aN
	j = 3
	goto b
z:
	m.StepsLeft = c - 1
	bQ = Fn9518(m, K, z, A)
	a = m.M
	c = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		n = K
		o = z
		p = A
		q = e
		r = L
		s = l
		t = 2
		goto a
	}
	ab = bQ
	goto A
D:
	aS = l
	aT = aQ
	goto G
E:
	aR = 0
	goto F
I:
	bX = ad | D
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(bX)
	E = d + 15
	goto J
K:
	aU = 1
	m.StepsLeft = c - 1
	bZ = Fn9518(m, C, E, aU)
	a = m.M
	c = m.StepsLeft
	b0 = m.G1
	if b0 == aU {
		n = B
		o = O
		p = C
		q = e
		r = E
		s = D
		t = 3
		goto a
	}
	goto L
M:
	b2 = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[67])))
	P = b2
	goto N
O:
	m.StepsLeft = c - 1
	m.T0[P].(func(*base.Module, int32, int32))(m, G, B)
	a = m.M
	c = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		n = B
		o = P
		p = C
		q = e
		r = E
		s = D
		t = 4
		goto a
	}
	goto P
Q:
	b6 = *(*int32)(unsafe.Add(a, uint32(F+4)))
	Q = b6
	R = base.B2i32(1073741823 < uint32(e))
	goto R
S:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(i == 5) != 0 {
		goto ab
	}
	a6 = e
ac:
	ai = a6
	goto T
ab:
	aX = 0
	b9 = m.G1
	if b9 == 2 {
		goto ad
	}
	S = e
	aZ = aX
ae:
	cg = m.G1
	if cg == 2 {
		goto af
	}
	a0 = aX
ag:
	cn = m.G1
	if cn == 0 {
		goto ah
	}
	T = aZ
ai:
	cp = m.G1
	a1 = 0
	if base.B2i32(cp == a1)|base.B2i32(a0 == a1) != 0 {
		goto aj
	}
	v = T
ak:
	cs = m.G1
	if cs == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cD = m.G1
	if cD == 1 {
		n = Q
		o = R
		p = ae
		q = e
		r = af
		s = ag
		t = 5
		goto a
	}
	a6 = a5
	goto ac
ad:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 8
	cd = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(aY)))
	cf = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	S = ce
	aZ = cf
	goto ae
am:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = S
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = T
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	a5 = 0
	goto d
af:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	a0 = cm
	goto ag
ah:
	co = *(*int32)(unsafe.Add(a, _consts[44]))
	T = co
	goto ai
aj:
	ah = 1
	m.StepsLeft = c - 1
	cq = Fn4174(m, T, ah, ah)
	a = m.M
	c = m.StepsLeft
	cr = m.G1
	if cr == ah {
		goto am
	}
	v = cq
	goto ak
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if a2&16384 != 0 {
		goto an
	}
	ct = *(*int32)(unsafe.Add(a, uint32(v+16)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = S
	a3 = 1
ao:
	*(*int32)(unsafe.Add(a, uint32(v+12))) = a3
	a5 = v
	goto d
an:
	*(*int32)(unsafe.Add(a, uint32(v))) = a2&-16744449 | 32768
	a3 = S
	goto ao
U:
	m.StepsLeft = c - 1
	cF = Fn3984(m, Q, ai)
	a = m.M
	c = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		n = Q
		o = R
		p = ae
		q = ai
		r = af
		s = ag
		t = 6
		goto a
	}
	goto V
W:
	m.G0 = d + 16
	m.StepsLeft = c
	return 0
}
func Fn6806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aD, aE, aF, aG, aH, e, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, g, u, h, G, c, O, d, ac, ad, ae, af, ag, aU int32
	var aV, aW, aX, aY, aZ, a0, i, a1, a2, ah, a3, a4, a5, ai, a6, P int32
	var a7, aj, ak, v, z, k, w, y, Q, a8, al, a9, am, an, ba, bb int32
	var bc, bd, H, be, R, bf, bg, A, bh, ao, ap, aq, ar, as, at, bi int32
	var bj, j, l, bk, bl, I, bm, bn, bo, B, bp, au, bq, br, S, bs int32
	var bt, J, bu, av, bv, aw, bw, bx, C, by, T, U, K, V, D, bz int32
	var ax, bA, bB, E, bC, W, ay, X, Y, Z, bD, az, bE, bF, F, bG int32
	var aa, ab, aA, L, bH, aB, bI, bJ, N, bK, aC, n, o, p, q, r int32
	var s, t, bL, bM, bN, bO, bP, bQ, f, bR, bS, bT int32
	x = 0
	aD = m.G1
	if aD == 2 {
		goto b
	}
	g = l0
	u = l1
	h = l2
	G = l3
	c = l4
	O = l5
	d = l6
	ac = x
	ad = x
	ae = x
	af = x
	ag = x
c:
	aU = m.G1
	if aU == 2 {
		goto d
	}
	i = x
e:
	a1 = m.G1
	if a1 == 0 {
		goto f
	}
	v = G
	z = ac
	k = ad
	w = ae
	y = af
	Q = ag
g:
	a8 = m.G1
	if y != 0 {
		goto h
	}
	al = 1
i:
	if al != 0 {
		goto j
	}
k:
	bc = m.G1
	if bc == 0 {
		goto l
	}
	H = z
m:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(i == 1) != 0 {
		goto n
	}
	A = H
o:
	bh = m.G1
	if bh == 0 {
		goto p
	}
	ar = y
q:
	as = A
	at = ar
r:
	bi = m.G1
	if bi == 0 {
		goto s
	}
	j = as
	l = at
t:
	bk = m.G1
	if bk == 0 {
		goto u
	}
	I = u
v:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
	B = I
x:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(i == 3) != 0 {
		goto y
	}
z:
	br = m.G1
	if br == 0 {
		J = B
		goto A
	}
	S = B
B:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(i == 4) != 0 {
		goto C
	}
D:
	J = S
A:
	bu = m.G1
	if O != 0 {
		goto E
	}
	av = 1
F:
	if av != 0 {
		goto G
	}
	X = J
	Y = h
	Z = d
H:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(i == 7) != 0 {
		goto I
	}
	F = Z
J:
	bG = m.G1
	if bG == 0 {
		goto K
	}
	aA = X
	L = c
L:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(i == 8) != 0 {
		goto M
	}
	N = g
N:
	bK = m.G1
	if bK == 0 {
		goto O
	}
P:
	m.StepsLeft = b
	return
b:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 48
	aH = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+40))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = aI
	u = aT
	h = aJ
	G = aK
	c = aL
	O = aM
	d = aN
	ac = aO
	ad = aP
	ae = aQ
	af = aR
	ag = aS
	goto c
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = t
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = Q
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 48
	m.StepsLeft = b
	return
d:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	i = a0
	goto e
f:
	a2 = m.G0
	ah = a2 - 48
	m.G0 = ah
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d+84)))
	ai = *(*int32)(unsafe.Add(a, uint32(u+16)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ai+20)))
	P = *(*int32)(unsafe.Add(a, uint32(a5+a6<<2-4)))
	if P&1 != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	a7 = Fn9954(m, P)
	a = m.M
	b = m.StepsLeft
	aj = a7
R:
	ak = *(*int32)(unsafe.Add(a, uint32(ai+16)))
	v = a4
	z = ak
	k = ah
	w = a3
	y = base.B2i32(ak == 0)
	Q = aj
	goto g
Q:
	aj = P<<8 | 14
	goto R
h:
	al = a8
	goto i
j:
	a9 = m.G1
	am = 0
	if base.B2i32(a9 == am)|base.B2i32(i == am) != 0 {
		goto S
	}
T:
	bb = m.G1
	if bb == 0 {
		as = z
		at = y
		goto r
	}
	goto k
S:
	an = 0
	m.StepsLeft = b - 1
	Fn6781(m, g, z, c, an, d)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		n = u
		o = h
		p = c
		q = d
		r = z
		s = y
		t = an
		goto a
	}
	goto T
l:
	bd = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = bd
	H = k + 32
	goto m
n:
	R = 1
	m.StepsLeft = b - 1
	bf = Fn6736(m, g, v, w, 7, R, H)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == R {
		n = u
		o = h
		p = c
		q = d
		r = H
		s = y
		t = R
		goto a
	}
	A = bf
	goto o
p:
	ao = c + 12
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(A+8))) = ap
	*(*int32)(unsafe.Add(a, uint32(ao))) = A
	aq = ap + 4
	*(*int32)(unsafe.Add(a, uint32(aq))) = A
	ar = aq
	goto q
s:
	bj = *(*int32)(unsafe.Add(a, uint32(u+28)))
	j = bj
	l = base.B2i32(h == 0)
	goto t
u:
	if l != 0 {
		S = u
		goto B
	}
	bl = *(*int32)(unsafe.Add(a, uint32(u+16)))
	I = bl
	goto v
w:
	m.StepsLeft = b - 1
	bn = Fn7023(m, I, d)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		n = I
		o = h
		p = c
		q = d
		r = j
		s = l
		t = 2
		goto a
	}
	B = bn
	goto x
y:
	au = 1
	m.StepsLeft = b - 1
	Fn7024(m, g, j, h, B, c, d, au)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == au {
		n = B
		o = h
		p = c
		q = d
		r = j
		s = l
		t = 3
		goto a
	}
	goto z
C:
	m.StepsLeft = b - 1
	Fn6781(m, g, j, c, 0, d)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		n = S
		o = h
		p = c
		q = d
		r = j
		s = l
		t = 4
		goto a
	}
	goto D
E:
	av = bu
	goto F
G:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(i == 5) != 0 {
		goto U
	}
	C = J
V:
	by = m.G1
	if by == 0 {
		goto W
	}
	K = C
	V = h
	D = d
X:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(i == 6) != 0 {
		goto Y
	}
	E = K
Z:
	bC = m.G1
	if bC == 0 {
		goto aa
	}
	ay = V
ab:
	X = E
	Y = ay
	Z = D
	goto H
U:
	aw = 0
	m.StepsLeft = b - 1
	bw = Fn6733(m, g, v, w, 57, aw, aw)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		n = J
		o = h
		p = c
		q = d
		r = j
		s = l
		t = 5
		goto a
	}
	C = bw
	goto V
W:
	T = c + 12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(C+8))) = U
	*(*int32)(unsafe.Add(a, uint32(T))) = C
	*(*int32)(unsafe.Add(a, uint32(U+4))) = C
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 3
	K = k + 16
	V = U
	D = T
	goto X
Y:
	ax = 1
	m.StepsLeft = b - 1
	bA = Fn6736(m, g, v, w, 59, ax, K)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == ax {
		n = K
		o = V
		p = c
		q = D
		r = j
		s = l
		t = 6
		goto a
	}
	E = bA
	goto Z
aa:
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E+8))) = W
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	*(*int32)(unsafe.Add(a, uint32(W+4))) = E
	ay = W
	goto ab
I:
	az = 0
	m.StepsLeft = b - 1
	bE = Fn6733(m, g, v, w, 57, az, az)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		n = X
		o = Y
		p = c
		q = Z
		r = j
		s = l
		t = 7
		goto a
	}
	F = bE
	goto J
K:
	aa = c + 12
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = ab
	*(*int32)(unsafe.Add(a, uint32(aa))) = F
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = F
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	aA = ab
	L = aa
	goto L
M:
	aB = 1
	m.StepsLeft = b - 1
	bI = Fn6736(m, g, v, w, 38, aB, k)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == aB {
		n = aA
		o = Y
		p = L
		q = F
		r = j
		s = l
		t = 8
		goto a
	}
	N = bI
	goto N
O:
	aC = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N+8))) = aC
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	*(*int32)(unsafe.Add(a, uint32(aC+4))) = N
	m.G0 = k + 48
	goto P
}
func Fn6842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aW, aX, aY, aZ, a0, d, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, i, j, c, e, aa, g, aq, ar, as, at, bb, bc, bd, be, bf int32
	var bg, bh, h, bi, bj, F, bk, bl, G, H, I, k, bm, au, av, bn int32
	var bo, x, bp, aw, ax, ay, bq, br, bs, bt, bu, J, K, L, bv, bw int32
	var bx, by, bz, bA, ab, bB, bC, bD, N, ac, ad, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, az, aA, bM, bN, aB, bO, bP, bQ, bR, bS, bT, bU, ae int32
	var bV, bW, bX, aC, aD, bY, y, bZ, b0, aE, b1, b2, O, P, Q, b3 int32
	var aF, b4, b5, z, b6, aG, af, aH, b7, b8, aI, b9, ca, R, S, T int32
	var ag, A, cb, cc, cd, ce, cf, cg, ah, ch, ci, cj, U, ai, aj, ck int32
	var cl, cm, cn, co, cp, cq, cr, aJ, aK, cs, ct, aL, cu, cv, cw, cx int32
	var cy, cz, cA, ak, cB, cC, cD, aM, cE, B, cF, cG, al, aN, cH, cI int32
	var V, am, v, C, cJ, aO, cK, cL, D, cM, an, aP, cN, cO, W, X int32
	var l, cP, aQ, aR, aS, cQ, cR, E, cS, aT, ao, cT, cU, cV, ap, Y int32
	var cW, aU, cX, cY, Z, cZ, aV, c0, n, o, p, q, r, s, t, u int32
	var c1, c2, c3, c4, c5, c6, f, c7, c8, c9 int32
	w = 0
	aW = m.G1
	if aW == 2 {
		goto e
	}
	i = l0
	j = l1
	c = l2
	e = l3
	aa = l4
	g = l5
	aq = w
	ar = w
	as = w
	at = w
f:
	bb = m.G1
	if bb == 2 {
		goto g
	}
	h = w
h:
	bi = m.G1
	if bi == 0 {
		goto i
	}
	G = aq
	H = ar
	I = as
	k = at
j:
	bm = m.G1
	au = 0
	if base.B2i32(bm == au)|base.B2i32(h == au) != 0 {
		goto k
	}
	x = G
l:
	bp = m.G1
	if bp == 0 {
		goto m
	}
	J = x
	K = H
	L = I
n:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(h == 1) != 0 {
		goto o
	}
	y = J
p:
	bZ = m.G1
	if bZ == 0 {
		goto q
	}
	O = y
	P = K
	Q = L
r:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(h == 2) != 0 {
		goto s
	}
	z = O
t:
	b6 = m.G1
	if b6 == 0 {
		goto u
	}
	R = j
	S = g
	T = z
	ag = P
	A = Q
v:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(h == 3) != 0 {
		goto w
	}
	B = S
x:
	cF = m.G1
	if cF == 0 {
		goto y
	}
	V = R
	am = B
	v = T
	C = ag
z:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(h == 4) != 0 {
		goto A
	}
	D = V
B:
	cM = m.G1
	if cM == 0 {
		goto C
	}
	W = D
	X = e
	l = am
D:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(h == 5) != 0 {
		goto E
	}
	E = X
F:
	cS = m.G1
	if cS == 0 {
		goto G
	}
	ao = W
H:
	cT = m.G1
	if cT == 0 {
		goto I
	}
	ap = ao
	Y = c
J:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(h == 6) != 0 {
		goto K
	}
	Z = Y
L:
	cZ = m.G1
	if cZ == 0 {
		goto M
	}
b:
	c0 = m.G1
	if c0 == 0 {
		goto N
	}
O:
	m.StepsLeft = b
	return
e:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 40
	a0 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = a1
	j = ba
	c = a2
	e = a3
	aa = a4
	g = a5
	aq = a6
	ar = a7
	as = a8
	at = a9
	goto f
a:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = u
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = k
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 40
	m.StepsLeft = b
	return
g:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	h = bh
	goto h
i:
	bj = m.G0
	F = bj - 48
	m.G0 = F
	bk = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = 3
	G = bk
	H = bl
	I = F + 32
	k = F
	goto j
k:
	av = 1
	m.StepsLeft = b - 1
	bn = Fn6736(m, i, H, G, 16, av, I)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == av {
		n = j
		o = c
		p = e
		q = g
		r = G
		s = H
		t = I
		u = 0
		goto a
	}
	x = bn
	goto l
m:
	aw = e + 12
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(x+8))) = ax
	*(*int32)(unsafe.Add(a, uint32(aw))) = x
	*(*int32)(unsafe.Add(a, uint32(ax+4))) = x
	ay = *(*int32)(unsafe.Add(a, uint32(j+16)))
	bq = *(*int32)(unsafe.Add(a, uint32(g+40)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+172)))
	bs = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	bt = *(*int32)(unsafe.Add(a, uint32(g+68)))
	bu = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	J = bu
	K = br + bs
	L = bt
	goto n
o:
	bw = m.G1
	if bw == 2 {
		goto P
	}
	N = K
	ac = J
	ad = L
Q:
	bE = m.G1
	bF = m.G1
	if bF == 2 {
		goto R
	}
	az = 0
S:
	if base.B2i32(bE == 0)|base.B2i32(az == 0) != 0 {
		goto T
	}
	aB = N
U:
	bO = m.G1
	if bO == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aD = 1
	bY = m.G1
	if bY == aD {
		n = j
		o = c
		p = e
		q = g
		r = J
		s = K
		t = L
		u = aD
		goto a
	}
	y = aC
	goto p
P:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 12
	bA = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(ab)))
	bC = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	N = bB
	ac = bC
	ad = bD
	goto Q
W:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aA
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = N
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ad
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 12
	aC = 0
	goto c
R:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	az = bL
	goto S
T:
	aA = 0
	m.StepsLeft = b - 1
	bM = Fn9945(m, N, ac, ad, aA)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto W
	}
	aB = bM
	goto U
V:
	aC = aB
	goto c
q:
	if y&1 != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	b0 = Fn9954(m, y)
	a = m.M
	b = m.StepsLeft
	aE = b0
Y:
	b1 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aE
	O = k + 16
	P = b1
	Q = b2
	goto r
X:
	aE = y<<8 | 14
	goto Y
s:
	aF = 1
	m.StepsLeft = b - 1
	b4 = Fn6736(m, i, Q, P, 7, aF, O)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == aF {
		n = j
		o = c
		p = e
		q = g
		r = O
		s = P
		t = Q
		u = 2
		goto a
	}
	z = b4
	goto t
u:
	aG = e + 12
	af = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(z+8))) = af
	*(*int32)(unsafe.Add(a, uint32(aG))) = z
	*(*int32)(unsafe.Add(a, uint32(af+4))) = z
	aH = *(*int32)(unsafe.Add(a, uint32(j+20)))
	b7 = *(*int32)(unsafe.Add(a, uint32(g+40)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+172)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(g+68)))
	ca = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	R = ca
	S = b9
	T = b8 + aI
	ag = aI
	A = af
	goto v
w:
	cc = m.G1
	if cc == 2 {
		goto Z
	}
	U = T
	ai = R
	aj = S
aa:
	ck = m.G1
	cl = m.G1
	if cl == 2 {
		goto ab
	}
	aJ = 0
ac:
	if base.B2i32(ck == 0)|base.B2i32(aJ == 0) != 0 {
		goto ad
	}
	aL = U
ae:
	cu = m.G1
	if cu == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cE = m.G1
	if cE == 1 {
		n = R
		o = c
		p = e
		q = S
		r = T
		s = ag
		t = A
		u = 3
		goto a
	}
	B = aM
	goto x
Z:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 12
	cg = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(ah)))
	ci = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	U = ch
	ai = ci
	aj = cj
	goto aa
ag:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aK
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = U
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aj
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 12
	aM = 0
	goto d
ab:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aJ = cr
	goto ac
ad:
	aK = 0
	m.StepsLeft = b - 1
	cs = Fn9945(m, U, ai, aj, aK)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto ag
	}
	aL = cs
	goto ae
af:
	aM = aL
	goto d
y:
	if B&1 != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	cG = Fn9954(m, B)
	a = m.M
	b = m.StepsLeft
	al = cG
ai:
	aN = c + 4
	cH = *(*int32)(unsafe.Add(a, uint32(aN)))
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	V = cH
	am = al
	v = aN
	C = cI
	goto z
ah:
	al = B<<8 | 14
	goto ai
A:
	aO = 1
	m.StepsLeft = b - 1
	cK = Fn6736(m, i, C, V, 7, aO, k)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == aO {
		n = V
		o = c
		p = e
		q = am
		r = v
		s = C
		t = A
		u = 4
		goto a
	}
	D = cK
	goto B
C:
	an = e + 12
	aP = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(D+8))) = aP
	*(*int32)(unsafe.Add(a, uint32(an))) = D
	*(*int32)(unsafe.Add(a, uint32(aP+4))) = D
	cN = *(*int32)(unsafe.Add(a, uint32(v)))
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	W = cO
	X = cN
	l = an
	goto D
E:
	aQ = 5
	aR = 0
	aS = 1
	m.StepsLeft = b - 1
	cQ = Fn6800(m, i, W, X, 162, aQ, aR, aS, aR)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == aS {
		n = W
		o = c
		p = X
		q = l
		r = v
		s = C
		t = A
		u = aQ
		goto a
	}
	E = cQ
	goto F
G:
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(E+8))) = aT
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	*(*int32)(unsafe.Add(a, uint32(aT+4))) = E
	ao = base.B2i32(aa == 0)
	goto H
I:
	if ao != 0 {
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	cV = *(*int32)(unsafe.Add(a, uint32(v)))
	ap = cU
	Y = cV
	goto J
K:
	aU = 0
	m.StepsLeft = b - 1
	cX = Fn6733(m, i, ap, Y, 9, aU, aU)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		n = ap
		o = Y
		p = E
		q = l
		r = v
		s = C
		t = A
		u = 6
		goto a
	}
	Z = cX
	goto L
M:
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(Z+8))) = aV
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	*(*int32)(unsafe.Add(a, uint32(aV+4))) = Z
	goto b
N:
	m.G0 = k + 48
	goto O
}
func Fn6871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, F, G, H, g, I, J, K, L, N, j, c, k, l, d int32
	var O, P, Q, R, S, T, U, o, V, W, q, n, X, r, Y, s int32
	var h, e, t, Z, u, v, aa, w, ab, ac, x, y, f, ad, p, ae int32
	var af, z, ag, ah, A, B, C, ai, aj, ak, al, am, an, i, ao, ap int32
	var aq int32
	D = m.G1
	if D == 2 {
		goto d
	}
	j = l0
	c = l1
	k = l2
	l = l3
	d = l4
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	o = 0
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	h = k
	e = l
	t = l5
i:
	Z = m.G1
	if Z == 0 {
		goto j
	}
k:
	aa = m.G1
	w = 0
	if base.B2i32(aa == w)|base.B2i32(o == w) != 0 {
		goto l
	}
	x = e
m:
	y = c
	f = x
n:
	ad = m.G1
	if ad != 0 {
		goto o
	}
	p = base.B2i32(f == 0)
p:
	ae = m.G1
	if ae == 0 {
		goto q
	}
r:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
a:
	ah = m.G1
	if ah == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 20
	H = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	N = *(*int32)(unsafe.Add(a, uint32(g)+16))
	j = I
	c = J
	k = K
	l = L
	d = N
	goto e
c:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = C
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 20
	m.StepsLeft = b
	return 0
f:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	o = U
	goto g
h:
	if d != 0 {
		goto u
	}
	q = k
	n = l
v:
	X = *(*int32)(unsafe.Add(a, uint32(j+8)))
	r = X + 96
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = Y + 1
	if n&8291|l5 != 0 {
		goto w
	}
	s = n | 16
x:
	h = q
	e = s
	t = base.B2i32(32767 < uint32(c))
	goto i
u:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	q = W + k
	n = l | 32
	goto v
w:
	s = n
	goto x
j:
	if t != 0 {
		goto b
	}
	if 8191 < uint32(e) {
		goto b
	}
	if d != 0 {
		goto b
	}
	if !(7 < uint32(h)) {
		u = 1
		v = c<<17 | e<<4 | h<<(uint(u)%32)
		y = v
		f = v | u
		goto n
	}
b:
	goto k
l:
	m.StepsLeft = b - 1
	ab = Fn10905(m, c, e, h, d)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		A = c
		B = e
		C = 0
		goto c
	}
	x = ab
	goto m
o:
	p = y
	goto p
q:
	if p != 0 {
		goto a
	}
	if f&3 != 0 {
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn5606(m, j, f)
	a = m.M
	b = m.StepsLeft
	z = 1
	ag = m.G1
	if ag == z {
		A = p
		B = f
		C = z
		goto c
	}
	goto a
t:
	m.StepsLeft = b
	return f
}
func Fn6916(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, a9, ba, bb, bc, bd, d, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, B, C, v, aA, K, aB, D, w, h, i, bo, bp, bq, br, bs int32
	var bt, bu, e, bv, bw, aC, bx, E, c, by, aD, bz, aE, ac, bA, bB int32
	var bC, bD, bE, ad, bF, bG, bH, ae, aF, aG, bI, bJ, bK, bL, bM, bN int32
	var bO, af, bP, L, bQ, bR, bS, N, O, ag, bT, aH, bU, bV, F, bW int32
	var bX, bY, aI, aJ, bZ, b0, aK, b1, b2, aL, aM, b3, b4, b5, b6, b7 int32
	var b8, ah, b9, ca, cb, ai, cc, f, cd, ce, cf, P, Q, cg, aj, ch int32
	var ci, z, cj, aN, aO, ak, aP, al, R, S, ck, cl, cm, cn, co, cp int32
	var cq, cr, T, cs, ct, cu, cv, cw, cx, cy, cz, aQ, cA, cB, cC, cD int32
	var cE, cF, cG, aR, cH, cI, cJ, cK, cL, aS, cM, aT, cN, aU, am, cO int32
	var cP, cQ, x, j, aV, an, G, cR, U, cS, cT, cU, ao, cV, aW, V int32
	var H, cW, cX, cY, A, cZ, c0, c1, y, c2, c3, ap, c4, aX, c5, W int32
	var X, Y, I, c6, aY, c7, c8, J, c9, aq, ar, Z, as, at, da, au int32
	var av, db, dc, aw, dd, de, aZ, a0, a1, a2, a3, a4, ax, df, dg, dh int32
	var a5, aa, ay, az, di, a6, dj, dk, ab, dl, a7, a8, dm, k, l, n int32
	var o, p, q, r, s, t, dn, do, dp, dq, dr, ds, g, dt, du, dv int32
	_ = b0
	u = 0
	a9 = m.G1
	if a9 == 2 {
		goto g
	}
	B = l0
	C = l1
	v = l2
	aA = u
	K = u
	aB = u
	D = u
	w = u
	h = u
	i = u
h:
	bo = m.G1
	if bo == 2 {
		goto i
	}
	e = u
j:
	bv = m.G1
	if bv == 0 {
		goto k
	}
	E = aA
	c = aB
l:
	by = m.G1
	if E != 0 {
		goto m
	}
	aD = 1
n:
	if aD != 0 {
		goto o
	}
	x = C
	j = v
	aV = E
	an = K
	G = D
p:
	cR = m.G1
	if cR == 0 {
		goto q
	}
	U = aV
r:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(e == 4) != 0 {
		goto s
	}
	ao = U
t:
	cV = m.G1
	if cV == 0 {
		goto u
	}
	V = ao
	H = an
v:
	cW = m.G1
	if cW == 0 {
		goto w
	}
	A = w
x:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(e == 5) != 0 {
		goto y
	}
	y = V
z:
	c2 = m.G1
	if c2 == 0 {
		goto A
	}
	W = H
	X = G
	Y = h
	I = i
B:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 6) != 0 {
		goto C
	}
	J = W
D:
	c9 = m.G1
	if c9 == 0 {
		goto E
	}
	Z = J
	as = X
	at = Y
F:
	da = m.G1
	if da == 0 {
		goto G
	}
	av = Z
H:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 7) != 0 {
		goto I
	}
J:
	aw = av
d:
	dd = m.G1
	if dd != 0 {
		goto K
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aZ = de + 1
L:
	a0 = aw
	a1 = as
	a2 = A
	a3 = at
	a4 = I
	ax = aZ
M:
	df = m.G1
	if df == 0 {
		goto N
	}
	aa = j
	ay = ax
	az = a0
O:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(e == 8) != 0 {
		goto P
	}
	ab = aa
Q:
	dl = m.G1
	if dl == 0 {
		goto R
	}
b:
	dm = m.G1
	if dm == 0 {
		goto S
	}
T:
	m.StepsLeft = b
	return
g:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 40
	bd = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = be
	C = bn
	v = bf
	aA = bg
	K = bh
	aB = bi
	D = bj
	w = bk
	h = bl
	i = bm
	goto h
a:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = t
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = s
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 40
	m.StepsLeft = b
	return
i:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	e = bu
	goto j
k:
	bw = m.G0
	aC = bw + -64
	m.G0 = aC
	bx = *(*int32)(unsafe.Add(a, uint32(v+32)))
	E = bx
	c = aC
	goto l
m:
	aD = by
	goto n
o:
	bz = m.G1
	aE = 0
	if base.B2i32(bz == aE)|base.B2i32(e == aE) != 0 {
		goto U
	}
	f = E
V:
	cd = m.G1
	if cd == 0 {
		goto W
	}
	P = v
	Q = K
X:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(e == 1) != 0 {
		goto Y
	}
	z = P
Z:
	cj = m.G1
	if cj == 0 {
		goto aa
	}
	al = C
	R = Q
	S = D
ab:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(e == 2) != 0 {
		goto ac
	}
	aT = al
ad:
	cN = m.G1
	if cN == 0 {
		goto ae
	}
	am = aT
af:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(e == 3) != 0 {
		goto ag
	}
ah:
	cQ = m.G1
	if cQ == 0 {
		goto b
	}
	x = am
	j = z
	aV = f
	an = R
	G = S
	goto p
U:
	ac = 0
	bA = m.G1
	if bA == 2 {
		goto ai
	}
	ae = v
	aF = ac
	aG = ac
aj:
	bI = m.G1
	if bI == 2 {
		goto ak
	}
	af = ac
al:
	bP = m.G1
	if bP == 0 {
		goto am
	}
	N = ae
	O = aF
	ag = aG
an:
	bT = m.G1
	aH = 0
	if base.B2i32(bT == aH)|base.B2i32(af == aH) != 0 {
		goto ao
	}
	F = N
ap:
	bW = m.G1
	bX = m.G1
	if bX != 0 {
		goto aq
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	aI = bY & 48
ar:
	if aI != 0 {
		goto as
	}
	aJ = 1
at:
	if aJ != 0 {
		goto au
	}
av:
	b2 = m.G1
	if b2 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cc = m.G1
	if cc == 1 {
		k = C
		l = v
		n = E
		o = K
		p = D
		q = w
		r = h
		s = i
		t = 0
		goto a
	}
	f = ai
	goto V
ai:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 12
	bE = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(ad)))
	bG = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = bF
	aF = bH
	aG = bG
	goto aj
e:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aM
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aL
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	ai = 0
	goto c
ak:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	af = bO
	goto al
am:
	L = *(*int32)(unsafe.Add(a, uint32(ae+24)))
	if L != 0 {
		bQ = *(*int32)(unsafe.Add(a, uint32(L+12)))
		bR = *(*int32)(unsafe.Add(a, uint32(L+8)))
		bS = *(*int32)(unsafe.Add(a, uint32(L+4)))
		N = bS
		O = bQ
		ag = bR
		goto an
	}
	ai = 2
	goto c
ao:
	m.StepsLeft = b - 1
	bU = Fn9665(m, O, ag, N)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		aL = N
		aM = 0
		goto e
	}
	F = bU
	goto ap
aq:
	aI = O
	goto ar
as:
	aJ = bW
	goto at
au:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(af == 1) != 0 {
		goto ax
	}
ay:
	goto av
ax:
	m.StepsLeft = b - 1
	b0 = Fn9493(m, F)
	a = m.M
	b = m.StepsLeft
	aK = 1
	b1 = m.G1
	if b1 == aK {
		aL = F
		aM = aK
		goto e
	}
	goto ay
aw:
	ai = F
	goto c
W:
	ce = *(*int32)(unsafe.Add(a, uint32(v+20)))
	cf = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	P = cf >> 15
	Q = ce
	goto X
Y:
	aj = 1
	m.StepsLeft = b - 1
	ch = Fn6736(m, B, P, Q, 13, aj, c)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == aj {
		k = C
		l = P
		n = f
		o = Q
		p = D
		q = w
		r = h
		s = i
		t = aj
		goto a
	}
	z = ch
	goto Z
aa:
	aN = z + 8
	aO = C + 12
	ak = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = ak
	*(*int32)(unsafe.Add(a, uint32(aO))) = z
	aP = ak + 4
	*(*int32)(unsafe.Add(a, uint32(aP))) = z
	al = aP
	R = ak
	S = aN
	goto ab
ac:
	cl = m.G1
	if cl == 2 {
		goto az
	}
	T = f
aA:
	cs = m.G1
	ct = m.G1
	if ct == 2 {
		goto aB
	}
	aQ = 0
aC:
	if base.B2i32(cs == 0)|base.B2i32(aQ == 0) != 0 {
		goto aD
	}
aE:
	cB = m.G1
	if cB == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cM = m.G1
	if cM == 1 {
		k = al
		l = z
		n = f
		o = R
		p = S
		q = w
		r = h
		s = i
		t = 2
		goto a
	}
	aT = aS
	goto ad
az:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	T = cr
	goto aA
aG:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aR = 4
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + aR
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = T
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + aR
	aS = 0
	goto f
aB:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aQ = cz
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn8316(m, T)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto aG
	}
	goto aE
aF:
	aS = T
	goto f
ae:
	if f == 0 {
		goto b
	}
	aU = f & 3
	if aU != 0 {
		goto b
	}
	am = aU
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5606(m, B, f)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		k = am
		l = z
		n = f
		o = R
		p = S
		q = w
		r = h
		s = i
		t = 3
		goto a
	}
	goto ah
q:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
	U = c + 40
	goto r
s:
	m.StepsLeft = b - 1
	cT = Fn6953(m, U, j)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		k = x
		l = j
		n = U
		o = an
		p = G
		q = w
		r = h
		s = i
		t = 4
		goto a
	}
	ao = cT
	goto t
u:
	if ao == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	V = aW
	H = base.B2i32(aW != 2)
	goto v
w:
	if H != 0 {
		cY = *(*int32)(unsafe.Add(a, uint32(c)+40))
		A = cY
		goto x
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a0 = H
	a1 = G
	a2 = w
	a3 = h
	a4 = i
	ax = cX
	goto M
y:
	m.StepsLeft = b - 1
	c0 = Fn9472(m, V)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		k = x
		l = j
		n = V
		o = H
		p = G
		q = A
		r = h
		s = i
		t = 5
		goto a
	}
	y = c0
	goto z
A:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ap != 0 {
		goto aH
	}
	aX = -1
aI:
	c5 = *(*int32)(unsafe.Add(a, uint32(ap+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = y
	W = c5
	X = aX
	Y = c3
	I = c + 32
	goto B
aH:
	c4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	aX = c4 >> 15
	goto aI
C:
	aY = 1
	m.StepsLeft = b - 1
	c7 = Fn6736(m, A, X, W, 7, aY, I)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == aY {
		k = x
		l = j
		n = y
		o = W
		p = X
		q = A
		r = Y
		s = I
		t = 6
		goto a
	}
	J = c7
	goto D
E:
	aq = Y + 12
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(J+8))) = ar
	*(*int32)(unsafe.Add(a, uint32(aq))) = J
	*(*int32)(unsafe.Add(a, uint32(ar+4))) = J
	Z = base.B2i32(y == 0)
	as = ar
	at = aq
	goto F
G:
	if Z != 0 {
		aw = Z
		goto d
	}
	au = y & 3
	if au != 0 {
		aw = au
		goto d
	}
	av = au
	goto H
I:
	m.StepsLeft = b - 1
	Fn5606(m, A, y)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		k = x
		l = j
		n = y
		o = av
		p = as
		q = A
		r = at
		s = I
		t = 7
		goto a
	}
	goto J
K:
	aZ = y
	goto L
N:
	dg = *(*int32)(unsafe.Add(a, uint32(j+20)))
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ax<<(uint(a5)%32) | a5
	aa = dh >> 15
	ay = c + 16
	az = dg
	goto O
P:
	a6 = 1
	m.StepsLeft = b - 1
	dj = Fn6736(m, B, aa, az, 41, a6, ay)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == a6 {
		k = x
		l = aa
		n = ay
		o = az
		p = a1
		q = a2
		r = a3
		s = a4
		t = 8
		goto a
	}
	ab = dj
	goto Q
R:
	a7 = x + 12
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(ab+8))) = a8
	*(*int32)(unsafe.Add(a, uint32(a7))) = ab
	*(*int32)(unsafe.Add(a, uint32(a8+4))) = ab
	goto b
S:
	m.G0 = c - -64
	goto T
}
func Fn7146(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ck, cl, cm, cn, co, c, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, f, x, bd, be, bf, bg, bh, ao, aO int32
	var y, i, j, k, l, n, o, cF, cG, cH, cI, cJ, cK, cL, s, cM int32
	var cN, aw, bi, cO, t, p, ax, h, z, cP, bj, cQ, cR, ay, cS, aP int32
	var q, aQ, bk, ap, bl, A, az, aR, bm, cT, bn, cU, aA, aB, bo, bp int32
	var bq, br, cV, bs, cW, bt, bu, aS, bv, cX, bw, bx, by, bz, aC, B int32
	var r, aq, aD, C, cY, bA, aE, ar, aF, cZ, bB, c0, c1, c2, c3, c4 int32
	var aT, c5, c6, c7, aG, aU, aV, c8, c9, da, db, dc, dd, de, df, bC int32
	var dg, dh, bD, di, dj, dk, dl, dm, dn, do, aW, dp, dq, dr, bE, bF int32
	var ds, aX, dt, bG, du, dv, dw, dx, dy, dz, dA, D, dB, dC, dD, dE int32
	var dF, dG, dH, bH, dI, dJ, bI, aH, dK, bJ, dL, dM, bK, bL, aY, dN int32
	var bM, dO, dP, dQ, dR, dS, dT, bN, dU, dV, dW, dX, dY, dZ, d0, d1 int32
	var bO, E, aI, aJ, d2, bP, d3, bQ, aK, d4, bR, bS, as, F, G, H int32
	var I, J, aZ, g, a0, a1, a2, a3, a4, d5, d6, d7, d8, d9, bT, bU int32
	var bV, ea, at, bW, eb, bX, bY, bZ, a5, b0, b1, a6, b2, b3, ec, b4 int32
	var a7, ed, a8, b5, ee, b6, ef, eg, au, u, av, aL, K, L, eh, ei int32
	var ej, aM, ek, b7, a9, b8, b9, el, ca, em, cb, ba, en, eo, ep, eq int32
	var er, es, cc, et, eu, bb, aN, ev, ew, ex, ey, ez, eA, eB, cd, eC int32
	var eD, ce, eE, cf, eF, eG, eH, eI, eJ, eK, eL, eM, cg, eN, eO, eP int32
	var eQ, eR, v, N, O, P, Q, R, w, S, T, U, V, W, X, Y int32
	var eS, bc, eT, ch, ci, cj, eU, eV, eW, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, eX, eY, eZ, e0, e1, e2, d, e3 int32
	var e4, e5 int32
	var e6, e7, e8 int64
	e = 0
	ck = m.G1
	if ck == 2 {
		goto h
	}
	f = l0
	x = l1
	bd = e
	be = e
	bf = e
	bg = e
	bh = e
	ao = e
	aO = e
	y = e
	i = e
	j = e
	k = e
	l = e
	n = e
	o = e
i:
	cF = m.G1
	if cF == 2 {
		goto j
	}
	s = e
k:
	cM = m.G1
	if cM == 0 {
		goto l
	}
	t = bd
	p = be
	ax = bf
	h = bg
	z = bh
m:
	cP = m.G1
	bj = 0
	if base.B2i32(cP == bj)|base.B2i32(s == bj) != 0 {
		goto n
	}
	ay = ax
o:
	cS = m.G1
	if cS == 0 {
		goto p
	}
	aC = t
	B = ay
	r = z
	aq = ao
	aD = aO
	C = y
q:
	cY = m.G1
	if cY == 0 {
		goto r
	}
	aE = aC
	ar = p
	aF = aq
s:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(s == 1) != 0 {
		goto t
	}
	aX = aE
u:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(s == 2) != 0 {
		goto v
	}
w:
	d0 = m.G1
	if d0 == 0 {
		goto x
	}
	bO = aX
y:
	E = bO
	aI = ar
	aJ = aF
c:
	d2 = m.G1
	if d2 == 0 {
		goto z
	}
	bR = E
	bS = aI
	as = aD
	F = C
	G = i
	H = j
	I = k
	J = l
A:
	aZ = bR
	g = bS
	a0 = B
	a1 = r
	a2 = aJ
	a3 = n
	a4 = o
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = m.G1
	if d5 == 0 {
		goto C
	}
	au = aZ
	u = a0
	av = a1
	aL = a2
	K = a3
	L = a4
D:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(s == 3) != 0 {
		goto E
	}
	aM = aL
F:
	ek = m.G1
	if aM != 0 {
		goto G
	}
	b7 = 1
H:
	if b7 == 0 {
		goto I
	}
	em = m.G1
	if em == 0 {
		goto J
	}
	ba = f
K:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(s == 4) != 0 {
		goto L
	}
M:
	eR = m.G1
	if eR == 0 {
		goto N
	}
	v = ba
	N = au
	O = g
	P = u
	Q = av
	R = aM
	w = as
	S = F
	T = G
	U = H
	V = I
	W = J
	X = K
	Y = L
b:
	eS = m.G1
	if eS == 0 {
		goto O
	}
	ci = N
	cj = O
P:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(s == 5) != 0 {
		goto Q
	}
R:
	eW = m.G1
	if eW == 0 {
		goto S
	}
T:
	m.StepsLeft = b
	return
h:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + -64
	co = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = cp
	x = cE
	bd = cr
	be = cq
	bf = cs
	bg = ct
	bh = cu
	ao = cv
	aO = cw
	y = cx
	i = cy
	j = cz
	k = cA
	l = cB
	n = cC
	o = cD
	goto i
a:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = an
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = am
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - -64
	m.StepsLeft = b
	return
j:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	s = cL
	goto k
l:
	cN = m.G0
	aw = cN - 16
	m.G0 = aw
	bi = *(*int32)(unsafe.Add(a, uint32(x+8)))
	cO = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = f
	t = cO
	p = bi
	ax = bi + 36
	h = aw
	z = aw + 12
	goto m
n:
	m.StepsLeft = b - 1
	cQ = Fn9383(m, ax, f, z)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		Z = f
		aa = t
		ab = p
		ac = ax
		ad = z
		ae = ao
		af = aO
		ag = y
		ah = i
		ai = j
		aj = k
		ak = l
		al = n
		am = o
		an = 0
		goto a
	}
	ay = cQ
	goto o
p:
	if ay == 0 {
		goto U
	}
	aP = 0
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if q == aP {
		v = f
		N = t
		O = p
		P = q
		Q = z
		R = ao
		w = aP
		S = y
		T = i
		U = j
		V = k
		W = l
		X = n
		Y = o
		goto b
	}
	aQ = q + 4
	bk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ap = 0
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	if bl == ap {
		goto V
	}
	A = bl
	az = ap
	aR = ap
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(A)))
	cT = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if t == cT {
		goto X
	}
	if bm&2 != 0 {
		aA = az
		aB = aR
		goto d
	}
	cU = *(*int32)(unsafe.Add(a, uint32(A+4)))
	aA = cU | az
	aB = aR
d:
	bo = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if bo != 0 {
		A = bo
		az = aA
		aR = aB
		goto W
	}
	bp = aA
	bq = aB
Y:
	*(*int32)(unsafe.Add(a, uint32(q+4))) = bp
	if bq == 0 {
		v = f
		N = t
		O = p
		P = q
		Q = aQ
		R = bk
		w = aP
		S = y
		T = i
		U = j
		V = k
		W = l
		X = n
		Y = o
		goto b
	}
	br = f + 8
	cV = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = cV - 1
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	cW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bt = 0
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if bu == bt {
		goto Z
	}
	aS = bu
	bv = bt
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aS)))
	bw = 1
	bx = int32(uint32(cX^-1)>>(uint(bw)%32))&bw + bv
	by = *(*int32)(unsafe.Add(a, uint32(aS+16)))
	if by != 0 {
		aS = by
		bv = bx
		goto aa
	}
	bz = bx
ab:
	aC = f
	B = q
	r = cW
	aq = bk
	aD = bs
	C = bz
	goto q
U:
	v = f
	N = t
	O = p
	P = ay
	Q = z
	R = ao
	w = 0
	S = y
	T = i
	U = j
	V = k
	W = l
	X = n
	Y = o
	goto b
V:
	bp = ap
	bq = ap
	goto Y
X:
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(q+16))) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(A))) = bm | 2
	aA = az
	aB = bn
	goto d
Z:
	bz = 0
	goto ab
r:
	if r != 0 {
		E = aC
		aI = p
		aJ = aq
		goto c
	}
	bA = base.B2i32(aq == 0)
	if aq == 0 {
		E = aC
		aI = p
		aJ = bA
		goto c
	}
	aE = p + 36
	ar = h + 8
	aF = bA
	goto s
t:
	bB = 0
	c0 = m.G1
	if c0 == 2 {
		goto ac
	}
	aG = aE
	aU = ar
	aV = bB
ad:
	c8 = m.G1
	c9 = m.G1
	if c9 == 2 {
		goto ae
	}
	bC = bB
af:
	if base.B2i32(c8 == 0)|base.B2i32(bC == 0) != 0 {
		goto ag
	}
	bD = aG
ah:
	di = m.G1
	if di == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bF = 1
	ds = m.G1
	if ds == bF {
		Z = f
		aa = aE
		ab = ar
		ac = B
		ad = r
		ae = aF
		af = aD
		ag = C
		ah = i
		ai = j
		aj = k
		ak = l
		al = n
		am = o
		an = bF
		goto a
	}
	aX = bE
	goto u
ac:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 12
	c4 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(aT)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aG = c5
	aU = c6
	aV = c7
	goto ad
aj:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aG
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aV
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 12
	bE = 0
	goto e
ae:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bC = df
	goto af
ag:
	m.StepsLeft = b - 1
	dg = Fn9397(m, aG, aU, aV)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto aj
	}
	bD = dg
	goto ah
ai:
	bE = bD
	goto e
v:
	bG = 0
	du = m.G1
	if du == 2 {
		goto ak
	}
	D = B
al:
	dB = m.G1
	if dB == 2 {
		goto am
	}
	bH = bG
an:
	dI = m.G1
	dJ = m.G1
	if dJ != 0 {
		goto ao
	}
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	if bI != 0 {
		goto ap
	}
aq:
	dL = 1
	*(*uint8)(unsafe.Add(a, uint32(D+16))) = uint8(dL)
	dM = *(*int32)(unsafe.Add(a, uint32(D+8)))
	bK = dM
ar:
	if bK != 0 {
		goto as
	}
	bL = 1
at:
	aY = 0
	dN = m.G1
	if base.B2i32(dN == aY)|base.B2i32(bH == aY) != 0 {
		goto au
	}
	bM = aY
av:
	if bM != 0 {
		goto aw
	}
f:
	dZ = m.G1
	if dZ == 1 {
		Z = f
		aa = aX
		ab = ar
		ac = B
		ad = r
		ae = aF
		af = aD
		ag = C
		ah = i
		ai = j
		aj = k
		ak = l
		al = n
		am = o
		an = 2
		goto a
	}
	goto w
ak:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	D = dA
	goto al
ax:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = 0
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bN = 4
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + bN
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = D
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + bN
	goto f
am:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bH = dH
	goto an
ao:
	bK = bG
	goto ar
ap:
	aH = bI
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = dK | 2
	bJ = *(*int32)(unsafe.Add(a, uint32(aH+16)))
	if bJ != 0 {
		aH = bJ
		goto ay
	}
	goto aq
as:
	bL = dI
	goto at
au:
	bM = bL
	goto av
aw:
	m.StepsLeft = b - 1
	Fn11448(m, D)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto ax
	}
	goto f
x:
	d1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bO = d1
	goto y
z:
	bP = 1
	d3 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if C != d3 {
		v = f
		N = E
		O = aI
		P = B
		Q = r
		R = aJ
		w = bP
		S = C
		T = i
		U = j
		V = k
		W = l
		X = n
		Y = o
		goto b
	}
	bQ = E + 4
	aK = *(*int32)(unsafe.Add(a, uint32(bQ)))
	d4 = *(*int32)(unsafe.Add(a, uint32(aK)))
	bR = bQ
	bS = 0
	as = bP
	F = aK + 86
	G = r | r<<5&768
	H = d4
	I = aK + 88
	J = aK + 80
	goto A
C:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if d6&128 == 0 {
		goto az
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(J)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8+24)))
	bT = d9
aA:
	if uint32(bT) <= uint32(g) {
		v = f
		N = aZ
		O = g
		P = a0
		Q = a1
		R = a2
		w = as
		S = F
		T = G
		U = H
		V = I
		W = J
		X = a3
		Y = a4
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bV = 0
	ea = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	at = *(*int32)(unsafe.Add(a, uint32(ea+60)))
	bW = *(*int32)(unsafe.Add(a, uint32(at)))
	switch bW {
	case 0:
		a8 = bV
		goto g
	case 1:
		goto aB
	default:
	}
	eb = *(*int32)(unsafe.Add(a, uint32(at+4)))
	bX = at + (eb+bW<<3+15)&-8
	if g <= 53 {
		goto aC
	}
	a5 = g - 54
	b0 = bX + int32(uint32(a5)>>9)*80
	b1 = b0 + 48
	a6 = int32(uint32(a5)>>6) & 7
	if a6 != 0 {
		goto aD
	}
	b3 = 0
aE:
	e8 = *(*int64)(unsafe.Add(a, uint32(b1+a6<<3+16)))
	ec = *(*int32)(unsafe.Add(a, uint32(b1)))
	b4 = base.I32_wrap_i64(base.I64_popcnt(e8<<(uint(base.I64_extend_i32_u(a5^-1))%64))) + (ec + b3)
aF:
	a7 = at + b4<<3
aG:
	if a7 == 0 {
		a8 = bV
		goto g
	}
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(a7+4))))
	a8 = ed
g:
	b5 = 12
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(bU+b5))))
	b6 = H + g<<2
	ef = *(*int32)(unsafe.Add(a, uint32(b6)))
	eg = *(*int32)(unsafe.Add(a, _consts[69]))
	au = a8
	u = b6
	av = ee
	aL = eg
	K = ef
	L = h + b5
	goto D
az:
	d7 = *(*int32)(unsafe.Add(a, uint32(I)))
	bT = d7 & 8191
	goto aA
aB:
	a7 = at + 8
	goto aG
aC:
	bY = 9
	bZ = base.I32_div_s(g, bY)
	e6 = *(*int64)(unsafe.Add(a, uint32(bX+bZ<<3)))
	b4 = base.I32_wrap_i64(int64(uint64(e6)>>(uint(base.I64_extend_i32_u((g-bZ*bY)*7))%64))) & 127
	goto aF
aD:
	e7 = *(*int64)(unsafe.Add(a, uint32(b0+56)))
	b2 = 9
	b3 = base.I32_wrap_i64(int64(uint64(e7)>>(uint(base.I64_extend_i32_u(a6*b2-b2))%64))) & 511
	goto aE
E:
	m.StepsLeft = b - 1
	ei = Fn9383(m, aL, K, L)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		Z = f
		aa = au
		ab = g
		ac = u
		ad = av
		ae = aL
		af = as
		ag = F
		ah = G
		ai = H
		aj = I
		ak = J
		al = K
		am = L
		an = 3
		goto a
	}
	aM = ei
	goto F
G:
	b7 = ek
	goto H
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b8 = av | G
	if b8&au != 0 {
		goto aH
	}
	b9 = 8
aI:
	el = *(*int32)(unsafe.Add(a, uint32(a9+b9)))
	*(*int32)(unsafe.Add(a, uint32(u))) = el
	ca = *(*int32)(unsafe.Add(a, uint32(a9+4)))
	aZ = ca
	g = g + ca
	a0 = u
	a1 = b8
	a2 = a9
	a3 = K
	a4 = L
	goto B
aH:
	b9 = 12
	goto aI
J:
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(h))) = cb
	ba = cb
	goto K
L:
	eo = m.G1
	if eo == 2 {
		goto aJ
	}
	bb = 25224146
	aN = h
aK:
	ev = m.G1
	if ev == 2 {
		goto aL
	}
	cd = 0
aM:
	eC = m.G1
	if eC == 0 {
		goto aN
	}
aO:
	eE = m.G1
	cf = 0
	if base.B2i32(eE == cf)|base.B2i32(cd == cf) != 0 {
		goto aP
	}
aQ:
	eG = m.G1
	if eG == 0 {
		goto aR
	}
aS:
	eQ = m.G1
	if eQ == 1 {
		Z = ba
		aa = au
		ab = g
		ac = u
		ad = av
		ae = aM
		af = as
		ag = F
		ah = G
		ai = H
		aj = I
		ak = J
		al = K
		am = L
		an = 4
		goto a
	}
	goto M
aJ:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 8
	es = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(cc)))
	eu = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	bb = et
	aN = eu
	goto aK
aT:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = 0
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = bb
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = aN
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 8
	goto aS
aL:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	cd = eB
	goto aM
aN:
	eD = m.G0
	ce = eD - 16
	m.G0 = ce
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = aN
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5064(m, bb, aN)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		goto aT
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bc = x + 4
	eT = *(*int32)(unsafe.Add(a, uint32(bc)))
	ch = w + eT
	*(*int32)(unsafe.Add(a, uint32(bc))) = ch
	ci = ch
	cj = bc
	goto P
Q:
	m.StepsLeft = b - 1
	Fn7144(m, v, 3439, x)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		Z = v
		aa = ci
		ab = cj
		ac = P
		ad = Q
		ae = R
		af = w
		ag = S
		ah = T
		ai = U
		aj = V
		ak = W
		al = X
		am = Y
		an = 5
		goto a
	}
	goto R
S:
	m.G0 = h + 16
	goto T
}
func Fn7419(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, bB, bC, bD, bE, bF, w, bG, bH, bI, bJ, x, y, aK, aL, bK int32
	var bL, bM, bN, bO, bP, bQ, g, bR, bS, aM, c, L, bT, N, bU, aN int32
	var aO, aP, aQ, ao, ap, bV, aR, aS, bW, bX, bY, bZ, b0, aq, b1, aT int32
	var b2, b3, b4, b5, b6, b7, b8, aU, b9, aV, ca, O, cb, aW, aX, cc int32
	var cd, q, ce, aY, aZ, a0, cf, a1, cg, ch, ci, cj, ck, cl, cm, ar int32
	var cn, co, cp, as, cq, at, cr, h, d, cs, P, ct, a2, cu, z, cv int32
	var a3, au, cw, cx, a4, cy, av, cz, Q, a5, cA, a6, cB, R, S, cC int32
	var aw, cD, cE, cF, cG, cH, A, cI, cJ, cK, cL, cM, cN, ax, T, U int32
	var V, a7, a8, cO, cP, cQ, cR, cS, cT, cU, ay, cV, cW, az, a9, cX int32
	var cY, cZ, W, X, aA, c0, ba, bb, c1, c2, s, c3, c4, bc, Y, Z int32
	var aB, c5, bd, be, bf, c6, bg, bh, bi, bj, c7, bk, c8, c9, bl, bm int32
	var bn, bo, da, db, dc, dd, de, df, B, dg, dh, di, bp, dj, f, dk int32
	var bq, dl, br, bs, aC, aD, dm, dn, do, aa, ab, aE, dp, dq, dr, aF int32
	var ds, F, G, C, dt, ac, ad, du, bt, dv, dw, dx, dy, ae, af, dz int32
	var bu, dA, dB, aG, dC, i, H, bv, dD, I, dE, dF, dG, dH, dI, aH int32
	var dJ, J, dK, ag, ah, dL, bw, dM, dN, dO, dP, ai, dQ, bx, dR, dS int32
	var by, e, dT, j, k, l, n, dU, dV, dW, dX, dY, dZ, D, d0, d1 int32
	var d2 int32
	var d3, aj, aI, ak, d4, d5, v, bz, bA, t, u, al, o int64
	var d6, r, d7, K, aJ, E, am, p float64
	an = 0
	bB = m.G1
	if bB == 2 {
		goto i
	}
	x = l0
	y = l1
	aK = an
	aL = an
	aj = 0
	r = float64(0)
j:
	bK = m.G1
	if bK == 2 {
		goto k
	}
	g = an
l:
	bR = m.G1
	if bR == 0 {
		goto m
	}
	c = aK
	L = aL
n:
	bT = m.G1
	if bT == 0 {
		goto o
	}
	N = L
p:
	bU = m.G1
	if bU == 0 {
		goto q
	}
	ao = x
	ap = y
	ak = aj
r:
	bV = m.G1
	aR = 0
	if base.B2i32(bV == aR)|base.B2i32(g == aR) != 0 {
		goto s
	}
	at = ao
t:
	cr = m.G1
	if cr == 0 {
		e = at
		goto a
	}
	h = at
	d = ap
	u = ak
u:
	cs = m.G1
	if cs != 0 {
		goto v
	}
	P = base.B2i32(d == 0)
w:
	ct = m.G1
	if ct == 0 {
		goto x
	}
	z = P
y:
	cv = m.G1
	if cv == 0 {
		goto z
	}
	au = z
A:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
	av = h
C:
	cz = m.G1
	if cz == 0 {
		e = av
		goto a
	}
	Q = av
	a5 = au
D:
	cA = m.G1
	if cA == 0 {
		goto E
	}
	R = d
	S = a5
	K = r
F:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
	f = R
H:
	dk = m.G1
	if dk == 0 {
		goto I
	}
	aC = Q
	aD = S
J:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
L:
	do = m.G1
	if do == 0 {
		goto M
	}
	aa = aC
	ab = f
	aE = aD
	aJ = K
N:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(g == 4) != 0 {
		goto O
	}
	aF = aa
P:
	ds = m.G1
	if ds == 0 {
		e = aF
		goto a
	}
	F = aF
	G = ab
	C = aE
	E = aJ
c:
	dt = m.G1
	if dt == 0 {
		goto Q
	}
	ac = F
	ad = G
R:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(g == 5) != 0 {
		goto S
	}
T:
	dw = m.G1
	if dw == 0 {
		goto U
	}
	ae = ac
	af = ad
V:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(g == 6) != 0 {
		goto W
	}
	aG = ae
X:
	dC = m.G1
	if dC == 0 {
		e = aG
		goto a
	}
	i = aG
	H = af
	bv = C
	al = u
	am = E
Y:
	dD = m.G1
	if dD != 0 {
		goto Z
	}
	I = base.B2i32(i == 0)
aa:
	dE = m.G1
	if dE == 0 {
		goto ab
	}
ac:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(g == 7) != 0 {
		goto ad
	}
	aH = i
ae:
	dJ = m.G1
	if dJ == 0 {
		e = aH
		goto a
	}
	J = aH
d:
	dK = m.G1
	if dK == 0 {
		goto af
	}
	ag = J
	ah = H
ag:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(g == 8) != 0 {
		goto ah
	}
ai:
	dN = m.G1
	if dN == 0 {
		goto aj
	}
	ai = ag
ak:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(g == 9) != 0 {
		goto al
	}
	by = ai
am:
	e = by
a:
	dT = m.G1
	if dT == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 32
	bF = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	bH = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(w)+12))
	d3 = *(*int64)(unsafe.Add(a, uint32(w)+16))
	d6 = *(*float64)(unsafe.Add(a, uint32(w)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = bG
	y = bJ
	aK = bH
	aL = bI
	aj = d3
	r = d6
	goto j
b:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = n
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = o
	*(*float64)(unsafe.Add(a, uint32(D)+24)) = p
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 32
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
	g = bQ
	goto l
m:
	bS = m.G0
	aM = bS - 32
	m.G0 = aM
	c = aM
	L = base.B2i32(x&1 == 0)
	goto n
o:
	if L != 0 {
		i = x
		H = y
		bv = L
		al = aj
		am = r
		goto Y
	}
	N = base.B2i32(y&1 == 0)
	goto p
q:
	if N != 0 {
		h = x
		d = y
		u = aj
		goto u
	}
	aN = 1
	aO = y >> (uint(aN) % 32)
	aI = base.I64_extend_i32_s(aO) * base.I64_extend_i32_s(x>>(uint(aN)%32))
	aP = base.B2i32(2147483647 < uint64(aI+1073741824))
	if aP != 0 {
		ao = aP
		ap = aO
		ak = aI
		goto r
	}
	aQ = 1
	e = base.I32_wrap_i64(aI)<<(uint(aQ)%32) | aQ
	goto a
s:
	aS = 0
	bW = m.G1
	if bW == 2 {
		goto ao
	}
	v = ak
	aT = aS
	bz = 0
ap:
	b2 = m.G1
	if b2 == 2 {
		goto aq
	}
	aU = aS
ar:
	b9 = m.G1
	if b9 == 0 {
		goto as
	}
	O = aT
	t = bz
at:
	cb = m.G1
	aW = 0
	if base.B2i32(cb == aW)|base.B2i32(aU == aW) != 0 {
		goto au
	}
	q = O
av:
	ce = m.G1
	if ce == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cq = m.G1
	if cq == 1 {
		j = ao
		k = ap
		l = N
		o = ak
		p = r
		n = 0
		goto b
	}
	at = as
	goto t
ao:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 20
	b0 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(b0)))
	d4 = *(*int64)(unsafe.Add(a, uint32(aq)))
	d5 = *(*int64)(unsafe.Add(a, uint32(aq)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	v = d4
	aT = b1
	bz = d5
	goto ap
ax:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int64)(unsafe.Add(a, uint32(ar))) = v
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(ar)+12)) = t
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 20
	as = 0
	goto e
aq:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aU = b8
	goto ar
as:
	if !(uint64(v+1073741824) <= 2147483647) {
		bA = v >> 63
		ca = *(*int32)(unsafe.Add(a, _consts[44]))
		O = ca
		t = bA ^ v - bA
		goto at
	}
	aV = 1
	as = base.I32_wrap_i64(v)<<(uint(aV)%32) | aV
	goto e
au:
	aX = 1
	m.StepsLeft = b - 1
	cc = Fn4174(m, O, 2, aX)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == aX {
		goto ax
	}
	q = cc
	goto av
aw:
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if aY&16384 != 0 {
		goto ay
	}
	cf = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int64)(unsafe.Add(a, uint32(cf))) = t
	if 4294967296 <= uint64(t) {
		goto az
	}
	a1 = base.B2i32(base.I32_wrap_i64(t) != 0)
aA:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = a1
aB:
	if v < 0 {
		goto aC
	}
aD:
	as = q
	goto e
ay:
	*(*int64)(unsafe.Add(a, uint32(q+12))) = t
	if base.I32_wrap_i64(t) != 0 {
		goto aE
	}
	aZ = 0
aF:
	if 4294967296 <= uint64(t) {
		goto aG
	}
	a0 = aZ
aH:
	*(*int32)(unsafe.Add(a, uint32(q))) = aY&-16744449 | a0
	goto aB
aE:
	aZ = 32768
	goto aF
aG:
	a0 = 65536
	goto aH
az:
	a1 = 2
	goto aA
aC:
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = cg & -8193
	goto aD
v:
	P = N
	goto w
x:
	if P != 0 {
		F = h
		G = d
		C = P
		E = r
		goto c
	}
	a2 = d & 2
	if a2 != 0 {
		F = h
		G = d
		C = a2
		E = r
		goto c
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	z = cu&31 - 4
	goto y
z:
	switch z {
	case 0:
		Q = h
		a5 = z
		goto D
	default:
		F = h
		G = d
		C = z
		E = r
		goto c
	case 6:
	case 10:
		aa = h
		ab = d
		aE = z
		aJ = r
		goto N
	}
	a3 = h - 1
	switch a3 {
	case 0:
		e = h
		goto a
	default:
	case 2:
		goto aI
	}
	au = a3
	goto A
aI:
	e = d
	goto a
B:
	m.StepsLeft = b - 1
	cx = Fn4254(m, d, h)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cy = m.G1
	if cy == a4 {
		j = h
		k = d
		l = au
		o = u
		p = r
		n = a4
		goto b
	}
	av = cx
	goto C
E:
	d7 = *(*float64)(unsafe.Add(a, uint32(d+12)))
	a6 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a6
	cB = *(*int32)(unsafe.Add(a, _consts[45]))
	R = a6
	S = cB
	K = d7
	goto F
G:
	aw = 0
	cD = m.G1
	if cD == 2 {
		goto aJ
	}
	ax = R
	T = S
	U = 4
	V = 20
	a7 = aw
	a8 = aw
aK:
	cO = m.G1
	if cO == 2 {
		goto aL
	}
	ay = aw
aM:
	cV = m.G1
	if cV == 0 {
		goto aN
	}
	W = ax
	X = a7
	aA = a8
aO:
	c0 = m.G1
	ba = 0
	if base.B2i32(c0 == ba)|base.B2i32(ay == ba) != 0 {
		goto aP
	}
	s = W
aQ:
	c3 = m.G1
	c4 = m.G1
	if c4 != 0 {
		goto aR
	}
	bc = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if s&3 != 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	if Y&31 != 26 {
		goto f
	}
	if Y&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Y & -131078
	be = Y
	bf = bc
aS:
	c6 = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	bg = be
	bh = bf
	bi = base.B2i32(c6&64 == 0)
aT:
	if bi != 0 {
		goto aU
	}
	bj = 1
aV:
	if bj != 0 {
		goto aW
	}
aX:
	c9 = m.G1
	if c9 == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dj = m.G1
	if dj == 1 {
		j = Q
		k = R
		l = S
		o = u
		p = K
		n = 2
		goto b
	}
	f = bp
	goto H
aJ:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 24
	cH = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(A)))
	cJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(A)+20))
	cN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ax = cI
	T = cN
	U = cJ
	V = cK
	a7 = cL
	a8 = cM
	goto aK
h:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = bo
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bl
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aA
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 24
	bp = 0
	goto g
aL:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	ay = cU
	goto aM
aN:
	cW = m.G0
	az = cW - 16
	m.G0 = az
	a9 = 12
	cX = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX+a9)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY+328)))
	W = cZ
	X = az
	aA = az + a9
	goto aO
aP:
	bb = 1
	m.StepsLeft = b - 1
	c1 = Fn5599(m, W, T, U, bb, V, aA)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == bb {
		bl = W
		bm = U
		bn = V
		bo = 0
		goto h
	}
	s = c1
	goto aQ
aR:
	bg = U
	bh = V
	bi = T
	goto aT
f:
	Z = int32(uint32(bc-12) >> 2)
	aB = 127
	c5 = base.B2i32(uint32(Z) < uint32(aB))
	if uint32(Z) < uint32(aB) {
		goto aZ
	}
	bd = aB
a0:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = bd<<19 | 1610612736
	be = c5
	bf = Z
	goto aS
aZ:
	bd = Z
	goto a0
aU:
	bj = c3
	goto aV
aW:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(ay == 1) != 0 {
		goto a1
	}
a2:
	goto aX
a1:
	m.StepsLeft = b - 1
	Fn5600(m, s)
	a = m.M
	b = m.StepsLeft
	bk = 1
	c8 = m.G1
	if c8 == bk {
		bl = s
		bm = bg
		bn = bh
		bo = bk
		goto h
	}
	goto a2
aY:
	m.G0 = X + 16
	bp = s
	goto g
I:
	bq = f + 12
	*(*float64)(unsafe.Add(a, uint32(bq))) = base.F64_mul(K, base.F64_convert_i32_s(Q>>1))
	if f == 0 {
		goto a3
	}
	if f&3 != 0 {
		goto a4
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	br = 0
	bs = base.B2i32(dl&8 == br)
	if bs == br {
		goto a5
	}
	aC = bs
	aD = bq
	goto J
a3:
	e = f
	goto a
a4:
	e = f
	goto a
a5:
	e = f
	goto a
K:
	m.StepsLeft = b - 1
	Fn10560(m, f)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		j = aC
		k = f
		l = aD
		o = u
		p = K
		n = 3
		goto b
	}
	goto L
M:
	e = f
	goto a
O:
	m.StepsLeft = b - 1
	dq = Fn4481(m, ab, aa)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		j = aa
		k = ab
		l = aE
		o = u
		p = aJ
		n = 4
		goto b
	}
	aF = dq
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	ac = c + 28
	ad = c + 24
	goto R
S:
	bt = 1
	m.StepsLeft = b - 1
	Fn7386(m, ac, ad, bt)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == bt {
		j = ac
		k = ad
		l = C
		o = u
		p = E
		n = 5
		goto b
	}
	goto T
U:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ae = dy
	af = c + 16
	goto V
W:
	bu = 1
	m.StepsLeft = b - 1
	dA = Fn10834(m, ae, 42, bu, af)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == bu {
		j = ae
		k = af
		l = C
		o = u
		p = E
		n = 6
		goto b
	}
	aG = dA
	goto X
Z:
	I = bv
	goto aa
ab:
	if I != 0 {
		J = i
		goto d
	}
	if i&2 != 0 {
		J = i
		goto d
	}
	dF = *(*int32)(unsafe.Add(a, uint32(i)))
	if dF&31 != 10 {
		J = i
		goto d
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	dH = Fn4254(m, i, H)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		j = i
		k = H
		l = I
		o = al
		p = am
		n = 7
		goto b
	}
	aH = dH
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	ag = c + 28
	ah = c + 24
	goto ag
ah:
	bw = 1
	m.StepsLeft = b - 1
	Fn7386(m, ag, ah, bw)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == bw {
		j = ag
		k = ah
		l = I
		o = al
		p = am
		n = 8
		goto b
	}
	goto ai
aj:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c))) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ai = dP
	goto ak
al:
	bx = 1
	m.StepsLeft = b - 1
	dR = Fn10834(m, ai, 42, bx, c)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == bx {
		j = ai
		k = ah
		l = I
		o = al
		p = am
		n = 9
		goto b
	}
	by = dR
	goto am
an:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
}
func Fn8460(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ch, ci, cj, ck, cl, o, cm, cn, co, cp, cq, cr, ac, B, a1 int32
	var a2, a3, a4, cs, ct, cu, cv, cw, cx, cy, d, cz, cA, a5, a6, cB int32
	var ad, a7, C, a8, a9, ae, af, D, E, c, j, l, cC, ba, bb, cD int32
	var s, F, cE, bc, ag, cF, bd, G, cG, cH, cI, cJ, cK, ah, cL, cM int32
	var cN, ai, aj, be, cO, cP, cQ, cR, cS, cT, cU, ak, cV, cW, bf, H int32
	var cX, bg, bh, cY, cZ, I, c0, c1, al, am, c2, c3, an, c4, c5, bi int32
	var c6, c7, bj, bk, bl, c8, c9, da, db, dc, dd, ao, de, df, dg, dh int32
	var di, bm, bn, ap, dj, bo, bp, bq, br, aq, dk, bs, bt, ar, t, bu int32
	var dl, as, at, au, e, u, k, dm, av, dn, do, dp, dq, dr, ds, dt int32
	var bv, du, dv, dw, dx, dy, dz, dA, aw, dB, bw, J, bx, dC, ax, by int32
	var ay, dD, bz, p, bA, dE, az, bB, dF, dG, v, bC, bD, bE, dH, bF int32
	var aA, dI, bG, bH, dJ, dK, aB, dL, bI, dM, dN, bJ, bK, dO, dP, dQ int32
	var dR, dS, bL, dT, dU, dV, dW, dX, bM, dY, dZ, bN, bO, bP, d0, aC int32
	var K, d1, d2, d3, L, d4, d5, d6, d7, d8, bQ, bR, w, x, bS, bT int32
	var d9, aD, ea, eb, ec, ed, ee, N, ef, eg, eh, ei, aE, aF, O, bU int32
	var ej, ek, el, em, en, eo, ep, bV, eq, er, y, aG, aH, es, bW, aI int32
	var et, eu, bX, ev, ew, ex, ey, ez, eA, eB, P, eC, eD, eE, bY, eF int32
	var bZ, eG, Q, eH, aJ, eI, b0, b1, b2, b3, eJ, aK, eK, aL, b4, b5 int32
	var b6, eL, b7, aM, aN, eM, eN, R, eO, eP, eQ, b8, aO, aP, eR, eS int32
	var S, eT, eU, eV, b9, aQ, aR, eW, eX, T, eY, eZ, e0, aS, U, aT int32
	var e1, aU, e2, e3, e4, e5, e6, V, e7, e8, e9, fa, aV, aW, ca, aX int32
	var fb, fc, fd, fe, ff, fg, fh, z, fi, fj, W, fk, cb, fl, fm, n int32
	var fn, fo, A, fp, cc, fq, fr, cd, fs, aY, ft, X, fu, fv, fw, fx int32
	var fy, fz, Y, Z, aa, fA, fB, fC, fD, fE, fF, ab, fG, fH, fI, ce int32
	var fJ, aZ, fK, fL, fM, fN, fO, fP, fQ, fR, a0, fS, fT, fU, fV, fW int32
	var fX, fY, fZ, cf, f0, f1, f2, f3, f4, f5, f6, cg, f7, f8, f9, ga int32
	var gb, gc, gd, f, g, h, i, ge, gf, gg, gh, gi, gj, q, gk, gl int32
	var gm int32
	_, _ = c5, fv
	r = 0
	ch = m.G1
	if ch == 2 {
		goto m
	}
	ac = l0
	B = l1
	a1 = r
	a2 = r
	a3 = r
	a4 = r
n:
	cs = m.G1
	if cs == 2 {
		goto o
	}
	d = r
p:
	cz = m.G1
	if cz == 0 {
		goto q
	}
	D = ac
	E = a1
	c = a2
	j = a3
	l = a4
r:
	cC = m.G1
	if cC == 0 {
		goto s
	}
	s = D
	F = E
t:
	cE = m.G1
	if F != 0 {
		goto u
	}
	bc = 1
v:
	if bc != 0 {
		goto w
	}
	br = s
	aq = F
x:
	dk = m.G1
	if dk == 0 {
		goto y
	}
	e = br
	u = aq
	k = l
z:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(d == 1) != 0 {
		goto A
	}
B:
	dZ = m.G1
	if dZ == 0 {
		goto C
	}
	K = e
D:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(d == 2) != 0 {
		goto E
	}
F:
	d3 = m.G1
	if d3 != 0 {
		goto G
	}
	L = c + 328
H:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(d == 3) != 0 {
		goto I
	}
J:
	d6 = m.G1
	d7 = m.G1
	if d7 != 0 {
		goto K
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c+120)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d8
	bQ = c + 288
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	w = bQ
	x = bR
	bS = base.B2i32(bR == 0)
L:
	if bS != 0 {
		goto M
	}
	bT = 1
N:
	if bT != 0 {
		goto O
	}
	b2 = w
	b3 = x
P:
	eJ = m.G1
	if eJ == 0 {
		goto Q
	}
	b7 = b2
	aM = b3
	aN = k
R:
	eM = m.G1
	if eM == 0 {
		goto S
	}
	R = b7
T:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(d == 5) != 0 {
		goto U
	}
V:
	eQ = m.G1
	if eQ == 0 {
		goto W
	}
	b8 = R
	aO = aM
	aP = aN
X:
	eR = m.G1
	if eR == 0 {
		goto Y
	}
	S = b8
Z:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(d == 6) != 0 {
		goto aa
	}
ab:
	eV = m.G1
	if eV == 0 {
		goto ac
	}
	b9 = S
	aQ = aO
	aR = aP
ad:
	eW = m.G1
	if eW == 0 {
		goto ae
	}
	T = b9
af:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(d == 7) != 0 {
		goto ag
	}
ah:
	e0 = m.G1
	if e0 == 0 {
		goto ai
	}
	aS = T
	U = aQ
	aT = aR
aj:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(d == 8) != 0 {
		goto ak
	}
	aZ = aS
al:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(d == 9) != 0 {
		goto am
	}
an:
	gd = m.G1
	if gd == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 24
	cl = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(o)))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	co = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ac = cm
	B = cr
	a1 = cn
	a2 = co
	a3 = cp
	a4 = cq
	goto n
a:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = i
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = h
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 24
	m.StepsLeft = b
	return 0
o:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	d = cy
	goto p
q:
	cA = m.G0
	a5 = cA - 16
	m.G0 = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	if a6 != 0 {
		goto ap
	}
	ad = 0
aq:
	a7 = *(*int32)(unsafe.Add(a, uint32(B+20)))
	C = a7 + 116
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a8 == 0 {
		goto ar
	}
	af = a8
as:
	D = base.B2i32(ad != af)
	E = af
	c = a7
	j = a5
	l = C
	goto r
ap:
	cB = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	ad = cB
	goto aq
ar:
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a9 != 0 {
		goto at
	}
	ae = ad
au:
	*(*int32)(unsafe.Add(a, uint32(C))) = ae
	af = ae
	goto as
at:
	ae = a9
	goto au
s:
	if D != 0 {
		b7 = D
		aM = E
		aN = l
		goto R
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c+125))))
	if ba != 0 {
		b8 = ba
		aO = E
		aP = l
		goto X
	}
	bb = c + 264
	cD = *(*int32)(unsafe.Add(a, uint32(bb)))
	s = bb
	F = base.B2i32(cD == 3)
	goto t
u:
	bc = cE
	goto v
w:
	ag = F
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = m.G1
	bd = 0
	if base.B2i32(cF == bd)|base.B2i32(d == bd) != 0 {
		goto aw
	}
ax:
	di = m.G1
	if di == 0 {
		goto ay
	}
	ap = ag
az:
	dj = m.G1
	if dj == 0 {
		goto aA
	}
	bq = s
aB:
	br = bq
	aq = ap
	goto x
aw:
	G = 0
	cG = m.G1
	if cG == 2 {
		goto aC
	}
	ai = G
	aj = G
	be = G
aD:
	cO = m.G1
	if cO == 2 {
		goto aE
	}
	ak = G
aF:
	cV = m.G1
	if cV == 0 {
		goto aG
	}
	H = be
aH:
	cX = m.G1
	bg = 0
	if base.B2i32(cX == bg)|base.B2i32(ak == bg) != 0 {
		goto aI
	}
aJ:
	cZ = m.G1
	if cZ == 0 {
		goto aK
	}
	al = ai
	am = aj
aL:
	c2 = m.G1
	if c2 == 0 {
		goto aM
	}
	an = am
aN:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(ak == 1) != 0 {
		goto aO
	}
c:
	c7 = m.G1
	if c7 == 0 {
		goto aP
	}
d:
	dh = m.G1
	if dh == 1 {
		f = s
		g = ag
		h = l
		i = 0
		goto a
	}
	goto ax
aC:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 12
	cK = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(ah)))
	cM = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = cN
	aj = cL
	be = cM
	goto aD
e:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = bl
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bk
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bj
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 12
	goto d
aE:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	ak = cU
	goto aF
aG:
	cW = m.G0
	bf = cW - 16
	m.G0 = bf
	H = bf
	goto aH
aI:
	bh = 0
	m.StepsLeft = b - 1
	Fn10149(m, bh)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		bj = ai
		bk = aj
		bl = bh
		goto e
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	I = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = I
	c0 = *(*int32)(unsafe.Add(a, uint32(I+20)))
	c1 = *(*int32)(unsafe.Add(a, uint32(I+16)))
	al = base.B2i32((c0^-1)&c1 == 0)
	am = I
	goto aL
aM:
	if al != 0 {
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(am+28)))
	an = c3
	goto aN
aO:
	m.StepsLeft = b - 1
	c5 = Fn10030(m, an, 0)
	a = m.M
	b = m.StepsLeft
	bi = 1
	c6 = m.G1
	if c6 == bi {
		bj = al
		bk = an
		bl = bi
		goto e
	}
	goto c
aP:
	m.G0 = H + 16
	goto d
ay:
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	bn = base.B2i32(bm != 3)
	if bm != 3 {
		ag = bn
		goto av
	}
	ap = bn
	goto az
aA:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c+125))))
	bp = base.B2i32(bo == 1)
	if bo == 1 {
		b9 = bp
		aQ = ap
		aR = l
		goto ad
	}
	bq = bp
	goto aB
y:
	bs = *(*int32)(unsafe.Add(a, _consts[61]))
	if bs != 0 {
		as = bs
		at = aq
		au = l
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bt
	ar = 0
	t = *(*int32)(unsafe.Add(a, uint32(bt+28)))
	bu = base.B2i32(t == ar)
	if t == ar {
		as = ar
		at = t
		au = bu
		goto f
	}
	dl = *(*int32)(unsafe.Add(a, uint32(t+12)))
	as = dl
	at = t
	au = bu
f:
	e = as
	u = at
	k = au
	goto z
A:
	av = 0
	dn = m.G1
	if dn == 2 {
		goto aQ
	}
	bv = av
aR:
	du = m.G1
	if du == 2 {
		goto aS
	}
	aw = av
aT:
	dB = m.G1
	if dB == 0 {
		goto aU
	}
	J = bv
	bx = av
aV:
	dC = m.G1
	if dC == 0 {
		goto aW
	}
	aA = J
aX:
	dI = m.G1
	bG = 0
	if base.B2i32(dI == bG)|base.B2i32(aw == bG) != 0 {
		goto aY
	}
aZ:
	dK = m.G1
	if dK == 0 {
		goto a0
	}
	aB = aA
a1:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(aw == 1) != 0 {
		goto a2
	}
a3:
	dN = m.G1
	if dN == 0 {
		goto a4
	}
g:
	bM = 1
	dY = m.G1
	if dY == bM {
		f = e
		g = u
		h = k
		i = bM
		goto a
	}
	goto B
aQ:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bv = dt
	goto aR
h:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = bK
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bL = 4
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + bL
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = bJ
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + bL
	goto g
aS:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	aw = dA
	goto aT
aU:
	bw = *(*int32)(unsafe.Add(a, uint32(c+132)))
	J = bw
	bx = base.B2i32(bw == 0)
	goto aV
aW:
	if bx == 0 {
		goto a5
	}
a6:
	goto g
a7:
	aA = p
	goto aX
a5:
	ax = *(*int32)(unsafe.Add(a, uint32(e+136)))
	by = *(*int32)(unsafe.Add(a, uint32(e+132)))
	ay = by + J
	if uint32(ay) <= uint32(ax) {
		goto a8
	}
	if ax != 0 {
		goto a9
	}
	bz = 64
ba:
	p = bz
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) < uint32(ay) {
		p = p << 1
		goto bb
	}
	bA = e + 128
	dE = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.StepsLeft = b - 1
	az = Fn12695(m, dE, p<<2)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(e+136))) = p
	*(*int32)(unsafe.Add(a, uint32(bA))) = az
	bB = 132
	dF = *(*int32)(unsafe.Add(a, uint32(c+bB)))
	dG = *(*int32)(unsafe.Add(a, uint32(e+bB)))
	v = dF
	bC = az
	bD = dG
bc:
	if 1073741824 <= uint32(v) {
		aB = v
		goto a1
	}
	if v == 0 {
		goto i
	}
	bE = v << 2
	if bE == 0 {
		goto i
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c+128)))
	base.MemoryCopy(m, bD<<2+bC, dH, bE)
i:
	bF = 132
	*(*int32)(unsafe.Add(a, uint32(e+bF))) = ay
	*(*int32)(unsafe.Add(a, uint32(c+bF))) = 0
	goto a6
a8:
	dD = *(*int32)(unsafe.Add(a, uint32(e+128)))
	v = J
	bC = dD
	bD = by
	goto bc
a9:
	bz = ax
	goto ba
aY:
	bH = 0
	m.StepsLeft = b - 1
	Fn5066(m, 25167490, bH)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		bJ = aA
		bK = bH
		goto h
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	m.StepsLeft = b - 1
	Fn5710(m, 4, aB)
	a = m.M
	b = m.StepsLeft
	bI = 1
	dM = m.G1
	if dM == bI {
		bJ = aB
		bK = bI
		goto h
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bN = *(*int32)(unsafe.Add(a, _consts[61]))
	if bN != 0 {
		aC = bN
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(bO+28)))
	if bP == 0 {
		goto bd
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bP+12)))
	aC = d0
j:
	K = aC
	goto D
bd:
	aC = 0
	goto j
E:
	m.StepsLeft = b - 1
	Fn8309(m, K, c)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		f = K
		g = u
		h = k
		i = 2
		goto a
	}
	goto F
G:
	L = K
	goto H
I:
	m.StepsLeft = b - 1
	Fn5737(m, L)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		f = L
		g = u
		h = k
		i = 3
		goto a
	}
	goto J
K:
	w = L
	x = u
	bS = k
	goto L
M:
	bT = d6
	goto N
O:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(d == 4) != 0 {
		goto be
	}
	bZ = x
bf:
	eG = m.G1
	if eG == 0 {
		goto bg
	}
	b1 = w
bh:
	b2 = b1
	b3 = bZ
	goto P
be:
	aD = 0
	ea = m.G1
	if ea == 2 {
		goto bi
	}
	aE = x
	aF = 4021
	O = aD
	bU = aD
bj:
	ej = m.G1
	if ej == 2 {
		goto bk
	}
	bV = aD
bl:
	eq = m.G1
	if eq == 0 {
		goto bm
	}
	aG = aF
	aH = bU
bn:
	es = m.G1
	bW = 0
	if base.B2i32(es == bW)|base.B2i32(bV == bW) != 0 {
		goto bo
	}
	bX = O
bp:
	ev = m.G1
	if ev == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eF = m.G1
	if eF == 1 {
		f = w
		g = x
		h = k
		i = 4
		goto a
	}
	bZ = bY
	goto bf
bi:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 16
	ee = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(N)))
	eg = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aE = ef
	aF = eg
	O = eh
	bU = ei
	goto bj
br:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = aI
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aE
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aH
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 16
	bY = 0
	goto k
bk:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bV = ep
	goto bl
bm:
	er = m.G0
	y = er - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aF
	aG = y + 8
	aH = y
	goto bn
bo:
	aI = 0
	m.StepsLeft = b - 1
	et = Fn9403(m, aE, 4430, aI, aG, aI)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		goto br
	}
	bX = et
	goto bp
bq:
	m.G0 = aH + 16
	bY = bX
	goto k
bg:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	eH = *(*int32)(unsafe.Add(a, uint32(Q+20)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if 5 <= uint32(aJ) {
		goto bs
	}
	b0 = 0
bt:
	m.StepsLeft = b - 1
	Fn5800(m, eH, int32(int64(b0)+int64(int32(12)<<(uint(aJ)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5800(m, Q, 24)
	a = m.M
	b = m.StepsLeft
	b1 = Q
	goto bh
bs:
	eI = *(*int32)(unsafe.Add(a, uint32(aJ<<3)+uint32(_consts[71])))
	b0 = eI << 2
	goto bt
Q:
	aK = *(*int32)(unsafe.Add(a, uint32(c+292)))
	if aK != 0 {
		goto bu
	}
bv:
	*(*int64)(unsafe.Add(a, uint32(c+288))) = 0
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(c+125))) = uint8(aL)
	b4 = c + 120
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 12
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+124))))
	eL = base.B2i32(b6 == aL)
	if b6 == aL {
		aS = eL
		U = b5
		aT = k
		goto aj
	}
	m.G0 = j + 16
	m.StepsLeft = b
	return b5
bu:
	eK = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	m.StepsLeft = b - 1
	Fn5703(m, eK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5703(m, aK)
	a = m.M
	b = m.StepsLeft
	goto bv
S:
	eN = *(*int32)(unsafe.Add(a, _consts[72]))
	R = eN
	goto T
U:
	m.StepsLeft = b - 1
	Fn5036(m, R, 25257458, 0)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		f = R
		g = aM
		h = aN
		i = 5
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	eS = *(*int32)(unsafe.Add(a, _consts[72]))
	S = eS
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5036(m, S, 25236457, 0)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		f = S
		g = aO
		h = aP
		i = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	eX = *(*int32)(unsafe.Add(a, _consts[72]))
	T = eX
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5036(m, T, 25236457, 0)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		f = T
		g = aQ
		h = aR
		i = 7
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	aU = 0
	e2 = m.G1
	if e2 == 2 {
		goto bw
	}
	aV = U
	aW = B
	ca = aU
	aX = aU
bx:
	fb = m.G1
	if fb == 2 {
		goto by
	}
	z = aU
bz:
	fi = m.G1
	if fi == 0 {
		goto bA
	}
	W = ca
bB:
	fk = m.G1
	cb = 0
	if base.B2i32(fk == cb)|base.B2i32(z == cb) != 0 {
		goto bC
	}
	n = aX
bD:
	fn = m.G1
	if fn == 0 {
		goto bE
	}
	A = W
bF:
	fp = m.G1
	if A != 0 {
		goto bG
	}
	cc = 1
bH:
	if cc != 0 {
		goto bI
	}
	X = A
bJ:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(z == 2) != 0 {
		goto bK
	}
bL:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(z == 3) != 0 {
		goto bM
	}
bN:
	fz = m.G1
	if fz == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fJ = m.G1
	if fJ == 1 {
		f = aS
		g = U
		h = aT
		i = 8
		goto a
	}
	aZ = ce
	goto al
bw:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 16
	e6 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(V)))
	e8 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aV = e7
	aW = fa
	ca = e8
	aX = e9
	goto bx
b:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = aa
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aV
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = Z
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 16
	ce = 0
	goto l
by:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	z = fh
	goto bz
bA:
	fj = *(*int32)(unsafe.Add(a, _consts[73]))
	W = fj
	goto bB
bC:
	m.StepsLeft = b - 1
	fl = Fn5082(m, W, 25344714, 24)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		Y = W
		Z = aX
		aa = 0
		goto b
	}
	n = fl
	goto bD
bE:
	fo = *(*int32)(unsafe.Add(a, _consts[74]))
	A = fo
	goto bF
bG:
	cc = fp
	goto bH
bI:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(z == 1) != 0 {
		goto bP
	}
	aY = A
bQ:
	ft = m.G1
	if ft == 0 {
		goto bR
	}
bS:
	X = aY
	goto bJ
bP:
	m.StepsLeft = b - 1
	fr = Fn9946(m, 25209625, 7)
	a = m.M
	b = m.StepsLeft
	cd = 1
	fs = m.G1
	if fs == cd {
		Y = A
		Z = n
		aa = cd
		goto b
	}
	aY = fr
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, _consts[74])) = aY
	goto bS
bK:
	m.StepsLeft = b - 1
	fv = Fn10661(m, n, X, aW)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		Y = X
		Z = n
		aa = 2
		goto b
	}
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn5232(m, 0, n, aV)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		Y = X
		Z = n
		aa = 3
		goto b
	}
	goto bN
bO:
	ce = n
	goto l
am:
	fL = m.G1
	if fL == 2 {
		goto bT
	}
	a0 = aZ
bU:
	fS = m.G1
	fT = m.G1
	if fT == 2 {
		goto bV
	}
	cf = 0
bW:
	if base.B2i32(fS == 0)|base.B2i32(cf == 0) != 0 {
		goto bX
	}
bY:
	f1 = m.G1
	if f1 == 0 {
		goto bZ
	}
b0:
	gc = m.G1
	if gc == 1 {
		f = aZ
		g = U
		h = aT
		i = 9
		goto a
	}
	goto an
bT:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	a0 = fR
	goto bU
b1:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = 0
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	cg = 4
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + cg
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = a0
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + cg
	goto b0
bV:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	cf = fZ
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn5234(m, a0, 6, 10)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		goto b1
	}
	goto bY
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8627(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, ck, cl, cm, cn, co, G, cp, cq, cr, cs, ct, f, c, bi, e int32
	var v, cu, cv, cw, cx, cy, cz, cA, h, cB, aC, cC, cD, bj, bk, cE int32
	var cF, cG, cH, X, Y, cI, bl, cJ, cK, aD, cL, w, bm, x, cM, cN int32
	var y, cO, cP, cQ, bn, cR, Z, cS, bo, cT, cU, cV, cW, cX, aa, cY int32
	var cZ, c0, aE, aF, bp, c1, c2, c3, c4, c5, c6, c7, aG, c8, c9, aH int32
	var bq, br, da, ab, ac, aI, db, bs, dc, dd, i, de, aJ, df, dg, dh int32
	var bt, di, dj, bu, bv, bw, dk, dl, dm, dn, do, dp, ad, dq, dr, ds int32
	var bx, dt, aK, du, d, dv, by, bz, aL, g, dw, j, aM, dx, dy, aN int32
	var dz, bA, aO, aP, dA, H, bB, dB, ae, bC, aQ, aR, aS, I, dC, af int32
	var dD, dE, dF, dG, dH, J, dI, dJ, dK, dL, dM, z, ag, bD, bE, bF int32
	var dN, dO, dP, dQ, dR, dS, dT, aT, dU, dV, r, bG, K, ah, ai, dW int32
	var bH, dX, dY, L, dZ, aU, d0, aV, aj, d1, d2, bI, ak, bJ, d3, aW int32
	var d4, d5, aX, d6, bK, bL, bM, d7, bN, bO, bP, d8, d9, ea, eb, ec int32
	var ed, N, ee, ef, eg, bQ, eh, O, ei, bR, al, ej, bS, ek, bT, bU int32
	var bV, bW, s, el, bX, aY, am, em, bY, bZ, A, B, en, b0, eo, b1 int32
	var ep, eq, er, an, ao, ap, aq, es, et, eu, aZ, ev, C, D, P, Q int32
	var R, ew, b2, ex, ey, ez, eA, eB, ar, eC, eD, eE, eF, a0, a1, a2 int32
	var b3, eG, eH, eI, eJ, eK, eL, eM, a3, eN, eO, E, as, at, t, eP int32
	var b4, b5, eQ, eR, eS, eT, a4, eU, a5, eV, eW, b6, eX, b7, b8, eY int32
	var eZ, e0, e1, e2, e3, au, e4, e5, e6, b9, e7, a6, e8, av, aw, ax int32
	var ay, az, e9, ca, fa, fb, fc, fd, fe, ff, fg, cb, fh, fi, fj, fk int32
	var fl, fm, fn, cc, fo, fp, a7, fq, cd, ce, fr, fs, ft, fu, fv, fw int32
	var fx, cf, fy, fz, fA, fB, fC, fD, fE, a8, a9, ba, bb, aA, cg, fF int32
	var ch, S, u, F, T, U, fG, fH, fI, fJ, aB, bc, bd, fK, fL, fM int32
	var ci, fN, k, l, n, o, p, q, fO, fP, fQ, fR, fS, fT, V, fU int32
	var fV, fW int32
	var fX, cj, be, bf, bg, bh float64
	W = 0
	ck = m.G1
	if ck == 2 {
		goto s
	}
	f = l0
	c = l1
	bi = W
	e = W
	v = W
t:
	cu = m.G1
	if cu == 2 {
		goto u
	}
	h = W
v:
	cB = m.G1
	if cB != 0 {
		goto w
	}
	aC = c & 1
x:
	cC = m.G1
	if cC == 0 {
		goto y
	}
	X = aC
	Y = v
z:
	cI = m.G1
	bl = 0
	if base.B2i32(cI == bl)|base.B2i32(h == bl) != 0 {
		goto A
	}
	aD = f
B:
	cL = m.G1
	if cL == 0 {
		goto C
	}
	w = aD
	bm = X
	x = Y
D:
	cM = m.G1
	if cM == 0 {
		goto E
	}
	y = bm
F:
	cO = m.G1
	if cO == 0 {
		goto G
	}
H:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(h == 1) != 0 {
		goto I
	}
	Z = w
J:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(h == 2) != 0 {
		goto K
	}
	aK = Z
L:
	du = m.G1
	if du == 0 {
		goto M
	}
	d = aK
N:
	dv = m.G1
	if dv == 0 {
		goto O
	}
	aL = y
	g = x
P:
	dw = m.G1
	if dw == 0 {
		goto Q
	}
	j = aL
	aM = e
R:
	dx = m.G1
	if dx == 0 {
		goto S
	}
	aS = j
	I = aM
T:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(h == 3) != 0 {
		goto U
	}
	O = aS
V:
	ei = m.G1
	if ei == 0 {
		goto W
	}
	bR = O
	al = I
X:
	ej = m.G1
	if ej == 0 {
		goto Y
	}
	bV = bR
Z:
	bW = bV
	s = al
aa:
	el = m.G1
	if el == 0 {
		goto ab
	}
	aY = bW
	am = s
g:
	em = m.G1
	if em == 0 {
		goto ac
	}
	bZ = aY
ad:
	A = bZ
	B = am
b:
	en = m.G1
	if en == 0 {
		goto ae
	}
	an = c
	ao = A
	ap = B
	aq = g
af:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(h == 4) != 0 {
		goto ag
	}
	aZ = d
ah:
	ev = m.G1
	if ev == 0 {
		goto ai
	}
	C = aZ
	D = an
	P = ao
	Q = ap
	R = aq
f:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(h == 5) != 0 {
		goto aj
	}
	a6 = C
ak:
	e8 = m.G1
	if e8 == 0 {
		goto al
	}
	av = a6
	aw = D
	ax = P
	ay = Q
	az = R
h:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(h == 6) != 0 {
		goto am
	}
an:
	fE = m.G1
	if fE == 0 {
		goto ao
	}
	a8 = av
	a9 = aw
	ba = ax
	bb = ay
	aA = az
i:
	if aA != 0 {
		goto ap
	}
	cg = 28507740
aq:
	fF = m.G1
	if fF != 0 {
		goto ar
	}
	ch = cg
as:
	S = a8
	u = a9
	F = ch
	T = bb
	U = aA
c:
	fG = m.G1
	if fG == 0 {
		goto at
	}
	aB = S
	bc = u
	bd = F
au:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(h == 7) != 0 {
		goto av
	}
	ci = aB
aw:
	fN = m.G1
	if fN == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 20
	co = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(G)))
	cq = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f = cp
	c = ct
	bi = cq
	e = cr
	v = cs
	goto t
a:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = q
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(V))) = k
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = p
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 20
	m.StepsLeft = b
	return 0
u:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	h = cA
	goto v
w:
	aC = bi
	goto x
y:
	if aC == 0 {
		goto ay
	}
az:
	cF = base.B2i32(c == 1)
	if c == 1 {
		av = f
		aw = c
		ax = cF
		ay = e
		az = v
		goto h
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f+16)))
	cH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	X = cH
	Y = cG
	goto z
ay:
	cD = base.B2i32(c == 0)
	if c == 0 {
		C = f
		D = c
		P = cD
		Q = e
		R = v
		goto f
	}
	bj = c & 2
	if bj != 0 {
		C = f
		D = c
		P = bj
		Q = e
		R = v
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	cE = base.B2i32(bk&31 != 10)
	if bk&31 != 10 {
		w = f
		bm = cE
		x = v
		goto D
	}
	goto az
A:
	m.StepsLeft = b - 1
	cJ = Fn8624(m, f, X, Y, c, 3, 47)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		k = f
		l = c
		n = X
		o = e
		p = Y
		q = 0
		goto a
	}
	aD = cJ
	goto B
C:
	m.StepsLeft = b
	return aD
E:
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	y = cN&31 - 4
	goto F
G:
	switch y {
	case 0:
	default:
		C = w
		D = c
		P = y
		Q = e
		R = x
		goto f
	case 11:
		d = w
		goto N
	}
	goto H
I:
	m.StepsLeft = b - 1
	cQ = Fn8628(m, w)
	a = m.M
	b = m.StepsLeft
	bn = 1
	cR = m.G1
	if cR == bn {
		k = w
		l = c
		n = y
		o = e
		p = x
		q = bn
		goto a
	}
	Z = cQ
	goto J
K:
	bo = 0
	cT = m.G1
	if cT == 2 {
		goto aA
	}
	aE = Z
	aF = c
	cj = float64(0)
	bp = bo
aB:
	c1 = m.G1
	if c1 == 2 {
		goto aC
	}
	aG = bo
aD:
	c8 = m.G1
	if c8 == 0 {
		goto aE
	}
	ab = aE
	ac = aF
	bh = cj
	aI = bp
aF:
	db = m.G1
	bs = 0
	if base.B2i32(db == bs)|base.B2i32(aG == bs) != 0 {
		goto aG
	}
	i = ac
aH:
	de = m.G1
	if de == 0 {
		goto aI
	}
	aJ = ab
aJ:
	df = m.G1
	if df == 0 {
		goto aK
	}
aL:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(aG == 1) != 0 {
		goto aM
	}
d:
	dj = m.G1
	if dj == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dt = m.G1
	if dt == 1 {
		k = Z
		l = c
		n = y
		o = e
		p = x
		q = 2
		goto a
	}
	aK = bx
	goto L
aA:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 20
	cX = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(aa)))
	fX = *(*float64)(unsafe.Add(a, uint32(aa)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aE = cY
	aF = c0
	cj = fX
	bp = cZ
	goto aB
k:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = bw
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bu
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bv
	*(*float64)(unsafe.Add(a, uint32(ad)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = aI
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 20
	bx = 0
	goto j
aC:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	aG = c7
	goto aD
aE:
	c9 = m.G0
	aH = c9 - 16
	m.G0 = aH
	bq = 12
	be = *(*float64)(unsafe.Add(a, uint32(aE+bq)))
	bf = *(*float64)(unsafe.Add(a, uint32(aF+bq)))
	if base.F64_ne(bf, float64(0)) != 0 {
		goto aO
	}
	if base.F64_eq(be, float64(0)) != 0 {
		bg = math.Float64frombits(uint64(0x7ff8000000000000))
		goto l
	}
	bg = base.F64_mul(base.F64_mul(be, base.F64_copysign(float64(1), bf)), math.Float64frombits(uint64(0x7ff0000000000000)))
l:
	m.StepsLeft = b - 1
	br = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = br
	da = *(*int32)(unsafe.Add(a, _consts[45]))
	ab = br
	ac = da
	bh = bg
	aI = aH
	goto aF
aO:
	bg = base.F64_div(be, bf)
	goto l
aG:
	m.StepsLeft = b - 1
	dc = Fn5601(m, ab, ac, 4, 20)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		bu = ab
		bv = ac
		bw = 0
		goto k
	}
	i = dc
	goto aH
aI:
	*(*float64)(unsafe.Add(a, uint32(i+12))) = bh
	aJ = base.B2i32(i == 0)
	goto aJ
aK:
	if aJ != 0 {
		goto d
	}
	if i&3 != 0 {
		goto d
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if dg&8 != 0 {
		goto d
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn10560(m, i)
	a = m.M
	b = m.StepsLeft
	bt = 1
	di = m.G1
	if di == bt {
		bu = aJ
		bv = i
		bw = bt
		goto k
	}
	goto d
aN:
	m.G0 = aI + 16
	bx = i
	goto j
M:
	m.StepsLeft = b
	return aK
O:
	by = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bz = base.B2i32(by == 1)
	if by == 1 {
		av = d
		aw = c
		ax = bz
		ay = e
		az = x
		goto h
	}
	aL = bz
	g = d & 1
	goto P
Q:
	if g != 0 {
		aY = aL
		am = e
		goto g
	}
	j = d & 2
	aM = base.B2i32(d == 0)
	goto R
S:
	if aM != 0 {
		goto m
	}
	if j != 0 {
		goto m
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = dy&31 - 10
	switch aN {
	case 0:
		aY = j
		am = aN
		goto g
	default:
	case 5:
		bR = j
		al = aN
		goto X
	}
m:
	dz = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	bA = dz & 32
	if bA != 0 {
		aQ = j
		aR = bA
		goto n
	}
	aO = 0
	aP = base.B2i32(d == aO)
	dA = base.B2i32(aP == base.B2i32(j == aO))
	if aP == base.B2i32(j == aO) {
		A = dA
		B = aP
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bB = *(*int32)(unsafe.Add(a, _consts[13]))
	dB = base.B2i32(H == bB)
	if H == bB {
		aQ = H
		aR = dB
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, _consts[77]))
	bC = base.B2i32(ae == H)
	if ae == H {
		A = bC
		B = ae
		goto b
	}
	aQ = bC
	aR = ae
n:
	aS = aQ
	I = aR
	goto T
U:
	af = 0
	dD = m.G1
	if dD == 2 {
		goto aP
	}
	z = d
	ag = 3
	bD = af
	bE = af
	bF = af
aQ:
	dN = m.G1
	if dN == 2 {
		goto aR
	}
	aT = af
aS:
	dU = m.G1
	if dU == 0 {
		goto aT
	}
	K = bD
	ah = bE
	ai = bF
aU:
	dW = m.G1
	bH = 0
	if base.B2i32(dW == bH)|base.B2i32(aT == bH) != 0 {
		goto aV
	}
	L = ah
aW:
	dZ = m.G1
	if dZ != 0 {
		goto aX
	}
	aU = base.B2i32(L == 0)
aY:
	d0 = m.G1
	if d0 == 0 {
		goto aZ
	}
	bJ = L
a0:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(aT == 1) != 0 {
		goto a1
	}
	aX = z
a2:
	d6 = m.G1
	if d6 != 0 {
		goto a3
	}
	if aX&-3 != 0 {
		goto a4
	}
	bK = 0
a5:
	bL = bK
a6:
	bM = bL
a7:
	d7 = m.G1
	if d7 == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eh = m.G1
	if eh == 1 {
		k = d
		l = c
		n = aS
		o = I
		p = g
		q = 3
		goto a
	}
	O = bQ
	goto V
aP:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 20
	dH = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(J)))
	dJ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(J)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	z = dI
	ag = dM
	bD = dJ
	bE = dK
	bF = dL
	goto aQ
p:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bP
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(N))) = z
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = bO
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 20
	bQ = 0
	goto o
aR:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	aT = dT
	goto aS
aT:
	dV = m.G0
	r = dV - 32
	m.G0 = r
	bG = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = bG
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 303130
	K = r
	ah = bG
	ai = r + 8
	goto aU
aV:
	m.StepsLeft = b - 1
	dX = Fn10833(m, ah, z, 140, ai)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		bN = ah
		bO = ai
		bP = 0
		goto p
	}
	L = dX
	goto aW
aX:
	aU = ai
	goto aY
aZ:
	if aU != 0 {
		ak = L
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if aV == 0 {
		ak = aV
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if d1&15 != 1 {
		ak = aj
		goto e
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	if d2 != 3678 {
		ak = aj
		goto e
	}
	if z == ag {
		goto a9
	}
	bI = 0
ba:
	bM = bI
	goto a7
e:
	*(*int32)(unsafe.Add(a, uint32(K))) = ag
	bJ = ak
	goto a0
a9:
	bI = 6
	goto ba
a1:
	aW = 1
	m.StepsLeft = b - 1
	d4 = Fn10834(m, z, 140, aW, K)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == aW {
		bN = bJ
		bO = aU
		bP = aW
		goto p
	}
	aX = d4
	goto a2
a3:
	bL = aX
	goto a6
a4:
	bK = 6
	goto a5
a8:
	m.G0 = K + 32
	bQ = bM
	goto o
W:
	if O != 0 {
		bW = O
		s = I
		goto aa
	}
	A = O
	B = I
	goto b
Y:
	bS = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ek = base.B2i32(bS != 3)
	if bS != 3 {
		A = ek
		B = al
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bU = base.B2i32(bT != 3)
	if bT != 3 {
		A = bU
		B = al
		goto b
	}
	bV = bU
	goto Z
ab:
	if d == 0 {
		goto bb
	}
	if d&2 == 0 {
		S = d
		u = c
		F = d + 4
		T = s
		U = g
		goto c
	}
bb:
	bX = 28506244
	switch d {
	case 0:
		S = d
		u = c
		F = bX
		T = s
		U = g
		goto c
	default:
		a8 = d
		a9 = c
		ba = bX
		bb = s
		aA = g
		goto i
	case 2:
		goto bc
	case 6:
	}
	S = d
	u = c
	F = 28506240
	T = s
	U = g
	goto c
bc:
	S = d
	u = c
	F = 28506236
	T = s
	U = g
	goto c
ac:
	bY = base.B2i32(d == 3)
	if d == 3 {
		a8 = d
		a9 = c
		ba = bY
		bb = am
		aA = g
		goto i
	}
	bZ = bY
	goto ad
ae:
	b0 = 12
	eo = *(*int32)(unsafe.Add(a, uint32(d+b0)))
	b1 = 16
	ep = *(*int32)(unsafe.Add(a, uint32(d+b1)))
	eq = *(*int32)(unsafe.Add(a, uint32(c+b0)))
	er = *(*int32)(unsafe.Add(a, uint32(c+b1)))
	an = er
	ao = eo
	ap = eq
	aq = ep
	goto af
ag:
	m.StepsLeft = b - 1
	et = Fn8624(m, d, ao, aq, ap, an, 47)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		k = d
		l = an
		n = ao
		o = ap
		p = aq
		q = 4
		goto a
	}
	aZ = et
	goto ah
ai:
	m.StepsLeft = b
	return aZ
aj:
	b2 = 0
	ex = m.G1
	if ex == 2 {
		goto bd
	}
	a0 = C
	a1 = D
	a2 = 47
	b3 = b2
be:
	eG = m.G1
	if eG == 2 {
		goto bf
	}
	a3 = b2
bg:
	eN = m.G1
	if eN == 0 {
		goto bh
	}
	as = a0
	at = a1
	t = b3
bi:
	eP = m.G1
	b4 = 0
	if base.B2i32(eP == b4)|base.B2i32(a3 == b4) != 0 {
		goto bj
	}
bk:
	eR = m.G1
	if eR == 0 {
		goto bl
	}
	a4 = as
bm:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(a3 == 1) != 0 {
		goto bn
	}
	b6 = at
bo:
	eX = m.G1
	if eX == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	e7 = m.G1
	if e7 == 1 {
		k = C
		l = D
		n = P
		o = Q
		p = R
		q = 5
		goto a
	}
	a6 = b9
	goto ak
bd:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 16
	eB = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(ar)))
	eD = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	a0 = eC
	a1 = eD
	a2 = eE
	b3 = eF
	goto be
r:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = b8
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(au))) = b7
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = t
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 16
	b9 = 0
	goto q
bf:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	a3 = eM
	goto bg
bh:
	eO = m.G0
	E = eO - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = a0
	as = E + 12
	at = E + 8
	t = E
	goto bi
bj:
	b5 = 1
	m.StepsLeft = b - 1
	Fn7386(m, as, at, b5)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == b5 {
		b7 = as
		b8 = 0
		goto r
	}
	goto bk
bl:
	eS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a4 = eT
	goto bm
bn:
	a5 = 1
	m.StepsLeft = b - 1
	eV = Fn10834(m, a4, a2, a5, t)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == a5 {
		b7 = a4
		b8 = a5
		goto r
	}
	b6 = eV
	goto bo
bp:
	m.G0 = t + 16
	b9 = b6
	goto q
al:
	m.StepsLeft = b
	return a6
am:
	ca = 0
	fa = m.G1
	if fa == 2 {
		goto bq
	}
	cb = ca
br:
	fh = m.G1
	if fh == 2 {
		goto bs
	}
	cc = ca
bt:
	fo = m.G1
	if fo == 0 {
		goto bu
	}
	a7 = cb
bv:
	fq = m.G1
	cd = 0
	if base.B2i32(fq == cd)|base.B2i32(cc == cd) != 0 {
		goto bw
	}
bx:
	fs = m.G1
	if fs == 0 {
		goto by
	}
bz:
	fD = m.G1
	if fD == 1 {
		k = av
		l = aw
		n = ax
		o = ay
		p = az
		q = 6
		goto a
	}
	goto an
bq:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	cb = fg
	goto br
bA:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = ce
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	cf = 4
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + cf
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = a7
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + cf
	goto bz
bs:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	cc = fn
	goto bt
bu:
	fp = *(*int32)(unsafe.Add(a, _consts[75]))
	a7 = fp
	goto bv
bw:
	ce = 0
	m.StepsLeft = b - 1
	Fn5036(m, a7, 25341776, ce)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		goto bA
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	cg = 28506172
	goto aq
ar:
	ch = ba
	goto as
at:
	fH = *(*int32)(unsafe.Add(a, uint32(F)))
	fI = *(*int32)(unsafe.Add(a, uint32(u+16)))
	fJ = *(*int32)(unsafe.Add(a, uint32(u+12)))
	aB = fH
	bc = fJ
	bd = fI
	goto au
av:
	m.StepsLeft = b - 1
	fL = Fn8620(m, aB, bd, bc)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		k = aB
		l = bc
		n = bd
		o = T
		p = U
		q = 7
		goto a
	}
	ci = fL
	goto aw
ax:
	m.StepsLeft = b
	return ci
}
func Fn8744(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cF, cG, cH, cI, cJ, x, cK, cL, cM, cN, cO, cP, cQ, cR, d int32
	var f, aN, bs, bt, bu, S, u, cS, cT, cU, cV, cW, cX, cY, g, cZ int32
	var c0, aO, c1, al, e, C, c2, K, c3, bv, c4, c5, aP, c6, am, bw int32
	var bx, y, an, z, c7, by, bz, ao, ap, c8, bA, T, c9, da, db, dc int32
	var dd, D, de, df, dg, dh, di, dj, dk, aQ, U, aR, bB, bC, aq, ar int32
	var dl, dm, dn, do, dp, dq, dr, as, ds, dt, bD, at, au, du, dv, av int32
	var dw, bE, bF, dx, dy, V, dz, bG, aw, dA, bH, dB, bI, dC, E, dD int32
	var bJ, dE, bK, aS, aT, dF, dG, dH, aU, dI, aV, aW, aX, aY, aZ, dJ int32
	var dK, dL, dM, dN, dO, F, dP, dQ, dR, bL, dS, bM, bN, ax, dT, bO int32
	var bP, a0, ay, az, dU, dV, bQ, dW, i, dX, aA, dY, aB, dZ, a1, bR int32
	var d0, bS, d1, d2, L, d3, G, d4, d5, d6, d7, bT, d8, d9, a2, ea int32
	var bU, eb, a3, ec, ed, bV, N, ee, ef, bW, eg, eh, bX, bY, a4, ei int32
	var ej, a5, ek, aC, aD, el, em, en, c, eo, ep, eq, er, j, O, h int32
	var es, et, eu, ev, ew, ex, ey, ez, bZ, eA, eB, v, eC, eD, W, a6 int32
	var eE, eF, eG, eH, X, b0, a7, eI, eJ, Y, a8, eK, eL, eM, eN, eO int32
	var b1, eP, eQ, eR, eS, eT, eU, eV, eW, eX, aE, eY, a9, b2, eZ, b3 int32
	var e0, ba, w, e1, b4, e2, e3, e4, e5, e6, b5, e7, e8, H, b6, e9 int32
	var fa, fb, fc, fd, fe, ff, b7, fg, fh, bb, fi, fj, bc, fk, b8, b9 int32
	var fl, fm, ca, cb, fn, fo, fp, fq, fr, fs, ft, cc, fu, fv, fw, cd int32
	var fx, k, fy, aF, fz, bd, be, fA, fB, bf, fC, fD, I, fE, ce, fF int32
	var fG, fH, fI, fJ, cf, fK, fL, P, Q, fM, fN, fO, fP, fQ, fR, fS int32
	var cg, fT, ch, fU, fV, ci, fW, fX, fY, fZ, f0, f1, f2, f3, cj, f4 int32
	var f5, f6, f7, f8, f9, ga, Z, aa, ab, R, ac, ad, gb, aG, gc, gd int32
	var ge, gf, gg, aH, gh, gi, gj, gk, bg, ck, cl, cm, gl, gm, gn, gp int32
	var gq, gr, gs, cn, gt, gu, bh, ae, gv, J, gw, gx, gy, gz, gA, gB int32
	var co, gC, gD, bi, gE, cp, gF, bj, gG, aI, bk, bl, bm, gH, cq, cr int32
	var gI, gJ, gK, gL, gM, gN, gO, gP, aJ, gQ, gR, gS, gT, gU, aK, af int32
	var ag, ah, ai, aj, ak, gV, gW, aL, gX, gY, gZ, cs, ct, bn, cu, cv int32
	var cw, cx, g0, bo, g1, cy, g2, g3, g4, g5, g6, cz, g7, g8, bp, cA int32
	var g9, ha, hb, hc, hd, he, hf, cB, hg, hh, aM, hi, bq, br, hj, cC int32
	var hk, hl, hm, hn, ho, hp, hq, hr, cD, hs, ht, hu, hv, hw, l, n int32
	var o, p, q, r, s, t, hx, hy, hz, hA, hB, hC, A, hD, hE, hF int32
	var cE, hG, hH int64
	B = 0
	cF = m.G1
	if cF == 2 {
		goto v
	}
	d = l0
	f = l1
	aN = B
	bs = B
	bt = B
	bu = B
	S = B
	u = B
w:
	cS = m.G1
	if cS == 2 {
		goto x
	}
	g = B
y:
	cZ = m.G1
	if cZ == 0 {
		goto z
	}
	al = bs
	e = bt
	C = bu
A:
	c2 = m.G1
	if c2 == 0 {
		goto B
	}
	y = aN
	an = al
	z = S
C:
	c7 = m.G1
	if c7 == 0 {
		goto D
	}
	ao = an
	ap = C
E:
	c8 = m.G1
	bA = 0
	if base.B2i32(c8 == bA)|base.B2i32(g == bA) != 0 {
		goto F
	}
	bM = ap
G:
	bN = ao
	ax = bM
H:
	dT = m.G1
	if dT == 0 {
		goto I
	}
	a0 = y
	ay = bN
	az = ax
J:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(g == 1) != 0 {
		goto K
	}
	i = az
L:
	dX = m.G1
	if dX != 0 {
		goto M
	}
	aA = base.B2i32(i != -1)
N:
	dY = m.G1
	if dY == 0 {
		goto O
	}
	aC = aA
	aD = ay
P:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(g == 2) != 0 {
		goto Q
	}
	c = aD
R:
	eo = m.G1
	if eo == 0 {
		goto S
	}
	j = aC
	O = z
	h = u
T:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(g == 3) != 0 {
		goto U
	}
V:
	eX = m.G1
	if eX == 0 {
		goto W
	}
	ba = j
	w = O
X:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(g == 4) != 0 {
		goto Y
	}
	k = ba
Z:
	fy = m.G1
	if fy == 0 {
		goto aa
	}
	aF = f
ab:
	fz = m.G1
	if fz == 0 {
		goto ac
	}
	be = aF
ad:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(g == 5) != 0 {
		goto ae
	}
af:
	bf = be
j:
	fC = m.G1
	if fC == 0 {
		goto ag
	}
	I = bf
ah:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(g == 6) != 0 {
		goto ai
	}
aj:
	f8 = m.G1
	if f8 == 0 {
		goto ak
	}
al:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(g == 7) != 0 {
		goto am
	}
an:
	Z = d
	aa = I
	ab = k
	R = c
	ac = w
	ad = h
d:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(g == 8) != 0 {
		goto ao
	}
ap:
	gU = m.G1
	if gU == 0 {
		goto aq
	}
	aK = Z
	af = aa
	ag = ab
	ah = R
	ai = i
	aj = ac
	ak = ad
e:
	gV = m.G1
	if gV == 0 {
		goto ar
	}
	aL = aK
as:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(g == 9) != 0 {
		goto at
	}
au:
	gZ = m.G1
	if gZ == 0 {
		goto av
	}
	cs = aL
	ct = af
	bn = ag
	cu = ah
	cv = ai
	cw = aj
	cx = ak
aw:
	g0 = m.G1
	if g0 != 0 {
		goto ax
	}
	bo = bn << 1
ay:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(g == 10) != 0 {
		goto az
	}
aA:
	hw = m.G1
	if hw == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 32
	cJ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(x)))
	cL = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(x)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+28))
	cR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	d = cK
	f = cR
	aN = cL
	bs = cM
	bt = cN
	bu = cO
	S = cP
	u = cQ
	goto w
a:
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = t
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 4
	hC = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(A))) = l
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = s
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 32
	m.StepsLeft = b
	return 0
x:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	g = cY
	goto y
z:
	c0 = m.G0
	aO = c0 - 32
	m.G0 = aO
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	al = base.B2i32(c1&2 == 0)
	e = aO
	C = aO
	goto A
B:
	if al != 0 {
		aK = d
		af = f
		ag = aN
		ah = al
		ai = C
		aj = S
		ak = u
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+12)))
	c3 = base.B2i32(K == 0)
	if K == 0 {
		aK = d
		af = f
		ag = c3
		ah = K
		ai = C
		aj = S
		ak = u
		goto e
	}
	bv = K + 16
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if c4&32 != 0 {
		goto aC
	}
	aP = bv
aD:
	if aP == 0 {
		aK = d
		af = f
		ag = aP
		ah = K
		ai = C
		aj = S
		ak = u
		goto e
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d+32)))
	am = c6 + 1
	bw = 4
	if bw < am {
		goto aE
	}
	bx = bw
aF:
	y = bx
	an = am
	z = base.B2i32(127 < am)
	goto C
aC:
	c5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	aP = c5
	goto aD
aE:
	bx = am
	goto aF
D:
	if z == 0 {
		goto aG
	}
	if 536870912 <= uint32(an) {
		cs = d
		ct = f
		bn = y
		cu = an
		cv = C
		cw = z
		cx = u
		goto aw
	}
	ao = y << 3
	ap = e + 28
	goto E
aG:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	by = (y<<3 + 15) & -16
	bz = C - by
	m.G0 = bz
	bN = by
	ax = bz
	goto H
F:
	T = 0
	c9 = m.G1
	if c9 == 2 {
		goto aH
	}
	aQ = ap
	U = ao
	aR = 1
	bB = T
	bC = T
	aq = T
	ar = T
aI:
	dl = m.G1
	if dl == 2 {
		goto aJ
	}
	as = T
aK:
	ds = m.G1
	if ds == 0 {
		goto aL
	}
	at = bB
	au = bC
aM:
	du = m.G1
	if du == 0 {
		goto aN
	}
	av = aQ
aO:
	dw = m.G1
	bE = 0
	if base.B2i32(dw == bE)|base.B2i32(as == bE) != 0 {
		goto aP
	}
aQ:
	dy = m.G1
	if dy == 0 {
		goto aR
	}
	V = av
aS:
	dz = m.G1
	if dz == 0 {
		goto aT
	}
	aw = at
aU:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(as == 1) != 0 {
		goto aV
	}
	E = aw
aW:
	dD = m.G1
	if dD == 0 {
		goto aX
	}
	aS = aq
	aT = ar
aY:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(as == 2) != 0 {
		goto aZ
	}
	aU = V
a0:
	dI = m.G1
	if dI == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dS = m.G1
	if dS == 1 {
		l = d
		n = f
		o = y
		p = ao
		q = ap
		r = z
		s = u
		t = 0
		goto a
	}
	bM = bL
	goto G
aH:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 28
	dd = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(D)))
	df = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(D)+16))
	di = *(*int32)(unsafe.Add(a, uint32(D)+20))
	dj = *(*int32)(unsafe.Add(a, uint32(D)+24))
	dk = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aQ = de
	U = dk
	aR = df
	bB = dg
	bC = dh
	aq = di
	ar = dj
	goto aI
f:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = aZ
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aV
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = aX
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = aY
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 28
	bL = 0
	goto k
aJ:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	as = dr
	goto aK
aL:
	dt = m.G0
	bD = dt - 16
	m.G0 = bD
	at = base.B2i32(0 <= U)
	au = bD
	goto aM
aN:
	if at != 0 {
		V = aQ
		goto aS
	}
	dv = *(*int32)(unsafe.Add(a, _consts[14]))
	av = dv
	goto aO
aP:
	bF = 0
	m.StepsLeft = b - 1
	Fn5036(m, av, 25356664, bF)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		aV = av
		aW = at
		aX = aq
		aY = ar
		aZ = bF
		goto f
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	m.StepsLeft = b - 1
	bG = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bG
	aw = bG
	goto aU
aV:
	bH = 0
	m.StepsLeft = b - 1
	dB = Fn5598(m, aw, bH, 32794, 1610612736, bH, 16)
	a = m.M
	b = m.StepsLeft
	bI = 1
	dC = m.G1
	if dC == bI {
		aV = V
		aW = aw
		aX = aq
		aY = ar
		aZ = bI
		goto f
	}
	E = dB
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5608(m, E)
	a = m.M
	b = m.StepsLeft
	bJ = E + 12
	dE = 0
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(dE)
	bK = E + 4
	*(*int64)(unsafe.Add(a, uint32(bK))) = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = E
	aS = bJ
	aT = bK
	goto aY
aZ:
	m.StepsLeft = b - 1
	dG = Fn5775(m, U)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		aV = V
		aW = E
		aX = aS
		aY = aT
		aZ = 2
		goto f
	}
	aU = dG
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(E+8))) = U
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(aR)
	m.G0 = au + 16
	bL = aU
	goto k
I:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ax
	bO = 2
	bP = y << (uint(bO) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ax + bP
	a0 = bP
	ay = bO
	az = e + 12
	goto J
K:
	m.StepsLeft = b - 1
	dV = Fn8735(m, d, f, 4198, 0, az)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	dW = m.G1
	if dW == bQ {
		l = d
		n = f
		o = a0
		p = ay
		q = az
		r = z
		s = u
		t = bQ
		goto a
	}
	i = dV
	goto L
M:
	aA = a0
	goto N
O:
	if aA == 0 {
		goto a2
	}
	d2 = m.G0
	L = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(d2-16)+12)) = L
	d3 = *(*int32)(unsafe.Add(a, uint32(L+8)))
	G = d3
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if d4 != 0 {
		goto a4
	}
a5:
	d6 = *(*int32)(unsafe.Add(a, uint32(G+16)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if d7&2147418113 == 1717960705 {
		goto a6
	}
	bT = G + 28
	d8 = *(*int32)(unsafe.Add(a, uint32(L)))
	d9 = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if uint32(bT) < uint32(d8+d9<<2) {
		G = bT
		goto a3
	}
g:
	bX = L + 68
a7:
	bY = 2
	a4 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if a4 == 0 {
		a5 = bY
		goto l
	}
	ei = *(*int32)(unsafe.Add(a, uint32(a4)))
	if ei&126976 != 8192 {
		a5 = bY
		goto l
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	a5 = ej
l:
	ek = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aC = ek
	aD = a5
	goto P
a2:
	aB = e + 28
	dZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if dZ == 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(aB))) = bR
	if a1 == bR {
		goto m
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	bS = a1 + 4
	d1 = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int64)(unsafe.Add(a, uint32(bS))) = 0
	m.StepsLeft = b - 1
	Fn5800(m, d1, d0)
	a = m.M
	b = m.StepsLeft
m:
	Z = aB
	aa = f
	ab = aA
	R = ay
	ac = z
	ad = u
	goto d
n:
	bX = N - 8
	goto a7
h:
	ee = *(*int32)(unsafe.Add(a, uint32(L - -64)))
	if ee == N {
		goto g
	}
	ef = *(*int32)(unsafe.Add(a, uint32(N)))
	bW = 5
	if ef&bW != bW {
		goto n
	}
	eg = *(*int32)(unsafe.Add(a, uint32(N+4)))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+1)))
	if eh&1 == 0 {
		goto n
	}
	goto g
a6:
	ed = *(*int32)(unsafe.Add(a, uint32(G+8)))
	bV = *(*int32)(unsafe.Add(a, uint32(ed+4)))
	if bV == 0 {
		goto g
	}
	N = bV
	goto h
a8:
	a2 = *(*int32)(unsafe.Add(a, uint32(G+16)))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if ea&2 != 0 {
		N = a2
		goto h
	}
	bU = a2
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bU-4)))
	a3 = eb & -4
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if ec&2 == 0 {
		bU = a3
		goto a9
	}
	N = a3
	goto h
a4:
	d5 = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if d5 != 0 {
		goto a8
	}
	goto a5
Q:
	m.StepsLeft = b - 1
	em = Fn8728(m, aD, aC)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		l = d
		n = f
		o = aC
		p = aD
		q = i
		r = z
		s = u
		t = 2
		goto a
	}
	c = em
	goto R
S:
	ep = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eq = *(*int32)(unsafe.Add(a, uint32(e)+24))
	er = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = er
	O = ep
	h = eq
	goto T
U:
	et = m.G1
	if et == 2 {
		goto ba
	}
	bZ = 0
bb:
	eA = m.G1
	if eA == 0 {
		goto bc
	}
bd:
	eO = m.G1
	b1 = 0
	if base.B2i32(eO == b1)|base.B2i32(bZ == b1) != 0 {
		goto be
	}
bf:
	eQ = m.G1
	if eQ == 0 {
		goto bg
	}
o:
	eW = m.G1
	if eW == 1 {
		l = d
		n = f
		o = j
		p = c
		q = i
		r = O
		s = h
		t = 3
		goto a
	}
	goto V
bh:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	goto o
ba:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	bZ = ez
	goto bb
bc:
	eB = m.G0
	v = eB - 16
	m.G0 = v
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eC&32 != 0 {
		goto bi
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if j<<1 <= eH {
		goto bj
	}
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = cE
	*(*int64)(unsafe.Add(a, uint32(v))) = cE
	m.StepsLeft = b - 1
	eJ = Fn8951(m, v, j)
	a = m.M
	b = m.StepsLeft
	if eJ != 0 {
		goto p
	}
	Y = j << 2
	if Y == 0 {
		goto q
	}
	a8 = 0
	eK = base.B2i32(Y == a8)
	if eK == a8 {
		goto bk
	}
bl:
	if Y == a8 {
		goto q
	}
	eM = *(*int32)(unsafe.Add(a, uint32(v)+12))
	base.MemoryCopy(m, eM, h, Y)
q:
	hG = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(c+44))) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(c+36))) = hH
	eN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = eN | 8192
b:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = j
	m.G0 = v + 16
	goto o
p:
	goto bd
bi:
	m.StepsLeft = b - 1
	eD = Fn8951(m, c+36, j)
	a = m.M
	b = m.StepsLeft
	if eD != 0 {
		goto p
	}
	W = j << 2
	if W == 0 {
		goto b
	}
	a6 = 0
	eE = base.B2i32(W == a6)
	if eE == a6 {
		goto bm
	}
bn:
	if W == a6 {
		goto b
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c+48)))
	base.MemoryCopy(m, eG, h, W)
	goto b
bm:
	eF = *(*int32)(unsafe.Add(a, uint32(c+44)))
	base.MemoryCopy(m, eF, O, W)
	goto bn
bj:
	X = j << 2
	if X == 0 {
		goto b
	}
	b0 = c + 36
	a7 = 0
	eI = base.B2i32(X == a7)
	if eI == a7 {
		goto bo
	}
bp:
	if X == a7 {
		goto b
	}
	base.MemoryCopy(m, b0+j<<2, h, X)
	goto b
bo:
	base.MemoryCopy(m, b0, O, X)
	goto bp
bk:
	eL = *(*int32)(unsafe.Add(a, uint32(v)+8))
	base.MemoryCopy(m, eL, O, Y)
	goto bl
be:
	m.StepsLeft = b - 1
	Fn5587(m)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		goto bh
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aE = e + 28
	eY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if eY == 0 {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(aE))) = b2
	if a9 == b2 {
		goto r
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(a9+8)))
	b3 = a9 + 4
	e0 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int64)(unsafe.Add(a, uint32(b3))) = 0
	m.StepsLeft = b - 1
	Fn5800(m, e0, eZ)
	a = m.M
	b = m.StepsLeft
r:
	ba = aE
	w = c + 12
	goto X
Y:
	b4 = 0
	e2 = m.G1
	if e2 == 2 {
		goto bq
	}
	H = f
	b6 = b4
br:
	e9 = m.G1
	if e9 == 2 {
		goto bs
	}
	b7 = b4
bt:
	fg = m.G1
	if fg == 0 {
		goto bu
	}
	bb = b6
bv:
	fi = m.G1
	if fi == 0 {
		goto bw
	}
	bc = bb
bx:
	fk = m.G1
	b8 = 0
	if base.B2i32(fk == b8)|base.B2i32(b7 == b8) != 0 {
		goto by
	}
	ca = H
bz:
	cb = ca
bA:
	fn = m.G1
	if fn == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	fx = m.G1
	if fx == 1 {
		l = d
		n = f
		o = ba
		p = c
		q = i
		r = w
		s = h
		t = 4
		goto a
	}
	k = cd
	goto Z
bq:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 8
	e6 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(b5)))
	e8 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	H = e7
	b6 = e8
	goto br
bC:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = 0
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = H
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = bc
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 8
	cd = 0
	goto s
bs:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	b7 = ff
	goto bt
bu:
	fh = *(*int32)(unsafe.Add(a, uint32(H)))
	bb = base.B2i32(fh&18432 == 2048)
	goto bv
bw:
	if bb != 0 {
		cb = H
		goto bA
	}
	m.StepsLeft = b - 1
	fj = Fn7579(m, H)
	a = m.M
	b = m.StepsLeft
	bc = fj
	goto bx
by:
	b9 = 1
	m.StepsLeft = b - 1
	fl = Fn9480(m, bc, H, b9)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == b9 {
		goto bC
	}
	ca = fl
	goto bz
bB:
	cd = cb
	goto s
aa:
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	aF = base.B2i32(k == 0)
	goto ab
ac:
	if aF != 0 {
		bf = aF
		goto j
	}
	bd = k & 3
	if bd != 0 {
		bf = bd
		goto j
	}
	be = bd
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5606(m, c, k)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		l = d
		n = be
		o = k
		p = c
		q = i
		r = w
		s = h
		t = 5
		goto a
	}
	goto af
ag:
	fD = *(*int32)(unsafe.Add(a, _consts[78]))
	I = fD
	goto ah
ai:
	ce = 0
	fF = m.G1
	if fF == 2 {
		goto bD
	}
	P = c
	Q = I
bE:
	fM = m.G1
	if fM == 2 {
		goto bF
	}
	cg = ce
bG:
	fT = m.G1
	if fT != 0 {
		goto bH
	}
	ch = base.B2i32(P == 0)
bI:
	fU = m.G1
	if fU == 0 {
		goto bJ
	}
bK:
	fV = m.G1
	ci = 0
	if base.B2i32(fV == ci)|base.B2i32(cg == ci) != 0 {
		goto bL
	}
c:
	fX = m.G1
	if fX == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	f7 = m.G1
	if f7 == 1 {
		l = d
		n = I
		o = k
		p = c
		q = i
		r = w
		s = h
		t = 6
		goto a
	}
	goto aj
bD:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 8
	fJ = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(cf)))
	fL = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	P = fK
	Q = fL
	goto bE
bM:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = 0
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = P
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = Q
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 8
	goto t
bF:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	cg = fS
	goto bG
bH:
	ch = ce
	goto bI
bJ:
	if ch != 0 {
		goto c
	}
	if P&3 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(P+4))) = Q
	if Q == 0 {
		goto c
	}
	if Q&3 != 0 {
		goto c
	}
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn5606(m, P, Q)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		goto bM
	}
	goto c
ak:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = d
	if d == 0 {
		Z = d
		aa = I
		ab = k
		R = c
		ac = w
		ad = h
		goto d
	}
	if d&3 != 0 {
		Z = d
		aa = I
		ab = k
		R = c
		ac = w
		ad = h
		goto d
	}
	goto al
am:
	m.StepsLeft = b - 1
	Fn5606(m, c, d)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		l = d
		n = I
		o = k
		p = c
		q = i
		r = w
		s = h
		t = 7
		goto a
	}
	goto an
ao:
	aG = 0
	gc = m.G1
	if gc == 2 {
		goto bN
	}
	bg = R
	ck = aG
	cl = aG
	cm = aG
bO:
	gl = m.G1
	if gl == 2 {
		goto bP
	}
	cn = aG
bQ:
	gt = m.G1
	if gt == 0 {
		goto bR
	}
	bk = ck
	bl = cl
	bm = cm
bS:
	gH = m.G1
	cq = 0
	if base.B2i32(gH == cq)|base.B2i32(cn == cq) != 0 {
		goto bT
	}
bU:
	gJ = m.G1
	if gJ == 0 {
		goto bV
	}
u:
	gT = m.G1
	if gT == 1 {
		l = Z
		n = aa
		o = ab
		p = R
		q = i
		r = ac
		s = ad
		t = 8
		goto a
	}
	goto ap
bN:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 16
	gg = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(aH)))
	gi = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	bg = gh
	ck = gi
	cl = gk
	cm = gj
	goto bO
bW:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = 0
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bg
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bl
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 16
	goto u
bP:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	cn = gs
	goto bQ
bR:
	gu = m.G0
	bh = gu - 16
	m.G0 = bh
	ae = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = ae
	gv = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	J = gv
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = *(*int32)(unsafe.Add(a, uint32(J)))
	if gw != 0 {
		goto bY
	}
bZ:
	gy = *(*int32)(unsafe.Add(a, uint32(J+16)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	if gz&2147418113 == 1717960705 {
		goto b0
	}
	co = J + 28
	gC = *(*int32)(unsafe.Add(a, uint32(ae)))
	gD = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if uint32(co) < uint32(gC+gD<<2) {
		J = co
		goto bX
	}
	aI = 0
i:
	bk = aI
	bl = ae
	bm = bh
	goto bS
b1:
	bi = *(*int32)(unsafe.Add(a, uint32(J+16)))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if gE&2 != 0 {
		aI = bi
		goto i
	}
	cp = bi
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gF = *(*int32)(unsafe.Add(a, uint32(cp-4)))
	bj = gF & -4
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if gG&2 == 0 {
		cp = bj
		goto b2
	}
	aI = bj
	goto i
bY:
	gx = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if gx != 0 {
		goto b1
	}
	goto bZ
b0:
	gA = *(*int32)(unsafe.Add(a, uint32(J+8)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA+4)))
	aI = gB
	goto i
bT:
	cr = 1
	m.StepsLeft = b - 1
	Fn10875(m, bl, bk, cr, bg)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == cr {
		goto bW
	}
	goto bU
bV:
	m.G0 = bm + 16
	goto u
aq:
	m.G0 = e + 32
	m.StepsLeft = b
	return base.B2i32(i != -1)
ar:
	gW = *(*int32)(unsafe.Add(a, _consts[57]))
	aL = gW
	goto as
at:
	m.StepsLeft = b - 1
	Fn5036(m, aL, 25221460, 0)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		l = aL
		n = af
		o = ag
		p = ah
		q = ai
		r = aj
		s = ak
		t = 9
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	bo = cs
	goto ay
az:
	cy = 0
	g2 = m.G1
	if g2 == 2 {
		goto b3
	}
	bp = bo
	cA = cy
b4:
	g9 = m.G1
	if g9 == 2 {
		goto b5
	}
	cB = cy
b6:
	hg = m.G1
	if hg == 0 {
		goto b7
	}
	bq = bp
	br = cA
b8:
	hj = m.G1
	cC = 0
	if base.B2i32(hj == cC)|base.B2i32(cB == cC) != 0 {
		goto b9
	}
ca:
	hl = m.G1
	if hl == 0 {
		goto cb
	}
cc:
	hv = m.G1
	if hv == 1 {
		l = bo
		n = ct
		o = bn
		p = cu
		q = cv
		r = cw
		s = cx
		t = 10
		goto a
	}
	goto aA
b3:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 8
	g6 = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(cz)))
	g8 = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	bp = g7
	cA = g8
	goto b4
cd:
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = 0
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 4
	hr = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = bq
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = br
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 8
	goto cc
b5:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	cB = hf
	goto b6
b7:
	hh = m.G0
	aM = hh - 16
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM))) = bp
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = 4
	hi = *(*int32)(unsafe.Add(a, _consts[14]))
	bq = hi
	br = aM
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn5036(m, bq, 25349837, br)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		goto cd
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ca, cb, cc, cd, ce, c, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var co, cp, cq, cr, cs, ct, cu, d, p, q, aq, bq, br, U, ar, V int32
	var bs, W, X, Y, Z, aa, ab, cv, cw, cx, cy, cz, cA, cB, r, cC int32
	var cD, bt, cE, as, u, ac, cF, bu, aJ, cG, bv, bw, cH, cI, cJ, cK int32
	var cL, bx, cM, cN, at, by, cO, cP, cQ, cR, cS, cT, cU, bz, cV, cW int32
	var aK, cX, bA, cY, cZ, bB, c0, c1, c2, c3, c4, c5, c6, bC, c7, c8 int32
	var c9, bD, da, g, db, ad, dc, aL, aM, au, h, i, dd, s, v, w int32
	var x, y, z, j, bE, bF, av, ae, de, bG, aw, af, df, dg, ax, t int32
	var dh, ay, di, A, dj, aN, dk, az, dl, dm, aO, bH, dn, bI, do, aA int32
	var aP, aB, aC, dp, dq, dr, ds, dt, du, aQ, dv, dw, dx, aD, aR, aE int32
	var dy, dz, dA, dB, dC, dD, dE, aS, dF, bJ, dG, dH, aF, dI, bK, dJ int32
	var dK, bL, bM, dL, dM, dN, dO, dP, dQ, aT, dR, dS, dT, bN, bO, dU int32
	var bP, k, l, n, o, dV, dW, dX, dY, aG, bQ, bR, bS, dZ, bT, B int32
	var aU, ag, ah, ai, aj, ak, al, am, an, ao, d0, d1, ap, bU, d2, C int32
	var d3, aH, aV, aW, d4, d5, d6, bV, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, d7, bW, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, bl, bm, bn, d8, d9, aI, ea, eb, ec, bX, bY, bZ, b0, b1 int32
	var b2, bo, b3, b4, b5, b6, b7, b8, b9, ed, ee, bp, ef, eg, eh, D int32
	var E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T, ei int32
	var ej, ek, el, em, en, e, eo, ep, eq int32
	_ = dW
	f = 0
	ca = m.G1
	if ca == 2 {
		goto g
	}
	d = l0
	p = l1
	q = l2
	aq = l3
	bq = f
	br = f
	U = f
	ar = f
	V = f
	bs = f
	W = f
	X = f
	Y = f
	Z = f
	aa = f
	ab = f
h:
	cv = m.G1
	if cv == 2 {
		goto i
	}
	r = f
j:
	cC = m.G1
	if cC == 0 {
		goto k
	}
	as = bq
	u = br
	ac = bs
l:
	cF = m.G1
	if as != 0 {
		goto m
	}
	bu = 1
n:
	aJ = 0
	cG = m.G1
	if base.B2i32(cG == aJ)|base.B2i32(r == aJ) != 0 {
		goto o
	}
	bv = aJ
p:
	if bv != 0 {
		goto q
	}
	g = aq
r:
	db = m.G1
	if db != 0 {
		goto s
	}
	ad = base.B2i32(q == 0)
t:
	dc = m.G1
	if dc == 0 {
		goto u
	}
	au = q
	h = u
	i = ar
v:
	dd = m.G1
	if dd == 0 {
		goto w
	}
	s = W
	v = X
	w = Y
	x = Z
	y = aa
	z = ab
x:
	j = p
	bE = au
	bF = ad
	av = U
	ae = V
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = m.G1
	if de == 0 {
		goto z
	}
	aw = bE
	af = bF
A:
	df = m.G1
	if df == 0 {
		goto B
	}
	aA = aw
	aP = af
	aB = av
	aC = ae
C:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(r == 1) != 0 {
		goto D
	}
	bP = aA
E:
	k = bP
	l = aP
	n = aB
	o = aC
b:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(r == 2) != 0 {
		goto F
	}
G:
	dY = m.G1
	if dY == 0 {
		goto H
	}
	bR = j
	bS = k
I:
	dZ = m.G1
	if dZ != 0 {
		goto J
	}
	bT = h
K:
	B = bT
	aU = bS
	ag = l
	ah = n
	ai = o
	aj = s
	ak = v
	al = w
	am = x
	an = y
	ao = z
L:
	d0 = m.G1
	if d0 == 0 {
		goto M
	}
	aH = d
	aV = B
	aW = aU
N:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(r == 3) != 0 {
		goto O
	}
	bV = aH
P:
	aX = bV
	aY = aV
	aZ = aW
	a0 = ag
	a1 = h
	a2 = ah
	a3 = i
	a4 = ai
	a5 = aj
	a6 = ak
	a7 = al
	a8 = am
	a9 = an
	ba = ao
c:
	d7 = m.G1
	if d7 == 0 {
		goto Q
	}
	bW = aX
	bb = aY
	bc = aZ
	bd = a0
	be = a1
	bf = a2
	bg = a3
	bh = a4
	bi = a5
	bj = a6
	bk = a7
	bl = a8
	bm = a9
	bn = ba
R:
	d8 = m.G1
	if d8 == 0 {
		goto S
	}
	aI = bW
T:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(r == 4) != 0 {
		goto U
	}
V:
	ec = m.G1
	if ec == 0 {
		goto W
	}
	bX = aI
	bY = bb
	bZ = bc
	b0 = bd
	b1 = be
	b2 = bf
	bo = bg
	b3 = bh
	b4 = bi
	b5 = bj
	b6 = bk
	b7 = bl
	b8 = bm
	b9 = bn
X:
	ed = m.G1
	if ed == 0 {
		goto Y
	}
	bp = bX
Z:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(r == 5) != 0 {
		goto aa
	}
ab:
	eh = m.G1
	if eh == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + -64
	ce = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	co = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = cf
	p = cu
	q = cg
	aq = ch
	bq = ci
	br = cj
	U = ck
	ar = cl
	V = cm
	bs = cn
	W = co
	X = cp
	Y = cq
	Z = cr
	aa = cs
	ab = ct
	goto h
a:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = T
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = S
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - -64
	m.StepsLeft = b
	return 0
i:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	r = cB
	goto j
k:
	cD = m.G0
	bt = cD - 16
	m.G0 = bt
	cE = *(*int32)(unsafe.Add(a, uint32(d+28)))
	as = base.B2i32(aq != 2)
	u = cE
	ac = bt
	goto l
m:
	bu = cF
	goto n
o:
	bv = bu
	goto p
q:
	bw = 0
	cH = m.G1
	if cH == 2 {
		goto ad
	}
	at = q
	by = bw
ae:
	cO = m.G1
	if cO == 2 {
		goto af
	}
	bz = bw
ag:
	cV = m.G1
	if cV == 0 {
		goto ah
	}
	aK = by
ai:
	cX = m.G1
	bA = 0
	if base.B2i32(cX == bA)|base.B2i32(bz == bA) != 0 {
		goto aj
	}
	bB = at
ak:
	c0 = m.G1
	if c0 == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	da = m.G1
	if da == 1 {
		D = d
		E = p
		F = q
		G = aq
		H = as
		I = u
		J = U
		K = ar
		L = V
		N = W
		O = X
		P = Y
		Q = Z
		R = aa
		S = ab
		T = 0
		goto a
	}
	g = bD
	goto r
ad:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 8
	cL = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(bx)))
	cN = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	at = cM
	by = cN
	goto ae
am:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = at
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aK
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 8
	bD = 0
	goto d
af:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	bz = cU
	goto ag
ah:
	cW = *(*int32)(unsafe.Add(a, _consts[17]))
	aK = cW
	goto ai
aj:
	m.StepsLeft = b - 1
	cY = Fn3964(m, aK, at)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto am
	}
	bB = cY
	goto ak
al:
	bD = bB
	goto d
s:
	ad = as
	goto t
u:
	if ad != 0 {
		aX = d
		aY = p
		aZ = q
		a0 = ad
		a1 = u
		a2 = U
		a3 = ar
		a4 = V
		a5 = W
		a6 = X
		a7 = Y
		a8 = Z
		a9 = aa
		ba = ab
		goto c
	}
	aL = p + q
	if u < aL {
		goto an
	}
	aM = aL
ao:
	au = base.B2i32(aM <= p)
	h = aM
	i = aL
	goto v
an:
	aM = u
	goto ao
w:
	if au != 0 {
		B = p
		aU = au
		ag = ad
		ah = U
		ai = V
		aj = W
		ak = X
		al = Y
		am = Z
		an = aa
		ao = ab
		goto L
	}
	s = d + 36
	v = d + 16
	w = d + 28
	x = d + 12
	y = d + 44
	z = d + 48
	goto x
z:
	bG = 2
	aw = bG
	af = base.B2i32(d == bG)
	goto A
B:
	if af != 0 {
		k = aw
		l = af
		n = av
		o = ae
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(v)))
	if dg == 0 {
		bW = d
		bb = j
		bc = aw
		bd = af
		be = h
		bf = av
		bg = i
		bh = ae
		bi = s
		bj = v
		bk = w
		bl = x
		bm = y
		bn = z
		goto R
	}
	ax = 2
	t = *(*int32)(unsafe.Add(a, uint32(w)))
	dh = base.B2i32(t <= j)
	if t <= j {
		k = ax
		l = dh
		n = t
		o = ae
		goto b
	}
	if j < 0 {
		goto ap
	}
	A = j
aq:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dj&32 == 0 {
		goto ar
	}
	dk = *(*int32)(unsafe.Add(a, uint32(y)))
	az = *(*int32)(unsafe.Add(a, uint32(dk+A<<2)))
	dl = base.B2i32(az == -1)
	if az == -1 {
		k = ax
		l = A
		n = dl
		o = az
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(z)))
	aO = az
	bH = dm
as:
	dn = *(*int32)(unsafe.Add(a, uint32(x)))
	bI = A << 2
	do = *(*int32)(unsafe.Add(a, uint32(bI+bH)))
	aA = do - aO
	aP = bI
	aB = dn
	aC = aO
	goto C
ap:
	ay = j + t
	di = base.B2i32(ay <= 0)
	if ay <= 0 {
		k = ax
		l = ay
		n = t
		o = di
		goto b
	}
	A = ay
	goto aq
ar:
	aN = *(*int32)(unsafe.Add(a, uint32(s+A<<2)))
	if aN == -1 {
		k = ax
		l = A
		n = t
		o = aN
		goto b
	}
	aO = aN
	bH = s + t<<2
	goto as
D:
	dq = m.G1
	if dq == 2 {
		goto at
	}
	aD = aB
	aR = aC
	aE = aA
au:
	dy = m.G1
	if dy == 2 {
		goto av
	}
	aS = 0
aw:
	dF = m.G1
	bJ = 0
	if base.B2i32(dF == bJ)|base.B2i32(aS == bJ) != 0 {
		goto ax
	}
	aF = aE
ay:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(aS == 1) != 0 {
		goto az
	}
aA:
	dK = m.G1
	if dK == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bO = 1
	dU = m.G1
	if dU == bO {
		D = d
		E = j
		F = aA
		G = g
		H = aP
		I = h
		J = aB
		K = i
		L = aC
		N = s
		O = v
		P = w
		Q = x
		R = y
		S = z
		T = bO
		goto a
	}
	bP = bN
	goto E
at:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 12
	du = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	dw = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aD = dv
	aR = dw
	aE = dx
	goto au
f:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = bM
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aD
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = bL
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 12
	bN = 0
	goto e
av:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	aS = dE
	goto aw
ax:
	m.StepsLeft = b - 1
	dG = Fn9591(m, aD, aR, aE)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		bL = aE
		bM = 0
		goto f
	}
	aF = dG
	goto ay
az:
	m.StepsLeft = b - 1
	Fn9571(m, aF, aD)
	a = m.M
	b = m.StepsLeft
	bK = 1
	dJ = m.G1
	if dJ == bK {
		bL = aF
		bM = bK
		goto f
	}
	goto aA
aB:
	bN = aF
	goto e
F:
	m.StepsLeft = b - 1
	dW = Fn3984(m, g, k)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		D = d
		E = j
		F = k
		G = g
		H = l
		I = h
		J = n
		K = i
		L = o
		N = s
		O = v
		P = w
		Q = x
		R = y
		S = z
		T = 2
		goto a
	}
	goto G
H:
	aG = j + 1
	bQ = base.B2i32(h != aG)
	if h != aG {
		j = aG
		bE = bQ
		bF = l
		av = n
		ae = o
		goto y
	}
	bR = aG
	bS = bQ
	goto I
J:
	bT = bR
	goto K
M:
	d1 = base.B2i32(i <= B)
	if i <= B {
		aX = d1
		aY = B
		aZ = aU
		a0 = ag
		a1 = h
		a2 = ah
		a3 = i
		a4 = ai
		a5 = aj
		a6 = ak
		a7 = al
		a8 = am
		a9 = an
		ba = ao
		goto c
	}
	ap = i - B
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if bU&8192 != 0 {
		goto aC
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	C = d2
aD:
	d3 = base.B2i32(C^2147483647 < ap)
	if C^2147483647 < ap {
		bX = d3
		bY = ap
		bZ = C
		b0 = ag
		b1 = h
		b2 = ah
		bo = i
		b3 = ai
		b4 = aj
		b5 = ak
		b6 = al
		b7 = am
		b8 = an
		b9 = ao
		goto X
	}
	aH = ap + C
	aV = ap
	aW = C
	goto N
aC:
	C = int32(uint32(bU)>>15) & 127
	goto aD
O:
	m.StepsLeft = b - 1
	d5 = Fn4004(m, g, aH)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		D = aH
		E = aV
		F = aW
		G = g
		H = ag
		I = h
		J = ah
		K = i
		L = ai
		N = aj
		O = ak
		P = al
		Q = am
		R = an
		S = ao
		T = 3
		goto a
	}
	bV = d5
	goto P
Q:
	m.G0 = ac + 16
	m.StepsLeft = b
	return g
S:
	d9 = *(*int32)(unsafe.Add(a, _consts[57]))
	aI = d9
	goto T
U:
	m.StepsLeft = b - 1
	Fn5036(m, aI, 25299985, 0)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		D = aI
		E = bb
		F = bc
		G = g
		H = bd
		I = be
		J = bf
		K = bg
		L = bh
		N = bi
		O = bj
		P = bk
		Q = bl
		R = bm
		S = bn
		T = 4
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(ac))) = bo - 1
	ee = *(*int32)(unsafe.Add(a, _consts[79]))
	bp = ee
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5036(m, bp, 25252479, ac)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		D = bp
		E = bY
		F = bZ
		G = g
		H = b0
		I = b1
		J = b2
		K = bo
		L = b3
		N = b4
		O = b5
		P = b6
		Q = b7
		R = b8
		S = b9
		T = 5
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, cn, co, cp, cq, cr, c, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, X, aQ, z, aR, aS, g int32
	var bE, aT, Y, bF, Z, aa, ab, ac, ad, ae, af, ag, ah, cL, cM, cN int32
	var cO, cP, cQ, cR, n, cS, cT, cU, cV, A, B, f, ao, cW, bG, bH int32
	var cX, cY, cZ, c0, c1, ap, c2, c3, c4, c5, aq, aU, aV, bI, c6, c7 int32
	var c8, c9, da, db, dc, bJ, dd, de, aW, df, bK, dg, dh, bL, di, dj int32
	var dk, dl, dm, dn, do, ar, dp, dq, dr, bM, ds, ai, dt, du, as, dv int32
	var bN, dw, aX, dx, dy, dz, dA, dB, aY, dC, dD, dE, aZ, bO, a0, dF int32
	var dG, dH, dI, dJ, dK, dL, at, dM, dN, aj, au, a1, dO, bP, bQ, dP int32
	var dQ, ak, dR, av, dS, a2, a3, dT, bR, dU, dV, o, dW, dX, dY, dZ int32
	var d0, a4, d1, a5, a6, a7, d2, d3, d4, d5, d6, d7, a8, d8, d9, ea int32
	var bS, bT, eb, bU, p, ec, aw, ed, bV, bW, h, bX, q, r, s, t int32
	var u, v, a9, bY, bZ, b0, b1, w, b2, ee, b3, b4, b5, C, b6, ax int32
	var x, ay, y, ef, az, eg, b7, eh, D, i, ei, aA, ej, E, ek, aB int32
	var el, em, ba, en, bb, bc, eo, ep, aC, aD, al, am, eq, er, es, et int32
	var eu, ev, bd, ew, ex, ey, aE, be, aF, ez, eA, eB, eC, eD, eE, eF int32
	var bf, eG, b8, eH, eI, aG, eJ, b9, eK, eL, ca, cb, eM, eN, eO, eP int32
	var eQ, eR, bg, eS, eT, eU, cc, eV, aH, eW, cd, F, j, k, l, eX int32
	var ce, aI, cf, bh, bi, bj, eY, cg, bk, bl, bm, bn, bo, eZ, e0, aJ int32
	var e1, e2, e3, an, aK, aL, bp, aM, aN, e4, e5, e6, e7, aO, aP, ch int32
	var ci, cj, ck, cl, cm, e8, bq, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, bB, bC, bD, e9, fa, fb, fc, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, fd, fe, ff, fg, fh, fi, d, fj int32
	var fk, fl int32
	_, _ = e5, fa
	e = 0
	cn = m.G1
	if cn == 2 {
		goto l
	}
	X = l0
	aQ = l1
	z = l2
	aR = l3
	aS = l4
	g = l5
	bE = e
	aT = e
	Y = e
	bF = e
	Z = e
	aa = e
	ab = e
	ac = e
	ad = e
	ae = e
	af = e
	ag = e
	ah = e
m:
	cL = m.G1
	if cL == 2 {
		goto n
	}
	n = e
o:
	cS = m.G1
	if cS == 0 {
		goto p
	}
	A = aQ
	B = aS
	f = bE
	ao = bF
q:
	cW = m.G1
	bG = 0
	if base.B2i32(cW == bG)|base.B2i32(n == bG) != 0 {
		goto r
	}
	ai = aT
s:
	dt = m.G1
	if dt == 0 {
		goto t
	}
	as = X
u:
	dv = m.G1
	if as != 0 {
		goto v
	}
	bN = 1
w:
	if bN != 0 {
		goto x
	}
	p = ai
y:
	ec = m.G1
	if ec != 0 {
		goto z
	}
	aw = base.B2i32(z <= 0)
A:
	ed = m.G1
	if ed == 0 {
		goto B
	}
	bW = aw
	h = Z
	bX = aa
	q = ac
	r = ad
	s = ae
	t = af
	u = ag
	v = ah
C:
	a9 = bW
	bY = A
	bZ = B
	b0 = g
	b1 = Y
	w = bX
	b2 = ab
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = m.G1
	if ee == 0 {
		goto E
	}
	b4 = bY
	b5 = b0
F:
	C = a9
	b6 = b4
	ax = bZ
	x = b5
	ay = b1
	y = b2
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = m.G1
	if ef != 0 {
		goto H
	}
	az = base.B2i32(f == 2)
I:
	eg = m.G1
	if eg == 0 {
		goto J
	}
	aC = az
	aD = ax
	al = ay
	am = y
K:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(n == 2) != 0 {
		goto L
	}
	aH = aC
M:
	eW = m.G1
	if aH&-3 != 0 {
		goto N
	}
	cd = 1
O:
	if cd == 0 {
		an = C
		aK = aH
		aL = aD
		bp = x
		aM = al
		aN = am
		goto P
	}
	F = aH
	j = aD
	k = al
	l = am
b:
	eX = m.G1
	if eX == 0 {
		goto Q
	}
	bh = C
	bi = F
	bj = x
R:
	eY = m.G1
	if eY == 0 {
		goto S
	}
	cg = bh
	bk = bi
	bl = j
	bm = bj
	bn = k
	bo = l
T:
	eZ = m.G1
	if eZ == 0 {
		goto U
	}
	aJ = cg
V:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(n == 3) != 0 {
		goto W
	}
X:
	e3 = m.G1
	if e3 == 0 {
		goto Y
	}
	an = aJ
	aK = bk
	aL = bl
	bp = bm
	aM = bn
	aN = bo
P:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(n == 4) != 0 {
		goto Z
	}
aa:
	e7 = m.G1
	if e7 == 0 {
		goto ab
	}
	cj = an
	ck = aK
	cl = bp
	cm = w
ac:
	e8 = m.G1
	if e8 == 0 {
		goto c
	}
	bq = cj
	br = ck
	bs = aL
	bt = cl
	bu = aM
	bv = h
	bw = cm
	bx = aN
	by = q
	bz = r
	bA = s
	bB = t
	bC = u
	bD = v
e:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(n == 5) != 0 {
		goto ad
	}
c:
	fc = m.G1
	if fc == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 76
	cr = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = cs
	aQ = cK
	z = ct
	aR = cu
	aS = cv
	g = cw
	bE = cx
	aT = cz
	Y = cy
	bF = cA
	Z = cB
	aa = cC
	ab = cD
	ac = cE
	ad = cF
	ae = cG
	af = cH
	ag = cI
	ah = cJ
	goto m
a:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = W
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = V
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 76
	m.StepsLeft = b
	return 0
n:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	n = cR
	goto o
p:
	cT = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cU = *(*int32)(unsafe.Add(a, uint32(g)))
	cV = *(*int32)(unsafe.Add(a, uint32(aS+60)))
	A = aQ - X
	B = cV
	f = cT
	ao = cU
	goto q
r:
	bH = 0
	cX = m.G1
	if cX == 2 {
		goto af
	}
	aq = X
	aU = A
	aV = B
	bI = bH
ag:
	c6 = m.G1
	if c6 == 2 {
		goto ah
	}
	bJ = bH
ai:
	dd = m.G1
	if dd == 0 {
		goto aj
	}
	aW = bI
ak:
	df = m.G1
	bK = 0
	if base.B2i32(df == bK)|base.B2i32(bJ == bK) != 0 {
		goto al
	}
	bL = aq
am:
	di = m.G1
	if di == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ds = m.G1
	if ds == 1 {
		G = X
		H = A
		I = B
		J = g
		K = aT
		L = Y
		N = Z
		O = aa
		P = ab
		Q = ac
		R = ad
		S = ae
		T = af
		U = ag
		V = ah
		W = 0
		goto a
	}
	ai = bM
	goto s
af:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 16
	c1 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	c3 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = c2
	aU = c3
	aV = c4
	bI = c5
	goto ag
ao:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = aW
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	bM = 0
	goto f
ah:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	bJ = dc
	goto ai
aj:
	de = *(*int32)(unsafe.Add(a, _consts[13]))
	aW = de
	goto ak
al:
	m.StepsLeft = b - 1
	dg = Fn9473(m, aW, aq, aU, aV)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto ao
	}
	bL = dg
	goto am
an:
	bM = bL
	goto f
t:
	du = *(*int32)(unsafe.Add(a, uint32(g+8)))
	as = base.B2i32(du == 0)
	goto u
v:
	bN = dv
	goto w
x:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(n == 1) != 0 {
		goto ap
	}
	bU = ai
aq:
	p = bU
	goto y
ap:
	aX = 0
	dx = m.G1
	if dx == 2 {
		goto ar
	}
	aZ = ai
	bO = aX
	a0 = aX
as:
	dF = m.G1
	if dF == 2 {
		goto at
	}
	at = aX
au:
	dM = m.G1
	if dM == 0 {
		goto av
	}
	au = aZ
	a1 = bO
aw:
	dO = m.G1
	bP = 0
	if base.B2i32(dO == bP)|base.B2i32(at == bP) != 0 {
		goto ax
	}
	ak = au
ay:
	dR = m.G1
	if dR != 0 {
		goto az
	}
	av = base.B2i32(ak&1 == 0)
aA:
	dS = m.G1
	if dS == 0 {
		goto aB
	}
	a3 = ak
aC:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(at == 1) != 0 {
		goto aD
	}
aE:
	dV = m.G1
	if dV == 0 {
		goto aF
	}
	o = a3
aG:
	dW = m.G1
	if dW == 0 {
		goto aH
	}
aI:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(at == 2) != 0 {
		goto aJ
	}
aK:
	d0 = m.G1
	if d0 == 0 {
		goto aL
	}
	a4 = o
g:
	d1 = m.G1
	if d1 == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bT = 1
	eb = m.G1
	if eb == bT {
		G = as
		H = A
		I = B
		J = g
		K = ai
		L = Y
		N = Z
		O = aa
		P = ab
		Q = ac
		R = ad
		S = ae
		T = af
		U = ag
		V = ah
		W = bT
		goto a
	}
	bU = bS
	goto aq
ar:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 12
	dB = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(aY)))
	dD = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	aZ = dC
	bO = dE
	a0 = dD
	goto as
d:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = a7
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a5
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = a6
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 12
	bS = 0
	goto h
at:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	at = dL
	goto au
av:
	dN = m.G0
	aj = dN - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = 0
	au = aj + 8 | 1
	a1 = aj
	goto aw
ax:
	bQ = 1
	m.StepsLeft = b - 1
	dP = Fn9451(m, 28472744, au, bQ)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == bQ {
		a5 = au
		a6 = a0
		a7 = 0
		goto d
	}
	ak = dP
	goto ay
az:
	av = a0
	goto aA
aB:
	if av != 0 {
		o = ak
		goto aG
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ak&-2)))
	if a2&255 == 14 {
		a4 = a2
		goto g
	}
	a3 = a2
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5066(m, 25236760, 0)
	a = m.M
	b = m.StepsLeft
	bR = 1
	dU = m.G1
	if dU == bR {
		a5 = a3
		a6 = av
		a7 = bR
		goto d
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	if o == 0 {
		goto i
	}
	if o&2 != 0 {
		goto i
	}
	dX = *(*int32)(unsafe.Add(a, uint32(o)))
	if dX&31 == 20 {
		a4 = o
		goto g
	}
i:
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5066(m, 25236760, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		a5 = o
		a6 = av
		a7 = 2
		goto d
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	m.G0 = a1 + 16
	bS = a4
	goto h
z:
	aw = as
	goto A
B:
	if aw != 0 {
		bq = aw
		br = A
		bs = B
		bt = g
		bu = Y
		bv = Z
		bw = aa
		bx = ab
		by = ac
		bz = ad
		bA = ae
		bB = af
		bC = ag
		bD = ah
		goto e
	}
	bV = 1
	bW = 0
	h = f + 36
	bX = bV
	q = z - bV
	r = f + 16
	s = f + 28
	t = f + 12
	u = f + 44
	v = f + 48
	goto C
E:
	b3 = a9 << 2
	b4 = b3
	b5 = aR + b3
	goto F
H:
	az = b6
	goto I
J:
	if az != 0 {
		F = az
		j = ax
		k = ay
		l = y
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	eh = base.B2i32(b7 == 0)
	if b7 == 0 {
		cg = C
		bk = eh
		bl = ax
		bm = x
		bn = ay
		bo = y
		goto T
	}
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	ei = base.B2i32(i <= D)
	if i <= D {
		F = D
		j = i
		k = ei
		l = y
		goto b
	}
	if D < 0 {
		goto aN
	}
	E = D
aO:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ek&32 == 0 {
		goto aP
	}
	em = *(*int32)(unsafe.Add(a, uint32(u)))
	ba = *(*int32)(unsafe.Add(a, uint32(em+E<<2)))
	if ba == -1 {
		F = E
		j = i
		k = ba
		l = y
		goto b
	}
	en = *(*int32)(unsafe.Add(a, uint32(v)))
	bb = ba
	bc = en
aQ:
	eo = *(*int32)(unsafe.Add(a, uint32(t)))
	ep = *(*int32)(unsafe.Add(a, uint32(bc+E<<2)))
	aC = ep - bb
	aD = bc
	al = bb
	am = eo
	goto K
aN:
	aA = D + i
	ej = base.B2i32(aA <= 0)
	if aA <= 0 {
		F = aA
		j = i
		k = ej
		l = y
		goto b
	}
	E = aA
	goto aO
aP:
	aB = *(*int32)(unsafe.Add(a, uint32(h+E<<2)))
	el = base.B2i32(aB == -1)
	if aB == -1 {
		F = E
		j = i
		k = aB
		l = el
		goto b
	}
	bb = aB
	bc = h + i<<2
	goto aQ
L:
	er = m.G1
	if er == 2 {
		goto aR
	}
	aE = am
	be = al
	aF = aC
aS:
	ez = m.G1
	if ez == 2 {
		goto aT
	}
	bf = 0
aU:
	eG = m.G1
	b8 = 0
	if base.B2i32(eG == b8)|base.B2i32(bf == b8) != 0 {
		goto aV
	}
	aG = aF
aW:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(bf == 1) != 0 {
		goto aX
	}
aY:
	eL = m.G1
	if eL == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eV = m.G1
	if eV == 1 {
		G = C
		H = aC
		I = aD
		J = x
		K = p
		L = al
		N = h
		O = w
		P = am
		Q = q
		R = r
		S = s
		T = t
		U = u
		V = v
		W = 2
		goto a
	}
	aH = cc
	goto M
aR:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 12
	ev = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(bd)))
	ex = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	aE = ew
	be = ex
	aF = ey
	goto aS
k:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = cb
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = aE
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = ca
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 12
	cc = 0
	goto j
aT:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	bf = eF
	goto aU
aV:
	m.StepsLeft = b - 1
	eH = Fn9591(m, aE, be, aF)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		ca = aF
		cb = 0
		goto k
	}
	aG = eH
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn9571(m, aG, aE)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	eK = m.G1
	if eK == b9 {
		ca = aG
		cb = b9
		goto k
	}
	goto aY
aZ:
	cc = aG
	goto j
N:
	cd = eW
	goto O
Q:
	ce = x + 4
	aI = C + 1
	cf = base.B2i32(z != aI)
	if z != aI {
		C = aI
		b6 = cf
		ax = j
		x = ce
		ay = k
		y = l
		goto G
	}
	bh = aI
	bi = cf
	bj = ce
	goto R
S:
	if w == 0 {
		goto c
	}
	bq = bh
	br = bi
	bs = j
	bt = bj
	bu = k
	bv = h
	bw = w
	bx = l
	by = q
	bz = r
	bA = s
	bB = t
	bC = u
	bD = v
	goto e
U:
	e0 = *(*int32)(unsafe.Add(a, _consts[57]))
	aJ = e0
	goto V
W:
	m.StepsLeft = b - 1
	Fn5036(m, aJ, 25299985, 0)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		G = aJ
		H = bk
		I = bl
		J = bm
		K = p
		L = bn
		N = h
		O = w
		P = bo
		Q = q
		R = r
		S = s
		T = t
		U = u
		V = v
		W = 3
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	e5 = Fn5990(m, ao, p, aK)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		G = an
		H = aK
		I = aL
		J = bp
		K = p
		L = aM
		N = h
		O = w
		P = aN
		Q = q
		R = r
		S = s
		T = t
		U = u
		V = v
		W = 4
		goto a
	}
	goto aa
ab:
	aO = base.B2i32(an == q)
	aP = 0
	ch = an + 1
	ci = base.B2i32(aO == aP)
	if aO == aP {
		a9 = ch
		bY = ci
		bZ = aL
		b0 = aO
		b1 = aM
		w = aP
		b2 = aN
		goto D
	}
	cj = ch
	ck = ci
	cl = aO
	cm = aP
	goto ac
ad:
	m.StepsLeft = b - 1
	fa = Fn5990(m, ao, p, 2)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		G = bq
		H = br
		I = bs
		J = bt
		K = p
		L = bu
		N = bv
		O = bw
		P = bx
		Q = by
		R = bz
		S = bA
		T = bB
		U = bC
		V = bD
		W = 5
		goto a
	}
	goto c
ae:
	m.StepsLeft = b
	return 0
}
func Fn8866(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, ch, ci, cj, ck, cl, r, cm, cn, co, cp, cq, cr, cs, ct, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, cu, cv, cw, cx, cy, cz, cA, a8, cB int32
	var a9, ba, bb, bc, i, b, bd, be, bf, f, j, s, d, cC, cD, t int32
	var u, g, cE, D, bg, am, cF, cG, z, cH, bh, cI, cJ, E, cK, an int32
	var ao, cL, bi, bj, bk, F, bl, ap, cM, cN, A, cO, cP, bm, cQ, G int32
	var cR, aq, ar, cS, e, bn, bo, cT, K, L, cU, cV, cW, bp, bq, X int32
	var br, cX, bs, bt, bu, as, bv, cY, Y, Z, H, B, C, cZ, bw, c0 int32
	var c1, c2, c3, c4, N, c5, c6, c7, c8, c9, at, au, av, O, bx, da int32
	var db, dc, dd, de, df, dg, by, dh, di, aw, dj, P, v, dk, ax, ay int32
	var dl, bz, dm, dn, bA, do, aa, bB, bC, dp, bD, Q, dq, dr, ds, dt int32
	var du, dv, dw, R, dx, dy, dz, bE, dA, I, dB, bF, dC, dD, dE, bG int32
	var bH, bI, bJ, J, bK, bL, S, T, U, dF, V, dG, bM, bN, ab, az int32
	var aA, aB, aC, aD, dH, bO, dI, bP, bQ, bR, w, ac, aE, W, aF, ad int32
	var dJ, aG, ae, aH, bS, bT, bU, dK, dL, aI, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, af, ag, ah, ai, aj, ak, al, dM, b7, k int32
	var l, n, h, o, p, q, dN, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var dO, b8, b9, ca, aS, cb, cc, cd, ce, cf, cg, dP, dQ, aT, aU, aV int32
	var aW, aX, aY, aZ, dR, dS, dT, dU, dV, dW, x, dX, dY, dZ int32
	y = 0
	ch = m.G1
	if ch == 2 {
		goto j
	}
	a0 = l0
	a1 = l1
	a2 = y
	a3 = y
	a4 = y
	a5 = y
	a6 = y
	a7 = y
k:
	cu = m.G1
	if cu == 2 {
		goto l
	}
	a8 = y
m:
	cB = m.G1
	if cB == 0 {
		goto n
	}
	bb = a2
	bc = a6
o:
	i = a0
	b = a1
	bd = bb
	be = a3
	bf = a4
	f = a5
	j = bc
	s = a8
	d = a7
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cC = m.G1
	if cC == 0 {
		goto q
	}
	t = bd
	u = be
	g = bf
r:
	cE = m.G1
	if cE == 0 {
		goto s
	}
t:
	D = i
	bg = t
	am = u
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cF = m.G1
	if cF == 0 {
		goto v
	}
	z = bg
w:
	cH = m.G1
	bh = 0
	if base.B2i32(cH == bh)|base.B2i32(s == bh) != 0 {
		goto x
	}
	E = am
y:
	cK = m.G1
	if cK == 0 {
		goto z
	}
	ao = D
A:
	cL = m.G1
	if cL == 0 {
		af = ao
		ag = b
		ah = z
		ai = E
		aj = g
		ak = f
		al = d
		goto c
	}
	bi = ao
	bj = z
	bk = E
B:
	F = bi
	bl = bj
	ap = bk
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cM = m.G1
	if cM == 0 {
		goto D
	}
	A = bl
E:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(s == 1) != 0 {
		goto F
	}
	G = ap
G:
	cR = m.G1
	if cR == 0 {
		goto H
	}
	ar = F
I:
	cS = m.G1
	if cS == 0 {
		af = ar
		ag = b
		ah = A
		ai = G
		aj = g
		ak = f
		al = d
		goto c
	}
	e = ar
	bn = A
	bo = G
J:
	cT = m.G1
	if cT == 0 {
		goto K
	}
	Y = bn
	Z = bo
	H = g
	B = f
	C = d
L:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(s == 2) != 0 {
		goto M
	}
	I = Y
N:
	dB = m.G1
	if dB == 0 {
		goto O
	}
	J = e
	bK = I
	bL = Z
	S = H
	T = B
	U = C
P:
	dF = m.G1
	if dF == 0 {
		goto Q
	}
	ab = J
	az = bK
	aA = bL
	aB = S
	aC = T
	aD = U
e:
	dH = m.G1
	if dH == 0 {
		goto R
	}
	bQ = az
	bR = aA
S:
	w = ab
	ac = bQ
	aE = bR
	W = aB
	aF = aC
	ad = aD
f:
	dJ = m.G1
	if dJ == 0 {
		goto T
	}
	b1 = w
	b2 = b
	b3 = ac
	b4 = aE
	b5 = W
	b6 = aF
U:
	af = b1
	ag = b2
	ah = b3
	ai = b4
	aj = b5
	ak = b6
	al = ad
c:
	dM = m.G1
	if dM != 0 {
		goto V
	}
	b7 = 0
W:
	k = af
	l = ag
	n = ah
	h = b7
	o = aj
	p = ak
	q = al
a:
	dN = m.G1
	if dN == 0 {
		goto X
	}
	aJ = k
	aK = l
	aL = n
	aM = h
	aN = o
	aO = p
	aP = j
	aQ = s
	aR = q
g:
	dO = m.G1
	if dO != 0 {
		goto Y
	}
	b8 = 8
Z:
	b9 = aJ
	ca = aK
	aS = b8
	cb = aM
	cc = aN
	cd = aO
	ce = aP
	cf = aQ
	cg = aR
aa:
	dP = m.G1
	if dP == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 32
	cl = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	cn = *(*int32)(unsafe.Add(a, uint32(r)+8))
	co = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(r)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(r)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a0 = cm
	a1 = ct
	a2 = cn
	a3 = co
	a4 = cp
	a5 = cq
	a6 = cr
	a7 = cs
	goto k
d:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = aZ
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = aX
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = aY
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 32
	m.StepsLeft = c
	return 0
l:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	a8 = cA
	goto m
n:
	a9 = m.G0
	ba = a9 - 16
	m.G0 = ba
	bb = a9
	bc = ba
	goto o
q:
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	t = 24
	u = 0
	g = cD - 5
	goto r
s:
	switch g {
	case 0:
		aJ = i
		aK = b
		aL = t
		aM = u
		aN = g
		aO = f
		aP = j
		aQ = s
		aR = d
		goto g
	case 1:
		b9 = i
		ca = b
		aS = t
		cb = u
		cc = g
		cd = f
		ce = j
		cf = s
		cg = d
		goto aa
	case 2:
		J = i
		bK = t
		bL = u
		S = g
		T = f
		U = d
		goto P
	case 3:
	case 4:
		bi = i
		bj = t
		bk = u
		goto B
	case 5:
		e = i
		bn = t
		bo = u
		goto J
	default:
		k = i
		l = b
		n = t
		h = u
		o = g
		p = f
		q = d
		goto a
	}
	goto t
v:
	cG = *(*int32)(unsafe.Add(a, uint32(D+4)))
	z = cG
	goto w
x:
	m.StepsLeft = c - 1
	cI = Fn8866(m, z, b)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		aT = D
		aU = z
		aV = am
		aW = g
		aX = f
		aY = d
		aZ = 0
		goto d
	}
	E = cI
	goto y
z:
	if E != 0 {
		k = D
		l = b
		n = z
		h = E
		o = g
		p = f
		q = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if an != 0 {
		D = an
		bg = z
		am = E
		goto u
	}
	ao = an
	goto A
D:
	cN = *(*int32)(unsafe.Add(a, uint32(F+4)))
	A = cN
	goto E
F:
	m.StepsLeft = c - 1
	cP = Fn8866(m, A, b)
	a = m.M
	c = m.StepsLeft
	bm = 1
	cQ = m.G1
	if cQ == bm {
		aT = F
		aU = A
		aV = ap
		aW = g
		aX = f
		aY = d
		aZ = bm
		goto d
	}
	G = cP
	goto G
H:
	if G != 0 {
		k = F
		l = b
		n = A
		h = G
		o = g
		p = f
		q = d
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if aq != 0 {
		F = aq
		bl = A
		ap = G
		goto C
	}
	ar = aq
	goto I
K:
	K = *(*int32)(unsafe.Add(a, uint32(b+104)))
	L = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if L != 0 {
		goto ac
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e+12)))
	as = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bv = base.B2i32(bu != as)
	if bv == 0 {
		goto ad
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b+48)))
	Y = bu
	Z = as
	H = K
	B = cY
	C = j + 12
	goto L
ac:
	cU = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	if cU <= 0 {
		X = f
		goto h
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b+12)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV+8))))
	if cW&128 == 0 {
		X = f
		goto h
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bq = base.B2i32(bp&1 == 0)
	if bp&1 == 0 {
		k = e
		l = b
		n = L
		h = -209
		o = K
		p = bq
		q = d
		goto a
	}
	X = bq
h:
	br = *(*int32)(unsafe.Add(a, uint32(b+60)))
	cX = base.B2i32(L <= br)
	if L <= br {
		w = e
		ac = L
		aE = cX
		W = K
		aF = X
		ad = d
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bt = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = bt
	*(*int32)(unsafe.Add(a, uint32(b+40))) = bs
	k = bt
	l = b
	n = bs
	h = -218
	o = K
	p = X
	q = d
	goto a
ad:
	w = e
	ac = 0
	aE = as
	W = K
	aF = bv
	ad = d
	goto f
M:
	bw = 0
	c0 = m.G1
	if c0 == 2 {
		goto ae
	}
	at = B
	au = Y
	av = Z
	O = C
	bx = bw
af:
	da = m.G1
	if da == 2 {
		goto ag
	}
	by = bw
ah:
	dh = m.G1
	if dh == 0 {
		goto ai
	}
	P = at
	v = bx
aj:
	dk = m.G1
	if dk == 0 {
		goto ak
	}
	ax = au
	ay = av
al:
	dl = m.G1
	bz = 0
	if base.B2i32(dl == bz)|base.B2i32(by == bz) != 0 {
		goto am
	}
	bA = P
an:
	do = m.G1
	if do == 0 {
		goto ao
	}
	bD = bA
ap:
	Q = bD
b:
	dq = m.G1
	if dq == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dA = m.G1
	if dA == 1 {
		aT = e
		aU = Y
		aV = Z
		aW = H
		aX = B
		aY = C
		aZ = 2
		goto d
	}
	I = bE
	goto N
ae:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 20
	c4 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(N)))
	c6 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	at = c5
	au = c6
	av = c7
	O = c8
	bx = c9
	goto af
ar:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(R))) = P
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = v
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 20
	bE = 0
	goto i
ag:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	by = dg
	goto ah
ai:
	di = m.G0
	aw = di - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 0
	dj = *(*int32)(unsafe.Add(a, uint32(at+68)))
	P = dj
	v = aw
	goto aj
ak:
	if P != 0 {
		*(*int32)(unsafe.Add(a, uint32(v)+12)) = av
		*(*int32)(unsafe.Add(a, uint32(v)+8)) = au
		ax = v + 8
		ay = v + 4
		goto al
	}
	Q = -217
	goto b
am:
	m.StepsLeft = c - 1
	dm = Fn9383(m, P, ax, ay)
	a = m.M
	c = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		goto ar
	}
	bA = dm
	goto an
ao:
	aa = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aa == 0 {
		goto as
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	switch bB {
	case 0:
		goto at
	case 1:
		goto au
	default:
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aa+20)))
	*(*int32)(unsafe.Add(a, uint32(O))) = dp
	bD = bB
	goto ap
as:
	Q = -217
	goto b
au:
	*(*int32)(unsafe.Add(a, uint32(O))) = aa + 16
	Q = 1
	goto b
at:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = bC
	Q = bC
	goto b
aq:
	m.G0 = v + 16
	bE = Q
	goto i
O:
	bF = base.B2i32(0 < I)
	if 0 < I {
		goto av
	}
	bH = -217
aw:
	bI = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bJ = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = bJ
	*(*int32)(unsafe.Add(a, uint32(b+40))) = bI
	k = bJ
	l = b
	n = bI
	h = bH
	o = H
	p = B
	q = C
	goto a
av:
	dC = base.B2i32(I == 1)
	if I == 1 {
		ab = e
		az = dC
		aA = bF
		aB = H
		aC = B
		aD = C
		goto e
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b+12)))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(dD+9))))
	bG = dE & 4
	if bG != 0 {
		ab = e
		az = bG
		aA = bF
		aB = H
		aC = B
		aD = C
		goto e
	}
	bH = -220
	goto aw
Q:
	V = *(*int32)(unsafe.Add(a, uint32(J+4)))
	dG = base.B2i32(base.I32_popcnt(V) != 1)
	if base.I32_popcnt(V) != 1 {
		af = J
		ag = b
		ah = V
		ai = dG
		aj = S
		ak = T
		al = U
		goto c
	}
	bM = 0
	bN = base.B2i32(uint32(base.I32_ctz(V)-10) < 4)
	if uint32(base.I32_ctz(V)-10) < 4 {
		aJ = J
		aK = b
		aL = bN
		aM = bM
		aN = S
		aO = T
		aP = j
		aQ = s
		aR = U
		goto g
	}
	k = J
	l = b
	n = bN
	h = bM
	o = S
	p = T
	q = U
	goto a
R:
	bO = ab + 8
	dI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	bQ = bP
	bR = bO
	goto S
T:
	aG = b + 72
	if W != 0 {
		goto ax
	}
	ae = aG
ay:
	aH = *(*int32)(unsafe.Add(a, uint32(ae+ac<<2)))
	*(*int32)(unsafe.Add(a, uint32(w+20))) = aH
	if aH == 0 {
		goto az
	}
	bU = aH + 4
	dK = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = dK | 256
	dL = *(*int32)(unsafe.Add(a, uint32(b+52)))
	*(*int32)(unsafe.Add(a, uint32(w+24))) = dL
	aI = b + 20
	bV = *(*int32)(unsafe.Add(a, uint32(aI)))
	bW = 1
	bX = *(*int32)(unsafe.Add(a, uint32(w+8)))
	bY = bW << (uint(bX) % 32)
	if 32 <= bX {
		goto aA
	}
	bZ = bY
aB:
	b0 = bV | bZ
	*(*int32)(unsafe.Add(a, uint32(aI))) = b0
	b1 = b0
	b2 = bV
	b3 = aI
	b4 = bY
	b5 = ae
	b6 = aG
	goto U
ax:
	ae = W
	goto ay
az:
	bS = *(*int32)(unsafe.Add(a, uint32(w+12)))
	bT = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = bT
	*(*int32)(unsafe.Add(a, uint32(b+40))) = bS
	k = bT
	l = b
	n = bS
	h = -217
	o = ae
	p = aG
	q = ad
	goto a
aA:
	bZ = bW
	goto aB
V:
	b7 = ai
	goto W
X:
	m.G0 = j + 16
	m.StepsLeft = c
	return h
Y:
	b8 = aL
	goto Z
ab:
	dQ = *(*int32)(unsafe.Add(a, uint32(b9+aS)))
	i = dQ
	b = ca
	bd = aS
	be = cb
	bf = cc
	f = cd
	j = ce
	s = cf
	d = cg
	goto p
}
func Fn9244(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, bT, bU, bV, bW, bX, v, bY, bZ, b0, b1, b2, c, d, aY, K int32
	var l, b3, b4, b5, b6, b7, b8, b9, e, ca, o, cb, L, N, p, cc int32
	var aZ, ak, cd, a0, ce, cf, cg, O, ch, ci, a1, cj, al, ck, w, cl int32
	var cm, a2, a3, P, am, q, cn, Q, an, ao, co, cp, cq, a4, cr, a5 int32
	var a6, cs, a7, R, x, ct, cu, cv, a8, ap, r, cw, cx, S, cy, aq int32
	var cz, cA, cB, cC, cD, T, cE, cF, cG, cH, ar, U, a9, ba, cI, cJ int32
	var cK, cL, cM, cN, cO, bb, cP, cQ, as, bc, at, au, cR, bd, be, cS int32
	var cT, bf, cU, cV, cW, cX, cY, cZ, c0, V, c1, c2, c3, bg, c4, av int32
	var c5, y, c6, c7, W, c8, aw, c9, da, db, dc, dd, X, de, df, dg int32
	var dh, ax, Y, bh, bi, di, dj, dk, dl, dm, dn, do, bj, dp, dq, ay int32
	var bk, az, aA, dr, bl, bm, ds, dt, bn, du, dv, dw, dx, dy, dz, dA int32
	var Z, dB, dC, dD, bo, dE, aa, dF, bp, bq, aB, ab, dG, ac, dH, dI int32
	var dJ, dK, dL, s, dM, dN, dO, dP, dQ, dR, aC, ad, aD, z, aE, br int32
	var dS, dT, dU, dV, dW, dX, dY, aF, dZ, d0, n, aG, ae, aH, A, d1 int32
	var bs, aI, d2, bt, bu, d3, d4, aJ, d5, bv, aK, aL, d6, d7, bw, d8 int32
	var bx, d9, by, bz, bA, bB, ea, eb, ec, ed, ee, ef, t, eg, eh, ei int32
	var bC, ej, bD, bE, bF, af, ag, ek, bG, B, u, el, bH, bI, aM, C int32
	var D, em, ah, aN, aO, en, eo, ep, bJ, eq, bK, er, bL, ai, es, et int32
	var bM, bN, bO, eu, E, F, G, H, ev, ew, ex, aP, aQ, aR, aS, ey int32
	var ez, eA, aT, aU, aV, aW, eB, eC, aj, eD, eE, eF, aX, bP, bQ, bR int32
	var bS, eG, eH, eI, f, g, h, i, j, k, eJ, eK, eL, eM, eN, eO int32
	var I, eP, eQ, eR int32
	J = 0
	bT = m.G1
	if bT == 2 {
		goto g
	}
	c = l0
	d = l1
	aY = J
	K = J
	l = J
h:
	b3 = m.G1
	if b3 == 2 {
		goto i
	}
	e = J
j:
	ca = m.G1
	if ca != 0 {
		goto k
	}
	o = base.B2i32(c == 0)
l:
	cb = m.G1
	if cb == 0 {
		goto m
	}
	N = o
	p = K
n:
	cc = m.G1
	if N != 0 {
		goto o
	}
	aZ = 1
p:
	ak = 0
	cd = m.G1
	if base.B2i32(cd == ak)|base.B2i32(e == ak) != 0 {
		goto q
	}
	a0 = ak
r:
	if a0 != 0 {
		goto s
	}
t:
	cf = m.G1
	if cf == 0 {
		goto u
	}
	O = N
v:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	al = O
x:
	ck = m.G1
	if ck != 0 {
		goto y
	}
	w = base.B2i32(al == 0)
z:
	cl = m.G1
	if cl == 0 {
		goto A
	}
	P = w
	am = p
	q = l
B:
	cn = m.G1
	if cn == 0 {
		goto C
	}
	ao = am
D:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
F:
	cq = m.G1
	if cq == 0 {
		goto G
	}
	a4 = ao
H:
	cr = m.G1
	if cr == 0 {
		goto I
	}
	R = P
	x = a4
J:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
L:
	cv = m.G1
	if cv == 0 {
		bE = d
		bF = R
		af = x
		ag = q
		goto M
	}
	a8 = R
	ap = x
	r = q
N:
	cw = m.G1
	if cw == 0 {
		goto O
	}
	S = a8
P:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(e == 4) != 0 {
		goto Q
	}
	av = S
R:
	c5 = m.G1
	if c5 != 0 {
		goto S
	}
	y = base.B2i32(av == 0)
T:
	c6 = m.G1
	if c6 == 0 {
		goto U
	}
	W = ap
V:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 5) != 0 {
		goto W
	}
	aa = y
X:
	dF = m.G1
	if dF == 0 {
		goto Y
	}
	bq = aa
Z:
	aB = bq
	ab = W
aa:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
	bD = d
ac:
	bE = bD
	bF = aB
	af = ab
	ag = r
M:
	ek = m.G1
	if ek == 0 {
		goto ad
	}
	B = bE
	u = bF
ae:
	el = m.G1
	if el == 0 {
		goto af
	}
	aM = B
	C = af
	D = ag
ag:
	em = m.G1
	if em == 0 {
		goto ah
	}
	aO = aM
ai:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(e == 7) != 0 {
		goto aj
	}
ak:
	ep = m.G1
	if ep == 0 {
		goto al
	}
	bJ = aO
am:
	eq = m.G1
	if eq == 0 {
		goto an
	}
	ai = bJ
ao:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(e == 8) != 0 {
		goto ap
	}
aq:
	bM = ai
	bN = C
	bO = D
ar:
	eu = m.G1
	if eu == 0 {
		goto as
	}
	E = bM
	F = u
	G = bN
	H = bO
b:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 9) != 0 {
		goto at
	}
au:
	ex = m.G1
	if ex == 0 {
		goto av
	}
	aP = E
	aQ = F
	aR = G
	aS = H
aw:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 10) != 0 {
		goto ax
	}
ay:
	eA = m.G1
	if eA == 0 {
		goto az
	}
	aT = aP
	aU = aQ
	aV = aR
	aW = aS
aA:
	eB = m.G1
	if eB == 0 {
		goto aB
	}
	aj = c
aC:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(e == 11) != 0 {
		goto aD
	}
aE:
	eF = m.G1
	if eF == 0 {
		goto aF
	}
	aX = aj
	bP = aT
	bQ = aU
	bR = aV
	bS = aW
aG:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(e == 12) != 0 {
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
g:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 20
	bX = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(v)))
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = bY
	d = b2
	aY = bZ
	K = b0
	l = b1
	goto h
a:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = k
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = j
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 20
	m.StepsLeft = b
	return 0
i:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	e = b9
	goto j
k:
	o = aY
	goto l
m:
	if o != 0 {
		E = d
		F = o
		G = K
		H = l
		goto b
	}
	if c&3 != 0 {
		E = d
		F = o
		G = K
		H = l
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L&2048 != 0 {
		E = d
		F = o
		G = L
		H = l
		goto b
	}
	N = base.B2i32(L&16415 != 16389)
	p = L
	goto n
o:
	aZ = cc
	goto p
q:
	a0 = aZ
	goto r
s:
	m.StepsLeft = b - 1
	Fn9517(m, c)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		f = c
		g = d
		h = N
		i = p
		j = l
		k = 0
		goto a
	}
	goto t
u:
	cg = *(*int32)(unsafe.Add(a, _consts[80]))
	O = cg
	goto v
w:
	m.StepsLeft = b - 1
	ci = Fn7598(m, d, O)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cj = m.G1
	if cj == a1 {
		f = c
		g = d
		h = O
		i = p
		j = l
		k = a1
		goto a
	}
	al = ci
	goto x
y:
	w = al
	goto z
A:
	if w != 0 {
		a8 = w
		ap = p
		r = l
		goto N
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if cm&31 != 12 {
		aP = d
		aQ = w
		aR = p
		aS = l
		goto aw
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a3 = a2 & -2
	P = a3
	am = a3
	q = a2
	goto B
C:
	Q = am
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 27862220 {
		a4 = Q
		goto H
	}
	an = *(*int32)(unsafe.Add(a, uint32(Q+52)))
	if an != 0 {
		Q = an
		goto aK
	}
	ao = an
	goto D
E:
	m.StepsLeft = b - 1
	Fn5076(m, P, 27862220)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		f = c
		g = d
		h = P
		i = ao
		j = q
		k = 2
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	a5 = c + 20
	a6 = q & 1
	if a6 != 0 {
		goto aL
	}
	cs = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = cs
aM:
	R = a6
	x = a7
	goto J
aL:
	a7 = a5
	goto aM
K:
	m.StepsLeft = b - 1
	Fn9189(m, d, 4394, x)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		f = c
		g = d
		h = R
		i = x
		j = q
		k = 3
		goto a
	}
	goto L
O:
	cx = *(*int32)(unsafe.Add(a, _consts[81]))
	S = cx
	goto P
Q:
	aq = 0
	cz = m.G1
	if cz == 2 {
		goto aN
	}
	ar = d
	U = S
	a9 = aq
	ba = aq
aO:
	cI = m.G1
	if cI == 2 {
		goto aP
	}
	bb = aq
aQ:
	cP = m.G1
	if cP == 0 {
		goto aR
	}
	at = a9
	au = ba
aS:
	cR = m.G1
	bd = 0
	if base.B2i32(cR == bd)|base.B2i32(bb == bd) != 0 {
		goto aT
	}
	bf = U
aU:
	cU = m.G1
	if cU == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c4 = m.G1
	if c4 == 1 {
		f = c
		g = d
		h = S
		i = ap
		j = r
		k = 4
		goto a
	}
	av = bg
	goto R
aN:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 16
	cD = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(T)))
	cF = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(T)+12))
	ar = cE
	U = cF
	a9 = cH
	ba = cG
	goto aO
aW:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = be
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(V))) = ar
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = at
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 16
	bg = 0
	goto c
aP:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	bb = cO
	goto aQ
aR:
	cQ = m.G0
	as = cQ - 16
	m.G0 = as
	bc = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bc
	at = bc
	au = as
	goto aS
aT:
	be = 0
	m.StepsLeft = b - 1
	cS = Fn10847(m, at, ar, U, be)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		goto aW
	}
	bf = cS
	goto aU
aV:
	m.G0 = au + 16
	bg = bf
	goto c
S:
	y = av
	goto T
U:
	if y != 0 {
		W = 3169
		goto V
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[81]))
	aB = y
	ab = c7
	goto aa
W:
	aw = 0
	c9 = m.G1
	if c9 == 2 {
		goto aX
	}
	ax = d
	Y = 3169
	bh = aw
	bi = aw
aY:
	di = m.G1
	if di == 2 {
		goto aZ
	}
	bj = aw
a0:
	dp = m.G1
	if dp == 0 {
		goto a1
	}
	az = bh
	aA = bi
a2:
	dr = m.G1
	bl = 0
	if base.B2i32(dr == bl)|base.B2i32(bj == bl) != 0 {
		goto a3
	}
	bn = Y
a4:
	du = m.G1
	if du == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dE = m.G1
	if dE == 1 {
		f = c
		g = d
		h = y
		i = W
		j = r
		k = 5
		goto a
	}
	aa = bo
	goto X
aX:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(X)))
	df = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(X)+12))
	ax = de
	Y = df
	bh = dh
	bi = dg
	goto aY
a6:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = bm
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = az
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 16
	bo = 0
	goto d
aZ:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bj = do
	goto a0
a1:
	dq = m.G0
	ay = dq - 16
	m.G0 = ay
	bk = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bk
	az = bk
	aA = ay
	goto a2
a3:
	bm = 0
	m.StepsLeft = b - 1
	ds = Fn10847(m, az, ax, Y, bm)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto a6
	}
	bn = ds
	goto a4
a5:
	m.G0 = aA + 16
	bo = bn
	goto d
Y:
	bp = base.B2i32(aa == 0)
	if aa == 0 {
		aT = d
		aU = bp
		aV = W
		aW = r
		goto aA
	}
	bq = bp
	goto Z
ab:
	ac = 0
	dH = m.G1
	if dH == 2 {
		goto a7
	}
	aC = d
	ad = ab
	aD = ac
	z = 4395
	aE = c
	br = ac
a8:
	dS = m.G1
	if dS == 2 {
		goto a9
	}
	aF = ac
ba:
	dZ = m.G1
	if dZ == 0 {
		goto bb
	}
	ae = aC
	aH = aD
	A = br
bc:
	d1 = m.G1
	if ae != 0 {
		goto bd
	}
	bs = 1
be:
	aI = 0
	d2 = m.G1
	if base.B2i32(d2 == aI)|base.B2i32(aF == aI) != 0 {
		goto bf
	}
	bt = aI
bg:
	if bt != 0 {
		goto bh
	}
	aJ = aH
bi:
	d5 = m.G1
	if d5 == 0 {
		goto bj
	}
	aK = ae
	aL = ad
bk:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(aF == 1) != 0 {
		goto bl
	}
	bx = z
bm:
	d9 = m.G1
	if d9 == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ej = m.G1
	if ej == 1 {
		f = c
		g = d
		h = aB
		i = ab
		j = r
		k = 6
		goto a
	}
	bD = bC
	goto ac
a7:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 24
	dL = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(s)))
	dN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aC = dM
	ad = dN
	aD = dO
	z = dP
	aE = dQ
	br = dR
	goto a8
f:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = bB
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = A
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 24
	bC = 0
	goto e
a9:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	aF = dY
	goto ba
bb:
	d0 = m.G0
	n = d0 - 32
	m.G0 = n
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aG
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aC
	ae = base.B2i32(z == aG)
	aH = aG
	A = n
	goto bc
bd:
	bs = d1
	goto be
bf:
	bt = bs
	goto bg
bh:
	bu = 0
	m.StepsLeft = b - 1
	d3 = Fn8050(m, z, aE, bu, -1)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		by = ae
		bz = ad
		bA = aH
		bB = bu
		goto f
	}
	aJ = d3
	goto bi
bj:
	bv = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = bv
	aK = A + 8
	aL = bv
	goto bk
bl:
	m.StepsLeft = b - 1
	d7 = Fn11041(m, 5019, aK, aJ, aL)
	a = m.M
	b = m.StepsLeft
	bw = 1
	d8 = m.G1
	if d8 == bw {
		by = aK
		bz = aL
		bA = aJ
		bB = bw
		goto f
	}
	bx = d7
	goto bm
bn:
	m.G0 = A + 32
	bC = bx
	goto e
ad:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	B = bG
	u = base.B2i32(33554431 < uint32(bG))
	goto ae
af:
	if u != 0 {
		bM = B
		bN = af
		bO = ag
		goto ar
	}
	if B&31 != 12 {
		aX = c
		bP = B
		bQ = u
		bR = af
		bS = ag
		goto aG
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bI = bH & -2
	aM = bI
	C = bH
	D = bI
	goto ag
ah:
	ah = aM
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 27862220 {
		bJ = ah
		goto am
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ah+52)))
	if aN != 0 {
		ah = aN
		goto bo
	}
	aO = aN
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5076(m, D, 27862220)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		f = c
		g = aO
		h = u
		i = C
		j = D
		k = 7
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bK = c + 20
	if C&1 != 0 {
		goto bp
	}
	er = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = er
bq:
	ai = bL
	goto ao
bp:
	bL = bK
	goto bq
ap:
	m.StepsLeft = b - 1
	Fn9443(m, ai)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		f = c
		g = ai
		h = u
		i = C
		j = D
		k = 8
		goto a
	}
	goto aq
as:
	m.StepsLeft = b
	return c
at:
	m.StepsLeft = b - 1
	Fn5180(m, c)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		f = c
		g = E
		h = F
		i = G
		j = H
		k = 9
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn5077(m, c, 25185210)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		f = c
		g = aP
		h = aQ
		i = aR
		j = aS
		k = 10
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	eC = *(*int32)(unsafe.Add(a, _consts[14]))
	aj = eC
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5036(m, aj, 25271100, 0)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		f = aj
		g = aT
		h = aU
		i = aV
		j = aW
		k = 11
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	m.StepsLeft = b - 1
	Fn5077(m, aX, 25185210)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		f = aX
		g = bP
		h = bQ
		i = bR
		j = bS
		k = 12
		goto a
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9313(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, ce, cf, cg, ch, ci, w, cj, ck, cl, cm, cn, aW, aX, ac, aY int32
	var aZ, co, cp, cq, cr, cs, ct, cu, c, cv, cw, a0, a1, cx, O, x int32
	var j, P, cy, a2, a3, a4, ad, cz, cA, cB, cC, cD, ae, cE, cF, af int32
	var a5, cG, cH, cI, cJ, cK, cL, cM, ag, cN, cO, a6, k, a7, cP, cQ int32
	var cR, a8, cS, cT, cU, cV, a9, cW, cX, ba, cY, cZ, c0, c1, c2, c3 int32
	var ah, c4, c5, c6, bb, c7, i, c8, c9, bc, da, l, db, Q, dc, bd int32
	var be, ai, dd, aj, de, df, dg, dh, di, dj, dk, bf, dl, dm, dn, do int32
	var dp, dq, dr, ak, ds, dt, al, R, bg, du, dv, bh, dw, dx, dy, bi int32
	var dz, bj, dA, dB, dC, bk, dD, dE, dF, dG, dH, bl, dI, dJ, dK, dL int32
	var dM, bm, dN, n, dO, bn, bo, dP, y, o, dQ, bp, bq, am, dR, dS int32
	var dT, dU, dV, an, dW, dX, ao, br, dY, dZ, d0, d1, d2, d3, d4, ap int32
	var d5, d6, bs, p, bt, d7, d8, d9, bu, ea, eb, ec, ed, bv, ee, ef int32
	var bw, eg, eh, ei, ej, ek, el, aq, em, en, eo, bx, ep, q, eq, z int32
	var er, es, et, eu, ev, ew, ex, r, ey, ez, eA, eB, eC, eD, eE, eF int32
	var by, eG, eH, bz, ar, eI, as, bA, at, au, eJ, bB, eK, bC, A, eL int32
	var eM, eN, eO, eP, bD, eQ, eR, eS, eT, eU, av, eV, s, eW, aw, eX int32
	var ax, S, ay, az, aA, T, bE, B, C, bF, aB, eY, eZ, e0, u, e1 int32
	var bG, bH, aC, aD, e2, bI, bJ, e3, aE, D, e4, e5, e6, U, e7, E int32
	var e8, e9, fa, fb, fc, F, fd, fe, ff, fg, fh, aF, aG, G, bK, bL int32
	var fi, fj, fk, fl, fm, fn, fo, aH, fp, fq, aI, bM, fr, aJ, bN, V int32
	var fs, ft, W, fu, bO, bP, fv, fw, aK, fx, fy, fz, fA, aL, fB, fC int32
	var bQ, fD, bR, fE, bS, bT, bU, fF, fG, fH, fI, fJ, fK, H, fL, fM int32
	var fN, bV, fO, I, fP, fQ, fR, bW, fS, aM, fT, fU, J, fV, bX, X int32
	var bY, bZ, b0, b1, fW, fX, b2, aN, fY, b3, b4, b5, b6, K, fZ, v int32
	var b7, b8, f0, L, f1, Y, aO, f2, f3, Z, aa, aP, ab, f4, b9, f5 int32
	var f6, f7, aQ, aR, aS, aT, f8, f9, ga, d, e, f, g, h, gb, gc int32
	var gd, ge, gf, gg, N, gh, gi, gj int32
	var gk, ca, cb, aU, gl, cc, cd, aV, gm int64
	_, _, _, _ = dt, fQ, fZ, f5
	t = 0
	ce = m.G1
	if ce == 2 {
		goto p
	}
	aW = t
	aX = t
	ac = t
	aY = t
	aZ = t
q:
	co = m.G1
	if co == 2 {
		goto r
	}
	c = t
s:
	cv = m.G1
	if cv == 0 {
		goto t
	}
	O = aW
	x = aX
	j = aY
	P = aZ
u:
	cy = m.G1
	a2 = 0
	if base.B2i32(cy == a2)|base.B2i32(c == a2) != 0 {
		goto v
	}
	i = ac
w:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(c == 1) != 0 {
		goto x
	}
	l = O
y:
	db = m.G1
	if db == 0 {
		goto z
	}
	Q = x
A:
	dc = m.G1
	if dc == 0 {
		goto B
	}
	ai = Q
C:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(c == 2) != 0 {
		goto D
	}
	n = l
E:
	dO = m.G1
	if dO == 0 {
		goto F
	}
	y = ai
	o = j
G:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(c == 3) != 0 {
		goto H
	}
	q = n
I:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(c == 4) != 0 {
		goto J
	}
	s = i
K:
	eW = m.G1
	if eW != 0 {
		goto L
	}
	aw = base.B2i32(s == 0)
M:
	eX = m.G1
	if aw|eX == 0 {
		goto N
	}
	aB = aw
O:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(c == 5) != 0 {
		goto P
	}
	u = s
Q:
	e1 = m.G1
	if e1 == 0 {
		goto R
	}
	bH = aB
S:
	aC = bH
	aD = u
T:
	e2 = m.G1
	if e2 == 0 {
		goto U
	}
	bI = aC
	bJ = aD
V:
	e3 = m.G1
	if e3 != 0 {
	}
	aE = bI
	D = bJ
W:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(c == 6) != 0 {
		goto X
	}
Y:
	e6 = m.G1
	if e6 != 0 {
		goto Z
	}
	U = 0
aa:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(c == 7) != 0 {
		goto ab
	}
	I = q
ac:
	fP = m.G1
	if fP == 0 {
		goto ad
	}
	Z = I
	aa = U
	aP = D
	ab = o
ae:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(c == 8) != 0 {
		goto af
	}
ag:
	f7 = m.G1
	if f7 == 0 {
		goto ah
	}
	aQ = Z
	aR = aa
	aS = aP
	aT = ab
f:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(c == 9) != 0 {
		goto ai
	}
aj:
	ga = m.G1
	if ga == 0 {
		goto ak
	}
	m.StepsLeft = b
	return
p:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 20
	ci = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	ck = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aW = cj
	aX = cn
	ac = cm
	aY = ck
	aZ = cl
	goto q
a:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = h
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(N))) = d
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = P
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 20
	m.StepsLeft = b
	return
r:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	c = cu
	goto s
t:
	cw = m.G0
	a0 = cw - 16
	m.G0 = a0
	a1 = 381
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(a1)
	cx = *(*int32)(unsafe.Add(a, _consts[1]))
	O = 1524
	x = cx
	j = a1
	P = a0
	goto u
v:
	a3 = 524288
	a4 = 20
	ad = 0
	cz = m.G1
	if cz == 2 {
		goto al
	}
	af = x
	a5 = ad
	ca = 0
am:
	cG = m.G1
	if cG == 2 {
		goto an
	}
	ag = ad
ao:
	cN = m.G1
	if cN == 0 {
		goto ap
	}
	k = a5
	aU = ca
	a7 = ad
aq:
	cP = m.G1
	if cP == 0 {
		goto ar
	}
as:
	cR = m.G1
	a8 = 0
	if base.B2i32(cR == a8)|base.B2i32(ag == a8) != 0 {
		goto at
	}
au:
	cT = m.G1
	if cT == 0 {
		goto av
	}
aw:
	cU = m.G1
	if cU == 0 {
		goto ax
	}
ay:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(ag == 1) != 0 {
		goto az
	}
aA:
	cX = m.G1
	if cX == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c7 = m.G1
	if c7 == 1 {
		d = O
		e = x
		f = ac
		g = j
		h = 0
		goto a
	}
	i = bb
	goto w
al:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 16
	cD = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(ae)))
	gk = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = cE
	a5 = cF
	ca = gk
	goto am
h:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ba
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = k
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = aU
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	bb = 0
	goto g
an:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	ag = cM
	goto ao
ap:
	cO = m.G0
	a6 = cO - 16
	m.G0 = a6
	cb = base.I64_extend_i32_u(a3) * base.I64_extend_i32_u(a4)
	k = a6
	aU = cb
	a7 = base.B2i32(int64(uint64(cb)>>32) == 0)
	goto aq
ar:
	if a7 != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	cQ = Fn5585(m)
	a = m.M
	b = m.StepsLeft
	if cQ != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(k))) = a3
	goto as
at:
	m.StepsLeft = b - 1
	Fn5586(m, af, 25172870, k)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		ba = 0
		goto h
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.G0 = k + 16
	bb = base.I32_wrap_i64(aU)
	goto g
az:
	m.StepsLeft = b - 1
	Fn5587(m)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	cW = m.G1
	if cW == a9 {
		ba = a9
		goto h
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	c9 = Fn12381(m, 0, i, 3, 34, -1, 0)
	a = m.M
	b = m.StepsLeft
	bc = 1
	da = m.G1
	if da == bc {
		d = O
		e = x
		f = i
		g = j
		h = bc
		goto a
	}
	l = c9
	goto y
z:
	*(*int32)(unsafe.Add(a, _consts[83])) = l
	Q = base.B2i32(l != -1)
	goto A
B:
	if Q == 0 {
		goto aC
	}
	bd = *(*int32)(unsafe.Add(a, _consts[83]))
	be = base.B2i32(bd == 0)
	if bd == 0 {
		aQ = l
		aR = be
		aS = i
		aT = j
		goto f
	}
	ai = be
	goto C
aC:
	*(*int32)(unsafe.Add(a, _consts[83])) = 0
	aQ = l
	aR = Q
	aS = i
	aT = j
	goto f
D:
	aj = 0
	de = m.G1
	if de == 2 {
		goto aD
	}
	bf = aj
aE:
	dl = m.G1
	if dl == 2 {
		goto aF
	}
	ak = aj
aG:
	ds = m.G1
	if ds == 0 {
		goto aH
	}
	R = bf
	bg = aj
aI:
	du = m.G1
	if du == 0 {
		goto aJ
	}
aK:
	dv = m.G1
	bh = 0
	if base.B2i32(dv == bh)|base.B2i32(ak == bh) != 0 {
		goto aL
	}
aM:
	dx = m.G1
	if dx == 0 {
		goto aN
	}
aO:
	dy = m.G1
	if R != 0 {
		goto aP
	}
	bi = 1
aQ:
	if bi != 0 {
		goto aR
	}
aS:
	dC = m.G1
	if dC == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dN = m.G1
	if dN == 1 {
		d = l
		e = ai
		f = i
		g = j
		h = 2
		goto a
	}
	n = bm
	goto E
aD:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	bf = dk
	goto aE
j:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = bk
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bl = 4
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + bl
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = R
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + bl
	bm = 0
	goto i
aF:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ak = dr
	goto aG
aH:
	dt = 28472740
	al = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, _consts[84])) = al + 1
	R = al
	bg = base.B2i32(uint32(al) < 268435456)
	goto aI
aJ:
	if bg != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = 268435456
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn9938(m)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		bk = 0
		goto j
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	bi = dy
	goto aQ
aR:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(ak == 1) != 0 {
		goto aU
	}
aV:
	dB = m.G1
	if dB == 0 {
		goto aW
	}
	goto aS
aU:
	m.StepsLeft = b - 1
	Fn9938(m)
	a = m.M
	b = m.StepsLeft
	bj = 1
	dA = m.G1
	if dA == bj {
		bk = bj
		goto j
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	bm = R<<4 | 15
	goto i
F:
	*(*int32)(unsafe.Add(a, _consts[85])) = n
	bn = int32(uint32(n) >> 4)
	if 174 < uint32(n) {
		goto aX
	}
	bo = n
aY:
	*(*int32)(unsafe.Add(a, _consts[86])) = bo
	dP = *(*int32)(unsafe.Add(a, _consts[1]))
	y = dP
	o = bn
	goto G
aX:
	bo = bn
	goto aY
H:
	bp = 16777216
	bq = 16
	am = 0
	dR = m.G1
	if dR == 2 {
		goto aZ
	}
	ao = y
	br = am
	cc = 0
a0:
	dY = m.G1
	if dY == 2 {
		goto a1
	}
	ap = am
a2:
	d5 = m.G1
	if d5 == 0 {
		goto a3
	}
	p = br
	aV = cc
	bt = am
a4:
	d7 = m.G1
	if d7 == 0 {
		goto a5
	}
a6:
	d9 = m.G1
	bu = 0
	if base.B2i32(d9 == bu)|base.B2i32(ap == bu) != 0 {
		goto a7
	}
a8:
	eb = m.G1
	if eb == 0 {
		goto a9
	}
ba:
	ec = m.G1
	if ec == 0 {
		goto bb
	}
bc:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(ap == 1) != 0 {
		goto bd
	}
be:
	ef = m.G1
	if ef == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ep = m.G1
	if ep == 1 {
		d = n
		e = y
		f = i
		g = o
		h = 3
		goto a
	}
	q = bx
	goto I
aZ:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 16
	dV = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(an)))
	gl = *(*int64)(unsafe.Add(a, uint32(an)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = dW
	br = dX
	cc = gl
	goto a0
l:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bw
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = p
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = aV
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 16
	bx = 0
	goto k
a1:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	ap = d4
	goto a2
a3:
	d6 = m.G0
	bs = d6 - 16
	m.G0 = bs
	cd = base.I64_extend_i32_u(bp) * base.I64_extend_i32_u(bq)
	p = bs
	aV = cd
	bt = base.B2i32(int64(uint64(cd)>>32) == 0)
	goto a4
a5:
	if bt != 0 {
		goto ba
	}
	m.StepsLeft = b - 1
	d8 = Fn5585(m)
	a = m.M
	b = m.StepsLeft
	if d8 != 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn5586(m, ao, 25172870, p)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		bw = 0
		goto l
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	m.G0 = p + 16
	bx = base.I32_wrap_i64(aV)
	goto k
bd:
	m.StepsLeft = b - 1
	Fn5587(m)
	a = m.M
	b = m.StepsLeft
	bv = 1
	ee = m.G1
	if ee == bv {
		bw = bv
		goto l
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	z = 0
	er = m.G1
	if er == 2 {
		goto bg
	}
	r = 25320909
bh:
	ey = m.G1
	ez = m.G1
	if ez == 2 {
		goto bi
	}
	by = z
bj:
	if base.B2i32(ey == 0)|base.B2i32(by == 0) != 0 {
		goto bk
	}
bl:
	eH = m.G1
	if eH == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eV = m.G1
	if eV == 1 {
		d = q
		e = y
		f = i
		g = o
		h = 4
		goto a
	}
	s = av
	goto K
bg:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	r = ex
	goto bh
bn:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = 0
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	bD = 4
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + bD
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = r
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + bD
	av = 0
	goto c
bi:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	by = eF
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn12505(m)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		goto bn
	}
	goto bl
bm:
	m.StepsLeft = b - 1
	bz = Fn12668(m, r, 61)
	a = m.M
	b = m.StepsLeft
	if r == bz {
		goto bo
	}
	ar = bz - r
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(ar+r))))
	if eI != 0 {
		A = z
		goto b
	}
	as = *(*int32)(unsafe.Add(a, _consts[87]))
	if as == 0 {
		A = z
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(as)))
	if bA == 0 {
		A = z
		goto b
	}
	at = bA
	au = as + 4
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	eJ = Fn12678(m, r, at, ar)
	a = m.M
	b = m.StepsLeft
	if eJ == 0 {
		goto bq
	}
br:
	bC = *(*int32)(unsafe.Add(a, uint32(au)))
	if bC != 0 {
		at = bC
		au = au + 4
		goto bp
	}
	A = z
b:
	av = A
	goto c
bo:
	av = 0
	goto c
bs:
	A = bB + 1
	goto b
bq:
	bB = at + ar
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if eK == 61 {
		goto bs
	}
	goto br
L:
	aw = y
	goto M
N:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	S = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if S == 0 {
		B = ax
		C = S
		goto d
	}
	if ax != S {
		B = ax
		C = S
		goto d
	}
	ay = 25271053
	az = s + 1
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if T == 0 {
		B = aA
		C = T
		goto d
	}
	bE = 1
	if aA == T {
		ay = ay + bE
		az = az + bE
		goto bt
	}
	B = aA
	C = T
d:
	bF = base.B2i32(C-B == 0)
	if C-B == 0 {
		aC = bF
		aD = s
		goto T
	}
	aB = bF
	goto O
P:
	m.StepsLeft = b - 1
	eZ = Fn12381(m, 0, q, 3, 34, -1, 0)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		d = q
		e = aB
		f = s
		g = o
		h = 5
		goto a
	}
	u = eZ
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[89])) = u
	*(*int32)(unsafe.Add(a, _consts[90])) = 0
	bG = base.B2i32(u != -1)
	if u != -1 {
		bI = bG
		bJ = u
		goto V
	}
	bH = bG
	goto S
U:
	*(*int32)(unsafe.Add(a, _consts[90])) = 16777216
	*(*int32)(unsafe.Add(a, _consts[89])) = 0
	aE = aC
	D = aD
	goto W
X:
	m.StepsLeft = b - 1
	Fn5724(m, 28507396)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		d = q
		e = aE
		f = D
		g = o
		h = 6
		goto a
	}
	goto Y
Z:
	U = aE
	goto aa
ab:
	E = 0
	e8 = m.G1
	if e8 == 2 {
		goto bu
	}
	aF = E
	aG = 1
	G = 27862300
	bK = E
	bL = E
bv:
	fi = m.G1
	if fi == 2 {
		goto bw
	}
	aH = E
bx:
	fp = m.G1
	if fp == 0 {
		goto by
	}
	aJ = bK
	bN = E
	V = bL
bz:
	fs = m.G1
	if fs == 0 {
		goto bA
	}
	W = aF
bB:
	fu = m.G1
	bO = 0
	if base.B2i32(fu == bO)|base.B2i32(aH == bO) != 0 {
		goto bC
	}
bD:
	fw = m.G1
	if fw == 0 {
		goto bE
	}
	aK = W
bF:
	fx = m.G1
	if fx == 0 {
		goto bG
	}
	aL = V
bH:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(aH == 1) != 0 {
		goto bI
	}
	bR = G
bJ:
	fE = m.G1
	if fE == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fO = m.G1
	if fO == 1 {
		d = q
		e = U
		f = D
		g = o
		h = 7
		goto a
	}
	I = bV
	goto ac
bu:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 20
	fc = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(F)))
	fe = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aF = fd
	aG = fe
	G = ff
	bK = fh
	bL = fg
	goto bv
n:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = bU
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bS
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aJ
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 20
	bV = 0
	goto m
bw:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 4
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	aH = fo
	goto bx
by:
	fq = m.G0
	aI = fq - 16
	m.G0 = aI
	m.StepsLeft = b - 1
	bM = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bM
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(G+60))))
	aJ = aI
	bN = base.B2i32(fr&2 == 0)
	V = bM
	goto bz
bA:
	if bN != 0 {
		aK = aF
		goto bF
	}
	ft = *(*int32)(unsafe.Add(a, _consts[57]))
	W = ft
	goto bB
bC:
	bP = 0
	m.StepsLeft = b - 1
	Fn5036(m, W, 25300009, bP)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		bS = W
		bT = V
		bU = bP
		goto n
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	fy = *(*int32)(unsafe.Add(a, uint32(V+28)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy+12)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz+328)))
	aL = fA
	goto bH
bI:
	m.StepsLeft = b - 1
	fC = Fn5610(m, aL, aK, 0, aG, G, 24)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	fD = m.G1
	if fD == bQ {
		bS = aK
		bT = aL
		bU = bQ
		goto n
	}
	bR = fC
	goto bJ
bK:
	m.G0 = aJ + 16
	bV = bR
	goto m
ad:
	fQ = 28507396
	*(*int32)(unsafe.Add(a, _consts[91])) = I
	fR = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = fR | 256
	bW = *(*int32)(unsafe.Add(a, _consts[91]))
	fS = m.G0
	aM = fS - 16
	m.G0 = aM
	fT = *(*int32)(unsafe.Add(a, _consts[61]))
	if fT == 0 {
		goto bL
	}
bM:
	J = *(*int32)(unsafe.Add(a, uint32(bW&-65536)))
	gm = *(*int64)(unsafe.Add(a, uint32(J+8)))
	fV = *(*int32)(unsafe.Add(a, uint32(J+4)))
	bX = base.I32_wrap_i64(int64(uint64(gm*base.I64_extend_i32_u(bW-fV)) >> 48))
	X = int32(1) << (uint(bX) % 32)
	bY = J + int32(uint32(bX)>>5)<<2
	bZ = bY + 1340
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if X&b0 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = int32(int64(X) | int64(b0))
	b1 = J + 28
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	fX = fW | 16
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(fX)
	b2 = *(*int32)(unsafe.Add(a, uint32(J+36)))
	aN = b2 + 512
	fY = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = fY + 1
	b3 = bY + 1596
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if b4&X == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4 & int32(int64(X)^int64(int32(-1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if b5 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b2+512))) = b5 - 1
e:
	m.G0 = aM + 16
	b6 = D
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, _consts[92]))
	if 524286 < uint32(K) {
		Y = U
		aO = b6
		goto o
	}
	fZ = 28507392
	v = *(*int32)(unsafe.Add(a, _consts[92]))
	if v == K {
		goto bO
	}
	b7 = v
bP:
	*(*int32)(unsafe.Add(a, _consts[92])) = b7
	if K != v {
		b6 = v
		goto bN
	}
	b8 = 0
	f0 = *(*int32)(unsafe.Add(a, _consts[83]))
	L = f0 + K*20
	if L == b8 {
		Y = b8
		aO = v
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(L))) = 0
	f1 = 0
	*(*uint8)(unsafe.Add(a, uint32(L+16))) = uint8(f1)
	*(*int32)(unsafe.Add(a, uint32(L+12))) = 524287
	Y = L
	aO = v
o:
	f2 = 0
	*(*uint16)(unsafe.Add(a, uint32(Y+17))) = uint16(f2)
	f3 = *(*int32)(unsafe.Add(a, _consts[86]))
	Z = P + 15
	aa = Y
	aP = aO
	ab = f3
	goto ae
bL:
	m.StepsLeft = b - 1
	fU = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = fU
	goto bM
bO:
	b7 = K + 1
	goto bP
af:
	b9 = 1
	m.StepsLeft = b - 1
	f5 = Fn9298(m, aa, ab, 2, Z, b9)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == b9 {
		d = Z
		e = aa
		f = aP
		g = ab
		h = 8
		goto a
	}
	goto ag
ah:
	m.G0 = P + 16
	m.StepsLeft = b
	return
ai:
	m.StepsLeft = b - 1
	Fn5587(m)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		d = aQ
		e = aR
		f = aS
		g = aT
		h = 9
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9401(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, b0, b1, b2, b3, b4, d, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, s, at, au, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, co, cp, cq int32
	var cr, cs, ct, cu, aa, cv, a9, ba, bb, bc, av, bd, be, Q, aw, cw int32
	var bf, cx, bg, B, C, bh, D, bi, R, ax, x, bj, S, ab, T, U int32
	var V, cy, bk, bl, ay, W, E, cz, cA, cB, cC, ac, ad, z, cD, bm int32
	var cE, cF, X, cG, bn, az, aA, cH, bo, cI, bp, t, v, n, o, w int32
	var u, p, q, r, cJ, cK, cL, ae, c, cM, aB, aC, bq, br, cN, bs int32
	var bt, bu, bv, g, j, h, i, bw, k, l, bx, cO, cP, aD, af, cQ int32
	var by, ag, bz, cR, cS, cT, cU, ah, ai, cV, cW, bA, cX, Y, cY, bB int32
	var cZ, bC, c0, bD, bE, bF, bG, bH, Z, bI, c1, bJ, aj, bK, ak, bL int32
	var bM, bN, aE, aF, c2, al, y, F, A, c3, c4, bO, aG, am, an, ao int32
	var ap, aq, ar, c5, c6, c7, G, c8, c9, da, bP, H, I, J, K, L int32
	var N, O, P, db, dc, bQ, bR, bS, bT, as, bU, bV, bW, bX, bY, bZ int32
	var dd, aH, de, df, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, dg int32
	var dh, di, dj, dk, dl, e, dm, dn, do int32
	f = 0
	b0 = m.G1
	if b0 == 2 {
		goto f
	}
	s = l0
	at = l1
	au = l2
	aT = f
	aU = f
	aV = f
	aW = f
	aX = f
	aY = f
	aZ = f
	a0 = f
	a1 = f
	a2 = f
	a3 = f
	a4 = f
	a5 = f
	a6 = f
	a7 = f
	a8 = f
g:
	co = m.G1
	if co == 2 {
		goto h
	}
	aa = f
i:
	cv = m.G1
	if cv == 0 {
		goto j
	}
	av = aT
	bd = aU
	be = aX
	Q = a1
	aw = a5
k:
	cw = m.G1
	if cw == 0 {
		goto l
	}
	bg = aY
	B = aZ
	C = a0
m:
	bh = av
	D = bd
	bi = aV
	R = aW
	ax = be
	x = bg
	bj = a2
	S = a3
	ab = a4
	T = a6
	U = a7
	V = a8
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = m.G1
	if cy == 0 {
		goto o
	}
	ay = bh
	W = bi
	E = bj
p:
	cz = m.G1
	if cz == 0 {
		goto q
	}
	ac = ay
	ad = W
	z = ax
r:
	cD = m.G1
	bm = 0
	if base.B2i32(cD == bm)|base.B2i32(aa == bm) != 0 {
		goto s
	}
	X = ab
t:
	cG = m.G1
	if cG == 0 {
		goto u
	}
	az = ac
	aA = ad
v:
	cH = m.G1
	if cH|az == 0 {
		goto w
	}
	bp = az
x:
	t = bp
	v = D
	n = aA
	o = R
	w = x
	u = S
	p = T
	q = U
	r = V
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = m.G1
	if cJ == 0 {
		goto y
	}
	ae = v
	c = w
z:
	cM = m.G1
	if cM == 0 {
		goto A
	}
	bt = t
	bu = ae
	bv = n
	g = u
	j = p
	h = q
	i = r
B:
	bw = bt
	k = bu
	l = bv
	bx = o
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = m.G1
	if cO == 0 {
		goto D
	}
	aD = bw
	af = bx
E:
	cQ = m.G1
	if cQ == 0 {
		goto F
	}
	ah = aD
	ai = af
G:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(aa == 1) != 0 {
		goto H
	}
	Y = ah
I:
	cY = m.G1
	if cY == 0 {
		goto J
	}
	bG = Y
	bH = ai
K:
	Z = bG
	bI = bH
L:
	c1 = m.G1
	if c1 == 0 {
		goto M
	}
	bM = Z
	bN = k
	aE = l
	aF = bI
N:
	c2 = m.G1
	if c2 == 0 {
		goto O
	}
	al = bM
	y = bN
	F = aE
	A = aF
e:
	c3 = m.G1
	if c3 == 0 {
		goto P
	}
	bO = al
	aG = y
	am = F
	an = A
	ao = g
	ap = j
	aq = h
	ar = i
Q:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(aa == 2) != 0 {
		goto R
	}
	G = aG
S:
	c8 = m.G1
	if c8 == 0 {
		goto T
	}
U:
	da = m.G1
	if da != 0 {
		goto V
	}
	bP = G - 2
W:
	H = bP
	I = am
	J = an
	K = c
	L = ao
	N = ap
	O = aq
	P = ar
b:
	db = m.G1
	if db == 0 {
		goto X
	}
	bQ = z
Y:
	bR = H
	bS = I
	bT = J
	as = bQ
	bU = K
	bV = L
	bW = X
	bX = N
	bY = O
	bZ = P
Z:
	dd = m.G1
	if dd == 0 {
		goto aa
	}
c:
	df = m.G1
	if df == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 76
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
	cf = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+68))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = b5
	at = cn
	au = b6
	aT = b7
	aU = b8
	aV = b9
	aW = ca
	aX = cb
	aY = cc
	aZ = cd
	a0 = ce
	a1 = cf
	a2 = cg
	a3 = ch
	a4 = cj
	a5 = ci
	a6 = ck
	a7 = cl
	a8 = cm
	goto g
d:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = aS
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aL
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aM
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aN
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aO
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = aP
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = aQ
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = aR
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 76
	m.StepsLeft = b
	return 0
h:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aa = cu
	goto i
j:
	a9 = s + 4
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = s + 16
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	av = base.B2i32(uint32(bc) <= uint32(ba))
	bd = ba
	be = bc
	Q = bb
	aw = a9
	goto k
l:
	if av != 0 {
		goto c
	}
	bf = s + 20
	cx = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = cx
	B = s + 3
	C = bf
	goto m
o:
	bk = x + D*12
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ay = base.B2i32(bl == -1)
	W = bk
	E = bl
	goto p
q:
	if ay != 0 {
		bR = D
		bS = W
		bT = R
		as = ax
		bU = x
		bV = S
		bW = ab
		bX = T
		bY = U
		bZ = V
		goto Z
	}
	cA = *(*int32)(unsafe.Add(a, uint32(W+4)))
	cB = *(*int32)(unsafe.Add(a, uint32(W+8)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ac = cC
	ad = cB
	z = cA
	goto r
s:
	m.StepsLeft = b - 1
	cE = m.T0[at].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, ad, E, au)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		aI = ac
		aJ = D
		aK = ad
		aL = R
		aM = x
		aN = S
		aO = ab
		aP = T
		aQ = U
		aR = V
		aS = 0
		goto d
	}
	X = cE
	goto t
u:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	az = base.B2i32(bn != ac)
	aA = bn
	goto v
w:
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	cI = base.B2i32(x == bo)
	if x == bo {
		H = D
		I = aA
		J = R
		K = x
		L = S
		N = T
		O = U
		P = V
		goto b
	}
	bp = cI
	goto x
y:
	cK = *(*int32)(unsafe.Add(a, uint32(C)))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ae = base.B2i32(4 < uint32(cL))
	c = cK
	goto z
A:
	if ae != 0 {
		bO = t
		aG = ae
		am = n
		an = o
		ao = u
		ap = p
		aq = q
		ar = r
		goto Q
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aw)))
	aC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if !(uint32(aC) <= uint32(aB)) {
		bq = 12
		br = s + bq
		cN = *(*int32)(unsafe.Add(a, uint32(br)))
		bs = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
		bt = bs
		bu = aB
		bv = c + aB*bq
		g = aC
		j = br
		h = cN
		i = bs
		goto B
	}
	H = -1
	I = n
	J = o
	K = c
	L = aC
	N = p
	O = q
	P = r
	goto b
D:
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	aD = 0
	af = base.B2i32(E != cP)
	goto E
F:
	if af != 0 {
		Z = aD
		bI = af
		goto L
	}
	by = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ag = base.B2i32(z != by)
	if ag != 0 {
		cT = *(*int32)(unsafe.Add(a, uint32(s+8)))
		cU = *(*int32)(unsafe.Add(a, uint32(cT)))
		ah = by
		ai = cU
		goto G
	}
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	cR = base.B2i32(c != bz)
	if c != bz {
		t = cR
		v = k
		n = l
		o = ag
		w = c
		u = g
		p = j
		q = h
		r = i
		goto a
	}
	cS = base.B2i32(k == -2)
	if k == -2 {
		t = cS
		v = k
		n = l
		o = ag
		w = c
		u = g
		p = j
		q = h
		r = i
		goto a
	}
	H = k
	I = l
	J = ag
	K = c
	L = g
	N = j
	O = h
	P = i
	goto b
H:
	m.StepsLeft = b - 1
	cW = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, z, ah)
	a = m.M
	b = m.StepsLeft
	bA = 1
	cX = m.G1
	if cX == bA {
		aI = ah
		aJ = k
		aK = l
		aL = ai
		aM = c
		aN = g
		aO = X
		aP = j
		aQ = h
		aR = i
		aS = bA
		goto d
	}
	Y = cW
	goto I
J:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	cZ = base.B2i32(i != bB)
	if i != bB {
		t = Y
		v = k
		n = l
		o = cZ
		w = c
		u = g
		p = j
		q = h
		r = i
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	c0 = base.B2i32(g != bC)
	if g != bC {
		t = Y
		v = k
		n = l
		o = c0
		w = c
		u = g
		p = j
		q = h
		r = i
		goto a
	}
	bD = base.B2i32(Y == 0)
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	bF = base.B2i32(h != bE)
	if h != bE {
		t = bD
		v = k
		n = l
		o = bF
		w = c
		u = g
		p = j
		q = h
		r = i
		goto a
	}
	bG = bD
	bH = bF
	goto K
M:
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	aj = base.B2i32(c != bJ)
	if c != bJ {
		al = Z
		y = k
		F = l
		A = aj
		goto e
	}
	if Z != 0 {
		al = Z
		y = k
		F = l
		A = aj
		goto e
	}
	bK = l + 12
	ak = k + 1
	bL = base.B2i32(g != ak)
	if g != ak {
		bw = bL
		k = ak
		l = bK
		bx = aj
		goto C
	}
	bM = bL
	bN = ak
	aE = bK
	aF = aj
	goto N
O:
	H = -1
	I = aE
	J = aF
	K = c
	L = g
	N = j
	O = h
	P = i
	goto b
P:
	if A != 0 {
		t = al
		v = y
		n = F
		o = A
		w = c
		u = g
		p = j
		q = h
		r = i
		goto a
	}
	c4 = base.B2i32(y == -2)
	if y == -2 {
		t = c4
		v = y
		n = F
		o = A
		w = c
		u = g
		p = j
		q = h
		r = i
		goto a
	}
	H = y
	I = F
	J = A
	K = c
	L = g
	N = j
	O = h
	P = i
	goto b
R:
	m.StepsLeft = b - 1
	c6 = Fn9384(m, s, E, z)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		aI = bO
		aJ = aG
		aK = am
		aL = an
		aM = c
		aN = ao
		aO = X
		aP = ap
		aQ = aq
		aR = ar
		aS = 2
		goto d
	}
	G = c6
	goto S
T:
	c9 = base.B2i32(G == -2)
	if G == -2 {
		t = c9
		v = G
		n = am
		o = an
		w = c
		u = ao
		p = ap
		q = aq
		r = ar
		goto a
	}
	goto U
V:
	bP = G
	goto W
X:
	if X == 1 {
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(Q)))
	bQ = dc
	goto Y
aa:
	aH = bR + 1
	de = base.B2i32(uint32(aH) < uint32(as))
	if uint32(aH) < uint32(as) {
		bh = de
		D = aH
		bi = bS
		R = bT
		ax = as
		x = bU
		bj = E
		S = bV
		ab = bW
		T = bX
		U = bY
		V = bZ
		goto n
	}
	goto c
ab:
	m.StepsLeft = b
	return 0
}
func Fn9472(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bJ, bK, bL, bM, bN, F, bO, bP, bQ, bR, bS, bT, c, aV, G int32
	var O, A, aW, bU, bV, bW, bX, bY, bZ, b0, e, b1, b2, aX, P, Q int32
	var b3, Z, t, aa, b4, aY, b5, ab, u, b6, b7, R, S, b8, aZ, b9 int32
	var a0, ca, cb, ac, v, w, cc, a1, cd, ce, f, cf, cg, ch, ci, cj int32
	var ck, a2, cl, cm, aB, ad, cn, co, cp, cq, cr, cs, ct, aC, cu, a3 int32
	var cv, cw, aD, cx, cy, a4, cz, a5, a6, cA, cB, cC, cD, cE, cF, a7 int32
	var cG, cH, cI, a8, cJ, cK, cL, a9, cM, ba, ae, T, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, H, cV, cW, cX, cY, cZ, c0, c1, bb, c2, c3, c4 int32
	var bc, c5, c6, c7, c8, c9, da, bd, db, dc, dd, de, df, dg, dh, af int32
	var di, dj, dk, dl, dm, ag, dn, do, dp, dq, B, aE, U, be, dr, ds int32
	var dt, du, dv, dw, dx, aF, dy, dz, ah, dA, ai, aj, dB, ak, dC, bf int32
	var dD, dE, aG, dF, bg, bh, dG, aH, dH, dI, bi, dJ, bj, dK, bk, bl int32
	var bm, dL, dM, dN, dO, dP, dQ, al, dR, dS, dT, bn, dU, aI, dV, am int32
	var an, V, aJ, ao, dW, aK, ap, aL, bo, aM, dX, aN, bp, C, x, bq int32
	var br, I, dY, D, y, dZ, d0, d1, d2, d3, bs, d, aq, bt, z, o int32
	var d4, J, d5, d6, ar, d7, d8, d9, bu, ea, eb, bv, aO, ec, bw, as int32
	var ed, at, ee, ef, eg, aP, eh, bx, K, ei, au, ej, ek, el, L, em int32
	var by, en, eo, ep, W, eq, er, av, es, bz, et, eu, ev, bA, n, p int32
	var q, r, s, ew, X, aw, ax, ay, az, ex, bB, ey, ez, eA, eB, eC int32
	var aQ, eD, eE, eF, Y, aR, bC, eG, eH, eI, eJ, eK, eL, eM, aS, eN int32
	var eO, aA, bD, eP, bE, bF, eQ, eR, eS, eT, aT, eU, bG, eV, eW, bH int32
	var bI, eX, eY, eZ, e0, e1, e2, aU, e3, e4, e5, e6, e7, g, h, i int32
	var j, k, l, e8, e9, fa, fb, fc, fd, N, fe, ff, fg int32
	_ = cy
	E = 0
	bJ = m.G1
	if bJ == 2 {
		goto j
	}
	c = l0
	aV = E
	G = E
	O = E
	A = E
	aW = E
k:
	bU = m.G1
	if bU == 2 {
		goto l
	}
	e = E
m:
	b1 = m.G1
	if b1 == 0 {
		goto n
	}
	P = aV
	Q = aW
o:
	b3 = m.G1
	if b3 == 0 {
		goto p
	}
	t = P
	aa = O
q:
	b4 = m.G1
	if b4 == 0 {
		goto r
	}
	ab = G
	u = aa
s:
	b6 = m.G1
	if b6 == 0 {
		goto t
	}
	R = ab
	S = A
u:
	b8 = m.G1
	if b8 == 0 {
		goto v
	}
	ac = t
	v = R
	w = S
w:
	cc = m.G1
	a1 = 0
	if base.B2i32(cc == a1)|base.B2i32(e == a1) != 0 {
		goto x
	}
	f = ac
y:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
A:
	cK = m.G1
	if cK == 0 {
		goto B
	}
	ae = c
	T = u
C:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
E:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	aI = ae
G:
	dV = m.G1
	if dV == 0 {
		n = aI
		p = f
		q = v
		r = T
		s = w
		goto b
	}
	am = aI
	an = f
	V = v
	aJ = T
	ao = w
H:
	dW = m.G1
	if dW == 0 {
		goto I
	}
	aK = am
	ap = an
	aL = V
	bo = aJ
	aM = ao
J:
	dX = m.G1
	if dX == 0 {
		goto K
	}
	bp = bo
L:
	C = aK
	x = ap
	bq = aL
	br = bp
	I = aM
M:
	dY = m.G1
	if dY == 0 {
		goto N
	}
	D = bq
	y = br
O:
	dZ = m.G1
	if dZ == 0 {
		goto P
	}
Q:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(e == 4) != 0 {
		goto R
	}
S:
	d2 = m.G1
	if d2 == 0 {
		n = C
		p = x
		q = D
		r = y
		s = I
		goto b
	}
T:
	d3 = m.G1
	if d3 != 0 {
		goto U
	}
	if y != 0 {
		n = C
		p = x
		q = D
		r = y
		s = I
		goto b
	}
	bs = 0
V:
	d = C
	aq = x
	bt = D
	z = I
	o = bs
W:
	d4 = m.G1
	if d4 != 0 {
		goto X
	}
	J = aq & 1073760256
Y:
	d5 = m.G1
	if d5 == 0 {
		goto Z
	}
	ar = aq
aa:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(e == 5) != 0 {
		goto ab
	}
	bu = ar
ac:
	ea = m.G1
	if ea == 0 {
		goto ad
	}
	bv = bu
ae:
	aO = bv
af:
	ec = m.G1
	if ec == 0 {
		goto ag
	}
	as = aO
ah:
	ed = m.G1
	if ed == 0 {
		goto ai
	}
	at = as
aj:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(e == 6) != 0 {
		goto ak
	}
	aP = J
al:
	eh = m.G1
	if eh == 0 {
		goto am
	}
an:
	bx = at
	K = aP
ao:
	ei = m.G1
	if ei != 0 {
		goto ap
	}
	au = Q + 14
aq:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(e == 7) != 0 {
		goto ar
	}
	L = au
as:
	em = m.G1
	if o != 0 {
		goto at
	}
	by = 1
au:
	if by == 0 {
		goto av
	}
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(e == 8) != 0 {
		goto aw
	}
	W = L
ax:
	eq = m.G1
	if eq == 0 {
		goto ay
	}
	av = d
az:
	es = m.G1
	if av != 0 {
		goto aA
	}
	bz = 1
aB:
	if bz != 0 {
		goto aC
	}
aD:
	ev = m.G1
	if ev != 0 {
		goto aE
	}
	bA = W
aF:
	n = bA
	p = W
	q = K
	r = o
	s = z
b:
	ew = m.G1
	if ew == 0 {
		goto aG
	}
	X = n
	aw = p
	ax = q
	ay = r
	az = s
d:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(e == 10) != 0 {
		goto aH
	}
aI:
	e7 = m.G1
	if e7 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 24
	bN = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(F)))
	bP = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(F)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(F)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c = bO
	aV = bT
	G = bP
	O = bQ
	A = bR
	aW = bS
	goto k
a:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = l
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(N))) = g
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = Q
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 24
	m.StepsLeft = b
	return 0
l:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	e = b0
	goto m
n:
	b2 = m.G0
	aX = b2 - 16
	m.G0 = aX
	P = base.B2i32(c == 0)
	Q = aX
	goto o
p:
	if P != 0 {
		X = c
		aw = P
		ax = G
		ay = O
		az = A
		goto d
	}
	if c&3 != 0 {
		X = c
		aw = P
		ax = G
		ay = O
		az = A
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&31 != 5 {
		X = c
		aw = Z
		ax = G
		ay = O
		az = A
		goto d
	}
	t = Z
	aa = Z & 536870912
	goto q
r:
	if aa != 0 {
		n = c
		p = t
		q = G
		r = aa
		s = A
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+4)))
	b5 = *(*int32)(unsafe.Add(a, _consts[13]))
	ab = base.B2i32(aY != b5)
	u = aY
	goto s
t:
	if ab != 0 {
		aK = c
		ap = t
		aL = ab
		bo = u
		aM = A
		goto J
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	R = b7 & 67633150
	S = base.B2i32(t&256 == 0)
	goto u
v:
	if S != 0 {
		am = c
		an = t
		V = R
		aJ = u
		ao = S
		goto H
	}
	if R != 0 {
		n = c
		p = t
		q = R
		r = u
		s = S
		goto b
	}
	aZ = c + 16
	if t&8192 != 0 {
		goto aK
	}
	a0 = aZ
aL:
	ca = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cb = *(*int32)(unsafe.Add(a, _consts[93]))
	ac = ca
	v = a0
	w = cb
	goto w
aK:
	b9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = b9
	goto aL
x:
	m.StepsLeft = b - 1
	cd = Fn9473(m, u, v, ac, w)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		g = c
		h = ac
		i = v
		j = u
		k = w
		l = 0
		goto a
	}
	f = cd
	goto y
z:
	cg = m.G1
	if cg == 2 {
		goto aM
	}
	aB = f
	ad = c
aN:
	cn = m.G1
	if cn == 2 {
		goto aO
	}
	aC = 0
aP:
	cu = m.G1
	a3 = 0
	if base.B2i32(cu == a3)|base.B2i32(aC == a3) != 0 {
		goto aQ
	}
	aD = ad
aR:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(aC == 1) != 0 {
		goto aS
	}
e:
	a8 = 1
	cJ = m.G1
	if cJ == a8 {
		g = c
		h = f
		i = v
		j = u
		k = w
		l = a8
		goto a
	}
	goto A
aM:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 8
	ck = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(a2)))
	cm = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	aB = cl
	ad = cm
	goto aN
f:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = a6
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = aB
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = a5
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 8
	goto e
aO:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aC = ct
	goto aP
aQ:
	m.StepsLeft = b - 1
	cv = Fn4561(m, ad)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		a5 = ad
		a6 = 0
		goto f
	}
	aD = cv
	goto aR
aS:
	m.StepsLeft = b - 1
	cy = Fn4593(m, aB, aD)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cz = m.G1
	if cz == a4 {
		a5 = aD
		a6 = a4
		goto f
	}
	goto e
B:
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	a9 = cL & -3145729
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = a9 | cM&3145728
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	ae = ba
	T = a9
	goto C
D:
	cO = m.G1
	if cO == 2 {
		goto aT
	}
	H = f
aU:
	cV = m.G1
	if cV == 2 {
		goto aV
	}
	bb = 0
aW:
	c2 = m.G1
	if c2 == 0 {
		goto aX
	}
aY:
	c4 = m.G1
	bc = 0
	if base.B2i32(c4 == bc)|base.B2i32(bb == bc) != 0 {
		goto aZ
	}
c:
	dg = m.G1
	if dg == 1 {
		g = ae
		h = f
		i = v
		j = T
		k = w
		l = 2
		goto a
	}
	goto E
aT:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	H = cU
	goto aU
a0:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	bd = 4
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + bd
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = H
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + bd
	goto c
aV:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	bb = c1
	goto aW
aX:
	if H == 0 {
		goto c
	}
	if H&3 != 0 {
		goto c
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if c3&8 != 0 {
		goto c
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn10560(m, H)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto a0
	}
	goto c
F:
	af = 0
	di = m.G1
	if di == 2 {
		goto a1
	}
	B = f
	aE = af
	U = af
	be = af
a2:
	dr = m.G1
	if dr == 2 {
		goto a3
	}
	aF = af
a4:
	dy = m.G1
	if dy == 0 {
		goto a5
	}
	ai = aE
	aj = be
a6:
	dB = m.G1
	if dB == 0 {
		goto a7
	}
	ak = ai
a8:
	dC = m.G1
	bf = 0
	if base.B2i32(dC == bf)|base.B2i32(aF == bf) != 0 {
		goto a9
	}
	aG = U
ba:
	dF = m.G1
	if dF == 0 {
		goto bb
	}
bc:
	bg = ak
	bh = aG
bd:
	dG = m.G1
	if dG != 0 {
		goto be
	}
	aH = aj + 14
bf:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(aF == 1) != 0 {
		goto bg
	}
	bj = B
bh:
	dK = m.G1
	if dK == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dU = m.G1
	if dU == 1 {
		g = ae
		h = f
		i = v
		j = T
		k = w
		l = 3
		goto a
	}
	aI = bn
	goto G
a1:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 16
	dm = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(ag)))
	do = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	B = dn
	aE = dq
	U = do
	be = dp
	goto a2
h:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = bm
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(al))) = B
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aj
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 16
	bn = 0
	goto g
a3:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	aF = dx
	goto a4
a5:
	dz = m.G0
	ah = dz - 16
	m.G0 = ah
	*(*uint8)(unsafe.Add(a, uint32(ah)+15)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(ah)+14)) = uint8(aE)
	dA = *(*int32)(unsafe.Add(a, uint32(B)))
	ai = base.B2i32(0 <= dA)
	aj = ah
	goto a6
a7:
	if ai != 0 {
		bg = ai
		bh = U
		goto bd
	}
	ak = B + 20
	goto a8
a9:
	m.StepsLeft = b - 1
	dD = Fn9477(m, B)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		bk = ak
		bl = U
		bm = 0
		goto h
	}
	aG = dD
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(ak))) = aG
	goto bc
be:
	aH = bg
	goto bf
bg:
	m.StepsLeft = b - 1
	dI = Fn9451(m, 28507696, B, aH)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dJ = m.G1
	if dJ == bi {
		bk = aH
		bl = bh
		bm = bi
		goto h
	}
	bj = dI
	goto bh
bi:
	m.G0 = aj + 16
	bn = bj
	goto g
I:
	if V != 0 {
		C = am
		x = an
		bq = V
		br = aJ
		I = ao
		goto M
	}
	d = am
	aq = an
	bt = V
	z = ao
	o = 1
	goto W
K:
	aN = ap & 256
	if aN != 0 {
		n = aK
		p = ap
		q = aL
		r = aN
		s = aM
		goto b
	}
	bp = aN
	goto L
N:
	D = x & 8192
	y = x & 2048
	goto O
P:
	if D != 0 {
		goto T
	}
	if y != 0 {
		n = C
		p = x
		q = D
		r = y
		s = I
		goto b
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn10560(m, C)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		g = C
		h = x
		i = D
		j = y
		k = I
		l = 4
		goto a
	}
	goto S
U:
	bs = y
	goto V
X:
	J = bt
	goto Y
Z:
	if J != 0 {
		aO = aq
		goto af
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ar = d6
	goto aa
ab:
	m.StepsLeft = b - 1
	d8 = Fn9476(m, d, ar)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		g = d
		h = ar
		i = J
		j = o
		k = z
		l = 5
		goto a
	}
	bu = d8
	goto ac
ad:
	eb = *(*int32)(unsafe.Add(a, uint32(d)))
	bv = eb
	goto ae
ag:
	bw = 0
	*(*uint16)(unsafe.Add(a, uint32(Q)+14)) = uint16(bw)
	as = base.B2i32(bw <= aO)
	goto ah
ai:
	if as != 0 {
		bx = as
		K = J
		goto ao
	}
	at = d + 20
	goto aj
ak:
	m.StepsLeft = b - 1
	ef = Fn9477(m, d)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		g = d
		h = at
		i = J
		j = o
		k = z
		l = 6
		goto a
	}
	aP = ef
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(at))) = aP
	goto an
ap:
	au = bx
	goto aq
ar:
	m.StepsLeft = b - 1
	ek = Fn9451(m, 28507696, d, au)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		g = d
		h = au
		i = K
		j = o
		k = z
		l = 7
		goto a
	}
	L = ek
	goto as
at:
	by = em
	goto au
av:
	n = L
	p = L
	q = K
	r = o
	s = z
	goto b
aw:
	m.StepsLeft = b - 1
	eo = Fn9478(m, d, L)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		g = d
		h = L
		i = K
		j = o
		k = z
		l = 8
		goto a
	}
	W = eo
	goto ax
ay:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	av = er & 8
	goto az
aA:
	bz = es
	goto aB
aC:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 9) != 0 {
		goto bj
	}
bk:
	goto aD
bj:
	m.StepsLeft = b - 1
	Fn10560(m, W)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		g = av
		h = W
		i = K
		j = o
		k = z
		l = 9
		goto a
	}
	goto bk
aE:
	bA = av
	goto aF
aG:
	m.G0 = Q + 16
	m.StepsLeft = b
	return n
aH:
	bB = 0
	ey = m.G1
	if ey == 2 {
		goto bl
	}
	Y = X
	aR = 5
	bC = bB
bm:
	eG = m.G1
	if eG == 2 {
		goto bn
	}
	aS = bB
bo:
	eN = m.G1
	eO = m.G1
	if eO != 0 {
		goto bp
	}
	aA = base.B2i32(Y != 10)
bq:
	if aA != 0 {
		goto br
	}
	bD = 1
bs:
	if bD != 0 {
		goto bt
	}
bu:
	eS = m.G1
	if eS == 0 {
		goto bv
	}
	aT = aA
bw:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(aS == 1) != 0 {
		goto bx
	}
by:
	eW = m.G1
	if eW == 0 {
		goto bz
	}
bA:
	e6 = m.G1
	if e6 == 1 {
		g = X
		h = aw
		i = ax
		j = ay
		k = az
		l = 10
		goto a
	}
	goto aI
bl:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 12
	eC = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	eE = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	Y = eD
	aR = eE
	bC = eF
	goto bm
i:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = bI
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = Y
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = bH
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 12
	goto bA
bn:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	aS = eM
	goto bo
bp:
	aA = bC
	goto bq
br:
	bD = eN
	goto bs
bt:
	eP = m.G1
	bE = 0
	if base.B2i32(eP == bE)|base.B2i32(aS == bE) != 0 {
		goto bB
	}
bC:
	eR = m.G1
	if eR == 0 {
		goto bD
	}
	goto bu
bB:
	bF = 0
	m.StepsLeft = b - 1
	Fn5066(m, 25280635, bF)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		bH = aA
		bI = bF
		goto i
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	m.StepsLeft = b - 1
	eT = Fn5080(m, Y)
	a = m.M
	b = m.StepsLeft
	aT = eT
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn5079(m, Y, aT, aR)
	a = m.M
	b = m.StepsLeft
	bG = 1
	eV = m.G1
	if eV == bG {
		bH = aT
		bI = bG
		goto i
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9821(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bf, bg, bh, bi, bj, h, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, v, z, R, av, aw, ab, ac, H, ax, I, J, S, bw int32
	var bx, by, bz, bA, bB, bC, f, bD, bE, ay, az, T, ad, F, bF, aA int32
	var K, U, bG, aB, ae, bH, aC, aD, V, bI, aE, aF, bJ, bK, af, bL int32
	var bM, aG, ag, c, bN, aH, bO, aI, aJ, bP, ah, e, d, bQ, aK, bR int32
	var bS, bT, bU, bV, aL, bW, bX, W, aM, bY, ai, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, aN, b7, b8, aj, b9, aO, ca, cb, ak, cc, cd, ce, cf int32
	var cg, ch, aP, ci, cj, ck, aQ, aR, cl, g, cm, aS, aT, al, X, cn int32
	var aU, A, aV, w, am, L, co, N, cp, cq, cr, cs, ct, cu, an, cv int32
	var cw, cx, Y, ao, ap, cy, cz, cA, cB, cC, cD, cE, cF, aW, cG, cH int32
	var aX, cI, cJ, cK, cL, cM, cN, cO, aq, cP, cQ, cR, aY, cS, x, cT int32
	var cU, cV, C, cW, cX, cY, cZ, G, aZ, c0, c1, c2, ar, c3, Z, c4 int32
	var c5, c6, a0, a1, c7, aa, a2, a3, a4, c8, a5, a6, a7, a8, a9, c9 int32
	var ba, D, bb, y, as, O, da, P, db, dc, dd, B, de, df, dg, E int32
	var dh, di, dj, dk, Q, bc, dl, dm, dn, bd, do, at, dp, dq, dr, ds int32
	var au, dt, du, be, i, j, k, l, n, o, p, q, r, s, dv, dw int32
	var dx, dy, dz, dA, t, dB, dC, dD int32
	_ = dq
	u = 0
	bf = m.G1
	if bf == 2 {
		goto i
	}
	v = l0
	z = l1
	R = u
	av = u
	aw = u
	ab = u
	ac = u
	H = u
	ax = u
	I = u
	J = u
	S = u
j:
	bw = m.G1
	if bw == 2 {
		goto k
	}
	f = u
l:
	bD = m.G1
	if bD == 0 {
		goto m
	}
	T = av
	ad = aw
	F = ax
n:
	bF = m.G1
	if bF == 0 {
		goto o
	}
	V = ad
p:
	bI = m.G1
	aE = 0
	if base.B2i32(bI == aE)|base.B2i32(f == aE) != 0 {
		goto q
	}
	af = V
r:
	bL = m.G1
	if bL == 0 {
		goto s
	}
	aG = T
t:
	ag = aG
	c = af
u:
	bN = m.G1
	if bN == 0 {
		goto v
	}
	ah = ag
	e = ab
	d = ac
w:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	g = S
y:
	cm = m.G1
	if cm == 0 {
		goto z
	}
	al = R
	X = ah
A:
	cn = m.G1
	if cn == 0 {
		goto B
	}
	aU = X
	A = I
C:
	aV = al
	w = aU
	am = H
	L = J
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = m.G1
	if co != 0 {
		goto E
	}
	N = w + e
F:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
	x = am
H:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
	C = N
J:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 4) != 0 {
		goto K
	}
L:
	cY = m.G1
	cZ = m.G1
	if cZ != 0 {
		goto M
	}
	G = base.B2i32(z == 0)
N:
	if G != 0 {
		goto O
	}
	aZ = 1
P:
	if aZ != 0 {
		goto Q
	}
	Z = C
R:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
	a0 = Z
T:
	a1 = a0
U:
	c7 = m.G1
	if c7 == 0 {
		goto V
	}
	a3 = a1
	a4 = w
W:
	c8 = m.G1
	if c8 == 0 {
		goto b
	}
	a5 = a3
	a6 = a4
	a7 = x
	a8 = A
	a9 = G
X:
	c9 = m.G1
	if c9 == 0 {
		goto Y
	}
	ba = a6
	D = a8
Z:
	bb = a5
	y = ba
	as = a7
	O = a9
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = m.G1
	if da != 0 {
		goto ab
	}
	P = y + e
ac:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(f == 7) != 0 {
		goto ad
	}
	B = as
ae:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 8) != 0 {
		goto af
	}
	E = P
ag:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(f == 9) != 0 {
		goto ah
	}
ai:
	dj = m.G1
	dk = m.G1
	if dk != 0 {
		goto aj
	}
	Q = base.B2i32(z == 0)
ak:
	if Q != 0 {
		goto al
	}
	bc = 1
am:
	if bc != 0 {
		goto an
	}
	at = E
ao:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(f == 11) != 0 {
		goto ap
	}
d:
	ds = m.G1
	if ds == 0 {
		goto aq
	}
b:
	du = m.G1
	if du == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 48
	bj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+28))
	br = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+40))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+44))
	bv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	v = bk
	z = bv
	R = bm
	av = bl
	aw = bn
	ab = bo
	ac = bp
	H = br
	ax = bq
	I = bs
	J = bt
	S = bu
	goto j
a:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = s
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = r
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 48
	m.StepsLeft = b
	return 0
k:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	f = bC
	goto l
m:
	bE = m.G0
	ay = bE - 16
	m.G0 = ay
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	T = az
	ad = base.B2i32(az&18432 != 2048)
	F = ay
	goto n
o:
	if ad == 0 {
		goto as
	}
	if v == 0 {
		goto e
	}
	if v&3 != 0 {
		goto e
	}
	K = v + 4
c:
	U = *(*int32)(unsafe.Add(a, uint32(K)))
	if U == 0 {
		goto at
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if bG&8220 != 0 {
		goto au
	}
	aC = U
av:
	aD = aC
aw:
	V = aD
	goto p
as:
	ag = T
	c = v
	goto u
e:
	switch v {
	case 0:
		K = 28506244
		goto c
	default:
	case 2:
		goto ax
	case 6:
		goto ay
	}
	if v&1 != 0 {
		goto az
	}
	aA = 28507740
aA:
	K = aA
	goto c
ay:
	K = 28506240
	goto c
ax:
	K = 28506236
	goto c
az:
	aA = 28506172
	goto aA
at:
	aD = 0
	goto aw
au:
	aB = U
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(aB+20)))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if bH&8220 != 0 {
		aB = ae
		goto aB
	}
	aC = ae
	goto av
q:
	aF = 1
	m.StepsLeft = b - 1
	bJ = Fn9480(m, V, v, aF)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == aF {
		i = R
		j = T
		k = V
		l = ab
		n = ac
		o = H
		p = I
		q = J
		r = S
		s = 0
		goto a
	}
	af = bJ
	goto r
s:
	bM = *(*int32)(unsafe.Add(a, uint32(af)))
	aG = bM
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = c
	aH = c + 16
	if ag&8192 != 0 {
		goto aC
	}
	aI = aH
aD:
	aJ = c + 12
	bP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ah = aJ
	e = aI
	d = bP
	goto w
aC:
	bO = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = bO
	goto aD
x:
	aK = 0
	bR = m.G1
	if bR == 2 {
		goto aE
	}
	W = c
	aM = aK
aF:
	bY = m.G1
	if bY != 0 {
		goto aG
	}
	ai = 0
aH:
	bZ = m.G1
	b0 = m.G1
	if b0 == 2 {
		goto aI
	}
	aN = aK
aJ:
	if base.B2i32(bZ == 0)|base.B2i32(aN == 0) != 0 {
		goto aK
	}
	aj = W
aL:
	b9 = m.G1
	if b9 == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aR = 1
	cl = m.G1
	if cl == aR {
		i = R
		j = ah
		k = c
		l = e
		n = d
		o = H
		p = I
		q = J
		r = S
		s = aR
		goto a
	}
	g = aQ
	goto y
aN:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = W
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = ai
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 8
	aQ = 0
	goto f
aE:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 8
	bV = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(aL)))
	bX = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	W = bW
	aM = bX
	goto aF
aG:
	ai = aM
	goto aH
aI:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aN = b6
	goto aJ
aK:
	m.StepsLeft = b - 1
	b7 = Fn4561(m, W)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto aN
	}
	aj = b7
	goto aL
aM:
	if aj < 0 {
		ak = ai
		goto g
	}
	aO = aj & 16777215
	ca = *(*int32)(unsafe.Add(a, _consts[94]))
	if ca <= aO {
		ak = 0
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aO<<4)+uint32(_consts[95])))
	ak = cb
g:
	aQ = ak
	goto f
z:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = int32(uint32(aS) >> 1)
	al = aT
	X = base.B2i32((aT^aS)&1048576 == 0)
	goto A
B:
	if X != 0 {
		a5 = al
		a6 = X
		a7 = H
		a8 = I
		a9 = J
		goto X
	}
	if d <= 0 {
		goto b
	}
	aU = 0
	A = e + d
	goto C
E:
	N = aV
	goto F
G:
	cq = m.G1
	if cq == 2 {
		goto aO
	}
	Y = N
	ao = A
	ap = g
aP:
	cy = m.G1
	cz = m.G1
	if cz == 2 {
		goto aQ
	}
	aW = 0
aR:
	if base.B2i32(cy == 0)|base.B2i32(aW == 0) != 0 {
		goto aS
	}
	aX = Y
aT:
	cI = m.G1
	if cI == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cS = m.G1
	if cS == 1 {
		i = N
		j = w
		k = c
		l = e
		n = d
		o = am
		p = A
		q = L
		r = g
		s = 2
		goto a
	}
	x = aY
	goto H
aO:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 12
	cu = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(an)))
	cw = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(an)+8))
	Y = cv
	ao = cw
	ap = cx
	goto aP
aV:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = Y
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ap
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 12
	aY = 0
	goto h
aQ:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aW = cF
	goto aR
aS:
	m.StepsLeft = b - 1
	cG = Fn8907(m, Y, ao, ap)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto aV
	}
	aX = cG
	goto aT
aU:
	aY = aX
	goto h
I:
	m.StepsLeft = b - 1
	cU = Fn9591(m, c, w, x)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		i = N
		j = w
		k = c
		l = e
		n = d
		o = x
		p = A
		q = L
		r = g
		s = 3
		goto a
	}
	C = cU
	goto J
K:
	m.StepsLeft = b - 1
	Fn9571(m, C, c)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		i = C
		j = w
		k = c
		l = e
		n = d
		o = x
		p = A
		q = L
		r = g
		s = 4
		goto a
	}
	goto L
M:
	G = L
	goto N
O:
	aZ = cY
	goto P
Q:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(f == 5) != 0 {
		goto aW
	}
	ar = C
aX:
	c3 = m.G1
	if c3 == 0 {
		a1 = ar
		goto U
	}
	Z = ar
	goto R
aW:
	m.StepsLeft = b - 1
	c1 = Fn3984(m, z, C)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		i = C
		j = w
		k = c
		l = e
		n = d
		o = x
		p = A
		q = G
		r = g
		s = 5
		goto a
	}
	ar = c1
	goto aX
S:
	m.StepsLeft = b - 1
	c5 = Fn11033(m, Z)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		i = Z
		j = w
		k = c
		l = e
		n = d
		o = x
		p = A
		q = G
		r = g
		s = 6
		goto a
	}
	a0 = c5
	goto T
V:
	aa = w + x
	a2 = base.B2i32(aa < d)
	if aa < d {
		aV = a2
		w = aa
		am = x
		L = G
		goto D
	}
	a3 = a2
	a4 = aa
	goto W
Y:
	if d <= 0 {
		goto b
	}
	ba = 0
	D = e + d
	goto Z
ab:
	P = bb
	goto ac
ad:
	m.StepsLeft = b - 1
	dc = Fn4604(m, P, D, g)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		i = P
		j = y
		k = c
		l = e
		n = d
		o = as
		p = D
		q = O
		r = g
		s = 7
		goto a
	}
	B = dc
	goto ae
af:
	m.StepsLeft = b - 1
	df = Fn9591(m, c, y, B)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		i = P
		j = y
		k = c
		l = e
		n = d
		o = B
		p = D
		q = O
		r = g
		s = 8
		goto a
	}
	E = df
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn9571(m, E, c)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		i = E
		j = y
		k = c
		l = e
		n = d
		o = B
		p = D
		q = O
		r = g
		s = 9
		goto a
	}
	goto ai
aj:
	Q = O
	goto ak
al:
	bc = dj
	goto am
an:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(f == 10) != 0 {
		goto aY
	}
	bd = E
aZ:
	do = m.G1
	if do == 0 {
		goto d
	}
	at = bd
	goto ao
aY:
	m.StepsLeft = b - 1
	dm = Fn3984(m, z, E)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		i = E
		j = y
		k = c
		l = e
		n = d
		o = B
		p = D
		q = Q
		r = g
		s = 10
		goto a
	}
	bd = dm
	goto aZ
ap:
	m.StepsLeft = b - 1
	dq = Fn11033(m, at)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		i = at
		j = y
		k = c
		l = e
		n = d
		o = B
		p = D
		q = Q
		r = g
		s = 11
		goto a
	}
	goto d
aq:
	au = y + B
	dt = base.B2i32(au < d)
	if au < d {
		bb = dt
		y = au
		as = B
		O = Q
		goto aa
	}
	goto b
ar:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = F + 12
	m.G0 = F + 16
	if z != 0 {
		goto a0
	}
	be = v
a1:
	m.StepsLeft = b
	return be
a0:
	be = z
	goto a1
}
func Fn10318(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ar, cj, ck, cl, cm, cn, t, co, cp, cq, cr, cs, R, as, e, f int32
	var aX, ct, cu, cv, cw, cx, cy, cz, l, cA, cB, aY, ac, S, cC, cD int32
	var cE, cF, cG, cH, cI, aZ, a0, at, cJ, a1, a2, cK, cL, cM, cN, cO int32
	var au, cP, a3, cQ, cR, cS, cT, cU, cV, cW, a4, cX, a5, cY, ad, cZ int32
	var a6, a7, c0, c1, h, c2, a8, a9, ba, c3, bb, c4, c5, c6, c7, c8 int32
	var c9, da, av, db, dc, dd, aw, de, ax, df, bc, dg, bd, u, dh, ae int32
	var di, be, bf, ay, dj, bg, dk, dl, dm, dn, do, az, dp, bh, dq, dr int32
	var ds, dt, du, dv, dw, bi, dx, bj, dy, af, dz, bk, bl, dA, dB, i int32
	var dC, bm, bn, bo, dD, bp, dE, dF, dG, dH, dI, dJ, dK, aA, dL, dM int32
	var dN, aB, bq, dO, aC, dP, br, dQ, bs, K, dR, L, dS, bt, aD, bu int32
	var bv, aE, ag, dT, bw, dU, dV, dW, dX, dY, aF, dZ, bx, d0, d1, d2 int32
	var d3, d4, d5, d6, by, d7, bz, d8, ah, d9, bA, bB, ea, eb, j, ec int32
	var bC, bD, bE, ed, bF, ee, ef, eg, eh, ei, ej, ek, aG, el, em, en int32
	var aH, eo, aI, ep, g, v, eq, N, er, es, et, eu, ev, aJ, ew, O int32
	var ex, ey, bG, ez, eA, bH, P, T, U, eB, eC, eD, w, x, y, eE int32
	var bI, aK, eF, bJ, eG, eH, eI, eJ, eK, aL, eL, bK, eM, eN, eO, eP int32
	var eQ, eR, eS, bL, eT, bM, eU, ai, eV, bN, bO, eW, eX, k, eY, bP int32
	var bQ, bR, eZ, bS, e0, e1, e2, e3, e4, e5, e6, aM, e7, e8, e9, aN int32
	var fa, bT, fb, fc, z, A, B, C, fd, fe, ff, fg, fh, fi, D, fj int32
	var fk, fl int32
	var bU, fm, fn, bV, bW, bX, bY, aO, d, b, bZ, b0, b1, b2, b3, b4 int64
	var aj, ak, V, fo, fp, E, b5, b6, n, b7, aP, fq, b8, Q, aQ, b9 int64
	var aR, al, aS, W, am, fr, fs, F, ca, cb, o, aT, cc, an, ao, ap int64
	var aU, X, aq, ft, fu, G, cd, ce, p, Y, Z, aa, ab, q, r, cf int64
	var aV, cg, aW, fv, fw, H, ch, ci, s, I, J int64
	ar = 0
	bU = 0
	cj = m.G1
	if cj == 2 {
		goto m
	}
	R = l0
	as = l1
	e = l2
	bV = bU
	bW = bU
	f = ar
	aX = ar
n:
	ct = m.G1
	if ct == 2 {
		goto o
	}
	l = ar
p:
	cA = m.G1
	if cA == 0 {
		goto q
	}
	ac = as
	aO = bV
	d = bW
	S = aX
r:
	cC = m.G1
	if cC == 0 {
		goto s
	}
	at = ac
	ak = aO
	V = d
t:
	cJ = m.G1
	a1 = 0
	if base.B2i32(cJ == a1)|base.B2i32(l == a1) != 0 {
		goto u
	}
	ax = at
v:
	df = m.G1
	if df == 0 {
		u = ax
		Q = ak
		aQ = V
		goto k
	}
	bc = ax
	b7 = ak
	aP = V
w:
	dg = m.G1
	if dg == 0 {
		goto x
	}
	bd = bc
	b8 = b7
y:
	u = bd
	Q = b8
	aQ = aP
k:
	dh = m.G1
	if dh == 0 {
		goto z
	}
	ae = e
	aR = aQ
A:
	di = m.G1
	if di == 0 {
		goto B
	}
	ay = ae
	W = Q
	am = aR
C:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(l == 1) != 0 {
		goto D
	}
	aC = ay
E:
	dP = m.G1
	if dP == 0 {
		K = aC
		an = W
		ao = am
		goto l
	}
	br = aC
	aT = W
	cc = am
F:
	dQ = m.G1
	if dQ != 0 {
		goto G
	}
	bs = base.I32_wrap_i64(aT)
H:
	K = bs
	an = aT
	ao = cc
l:
	dR = m.G1
	if dR != 0 {
		goto I
	}
	L = base.B2i32(u&K&1 == 0)
J:
	dS = m.G1
	if dS == 0 {
		goto K
	}
	aE = u
	ag = K
	X = an
	aq = ao
L:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(l == 2) != 0 {
		goto M
	}
	aI = aE
N:
	ep = m.G1
	if ep == 0 {
		P = aI
		T = ag
		aa = X
		ab = aq
		U = L
		goto d
	}
	g = aI
	v = ag
	Y = X
	Z = aq
O:
	eq = m.G1
	if eq != 0 {
		goto P
	}
	N = base.B2i32(g == 0)
Q:
	er = m.G1
	if er == 0 {
		goto R
	}
S:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(l == 3) != 0 {
		goto T
	}
	aJ = g
U:
	ew = m.G1
	if ew == 0 {
		P = aJ
		T = v
		aa = Y
		ab = Z
		U = N
		goto d
	}
	O = aJ
e:
	ex = m.G1
	if ex == 0 {
		goto V
	}
W:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(l == 4) != 0 {
		goto X
	}
	bH = O
Y:
	P = bH
	T = v
	aa = Y
	ab = Z
	U = N
d:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(l == 5) != 0 {
		goto Z
	}
aa:
	eD = m.G1
	if eD == 0 {
		goto f
	}
	w = P
	x = T
	q = aa
	r = ab
	y = U
b:
	eE = m.G1
	if eE == 0 {
		goto ab
	}
	aK = w
	aW = q
ac:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(l == 6) != 0 {
		goto ad
	}
	bT = aK
ae:
	fb = m.G1
	if fb == 0 {
		goto af
	}
f:
	fc = m.G1
	if fc == 0 {
		goto ag
	}
ah:
	m.StepsLeft = c
	return
m:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 36
	cn = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(t)))
	cp = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fm = *(*int64)(unsafe.Add(a, uint32(t)+12))
	fn = *(*int64)(unsafe.Add(a, uint32(t)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(t)+28))
	cr = *(*int32)(unsafe.Add(a, uint32(t)+32))
	cs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	R = co
	as = cs
	e = cp
	bV = fm
	bW = fn
	f = cq
	aX = cr
	goto n
a:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = C
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(D))) = R
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = I
	*(*int64)(unsafe.Add(a, uint32(D)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = S
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 36
	m.StepsLeft = c
	return
o:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	l = cz
	goto p
q:
	cB = m.G0
	aY = cB - 16
	m.G0 = aY
	bX = *(*int64)(unsafe.Add(a, uint32(as)))
	bY = bX & 1
	ac = base.B2i32(bY == 0)
	aO = bY
	d = bX
	S = aY
	goto r
s:
	if ac != 0 {
		bc = ac
		b7 = aO
		aP = d
		goto w
	}
	b = *(*int64)(unsafe.Add(a, uint32(e)))
	if b&1 == 0 {
		goto c
	}
	cD = base.B2i32(uint64(d) < 2)
	if uint64(d) < 2 {
		w = cD
		x = e
		q = b
		r = d
		y = f
		goto b
	}
	if 18446744073709551614 <= uint64(d) {
		goto ai
	}
	if 2 <= d {
		goto aj
	}
	b1 = 0 - d>>1
	if 2 <= b {
		goto ak
	}
	b3 = base.I64_div_u_s(int64(4611686018427387903), b1)
	cH = base.B2i32(b>>1 < 0-b3)
	if !(b>>1 < 0-b3) {
		w = cH
		x = e
		q = b
		r = d
		y = f
		goto b
	}
c:
	aj = d >> 1
	aZ = base.B2i32(2147483647 < uint64(aj+1073741824))
	if aZ == 0 {
		goto al
	}
	at = aZ
	ak = b
	V = aj
	goto t
ai:
	cE = base.B2i32(-9223372036854775806 <= b)
	if -9223372036854775806 <= b {
		w = cE
		x = e
		q = b
		r = d
		y = f
		goto b
	}
	goto c
am:
	b4 = base.I64_div_u_s(int64(4611686018427387904), bZ)
	cI = base.B2i32(0-b4 <= b>>1)
	if 0-b4 <= b>>1 {
		w = cI
		x = e
		q = b
		r = d
		y = f
		goto b
	}
	goto c
aj:
	bZ = int64(uint64(d) >> 1)
	if b < 2 {
		goto am
	}
	b0 = base.I64_div_u_s(int64(4611686018427387903), bZ)
	cF = base.B2i32(uint64(int64(uint64(b)>>1)) <= uint64(b0))
	if uint64(int64(uint64(b)>>1)) <= uint64(b0) {
		w = cF
		x = e
		q = b
		r = d
		y = f
		goto b
	}
	goto c
ak:
	b2 = base.I64_div_u_s(int64(4611686018427387904), b1)
	cG = base.B2i32(uint64(int64(uint64(b)>>1)) <= uint64(b2))
	if uint64(int64(uint64(b)>>1)) <= uint64(b2) {
		w = cG
		x = e
		q = b
		r = d
		y = f
		goto b
	}
	goto c
al:
	a0 = 1
	u = base.I32_wrap_i64(aj)<<(uint(a0)%32) | a0
	Q = b
	aQ = aj
	goto k
u:
	a2 = 0
	cK = m.G1
	if cK == 2 {
		goto an
	}
	E = V
	a3 = a2
	b5 = 0
ao:
	cQ = m.G1
	if cQ == 2 {
		goto ap
	}
	a4 = a2
aq:
	cX = m.G1
	if cX == 0 {
		goto ar
	}
	ad = a3
	n = b5
as:
	cZ = m.G1
	a6 = 0
	if base.B2i32(cZ == a6)|base.B2i32(a4 == a6) != 0 {
		goto at
	}
	h = ad
au:
	c2 = m.G1
	if c2 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	de = m.G1
	if de == 1 {
		z = at
		A = e
		I = ak
		J = V
		B = f
		C = 0
		goto a
	}
	ax = aw
	goto v
an:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 20
	cO = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cO)))
	fo = *(*int64)(unsafe.Add(a, uint32(au)))
	fp = *(*int64)(unsafe.Add(a, uint32(au)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(au)+8))
	E = fo
	a3 = cP
	b5 = fp
	goto ao
aw:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int64)(unsafe.Add(a, uint32(av))) = E
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(av)+12)) = n
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 20
	aw = 0
	goto g
ap:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	a4 = cW
	goto aq
ar:
	if !(uint64(E+1073741824) <= 2147483647) {
		b6 = E >> 63
		cY = *(*int32)(unsafe.Add(a, _consts[44]))
		ad = cY
		n = b6 ^ E - b6
		goto as
	}
	a5 = 1
	aw = base.I32_wrap_i64(E)<<(uint(a5)%32) | a5
	goto g
at:
	a7 = 1
	m.StepsLeft = c - 1
	c0 = Fn4174(m, ad, 2, a7)
	a = m.M
	c = m.StepsLeft
	c1 = m.G1
	if c1 == a7 {
		goto aw
	}
	h = c0
	goto au
av:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a8&16384 != 0 {
		goto ax
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int64)(unsafe.Add(a, uint32(c3))) = n
	if 4294967296 <= uint64(n) {
		goto ay
	}
	bb = base.B2i32(base.I32_wrap_i64(n) != 0)
az:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = bb
aA:
	if E < 0 {
		goto aB
	}
aC:
	aw = h
	goto g
ax:
	*(*int64)(unsafe.Add(a, uint32(h+12))) = n
	if base.I32_wrap_i64(n) != 0 {
		goto aD
	}
	a9 = 0
aE:
	if 4294967296 <= uint64(n) {
		goto aF
	}
	ba = a9
aG:
	*(*int32)(unsafe.Add(a, uint32(h))) = a8&-16744449 | ba
	goto aA
aD:
	a9 = 32768
	goto aE
aF:
	ba = 65536
	goto aG
ay:
	bb = 2
	goto az
aB:
	c4 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c4 & -8193
	goto aC
x:
	fq = *(*int64)(unsafe.Add(a, uint32(e)))
	bd = base.I32_wrap_i64(aP)
	b8 = fq
	goto y
z:
	b9 = Q & 1
	ae = base.B2i32(b9 == 0)
	aR = b9
	goto A
B:
	if ae != 0 {
		br = ae
		aT = Q
		cc = aR
		goto F
	}
	al = Q >> 1
	aS = al + 1073741824
	be = base.B2i32(2147483647 < uint64(aS))
	if be != 0 {
		ay = be
		W = al
		am = aS
		goto C
	}
	bf = 1
	K = base.I32_wrap_i64(al)<<(uint(bf)%32) | bf
	an = al
	ao = aS
	goto l
D:
	bg = 0
	dk = m.G1
	if dk == 2 {
		goto aH
	}
	F = W
	bh = bg
	ca = 0
aI:
	dq = m.G1
	if dq == 2 {
		goto aJ
	}
	bi = bg
aK:
	dx = m.G1
	if dx == 0 {
		goto aL
	}
	af = bh
	o = ca
aM:
	dz = m.G1
	bk = 0
	if base.B2i32(dz == bk)|base.B2i32(bi == bk) != 0 {
		goto aN
	}
	i = af
aO:
	dC = m.G1
	if dC == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bq = 1
	dO = m.G1
	if dO == bq {
		z = u
		A = ay
		I = W
		J = am
		B = f
		C = bq
		goto a
	}
	aC = aB
	goto E
aH:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 20
	do = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(do)))
	fr = *(*int64)(unsafe.Add(a, uint32(az)))
	fs = *(*int64)(unsafe.Add(a, uint32(az)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(az)+8))
	F = fr
	bh = dp
	ca = fs
	goto aI
aQ:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int64)(unsafe.Add(a, uint32(aA))) = F
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(aA)+12)) = o
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 20
	aB = 0
	goto h
aJ:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bi = dw
	goto aK
aL:
	if !(uint64(F+1073741824) <= 2147483647) {
		cb = F >> 63
		dy = *(*int32)(unsafe.Add(a, _consts[44]))
		af = dy
		o = cb ^ F - cb
		goto aM
	}
	bj = 1
	aB = base.I32_wrap_i64(F)<<(uint(bj)%32) | bj
	goto h
aN:
	bl = 1
	m.StepsLeft = c - 1
	dA = Fn4174(m, af, 2, bl)
	a = m.M
	c = m.StepsLeft
	dB = m.G1
	if dB == bl {
		goto aQ
	}
	i = dA
	goto aO
aP:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if bm&16384 != 0 {
		goto aR
	}
	dD = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int64)(unsafe.Add(a, uint32(dD))) = o
	if 4294967296 <= uint64(o) {
		goto aS
	}
	bp = base.B2i32(base.I32_wrap_i64(o) != 0)
aT:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bp
aU:
	if F < 0 {
		goto aV
	}
aW:
	aB = i
	goto h
aR:
	*(*int64)(unsafe.Add(a, uint32(i+12))) = o
	if base.I32_wrap_i64(o) != 0 {
		goto aX
	}
	bn = 0
aY:
	if 4294967296 <= uint64(o) {
		goto aZ
	}
	bo = bn
a0:
	*(*int32)(unsafe.Add(a, uint32(i))) = bm&-16744449 | bo
	goto aU
aX:
	bn = 32768
	goto aY
aZ:
	bo = 65536
	goto a0
aS:
	bp = 2
	goto aT
aV:
	dE = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = dE & -8193
	goto aW
G:
	bs = br
	goto H
I:
	L = f
	goto J
K:
	if L != 0 {
		g = u
		v = K
		Y = an
		Z = ao
		goto O
	}
	bt = 1
	aD = K >> (uint(bt) % 32)
	ap = base.I64_extend_i32_s(aD) * base.I64_extend_i32_s(u>>(uint(bt)%32))
	aU = ap + 1073741824
	bu = base.B2i32(2147483647 < uint64(aU))
	if bu != 0 {
		aE = bu
		ag = aD
		X = ap
		aq = aU
		goto L
	}
	bv = 1
	P = base.I32_wrap_i64(ap)<<(uint(bv)%32) | bv
	T = aD
	aa = ap
	ab = aU
	U = L
	goto d
M:
	bw = 0
	dU = m.G1
	if dU == 2 {
		goto a1
	}
	G = X
	bx = bw
	cd = 0
a2:
	d0 = m.G1
	if d0 == 2 {
		goto a3
	}
	by = bw
a4:
	d7 = m.G1
	if d7 == 0 {
		goto a5
	}
	ah = bx
	p = cd
a6:
	d9 = m.G1
	bA = 0
	if base.B2i32(d9 == bA)|base.B2i32(by == bA) != 0 {
		goto a7
	}
	j = ah
a8:
	ec = m.G1
	if ec == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eo = m.G1
	if eo == 1 {
		z = aE
		A = ag
		I = X
		J = aq
		B = L
		C = 2
		goto a
	}
	aI = aH
	goto N
a1:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 20
	dY = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(dY)))
	ft = *(*int64)(unsafe.Add(a, uint32(aF)))
	fu = *(*int64)(unsafe.Add(a, uint32(aF)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	G = ft
	bx = dZ
	cd = fu
	goto a2
ba:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = 0
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int64)(unsafe.Add(a, uint32(aG))) = G
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(aG)+12)) = p
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 20
	aH = 0
	goto i
a3:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	by = d6
	goto a4
a5:
	if !(uint64(G+1073741824) <= 2147483647) {
		ce = G >> 63
		d8 = *(*int32)(unsafe.Add(a, _consts[44]))
		ah = d8
		p = ce ^ G - ce
		goto a6
	}
	bz = 1
	aH = base.I32_wrap_i64(G)<<(uint(bz)%32) | bz
	goto i
a7:
	bB = 1
	m.StepsLeft = c - 1
	ea = Fn4174(m, ah, 2, bB)
	a = m.M
	c = m.StepsLeft
	eb = m.G1
	if eb == bB {
		goto ba
	}
	j = ea
	goto a8
a9:
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if bC&16384 != 0 {
		goto bb
	}
	ed = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int64)(unsafe.Add(a, uint32(ed))) = p
	if 4294967296 <= uint64(p) {
		goto bc
	}
	bF = base.B2i32(base.I32_wrap_i64(p) != 0)
bd:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = bF
be:
	if G < 0 {
		goto bf
	}
bg:
	aH = j
	goto i
bb:
	*(*int64)(unsafe.Add(a, uint32(j+12))) = p
	if base.I32_wrap_i64(p) != 0 {
		goto bh
	}
	bD = 0
bi:
	if 4294967296 <= uint64(p) {
		goto bj
	}
	bE = bD
bk:
	*(*int32)(unsafe.Add(a, uint32(j))) = bC&-16744449 | bE
	goto be
bh:
	bD = 32768
	goto bi
bj:
	bE = 65536
	goto bk
bc:
	bF = 2
	goto bd
bf:
	ee = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ee & -8193
	goto bg
P:
	N = L
	goto Q
R:
	if N != 0 {
		O = g
		goto e
	}
	if g&3 != 0 {
		O = g
		goto e
	}
	es = *(*int32)(unsafe.Add(a, uint32(g)))
	if es&31 != 10 {
		O = g
		goto e
	}
	goto S
T:
	m.StepsLeft = c - 1
	eu = Fn4254(m, g, v)
	a = m.M
	c = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		z = g
		A = v
		I = Y
		J = Z
		B = N
		C = 3
		goto a
	}
	aJ = eu
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(S))) = v
	goto W
X:
	bG = 1
	m.StepsLeft = c - 1
	ez = Fn10834(m, O, 42, bG, S)
	a = m.M
	c = m.StepsLeft
	eA = m.G1
	if eA == bG {
		z = O
		A = v
		I = Y
		J = Z
		B = N
		C = 4
		goto a
	}
	bH = ez
	goto Y
Z:
	m.StepsLeft = c - 1
	Fn10328(m, R, P)
	a = m.M
	c = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		z = P
		A = T
		I = aa
		J = ab
		B = U
		C = 5
		goto a
	}
	goto aa
ab:
	cf = 1
	aV = q >> (uint(cf) % 64) * (r >> (uint(cf) % 64))
	bI = base.B2i32(aV - -4611686018427387904 < 0)
	if bI != 0 {
		aK = bI
		aW = aV
		goto ac
	}
	cg = 1
	*(*int64)(unsafe.Add(a, uint32(R))) = aV<<(uint(cg)%64) | cg
	goto f
ad:
	bJ = 0
	eG = m.G1
	if eG == 2 {
		goto bl
	}
	H = aW
	bK = bJ
	ch = 0
bm:
	eM = m.G1
	if eM == 2 {
		goto bn
	}
	bL = bJ
bo:
	eT = m.G1
	if eT == 0 {
		goto bp
	}
	ai = bK
	s = ch
bq:
	eV = m.G1
	bN = 0
	if base.B2i32(eV == bN)|base.B2i32(bL == bN) != 0 {
		goto br
	}
	k = ai
bs:
	eY = m.G1
	if eY == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fa = m.G1
	if fa == 1 {
		z = aK
		A = x
		I = aW
		J = r
		B = y
		C = 6
		goto a
	}
	bT = aN
	goto ae
bl:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 20
	eK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(eK)))
	fv = *(*int64)(unsafe.Add(a, uint32(aL)))
	fw = *(*int64)(unsafe.Add(a, uint32(aL)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	H = fv
	bK = eL
	ch = fw
	goto bm
bu:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = 0
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int64)(unsafe.Add(a, uint32(aM))) = H
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(aM)+12)) = s
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 20
	aN = 0
	goto j
bn:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	bL = eS
	goto bo
bp:
	if !(uint64(H+1073741824) <= 2147483647) {
		ci = H >> 63
		eU = *(*int32)(unsafe.Add(a, _consts[44]))
		ai = eU
		s = ci ^ H - ci
		goto bq
	}
	bM = 1
	aN = base.I32_wrap_i64(H)<<(uint(bM)%32) | bM
	goto j
br:
	bO = 1
	m.StepsLeft = c - 1
	eW = Fn4174(m, ai, 2, bO)
	a = m.M
	c = m.StepsLeft
	eX = m.G1
	if eX == bO {
		goto bu
	}
	k = eW
	goto bs
bt:
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if bP&16384 != 0 {
		goto bv
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int64)(unsafe.Add(a, uint32(eZ))) = s
	if 4294967296 <= uint64(s) {
		goto bw
	}
	bS = base.B2i32(base.I32_wrap_i64(s) != 0)
bx:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = bS
by:
	if H < 0 {
		goto bz
	}
bA:
	aN = k
	goto j
bv:
	*(*int64)(unsafe.Add(a, uint32(k+12))) = s
	if base.I32_wrap_i64(s) != 0 {
		goto bB
	}
	bQ = 0
bC:
	if 4294967296 <= uint64(s) {
		goto bD
	}
	bR = bQ
bE:
	*(*int32)(unsafe.Add(a, uint32(k))) = bP&-16744449 | bR
	goto by
bB:
	bQ = 32768
	goto bC
bD:
	bR = 65536
	goto bE
bw:
	bS = 2
	goto bx
bz:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e0 & -8193
	goto bA
af:
	*(*int64)(unsafe.Add(a, uint32(R))) = base.I64_extend_i32_u(bT)
	goto f
ag:
	m.G0 = S + 16
	goto ah
}
func Fn10758(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ce, cf, cg, ch, ci, w, cj, ck, cl, cm, cn, co, cp, c, e int32
	var a0, i, D, j, k, cq, cr, cs, ct, cu, cv, cw, f, cx, E, cy int32
	var cz, cA, al, am, a1, a2, cB, cC, cD, cE, an, a3, a4, cF, cG, a5 int32
	var cH, F, cI, cJ, a6, ao, cK, cL, cM, cN, cO, a7, cP, cQ, a8, a9 int32
	var cR, cS, cT, cU, cV, cW, cX, ba, cY, cZ, bb, c0, T, U, c1, c2 int32
	var bc, V, c3, bd, c4, c5, be, ap, c6, c7, c8, c9, da, db, dc, bf int32
	var dd, de, df, bg, dg, g, dh, di, bh, aq, ar, as, dj, dk, bi, dl int32
	var bj, at, G, W, dm, bk, H, I, dn, bl, do, dp, dq, d, dr, bm int32
	var bn, J, K, bo, bp, au, bq, av, br, aw, ax, ay, ds, X, Y, x int32
	var y, z, dt, du, az, dv, dw, dx, dy, dz, bs, dA, dB, bt, bu, dC int32
	var dD, dE, dF, dG, dH, dI, bv, dJ, dK, bw, dL, Z, aa, dM, dN, bx int32
	var ab, dO, by, dP, dQ, bz, aA, dR, dS, dT, dU, dV, dW, dX, bA, dY int32
	var dZ, d0, bB, d1, l, d2, d3, bC, aB, aC, aD, d4, d5, d6, bD, aE int32
	var n, d7, bE, d8, h, d9, bF, ea, eb, ec, bG, bH, aF, ed, aG, bI int32
	var aH, bJ, ee, ac, ef, aI, eg, eh, bK, L, ei, ej, ek, bL, bM, bN int32
	var bO, el, bP, bQ, aJ, aK, em, N, en, eo, ep, eq, er, O, es, et int32
	var eu, ev, ew, aL, P, bR, bS, bT, ex, ey, ez, eA, eB, eC, eD, ad int32
	var eE, eF, bU, eG, A, aM, eH, Q, eI, aN, bV, eJ, aO, aP, ae, bW int32
	var eK, af, R, eL, bX, eM, eN, aQ, eO, ag, bY, eP, ah, eQ, eR, bZ int32
	var eS, b0, b1, eT, eU, eV, eW, eX, eY, aR, aS, aT, eZ, e0, e1, e2 int32
	var e3, e4, S, e5, e6, e7, e8, e9, ai, aU, fa, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, fb, aj, ak, aV, aW, aX, aY, aZ, fc, fd, o int32
	var p, q, r, s, t, u, v, fe, ff, fg, fh, fi, fj, B, fk, fl int32
	var fm int32
	var cc, cd, fn, fo int64
	_, _ = eR, eW
	C = 0
	ce = m.G1
	if ce == 2 {
		goto w
	}
	c = l0
	e = l1
	a0 = C
	i = C
	D = C
	j = C
	k = C
x:
	cq = m.G1
	if cq == 2 {
		goto y
	}
	f = C
z:
	cx = m.G1
	if cx == 0 {
		goto A
	}
	E = a0
	cd = 0
B:
	cy = m.G1
	if cy == 0 {
		goto C
	}
	F = E
D:
	cI = m.G1
	if cI|F == 0 {
		at = F
		G = D
		W = e + 16
		goto j
	}
	cJ = m.G1
	a6 = 0
	if base.B2i32(cJ == a6)|base.B2i32(f == a6) != 0 {
		goto E
	}
	g = F
F:
	dh = m.G1
	if dh == 0 {
		goto G
	}
	as = D
H:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(f == 1) != 0 {
		goto I
	}
	bj = e
J:
	at = g
	G = as
	W = bj
j:
	dm = m.G1
	if dm == 0 {
		goto K
	}
	H = W
	I = at
L:
	dn = m.G1
	if I != 0 {
		goto M
	}
	bl = 1
N:
	if bl != 0 {
		goto O
	}
	b5 = c
	b6 = H
	b7 = I
	b8 = i
	b9 = G
	ca = j
	cb = k
P:
	fb = m.G1
	if fb == 0 {
		goto Q
	}
	aj = b5
	ak = b6
	aV = b7
	aW = b8
	aX = b9
	aY = ca
	aZ = cb
k:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(f == 7) != 0 {
		goto R
	}
l:
	m.StepsLeft = b
	return
w:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 28
	ci = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	ck = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(w)+20))
	co = *(*int32)(unsafe.Add(a, uint32(w)+24))
	cp = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = cj
	e = cp
	a0 = ck
	i = cl
	D = cm
	j = cn
	k = co
	goto x
a:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = v
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(B))) = o
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = u
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 28
	m.StepsLeft = b
	return
y:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	f = cw
	goto z
A:
	cc = *(*int64)(unsafe.Add(a, uint32(e+80)))
	E = base.B2i32(cc != 0)
	cd = cc
	goto B
C:
	if E == 0 {
		goto S
	}
	cE = m.G0
	an = cE - 16
	m.G0 = an
	a3 = *(*int32)(unsafe.Add(a, _consts[61]))
	if a3 == 0 {
		goto T
	}
	a5 = a3
U:
	fn = *(*int64)(unsafe.Add(a, uint32(a5+8)))
	m.G0 = an + 16
	if base.B2i32(cd == fn) == 0 {
		aj = c
		ak = e
		aV = E
		aW = i
		aX = D
		aY = j
		aZ = k
		goto k
	}
m:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	F = base.B2i32(cH&64 == 0)
	goto D
S:
	cz = *(*int32)(unsafe.Add(a, _consts[61]))
	if cz != 0 {
		goto m
	}
	cA = m.G0
	al = 16
	am = cA - al
	m.G0 = am
	m.StepsLeft = b - 1
	a1 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	cB = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	cC = *(*int32)(unsafe.Add(a, uint32(a2+al)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+32)))
	m.G0 = am + al
	if cD == cB {
		goto m
	}
	aj = c
	ak = e
	aV = E
	aW = i
	aX = D
	aY = j
	aZ = k
	goto k
T:
	m.StepsLeft = b - 1
	a4 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a4
	cF = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF+12)))
	a5 = cG
	goto U
E:
	ao = 0
	cK = m.G1
	if cK == 2 {
		goto V
	}
	a8 = ao
	a9 = ao
W:
	cR = m.G1
	if cR == 2 {
		goto X
	}
	ba = ao
Y:
	cY = m.G1
	if cY == 0 {
		goto Z
	}
	T = a8
	U = a9
aa:
	c1 = m.G1
	if c1 == 0 {
		goto ab
	}
	V = T
ac:
	c3 = m.G1
	bd = 0
	if base.B2i32(c3 == bd)|base.B2i32(ba == bd) != 0 {
		goto ad
	}
	be = V
ae:
	ap = be
n:
	c6 = m.G1
	if c6 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dg = m.G1
	if dg == 1 {
		o = c
		p = e
		q = F
		r = i
		s = D
		t = j
		u = k
		v = 0
		goto a
	}
	g = bg
	goto F
V:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 8
	cO = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(a7)))
	cQ = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a8 = cP
	a9 = cQ
	goto W
ag:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = V
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = U
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 8
	bg = 0
	goto o
X:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	ba = cX
	goto Y
Z:
	cZ = m.G0
	bb = cZ - 16
	m.G0 = bb
	c0 = *(*int32)(unsafe.Add(a, _consts[47]))
	T = c0
	U = bb
	goto aa
ab:
	if T == 0 {
		goto ah
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[48]))
	if c2 == 0 {
		ap = T
		goto n
	}
	m.StepsLeft = b - 1
	bc = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bc
	V = bc
	goto ac
ah:
	ap = 28490368
	goto n
ad:
	m.StepsLeft = b - 1
	c4 = Fn11147(m, V)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto ag
	}
	be = c4
	goto ae
af:
	m.G0 = U + 16
	bg = ap
	goto o
G:
	di = base.B2i32(g == 0)
	if g == 0 {
		ar = di
		goto c
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(g+72))))
	if bh != 0 {
		ar = bh
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g+73))))
	if aq != 0 {
		ar = aq
		goto c
	}
	at = g
	G = aq
	W = e + 16
	goto j
c:
	as = ar
	goto H
I:
	m.StepsLeft = b - 1
	dk = Fn10626(m, e, g)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dl = m.G1
	if dl == bi {
		o = c
		p = e
		q = g
		r = i
		s = as
		t = j
		u = k
		v = bi
		goto a
	}
	bj = dk
	goto J
K:
	bk = *(*int32)(unsafe.Add(a, uint32(W+8)))
	H = bk
	I = base.B2i32(bk == 0)
	goto L
M:
	bl = dn
	goto N
O:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 2) != 0 {
		goto ai
	}
	d = H
aj:
	dr = m.G1
	if dr == 0 {
		goto ak
	}
	X = I
	Y = i
	x = G
	y = j
	z = k
al:
	dt = m.G1
	if dt|X == 0 {
		aE = Y
		n = c + 16
		goto p
	}
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(f == 3) != 0 {
		goto am
	}
	l = X
an:
	d2 = m.G1
	if d2 == 0 {
		goto ao
	}
	aD = Y
ap:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(f == 4) != 0 {
		goto aq
	}
	bD = l
ar:
	aE = aD
	n = bD
p:
	d7 = m.G1
	if d7 == 0 {
		goto as
	}
	h = aE
at:
	d9 = m.G1
	bF = 0
	if z&base.B2i32(d9 == bF) == bF {
		goto au
	}
av:
	ec = m.G1
	if ec == 0 {
		goto aw
	}
	aK = d
ax:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(f == 6) != 0 {
		goto ay
	}
az:
	e9 = m.G1
	if e9 == 0 {
		goto aA
	}
	b3 = c
	b4 = aK
aB:
	b5 = b3
	b6 = b4
	b7 = n
	b8 = h
	b9 = x
	ca = y
	cb = z
	goto P
ai:
	m.StepsLeft = b - 1
	dp = Fn6187(m, H)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		o = c
		p = H
		q = I
		r = i
		s = G
		t = j
		u = k
		v = 2
		goto a
	}
	d = dp
	goto aj
ak:
	bm = 0
	bn = base.B2i32(d == bm) | base.B2i32(d&3 != bm)
	if bn != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if J&31 != 26 {
		goto d
	}
	if J&127002 == 53274 {
		goto d
	}
	if J&131072 != 0 {
		goto aC
	}
	K = 1610612736
aD:
	bo = K & 268435457
	bp = 0
	au = base.B2i32(K&268435456 == bp)
	if au == bp {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = J & -131078
	aw = au
	ax = K
	ay = bo
q:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	X = base.B2i32(ds&64 == 0)
	Y = aw
	x = ax
	y = ay
	z = bn
	goto al
d:
	bq = d + 8
	av = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = av & -134217729
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	aw = br
	ax = av
	ay = av & -1811415041
	goto q
aC:
	K = 1879048193
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(d))) = J | 131072
	aw = au
	ax = K
	ay = bo
	goto q
am:
	az = 0
	dv = m.G1
	if dv == 2 {
		goto aF
	}
	bt = az
	bu = az
aG:
	dC = m.G1
	if dC == 2 {
		goto aH
	}
	bv = az
aI:
	dJ = m.G1
	if dJ == 0 {
		goto aJ
	}
	Z = bt
	aa = bu
aK:
	dM = m.G1
	if dM == 0 {
		goto aL
	}
	ab = Z
aM:
	dO = m.G1
	by = 0
	if base.B2i32(dO == by)|base.B2i32(bv == by) != 0 {
		goto aN
	}
	bz = ab
aO:
	aA = bz
r:
	dR = m.G1
	if dR == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	d1 = m.G1
	if d1 == 1 {
		o = c
		p = d
		q = X
		r = Y
		s = x
		t = y
		u = z
		v = 3
		goto a
	}
	l = bB
	goto an
aF:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 8
	dz = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(bs)))
	dB = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	bt = dA
	bu = dB
	goto aG
aQ:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = ab
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = aa
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 8
	bB = 0
	goto s
aH:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	bv = dI
	goto aI
aJ:
	dK = m.G0
	bw = dK - 16
	m.G0 = bw
	dL = *(*int32)(unsafe.Add(a, _consts[47]))
	Z = dL
	aa = bw
	goto aK
aL:
	if Z == 0 {
		goto aR
	}
	dN = *(*int32)(unsafe.Add(a, _consts[48]))
	if dN == 0 {
		aA = Z
		goto r
	}
	m.StepsLeft = b - 1
	bx = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bx
	ab = bx
	goto aM
aR:
	aA = 28490368
	goto r
aN:
	m.StepsLeft = b - 1
	dP = Fn11147(m, ab)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto aQ
	}
	bz = dP
	goto aO
aP:
	m.G0 = aa + 16
	bB = aA
	goto s
ao:
	d3 = base.B2i32(l == 0)
	if l == 0 {
		aC = d3
		goto e
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l+72))))
	if bC != 0 {
		aC = bC
		goto e
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l+73))))
	if aB != 0 {
		aC = aB
		goto e
	}
	aE = aB
	n = c + 16
	goto p
e:
	aD = aC
	goto ap
aq:
	m.StepsLeft = b - 1
	d5 = Fn10626(m, c, l)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		o = c
		p = d
		q = l
		r = aD
		s = x
		t = y
		u = z
		v = 4
		goto a
	}
	bD = d5
	goto ar
as:
	bE = n + 8
	d8 = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = d
	h = d8
	goto at
au:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(f == 5) != 0 {
		goto aS
	}
aT:
	goto av
aS:
	m.StepsLeft = b - 1
	Fn5606(m, c, d)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		o = c
		p = d
		q = n
		r = h
		s = x
		t = y
		u = z
		v = 5
		goto a
	}
	goto aT
aw:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(n+12))) = bG
	if h == bG {
		aJ = d
		goto t
	}
	bH = base.B2i32(d == h)
	if d == h {
		aJ = bH
		goto t
	}
	aF = 0
	ed = m.G0
	aG = ed - 16
	m.G0 = aG
	bI = *(*int32)(unsafe.Add(a, _consts[61]))
	if bI == aF {
		goto aU
	}
	ac = bI
aV:
	if ac != 0 {
		goto aW
	}
aX:
	aI = ac
u:
	m.StepsLeft = b - 1
	eg = Fn5582(m, aI)
	a = m.M
	b = m.StepsLeft
	bK = eg
aY:
	L = *(*int32)(unsafe.Add(a, uint32(h&-65536)))
	ei = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if ei != 0 {
		goto aZ
	}
a0:
	fo = *(*int64)(unsafe.Add(a, uint32(L+8)))
	ek = *(*int32)(unsafe.Add(a, uint32(L+4)))
	bL = base.I32_wrap_i64(int64(uint64(fo*base.I64_extend_i32_u(h-ek)) >> 48))
	bM = int32(1) << (uint(bL) % 32)
	bN = L + int32(uint32(bL)>>3)&8188 + 1596
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if bM&bO == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO & int32(int64(bM)^int64(int32(-1)))
	el = *(*int32)(unsafe.Add(a, uint32(L+36)))
	bP = el + 512
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if bQ == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ - 1
f:
	m.G0 = aG + 16
	aJ = bH
t:
	aK = aJ
	goto ax
a1:
	eh = *(*int32)(unsafe.Add(a, uint32(ac+328)))
	bK = eh
	goto aY
aU:
	m.StepsLeft = b - 1
	aH = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = aH
	if aH == 0 {
		aI = aF
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aH+28)))
	if bJ == 0 {
		aI = aF
		goto u
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	ac = ee
	goto aV
aW:
	ef = *(*int32)(unsafe.Add(a, _consts[62]))
	if ef == 0 {
		goto a1
	}
	goto aX
aZ:
	ej = *(*int32)(unsafe.Add(a, uint32(L+36)))
	if ej != bK {
		goto f
	}
	goto a0
ay:
	N = 0
	en = m.G1
	if en == 2 {
		goto a2
	}
	aL = c
	P = n
	bR = N
	bS = N
	bT = N
a3:
	ex = m.G1
	if ex == 2 {
		goto a4
	}
	ad = N
a5:
	eE = m.G1
	if eE == 0 {
		goto a6
	}
	A = bR
	aM = bS
a7:
	eH = m.G1
	if eH == 0 {
		goto a8
	}
	aP = aM
	ae = bT
	bW = N
a9:
	eK = m.G1
	if eK == 0 {
		goto ba
	}
	af = aP
	R = ae
bb:
	eL = m.G1
	bX = 0
	if base.B2i32(eL == bX)|base.B2i32(ad == bX) != 0 {
		goto bc
	}
	aQ = af
bd:
	eO = m.G1
	if eO == 0 {
		b0 = aQ
		b1 = R
		goto be
	}
	ag = aQ
	bY = R
bf:
	eP = m.G1
	if eP != 0 {
		goto bg
	}
	ah = A + 15
bh:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(ad == 1) != 0 {
		goto bi
	}
bj:
	b0 = ag
	b1 = ah
be:
	eT = m.G1
	if eT == 0 {
		goto bk
	}
bl:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(ad == 2) != 0 {
		goto bm
	}
b:
	eY = m.G1
	if eY == 0 {
		goto bn
	}
v:
	e8 = m.G1
	if e8 == 1 {
		o = c
		p = aK
		q = n
		r = h
		s = x
		t = y
		u = z
		v = 6
		goto a
	}
	goto az
a2:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 20
	er = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(O)))
	et = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(O)+16))
	aL = es
	P = et
	bR = ew
	bS = eu
	bT = ev
	goto a3
g:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = aT
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aL
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = A
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 20
	goto v
a4:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	ad = eD
	goto a5
a6:
	eF = m.G0
	bU = eF - 16
	m.G0 = bU
	eG = *(*int32)(unsafe.Add(a, uint32(P+12)))
	A = bU
	aM = eG
	goto a7
a8:
	if aM != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if Q == 0 {
		goto b
	}
	eI = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+15)) = uint8(eI)
	if Q&3 != 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aN&31 != 26 {
		goto h
	}
	if aN&127002 == 53274 {
		goto h
	}
	if aN&131072 != 0 {
		goto bo
	}
	bV = 1610612736
bp:
	aO = bV
bq:
	aP = aO
	ae = Q
	bW = base.B2i32(aO&67108864 == 0)
	goto a9
h:
	eJ = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	aO = eJ
	goto bq
bo:
	bV = 1879048193
	goto bp
ba:
	if bW != 0 {
		ag = aP
		bY = ae
		goto bf
	}
	af = ae + 12
	R = A + 15
	goto bb
bc:
	m.StepsLeft = b - 1
	eM = Fn9404(m, af, 4942, R)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		aR = af
		aS = R
		aT = 0
		goto g
	}
	aQ = eM
	goto bd
bg:
	ah = bY
	goto bh
bi:
	m.StepsLeft = b - 1
	eR = Fn9312(m, ag, 4943, ah)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	eS = m.G1
	if eS == bZ {
		aR = ag
		aS = ah
		aT = bZ
		goto g
	}
	goto bj
bk:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(A)+15)))
	if eU != 1 {
		goto b
	}
	goto bl
bm:
	m.StepsLeft = b - 1
	eW = Fn10617(m, aL, P)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		aR = b0
		aS = b1
		aT = 2
		goto g
	}
	goto b
bn:
	m.G0 = A + 16
	goto v
aA:
	if c&3 != 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai&31 != 26 {
		goto i
	}
	if ai&127002 == 53274 {
		goto i
	}
	if x&268435456 != 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai & -131078
	m.StepsLeft = b
	return
i:
	aU = c + 8
	fa = *(*int32)(unsafe.Add(a, uint32(aU)))
	b2 = y | fa&1677197312
	*(*int32)(unsafe.Add(a, uint32(aU))) = b2
	b3 = aU
	b4 = b2
	goto aB
br:
	*(*int32)(unsafe.Add(a, uint32(c))) = ai | 131072
	m.StepsLeft = b
	return
Q:
	m.StepsLeft = b
	return
R:
	m.StepsLeft = b - 1
	Fn10759(m, aj, ak)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		o = aj
		p = ak
		q = aV
		r = aW
		s = aX
		t = aY
		u = aZ
		v = 7
		goto a
	}
	goto l
	goto l
}
func Fn11035(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bB, bC, bD, bE, bF, u, bG, bH, bI, bJ, bK, bL, P, ah, aO int32
	var aP, ai, d, bM, bN, bO, bP, bQ, bR, bS, v, bT, bU, aj, Q, e int32
	var bV, h, bW, C, aQ, l, bX, bY, aR, bZ, ak, aS, R, f, b0, b1 int32
	var S, aT, T, U, V, D, b2, aU, i, b3, b4, al, b5, c, n, W int32
	var am, b6, g, aV, X, aW, E, an, aX, Y, b7, aY, aZ, b8, a0, a1 int32
	var b9, a2, ca, a3, ao, a4, a5, ap, aq, a6, a7, a8, cb, a9, j, cc int32
	var F, ba, G, bb, cd, ar, bc, Z, o, as, aa, at, ab, ac, ce, H int32
	var cf, bd, cg, be, bf, au, bg, bh, bi, ch, p, q, r, s, t, ci int32
	var bj, bk, cj, ck, cl, cm, cn, av, co, cp, cq, ad, aw, ax, cr, cs int32
	var ct, cu, cv, cw, cx, ay, cy, bl, cz, cA, az, cB, bm, cC, cD, bn int32
	var bo, cE, cF, cG, cH, cI, cJ, aA, cK, cL, cM, cN, cO, ae, aB, aC int32
	var aD, aE, cP, bp, cQ, cR, cS, cT, cU, bq, cV, cW, aF, br, cX, cY int32
	var cZ, c0, c1, c2, c3, bs, c4, c5, af, c6, aG, aH, c7, bt, c8, c9 int32
	var da, db, dc, dd, de, df, bu, dg, dh, di, dj, dk, w, x, y, z int32
	var A, dl, bv, bw, dm, dn, do, dp, dq, aI, dr, ds, dt, ag, aJ, aK int32
	var du, dv, dw, dx, dy, dz, dA, aL, dB, bx, dC, dD, aM, dE, by, dF int32
	var dG, bz, bA, dH, dI, dJ, dK, dL, dM, aN, dN, dO, dP, dQ, dR, I int32
	var J, K, L, N, O, dS, dT, dU, dV, dW, dX, B, dY, dZ, d0 int32
	k = 0
	bB = m.G1
	if bB == 2 {
		goto f
	}
	P = l0
	ah = l1
	aO = k
	aP = k
	ai = k
	d = k
g:
	bM = m.G1
	if bM == 2 {
		goto h
	}
	v = k
i:
	bT = m.G1
	if bT == 0 {
		goto j
	}
	Q = aO
	e = aP
k:
	bV = m.G1
	if bV == 0 {
		goto l
	}
	T = P
	U = ah
	V = Q
	D = ai
m:
	b2 = m.G1
	aU = 0
	if base.B2i32(b2 == aU)|base.B2i32(v == aU) != 0 {
		goto n
	}
	al = U
o:
	b5 = m.G1
	if b5 == 0 {
		bf = T
		au = al
		bg = V
		bh = D
		bi = d
		goto p
	}
	c = T
	n = al
	W = V
	am = D
q:
	b6 = m.G1
	if b6 == 0 {
		goto r
	}
	aa = n
	at = W
	ab = am
	ac = d
s:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(v == 1) != 0 {
		goto t
	}
	be = aa
u:
	bf = c
	au = be
	bg = at
	bh = ab
	bi = ac
p:
	ch = m.G1
	if ch == 0 {
		goto v
	}
	p = bf
	q = au
	r = bg
	s = bh
	t = bi
a:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(v == 2) != 0 {
		goto w
	}
x:
	cO = m.G1
	if cO == 0 {
		goto y
	}
	ae = p
	aB = q
	aC = r
	aD = s
	aE = t
z:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(v == 3) != 0 {
		goto A
	}
B:
	dk = m.G1
	if dk == 0 {
		goto C
	}
	w = ae
	x = aB
	y = aC
	z = aD
	A = aE
b:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(v == 4) != 0 {
		goto D
	}
E:
	dR = m.G1
	if dR == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 24
	bF = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(u)))
	bH = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	P = bG
	ah = bL
	aO = bH
	aP = bI
	ai = bJ
	d = bK
	goto g
c:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = O
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(B))) = I
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = N
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 24
	m.StepsLeft = b
	return 0
h:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	v = bS
	goto i
j:
	bU = m.G0
	aj = bU - 16
	m.G0 = aj
	Q = aj
	e = aj
	goto k
l:
	if P != 0 {
		c = P
		n = ah
		W = Q
		am = ai
		goto q
	}
	h = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = h
	bW = *(*int32)(unsafe.Add(a, uint32(h+8)))
	C = *(*int32)(unsafe.Add(a, uint32(bW+16)))
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	l = aQ & 2147418113
	bX = base.B2i32(l == 858980353)
	if l == 858980353 {
		p = bX
		q = C
		r = l
		s = h
		t = d
		goto a
	}
	bY = base.B2i32(l == 1145307137)
	if l == 1145307137 {
		p = bY
		q = C
		r = l
		s = h
		t = d
		goto a
	}
	if aQ&2 == 0 {
		goto G
	}
	R = C
	f = l
H:
	b0 = base.B2i32(f == 858980353)
	if f == 858980353 {
		p = b0
		q = R
		r = f
		s = h
		t = d
		goto a
	}
	b1 = base.B2i32(f == 1145307137)
	if f == 1145307137 {
		p = b1
		q = R
		r = f
		s = h
		t = d
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(R-4)))
	aT = base.B2i32(S == 0)
	if S == 0 {
		p = aT
		q = S
		r = f
		s = h
		t = d
		goto a
	}
	T = aT
	U = S
	V = f
	D = h
	goto m
G:
	aR = C
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aR-4)))
	ak = bZ & -4
	aS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aS&2 == 0 {
		aR = ak
		goto I
	}
	R = ak
	f = aS & 2147418113
	goto H
n:
	i = 0
	m.StepsLeft = b - 1
	b3 = Fn11032(m, D, U, i, i, i, i, i, i, i)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		I = T
		J = U
		K = V
		L = D
		N = d
		O = i
		goto c
	}
	al = b3
	goto o
r:
	if 1073741824 <= uint32(c) {
		ae = c
		aB = n
		aC = W
		aD = am
		aE = d
		goto z
	}
	g = W - (c<<2+15)&-16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	aV = c & 3
	if uint32(c) < 4 {
		goto J
	}
	X = 0
	aW = k
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = n + X
	an = 4
	aX = E + an
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aX
	Y = X + g
	b7 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = b7
	aY = 8
	aZ = E + aY
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aZ
	b8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(Y+an))) = b8
	a0 = 12
	a1 = E + a0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a1
	b9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(Y+aY))) = b9
	a2 = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E + a2
	ca = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(Y+a0))) = ca
	a3 = X + a2
	ao = aW + an
	if c&1073741820 != ao {
		X = a3
		aW = ao
		goto K
	}
	if aV == 0 {
		goto L
	}
	a4 = n + a3
	a5 = ao
M:
	ap = a4
	aq = g + a5<<2
	a6 = aV
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = 4
	a8 = ap + a7
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a8
	cb = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = cb
	a9 = a6 - 1
	if a9 != 0 {
		ap = a8
		aq = aq + a7
		a6 = a9
		goto N
	}
L:
	j = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	cc = *(*int32)(unsafe.Add(a, uint32(j+8)))
	F = *(*int32)(unsafe.Add(a, uint32(cc+16)))
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ba & 2147418113
	if G == 858980353 {
		w = c
		x = F
		y = G
		z = j
		A = g
		goto b
	}
	if G == 1145307137 {
		w = c
		x = F
		y = G
		z = j
		A = g
		goto b
	}
	if ba&2 == 0 {
		goto O
	}
	Z = F
	o = G
P:
	if o == 858980353 {
		w = c
		x = Z
		y = o
		z = j
		A = g
		goto b
	}
	if o == 1145307137 {
		w = c
		x = Z
		y = o
		z = j
		A = g
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(Z-4)))
	if as == 0 {
		w = c
		x = as
		y = o
		z = j
		A = g
		goto b
	}
	aa = as
	at = o
	ab = j
	ac = g
	goto s
J:
	a4 = n
	a5 = k
	goto M
O:
	bb = F
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = *(*int32)(unsafe.Add(a, uint32(bb-4)))
	ar = cd & -4
	bc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bc&2 == 0 {
		bb = ar
		goto Q
	}
	Z = ar
	o = bc & 2147418113
	goto P
t:
	H = 0
	m.StepsLeft = b - 1
	cf = Fn11032(m, ab, aa, c, ac, H, H, H, H, H)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cg = m.G1
	if cg == bd {
		I = c
		J = aa
		K = at
		L = ab
		N = ac
		O = bd
		goto c
	}
	be = cf
	goto u
v:
	m.G0 = e + 16
	m.StepsLeft = b
	return au
w:
	bj = 2
	bk = 0
	cj = m.G1
	if cj == bj {
		goto R
	}
	ad = 25235144
	aw = bj
	ax = bk
S:
	cr = m.G1
	if cr == 2 {
		goto T
	}
	ay = bk
U:
	cy = m.G1
	bl = 0
	if base.B2i32(cy == bl)|base.B2i32(ay == bl) != 0 {
		goto V
	}
	az = ad
W:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(ay == 1) != 0 {
		goto X
	}
Y:
	cD = m.G1
	if cD == 0 {
		goto Z
	}
aa:
	cN = m.G1
	if cN == 1 {
		I = p
		J = q
		K = r
		L = s
		N = t
		O = 2
		goto c
	}
	goto x
R:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 12
	cn = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(av)))
	cp = *(*int32)(unsafe.Add(a, uint32(av)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ad = co
	aw = cp
	ax = cq
	goto S
d:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = bo
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bn
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = ax
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 12
	goto aa
T:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	ay = cx
	goto U
V:
	m.StepsLeft = b - 1
	cz = Fn11132(m, ad, aw, ax)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		bn = ad
		bo = 0
		goto d
	}
	az = cz
	goto W
X:
	m.StepsLeft = b - 1
	Fn5210(m, az)
	a = m.M
	b = m.StepsLeft
	bm = 1
	cC = m.G1
	if cC == bm {
		bn = az
		bo = bm
		goto d
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bp = 0
	cQ = m.G1
	if cQ == 2 {
		goto ab
	}
	aF = 4
	br = bp
ac:
	cX = m.G1
	if cX == 2 {
		goto ad
	}
	bs = bp
ae:
	c4 = m.G1
	if c4 == 0 {
		goto af
	}
	aG = aF
	aH = br
ag:
	c7 = m.G1
	bt = 0
	if base.B2i32(c7 == bt)|base.B2i32(bs == bt) != 0 {
		goto ah
	}
ai:
	c9 = m.G1
	if c9 == 0 {
		goto aj
	}
ak:
	dj = m.G1
	if dj == 1 {
		I = ae
		J = aB
		K = aC
		L = aD
		N = aE
		O = 3
		goto c
	}
	goto B
ab:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 8
	cU = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(bq)))
	cW = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	aF = cV
	br = cW
	goto ac
al:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = aG
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = aH
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 8
	goto ak
ad:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	bs = c3
	goto ae
af:
	c5 = m.G0
	af = c5 - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af))) = aF
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ae
	c6 = *(*int32)(unsafe.Add(a, _consts[14]))
	aG = c6
	aH = af
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5036(m, aG, 25349837, aH)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto al
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bv = 2
	bw = 0
	dm = m.G1
	if dm == bv {
		goto am
	}
	ag = 25235144
	aJ = bv
	aK = bw
an:
	du = m.G1
	if du == 2 {
		goto ao
	}
	aL = bw
ap:
	dB = m.G1
	bx = 0
	if base.B2i32(dB == bx)|base.B2i32(aL == bx) != 0 {
		goto aq
	}
	aM = ag
ar:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(aL == 1) != 0 {
		goto as
	}
at:
	dG = m.G1
	if dG == 0 {
		goto au
	}
av:
	dQ = m.G1
	if dQ == 1 {
		I = w
		J = x
		K = y
		L = z
		N = A
		O = 4
		goto c
	}
	goto E
am:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 12
	dq = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(aI)))
	ds = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	ag = dr
	aJ = ds
	aK = dt
	goto an
e:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = bA
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = bz
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = aK
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 12
	goto av
ao:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	aL = dA
	goto ap
aq:
	m.StepsLeft = b - 1
	dC = Fn11132(m, ag, aJ, aK)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		bz = ag
		bA = 0
		goto e
	}
	aM = dC
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5210(m, aM)
	a = m.M
	b = m.StepsLeft
	by = 1
	dF = m.G1
	if dF == by {
		bz = aM
		bA = by
		goto e
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aM, aN, aO, aP, aQ, d, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, i, g, c, U, V, W, X, Y, Z, aa, a1, a2, a3, a4, a5 int32
	var a6, a7, q, a8, a9, A, ba, ab, ac, ad, ae, bb, B, bc, af, bd int32
	var be, bf, C, bg, r, s, t, u, v, n, o, j, bh, ag, bi, bj int32
	var p, bk, bl, w, bm, ah, D, ai, bn, x, bo, y, aj, ak, bp, al int32
	var am, E, an, ao, F, G, h, ap, H, k, bq, br, bs, bt, I, aq int32
	var ar, l, as, at, J, au, K, av, L, aw, N, ax, ay, bu, az, bv int32
	var bw, aA, aB, aC, bx, aD, by, bz, bA, bB, bC, bD, bE, aE, bF, bG int32
	var bH, bI, bJ, bK, bL, aF, bM, bN, aG, aH, O, bO, aI, aJ, bP, bQ int32
	var bR, bS, bT, bU, bV, aK, bW, bX, bY, bZ, b0, b1, b2, P, Q, R int32
	var S, T, b3, b4, b5, b6, b7, b8, e, b9, ca, cb int32
	var aL, z int64
	f = 0
	aM = m.G1
	if aM == 2 {
		goto c
	}
	i = l0
	g = l1
	c = l2
	U = f
	V = f
	W = f
	X = f
	Y = f
	Z = f
	aa = f
d:
	a1 = m.G1
	if a1 == 2 {
		goto e
	}
	q = f
f:
	a8 = m.G1
	if a8 == 0 {
		goto g
	}
	s = U
	t = V
	u = W
	v = X
	n = Y
	o = Z
	j = aa
h:
	bh = m.G1
	ag = 0
	if base.B2i32(bh == ag)|base.B2i32(q == ag) != 0 {
		goto i
	}
	p = v
j:
	bk = m.G1
	if bk != 0 {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(bl)))
	if w&1 != 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w+12)))
	ah = bm
m:
	D = w
	ai = ah & 128
n:
	bn = m.G1
	if ai|bn == 0 {
		goto o
	}
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(q == 1) != 0 {
		goto p
	}
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	aA = g
	aB = D
	aC = n
s:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(q == 2) != 0 {
		goto t
	}
u:
	b2 = m.G1
	if b2 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 40
	aQ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = aR
	g = a0
	c = aS
	U = aT
	V = aU
	W = aV
	X = aX
	Y = aW
	Z = aY
	aa = aZ
	goto d
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = T
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = j
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 40
	m.StepsLeft = b
	return 0
e:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	q = a7
	goto f
g:
	a9 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	A = 8
	ba = *(*int32)(unsafe.Add(a, uint32(a9+A)))
	ab = *(*int32)(unsafe.Add(a, uint32(ba+A)))
	ac = 16
	ad = *(*int32)(unsafe.Add(a, uint32(ab+ac)))
	aL = *(*int64)(unsafe.Add(a, uint32(ad+ac)))
	ae = base.I32_wrap_i64(aL)
	if ae&1 == 0 {
		goto w
	}
	B = base.I32_wrap_i64(int64(uint64(aL)>>40)) & 255
x:
	bc = *(*int32)(unsafe.Add(a, uint32(ab+A)))
	af = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	bd = *(*int32)(unsafe.Add(a, uint32(g+4)))
	be = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(bf)))
	if C&1 != 0 {
		goto y
	}
	bg = *(*int32)(unsafe.Add(a, uint32(C+16)))
	r = bg
z:
	s = r
	t = B
	u = af
	v = bd - be<<2
	n = bc
	o = r + af
	j = B + r
	goto h
w:
	bb = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	B = bb
	goto x
y:
	r = int32(uint32(C)>>1) & 7
	goto z
i:
	m.StepsLeft = b - 1
	bi = Fn11224(m, i, c, n, v, j, o)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		P = g
		Q = s
		R = v
		S = n
		T = 0
		goto a
	}
	p = bi
	goto j
k:
	D = s
	ai = s
	goto n
l:
	ah = int32(uint32(w) >> 4)
	goto m
o:
	x = 4
	bo = *(*int32)(unsafe.Add(a, uint32(c+x)))
	y = 8
	aj = *(*int32)(unsafe.Add(a, uint32(bo+y)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+y)))
	bp = *(*int32)(unsafe.Add(a, uint32(ak+y)))
	al = 16
	am = *(*int32)(unsafe.Add(a, uint32(ak+al)))
	E = g + x
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	ao = *(*int32)(unsafe.Add(a, uint32(c+al)))
	F = 2
	G = an - ao<<(uint(F)%32)
	*(*int32)(unsafe.Add(a, uint32(E))) = G - x
	h = *(*int32)(unsafe.Add(a, uint32(i+y)))
	ap = 28
	H = h - ap
	k = G + o<<(uint(F)%32)
	bq = *(*int32)(unsafe.Add(a, uint32(am+x)))
	if uint32(H) <= uint32(k+bq<<(uint(F)%32)+ap) {
		aA = E
		aB = h
		aC = k
		goto s
	}
	br = *(*int32)(unsafe.Add(a, uint32(am)))
	bs = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bt = *(*int32)(unsafe.Add(a, uint32(c+12)))
	I = u - t
	if I <= 0 {
		goto b
	}
	aq = I & 7
	if uint32(t-u) <= 4294967288 {
		goto A
	}
	au = 0
B:
	K = 2
	av = aq
	L = an + (au<<(uint(K)%32) + j<<(uint(K)%32) - ao<<(uint(K)%32))
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 2
	aw = av - 1
	if aw != 0 {
		av = aw
		L = L + 4
		goto C
	}
b:
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	N = 8
	ax = k + N
	*(*int32)(unsafe.Add(a, uint32(ax))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(k+4))) = bs
	*(*int64)(unsafe.Add(a, uint32(h-N))) = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = br + p<<2
	ay = 12
	*(*int32)(unsafe.Add(a, uint32(h-ay))) = ax
	*(*int32)(unsafe.Add(a, uint32(h-20))) = bp
	*(*int32)(unsafe.Add(a, uint32(h-24))) = k + ay
	*(*int32)(unsafe.Add(a, uint32(h-16))) = bt
	*(*int32)(unsafe.Add(a, uint32(i+N))) = H
	m.StepsLeft = b
	return 10
A:
	ar = 0
	l = G + j<<2
	as = ar
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 8589934594
	*(*int64)(unsafe.Add(a, uint32(l))) = z
	*(*int64)(unsafe.Add(a, uint32(l+24))) = z
	*(*int64)(unsafe.Add(a, uint32(l+16))) = z
	at = 8
	*(*int64)(unsafe.Add(a, uint32(l+at))) = z
	J = as - at
	if ar-I&2147483640 != J {
		l = l + 32
		as = J
		goto D
	}
	if aq == 0 {
		goto b
	}
	au = 0 - J
	goto B
p:
	m.StepsLeft = b - 1
	Fn11225(m, i, g, c, p, j, o)
	a = m.M
	b = m.StepsLeft
	az = 1
	bv = m.G1
	if bv == az {
		P = g
		Q = D
		R = p
		S = n
		T = az
		goto a
	}
	goto q
r:
	m.StepsLeft = b
	return 10
t:
	aD = 0
	by = m.G1
	if by == 2 {
		goto E
	}
	aE = aD
F:
	bF = m.G1
	if bF == 2 {
		goto G
	}
	aF = aD
H:
	bM = m.G1
	if bM == 0 {
		goto I
	}
	O = aE
J:
	bO = m.G1
	aI = 0
	if base.B2i32(bO == aI)|base.B2i32(aF == aI) != 0 {
		goto K
	}
L:
	bQ = m.G1
	if bQ == 0 {
		goto M
	}
N:
	b1 = m.G1
	if b1 == 1 {
		P = aA
		Q = aB
		R = p
		S = aC
		T = 2
		goto a
	}
	goto u
E:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	aE = bE
	goto F
O:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aK = 4
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + aK
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = O
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + aK
	goto N
G:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aF = bL
	goto H
I:
	bN = m.G0
	aG = bN - 16
	m.G0 = aG
	aH = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = aH
	O = aH
	goto J
K:
	aJ = 1
	m.StepsLeft = b - 1
	Fn10792(m, O, aJ)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == aJ {
		goto O
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11397(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, cL, cM, cN, cO, cP, d, cQ, cR, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, c0, av, aw, bj, bk, bl, bm, bn, bo, bp, bq, br, c1, c2, c3 int32
	var c4, c5, c6, c7, h, c8, c9, ax, X, da, db, bs, ay, az, c, aA int32
	var dc, bt, aB, bu, dd, de, bv, df, bw, bx, by, bz, bA, bB, bC, Y int32
	var y, aC, aD, Z, aa, dg, bD, i, ab, dh, H, di, dj, z, bE, dk int32
	var bF, dl, bG, bH, dm, bI, A, ac, e, j, k, dn, ad, do, bJ, dp int32
	var dq, dr, ds, dt, bK, du, dv, ae, aE, dw, aF, dx, dy, dz, dA, dB int32
	var dC, dD, dE, bL, dF, dG, bM, dH, dI, dJ, dK, dL, dM, dN, bN, dO int32
	var dP, dQ, bO, dR, aG, dS, aH, dT, dU, bP, dV, bQ, t, dW, af, dX int32
	var ag, dY, dZ, d0, d1, d2, I, d3, d4, d5, d6, d7, aI, ah, bR, aJ int32
	var bS, d8, d9, ea, eb, ec, ed, ee, aK, ef, bT, aL, aM, aN, eg, bU int32
	var eh, ei, B, ej, bV, ek, el, bW, aO, em, bX, en, eo, bY, bZ, b0 int32
	var ep, eq, er, es, et, eu, J, ev, ew, ex, b1, ey, u, ez, eA, K int32
	var b2, eB, eC, eD, aP, eE, b3, eF, ai, eG, b4, eH, eI, eJ, eK, eL int32
	var aj, eM, eN, eO, eP, aQ, aR, L, b5, eQ, eR, eS, eT, eU, eV, eW int32
	var b6, eX, eY, aS, aT, eZ, b7, e0, e1, b8, e2, e3, e4, e5, e6, e7 int32
	var e8, ak, e9, fa, fb, b9, fc, aU, fd, ca, cb, v, aV, w, C, fe int32
	var aW, ff, aX, aY, fg, fh, aZ, fi, cc, al, am, fj, a0, fk, cd, N int32
	var ce, fl, a1, an, fm, a2, O, fn, a3, cf, fo, fp, a4, cg, fq, fr int32
	var a5, ch, fs, ft, ci, ao, fu, a6, cj, ap, D, fv, aq, fw, fx, fy int32
	var fz, fA, P, fB, fC, fD, fE, fF, a7, ar, ck, a8, cl, fG, fH, fI int32
	var fJ, fK, fL, fM, a9, fN, cm, ba, bb, bc, fO, cn, fP, fQ, E, fR int32
	var co, fS, fT, cp, bd, fU, cq, fV, fW, cr, cs, ct, fX, fY, fZ, f0 int32
	var f1, f2, Q, f3, f4, f5, cu, f6, x, f7, f8, F, cv, f9, ga, gb int32
	var be, gc, as, gd, ge, cw, gf, gg, gh, gi, gj, at, gk, gl, gm, gn int32
	var bf, bg, R, cx, gp, gq, gr, gs, gt, gu, gv, cy, gw, gx, bh, bi int32
	var gy, cz, gz, gA, cA, gB, gC, gD, gE, gF, gG, gH, au, gI, gJ, gK int32
	var cB, gL, cC, G, S, T, U, V, W, gM, gN, gO, cD, cE, cF, cG int32
	var cH, cI, cJ, gP, cK, gQ, l, n, o, p, q, r, s, gR, gS, gT int32
	var gU, gV, gW, f, gX, gY, gZ int32
	g = 0
	cL = m.G1
	if cL == 2 {
		goto o
	}
	av = l0
	aw = l1
	bj = g
	bk = g
	bl = g
	bm = g
	bn = g
	bo = g
	bp = g
	bq = g
	br = g
p:
	c1 = m.G1
	if c1 == 2 {
		goto q
	}
	h = g
r:
	c8 = m.G1
	if c8 == 0 {
		goto s
	}
	ay = bj
	az = bl
	c = bm
	aA = bn
t:
	dc = m.G1
	if dc == 0 {
		goto u
	}
	bw = ay
	bx = az
	by = aA
	bz = bp
	bA = bq
v:
	bB = bw
	bC = bk
	Y = bx
	y = by
	aC = bo
	aD = bz
	Z = bA
	aa = br
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = m.G1
	if dg == 0 {
		goto x
	}
	i = bB
	ab = bC
y:
	dh = m.G1
	if dh == 0 {
		goto z
	}
	A = ab
	ac = Y
	e = aC
	j = Z
	k = aa
A:
	dn = m.G1
	if dn == 0 {
		goto B
	}
	ad = ac
C:
	do = m.G1
	bJ = 0
	if base.B2i32(do == bJ)|base.B2i32(h == bJ) != 0 {
		goto D
	}
	aG = ad
E:
	dS = m.G1
	if dS == 0 {
		t = aG
		goto F
	}
	aH = aG
G:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(h == 1) != 0 {
		goto H
	}
	bQ = aH
I:
	t = bQ
F:
	dW = m.G1
	if dW == 0 {
		goto J
	}
	af = i
K:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(h == 2) != 0 {
		goto L
	}
	u = af
M:
	ez = m.G1
	eA = m.G1
	if eA != 0 {
		goto N
	}
	K = base.B2i32(e != 2)
O:
	if K != 0 {
		goto P
	}
	b2 = 1
Q:
	if b2 != 0 {
		goto R
	}
	b3 = K
S:
	eF = m.G1
	if eF == 0 {
		goto T
	}
	ai = b3
U:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(h == 4) != 0 {
		goto V
	}
	aU = ai
W:
	fd = m.G1
	if fd == 0 {
		G = u
		S = aU
		T = t
		U = e
		V = j
		W = k
		goto d
	}
	ca = u
	cb = aU
	v = t
	aV = e
	w = j
	C = k
X:
	fe = m.G1
	if fe == 0 {
		goto Y
	}
	ap = ca
	D = cb
Z:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(h == 5) != 0 {
		goto aa
	}
	x = ap
ab:
	f7 = m.G1
	f8 = m.G1
	if f8 != 0 {
		goto ac
	}
	F = D & -3
ad:
	if F != 0 {
		goto ae
	}
	cv = 1
af:
	if cv != 0 {
		goto ag
	}
	as = D
ah:
	gd = m.G1
	if gd == 0 {
		goto ai
	}
aj:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(h == 7) != 0 {
		goto ak
	}
	cC = as
al:
	G = x
	S = cC
	T = v
	U = F
	V = w
	W = C
d:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(h == 8) != 0 {
		goto am
	}
	cD = G
an:
	cE = cD
	cF = S
	cG = T
	cH = U
	cI = V
	cJ = W
ao:
	gP = m.G1
	if gP == 0 {
		goto ap
	}
b:
	gQ = m.G1
	if gQ == 0 {
		goto aq
	}
ar:
	m.StepsLeft = b
	return
o:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 44
	cP = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	cR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cX = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = cQ
	aw = c0
	bj = cR
	bk = cS
	bl = cT
	bm = cU
	bn = cV
	bo = cW
	bp = cX
	bq = cY
	br = cZ
	goto p
a:
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = s
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 4
	gW = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = r
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 44
	m.StepsLeft = b
	return
q:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	h = c7
	goto r
s:
	c9 = m.G0
	ax = c9 + -64
	m.G0 = ax
	X = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(ax)+60)) = X
	da = *(*int32)(unsafe.Add(a, uint32(X)))
	db = *(*int32)(unsafe.Add(a, uint32(X+4)))
	bs = da + db<<2
	ay = X
	az = base.B2i32(bs == 0)
	c = ax
	aA = bs
	goto t
u:
	if az != 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	aB = aA - 56
	if uint32(aB) < uint32(bt) {
		goto b
	}
	bu = aB - bt
	dd = base.I32_div_s(bu, int32(28))
	if bu < -27 {
		goto b
	}
	de = *(*int32)(unsafe.Add(a, _consts[6]))
	bv = de + 556
	df = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = bv
	bx = 0
	by = aB
	bz = dd + 1
	bA = df
	goto v
x:
	bD = *(*int32)(unsafe.Add(a, uint32(y+8)))
	i = bD
	ab = base.B2i32(bD == 0)
	goto y
z:
	if ab != 0 {
		ca = i
		cb = ab
		v = Y
		aV = aC
		w = Z
		C = aa
		goto X
	}
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	di = base.B2i32(H == 0)
	if H == 0 {
		cE = i
		cF = H
		cG = Y
		cH = di
		cI = Z
		cJ = aa
		goto ao
	}
	dj = *(*int32)(unsafe.Add(a, uint32(i+4)))
	z = *(*int32)(unsafe.Add(a, uint32(dj+28)))
	bE = *(*int32)(unsafe.Add(a, uint32(z)))
	if z == 0 {
		goto e
	}
	if z&3 != 0 {
		goto e
	}
	if bE&31 == 5 {
		bG = z
		goto as
	}
e:
	if bE&8192 != 0 {
		goto at
	}
	dk = *(*int32)(unsafe.Add(a, uint32(z+20)))
	bF = dk
au:
	dl = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = dl
as:
	bH = *(*int32)(unsafe.Add(a, uint32(i+4)))
	dm = *(*int32)(unsafe.Add(a, uint32(bH+32)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	A = H
	ac = bI
	e = dm
	j = bG
	k = base.B2i32(H == bI)
	goto A
at:
	bF = z + 12
	goto au
B:
	if k != 0 {
		aH = ac
		goto G
	}
	ad = (A - ac) >> 2
	goto C
D:
	dp = m.G1
	if dp == 2 {
		goto av
	}
	ae = i
	aE = ad
aw:
	dw = m.G1
	if dw != 0 {
		goto ax
	}
	aF = aE - 1
ay:
	dx = m.G1
	dy = m.G1
	if dy == 2 {
		goto az
	}
	bL = 0
aA:
	if base.B2i32(dx == 0)|base.B2i32(bL == 0) != 0 {
		goto aB
	}
	bM = ae
aC:
	dH = m.G1
	if dH == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dR = m.G1
	if dR == 1 {
		l = i
		n = A
		o = ad
		p = e
		q = j
		r = k
		s = 0
		goto a
	}
	aG = bO
	goto E
aE:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ae
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = aF
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 8
	bO = 0
	goto f
av:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 8
	dt = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(bK)))
	dv = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	ae = du
	aE = dv
	goto aw
ax:
	aF = aE
	goto ay
az:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bL = dE
	goto aA
aB:
	m.StepsLeft = b - 1
	dF = Fn7122(m, ae, aF)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto aE
	}
	bM = dF
	goto aC
aD:
	bO = bM
	goto f
H:
	m.StepsLeft = b - 1
	dU = Fn7122(m, i, 0)
	a = m.M
	b = m.StepsLeft
	bP = 1
	dV = m.G1
	if dV == bP {
		l = i
		n = A
		o = aH
		p = e
		q = j
		r = k
		s = bP
		goto a
	}
	bQ = dU
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	af = c + 48
	goto K
L:
	ag = 0
	dY = m.G1
	if dY == 2 {
		goto aF
	}
	aI = 25377740
	ah = af
	bR = ag
	aJ = ag
	bS = ag
aG:
	d8 = m.G1
	if d8 == 2 {
		goto aH
	}
	aK = ag
aI:
	ef = m.G1
	if ef == 0 {
		goto aJ
	}
	aM = bR
	aN = bS
aK:
	eg = m.G1
	bU = 0
	if base.B2i32(eg == bU)|base.B2i32(aK == bU) != 0 {
		goto aL
	}
	B = aM
aM:
	ej = m.G1
	if ej == 0 {
		goto aN
	}
	aO = aJ
aO:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(aK == 1) != 0 {
		goto aP
	}
aQ:
	eo = m.G1
	if eo == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ey = m.G1
	if ey == 1 {
		l = af
		n = A
		o = t
		p = e
		q = j
		r = k
		s = 2
		goto a
	}
	u = b1
	goto M
aF:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 20
	d2 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(I)))
	d4 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aI = d3
	ah = d7
	bR = d4
	aJ = d5
	bS = d6
	goto aG
h:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = b0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aI
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bZ
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aN
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 20
	b1 = 0
	goto g
aH:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	aK = ee
	goto aI
aJ:
	bT = m.G0
	aL = bT - 16
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = ah
	aM = bT
	aN = aL
	goto aK
aL:
	m.StepsLeft = b - 1
	eh = Fn9511(m, 120)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		bY = aM
		bZ = aJ
		b0 = 0
		goto h
	}
	B = eh
	goto aM
aN:
	bV = B + 16
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if ek&32 != 0 {
		goto aS
	}
	bW = bV
aT:
	aO = bW
	goto aO
aS:
	el = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = el
	goto aT
aP:
	m.StepsLeft = b - 1
	Fn9362(m, B, aO, aI, ah)
	a = m.M
	b = m.StepsLeft
	bX = 1
	en = m.G1
	if en == bX {
		bY = B
		bZ = aO
		b0 = bX
		goto h
	}
	goto aQ
aR:
	m.G0 = aN + 16
	b1 = B
	goto g
N:
	K = A
	goto O
P:
	b2 = ez
	goto Q
R:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(h == 3) != 0 {
		goto aU
	}
	aP = K
aV:
	eE = m.G1
	if eE == 0 {
		G = u
		S = aP
		T = t
		U = e
		V = j
		W = k
		goto d
	}
	b3 = aP
	goto S
aU:
	m.StepsLeft = b - 1
	eC = Fn9518(m, u, 25394171, 15)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		l = u
		n = K
		o = t
		p = e
		q = j
		r = k
		s = 3
		goto a
	}
	aP = eC
	goto aV
T:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	ai = c + 32
	goto U
V:
	b4 = 0
	eH = m.G1
	if eH == 2 {
		goto aW
	}
	aQ = u
	aR = 25403373
	L = ai
	b5 = b4
aX:
	eQ = m.G1
	if eQ == 2 {
		goto aY
	}
	b6 = b4
aZ:
	eX = m.G1
	if eX == 0 {
		goto a0
	}
	aT = b5
a1:
	eZ = m.G1
	b7 = 0
	if base.B2i32(eZ == b7)|base.B2i32(b6 == b7) != 0 {
		goto a2
	}
	b8 = L
a3:
	e2 = m.G1
	if e2 == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fc = m.G1
	if fc == 1 {
		l = u
		n = ai
		o = t
		p = e
		q = j
		r = k
		s = 4
		goto a
	}
	aU = b9
	goto W
aW:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 16
	eL = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(aj)))
	eN = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	aQ = eM
	aR = eN
	L = eO
	b5 = eP
	goto aX
a5:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aQ
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aT
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 16
	b9 = 0
	goto i
aY:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	b6 = eW
	goto aZ
a0:
	eY = m.G0
	aS = eY - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = L
	aT = aS
	goto a1
a2:
	m.StepsLeft = b - 1
	e0 = Fn9357(m, aQ, aR, L)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		goto a5
	}
	b8 = e0
	goto a3
a4:
	m.G0 = aT + 16
	b9 = b8
	goto i
Y:
	aW = *(*int32)(unsafe.Add(a, uint32(y+16)))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if ff&2 == 0 {
		goto a6
	}
	cc = aW
a7:
	al = 0
	am = *(*int32)(unsafe.Add(a, uint32(cc-8)))
	if am == al {
		N = al
		goto c
	}
	fj = *(*int32)(unsafe.Add(a, uint32(am)))
	switch int32(uint32(fj)>>12)&31 - 2 {
	case 0:
		goto a8
	default:
		N = al
	case 4:
		goto a9
	}
c:
	ce = N
ba:
	fl = *(*int32)(unsafe.Add(a, uint32(ce+8)))
	a1 = *(*int32)(unsafe.Add(a, uint32(fl+32)))
	an = 0
	fm = m.G0
	a2 = fm - 16
	if 174 < uint32(a1) {
		goto bb
	}
	O = a1
bc:
	if O == 0 {
		a6 = an
		goto j
	}
	fn = *(*int32)(unsafe.Add(a, _consts[84]))
	if uint32(fn) <= uint32(O) {
		a6 = an
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = a3
	cf = a3 + 20
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(a3+16))))
	if fo&1 == 0 {
		goto bd
	}
	a4 = cf
be:
	cg = int32(uint32(O) >> 9)
	fq = *(*int32)(unsafe.Add(a, uint32(a4)))
	if uint32(fq) <= uint32(cg) {
		ao = an
		goto k
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(fr+cg<<2)))
	if a5 == 0 {
		ao = an
		goto k
	}
	ch = a5 + 20
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(a5+16))))
	if fs&1 == 0 {
		goto bf
	}
	ci = ch
bg:
	ao = ci + O&511<<3 + 8
k:
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = a2 + 12
	if ao == 0 {
		goto bh
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	a6 = fu
j:
	cj = a6
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	ap = c + 16
	D = cj
	goto Z
a6:
	aX = aW
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX-8)))
	if aY != 0 {
		goto bk
	}
bl:
	fh = *(*int32)(unsafe.Add(a, uint32(aX-4)))
	aZ = fh & -4
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if fi&2 == 0 {
		aX = aZ
		goto bj
	}
	cc = aZ
	goto a7
bk:
	fg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if fg&126976 == 24576 {
		N = aY
		goto c
	}
	goto bl
a8:
	a0 = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if a0 == 0 {
		N = al
		goto c
	}
	fk = *(*int32)(unsafe.Add(a, uint32(a0)))
	if fk&126976 == 24576 {
		goto bm
	}
	cd = 0
bn:
	N = cd
	goto c
a9:
	ce = am
	goto ba
bm:
	cd = a0
	goto bn
bb:
	O = int32(uint32(a1) >> 4)
	goto bc
bd:
	fp = *(*int32)(unsafe.Add(a, uint32(cf)))
	a4 = fp
	goto be
bf:
	ft = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = ft
	goto bg
bh:
	cj = 0
	goto bi
aa:
	aq = 0
	fw = m.G1
	if fw == 2 {
		goto bo
	}
	a7 = 25377740
	ar = ap
	ck = aq
	a8 = aq
	cl = aq
bp:
	fG = m.G1
	if fG == 2 {
		goto bq
	}
	a9 = aq
br:
	fN = m.G1
	if fN == 0 {
		goto bs
	}
	bb = ck
	bc = cl
bt:
	fO = m.G1
	cn = 0
	if base.B2i32(fO == cn)|base.B2i32(a9 == cn) != 0 {
		goto bu
	}
	E = bb
bv:
	fR = m.G1
	if fR == 0 {
		goto bw
	}
	bd = a8
bx:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(a9 == 1) != 0 {
		goto by
	}
bz:
	fW = m.G1
	if fW == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f6 = m.G1
	if f6 == 1 {
		l = ap
		n = D
		o = v
		p = aV
		q = w
		r = C
		s = 5
		goto a
	}
	x = cu
	goto ab
bo:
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
	a7 = fB
	ar = fF
	ck = fC
	a8 = fD
	cl = fE
	goto bp
m:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = ct
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = a7
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = bc
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 20
	cu = 0
	goto l
bq:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	a9 = fM
	goto br
bs:
	cm = m.G0
	ba = cm - 16
	m.G0 = ba
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = ar
	bb = cm
	bc = ba
	goto bt
bu:
	m.StepsLeft = b - 1
	fP = Fn9511(m, 120)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		cr = bb
		cs = a8
		ct = 0
		goto m
	}
	E = fP
	goto bv
bw:
	co = E + 16
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if fS&32 != 0 {
		goto bB
	}
	cp = co
bC:
	bd = cp
	goto bx
bB:
	fT = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = fT
	goto bC
by:
	m.StepsLeft = b - 1
	Fn9362(m, E, bd, a7, ar)
	a = m.M
	b = m.StepsLeft
	cq = 1
	fV = m.G1
	if fV == cq {
		cr = E
		cs = bd
		ct = cq
		goto m
	}
	goto bz
bA:
	m.G0 = bc + 16
	cu = E
	goto l
ac:
	F = aV
	goto ad
ae:
	cv = f7
	goto af
ag:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(h == 6) != 0 {
		goto bD
	}
	be = D
bE:
	gc = m.G1
	if gc == 0 {
		G = x
		S = be
		T = v
		U = F
		V = w
		W = C
		goto d
	}
	as = be
	goto ah
bD:
	m.StepsLeft = b - 1
	ga = Fn9518(m, x, 25394171, 15)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		l = x
		n = D
		o = v
		p = F
		q = w
		r = C
		s = 6
		goto a
	}
	be = ga
	goto bE
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	goto aj
ak:
	cw = 0
	gf = m.G1
	if gf == 2 {
		goto bF
	}
	bf = x
	bg = 25403373
	R = c
	cx = cw
bG:
	gp = m.G1
	if gp == 2 {
		goto bH
	}
	cy = cw
bI:
	gw = m.G1
	if gw == 0 {
		goto bJ
	}
	bi = cx
bK:
	gy = m.G1
	cz = 0
	if base.B2i32(gy == cz)|base.B2i32(cy == cz) != 0 {
		goto bL
	}
	cA = R
bM:
	gB = m.G1
	if gB == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gL = m.G1
	if gL == 1 {
		l = x
		n = as
		o = v
		p = F
		q = w
		r = C
		s = 7
		goto a
	}
	cC = cB
	goto al
bF:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 16
	gj = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = *(*int32)(unsafe.Add(a, uint32(at)))
	gl = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(at)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(at)+12))
	bf = gk
	bg = gl
	R = gm
	cx = gn
	goto bG
bO:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = 0
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bf
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bi
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 16
	cB = 0
	goto n
bH:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 4
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	cy = gv
	goto bI
bJ:
	gx = m.G0
	bh = gx - 16
	m.G0 = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = R
	bi = bh
	goto bK
bL:
	m.StepsLeft = b - 1
	gz = Fn9357(m, bf, bg, R)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		goto bO
	}
	cA = gz
	goto bM
bN:
	m.G0 = bi + 16
	cB = cA
	goto n
am:
	m.StepsLeft = b - 1
	gN = m.T0[av].(func(*base.Module, int32, int32) int32)(m, aw, G)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		l = G
		n = S
		o = T
		p = U
		q = V
		r = W
		s = 8
		goto a
	}
	cD = gN
	goto an
ap:
	cK = aD - 1
	if cK != 0 {
		bB = cE
		bC = cF
		Y = cG
		y = y - 28
		aC = cH
		aD = cK
		Z = cI
		aa = cJ
		goto w
	}
	goto b
aq:
	m.G0 = c - -64
	goto ar
}
func Fn11472(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bw, bx, by, bz, bA, u, bB, bC, bD, bE, bF, bG, bH, c, C int32
	var aF, D, aG, E, g, bI, bJ, bK, bL, bM, bN, bO, e, bP, bQ, aH int32
	var x, F, bR, bS, aI, aJ, y, aj, G, bT, H, aK, ak, al, am, bU int32
	var aL, bV, bW, aM, I, bX, aN, bY, J, bZ, b0, d, U, b1, aO, V int32
	var W, b2, b3, b4, aP, X, h, r, b5, Y, b6, b7, b8, b9, ca, Z int32
	var cb, cc, cd, ce, s, z, K, aQ, cf, cg, ch, ci, cj, ck, cl, an int32
	var cm, A, cn, co, aR, aS, aT, aa, ab, cp, ao, aU, cq, aV, cr, cs int32
	var ct, aW, cu, aX, ac, ad, cv, cw, ap, cx, aY, cy, cz, aZ, a0, a1 int32
	var a2, cA, cB, cC, cD, cE, cF, ae, cG, cH, cI, a3, a4, cJ, v, cK int32
	var a5, aq, a6, ar, cL, cM, cN, f, cO, cP, cQ, cR, a7, a8, L, N int32
	var cS, af, a9, as, ba, at, O, cT, cU, cV, q, cW, bb, ag, cX, cY int32
	var bc, bd, be, bf, bg, cZ, bh, bi, bj, bk, bl, bm, bn, c0, B, P int32
	var Q, R, S, T, c1, c2, c3, bo, au, av, aw, ax, ay, c4, c5, ah int32
	var c6, c7, c8, bp, az, aA, aB, aC, aD, c9, da, ai, db, dc, dd, bq int32
	var br, bs, bt, bu, bv, de, df, aE, dg, dh, di, i, j, k, l, n int32
	var o, p, dj, dk, dl, dm, dn, do, w, dp, dq, dr int32
	t = 0
	bw = m.G1
	if bw == 2 {
		goto f
	}
	c = l0
	C = t
	aF = t
	D = t
	aG = t
	E = t
	g = t
g:
	bI = m.G1
	if bI == 2 {
		goto h
	}
	e = t
i:
	bP = m.G1
	if bP == 0 {
		goto j
	}
	x = aF
	F = aG
k:
	bR = m.G1
	if bR == 0 {
		goto l
	}
	y = C
	aj = x
	G = D
m:
	bT = m.G1
	if bT == 0 {
		goto n
	}
	al = aj
	am = E
o:
	bU = m.G1
	aL = 0
	if base.B2i32(bU == aL)|base.B2i32(e == aL) != 0 {
		goto p
	}
q:
	bW = m.G1
	if bW == 0 {
		goto r
	}
	aM = al
	I = am
s:
	bX = m.G1
	if bX == 0 {
		goto t
	}
	d = aM
	U = G
u:
	b1 = m.G1
	if b1 == 0 {
		goto v
	}
	V = y
	W = U
w:
	b2 = m.G1
	if b2 == 0 {
		goto x
	}
	X = V
	h = W
	r = I
y:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
	v = g
A:
	cK = m.G1
	if cK == 0 {
		goto B
	}
	ar = X
C:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	f = ar
E:
	cO = m.G1
	if cO == 0 {
		goto F
	}
G:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
I:
	cR = m.G1
	if cR == 0 {
		bc = c
		bd = f
		be = h
		bf = r
		bg = v
		goto J
	}
	a7 = f
	a8 = h
	L = r
	N = v
K:
	cS = m.G1
	if cS == 0 {
		goto L
	}
	at = a7
	O = a8
M:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(e == 4) != 0 {
		goto N
	}
	q = at
O:
	cW = m.G1
	if cW == 0 {
		goto P
	}
	ag = c
Q:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
S:
	bc = ag
	bd = q
	be = O
	bf = L
	bg = N
J:
	cZ = m.G1
	if cZ == 0 {
		goto T
	}
	bi = bc
U:
	bj = bi
	bk = bd
	bl = be
	bm = bf
	bn = bg
V:
	c0 = m.G1
	if c0 == 0 {
		goto W
	}
	B = bj
	P = bk
	Q = d
	R = bl
	S = bm
	T = bn
b:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
Y:
	c3 = m.G1
	if c3 == 0 {
		goto Z
	}
	bo = B
	au = P
	av = Q
	aw = R
	ax = S
	ay = T
aa:
	c4 = m.G1
	if c4 == 0 {
		goto ab
	}
	ah = bo
ac:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 7) != 0 {
		goto ad
	}
ae:
	c8 = m.G1
	if c8 == 0 {
		goto af
	}
	bp = ah
	az = au
	aA = av
	aB = aw
	aC = ax
	aD = ay
ag:
	c9 = m.G1
	if c9 == 0 {
		goto ah
	}
	ai = bp
ai:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 8) != 0 {
		goto aj
	}
ak:
	dd = m.G1
	if dd == 0 {
		goto al
	}
	bq = ai
	br = az
	bs = aA
	bt = aB
	bu = aC
	bv = aD
am:
	de = m.G1
	if de == 0 {
		goto an
	}
	aE = bq
ao:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(e == 9) != 0 {
		goto ap
	}
aq:
	di = m.G1
	if di == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 28
	bA = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = bB
	C = bH
	aF = bC
	D = bD
	aG = bE
	E = bF
	g = bG
	goto g
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = p
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = o
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 28
	m.StepsLeft = b
	return 0
h:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	e = bO
	goto i
j:
	bQ = m.G0
	aH = bQ - 16
	m.G0 = aH
	x = base.B2i32(c == 0)
	F = aH
	goto k
l:
	if x != 0 {
		B = c
		P = C
		Q = x
		R = D
		S = E
		T = g
		goto b
	}
	if c&3 != 0 {
		B = c
		P = C
		Q = x
		R = D
		S = E
		T = g
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if bS&31 != 12 {
		B = c
		P = C
		Q = x
		R = D
		S = E
		T = g
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aJ = aI & -2
	y = aI
	aj = aJ
	G = aJ
	goto m
n:
	H = aj
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = base.B2i32(H == 27872512)
	if H == 27872512 {
		aM = H
		I = aK
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if ak != 0 {
		H = ak
		goto as
	}
	al = ak
	am = aK
	goto o
p:
	m.StepsLeft = b - 1
	Fn5076(m, G, 27872512)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		i = c
		j = y
		k = al
		l = G
		n = am
		o = g
		p = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aN = c + 20
	if y&1 == 0 {
		goto at
	}
	J = aN
au:
	bZ = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if bZ != 0 {
		bo = c
		au = y
		av = J
		aw = G
		ax = I
		ay = g
		goto aa
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	d = J
	U = b0
	goto u
at:
	bY = *(*int32)(unsafe.Add(a, uint32(aN)))
	J = bY
	goto au
v:
	if U != 0 {
		bj = c
		bk = y
		bl = U
		bm = I
		bn = g
		goto V
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d+8)))
	V = aO
	W = base.B2i32(aO == 0)
	goto w
x:
	if W != 0 {
		a7 = V
		a8 = W
		L = I
		N = g
		goto K
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(V+8)))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aP
	X = b3
	h = b4
	r = aP
	goto y
z:
	Y = 0
	b6 = m.G1
	if b6 == 2 {
		goto av
	}
	s = X
	z = 27870368
	K = Y
	aQ = Y
aw:
	cf = m.G1
	if cf == 2 {
		goto ax
	}
	an = Y
ay:
	cm = m.G1
	if cm != 0 {
		goto az
	}
	A = base.B2i32(s == 0)
aA:
	cn = m.G1
	if cn == 0 {
		goto aB
	}
	aT = Y
	aa = K
	ab = A
aC:
	cp = m.G1
	if cp == 0 {
		goto aD
	}
aE:
	cq = m.G1
	aV = 0
	if base.B2i32(cq == aV)|base.B2i32(an == aV) != 0 {
		goto aF
	}
aG:
	cs = m.G1
	if cs == 0 {
		goto aH
	}
aI:
	ct = m.G1
	if ct == 0 {
		goto aJ
	}
	ac = aa
	ad = ab
c:
	cv = m.G1
	if cv == 0 {
		goto aK
	}
	ap = z
aL:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(an == 1) != 0 {
		goto aM
	}
aN:
	cz = m.G1
	if cz == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a4 = 1
	cJ = m.G1
	if cJ == a4 {
		i = c
		j = X
		k = d
		l = h
		n = r
		o = g
		p = a4
		goto a
	}
	v = a3
	goto A
av:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 16
	ca = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(Z)))
	cc = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	s = cb
	z = cc
	K = ce
	aQ = cd
	goto aw
e:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = a2
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = s
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = a0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 16
	a3 = 0
	goto d
ax:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	an = cl
	goto ay
az:
	A = aQ
	goto aA
aB:
	if A != 0 {
		ac = K
		ad = A
		goto c
	}
	if s&3 != 0 {
		ac = K
		ad = A
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(s)))
	if co&31 != 12 {
		ac = K
		ad = A
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(s+16)))
	aS = aR & -2
	aT = aS
	aa = aR
	ab = aS
	goto aC
aD:
	ao = aT
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == ao {
		goto aI
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ao+52)))
	if aU != 0 {
		ao = aU
		goto aP
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn5076(m, ab, z)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		aZ = z
		a0 = aa
		a1 = ab
		a2 = 0
		goto e
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	aW = s + 20
	if aa&1 != 0 {
		goto aQ
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = cu
aR:
	a3 = aX
	goto d
aQ:
	aX = aW
	goto aR
aK:
	cw = *(*int32)(unsafe.Add(a, uint32(z)))
	ap = cw
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5077(m, s, ap)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cy = m.G1
	if cy == aY {
		aZ = ap
		a0 = ac
		a1 = ad
		a2 = aY
		goto e
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a5 = base.B2i32(uint32(h) < 2097152)
	if a5 == 0 {
		goto aS
	}
	a6 = a5
aT:
	ar = a6
	goto C
aS:
	aq = h & 2097151
	if aq != 0 {
		bp = c
		az = aq
		aA = d
		aB = h
		aC = r
		aD = v
		goto ag
	}
	a6 = aq
	goto aT
D:
	m.StepsLeft = b - 1
	cM = Fn5775(m, 28)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		i = c
		j = ar
		k = d
		l = h
		n = r
		o = v
		p = 2
		goto a
	}
	f = cM
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 5208
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f))) = 5
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = v
	goto G
H:
	m.StepsLeft = b - 1
	Fn11451(m, r, f)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		i = c
		j = f
		k = d
		l = h
		n = r
		o = v
		p = 3
		goto a
	}
	goto I
L:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	a9 = base.B2i32(uint32(af) < 2097152)
	if a9 == 0 {
		goto aU
	}
	ba = a9
aV:
	at = ba
	O = af
	goto M
aU:
	as = af & 2097151
	if as != 0 {
		bq = c
		br = as
		bs = d
		bt = af
		bu = L
		bv = N
		goto am
	}
	ba = as
	goto aV
N:
	m.StepsLeft = b - 1
	cU = Fn5775(m, 28)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		i = c
		j = at
		k = d
		l = O
		n = L
		o = N
		p = 4
		goto a
	}
	q = cU
	goto O
P:
	*(*int64)(unsafe.Add(a, uint32(q)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 5208
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(q))) = 5
	bb = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bb
	ag = bb
	goto Q
R:
	m.StepsLeft = b - 1
	Fn11451(m, ag, q)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		i = ag
		j = q
		k = d
		l = O
		n = L
		o = N
		p = 5
		goto a
	}
	goto S
T:
	bh = d + 4
	*(*int32)(unsafe.Add(a, uint32(bh))) = 1
	bi = bh
	goto U
W:
	m.G0 = F + 16
	m.StepsLeft = b
	return 10
X:
	m.StepsLeft = b - 1
	Fn5077(m, B, 25177805)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		i = B
		j = P
		k = Q
		l = R
		n = S
		o = T
		p = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	c5 = *(*int32)(unsafe.Add(a, _consts[14]))
	ah = c5
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5036(m, ah, 25177863, 0)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		i = ah
		j = au
		k = av
		l = aw
		n = ax
		o = ay
		p = 7
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	da = *(*int32)(unsafe.Add(a, _consts[57]))
	ai = da
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5036(m, ai, 25343342, 0)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		i = ai
		j = az
		k = aA
		l = aB
		n = aC
		o = aD
		p = 8
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	df = *(*int32)(unsafe.Add(a, _consts[57]))
	aE = df
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5036(m, aE, 25343342, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		i = aE
		j = br
		k = bs
		l = bt
		n = bu
		o = bv
		p = 9
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cs, ct, cu, cv, cw, k, cx, cy, cz, cA, cB, cC, cD, cE, g int32
	var y, f, I, bo, J, bp, h, cF, cG, cH, cI, cJ, cK, cL, i, cM int32
	var cN, bq, B, j, cO, cP, br, bs, aG, R, l, cQ, S, aH, aI, cR int32
	var bt, cS, cT, bu, cU, bv, bw, cV, bx, T, C, U, cW, cX, K, cY int32
	var by, cZ, c0, c1, c2, c3, aJ, c4, c5, c6, aK, aL, bz, c7, c8, c9 int32
	var da, db, dc, dd, bA, de, df, D, aM, V, dg, bB, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, aN, dq, dr, ds, bC, bD, dt, aO, du, W, aP int32
	var dv, bE, bF, aQ, L, dw, bG, dx, aR, aS, aT, aU, X, d, dy, Y int32
	var dz, dA, dB, dC, dD, aV, dE, dF, dG, n, N, bH, dH, dI, dJ, dK int32
	var dL, dM, dN, aW, dO, E, dP, dQ, bI, bJ, bK, Z, aa, dR, aX, bL int32
	var dS, bM, dT, dU, dV, bN, dW, bO, dX, dY, ab, ac, dZ, bP, d0, d1 int32
	var bQ, bR, bS, d2, d3, d4, d5, d6, d7, aY, d8, d9, ea, bT, eb, e int32
	var ec, O, ad, ed, ee, ef, ae, eg, z, aZ, a0, af, o, bU, a1, eh int32
	var ei, ag, bV, a2, bW, bX, bY, bZ, a3, a4, ej, ek, ah, a5, ai, c int32
	var el, aj, F, em, b0, en, eo, ep, eq, er, a6, es, et, eu, ak, a7 int32
	var a8, ev, ew, ex, ey, ez, eA, eB, eC, b1, eD, eE, b2, eF, eG, eH int32
	var eI, eJ, eK, eL, a9, eM, eN, eO, b3, eP, b4, eQ, ba, al, eR, bb int32
	var bc, eS, bd, be, bf, eT, G, eU, eV, eW, eX, eY, am, eZ, e0, e1 int32
	var e2, b5, b6, b7, b8, e3, e4, e5, e6, e7, e8, e9, b9, fa, H, P int32
	var fb, ca, A, an, ao, bg, fc, fd, fe, cb, cc, cd, ce, ff, fg, bh int32
	var bi, bj, cf, cg, ch, fh, fi, ci, ap, bk, bl, bm, cj, fj, fk, ck int32
	var fl, fm, fn, fo, fp, fq, fr, aq, fs, ft, fu, fv, bn, ar, as, fw int32
	var fx, at, fy, cl, fz, fA, fB, fC, fD, fE, fF, Q, fG, fH, fI, fJ int32
	var fK, fL, fM, cm, fN, cn, co, cp, fO, fP, cq, fQ, fR, fS, fT, fU int32
	var fV, fW, fX, cr, fY, fZ, f0, f1, f2, f3, au, av, aw, ax, ay, az int32
	var f4, aA, aB, aC, aD, aE, aF, f5, f6, f7, p, q, r, s, t, u int32
	var v, f8, f9, ga, gb, gc, gd, w, ge, gf, gg int32
	x = 0
	cs = m.G1
	if cs == 2 {
		goto n
	}
	g = l0
	y = l1
	f = l2
	I = x
	bo = x
	J = x
	bp = x
	h = x
o:
	cF = m.G1
	if cF == 2 {
		goto p
	}
	i = x
q:
	cM = m.G1
	if cM == 0 {
		goto r
	}
	B = bo
	j = bp
s:
	cO = m.G1
	if cO == 0 {
		goto t
	}
	aG = I
	R = B
	l = J
u:
	cQ = m.G1
	if cQ == 0 {
		goto v
	}
	aI = aG
w:
	cR = m.G1
	bt = 0
	if base.B2i32(cR == bt)|base.B2i32(i == bt) != 0 {
		goto x
	}
y:
	cT = m.G1
	if cT == 0 {
		goto z
	}
	bu = aI
A:
	cU = m.G1
	if cU == 0 {
		goto B
	}
	T = y
	C = bu
	U = R
C:
	cW = m.G1
	if cW == 0 {
		goto D
	}
	K = T
E:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(i == 1) != 0 {
		goto F
	}
	aO = g
G:
	du = m.G1
	if du == 0 {
		au = aO
		av = K
		aw = C
		ax = U
		ay = l
		az = h
		goto d
	}
	W = aO
	aP = K
H:
	dv = m.G1
	if dv == 0 {
		goto I
	}
	aU = aP
	X = C
	d = U
J:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(i == 2) != 0 {
		goto K
	}
	e = h
L:
	ec = m.G1
	if ec == 0 {
		goto M
	}
	O = W
	ad = aU
N:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(i == 3) != 0 {
		goto O
	}
	ae = ad
P:
	eg = m.G1
	if eg == 0 {
		goto Q
	}
	ah = O
	a5 = ae
	ai = X
	c = l
R:
	el = m.G1
	if el == 0 {
		goto S
	}
	aj = ah
	F = a5
T:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(i == 4) != 0 {
		goto U
	}
	b4 = aj
V:
	eQ = m.G1
	if eQ == 0 {
		goto W
	}
	be = b4
	bf = ai
X:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(i == 5) != 0 {
		goto Y
	}
Z:
	bn = be
	ar = F
	as = bf
g:
	fw = m.G1
	if fw == 0 {
		goto aa
	}
	at = bn
ab:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(i == 6) != 0 {
		goto ac
	}
ad:
	au = at
	av = ar
	aw = as
	ax = d
	ay = c
	az = e
d:
	f4 = m.G1
	if f4 == 0 {
		goto ae
	}
	aA = au
	aB = av
	aC = aw
	aD = ax
	aE = ay
	aF = az
e:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(i == 7) != 0 {
		goto af
	}
ag:
	f7 = m.G1
	if f7 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 32
	cw = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	cy = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(k)+24))
	cD = *(*int32)(unsafe.Add(a, uint32(k)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = cx
	y = cE
	f = cy
	I = cz
	bo = cA
	J = cB
	bp = cC
	h = cD
	goto o
a:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = v
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = u
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 32
	m.StepsLeft = b
	return 0
p:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	i = cL
	goto q
r:
	cN = m.G0
	bq = cN - 16
	m.G0 = bq
	B = base.B2i32(f == 0)
	j = bq
	goto s
t:
	if B != 0 {
		aA = g
		aB = y
		aC = I
		aD = B
		aE = J
		aF = h
		goto e
	}
	if f&3 != 0 {
		aA = g
		aB = y
		aC = I
		aD = B
		aE = J
		aF = h
		goto e
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	if cP&31 != 12 {
		aA = g
		aB = y
		aC = I
		aD = B
		aE = J
		aF = h
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bs = br & -2
	aG = bs
	R = bs
	l = br
	goto u
v:
	S = aG
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 27872512 {
		bu = S
		goto A
	}
	aH = *(*int32)(unsafe.Add(a, uint32(S+52)))
	if aH != 0 {
		S = aH
		goto ai
	}
	aI = aH
	goto w
x:
	m.StepsLeft = b - 1
	Fn5076(m, R, 27872512)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		p = g
		q = y
		r = aI
		s = R
		t = l
		u = h
		v = 0
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bv = f + 20
	bw = l & 1
	if bw == 0 {
		goto aj
	}
	bx = bv
ak:
	T = base.B2i32(y == 0)
	C = bx
	U = bw
	goto C
aj:
	cV = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = cV
	goto ak
D:
	if T != 0 {
		W = g
		aP = T
		goto H
	}
	cX = *(*int32)(unsafe.Add(a, uint32(C+28)))
	K = cX
	goto E
F:
	by = 0
	cZ = m.G1
	if cZ == 2 {
		goto al
	}
	aK = g
	aL = f
	bz = by
am:
	c7 = m.G1
	if c7 == 2 {
		goto an
	}
	bA = by
ao:
	de = m.G1
	if de == 0 {
		goto ap
	}
	aM = aL
	V = bz
aq:
	dg = m.G1
	bB = 0
	if base.B2i32(dg == bB)|base.B2i32(bA == bB) != 0 {
		goto ar
	}
as:
	di = m.G1
	if di == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bD = 1
	dt = m.G1
	if dt == bD {
		p = g
		q = K
		r = C
		s = U
		t = l
		u = h
		v = bD
		goto a
	}
	aO = bC
	goto G
al:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 12
	c3 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	c5 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aK = c4
	aL = c5
	bz = c6
	goto am
au:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aK
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = V
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 12
	bC = 0
	goto h
an:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	bA = dd
	goto ao
ap:
	df = m.G0
	D = df - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aL
	aM = D + 4
	V = D
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn7146(m, aK, aM)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto au
	}
	goto as
at:
	dj = *(*int32)(unsafe.Add(a, uint32(V)+8))
	m.G0 = V + 16
	bC = dj
	goto h
I:
	bE = *(*int32)(unsafe.Add(a, _consts[61]))
	if bE != 0 {
		aR = aP
		aS = C
		aT = bE
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bF
	aQ = 0
	L = *(*int32)(unsafe.Add(a, uint32(bF+28)))
	dw = base.B2i32(L == aQ)
	if L == aQ {
		aR = dw
		aS = L
		aT = aQ
		goto i
	}
	bG = L + 12
	dx = *(*int32)(unsafe.Add(a, uint32(bG)))
	aR = bG
	aS = L
	aT = dx
i:
	aU = aR
	X = aS
	d = aT
	goto J
K:
	Y = 0
	dz = m.G1
	if dz == 2 {
		goto av
	}
	n = W
	N = Y
	bH = Y
aw:
	dH = m.G1
	if dH == 2 {
		goto ax
	}
	aW = Y
ay:
	dO = m.G1
	if dO != 0 {
		goto az
	}
	E = base.B2i32(n == 0)
aA:
	dP = m.G1
	if dP == 0 {
		goto aB
	}
	bK = Y
	Z = N
	aa = E
aC:
	dR = m.G1
	if dR == 0 {
		goto aD
	}
aE:
	dS = m.G1
	bM = 0
	if base.B2i32(dS == bM)|base.B2i32(aW == bM) != 0 {
		goto aF
	}
aG:
	dU = m.G1
	if dU == 0 {
		goto aH
	}
aI:
	dV = m.G1
	if dV == 0 {
		goto aJ
	}
	ab = Z
	ac = aa
f:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(aW == 1) != 0 {
		goto aK
	}
aL:
	d1 = m.G1
	if d1 == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eb = m.G1
	if eb == 1 {
		p = W
		q = aU
		r = X
		s = d
		t = l
		u = h
		v = 2
		goto a
	}
	e = bT
	goto L
av:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 12
	dD = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(aV)))
	dF = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	n = dE
	N = dG
	bH = dF
	goto aw
k:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = bS
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = n
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = bQ
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 12
	bT = 0
	goto j
ax:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	aW = dN
	goto ay
az:
	E = bH
	goto aA
aB:
	if E != 0 {
		ab = N
		ac = E
		goto f
	}
	if n&3 != 0 {
		ab = N
		ac = E
		goto f
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if dQ&31 != 12 {
		ab = N
		ac = E
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(n+16)))
	bJ = bI & -2
	bK = bJ
	Z = bI
	aa = bJ
	goto aC
aD:
	aX = bK
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aX == 27855664 {
		goto aI
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aX+52)))
	if bL != 0 {
		aX = bL
		goto aN
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn5076(m, aa, 27855664)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		bQ = Z
		bR = aa
		bS = 0
		goto k
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	bN = n + 20
	if Z&1 != 0 {
		goto aO
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = dW
aP:
	dX = *(*int32)(unsafe.Add(a, uint32(bO+16)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX+8)))
	bT = dY
	goto j
aO:
	bO = bN
	goto aP
aK:
	m.StepsLeft = b - 1
	Fn5077(m, n, 25282067)
	a = m.M
	b = m.StepsLeft
	bP = 1
	d0 = m.G1
	if d0 == bP {
		bQ = ab
		bR = ac
		bS = bP
		goto k
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	O = j + 12
	ad = d + 36
	goto N
O:
	m.StepsLeft = b - 1
	ee = Fn9383(m, ad, e, O)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		p = O
		q = ad
		r = X
		s = d
		t = l
		u = e
		v = 3
		goto a
	}
	ae = ee
	goto P
Q:
	z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if aZ == 0 {
		goto aQ
	}
	if ae != 0 {
		goto aR
	}
	a0 = 0
aS:
	af = 0
	o = aZ
	bU = x
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	eh = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if f != eh {
		goto aT
	}
	bW = 1
	bX = 16
	*(*uint8)(unsafe.Add(a, uint32(z+bX))) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(o))) = a1 | 2
	bY = *(*int32)(unsafe.Add(a, uint32(o+bX)))
	if bY != 0 {
		o = bY
		bU = bW
		goto l
	}
	bZ = a0 + 4
	*(*int32)(unsafe.Add(a, uint32(bZ))) = af
	a3 = bZ
aU:
	a4 = e + 24
	ej = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = ej - 1
	ek = *(*int32)(unsafe.Add(a, uint32(a3)))
	ah = ek
	a5 = a4
	ai = a3
	c = z
	goto R
aQ:
	*(*int32)(unsafe.Add(a, uint32(z+4))) = 0
	au = O
	av = ae
	aw = aZ
	ax = d
	ay = z
	az = e
	goto d
aR:
	a0 = z
	goto aS
aT:
	if a1&2 == 0 {
		goto aV
	}
	ag = af
aW:
	bV = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if bV != 0 {
		af = ag
		o = bV
		goto l
	}
	a2 = a0 + 4
	*(*int32)(unsafe.Add(a, uint32(a2))) = ag
	if bU != 0 {
		a3 = a2
		goto aU
	}
	au = ag
	av = a1
	aw = a2
	ax = d
	ay = z
	az = e
	goto d
aV:
	ei = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ag = ei | af
	goto aW
S:
	if ah != 0 {
		bn = ah
		ar = a5
		as = ai
		goto g
	}
	aj = j + 4
	F = d + 36
	goto T
U:
	b0 = 0
	en = m.G1
	if en == 2 {
		goto aX
	}
	ak = F
	a7 = aj
	a8 = b0
aY:
	ev = m.G1
	ew = m.G1
	if ew == 2 {
		goto aZ
	}
	b1 = b0
a0:
	if base.B2i32(ev == 0)|base.B2i32(b1 == 0) != 0 {
		goto a1
	}
	b2 = ak
a2:
	eF = m.G1
	if eF == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eP = m.G1
	if eP == 1 {
		p = aj
		q = F
		r = ai
		s = d
		t = c
		u = e
		v = 4
		goto a
	}
	b4 = b3
	goto V
aX:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 12
	er = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(a6)))
	et = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	ak = es
	a7 = et
	a8 = eu
	goto aY
a4:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ak
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = a8
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 12
	b3 = 0
	goto m
aZ:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	b1 = eC
	goto a0
a1:
	m.StepsLeft = b - 1
	eD = Fn9397(m, ak, a7, a8)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		goto a4
	}
	b2 = eD
	goto a2
a3:
	b3 = b2
	goto m
W:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if ba != 0 {
		goto a5
	}
	bc = ba
a6:
	eS = 1
	*(*uint8)(unsafe.Add(a, uint32(c+16))) = uint8(eS)
	bd = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bd != 0 {
		bn = bd
		ar = F
		as = bc
		goto g
	}
	be = bd
	bf = bc
	goto X
a5:
	al = ba
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = eR | 2
	bb = *(*int32)(unsafe.Add(a, uint32(al+16)))
	if bb != 0 {
		al = bb
		goto a7
	}
	bc = bb
	goto a6
Y:
	G = 0
	eU = m.G1
	if eU == 2 {
		goto a8
	}
	b5 = G
	b6 = G
	b7 = G
	b8 = G
a9:
	e3 = m.G1
	if e3 == 2 {
		goto ba
	}
	b9 = G
bb:
	fa = m.G1
	if fa != 0 {
		goto bc
	}
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c+16))) = uint8(H)
	P = c + 4
	fb = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = H
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if ca != 0 {
		goto bd
	}
	cg = H
	ch = H
be:
	fh = *(*int32)(unsafe.Add(a, uint32(P)))
	fi = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ci = 1
	ap = fh
	bk = cg
	bl = ch
	bm = fb
	cj = base.B2i32(uint32(ci) < uint32(fi-ci))
bf:
	fj = m.G1
	if cj|fj == 0 {
		goto bg
	}
	fk = m.G1
	ck = 0
	if base.B2i32(fk == ck)|base.B2i32(b9 == ck) != 0 {
		goto bh
	}
b:
	fv = m.G1
	if fv == 1 {
		p = be
		q = F
		r = bf
		s = d
		t = c
		u = e
		v = 5
		goto a
	}
	goto Z
a8:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 16
	eY = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(am)))
	e0 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	b5 = eZ
	b6 = e1
	b7 = e2
	b8 = e0
	goto a9
bi:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = 0
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bm
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 16
	goto b
ba:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	b9 = e9
	goto bb
bc:
	ap = b5
	bk = b6
	bl = b7
	bm = b8
	cj = G
	goto bf
bd:
	A = ca
	an = H
	ao = H
	bg = c
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if fc&2 != 0 {
		goto bk
	}
	ff = *(*int32)(unsafe.Add(a, uint32(A+4)))
	fg = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ff | fg
	bh = an
	bi = ao
	bj = A + 16
bl:
	cf = *(*int32)(unsafe.Add(a, uint32(bj)))
	if cf != 0 {
		A = cf
		an = bh
		ao = bi
		bg = bj
		goto bj
	}
	cg = bh
	ch = bi
	goto be
bk:
	fd = *(*int32)(unsafe.Add(a, uint32(A+16)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if 2 <= uint32(fe-1) {
		goto bm
	}
	cd = an
	ce = ao
bn:
	m.StepsLeft = b - 1
	Fn5800(m, A, 28)
	a = m.M
	b = m.StepsLeft
	bh = cd
	bi = ce
	bj = bg
	goto bl
bm:
	cb = *(*int32)(unsafe.Add(a, uint32(A+4)))
	cc = 0
	cd = an - base.B2i32(cb&20351 != cc)
	ce = ao - base.B2i32(cb&96 != cc)
	goto bn
bg:
	if ap != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5800(m, c, 20)
	a = m.M
	b = m.StepsLeft
	goto b
bh:
	m.StepsLeft = b - 1
	Fn11449(m, bm, ap, bk, bl)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		goto bi
	}
	goto b
aa:
	fx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	at = fx
	goto ab
ac:
	cl = 0
	fz = m.G1
	if fz == 2 {
		goto bo
	}
	Q = at
bp:
	fG = m.G1
	if fG == 2 {
		goto bq
	}
	cm = cl
br:
	fN = m.G1
	if fN == 0 {
		goto bs
	}
	cp = cl
bt:
	fO = m.G1
	if fO == 0 {
		goto bu
	}
bv:
	fP = m.G1
	cq = 0
	if base.B2i32(fP == cq)|base.B2i32(cm == cq) != 0 {
		goto bw
	}
bx:
	fR = m.G1
	if fR == 0 {
		goto by
	}
bz:
	fS = m.G1
	if fS == 0 {
		goto bA
	}
c:
	f3 = m.G1
	if f3 == 1 {
		p = at
		q = ar
		r = as
		s = d
		t = c
		u = e
		v = 6
		goto a
	}
	goto ad
bo:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	Q = fF
	goto bp
bB:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	cr = 4
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + cr
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = Q
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + cr
	goto c
bq:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	cm = fM
	goto br
bs:
	if Q == 0 {
		goto c
	}
	cn = Q + 4
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = co - 1
	cp = co
	goto bt
bu:
	switch cp {
	case 0:
	case 1:
		goto bz
	default:
		goto c
	}
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn5072(m, 25298859, 1026, 25262759, 25342673)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		goto bB
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	m.StepsLeft = b - 1
	Fn5800(m, Q, 48)
	a = m.M
	b = m.StepsLeft
	goto c
ae:
	m.G0 = j + 16
	m.StepsLeft = b
	return 0
af:
	m.StepsLeft = b - 1
	Fn5077(m, f, 25177805)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		p = aA
		q = aB
		r = aC
		s = aD
		t = aE
		u = aF
		v = 7
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11974(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, bo, bp, bq, br, bs, f, bt, bu, bv, bw, bx, by, bz, b, W int32
	var ax, X, Y, ay, Z, bA, bB, bC, bD, bE, bF, bG, g, bH, az, aA int32
	var G, aa, d, bI, aB, bJ, aC, x, y, z, A, H, bK, aD, bL, bM int32
	var aE, aF, ab, ac, ad, bN, ae, aG, bO, aH, bP, aI, I, J, K, L int32
	var af, bQ, aJ, bR, ag, B, C, D, n, bS, bT, N, bU, ah, bV, bW int32
	var bX, E, e, h, ai, bY, bZ, b0, b1, O, aj, b2, aK, ak, b3, b4 int32
	var aL, aM, b5, aN, aO, aP, aQ, aR, b6, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, P, Q, b7, b8, b9, a1, al, R, am, ca, a2, cb, an, cc int32
	var ao, a3, cd, a4, ce, S, T, ap, cf, F, cg, ch, ci, cj, ck, o int32
	var cl, cm, cn, co, cp, cq, U, aq, ar, as, at, a5, cr, cs, ct, cu int32
	var cv, cw, cx, a6, cy, a7, i, a8, cz, cA, au, a9, ba, V, cB, bb int32
	var cC, cD, bc, j, cE, cF, cG, cH, cI, cJ, cK, cL, p, cM, cN, cO int32
	var bd, cP, av, cQ, be, bf, bg, bh, bi, cR, bj, cS, cT, cU, cV, cW int32
	var cX, cY, bk, cZ, c0, c1, c2, c3, c4, c5, bl, c6, c7, q, aw, c8 int32
	var bm, c9, da, db, dc, dd, de, df, dg, bn, dh, di, dj, dk, dl, dm int32
	var dn, r, s, t, u, v, w, do, dp, dq, dr, ds, dt, k, du, dv int32
	var dw int32
	var dx, dy int64
	_ = c9
	l = 0
	bo = m.G1
	if bo == 2 {
		goto g
	}
	b = l0
	W = l1
	ax = l
	X = l
	Y = l
	ay = l
	Z = l
h:
	bA = m.G1
	if bA == 2 {
		goto i
	}
	g = l
j:
	bH = m.G1
	if bH == 0 {
		goto k
	}
	G = W
	aa = ax
	d = ay
l:
	bI = m.G1
	if bI == 0 {
		goto m
	}
	x = G
	y = aa
	z = X
	A = Y
	H = Z
n:
	bK = m.G1
	aD = 0
	if base.B2i32(bK == aD)|base.B2i32(g == aD) != 0 {
		goto o
	}
p:
	bM = m.G1
	if bM == 0 {
		ag = x
		B = y
		C = z
		D = A
		n = H
		goto b
	}
	aE = x
	aF = y
	ab = z
	ac = A
	ad = H
q:
	bN = m.G1
	if bN == 0 {
		goto r
	}
	I = aE
	J = aF
	K = ab
	L = ac
	af = ad
s:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
u:
	ag = I
	B = J
	C = K
	D = L
	n = af
b:
	bS = m.G1
	if bS == 0 {
		goto v
	}
	N = ag
w:
	bU = m.G1
	if bU == 0 {
		goto x
	}
	E = N
	e = B
	h = C
y:
	ai = D
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
B:
	b0 = m.G1
	if b0 == 0 {
		goto C
	}
	aj = ai
D:
	b2 = m.G1
	if b2 == 0 {
		goto E
	}
	ak = E
F:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
H:
	aL = ak
	aM = aj
I:
	b5 = m.G1
	if b5 == 0 {
		goto J
	}
	aO = aL
	aP = e
	aQ = h
	aR = aM
K:
	b6 = m.G1
	if b6 != 0 {
		goto L
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+192)))
	aT = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aU = aS
	aV = aT
	aW = aS - aT
	aX = 0
M:
	aY = aU
	aZ = aV
	a0 = aQ
	P = aW
	Q = aX
N:
	b7 = m.G1
	if b7 == 0 {
		goto O
	}
	S = aY
	T = aZ
	ap = a0
P:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(g == 4) != 0 {
		goto Q
	}
	av = S
R:
	cQ = m.G1
	if cQ == 0 {
		goto S
	}
	be = av
	bf = T
	bg = ap
	bh = Q
	bi = P
T:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(g == 5) != 0 {
		goto U
	}
V:
	dn = m.G1
	if dn == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 28
	bs = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+20))
	by = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = bt
	W = bz
	ax = bu
	X = bv
	Y = bw
	ay = bx
	Z = by
	goto h
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = w
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = v
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 28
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
	g = bG
	goto j
k:
	az = m.G0
	aA = az - 16
	m.G0 = aA
	G = base.B2i32(uint32(W) < 10000)
	aa = az
	d = aA
	goto l
m:
	if G != 0 {
		aE = G
		aF = aa
		ab = X
		ac = Y
		ad = Z
		goto q
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+200)))
	bJ = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aC = *(*int32)(unsafe.Add(a, uint32(b+204)))
	x = aC - aB
	y = b + 4
	z = b + 276
	A = aB - bJ
	H = aC
	goto n
o:
	m.StepsLeft = c - 1
	Fn11631(m, y, z, A, x, 193)
	a = m.M
	c = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		r = x
		s = y
		t = z
		u = A
		v = H
		w = 0
		goto a
	}
	goto p
r:
	ae = b + 490
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if aG != 0 {
		ag = ae
		B = aG
		C = ab
		D = ac
		n = ad
		goto b
	}
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bO)
	aH = *(*int32)(unsafe.Add(a, uint32(b+200)))
	bP = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aI = *(*int32)(unsafe.Add(a, uint32(b+204)))
	I = aI - aH
	J = b + 4
	K = b + 276
	L = aH - bP
	af = aI
	goto s
t:
	m.StepsLeft = c - 1
	Fn11631(m, J, K, L, I, 265)
	a = m.M
	c = m.StepsLeft
	aJ = 1
	bR = m.G1
	if bR == aJ {
		r = I
		s = J
		t = K
		u = L
		v = af
		w = aJ
		goto a
	}
	goto u
v:
	bT = *(*int32)(unsafe.Add(a, uint32(b+196)))
	N = base.B2i32(bT != 68)
	goto w
x:
	if N != 0 {
		aO = N
		aP = B
		aQ = C
		aR = D
		goto K
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+112)))
	bV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bV != 3 {
		be = ah
		bf = B
		bg = C
		bh = D
		bi = n
		goto T
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b+204)))
	bX = *(*int32)(unsafe.Add(a, uint32(b+200)))
	*(*int32)(unsafe.Add(a, uint32(ah+12))) = 39
	E = b + 196
	e = bX
	h = bW
	goto y
A:
	m.StepsLeft = c - 1
	Fn11936(m, b)
	a = m.M
	c = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		r = E
		s = e
		t = h
		u = ai
		v = n
		w = 2
		goto a
	}
	goto B
C:
	b1 = *(*int32)(unsafe.Add(a, uint32(E)))
	O = b1 - 1
	switch O {
	case 0:
		aL = E
		aM = O
		goto I
	default:
		ai = O
		goto z
	case 4:
		aj = O
		goto D
	}
E:
	aK = b + 44
	*(*int32)(unsafe.Add(a, uint32(aK))) = 2
	ak = aK
	goto F
G:
	m.StepsLeft = c - 1
	Fn11936(m, b)
	a = m.M
	c = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		r = ak
		s = e
		t = h
		u = aj
		v = n
		w = 3
		goto a
	}
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = h
	*(*int32)(unsafe.Add(a, uint32(b+188))) = e
	*(*int32)(unsafe.Add(a, uint32(b+184))) = 68
	aN = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aY = aN
	aZ = e
	a0 = h
	P = e - aN
	Q = h - e
	goto N
L:
	aU = aO
	aV = aP
	aW = n
	aX = aR
	goto M
O:
	b8 = *(*int32)(unsafe.Add(a, uint32(b+316)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b+320)))
	a1 = b8 + b9<<3
	al = *(*int32)(unsafe.Add(a, uint32(a1)))
	if al == 0 {
		ao = al
		goto c
	}
	R = a1 + 5
	am = al
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if ca != 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b+196)))
	if 31 < uint32(a2) {
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[98])))
	if int32(uint32(cb)>>(uint(a2)%32))&1 != 0 {
		goto Y
	}
d:
	an = *(*int32)(unsafe.Add(a, uint32(R-13)))
	if an != 0 {
		R = R - 8
		am = an
		goto X
	}
	ao = an
c:
	a3 = b + 28
	cd = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = cd + 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	ce = *(*int32)(unsafe.Add(a, uint32(b)))
	dx = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = dx
	S = a4
	T = ce
	ap = ao
	goto P
Y:
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(b+483))) = uint8(cc)
	ao = am
	goto c
Q:
	F = 0
	cg = m.G1
	if cg == 2 {
		goto Z
	}
	U = T
	aq = S
	ar = F
	as = d
	at = F
	a5 = F
aa:
	cr = m.G1
	if cr == 2 {
		goto ab
	}
	a6 = F
ac:
	cy = m.G1
	if cy == 0 {
		goto ad
	}
	i = a5
	a8 = F
ae:
	cz = m.G1
	if cz == 0 {
		goto af
	}
ag:
	cB = m.G1
	bb = 0
	if base.B2i32(cB == bb)|base.B2i32(a6 == bb) != 0 {
		goto ah
	}
	bc = i
ai:
	j = bc
aj:
	cE = m.G1
	if cE == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cP = m.G1
	if cP == 1 {
		r = S
		s = T
		t = ap
		u = Q
		v = P
		w = 4
		goto a
	}
	av = bd
	goto R
Z:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 24
	ck = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(o)))
	cm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+12))
	co = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	U = cl
	aq = cq
	ar = cm
	as = cn
	at = co
	a5 = cp
	goto aa
al:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = i
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 24
	bd = 0
	goto e
ab:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	a6 = cx
	goto ac
ad:
	a7 = *(*int32)(unsafe.Add(a, uint32(U)))
	i = a7
	a8 = base.B2i32(a7 == 0)
	goto ae
af:
	if a8 != 0 {
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(i+4)))
	au = *(*int32)(unsafe.Add(a, uint32(i+8)))
	a9 = cA - au
	ba = i + au
	V = (-12 - ba) & 3
	if uint32(a9) < uint32(V) {
		goto f
	}
	if !(uint32(a9-V) < 20) {
		*(*int32)(unsafe.Add(a, uint32(i+8))) = V + au + 20
		j = V + (ba + 12)
		goto aj
	}
f:
	goto ag
ah:
	m.StepsLeft = c - 1
	cC = Fn11565(m, U, 20, 4)
	a = m.M
	c = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto al
	}
	bc = cC
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aq
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(ar)
	cF = 51
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(cF)
	dy = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dy
	bd = j
	goto e
S:
	m.G0 = d + 16
	m.StepsLeft = c
	return av
U:
	bj = 0
	cS = m.G1
	if cS == 2 {
		goto am
	}
	bk = bj
an:
	cZ = m.G1
	if cZ == 2 {
		goto ao
	}
	bl = bj
ap:
	c6 = m.G1
	if c6 == 0 {
		goto aq
	}
	aw = bk
ar:
	c8 = m.G1
	bm = 0
	if base.B2i32(c8 == bm)|base.B2i32(bl == bm) != 0 {
		goto as
	}
at:
	db = m.G1
	if db == 0 {
		goto au
	}
av:
	dm = m.G1
	if dm == 1 {
		r = be
		s = bf
		t = bg
		u = bh
		v = bi
		w = 5
		goto a
	}
	goto V
am:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	bk = cY
	goto an
aw:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	bn = 4
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + bn
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = aw
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + bn
	goto av
ao:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bl = c5
	goto ap
aq:
	c7 = m.G0
	q = c7 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 13262
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 25167813
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 25298746
	*(*int32)(unsafe.Add(a, uint32(q))) = 25327233
	aw = q
	goto ar
as:
	m.StepsLeft = c - 1
	c9 = Fn12631(m, 28475104, 25402088, aw)
	a = m.M
	c = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto aw
	}
	goto at
au:
	m.StepsLeft = c - 1
	Fn12484(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, bm, bn, bo, bp, bq, d, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, bB, bC, bD, g, j, k, o, v, aC, aD, O, P, aE, Q, R int32
	var S, bE, bF, bG, bH, bI, bJ, bK, x, bL, bM, aF, bN, y, b, z int32
	var bO, aG, bP, bQ, bR, aH, T, U, V, q, bS, aI, bT, bU, A, w int32
	var W, r, s, bV, bW, bX, h, aJ, bY, bZ, B, b0, b1, b2, C, aK int32
	var aL, b3, b4, b5, t, aM, X, aN, b6, aO, Y, D, b7, aP, b8, b9 int32
	var aQ, aR, ca, aS, aT, Z, aU, aV, aa, E, F, G, H, I, ab, ac int32
	var J, ad, ae, K, cb, af, cc, cd, ce, cf, cg, l, ch, ci, cj, ck int32
	var cl, cm, cn, co, L, ag, ah, ai, aj, ak, al, aW, cp, cq, cr, cs int32
	var ct, cu, cv, aX, cw, aY, p, aZ, cx, cy, am, a0, a1, N, cz, a2 int32
	var cA, cB, a3, i, cC, cD, cE, cF, cG, cH, cI, cJ, n, cK, cL, cM int32
	var a4, a5, cN, an, cO, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var cP, bh, cQ, cR, cS, cT, cU, cV, cW, bi, cX, cY, cZ, c0, c1, c2 int32
	var c3, bj, c4, c5, u, ao, c6, bk, c7, c8, c9, da, db, dc, dd, de int32
	var bl, df, dg, dh, di, dj, dk, dl, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, dm, dn, do, dp, dq, dr, e, ds, dt, du int32
	var dv, dw, dx, dy, dz, dA, dB, dC int64
	_ = c7
	f = 0
	bm = m.G1
	if bm == 2 {
		goto h
	}
	g = l0
	j = l1
	k = l2
	o = l3
	v = l4
	aC = f
	aD = f
	O = f
	P = f
	aE = f
	Q = f
	R = f
	S = f
i:
	bE = m.G1
	if bE == 2 {
		goto j
	}
	x = f
k:
	bL = m.G1
	if bL == 0 {
		goto l
	}
	y = aC
	b = aD
	z = aE
m:
	bO = m.G1
	aG = 0
	if base.B2i32(bO == aG)|base.B2i32(x == aG) != 0 {
		goto n
	}
o:
	bQ = m.G1
	if bQ == 0 {
		goto p
	}
	T = z
	U = Q
	V = R
	q = S
q:
	bS = m.G1
	if bS == 0 {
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
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(x == 1) != 0 {
		goto t
	}
	an = ac
u:
	cO = m.G1
	if cO == 0 {
		goto v
	}
	a6 = E
	a7 = F
	a8 = G
	a9 = H
	ba = I
	bb = ab
	bc = an
	bd = J
	be = ad
	bf = ae
	bg = K
w:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(x == 2) != 0 {
		goto x
	}
y:
	dl = m.G1
	if dl == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 52
	bq = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+28))
	by = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = br
	j = bD
	k = bs
	o = bt
	v = bu
	aC = bv
	aD = bw
	O = bx
	P = by
	aE = bz
	Q = bA
	R = bB
	S = bC
	goto i
c:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = aB
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aA
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 52
	m.StepsLeft = c
	return 0
j:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	x = bK
	goto k
l:
	bM = m.G0
	aF = bM + -64
	m.G0 = aF
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	y = bN
	b = aF
	z = g + 156
	goto m
n:
	m.StepsLeft = c - 1
	Fn11674(m, z, y, k)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		ap = g
		aq = j
		ar = k
		as = o
		at = v
		au = y
		av = O
		aw = P
		ax = z
		ay = Q
		az = R
		aA = S
		aB = 0
		goto c
	}
	goto o
p:
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	T = base.B2i32(aH == 0)
	U = 4
	V = aH
	q = bR
	goto q
r:
	if T == 0 {
		goto A
	}
	X = U
B:
	aN = g + 28
	b6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	Y = *(*int32)(unsafe.Add(a, uint32(g+172)))
	D = *(*int32)(unsafe.Add(a, uint32(j+4)))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if q == 68 {
		goto C
	}
	aR = 8
	ca = *(*int32)(unsafe.Add(a, uint32(j+aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(o+aR)))
	aT = aS
	Z = ca - D
	aU = aS - D
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	aV = D - Y
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV
	aa = *(*int32)(unsafe.Add(a, uint32(o+4)))
	dv = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aT - aa
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa - Y
	dx = *(*int64)(unsafe.Add(a, uint32(k)))
	dy = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dx
	E = X
	F = b + 32
	G = b + 24
	H = b + 16
	I = b + 8
	ab = Y
	ac = aa
	J = b7
	ad = Z
	ae = X
	K = aO
	goto s
A:
	aI = 4
	bT = *(*int32)(unsafe.Add(a, uint32(k+aI)))
	bU = base.B2i32(q == 68)
	A = bT
	w = aI
	W = V
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	r = *(*int32)(unsafe.Add(a, uint32(A)))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	bV = base.B2i32(s == 142)
	if s == 142 {
		h = w
		goto d
	}
	if s != 86 {
		goto F
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	if bX&16 != 0 {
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
	if bV == 0 {
		a6 = g
		a7 = j
		a8 = k
		a9 = o
		ba = v
		bb = s
		bc = A
		bd = r
		be = bU
		bf = h
		bg = W
		goto w
	}
	aJ = r + 2
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	bZ = bY | 18
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(bZ)
	t = h
b:
	aM = W - 1
	if aM != 0 {
		A = A + 4
		w = t
		W = aM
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
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	if bW&4 == 0 {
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
	b0 = *(*int32)(unsafe.Add(a, uint32(B+16)))
	if b0 != 1 {
		goto a
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(B+2))))
	if b1&8 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(B+20)))
	C = *(*int32)(unsafe.Add(a, uint32(b2)))
	if C == 0 {
		goto a
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if aK != 86 {
		goto H
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(C+2))))
	if b5&32 != 0 {
		t = h
		goto b
	}
	goto a
H:
	if aK != 142 {
		goto a
	}
	aL = C + 2
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	b4 = b3 | 18
	*(*uint16)(unsafe.Add(a, uint32(aL))) = uint16(b4)
	t = h
	goto b
C:
	aP = 8
	b8 = *(*int32)(unsafe.Add(a, uint32(o+aP)))
	b9 = *(*int32)(unsafe.Add(a, uint32(j+aP)))
	aQ = b9 - D
	aT = b8
	Z = aQ
	aU = aQ
	goto D
t:
	af = 0
	cc = m.G1
	if cc == 2 {
		goto I
	}
	L = J
	ag = K
	ah = E
	ai = F
	aj = G
	ak = H
	al = I
	aW = af
J:
	cp = m.G1
	if cp == 2 {
		goto K
	}
	aX = af
L:
	cw = m.G1
	if cw == 0 {
		goto M
	}
	p = aW
	aZ = af
N:
	cx = m.G1
	if cx == 0 {
		goto O
	}
P:
	cz = m.G1
	a2 = 0
	if base.B2i32(cz == a2)|base.B2i32(aX == a2) != 0 {
		goto Q
	}
	a3 = p
R:
	i = a3
S:
	cC = m.G1
	if cC == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a5 = 1
	cN = m.G1
	if cN == a5 {
		ap = E
		aq = F
		ar = G
		as = H
		at = I
		au = ab
		av = ac
		aw = J
		ax = ad
		ay = ae
		az = K
		aA = q
		aB = a5
		goto c
	}
	an = a4
	goto u
I:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 32
	cg = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(l)))
	ci = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(l)+28))
	co = *(*int32)(unsafe.Add(a, uint32(l)+4))
	L = ch
	ag = co
	ah = ci
	ai = cj
	aj = ck
	ak = cl
	al = cm
	aW = cn
	goto J
U:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = p
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 32
	a4 = 0
	goto f
K:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aX = cv
	goto L
M:
	aY = *(*int32)(unsafe.Add(a, uint32(L)))
	p = aY
	aZ = base.B2i32(aY == 0)
	goto N
O:
	if aZ != 0 {
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p+4)))
	am = *(*int32)(unsafe.Add(a, uint32(p+8)))
	a0 = cy - am
	a1 = p + am
	N = (-12 - a1) & 3
	if uint32(a0) < uint32(N) {
		goto g
	}
	if !(uint32(a0-N) < 40) {
		*(*int32)(unsafe.Add(a, uint32(p+8))) = N + am + 40
		i = N + (a1 + 12)
		goto S
	}
g:
	goto P
Q:
	m.StepsLeft = c - 1
	cA = Fn11565(m, L, 40, 4)
	a = m.M
	c = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto U
	}
	a3 = cA
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ag
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(ah)
	cD = 88
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cD)
	dz = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dC
	a4 = i
	goto f
v:
	m.G0 = b - -64
	m.StepsLeft = c
	return an
x:
	bh = 0
	cQ = m.G1
	if cQ == 2 {
		goto V
	}
	bi = bh
W:
	cX = m.G1
	if cX == 2 {
		goto X
	}
	bj = bh
Y:
	c4 = m.G1
	if c4 == 0 {
		goto Z
	}
	ao = bi
aa:
	c6 = m.G1
	bk = 0
	if base.B2i32(c6 == bk)|base.B2i32(bj == bk) != 0 {
		goto ab
	}
ac:
	c9 = m.G1
	if c9 == 0 {
		goto ad
	}
ae:
	dk = m.G1
	if dk == 1 {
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
		az = bg
		aA = q
		aB = 2
		goto c
	}
	goto y
V:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	bi = cW
	goto W
af:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	bl = 4
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + bl
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = ao
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + bl
	goto ae
X:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	bj = c3
	goto Y
Z:
	c5 = m.G0
	u = c5 - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 5033
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 25196991
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 25298746
	*(*int32)(unsafe.Add(a, uint32(u))) = 25373108
	ao = u
	goto aa
ab:
	m.StepsLeft = c - 1
	c7 = Fn12631(m, 28475104, 25402088, ao)
	a = m.M
	c = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto af
	}
	goto ac
ad:
	m.StepsLeft = c - 1
	Fn12484(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12182(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, cg, ch, ci, cj, ck, c, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, o, A, aH, be, aI, aJ, aK, aL, aM, bf int32
	var aN, aO, aP, bg, aQ, cA, cB, cC, cD, cE, cF, cG, r, cH, cI, bh int32
	var bi, cJ, ab, B, aR, cK, bj, i, bk, f, bl, j, bm, bn, s, S int32
	var t, u, g, l, k, cL, cM, aS, T, cN, cO, v, cP, cQ, cR, bo int32
	var cS, bp, bq, br, w, ac, U, cT, ad, cU, bs, bt, cV, cW, cX, V int32
	var n, ae, af, p, ag, cY, bu, bv, cZ, c0, c1, c2, c3, aT, c4, c5 int32
	var c6, ah, W, ai, c7, c8, c9, da, db, dc, dd, bw, de, df, bx, dg int32
	var by, dh, di, dj, dk, dl, dm, dn, do, dp, aU, dq, dr, ds, dt, du int32
	var bz, bA, aj, bB, dv, bC, dw, h, ak, q, aV, dx, X, bD, bE, dy int32
	var aW, aX, bF, bG, bH, al, bI, bJ, Y, Z, aa, dz, bK, bL, am, dA int32
	var bM, dB, dC, bN, dD, x, y, z, dE, dF, dG, aY, aZ, a0, a1, a2 int32
	var a3, a4, dH, bO, dI, dJ, dK, dL, dM, dN, dO, bP, dP, dQ, dR, dS int32
	var dT, dU, dV, bQ, dW, dX, C, a5, dY, bR, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, bS, d7, d8, d9, ea, eb, ec, ed, an, a6, a7, a8, a9, ba int32
	var bb, ee, ef, bc, ao, ap, aq, ar, as, at, eg, bT, au, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, eh, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, ei, cb, ej, ek, el int32
	var em, en, eo, ep, cc, eq, er, es, et, eu, ev, ew, cd, ex, ey, D int32
	var bd, ez, ce, eA, eB, eC, eD, eE, eF, eG, eH, cf, eI, eJ, eK, eL int32
	var eM, eN, eO, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var eP, eQ, eR, eS, eT, eU, d, eV, eW, eX int32
	_, _ = dZ, eA
	e = 0
	cg = m.G1
	if cg == 2 {
		goto f
	}
	o = l0
	A = l1
	aH = e
	be = e
	aI = e
	aJ = e
	aK = e
	aL = e
	aM = e
	bf = e
	aN = e
	aO = e
	aP = e
	bg = e
	aQ = e
g:
	cA = m.G1
	if cA == 2 {
		goto h
	}
	r = e
i:
	cH = m.G1
	if cH == 0 {
		goto j
	}
	ab = be
	B = bf
	aR = bg
k:
	cK = m.G1
	if cK == 0 {
		goto l
	}
	i = aH
	bk = aM
	f = aO
	bl = aP
	j = aQ
m:
	bm = A
	bn = ab
	s = aI
	S = aJ
	t = aK
	u = aL
	g = bk
	l = aN
	k = bl
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = m.G1
	if cL == 0 {
		goto o
	}
	w = bm
	ac = bn
	U = S
p:
	cT = m.G1
	if cT == 0 {
		goto q
	}
	ad = ac
r:
	cU = m.G1
	if cU == 0 {
		goto s
	}
	V = w
	n = ad
	ae = s
	af = U
	p = t
	ag = u
t:
	cY = m.G1
	bu = 0
	if base.B2i32(cY == bu)|base.B2i32(r == bu) != 0 {
		goto u
	}
v:
	du = m.G1
	if du == 0 {
		goto w
	}
	h = V
	ak = ae
	q = af
	aV = ag
x:
	dx = m.G1
	if dx == 0 {
		goto y
	}
	Y = ak
	Z = aV
	aa = l
z:
	dz = m.G1
	if dz == 0 {
		goto A
	}
	am = Y
B:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(r == 1) != 0 {
		goto C
	}
D:
	dC = m.G1
	if dC == 0 {
		bc = h
		ao = n
		ap = am
		aq = q
		ar = p
		as = Z
		at = aa
		goto d
	}
	bN = am
E:
	dD = m.G1
	if dD == 0 {
		goto F
	}
G:
	x = bN
	y = Z
	z = aa
b:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(r == 2) != 0 {
		goto H
	}
I:
	dG = m.G1
	if dG == 0 {
		bc = h
		ao = n
		ap = x
		aq = q
		ar = p
		as = y
		at = z
		goto d
	}
	aY = h
	aZ = n
	a0 = x
	a1 = q
	a2 = p
	a3 = y
	a4 = z
J:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(r == 3) != 0 {
		goto K
	}
L:
	ed = m.G1
	if ed == 0 {
		goto M
	}
	an = aY
	a6 = aZ
	a7 = a0
	a8 = a1
	a9 = a2
	ba = a3
	bb = a4
N:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(r == 4) != 0 {
		goto O
	}
P:
	bc = an
	ao = a6
	ap = a7
	aq = a8
	ar = a9
	as = ba
	at = bb
d:
	eg = m.G1
	if eg == 0 {
		goto Q
	}
	bW = bc
	bX = g
	bY = k
R:
	bZ = bW
	b0 = i
	b1 = ao
	b2 = ap
	b3 = aq
	b4 = ar
	b5 = as
	b6 = bX
	b7 = at
	b8 = f
	b9 = bY
	ca = j
S:
	eh = m.G1
	if eh == 0 {
		goto T
	}
	av = bZ
	aw = b0
	ax = b1
	ay = b2
	az = b3
	aA = b4
	aB = b5
	aC = b6
	aD = b7
	aE = b8
	aF = b9
	aG = ca
c:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(r == 5) != 0 {
		goto U
	}
V:
	eO = m.G1
	if eO == 0 {
		goto W
	}
	m.StepsLeft = b
	return
f:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 60
	ck = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	co = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	o = cl
	A = cm
	aH = cz
	be = cn
	aI = co
	aJ = cp
	aK = cq
	aL = cs
	aM = cr
	bf = ct
	aN = cu
	aO = cv
	aP = cw
	bg = cx
	aQ = cy
	goto g
a:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = R
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = F
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 60
	m.StepsLeft = b
	return
h:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	r = cG
	goto i
j:
	cI = m.G0
	bh = cI - 16
	m.G0 = bh
	bi = A + 24
	cJ = *(*int32)(unsafe.Add(a, uint32(bi)))
	ab = base.B2i32(cJ == 0)
	B = bh
	aR = bi
	goto k
l:
	if ab != 0 {
		bZ = A
		b0 = aH
		b1 = ab
		b2 = aI
		b3 = aJ
		b4 = aK
		b5 = aL
		b6 = aM
		b7 = aN
		b8 = aO
		b9 = aP
		ca = aQ
		goto S
	}
	bj = 0
	i = A + 2
	bk = bj
	f = o + 4
	bl = bj
	j = A + 28
	goto m
o:
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	aS = *(*int32)(unsafe.Add(a, uint32(g+cM)))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	if T == 48 {
		goto X
	}
	bp = aS
	bq = T
Y:
	br = bq & 65535
	w = bp
	ac = br
	U = base.B2i32(br == 86)
	goto p
X:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if cN&64 == 0 {
		goto Z
	}
aa:
	v = *(*int32)(unsafe.Add(a, uint32(aS+24)))
	if v == 0 {
		av = v
		aw = i
		ax = T
		ay = s
		az = S
		aA = t
		aB = u
		aC = g
		aD = l
		aE = f
		aF = k
		aG = j
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(v+16)))
	if cP != 1 {
		av = v
		aw = i
		ax = T
		ay = s
		az = S
		aA = t
		aB = u
		aC = g
		aD = l
		aE = f
		aF = k
		aG = j
		goto c
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(v+2))))
	if cQ&8 != 0 {
		av = v
		aw = i
		ax = T
		ay = s
		az = S
		aA = t
		aB = u
		aC = g
		aD = l
		aE = f
		aF = k
		aG = j
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(v+20)))
	bo = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(bo))))
	bp = bo
	bq = cS
	goto Y
Z:
	cO = 1
	*(*uint8)(unsafe.Add(a, uint32(o+28))) = uint8(cO)
	goto aa
q:
	if U != 0 {
		an = w
		a6 = ac
		a7 = s
		a8 = U
		a9 = t
		ba = u
		bb = l
		goto N
	}
	ad = base.B2i32(ac != 142)
	goto r
s:
	if ad != 0 {
		aY = w
		aZ = ad
		a0 = s
		a1 = U
		a2 = t
		a3 = u
		a4 = l
		goto J
	}
	bs = *(*int32)(unsafe.Add(a, uint32(w+40)))
	bt = *(*int32)(unsafe.Add(a, uint32(w+44)))
	cV = *(*int32)(unsafe.Add(a, uint32(o)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV+336)))
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(w+2))))
	V = cX
	n = bs
	ae = B + 8
	af = cW
	p = bt
	ag = bs + bt
	goto t
u:
	bv = 0
	cZ = m.G1
	if cZ == 2 {
		goto ab
	}
	ah = ae
	W = n
	ai = ag
ac:
	c7 = m.G1
	if c7 == 2 {
		goto ad
	}
	bw = bv
ae:
	de = m.G1
	df = m.G1
	if df != 0 {
		goto af
	}
	bx = base.B2i32(uint32(W) <= uint32(ai))
ag:
	if base.B2i32(de == 0)&bx == 0 {
		goto ah
	}
ai:
	dj = m.G1
	if dj == 0 {
		goto aj
	}
e:
	dt = m.G1
	if dt == 1 {
		E = V
		F = i
		G = n
		H = ae
		I = af
		J = p
		K = ag
		L = g
		N = l
		O = f
		P = k
		Q = j
		R = 0
		goto a
	}
	goto v
ab:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 12
	c3 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(aT)))
	c5 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	ah = c4
	W = c5
	ai = c6
	goto ac
ak:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = ah
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = ai
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 12
	goto e
ad:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	bw = dd
	goto ae
af:
	bx = bv
	goto ag
ah:
	dg = m.G1
	by = 0
	if base.B2i32(dg == by)|base.B2i32(bw == by) != 0 {
		goto al
	}
am:
	di = m.G1
	if di == 0 {
		goto an
	}
	goto ai
al:
	m.StepsLeft = b - 1
	Fn12541(m, 25283088, 25298475, 10, 25183036)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto ak
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(ah))) = W
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ai - W
	goto e
w:
	bz = V & 8
	if bz != 0 {
		goto ao
	}
	bA = af
ap:
	if V&4 != 0 {
		goto aq
	}
	aj = bA
ar:
	bB = o + 16
	dv = *(*int32)(unsafe.Add(a, uint32(bB)))
	if dv == 0 {
		goto as
	}
at:
	bC = o + 20
	dw = *(*int32)(unsafe.Add(a, uint32(bC)))
	h = aj
	ak = base.B2i32(dw == aj)
	q = bC
	aV = bz
	goto x
ao:
	bA = 27879608
	goto ap
aq:
	aj = 27879584
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(bB))) = aj
	goto at
y:
	if ak != 0 {
		x = ak
		y = aV
		z = l
		goto b
	}
	X = o + 24
	bD = *(*int32)(unsafe.Add(a, uint32(X)))
	if bD != 0 {
		x = bD
		y = X
		z = l
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if bE == 0 {
		goto au
	}
	dy = *(*int32)(unsafe.Add(a, uint32(B+8)))
	aW = dy
	aX = bE - 1
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = int32(*(*int8)(unsafe.Add(a, uint32(aW))))
	bG = 0
	if bF < bG {
		goto aw
	}
	bH = 1
	if aX != 0 {
		aW = aW + bH
		aX = aX - bH
		goto av
	}
aw:
	al = base.B2i32(bG <= bF)
ax:
	bI = base.B2i32(h == 0)
	if h == 0 {
		x = al
		y = X
		z = bI
		goto b
	}
	if al != 0 {
		x = al
		y = X
		z = bI
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	Y = bJ
	Z = X
	aa = base.B2i32(bJ == 0)
	goto z
au:
	al = 1
	goto ax
A:
	if aa == 0 {
		goto ay
	}
	bL = Y
az:
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	am = bL
	goto B
ay:
	bK = base.B2i32(h != Y)
	if h != Y {
		bN = bK
		goto E
	}
	bL = bK
	goto az
C:
	m.StepsLeft = b - 1
	Fn11577(m, f, n, p)
	a = m.M
	b = m.StepsLeft
	bM = 1
	dB = m.G1
	if dB == bM {
		E = h
		F = i
		G = n
		H = am
		I = q
		J = p
		K = Z
		L = g
		N = aa
		O = f
		P = k
		Q = j
		R = bM
		goto a
	}
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(Z))) = h
	goto G
H:
	m.StepsLeft = b - 1
	Fn11577(m, f, n, p)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		E = h
		F = i
		G = n
		H = x
		I = q
		J = p
		K = y
		L = g
		N = z
		O = f
		P = k
		Q = j
		R = 2
		goto a
	}
	goto I
K:
	bO = 0
	dI = m.G1
	if dI == 2 {
		goto aA
	}
	bP = bO
aB:
	dP = m.G1
	if dP == 2 {
		goto aC
	}
	bQ = bO
aD:
	dW = m.G1
	if dW == 0 {
		goto aE
	}
	a5 = bP
aF:
	dY = m.G1
	bR = 0
	if base.B2i32(dY == bR)|base.B2i32(bQ == bR) != 0 {
		goto aG
	}
aH:
	d1 = m.G1
	if d1 == 0 {
		goto aI
	}
aJ:
	ec = m.G1
	if ec == 1 {
		E = aY
		F = i
		G = aZ
		H = a0
		I = a1
		J = a2
		K = a3
		L = g
		N = a4
		O = f
		P = k
		Q = j
		R = 3
		goto a
	}
	goto L
aA:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bP = dO
	goto aB
aK:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = 0
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bS = 4
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + bS
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = a5
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + bS
	goto aJ
aC:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bQ = dV
	goto aD
aE:
	dX = m.G0
	C = dX - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 3659
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 25189110
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 25298697
	*(*int32)(unsafe.Add(a, uint32(C))) = 25372746
	a5 = C
	goto aF
aG:
	m.StepsLeft = b - 1
	dZ = Fn12631(m, 28475104, 25402088, a5)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		goto aK
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn12182(m, o, an)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		E = an
		F = i
		G = a6
		H = a7
		I = a8
		J = a9
		K = ba
		L = g
		N = bb
		O = f
		P = k
		Q = j
		R = 4
		goto a
	}
	goto P
Q:
	bT = g + 4
	au = k + 1
	bU = *(*int32)(unsafe.Add(a, uint32(aR)))
	bV = base.B2i32(uint32(au) < uint32(bU))
	if uint32(au) < uint32(bU) {
		bm = bV
		bn = ao
		s = ap
		S = aq
		t = ar
		u = as
		g = bT
		l = at
		k = au
		goto n
	}
	bW = bV
	bX = bT
	bY = au
	goto R
T:
	m.G0 = B + 16
	m.StepsLeft = b
	return
U:
	cb = 0
	ej = m.G1
	if ej == 2 {
		goto aL
	}
	cc = cb
aM:
	eq = m.G1
	if eq == 2 {
		goto aN
	}
	cd = cb
aO:
	ex = m.G1
	if ex == 0 {
		goto aP
	}
	bd = cc
aQ:
	ez = m.G1
	ce = 0
	if base.B2i32(ez == ce)|base.B2i32(cd == ce) != 0 {
		goto aR
	}
aS:
	eC = m.G1
	if eC == 0 {
		goto aT
	}
aU:
	eN = m.G1
	if eN == 1 {
		E = av
		F = aw
		G = ax
		H = ay
		I = az
		J = aA
		K = aB
		L = aC
		N = aD
		O = aE
		P = aF
		Q = aG
		R = 5
		goto a
	}
	goto V
aL:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	cc = ep
	goto aM
aV:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = 0
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	cf = 4
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + cf
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = bd
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + cf
	goto aU
aN:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	cd = ew
	goto aO
aP:
	ey = m.G0
	D = ey - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 3645
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 25189110
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 25298697
	*(*int32)(unsafe.Add(a, uint32(D))) = 25351827
	bd = D
	goto aQ
aR:
	m.StepsLeft = b - 1
	eA = Fn12631(m, 28475104, 25402088, bd)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		goto aV
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
