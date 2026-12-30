package p73

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p63"
	"math"
	"unsafe"
)

func Fn234(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, er, es, et, eu, ev, N, ew, ex, ey, ez, eA, eB, eC, eD, c int32
	var bW, bX, bY, a3, a4, a5, a6, eE, eF, eG, eH, eI, eJ, eK, h, eL int32
	var bZ, b0, a7, at, a8, eM, b1, z, a9, S, ba, bb, X, bc, eN, au int32
	var T, b2, b3, bd, b4, be, af, b5, ag, d, ah, g, eO, b6, av, Y int32
	var eP, b7, bf, eQ, b8, O, U, aw, ax, eR, b9, eS, ca, eT, eU, eV int32
	var cb, ay, eW, cc, cd, ce, cf, cg, ch, eX, ci, cj, ck, cl, cm, cn int32
	var A, co, B, f, e, eY, s, eZ, bg, e0, cp, C, az, aA, e1, cq int32
	var e2, cr, e3, e4, e5, cs, bh, e6, ct, e7, e8, cu, cv, cw, cx, e9 int32
	var bi, fa, cy, D, aB, aC, fb, cz, fc, cA, fd, fe, ff, cB, bj, fg int32
	var cC, fh, fi, cD, cE, cF, cG, fj, bk, fk, cH, E, aD, aE, fl, cI int32
	var fm, fn, fo, fp, cJ, bl, fq, cK, fr, fs, cL, cM, cN, cO, ft, bm int32
	var fu, cP, F, aF, aG, fv, cQ, fw, fx, fy, fz, cR, bn, fA, cS, fB int32
	var fC, cT, cU, cV, cW, fD, bo, fE, cX, G, aH, aI, fF, cY, fG, fH int32
	var fI, fJ, cZ, bp, fK, c0, fL, fM, c1, c2, c3, c4, fN, bq, fO, c5 int32
	var H, aJ, aK, fP, c6, fQ, fR, fS, fT, c7, br, fU, c8, fV, fW, c9 int32
	var da, db, dc, fX, bs, fY, dd, I, aL, aM, fZ, de, f0, f1, f2, f3 int32
	var df, bt, f4, dg, f5, f6, dh, bu, di, bv, f7, dj, dk, dl, dm, dn int32
	var f8, f9, bw, ga, do, gb, J, aN, ai, aj, aO, gc, dp, gd, ge, gf int32
	var gg, dq, bx, gh, dr, by, gi, ds, i, dt, Z, du, aa, ab, gj, dv int32
	var ac, aP, gk, dw, gl, ak, gm, gn, bz, dx, aQ, ad, bA, gp, dy, bB int32
	var gq, dz, P, V, aR, aS, gr, dA, gs, gt, gu, gv, dB, aT, gw, dC int32
	var dD, dE, dF, dG, dH, gx, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, aU int32
	var aV, gy, bC, gz, dR, K, aW, aX, gA, dS, gB, gC, gD, gE, dT, bD int32
	var gF, gG, dU, gH, dV, gI, dW, al, am, an, ao, ap, gJ, dX, dY, dZ int32
	var d0, bE, bF, bG, gK, bH, gL, d1, Q, aY, aZ, gM, d2, gN, gO, gP int32
	var gQ, d3, bI, gR, d4, gS, gT, d5, d6, d7, t, u, v, w, x, y int32
	var gU, d8, d9, bJ, gV, ea, eb, ec, ed, aq, ee, ar, bK, bL, bM, bN int32
	var gW, ef, eg, as, bO, bP, a0, bQ, bR, bS, gX, eh, bT, a1, gY, gZ int32
	var ei, bU, g0, ej, W, ae, a2, ek, el, g1, g2, g3, g4, em, en, g5 int32
	var g6, g7, g8, j, k, l, n, o, p, q, r, g9, ha, hb, hc, hd int32
	var he, R, hf, hg, hh int32
	var eo, hi, hj, hk, ep, eq, bV int64
	L = 0
	er = m.G1
	if er == 2 {
		goto h
	}
	c = l0
	bW = L
	bX = L
	bY = L
	a3 = L
	a4 = L
	a5 = L
	a6 = L
i:
	eE = m.G1
	if eE == 2 {
		goto j
	}
	h = L
k:
	eL = m.G1
	if eL == 0 {
		goto l
	}
	a7 = bW
	at = bX
	a8 = bY
m:
	eM = m.G1
	if at != 0 {
		goto n
	}
	b1 = 1
o:
	if b1 == 0 {
		as = a7
		bO = at
		bP = a8
		a0 = a3
		bQ = a4
		bR = a5
		bS = a6
		goto d
	}
	z = a7
	a9 = at
	S = a8
	ba = a3
	bb = a4
	X = a5
	bc = a6
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = m.G1
	if eN == 0 {
		goto p
	}
	ag = a9
	d = ba
	ah = bb
	g = bc
q:
	eO = m.G1
	if eO == 0 {
		goto r
	}
	av = ag
	Y = S
s:
	eP = m.G1
	if eP == 0 {
		goto t
	}
	O = z
	U = av
	aw = ah
	ax = X
u:
	eR = m.G1
	if ax != 0 {
		goto v
	}
	b9 = 1
w:
	if b9 != 0 {
		goto x
	}
	ay = aw
y:
	eW = m.G1
	if eW == 0 {
		goto z
	}
	ck = U
	cl = Y
	cm = ay
	cn = ax
A:
	A = O
	co = ck
	B = cl
	f = cm
	e = cn
B:
	eY = m.G1
	if eY != 0 {
		goto C
	}
	s = d - 8
D:
	eZ = m.G1
	if eZ == 0 {
		goto E
	}
	C = A
	az = s
	aA = B
F:
	e1 = m.G1
	if aA != 0 {
		goto G
	}
	cq = 1
H:
	if cq != 0 {
		goto I
	}
	bh = az
J:
	e6 = m.G1
	if e6 == 0 {
		goto K
	}
	cv = C
	cw = bh
	cx = aA
L:
	e9 = m.G1
	if e9 == 0 {
		goto M
	}
	D = cv
	aB = cw
	aC = cx
N:
	fb = m.G1
	if aC != 0 {
		goto O
	}
	cz = 1
P:
	if cz != 0 {
		goto Q
	}
	bj = aB
R:
	fg = m.G1
	if fg == 0 {
		goto S
	}
	cE = D
	cF = bj
	cG = aC
T:
	fj = m.G1
	if fj == 0 {
		goto U
	}
	E = cE
	aD = cF
	aE = cG
V:
	fl = m.G1
	if aE != 0 {
		goto W
	}
	cI = 1
X:
	if cI != 0 {
		goto Y
	}
	bl = aD
Z:
	fq = m.G1
	if fq == 0 {
		goto aa
	}
	cM = E
	cN = bl
	cO = aE
ab:
	ft = m.G1
	if ft == 0 {
		goto ac
	}
	F = cM
	aF = cN
	aG = cO
ad:
	fv = m.G1
	if aG != 0 {
		goto ae
	}
	cQ = 1
af:
	if cQ != 0 {
		goto ag
	}
	bn = aF
ah:
	fA = m.G1
	if fA == 0 {
		goto ai
	}
	cU = F
	cV = bn
	cW = aG
aj:
	fD = m.G1
	if fD == 0 {
		goto ak
	}
	G = cU
	aH = cV
	aI = cW
al:
	fF = m.G1
	if aI != 0 {
		goto am
	}
	cY = 1
an:
	if cY != 0 {
		goto ao
	}
	bp = aH
ap:
	fK = m.G1
	if fK == 0 {
		goto aq
	}
	c2 = G
	c3 = bp
	c4 = aI
ar:
	fN = m.G1
	if fN == 0 {
		goto as
	}
	H = c2
	aJ = c3
	aK = c4
at:
	fP = m.G1
	if aK != 0 {
		goto au
	}
	c6 = 1
av:
	if c6 != 0 {
		goto aw
	}
	br = aJ
ax:
	fU = m.G1
	if fU == 0 {
		goto ay
	}
	da = H
	db = br
	dc = aK
az:
	fX = m.G1
	if fX == 0 {
		goto aA
	}
	I = da
	aL = db
	aM = dc
aB:
	fZ = m.G1
	if aM != 0 {
		goto aC
	}
	de = 1
aD:
	if de != 0 {
		goto aE
	}
	bt = aL
aF:
	f4 = m.G1
	if f4 == 0 {
		goto aG
	}
	bu = I
	di = bt
	bv = aM
aH:
	f7 = m.G1
	if f7 == 0 {
		goto aI
	}
	dk = di
aJ:
	dl = bu
	dm = dk
	dn = bv
aK:
	f8 = m.G1
	if f8 == 0 {
		goto aL
	}
	J = dl
	aN = dm
	ai = dn
	aj = d
	aO = f
aM:
	gc = m.G1
	if aO != 0 {
		goto aN
	}
	dp = 1
aO:
	if dp != 0 {
		goto aP
	}
	bx = aN
aQ:
	gh = m.G1
	if gh == 0 {
		goto aR
	}
	i = J
	dt = bx
	Z = ai
	du = aj
	aa = aO
	ab = e
aS:
	gj = m.G1
	if gj == 0 {
		goto aT
	}
	ac = dt
	aP = du
aU:
	gk = m.G1
	if gk == 0 {
		goto aV
	}
	aQ = ac
	ad = Z
	bA = aP
aW:
	gp = m.G1
	if gp == 0 {
		goto aX
	}
	P = i
	V = aQ
	aR = bA
	aS = aa
aY:
	gr = m.G1
	if aS != 0 {
		goto aZ
	}
	dA = 1
a0:
	if dA != 0 {
		goto a1
	}
	aT = aR
a2:
	gw = m.G1
	if gw == 0 {
		goto a3
	}
	dK = V
	dL = ad
	dM = aT
	dN = aS
a4:
	dO = P
	dP = dK
	dQ = dL
	aU = dM
	aV = dN
a5:
	gy = m.G1
	if gy == 0 {
		goto a6
	}
	K = dO
	aW = dP
	aX = dQ
a7:
	gA = m.G1
	if aX != 0 {
		goto a8
	}
	dS = 1
a9:
	if dS != 0 {
		goto ba
	}
	bD = aW
bb:
	gF = m.G1
	if gF == 0 {
		goto bc
	}
	al = K
	am = bD
	an = aX
	ao = aU
	ap = aV
c:
	gJ = m.G1
	if gJ == 0 {
		goto bd
	}
	dY = al
	dZ = am
	d0 = an
	bE = ao
	bF = ap
	bG = ab
be:
	gK = m.G1
	if gK == 0 {
		goto bf
	}
	Q = dY
	aY = dZ
	aZ = d0
bg:
	gM = m.G1
	if aZ != 0 {
		goto bh
	}
	d2 = 1
bi:
	if d2 != 0 {
		goto bj
	}
	bI = aY
bk:
	gR = m.G1
	if gR == 0 {
		goto bl
	}
	d6 = bI
	d7 = aZ
bm:
	t = Q
	u = d6
	v = d7
	w = bE
	x = bF
	y = bG
b:
	gU = m.G1
	if gU == 0 {
		goto bn
	}
	ea = t
	eb = u
	ec = v
	ed = g
bo:
	aq = ea
	ee = eb
	ar = ec
	bK = w
	bL = x
	bM = y
	bN = ed
bp:
	gW = m.G1
	if gW == 0 {
		goto bq
	}
	eg = ee
br:
	as = aq
	bO = eg
	bP = ar
	a0 = bK
	bQ = bL
	bR = bM
	bS = bN
d:
	gX = m.G1
	if gX == 0 {
		goto bs
	}
	bT = bO
	a1 = bP
bt:
	gY = m.G1
	gZ = m.G1
	if gZ != 0 {
		goto bu
	}
	if bT != 0 {
		goto f
	}
	ei = as - a1
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	W = bU
	ae = ei
	a2 = ej
	ek = base.B2i32(uint32(ei) <= uint32(g0-ej))
bv:
	if ek != 0 {
		goto bw
	}
	el = 1
bx:
	if el != 0 {
		goto by
	}
	en = a2
bz:
	g5 = m.G1
	if g5 == 0 {
		goto bA
	}
f:
	m.StepsLeft = b
	return
h:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 32
	ev = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(N)))
	ex = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(N)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(N)+16))
	eB = *(*int32)(unsafe.Add(a, uint32(N)+20))
	eC = *(*int32)(unsafe.Add(a, uint32(N)+24))
	eD = *(*int32)(unsafe.Add(a, uint32(N)+28))
	c = ew
	bW = ex
	bX = ey
	bY = ez
	a3 = eA
	a4 = eB
	a5 = eD
	a6 = eC
	goto i
a:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = r
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(R))) = c
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = p
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 32
	m.StepsLeft = b
	return
j:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	h = eK
	goto k
l:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = bZ
	at = base.B2i32(uint32(b0) <= uint32(bZ))
	a8 = b0
	goto m
n:
	b1 = eM
	goto o
p:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[0]))))
	b2 = 0
	b3 = base.B2i32(T == b2)
	if b3 == b2 {
		goto bB
	}
	b4 = 1
	be = b3
bC:
	af = z + b4
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	b5 = base.B2i32(uint32(af) < uint32(S))
	if uint32(af) < uint32(S) {
		z = af
		a9 = b5
		ba = au
		bb = be
		bc = T
		goto e
	}
	as = af
	bO = b5
	bP = S
	a0 = au
	bQ = be
	bR = X
	bS = T
	goto d
bD:
	ag = T - 9
	d = au
	ah = bd
	g = T
	goto q
bB:
	bd = T & 8
	if bd != 0 {
		goto bD
	}
	b4 = T
	be = bd
	goto bC
r:
	switch ag {
	case 0:
	default:
		t = z
		u = ag
		v = S
		w = d
		x = ah
		y = X
		goto b
	case 16:
		i = z
		dt = ag
		Z = S
		du = d
		aa = ah
		ab = X
		goto aS
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = base.B2i32(uint32(z) <= uint32(b6))
	Y = b6
	goto s
t:
	if av != 0 {
		A = z
		co = av
		B = Y
		f = ah
		e = X
		goto B
	}
	b7 = z - Y
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	O = bf
	U = b7
	aw = b8
	ax = base.B2i32(uint32(b7) <= uint32(eQ-b8))
	goto u
v:
	b9 = eR
	goto w
x:
	eS = m.G1
	ca = 0
	if base.B2i32(eS == ca)|base.B2i32(h == ca) != 0 {
		goto bE
	}
bF:
	eU = m.G1
	if eU != 0 {
		goto bG
	}
	eV = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cb = eV
bH:
	ay = cb
	goto y
bE:
	m.StepsLeft = b - 1
	Fn214(m, O, U)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		j = O
		k = U
		l = Y
		n = d
		o = aw
		p = ax
		q = g
		r = 0
		goto a
	}
	goto bF
bG:
	cb = aw
	goto bH
z:
	cc = 0
	cd = base.B2i32(U == cc)
	if cd == cc {
		goto bI
	}
	cg = ay
	ch = cd
bJ:
	eX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eX
	ci = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cj = ci + U
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cj
	ck = cj
	cl = ci
	cm = cg
	cn = ch
	goto A
bI:
	ce = *(*int32)(unsafe.Add(a, uint32(O)+16))
	cf = ce + ay
	base.MemoryCopy(m, cf, Y, U)
	cg = cf
	ch = ce
	goto bJ
C:
	s = co
	goto D
E:
	switch s {
	case 0:
		cE = A
		cF = s
		cG = B
		goto T
	case 1:
		da = A
		db = s
		dc = B
		goto az
	case 2:
		cU = A
		cV = s
		cW = B
		goto aj
	case 3, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		dl = A
		dm = s
		dn = B
		goto aK
	case 4:
		cM = A
		cN = s
		cO = B
		goto ab
	case 5:
		c2 = A
		c3 = s
		c4 = B
		goto ar
	case 26:
	case 39:
		cv = A
		cw = s
		cx = B
		goto L
	default:
		bu = A
		di = s
		bv = B
		goto aH
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	C = bg
	az = cp
	aA = base.B2i32(1 < uint32(e0-cp))
	goto F
G:
	cq = e1
	goto H
I:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(h == 1) != 0 {
		goto bK
	}
bL:
	e4 = m.G1
	if e4 != 0 {
		goto bM
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cs = e5
bN:
	bh = cs
	goto J
bK:
	m.StepsLeft = b - 1
	Fn214(m, C, 2)
	a = m.M
	b = m.StepsLeft
	cr = 1
	e3 = m.G1
	if e3 == cr {
		j = C
		k = az
		l = aA
		n = d
		o = f
		p = e
		q = g
		r = cr
		goto a
	}
	goto bL
bM:
	cs = az
	goto bN
K:
	ct = *(*int32)(unsafe.Add(a, uint32(C)+16))
	e7 = 8796
	*(*uint16)(unsafe.Add(a, uint32(ct+bh))) = uint16(e7)
	e8 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cu = e8 + 2
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = cu
	t = C
	u = cu
	v = ct
	w = d
	x = f
	y = e
	goto b
M:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	D = bi
	aB = cy
	aC = base.B2i32(1 < uint32(fa-cy))
	goto N
O:
	cz = fb
	goto P
Q:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(h == 2) != 0 {
		goto bO
	}
bP:
	fe = m.G1
	if fe != 0 {
		goto bQ
	}
	ff = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cB = ff
bR:
	bj = cB
	goto R
bO:
	cA = 2
	m.StepsLeft = b - 1
	Fn214(m, D, cA)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		j = D
		k = aB
		l = aC
		n = d
		o = f
		p = e
		q = g
		r = cA
		goto a
	}
	goto bP
bQ:
	cB = aB
	goto bR
S:
	cC = *(*int32)(unsafe.Add(a, uint32(D)+16))
	fh = 12124
	*(*uint16)(unsafe.Add(a, uint32(cC+bj))) = uint16(fh)
	fi = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cD = fi + 2
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cD
	t = D
	u = cD
	v = cC
	w = d
	x = f
	y = e
	goto b
U:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	E = bk
	aD = cH
	aE = base.B2i32(1 < uint32(fk-cH))
	goto V
W:
	cI = fl
	goto X
Y:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(h == 3) != 0 {
		goto bS
	}
bT:
	fo = m.G1
	if fo != 0 {
		goto bU
	}
	fp = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cJ = fp
bV:
	bl = cJ
	goto Z
bS:
	m.StepsLeft = b - 1
	Fn214(m, E, 2)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		j = E
		k = aD
		l = aE
		n = d
		o = f
		p = e
		q = g
		r = 3
		goto a
	}
	goto bT
bU:
	cJ = aD
	goto bV
aa:
	cK = *(*int32)(unsafe.Add(a, uint32(E)+16))
	fr = 25180
	*(*uint16)(unsafe.Add(a, uint32(cK+bl))) = uint16(fr)
	fs = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cL = fs + 2
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = cL
	t = E
	u = cL
	v = cK
	w = d
	x = f
	y = e
	goto b
ac:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	F = bm
	aF = cP
	aG = base.B2i32(1 < uint32(fu-cP))
	goto ad
ae:
	cQ = fv
	goto af
ag:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(h == 4) != 0 {
		goto bW
	}
bX:
	fy = m.G1
	if fy != 0 {
		goto bY
	}
	fz = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cR = fz
bZ:
	bn = cR
	goto ah
bW:
	m.StepsLeft = b - 1
	Fn214(m, F, 2)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		j = F
		k = aF
		l = aG
		n = d
		o = f
		p = e
		q = g
		r = 4
		goto a
	}
	goto bX
bY:
	cR = aF
	goto bZ
ai:
	cS = *(*int32)(unsafe.Add(a, uint32(F)+16))
	fB = 26204
	*(*uint16)(unsafe.Add(a, uint32(cS+bn))) = uint16(fB)
	fC = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cT = fC + 2
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = cT
	t = F
	u = cT
	v = cS
	w = d
	x = f
	y = e
	goto b
ak:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	G = bo
	aH = cX
	aI = base.B2i32(1 < uint32(fE-cX))
	goto al
am:
	cY = fF
	goto an
ao:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(h == 5) != 0 {
		goto b0
	}
b1:
	fI = m.G1
	if fI != 0 {
		goto b2
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cZ = fJ
b3:
	bp = cZ
	goto ap
b0:
	m.StepsLeft = b - 1
	Fn214(m, G, 2)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		j = G
		k = aH
		l = aI
		n = d
		o = f
		p = e
		q = g
		r = 5
		goto a
	}
	goto b1
b2:
	cZ = aH
	goto b3
aq:
	c0 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	fL = 28252
	*(*uint16)(unsafe.Add(a, uint32(c0+bp))) = uint16(fL)
	fM = *(*int32)(unsafe.Add(a, uint32(G)+8))
	c1 = fM + 2
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = c1
	t = G
	u = c1
	v = c0
	w = d
	x = f
	y = e
	goto b
as:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	H = bq
	aJ = c5
	aK = base.B2i32(1 < uint32(fO-c5))
	goto at
au:
	c6 = fP
	goto av
aw:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(h == 6) != 0 {
		goto b4
	}
b5:
	fS = m.G1
	if fS != 0 {
		goto b6
	}
	fT = *(*int32)(unsafe.Add(a, uint32(H)+8))
	c7 = fT
b7:
	br = c7
	goto ax
b4:
	m.StepsLeft = b - 1
	Fn214(m, H, 2)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		j = H
		k = aJ
		l = aK
		n = d
		o = f
		p = e
		q = g
		r = 6
		goto a
	}
	goto b5
b6:
	c7 = aJ
	goto b7
ay:
	c8 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	fV = 29276
	*(*uint16)(unsafe.Add(a, uint32(c8+br))) = uint16(fV)
	fW = *(*int32)(unsafe.Add(a, uint32(H)+8))
	c9 = fW + 2
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = c9
	t = H
	u = c9
	v = c8
	w = d
	x = f
	y = e
	goto b
aA:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	I = bs
	aL = dd
	aM = base.B2i32(1 < uint32(fY-dd))
	goto aB
aC:
	de = fZ
	goto aD
aE:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(h == 7) != 0 {
		goto b8
	}
b9:
	f2 = m.G1
	if f2 != 0 {
		goto ca
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	df = f3
cb:
	bt = df
	goto aF
b8:
	m.StepsLeft = b - 1
	Fn214(m, I, 2)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		j = I
		k = aL
		l = aM
		n = d
		o = f
		p = e
		q = g
		r = 7
		goto a
	}
	goto b9
ca:
	df = aL
	goto cb
aG:
	dg = *(*int32)(unsafe.Add(a, uint32(I)+16))
	f5 = 29788
	*(*uint16)(unsafe.Add(a, uint32(dg+bt))) = uint16(f5)
	f6 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dh = f6 + 2
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = dh
	t = I
	u = dh
	v = dg
	w = d
	x = f
	y = e
	goto b
aI:
	dj = base.B2i32(d == 92)
	if d == 92 {
		dY = bu
		dZ = dj
		d0 = bv
		bE = d
		bF = f
		bG = e
		goto be
	}
	dk = dj
	goto aJ
aL:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(d&15)+uint32(_consts[1]))))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	do = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>4))+uint32(_consts[1]))))
	J = bw
	aN = do
	ai = f9
	aj = gb
	aO = base.B2i32(5 < uint32(ga-do))
	goto aM
aN:
	dp = gc
	goto aO
aP:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(h == 8) != 0 {
		goto cc
	}
cd:
	gf = m.G1
	if gf != 0 {
		goto ce
	}
	gg = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dq = gg
cf:
	bx = dq
	goto aQ
cc:
	m.StepsLeft = b - 1
	Fn214(m, J, 6)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		j = J
		k = aN
		l = ai
		n = aj
		o = aO
		p = e
		q = g
		r = 8
		goto a
	}
	goto cd
ce:
	dq = aN
	goto cf
aR:
	dr = *(*int32)(unsafe.Add(a, uint32(J)+16))
	by = dr + bx
	*(*uint8)(unsafe.Add(a, uint32(by)+5)) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(by)+4)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(by))) = 808482140
	gi = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ds = gi + 6
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ds
	t = J
	u = ds
	v = ai
	w = aj
	x = dr
	y = e
	goto b
aT:
	dv = Z - i
	ac = dv
	aP = base.B2i32(uint32(dv) < 4)
	goto aU
aV:
	if aP != 0 {
		al = i
		am = ac
		an = Z
		ao = aP
		ap = aa
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(i)))
	gl = base.B2i32(dw == 757932348)
	if dw == 757932348 {
		bz = gl
		goto g
	}
	ak = base.B2i32(uint32(ac) < 8)
	if ak == 0 {
		goto cg
	}
	gm = base.B2i32(ac != 7)
	if ac != 7 {
		al = i
		am = gm
		an = Z
		ao = ak
		ap = aa
		goto c
	}
	hi = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	hj = int64(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	hk = int64(*(*uint16)(unsafe.Add(a, uint32(i+4))))
	ep = hi | (hj<<48 | hk<<32)
	eq = 0
ch:
	bV = eq | ep&63015072433168351 | 2314885530818453536
	if bV == 8390322045806915388 {
		bz = ak
		goto g
	}
	gn = base.B2i32(bV&72057594037927935 != 32774695491433276)
	if bV&72057594037927935 != 32774695491433276 {
		al = i
		am = gn
		an = Z
		ao = ak
		ap = aa
		goto c
	}
	bz = ak
g:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = base.B2i32(uint32(i) <= uint32(dx))
	ad = dx
	bA = bz
	goto aW
cg:
	eo = *(*int64)(unsafe.Add(a, uint32(i)))
	ep = eo
	eq = eo & -72057594037927936
	goto ch
aX:
	if aQ != 0 {
		dO = i
		dP = aQ
		dQ = ad
		aU = bA
		aV = aa
		goto a5
	}
	dy = i - ad
	bB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	P = bB
	V = dy
	aR = dz
	aS = base.B2i32(uint32(dy) <= uint32(gq-dz))
	goto aY
aZ:
	dA = gr
	goto a0
a1:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(h == 9) != 0 {
		goto ci
	}
cj:
	gu = m.G1
	if gu != 0 {
		goto ck
	}
	gv = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dB = gv
cl:
	aT = dB
	goto a2
ci:
	m.StepsLeft = b - 1
	Fn214(m, P, V)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		j = P
		k = V
		l = ad
		n = aR
		o = aS
		p = ab
		q = g
		r = 9
		goto a
	}
	goto cj
ck:
	dB = aR
	goto cl
a3:
	dC = 0
	dD = base.B2i32(V == dC)
	if dD == dC {
		goto cm
	}
	dG = aT
	dH = dD
cn:
	gx = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gx
	dI = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dJ = dI + V
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = dJ
	dK = dJ
	dL = dI
	dM = dG
	dN = dH
	goto a4
cm:
	dE = *(*int32)(unsafe.Add(a, uint32(P)+16))
	dF = dE + aT
	base.MemoryCopy(m, dF, ad, V)
	dG = dF
	dH = dE
	goto cn
a6:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	K = bC
	aW = dR
	aX = base.B2i32(5 < uint32(gz-dR))
	goto a7
a8:
	dS = gA
	goto a9
ba:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(h == 10) != 0 {
		goto co
	}
cp:
	gD = m.G1
	if gD != 0 {
		goto cq
	}
	gE = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dT = gE
cr:
	bD = dT
	goto bb
co:
	m.StepsLeft = b - 1
	Fn214(m, K, 6)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		j = K
		k = aW
		l = aX
		n = aU
		o = aV
		p = ab
		q = g
		r = 10
		goto a
	}
	goto cp
cq:
	dT = aW
	goto cr
bc:
	gG = *(*int32)(unsafe.Add(a, uint32(K)+16))
	dU = gG + bD
	gH = int32(*(*uint16)(unsafe.Add(a, _consts[2])))
	*(*uint16)(unsafe.Add(a, uint32(dU)+4)) = uint16(gH)
	dV = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dV
	gI = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dW = gI + 6
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = dW
	t = K
	u = dW
	v = dV
	w = aU
	x = aV
	y = ab
	goto b
bd:
	dX = al + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dX
	aq = dX
	ee = am
	ar = an
	bK = ao
	bL = ap
	bM = ab
	bN = g
	goto bp
bf:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	Q = bH
	aY = d1
	aZ = base.B2i32(1 < uint32(gL-d1))
	goto bg
bh:
	d2 = gM
	goto bi
bj:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(h == 11) != 0 {
		goto cs
	}
ct:
	gP = m.G1
	if gP != 0 {
		goto cu
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	d3 = gQ
cv:
	bI = d3
	goto bk
cs:
	m.StepsLeft = b - 1
	Fn214(m, Q, 2)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		j = Q
		k = aY
		l = aZ
		n = bE
		o = bF
		p = bG
		q = g
		r = 11
		goto a
	}
	goto ct
cu:
	d3 = aY
	goto cv
bl:
	d4 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	gS = 23644
	*(*uint16)(unsafe.Add(a, uint32(d4+bI))) = uint16(gS)
	gT = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	d5 = gT + 2
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = d5
	d6 = d5
	d7 = d4
	goto bm
bn:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)))
	d9 = g & 7
	bJ = d8 + d9
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	gV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ea = bJ
	eb = d8
	ec = gV
	ed = d9
	goto bo
bq:
	ef = base.B2i32(uint32(aq) < uint32(ar))
	if uint32(aq) < uint32(ar) {
		z = aq
		a9 = ef
		S = ar
		ba = bK
		bb = bL
		X = bM
		bc = bN
		goto e
	}
	eg = ef
	goto br
bs:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bT = base.B2i32(uint32(as) <= uint32(eh))
	a1 = eh
	goto bt
bu:
	W = as
	ae = bT
	a2 = bS
	ek = a0
	goto bv
bw:
	el = gY
	goto bx
by:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(h == 12) != 0 {
		goto cw
	}
cx:
	g3 = m.G1
	if g3 != 0 {
		goto cy
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	em = g4
cz:
	en = em
	goto bz
cw:
	m.StepsLeft = b - 1
	Fn214(m, W, ae)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		j = W
		k = ae
		l = a1
		n = a0
		o = bQ
		p = bR
		q = a2
		r = 12
		goto a
	}
	goto cx
cy:
	em = a2
	goto cz
bA:
	if ae != 0 {
		goto cA
	}
cB:
	g7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ae + g8
	goto f
cA:
	g6 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	base.MemoryCopy(m, en+g6, a1, ae)
	goto cB
}
func Fn1838(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c0, c1, c2, c3, c4, w, c5, c6, c7, c8, c9, da, db, dc, J int32
	var bA, aW, aX, bB, bC, Q, ad, dd, de, df, dg, dh, di, dj, f, dk int32
	var dl, bD, bE, u, aY, q, dm, dn, bF, bG, do, x, R, c, ae, dp int32
	var bH, bI, dq, dr, ds, dt, du, dv, dw, y, dx, dy, dz, dA, dB, dC int32
	var dD, bJ, dE, bK, dF, dG, dH, bL, dI, dJ, bM, bN, dK, dL, dM, dN int32
	var dO, dP, bO, dQ, dR, dS, dT, dU, bP, dV, d, dW, af, dX, S, ag int32
	var dY, aZ, dZ, d0, bQ, d1, bR, d2, T, ah, ai, d3, aj, d4, a0, d5 int32
	var d6, d7, d8, d9, bS, ea, eb, ak, bT, ec, ed, ee, ef, eg, eh, ei int32
	var bU, ej, bV, C, bW, ek, el, em, bX, en, eo, a1, ep, bY, eq, er int32
	var es, et, eu, ev, ew, bZ, ex, ey, ez, b0, eA, b1, a2, a3, eB, s int32
	var e, b2, p, eC, eD, eE, al, t, eF, am, eG, a4, eH, eI, eJ, eK int32
	var eL, b3, eM, eN, an, b4, eO, eP, eQ, eR, eS, eT, eU, b5, eV, b6 int32
	var D, b7, eW, eX, eY, b8, eZ, e0, a5, e1, b9, e2, e3, e4, e5, e6 int32
	var e7, e8, ca, e9, fa, fb, cb, fc, cc, cd, fd, ao, fe, ce, ff, fg int32
	var a6, fh, cf, fi, cg, U, K, fj, ch, fk, fl, fm, fn, ap, fo, fp int32
	var a7, fq, fr, fs, ci, aq, E, ft, ar, fu, cj, ck, fv, fw, cl, as int32
	var a8, at, fx, fy, fz, cm, a9, au, av, fA, fB, cn, aw, ax, ay, fC int32
	var fD, fE, co, ba, bb, fF, V, fG, bc, cp, az, W, bd, aA, fH, cq int32
	var cr, fI, fJ, cs, aB, be, fK, fL, ct, cu, fM, cv, fN, cw, aC, aD int32
	var z, r, fO, fP, fQ, aE, L, fR, X, fS, cx, fT, fU, fV, bf, fW int32
	var bg, fX, aF, fY, bh, fZ, f0, f1, f2, f3, cy, f4, f5, aG, cz, f6 int32
	var f7, f8, f9, ga, gb, gc, cA, gd, cB, F, cC, ge, gf, gg, cD, gh int32
	var gi, bi, gj, cE, gk, gl, gm, gn, gp, gq, gr, cF, gs, gt, gu, cG int32
	var gv, cH, gw, aH, cI, gx, gy, cJ, gz, aI, Y, A, gA, gB, gC, gD int32
	var G, gE, cK, gF, gG, gH, bj, gI, bk, gJ, aJ, gK, gL, gM, gN, gO int32
	var bl, gP, gQ, gR, aK, bm, cL, gS, gT, gU, gV, gW, gX, gY, cM, gZ int32
	var g0, bn, g1, cN, cO, g2, g3, cP, g4, g5, g6, g7, g8, g9, ha, bo int32
	var hb, hc, hd, cQ, he, bp, hf, aL, Z, aa, hg, hh, hi, hj, hk, ab int32
	var hl, cR, hm, H, hn, cS, ho, hp, hq, cT, aM, bq, aN, hr, hs, ht int32
	var N, I, O, P, hu, cU, br, bs, bt, hv, hw, aO, hx, hy, hz, aP int32
	var aQ, aR, aS, ac, aT, aU, hA, cV, hB, hC, hD, hE, hF, bu, hG, hH int32
	var hI, aV, bv, bw, hJ, hK, hL, hM, hN, hO, hP, bx, hQ, cW, hR, hS int32
	var by, hT, cX, hU, hV, cY, cZ, hW, hX, hY, hZ, h0, h1, bz, h2, h3 int32
	var h4, h5, h6, g, h, i, j, k, l, n, o, h7, h8, h9, ia, ib int32
	var ic, B, id, ie, ig int32
	v = 0
	c0 = m.G1
	if c0 == 2 {
		goto p
	}
	J = l0
	bA = v
	aW = v
	aX = v
	bB = v
	bC = v
	Q = v
	ad = v
q:
	dd = m.G1
	if dd == 2 {
		goto r
	}
	f = v
s:
	dk = m.G1
	if dk == 0 {
		goto t
	}
	u = bA
	aY = bB
	q = bC
u:
	dm = m.G1
	if dm == 0 {
		goto v
	}
	x = J
	R = aW
	c = aX
	ae = aY
w:
	dp = m.G1
	bH = 0
	if base.B2i32(dp == bH)|base.B2i32(f == bH) != 0 {
		goto x
	}
	d = ad
y:
	dW = m.G1
	if dW != 0 {
		goto z
	}
	af = base.B2i32(d == 2)
A:
	dX = m.G1
	if dX == 0 {
		goto B
	}
	S = af
	ag = Q
C:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(f == 1) != 0 {
		goto D
	}
	bQ = ag
E:
	d1 = m.G1
	if d1 == 0 {
		goto F
	}
	T = u
	ah = R
	ai = bQ
G:
	d3 = m.G1
	if d3 == 0 {
		goto H
	}
	aj = ai
I:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(f == 2) != 0 {
		goto J
	}
	b1 = ah
K:
	a2 = b1
	a3 = aj
L:
	eB = m.G1
	if eB|T == 0 {
		aP = x
		aQ = T
		aR = a2
		aS = c
		ac = S
		aT = a3
		aU = d
		goto c
	}
	s = T
	e = a2
	b2 = S
	p = a3
M:
	eC = m.G1
	if eC == 0 {
		goto N
	}
	al = x
	t = b2
O:
	eF = m.G1
	if eF == 0 {
		goto P
	}
	am = al
Q:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(f == 3) != 0 {
		goto R
	}
	cc = am
S:
	cd = cc
T:
	fd = m.G1
	if fd != 0 {
		goto U
	}
	ao = base.B2i32(e == 2)
V:
	fe = m.G1
	if fe == 0 {
		goto W
	}
	a6 = ao
X:
	fh = m.G1
	if fh == 0 {
		goto Y
	}
	U = a6
	K = s
Z:
	fj = m.G1
	if U != 0 {
		goto aa
	}
	ch = 1
ab:
	if ch != 0 {
		goto ac
	}
ad:
	fn = m.G1
	if fn != 0 {
		goto ae
	}
	ap = 16384 - K
af:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(f == 5) != 0 {
		goto ag
	}
ah:
	a7 = ap
ai:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(f == 6) != 0 {
		goto aj
	}
ak:
	fs = m.G1
	if fs == 0 {
		goto al
	}
	aq = a7
	E = K
am:
	ft = m.G1
	if ft == 0 {
		goto an
	}
	as = aq
	a8 = E
	at = t
ao:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(f == 7) != 0 {
		goto ap
	}
	cm = as
aq:
	a9 = cm
	au = a8
	av = at
e:
	fA = m.G1
	if fA == 0 {
		goto ar
	}
	aw = a9
	ax = au
	ay = av
as:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(f == 8) != 0 {
		goto at
	}
au:
	fE = m.G1
	if fE == 0 {
		aC = aw
		aD = ax
		z = e
		r = ay
		goto d
	}
	co = aw
	ba = ax
	bb = ay
av:
	fF = m.G1
	if fF == 0 {
		goto aw
	}
	az = co
	W = ba
	bd = e
	aA = bb
ax:
	fH = m.G1
	if fH == 0 {
		goto ay
	}
	aB = bd
	be = aA
az:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(f == 9) != 0 {
		goto aA
	}
aB:
	ct = aB
	cu = be
aC:
	fM = m.G1
	if fM == 0 {
		goto aD
	}
	cw = az
aE:
	aC = cw
	aD = W
	z = ct
	r = cu
d:
	fO = m.G1
	if fO == 0 {
		goto aF
	}
	aE = aC
	L = aD
aG:
	fR = m.G1
	if fR == 0 {
		goto aH
	}
	X = aE
aI:
	fS = m.G1
	if X != 0 {
		goto aJ
	}
	cx = 1
aK:
	if cx != 0 {
		goto aL
	}
	bg = L
aM:
	fX = m.G1
	if fX != 0 {
		goto aN
	}
	aF = q + 12
aO:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(f == 11) != 0 {
		goto aP
	}
	cH = aF
aQ:
	gw = m.G1
	if gw == 0 {
		goto aR
	}
	aI = cH
	Y = bg
	A = z
aS:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(f == 12) != 0 {
		goto aT
	}
aU:
	gC = m.G1
	if gC == 0 {
		goto aV
	}
	G = aI
aW:
	gE = m.G1
	if G != 0 {
		goto aX
	}
	cK = 1
aY:
	if cK != 0 {
		goto aZ
	}
	bk = Y
a0:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(f == 14) != 0 {
		goto a1
	}
	bp = bk
a2:
	hf = m.G1
	if hf == 0 {
		N = G
		I = bp
		O = A
		P = r
		goto b
	}
	aL = G
	Z = bp
	aa = A
a3:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(f == 15) != 0 {
		goto a4
	}
a5:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(f == 16) != 0 {
		goto a6
	}
	ab = Z
a7:
	hl = m.G1
	if hl == 0 {
		goto a8
	}
	aM = aL
	bq = aa
	aN = r
a9:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(f == 17) != 0 {
		goto ba
	}
bb:
	ht = m.G1
	if ht == 0 {
		goto bc
	}
bd:
	N = aM
	I = ab
	O = bq
	P = aN
b:
	hu = m.G1
	if hu == 0 {
		goto be
	}
	cU = N
	br = I
	bs = O
	bt = P
bf:
	hv = m.G1
	if hv == 0 {
		goto bg
	}
	aO = cU
bh:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(f == 18) != 0 {
		goto bi
	}
bj:
	hz = m.G1
	if hz == 0 {
		goto bk
	}
	aP = aO
	aQ = br
	aR = bs
	aS = c
	ac = bt
	aT = p
	aU = d
c:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(f == 19) != 0 {
		goto bl
	}
bm:
	h6 = m.G1
	if h6 == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 32
	c4 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(w)))
	c6 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	da = *(*int32)(unsafe.Add(a, uint32(w)+24))
	db = *(*int32)(unsafe.Add(a, uint32(w)+28))
	dc = *(*int32)(unsafe.Add(a, uint32(w)+4))
	J = c5
	bA = dc
	aW = c6
	aX = c7
	bB = c8
	bC = c9
	Q = da
	ad = db
	goto q
a:
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = o
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 4
	ic = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = n
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 32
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
	f = dj
	goto s
t:
	dl = m.G0
	bD = dl - 16
	m.G0 = bD
	bE = *(*int32)(unsafe.Add(a, uint32(J)+4))
	u = bE
	aY = base.B2i32(0 < bE)
	q = bD
	goto u
v:
	if aY != 0 {
		dn = *(*int32)(unsafe.Add(a, uint32(J)))
		bF = *(*int32)(unsafe.Add(a, uint32(J)+8))
		bG = 2
		do = *(*int32)(unsafe.Add(a, uint32(bF+u<<(uint(bG)%32)-4)))
		x = bF
		R = bG
		c = dn
		ae = do
		goto w
	}
	aP = J
	aQ = u
	aR = aW
	aS = aX
	ac = u
	aT = Q
	aU = ad
	goto c
x:
	bI = 0
	dq = m.G1
	if dq == 2 {
		goto bo
	}
	y = ae
bp:
	dx = m.G1
	if dx == 2 {
		goto bq
	}
	bJ = bI
br:
	dE = m.G1
	if dE != 0 {
		goto bs
	}
	bK = base.B2i32(y == 0)
bt:
	dF = m.G1
	if dF == 0 {
		goto bu
	}
bv:
	dH = m.G1
	bL = 0
	if base.B2i32(dH == bL)|base.B2i32(bJ == bL) != 0 {
		goto bw
	}
	bM = y
bx:
	bN = bM
by:
	dK = m.G1
	if dK == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dV = m.G1
	if dV == 1 {
		g = x
		h = u
		i = R
		j = c
		k = ae
		l = Q
		n = ad
		o = 0
		goto a
	}
	d = bP
	goto y
bo:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	y = dw
	goto bp
bA:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = 0
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	bO = 4
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + bO
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = y
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + bO
	bP = 0
	goto f
bq:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bJ = dD
	goto br
bs:
	bK = bI
	goto bt
bu:
	if bK != 0 {
		goto g
	}
	if y&3 != 0 {
		goto g
	}
	dG = *(*int32)(unsafe.Add(a, uint32(y)))
	if dG&31 == 8 {
		bN = y
		goto by
	}
g:
	goto bv
bw:
	m.StepsLeft = b - 1
	dI = Fn7564(m, y, 8, 25247211, 3409)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		goto bA
	}
	bM = dI
	goto bx
bz:
	bP = bN
	goto f
z:
	af = ae
	goto A
B:
	if af != 0 {
		s = u
		e = R
		b2 = af
		p = Q
		goto M
	}
	S = 0
	ag = q + 12
	goto C
D:
	aZ = 1
	m.StepsLeft = b - 1
	dZ = Fn4395(m, d, 28479236, 0, aZ, ag)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == aZ {
		g = x
		h = u
		i = R
		j = c
		k = S
		l = ag
		n = d
		o = aZ
		goto a
	}
	bQ = dZ
	goto E
F:
	bR = 2
	d2 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	T = u - 1
	ah = bR
	ai = base.B2i32(d2&-9 == bR)
	goto G
H:
	if ai != 0 {
		a2 = ah
		a3 = ai
		goto L
	}
	aj = q + 12
	goto I
J:
	a0 = 0
	d5 = m.G1
	if d5 == 2 {
		goto bB
	}
	ak = aj
	bT = a0
bC:
	ec = m.G1
	if ec == 2 {
		goto bD
	}
	bU = a0
bE:
	ej = m.G1
	if ej == 0 {
		goto bF
	}
	C = bT
	bW = a0
bG:
	ek = m.G1
	if ek == 0 {
		goto bH
	}
bI:
	em = m.G1
	bX = 0
	if base.B2i32(em == bX)|base.B2i32(bU == bX) != 0 {
		goto bJ
	}
	a1 = C
bK:
	ep = m.G1
	if ep == 0 {
		goto bL
	}
bM:
	bY = a1
bN:
	eq = m.G1
	if eq == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eA = m.G1
	if eA == 1 {
		g = x
		h = T
		i = ah
		j = c
		k = S
		l = aj
		n = d
		o = 2
		goto a
	}
	b1 = b0
	goto K
bB:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 8
	d9 = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(bS)))
	eb = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	ak = ea
	bT = eb
	goto bC
bP:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = 0
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ak
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = C
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 8
	b0 = 0
	goto h
bD:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bU = ei
	goto bE
bF:
	bV = *(*int32)(unsafe.Add(a, uint32(ak)))
	C = bV
	bW = base.B2i32(bV == 0)
	goto bG
bH:
	if bW != 0 {
		goto i
	}
	if C&3 != 0 {
		goto i
	}
	el = *(*int32)(unsafe.Add(a, uint32(C)))
	if el&31 == 5 {
		bY = C
		goto bN
	}
i:
	goto bI
bJ:
	m.StepsLeft = b - 1
	en = Fn7561(m, C, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		goto bP
	}
	a1 = en
	goto bK
bL:
	*(*int32)(unsafe.Add(a, uint32(ak))) = a1
	goto bM
bO:
	b0 = bY
	goto h
N:
	eD = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = eD
	if s != 1 {
		aP = x
		aQ = s
		aR = e
		aS = c
		ac = s
		aT = p
		aU = d
		goto c
	}
	eE = *(*int32)(unsafe.Add(a, uint32(q)+12))
	al = base.B2i32(eE == 2)
	t = s
	goto O
P:
	if al != 0 {
		cd = al
		goto T
	}
	am = q + 12
	goto Q
R:
	a4 = 0
	eH = m.G1
	if eH == 2 {
		goto bQ
	}
	an = am
	b4 = a4
bR:
	eO = m.G1
	if eO == 2 {
		goto bS
	}
	b5 = a4
bT:
	eV = m.G1
	if eV == 0 {
		goto bU
	}
	D = b4
	b7 = a4
bV:
	eW = m.G1
	if eW == 0 {
		goto bW
	}
bX:
	eY = m.G1
	b8 = 0
	if base.B2i32(eY == b8)|base.B2i32(b5 == b8) != 0 {
		goto bY
	}
	a5 = D
bZ:
	e1 = m.G1
	if e1 == 0 {
		goto b0
	}
b1:
	b9 = a5
b2:
	e2 = m.G1
	if e2 == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fc = m.G1
	if fc == 1 {
		g = am
		h = s
		i = e
		j = c
		k = t
		l = p
		n = d
		o = 3
		goto a
	}
	cc = cb
	goto S
bQ:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 8
	eL = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(b3)))
	eN = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	an = eM
	b4 = eN
	goto bR
b4:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = an
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = D
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 8
	cb = 0
	goto j
bS:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	b5 = eU
	goto bT
bU:
	b6 = *(*int32)(unsafe.Add(a, uint32(an)))
	D = b6
	b7 = base.B2i32(b6 == 0)
	goto bV
bW:
	if b7 != 0 {
		goto k
	}
	if D&3 != 0 {
		goto k
	}
	eX = *(*int32)(unsafe.Add(a, uint32(D)))
	if eX&31 == 5 {
		b9 = D
		goto b2
	}
k:
	goto bX
bY:
	m.StepsLeft = b - 1
	eZ = Fn7561(m, D, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto b4
	}
	a5 = eZ
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(an))) = a5
	goto b1
b3:
	cb = b9
	goto j
U:
	ao = cd
	goto V
W:
	if ao != 0 {
		co = ao
		ba = s
		bb = t
		goto av
	}
	ce = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ff = base.B2i32(e == ce)
	if e == ce {
		cU = ff
		br = s
		bs = e
		bt = t
		goto bf
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	a6 = base.B2i32(fg&32 == 0)
	goto X
Y:
	if a6 == 0 {
		goto b5
	}
b6:
	cg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = base.B2i32(cg < 16384)
	K = cg
	goto Z
b5:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = base.B2i32(e == cf)
	if e == cf {
		aw = fi
		ax = s
		ay = t
		goto as
	}
	goto b6
aa:
	ch = fj
	goto ab
ac:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(f == 4) != 0 {
		goto b7
	}
b8:
	fm = m.G1
	if fm == 0 {
		a7 = U
		goto ai
	}
	goto ad
b7:
	m.StepsLeft = b - 1
	Fn9456(m, e)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		g = U
		h = K
		i = e
		j = c
		k = t
		l = p
		n = d
		o = 4
		goto a
	}
	goto b8
ae:
	ap = U
	goto af
ag:
	m.StepsLeft = b - 1
	Fn9510(m, e, ap)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		g = ap
		h = K
		i = e
		j = c
		k = t
		l = p
		n = d
		o = 5
		goto a
	}
	goto ah
aj:
	m.StepsLeft = b - 1
	Fn9453(m, e, 0)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		g = a7
		h = K
		i = e
		j = c
		k = t
		l = p
		n = d
		o = 6
		goto a
	}
	goto ak
al:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = base.B2i32(ci == 2)
	E = ci
	goto am
an:
	if aq != 0 {
		a9 = aq
		au = E
		av = t
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fu = base.B2i32(ar <= 0)
	if ar <= 0 {
		a9 = fu
		au = E
		av = ar
		goto e
	}
	cj = E + 16
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	fv = base.B2i32(ck&32 == 0)
	if ck&32 == 0 {
		goto b9
	}
	fw = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = fw
ca:
	as = cl
	a8 = fv
	at = ar
	goto ao
b9:
	cl = cj
	goto ca
ap:
	m.StepsLeft = b - 1
	fy = Fn9457(m, e, as, at)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		g = as
		h = a8
		i = e
		j = c
		k = at
		l = p
		n = d
		o = 7
		goto a
	}
	cm = fy
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	fB = *(*int32)(unsafe.Add(a, uint32(c)))
	cn = fB | 32
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	aC = cn
	aD = au
	z = e
	r = av
	goto d
at:
	m.StepsLeft = b - 1
	Fn9456(m, e)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		g = aw
		h = ax
		i = e
		j = c
		k = ay
		l = p
		n = d
		o = 8
		goto a
	}
	goto au
aw:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	fG = base.B2i32(V&32 == 0)
	if V&32 == 0 {
		aC = fG
		aD = ba
		z = V
		r = bb
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(c))) = V & -33
	cp = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	az = cp
	W = bc
	bd = V
	aA = base.B2i32(cp <= 0)
	goto ax
ay:
	if aA != 0 {
		ct = bd
		cu = aA
		goto aC
	}
	cq = W + 16
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	fI = base.B2i32(cr&32 == 0)
	if cr&32 == 0 {
		goto cb
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = fJ
cc:
	aB = cs
	be = fI
	goto az
cb:
	cs = cq
	goto cc
aA:
	m.StepsLeft = b - 1
	Fn1839(m, c, aB, az)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		g = az
		h = W
		i = aB
		j = c
		k = be
		l = p
		n = d
		o = 9
		goto a
	}
	goto aB
aD:
	cv = q + 8
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = cv
	fN = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = fN
	goto aE
aF:
	fP = *(*int32)(unsafe.Add(a, uint32(q)+12))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aE = base.B2i32(fQ&4 == 0)
	L = fP
	goto aG
aH:
	if aE != 0 {
		aL = aE
		Z = L
		aa = z
		goto a3
	}
	X = base.B2i32(L != 2)
	goto aI
aJ:
	cx = fS
	goto aK
aL:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(f == 10) != 0 {
		goto cd
	}
	bf = L
ce:
	fW = m.G1
	if fW == 0 {
		N = X
		I = bf
		O = z
		P = r
		goto b
	}
	bg = bf
	goto aM
cd:
	m.StepsLeft = b - 1
	fU = Fn1829(m, c)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		g = X
		h = L
		i = z
		j = c
		k = r
		l = p
		n = d
		o = 10
		goto a
	}
	bf = fU
	goto ce
aN:
	aF = X
	goto aO
aP:
	bh = 0
	fZ = m.G1
	if fZ == 2 {
		goto cf
	}
	aG = aF
	cz = bh
cg:
	f6 = m.G1
	if f6 == 2 {
		goto ch
	}
	cA = bh
ci:
	gd = m.G1
	if gd == 0 {
		goto cj
	}
	F = cz
	cC = bh
ck:
	ge = m.G1
	if ge == 0 {
		goto cl
	}
cm:
	gg = m.G1
	cD = 0
	if base.B2i32(gg == cD)|base.B2i32(cA == cD) != 0 {
		goto cn
	}
	bi = F
co:
	gj = m.G1
	if gj == 0 {
		goto cp
	}
cq:
	cE = bi
cr:
	gk = m.G1
	if gk == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gv = m.G1
	if gv == 1 {
		g = aF
		h = bg
		i = z
		j = c
		k = r
		l = p
		n = d
		o = 11
		goto a
	}
	cH = cG
	goto aQ
cf:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 8
	f3 = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(cy)))
	f5 = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	aG = f4
	cz = f5
	goto cg
ct:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = 0
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aG
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = F
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 8
	cG = 0
	goto l
ch:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	cA = gc
	goto ci
cj:
	cB = *(*int32)(unsafe.Add(a, uint32(aG)))
	F = cB
	cC = base.B2i32(cB == 0)
	goto ck
cl:
	if cC != 0 {
		goto m
	}
	if F&3 != 0 {
		goto m
	}
	gf = *(*int32)(unsafe.Add(a, uint32(F)))
	if gf&31 == 5 {
		cE = F
		goto cr
	}
m:
	goto cm
cn:
	m.StepsLeft = b - 1
	gh = Fn7561(m, F, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		goto ct
	}
	bi = gh
	goto co
cp:
	*(*int32)(unsafe.Add(a, uint32(aG))) = bi
	goto cq
cs:
	cG = cE
	goto l
aR:
	aH = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cI = aH + 16
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	if gx&32 != 0 {
		goto cu
	}
	cJ = cI
cv:
	gz = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aI = gz
	Y = aH
	A = cJ
	goto aS
cu:
	gy = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = gy
	goto cv
aT:
	m.StepsLeft = b - 1
	Fn1839(m, c, A, aI)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		g = aI
		h = Y
		i = A
		j = c
		k = r
		l = p
		n = d
		o = 12
		goto a
	}
	goto aU
aV:
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	G = base.B2i32(gD&32 == 0)
	goto aW
aX:
	cK = gE
	goto aY
aZ:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(f == 13) != 0 {
		goto cw
	}
	bj = Y
cx:
	gI = m.G1
	if gI == 0 {
		N = G
		I = bj
		O = A
		P = r
		goto b
	}
	bk = bj
	goto a0
cw:
	m.StepsLeft = b - 1
	gG = Fn1829(m, c)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		g = G
		h = Y
		i = A
		j = c
		k = r
		l = p
		n = d
		o = 13
		goto a
	}
	bj = gG
	goto cx
a1:
	aJ = 0
	gK = m.G1
	if gK == 2 {
		goto cy
	}
	aK = aJ
	bm = aJ
	cL = aJ
cz:
	gS = m.G1
	if gS == 2 {
		goto cA
	}
	cM = aJ
cB:
	gZ = m.G1
	if gZ == 0 {
		goto cC
	}
	bn = cL
cD:
	g1 = m.G1
	cN = 0
	if base.B2i32(g1 == cN)|base.B2i32(cM == cN) != 0 {
		goto cE
	}
	cP = aK
cF:
	g4 = m.G1
	if g4 == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	he = m.G1
	if he == 1 {
		g = G
		h = bk
		i = A
		j = c
		k = r
		l = p
		n = d
		o = 14
		goto a
	}
	bp = cQ
	goto a2
cy:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 12
	gO = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(bl)))
	gQ = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	aK = gP
	bm = gQ
	cL = gR
	goto cz
cH:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = cO
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = aK
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = bn
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 12
	cQ = 0
	goto n
cA:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 4
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	cM = gY
	goto cB
cC:
	g0 = *(*int32)(unsafe.Add(a, _consts[4]))
	bn = g0
	goto cD
cE:
	cO = 0
	m.StepsLeft = b - 1
	g2 = Fn9443(m, bn, aK, bm, cO)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		goto cH
	}
	cP = g2
	goto cF
cG:
	cQ = cP
	goto n
a4:
	m.StepsLeft = b - 1
	Fn1840(m, c, Z)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		g = aL
		h = Z
		i = aa
		j = c
		k = r
		l = p
		n = d
		o = 15
		goto a
	}
	goto a5
a6:
	m.StepsLeft = b - 1
	hj = Fn1829(m, c)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		g = aL
		h = Z
		i = aa
		j = c
		k = r
		l = p
		n = d
		o = 16
		goto a
	}
	ab = hj
	goto a7
a8:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	hm = base.B2i32(cR&4 == 0)
	if cR&4 == 0 {
		N = hm
		I = ab
		O = aa
		P = r
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hn = base.B2i32(H == 2)
	if H == 2 {
		N = hn
		I = ab
		O = H
		P = r
		goto b
	}
	cS = H + 16
	ho = *(*int32)(unsafe.Add(a, uint32(H)+12))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if hp&32 != 0 {
		goto cI
	}
	cT = cS
cJ:
	aM = cT
	bq = H
	aN = ho
	goto a9
cI:
	hq = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = hq
	goto cJ
ba:
	m.StepsLeft = b - 1
	Fn1839(m, c, aM, aN)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		g = aM
		h = ab
		i = bq
		j = c
		k = aN
		l = p
		n = d
		o = 17
		goto a
	}
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	goto bd
be:
	m.G0 = q + 16
	m.StepsLeft = b
	return I
bg:
	hw = *(*int32)(unsafe.Add(a, _consts[5]))
	aO = hw
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn4979(m, aO, 25249116, 0)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		g = aO
		h = br
		i = bs
		j = c
		k = bt
		l = p
		n = d
		o = 18
		goto a
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	cV = 1
	hB = m.G1
	if hB == 2 {
		goto cK
	}
	aV = ac
	bv = cV
	bw = cV
cL:
	hJ = m.G1
	if hJ == 2 {
		goto cM
	}
	bx = 0
cN:
	hQ = m.G1
	cW = 0
	if base.B2i32(hQ == cW)|base.B2i32(bx == cW) != 0 {
		goto cO
	}
	by = aV
cP:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(bx == 1) != 0 {
		goto cQ
	}
cR:
	hV = m.G1
	if hV == 0 {
		goto cS
	}
cT:
	h5 = m.G1
	if h5 == 1 {
		g = aP
		h = aQ
		i = aR
		j = aS
		k = ac
		l = aT
		n = aU
		o = 19
		goto a
	}
	goto bm
cK:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 12
	hF = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = *(*int32)(unsafe.Add(a, uint32(bu)))
	hH = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	aV = hG
	bv = hH
	bw = hI
	goto cL
o:
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = cZ
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 4
	h1 = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = cY
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = bw
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 12
	goto cT
cM:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	bx = hP
	goto cN
cO:
	m.StepsLeft = b - 1
	hR = Fn10738(m, aV, bv, bw)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		cY = aV
		cZ = 0
		goto o
	}
	by = hR
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn5150(m, by)
	a = m.M
	b = m.StepsLeft
	cX = 1
	hU = m.G1
	if hU == cX {
		cY = by
		cZ = cX
		goto o
	}
	goto cR
cS:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2095(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, cv, cw, cx, cy, cz, aO, cA, cB, cC, bz, aP, aQ, cD, cE, cF int32
	var cG, cH, cI, cJ, c, cK, cL, p, cM, bA, cN, cO, j, cP, cQ, d int32
	var cR, cS, cT, cU, cV, cW, aR, cX, cY, cZ, aS, aT, af, c0, c1, c2 int32
	var c3, c4, c5, c6, aU, c7, bB, c8, c9, ag, da, bC, db, dc, bD, bE int32
	var dd, de, df, dg, dh, di, aV, dj, dk, dl, bF, bG, dm, q, dn, do int32
	var bH, dp, dq, dr, ds, dt, bI, du, dv, i, ah, dw, dx, dy, dz, dA int32
	var dB, dC, ai, dD, bJ, dE, bK, bL, dF, r, bM, aj, bN, dG, bO, dH int32
	var dI, dJ, bP, dK, dL, dM, dN, aW, dO, dP, dQ, aX, aY, dR, dS, dT int32
	var dU, dV, dW, bQ, dX, dY, dZ, d0, d1, d2, ak, d3, d4, d5, d6, d7 int32
	var d8, al, d9, ea, eb, ec, aZ, am, a0, a1, ed, ee, ef, eg, eh, ei int32
	var ej, a2, ek, bR, el, em, a3, en, bS, eo, bT, bU, ep, eq, er, es int32
	var et, eu, an, ev, ew, ex, ey, ez, eA, ao, eB, eC, eD, eE, eF, eG int32
	var ap, eH, eI, eJ, eK, a4, aq, a5, a6, eL, eM, eN, eO, eP, eQ, eR int32
	var a7, eS, bV, eT, eU, a8, eV, bW, eW, bX, bY, eX, eY, eZ, e0, e1 int32
	var e2, ar, e3, e4, e5, e6, e7, e8, s, e9, fa, fb, t, fc, fd, fe int32
	var ff, u, fg, fh, fi, n, fj, fk, fl, fm, as, fn, bZ, fo, fp, fq int32
	var fr, fs, at, ft, fu, fv, fw, a9, au, ba, bb, fx, fy, fz, fA, fB int32
	var fC, fD, bc, fE, b0, fF, fG, bd, fH, b1, fI, b2, b3, fJ, fK, fL int32
	var fM, fN, fO, av, fP, fQ, fR, fS, fT, fU, v, fV, fW, fX, w, fY int32
	var fZ, f0, f1, x, f2, f3, f4, y, f5, f6, f7, f8, z, f9, ga, gb int32
	var A, gc, gd, ge, gf, B, gg, gh, gi, C, gj, gk, gl, gm, D, gn int32
	var gp, gq, E, gr, b4, gs, gt, gu, F, gv, gw, gx, k, gy, gz, gA int32
	var gB, aw, gC, b5, gD, gE, gF, gG, gH, ax, gI, gJ, gK, gL, be, ay int32
	var bf, bg, gM, gN, gO, gP, gQ, gR, gS, bh, gT, b6, gU, gV, bi, gW int32
	var b7, gX, b8, b9, gY, gZ, g0, g1, g2, g3, az, g4, g5, g6, g7, g8 int32
	var g9, aA, ha, ca, hb, hc, hd, he, hf, aB, hg, hh, hi, hj, bj, aC int32
	var bk, bl, hk, hl, hm, hn, ho, hp, hq, bm, hr, cb, hs, ht, bn, hu int32
	var cc, hv, cd, ce, hw, hx, hy, hz, hA, hB, aD, hC, hD, hE, hF, hG int32
	var hH, G, hI, hJ, hK, H, hL, hM, hN, hO, I, hP, hQ, hR, J, hS int32
	var hT, hU, hV, K, hW, hX, hY, L, hZ, h0, h1, h2, N, h3, h4, h5 int32
	var O, h6, cf, h7, h8, h9, P, ia, ib, ic, Q, id, ie, ig, ih, R int32
	var ii, ij, ik, S, il, cg, im, in, io, T, ip, iq, ir, U, is, it int32
	var iu, iv, V, iw, ix, iy, W, iz, ch, iA, iB, iC, X, iD, iE, iF int32
	var Y, iG, ci, iH, iI, iJ, Z, iK, iL, iM, aa, iN, cj, iO, iP, iQ int32
	var ab, iR, iS, iT, l, iU, iV, iW, iX, aE, iY, ck, iZ, i0, i1, i2 int32
	var i3, aF, i4, i5, i6, i7, bo, aG, bp, bq, i8, i9, ja, jb, jc, jd int32
	var je, br, jf, cl, jg, jh, bs, ji, cm, jj, cn, co, jk, jl, jm, jn int32
	var jo, jp, aH, jq, jr, js, jt, ju, jv, aI, jw, jx, jy, jz, jA, jB int32
	var aJ, jC, jD, jE, jF, bt, aK, bu, bv, jG, jH, jI, jJ, jK, jL, jM int32
	var bw, jN, cp, jO, jP, bx, jQ, cq, jR, cr, cs, jS, jT, jU, jV, jW int32
	var jX, aL, jY, jZ, j0, j1, j2, j3, ac, j4, j5, j6, o, j7, j8, j9 int32
	var aM, ka, kb, ad, kc, kd, ke, aN, kf, kg, ct, cu, kh, ki, e, f int32
	var g, h, kj, kk, kl, km, kn, ko, by, kp, kq, kr int32
	ae = 0
	cv = m.G1
	if cv == 2 {
		goto v
	}
	bz = ae
	aP = ae
	aQ = ae
w:
	cD = m.G1
	if cD == 2 {
		goto x
	}
	c = ae
y:
	cK = m.G1
	if cK == 0 {
		goto z
	}
	p = bz
A:
	cM = m.G1
	bA = 0
	if base.B2i32(cM == bA)|base.B2i32(c == bA) != 0 {
		goto B
	}
	j = aP
C:
	cP = m.G1
	if cP == 0 {
		goto D
	}
	d = aQ
E:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(c == 1) != 0 {
		goto F
	}
	q = p
G:
	dn = m.G1
	if dn == 0 {
		goto H
	}
I:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(c == 2) != 0 {
		goto J
	}
K:
	d1 = m.G1
	if d1 == 0 {
		goto L
	}
	ak = q
M:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(c == 3) != 0 {
		goto N
	}
O:
	ez = m.G1
	if ez == 0 {
		goto P
	}
	ao = ak
Q:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(c == 4) != 0 {
		goto R
	}
S:
	e7 = m.G1
	if e7 == 0 {
		goto T
	}
	s = ao
U:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(c == 5) != 0 {
		goto V
	}
	t = j
W:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(c == 6) != 0 {
		goto X
	}
Y:
	fe = m.G1
	if fe == 0 {
		goto Z
	}
	u = s
aa:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(c == 7) != 0 {
		goto ab
	}
	n = t
ac:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(c == 8) != 0 {
		goto ad
	}
ae:
	fl = m.G1
	if fl == 0 {
		goto af
	}
	as = u
ag:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(c == 9) != 0 {
		goto ah
	}
ai:
	fT = m.G1
	if fT == 0 {
		goto aj
	}
	v = as
ak:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(c == 10) != 0 {
		goto al
	}
	w = n
am:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(c == 11) != 0 {
		goto an
	}
ao:
	f0 = m.G1
	if f0 == 0 {
		goto ap
	}
	x = v
aq:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(c == 12) != 0 {
		goto ar
	}
	y = w
as:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(c == 13) != 0 {
		goto at
	}
au:
	f7 = m.G1
	if f7 == 0 {
		goto av
	}
	z = x
aw:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(c == 14) != 0 {
		goto ax
	}
	A = y
ay:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(c == 15) != 0 {
		goto az
	}
aA:
	ge = m.G1
	if ge == 0 {
		goto aB
	}
	B = z
aC:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(c == 16) != 0 {
		goto aD
	}
	C = A
aE:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(c == 17) != 0 {
		goto aF
	}
aG:
	gl = m.G1
	if gl == 0 {
		goto aH
	}
	D = B
aI:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(c == 18) != 0 {
		goto aJ
	}
	E = C
aK:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(c == 19) != 0 {
		goto aL
	}
aM:
	gt = m.G1
	if gt == 0 {
		goto aN
	}
	F = D
aO:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(c == 20) != 0 {
		goto aP
	}
	k = E
aQ:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(c == 21) != 0 {
		goto aR
	}
aS:
	gA = m.G1
	if gA == 0 {
		goto aT
	}
	aw = F
aU:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(c == 22) != 0 {
		goto aV
	}
aW:
	g8 = m.G1
	if g8 == 0 {
		goto aX
	}
	aA = aw
aY:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(c == 23) != 0 {
		goto aZ
	}
a0:
	hG = m.G1
	if hG == 0 {
		goto a1
	}
	G = aA
a2:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(c == 24) != 0 {
		goto a3
	}
	H = k
a4:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(c == 25) != 0 {
		goto a5
	}
a6:
	hN = m.G1
	if hN == 0 {
		goto a7
	}
	I = G
a8:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(c == 26) != 0 {
		goto a9
	}
	J = H
ba:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(c == 27) != 0 {
		goto bb
	}
bc:
	hU = m.G1
	if hU == 0 {
		goto bd
	}
	K = I
be:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(c == 28) != 0 {
		goto bf
	}
	L = J
bg:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(c == 29) != 0 {
		goto bh
	}
bi:
	h1 = m.G1
	if h1 == 0 {
		goto bj
	}
	N = K
bk:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(c == 30) != 0 {
		goto bl
	}
	O = L
bm:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(c == 31) != 0 {
		goto bn
	}
bo:
	h8 = m.G1
	if h8 == 0 {
		goto bp
	}
	P = N
bq:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(c == 32) != 0 {
		goto br
	}
	Q = O
bs:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(c == 33) != 0 {
		goto bt
	}
bu:
	ig = m.G1
	if ig == 0 {
		goto bv
	}
	R = P
bw:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(c == 34) != 0 {
		goto bx
	}
	S = Q
by:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(c == 35) != 0 {
		goto bz
	}
bA:
	in = m.G1
	if in == 0 {
		goto bB
	}
	T = R
bC:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(c == 36) != 0 {
		goto bD
	}
	U = S
bE:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(c == 37) != 0 {
		goto bF
	}
bG:
	iu = m.G1
	if iu == 0 {
		goto bH
	}
	V = T
bI:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(c == 38) != 0 {
		goto bJ
	}
	W = U
bK:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(c == 39) != 0 {
		goto bL
	}
bM:
	iB = m.G1
	if iB == 0 {
		goto bN
	}
	X = V
bO:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(c == 40) != 0 {
		goto bP
	}
	Y = W
bQ:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(c == 41) != 0 {
		goto bR
	}
bS:
	iI = m.G1
	if iI == 0 {
		goto bT
	}
	Z = X
bU:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(c == 42) != 0 {
		goto bV
	}
	aa = Y
bW:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(c == 43) != 0 {
		goto bX
	}
bY:
	iP = m.G1
	if iP == 0 {
		goto bZ
	}
	ab = Z
b0:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(c == 44) != 0 {
		goto b1
	}
	l = aa
b2:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(c == 45) != 0 {
		goto b3
	}
b4:
	iW = m.G1
	if iW == 0 {
		goto b5
	}
	aE = ab
b6:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(c == 46) != 0 {
		goto b7
	}
b8:
	ju = m.G1
	if ju == 0 {
		goto b9
	}
	aI = aE
ca:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(c == 47) != 0 {
		goto cb
	}
cc:
	j2 = m.G1
	if j2 == 0 {
		goto cd
	}
	ac = aI
ce:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(c == 48) != 0 {
		goto cf
	}
	o = l
cg:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(c == 49) != 0 {
		goto ch
	}
ci:
	j9 = m.G1
	if j9 == 0 {
		goto cj
	}
	aM = ac
ck:
	ka = m.G1
	if ka == 0 {
		goto cl
	}
	ad = aM
cm:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(c == 50) != 0 {
		goto cn
	}
	aN = o
co:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(c == 51) != 0 {
		goto cp
	}
cq:
	ct = ad
	cu = aN
cr:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(c == 52) != 0 {
		goto cs
	}
d:
	m.StepsLeft = b
	return
v:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 12
	cz = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(aO)))
	cB = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	bz = cA
	aP = cC
	aQ = cB
	goto w
a:
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = h
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 4
	ko = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(by))) = e
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = g
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr + 12
	m.StepsLeft = b
	return
x:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	c = cJ
	goto y
z:
	cL = *(*int32)(unsafe.Add(a, _consts[6]))
	p = cL
	goto A
B:
	m.StepsLeft = b - 1
	cN = Fn9884(m, 25263434, 8)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		e = p
		f = aP
		g = aQ
		h = 0
		goto a
	}
	j = cN
	goto C
D:
	cQ = *(*int32)(unsafe.Add(a, _consts[7]))
	d = cQ
	goto E
F:
	cS = m.G1
	if cS == 2 {
		goto ct
	}
	aS = p
	aT = j
	af = d
cu:
	c0 = m.G1
	if c0 == 2 {
		goto cv
	}
	aU = 0
cw:
	c7 = m.G1
	bB = 0
	if base.B2i32(c7 == bB)|base.B2i32(aU == bB) != 0 {
		goto cx
	}
	ag = af
cy:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(aU == 1) != 0 {
		goto cz
	}
cA:
	dc = m.G1
	if dc == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bG = 1
	dm = m.G1
	if dm == bG {
		e = p
		f = j
		g = d
		h = bG
		goto a
	}
	q = bF
	goto G
ct:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 12
	cW = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(aR)))
	cY = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	aS = cX
	aT = cY
	af = cZ
	goto cu
f:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bE
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aS
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = bD
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 12
	bF = 0
	goto e
cv:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	aU = c6
	goto cw
cx:
	m.StepsLeft = b - 1
	c8 = Fn4334(m, aS, aT, af)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		bD = af
		bE = 0
		goto f
	}
	ag = c8
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn11009(m, ag)
	a = m.M
	b = m.StepsLeft
	bC = 1
	db = m.G1
	if db == bC {
		bD = ag
		bE = bC
		goto f
	}
	goto cA
cB:
	bF = ag
	goto e
H:
	*(*int32)(unsafe.Add(a, _consts[8])) = q
	goto I
J:
	bH = 0
	dp = m.G1
	if dp == 2 {
		goto cC
	}
	i = q
	ah = 1297
cD:
	dw = m.G1
	if dw == 2 {
		goto cE
	}
	ai = bH
cF:
	dD = m.G1
	if dD != 0 {
		goto cG
	}
	bJ = base.B2i32(i == 0)
cH:
	dE = m.G1
	if dE == 0 {
		goto cI
	}
cJ:
	dG = m.G1
	bO = 0
	if base.B2i32(dG == bO)|base.B2i32(ai == bO) != 0 {
		goto cK
	}
cL:
	dI = m.G1
	if dI == 0 {
		goto g
	}
b:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(ai == 1) != 0 {
		goto cM
	}
cN:
	dL = m.G1
	if dL == 0 {
		goto cO
	}
cP:
	dM = m.G1
	if dM == 0 {
		goto cQ
	}
	aW = i
cR:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(ai == 2) != 0 {
		goto cS
	}
cT:
	dQ = m.G1
	if dQ == 0 {
		goto cU
	}
g:
	d0 = m.G1
	if d0 == 1 {
		e = q
		f = j
		g = d
		h = 2
		goto a
	}
	goto K
cC:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 8
	dt = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(bI)))
	dv = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	i = du
	ah = dv
	goto cD
c:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = aY
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aX
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = ah
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 8
	goto g
cE:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	ai = dC
	goto cF
cG:
	bJ = bH
	goto cH
cI:
	if bJ != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if bK&31 != 2 {
		goto b
	}
	bL = 8194
	if bK&bL == bL {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(i+68))) = ah
	dF = *(*int32)(unsafe.Add(a, uint32(i)))
	r = dF
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = r | 131072
	if r != bM {
		goto cW
	}
cX:
	goto cJ
cW:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if r == aj {
		goto cY
	}
	bN = aj
cZ:
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if aj != r {
		r = aj
		goto cV
	}
	goto cX
cY:
	bN = bM
	goto cZ
cK:
	m.StepsLeft = b - 1
	Fn4303(m, i, 4952, ah)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		aX = i
		aY = 0
		goto c
	}
	goto cL
cM:
	m.StepsLeft = b - 1
	Fn4982(m, i, 2)
	a = m.M
	b = m.StepsLeft
	bP = 1
	dK = m.G1
	if dK == bP {
		aX = i
		aY = bP
		goto c
	}
	goto cN
cO:
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	dN = *(*int32)(unsafe.Add(a, _consts[9]))
	aW = dN
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn4979(m, aW, 25192651, 0)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		aX = aW
		aY = 2
		goto c
	}
	goto cT
cU:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	d2 = *(*int32)(unsafe.Add(a, _consts[8]))
	ak = d2
	goto M
N:
	d4 = m.G1
	if d4 == 2 {
		goto c0
	}
	aZ = ak
	am = 25338326
	a0 = 1298
	a1 = 3
c1:
	ed = m.G1
	if ed == 2 {
		goto c2
	}
	a2 = 0
c3:
	ek = m.G1
	bR = 0
	if base.B2i32(ek == bR)|base.B2i32(a2 == bR) != 0 {
		goto c4
	}
	a3 = am
c5:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(a2 == 1) != 0 {
		goto c6
	}
h:
	ey = m.G1
	if ey == 1 {
		e = ak
		f = j
		g = d
		h = 3
		goto a
	}
	goto O
c0:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 16
	d8 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(al)))
	ea = *(*int32)(unsafe.Add(a, uint32(al)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(al)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(al)+12))
	aZ = d9
	am = ea
	a0 = eb
	a1 = ec
	goto c1
i:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = bU
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aZ
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a1
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 16
	goto h
c2:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	a2 = ej
	goto c3
c4:
	m.StepsLeft = b - 1
	el = Fn9885(m, am)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		bT = am
		bU = 0
		goto i
	}
	a3 = el
	goto c5
c6:
	m.StepsLeft = b - 1
	Fn10852(m, aZ, a3, a0, a1, 2)
	a = m.M
	b = m.StepsLeft
	bS = 1
	eo = m.G1
	if eo == bS {
		bT = a3
		bU = bS
		goto i
	}
	goto h
P:
	eA = *(*int32)(unsafe.Add(a, _consts[8]))
	ao = eA
	goto Q
R:
	eC = m.G1
	if eC == 2 {
		goto c7
	}
	a4 = ao
	aq = 25336832
	a5 = 1299
	a6 = 1
c8:
	eL = m.G1
	if eL == 2 {
		goto c9
	}
	a7 = 0
da:
	eS = m.G1
	bV = 0
	if base.B2i32(eS == bV)|base.B2i32(a7 == bV) != 0 {
		goto db
	}
	a8 = aq
dc:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(a7 == 1) != 0 {
		goto dd
	}
j:
	e6 = m.G1
	if e6 == 1 {
		e = ao
		f = j
		g = d
		h = 4
		goto a
	}
	goto S
c7:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 16
	eG = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(ap)))
	eI = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	a4 = eH
	aq = eI
	a5 = eJ
	a6 = eK
	goto c8
k:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = bY
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = a4
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a6
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 16
	goto j
c9:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	a7 = eR
	goto da
db:
	m.StepsLeft = b - 1
	eT = Fn9885(m, aq)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		bX = aq
		bY = 0
		goto k
	}
	a8 = eT
	goto dc
dd:
	m.StepsLeft = b - 1
	Fn10852(m, a4, a8, a5, a6, 2)
	a = m.M
	b = m.StepsLeft
	bW = 1
	eW = m.G1
	if eW == bW {
		bX = a8
		bY = bW
		goto k
	}
	goto j
T:
	e8 = *(*int32)(unsafe.Add(a, _consts[8]))
	s = e8
	goto U
V:
	m.StepsLeft = b - 1
	fa = Fn9884(m, 25231734, 9)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		e = s
		f = j
		g = d
		h = 5
		goto a
	}
	t = fa
	goto W
X:
	m.StepsLeft = b - 1
	Fn4381(m, s, t, 1300, 2)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		e = s
		f = t
		g = d
		h = 6
		goto a
	}
	goto Y
Z:
	ff = *(*int32)(unsafe.Add(a, _consts[8]))
	u = ff
	goto aa
ab:
	m.StepsLeft = b - 1
	fh = Fn9884(m, 25262116, 5)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		e = u
		f = t
		g = d
		h = 7
		goto a
	}
	n = fh
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn4381(m, u, n, 1301, 0)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		e = u
		f = n
		g = d
		h = 8
		goto a
	}
	goto ae
af:
	fm = *(*int32)(unsafe.Add(a, _consts[8]))
	as = fm
	goto ag
ah:
	bZ = 0
	fo = m.G1
	if fo == 2 {
		goto de
	}
	a9 = as
	au = 25281192
	ba = 1302
	bb = bZ
df:
	fx = m.G1
	if fx == 2 {
		goto dg
	}
	bc = bZ
dh:
	fE = m.G1
	b0 = 0
	if base.B2i32(fE == b0)|base.B2i32(bc == b0) != 0 {
		goto di
	}
	bd = au
dj:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(bc == 1) != 0 {
		goto dk
	}
l:
	fS = m.G1
	if fS == 1 {
		e = as
		f = n
		g = d
		h = 9
		goto a
	}
	goto ai
de:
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
	a9 = ft
	au = fu
	ba = fv
	bb = fw
	goto df
m:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = b3
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(av))) = a9
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bb
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 16
	goto l
dg:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	bc = fD
	goto dh
di:
	m.StepsLeft = b - 1
	fF = Fn9885(m, au)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		b2 = au
		b3 = 0
		goto m
	}
	bd = fF
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn10852(m, a9, bd, ba, bb, 2)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	fI = m.G1
	if fI == b1 {
		b2 = bd
		b3 = b1
		goto m
	}
	goto l
aj:
	fU = *(*int32)(unsafe.Add(a, _consts[8]))
	v = fU
	goto ak
al:
	m.StepsLeft = b - 1
	fW = Fn9884(m, 25329880, 7)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		e = v
		f = n
		g = d
		h = 10
		goto a
	}
	w = fW
	goto am
an:
	m.StepsLeft = b - 1
	Fn4381(m, v, w, 1303, 0)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		e = v
		f = w
		g = d
		h = 11
		goto a
	}
	goto ao
ap:
	f1 = *(*int32)(unsafe.Add(a, _consts[8]))
	x = f1
	goto aq
ar:
	m.StepsLeft = b - 1
	f3 = Fn9884(m, 25198967, 13)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		e = x
		f = w
		g = d
		h = 12
		goto a
	}
	y = f3
	goto as
at:
	m.StepsLeft = b - 1
	Fn4381(m, x, y, 1304, 0)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		e = x
		f = y
		g = d
		h = 13
		goto a
	}
	goto au
av:
	f8 = *(*int32)(unsafe.Add(a, _consts[8]))
	z = f8
	goto aw
ax:
	m.StepsLeft = b - 1
	ga = Fn9884(m, 25280263, 5)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		e = z
		f = y
		g = d
		h = 14
		goto a
	}
	A = ga
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4381(m, z, A, 1305, -1)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		e = z
		f = A
		g = d
		h = 15
		goto a
	}
	goto aA
aB:
	gf = *(*int32)(unsafe.Add(a, _consts[8]))
	B = gf
	goto aC
aD:
	m.StepsLeft = b - 1
	gh = Fn9884(m, 25284967, 18)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		e = B
		f = A
		g = d
		h = 16
		goto a
	}
	C = gh
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4381(m, B, C, 1306, 0)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		e = B
		f = C
		g = d
		h = 17
		goto a
	}
	goto aG
aH:
	gm = *(*int32)(unsafe.Add(a, _consts[8]))
	D = gm
	goto aI
aJ:
	m.StepsLeft = b - 1
	gp = Fn9884(m, 25229825, 15)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		e = D
		f = C
		g = d
		h = 18
		goto a
	}
	E = gp
	goto aK
aL:
	b4 = 1
	m.StepsLeft = b - 1
	Fn4381(m, D, E, 1307, b4)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == b4 {
		e = D
		f = E
		g = d
		h = 19
		goto a
	}
	goto aM
aN:
	gu = *(*int32)(unsafe.Add(a, _consts[8]))
	F = gu
	goto aO
aP:
	m.StepsLeft = b - 1
	gw = Fn9884(m, 25197013, 26)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		e = F
		f = E
		g = d
		h = 20
		goto a
	}
	k = gw
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn4381(m, F, k, 1308, 2)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		e = F
		f = k
		g = d
		h = 21
		goto a
	}
	goto aS
aT:
	gB = *(*int32)(unsafe.Add(a, _consts[8]))
	aw = gB
	goto aU
aV:
	b5 = 2
	gD = m.G1
	if gD == b5 {
		goto dl
	}
	be = aw
	ay = 25338353
	bf = 1309
	bg = b5
dm:
	gM = m.G1
	if gM == 2 {
		goto dn
	}
	bh = 0
do:
	gT = m.G1
	b6 = 0
	if base.B2i32(gT == b6)|base.B2i32(bh == b6) != 0 {
		goto dp
	}
	bi = ay
dq:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(bh == 1) != 0 {
		goto dr
	}
n:
	g7 = m.G1
	if g7 == 1 {
		e = aw
		f = k
		g = d
		h = 22
		goto a
	}
	goto aW
dl:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 16
	gH = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(ax)))
	gJ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	be = gI
	ay = gJ
	bf = gK
	bg = gL
	goto dm
o:
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = b9
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 4
	g3 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(az))) = be
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bg
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 16
	goto n
dn:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	bh = gS
	goto do
dp:
	m.StepsLeft = b - 1
	gU = Fn9885(m, ay)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		b8 = ay
		b9 = 0
		goto o
	}
	bi = gU
	goto dq
dr:
	m.StepsLeft = b - 1
	Fn10852(m, be, bi, bf, bg, 2)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	gX = m.G1
	if gX == b7 {
		b8 = bi
		b9 = b7
		goto o
	}
	goto n
aX:
	g9 = *(*int32)(unsafe.Add(a, _consts[8]))
	aA = g9
	goto aY
aZ:
	ca = 0
	hb = m.G1
	if hb == 2 {
		goto ds
	}
	bj = aA
	aC = 25275217
	bk = 1310
	bl = ca
dt:
	hk = m.G1
	if hk == 2 {
		goto du
	}
	bm = ca
dv:
	hr = m.G1
	cb = 0
	if base.B2i32(hr == cb)|base.B2i32(bm == cb) != 0 {
		goto dw
	}
	bn = aC
dx:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(bm == 1) != 0 {
		goto dy
	}
p:
	hF = m.G1
	if hF == 1 {
		e = aA
		f = k
		g = d
		h = 23
		goto a
	}
	goto a0
ds:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 16
	hf = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = *(*int32)(unsafe.Add(a, uint32(aB)))
	hh = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	bj = hg
	aC = hh
	bk = hi
	bl = hj
	goto dt
q:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = ce
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bj
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bl
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 16
	goto p
du:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 4
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	bm = hq
	goto dv
dw:
	m.StepsLeft = b - 1
	hs = Fn9885(m, aC)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		cd = aC
		ce = 0
		goto q
	}
	bn = hs
	goto dx
dy:
	m.StepsLeft = b - 1
	Fn10852(m, bj, bn, bk, bl, 2)
	a = m.M
	b = m.StepsLeft
	cc = 1
	hv = m.G1
	if hv == cc {
		cd = bn
		ce = cc
		goto q
	}
	goto p
a1:
	hH = *(*int32)(unsafe.Add(a, _consts[8]))
	G = hH
	goto a2
a3:
	m.StepsLeft = b - 1
	hJ = Fn9884(m, 25176928, 9)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		e = G
		f = k
		g = d
		h = 24
		goto a
	}
	H = hJ
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn4381(m, G, H, 1311, 0)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		e = G
		f = H
		g = d
		h = 25
		goto a
	}
	goto a6
a7:
	hO = *(*int32)(unsafe.Add(a, _consts[8]))
	I = hO
	goto a8
a9:
	m.StepsLeft = b - 1
	hQ = Fn9884(m, 25247891, 6)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		e = I
		f = H
		g = d
		h = 26
		goto a
	}
	J = hQ
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn4381(m, I, J, 1312, 0)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		e = I
		f = J
		g = d
		h = 27
		goto a
	}
	goto bc
bd:
	hV = *(*int32)(unsafe.Add(a, _consts[8]))
	K = hV
	goto be
bf:
	m.StepsLeft = b - 1
	hX = Fn9884(m, 25275386, 7)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		e = K
		f = J
		g = d
		h = 28
		goto a
	}
	L = hX
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn4381(m, K, L, 1313, 0)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		e = K
		f = L
		g = d
		h = 29
		goto a
	}
	goto bi
bj:
	h2 = *(*int32)(unsafe.Add(a, _consts[8]))
	N = h2
	goto bk
bl:
	m.StepsLeft = b - 1
	h4 = Fn9884(m, 25329383, 9)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
		e = N
		f = L
		g = d
		h = 30
		goto a
	}
	O = h4
	goto bm
bn:
	cf = 1
	m.StepsLeft = b - 1
	Fn4381(m, N, O, 1314, cf)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == cf {
		e = N
		f = O
		g = d
		h = 31
		goto a
	}
	goto bo
bp:
	h9 = *(*int32)(unsafe.Add(a, _consts[8]))
	P = h9
	goto bq
br:
	m.StepsLeft = b - 1
	ib = Fn9884(m, 25198973, 7)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		e = P
		f = O
		g = d
		h = 32
		goto a
	}
	Q = ib
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn4381(m, P, Q, 1315, 0)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		e = P
		f = Q
		g = d
		h = 33
		goto a
	}
	goto bu
bv:
	ih = *(*int32)(unsafe.Add(a, _consts[8]))
	R = ih
	goto bw
bx:
	m.StepsLeft = b - 1
	ij = Fn9884(m, 25331933, 11)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		e = R
		f = Q
		g = d
		h = 34
		goto a
	}
	S = ij
	goto by
bz:
	cg = 1
	m.StepsLeft = b - 1
	Fn4381(m, R, S, 1316, cg)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == cg {
		e = R
		f = S
		g = d
		h = 35
		goto a
	}
	goto bA
bB:
	io = *(*int32)(unsafe.Add(a, _consts[8]))
	T = io
	goto bC
bD:
	m.StepsLeft = b - 1
	iq = Fn9884(m, 25217479, 12)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		e = T
		f = S
		g = d
		h = 36
		goto a
	}
	U = iq
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn4381(m, T, U, 1317, -1)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		e = T
		f = U
		g = d
		h = 37
		goto a
	}
	goto bG
bH:
	iv = *(*int32)(unsafe.Add(a, _consts[8]))
	V = iv
	goto bI
bJ:
	m.StepsLeft = b - 1
	ix = Fn9884(m, 25331759, 13)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		e = V
		f = U
		g = d
		h = 38
		goto a
	}
	W = ix
	goto bK
bL:
	ch = 1
	m.StepsLeft = b - 1
	Fn4381(m, V, W, 1318, ch)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == ch {
		e = V
		f = W
		g = d
		h = 39
		goto a
	}
	goto bM
bN:
	iC = *(*int32)(unsafe.Add(a, _consts[8]))
	X = iC
	goto bO
bP:
	m.StepsLeft = b - 1
	iE = Fn9884(m, 25331773, 18)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		e = X
		f = W
		g = d
		h = 40
		goto a
	}
	Y = iE
	goto bQ
bR:
	ci = 1
	m.StepsLeft = b - 1
	Fn4381(m, X, Y, 1319, ci)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == ci {
		e = X
		f = Y
		g = d
		h = 41
		goto a
	}
	goto bS
bT:
	iJ = *(*int32)(unsafe.Add(a, _consts[8]))
	Z = iJ
	goto bU
bV:
	m.StepsLeft = b - 1
	iL = Fn9884(m, 25331910, 22)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		e = Z
		f = Y
		g = d
		h = 42
		goto a
	}
	aa = iL
	goto bW
bX:
	cj = 1
	m.StepsLeft = b - 1
	Fn4381(m, Z, aa, 1320, cj)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == cj {
		e = Z
		f = aa
		g = d
		h = 43
		goto a
	}
	goto bY
bZ:
	iQ = *(*int32)(unsafe.Add(a, _consts[8]))
	ab = iQ
	goto b0
b1:
	m.StepsLeft = b - 1
	iS = Fn9884(m, 25329286, 19)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		e = ab
		f = aa
		g = d
		h = 44
		goto a
	}
	l = iS
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn4381(m, ab, l, 1321, 0)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		e = ab
		f = l
		g = d
		h = 45
		goto a
	}
	goto b4
b5:
	iX = *(*int32)(unsafe.Add(a, _consts[8]))
	aE = iX
	goto b6
b7:
	ck = 2
	iZ = m.G1
	if iZ == ck {
		goto dz
	}
	bo = aE
	aG = 25247540
	bp = 1322
	bq = ck
dA:
	i8 = m.G1
	if i8 == 2 {
		goto dB
	}
	br = 0
dC:
	jf = m.G1
	cl = 0
	if base.B2i32(jf == cl)|base.B2i32(br == cl) != 0 {
		goto dD
	}
	bs = aG
dE:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(br == 1) != 0 {
		goto dF
	}
r:
	jt = m.G1
	if jt == 1 {
		e = aE
		f = l
		g = d
		h = 46
		goto a
	}
	goto b8
dz:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 16
	i3 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(i3)))
	i4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	i5 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	i7 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	bo = i4
	aG = i5
	bp = i6
	bq = i7
	goto dA
s:
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = co
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 4
	jp = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bo
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bq
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 16
	goto r
dB:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 4
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	br = je
	goto dC
dD:
	m.StepsLeft = b - 1
	jg = Fn9885(m, aG)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		cn = aG
		co = 0
		goto s
	}
	bs = jg
	goto dE
dF:
	m.StepsLeft = b - 1
	Fn10852(m, bo, bs, bp, bq, 2)
	a = m.M
	b = m.StepsLeft
	cm = 1
	jj = m.G1
	if jj == cm {
		cn = bs
		co = cm
		goto s
	}
	goto r
b9:
	jv = *(*int32)(unsafe.Add(a, _consts[8]))
	aI = jv
	goto ca
cb:
	jx = m.G1
	if jx == 2 {
		goto dG
	}
	bt = aI
	aK = 25267019
	bu = 1323
	bv = 1
dH:
	jG = m.G1
	if jG == 2 {
		goto dI
	}
	bw = 0
dJ:
	jN = m.G1
	cp = 0
	if base.B2i32(jN == cp)|base.B2i32(bw == cp) != 0 {
		goto dK
	}
	bx = aK
dL:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(bw == 1) != 0 {
		goto dM
	}
t:
	j1 = m.G1
	if j1 == 1 {
		e = aI
		f = l
		g = d
		h = 47
		goto a
	}
	goto cc
dG:
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA - 16
	jB = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(jB)))
	jC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	jD = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	jF = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	bt = jC
	aK = jD
	bu = jE
	bv = jF
	goto dH
u:
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = cs
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW + 4
	jX = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bt
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bv
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + 16
	goto t
dI:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 4
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	bw = jM
	goto dJ
dK:
	m.StepsLeft = b - 1
	jO = Fn9885(m, aK)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == 1 {
		cr = aK
		cs = 0
		goto u
	}
	bx = jO
	goto dL
dM:
	m.StepsLeft = b - 1
	Fn10852(m, bt, bx, bu, bv, 2)
	a = m.M
	b = m.StepsLeft
	cq = 1
	jR = m.G1
	if jR == cq {
		cr = bx
		cs = cq
		goto u
	}
	goto t
cd:
	j3 = *(*int32)(unsafe.Add(a, _consts[8]))
	ac = j3
	goto ce
cf:
	m.StepsLeft = b - 1
	j5 = Fn9884(m, 25254858, 9)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		e = ac
		f = l
		g = d
		h = 48
		goto a
	}
	o = j5
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn4381(m, ac, o, 1324, -1)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		e = ac
		f = o
		g = d
		h = 49
		goto a
	}
	goto ci
cj:
	aM = 0
	goto ck
cl:
	if aM != 0 {
		ct = aM
		cu = o
		goto cr
	}
	kb = *(*int32)(unsafe.Add(a, _consts[8]))
	ad = kb
	goto cm
cn:
	m.StepsLeft = b - 1
	kd = Fn9884(m, 25254856, 11)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		e = ad
		f = o
		g = d
		h = 50
		goto a
	}
	aN = kd
	goto co
cp:
	m.StepsLeft = b - 1
	Fn4381(m, ad, aN, 1325, -1)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		e = ad
		f = aN
		g = d
		h = 51
		goto a
	}
	goto cq
cs:
	m.StepsLeft = b - 1
	Fn2075(m)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		e = ct
		f = cu
		g = d
		h = 52
		goto a
	}
	goto d
	goto d
}
func Fn2150(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, cd, ce, cf, cg, ch, ax, ci, cj, ck, bo, ay, az, cl, cm, cn int32
	var co, cp, cq, cr, c, cs, ct, l, cu, bp, cv, cw, i, cx, cy, d int32
	var cz, cA, cB, cC, cD, cE, aA, cF, cG, cH, aB, aC, X, cI, cJ, cK int32
	var cL, cM, cN, cO, aD, cP, bq, cQ, cR, Y, cS, br, cT, cU, bs, bt int32
	var cV, cW, cX, cY, cZ, c0, aE, c1, c2, c3, bu, bv, c4, Z, c5, c6 int32
	var c7, c8, aF, c9, bw, aG, da, db, dc, aH, dd, bx, aI, de, df, dg int32
	var aJ, dh, by, aK, di, dj, dk, aL, dl, bz, aM, dm, dn, do, aN, dp int32
	var bA, aO, dq, dr, ds, aP, dt, bB, aQ, du, dv, dw, aR, dx, bC, aS int32
	var dy, dz, dA, aT, dB, dC, dD, aa, dE, bD, dF, dG, dH, dI, dJ, bE int32
	var dK, dL, j, ab, dM, dN, dO, dP, dQ, dR, dS, ac, dT, bF, dU, bG int32
	var bH, dV, n, bI, ad, bJ, dW, bK, dX, dY, dZ, bL, d0, d1, d2, d3 int32
	var aU, d4, d5, d6, aV, aW, d7, d8, d9, ea, eb, ec, bM, ed, ee, ef int32
	var eg, eh, ei, o, ej, ek, el, p, em, en, eo, ep, q, eq, er, es int32
	var r, et, eu, ev, ew, s, ex, ey, ez, t, eA, eB, eC, eD, u, eE int32
	var eF, eG, v, eH, eI, eJ, eK, w, eL, eM, eN, x, eO, eP, eQ, eR int32
	var y, eS, eT, eU, z, eV, eW, eX, eY, A, eZ, e0, e1, B, e2, e3 int32
	var e4, e5, C, e6, e7, e8, D, e9, fa, fb, fc, E, fd, fe, ff, F int32
	var fg, fh, fi, fj, G, fk, fl, fm, H, fn, bN, fo, fp, fq, I, fr int32
	var fs, ft, J, fu, bO, fv, fw, fx, K, fy, fz, fA, L, fB, fC, fD int32
	var fE, N, fF, fG, fH, O, fI, fJ, fK, fL, P, fM, fN, fO, Q, fP int32
	var fQ, fR, fS, R, fT, fU, fV, S, fW, fX, fY, fZ, T, f0, f1, f2 int32
	var U, f3, bP, f4, f5, f6, V, f7, f8, f9, k, ga, gb, gc, gd, ae int32
	var ge, gf, gg, gh, gi, gj, af, gk, gl, gm, gn, aX, ag, aY, aZ, gp int32
	var gq, gr, gs, gt, gu, gv, a0, gw, bQ, gx, gy, a1, gz, bR, gA, bS int32
	var bT, gB, gC, gD, gE, gF, gG, ah, gH, gI, gJ, gK, gL, gM, ai, gN int32
	var bU, gO, gP, gQ, gR, gS, aj, gT, gU, gV, gW, a2, ak, a3, a4, gX int32
	var gY, gZ, g0, g1, g2, g3, a5, g4, bV, g5, g6, a6, g7, bW, g8, bX int32
	var bY, g9, ha, hb, hc, hd, he, al, hf, hg, hh, hi, hj, hk, am, hl int32
	var bZ, hm, hn, ho, hp, hq, an, hr, hs, ht, hu, a7, ao, a8, a9, hv int32
	var hw, hx, hy, hz, hA, hB, ba, hC, b0, hD, hE, bb, hF, b1, hG, b2 int32
	var b3, hH, hI, hJ, hK, hL, hM, ap, hN, hO, hP, hQ, hR, hS, aq, hT int32
	var b4, hU, hV, hW, hX, hY, ar, hZ, h0, h1, h2, bc, as, bd, be, h3 int32
	var h4, h5, h6, h7, h8, h9, bf, ia, b5, ib, ic, bg, id, b6, ie, b7 int32
	var b8, ig, ih, ii, ij, ik, il, at, im, in, io, ip, iq, ir, bh, is int32
	var it, iu, iv, iw, ix, au, iy, iz, iA, iB, bi, av, bj, bk, iC, iD int32
	var iE, iF, iG, iH, iI, bl, iJ, b9, iK, iL, bm, iM, ca, iN, cb, cc int32
	var iO, iP, iQ, iR, iS, iT, aw, iU, iV, iW, iX, e, f, g, h, iY int32
	var iZ, i0, i1, i2, i3, bn, i4, i5, i6 int32
	W = 0
	cd = m.G1
	if cd == 2 {
		goto q
	}
	bo = W
	ay = W
	az = W
r:
	cl = m.G1
	if cl == 2 {
		goto s
	}
	c = W
t:
	cs = m.G1
	if cs == 0 {
		goto u
	}
	l = bo
v:
	cu = m.G1
	bp = 0
	if base.B2i32(cu == bp)|base.B2i32(c == bp) != 0 {
		goto w
	}
	i = ay
x:
	cx = m.G1
	if cx == 0 {
		goto y
	}
	d = az
z:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(c == 1) != 0 {
		goto A
	}
	Z = l
B:
	c5 = m.G1
	if c5 == 0 {
		goto C
	}
D:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(c == 2) != 0 {
		goto E
	}
	aF = Z
F:
	c9 = m.G1
	if c9 == 0 {
		goto G
	}
	aG = aF
H:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(c == 3) != 0 {
		goto I
	}
	aH = aG
J:
	dd = m.G1
	if dd == 0 {
		goto K
	}
	aI = aH
L:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(c == 4) != 0 {
		goto M
	}
	aJ = aI
N:
	dh = m.G1
	if dh == 0 {
		goto O
	}
	aK = aJ
P:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(c == 5) != 0 {
		goto Q
	}
	aL = aK
R:
	dl = m.G1
	if dl == 0 {
		goto S
	}
	aM = aL
T:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(c == 6) != 0 {
		goto U
	}
	aN = aM
V:
	dp = m.G1
	if dp == 0 {
		goto W
	}
	aO = aN
X:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(c == 7) != 0 {
		goto Y
	}
	aP = aO
Z:
	dt = m.G1
	if dt == 0 {
		goto aa
	}
	aQ = aP
ab:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(c == 8) != 0 {
		goto ac
	}
	aR = aQ
ad:
	dx = m.G1
	if dx == 0 {
		goto ae
	}
	aS = aR
af:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(c == 9) != 0 {
		goto ag
	}
	aT = aS
ah:
	dB = m.G1
	if dB == 0 {
		goto ai
	}
	aa = aT
aj:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(c == 10) != 0 {
		goto ak
	}
al:
	eh = m.G1
	if eh == 0 {
		goto am
	}
	o = aa
an:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(c == 11) != 0 {
		goto ao
	}
	p = i
ap:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(c == 12) != 0 {
		goto aq
	}
ar:
	eo = m.G1
	if eo == 0 {
		goto as
	}
	q = o
at:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(c == 13) != 0 {
		goto au
	}
	r = p
av:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(c == 14) != 0 {
		goto aw
	}
ax:
	ev = m.G1
	if ev == 0 {
		goto ay
	}
	s = q
az:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(c == 15) != 0 {
		goto aA
	}
	t = r
aB:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(c == 16) != 0 {
		goto aC
	}
aD:
	eC = m.G1
	if eC == 0 {
		goto aE
	}
	u = s
aF:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(c == 17) != 0 {
		goto aG
	}
	v = t
aH:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(c == 18) != 0 {
		goto aI
	}
aJ:
	eJ = m.G1
	if eJ == 0 {
		goto aK
	}
	w = u
aL:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(c == 19) != 0 {
		goto aM
	}
	x = v
aN:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(c == 20) != 0 {
		goto aO
	}
aP:
	eQ = m.G1
	if eQ == 0 {
		goto aQ
	}
	y = w
aR:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(c == 21) != 0 {
		goto aS
	}
	z = x
aT:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(c == 22) != 0 {
		goto aU
	}
aV:
	eX = m.G1
	if eX == 0 {
		goto aW
	}
	A = y
aX:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(c == 23) != 0 {
		goto aY
	}
	B = z
aZ:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(c == 24) != 0 {
		goto a0
	}
a1:
	e4 = m.G1
	if e4 == 0 {
		goto a2
	}
	C = A
a3:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(c == 25) != 0 {
		goto a4
	}
	D = B
a5:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(c == 26) != 0 {
		goto a6
	}
a7:
	fb = m.G1
	if fb == 0 {
		goto a8
	}
	E = C
a9:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(c == 27) != 0 {
		goto ba
	}
	F = D
bb:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(c == 28) != 0 {
		goto bc
	}
bd:
	fi = m.G1
	if fi == 0 {
		goto be
	}
	G = E
bf:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(c == 29) != 0 {
		goto bg
	}
	H = F
bh:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(c == 30) != 0 {
		goto bi
	}
bj:
	fp = m.G1
	if fp == 0 {
		goto bk
	}
	I = G
bl:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(c == 31) != 0 {
		goto bm
	}
	J = H
bn:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(c == 32) != 0 {
		goto bo
	}
bp:
	fw = m.G1
	if fw == 0 {
		goto bq
	}
	K = I
br:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(c == 33) != 0 {
		goto bs
	}
	L = J
bt:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(c == 34) != 0 {
		goto bu
	}
bv:
	fD = m.G1
	if fD == 0 {
		goto bw
	}
	N = K
bx:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(c == 35) != 0 {
		goto by
	}
	O = L
bz:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(c == 36) != 0 {
		goto bA
	}
bB:
	fK = m.G1
	if fK == 0 {
		goto bC
	}
	P = N
bD:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(c == 37) != 0 {
		goto bE
	}
	Q = O
bF:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(c == 38) != 0 {
		goto bG
	}
bH:
	fR = m.G1
	if fR == 0 {
		goto bI
	}
	R = P
bJ:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(c == 39) != 0 {
		goto bK
	}
	S = Q
bL:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(c == 40) != 0 {
		goto bM
	}
bN:
	fY = m.G1
	if fY == 0 {
		goto bO
	}
	T = R
bP:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(c == 41) != 0 {
		goto bQ
	}
	U = S
bR:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(c == 42) != 0 {
		goto bS
	}
bT:
	f5 = m.G1
	if f5 == 0 {
		goto bU
	}
	V = T
bV:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(c == 43) != 0 {
		goto bW
	}
	k = U
bX:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(c == 44) != 0 {
		goto bY
	}
bZ:
	gc = m.G1
	if gc == 0 {
		goto b0
	}
	ae = V
b1:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(c == 45) != 0 {
		goto b2
	}
b3:
	gL = m.G1
	if gL == 0 {
		goto b4
	}
	ai = ae
b5:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(c == 46) != 0 {
		goto b6
	}
b7:
	hj = m.G1
	if hj == 0 {
		goto b8
	}
	am = ai
b9:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(c == 47) != 0 {
		goto ca
	}
cb:
	hR = m.G1
	if hR == 0 {
		goto cc
	}
	aq = am
cd:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(c == 48) != 0 {
		goto ce
	}
cf:
	iq = m.G1
	if iq == 0 {
		goto cg
	}
	bh = aq
ch:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(c == 49) != 0 {
		goto ci
	}
cj:
	m.StepsLeft = b
	return
q:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 12
	ch = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(ax)))
	cj = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bo = ci
	ay = ck
	az = cj
	goto r
a:
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = h
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 4
	i3 = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = e
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = g
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 12
	m.StepsLeft = b
	return
s:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	c = cr
	goto t
u:
	ct = *(*int32)(unsafe.Add(a, _consts[6]))
	l = ct
	goto v
w:
	m.StepsLeft = b - 1
	cv = Fn9884(m, 25181695, 9)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		e = l
		f = ay
		g = az
		h = 0
		goto a
	}
	i = cv
	goto x
y:
	cy = *(*int32)(unsafe.Add(a, _consts[7]))
	d = cy
	goto z
A:
	cA = m.G1
	if cA == 2 {
		goto ck
	}
	aB = l
	aC = i
	X = d
cl:
	cI = m.G1
	if cI == 2 {
		goto cm
	}
	aD = 0
cn:
	cP = m.G1
	bq = 0
	if base.B2i32(cP == bq)|base.B2i32(aD == bq) != 0 {
		goto co
	}
	Y = X
cp:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(aD == 1) != 0 {
		goto cq
	}
cr:
	cU = m.G1
	if cU == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bv = 1
	c4 = m.G1
	if c4 == bv {
		e = l
		f = i
		g = d
		h = bv
		goto a
	}
	Z = bu
	goto B
ck:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 12
	cE = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(aA)))
	cG = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	aB = cF
	aC = cG
	X = cH
	goto cl
f:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = bt
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aB
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bs
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 12
	bu = 0
	goto e
cm:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aD = cO
	goto cn
co:
	m.StepsLeft = b - 1
	cQ = Fn4334(m, aB, aC, X)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		bs = X
		bt = 0
		goto f
	}
	Y = cQ
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn11009(m, Y)
	a = m.M
	b = m.StepsLeft
	br = 1
	cT = m.G1
	if cT == br {
		bs = Y
		bt = br
		goto f
	}
	goto cr
cs:
	bu = Y
	goto e
C:
	*(*int32)(unsafe.Add(a, _consts[10])) = Z
	goto D
E:
	m.StepsLeft = b - 1
	c7 = Fn9884(m, 25194333, 14)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		e = Z
		f = i
		g = d
		h = 2
		goto a
	}
	aF = c7
	goto F
G:
	m.StepsLeft = b - 1
	bw = Fn9892(m, aF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = bw
	aG = bw
	goto H
I:
	m.StepsLeft = b - 1
	db = Fn9884(m, 25189067, 5)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		e = aG
		f = i
		g = d
		h = 3
		goto a
	}
	aH = db
	goto J
K:
	m.StepsLeft = b - 1
	bx = Fn9892(m, aH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[12])) = bx
	aI = bx
	goto L
M:
	m.StepsLeft = b - 1
	df = Fn9884(m, 25197135, 11)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		e = aI
		f = i
		g = d
		h = 4
		goto a
	}
	aJ = df
	goto N
O:
	m.StepsLeft = b - 1
	by = Fn9892(m, aJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[13])) = by
	aK = by
	goto P
Q:
	m.StepsLeft = b - 1
	dj = Fn9884(m, 25194348, 8)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		e = aK
		f = i
		g = d
		h = 5
		goto a
	}
	aL = dj
	goto R
S:
	m.StepsLeft = b - 1
	bz = Fn9892(m, aL)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = bz
	aM = bz
	goto T
U:
	m.StepsLeft = b - 1
	dn = Fn9884(m, 25197809, 10)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		e = aM
		f = i
		g = d
		h = 6
		goto a
	}
	aN = dn
	goto V
W:
	m.StepsLeft = b - 1
	bA = Fn9892(m, aN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[15])) = bA
	aO = bA
	goto X
Y:
	m.StepsLeft = b - 1
	dr = Fn9884(m, 25194528, 4)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		e = aO
		f = i
		g = d
		h = 7
		goto a
	}
	aP = dr
	goto Z
aa:
	m.StepsLeft = b - 1
	bB = Fn9892(m, aP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = bB
	aQ = bB
	goto ab
ac:
	m.StepsLeft = b - 1
	dv = Fn9884(m, 25197586, 13)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		e = aQ
		f = i
		g = d
		h = 8
		goto a
	}
	aR = dv
	goto ad
ae:
	m.StepsLeft = b - 1
	bC = Fn9892(m, aR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[17])) = bC
	aS = bC
	goto af
ag:
	m.StepsLeft = b - 1
	dz = Fn9884(m, 25190447, 11)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		e = aS
		f = i
		g = d
		h = 9
		goto a
	}
	aT = dz
	goto ah
ai:
	m.StepsLeft = b - 1
	dC = Fn9892(m, aT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = dC
	dD = *(*int32)(unsafe.Add(a, _consts[10]))
	aa = dD
	goto aj
ak:
	bD = 0
	dF = m.G1
	if dF == 2 {
		goto ct
	}
	j = aa
	ab = 1348
cu:
	dM = m.G1
	if dM == 2 {
		goto cv
	}
	ac = bD
cw:
	dT = m.G1
	if dT != 0 {
		goto cx
	}
	bF = base.B2i32(j == 0)
cy:
	dU = m.G1
	if dU == 0 {
		goto cz
	}
cA:
	dW = m.G1
	bK = 0
	if base.B2i32(dW == bK)|base.B2i32(ac == bK) != 0 {
		goto cB
	}
cC:
	dY = m.G1
	if dY == 0 {
		goto g
	}
b:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(ac == 1) != 0 {
		goto cD
	}
cE:
	d1 = m.G1
	if d1 == 0 {
		goto cF
	}
cG:
	d2 = m.G1
	if d2 == 0 {
		goto cH
	}
	aU = j
cI:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(ac == 2) != 0 {
		goto cJ
	}
cK:
	d6 = m.G1
	if d6 == 0 {
		goto cL
	}
g:
	eg = m.G1
	if eg == 1 {
		e = aa
		f = i
		g = d
		h = 10
		goto a
	}
	goto al
ct:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 8
	dJ = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(bE)))
	dL = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	j = dK
	ab = dL
	goto cu
c:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = aW
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aV
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = ab
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 8
	goto g
cv:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	ac = dS
	goto cw
cx:
	bF = bD
	goto cy
cz:
	if bF != 0 {
		goto b
	}
	if j&3 != 0 {
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if bG&31 != 2 {
		goto b
	}
	bH = 8194
	if bG&bH == bH {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(j+68))) = ab
	dV = *(*int32)(unsafe.Add(a, uint32(j)))
	n = dV
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = n | 131072
	if n != bI {
		goto cN
	}
cO:
	goto cA
cN:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if n == ad {
		goto cP
	}
	bJ = ad
cQ:
	*(*int32)(unsafe.Add(a, uint32(j))) = bJ
	if ad != n {
		n = ad
		goto cM
	}
	goto cO
cP:
	bJ = bI
	goto cQ
cB:
	m.StepsLeft = b - 1
	Fn4303(m, j, 4952, ab)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		aV = j
		aW = 0
		goto c
	}
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn4982(m, j, 2)
	a = m.M
	b = m.StepsLeft
	bL = 1
	d0 = m.G1
	if d0 == bL {
		aV = j
		aW = bL
		goto c
	}
	goto cE
cF:
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	d3 = *(*int32)(unsafe.Add(a, _consts[9]))
	aU = d3
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn4979(m, aU, 25192651, 0)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		aV = aU
		aW = 2
		goto c
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ei = *(*int32)(unsafe.Add(a, _consts[10]))
	o = ei
	goto an
ao:
	m.StepsLeft = b - 1
	ek = Fn9884(m, 25262116, 5)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		e = o
		f = i
		g = d
		h = 11
		goto a
	}
	p = ek
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4381(m, o, p, 1349, 0)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		e = o
		f = p
		g = d
		h = 12
		goto a
	}
	goto ar
as:
	ep = *(*int32)(unsafe.Add(a, _consts[10]))
	q = ep
	goto at
au:
	m.StepsLeft = b - 1
	er = Fn9884(m, 25329880, 7)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		e = q
		f = p
		g = d
		h = 13
		goto a
	}
	r = er
	goto av
aw:
	m.StepsLeft = b - 1
	Fn4381(m, q, r, 1350, 0)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		e = q
		f = r
		g = d
		h = 14
		goto a
	}
	goto ax
ay:
	ew = *(*int32)(unsafe.Add(a, _consts[10]))
	s = ew
	goto az
aA:
	m.StepsLeft = b - 1
	ey = Fn9884(m, 25237865, 10)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		e = s
		f = r
		g = d
		h = 15
		goto a
	}
	t = ey
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn4381(m, s, t, 1351, 2)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		e = s
		f = t
		g = d
		h = 16
		goto a
	}
	goto aD
aE:
	eD = *(*int32)(unsafe.Add(a, _consts[10]))
	u = eD
	goto aF
aG:
	m.StepsLeft = b - 1
	eF = Fn9884(m, 25374302, 6)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		e = u
		f = t
		g = d
		h = 17
		goto a
	}
	v = eF
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn4381(m, u, v, 1352, 0)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		e = u
		f = v
		g = d
		h = 18
		goto a
	}
	goto aJ
aK:
	eK = *(*int32)(unsafe.Add(a, _consts[10]))
	w = eK
	goto aL
aM:
	m.StepsLeft = b - 1
	eM = Fn9884(m, 25374400, 15)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		e = w
		f = v
		g = d
		h = 19
		goto a
	}
	x = eM
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn4381(m, w, x, 1353, 0)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		e = w
		f = x
		g = d
		h = 20
		goto a
	}
	goto aP
aQ:
	eR = *(*int32)(unsafe.Add(a, _consts[10]))
	y = eR
	goto aR
aS:
	m.StepsLeft = b - 1
	eT = Fn9884(m, 25222779, 4)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		e = y
		f = x
		g = d
		h = 21
		goto a
	}
	z = eT
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn4381(m, y, z, 1354, 0)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		e = y
		f = z
		g = d
		h = 22
		goto a
	}
	goto aV
aW:
	eY = *(*int32)(unsafe.Add(a, _consts[10]))
	A = eY
	goto aX
aY:
	m.StepsLeft = b - 1
	e0 = Fn9884(m, 25300500, 4)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		e = A
		f = z
		g = d
		h = 23
		goto a
	}
	B = e0
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn4381(m, A, B, 1355, 0)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		e = A
		f = B
		g = d
		h = 24
		goto a
	}
	goto a1
a2:
	e5 = *(*int32)(unsafe.Add(a, _consts[10]))
	C = e5
	goto a3
a4:
	m.StepsLeft = b - 1
	e7 = Fn9884(m, 25329480, 5)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		e = C
		f = B
		g = d
		h = 25
		goto a
	}
	D = e7
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn4381(m, C, D, 1356, 0)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		e = C
		f = D
		g = d
		h = 26
		goto a
	}
	goto a7
a8:
	fc = *(*int32)(unsafe.Add(a, _consts[10]))
	E = fc
	goto a9
ba:
	m.StepsLeft = b - 1
	fe = Fn9884(m, 25177437, 12)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		e = E
		f = D
		g = d
		h = 27
		goto a
	}
	F = fe
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn4381(m, E, F, 1357, 0)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		e = E
		f = F
		g = d
		h = 28
		goto a
	}
	goto bd
be:
	fj = *(*int32)(unsafe.Add(a, _consts[10]))
	G = fj
	goto bf
bg:
	m.StepsLeft = b - 1
	fl = Fn9884(m, 25267093, 11)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		e = G
		f = F
		g = d
		h = 29
		goto a
	}
	H = fl
	goto bh
bi:
	bN = 1
	m.StepsLeft = b - 1
	Fn4381(m, G, H, 1358, bN)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == bN {
		e = G
		f = H
		g = d
		h = 30
		goto a
	}
	goto bj
bk:
	fq = *(*int32)(unsafe.Add(a, _consts[10]))
	I = fq
	goto bl
bm:
	m.StepsLeft = b - 1
	fs = Fn9884(m, 25264659, 15)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		e = I
		f = H
		g = d
		h = 31
		goto a
	}
	J = fs
	goto bn
bo:
	bO = 1
	m.StepsLeft = b - 1
	Fn4381(m, I, J, 1359, bO)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == bO {
		e = I
		f = J
		g = d
		h = 32
		goto a
	}
	goto bp
bq:
	fx = *(*int32)(unsafe.Add(a, _consts[10]))
	K = fx
	goto br
bs:
	m.StepsLeft = b - 1
	fz = Fn9884(m, 25177389, 20)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		e = K
		f = J
		g = d
		h = 33
		goto a
	}
	L = fz
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn4381(m, K, L, 1360, 0)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		e = K
		f = L
		g = d
		h = 34
		goto a
	}
	goto bv
bw:
	fE = *(*int32)(unsafe.Add(a, _consts[10]))
	N = fE
	goto bx
by:
	m.StepsLeft = b - 1
	fG = Fn9884(m, 25196025, 12)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		e = N
		f = L
		g = d
		h = 35
		goto a
	}
	O = fG
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn4381(m, N, O, 1361, 0)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		e = N
		f = O
		g = d
		h = 36
		goto a
	}
	goto bB
bC:
	fL = *(*int32)(unsafe.Add(a, _consts[10]))
	P = fL
	goto bD
bE:
	m.StepsLeft = b - 1
	fN = Fn9884(m, 25238223, 3)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		e = P
		f = O
		g = d
		h = 37
		goto a
	}
	Q = fN
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn4381(m, P, Q, 1362, 0)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		e = P
		f = Q
		g = d
		h = 38
		goto a
	}
	goto bH
bI:
	fS = *(*int32)(unsafe.Add(a, _consts[10]))
	R = fS
	goto bJ
bK:
	m.StepsLeft = b - 1
	fU = Fn9884(m, 25238209, 12)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		e = R
		f = Q
		g = d
		h = 39
		goto a
	}
	S = fU
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn4381(m, R, S, 1363, 0)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		e = R
		f = S
		g = d
		h = 40
		goto a
	}
	goto bN
bO:
	fZ = *(*int32)(unsafe.Add(a, _consts[10]))
	T = fZ
	goto bP
bQ:
	m.StepsLeft = b - 1
	f1 = Fn9884(m, 25267240, 13)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		e = T
		f = S
		g = d
		h = 41
		goto a
	}
	U = f1
	goto bR
bS:
	bP = 1
	m.StepsLeft = b - 1
	Fn4381(m, T, U, 1364, bP)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == bP {
		e = T
		f = U
		g = d
		h = 42
		goto a
	}
	goto bT
bU:
	f6 = *(*int32)(unsafe.Add(a, _consts[10]))
	V = f6
	goto bV
bW:
	m.StepsLeft = b - 1
	f8 = Fn9884(m, 25288227, 7)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		e = V
		f = U
		g = d
		h = 43
		goto a
	}
	k = f8
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn4381(m, V, k, 1365, 0)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		e = V
		f = k
		g = d
		h = 44
		goto a
	}
	goto bZ
b0:
	gd = *(*int32)(unsafe.Add(a, _consts[10]))
	ae = gd
	goto b1
b2:
	gf = m.G1
	if gf == 2 {
		goto cR
	}
	aX = ae
	ag = 25288587
	aY = 1366
	aZ = 1
cS:
	gp = m.G1
	if gp == 2 {
		goto cT
	}
	a0 = 0
cU:
	gw = m.G1
	bQ = 0
	if base.B2i32(gw == bQ)|base.B2i32(a0 == bQ) != 0 {
		goto cV
	}
	a1 = ag
cW:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(a0 == 1) != 0 {
		goto cX
	}
h:
	gK = m.G1
	if gK == 1 {
		e = ae
		f = k
		g = d
		h = 45
		goto a
	}
	goto b3
cR:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 16
	gj = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = *(*int32)(unsafe.Add(a, uint32(af)))
	gl = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(af)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aX = gk
	ag = gl
	aY = gm
	aZ = gn
	goto cS
i:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = bT
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aX
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aZ
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 16
	goto h
cT:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 4
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	a0 = gv
	goto cU
cV:
	m.StepsLeft = b - 1
	gx = Fn9885(m, ag)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		bS = ag
		bT = 0
		goto i
	}
	a1 = gx
	goto cW
cX:
	m.StepsLeft = b - 1
	Fn10852(m, aX, a1, aY, aZ, 2)
	a = m.M
	b = m.StepsLeft
	bR = 1
	gA = m.G1
	if gA == bR {
		bS = a1
		bT = bR
		goto i
	}
	goto h
b4:
	gM = *(*int32)(unsafe.Add(a, _consts[10]))
	ai = gM
	goto b5
b6:
	bU = 2
	gO = m.G1
	if gO == bU {
		goto cY
	}
	a2 = ai
	ak = 25264587
	a3 = 1367
	a4 = bU
cZ:
	gX = m.G1
	if gX == 2 {
		goto c0
	}
	a5 = 0
c1:
	g4 = m.G1
	bV = 0
	if base.B2i32(g4 == bV)|base.B2i32(a5 == bV) != 0 {
		goto c2
	}
	a6 = ak
c3:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(a5 == 1) != 0 {
		goto c4
	}
j:
	hi = m.G1
	if hi == 1 {
		e = ai
		f = k
		g = d
		h = 46
		goto a
	}
	goto b7
cY:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 16
	gS = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = *(*int32)(unsafe.Add(a, uint32(aj)))
	gU = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	a2 = gT
	ak = gU
	a3 = gV
	a4 = gW
	goto cZ
k:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = bY
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a2
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a4
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 16
	goto j
c0:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	a5 = g3
	goto c1
c2:
	m.StepsLeft = b - 1
	g5 = Fn9885(m, ak)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		bX = ak
		bY = 0
		goto k
	}
	a6 = g5
	goto c3
c4:
	m.StepsLeft = b - 1
	Fn10852(m, a2, a6, a3, a4, 2)
	a = m.M
	b = m.StepsLeft
	bW = 1
	g8 = m.G1
	if g8 == bW {
		bX = a6
		bY = bW
		goto k
	}
	goto j
b8:
	hk = *(*int32)(unsafe.Add(a, _consts[10]))
	am = hk
	goto b9
ca:
	bZ = 0
	hm = m.G1
	if hm == 2 {
		goto c5
	}
	a7 = am
	ao = 25246843
	a8 = 1368
	a9 = bZ
c6:
	hv = m.G1
	if hv == 2 {
		goto c7
	}
	ba = bZ
c8:
	hC = m.G1
	b0 = 0
	if base.B2i32(hC == b0)|base.B2i32(ba == b0) != 0 {
		goto c9
	}
	bb = ao
da:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(ba == 1) != 0 {
		goto db
	}
l:
	hQ = m.G1
	if hQ == 1 {
		e = am
		f = k
		g = d
		h = 47
		goto a
	}
	goto cb
c5:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 16
	hq = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(an)))
	hs = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(an)+8))
	hu = *(*int32)(unsafe.Add(a, uint32(an)+12))
	a7 = hr
	ao = hs
	a8 = ht
	a9 = hu
	goto c6
m:
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = b3
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 4
	hM = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = a7
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = a9
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 16
	goto l
c7:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	ba = hB
	goto c8
c9:
	m.StepsLeft = b - 1
	hD = Fn9885(m, ao)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		b2 = ao
		b3 = 0
		goto m
	}
	bb = hD
	goto da
db:
	m.StepsLeft = b - 1
	Fn10852(m, a7, bb, a8, a9, 2)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	hG = m.G1
	if hG == b1 {
		b2 = bb
		b3 = b1
		goto m
	}
	goto l
cc:
	hS = *(*int32)(unsafe.Add(a, _consts[10]))
	aq = hS
	goto cd
ce:
	b4 = 0
	hU = m.G1
	if hU == 2 {
		goto dc
	}
	bc = aq
	as = 25246712
	bd = 1369
	be = b4
dd:
	h3 = m.G1
	if h3 == 2 {
		goto de
	}
	bf = b4
df:
	ia = m.G1
	b5 = 0
	if base.B2i32(ia == b5)|base.B2i32(bf == b5) != 0 {
		goto dg
	}
	bg = as
dh:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(bf == 1) != 0 {
		goto di
	}
n:
	ip = m.G1
	if ip == 1 {
		e = aq
		f = k
		g = d
		h = 48
		goto a
	}
	goto cf
dc:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 16
	hY = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(hY)))
	hZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	h0 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	h2 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	bc = hZ
	as = h0
	bd = h1
	be = h2
	goto dd
o:
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = b8
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 4
	il = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bc
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = be
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 16
	goto n
de:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 4
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	bf = h9
	goto df
dg:
	m.StepsLeft = b - 1
	ib = Fn9885(m, as)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		b7 = as
		b8 = 0
		goto o
	}
	bg = ib
	goto dh
di:
	m.StepsLeft = b - 1
	Fn10852(m, bc, bg, bd, be, 2)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	ie = m.G1
	if ie == b6 {
		b7 = bg
		b8 = b6
		goto o
	}
	goto n
cg:
	ir = *(*int32)(unsafe.Add(a, _consts[10]))
	bh = ir
	goto ch
ci:
	it = m.G1
	if it == 2 {
		goto dj
	}
	bi = bh
	av = 25214425
	bj = 1370
	bk = 1
dk:
	iC = m.G1
	if iC == 2 {
		goto dl
	}
	bl = 0
dm:
	iJ = m.G1
	b9 = 0
	if base.B2i32(iJ == b9)|base.B2i32(bl == b9) != 0 {
		goto dn
	}
	bm = av
do:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(bl == 1) != 0 {
		goto dp
	}
d:
	iX = m.G1
	if iX == 1 {
		e = bh
		f = k
		g = d
		h = 49
		goto a
	}
	goto cj
dj:
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw - 16
	ix = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(ix)))
	iy = *(*int32)(unsafe.Add(a, uint32(au)))
	iz = *(*int32)(unsafe.Add(a, uint32(au)+4))
	iA = *(*int32)(unsafe.Add(a, uint32(au)+8))
	iB = *(*int32)(unsafe.Add(a, uint32(au)+12))
	bi = iy
	av = iz
	bj = iA
	bk = iB
	goto dk
p:
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = cc
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 4
	iT = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bi
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bk
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 16
	goto d
dl:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 4
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	bl = iI
	goto dm
dn:
	m.StepsLeft = b - 1
	iK = Fn9885(m, av)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		cb = av
		cc = 0
		goto p
	}
	bm = iK
	goto do
dp:
	m.StepsLeft = b - 1
	Fn10852(m, bi, bm, bj, bk, 2)
	a = m.M
	b = m.StepsLeft
	ca = 1
	iN = m.G1
	if iN == ca {
		cb = bm
		cc = ca
		goto p
	}
	goto d
	goto d
}
func Fn2442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var en, c, aN, E, bA, w, f, U, F, x, bB, bC, bD, bE, bF, bG int32
	var V, bH, W, X, bI, aO, bJ, aP, aQ, j, Y, e, y, aR, G, bK int32
	var bL, bM, bN, bO, bP, Z, bQ, bR, aa, bS, bT, bU, k, z, bV, ab int32
	var aS, bW, bX, bY, bZ, b0, b1, aT, b2, ac, ad, b3, b4, eo, b5, aU int32
	var aV, b6, aW, b7, ep, H, b8, b9, eq, ca, er, ae, cb, cc, cd, aX int32
	var ce, af, cf, cg, es, ch, aY, ci, aZ, cj, l, et, ag, I, J, ck int32
	var cl, cm, cn, co, cp, a0, cq, ah, ai, cr, a1, cs, A, aj, ct, eu int32
	var ev, K, a2, cu, cv, cw, cx, cy, cz, ak, cA, B, al, cB, a3, a4 int32
	var n, o, p, am, a5, an, a6, cC, cD, cE, cF, cG, cH, a7, cI, ao int32
	var ap, cJ, a8, cK, a9, C, L, ba, cL, cM, cN, cO, cP, cQ, aq, cR int32
	var ar, as, cS, cT, at, bb, bc, N, O, bd, cU, cV, cW, cX, cY, cZ int32
	var au, c0, av, aw, c1, c2, c3, c4, c5, c6, c7, be, c8, c9, ax, da int32
	var db, dc, ay, P, dd, ew, ex, bf, az, Q, R, S, de, bg, df, dg int32
	var dh, di, dj, dk, aA, dl, dm, aB, dn, do, dp, q, r, s, t, u int32
	var v, aC, D, T, aD, dq, dr, ds, dt, du, dv, bh, dw, dx, aE, dy int32
	var dz, dA, dB, dC, dD, dE, dF, bi, bj, bk, aF, bl, dG, dH, dI, dJ int32
	var dK, dL, bm, dM, dN, aG, dO, dP, dQ, dR, dS, bn, aH, dT, dU, dV int32
	var dW, dX, aI, ey, ez, dY, dZ, eA, eB, eC, d0, d1, d2, d3, d4, eD int32
	var g, bo, eE, eF, bp, bq, d5, eG, d6, d7, d8, br, bs, eH, bt, d9 int32
	var aJ, ea, eI, eb, ec, ed, h, ee, ef, eg, eJ, i, bu, eK, eL, bv int32
	var bw, eh, eM, ei, ej, ek, bx, by, eN, bz, el, aK, em, eO, d int32
	var aL, aM int64
	en = m.G0
	c = en - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	w = l0
	f = l1
	U = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	x = w + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	if base.I32_extend8_s(F) < 0 {
		goto t
	}
	aO = F
	bJ = x
u:
	if aO == 0 {
		goto v
	}
	aP = aO
	aQ = bJ
w:
	if aP == aN {
		goto x
	}
	j = aQ
	Y = aP
l:
	if l3 == Y {
		goto y
	}
	n = j
	o = Y
	p = U
h:
	am = f + 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 192 <= uint32(a5) {
		goto z
	}
	ay = am
	P = a5
A:
	if P == o {
		w = n
		f = ay
		U = p
		goto c
	}
	if bA == 0 {
		goto m
	}
	if 127 < uint32(P|o) {
		goto m
	}
	dd = 255
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(o&dd)+uint32(_consts[19]))))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(P&dd)+uint32(_consts[19]))))
	if ew == ex {
		w = n
		f = ay
		U = p
		goto c
	}
m:
	bf = 1
	if o != E {
		d = bf
		goto a
	}
	if P == 0 {
		d = bf
		goto a
	}
	if n != p {
		w = n
		f = ay
		U = p
		goto c
	}
	d = bf
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
B:
	dR = 0
	dS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	aH = bn & 255
	if aH != E {
		goto C
	}
	dT = dR
D:
	if aH != aN&255 {
		goto E
	}
	dU = 0
F:
	dV = 0
	dW = base.I32_extend8_s(bn)
	if dV <= dW {
		goto G
	}
	dX = dV
H:
	if aH != l3 {
		goto I
	}
	aI = 0
J:
	if bA != 0 {
		goto K
	}
	d0 = aI
	d1 = dR
	d2 = dW
	d3 = l
L:
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(d1)
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(d3)
	d4 = c + 9
	eD = m.G0
	g = eD - 32
	m.G0 = g
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	if bo != 0 {
		goto M
	}
N:
	m.StepsLeft = b - 1
	eF = Fn12606(m, e, base.I32_extend8_s(bo))
	a = m.M
	b = m.StepsLeft
	aJ = eF
i:
	m.G0 = g + 32
	ea = aJ - e + e
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	if eI != 0 {
		goto O
	}
P:
	d = 2
	goto a
Q:
	d = 1
	goto a
d:
	goto Q
b:
	u = q
	v = r
	aC = 0
	D = s
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != 45 {
		goto R
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if T == 93 {
		goto e
	}
	if aC == 0 {
		goto e
	}
	if T == 0 {
		goto e
	}
	aD = u + 1
	if 192 <= uint32(T) {
		goto S
	}
	dB = aD
	dC = T
T:
	if uint32(C) <= uint32(dC) {
		goto U
	}
	dD = D
V:
	if uint32(C) < uint32(aC) {
		goto W
	}
	dE = dD
X:
	bi = dB
	bj = 0
	bk = dE
Y:
	aF = bi + 1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if uint32(bl) < 192 {
		u = aF
		v = bl
		aC = bj
		D = bk
		goto n
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[20]))))
	dH = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	if dH <= -65 {
		goto Z
	}
	dN = aF
	aG = dG
aa:
	dO = 65533
	if aG&-2048 == 55296 {
		goto ab
	}
	dP = aG
ac:
	if uint32(aG) < 128 {
		goto ad
	}
	dQ = dP
ae:
	u = dN
	v = dQ
	aC = bj
	D = bk
	goto n
j:
	if az != 93 {
		goto af
	}
	S = Q + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	de = base.B2i32(C == 93)
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if uint32(bg) < 192 {
		q = S
		r = bg
		s = de
		t = R
		goto b
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[20]))))
	dg = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	if dg <= -65 {
		goto ag
	}
	dm = S
	aB = df
ah:
	dn = 65533
	if aB&-2048 == 55296 {
		goto ai
	}
	do = aB
aj:
	if uint32(aB) < 128 {
		goto ak
	}
	dp = do
al:
	q = dm
	r = dp
	s = de
	t = R
	goto b
z:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[20]))))
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(am))))
	if -65 < c3 {
		goto am
	}
	c4 = am
	c5 = c2
	c6 = c3
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = c6&63 | c5<<6
	be = c4 + 1
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(be))))
	if c8 < -64 {
		c4 = be
		c5 = c7
		c6 = c8
		goto an
	}
	c9 = be
	ax = c7
ao:
	da = 65533
	if ax&-2048 == 55296 {
		goto ap
	}
	db = ax
aq:
	if uint32(ax) < 128 {
		goto ar
	}
	dc = db
as:
	ay = c9
	P = dc
	goto A
at:
	an = f + 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(a6) < 192 {
		goto au
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[20]))))
	cD = int32(*(*int8)(unsafe.Add(a, uint32(an))))
	if -65 < cD {
		goto av
	}
	cE = cC
	cF = an
	cG = cD
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = cG&63 | cE<<6
	a7 = cF + 1
	cI = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	if cI < -64 {
		cE = cH
		cF = a7
		cG = cI
		goto aw
	}
	ao = cH
	ap = a7
ax:
	cJ = 65533
	if uint32(ao) < 128 {
		a9 = ap
		C = cJ
		goto o
	}
	if ao&-2048 == 55296 {
		a9 = ap
		C = cJ
		goto o
	}
	a8 = ao
	cK = ap
ay:
	if a8 == 0 {
		goto d
	}
	a9 = cK
	C = a8
o:
	L = j + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 192 <= uint32(ba) {
		goto az
	}
	at = L
	bb = ba
aA:
	bc = 0
	if bb != 94 {
		goto aB
	}
	N = 1
	O = at + N
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if uint32(bd) < 192 {
		az = bd
		Q = O
		R = N
		goto j
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[20]))))
	cV = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	if cV <= -65 {
		goto aC
	}
	av = cU
	aw = O
aD:
	c1 = 65533
	if uint32(av) < 128 {
		goto aE
	}
	if av&-2048 != 55296 {
		az = av
		Q = aw
		R = N
		goto j
	}
	q = aw
	r = c1
	s = bc
	t = N
	goto b
y:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if ev != 0 {
		goto at
	}
	K = j + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 192 <= uint32(a2) {
		goto aF
	}
	a3 = K
	a4 = a2
aG:
	if a4 == 0 {
		goto d
	}
	n = a3
	o = a4
	p = a3
	goto h
v:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	d = base.B2i32(eu != 0)
	goto a
x:
	e = f
	y = aQ
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	G = y + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	if uint32(aR) < 192 {
		goto aH
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[20]))))
	bL = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	if bL <= -65 {
		goto aI
	}
	bR = G
	aa = bK
aJ:
	bS = 65533
	if aa&-2048 == 55296 {
		goto aK
	}
	bT = aa
aL:
	if uint32(aa) < 128 {
		goto aM
	}
	bU = bT
aN:
	k = bU
	z = bR
aO:
	bV = 0
	if base.B2i32(base.B2i32(E != 0)&base.B2i32(k == E) == bV)&base.B2i32(k != aN) == bV {
		goto aP
	}
	if k == 0 {
		goto aQ
	}
	if l3 != k {
		l = k
		goto p
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if eo != 0 {
		goto aR
	}
	aU = c + 12
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	b6 = aV + 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = b6
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if 192 <= uint32(aW) {
		goto aS
	}
	aX = aW
aT:
	if aX != 0 {
		l = aX
		goto p
	}
	d = 2
	goto a
t:
	if uint32(F) < 192 {
		aP = F
		aQ = x
		goto w
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[20]))))
	bC = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if bC <= -65 {
		goto aU
	}
	W = bB
	X = x
aV:
	bI = 65533
	if uint32(W) < 128 {
		j = X
		Y = bI
		goto l
	}
	if W&-2048 == 55296 {
		j = X
		Y = bI
		goto l
	}
	aO = W
	bJ = X
	goto u
aU:
	bD = bC
	bE = bB
	bF = x
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = bD&63 | bE<<6
	V = bF + 1
	bH = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	if bH < -64 {
		bD = bH
		bE = bG
		bF = V
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	W = bG
	X = V
	goto aV
aH:
	k = aR
	z = G
	goto aO
aI:
	bM = G
	bN = bK
	bO = bL
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = bO&63 | bN<<6
	Z = bM + 1
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	if bQ < -64 {
		bM = Z
		bN = bP
		bO = bQ
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	bR = Z
	aa = bP
	goto aJ
aK:
	bT = bS
	goto aL
aM:
	bU = bS
	goto aN
aP:
	if k != E {
		y = z
		goto f
	}
	ab = e + 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(aS) < 192 {
		goto aY
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[20]))))
	bX = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	if -65 < bX {
		goto aZ
	}
	bY = bW
	bZ = ab
	b0 = bX
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = b0&63 | bY<<6
	aT = bZ + 1
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(aT))))
	if b2 < -64 {
		bY = b1
		bZ = aT
		b0 = b2
		goto a0
	}
	ac = b1
	ad = aT
a1:
	if uint32(ac) < 128 {
		e = ad
		y = z
		goto f
	}
	if ac&-2048 == 55296 {
		e = ad
		y = z
		goto f
	}
	b3 = ac
	b4 = ad
a2:
	if b3 != 0 {
		e = b4
		y = z
		goto f
	}
	d = 2
	goto a
aY:
	b3 = aS
	b4 = ab
	goto a2
aZ:
	ac = bW
	ad = ab
	goto a1
aQ:
	d = 0
	goto a
p:
	if uint32(l) < 128 {
		goto B
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = e
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = ag + 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if 0 <= base.I32_extend8_s(J) {
		goto a3
	}
	if uint32(J) < 192 {
		goto a4
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[20]))))
	cl = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	if -65 < cl {
		goto a5
	}
	cm = ck
	cn = I
	co = cl
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = co&63 | cm<<6
	a0 = cn + 1
	cq = int32(*(*int8)(unsafe.Add(a, uint32(a0))))
	if cq < -64 {
		cm = cp
		cn = a0
		co = cq
		goto a6
	}
	ah = cp
	ai = a0
a7:
	cr = 65533
	if uint32(ah) < 128 {
		A = ai
		aj = cr
		goto g
	}
	if ah&-2048 == 55296 {
		A = ai
		aj = cr
		goto g
	}
	a1 = ah
	cs = ai
a8:
	if a1 != 0 {
		A = cs
		aj = a1
		goto g
	}
	d = 2
	goto a
a9:
	ce = b5
	af = e
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cf = Fn2442(m, z-1, af, l2, l3)
	a = m.M
	b = m.StepsLeft
	if cf != 1 {
		d = cf
		goto a
	}
	if uint32(ce&255) < 192 {
		goto bb
	}
	ch = af
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = ch + 1
	ci = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	if ci < -64 {
		ch = aY
		goto bc
	}
	aZ = ci
	cj = aY
bd:
	if aZ&255 != 0 {
		ce = aZ
		af = cj
		goto ba
	}
	d = 2
	goto a
aR:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if b5 != 0 {
		goto a9
	}
	d = 2
	goto a
aS:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[20]))))
	ep = int32(*(*int8)(unsafe.Add(a, uint32(b6))))
	if ep <= -65 {
		goto be
	}
	ae = b7
bf:
	cb = 65533
	if ae&-2048 == 55296 {
		goto bg
	}
	cc = ae
bh:
	if uint32(ae) < 128 {
		goto bi
	}
	cd = cc
bj:
	aX = cd
	goto aT
be:
	H = aV + 2
	b8 = b7
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = H
	b9 = 1
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(H-b9))))
	ca = eq&63 | b8<<6
	er = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	if er < -64 {
		H = H + b9
		b8 = ca
		goto bk
	}
	ae = ca
	goto bf
bg:
	cc = cb
	goto bh
bi:
	cd = cb
	goto bj
bb:
	cg = af + 1
	es = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	aZ = es
	cj = cg
	goto bd
bl:
	d = ct
	goto a
g:
	if l != aj {
		ag = A
		goto q
	}
	m.StepsLeft = b - 1
	ct = Fn2442(m, et, A, l2, l3)
	a = m.M
	b = m.StepsLeft
	if ct == 1 {
		ag = A
		goto q
	}
	goto bl
a3:
	a1 = J
	cs = I
	goto a8
a4:
	A = I
	aj = J
	goto g
a5:
	ah = ck
	ai = I
	goto a7
aF:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[20]))))
	cv = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	if cv <= -65 {
		goto bm
	}
	B = K
	al = cu
bn:
	cB = 65533
	if uint32(al) < 128 {
		goto bo
	}
	if al&-2048 == 55296 {
		n = B
		o = cB
		p = B
		goto h
	}
	a3 = B
	a4 = al
	goto aG
bm:
	cw = K
	cx = cu
	cy = cv
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = cy&63 | cx<<6
	ak = cw + 1
	cA = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	if cA < -64 {
		cw = ak
		cx = cz
		cy = cA
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ak
	B = ak
	al = cz
	goto bn
bo:
	n = B
	o = cB
	p = B
	goto h
au:
	a8 = a6
	cK = an
	goto ay
av:
	ao = cC
	ap = an
	goto ax
az:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[20]))))
	cM = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	if cM <= -65 {
		goto bq
	}
	ar = L
	as = cL
br:
	cS = 0
	cT = 65533
	if uint32(as) < 128 {
		goto bs
	}
	if as&-2048 == 55296 {
		q = ar
		r = cT
		s = 0
		t = cS
		goto b
	}
	at = ar
	bb = as
	goto aA
bq:
	cN = L
	cO = cM
	cP = cL
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = cO&63 | cP<<6
	aq = cN + 1
	cR = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	if cR < -64 {
		cN = aq
		cO = cR
		cP = cQ
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aq
	ar = aq
	as = cQ
	goto br
bs:
	q = ar
	r = cT
	s = 0
	t = cS
	goto b
aB:
	az = bb
	Q = at
	R = 0
	goto j
aC:
	cW = cV
	cX = cU
	cY = O
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = cW&63 | cX<<6
	au = cY + 1
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	if c0 < -64 {
		cW = c0
		cX = cZ
		cY = au
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au
	av = cZ
	aw = au
	goto aD
aE:
	q = aw
	r = c1
	s = bc
	t = N
	goto b
am:
	c9 = am
	ax = c2
	goto ao
ap:
	db = da
	goto aq
ar:
	dc = da
	goto as
af:
	q = Q
	r = az
	s = bc
	t = R
	goto b
ag:
	dh = S
	di = df
	dj = dg
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = dj&63 | di<<6
	aA = dh + 1
	dl = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	if dl < -64 {
		dh = aA
		di = dk
		dj = dl
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aA
	dm = aA
	aB = dk
	goto ah
ai:
	do = dn
	goto aj
ak:
	dp = dn
	goto al
e:
	if v == C {
		goto bw
	}
	dF = D
bx:
	bi = u
	bj = v
	bk = dF
	goto Y
by:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	if D != t {
		w = u
		f = a9
		goto c
	}
	goto d
R:
	if v == 0 {
		goto d
	}
	if v == 93 {
		goto by
	}
	goto e
S:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[20]))))
	dr = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	if dr <= -65 {
		goto bz
	}
	dx = aD
	aE = dq
bA:
	dy = 65533
	if aE&-2048 == 55296 {
		goto bB
	}
	dz = aE
bC:
	if uint32(aE) < 128 {
		goto bD
	}
	dA = dz
bE:
	dB = dx
	dC = dA
	goto T
bz:
	ds = aD
	dt = dq
	du = dr
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = du&63 | dt<<6
	bh = ds + 1
	dw = int32(*(*int8)(unsafe.Add(a, uint32(bh))))
	if dw < -64 {
		ds = bh
		dt = dv
		du = dw
		goto bF
	}
	dx = bh
	aE = dv
	goto bA
bB:
	dz = dy
	goto bC
bD:
	dA = dy
	goto bE
U:
	dD = 1
	goto V
W:
	dE = D
	goto X
bw:
	dF = 1
	goto bx
Z:
	dI = aF
	dJ = dG
	dK = dH
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = dK&63 | dJ<<6
	bm = dI + 1
	dM = int32(*(*int8)(unsafe.Add(a, uint32(bm))))
	if dM < -64 {
		dI = bm
		dJ = dL
		dK = dM
		goto bG
	}
	dN = bm
	aG = dL
	goto aa
ab:
	dP = dO
	goto ac
ad:
	dQ = dO
	goto ae
C:
	dT = bn
	goto D
E:
	dU = dT
	goto F
G:
	dX = dU
	goto H
I:
	aI = dX
	goto J
K:
	ey = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(ey)
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(aI&255)+uint32(_consts[21]))))
	dY = -1
	dZ = -33
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[19]))))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[19]))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[21]))))
	d0 = aI & (ez ^ dY | dZ)
	d1 = eB
	d2 = eA
	d3 = (eC ^ dY | dZ) & l
	goto L
bH:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aL
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aL
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(g))) = aL
	bp = c + 10
	bq = bo
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = g + int32(uint32(bq)>>3)&28
	eG = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = 1
	*(*int32)(unsafe.Add(a, uint32(d5))) = int32(int64(eG) | int64(d6<<(uint(bq)%32)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if d7 != 0 {
		bp = bp + d6
		bq = d7
		goto bI
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if d8 == 0 {
		aJ = e
		goto i
	}
	br = e
	bs = d8
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bs)>>3)&28)))
	if int32(uint32(eH)>>(uint(bs)%32))&1 != 0 {
		aJ = br
		goto i
	}
	bt = br + 1
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if d9 != 0 {
		br = bt
		bs = d9
		goto bJ
	}
	aJ = bt
	goto i
M:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+1)))
	if eE != 0 {
		goto bH
	}
	goto N
O:
	eb = 255
	ec = d0 & eb
	ed = ea
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = ed + 1
	if ec == 0 {
		goto r
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ee == ec {
		goto r
	}
	if ee != d2&eb {
		goto bL
	}
r:
	m.StepsLeft = b - 1
	ef = Fn2442(m, dS, h, l2, l3)
	a = m.M
	b = m.StepsLeft
	if ef != 1 {
		d = ef
		goto a
	}
bL:
	eg = c + 9
	eJ = m.G0
	i = eJ - 32
	m.G0 = i
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	if bu != 0 {
		goto bM
	}
s:
	m.StepsLeft = b - 1
	eL = Fn12606(m, h, base.I32_extend8_s(bu))
	a = m.M
	b = m.StepsLeft
	aK = eL
k:
	m.G0 = i + 32
	em = aK - h + h
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	if eO != 0 {
		ed = em
		goto bK
	}
	goto P
bN:
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aM
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aM
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(i))) = aM
	bv = c + 10
	bw = bu
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = i + int32(uint32(bw)>>3)&28
	eM = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = 1
	*(*int32)(unsafe.Add(a, uint32(eh))) = int32(int64(eM) | int64(ei<<(uint(bw)%32)))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if ej != 0 {
		bv = bv + ei
		bw = ej
		goto bO
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ek == 0 {
		aK = h
		goto k
	}
	bx = h
	by = ek
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(by)>>3)&28)))
	if int32(uint32(eN)>>(uint(by)%32))&1 != 0 {
		aK = bx
		goto k
	}
	bz = bx + 1
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if el != 0 {
		bx = bz
		by = el
		goto bP
	}
	aK = bz
	goto k
bM:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+1)))
	if eK != 0 {
		goto bN
	}
	goto s
	goto s
}
func Fn2692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, dN, dO, dP, dQ, dR, i, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, d, bb, bc, aB, cL, bV, bW int32
	var cM, cN, bX, bY, bZ, b0, b1, b2, b3, b4, cO, ea, eb, ec, ed, ee int32
	var ef, eg, k, eh, ei, cP, ej, b, b5, bd, b6, ek, cQ, g, h, b7 int32
	var b8, C, b9, be, K, L, V, N, O, H, el, em, cR, ca, aC, en int32
	var cb, eo, cS, cc, ep, cT, eq, bf, bg, f, W, er, cU, cV, es, et int32
	var X, eu, cW, cX, ev, ew, ex, bh, cd, e, ey, cY, ez, cZ, eA, c0 int32
	var eB, c1, c2, eC, aD, P, Q, R, S, bi, l, eD, Y, Z, eE, eF int32
	var c3, eG, aE, eH, eI, aF, eJ, eK, eL, c4, eM, bj, bk, eN, c5, bl int32
	var ce, cf, eO, eP, cg, ch, ci, eQ, eR, c6, cj, I, J, eS, c7, bm int32
	var c8, bn, ck, eT, c9, da, db, dc, D, T, dd, de, df, dg, cl, eU int32
	var dh, eV, di, eW, eX, eY, aG, E, U, bo, eZ, aa, ab, e0, e1, e2 int32
	var aH, e3, e4, aI, e5, e6, e7, dj, e8, bp, bq, e9, dk, br, cm, cn int32
	var fa, fb, bs, bt, ac, fc, dl, aJ, bu, fd, aK, fe, ff, fg, aL, fh int32
	var dm, fi, dn, do, aM, aN, aO, aP, fj, aQ, fk, fl, fm, dp, fn, dq int32
	var dr, bv, bw, bx, by, bz, fo, ds, co, dt, du, cp, cq, cr, dv, cs int32
	var ct, cu, fp, ad, dw, bA, dx, bB, ae, af, ag, ah, ai, fq, dy, fr int32
	var bC, aj, fs, ft, dz, dA, F, ak, al, fu, fv, fw, am, fx, fy, aR int32
	var fz, fA, fB, an, fC, aS, bD, dB, dC, dD, bE, cv, cw, cx, fD, fE int32
	var ao, ap, aq, aT, ar, fF, cy, cz, cA, bF, cB, cC, cD, cE, cF, cG int32
	var fG, bG, fH, fI, fJ, dE, cH, cI, aU, aV, as, at, au, av, aw, ax int32
	var fK, dF, dG, dH, ay, G, bH, fL, fM, dI, dJ, aW, dK, fN, dL, cJ int32
	var fO, fP, aX, aY, aZ, fQ, a0, a1, az, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, fR, bI, fS, fT, bJ, bK, bL, aA, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, bU, fU, cK, fV, fW, dM, fX, fY, fZ, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, f0, f1, f2, f3, f4, f5, j int32
	var f6, f7, f8 int32
	B = 0
	dN = m.G1
	if dN == 2 {
		goto o
	}
	d = l0
	bb = l1
	bc = l2
	aB = l3
	cL = B
	bV = B
	bW = B
	cM = B
	cN = B
	bX = B
	bY = B
	bZ = B
	b0 = B
	b1 = B
	b2 = B
	b3 = B
	b4 = B
	cO = B
p:
	ea = m.G1
	if ea == 2 {
		goto q
	}
	k = B
r:
	eh = m.G1
	if eh == 0 {
		goto s
	}
	b = cL
	b5 = cM
	bd = cN
	b6 = cO
t:
	ek = m.G1
	if ek == 0 {
		goto u
	}
	cQ = bd
	g = b4
v:
	h = bc
	b7 = bV
	b8 = bW
	C = b5
	b9 = cQ
	be = bX
	K = bY
	L = bZ
	V = b0
	N = b1
	O = b2
	H = b3
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	el = m.G1
	if el == 0 {
		goto x
	}
	ca = b7
	aC = b9
y:
	en = m.G1
	if en == 0 {
		goto z
	}
	bf = ca
	bg = b8
	f = aC
	W = be
A:
	er = m.G1
	cU = 0
	if base.B2i32(er == cU)|base.B2i32(k == cU) != 0 {
		goto B
	}
	X = bf
C:
	eu = m.G1
	if eu == 0 {
		goto D
	}
	bh = X
	cd = bg
	e = V
E:
	ey = m.G1
	if ey == 0 {
		goto F
	}
	aD = bh
	P = cd
	Q = W
	R = K
	S = L
	bi = N
	l = O
G:
	eD = m.G1
	if eD == 0 {
		goto H
	}
	Y = bi
	Z = H
I:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(k == 1) != 0 {
		goto J
	}
	aE = aD
K:
	eH = m.G1
	if eH == 0 {
		goto L
	}
	aF = aE
M:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(k == 2) != 0 {
		goto N
	}
O:
	eL = m.G1
	if eL == 0 {
		cg = aF
		ch = Y
		ci = Z
		goto j
	}
	c4 = aF
P:
	eM = m.G1
	if eM == 0 {
		goto Q
	}
	bl = c4
	ce = Y
	cf = Z
R:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(k == 3) != 0 {
		goto S
	}
T:
	cg = bl
	ch = ce
	ci = cf
j:
	eQ = m.G1
	if eQ == 0 {
		goto U
	}
	c6 = cg
V:
	cj = c6
	I = ch
	J = ci
W:
	eS = m.G1
	if eS == 0 {
		goto X
	}
	bn = h
	ck = cj
Y:
	eT = m.G1
	if eT == 0 {
		goto Z
	}
	da = bn
	db = ck
	dc = C
aa:
	D = da
	T = db
	dd = P
	de = dc
	df = Q
	dg = R
	cl = S
ab:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eU = m.G1
	if eU == 0 {
		goto ac
	}
	aG = dd
	E = de
	U = df
	bo = dg
ad:
	eZ = m.G1
	if eZ == 0 {
		goto ae
	}
	aa = bo
	ab = cl
af:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(k == 4) != 0 {
		goto ag
	}
	aH = aG
ah:
	e3 = m.G1
	if e3 == 0 {
		goto ai
	}
	aI = aH
aj:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(k == 5) != 0 {
		goto ak
	}
al:
	e7 = m.G1
	if e7 == 0 {
		bs = aI
		bt = aa
		ac = ab
		goto c
	}
	dj = aI
am:
	e8 = m.G1
	if e8 == 0 {
		goto an
	}
	br = dj
	cm = aa
	cn = ab
ao:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(k == 6) != 0 {
		goto ap
	}
aq:
	bs = br
	bt = cm
	ac = cn
c:
	fc = m.G1
	if fc == 0 {
		goto ar
	}
	aJ = bs
	bu = bt
as:
	fd = m.G1
	if fd == 0 {
		goto at
	}
	aK = E
au:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(k == 7) != 0 {
		goto av
	}
aw:
	fg = m.G1
	if fg == 0 {
		bv = aJ
		bw = aK
		bx = U
		by = bu
		bz = ac
		goto k
	}
	aL = aK
ax:
	fh = m.G1
	if fh == 0 {
		goto ay
	}
	aM = aJ
	aN = U
	aO = bu
	aP = ac
az:
	fj = m.G1
	if fj == 0 {
		goto aA
	}
	aQ = aL
aB:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(k == 8) != 0 {
		goto aC
	}
aD:
	fm = m.G1
	if fm == 0 {
		bv = aM
		bw = aQ
		bx = aN
		by = aO
		bz = aP
		goto k
	}
	dp = aQ
aE:
	fn = m.G1
	if fn == 0 {
		goto aF
	}
	dr = dp
aG:
	bv = aM
	bw = dr
	bx = aN
	by = aO
	bz = aP
k:
	fo = m.G1
	if fo == 0 {
		goto aH
	}
	dt = D
	du = T
aI:
	cp = dt
	cq = du
	cr = bv
	dv = bw
	cs = bx
	ct = by
	cu = bz
aJ:
	fp = m.G1
	if fp == 0 {
		cH = cp
		cI = cq
		aU = cr
		aV = cs
		as = ct
		at = cu
		au = I
		av = l
		aw = J
		ax = f - l
		goto l
	}
	ad = cp
	dw = cq
	bA = cr
	dx = dv
	bB = cs
	ae = ct
	af = cu
	ag = I
	ah = l
	ai = J
aK:
	fq = m.G1
	if fq == 0 {
		goto aL
	}
	bC = dw
	aj = dx
aM:
	fs = m.G1
	if fs == 0 {
		goto aN
	}
	F = bC
	ak = bA
	al = bB
aO:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(k == 9) != 0 {
		goto aP
	}
	am = aj
aQ:
	fx = m.G1
	if fx == 0 {
		goto aR
	}
	aR = ad
aS:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(k == 10) != 0 {
		goto aT
	}
aU:
	fB = m.G1
	if fB == 0 {
		ao = aR
		ap = F
		aq = ak
		aT = am
		ar = al
		goto b
	}
	an = aR
aV:
	fC = m.G1
	if fC == 0 {
		goto aW
	}
	bE = an
	cv = ak
	cw = am
	cx = al
aX:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(k == 11) != 0 {
		goto aY
	}
aZ:
	ao = bE
	ap = F
	aq = cv
	aT = cw
	ar = cx
b:
	fF = m.G1
	if fF == 0 {
		cH = ao
		cI = ap
		aU = aq
		aV = ar
		as = ae
		at = af
		au = ag
		av = ah
		aw = ai
		ax = f
		goto l
	}
	cy = ao
	cz = ap
	cA = aq
	bF = aT
	cB = ar
	cC = ae
	cD = af
	cE = ag
	cF = ah
	cG = ai
a0:
	fG = m.G1
	if fG == 0 {
		goto a1
	}
	bG = cy
a2:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(k == 12) != 0 {
		goto a3
	}
a4:
	fJ = m.G1
	if fJ != 0 {
		goto a5
	}
	dE = bF - 2
a6:
	cH = bG
	cI = cz
	aU = cA
	aV = cB
	as = cC
	at = cD
	au = cE
	av = cF
	aw = cG
	ax = dE
l:
	fK = m.G1
	if fK == 0 {
		goto a7
	}
	ay = cH
	G = cI
	bH = f
a8:
	fL = m.G1
	if fL == 0 {
		goto a9
	}
	cJ = bH
ba:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(k == 13) != 0 {
		goto bb
	}
bc:
	aX = aU
	aY = cJ
	aZ = aV
m:
	fQ = m.G1
	if fQ == 0 {
		goto bd
	}
	a0 = ay
	a1 = G
	az = aX
	a2 = ax
	a3 = aY
	a4 = aZ
	a5 = as
	a6 = at
	a7 = e
	a8 = au
	a9 = av
	ba = aw
d:
	fR = m.G1
	if fR == 0 {
		goto be
	}
	bI = a0
bf:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(k == 14) != 0 {
		goto bg
	}
bh:
	bJ = bI
	bK = a1
	bL = az
	aA = a2
	bM = a3
	bN = a4
	bO = a5
	bP = a6
	bQ = a7
	bR = a8
	bS = a9
	bT = ba
	bU = g
e:
	fU = m.G1
	if fU != 0 {
		goto bi
	}
	cK = base.B2i32(aA == 0)
bj:
	fV = m.G1
	if fV == 0 {
		goto bk
	}
bl:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(k == 15) != 0 {
		goto bm
	}
f:
	fZ = m.G1
	if fZ == 0 {
		goto bn
	}
bo:
	m.StepsLeft = c
	return
o:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 72
	dR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(i)))
	dT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dX = *(*int32)(unsafe.Add(a, uint32(i)+24))
	dY = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dZ = *(*int32)(unsafe.Add(a, uint32(i)+32))
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	d1 = *(*int32)(unsafe.Add(a, uint32(i)+40))
	d2 = *(*int32)(unsafe.Add(a, uint32(i)+44))
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+48))
	d4 = *(*int32)(unsafe.Add(a, uint32(i)+52))
	d5 = *(*int32)(unsafe.Add(a, uint32(i)+56))
	d6 = *(*int32)(unsafe.Add(a, uint32(i)+60))
	d7 = *(*int32)(unsafe.Add(a, uint32(i)+64))
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+68))
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = dS
	bb = d9
	bc = dT
	aB = dU
	cL = dV
	bV = dW
	bW = dX
	cM = dY
	cN = dZ
	bX = d0
	bY = d1
	bZ = d2
	b0 = d3
	b1 = d4
	b2 = d5
	b3 = d6
	b4 = d7
	cO = d8
	goto p
a:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = A
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = b6
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 72
	m.StepsLeft = c
	return
q:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	k = eg
	goto r
s:
	ei = m.G0
	cP = ei - 224
	m.G0 = cP
	ej = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b = cP
	b5 = aB
	bd = base.B2i32(bc == 0)
	b6 = ej
	goto t
u:
	if bd != 0 {
		bJ = bc
		bK = bV
		bL = bW
		aA = b5
		bM = bd
		bN = bX
		bO = bY
		bP = bZ
		bQ = b0
		bR = b1
		bS = b2
		bT = b3
		bU = b4
		goto e
	}
	cQ = b + 48
	g = b + 64
	goto v
x:
	em = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if em == 0 {
		bJ = h
		bK = b7
		bL = b8
		aA = C
		bM = b9
		bN = be
		bO = K
		bP = L
		bQ = V
		bR = N
		bS = O
		bT = H
		bU = g
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ca = cR
	aC = base.B2i32(uint32(h-1) < uint32(cR))
	goto y
z:
	if aC == 0 {
		goto bp
	}
	cb = int32(1) << (uint(h&7) % 32)
	eo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cS = eo + int32(uint32(h)>>3)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if cb&cc != 0 {
		goto bq
	}
	ep = int32(int64(cb) | int64(cc))
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(ep)
	cT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(cT)+220))
	bf = cT
	bg = b + 212
	f = C - 1
	W = eq
	goto A
bp:
	a0 = h
	a1 = ca
	az = 25173282
	a2 = C
	a3 = aC
	a4 = be
	a5 = K
	a6 = L
	a7 = V
	a8 = N
	a9 = O
	ba = H
	goto d
bq:
	a0 = h
	a1 = cb
	az = 25173327
	a2 = C
	a3 = aC
	a4 = cc
	a5 = K
	a6 = L
	a7 = V
	a8 = N
	a9 = O
	ba = H
	goto d
B:
	cV = 0
	m.StepsLeft = c - 1
	es = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, bf, h, bg, cV)
	a = m.M
	c = m.StepsLeft
	et = m.G1
	if et == 1 {
		n = h
		o = bf
		p = bg
		q = C
		r = f
		s = W
		t = K
		u = L
		v = V
		w = N
		x = O
		y = H
		z = g
		A = cV
		goto a
	}
	X = es
	goto C
D:
	cW = 0
	cX = base.B2i32(X == cW)
	if cX != cW {
		ew = *(*int32)(unsafe.Add(a, uint32(b)+212))
		ex = *(*int32)(unsafe.Add(a, uint32(ew)+4))
		bh = base.B2i32(bb == 0)
		cd = cX
		e = ex
		goto E
	}
	if base.B2i32(X != 3082)&base.B2i32(X != 7) != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 7
	ev = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ev != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
n:
	a0 = h
	a1 = X
	az = 25173305
	a2 = f
	a3 = f
	a4 = W
	a5 = K
	a6 = L
	a7 = V
	a8 = N
	a9 = O
	ba = H
	goto d
F:
	if bh != 0 {
		ad = h
		dw = bh
		bA = cd
		dx = C
		bB = W
		ae = K
		af = L
		ag = N
		ah = O
		ai = H
		goto aK
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	cZ = ez << 8
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	c0 = eA << 16
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	c1 = eB << 24
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+17)))
	aD = c2
	P = c0
	Q = c1
	R = cZ
	S = cY
	bi = base.B2i32(eC == 0)
	l = cY | (cZ | (c0 | c1))
	goto G
H:
	if bi != 0 {
		cj = aD
		I = bi
		J = H
		goto W
	}
	Y = b + 223
	Z = b + 216
	goto I
J:
	m.StepsLeft = c - 1
	eF = Fn2627(m, aD, h, Y, Z)
	a = m.M
	c = m.StepsLeft
	c3 = 1
	eG = m.G1
	if eG == c3 {
		n = h
		o = aD
		p = P
		q = C
		r = f
		s = Q
		t = R
		u = S
		v = e
		w = Y
		x = l
		y = Z
		z = g
		A = c3
		goto a
	}
	aE = eF
	goto K
L:
	switch aE {
	case 0:
		c4 = aE
		goto P
	case 1, 2, 3, 4, 5, 6:
		goto g
	case 7:
		goto br
	default:
	}
	if aE != 3082 {
		goto g
	}
br:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 7
	eI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if eI != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h
	aF = b + 176
	goto M
N:
	m.StepsLeft = c - 1
	Fn2693(m, d, 25173127, aF)
	a = m.M
	c = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		n = h
		o = aF
		p = P
		q = C
		r = f
		s = Q
		t = R
		u = S
		v = e
		w = Y
		x = l
		y = Z
		z = g
		A = 2
		goto a
	}
	goto O
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+223)))
	if bk == 2 {
		goto bs
	}
bt:
	c5 = b + 208
	*(*int32)(unsafe.Add(a, uint32(c5))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = h
	bl = b + 192
	ce = bk
	cf = c5
	goto R
bs:
	eN = base.B2i32(bj == 0)
	if bj == 0 {
		cg = bj
		ch = bk
		ci = eN
		goto j
	}
	goto bt
S:
	m.StepsLeft = c - 1
	Fn2693(m, d, 25349712, bl)
	a = m.M
	c = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		n = h
		o = bl
		p = P
		q = C
		r = f
		s = Q
		t = R
		u = S
		v = e
		w = ce
		x = l
		y = cf
		z = g
		A = 3
		goto a
	}
	goto T
U:
	eR = *(*int32)(unsafe.Add(a, uint32(d)))
	c6 = eR
	goto V
X:
	c7 = *(*int32)(unsafe.Add(a, uint32(cj)+40))
	bm = 2
	c8 = base.B2i32(uint32(int32(uint32(c7)>>(uint(bm)%32))-bm) < uint32(l))
	if uint32(int32(uint32(c7)>>(uint(bm)%32))-bm) < uint32(l) {
		cy = h
		cz = c8
		cA = P
		bF = C
		cB = Q
		cC = R
		cD = S
		cE = I
		cF = l
		cG = J
		goto a0
	}
	bn = base.B2i32(l <= 0)
	ck = c8
	goto Y
Z:
	if bn != 0 {
		cp = bn
		cq = ck
		cr = P
		dv = C
		cs = Q
		ct = R
		cu = S
		goto aJ
	}
	c9 = R + (P + Q)
	da = e + 11
	db = S + c9
	dc = c9
	goto aa
ac:
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+17)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(D-3))))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(D-2))))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(D-1))))
	aG = dh
	E = di | (eW<<24 | eX<<16 | eY<<8)
	U = di
	bo = base.B2i32(eV == 0)
	goto ad
ae:
	if bo != 0 {
		bs = aG
		bt = bo
		ac = cl
		goto c
	}
	aa = b + 223
	ab = b + 216
	goto af
ag:
	m.StepsLeft = c - 1
	e1 = Fn2627(m, aG, E, aa, ab)
	a = m.M
	c = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		n = D
		o = T
		p = aG
		q = E
		r = f
		s = U
		t = aa
		u = ab
		v = e
		w = I
		x = l
		y = J
		z = g
		A = 4
		goto a
	}
	aH = e1
	goto ah
ai:
	switch aH {
	case 0:
		dj = aH
		goto am
	case 1, 2, 3, 4, 5, 6:
		goto h
	case 7:
		goto bu
	default:
	}
	if aH != 3082 {
		goto h
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 7
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if e4 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	aI = b + 128
	goto aj
ak:
	m.StepsLeft = c - 1
	Fn2693(m, d, 25173127, aI)
	a = m.M
	c = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		n = D
		o = T
		p = aI
		q = E
		r = f
		s = U
		t = aa
		u = ab
		v = e
		w = I
		x = l
		y = J
		z = g
		A = 5
		goto a
	}
	goto al
an:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+223)))
	if bq == 2 {
		goto bv
	}
bw:
	dk = b + 160
	*(*int32)(unsafe.Add(a, uint32(dk))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = E
	br = b + 144
	cm = bq
	cn = dk
	goto ao
bv:
	e9 = base.B2i32(bp == 0)
	if bp == 0 {
		bs = bp
		bt = bq
		ac = e9
		goto c
	}
	goto bw
ap:
	m.StepsLeft = c - 1
	Fn2693(m, d, 25349712, br)
	a = m.M
	c = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		n = D
		o = T
		p = br
		q = E
		r = f
		s = U
		t = cm
		u = cn
		v = e
		w = I
		x = l
		y = J
		z = g
		A = 6
		goto a
	}
	goto aq
ar:
	dl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = base.B2i32(uint32(E-1) < uint32(dl))
	bu = dl
	goto as
at:
	if aJ != 0 {
		aL = E
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	aK = b + 112
	goto au
av:
	m.StepsLeft = c - 1
	Fn2693(m, d, 25173282, aK)
	a = m.M
	c = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		n = D
		o = T
		p = aJ
		q = aK
		r = f
		s = U
		t = bu
		u = ac
		v = e
		w = I
		x = l
		y = J
		z = g
		A = 7
		goto a
	}
	goto aw
ay:
	dm = int32(1) << (uint(U&7) % 32)
	fi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dn = fi + int32(uint32(aL)>>3)
	do = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	aM = dm
	aN = dn
	aO = do
	aP = base.B2i32(dm&do == 0)
	goto az
aA:
	if aP != 0 {
		dp = aL
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	aQ = b + 96
	goto aB
aC:
	m.StepsLeft = c - 1
	Fn2693(m, d, 25173327, aQ)
	a = m.M
	c = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		n = D
		o = T
		p = aM
		q = aQ
		r = f
		s = aN
		t = aO
		u = aP
		v = e
		w = I
		x = l
		y = J
		z = g
		A = 8
		goto a
	}
	goto aD
aF:
	dq = aM | aO
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(dq)
	dr = dq
	goto aG
aH:
	ds = D + 4
	co = T - 1
	if co != 0 {
		D = ds
		T = co
		dd = bv
		de = bw
		df = bx
		dg = by
		cl = bz
		goto ab
	}
	dt = ds
	du = co
	goto aI
aL:
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+17)))
	bC = base.B2i32(fr == 0)
	aj = dy
	goto aM
aN:
	if bC != 0 {
		ao = ad
		ap = bC
		aq = bA
		aT = aj
		ar = bB
		goto b
	}
	ft = base.B2i32(f == 0)
	if f == 0 {
		ao = ad
		ap = ft
		aq = bA
		aT = aj
		ar = bB
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(e)))
	dA = 16711935
	F = base.I32_rotr(dz&dA, int32(8)) | base.I32_rotr(dz, int32(24))&dA
	ak = b + 223
	al = b + 216
	goto aO
aP:
	m.StepsLeft = c - 1
	fv = Fn2627(m, aj, F, ak, al)
	a = m.M
	c = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		n = ad
		o = F
		p = ak
		q = aj
		r = f
		s = al
		t = ae
		u = af
		v = e
		w = ag
		x = ah
		y = ai
		z = g
		A = 9
		goto a
	}
	am = fv
	goto aQ
aR:
	switch am {
	case 0:
		an = ad
		goto aV
	case 1, 2, 3, 4, 5, 6:
		goto i
	case 7:
		goto bx
	default:
	}
	if am != 3082 {
		goto i
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 7
	fy = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if fy != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	aR = b + 32
	goto aS
aT:
	m.StepsLeft = c - 1
	Fn2693(m, d, 25173127, aR)
	a = m.M
	c = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		n = aR
		o = F
		p = ak
		q = am
		r = f
		s = al
		t = ae
		u = af
		v = e
		w = ag
		x = ah
		y = ai
		z = g
		A = 10
		goto a
	}
	goto aU
aW:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+223)))
	dB = base.B2i32(bD != 4)
	if dB == 0 {
		goto by
	}
	dD = dB
bz:
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F
	bE = b + 48
	cv = bD
	cw = aS
	cx = dD
	goto aX
by:
	dC = base.B2i32(an == aS)
	if an == aS {
		ao = an
		ap = F
		aq = bD
		aT = aS
		ar = dC
		goto b
	}
	dD = dC
	goto bz
aY:
	m.StepsLeft = c - 1
	Fn2693(m, d, 25349712, bE)
	a = m.M
	c = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		n = bE
		o = F
		p = cv
		q = cw
		r = f
		s = cx
		t = ae
		u = af
		v = e
		w = ag
		x = ah
		y = ai
		z = g
		A = 11
		goto a
	}
	goto aZ
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cy
	bG = b + 80
	goto a2
a3:
	m.StepsLeft = c - 1
	Fn2693(m, d, 25173404, bG)
	a = m.M
	c = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		n = bG
		o = cz
		p = cA
		q = bF
		r = f
		s = cB
		t = cC
		u = cD
		v = e
		w = cE
		x = cF
		y = cG
		z = g
		A = 12
		goto a
	}
	goto a4
a5:
	dE = bF
	goto a6
a7:
	dF = *(*int32)(unsafe.Add(a, uint32(e)))
	dG = 16711935
	dH = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ay = base.I32_rotr(dF&dG, int32(8)) | base.I32_rotr(dF, int32(24))&dG
	G = dH
	bH = base.B2i32(dH == 0)
	goto a8
a9:
	if bH != 0 {
		aX = aU
		aY = bH
		aZ = aV
		goto m
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(G)+28)))
	dI = 0
	dJ = base.B2i32(fM&32 == dI)
	if dJ != dI {
		cJ = dJ
		goto ba
	}
	aW = *(*int32)(unsafe.Add(a, uint32(G)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(aW)+144))
	*(*int32)(unsafe.Add(a, uint32(aW)+144)) = G
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = dK
	fN = *(*int32)(unsafe.Add(a, uint32(aW)+128))
	dL = fN - 1
	*(*int32)(unsafe.Add(a, uint32(aW)+128)) = dL
	aX = aW
	aY = dL
	aZ = dK
	goto m
bb:
	m.StepsLeft = c - 1
	Fn2247(m, G)
	a = m.M
	c = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		n = ay
		o = G
		p = aU
		q = ax
		r = cJ
		s = aV
		t = as
		u = at
		v = e
		w = au
		x = av
		y = aw
		z = g
		A = 13
		goto a
	}
	goto bc
bd:
	if ay != 0 {
		h = ay
		b7 = G
		b8 = aX
		C = ax
		b9 = aY
		be = aZ
		K = as
		L = at
		V = e
		N = au
		O = av
		H = aw
		goto w
	}
	bJ = ay
	bK = G
	bL = aX
	aA = ax
	bM = aY
	bN = aZ
	bO = as
	bP = at
	bQ = e
	bR = au
	bS = av
	bT = aw
	bU = g
	goto e
be:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a0
	bI = b + 16
	goto bf
bg:
	m.StepsLeft = c - 1
	Fn2693(m, d, az, bI)
	a = m.M
	c = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		n = bI
		o = a1
		p = az
		q = a2
		r = a3
		s = a4
		t = a5
		u = a6
		v = a7
		w = a8
		x = a9
		y = ba
		z = g
		A = 14
		goto a
	}
	goto bh
bi:
	cK = bJ
	goto bj
bk:
	if cK != 0 {
		goto f
	}
	fW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if b6 != fW {
		goto f
	}
	if bb != 0 {
		goto bA
	}
	dM = 25245775
bB:
	*(*int32)(unsafe.Add(a, uint32(b))) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB - aA
	goto bl
bA:
	dM = 25254259
	goto bB
bm:
	m.StepsLeft = c - 1
	Fn2693(m, d, 25173480, b)
	a = m.M
	c = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		n = cK
		o = bK
		p = bL
		q = aA
		r = bM
		s = bN
		t = bO
		u = bP
		v = bQ
		w = bR
		x = bS
		y = bT
		z = bU
		A = 15
		goto a
	}
	goto f
bn:
	m.G0 = b + 224
	goto bo
}
func Fn2969(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, eI, eJ, eK, eL, eM, B, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var eW, eX, eY, eZ, e0, d, aa, G, bL, aZ, cD, bM, cE, cF, a0, ab int32
	var a1, A, j, e1, e2, e3, e4, e5, e6, e7, k, e8, e9, cG, cH, fa int32
	var g, a2, l, fb, cI, fc, bN, cJ, bO, cK, cL, fd, bP, bQ, cM, cN int32
	var fe, ff, aH, am, an, aI, a3, fg, cO, cP, fh, fi, e, fj, a4, fk int32
	var fl, bR, cQ, cR, cS, cT, bS, cU, aJ, bT, cV, cW, cX, fm, ac, bU int32
	var ao, aK, f, h, fn, fo, cY, fp, c, fq, cZ, a5, fr, aL, a6, aM int32
	var c0, bV, fs, c1, c2, c3, ft, c4, c5, c6, fu, a7, S, T, P, fv int32
	var c7, c8, fw, aN, c9, da, a8, fx, bW, bX, bY, db, fy, fz, dc, a9 int32
	var bZ, dd, fA, fB, de, df, b0, dg, dh, di, b1, dj, fC, fD, dk, dl int32
	var dm, dn, do, dp, dq, ba, fE, fF, b2, b3, b4, dr, fG, fH, ds, dt int32
	var b5, du, dv, bb, b6, fI, fJ, fK, bc, fL, dw, dx, b7, fM, aO, fN int32
	var fO, fP, b8, fQ, fR, fS, aP, fT, dy, fU, fV, fW, bd, fX, fY, dz int32
	var aQ, H, V, fZ, f0, f1, f2, f3, dA, f4, be, U, f5, b9, ca, f6 int32
	var f7, f8, bf, f9, ga, dB, cb, W, gb, cc, gc, bg, dC, dD, cd, bh int32
	var gd, ge, gf, bi, gg, dE, gh, dF, aR, dG, gi, gj, gk, dH, dI, dJ int32
	var dK, dL, dM, aS, aT, aU, D, gl, dN, gm, gn, gp, gq, gr, dO, gs int32
	var gt, ad, dP, gu, gv, gw, gx, gy, gz, gA, dQ, gB, gC, bj, gD, dR int32
	var gE, dS, dT, ce, gF, dU, gG, gH, dV, dW, gI, gJ, gK, gL, gM, gN int32
	var gO, dX, gP, gQ, gR, dY, gS, E, gT, dZ, cf, gU, gV, cg, X, d0 int32
	var ch, d1, d2, d3, gW, d4, ci, d5, cj, ck, cl, bk, d6, cm, ae, Q int32
	var ap, bl, gX, gY, gZ, g0, bm, g1, g2, bn, g3, g4, af, g5, bo, g6 int32
	var g7, d7, g8, ag, g9, ha, d8, aq, hb, cn, hc, hd, he, hf, hg, bp int32
	var hh, hi, hj, hk, R, aV, co, d9, hl, hm, hn, ho, hp, hq, hr, cp int32
	var hs, ht, ea, hu, bq, eb, ec, hv, ed, cq, hw, hx, cr, hy, br, hz int32
	var hA, bs, ee, bt, hB, hC, hD, cs, hE, hF, hG, ef, ct, hH, eg, hI int32
	var eh, ei, ej, hJ, hK, hL, hM, hN, hO, bu, hP, hQ, hR, hS, hT, ek int32
	var hU, hV, bv, hW, aW, hX, hY, hZ, h0, h1, ar, h2, h3, h4, h5, h6 int32
	var h7, Y, ah, bw, el, em, en, h8, h9, ia, ib, ic, id, ie, bx, ig int32
	var by, ih, ii, ij, ik, eo, il, aX, bz, bA, ep, im, eq, in, er, es int32
	var io, ip, cu, iq, bB, ir, et, is, as, eu, ev, it, iu, bC, iv, ew int32
	var iw, ix, iy, cv, iz, ex, iA, cw, cx, cy, iB, iC, iD, iE, iF, iG int32
	var at, iH, iI, iJ, iK, iL, bD, iM, iN, iO, iP, iQ, ai, iR, iS, iT int32
	var iU, iV, iW, iX, au, aY, bE, bF, bG, ey, ez, iY, iZ, i0, i1, i2 int32
	var i3, i4, cz, i5, i6, Z, i7, eA, i8, aj, cA, i9, eB, ja, jb, jc int32
	var eC, jd, je, eD, jf, jg, jh, ji, jj, jk, ak, jl, jm, jn, jo, I int32
	var J, K, L, N, O, jp, jq, jr, js, jt, ju, jv, jw, jx, bH, jy int32
	var eE, jz, jA, jB, jC, jD, bI, jE, jF, bJ, jG, jH, jI, cB, jJ, jK int32
	var jL, jM, jN, eF, eG, eH, cC, jO, jP, bK, jQ, jR, jS, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, jT, jU, jV, n, o, p, q, r int32
	var s, t, u, v, w, x, y, jW, jX, jY, jZ, j0, j1, C, j2, j3 int32
	var j4 int32
	var j5, al, i, aG, z int64
	_, _, _ = hU, jK, jM
	F = 0
	eI = m.G1
	if eI == 2 {
		goto u
	}
	d = l0
	aa = l1
	G = l2
	bL = F
	aZ = F
	cD = F
	bM = F
	cE = F
	cF = F
	a0 = F
	ab = F
	a1 = F
	A = F
	j = F
	al = 0
v:
	e1 = m.G1
	if e1 == 2 {
		goto w
	}
	k = F
x:
	e8 = m.G1
	if e8 == 0 {
		goto y
	}
	g = cD
	a2 = cE
	l = cF
z:
	fb = m.G1
	if fb == 0 {
		goto A
	}
	aH = bL
	am = aZ
	an = bM
	aI = a2
	a3 = a1
B:
	fg = m.G1
	cO = 0
	if base.B2i32(fg == cO)|base.B2i32(k == cO) != 0 {
		goto C
	}
	e = a0
D:
	fj = m.G1
	if fj == 0 {
		goto E
	}
	ac = aH
	bU = am
	ao = an
	aK = aI
	f = ab
	h = a3
	i = al
F:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(k == 1) != 0 {
		goto G
	}
	c = bU
H:
	fq = m.G1
	if fq == 0 {
		goto I
	}
	a7 = G
	S = ac
	T = ao
	P = aK
J:
	fv = m.G1
	if fv == 0 {
		goto K
	}
	b6 = a7
L:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(k == 2) != 0 {
		goto M
	}
	bc = b6
N:
	fL = m.G1
	if fL == 0 {
		goto O
	}
	dx = bc
P:
	b7 = dx
l:
	fM = m.G1
	if fM == 0 {
		goto Q
	}
	aO = b7
R:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(k == 3) != 0 {
		goto S
	}
T:
	fP = m.G1
	if fP == 0 {
		I = aO
		J = S
		K = T
		L = P
		N = A
		O = j
		goto b
	}
	b8 = aO
U:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(k == 4) != 0 {
		goto V
	}
	aP = b8
W:
	fT = m.G1
	if aP != 0 {
		goto X
	}
	dy = 1
Y:
	if dy == 0 {
		I = aP
		J = S
		K = T
		L = P
		N = A
		O = j
		goto b
	}
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(k == 5) != 0 {
		goto Z
	}
	bd = aP
aa:
	fX = m.G1
	if fX == 0 {
		goto ab
	}
	aQ = bd
	H = S
	V = T
ac:
	fZ = m.G1
	if fZ == 0 {
		goto ad
	}
ae:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(k == 6) != 0 {
		goto af
	}
ag:
	f2 = m.G1
	if f2 == 0 {
		I = aQ
		J = H
		K = V
		L = P
		N = A
		O = j
		goto b
	}
ah:
	f3 = m.G1
	if f3 == 0 {
		goto ai
	}
	be = aQ
	U = P
aj:
	f5 = m.G1
	if f5 == 0 {
		goto ak
	}
	ca = be
al:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(k == 7) != 0 {
		goto am
	}
	bf = ca
an:
	f9 = m.G1
	if f9 == 0 {
		goto ao
	}
	dB = V
ap:
	cb = bf
	W = dB
m:
	gb = m.G1
	if gb != 0 {
		goto aq
	}
	cc = base.B2i32(W&255 == 1)
ar:
	gc = m.G1
	if cc|gc == 0 {
		goto as
	}
	cd = cc
	bh = A
at:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(k == 8) != 0 {
		goto au
	}
	bi = cd
av:
	gg = m.G1
	if gg != 0 {
		goto aw
	}
	if bi != 0 {
		I = bi
		J = H
		K = W
		L = U
		N = bh
		O = j
		goto b
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	gh = base.B2i32(dE != 1)
	if dE != 1 {
		aS = gh
		aT = H
		aU = W
		D = 0
		goto n
	}
	dF = e + 52
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = aR + 24
	gi = *(*int32)(unsafe.Add(a, uint32(aR)))
	if l != gi {
		dF = dG
		goto ax
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	dH = *(*int32)(unsafe.Add(a, uint32(gk)+76))
	if dH != 0 {
		goto ay
	}
	dI = 0
az:
	dJ = dH
	dK = aR
	dL = dG
	dM = dI
aA:
	aS = dJ
	aT = dK
	aU = dL
	D = dM
n:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(k == 9) != 0 {
		goto aB
	}
	E = j
aC:
	gT = m.G1
	if gT == 0 {
		goto aD
	}
	ae = aS
	Q = aT
	ap = aU
	bl = U
aE:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(k == 10) != 0 {
		goto aF
	}
aG:
	gZ = m.G1
	if gZ == 0 {
		goto aH
	}
	bm = bl
aI:
	g1 = m.G1
	if g1 == 0 {
		goto aJ
	}
	bn = bm
aK:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(k == 11) != 0 {
		goto aL
	}
aM:
	af = bn
aN:
	g5 = m.G1
	if g5 == 0 {
		goto aO
	}
	bo = ae
aP:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(k == 12) != 0 {
		goto aQ
	}
aR:
	d7 = bo
aS:
	g8 = m.G1
	if g8 != 0 {
		goto aT
	}
	ag = base.B2i32(D == 0)
aU:
	g9 = m.G1
	if g9 == 0 {
		goto aV
	}
	aq = ap
aW:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(k == 13) != 0 {
		goto aX
	}
aY:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(k == 14) != 0 {
		goto aZ
	}
a0:
	bv = aq
a1:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(k == 15) != 0 {
		goto a2
	}
a3:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(k == 16) != 0 {
		goto a4
	}
a5:
	I = ag
	J = Q
	K = bv
	L = af
	N = D
	O = E
b:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(k == 17) != 0 {
		goto a6
	}
a7:
	jr = m.G1
	if jr == 0 {
		goto a8
	}
	bH = d
a9:
	jy = m.G1
	if bH != 0 {
		goto ba
	}
	eE = 1
bb:
	if eE != 0 {
		goto bc
	}
bd:
	jC = m.G1
	if jC == 0 {
		goto be
	}
	bI = bH
bf:
	jE = m.G1
	if jE == 0 {
		goto bg
	}
	bJ = bI
bh:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(k == 19) != 0 {
		goto bi
	}
	cB = J
bj:
	jJ = m.G1
	if jJ == 0 {
		goto bk
	}
	eG = bJ
bl:
	eH = eG
	cC = cB
bm:
	jO = m.G1
	if jO == 0 {
		goto bn
	}
	bK = eH
bo:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(k == 20) != 0 {
		goto bp
	}
bq:
	jS = m.G1
	if jS == 0 {
		goto c
	}
	av = bK
	aw = I
	ax = cC
	ay = c
	az = K
	aA = L
	aB = e
	aC = f
	aD = h
	aE = N
	aF = O
	aG = i
d:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(k == 21) != 0 {
		goto br
	}
c:
	jV = m.G1
	if jV == 0 {
		goto bs
	}
bt:
	m.StepsLeft = b
	return
u:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + -64
	eM = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(B)))
	eO = *(*int32)(unsafe.Add(a, uint32(B)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(B)+16))
	eR = *(*int32)(unsafe.Add(a, uint32(B)+20))
	eS = *(*int32)(unsafe.Add(a, uint32(B)+24))
	eT = *(*int32)(unsafe.Add(a, uint32(B)+28))
	eU = *(*int32)(unsafe.Add(a, uint32(B)+32))
	eV = *(*int32)(unsafe.Add(a, uint32(B)+36))
	eW = *(*int32)(unsafe.Add(a, uint32(B)+40))
	eX = *(*int32)(unsafe.Add(a, uint32(B)+44))
	eY = *(*int32)(unsafe.Add(a, uint32(B)+48))
	eZ = *(*int32)(unsafe.Add(a, uint32(B)+52))
	j5 = *(*int64)(unsafe.Add(a, uint32(B)+56))
	e0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d = eN
	aa = e0
	G = eO
	bL = eP
	aZ = eQ
	cD = eR
	bM = eT
	cE = eS
	cF = eU
	a0 = eV
	ab = eW
	a1 = eX
	A = eY
	j = eZ
	al = j5
	goto v
a:
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = y
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + 4
	j1 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(C))) = n
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(C)+52)) = x
	*(*int64)(unsafe.Add(a, uint32(C)+56)) = z
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - -64
	m.StepsLeft = b
	return
w:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	k = e7
	goto x
y:
	e9 = m.G0
	cG = e9 - 144
	m.G0 = cG
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+83)))
	g = cG
	a2 = fa
	l = cH
	goto z
A:
	if a2 != 0 {
		av = d
		aw = G
		ax = bL
		ay = aZ
		az = bM
		aA = a2
		aB = a0
		aC = ab
		aD = a1
		aE = A
		aF = j
		aG = al
		goto d
	}
	cI = aa + 52
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+23)))
	if fc&1 != 0 {
		goto bu
	}
	bQ = cI
	cM = aZ
	cN = a1
bv:
	fe = *(*int32)(unsafe.Add(a, uint32(bQ)))
	ff = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	aH = bQ
	am = cM
	an = ff
	aI = fe
	a3 = cN
	goto B
bu:
	bN = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if cJ == 0 {
		goto bw
	}
	bO = bN + 12
	cK = -1
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = cK + 1
	fd = *(*int32)(unsafe.Add(a, uint32(bO)))
	if fd != cJ {
		bO = bO + 16
		cK = cL
		goto bx
	}
	bP = cL
by:
	bQ = bN + bP<<4
	cM = bN
	cN = bP
	goto bv
bw:
	bP = -32768
	goto by
C:
	cP = 0
	m.StepsLeft = b - 1
	fh = Fn2405(m, d, cP, an, aI)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		n = d
		o = G
		p = aH
		q = am
		r = an
		s = aI
		t = a0
		u = ab
		v = a3
		w = A
		x = j
		z = al
		y = cP
		goto a
	}
	e = fh
	goto D
E:
	if e == 0 {
		av = d
		aw = G
		ax = aH
		ay = am
		az = an
		aA = aI
		aB = e
		aC = ab
		aD = a3
		aE = A
		aF = j
		aG = al
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if a4 == 0 {
		goto bz
	}
	fk = *(*int32)(unsafe.Add(a, uint32(d)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+16))
	bR = fl + 12
	cQ = -1
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = cQ + 1
	cS = *(*int32)(unsafe.Add(a, uint32(bR)))
	cT = bR + 16
	if cS != a4 {
		bR = cT
		cQ = cR
		goto bA
	}
	bS = cT
	cU = cS
	aJ = cR
bB:
	if G == 0 {
		av = d
		aw = G
		ax = bS
		ay = am
		az = cU
		aA = a4
		aB = e
		aC = ab
		aD = aJ
		aE = A
		aF = j
		aG = al
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	if bT == 0 {
		av = d
		aw = G
		ax = bS
		ay = am
		az = bT
		aA = a4
		aB = e
		aC = ab
		aD = aJ
		aE = A
		aF = j
		aG = al
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cX = cW + aJ<<4
	fm = *(*int32)(unsafe.Add(a, uint32(cX)))
	ac = cV
	bU = cW
	ao = bT
	aK = cX
	f = fm
	h = aJ
	i = base.I64_extend_i32_u(cV) + 1
	goto F
bz:
	bS = aH
	cU = an
	aJ = -32768
	goto bB
G:
	m.StepsLeft = b - 1
	fo = Fn2210(m, l, i)
	a = m.M
	b = m.StepsLeft
	cY = 1
	fp = m.G1
	if fp == cY {
		n = d
		o = G
		p = ac
		q = bU
		r = ao
		s = aK
		t = e
		u = f
		v = h
		w = A
		x = j
		z = i
		y = cY
		goto a
	}
	c = fo
	goto H
I:
	if c == 0 {
		av = d
		aw = G
		ax = ac
		ay = c
		az = ao
		aA = aK
		aB = e
		aC = f
		aD = h
		aE = A
		aF = j
		aG = i
		goto d
	}
	if ac != 0 {
		goto bC
	}
bD:
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(ac+c))) = uint8(cZ)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	fr = int32(*(*int8)(unsafe.Add(a, uint32(a5)+uint32(_consts[21]))))
	if fr < cZ {
		goto bE
	}
	c4 = a5
	c5 = ao
	c6 = aK
bF:
	m.StepsLeft = b - 1
	fu = Fn2417(m, l, c, f)
	a = m.M
	b = m.StepsLeft
	a7 = fu
	S = c4
	T = c5
	P = c6
	goto J
bC:
	base.MemoryCopy(m, c, ao, ac)
	goto bD
bE:
	if a5 == 91 {
		goto bG
	}
	aL = a5
bH:
	a6 = 1
	aM = c
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+c))))
	if aL == c0 {
		goto bJ
	}
	c1 = a6
	c2 = c0
bK:
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(c2)
	c3 = 1
	a6 = c1 + c3
	aM = aM + c3
	goto bI
bG:
	aL = 93
	goto bH
bL:
	ft = 0
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(ft)
	c4 = bV
	c5 = aM
	c6 = aL
	goto bF
bJ:
	bV = a6 + 1
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(c+bV))))
	if fs != aL {
		goto bL
	}
	c1 = bV
	c2 = aL
	goto bK
K:
	if a7 != 0 {
		b7 = a7
		goto l
	}
	c7 = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if c7 < c8 {
		goto bM
	}
bN:
	bb = 0
bO:
	if bb != 0 {
		b7 = bb
		goto l
	}
	b6 = bb
	goto L
bM:
	fw = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aN = c7
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = base.B2i32(uint32(aN) < 2)
	da = fw + (aN^c9)<<4
	a8 = *(*int32)(unsafe.Add(a, uint32(da)+12))
	if f == 0 {
		goto f
	}
	fx = *(*int32)(unsafe.Add(a, uint32(da)))
	bW = fx
	bX = f
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if bY == db {
		goto bR
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[19]))))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(db)+uint32(_consts[19]))))
	if fy != fz {
		goto bS
	}
bT:
	dc = 1
	bW = bW + dc
	bX = bX + dc
	goto bQ
g:
	dv = aN + 1
	if dv != c8 {
		aN = dv
		goto bP
	}
	goto bN
f:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if de == 0 {
		goto bU
	}
	df = de
	b0 = c + 1
	dg = 0
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = (dg + df&223) * -1640531535
	di = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if di != 0 {
		df = di
		b0 = b0 + 1
		dg = dh
		goto bV
	}
	b1 = dh
bW:
	dj = *(*int32)(unsafe.Add(a, uint32(a8)+36))
	if dj != 0 {
		goto bX
	}
	dl = a8 + 28
	dm = a8 + 32
bY:
	dn = 28480084
	do = *(*int32)(unsafe.Add(a, uint32(dl)))
	if do == 0 {
		b5 = dn
		goto h
	}
	dp = dm
	dq = do
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(dp)))
	fE = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	if b1 != fE {
		goto o
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	b2 = fF
	b3 = c
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if b4 == dr {
		goto b1
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+uint32(_consts[19]))))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+uint32(_consts[19]))))
	if fG != fH {
		goto o
	}
b2:
	ds = 1
	b2 = b2 + ds
	b3 = b3 + ds
	goto b0
bS:
	if c9 != aN {
		goto g
	}
	a9 = 0
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[22]))))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(a9+f))))
	if bZ == dd {
		goto b4
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+uint32(_consts[19]))))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+uint32(_consts[19]))))
	if fA != fB {
		goto g
	}
b5:
	a9 = a9 + 1
	goto b3
bR:
	if bY != 0 {
		goto bT
	}
	goto f
b4:
	if bZ != 0 {
		goto b5
	}
	goto f
bU:
	b1 = 0
	goto bW
bX:
	fC = *(*int32)(unsafe.Add(a, uint32(a8)+24))
	fD = base.I32_rem_u_s(b1, fC)
	dk = dj + fD<<3
	dl = dk
	dm = dk + 4
	goto bY
h:
	du = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if du != 0 {
		bb = du
		goto bO
	}
	goto g
b6:
	b5 = dn
	goto h
o:
	dt = dq - 1
	if dt != 0 {
		dp = ba
		dq = dt
		goto bZ
	}
	goto b6
b1:
	if b4 != 0 {
		goto b2
	}
	b5 = ba
	goto h
M:
	m.StepsLeft = b - 1
	fJ = Fn3191(m, l, e, c)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		n = d
		o = b6
		p = S
		q = c
		r = T
		s = P
		t = e
		u = f
		v = h
		w = A
		x = j
		z = i
		y = 2
		goto a
	}
	bc = fJ
	goto N
O:
	dw = base.B2i32(bc == 0)
	if bc == 0 {
		b8 = dw
		goto U
	}
	dx = dw
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(g)+128)) = c
	aO = g + 128
	goto R
S:
	m.StepsLeft = b - 1
	Fn2254(m, d, 25206189, aO)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		n = d
		o = aO
		p = S
		q = c
		r = T
		s = P
		t = e
		u = f
		v = h
		w = A
		x = j
		z = i
		y = 3
		goto a
	}
	goto T
V:
	m.StepsLeft = b - 1
	fR = Fn3192(m, d, e)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		n = d
		o = b8
		p = S
		q = c
		r = T
		s = P
		t = e
		u = f
		v = h
		w = A
		x = j
		z = i
		y = 4
		goto a
	}
	aP = fR
	goto W
X:
	dy = fT
	goto Y
Z:
	m.StepsLeft = b - 1
	fV = Fn2993(m, d, c, 25270821, c, f)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		n = d
		o = aP
		p = S
		q = c
		r = T
		s = P
		t = e
		u = f
		v = h
		w = A
		x = j
		z = i
		y = 5
		goto a
	}
	bd = fV
	goto aa
ab:
	if bd != 0 {
		I = bd
		J = S
		K = T
		L = P
		N = A
		O = j
		goto b
	}
	fY = *(*int32)(unsafe.Add(a, uint32(e)))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	aQ = base.B2i32(dz != 2)
	H = fY
	V = dz
	goto ac
ad:
	if aQ != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2254(m, d, 25289652, g)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		n = d
		o = aQ
		p = H
		q = c
		r = V
		s = P
		t = e
		u = f
		v = h
		w = A
		x = j
		z = i
		y = 6
		goto a
	}
	goto ag
ai:
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	f4 = *(*int32)(unsafe.Add(a, uint32(dA)+388))
	be = base.B2i32(f4 == 0)
	U = dA
	goto aj
ak:
	if be != 0 {
		cb = be
		W = V
		goto m
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+201)))
	if b9 != 0 {
		cb = b9
		W = V
		goto m
	}
	ca = b9
	goto al
am:
	m.StepsLeft = b - 1
	f7 = Fn2991(m, d, 26, f, H, 0)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		n = d
		o = ca
		p = H
		q = c
		r = V
		s = U
		t = e
		u = f
		v = h
		w = A
		x = j
		z = i
		y = 7
		goto a
	}
	bf = f7
	goto an
ao:
	if bf != 0 {
		I = bf
		J = H
		K = V
		L = U
		N = A
		O = j
		goto b
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	dB = ga
	goto ap
aq:
	cc = cb
	goto ar
as:
	bg = 0
	dC = int32(*(*int16)(unsafe.Add(a, uint32(e)+34)))
	dD = base.B2i32(bg < dC)
	if bg < dC {
		aS = dD
		aT = H
		aU = W
		D = bg
		goto n
	}
	cd = dD
	bh = bg
	goto at
au:
	m.StepsLeft = b - 1
	ge = Fn3032(m, d, e)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		n = d
		o = cd
		p = H
		q = c
		r = W
		s = U
		t = e
		u = f
		v = h
		w = bh
		x = j
		z = i
		y = 8
		goto a
	}
	bi = ge
	goto av
aw:
	dJ = bi
	dK = H
	dL = W
	dM = bh
	goto aA
ay:
	dI = aR
	goto az
aB:
	dN = 0
	gm = m.G1
	if gm == 2 {
		goto b7
	}
	ad = d
	dP = dN
b8:
	gu = m.G1
	if gu == 2 {
		goto b9
	}
	dQ = dN
ca:
	gB = m.G1
	if gB == 0 {
		goto cb
	}
	bj = dP
cc:
	gD = m.G1
	if gD == 0 {
		goto cd
	}
	ce = bj
ce:
	gF = m.G1
	dU = 0
	if base.B2i32(gF == dU)|base.B2i32(dQ == dU) != 0 {
		goto cf
	}
	dV = ce
cg:
	dW = dV
ch:
	gI = m.G1
	if gI == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gS = m.G1
	if gS == 1 {
		n = d
		o = aS
		p = aT
		q = c
		r = aU
		s = U
		t = e
		u = f
		v = h
		w = D
		x = j
		z = i
		y = 9
		goto a
	}
	E = dY
	goto aC
b7:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 8
	gr = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(gr)))
	gs = *(*int32)(unsafe.Add(a, uint32(dO)))
	gt = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	ad = gs
	dP = gt
	goto b8
cj:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = 0
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = ad
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = ce
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 8
	dY = 0
	goto p
b9:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	dQ = gA
	goto ca
cb:
	gC = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	bj = gC
	goto cc
cd:
	if bj != 0 {
		dW = bj
		goto ch
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ad)+112))
	if dR == 0 {
		goto ck
	}
	dT = dR
cl:
	ce = dT
	goto ce
ck:
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+27)))
	dS = gE | 128
	*(*uint16)(unsafe.Add(a, uint32(ad)+27)) = uint16(dS)
	dT = dS
	goto cl
cf:
	m.StepsLeft = b - 1
	gG = Fn2410(m, ad)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		goto cj
	}
	dV = gG
	goto cg
ci:
	dY = dW
	goto p
aD:
	if E == 0 {
		I = aS
		J = aT
		K = aU
		L = U
		N = D
		O = E
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if dZ != 0 {
		goto cm
	}
	cf = d
cn:
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(cf)+27)))
	gV = gU | 2
	*(*uint16)(unsafe.Add(a, uint32(cf)+27)) = uint16(gV)
	cg = 0
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if X == -1 {
		bk = cg
		goto i
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if d0 == 0 {
		bk = cg
		goto i
	}
	ch = X
	d1 = d0
	d2 = cg
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d1&255) < 192 {
		goto cp
	}
	d4 = ch
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = d4 + 1
	d5 = int32(*(*int8)(unsafe.Add(a, uint32(ci))))
	if d5 < -64 {
		d4 = ci
		goto cq
	}
	cj = ci
	ck = d5
cr:
	cl = d2 + 1
	if ck&255 == 0 {
		bk = cl
		goto i
	}
	if cj != -1 {
		ch = cj
		d1 = ck
		d2 = cl
		goto co
	}
	bk = cl
i:
	*(*int32)(unsafe.Add(a, uint32(g+116))) = X
	d6 = g + 112
	*(*int32)(unsafe.Add(a, uint32(d6))) = bk
	*(*int32)(unsafe.Add(a, uint32(g+108))) = c
	*(*int32)(unsafe.Add(a, uint32(g+104))) = c
	*(*int32)(unsafe.Add(a, uint32(g+100))) = X
	*(*int32)(unsafe.Add(a, uint32(g+96))) = c
	*(*int32)(unsafe.Add(a, uint32(g+92))) = f
	cm = base.B2i32(h == 1)
	*(*int32)(unsafe.Add(a, uint32(g+88))) = cm
	*(*int32)(unsafe.Add(a, uint32(g+84))) = X
	*(*int32)(unsafe.Add(a, uint32(g+80))) = cm
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = f
	ae = X
	Q = cm
	ap = d6
	bl = g - -64
	goto aE
cm:
	cf = dZ
	goto cn
cp:
	d3 = ch + 1
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	cj = d3
	ck = gW
	goto cr
aF:
	m.StepsLeft = b - 1
	Fn3010(m, d, 25363276, bl)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		n = d
		o = ae
		p = Q
		q = c
		r = ap
		s = bl
		t = e
		u = f
		v = h
		w = D
		x = E
		z = i
		y = 10
		goto a
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	g0 = Fn2417(m, l, 25278796, f)
	a = m.M
	b = m.StepsLeft
	bm = base.B2i32(g0 == 0)
	goto aI
aJ:
	if bm != 0 {
		af = bm
		goto aN
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = g2
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = f
	bn = g + 48
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn3010(m, d, 25311915, bn)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		n = d
		o = ae
		p = Q
		q = c
		r = ap
		s = bn
		t = e
		u = f
		v = h
		w = D
		x = E
		z = i
		y = 11
		goto a
	}
	goto aM
aO:
	if Q != 0 {
		d7 = ae
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(g+36))) = c
	*(*int32)(unsafe.Add(a, uint32(g+32))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	bo = g + 16
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn3010(m, d, 25365167, bo)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		n = d
		o = bo
		p = Q
		q = c
		r = ap
		s = af
		t = e
		u = f
		v = h
		w = D
		x = E
		z = i
		y = 12
		goto a
	}
	goto aR
aT:
	ag = d7
	goto aU
aV:
	if ag != 0 {
		bv = ap
		goto a1
	}
	ha = *(*int32)(unsafe.Add(a, uint32(d)+48))
	d8 = ha + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = d8
	aq = d8
	goto aW
aX:
	cn = 0
	hc = m.G1
	if hc == 2 {
		goto cs
	}
	R = E
	aV = aq
	co = c
	d9 = cn
ct:
	hl = m.G1
	if hl == 2 {
		goto cu
	}
	cp = cn
cv:
	hs = m.G1
	ht = m.G1
	if ht != 0 {
		goto cw
	}
	ea = *(*int32)(unsafe.Add(a, uint32(R)+108))
	hu = *(*int32)(unsafe.Add(a, uint32(R)+112))
	bq = ea
	eb = base.B2i32(ea < hu)
cx:
	if eb != 0 {
		goto cy
	}
	ec = 1
cz:
	if ec != 0 {
		goto cA
	}
	br = bq
cB:
	hz = m.G1
	if hz == 0 {
		goto cC
	}
cD:
	bt = br
cE:
	hB = m.G1
	if hB == 0 {
		goto cF
	}
	cs = aV
cG:
	hE = m.G1
	if hE == 0 {
		goto cH
	}
	ct = cs
cI:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(cp == 1) != 0 {
		goto cJ
	}
j:
	hS = m.G1
	if hS == 1 {
		n = d
		o = ag
		p = Q
		q = c
		r = aq
		s = af
		t = e
		u = f
		v = h
		w = D
		x = E
		z = i
		y = 13
		goto a
	}
	goto aY
cs:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 16
	hg = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = *(*int32)(unsafe.Add(a, uint32(bp)))
	hi = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	R = hh
	aV = hk
	co = hi
	d9 = hj
	goto ct
q:
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = ej
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 4
	hO = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = R
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = eh
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = ei
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 16
	goto j
cu:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	cp = hr
	goto cv
cw:
	bq = d9
	eb = cn
	goto cx
cy:
	ec = hs
	goto cz
cA:
	hv = m.G1
	ed = 0
	if base.B2i32(hv == ed)|base.B2i32(cp == ed) != 0 {
		goto cK
	}
	cr = bq
cL:
	hy = m.G1
	if hy == 0 {
		bt = cr
		goto cE
	}
	br = cr
	goto cB
cK:
	cq = 0
	m.StepsLeft = b - 1
	hw = Fn2425(m, R, 118, cq, aV, cq)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		eh = aV
		ei = bq
		ej = cq
		goto q
	}
	cr = hw
	goto cL
cC:
	*(*int32)(unsafe.Add(a, uint32(R)+108)) = br + 1
	hA = *(*int32)(unsafe.Add(a, uint32(R)+104))
	bs = hA + br*20
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(bs)+16)) = ee
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = ee
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(bs))) = 118
	goto cD
cF:
	hC = *(*int32)(unsafe.Add(a, uint32(R)))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(hC)+83)))
	cs = hD
	goto cG
cH:
	if cs != 0 {
		goto j
	}
	hF = *(*int32)(unsafe.Add(a, uint32(R)+104))
	if bt < 0 {
		goto cM
	}
	ef = bt
cN:
	ct = hF + ef*20
	goto cI
cM:
	hG = *(*int32)(unsafe.Add(a, uint32(R)+108))
	ef = hG - 1
	goto cN
cJ:
	m.StepsLeft = b - 1
	Fn2413(m, R, ct, co, 0)
	a = m.M
	b = m.StepsLeft
	eg = 1
	hI = m.G1
	if hI == eg {
		eh = ct
		ei = bt
		ej = eg
		goto q
	}
	goto j
aZ:
	ek = 0
	m.StepsLeft = b - 1
	hU = Fn2988(m, E, 181, aq, ek, ek, D, -12)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		n = d
		o = ag
		p = Q
		q = c
		r = aq
		s = af
		t = e
		u = f
		v = h
		w = D
		x = E
		z = i
		y = 14
		goto a
	}
	goto a0
a2:
	aW = 0
	hX = m.G1
	if hX == 2 {
		goto cO
	}
	Y = d
	ah = h
	bw = 1
	el = aW
	em = aW
	en = aW
cP:
	h8 = m.G1
	if h8 == 2 {
		goto cQ
	}
	bx = aW
cR:
	ig = m.G1
	if ig != 0 {
		goto cS
	}
	by = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if by == 0 {
		goto e
	}
	ih = *(*int32)(unsafe.Add(a, uint32(Y)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+16))
	ij = *(*int32)(unsafe.Add(a, uint32(ii+ah<<4)+12))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	eo = *(*int32)(unsafe.Add(a, uint32(by)+108))
	il = *(*int32)(unsafe.Add(a, uint32(by)+112))
	aX = by
	bz = eo
	bA = ik + 1
	ep = base.B2i32(eo < il)
cT:
	im = m.G1
	eq = 0
	if ep&base.B2i32(im == eq) == eq {
		goto cU
	}
	bB = aX
cV:
	ir = m.G1
	if ir == 0 {
		goto cW
	}
	eu = bB
cX:
	ev = eu
cY:
	it = m.G1
	if it == 0 {
		goto cZ
	}
	bC = ev
c0:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(bx == 1) != 0 {
		goto c1
	}
c2:
	ix = m.G1
	if ix == 0 {
		goto c3
	}
	cv = Y
c4:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(bx == 2) != 0 {
		goto c5
	}
e:
	iK = m.G1
	if iK == 1 {
		n = d
		o = ag
		p = Q
		q = c
		r = bv
		s = af
		t = e
		u = f
		v = h
		w = D
		x = E
		z = i
		y = 15
		goto a
	}
	goto a3
cO:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 24
	h1 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(h1)))
	h2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	h3 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	h7 = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	Y = h2
	ah = h3
	bw = h4
	el = h5
	em = h7
	en = h6
	goto cP
k:
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = cy
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 4
	iG = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(at))) = cw
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = cx
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = bA
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = bz
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 24
	goto e
cQ:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 4
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	bx = ie
	goto cR
cS:
	aX = el
	bz = em
	bA = en
	ep = aW
	goto cT
cU:
	in = m.G1
	er = 0
	if base.B2i32(in == er)|base.B2i32(bx == er) != 0 {
		goto c6
	}
	cu = aX
c7:
	iq = m.G1
	if iq == 0 {
		ev = cu
		goto cY
	}
	bB = cu
	goto cV
c6:
	es = 1
	m.StepsLeft = b - 1
	io = Fn2425(m, aX, 101, ah, es, bA)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == es {
		cw = Y
		cx = aX
		cy = 0
		goto k
	}
	cu = io
	goto c7
cW:
	et = 1
	*(*int32)(unsafe.Add(a, uint32(bB)+108)) = bz + et
	is = *(*int32)(unsafe.Add(a, uint32(bB)+104))
	as = is + bz*20
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = et
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(as))) = 101
	eu = as
	goto cX
cZ:
	iu = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bC = iu
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn3012(m, bC, ah, 0, bw)
	a = m.M
	b = m.StepsLeft
	ew = 1
	iw = m.G1
	if iw == ew {
		cw = Y
		cx = bC
		cy = ew
		goto k
	}
	goto c2
c3:
	if ah == 1 {
		goto e
	}
	iy = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cv = iy
	goto c4
c5:
	ex = 1
	m.StepsLeft = b - 1
	Fn3012(m, cv, ex, 0, bw)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == ex {
		cw = cv
		cx = bC
		cy = 2
		goto k
	}
	goto e
a4:
	bD = 0
	iM = m.G1
	if iM == 2 {
		goto c8
	}
	au = d
	aY = f
	bE = Q
	bF = 25267006
	bG = bD
	ey = bD
	ez = bD
c9:
	iY = m.G1
	if iY == 2 {
		goto da
	}
	cz = bD
db:
	i5 = m.G1
	if i5 == 0 {
		goto dc
	}
	aj = ey
	cA = ez
dd:
	i9 = m.G1
	eB = 0
	if base.B2i32(i9 == eB)|base.B2i32(cz == eB) != 0 {
		goto de
	}
df:
	jb = m.G1
	if jb == 0 {
		goto dg
	}
dh:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(cz == 1) != 0 {
		goto di
	}
r:
	je = m.G1
	if je == 0 {
		goto dj
	}
s:
	jo = m.G1
	if jo == 1 {
		n = d
		o = ag
		p = Q
		q = c
		r = bv
		s = af
		t = e
		u = f
		v = h
		w = D
		x = E
		z = i
		y = 16
		goto a
	}
	goto a5
c8:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 28
	iQ = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iR = *(*int32)(unsafe.Add(a, uint32(ai)))
	iS = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	iU = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	iV = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	iW = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	iX = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	au = iR
	aY = iS
	bE = iT
	bF = iU
	bG = iV
	ey = iW
	ez = iX
	goto c9
t:
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = eD
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 4
	jk = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = au
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = bG
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = cA
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 28
	goto s
da:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 4
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	cz = i4
	goto db
dc:
	i6 = m.G0
	Z = i6 - 48
	m.G0 = Z
	i7 = int32(*(*uint16)(unsafe.Add(a, uint32(au)+27)))
	eA = 32
	i8 = i7 | eA
	*(*uint16)(unsafe.Add(a, uint32(au)+27)) = uint16(i8)
	*(*int32)(unsafe.Add(a, uint32(Z+eA))) = bG
	*(*int32)(unsafe.Add(a, uint32(Z)+28)) = bF
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = bE
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = aY
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = aY
	aj = Z
	cA = Z + 16
	goto dd
de:
	m.StepsLeft = b - 1
	Fn3010(m, au, 25377975, cA)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		eD = 0
		goto t
	}
	goto df
dg:
	if bE != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(aj))) = aY
	goto dh
di:
	m.StepsLeft = b - 1
	Fn3010(m, au, 25378150, aj)
	a = m.M
	b = m.StepsLeft
	eC = 1
	jd = m.G1
	if jd == eC {
		eD = eC
		goto t
	}
	goto r
dj:
	m.G0 = aj + 48
	goto s
a6:
	m.StepsLeft = b - 1
	Fn2774(m, l, aa)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		n = d
		o = I
		p = J
		q = c
		r = K
		s = L
		t = e
		u = f
		v = h
		w = N
		x = O
		z = i
		y = 17
		goto a
	}
	goto a7
a8:
	js = *(*int32)(unsafe.Add(a, uint32(l)+380))
	if uint32(js) <= uint32(c) {
		goto dk
	}
	jt = *(*int32)(unsafe.Add(a, uint32(l)+372))
	if uint32(jt) <= uint32(c) {
		goto dl
	}
	jv = *(*int32)(unsafe.Add(a, uint32(l)+376))
	if !(uint32(c) < uint32(jv)) {
		jw = *(*int32)(unsafe.Add(a, uint32(l)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = jw
		*(*int32)(unsafe.Add(a, uint32(l)+360)) = c
		goto c
	}
dk:
	jx = *(*int32)(unsafe.Add(a, uint32(l)+552))
	bH = base.B2i32(jx == 0)
	goto a9
dl:
	ju = *(*int32)(unsafe.Add(a, uint32(l)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = ju
	*(*int32)(unsafe.Add(a, uint32(l)+368)) = c
	goto c
ba:
	eE = jy
	goto bb
bc:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(k == 18) != 0 {
		goto dm
	}
dn:
	jB = m.G1
	if jB == 0 {
		goto c
	}
	goto bd
dm:
	m.StepsLeft = b - 1
	Fn2185(m, l, c)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		n = bH
		o = I
		p = J
		q = c
		r = K
		s = L
		t = e
		u = f
		v = h
		w = N
		x = O
		z = i
		y = 18
		goto a
	}
	goto dn
be:
	jD = *(*int32)(unsafe.Add(a, _consts[23]))
	bI = base.B2i32(jD == 0)
	goto bf
bg:
	if bI != 0 {
		eH = bI
		cC = J
		goto bm
	}
	jF = *(*int32)(unsafe.Add(a, _consts[24]))
	bJ = jF
	goto bh
bi:
	m.StepsLeft = b - 1
	jH = m.T0[bJ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		n = bJ
		o = I
		p = J
		q = c
		r = K
		s = L
		t = e
		u = f
		v = h
		w = N
		x = O
		z = i
		y = 19
		goto a
	}
	cB = jH
	goto bj
bk:
	jK = 28479688
	jL = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = jL - cB
	jM = 28479724
	jN = *(*int32)(unsafe.Add(a, _consts[26]))
	eF = jN - 1
	*(*int32)(unsafe.Add(a, _consts[26])) = eF
	eG = eF
	goto bl
bn:
	jP = *(*int32)(unsafe.Add(a, _consts[27]))
	bK = jP
	goto bo
bp:
	m.StepsLeft = b - 1
	m.T0[bK].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		n = bK
		o = I
		p = cC
		q = c
		r = K
		s = L
		t = e
		u = f
		v = h
		w = N
		x = O
		z = i
		y = 20
		goto a
	}
	goto bq
br:
	m.StepsLeft = b - 1
	Fn2774(m, l, aa)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		n = av
		o = aw
		p = ax
		q = ay
		r = az
		s = aA
		t = aB
		u = aC
		v = aD
		w = aE
		x = aF
		z = aG
		y = 21
		goto a
	}
	goto c
bs:
	m.G0 = g + 144
	goto bt
}
func Fn2973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, eL, eM, eN, eO, eP, C, eQ, eR, eS, eT, eU, eV, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, c, aj, ak, aW, cL, cM, cN, cO, aX, bQ, bR int32
	var aY, ac, ad, e4, e5, e6, e7, e8, e9, fa, i, fb, fc, cP, cQ, cR int32
	var fd, cS, aZ, bS, cT, cU, bT, fe, cV, bU, cW, cX, cY, cZ, c0, c1 int32
	var ff, fg, al, a0, h, j, N, ae, bV, O, fh, c2, c3, fi, fj, e int32
	var fk, fl, aJ, c4, fm, fn, c5, fo, a1, fp, c6, c7, bW, aK, aL, fq int32
	var fr, aM, fs, ft, fu, A, fv, bX, bY, bZ, c8, c9, b0, fw, da, b1 int32
	var db, fx, dc, fy, ax, a2, af, g, ay, P, f, fz, dd, fA, a3, fB int32
	var fC, fD, az, fE, b2, a4, b3, fF, de, df, b4, dg, fG, a5, dh, di int32
	var am, a6, aA, fH, fI, fJ, d, fK, dj, a7, fL, a8, a9, aN, dk, b5 int32
	var fM, dl, dm, dn, fN, do, dp, ba, dq, dr, ds, b6, fO, dt, du, bb int32
	var fP, dv, dw, dx, dy, fQ, fR, b7, b8, b9, dz, fS, fT, dA, dB, dC int32
	var dD, bc, dE, fU, fV, ca, cb, cc, dF, fW, fX, dG, dH, bd, cd, an int32
	var be, y, fY, fZ, f0, f1, f2, H, B, f3, bf, f4, f5, f6, f7, f8 int32
	var ao, f9, ga, gb, gc, gd, ge, gf, aB, aO, bg, bh, bi, dI, dJ, gg int32
	var gh, gi, gj, gk, gl, gm, ce, gn, gp, ag, gq, dK, gr, ap, cf, gs int32
	var dL, gt, gu, gv, dM, gw, gx, dN, gy, gz, gA, gB, gC, gD, aq, gE int32
	var gF, gG, gH, gI, dO, gJ, gK, gL, gM, gN, cg, gO, gP, gQ, bj, ch int32
	var dP, gR, gS, gT, gU, gV, gW, gX, ci, gY, gZ, bk, bl, g0, dQ, g1 int32
	var g2, dR, g3, dS, g4, g5, dT, g6, g7, g8, g9, ha, hb, cj, hc, hd int32
	var he, hf, hg, dU, bm, hh, dV, ck, cl, hi, bn, hj, hk, hl, hm, hn int32
	var aC, ho, hp, hq, hr, hs, cm, aP, dW, dX, dY, ht, hu, hv, hw, hx int32
	var hy, hz, dZ, hA, d0, cn, aD, hB, co, hC, d1, aQ, cp, cq, hD, d2 int32
	var hE, hF, Q, hG, d3, cr, hH, bo, bp, bq, d4, d5, hI, d6, d7, d8 int32
	var hJ, d9, br, hK, hL, hM, hN, hO, hP, hQ, aE, hR, hS, hT, ea, hU int32
	var D, hV, eb, cs, hW, hX, hY, aR, hZ, ec, h0, h1, h2, bs, h3, h4 int32
	var h5, ed, h6, ee, bt, ar, h7, h8, h9, bu, ia, ef, bv, ct, ib, ic int32
	var bw, bx, id, aS, ie, ig, ih, ii, ij, aF, ik, il, im, in, io, ip int32
	var ah, as, by, eg, eh, ei, iq, ir, is, it, iu, iv, iw, bz, ix, bA int32
	var iy, iz, iA, iB, ej, iC, aT, bB, bC, ek, iD, el, iE, em, en, iF int32
	var iG, cu, iH, bD, iI, eo, iJ, aG, ep, eq, iK, iL, bE, iM, er, iN int32
	var iO, iP, cv, iQ, es, iR, cw, cx, cy, iS, iT, iU, iV, iW, iX, aH int32
	var iY, iZ, i0, i1, i2, cz, i3, i4, i5, i6, i7, at, i8, i9, ja, jb int32
	var jc, jd, je, aI, aU, bF, bG, bH, et, eu, jf, jg, jh, ji, jj, jk int32
	var jl, cA, jm, jn, ai, jo, ev, jp, au, cB, jq, ew, jr, js, jt, ex int32
	var ju, jv, ey, jw, jx, jy, jz, jA, jB, av, jC, jD, jE, jF, cC, cD int32
	var cE, jG, ez, I, z, J, K, L, jH, jI, jJ, jK, cF, jL, jM, eA int32
	var jN, eB, jO, aV, jP, eC, jQ, jR, jS, jT, jU, bI, jV, jW, bJ, jX int32
	var jY, jZ, cG, j0, j1, j2, j3, j4, eD, eE, eF, cH, j5, j6, bK, j7 int32
	var j8, bL, aw, j9, ka, kb, kc, kd, ke, kf, bM, kg, eG, kh, ki, kj int32
	var kk, kl, bN, km, kn, bO, ko, kp, kq, cI, kr, ks, kt, ku, kv, eH int32
	var eI, eJ, cJ, kw, kx, bP, ky, kz, kA, R, S, T, U, V, W, X int32
	var Y, Z, aa, kB, kC, kD, k, l, n, o, p, q, r, s, t, u int32
	var v, kE, kF, kG, kH, kI, kJ, E, kK, kL, kM int32
	var kN, F, x, kO, eK, cK, ab, w int64
	_, _, _, _ = j1, j3, ks, ku
	G = 0
	eL = m.G1
	if eL == 2 {
		goto x
	}
	c = l0
	aj = l1
	ak = l2
	aW = l3
	cL = G
	cM = G
	cN = G
	cO = G
	aX = G
	bQ = G
	bR = G
	aY = G
	ac = G
	ad = G
	F = 0
y:
	e4 = m.G1
	if e4 == 2 {
		goto z
	}
	i = G
A:
	fb = m.G1
	if fb == 0 {
		goto B
	}
	al = cL
	a0 = cM
	h = cN
	j = cO
	N = aX
	ae = bQ
	bV = bR
	O = aY
C:
	fh = m.G1
	c2 = 0
	if base.B2i32(fh == c2)|base.B2i32(i == c2) != 0 {
		goto D
	}
	e = bV
E:
	fk = m.G1
	fl = m.G1
	if fl != 0 {
		goto F
	}
	aJ = base.B2i32(e == 0)
G:
	if aJ != 0 {
		goto H
	}
	c4 = 1
I:
	if c4 == 0 {
		R = c
		S = ak
		T = al
		U = aJ
		V = N
		W = ae
		X = e
		Y = O
		Z = ac
		aa = ad
		ab = F
		goto b
	}
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(i == 1) != 0 {
		goto J
	}
	a1 = aJ
K:
	fp = m.G1
	if fp == 0 {
		goto L
	}
	aK = al
	aL = a1
M:
	fq = m.G1
	if fq == 0 {
		goto N
	}
	aM = ak
O:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(i == 2) != 0 {
		goto P
	}
Q:
	fu = m.G1
	if fu == 0 {
		R = c
		S = aM
		T = aK
		U = aL
		V = N
		W = ae
		X = e
		Y = O
		Z = ac
		aa = ad
		ab = F
		goto b
	}
	A = aM
R:
	fv = m.G1
	if fv == 0 {
		goto S
	}
	ax = aK
	a2 = aL
	af = N
	g = ae
	ay = O
	P = ac
	f = ad
T:
	fz = m.G1
	if fz == 0 {
		goto U
	}
	a3 = a2
V:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(i == 3) != 0 {
		goto W
	}
	az = ax
X:
	fE = m.G1
	if fE == 0 {
		goto Y
	}
	a4 = az
	b3 = a3
i:
	fF = m.G1
	if fF == 0 {
		goto Z
	}
	df = b3
aa:
	b4 = a4
	dg = df
ab:
	fG = m.G1
	if fG == 0 {
		goto ac
	}
	am = b4
	a6 = dg
	aA = ay
	x = F
ad:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(i == 4) != 0 {
		goto ae
	}
	d = af
af:
	fK = m.G1
	if fK == 0 {
		goto ag
	}
	cd = am
	an = a6
	be = aA
	y = P
ah:
	fY = m.G1
	if fY == 0 {
		goto ai
	}
aj:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(i == 5) != 0 {
		goto ak
	}
al:
	f1 = m.G1
	if f1 == 0 {
		goto am
	}
an:
	f2 = m.G1
	if f2 == 0 {
		goto ao
	}
	H = cd
	B = be
ap:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(i == 6) != 0 {
		goto aq
	}
ar:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(i == 7) != 0 {
		goto as
	}
at:
	hg = m.G1
	if hg == 0 {
		goto au
	}
	ck = A
	cl = an
av:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(i == 8) != 0 {
		goto aw
	}
	D = cl
ax:
	hV = m.G1
	if hV == 0 {
		goto ay
	}
	cs = ck
az:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(i == 9) != 0 {
		goto aA
	}
	aR = cs
aB:
	hZ = m.G1
	if aR != 0 {
		goto aC
	}
	ec = 1
aD:
	if ec == 0 {
		cC = aR
		cD = H
		cE = e
		goto j
	}
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(i == 10) != 0 {
		goto aE
	}
	bs = aR
aF:
	h3 = m.G1
	if h3 == 0 {
		goto aG
	}
	bt = bs
	ar = H
aH:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(i == 11) != 0 {
		goto aI
	}
aJ:
	h9 = m.G1
	if h9 != 0 {
		goto aK
	}
	bu = base.B2i32(g == 1)
aL:
	ia = m.G1
	if ia == 0 {
		goto aM
	}
	bv = bu
	ct = e
aN:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(i == 12) != 0 {
		goto aO
	}
aP:
	bw = bv
	bx = ct
aQ:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(i == 13) != 0 {
		goto aR
	}
aS:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(i == 14) != 0 {
		goto aT
	}
aU:
	cC = bw
	cD = ar
	cE = bx
j:
	jG = m.G1
	if jG != 0 {
		goto aV
	}
	ez = D
aW:
	I = cC
	z = ez
	J = D
	K = cE
	L = B
k:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(i == 15) != 0 {
		goto aX
	}
aY:
	jJ = m.G1
	if jJ == 0 {
		goto aZ
	}
	cF = c
a0:
	jL = m.G1
	if jL == 0 {
		goto a1
	}
	aV = cF
a2:
	jP = m.G1
	if aV != 0 {
		goto a3
	}
	eC = 1
a4:
	if eC != 0 {
		goto a5
	}
a6:
	jT = m.G1
	if jT == 0 {
		goto a7
	}
	bI = aV
a8:
	jV = m.G1
	if jV == 0 {
		goto a9
	}
	bJ = bI
ba:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(i == 17) != 0 {
		goto bb
	}
	cG = g
bc:
	j0 = m.G1
	if j0 == 0 {
		goto bd
	}
	eE = bJ
be:
	eF = eE
	cH = cG
bf:
	j5 = m.G1
	if j5 == 0 {
		goto bg
	}
	bK = eF
bh:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(i == 18) != 0 {
		goto bi
	}
bj:
	bL = bK
	aw = cH
e:
	j9 = m.G1
	if j9 == 0 {
		goto bk
	}
	bM = bL
bl:
	kg = m.G1
	if bM != 0 {
		goto bm
	}
	eG = 1
bn:
	if eG != 0 {
		goto bo
	}
bp:
	kk = m.G1
	if kk == 0 {
		goto bq
	}
	bN = bM
br:
	km = m.G1
	if km == 0 {
		goto bs
	}
	bO = bN
bt:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(i == 20) != 0 {
		goto bu
	}
	cI = aw
bv:
	kr = m.G1
	if kr == 0 {
		goto bw
	}
	eI = bO
bx:
	eJ = eI
	cJ = cI
by:
	kw = m.G1
	if kw == 0 {
		goto bz
	}
	bP = eJ
bA:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(i == 21) != 0 {
		goto bB
	}
bC:
	kA = m.G1
	if kA == 0 {
		goto c
	}
	R = bP
	S = I
	T = z
	U = J
	V = d
	W = cJ
	X = K
	Y = L
	Z = y
	aa = f
	ab = x
b:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(i == 22) != 0 {
		goto bD
	}
c:
	kD = m.G1
	if kD == 0 {
		goto bE
	}
bF:
	m.StepsLeft = b
	return
x:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + -64
	eP = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(C)))
	eR = *(*int32)(unsafe.Add(a, uint32(C)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(C)+16))
	eU = *(*int32)(unsafe.Add(a, uint32(C)+20))
	eV = *(*int32)(unsafe.Add(a, uint32(C)+24))
	eW = *(*int32)(unsafe.Add(a, uint32(C)+28))
	eX = *(*int32)(unsafe.Add(a, uint32(C)+32))
	eY = *(*int32)(unsafe.Add(a, uint32(C)+36))
	eZ = *(*int32)(unsafe.Add(a, uint32(C)+40))
	e0 = *(*int32)(unsafe.Add(a, uint32(C)+44))
	e1 = *(*int32)(unsafe.Add(a, uint32(C)+48))
	e2 = *(*int32)(unsafe.Add(a, uint32(C)+52))
	kN = *(*int64)(unsafe.Add(a, uint32(C)+56))
	e3 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c = eQ
	aj = e3
	ak = eR
	aW = eS
	cL = eT
	cM = eU
	cN = eV
	cO = eW
	aX = eX
	bQ = eY
	bR = eZ
	aY = e0
	ac = e1
	ad = e2
	F = kN
	goto y
a:
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = v
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 4
	kJ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(E)+52)) = u
	*(*int64)(unsafe.Add(a, uint32(E)+56)) = w
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM - -64
	m.StepsLeft = b
	return
z:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	i = fa
	goto A
B:
	fc = m.G0
	cP = fc - 96
	m.G0 = cP
	cQ = aj + 52
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+23)))
	if fd&1 != 0 {
		goto bG
	}
	cX = aX
	cY = bQ
	cZ = bR
	c0 = aY
	c1 = cQ
bH:
	ff = *(*int32)(unsafe.Add(a, uint32(c1)))
	fg = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	al = ff
	a0 = fg
	h = cR
	j = cP
	N = cX
	ae = cY
	bV = cZ
	O = c0
	goto C
bG:
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if aZ == 0 {
		goto bI
	}
	bS = cS + 12
	cT = -1
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = cT + 1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	fe = base.B2i32(aZ != bT)
	if aZ != bT {
		bS = bS + 16
		cT = cU
		goto bJ
	}
	cV = fe
	bU = cU
	cW = bT
bK:
	cX = cV
	cY = bU
	cZ = aZ
	c0 = cW
	c1 = bU<<4 + cS
	goto bH
bI:
	cV = aX
	bU = -32768
	cW = aY
	goto bK
D:
	c3 = 0
	m.StepsLeft = b - 1
	fi = Fn2405(m, c, c3, a0, al)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		k = c
		l = ak
		n = al
		o = a0
		p = N
		q = ae
		r = bV
		s = O
		t = ac
		u = ad
		w = F
		v = c3
		goto a
	}
	e = fi
	goto E
F:
	aJ = a0
	goto G
H:
	c4 = fk
	goto I
J:
	m.StepsLeft = b - 1
	fn = Fn3192(m, c, e)
	a = m.M
	b = m.StepsLeft
	c5 = 1
	fo = m.G1
	if fo == c5 {
		k = c
		l = ak
		n = al
		o = aJ
		p = N
		q = ae
		r = e
		s = O
		t = ac
		u = ad
		w = F
		v = c5
		goto a
	}
	a1 = fn
	goto K
L:
	if a1 != 0 {
		R = c
		S = ak
		T = al
		U = a1
		V = N
		W = ae
		X = e
		Y = O
		Z = ac
		aa = ad
		ab = F
		goto b
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	if c6 == 2 {
		goto bL
	}
	c7 = 0
bM:
	if c6 == 1 {
		goto bN
	}
	bW = c7
bO:
	aK = bW
	aL = base.B2i32(bW == 0)
	goto M
bL:
	c7 = 25172552
	goto bM
bN:
	bW = 25270444
	goto bO
N:
	if aL != 0 {
		A = ak
		goto R
	}
	fr = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = fr
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = aK
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = 25252845
	aM = j + 80
	goto O
P:
	m.StepsLeft = b - 1
	Fn2254(m, c, 25371336, aM)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		k = c
		l = aM
		n = aK
		o = aL
		p = N
		q = ae
		r = e
		s = O
		t = ac
		u = ad
		w = F
		v = 2
		goto a
	}
	goto Q
S:
	bX = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if bY == 0 {
		goto bP
	}
	bZ = bX + 12
	c8 = -1
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = c8 + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	fw = base.B2i32(bY != b0)
	if bY != b0 {
		bZ = bZ + 16
		c8 = c9
		goto bQ
	}
	da = fw
	b1 = c9
	db = b0
bR:
	fx = *(*int32)(unsafe.Add(a, uint32(bX+b1<<4)))
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	fy = *(*int32)(unsafe.Add(a, uint32(dc)+388))
	ax = dc
	a2 = base.B2i32(fy == 0)
	af = da
	g = b1
	ay = db
	P = bX
	f = fx
	goto T
bP:
	da = N
	b1 = -32768
	db = O
	goto bR
U:
	if a2 != 0 {
		a4 = ax
		b3 = a2
		goto i
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+201)))
	if dd != 0 {
		a4 = ax
		b3 = dd
		goto i
	}
	fA = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = fA
	goto V
W:
	m.StepsLeft = b - 1
	fC = Fn2991(m, c, 26, f, a3, 0)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		k = c
		l = A
		n = ax
		o = a3
		p = af
		q = g
		r = e
		s = ay
		t = P
		u = f
		w = F
		v = 3
		goto a
	}
	az = fC
	goto X
Y:
	b2 = base.B2i32(A == 0)
	if A == 0 {
		R = c
		S = A
		T = az
		U = b2
		V = af
		W = g
		X = e
		Y = ay
		Z = P
		aa = f
		ab = F
		goto b
	}
	if az != 0 {
		R = c
		S = A
		T = az
		U = b2
		V = af
		W = g
		X = e
		Y = ay
		Z = P
		aa = f
		ab = F
		goto b
	}
	b4 = az
	dg = b2
	goto ab
Z:
	de = base.B2i32(A == 0)
	if A == 0 {
		R = c
		S = A
		T = a4
		U = de
		V = af
		W = g
		X = e
		Y = ay
		Z = P
		aa = f
		ab = F
		goto b
	}
	df = de
	goto aa
ac:
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	dh = base.B2i32(a5 == 0)
	if a5 == 0 {
		R = c
		S = A
		T = b4
		U = dh
		V = af
		W = g
		X = e
		Y = a5
		Z = P
		aa = f
		ab = F
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(A)+4))
	am = di
	a6 = dh
	aA = a5
	x = base.I64_extend_i32_u(di) + 1
	goto ad
ae:
	m.StepsLeft = b - 1
	fI = Fn2210(m, h, x)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		k = c
		l = A
		n = am
		o = a6
		p = af
		q = g
		r = e
		s = aA
		t = P
		u = f
		w = x
		v = 4
		goto a
	}
	d = fI
	goto af
ag:
	if d == 0 {
		R = c
		S = A
		T = am
		U = a6
		V = d
		W = g
		X = e
		Y = aA
		Z = P
		aa = f
		ab = x
		goto b
	}
	if am != 0 {
		goto bS
	}
bT:
	dj = 0
	*(*uint8)(unsafe.Add(a, uint32(am+d))) = uint8(dj)
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	fL = int32(*(*int8)(unsafe.Add(a, uint32(a7)+uint32(_consts[21]))))
	if fL < dj {
		goto bU
	}
	do = a7
	dp = aA
bV:
	ba = 0
	if d == ba {
		bb = ba
		goto l
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dq == 0 {
		bb = ba
		goto l
	}
	dr = dq
	ds = ba
	b6 = d + 1
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(dr&255)+uint32(_consts[19]))))
	dt = fO + ds
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if du != 0 {
		dr = du
		ds = dt
		b6 = b6 + 1
		goto bW
	}
	bb = dt
l:
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+34)))
	dv = bb & 255
	dw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(e+bb&15)+64)))
	dy = dw + dx*12
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+7)))
	if dv != fQ {
		goto m
	}
	fR = *(*int32)(unsafe.Add(a, uint32(dy)))
	b7 = fR
	b8 = d
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if b9 == dz {
		goto bY
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[19]))))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+uint32(_consts[19]))))
	if fS != fT {
		goto m
	}
bZ:
	dA = 1
	b7 = b7 + dA
	b8 = b8 + dA
	goto bX
bS:
	base.MemoryCopy(m, d, aA, am)
	goto bT
bU:
	if a7 == 91 {
		goto b0
	}
	a8 = a7
b1:
	a9 = 1
	aN = d
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(a9+d))))
	if dk == a8 {
		goto b3
	}
	dl = a9
	dm = dk
b4:
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(dm)
	dn = 1
	a9 = dl + dn
	aN = aN + dn
	goto b2
b0:
	a8 = 93
	goto b1
b5:
	fN = 0
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(fN)
	do = b5
	dp = aN
	goto bV
b3:
	b5 = a9 + 1
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(d+b5))))
	if a8 != fM {
		goto b5
	}
	dl = b5
	dm = a8
	goto b4
b6:
	cd = do
	an = base.B2i32(0 <= bd)
	be = dp
	y = bd
	goto ah
f:
	goto b6
m:
	dB = 1
	dC = base.I32_extend16_s(fP)
	if dC <= dB {
		goto b7
	}
	dD = dC
b8:
	bc = 0
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = dw + bc*12
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+7)))
	if fU != dv {
		goto n
	}
	fV = *(*int32)(unsafe.Add(a, uint32(dE)))
	ca = fV
	cb = d
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if cc == dF {
		goto cb
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[19]))))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+uint32(_consts[19]))))
	if fW != fX {
		goto n
	}
cc:
	dG = 1
	ca = ca + dG
	cb = cb + dG
	goto ca
bY:
	if b9 != 0 {
		goto bZ
	}
	bd = dx
	goto f
b7:
	dD = dB
	goto b8
cd:
	bd = -1
	goto f
n:
	dH = bc + 1
	if dH != dD {
		bc = dH
		goto b9
	}
	goto cd
cb:
	if cc != 0 {
		goto cc
	}
	bd = bc
	goto f
ai:
	if an != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn2254(m, c, 25373055, j)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		k = c
		l = A
		n = cd
		o = an
		p = d
		q = g
		r = e
		s = be
		t = y
		u = f
		w = x
		v = 5
		goto a
	}
	goto al
am:
	I = A
	z = 0
	J = an
	K = e
	L = be
	goto k
ao:
	H = 0
	B = base.B2i32(g == 1)
	goto ap
aq:
	bf = 0
	f4 = m.G1
	if f4 == 2 {
		goto ce
	}
	aB = c
	aO = f
	bg = B
	bh = 25403579
	bi = bf
	dI = bf
	dJ = bf
cf:
	gg = m.G1
	if gg == 2 {
		goto cg
	}
	ce = bf
ch:
	gn = m.G1
	if gn == 0 {
		goto ci
	}
	ap = dI
	cf = dJ
cj:
	gs = m.G1
	dL = 0
	if base.B2i32(gs == dL)|base.B2i32(ce == dL) != 0 {
		goto ck
	}
cl:
	gu = m.G1
	if gu == 0 {
		goto cm
	}
cn:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(ce == 1) != 0 {
		goto co
	}
o:
	gx = m.G1
	if gx == 0 {
		goto cp
	}
p:
	gH = m.G1
	if gH == 1 {
		k = c
		l = A
		n = H
		o = an
		p = d
		q = g
		r = e
		s = B
		t = y
		u = f
		w = x
		v = 6
		goto a
	}
	goto ar
ce:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 28
	f8 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	ga = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	ge = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	gf = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	aB = f9
	aO = ga
	bg = gb
	bh = gc
	bi = gd
	dI = ge
	dJ = gf
	goto cf
q:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = dN
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aB
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = bi
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = cf
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 28
	goto p
cg:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	ce = gm
	goto ch
ci:
	gp = m.G0
	ag = gp - 48
	m.G0 = ag
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+27)))
	dK = 32
	gr = gq | dK
	*(*uint16)(unsafe.Add(a, uint32(aB)+27)) = uint16(gr)
	*(*int32)(unsafe.Add(a, uint32(ag+dK))) = bi
	*(*int32)(unsafe.Add(a, uint32(ag)+28)) = bh
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = bg
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = aO
	ap = ag
	cf = ag + 16
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn3010(m, aB, 25377975, cf)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		dN = 0
		goto q
	}
	goto cl
cm:
	if bg != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(ap))) = aO
	goto cn
co:
	m.StepsLeft = b - 1
	Fn3010(m, aB, 25378150, ap)
	a = m.M
	b = m.StepsLeft
	dM = 1
	gw = m.G1
	if gw == dM {
		dN = dM
		goto q
	}
	goto o
cp:
	m.G0 = ap + 48
	goto p
as:
	dO = 0
	gJ = m.G1
	if gJ == 2 {
		goto cq
	}
	bj = c
	ch = B
	dP = dO
cr:
	gR = m.G1
	if gR == 2 {
		goto cs
	}
	ci = dO
ct:
	gY = m.G1
	if gY == 0 {
		goto cu
	}
	bl = dP
cv:
	g0 = m.G1
	dQ = 0
	if base.B2i32(g0 == dQ)|base.B2i32(ci == dQ) != 0 {
		goto cw
	}
cx:
	g2 = m.G1
	if ch != 0 {
		goto cy
	}
	dR = 1
cz:
	if dR != 0 {
		goto cA
	}
cB:
	g5 = m.G1
	if g5 == 0 {
		goto cC
	}
r:
	hf = m.G1
	if hf == 1 {
		k = c
		l = A
		n = H
		o = an
		p = d
		q = g
		r = e
		s = B
		t = y
		u = f
		w = x
		v = 7
		goto a
	}
	goto at
cq:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 12
	gN = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(cg)))
	gP = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	bj = gO
	ch = gP
	dP = gQ
	goto cr
s:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = dT
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 4
	hb = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = bj
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = bl
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 12
	goto r
cs:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	ci = gX
	goto ct
cu:
	gZ = m.G0
	bk = gZ - 16
	m.G0 = bk
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(bk))) = f
	bl = bk
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn3010(m, bj, 25369678, bl)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		dT = 0
		goto s
	}
	goto cx
cy:
	dR = g2
	goto cz
cA:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(ci == 1) != 0 {
		goto cD
	}
cE:
	goto cB
cD:
	m.StepsLeft = b - 1
	Fn3010(m, bj, 25369825, 0)
	a = m.M
	b = m.StepsLeft
	dS = 1
	g4 = m.G1
	if g4 == dS {
		dT = dS
		goto s
	}
	goto cE
cC:
	m.G0 = bl + 16
	goto r
au:
	dU = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if dU != 0 {
		goto cF
	}
	bm = c
cG:
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(bm)+27)))
	dV = hh | 2
	*(*uint16)(unsafe.Add(a, uint32(bm)+27)) = uint16(dV)
	ck = dV
	cl = bm
	goto av
cF:
	bm = dU
	goto cG
aw:
	bn = 0
	hj = m.G1
	if hj == 2 {
		goto cH
	}
	cm = h
	aP = aW
	dW = bn
	dX = bn
	dY = bn
	eK = 0
cI:
	ht = m.G1
	if ht == 2 {
		goto cJ
	}
	dZ = bn
cK:
	hA = m.G1
	if hA == 0 {
		goto cL
	}
	cn = dW
	aD = dX
cM:
	hB = m.G1
	if hB == 0 {
		goto cN
	}
	aQ = aP
	cp = cn
	cq = dY
	cK = eK
cO:
	hD = m.G1
	d2 = 0
	if base.B2i32(hD == d2)|base.B2i32(dZ == d2) != 0 {
		goto cP
	}
	Q = cp
cQ:
	hG = m.G1
	if hG == 0 {
		goto cR
	}
	d9 = aD
cS:
	br = d9
g:
	hK = m.G1
	if hK == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hU = m.G1
	if hU == 1 {
		k = c
		l = ck
		n = H
		o = cl
		p = d
		q = g
		r = e
		s = B
		t = y
		u = f
		w = x
		v = 8
		goto a
	}
	D = ea
	goto ax
cH:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 28
	hn = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(hn)))
	ho = *(*int32)(unsafe.Add(a, uint32(aC)))
	hp = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	hq = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	hr = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	kO = *(*int64)(unsafe.Add(a, uint32(aC)+20))
	hs = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	cm = ho
	aP = hs
	dW = hp
	dX = hq
	dY = hr
	eK = kO
	goto cI
cU:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = 0
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = cm
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = cq
	*(*int64)(unsafe.Add(a, uint32(aE)+20)) = cK
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 28
	ea = 0
	goto t
cJ:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 4
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	dZ = hz
	goto cK
cL:
	d0 = 0
	cn = base.B2i32(aP == d0)
	aD = d0
	goto cM
cN:
	if cn != 0 {
		br = aD
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(aP)))
	hC = base.B2i32(co == 0)
	if co == 0 {
		br = aD
		goto g
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	aQ = d1
	cp = hC
	cq = co
	cK = base.I64_extend_i32_u(d1) + 1
	goto cO
cP:
	m.StepsLeft = b - 1
	hE = Fn2210(m, cm, cK)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		goto cU
	}
	Q = hE
	goto cQ
cR:
	if Q == 0 {
		br = aD
		goto g
	}
	if aQ != 0 {
		goto cV
	}
cW:
	d3 = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ+Q))) = uint8(d3)
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	hH = int32(*(*int8)(unsafe.Add(a, uint32(cr)+uint32(_consts[21]))))
	if hH < d3 {
		goto cX
	}
cY:
	d9 = Q
	goto cS
cV:
	base.MemoryCopy(m, Q, cq, aQ)
	goto cW
cX:
	if cr == 91 {
		goto cZ
	}
	bo = cr
c0:
	bp = 1
	bq = Q
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(bp+Q))))
	if d4 == bo {
		goto c2
	}
	d6 = d4
	d7 = bp
c3:
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(d6)
	d8 = 1
	bp = d7 + d8
	bq = bq + d8
	goto c1
cZ:
	bo = 93
	goto c0
c4:
	hJ = 0
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(hJ)
	goto cY
c2:
	d5 = bp + 1
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(Q+d5))))
	if bo != hI {
		goto c4
	}
	d6 = bo
	d7 = d5
	goto c3
cT:
	ea = br
	goto t
ay:
	eb = base.B2i32(D == 0)
	if D == 0 {
		I = eb
		z = H
		J = D
		K = e
		L = B
		goto k
	}
	cs = eb
	goto az
aA:
	m.StepsLeft = b - 1
	hX = Fn3196(m, c, e, d, 25237478)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		k = c
		l = cs
		n = H
		o = D
		p = d
		q = g
		r = e
		s = B
		t = y
		u = f
		w = x
		v = 9
		goto a
	}
	aR = hX
	goto aB
aC:
	ec = hZ
	goto aD
aE:
	m.StepsLeft = b - 1
	h1 = Fn3196(m, c, e, D, 25224345)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		k = c
		l = aR
		n = H
		o = D
		p = d
		q = g
		r = e
		s = B
		t = y
		u = f
		w = x
		v = 10
		goto a
	}
	bs = h1
	goto aF
aG:
	if bs != 0 {
		cC = bs
		cD = H
		cE = e
		goto j
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(h4))))
	ed = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(j+76))) = ed
	*(*int32)(unsafe.Add(a, uint32(j+72))) = B
	*(*int32)(unsafe.Add(a, uint32(j - -64))) = D
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(h5)+uint32(_consts[21]))))
	ee = h6 & 128
	*(*int32)(unsafe.Add(a, uint32(j+68))) = ee
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = ed
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = f
	bt = j + 48
	ar = ee
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn3010(m, c, 25360310, bt)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		k = c
		l = bt
		n = ar
		o = D
		p = d
		q = g
		r = e
		s = B
		t = y
		u = f
		w = x
		v = 11
		goto a
	}
	goto aJ
aK:
	bu = bt
	goto aL
aM:
	if bu != 0 {
		bw = bu
		bx = e
		goto aQ
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(j+32))) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ef
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = f
	bv = j + 16
	ct = ef
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn3010(m, c, 25365036, bv)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		k = c
		l = bv
		n = ar
		o = D
		p = d
		q = g
		r = ct
		s = B
		t = y
		u = f
		w = x
		v = 12
		goto a
	}
	goto aP
aR:
	aS = 0
	ie = m.G1
	if ie == 2 {
		goto c5
	}
	ah = c
	as = g
	by = 1
	eg = aS
	eh = aS
	ei = aS
c6:
	iq = m.G1
	if iq == 2 {
		goto c7
	}
	bz = aS
c8:
	ix = m.G1
	if ix != 0 {
		goto c9
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if bA == 0 {
		goto d
	}
	iy = *(*int32)(unsafe.Add(a, uint32(ah)))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+16))
	iA = *(*int32)(unsafe.Add(a, uint32(iz+as<<4)+12))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	ej = *(*int32)(unsafe.Add(a, uint32(bA)+108))
	iC = *(*int32)(unsafe.Add(a, uint32(bA)+112))
	aT = bA
	bB = ej
	bC = iB + 1
	ek = base.B2i32(ej < iC)
da:
	iD = m.G1
	el = 0
	if ek&base.B2i32(iD == el) == el {
		goto db
	}
	bD = aT
dc:
	iI = m.G1
	if iI == 0 {
		goto dd
	}
	ep = bD
de:
	eq = ep
df:
	iK = m.G1
	if iK == 0 {
		goto dg
	}
	bE = eq
dh:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(bz == 1) != 0 {
		goto di
	}
dj:
	iO = m.G1
	if iO == 0 {
		goto dk
	}
	cv = ah
dl:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(bz == 2) != 0 {
		goto dm
	}
d:
	i1 = m.G1
	if i1 == 1 {
		k = c
		l = bw
		n = ar
		o = D
		p = d
		q = g
		r = bx
		s = B
		t = y
		u = f
		w = x
		v = 13
		goto a
	}
	goto aS
c5:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 24
	ij = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(ij)))
	ik = *(*int32)(unsafe.Add(a, uint32(aF)))
	il = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	im = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	in = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	io = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	ip = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	ah = ik
	as = il
	by = im
	eg = in
	eh = ip
	ei = io
	goto c6
h:
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = cy
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 4
	iX = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = cw
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = cx
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = bC
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = bB
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 24
	goto d
c7:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 4
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	bz = iw
	goto c8
c9:
	aT = eg
	bB = eh
	bC = ei
	ek = aS
	goto da
db:
	iE = m.G1
	em = 0
	if base.B2i32(iE == em)|base.B2i32(bz == em) != 0 {
		goto dn
	}
	cu = aT
do:
	iH = m.G1
	if iH == 0 {
		eq = cu
		goto df
	}
	bD = cu
	goto dc
dn:
	en = 1
	m.StepsLeft = b - 1
	iF = Fn2425(m, aT, 101, as, en, bC)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == en {
		cw = ah
		cx = aT
		cy = 0
		goto h
	}
	cu = iF
	goto do
dd:
	eo = 1
	*(*int32)(unsafe.Add(a, uint32(bD)+108)) = bB + eo
	iJ = *(*int32)(unsafe.Add(a, uint32(bD)+104))
	aG = iJ + bB*20
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = eo
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(aG))) = 101
	ep = aG
	goto de
dg:
	iL = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	bE = iL
	goto dh
di:
	m.StepsLeft = b - 1
	Fn3012(m, bE, as, 0, by)
	a = m.M
	b = m.StepsLeft
	er = 1
	iN = m.G1
	if iN == er {
		cw = ah
		cx = bE
		cy = er
		goto h
	}
	goto dj
dk:
	if as == 1 {
		goto d
	}
	iP = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	cv = iP
	goto dl
dm:
	es = 1
	m.StepsLeft = b - 1
	Fn3012(m, cv, es, 0, by)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == es {
		cw = cv
		cx = bE
		cy = 2
		goto h
	}
	goto d
aT:
	cz = 0
	i3 = m.G1
	if i3 == 2 {
		goto dp
	}
	aI = c
	aU = f
	bF = B
	bG = 25267006
	bH = 1
	et = cz
	eu = cz
dq:
	jf = m.G1
	if jf == 2 {
		goto dr
	}
	cA = cz
ds:
	jm = m.G1
	if jm == 0 {
		goto dt
	}
	au = et
	cB = eu
du:
	jq = m.G1
	ew = 0
	if base.B2i32(jq == ew)|base.B2i32(cA == ew) != 0 {
		goto dv
	}
dw:
	js = m.G1
	if js == 0 {
		goto dx
	}
dy:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(cA == 1) != 0 {
		goto dz
	}
u:
	jv = m.G1
	if jv == 0 {
		goto dA
	}
v:
	jF = m.G1
	if jF == 1 {
		k = c
		l = bw
		n = ar
		o = D
		p = d
		q = g
		r = bx
		s = B
		t = y
		u = f
		w = x
		v = 14
		goto a
	}
	goto aU
dp:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 28
	i7 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(i7)))
	i8 = *(*int32)(unsafe.Add(a, uint32(at)))
	i9 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ja = *(*int32)(unsafe.Add(a, uint32(at)+8))
	jb = *(*int32)(unsafe.Add(a, uint32(at)+12))
	jc = *(*int32)(unsafe.Add(a, uint32(at)+16))
	jd = *(*int32)(unsafe.Add(a, uint32(at)+20))
	je = *(*int32)(unsafe.Add(a, uint32(at)+24))
	aI = i8
	aU = i9
	bF = ja
	bG = jb
	bH = jc
	et = jd
	eu = je
	goto dq
w:
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = ey
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 4
	jB = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aI
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = bH
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(av)+24)) = cB
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + 28
	goto v
dr:
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji - 4
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	cA = jl
	goto ds
dt:
	jn = m.G0
	ai = jn - 48
	m.G0 = ai
	jo = int32(*(*uint16)(unsafe.Add(a, uint32(aI)+27)))
	ev = 32
	jp = jo | ev
	*(*uint16)(unsafe.Add(a, uint32(aI)+27)) = uint16(jp)
	*(*int32)(unsafe.Add(a, uint32(ai+ev))) = bH
	*(*int32)(unsafe.Add(a, uint32(ai)+28)) = bG
	*(*int32)(unsafe.Add(a, uint32(ai)+24)) = bF
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = aU
	au = ai
	cB = ai + 16
	goto du
dv:
	m.StepsLeft = b - 1
	Fn3010(m, aI, 25377975, cB)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		ey = 0
		goto w
	}
	goto dw
dx:
	if bF != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(au))) = aU
	goto dy
dz:
	m.StepsLeft = b - 1
	Fn3010(m, aI, 25378150, au)
	a = m.M
	b = m.StepsLeft
	ex = 1
	ju = m.G1
	if ju == ex {
		ey = ex
		goto w
	}
	goto u
dA:
	m.G0 = au + 48
	goto v
aV:
	ez = cD
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn2774(m, h, aj)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		k = c
		l = I
		n = z
		o = J
		p = d
		q = g
		r = K
		s = L
		t = y
		u = f
		w = x
		v = 15
		goto a
	}
	goto aY
aZ:
	jK = *(*int32)(unsafe.Add(a, uint32(h)+380))
	cF = base.B2i32(uint32(jK) <= uint32(d))
	goto a0
a1:
	if cF != 0 {
		goto dB
	}
	jM = *(*int32)(unsafe.Add(a, uint32(h)+372))
	if uint32(jM) <= uint32(d) {
		goto dC
	}
	jN = *(*int32)(unsafe.Add(a, uint32(h)+376))
	if !(uint32(d) < uint32(jN)) {
		eB = *(*int32)(unsafe.Add(a, uint32(h)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = eB
		*(*int32)(unsafe.Add(a, uint32(h)+360)) = d
		bL = eB
		aw = g
		goto e
	}
dB:
	jO = *(*int32)(unsafe.Add(a, uint32(h)+552))
	aV = base.B2i32(jO == 0)
	goto a2
dC:
	eA = *(*int32)(unsafe.Add(a, uint32(h)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = eA
	*(*int32)(unsafe.Add(a, uint32(h)+368)) = d
	bL = eA
	aw = g
	goto e
a3:
	eC = jP
	goto a4
a5:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(i == 16) != 0 {
		goto dD
	}
dE:
	jS = m.G1
	if jS == 0 {
		bL = aV
		aw = g
		goto e
	}
	goto a6
dD:
	m.StepsLeft = b - 1
	Fn2185(m, h, d)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		k = aV
		l = I
		n = z
		o = J
		p = d
		q = g
		r = K
		s = L
		t = y
		u = f
		w = x
		v = 16
		goto a
	}
	goto dE
a7:
	jU = *(*int32)(unsafe.Add(a, _consts[23]))
	bI = base.B2i32(jU == 0)
	goto a8
a9:
	if bI != 0 {
		eF = bI
		cH = g
		goto bf
	}
	jW = *(*int32)(unsafe.Add(a, _consts[24]))
	bJ = jW
	goto ba
bb:
	m.StepsLeft = b - 1
	jY = m.T0[bJ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		k = bJ
		l = I
		n = z
		o = J
		p = d
		q = g
		r = K
		s = L
		t = y
		u = f
		w = x
		v = 17
		goto a
	}
	cG = jY
	goto bc
bd:
	j1 = 28479688
	j2 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = j2 - cG
	j3 = 28479724
	j4 = *(*int32)(unsafe.Add(a, _consts[26]))
	eD = j4 - 1
	*(*int32)(unsafe.Add(a, _consts[26])) = eD
	eE = eD
	goto be
bg:
	j6 = *(*int32)(unsafe.Add(a, _consts[27]))
	bK = j6
	goto bh
bi:
	m.StepsLeft = b - 1
	m.T0[bK].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		k = bK
		l = I
		n = z
		o = J
		p = d
		q = cH
		r = K
		s = L
		t = y
		u = f
		w = x
		v = 18
		goto a
	}
	goto bj
bk:
	if z == 0 {
		goto c
	}
	ka = *(*int32)(unsafe.Add(a, uint32(h)+380))
	if uint32(ka) <= uint32(z) {
		goto dF
	}
	kb = *(*int32)(unsafe.Add(a, uint32(h)+372))
	if uint32(kb) <= uint32(z) {
		goto dG
	}
	kd = *(*int32)(unsafe.Add(a, uint32(h)+376))
	if !(uint32(z) < uint32(kd)) {
		ke = *(*int32)(unsafe.Add(a, uint32(h)+360))
		*(*int32)(unsafe.Add(a, uint32(z))) = ke
		*(*int32)(unsafe.Add(a, uint32(h)+360)) = z
		goto c
	}
dF:
	kf = *(*int32)(unsafe.Add(a, uint32(h)+552))
	bM = base.B2i32(kf == 0)
	goto bl
dG:
	kc = *(*int32)(unsafe.Add(a, uint32(h)+368))
	*(*int32)(unsafe.Add(a, uint32(z))) = kc
	*(*int32)(unsafe.Add(a, uint32(h)+368)) = z
	goto c
bm:
	eG = kg
	goto bn
bo:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(i == 19) != 0 {
		goto dH
	}
dI:
	kj = m.G1
	if kj == 0 {
		goto c
	}
	goto bp
dH:
	m.StepsLeft = b - 1
	Fn2185(m, h, z)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		k = bM
		l = I
		n = z
		o = J
		p = d
		q = aw
		r = K
		s = L
		t = y
		u = f
		w = x
		v = 19
		goto a
	}
	goto dI
bq:
	kl = *(*int32)(unsafe.Add(a, _consts[23]))
	bN = base.B2i32(kl == 0)
	goto br
bs:
	if bN != 0 {
		eJ = bN
		cJ = aw
		goto by
	}
	kn = *(*int32)(unsafe.Add(a, _consts[24]))
	bO = kn
	goto bt
bu:
	m.StepsLeft = b - 1
	kp = m.T0[bO].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		k = bO
		l = I
		n = z
		o = J
		p = d
		q = aw
		r = K
		s = L
		t = y
		u = f
		w = x
		v = 20
		goto a
	}
	cI = kp
	goto bv
bw:
	ks = 28479688
	kt = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = kt - cI
	ku = 28479724
	kv = *(*int32)(unsafe.Add(a, _consts[26]))
	eH = kv - 1
	*(*int32)(unsafe.Add(a, _consts[26])) = eH
	eI = eH
	goto bx
bz:
	kx = *(*int32)(unsafe.Add(a, _consts[27]))
	bP = kx
	goto bA
bB:
	m.StepsLeft = b - 1
	m.T0[bP].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		k = bP
		l = I
		n = z
		o = J
		p = d
		q = cJ
		r = K
		s = L
		t = y
		u = f
		w = x
		v = 21
		goto a
	}
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn2774(m, h, aj)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		k = R
		l = S
		n = T
		o = U
		p = V
		q = W
		r = X
		s = Y
		t = Z
		u = aa
		w = ab
		v = 22
		goto a
	}
	goto c
bE:
	m.G0 = j + 96
	goto bF
}
func Fn3348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d7, d8, d9, ea, eb, e, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, Q, X, an, bo, bp, bZ, b0, b1, b2, K int32
	var bq, b3, ao, b4, b5, er, es, et, eu, ev, ew, ex, n, ey, aT, b6 int32
	var b7, b8, ez, eA, eB, eC, E, ap, R, c, aq, d, br, ar, eD, b9 int32
	var eE, ca, eF, eG, as, eH, f, eI, eJ, aU, eK, aV, eL, cb, aW, eM int32
	var bs, ah, cc, cd, ce, cf, bt, cg, ch, ci, bu, cj, ck, eN, at, cl int32
	var cm, L, au, eO, cn, eP, eQ, co, eR, bv, eS, bw, eT, eU, eV, cp int32
	var av, eW, cq, cr, aX, aw, ax, g, eX, aY, h, eY, eZ, cs, e0, ay int32
	var az, ai, l, e1, ct, e2, e3, e4, bx, e5, by, e6, cu, aA, cv, cw int32
	var cx, cy, cz, e7, cA, cB, e8, aZ, aB, Y, e9, cC, fa, cD, fb, fc int32
	var bz, fd, a0, fe, cE, Z, bA, cF, cG, cH, cI, ff, cJ, fg, aC, a1 int32
	var fh, cK, fi, bB, fj, fk, bC, fl, a2, fm, cL, fn, aD, fo, cM, cN int32
	var cO, aE, cP, fp, cQ, cR, fq, a3, aF, aG, fr, cS, fs, a4, ft, fu int32
	var fv, fw, fx, aa, fy, fz, fA, fB, fC, fD, fE, N, a5, a6, a7, a8 int32
	var bD, cT, fF, fG, fH, fI, fJ, fK, fL, cU, fM, fN, cV, fO, a9, cW int32
	var cX, fP, cY, fQ, fR, bE, fS, ba, fT, fU, ab, bF, bG, fV, fW, fX int32
	var fY, cZ, fZ, f0, f1, f2, f3, f4, f5, ac, f6, f7, f8, c0, f9, bH int32
	var ga, bb, gb, gc, S, c1, gd, c2, bI, c3, ge, c4, gf, c5, c6, gg int32
	var c7, c8, c9, da, db, dc, ad, dd, de, df, gh, dg, gi, aj, bc, aH int32
	var gj, dh, gk, gl, gm, bJ, gn, bd, gp, di, ak, dj, dk, dl, bK, gq int32
	var be, dm, dn, do, dp, dq, dr, ds, dt, gr, gs, bL, du, dv, bM, dw int32
	var dx, bf, F, gt, dy, gu, gv, O, bN, i, gw, gx, gy, ae, gz, bg int32
	var gA, dz, gB, al, aI, gC, dA, gD, gE, gF, bO, gG, bP, gH, dB, am int32
	var dC, dD, dE, bQ, bR, T, gI, dF, U, bS, gJ, bT, gK, gL, gM, dG int32
	var gN, gO, gP, bU, p, gQ, dH, V, dI, dJ, gR, dK, aJ, bh, gS, gT int32
	var dL, bi, bV, gU, aK, aL, gV, aM, dM, dN, gW, dO, gX, gY, bj, af int32
	var aN, gZ, dP, g0, g1, g2, dQ, g3, bk, g4, dR, aO, dS, dT, bW, bX int32
	var g5, g6, q, r, g7, g8, aP, ag, k, g9, dU, dV, dW, dX, P, s int32
	var bl, ha, dY, dZ, d0, hb, aQ, bm, d1, hc, aR, aS, hd, d2, d3, d4 int32
	var d5, G, H, I, J, he, bY, hf, hg, t, u, v, w, x, y, z int32
	var A, B, hh, hi, hj, hk, hl, hm, j, hn, ho, hp int32
	var hq, bn, W, C, d6, D int64
	o = 0
	d7 = m.G1
	if d7 == 2 {
		goto o
	}
	Q = l0
	X = l1
	an = l2
	bo = l3
	bp = l4
	bZ = o
	b0 = o
	b1 = o
	b2 = o
	K = o
	bq = o
	b3 = o
	ao = o
	b4 = o
	b5 = o
	bn = 0
p:
	er = m.G1
	if er == 2 {
		goto q
	}
	n = o
r:
	ey = m.G1
	if ey == 0 {
		goto s
	}
	E = bo
	ap = bZ
	R = b0
	c = b1
	aq = b2
	d = b3
	br = b4
	ar = b5
t:
	eD = m.G1
	if ap != 0 {
		goto u
	}
	b9 = 1
v:
	if b9 == 0 {
		f = ap
		goto j
	}
	eE = m.G1
	ca = 0
	if base.B2i32(eE == ca)|base.B2i32(n == ca) != 0 {
		goto w
	}
	as = ap
x:
	eH = m.G1
	if eH == 0 {
		goto y
	}
	f = as
j:
	eI = m.G1
	if eI == 0 {
		goto z
	}
	L = aq
	au = bq
	W = bn
A:
	eO = m.G1
	if au != 0 {
		goto B
	}
	cn = 1
C:
	if cn != 0 {
		goto D
	}
	bw = au
E:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(n == 2) != 0 {
		goto F
	}
	cp = bw
G:
	av = cp
H:
	eW = m.G1
	if eW == 0 {
		goto I
	}
	cr = E
J:
	aX = cr
	aw = f
	ax = L
	g = av
	C = W
h:
	eX = m.G1
	if eX == 0 {
		goto K
	}
	aY = aX
	h = ao
L:
	eY = m.G1
	if eY == 0 {
		goto M
	}
	ay = aY
	az = aw
	ai = R
	l = ax
N:
	e1 = m.G1
	if az != 0 {
		goto O
	}
	ct = 1
P:
	if ct != 0 {
		goto Q
	}
	by = ay
R:
	e6 = m.G1
	if e6 == 0 {
		goto S
	}
	cv = az
	cw = ai
T:
	cx = by
	cy = cv
	cz = cw
U:
	e7 = m.G1
	if e7 == 0 {
		goto V
	}
	aZ = cx
	aB = cy
	Y = cz
W:
	e9 = m.G1
	if aB != 0 {
		goto X
	}
	cC = 1
Y:
	if cC != 0 {
		goto Z
	}
	a0 = aZ
aa:
	fe = m.G1
	if fe == 0 {
		goto ab
	}
	cF = a0
	cG = aB
ac:
	cH = cF
	cI = cG
ad:
	ff = m.G1
	if ff == 0 {
		goto ae
	}
	aC = cH
	a1 = cI
af:
	fh = m.G1
	if aC != 0 {
		goto ag
	}
	cK = 1
ah:
	if cK != 0 {
		goto ai
	}
	a2 = a1
aj:
	fm = m.G1
	if fm == 0 {
		goto ak
	}
	cM = aC
	cN = Y
al:
	cO = cM
	aE = a2
	cP = cN
am:
	fp = m.G1
	if fp == 0 {
		goto an
	}
	a3 = cO
	aF = cP
	aG = K
ao:
	fr = m.G1
	if aF != 0 {
		goto ap
	}
	cS = 1
aq:
	if cS != 0 {
		goto ar
	}
	bb = a3
as:
	gb = m.G1
	if gb == 0 {
		goto at
	}
	c2 = aF
au:
	bI = bb
	c3 = c2
av:
	ge = m.G1
	if ge == 0 {
		goto aw
	}
	c9 = bI
	da = aE
	db = c3
	dc = aG
ax:
	ad = c9
	dd = da
	de = db
	df = dc
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gh = m.G1
	if gh == 0 {
		goto az
	}
	aj = dd
	bc = de
	aH = df
aA:
	gj = m.G1
	if aH != 0 {
		goto aB
	}
	dh = 1
aC:
	if dh != 0 {
		goto aD
	}
	bd = bc
aE:
	gp = m.G1
	if gp == 0 {
		goto aF
	}
	dj = bd
	dk = aH
aG:
	dl = dj
	bK = dk
aH:
	gq = m.G1
	if gq == 0 {
		goto aI
	}
	dn = ad
	do = dl
aJ:
	dp = dn
	dq = aj
	dr = do
	ds = l
	dt = bK
aK:
	gr = m.G1
	gs = m.G1
	if gs != 0 {
		goto aL
	}
	bL = base.B2i32(uint32(ar) <= uint32(d))
aM:
	if bL != 0 {
		goto aN
	}
	du = 1
aO:
	if du != 0 {
		goto aP
	}
aQ:
	hg = m.G1
	if hg == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 68
	eb = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(e)))
	ed = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eh = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ei = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ej = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ek = *(*int32)(unsafe.Add(a, uint32(e)+36))
	el = *(*int32)(unsafe.Add(a, uint32(e)+40))
	em = *(*int32)(unsafe.Add(a, uint32(e)+44))
	en = *(*int32)(unsafe.Add(a, uint32(e)+48))
	eo = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ep = *(*int32)(unsafe.Add(a, uint32(e)+56))
	hq = *(*int64)(unsafe.Add(a, uint32(e)+60))
	eq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = ec
	X = eq
	an = ed
	bo = ee
	bp = ef
	bZ = eg
	b0 = eh
	b1 = ei
	b2 = ej
	K = ek
	bq = em
	b3 = el
	ao = en
	b4 = eo
	b5 = ep
	bn = hq
	goto p
a:
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = B
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 4
	hm = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bp
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = br
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = ar
	*(*int64)(unsafe.Add(a, uint32(j)+60)) = D
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 68
	m.StepsLeft = b
	return 0
q:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	n = ex
	goto r
s:
	aT = *(*int32)(unsafe.Add(a, uint32(X)+88))
	b6 = *(*int32)(unsafe.Add(a, uint32(aT)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)+48))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(aT)+24)))
	*(*int32)(unsafe.Add(a, uint32(Q)+48)) = b7 + (b8 + bo)
	ez = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(aT)+46)))
	eB = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	eC = *(*int32)(unsafe.Add(a, uint32(Q)))
	E = eC
	ap = eB
	R = b7
	c = ez
	aq = b6
	d = eA
	br = aT
	ar = b8
	goto t
u:
	b9 = eD
	goto v
w:
	m.StepsLeft = b - 1
	eF = Fn3132(m, E, aq)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		t = E
		u = ap
		v = R
		w = aq
		x = K
		y = bq
		z = d
		A = ao
		D = bn
		B = 0
		goto a
	}
	as = eF
	goto x
y:
	if as != 0 {
		f = as
		goto j
	}
	aX = E
	aw = as
	ax = aq
	g = 0
	C = bn
	goto h
z:
	if f&3 == 0 {
		ah = f
		goto d
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eJ == 0 {
		goto aS
	}
	aU = f + 1
	if aU&3 == 0 {
		ah = aU
		goto d
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if eK == 0 {
		at = aU
		goto e
	}
	aV = f + 2
	if aV&3 == 0 {
		ah = aV
		goto d
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if eL == 0 {
		at = aV
		goto e
	}
	cb = 3
	aW = f + cb
	if aW&cb == 0 {
		ah = aW
		goto d
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if eM == 0 {
		at = aW
		goto e
	}
	bs = f + 4
	if bs&3 != 0 {
		at = bs
		goto e
	}
	ah = bs
d:
	cc = ah - 5
	cd = ah - 4
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = 4
	cf = cc + ce
	bt = cd + ce
	cg = *(*int32)(unsafe.Add(a, uint32(bt)))
	ch = -2139062144
	if (16843008-cg|cg)&ch == ch {
		cc = cf
		cd = bt
		goto aT
	}
	ci = cf
	bu = bt
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = 1
	ck = ci + cj
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if eN != 0 {
		ci = ck
		bu = bu + cj
		goto aU
	}
	at = ck
e:
	cl = at - f
aV:
	cm = cl + 1
	L = cm
	au = base.B2i32(E == 0)
	W = base.I64_extend_i32_u(cm)
	goto A
aS:
	cl = 0
	goto aV
B:
	cn = eO
	goto C
D:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(n == 1) != 0 {
		goto aW
	}
	bv = au
aX:
	eS = m.G1
	if eS == 0 {
		av = bv
		goto H
	}
	bw = bv
	goto E
aW:
	m.StepsLeft = b - 1
	eQ = Fn2210(m, E, W)
	a = m.M
	b = m.StepsLeft
	co = 1
	eR = m.G1
	if eR == co {
		t = E
		u = f
		v = R
		w = L
		x = K
		y = au
		z = d
		A = ao
		D = W
		B = co
		goto a
	}
	bv = eQ
	goto aX
F:
	m.StepsLeft = b - 1
	eU = Fn2194(m, W)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		t = E
		u = f
		v = R
		w = L
		x = K
		y = bw
		z = d
		A = ao
		D = W
		B = 2
		goto a
	}
	cp = eU
	goto G
I:
	if av == 0 {
		goto aY
	}
	cq = base.B2i32(L == 0)
	if L == 0 {
		aX = cq
		aw = f
		ax = L
		g = av
		C = W
		goto h
	}
	base.MemoryCopy(m, av, f, L)
	cr = cq
	goto J
aY:
	aX = E
	aw = f
	ax = L
	g = 0
	C = W
	goto h
K:
	aY = base.B2i32(d == 0)
	h = R + 1
	goto L
M:
	if aY != 0 {
		dp = aY
		dq = aw
		dr = R
		ds = ax
		dt = K
		goto aK
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+108))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ay = R + d
	az = base.B2i32(cs < e0)
	ai = cs
	l = eZ
	goto N
O:
	ct = e1
	goto P
Q:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(n == 3) != 0 {
		goto aZ
	}
	bx = ay
a0:
	e5 = m.G1
	if e5 == 0 {
		cx = bx
		cy = az
		cz = ai
		goto U
	}
	by = bx
	goto R
aZ:
	m.StepsLeft = b - 1
	e3 = Fn2425(m, c, 76, 0, h, ay)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		t = ay
		u = az
		v = ai
		w = l
		x = K
		y = g
		z = d
		A = h
		D = C
		B = 3
		goto a
	}
	bx = e3
	goto a0
S:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ai + 1
	cu = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aA = cu + ai*20
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(aA))) = 76
	cv = cu
	cw = aA
	goto T
V:
	if an != 0 {
		goto a1
	}
	cA = 35
a2:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+108))
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aZ = cB
	aB = base.B2i32(cB < e8)
	Y = cA
	goto W
a1:
	cA = 31
	goto a2
X:
	cC = e9
	goto Y
Z:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(n == 4) != 0 {
		goto a3
	}
	bz = aZ
a4:
	fd = m.G1
	if fd == 0 {
		cH = bz
		cI = aB
		goto ad
	}
	a0 = bz
	goto aa
a3:
	cD = 0
	m.StepsLeft = b - 1
	fb = Fn2425(m, c, Y, l, cD, cD)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		t = aZ
		u = aB
		v = Y
		w = l
		x = K
		y = g
		z = d
		A = h
		D = C
		B = 4
		goto a
	}
	bz = fb
	goto a4
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = a0 + 1
	cE = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Z = cE + a0*20
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = bA
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = l
	*(*uint16)(unsafe.Add(a, uint32(Z)+2)) = uint16(bA)
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(Z)+1)) = uint8(bA)
	cF = Z
	cG = cE
	goto ac
ae:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fg = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aC = base.B2i32(cJ < fg)
	a1 = cJ
	goto af
ag:
	cK = fh
	goto ah
ai:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(n == 5) != 0 {
		goto a5
	}
	bC = a1
a6:
	fl = m.G1
	if fl == 0 {
		cO = aC
		aE = bC
		cP = Y
		goto am
	}
	a2 = bC
	goto aj
a5:
	bB = 0
	m.StepsLeft = b - 1
	fj = Fn2425(m, c, 9, bB, bB, bB)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		t = aC
		u = a1
		v = Y
		w = l
		x = K
		y = g
		z = d
		A = h
		D = C
		B = 5
		goto a
	}
	bC = fj
	goto a6
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = a2 + 1
	cL = a2 * 20
	fn = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aD = cL + fn
	d6 = 0
	*(*int64)(unsafe.Add(a, uint32(aD)+1)) = d6
	fo = 9
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(fo)
	*(*int64)(unsafe.Add(a, uint32(aD)+9)) = d6
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = 0
	cM = aD
	cN = cL
	goto al
an:
	if an != 0 {
		goto a7
	}
	cQ = 24
a8:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fq = *(*int32)(unsafe.Add(a, uint32(c)+112))
	a3 = cR
	aF = base.B2i32(cR < fq)
	aG = cQ
	goto ao
a7:
	cQ = 21
	goto a8
ap:
	cS = fr
	goto aq
ar:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(n == 6) != 0 {
		goto a9
	}
	bH = a3
ba:
	ga = m.G1
	if ga == 0 {
		bI = bH
		c3 = aF
		goto av
	}
	bb = bH
	goto as
a9:
	a4 = 0
	ft = m.G1
	if ft == 2 {
		goto bb
	}
	N = c
	a5 = aG
	a6 = l
	a7 = a4
	a8 = h
	bD = d
	cT = a4
bc:
	fF = m.G1
	if fF == 2 {
		goto bd
	}
	cU = a4
be:
	fM = m.G1
	fN = m.G1
	if fN != 0 {
		goto bf
	}
	cV = *(*int32)(unsafe.Add(a, uint32(N)+108))
	fO = *(*int32)(unsafe.Add(a, uint32(N)+112))
	a9 = cV
	cW = base.B2i32(cV < fO)
bg:
	if cW != 0 {
		goto bh
	}
	cX = 1
bi:
	if cX != 0 {
		goto bj
	}
	ba = a9
bk:
	fT = m.G1
	if fT == 0 {
		goto bl
	}
bm:
	bG = ba
bn:
	fV = m.G1
	if fV == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f9 = m.G1
	if f9 == 1 {
		t = a3
		u = aE
		v = aF
		w = l
		x = aG
		y = g
		z = d
		A = h
		D = C
		B = 6
		goto a
	}
	bH = c0
	goto ba
bb:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 28
	fx = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(aa)))
	fz = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	fD = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	fE = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	N = fy
	a5 = fz
	a6 = fA
	a7 = fB
	a8 = fC
	bD = fD
	cT = fE
	goto bc
bp:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = 0
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = N
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = bD
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = a9
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 28
	c0 = 0
	goto k
bd:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	cU = fL
	goto be
bf:
	a9 = cT
	cW = a4
	goto bg
bh:
	cX = fM
	goto bi
bj:
	fP = m.G1
	cY = 0
	if base.B2i32(fP == cY)|base.B2i32(cU == cY) != 0 {
		goto bq
	}
	bE = a9
br:
	fS = m.G1
	if fS == 0 {
		bG = bE
		goto bn
	}
	ba = bE
	goto bk
bq:
	m.StepsLeft = b - 1
	fQ = Fn2425(m, N, a5, a6, a7, a8)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		goto bp
	}
	bE = fQ
	goto br
bl:
	*(*int32)(unsafe.Add(a, uint32(N)+108)) = ba + 1
	fU = *(*int32)(unsafe.Add(a, uint32(N)+104))
	ab = fU + ba*20
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bF
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = a6
	*(*uint16)(unsafe.Add(a, uint32(ab)+2)) = uint16(bF)
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(ab)+1)) = uint8(bF)
	goto bm
bo:
	fW = *(*int32)(unsafe.Add(a, uint32(N)))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(fW)+83)))
	if fX == 0 {
		goto bs
	}
bt:
	c0 = bG
	goto k
bs:
	fY = *(*int32)(unsafe.Add(a, uint32(N)+104))
	cZ = fY + bG*20
	*(*int32)(unsafe.Add(a, uint32(cZ)+16)) = bD
	fZ = 253
	*(*uint8)(unsafe.Add(a, uint32(cZ)+1)) = uint8(fZ)
	goto bt
at:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bb + 1
	gc = *(*int32)(unsafe.Add(a, uint32(c)+104))
	S = gc + bb*20
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = h
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = l
	*(*uint16)(unsafe.Add(a, uint32(S)+2)) = uint16(c1)
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aG)
	gd = 253
	*(*uint8)(unsafe.Add(a, uint32(S)+1)) = uint8(gd)
	c2 = S
	goto au
aw:
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = bI
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	gf = *(*int32)(unsafe.Add(a, uint32(c)))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(gf)+83)))
	if c5 != 0 {
		goto bu
	}
	c6 = aE * 20
	gg = *(*int32)(unsafe.Add(a, uint32(c)+104))
	c7 = c6
	c8 = c6 + gg
bv:
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = c4
	c9 = 0
	da = c7
	db = c4
	dc = c5
	goto ax
bu:
	c7 = aE
	c8 = 28480104
	goto bv
az:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+108))
	gi = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aj = ad + h
	bc = dg
	aH = base.B2i32(dg < gi)
	goto aA
aB:
	dh = gj
	goto aC
aD:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(n == 7) != 0 {
		goto bw
	}
	bJ = bc
bx:
	gn = m.G1
	if gn == 0 {
		dl = bJ
		bK = aH
		goto aH
	}
	bd = bJ
	goto aE
bw:
	m.StepsLeft = b - 1
	gl = Fn2425(m, c, 95, l, ad, aj)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		t = ad
		u = aj
		v = bc
		w = l
		x = aH
		y = g
		z = d
		A = h
		D = C
		B = 7
		goto a
	}
	bJ = gl
	goto bx
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bd + 1
	di = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ak = di + bd*20
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(ak))) = 95
	dj = ak
	dk = di
	goto aG
aI:
	be = ad + 1
	dm = base.B2i32(d != be)
	if d != be {
		ad = be
		dd = aj
		de = dm
		df = bK
		goto ay
	}
	dn = be
	do = dm
	goto aJ
aL:
	bL = dp
	goto aM
aN:
	du = gr
	goto aO
aP:
	dv = bL
	bM = dq
	dw = dr
	dx = ds
	bf = dt
	F = d
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = m.G1
	if gt == 0 {
		goto bz
	}
	O = dv
	bN = dw
	i = dx
bA:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(n == 8) != 0 {
		goto bB
	}
	ae = bN
bC:
	gz = m.G1
	if gz != 0 {
		goto bD
	}
	bg = base.B2i32(ae == i)
bE:
	gA = m.G1
	if gA == 0 {
		goto bF
	}
	al = bg
	aI = bf
bG:
	gC = m.G1
	if aI != 0 {
		goto bH
	}
	dA = 1
bI:
	if dA != 0 {
		goto bJ
	}
	bP = ae
bK:
	gH = m.G1
	if gH == 0 {
		goto bL
	}
	dD = al
	dE = aI
bM:
	bQ = dD
	bR = bP
	T = dE
l:
	gI = m.G1
	if gI == 0 {
		goto bN
	}
	U = bQ
	bS = bR
bO:
	gJ = m.G1
	if gJ == 0 {
		goto bP
	}
	bU = O
	p = bS
bQ:
	gQ = m.G1
	if gQ == 0 {
		goto bR
	}
	dH = bU
bS:
	V = dH
	dI = U
	dJ = T
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = m.G1
	if gR == 0 {
		goto bU
	}
	aJ = dI
	bh = dJ
bV:
	gS = m.G1
	if gS == 0 {
		goto bW
	}
	bj = V
	af = aJ
	aN = bh
bX:
	gZ = m.G1
	if aN != 0 {
		goto bY
	}
	dP = 1
bZ:
	if dP != 0 {
		goto b0
	}
	bk = bj
b1:
	g4 = m.G1
	if g4 == 0 {
		goto b2
	}
	dT = bk
	bW = af
	bX = aN
b3:
	g5 = m.G1
	if g5 == 0 {
		goto b4
	}
	q = bW
	r = bX
b:
	g7 = m.G1
	if g7 == 0 {
		goto b5
	}
	d2 = q
	d3 = p
	d4 = i
	d5 = r
b6:
	G = d2
	H = d3
	I = d4
	J = d5
c:
	he = m.G1
	if he == 0 {
		goto b7
	}
b8:
	goto aQ
bz:
	dy = F << 2
	gu = *(*int32)(unsafe.Add(a, uint32(br)+52))
	gv = *(*int32)(unsafe.Add(a, uint32(dy+gu)))
	O = gv
	bN = dy
	i = F + h
	goto bA
bB:
	m.StepsLeft = b - 1
	gx = Fn3343(m, Q, O, X, F, an, i)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		t = O
		u = bM
		v = bN
		w = i
		x = bf
		y = g
		z = F
		A = h
		D = C
		B = 8
		goto a
	}
	ae = gx
	goto bC
bD:
	bg = bM
	goto bE
bF:
	if bg != 0 {
		bQ = bg
		bR = ae
		T = bf
		goto l
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+108))
	gB = *(*int32)(unsafe.Add(a, uint32(c)+112))
	al = dz
	aI = base.B2i32(dz < gB)
	goto bG
bH:
	dA = gC
	goto bI
bJ:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(n == 9) != 0 {
		goto b9
	}
	bO = ae
ca:
	gG = m.G1
	if gG == 0 {
		bQ = al
		bR = bO
		T = aI
		goto l
	}
	bP = bO
	goto bK
b9:
	m.StepsLeft = b - 1
	gE = Fn2425(m, c, 81, ae, i, 0)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		t = O
		u = al
		v = ae
		w = i
		x = aI
		y = g
		z = F
		A = h
		D = C
		B = 9
		goto a
	}
	bO = gE
	goto ca
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = al + 1
	dB = *(*int32)(unsafe.Add(a, uint32(c)+104))
	am = dB + al*20
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = dC
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = dC
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(am))) = 81
	dD = am
	dE = dB
	goto bM
bN:
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(O)+12)))
	U = base.B2i32(dF&1 == 0)
	bS = dF
	goto bO
bP:
	if U == 0 {
		goto cb
	}
	dG = bS & 256
	if dG != 0 {
		G = U
		H = dG
		I = i
		J = T
		goto c
	}
	gN = *(*int32)(unsafe.Add(a, uint32(O)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+16))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(O)+11)))
	bU = gP & 8
	p = gO
	goto bQ
cb:
	bT = base.B2i32(g == 0)
	if g == 0 {
		G = U
		H = bT
		I = i
		J = T
		goto c
	}
	gK = *(*int32)(unsafe.Add(a, uint32(O)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	if gL&4096 == 0 {
		G = U
		H = bT
		I = i
		J = T
		goto c
	}
	gM = 65
	*(*uint8)(unsafe.Add(a, uint32(g+F))) = uint8(gM)
	G = U
	H = bT
	I = i
	J = T
	goto c
bR:
	if bU != 0 {
		q = U
		r = T
		goto b
	}
	dH = p
	goto bS
bU:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aJ = dK
	bh = base.B2i32(uint32(dK-173) < 2)
	goto bV
bW:
	if bh != 0 {
		dT = V
		bW = aJ
		bX = bh
		goto b3
	}
	if aJ == 176 {
		goto cc
	}
	dL = aJ
cd:
	bi = dL & 255
	bV = bi - 154
	switch bV {
	case 0, 1, 2:
		q = bi
		r = bV
		goto b
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto f
	case 14:
		goto ce
	default:
	}
	if bi == 118 {
		q = bi
		r = bV
		goto b
	}
f:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+108))
	gX = *(*int32)(unsafe.Add(a, uint32(c)+112))
	gY = *(*int32)(unsafe.Add(a, uint32(X)+12))
	bj = dO
	af = gY
	aN = base.B2i32(dO < gX)
	goto bX
ce:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(V)+6)))
	if gU&32 != 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(V)+44))
	if aK == 0 {
		goto f
	}
	aL = int32(*(*int16)(unsafe.Add(a, uint32(V)+32)))
	gV = base.B2i32(aL < 0)
	if aL < 0 {
		q = aK
		r = gV
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if aM == 0 {
		q = aK
		r = aM
		goto b
	}
	dM = int32(*(*int16)(unsafe.Add(a, uint32(aK)+34)))
	dN = base.B2i32(dM <= aL)
	if dM <= aL {
		q = dN
		r = aM
		goto b
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(aM+aL*12)+4)))
	if gW&15 != 0 {
		q = dN
		r = aM
		goto b
	}
	goto f
cc:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	dL = gT
	goto cd
bY:
	dP = gZ
	goto bZ
b0:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(n == 10) != 0 {
		goto cf
	}
	dQ = bj
cg:
	g3 = m.G1
	if g3 == 0 {
		q = af
		r = aN
		goto b
	}
	bk = dQ
	goto b1
cf:
	m.StepsLeft = b - 1
	g1 = Fn2425(m, c, 51, i, af, 0)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		t = bj
		u = af
		v = p
		w = i
		x = aN
		y = g
		z = F
		A = h
		D = C
		B = 10
		goto a
	}
	dQ = g1
	goto cg
b2:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bk + 1
	dR = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aO = dR + bk*20
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = dS
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = dS
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(aO))) = 51
	q = af
	r = dR
	goto b
b4:
	g6 = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	V = g6
	dI = bW
	dJ = bX
	goto bT
b5:
	g8 = *(*int32)(unsafe.Add(a, uint32(Q)+40))
	if g8 != 0 {
		G = q
		H = p
		I = i
		J = r
		goto c
	}
	m.StepsLeft = b - 1
	aP = Fn3122(m, p)
	a = m.M
	b = m.StepsLeft
	ag = g + F
	k = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	if k < 65 {
		goto m
	}
	if aP < 65 {
		goto m
	}
	g9 = base.B2i32(k == 65)
	if k == 65 {
		aR = g9
		aS = p
		goto g
	}
	dU = 67
	dV = base.B2i32(uint32(k) < uint32(dU))
	if dV&base.B2i32(uint32(aP) < uint32(dU)) == 0 {
		goto n
	}
	aR = dV
	aS = p
g:
	hd = 65
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(hd)
	d2 = aR
	d3 = aS
	d4 = k
	d5 = ag
	goto b6
n:
	P = 0
	s = p
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if 2 <= uint32(bl-173) {
		goto ci
	}
	if bl == 174 {
		goto cj
	}
	d1 = P
ck:
	hc = *(*int32)(unsafe.Add(a, uint32(s)+12))
	P = d1
	s = hc
	goto ch
m:
	dW = base.B2i32(aP < 65)
	if aP < 65 {
		goto cl
	}
	dX = aP
cm:
	if dX&-65 == 1 {
		aR = dW
		aS = p
		goto g
	}
	if k == 65 {
		aR = dW
		aS = p
		goto g
	}
	goto n
cl:
	dX = k
	goto cm
cn:
	aR = P
	aS = aQ
	goto g
ci:
	if bl == 176 {
		goto co
	}
	dY = bl
cp:
	dZ = dY & 255
	switch dZ - 154 {
	case 0, 2:
		goto cq
	case 1:
		goto cr
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		G = P
		H = s
		I = k
		J = ag
		goto c
	case 14:
		goto cs
	default:
	}
	if dZ != 118 {
		G = P
		H = s
		I = k
		J = ag
		goto c
	}
	d0 = base.B2i32(P == 0)
	aQ = d0
	bm = d0 & base.B2i32(k == 66)
i:
	if bm == 0 {
		G = P
		H = aQ
		I = k
		J = ag
		goto c
	}
	goto cn
cs:
	if k < 67 {
		G = P
		H = s
		I = k
		J = ag
		goto c
	}
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(s)+32)))
	aQ = s
	bm = int32(uint32(hb) >> 15)
	goto i
cr:
	aQ = s
	bm = P ^ 1
	goto i
cq:
	aQ = s
	bm = base.B2i32(66 < k)
	goto i
co:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	dY = ha
	goto cp
cj:
	d1 = 1
	goto ck
b7:
	bY = F + 1
	hf = base.B2i32(ar != bY)
	if ar != bY {
		dv = hf
		bM = G
		dw = H
		dx = I
		bf = J
		F = bY
		goto by
	}
	goto b8
aR:
	*(*int32)(unsafe.Add(a, uint32(bp))) = g
	m.StepsLeft = b
	return h
}
func Fn3601(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, fn, fo, fp, fq, fr, e, fs, ft, fu, fv, fw, fx, fy, fz, fA int32
	var fB, fC, fD, fE, fF, fG, fH, fI, fJ, au, bl, av, cD, aw, ax, ay int32
	var az, aA, bT, aB, cE, aC, cF, aD, aE, aF, aG, fK, fL, fM, fN, fO int32
	var fP, fQ, am, fR, fS, cG, cH, fT, an, I, i, fU, cI, fV, cJ, cK int32
	var fW, fX, bU, fY, c, fZ, f0, f1, aH, o, f2, cL, f3, f4, cM, f5 int32
	var bm, f6, f7, bn, f8, f9, ga, gb, aI, gc, cN, gd, bo, Z, ge, bp int32
	var ao, cO, cP, cQ, cR, cS, cT, bq, cU, cV, w, cW, k, d, aa, j int32
	var n, cX, x, cY, gf, cZ, bV, gg, c0, p, J, q, br, aJ, gh, ab int32
	var gi, gj, gk, gl, gm, c1, c2, c3, bW, O, ac, y, bs, z, c4, c5 int32
	var bt, gn, gp, gq, gr, c6, c7, c8, c9, bX, bY, da, db, bu, dc, bZ int32
	var dd, de, gs, b0, df, gt, dg, dh, di, dj, dk, dl, dm, dn, b1, do int32
	var bv, b2, aK, b3, bw, bx, by, gu, b4, gv, gw, gx, gy, gz, aL, gA int32
	var gB, gC, gD, gE, bz, aM, b5, bA, dp, gF, gG, gH, gI, gJ, gK, gL int32
	var dq, gM, gN, dr, r, ds, gO, dt, b6, gP, du, gQ, gR, gS, gT, gU int32
	var gV, gW, gX, gY, gZ, g0, aN, g1, g2, g3, dv, g4, A, g5, g6, bB int32
	var g7, bC, g8, dw, bD, g9, b7, ap, dx, dy, dz, dA, b8, dB, dC, dD int32
	var b9, dE, dF, ha, aO, ca, dG, hb, dH, dI, dJ, s, aP, t, K, l int32
	var ad, ae, hc, dK, hd, he, aQ, hf, dL, dM, dN, hg, dO, hh, dP, bE int32
	var bF, bG, hi, cb, hj, hk, hl, hm, hn, aR, ho, hp, hq, hr, hs, bH int32
	var aS, cc, bI, dQ, ht, hu, hv, hw, hx, hy, hz, dR, hA, hB, dS, u int32
	var dT, hC, dU, cd, hD, dV, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN int32
	var hO, aT, hP, hQ, hR, dW, hS, B, hT, hU, bJ, hV, bK, hW, dX, bL int32
	var hX, ce, aq, dY, dZ, d0, d1, cf, d2, d3, d4, cg, d5, d6, hY, aU int32
	var ch, d7, d8, d9, ea, eb, ec, ed, ee, ef, hZ, eg, h0, ci, eh, ei int32
	var ej, ek, el, af, ag, P, Q, C, D, R, E, S, ah, ai, h1, bM int32
	var bN, em, aV, en, eo, h2, cj, ep, eq, bO, er, es, et, eu, ev, ew int32
	var ex, ey, ez, ck, cl, eA, eB, h3, bP, cm, cn, eC, L, T, U, V int32
	var h4, co, h5, h6, cp, eD, eE, eF, eG, eH, h7, eI, eJ, W, X, Y int32
	var aj, eK, eL, h8, eM, eN, eO, eP, eQ, aW, F, G, ar, as, v, H int32
	var h9, ia, ib, cq, eR, ic, id, ie, eS, cr, cs, ct, cu, cv, cw, cx int32
	var ig, ih, eT, cy, eU, eV, eW, eX, eY, ii, ij, eZ, e0, g, ak, aX int32
	var al, N, aY, aZ, ik, il, e1, e2, e3, e4, e5, e6, e7, e8, e9, a0 int32
	var a1, im, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, in, io, ip, iq, ir, is, f, it, iu, iv int32
	var iw, cz, ix, bQ, bj, cA, fa, cB, fb, fc, fd, fe, at, ff, fg, bk int64
	var fh, bR, fi, bS, cC, fj, fk, fl, fm float64
	h = 0
	fn = m.G1
	if fn == 2 {
		goto z
	}
	au = l0
	bl = l1
	av = h
	cD = h
	aw = h
	ax = h
	cz = 0
	ay = h
	az = h
	aA = h
	bT = h
	aB = h
	cE = h
	aC = h
	cF = h
	aD = h
	aE = h
	aF = h
	aG = h
A:
	fK = m.G1
	if fK == 2 {
		goto B
	}
	am = h
C:
	fR = m.G1
	if fR == 0 {
		goto D
	}
	an = cD
	I = cE
	i = cF
E:
	fU = m.G1
	if an != 0 {
		goto F
	}
	cI = 1
G:
	if cI != 0 {
		goto H
	}
	c = bl
I:
	fZ = m.G1
	if fZ == 0 {
		goto J
	}
	aH = au
	bQ = cz
	o = bT
K:
	f2 = m.G1
	if aH != 0 {
		goto L
	}
	cL = 1
M:
	if cL == 0 {
		bn = aH
		goto o
	}
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(am == 1) != 0 {
		goto N
	}
	bm = aH
O:
	f6 = m.G1
	if f6 == 0 {
		goto P
	}
	bn = bm
o:
	f8 = m.G1
	if f8 != 0 {
		goto Q
	}
	bj = bQ<<3 | 1
R:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(am == 2) != 0 {
		goto S
	}
	aI = ay
T:
	gc = m.G1
	if gc == 0 {
		goto U
	}
	bo = bn
	Z = aD
V:
	ge = m.G1
	if ge == 0 {
		goto W
	}
	cO = an
	cP = ax
	cQ = az
	cR = aA
	cS = aB
	cT = aE
	bq = aG
X:
	cU = bo
	cV = av
	w = cO
	cW = aw
	k = cP
	d = aI
	aa = cQ
	j = cR
	n = cS
	cX = aC
	x = cT
	cY = aF
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = m.G1
	if gf == 0 {
		goto Z
	}
	p = cU
	J = cV
	q = cW
	br = cX
	aJ = cY
aa:
	gh = m.G1
	if gh == 0 {
		goto ab
	}
	bv = p
	b2 = J
	aK = w
	b3 = q
	bw = k
	bx = aa
	by = br
ac:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(am == 3) != 0 {
		goto ad
	}
	A = bv
ae:
	g5 = m.G1
	if g5 == 0 {
		goto af
	}
	s = A
	aP = b2
	t = aK
	K = b3
	l = bw
	ad = bx
	ae = by
f:
	hc = m.G1
	if hc == 0 {
		goto ag
	}
	aQ = aP
ah:
	hf = m.G1
	if hf == 0 {
		goto ai
	}
	bE = s
	bF = aQ
	bG = K
aj:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(am == 4) != 0 {
		goto ak
	}
	B = bF
al:
	hT = m.G1
	if hT != 0 {
		goto am
	}
	if B&3 == 0 {
		aq = B
		goto g
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if hU == 0 {
		goto an
	}
	bJ = B + 1
	if bJ&3 == 0 {
		aq = bJ
		goto g
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if hV == 0 {
		aU = bJ
		goto h
	}
	bK = B + 2
	if bK&3 == 0 {
		aq = bK
		goto g
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if hW == 0 {
		aU = bK
		goto h
	}
	dX = 3
	bL = B + dX
	if bL&dX == 0 {
		aq = bL
		goto g
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if hX == 0 {
		aU = bL
		goto h
	}
	ce = B + 4
	if ce&3 != 0 {
		aU = ce
		goto h
	}
	aq = ce
g:
	dY = aq - 5
	dZ = aq - 4
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = 4
	d1 = dY + d0
	cf = dZ + d0
	d2 = *(*int32)(unsafe.Add(a, uint32(cf)))
	d3 = -2139062144
	if (16843008-d2|d2)&d3 == d3 {
		dY = d1
		dZ = cf
		goto ao
	}
	d4 = d1
	cg = cf
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = 1
	d6 = d4 + d5
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if hY != 0 {
		d4 = d6
		cg = cg + d5
		goto ap
	}
	aU = d6
h:
	ch = aU - B
aq:
	d7 = ch
	d8 = j + 1
	d9 = ch + bE
ar:
	ea = bE
	eb = d7
	ec = bG
	ed = d8
	ee = x
	ef = d9
as:
	hZ = m.G1
	if hZ == 0 {
		goto at
	}
	ej = ea
	ek = eb
	el = n
au:
	af = ej
	ag = ek
	P = t
	Q = ec
	C = ef
	D = d
	R = ad
	E = ed
	S = el
	ah = ae
	ai = ee
a:
	h1 = m.G1
	if h1 == 0 {
		goto av
	}
	aV = af
	en = ag
	eo = P
aw:
	h2 = m.G1
	if h2 == 0 {
		goto ax
	}
	es = aV
	et = en
	eu = eo
	ev = Q
ay:
	ew = es
	ex = et
	ey = eu
	ez = ev
	ck = C
	cl = D
	eA = E
	eB = S
az:
	h3 = m.G1
	if h3 != 0 {
		goto aA
	}
	bP = 0
	cm = 4
	cn = bP
	eC = bP
	L = ck
	T = bP
	U = bP
	V = eB
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = h4 + cm
	h5 = *(*int32)(unsafe.Add(a, uint32(co-4)))
	if 0 <= h5 {
		W = L
		X = T
		Y = U
		aj = V
		goto b
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(co+1))))
	if h6 == 0 {
		W = L
		X = T
		Y = U
		aj = V
		goto b
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	eD = cp - 1
	eE = 255
	if uint32((cp^eD)&eE) <= uint32(eD&eE) {
		W = L
		X = T
		Y = U
		aj = V
		goto b
	}
	switch base.I32_ctz(cp) - 2 {
	case 0, 3:
		goto aC
	case 1, 2:
		goto aD
	default:
		W = L
		X = T
		Y = U
		aj = V
	}
b:
	eK = cm + 12
	eL = eC + 1
	h8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if eL < h8 {
		cm = eK
		cn = cn + 8
		eC = eL
		L = W
		T = X
		U = Y
		V = aj
		goto aB
	}
	eM = eK
	eN = 1
	eO = X
	eP = W
	eQ = base.B2i32(Y != 0)
aE:
	aW = eM
	F = eN
	G = eO
	ar = eP
	as = cl
	v = eA
	H = eQ
i:
	h9 = m.G1
	if h9 == 0 {
		goto aF
	}
	cr = aW
	cs = H
	ct = F
	cu = G
	cv = ar
	cw = as
	cx = v
p:
	ig = m.G1
	if ig == 0 {
		goto aG
	}
	eT = cr
	cy = c
	eU = cs
	eV = ct
	eW = cu
	eX = cx
	eY = i
aH:
	ii = m.G1
	if ii == 0 {
		goto aI
	}
	e0 = Z
aJ:
	g = cy
	ak = eU
	aX = eV
	al = eW
	N = eX
	aY = eY
	aZ = e0
j:
	ik = m.G1
	if ik != 0 {
		goto aK
	}
	if aX == 0 {
		goto aL
	}
	e1 = ak & al
	if N != 0 {
		goto aM
	}
	if e1 != 0 {
		goto aN
	}
	if (ak|al)&1 != 0 {
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4703696862291427328
	at = 750000
k:
	ff = 1
	if at <= ff {
		goto aP
	}
	fg = at
aQ:
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = fg
aR:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aZ
	e9 = 0
aS:
	a0 = aY
	a1 = e9
l:
	im = m.G1
	if im == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 80
	fr = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(e)))
	ft = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	iw = *(*int64)(unsafe.Add(a, uint32(e)+24))
	fx = *(*int32)(unsafe.Add(a, uint32(e)+32))
	fy = *(*int32)(unsafe.Add(a, uint32(e)+36))
	fz = *(*int32)(unsafe.Add(a, uint32(e)+40))
	fA = *(*int32)(unsafe.Add(a, uint32(e)+44))
	fB = *(*int32)(unsafe.Add(a, uint32(e)+48))
	fC = *(*int32)(unsafe.Add(a, uint32(e)+52))
	fD = *(*int32)(unsafe.Add(a, uint32(e)+56))
	fE = *(*int32)(unsafe.Add(a, uint32(e)+60))
	fF = *(*int32)(unsafe.Add(a, uint32(e)+64))
	fG = *(*int32)(unsafe.Add(a, uint32(e)+68))
	fH = *(*int32)(unsafe.Add(a, uint32(e)+72))
	fI = *(*int32)(unsafe.Add(a, uint32(e)+76))
	fJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = fs
	bl = fJ
	av = ft
	cD = fu
	aw = fv
	ax = fw
	cz = iw
	ay = fx
	az = fy
	aA = fz
	bT = fA
	aB = fB
	cE = fC
	aC = fD
	cF = fE
	aD = fF
	aE = fG
	aF = fH
	aG = fI
	goto A
c:
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(io))) = bi
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 4
	is = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a7
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bk
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = a8
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = a9
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ba
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = bb
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bc
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = bd
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = be
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = bf
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = bg
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = bh
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 80
	m.StepsLeft = b
	return 0
B:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	am = fQ
	goto C
D:
	fS = m.G0
	cG = fS - 32
	m.G0 = cG
	cH = *(*int32)(unsafe.Add(a, uint32(au)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(cH)+108))
	an = base.B2i32(fT == 0)
	I = cH
	i = cG
	goto E
F:
	cI = fU
	goto G
H:
	fV = m.G1
	cJ = 0
	if base.B2i32(fV == cJ)|base.B2i32(am == cJ) != 0 {
		goto aU
	}
	bU = bl
aV:
	fY = m.G1
	if fY == 0 {
		goto aW
	}
	c = bU
	goto I
aU:
	cK = 0
	m.StepsLeft = b - 1
	fW = Fn2215(m, 25270214, cK)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		a2 = au
		a3 = bl
		a4 = av
		a5 = an
		a6 = aw
		a7 = ax
		bk = cz
		a8 = ay
		a9 = az
		ba = aA
		bb = bT
		bc = aB
		bd = aC
		be = aD
		bf = aE
		bg = aF
		bh = aG
		bi = cK
		goto c
	}
	bU = fW
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bU
	a0 = i
	a1 = 1
	goto l
J:
	f0 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ix = int64(*(*int32)(unsafe.Add(a, uint32(c))))
	f1 = *(*int32)(unsafe.Add(a, _consts[28]))
	aH = f1
	bQ = ix
	o = f0
	goto K
L:
	cL = f2
	goto M
N:
	m.StepsLeft = b - 1
	f4 = Fn2190(m)
	a = m.M
	b = m.StepsLeft
	cM = 1
	f5 = m.G1
	if f5 == cM {
		a2 = aH
		a3 = c
		a4 = av
		a5 = an
		a6 = aw
		a7 = ax
		bk = bQ
		a8 = ay
		a9 = az
		ba = aA
		bb = o
		bc = aB
		bd = aC
		be = aD
		bf = aE
		bg = aF
		bh = aG
		bi = cM
		goto c
	}
	bm = f4
	goto O
P:
	f7 = base.B2i32(bm == 0)
	if bm == 0 {
		bn = f7
		goto o
	}
	a0 = i
	a1 = 7
	goto l
Q:
	bj = bQ
	goto R
S:
	m.StepsLeft = b - 1
	ga = Fn2194(m, bj)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		a2 = bn
		a3 = c
		a4 = av
		a5 = an
		a6 = aw
		a7 = ax
		bk = bj
		a8 = ay
		a9 = az
		ba = aA
		bb = o
		bc = aB
		bd = aC
		be = aD
		bf = aE
		bg = aF
		bh = aG
		bi = 2
		goto c
	}
	aI = ga
	goto T
U:
	if aI == 0 {
		a0 = i
		a1 = 7
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aI
	cN = 0
	gd = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = base.B2i32(cN < gd)
	Z = cN
	goto V
W:
	if bo != 0 {
		ao = 0
		cO = ao
		cP = ao
		cQ = ao
		cR = ao
		cS = ao
		cT = ao
		bq = o + 1
		goto X
	}
	bp = 0
	aW = bo
	F = 1
	G = bp
	ar = bp
	as = aI
	v = bp
	H = bp
	goto i
Z:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = cZ + w*12
	gg = *(*int32)(unsafe.Add(a, uint32(bV)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+4)))
	p = gg
	J = bV
	q = c0
	br = base.B2i32(c0 == 64)
	aJ = cZ
	goto aa
ab:
	if br != 0 {
		s = p
		aP = J
		t = w
		K = q
		l = k
		ad = aa
		ae = br
		goto f
	}
	ab = base.B2i32(q != 2)
	if base.B2i32(ab == 0)&base.B2i32(o <= p) != 0 {
		s = p
		aP = J
		t = w
		K = q
		l = k
		ad = aa
		ae = ab
		goto f
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(J)+5)))
	if gi == 0 {
		af = p
		ag = J
		P = w
		Q = q
		C = k
		D = d
		R = aa
		E = j
		S = n
		ah = ab
		ai = x
		goto a
	}
	gj = base.B2i32(p < 0)
	if p < 0 {
		goto d
	}
	if o <= p {
		goto d
	}
	gk = *(*int32)(unsafe.Add(a, uint32(I)+96))
	switch gk - 65 {
	case 0:
		goto aX
	case 1:
		goto aY
	default:
	}
d:
	c1 = 0
	c2 = base.B2i32(aa == c1)
	if c2 == c1 {
		goto aZ
	}
	if gj&base.B2i32(ab == 0) != 0 {
		bZ = w
		dd = q
		de = ab
		goto q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	bW = w + 1
	if bW < c3 {
		goto a0
	}
	bY = c3
	da = J
	db = bW
a1:
	bu = 0
	dc = base.B2i32(bu < bY)
	if bu < bY {
		ew = dc
		ex = da
		ey = db
		ez = bu
		ck = k
		cl = d
		eA = j
		eB = n
		goto az
	}
	aW = dc
	F = 1
	G = bu
	ar = k
	as = d
	v = j
	H = 0
	goto i
r:
	dn = k + d
	if dk == 65 {
		goto a2
	}
	b1 = 71
a3:
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(i))) = di
	do = k + 1
	bv = d + do
	b2 = dn
	aK = dj
	b3 = b1
	bw = do
	bx = dl
	by = dm
	goto ac
s:
	gl = *(*int32)(unsafe.Add(a, uint32(I)+24))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(gl+p))))
	if gm == 0 {
		di = p
		dj = w
		dk = q
		dl = aa
		dm = ab
		goto r
	}
	goto d
aX:
	if 2 <= uint32((q-65)&255) {
		goto d
	}
	goto s
aY:
	if q != 66 {
		goto d
	}
	goto s
aZ:
	af = c2
	ag = J
	P = w
	Q = q
	C = k
	D = d
	R = 1
	E = j
	S = n
	ah = ab
	ai = x
	goto a
q:
	gs = 61
	*(*uint8)(unsafe.Add(a, uint32(k+d))) = uint8(gs)
	b0 = 1
	df = bZ << 3
	gt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dg = df + gt
	dh = n + b0
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	af = dg
	ag = df
	P = bZ
	Q = dd
	C = k + b0
	D = d
	R = b0
	E = j
	S = dh
	ah = de
	ai = x
	goto a
a0:
	O = J + 17
	ac = bW
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(O-5)))
	bs = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(O-1))))
	if z != 2 {
		goto a5
	}
	c5 = base.B2i32(o <= y)
	if o <= y {
		s = y
		aP = O
		t = ac
		K = z
		l = k
		ad = bs
		ae = c5
		goto f
	}
	bt = c5
a6:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if gn == 0 {
		goto a7
	}
	if y < 0 {
		goto e
	}
	if o <= y {
		goto e
	}
	gp = *(*int32)(unsafe.Add(a, uint32(I)+96))
	switch gp - 65 {
	case 0:
		goto a8
	case 1:
		goto a9
	default:
	}
e:
	c6 = base.B2i32(z != 2)
	c7 = 0
	if base.B2i32(c6 == c7)&base.B2i32(y < c7) != 0 {
		bZ = ac
		dd = c6
		de = bt
		goto q
	}
	c8 = O + 12
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	bX = ac + 1
	if bX < c9 {
		O = c8
		ac = bX
		goto a4
	}
	bY = c9
	da = c8
	db = bX
	goto a1
a5:
	c4 = base.B2i32(z == 64)
	if z == 64 {
		s = y
		aP = O
		t = ac
		K = z
		l = k
		ad = bs
		ae = c4
		goto f
	}
	bt = c4
	goto a6
a7:
	af = y
	ag = O
	P = ac
	Q = z
	C = k
	D = d
	R = bs
	E = j
	S = n
	ah = bt
	ai = x
	goto a
t:
	gq = *(*int32)(unsafe.Add(a, uint32(I)+24))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(gq+y))))
	if gr != 0 {
		goto e
	}
	di = y
	dj = ac
	dk = z
	dl = bs
	dm = bt
	goto r
a9:
	if z != 66 {
		goto e
	}
	goto t
a8:
	if 1 < uint32((z-65)&255) {
		goto e
	}
	goto t
a2:
	b1 = 76
	goto a3
ad:
	b4 = 0
	gv = m.G1
	if gv == 2 {
		goto ba
	}
	bz = 6
	aM = bv
	b5 = 25296824
	bA = i
	dp = b4
bb:
	gF = m.G1
	if gF == 2 {
		goto bc
	}
	dq = b4
bd:
	gM = m.G1
	if gM == 0 {
		goto be
	}
	r = dp
	ds = b4
bf:
	gO = m.G1
	if gO == 0 {
		goto bg
	}
	b6 = bz
bh:
	gP = m.G1
	du = 0
	if base.B2i32(gP == du)|base.B2i32(dq == du) != 0 {
		goto bi
	}
bj:
	gR = m.G1
	if gR == 0 {
		goto bk
	}
u:
	gU = m.G1
	if gU == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	g4 = m.G1
	if g4 == 1 {
		a2 = bv
		a3 = c
		a4 = b2
		a5 = aK
		a6 = b3
		a7 = bw
		bk = bj
		a8 = d
		a9 = bx
		ba = j
		bb = o
		bc = n
		bd = by
		be = Z
		bf = x
		bg = aJ
		bh = bq
		bi = 3
		goto c
	}
	A = dv
	goto ae
ba:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 20
	gz = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(gz)))
	gA = *(*int32)(unsafe.Add(a, uint32(aL)))
	gB = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	bz = gA
	aM = gB
	b5 = gC
	bA = gD
	dp = gE
	goto bb
bm:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = 0
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = b6
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = r
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 20
	dv = 0
	goto v
bc:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 4
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	dq = gL
	goto bd
be:
	gN = m.G0
	dr = gN - 32
	m.G0 = dr
	r = dr
	ds = base.B2i32(bz <= 0)
	goto bf
bg:
	if ds != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bz
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dt
	*(*uint16)(unsafe.Add(a, uint32(r)+28)) = uint16(dt)
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aM
	b6 = r + 8
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn2199(m, b6, b5, bA)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		goto bm
	}
	goto bj
bk:
	gS = *(*int32)(unsafe.Add(a, uint32(r)+24))
	gT = 0
	*(*uint8)(unsafe.Add(a, uint32(aM+gS))) = uint8(gT)
	goto u
bl:
	m.G0 = r + 32
	dv = aM
	goto v
af:
	if A&3 == 0 {
		ap = A
		goto m
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if g6 == 0 {
		goto bn
	}
	bB = A + 1
	if bB&3 == 0 {
		ap = bB
		goto m
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if g7 == 0 {
		aO = bB
		goto n
	}
	bC = A + 2
	if bC&3 == 0 {
		ap = bC
		goto m
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if g8 == 0 {
		aO = bC
		goto n
	}
	dw = 3
	bD = A + dw
	if bD&dw == 0 {
		ap = bD
		goto m
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if g9 == 0 {
		aO = bD
		goto n
	}
	b7 = A + 4
	if b7&3 != 0 {
		aO = b7
		goto n
	}
	ap = b7
m:
	dx = ap - 5
	dy = ap - 4
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = 4
	dA = dx + dz
	b8 = dy + dz
	dB = *(*int32)(unsafe.Add(a, uint32(b8)))
	dC = -2139062144
	if (16843008-dB|dB)&dC == dC {
		dx = dA
		dy = b8
		goto bo
	}
	dD = dA
	b9 = b8
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = 1
	dF = dD + dE
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if ha != 0 {
		dD = dF
		b9 = b9 + dE
		goto bp
	}
	aO = dF
n:
	ca = aO - A
bq:
	dG = aK << 3
	hb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dH = dG + hb
	dI = 1
	dJ = n + dI
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ
	af = ca
	ag = dH
	P = aK
	Q = dG
	C = bw
	D = ca + d
	R = bx
	E = j + dI
	S = dJ
	ah = by
	ai = x
	goto a
bn:
	ca = 0
	goto bq
ag:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+t*12)+5)))
	hd = base.B2i32(dK == 0)
	if dK == 0 {
		cr = s
		cs = hd
		ct = t
		cu = K
		cv = l
		cw = d
		cx = j
		goto p
	}
	he = base.B2i32(s < 0)
	if s < 0 {
		cr = s
		cs = he
		ct = t
		cu = K
		cv = l
		cw = d
		cx = j
		goto p
	}
	aQ = base.B2i32(s != bq)
	goto ah
ai:
	if aQ != 0 {
		hh = 77
		*(*uint8)(unsafe.Add(a, uint32(l+d))) = uint8(hh)
		*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
		dP = l + 1
		bE = dP
		bF = d + dP
		bG = i + 16
		goto aj
	}
	dL = 0
	dM = base.B2i32(x == dL)
	if dM != dL {
		dN = l + d
		hg = 114
		*(*uint8)(unsafe.Add(a, uint32(dN))) = uint8(hg)
		dO = 1
		ea = dN
		eb = aQ
		ec = K
		ed = j
		ee = dO
		ef = l + dO
		goto as
	}
	af = dM
	ag = aQ
	P = t
	Q = K
	C = l
	D = d
	R = ad
	E = j
	S = n
	ah = ae
	ai = 1
	goto a
ak:
	cb = 0
	hj = m.G1
	if hj == 2 {
		goto br
	}
	bH = 6
	aS = bF
	cc = 25296824
	bI = bG
	dQ = cb
bs:
	ht = m.G1
	if ht == 2 {
		goto bt
	}
	dR = cb
bu:
	hA = m.G1
	if hA == 0 {
		goto bv
	}
	u = dQ
	dT = cb
bw:
	hC = m.G1
	if hC == 0 {
		goto bx
	}
	cd = bH
by:
	hD = m.G1
	dV = 0
	if base.B2i32(hD == dV)|base.B2i32(dR == dV) != 0 {
		goto bz
	}
bA:
	hF = m.G1
	if hF == 0 {
		goto bB
	}
w:
	hI = m.G1
	if hI == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	hS = m.G1
	if hS == 1 {
		a2 = bE
		a3 = c
		a4 = bF
		a5 = t
		a6 = bG
		a7 = l
		bk = bj
		a8 = d
		a9 = ad
		ba = j
		bb = o
		bc = n
		bd = ae
		be = Z
		bf = x
		bg = aJ
		bh = bq
		bi = 4
		goto c
	}
	B = dW
	goto al
br:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 20
	hn = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(hn)))
	ho = *(*int32)(unsafe.Add(a, uint32(aR)))
	hp = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	bH = ho
	aS = hp
	cc = hq
	bI = hr
	dQ = hs
	goto bs
bD:
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = 0
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 4
	hO = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = cd
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = u
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 20
	dW = 0
	goto x
bt:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 4
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	dR = hz
	goto bu
bv:
	hB = m.G0
	dS = hB - 32
	m.G0 = dS
	u = dS
	dT = base.B2i32(bH <= 0)
	goto bw
bx:
	if dT != 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bH
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = dU
	*(*uint16)(unsafe.Add(a, uint32(u)+28)) = uint16(dU)
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aS
	cd = u + 8
	goto by
bz:
	m.StepsLeft = b - 1
	Fn2199(m, cd, cc, bI)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		goto bD
	}
	goto bA
bB:
	hG = *(*int32)(unsafe.Add(a, uint32(u)+24))
	hH = 0
	*(*uint8)(unsafe.Add(a, uint32(aS+hG))) = uint8(hH)
	goto w
bC:
	m.G0 = u + 32
	dW = aS
	goto x
am:
	d7 = B
	d8 = j
	d9 = l
	goto ar
an:
	ch = 0
	goto aq
at:
	eg = t << 3
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ci = eg + h0
	eh = 1
	*(*uint8)(unsafe.Add(a, uint32(ci)+4)) = uint8(eh)
	ei = n + eh
	*(*int32)(unsafe.Add(a, uint32(ci))) = ei
	ej = ci
	ek = eg
	el = ei
	goto au
av:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = P + 1
	em = base.B2i32(bN < bM)
	if bN < bM {
		cU = bM
		cV = em
		w = bN
		cW = Q
		k = C
		d = D
		aa = R
		j = E
		n = S
		cX = ah
		x = ai
		cY = aJ
		goto Y
	}
	aV = bM
	en = em
	eo = bN
	goto aw
ax:
	cj = 0
	if R != 0 {
		goto bE
	}
	eq = 1
	bO = 0
	er = base.B2i32(aV <= bO)
	if aV <= bO {
		aW = er
		F = eq
		G = cj
		ar = C
		as = D
		v = E
		H = bO
		goto i
	}
	es = er
	et = bO
	eu = eq
	ev = cj
	goto ay
bE:
	ep = 0
	aW = aV
	F = ep
	G = cj
	ar = C
	as = D
	v = E
	H = ep
	goto i
aA:
	eM = ew
	eN = ey
	eO = ez
	eP = ck
	eQ = ex
	goto aE
y:
	*(*uint8)(unsafe.Add(a, uint32(L+cl))) = uint8(eH)
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eI = 1
	eJ = V + eI
	*(*int32)(unsafe.Add(a, uint32(cn+h7))) = eJ
	W = L + eI
	X = eF
	Y = eG
	aj = eJ
	goto b
aC:
	if T != 0 {
		goto bF
	}
	eF = 1
	eG = U
	eH = 62
	goto y
aD:
	if U == 0 {
		eF = T
		eG = 1
		eH = 60
		goto y
	}
	W = L
	X = T
	Y = 1
	aj = V
	goto b
bF:
	W = L
	X = 1
	Y = U
	aj = V
	goto b
aF:
	ia = 0
	*(*uint8)(unsafe.Add(a, uint32(ar+as))) = uint8(ia)
	ib = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ib != 1 {
		g = c
		ak = H
		aX = F
		al = G
		N = v
		aY = i
		aZ = Z
		goto j
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(cq)))
	ic = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if base.B2i32(eR == ic+1)&base.B2i32(0 < v) != 0 {
		eT = cq
		cy = c
		eU = H
		eV = F
		eW = G
		eX = v
		eY = i
		goto aH
	}
	if eR != -1 {
		g = c
		ak = H
		aX = F
		al = G
		N = v
		aY = i
		aZ = Z
		goto j
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+4)))
	if id != 0 {
		goto bG
	}
	eS = 64
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1
	g = c
	ak = H
	aX = F
	al = G
	N = v
	aY = i
	aZ = eS
	goto j
bG:
	ie = *(*int32)(unsafe.Add(a, uint32(I)+60))
	if ie != 0 {
		g = c
		ak = H
		aX = F
		al = G
		N = v
		aY = i
		aZ = Z
		goto j
	}
	eS = 192
	goto bH
aG:
	ih = 0
	*(*uint8)(unsafe.Add(a, uint32(cv+cw))) = uint8(ih)
	a0 = i
	a1 = 19
	goto l
aI:
	*(*int32)(unsafe.Add(a, uint32(cy)+32)) = 1
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+4)))
	if ij != 0 {
		goto bI
	}
	eZ = 32
bJ:
	e0 = eZ
	goto aJ
bI:
	eZ = 160
	goto bJ
aK:
	e9 = g
	goto aS
aL:
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 1
	if N != 0 {
		goto bK
	}
	fh = float64(25)
bL:
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = fh
	il = *(*int32)(unsafe.Add(a, uint32(g)+56))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = il | 1
	goto aR
bK:
	fh = float64(25000)
	goto bL
aM:
	if e1 != 0 {
		goto bM
	}
	if (ak|al)&1 != 0 {
		goto bN
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4677104761256804352
bO:
	bR = float64(50000)
bP:
	cA = base.I64_trunc_sat_f64_s(base.F64_div(bR, float64(40)))
	if N < 2 {
		at = cA
		goto k
	}
	e2 = N - 1
	e3 = 3
	e4 = e2 & e3
	if uint32(e3) <= uint32(N-2) {
		goto bQ
	}
	fb = cA
	fj = bR
bR:
	e7 = e4
	fc = fb
	fk = fj
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = base.I64_div_s(fc, int64(2))
	fl = base.F64_mul(fk, float64(2.5))
	e8 = e7 - 1
	if e8 != 0 {
		e7 = e8
		fc = fd
		fk = fl
		goto bS
	}
	fe = fd
	fm = fl
bT:
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = fm
	at = fe
	goto k
bM:
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4677104761256804352
	goto bO
bN:
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4675386774338404352
	bR = float64(37500)
	goto bP
bQ:
	e5 = e2 & -4
	fa = cA
	fi = bR
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = base.I64_div_s(fa, int64(16))
	bS = float64(2.5)
	cC = base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(fi, bS), bS), bS), bS)
	e6 = e5 - 4
	if e6 != 0 {
		e5 = e6
		fa = cB
		fi = cC
		goto bU
	}
	if e4 == 0 {
		fe = cB
		fm = cC
		goto bT
	}
	fb = cB
	fj = cC
	goto bR
aN:
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4694689663036686336
	at = 187500
	goto k
aO:
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4702086249555427328
	at = 562500
	goto k
aP:
	fg = ff
	goto aQ
aT:
	m.G0 = a0 + 32
	m.StepsLeft = b
	return a1
}
func Fn3621(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, dq, dr, ds, dt, du, C, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, f, e, g, b5, b6, b7, b8, E, F, A, b9, dG, dH, dI int32
	var dJ, dK, dL, dM, h, dN, dO, bt, bu, ca, cb, K, G, b, aF, w int32
	var dP, dQ, d, dR, dS, cc, ai, bv, dT, cd, dU, dV, bw, dW, ce, cf int32
	var dX, dY, cg, ch, bx, dZ, aj, aG, aH, aI, d0, d1, ci, d2, by, d3 int32
	var cj, ck, cl, aJ, d4, d5, d6, cm, d7, ak, aK, aL, d8, d9, ea, bz int32
	var eb, cn, bA, al, bB, ec, co, ed, aM, bC, ee, cp, aN, am, aO, ef int32
	var eg, eh, bD, ei, cq, cr, T, cs, ct, U, cu, ej, Z, cv, ek, cw int32
	var aP, el, em, bE, cx, cy, aQ, aR, an, aS, en, eo, ep, bF, eq, cz int32
	var cA, cB, ao, aa, V, W, R, er, es, aT, et, bG, eu, bH, cC, cD int32
	var ap, cE, cF, bI, bJ, ev, aU, ew, ex, cG, cH, ab, aV, aW, aq, cI int32
	var ey, ez, ac, eA, ar, aX, ad, eB, eC, eD, aY, eE, cJ, cK, bK, as int32
	var bL, bM, eF, aZ, cL, cM, cN, at, au, av, x, H, eG, eH, a0, a1 int32
	var X, eI, eJ, eK, ae, eL, eM, eN, a2, eO, eP, a3, eQ, eR, eS, bN int32
	var eT, eU, cO, eV, eW, cP, cQ, cR, cS, a4, eX, eY, aw, eZ, e0, e1 int32
	var cT, bO, a5, a6, a7, e2, e3, cU, ax, e4, e5, e6, bP, e7, cV, bQ int32
	var a8, a9, ba, e8, e9, cW, ay, fa, fb, fc, bR, fd, cX, cY, bS, bT int32
	var bU, fe, ff, bb, bc, fg, fh, fi, cZ, S, v, L, I, z, fj, N int32
	var fk, c0, fl, c1, fm, bd, be, fn, c2, fo, fp, O, fq, c3, fr, c4 int32
	var fs, bf, P, ft, fu, bg, fv, fw, fx, bV, fy, fz, fA, fB, fC, c5 int32
	var c6, c7, fD, fE, Q, fF, fG, fH, c8, bW, fI, c9, fJ, fK, bh, fL int32
	var fM, fN, bi, fO, fP, fQ, fR, bX, fS, fT, da, db, az, aA, af, aB int32
	var aC, aD, fU, bj, fV, dc, dd, de, df, bk, ag, bl, ah, y, bm, bn int32
	var bo, bp, fW, fX, aE, Y, fY, dg, fZ, f0, f1, f2, f3, bq, f4, bY int32
	var f5, f6, f7, f8, bZ, f9, ga, gb, gc, gd, dh, ge, gf, B, b0, gg int32
	var gh, gi, gj, gk, gl, gm, di, gn, gp, br, dj, gq, gr, dk, bs, gs int32
	var dl, gt, b1, b2, dm, gu, dn, gv, gw, gx, gy, gz, gA, gB, gC, gD int32
	var do, gE, gF, gG, gH, b3, b4, gI, i, j, k, l, n, o, p, q int32
	var r, s, t, u, gJ, gK, gL, gM, gN, gO, D, gP, gQ, gR int32
	var gS, gT, gU, gV, gW, dp int64
	_, _, _, _ = eU, eV, fz, fB
	J = 0
	dq = m.G1
	if dq == 2 {
		goto k
	}
	f = l0
	e = l1
	g = l2
	b5 = J
	b6 = J
	b7 = J
	b8 = J
	E = J
	F = J
	A = J
	b9 = J
l:
	dG = m.G1
	if dG == 2 {
		goto m
	}
	h = J
n:
	dN = m.G1
	if dN == 0 {
		goto o
	}
	K = b5
	G = b6
	b = b7
	aF = b8
	w = b9
p:
	dP = m.G1
	if dP == 0 {
		goto q
	}
	d = aF
r:
	dR = m.G1
	if dR == 0 {
		goto s
	}
	ai = K
	bv = G
t:
	dT = m.G1
	cd = 0
	if base.B2i32(dT == cd)|base.B2i32(h == cd) != 0 {
		goto u
	}
	bw = bv
v:
	dW = m.G1
	if dW == 0 {
		S = ai
		v = bw
		L = E
		I = F
		z = A
		goto b
	}
	ce = ai
	cf = bw
w:
	dX = m.G1
	if dX == 0 {
		goto x
	}
	aj = ce
	aG = cf
	aH = E
	aI = F
y:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
	by = aG
A:
	d3 = m.G1
	if d3 == 0 {
		S = aj
		v = by
		L = aH
		I = aI
		z = A
		goto b
	}
	cj = aj
	ck = by
	cl = aH
	aJ = aI
B:
	d4 = m.G1
	if d4 == 0 {
		goto C
	}
	ak = cj
	aK = ck
	aL = cl
D:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
	bz = aK
F:
	eb = m.G1
	if eb == 0 {
		S = ak
		v = bz
		L = aL
		I = aJ
		z = A
		goto b
	}
	cn = ak
	bA = bz
	al = aL
	bB = aJ
G:
	ec = m.G1
	if ec == 0 {
		goto H
	}
	aM = cn
	bC = A
I:
	ee = m.G1
	if ee == 0 {
		goto J
	}
	aN = aM
	am = bA
	aO = bC
K:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(h == 3) != 0 {
		goto L
	}
	bD = bB
M:
	ei = m.G1
	if ei == 0 {
		goto N
	}
	cr = aN
O:
	T = cr
	cs = am
	ct = al
	U = bD
	cu = aO
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ej = m.G1
	if ej == 0 {
		goto Q
	}
	aQ = T
	aR = cs
	an = ct
	aS = cu
R:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(h == 4) != 0 {
		goto S
	}
	bF = U
T:
	eq = m.G1
	if eq == 0 {
		goto U
	}
	cB = aR
V:
	ao = aQ
	aa = cB
	V = an
	W = bF
	R = aS
c:
	er = m.G1
	if er == 0 {
		goto W
	}
	aT = ao
X:
	et = m.G1
	if et == 0 {
		goto Y
	}
	cC = aT
	cD = aa
Z:
	ap = cC
	cE = cD
	cF = V
	bI = W
	bJ = R
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ev = m.G1
	if ev == 0 {
		goto ab
	}
	cG = cE
	cH = cF
ac:
	ab = ap
	aV = cG
	aW = cH
	aq = bI
	cI = bJ
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ey = m.G1
	if ey == 0 {
		goto ae
	}
	ac = cI
af:
	eA = m.G1
	if eA == 0 {
		goto ag
	}
	ar = ab
	aX = aV
	ad = aW
ah:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(h == 5) != 0 {
		goto ai
	}
	aY = aq
aj:
	eE = m.G1
	if eE == 0 {
		goto ak
	}
	bK = ar
	as = aX
	bL = ad
	bM = aY
al:
	eF = m.G1
	if eF == 0 {
		goto am
	}
	cM = bK
	cN = ac
an:
	at = cM
	au = as
	av = bL
	x = bM
	H = cN
d:
	eG = m.G1
	if eG == 0 {
		goto ao
	}
	a0 = at
	a1 = au
	X = av
ap:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(h == 6) != 0 {
		goto aq
	}
	ae = a1
ar:
	eL = m.G1
	if eL == 0 {
		goto as
	}
	a2 = a0
at:
	eO = m.G1
	if eO == 0 {
		goto au
	}
	a3 = a2
av:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(h == 7) != 0 {
		goto aw
	}
	bN = a3
ax:
	eT = m.G1
	if eT == 0 {
		goto ay
	}
	cQ = bN
	cR = X
az:
	cS = cQ
	a4 = cR
aA:
	eX = m.G1
	if eX == 0 {
		goto aB
	}
	aw = cS
aC:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(h == 8) != 0 {
		goto aD
	}
aE:
	e1 = m.G1
	if e1 == 0 {
		S = aw
		v = ae
		L = a4
		I = x
		z = H
		goto b
	}
	cT = aw
	bO = ae
	a5 = a4
	a6 = x
	a7 = H
aF:
	e2 = m.G1
	if e2 == 0 {
		goto aG
	}
	ax = cT
aH:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(h == 9) != 0 {
		goto aI
	}
	bP = bO
aJ:
	e7 = m.G1
	if e7 == 0 {
		S = ax
		v = bP
		L = a5
		I = a6
		z = a7
		goto b
	}
	cV = ax
	bQ = bP
	a8 = a5
	a9 = a6
	ba = a7
aK:
	e8 = m.G1
	if e8 == 0 {
		goto aL
	}
	ay = cV
aM:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(h == 10) != 0 {
		goto aN
	}
	bR = bQ
aO:
	fd = m.G1
	if fd == 0 {
		S = ay
		v = bR
		L = a8
		I = a9
		z = ba
		goto b
	}
	cX = ay
	cY = bR
	bS = a8
	bT = a9
	bU = ba
aP:
	fe = m.G1
	if fe == 0 {
		goto aQ
	}
	bb = cX
	bc = cY
aR:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(h == 11) != 0 {
		goto aS
	}
	cZ = bc
aT:
	S = bb
	v = cZ
	L = bS
	I = bT
	z = bU
b:
	fj = m.G1
	if fj != 0 {
		goto aU
	}
	N = w + 32
aV:
	fk = m.G1
	if fk == 0 {
		goto aW
	}
	bd = S
	be = L
aX:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(h == 12) != 0 {
		goto aY
	}
	O = bd
aZ:
	fq = m.G1
	if fq == 0 {
		goto a0
	}
	bf = be
	P = I
a1:
	ft = m.G1
	if ft == 0 {
		goto a2
	}
	bg = bf
a3:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(h == 13) != 0 {
		goto a4
	}
	bV = bg
a5:
	fy = m.G1
	if fy == 0 {
		goto a6
	}
	c6 = bV
a7:
	c7 = c6
a8:
	fD = m.G1
	if fD == 0 {
		goto a9
	}
	Q = c7
ba:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(h == 14) != 0 {
		goto bb
	}
bc:
	fH = m.G1
	if fH == 0 {
		goto bd
	}
	bh = e
be:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(h == 15) != 0 {
		goto bf
	}
	bi = bh
bg:
	fO = m.G1
	if fO == 0 {
		goto bh
	}
bi:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(h == 16) != 0 {
		goto bj
	}
	bX = d
bk:
	fS = m.G1
	if fS == 0 {
		goto bl
	}
	db = f
bm:
	az = db
	aA = bi
	af = O
	aB = bX
	aC = Q
	aD = P
e:
	fU = m.G1
	if fU == 0 {
		goto bn
	}
	dc = az
	dd = aB
bo:
	de = dc
	df = aA
	bk = g
	ag = af
	bl = v
	ah = b
	y = dd
	bm = aC
	bn = aD
	bo = z
	bp = N
bp:
	fW = m.G1
	if fW == 0 {
		goto bq
	}
	aE = de
	Y = df
br:
	fY = m.G1
	if aE != 0 {
		goto bs
	}
	dg = 1
bt:
	if dg != 0 {
		goto bu
	}
bv:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(h == 18) != 0 {
		goto bw
	}
	bq = aE
bx:
	f4 = m.G1
	if f4 == 0 {
		goto by
	}
bz:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(h == 19) != 0 {
		goto bA
	}
bB:
	b3 = ag
	b4 = ah
h:
	gI = m.G1
	if gI == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 44
	du = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(C)))
	dw = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(C)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(C)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(C)+24))
	dB = *(*int32)(unsafe.Add(a, uint32(C)+28))
	dC = *(*int32)(unsafe.Add(a, uint32(C)+32))
	dD = *(*int32)(unsafe.Add(a, uint32(C)+36))
	dE = *(*int32)(unsafe.Add(a, uint32(C)+40))
	dF = *(*int32)(unsafe.Add(a, uint32(C)+4))
	f = dv
	e = dF
	g = dw
	b5 = dx
	b6 = dA
	b7 = dy
	b8 = dz
	E = dB
	F = dC
	A = dD
	b9 = dE
	goto l
a:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = u
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = t
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 44
	m.StepsLeft = c
	return 0
m:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	h = dM
	goto n
o:
	dO = m.G0
	bt = dO - 192
	m.G0 = bt
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(bt)+188)) = bu
	ca = e<<2 + f
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+32))
	K = bu
	G = base.B2i32(cb == bu)
	b = bt
	aF = cb
	w = ca
	goto p
q:
	if G != 0 {
		dQ = *(*int32)(unsafe.Add(a, uint32(f)))
		d = dQ
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	de = f
	df = e
	bk = g
	ag = K
	bl = G
	ah = b
	y = aF
	bm = E
	bn = F
	bo = A
	bp = w
	goto bp
s:
	switch e {
	case 0, 1:
		ce = K
		cf = G
		goto w
	case 2, 3:
		cj = K
		ck = G
		cl = E
		aJ = F
		goto B
	case 4, 5:
		cn = K
		bA = G
		al = E
		bB = F
		goto G
	default:
		cX = K
		cY = G
		bS = E
		bT = F
		bU = A
		goto aP
	case 7:
		cT = K
		bO = G
		a5 = E
		a6 = F
		a7 = A
		goto aF
	case 9:
		cV = K
		bQ = G
		a8 = E
		a9 = F
		ba = A
		goto aK
	case 11:
	}
	dS = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dS
	ai = b + 32
	bv = cc
	goto t
u:
	m.StepsLeft = c - 1
	dU = Fn2215(m, 25307654, ai)
	a = m.M
	c = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		i = f
		j = e
		k = g
		l = ai
		n = bv
		o = b
		p = d
		q = E
		r = F
		s = A
		t = w
		u = 0
		goto a
	}
	bw = dU
	goto v
x:
	dY = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ch = b - -64
	bx = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(ch))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[29])))
	aj = dZ
	aG = b + 48
	aH = cg
	aI = ch
	goto y
z:
	m.StepsLeft = c - 1
	d1 = Fn2215(m, aj, aG)
	a = m.M
	c = m.StepsLeft
	ci = 1
	d2 = m.G1
	if d2 == ci {
		i = f
		j = e
		k = g
		l = aj
		n = aG
		o = b
		p = d
		q = aH
		r = aI
		s = A
		t = w
		u = ci
		goto a
	}
	by = d1
	goto A
C:
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d5
	d7 = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[29])))
	ak = d7
	aK = b + 80
	aL = cm
	goto D
E:
	m.StepsLeft = c - 1
	d9 = Fn2215(m, ak, aK)
	a = m.M
	c = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		i = f
		j = e
		k = g
		l = ak
		n = aK
		o = b
		p = d
		q = aL
		r = aJ
		s = A
		t = w
		u = 2
		goto a
	}
	bz = d9
	goto F
H:
	co = 0
	ed = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aM = base.B2i32(co <= ed)
	bC = co
	goto I
J:
	if aM != 0 {
		cp = 1
		*(*int32)(unsafe.Add(a, uint32(b)+152)) = cp
		*(*int32)(unsafe.Add(a, uint32(b)+148)) = 25403579
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
		aN = b + 188
		am = b + 144
		aO = cp
		goto K
	}
	ao = aM
	aa = bA
	V = al
	W = 0
	R = bC
	goto c
L:
	m.StepsLeft = c - 1
	eg = Fn3615(m, aN, 25294039, am)
	a = m.M
	c = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		i = f
		j = e
		k = g
		l = aN
		n = am
		o = b
		p = d
		q = al
		r = bB
		s = aO
		t = w
		u = 3
		goto a
	}
	bD = eg
	goto M
N:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cq != 0 {
		ao = cq
		aa = am
		V = al
		W = bD
		R = aO
		goto c
	}
	cr = 1
	goto O
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cv = base.B2i32(T <= Z)
	ek = base.B2i32(Z < T)
	if Z < T {
		ao = T
		aa = Z
		V = ek
		W = U
		R = cv
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aP = T - 1
bD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cw == 0 {
		goto i
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+24))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(el+aP))))
	if em != 0 {
		goto i
	}
	bE = aP + 1
	if bE < Z {
		aP = bE
		goto bD
	}
	ao = bE
	aa = Z
	V = cw
	W = U
	R = 0
	goto c
i:
	cx = aP + 2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	if U != 0 {
		goto bE
	}
	cy = 25403579
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cy
	aQ = cx
	aR = b + 188
	an = b + 128
	aS = cv
	goto R
bE:
	cy = 25348413
	goto bF
S:
	m.StepsLeft = c - 1
	eo = Fn3615(m, aR, 25294039, an)
	a = m.M
	c = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		i = f
		j = e
		k = g
		l = aQ
		n = aR
		o = b
		p = d
		q = an
		r = U
		s = aS
		t = w
		u = 4
		goto a
	}
	bF = eo
	goto T
U:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+188))
	cA = base.B2i32(cz == 0)
	if cz == 0 {
		T = aQ
		cs = cA
		ct = an
		U = bF
		cu = aS
		goto P
	}
	cB = cA
	goto V
W:
	es = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aT = base.B2i32(es == 0)
	goto X
Y:
	if aT != 0 {
		at = aT
		au = aa
		av = V
		x = W
		H = R
		goto d
	}
	bG = 0
	eu = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bH = R | base.B2i32(eu != bG)
	if bH != 0 {
		at = bG
		au = bH
		av = V
		x = W
		H = R
		goto d
	}
	cC = bG
	cD = bH
	goto Z
ab:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ew = base.B2i32(aU <= ap)
	if aU <= ap {
		at = ap
		au = aU
		av = ew
		x = bI
		H = bJ
		goto d
	}
	ex = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cG = aU
	cH = ex
	goto ac
ae:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ab+aW))))
	ac = ez
	goto af
ag:
	if ac != 0 {
		bK = ab
		as = aV
		bL = aW
		bM = aq
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab + aV + 2
	ar = ab + 1
	aX = b + 188
	ad = b + 112
	goto ah
ai:
	m.StepsLeft = c - 1
	eC = Fn3615(m, aX, 25294047, ad)
	a = m.M
	c = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		i = f
		j = e
		k = g
		l = ar
		n = aX
		o = b
		p = d
		q = ad
		r = aq
		s = ac
		t = w
		u = 5
		goto a
	}
	aY = eC
	goto aj
ak:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	cK = base.B2i32(cJ == 0)
	if cJ == 0 {
		ap = ar
		cE = cK
		cF = ad
		bI = aY
		bJ = ac
		goto aa
	}
	at = ar
	au = cK
	av = ad
	x = aY
	H = ac
	goto d
am:
	aZ = bK + 1
	cL = base.B2i32(aZ < as)
	if aZ < as {
		ab = aZ
		aV = as
		aW = bL
		aq = bM
		cI = cL
		goto ad
	}
	cM = aZ
	cN = cL
	goto an
ao:
	gS = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gS
	eH = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[29])))
	a0 = b + 188
	a1 = eH
	X = b + 96
	goto ap
aq:
	m.StepsLeft = c - 1
	eJ = Fn3615(m, a0, a1, X)
	a = m.M
	c = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		i = f
		j = e
		k = g
		l = a0
		n = a1
		o = b
		p = d
		q = X
		r = x
		s = H
		t = w
		u = 6
		goto a
	}
	ae = eJ
	goto ar
as:
	eM = base.B2i32(x == 0)
	if x == 0 {
		S = eM
		v = ae
		L = X
		I = x
		z = H
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, _consts[23]))
	a2 = base.B2i32(eN == 0)
	goto at
au:
	if a2 != 0 {
		cS = a2
		a4 = X
		goto aA
	}
	eP = *(*int32)(unsafe.Add(a, _consts[24]))
	a3 = eP
	goto av
aw:
	m.StepsLeft = c - 1
	eR = m.T0[a3].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	c = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		i = f
		j = e
		k = g
		l = a3
		n = ae
		o = b
		p = d
		q = X
		r = x
		s = H
		t = w
		u = 7
		goto a
	}
	bN = eR
	goto ax
ay:
	eU = 28479688
	cO = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = cO - bN
	eV = 28479724
	eW = *(*int32)(unsafe.Add(a, _consts[26]))
	cP = eW - 1
	*(*int32)(unsafe.Add(a, _consts[26])) = cP
	cQ = cP
	cR = cO
	goto az
aB:
	eY = *(*int32)(unsafe.Add(a, _consts[27]))
	aw = eY
	goto aC
aD:
	m.StepsLeft = c - 1
	m.T0[aw].(func(*base.Module, int32))(m, x)
	a = m.M
	c = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		i = f
		j = e
		k = g
		l = aw
		n = ae
		o = b
		p = d
		q = a4
		r = x
		s = H
		t = w
		u = 8
		goto a
	}
	goto aE
aG:
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	gT = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gT
	if e3 != 0 {
		goto bG
	}
	cU = 25403579
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cU
	ax = b + 160
	goto aH
bG:
	cU = 25330522
	goto bH
aI:
	m.StepsLeft = c - 1
	e5 = Fn2215(m, 25352037, ax)
	a = m.M
	c = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		i = f
		j = e
		k = g
		l = ax
		n = bO
		o = b
		p = d
		q = a5
		r = a6
		s = a7
		t = w
		u = 9
		goto a
	}
	bP = e5
	goto aJ
aL:
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	gU = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = gU
	if e9 != 0 {
		goto bI
	}
	cW = 25403579
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cW
	ay = b + 176
	goto aM
bI:
	cW = 25234182
	goto bJ
aN:
	m.StepsLeft = c - 1
	fb = Fn2215(m, 25330348, ay)
	a = m.M
	c = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		i = f
		j = e
		k = g
		l = ay
		n = bQ
		o = b
		p = d
		q = a8
		r = a9
		s = ba
		t = w
		u = 10
		goto a
	}
	bR = fb
	goto aO
aQ:
	gV = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gV
	ff = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[29])))
	bb = ff
	bc = b + 16
	goto aR
aS:
	m.StepsLeft = c - 1
	fh = Fn2215(m, bb, bc)
	a = m.M
	c = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		i = f
		j = e
		k = g
		l = bb
		n = bc
		o = b
		p = d
		q = bS
		r = bT
		s = bU
		t = w
		u = 11
		goto a
	}
	cZ = fh
	goto aT
aU:
	N = w
	goto aV
aW:
	if v == 0 {
		goto bK
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	fl = *(*int32)(unsafe.Add(a, uint32(c0)+108))
	*(*int32)(unsafe.Add(a, uint32(c0)+108)) = fl + 1
	if 3 < uint32(e) {
		goto bL
	}
	c1 = 161
bM:
	fm = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = fm
	be = c1
	goto aX
bK:
	az = f
	aA = e
	af = 7
	aB = d
	aC = L
	aD = I
	goto e
bL:
	c1 = 165
	goto bM
aY:
	c2 = 0
	m.StepsLeft = c - 1
	fo = Fn2241(m, bd, v, -1, be, c2, N, c2)
	a = m.M
	c = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		i = f
		j = e
		k = g
		l = bd
		n = v
		o = b
		p = d
		q = be
		r = I
		s = z
		t = N
		u = 12
		goto a
	}
	O = fo
	goto aZ
a0:
	c3 = *(*int32)(unsafe.Add(a, uint32(f)))
	fr = *(*int32)(unsafe.Add(a, uint32(c3)+108))
	c4 = fr - 1
	*(*int32)(unsafe.Add(a, uint32(c3)+108)) = c4
	fs = *(*int32)(unsafe.Add(a, _consts[23]))
	bf = base.B2i32(fs == 0)
	P = c4
	goto a1
a2:
	if bf != 0 {
		c7 = bf
		goto a8
	}
	fu = *(*int32)(unsafe.Add(a, _consts[24]))
	bg = fu
	goto a3
a4:
	m.StepsLeft = c - 1
	fw = m.T0[bg].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	c = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		i = f
		j = e
		k = g
		l = O
		n = v
		o = b
		p = d
		q = bg
		r = P
		s = z
		t = N
		u = 13
		goto a
	}
	bV = fw
	goto a5
a6:
	fz = 28479688
	fA = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = fA - bV
	fB = 28479724
	fC = *(*int32)(unsafe.Add(a, _consts[26]))
	c5 = fC - 1
	*(*int32)(unsafe.Add(a, _consts[26])) = c5
	c6 = c5
	goto a7
a9:
	fE = *(*int32)(unsafe.Add(a, _consts[27]))
	Q = fE
	goto ba
bb:
	m.StepsLeft = c - 1
	m.T0[Q].(func(*base.Module, int32))(m, v)
	a = m.M
	c = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		i = f
		j = e
		k = g
		l = O
		n = v
		o = b
		p = d
		q = Q
		r = P
		s = z
		t = N
		u = 14
		goto a
	}
	goto bc
bd:
	if uint32(e) < 4 {
		bW = e
		goto f
	}
	if O != 1 {
		bW = e
		goto f
	}
	c8 = base.B2i32(11 <= uint32(e))
	if 11 <= uint32(e) {
		bW = c8
		goto f
	}
	az = f
	aA = c8
	af = 267
	aB = d
	aC = Q
	aD = P
	goto e
f:
	if O == 0 {
		goto bN
	}
	fI = *(*int32)(unsafe.Add(a, uint32(f)))
	c9 = *(*int32)(unsafe.Add(a, uint32(fI)+164))
	fJ = base.B2i32(c9 == 0)
	if c9 == 0 {
		az = f
		aA = fJ
		af = O
		aB = d
		aC = Q
		aD = P
		goto e
	}
	fK = *(*int32)(unsafe.Add(a, uint32(d)))
	bh = fK
	goto be
bN:
	az = f
	aA = bW
	af = 0
	aB = d
	aC = Q
	aD = P
	goto e
bf:
	m.StepsLeft = c - 1
	fM = Fn2265(m, bh)
	a = m.M
	c = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		i = f
		j = bh
		k = g
		l = O
		n = v
		o = b
		p = d
		q = Q
		r = P
		s = z
		t = N
		u = 15
		goto a
	}
	bi = fM
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	goto bi
bj:
	m.StepsLeft = c - 1
	fQ = Fn2215(m, 25208518, b)
	a = m.M
	c = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		i = f
		j = bi
		k = g
		l = O
		n = v
		o = b
		p = d
		q = Q
		r = P
		s = z
		t = N
		u = 16
		goto a
	}
	bX = fQ
	goto bk
bl:
	fT = *(*int32)(unsafe.Add(a, uint32(f)))
	da = *(*int32)(unsafe.Add(a, uint32(fT)+164))
	*(*int32)(unsafe.Add(a, uint32(da))) = bX
	db = da
	goto bm
bn:
	bj = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	fV = base.B2i32(bj == 0)
	if bj == 0 {
		b3 = af
		b4 = b
		goto h
	}
	dc = fV
	dd = bj
	goto bo
bq:
	fX = *(*int32)(unsafe.Add(a, uint32(y)))
	gW = *(*int64)(unsafe.Add(a, uint32(y)+136))
	aE = base.B2i32(gW <= 0)
	Y = fX
	goto br
bs:
	dg = fY
	goto bt
bu:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(h == 17) != 0 {
		goto bO
	}
bP:
	goto bv
bO:
	m.StepsLeft = c - 1
	Fn2251(m, Y, y)
	a = m.M
	c = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		i = aE
		j = Y
		k = bk
		l = ag
		n = bl
		o = ah
		p = y
		q = bm
		r = bn
		s = bo
		t = bp
		u = 17
		goto a
	}
	goto bP
bw:
	m.StepsLeft = c - 1
	f2 = Fn2252(m, y)
	a = m.M
	c = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		i = aE
		j = Y
		k = bk
		l = ag
		n = bl
		o = ah
		p = y
		q = bm
		r = bn
		s = bo
		t = bp
		u = 18
		goto a
	}
	bq = f2
	goto bx
by:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = bY
	f5 = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+151)) = uint8(f5)
	dp = 0
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = dp
	f6 = 65282
	*(*uint16)(unsafe.Add(a, uint32(y)+148)) = uint16(f6)
	*(*int64)(unsafe.Add(a, uint32(y)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(y)+64)) = dp
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = bY
	if bq == bY {
		goto bQ
	}
bR:
	goto bz
bQ:
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+83)))
	if f7 == 0 {
		b3 = ag
		b4 = ah
		goto h
	}
	goto bR
bA:
	bZ = 0
	f9 = m.G1
	if f9 == 2 {
		goto bS
	}
	B = Y
	b0 = bq
bT:
	gg = m.G1
	if gg == 2 {
		goto bU
	}
	di = bZ
bV:
	gn = m.G1
	if gn == 0 {
		goto bW
	}
	br = bZ
	dj = bZ
bX:
	gq = m.G1
	if gq == 0 {
		goto bY
	}
	dm = b0
bZ:
	gu = m.G1
	dn = 0
	if base.B2i32(gu == dn)|base.B2i32(di == dn) != 0 {
		goto b0
	}
b1:
	gw = m.G1
	if gw == 0 {
		goto g
	}
b2:
	gx = m.G1
	if gx == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gH = m.G1
	if gH == 1 {
		i = bq
		j = Y
		k = bk
		l = ag
		n = bl
		o = ah
		p = y
		q = bm
		r = bn
		s = bo
		t = bp
		u = 19
		goto a
	}
	goto bB
bS:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 8
	gd = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(dh)))
	gf = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	B = ge
	b0 = gf
	goto bT
b3:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = 0
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(do))) = B
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = dm
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 8
	goto g
bU:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	di = gm
	goto bV
bW:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(B)+83)))
	br = gp
	dj = base.B2i32(b0 == 3082)
	goto bX
bY:
	if dj|br&255 == 0 {
		goto b2
	}
	gr = base.B2i32(br&255 == 0)
	if br&255 == 0 {
		b2 = gr
		goto j
	}
	dk = *(*int32)(unsafe.Add(a, uint32(B)+220))
	if dk != 0 {
		b2 = dk
		goto j
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(B)+320)) = bs
	*(*uint8)(unsafe.Add(a, uint32(B)+83)) = uint8(bs)
	gs = *(*int32)(unsafe.Add(a, uint32(B)+328))
	dl = gs - 1
	*(*int32)(unsafe.Add(a, uint32(B)+328)) = dl
	if dl == bs {
		goto b4
	}
	b1 = bs
b5:
	*(*uint16)(unsafe.Add(a, uint32(B)+332)) = uint16(b1)
	b2 = b1
j:
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = 7
	dm = b2
	goto bZ
b4:
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(B)+334)))
	b1 = gt
	goto b5
b0:
	m.StepsLeft = c - 1
	Fn2262(m, B, 7)
	a = m.M
	c = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		goto b3
	}
	goto b1
bC:
	m.G0 = b4 + 192
	m.StepsLeft = c
	return b3
}
func Fn4899(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, jW, jX, jY, jZ, j0, K, j1, j2, j3, j4, j5, j6, j7, j8, L int32
	var fU, aU, aV, aW, aX, fV, au, j9, ka, kb, kc, kd, ke, kf, g, kg int32
	var kh, fW, bQ, ae, ki, fX, fY, kj, fZ, dC, dD, bR, c, ah, kk, aY int32
	var f0, dE, dF, dG, kl, f1, km, kn, f2, f3, ko, dH, f4, kp, f5, kq int32
	var N, dI, C, e, kr, aZ, f6, dJ, dK, dL, ks, f7, kt, ku, f8, f9 int32
	var kv, kw, ga, kx, dM, d, ky, bS, dN, dO, kz, kA, kB, gb, kC, kD int32
	var gc, kE, f, kF, bT, dP, dQ, kG, kH, kI, gd, kJ, kK, ge, kL, dR int32
	var t, kM, kN, kO, kP, gf, gg, kQ, bU, kR, bV, kS, kT, bW, kU, gh int32
	var kV, kW, kX, kY, kZ, dS, k0, k1, k2, a0, dT, gi, k3, k4, k5, k6 int32
	var k7, k8, k9, gj, la, a1, lb, gk, gl, lc, ld, bX, le, gm, lf, lg int32
	var bY, lh, li, lj, lk, ll, lm, dU, ln, lo, lp, dV, lq, bZ, lr, ls int32
	var gn, lt, lu, gp, gq, lv, lw, b0, lx, gr, ly, lz, lA, lB, lC, dW int32
	var lD, lE, lF, a2, dX, gs, lG, lH, lI, lJ, lK, lL, lM, gt, lN, a3 int32
	var lO, gu, gv, lP, lQ, b1, lR, gw, lS, lT, b2, lU, lV, lW, lX, lY int32
	var lZ, dY, l1, l2, l3, dZ, l4, b3, l5, l6, l7, av, l8, b4, l9, ma int32
	var mb, mc, md, me, b5, mf, mg, mh, mi, b6, d0, d1, d2, mj, mk, ml int32
	var mm, mn, mo, mp, mq, gx, gy, mr, ms, gz, mt, mu, mv, mw, mx, my int32
	var mz, b7, mA, mB, mC, gA, mD, aw, mE, gB, gC, gD, b8, a4, mF, d3 int32
	var d4, mG, gE, mH, mI, mJ, mK, mL, d5, mM, mN, F, gF, mO, mP, mQ int32
	var mR, mS, mT, mU, ax, mV, d6, mW, mX, gG, gH, d7, mY, gI, mZ, m0 int32
	var gJ, m1, m2, ay, m3, m4, gK, m5, m6, m7, m8, m9, na, nb, nc, nd int32
	var gL, ne, nf, gM, ng, a5, a6, nh, ni, nj, nk, nl, nm, d8, nn, no int32
	var np, nq, b9, af, nr, gN, ns, nt, nu, nv, nw, d9, nx, ny, G, gO int32
	var nz, nA, nB, nC, nD, nE, nF, az, nG, ea, nH, nI, gP, gQ, eb, nJ int32
	var gR, nK, nL, gS, nM, nN, aA, nO, nP, gT, nQ, nR, nS, nT, nU, nV int32
	var nW, nX, nY, gU, nZ, n0, gV, n1, a7, a8, n2, n3, n4, n5, n6, n7 int32
	var ec, n8, n9, oa, ob, oc, gW, od, oe, of, og, oh, ed, oi, oj, H int32
	var gX, ok, ol, om, on, oo, op, oq, aB, or, ee, os, ot, gY, gZ, ef int32
	var ou, g0, ov, ow, g1, ox, oy, aC, oz, oA, g2, oB, oC, oD, oE, oF int32
	var oG, oH, oI, oJ, g3, oK, oL, g4, oM, a9, ba, oN, oO, oP, oQ, oR int32
	var oS, eg, oT, oU, oV, oW, oX, g5, bb, oY, g6, oZ, ca, o0, o1, o2 int32
	var o3, o4, cb, o5, o6, o7, g7, g8, g9, o8, o9, pa, pb, pc, pd, pe int32
	var eh, pf, pg, ei, ha, ph, cc, cd, ej, pi, hb, pj, pk, ai, pl, ek int32
	var pm, pn, po, hc, pp, pq, hd, he, hf, pr, ps, pt, pu, pv, pw, ce int32
	var px, py, pz, hg, pA, el, pB, hh, pC, hi, hj, hk, em, pD, hl, pE int32
	var pF, pG, pH, pI, hm, pJ, en, pK, pL, pM, pN, pO, pP, pQ, eo, pR int32
	var hn, pS, pT, cf, pU, pV, ho, pW, hp, pX, hq, hr, pY, pZ, p0, p1 int32
	var p2, p3, hs, p4, p5, p6, ht, p7, ep, p8, cg, J, p9, qa, bc, hu int32
	var qb, ch, qc, qd, qe, qf, qg, ci, qh, qi, qj, hv, hw, hx, qk, ql int32
	var qm, qn, qo, qp, qq, eq, qr, qs, er, hy, qt, cj, ck, es, qu, hz int32
	var qv, qw, aj, qx, et, qy, qz, qA, hA, qB, qC, hB, hC, hD, qD, qE int32
	var qF, qG, qH, qI, cl, qJ, qK, qL, hE, qM, eu, qN, hF, qO, qP, cm int32
	var qQ, qR, qS, cn, qT, hG, qU, qV, qW, hH, y, qX, co, qY, qZ, hI int32
	var q0, hJ, bd, hK, q1, cp, hL, ev, ew, ex, cq, q2, cr, q3, q4, q5 int32
	var q6, q7, be, q8, q9, ra, rb, rc, aD, cs, hM, hN, hO, rd, re, rf int32
	var rg, rh, ri, rj, ey, rk, rl, am, hP, bf, ct, cu, rm, hQ, rn, ro int32
	var bg, rp, ez, rq, eA, cv, rr, rs, hR, cw, hS, rt, eB, ru, rv, eC int32
	var rw, hT, hU, hV, rx, hW, hX, hY, ry, rz, rA, rB, rC, rD, bh, rE int32
	var rF, rG, hZ, rH, cx, rI, h0, h1, eD, cy, rJ, cz, rK, rL, rM, rN int32
	var rO, cA, rP, rQ, rR, h2, h3, h4, rS, rT, rU, rV, rW, rX, rY, eE int32
	var rZ, r0, eF, h5, r1, cB, cC, eG, r2, h6, r3, r4, ak, r5, eH, r6 int32
	var r7, r8, h7, r9, sa, h8, h9, ia, sb, sc, sd, se, sf, sg, cD, sh int32
	var si, sj, ib, sk, eI, sl, aE, an, sm, eJ, sn, so, sp, sq, sr, cE int32
	var ss, st, su, sv, aF, ao, ic, id, sw, sx, sy, sz, sA, sB, sC, bi int32
	var sD, sE, ie, O, cF, sF, ig, sG, ih, sH, sI, eK, sJ, U, sK, bj int32
	var sL, sM, sN, sO, ii, sP, eL, sQ, bk, sR, cG, cH, sS, ij, sT, sU int32
	var sV, sW, cI, sX, ik, sY, sZ, il, eM, s0, cJ, cK, cL, cM, s1, s2 int32
	var s3, s4, s5, s6, cN, s7, s8, s9, im, ta, cO, tb, in, tc, td, te int32
	var tf, tg, eN, th, ti, tj, aG, bl, io, tk, tl, tm, tn, to, tp, tq int32
	var cP, tr, ip, ts, cQ, iq, tt, ir, tu, tv, eO, tw, V, tx, cR, ty int32
	var tz, tA, tB, is, tC, eP, tD, aH, tE, tF, tG, it, tH, eQ, eR, eS int32
	var tI, tJ, tK, tL, tM, tN, eT, tO, tP, tQ, cS, tR, u, tS, cT, tT int32
	var tU, cU, tV, iu, tW, tX, tY, tZ, t0, eU, t1, t2, t3, bm, eV, iv int32
	var t4, t5, t6, t7, t8, t9, ua, iw, ub, bn, uc, ix, iy, ud, ue, cV int32
	var uf, iz, ug, uh, cW, ui, uj, uk, ul, um, un, eW, uo, up, uq, eX int32
	var ur, cX, us, ut, uu, iA, uv, uw, iB, iC, ux, uy, cY, uz, iD, uA int32
	var uB, uC, uD, uE, eY, uF, uG, uH, bo, eZ, iE, uI, uJ, uK, uL, uM int32
	var uN, uO, iF, uP, bp, uQ, iG, iH, uR, uS, cZ, uT, iI, uU, uV, c0 int32
	var uW, uX, uY, uZ, u0, u1, e0, u2, u3, u4, e1, u5, c1, u6, u7, u8 int32
	var iJ, aI, u9, iK, bq, c2, va, vb, vc, vd, ve, vf, c3, vg, vh, vi int32
	var vj, c4, e2, e3, e4, vk, vl, vm, vn, vo, vp, vq, vr, iL, iM, vs int32
	var vt, iN, vu, vv, vw, vx, vy, vz, vA, c5, vB, vC, vD, iO, vE, aJ int32
	var vF, c6, al, vG, vH, vI, c7, vJ, e5, vK, vL, vM, vN, vO, c8, vP int32
	var vQ, vR, vS, aK, ap, iP, iQ, vT, vU, vV, vW, vX, vY, vZ, br, v0 int32
	var v1, iR, P, c9, v2, iS, v3, iT, v4, v5, e6, v6, W, v7, bs, v8 int32
	var v9, wa, wb, iU, wc, e7, wd, bt, we, da, db, wf, iV, wg, wh, wi int32
	var wj, dc, wk, iW, wl, wm, iX, e8, wn, dd, de, df, dg, wo, wp, wq int32
	var wr, ws, wt, dh, wu, wv, ww, iY, wx, bu, wy, wz, aL, iZ, wA, wB int32
	var wC, di, wD, wE, dj, wF, e9, wG, wH, wI, wJ, wK, dk, wL, wM, wN int32
	var wO, aM, aq, i0, i1, wP, wQ, wR, wS, wT, wU, wV, bv, wW, wX, i2 int32
	var Q, dl, wY, i3, wZ, i4, w0, w1, fa, w2, X, w3, bw, w4, w5, w6 int32
	var w7, i5, w8, fb, w9, bx, xa, dm, dn, xb, i6, xc, xd, xe, xf, do int32
	var xg, i7, xh, xi, i8, fc, xj, dp, dq, dr, ds, xk, xl, xm, xn, xo int32
	var xp, dt, xq, xr, xs, i9, xt, ja, R, Y, Z, aa, xu, aN, by, bz int32
	var bA, bB, bC, bD, xv, xw, xx, jb, du, fd, fe, ff, fg, fh, xy, xz int32
	var dv, xA, fi, xB, xC, xD, xE, xF, bE, xG, xH, xI, xJ, xK, dw, dx int32
	var fj, jc, fk, xL, xM, xN, xO, xP, xQ, xR, fl, xS, xT, jd, aO, xU int32
	var je, xV, xW, fm, xX, xY, jf, jg, fn, xZ, jh, x0, x1, ji, jj, jk int32
	var jl, x2, x3, x4, x5, x6, x7, bF, x8, x9, ya, yb, yc, jm, jn, fo int32
	var jo, jp, jq, jr, yd, ye, fp, yf, fq, yg, yh, yi, yj, yk, bG, yl int32
	var ym, yn, yo, yp, dy, dz, fr, js, fs, yq, yr, ys, yt, yu, yv, yw int32
	var ft, yx, yy, jt, aP, yz, ju, yA, yB, fu, yC, yD, jv, jw, fv, yE int32
	var jx, yF, yG, jy, jz, jA, jB, yH, yI, yJ, yK, yL, yM, bH, yN, yO int32
	var yP, yQ, yR, h, i, j, k, l, n, o, p, yS, yT, yU, yV, yW int32
	var yX, S, yY, yZ, y0 int32
	var fw, y1, y2, y3, D, A, z, jC, y4, ar, y5, y6, fx, fy, y7, fz float64
	var fA, jD, y8, bI, aQ, jE, E, y9, as, za, zb, fB, fC, zc, fD, fE float64
	var jF, zd, bJ, aR, B, ze, at, zf, zg, fF, fG, zh, fH, fI, jG, zi float64
	var bK, aS, I, jH, jI, jJ, jK, fJ, bL, jL, bM, fK, jM, jN, jO, jP float64
	var dA, fL, jQ, jR, jS, aT, dB, fM, T, zj, fN, zk, fO, v, w, x float64
	var zl, fP, zm, fQ, ab, ac, ad, bN, bO, bP, fR, fS, fT, jT, jU, jV float64
	var q, r, s float64
	ag = 0
	fw = float64(0)
	jW = m.G1
	if jW == 2 {
		goto al
	}
	L = l0
	fU = ag
	aU = ag
	aV = ag
	aW = ag
	aX = ag
	fV = ag
	D = fw
	au = ag
	A = fw
	z = fw
am:
	j9 = m.G1
	if j9 == 2 {
		goto an
	}
	g = ag
ao:
	kg = m.G1
	if kg == 0 {
		goto ap
	}
	bQ = fU
	ae = fV
aq:
	ki = m.G1
	if ki == 0 {
		goto ar
	}
	dD = bQ
	bR = aV
	c = aW
	ah = aX
as:
	kk = m.G1
	if kk == 0 {
		goto at
	}
	dF = dD
	dG = aU
au:
	kl = m.G1
	f1 = 0
	if base.B2i32(kl == f1)|base.B2i32(g == f1) != 0 {
		goto av
	}
aw:
	kn = m.G1
	if kn == 0 {
		goto ax
	}
	f2 = dF
	f3 = dG
ay:
	ko = m.G1
	if ko == 0 {
		goto az
	}
	N = L
	dI = f2
	C = f3
	e = au
aA:
	kr = m.G1
	if kr == 0 {
		goto aB
	}
	dK = dI
	dL = bR
aC:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(g == 1) != 0 {
		goto aD
	}
aE:
	ku = m.G1
	if ku == 0 {
		goto aF
	}
	f8 = dK
	f9 = dL
aG:
	kv = m.G1
	if kv == 0 {
		goto aH
	}
	dM = f8
	d = f9
aI:
	ky = m.G1
	if ky == 0 {
		goto aJ
	}
	dO = dM
aK:
	kz = m.G1
	if base.B2i32(kz == 0)|base.B2i32(g == 2) != 0 {
		goto aL
	}
aM:
	kB = m.G1
	if kB == 0 {
		goto aN
	}
	gb = dO
aO:
	kC = m.G1
	if kC == 0 {
		goto aP
	}
	f = gb
aQ:
	kF = m.G1
	if kF == 0 {
		goto aR
	}
	dQ = ah
aS:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(g == 3) != 0 {
		goto aT
	}
aU:
	kI = m.G1
	if kI == 0 {
		goto aV
	}
	gd = dQ
aW:
	kJ = m.G1
	if kJ == 0 {
		goto aX
	}
	dR = N
	t = gd
aY:
	kM = m.G1
	if kM == 0 {
		goto aZ
	}
	bU = dR
a0:
	kR = m.G1
	if kR == 0 {
		goto a1
	}
	bV = bU
a2:
	kS = m.G1
	if kS == 0 {
		goto a3
	}
	bW = bV
a4:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(g == 4) != 0 {
		goto a5
	}
	bZ = bW
a6:
	lr = m.G1
	if lr == 0 {
		goto a7
	}
	gn = bZ
a8:
	lt = m.G1
	if lt == 0 {
		goto a9
	}
	b0 = gn
ba:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(g == 5) != 0 {
		goto bb
	}
	b3 = b0
bc:
	l5 = m.G1
	if l5 == 0 {
		goto bd
	}
	av = b3
f:
	l8 = m.G1
	if l8 == 0 {
		goto be
	}
	b4 = av
bf:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(g == 6) != 0 {
		goto bg
	}
	aw = b4
bh:
	mE = m.G1
	if mE != 0 {
		goto bi
	}
	gB = base.B2i32(aw == 10)
	if aw == 10 {
		jb = aw
		du = f
		fd = gB
		fe = d
		ff = c
		fg = t
		fR = D
		fh = e
		fS = A
		fT = z
		goto bj
	}
	gC = gB
	gD = base.B2i32(aw&-3 != 0)
bk:
	b8 = gC
	a4 = gD
K:
	if a4 != 0 {
		goto bl
	}
	jC = math.Float64frombits(uint64(0x7ff0000000000000))
bm:
	mF = m.G1
	if mF == 0 {
		b9 = a4
		af = b8
		E = jC
		goto bn
	}
	d3 = a4
	d4 = b8
bo:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(g == 7) != 0 {
		goto bp
	}
	jE = D
bq:
	b9 = d3
	af = d4
	E = jE
bn:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(g == 8) != 0 {
		goto br
	}
	B = A
bs:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(g == 9) != 0 {
		goto bt
	}
	I = z
bu:
	oX = m.G1
	if oX == 0 {
		goto bv
	}
	bb = b9
	T = E
bw:
	oY = m.G1
	if bb != 0 {
		goto bx
	}
	g6 = 1
by:
	if g6 != 0 {
		goto bz
	}
	hh = bb
bA:
	pC = m.G1
	if pC == 0 {
		goto bB
	}
	em = hh
bC:
	pD = m.G1
	if base.B2i32(pD == 0)|base.B2i32(g == 11) != 0 {
		goto bD
	}
	ep = em
bE:
	p8 = m.G1
	if p8 == 0 {
		R = ep
		Y = f
		Z = af
		aa = c
		ab = T
		ac = B
		ad = I
		goto b
	}
	cg = ep
	J = af
	v = T
	w = B
	x = I
u:
	p9 = m.G1
	qa = m.G1
	if qa != 0 {
		goto bF
	}
	bc = base.B2i32(d != 2)
bG:
	if bc != 0 {
		goto bH
	}
	hu = 1
bI:
	if hu != 0 {
		goto bJ
	}
	hF = bc
bK:
	qO = m.G1
	if qO == 0 {
		goto bL
	}
	cm = hF
bM:
	qQ = m.G1
	if base.B2i32(qQ == 0)|base.B2i32(g == 13) != 0 {
		goto bN
	}
	cn = cm
bO:
	qT = m.G1
	if cn != 0 {
		goto bP
	}
	hG = 1
bQ:
	if hG != 0 {
		goto bR
	}
	y = f
bS:
	qX = m.G1
	if qX != 0 {
		goto bT
	}
	co = base.B2i32(y == 1)
bU:
	qY = m.G1
	if qY == 0 {
		goto bV
	}
	ex = co
	cq = J
bW:
	q2 = m.G1
	if base.B2i32(q2 == 0)|base.B2i32(g == 15) != 0 {
		goto bX
	}
	cx = ex
bY:
	rI = m.G1
	if rI == 0 {
		goto bZ
	}
	h1 = cx
b0:
	eD = h1
	cy = cq
b1:
	rJ = m.G1
	if base.B2i32(rJ == 0)|base.B2i32(g == 16) != 0 {
		goto b2
	}
	eI = eD
b3:
	sl = m.G1
	if sl == 0 {
		R = eI
		Y = y
		Z = cy
		aa = c
		ab = v
		ac = w
		ad = x
		goto b
	}
	aE = eI
	an = cy
l:
	sm = m.G1
	if base.B2i32(sm == 0)|base.B2i32(g == 17) != 0 {
		goto b4
	}
	cO = aE
b5:
	tb = m.G1
	if base.B2i32(tb == 0)|base.B2i32(g == 18) != 0 {
		goto b6
	}
	u = an
b7:
	tS = m.G1
	if tS != 0 {
		goto b8
	}
	cT = base.B2i32(u&1 == 0)
b9:
	tT = m.G1
	if tT == 0 {
		goto ca
	}
	cU = cT
cb:
	tV = m.G1
	if base.B2i32(tV == 0)|base.B2i32(g == 19) != 0 {
		goto cc
	}
	cX = cU
cd:
	us = m.G1
	if us == 0 {
		goto ce
	}
	iA = cX
cf:
	uv = m.G1
	if uv == 0 {
		goto cg
	}
	cY = iA
ch:
	uz = m.G1
	if base.B2i32(uz == 0)|base.B2i32(g == 20) != 0 {
		goto ci
	}
	c1 = cY
cj:
	u6 = m.G1
	if u6 == 0 {
		goto ck
	}
	aI = c1
g:
	u9 = m.G1
	if u9 == 0 {
		goto cl
	}
	bq = aI
	c2 = c
cm:
	va = m.G1
	if base.B2i32(va == 0)|base.B2i32(g == 21) != 0 {
		goto cn
	}
	aJ = c2
co:
	vF = m.G1
	if vF == 0 {
		goto cp
	}
cq:
	c6 = bq
	al = aJ
L:
	vG = m.G1
	if base.B2i32(vG == 0)|base.B2i32(g == 22) != 0 {
		goto cr
	}
	c7 = c6
cs:
	vJ = m.G1
	if base.B2i32(vJ == 0)|base.B2i32(g == 23) != 0 {
		goto ct
	}
	bu = c7
cu:
	wy = m.G1
	wz = m.G1
	if wz != 0 {
		goto cv
	}
	aL = base.B2i32(t == 0)
cw:
	if aL != 0 {
		goto cx
	}
	iZ = 1
cy:
	if iZ == 0 {
		dj = bu
		goto M
	}
	wA = m.G1
	if base.B2i32(wA == 0)|base.B2i32(g == 24) != 0 {
		goto cz
	}
	di = bu
cA:
	wD = m.G1
	if wD == 0 {
		goto cB
	}
	dj = di
M:
	wF = m.G1
	if base.B2i32(wF == 0)|base.B2i32(g == 25) != 0 {
		goto cC
	}
	ja = dj
cD:
	R = ja
	Y = aL
	Z = u
	aa = al
	ab = v
	ac = w
	ad = x
b:
	xu = m.G1
	if xu == 0 {
		goto cE
	}
	aN = R
	by = Y
	bz = Z
	bA = d
	bB = aa
	bC = t
	bN = ab
	bD = e
	bO = ac
	bP = ad
v:
	xv = m.G1
	if base.B2i32(xv == 0)|base.B2i32(g == 26) != 0 {
		goto cF
	}
cG:
	xx = m.G1
	if xx == 0 {
		goto cH
	}
	jb = aN
	du = by
	fd = bz
	fe = bA
	ff = bB
	fg = bC
	fR = bN
	fh = bD
	fS = bO
	fT = bP
bj:
	xy = m.G1
	if xy == 0 {
		goto cI
	}
	dv = jb
cJ:
	xA = m.G1
	if base.B2i32(xA == 0)|base.B2i32(g == 27) != 0 {
		goto cK
	}
cL:
	yc = m.G1
	if yc == 0 {
		goto cM
	}
	jm = dv
	jn = du
	fo = fd
	jo = fe
	jp = ff
	jq = fg
	jT = fR
	jr = fh
	jU = fS
	jV = fT
cN:
	yd = m.G1
	if yd == 0 {
		goto cO
	}
	fp = jm
cP:
	yf = m.G1
	if base.B2i32(yf == 0)|base.B2i32(g == 28) != 0 {
		goto cQ
	}
cR:
	yR = m.G1
	if yR == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ - 56
	j0 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(j0)))
	j1 = *(*int32)(unsafe.Add(a, uint32(K)))
	j2 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	j3 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	j4 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	j5 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	j6 = *(*int32)(unsafe.Add(a, uint32(K)+24))
	y1 = *(*float64)(unsafe.Add(a, uint32(K)+28))
	j7 = *(*int32)(unsafe.Add(a, uint32(K)+36))
	y2 = *(*float64)(unsafe.Add(a, uint32(K)+40))
	y3 = *(*float64)(unsafe.Add(a, uint32(K)+48))
	j8 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = j1
	fU = j8
	aU = j2
	aV = j3
	aW = j5
	aX = j4
	fV = j6
	D = y1
	au = j7
	A = y2
	z = y3
	goto am
a:
	yS = m.G2
	yT = *(*int32)(unsafe.Add(a, uint32(yS)))
	*(*int32)(unsafe.Add(a, uint32(yT))) = p
	yU = m.G2
	yV = m.G2
	yW = *(*int32)(unsafe.Add(a, uint32(yV)))
	*(*int32)(unsafe.Add(a, uint32(yU))) = yW + 4
	yX = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(yX)))
	*(*int32)(unsafe.Add(a, uint32(S))) = h
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = ae
	*(*float64)(unsafe.Add(a, uint32(S)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(S)+36)) = o
	*(*float64)(unsafe.Add(a, uint32(S)+40)) = r
	*(*float64)(unsafe.Add(a, uint32(S)+48)) = s
	yY = m.G2
	yZ = m.G2
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)))
	*(*int32)(unsafe.Add(a, uint32(yY))) = y0 + 56
	m.StepsLeft = b
	return 0
an:
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc - 4
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	g = kf
	goto ao
ap:
	kh = m.G0
	fW = kh - 16
	m.G0 = fW
	bQ = base.B2i32(L == 0)
	ae = fW
	goto aq
ar:
	if bQ != 0 {
		aN = L
		by = bQ
		bz = aU
		bA = aV
		bB = aW
		bC = aX
		bN = D
		bD = au
		bO = A
		bP = z
		goto v
	}
	fX = L & 3
	if fX != 0 {
		aN = L
		by = fX
		bz = aU
		bA = aV
		bB = aW
		bC = aX
		bN = D
		bD = au
		bO = A
		bP = z
		goto v
	}
	fY = *(*int32)(unsafe.Add(a, uint32(L)))
	kj = base.B2i32(fY&31 != 12)
	if fY&31 != 12 {
		aN = L
		by = kj
		bz = aU
		bA = aV
		bB = aW
		bC = aX
		bN = D
		bD = au
		bO = A
		bP = z
		goto v
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(L+16)))
	dC = fZ & -2
	dD = dC
	bR = fZ
	c = dC
	ah = dC
	goto as
at:
	aY = dD
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = base.B2i32(aY == 27746352)
	if aY == 27746352 {
		f2 = aY
		f3 = f0
		goto ay
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aY+52)))
	if dE != 0 {
		aY = dE
		goto cT
	}
	dF = dE
	dG = f0
	goto au
av:
	m.StepsLeft = b - 1
	Fn5019(m, c, 27746352)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		h = L
		i = dF
		j = dG
		k = bR
		l = c
		n = ah
		q = D
		o = au
		r = A
		s = z
		p = 0
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	dH = L + 20
	f4 = bR & 1
	if f4 != 0 {
		goto cU
	}
	kp = *(*int32)(unsafe.Add(a, uint32(dH)))
	f5 = kp
cV:
	kq = *(*int32)(unsafe.Add(a, uint32(f5+48)))
	N = dH
	dI = ah
	C = f4
	e = kq
	goto aA
cU:
	f5 = dH
	goto cV
aB:
	aZ = dI
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = base.B2i32(aZ == 27746352)
	if aZ == 27746352 {
		f8 = aZ
		f9 = f6
		goto aG
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aZ+52)))
	if dJ != 0 {
		aZ = dJ
		goto cW
	}
	dK = dJ
	dL = f6
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5019(m, c, 27746352)
	a = m.M
	b = m.StepsLeft
	f7 = 1
	kt = m.G1
	if kt == f7 {
		h = N
		i = dK
		j = C
		k = dL
		l = c
		n = ah
		q = D
		o = e
		r = A
		s = z
		p = f7
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	if C != 0 {
		goto cX
	}
	kw = *(*int32)(unsafe.Add(a, uint32(N)))
	ga = kw
cY:
	kx = *(*int32)(unsafe.Add(a, uint32(ga+52)))
	dM = ah
	d = kx
	goto aI
cX:
	ga = N
	goto cY
aJ:
	bS = dM
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bS == 27746352 {
		gb = bS
		goto aO
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bS+52)))
	if dN != 0 {
		bS = dN
		goto cZ
	}
	dO = dN
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5019(m, c, 27746352)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		h = N
		i = dO
		j = C
		k = d
		l = c
		n = ah
		q = D
		o = e
		r = A
		s = z
		p = 2
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	if C != 0 {
		goto c0
	}
	kD = *(*int32)(unsafe.Add(a, uint32(N)))
	gc = kD
c1:
	kE = *(*int32)(unsafe.Add(a, uint32(gc+56)))
	f = kE
	goto aQ
c0:
	gc = N
	goto c1
aR:
	bT = ah
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bT == 27746352 {
		gd = bT
		goto aW
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bT+52)))
	if dP != 0 {
		bT = dP
		goto c2
	}
	dQ = dP
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5019(m, c, 27746352)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		h = N
		i = f
		j = C
		k = d
		l = c
		n = dQ
		q = D
		o = e
		r = A
		s = z
		p = 3
		goto a
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	if C != 0 {
		goto c3
	}
	kK = *(*int32)(unsafe.Add(a, uint32(N)))
	ge = kK
c4:
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(ge+60))))
	dR = base.B2i32(e == 0)
	t = kL
	goto aY
c3:
	ge = N
	goto c4
aZ:
	if dR != 0 {
		goto N
	}
	if e&3 != 0 {
		goto N
	}
	kN = *(*int32)(unsafe.Add(a, uint32(e)))
	if kN&31 == 4 {
		goto O
	}
N:
	if d == 0 {
		goto P
	}
	if d&3 != 0 {
		goto P
	}
	kO = *(*int32)(unsafe.Add(a, uint32(d)))
	if kO&31 == 4 {
		goto O
	}
P:
	kP = base.B2i32(f == 0)
	if f == 0 {
		cg = kP
		J = C
		v = D
		w = A
		x = z
		goto u
	}
	gf = f & 3
	if gf != 0 {
		cg = gf
		J = C
		v = D
		w = A
		x = z
		goto u
	}
	gg = *(*int32)(unsafe.Add(a, uint32(f)))
	kQ = base.B2i32(gg&31 != 4)
	if gg&31 != 4 {
		cg = kQ
		J = C
		v = D
		w = A
		x = z
		goto u
	}
O:
	bU = base.B2i32(d != 2)
	goto a0
a1:
	if bU != 0 {
		d3 = bU
		d4 = C
		goto bo
	}
	bV = base.B2i32(f&1 == 0)
	goto a2
a3:
	if bV != 0 {
		gn = bV
		goto a8
	}
	kT = *(*int32)(unsafe.Add(a, _consts[30]))
	bW = kT
	goto a4
a5:
	gh = 0
	kV = m.G1
	if kV == 2 {
		goto c5
	}
	a0 = bW
	dT = 60
	gi = gh
c6:
	k3 = m.G1
	if k3 == 2 {
		goto c7
	}
	gj = gh
c8:
	la = m.G1
	if la == 0 {
		goto c9
	}
	a1 = gi
da:
	lb = m.G1
	gk = 0
	if base.B2i32(lb == gk)|base.B2i32(gj == gk) != 0 {
		goto db
	}
	bX = a0
dc:
	le = m.G1
	if le == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	lq = m.G1
	if lq == 1 {
		h = bW
		i = f
		j = C
		k = d
		l = c
		n = t
		q = D
		o = e
		r = A
		s = z
		p = 4
		goto a
	}
	bZ = dV
	goto a6
c5:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 12
	kZ = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k0 = *(*int32)(unsafe.Add(a, uint32(dS)))
	k1 = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	k2 = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	a0 = k0
	dT = k1
	gi = k2
	goto c6
de:
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(li))) = gl
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 4
	lm = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = a0
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = dT
	*(*int32)(unsafe.Add(a, uint32(dU)+8)) = a1
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp + 12
	dV = 0
	goto w
c7:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 4
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	gj = k9
	goto c8
c9:
	if a0 != 0 {
		a1 = 0
		goto da
	}
	dV = 1
	goto w
db:
	gl = 0
	m.StepsLeft = b - 1
	lc = Fn10763(m, a0, dT, gl)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		goto de
	}
	bX = lc
	goto dc
dd:
	if bX == 0 {
		bY = a1
		goto x
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bX+8)))
	if gm == 0 {
		bY = a1
		goto x
	}
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(gm))))
	if lf&15 == 7 {
		bY = a1
		goto x
	}
	lg = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = int32(uint32(lg)>>20) & 1
x:
	dV = bY
	goto w
a7:
	ls = base.B2i32(bZ == 0)
	if bZ == 0 {
		av = ls
		goto f
	}
	b8 = C
	a4 = int32(uint32(f) >> 31)
	goto K
a9:
	lu = base.B2i32(f == 0)
	if f == 0 {
		av = lu
		goto f
	}
	gp = f & 2
	if gp != 0 {
		av = gp
		goto f
	}
	gq = *(*int32)(unsafe.Add(a, uint32(f)))
	lv = base.B2i32(gq&31 != 10)
	if gq&31 != 10 {
		av = lv
		goto f
	}
	lw = *(*int32)(unsafe.Add(a, _consts[30]))
	b0 = lw
	goto ba
bb:
	gr = 0
	ly = m.G1
	if ly == 2 {
		goto df
	}
	a2 = b0
	dX = 60
	gs = gr
dg:
	lG = m.G1
	if lG == 2 {
		goto dh
	}
	gt = gr
di:
	lN = m.G1
	if lN == 0 {
		goto dj
	}
	a3 = gs
dk:
	lO = m.G1
	gu = 0
	if base.B2i32(lO == gu)|base.B2i32(gt == gu) != 0 {
		goto dl
	}
	b1 = a2
dm:
	lR = m.G1
	if lR == 0 {
		goto dn
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	l4 = m.G1
	if l4 == 1 {
		h = b0
		i = f
		j = C
		k = d
		l = c
		n = t
		q = D
		o = e
		r = A
		s = z
		p = 5
		goto a
	}
	b3 = dZ
	goto bc
df:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 12
	lC = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(lC)))
	lD = *(*int32)(unsafe.Add(a, uint32(dW)))
	lE = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	lF = *(*int32)(unsafe.Add(a, uint32(dW)+8))
	a2 = lD
	dX = lE
	gs = lF
	goto dg
do:
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = gv
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY + 4
	lZ = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = a2
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = dX
	*(*int32)(unsafe.Add(a, uint32(dY)+8)) = a3
	l1 = m.G2
	l2 = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l3 + 12
	dZ = 0
	goto y
dh:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 4
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	gt = lM
	goto di
dj:
	if a2 != 0 {
		a3 = 0
		goto dk
	}
	dZ = 1
	goto y
dl:
	gv = 0
	m.StepsLeft = b - 1
	lP = Fn10763(m, a2, dX, gv)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		goto do
	}
	b1 = lP
	goto dm
dn:
	if b1 == 0 {
		b2 = a3
		goto z
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b1+8)))
	if gw == 0 {
		b2 = a3
		goto z
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	if lS&15 == 7 {
		b2 = a3
		goto z
	}
	lT = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = int32(uint32(lT)>>20) & 1
z:
	dZ = b2
	goto y
bd:
	l6 = base.B2i32(b3 == 0)
	if b3 == 0 {
		av = l6
		goto f
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	b8 = C
	a4 = base.B2i32(l7&32 == 0)
	goto K
be:
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 1
	b4 = ae + 8
	goto bf
bg:
	ma = m.G1
	if ma == 2 {
		goto dp
	}
	b6 = f
	d0 = 60
	d1 = 1
	d2 = b4
dq:
	mj = m.G1
	mk = m.G1
	if mk == 2 {
		goto dr
	}
	gx = 0
ds:
	if base.B2i32(mj == 0)|base.B2i32(gx == 0) != 0 {
		goto dt
	}
	gz = b6
du:
	mt = m.G1
	if mt == 0 {
		goto dv
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	mD = m.G1
	if mD == 1 {
		h = b4
		i = f
		j = C
		k = d
		l = c
		n = t
		q = D
		o = e
		r = A
		s = z
		p = 6
		goto a
	}
	aw = gA
	goto bh
dp:
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md - 16
	me = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(me)))
	mf = *(*int32)(unsafe.Add(a, uint32(b5)))
	mg = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	mh = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	mi = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	b6 = mf
	d0 = mg
	d1 = mh
	d2 = mi
	goto dq
dw:
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = gy
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + 4
	mz = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b6
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = d0
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = d1
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = d2
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC + 16
	gA = 0
	goto Q
dr:
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn - 4
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	gx = mq
	goto ds
dt:
	gy = 0
	m.StepsLeft = b - 1
	mr = Fn10787(m, b6, d0, d1, d2, 10, gy)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		goto dw
	}
	gz = mr
	goto du
dv:
	gA = gz
	goto Q
bi:
	gC = C
	gD = aw
	goto bk
bl:
	jC = math.Float64frombits(uint64(0xfff0000000000000))
	goto bm
bp:
	gE = 0
	mH = m.G1
	if mH == 2 {
		goto dx
	}
	F = d
	gF = gE
	ar = float64(0)
dy:
	mO = m.G1
	if mO == 2 {
		goto dz
	}
	ax = gE
dA:
	mV = m.G1
	if mV != 0 {
		goto dB
	}
	d6 = base.B2i32(F == 0)
dC:
	mW = m.G1
	if mW == 0 {
		goto dD
	}
	d7 = d6
dE:
	mY = m.G1
	gI = 0
	if base.B2i32(mY == gI)|base.B2i32(ax == gI) != 0 {
		goto dF
	}
dG:
	m0 = m.G1
	if m0 == 0 {
		goto dH
	}
	gJ = d7
dI:
	m1 = m.G1
	if m1 == 0 {
		goto dJ
	}
	ay = gJ
dK:
	m3 = m.G1
	if m3 == 0 {
		goto dL
	}
dM:
	m4 = m.G1
	if base.B2i32(m4 == 0)|base.B2i32(ax == 1) != 0 {
		goto dN
	}
	fx = ar
dO:
	m6 = m.G1
	if m6 == 0 {
		goto dP
	}
	fy = fx
dQ:
	m7 = m.G1
	if base.B2i32(m7 == 0)|base.B2i32(ax == 2) != 0 {
		goto dR
	}
	fz = fy
dS:
	m9 = m.G1
	if m9 == 0 {
		goto dT
	}
	fA = fz
dU:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(ax == 3) != 0 {
		goto dV
	}
dW:
	nc = m.G1
	if nc == 0 {
		goto dX
	}
	jD = fA
dY:
	nd = m.G1
	if base.B2i32(nd == 0)|base.B2i32(ax == 4) != 0 {
		goto dZ
	}
	gM = F
d0:
	ng = m.G1
	if ng == 0 {
		goto d1
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	nq = m.G1
	if nq == 1 {
		h = d3
		i = f
		j = d4
		k = d
		l = c
		n = t
		q = D
		o = e
		r = A
		s = z
		p = 7
		goto a
	}
	jE = aQ
	goto bq
dx:
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK - 16
	mL = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(mL)))
	mM = *(*int32)(unsafe.Add(a, uint32(d5)))
	y4 = *(*float64)(unsafe.Add(a, uint32(d5)+8))
	mN = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	F = mM
	gF = mN
	ar = y4
	goto dy
h:
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = a6
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 4
	nm = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = F
	*(*int32)(unsafe.Add(a, uint32(d8)+4)) = a5
	*(*float64)(unsafe.Add(a, uint32(d8)+8)) = bI
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np + 16
	aQ = float64(0)
	goto c
dz:
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR - 4
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	ax = mU
	goto dA
dB:
	d6 = gF
	goto dC
dD:
	if d6 == 0 {
		goto d2
	}
d3:
	gG = 0
	gH = base.B2i32(F&1 == gG)
	if gH == gG {
		goto d4
	}
	d7 = gH
	goto dE
d2:
	mX = base.B2i32(F&3 == 0)
	if F&3 == 0 {
		gJ = mX
		goto dI
	}
	goto d3
d4:
	aQ = base.F64_convert_i32_s(F >> 1)
	goto c
dF:
	m.StepsLeft = b - 1
	Fn5041(m, F, 25187664)
	a = m.M
	b = m.StepsLeft
	mZ = m.G1
	if mZ == 1 {
		a5 = d7
		bI = ar
		a6 = 0
		goto h
	}
	goto dG
dH:
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	m2 = *(*int32)(unsafe.Add(a, uint32(F)))
	ay = m2&31 - 4
	goto dK
dL:
	switch ay {
	case 0:
		goto d5
	case 1:
		fA = ar
		goto dU
	default:
		jD = ar
		goto dY
	case 6:
	case 11:
		fy = ar
		goto dQ
	}
	goto dM
d5:
	y5 = *(*float64)(unsafe.Add(a, uint32(F+12)))
	aQ = y5
	goto c
dN:
	m.StepsLeft = b - 1
	y6 = Fn4176(m, F)
	a = m.M
	b = m.StepsLeft
	gK = 1
	m5 = m.G1
	if m5 == gK {
		a5 = ay
		bI = ar
		a6 = gK
		goto h
	}
	fx = y6
	goto dO
dP:
	aQ = fx
	goto c
dR:
	m.StepsLeft = b - 1
	y7 = Fn7584(m, F)
	a = m.M
	b = m.StepsLeft
	m8 = m.G1
	if m8 == 1 {
		a5 = ay
		bI = fy
		a6 = 2
		goto h
	}
	fz = y7
	goto dS
dT:
	aQ = fz
	goto c
dV:
	m.StepsLeft = b - 1
	Fn5041(m, F, 25187664)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == 1 {
		a5 = ay
		bI = fA
		a6 = 3
		goto h
	}
	goto dW
dX:
	base.Wasm_trap_unreachable()
	for {
	}
dZ:
	gL = 4
	m.StepsLeft = b - 1
	ne = Fn7561(m, F, gL, 25187664, 3505)
	a = m.M
	b = m.StepsLeft
	nf = m.G1
	if nf == 1 {
		a5 = ay
		bI = jD
		a6 = gL
		goto h
	}
	gM = ne
	goto d0
d1:
	y8 = *(*float64)(unsafe.Add(a, uint32(gM+12)))
	aQ = y8
	goto c
br:
	gN = 0
	ns = m.G1
	if ns == 2 {
		goto d6
	}
	G = e
	gO = gN
	as = float64(0)
d7:
	nz = m.G1
	if nz == 2 {
		goto d8
	}
	az = gN
d9:
	nG = m.G1
	if nG != 0 {
		goto ea
	}
	ea = base.B2i32(G == 0)
eb:
	nH = m.G1
	if nH == 0 {
		goto ec
	}
	eb = ea
ed:
	nJ = m.G1
	gR = 0
	if base.B2i32(nJ == gR)|base.B2i32(az == gR) != 0 {
		goto ee
	}
ef:
	nL = m.G1
	if nL == 0 {
		goto eg
	}
	gS = eb
eh:
	nM = m.G1
	if nM == 0 {
		goto ei
	}
	aA = gS
ej:
	nO = m.G1
	if nO == 0 {
		goto ek
	}
el:
	nP = m.G1
	if base.B2i32(nP == 0)|base.B2i32(az == 1) != 0 {
		goto em
	}
	fB = as
en:
	nR = m.G1
	if nR == 0 {
		goto eo
	}
	fC = fB
ep:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(az == 2) != 0 {
		goto eq
	}
	fD = fC
er:
	nU = m.G1
	if nU == 0 {
		goto es
	}
	fE = fD
et:
	nV = m.G1
	if base.B2i32(nV == 0)|base.B2i32(az == 3) != 0 {
		goto eu
	}
ev:
	nX = m.G1
	if nX == 0 {
		goto ew
	}
	jF = fE
ex:
	nY = m.G1
	if base.B2i32(nY == 0)|base.B2i32(az == 4) != 0 {
		goto ey
	}
	gV = G
ez:
	n1 = m.G1
	if n1 == 0 {
		goto eA
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ob = m.G1
	if ob == 1 {
		h = b9
		i = f
		j = af
		k = d
		l = c
		n = t
		q = E
		o = e
		r = A
		s = z
		p = 8
		goto a
	}
	B = aR
	goto bs
d6:
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv - 16
	nw = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(nw)))
	nx = *(*int32)(unsafe.Add(a, uint32(d9)))
	y9 = *(*float64)(unsafe.Add(a, uint32(d9)+8))
	ny = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	G = nx
	gO = ny
	as = y9
	goto d7
i:
	n2 = m.G2
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = a8
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 + 4
	n7 = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = G
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = a7
	*(*float64)(unsafe.Add(a, uint32(ec)+8)) = bJ
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa + 16
	aR = float64(0)
	goto d
d8:
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC - 4
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	az = nF
	goto d9
ea:
	ea = gO
	goto eb
ec:
	if ea == 0 {
		goto eB
	}
eC:
	gP = 0
	gQ = base.B2i32(G&1 == gP)
	if gQ == gP {
		goto eD
	}
	eb = gQ
	goto ed
eB:
	nI = base.B2i32(G&3 == 0)
	if G&3 == 0 {
		gS = nI
		goto eh
	}
	goto eC
eD:
	aR = base.F64_convert_i32_s(G >> 1)
	goto d
ee:
	m.StepsLeft = b - 1
	Fn5041(m, G, 25187664)
	a = m.M
	b = m.StepsLeft
	nK = m.G1
	if nK == 1 {
		a7 = eb
		bJ = as
		a8 = 0
		goto i
	}
	goto ef
eg:
	base.Wasm_trap_unreachable()
	for {
	}
ei:
	nN = *(*int32)(unsafe.Add(a, uint32(G)))
	aA = nN&31 - 4
	goto ej
ek:
	switch aA {
	case 0:
		goto eE
	case 1:
		fE = as
		goto et
	default:
		jF = as
		goto ex
	case 6:
	case 11:
		fC = as
		goto ep
	}
	goto el
eE:
	za = *(*float64)(unsafe.Add(a, uint32(G+12)))
	aR = za
	goto d
em:
	m.StepsLeft = b - 1
	zb = Fn4176(m, G)
	a = m.M
	b = m.StepsLeft
	gT = 1
	nQ = m.G1
	if nQ == gT {
		a7 = aA
		bJ = as
		a8 = gT
		goto i
	}
	fB = zb
	goto en
eo:
	aR = fB
	goto d
eq:
	m.StepsLeft = b - 1
	zc = Fn7584(m, G)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == 1 {
		a7 = aA
		bJ = fC
		a8 = 2
		goto i
	}
	fD = zc
	goto er
es:
	aR = fD
	goto d
eu:
	m.StepsLeft = b - 1
	Fn5041(m, G, 25187664)
	a = m.M
	b = m.StepsLeft
	nW = m.G1
	if nW == 1 {
		a7 = aA
		bJ = fE
		a8 = 3
		goto i
	}
	goto ev
ew:
	base.Wasm_trap_unreachable()
	for {
	}
ey:
	gU = 4
	m.StepsLeft = b - 1
	nZ = Fn7561(m, G, gU, 25187664, 3505)
	a = m.M
	b = m.StepsLeft
	n0 = m.G1
	if n0 == 1 {
		a7 = aA
		bJ = jF
		a8 = gU
		goto i
	}
	gV = nZ
	goto ez
eA:
	zd = *(*float64)(unsafe.Add(a, uint32(gV+12)))
	aR = zd
	goto d
bt:
	gW = 0
	od = m.G1
	if od == 2 {
		goto eF
	}
	H = f
	gX = gW
	at = float64(0)
eG:
	ok = m.G1
	if ok == 2 {
		goto eH
	}
	aB = gW
eI:
	or = m.G1
	if or != 0 {
		goto eJ
	}
	ee = base.B2i32(H == 0)
eK:
	os = m.G1
	if os == 0 {
		goto eL
	}
	ef = ee
eM:
	ou = m.G1
	g0 = 0
	if base.B2i32(ou == g0)|base.B2i32(aB == g0) != 0 {
		goto eN
	}
eO:
	ow = m.G1
	if ow == 0 {
		goto eP
	}
	g1 = ef
eQ:
	ox = m.G1
	if ox == 0 {
		goto eR
	}
	aC = g1
eS:
	oz = m.G1
	if oz == 0 {
		goto eT
	}
eU:
	oA = m.G1
	if base.B2i32(oA == 0)|base.B2i32(aB == 1) != 0 {
		goto eV
	}
	fF = at
eW:
	oC = m.G1
	if oC == 0 {
		goto eX
	}
	fG = fF
eY:
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(aB == 2) != 0 {
		goto eZ
	}
	fH = fG
e0:
	oF = m.G1
	if oF == 0 {
		goto e1
	}
	fI = fH
e2:
	oG = m.G1
	if base.B2i32(oG == 0)|base.B2i32(aB == 3) != 0 {
		goto e3
	}
e4:
	oI = m.G1
	if oI == 0 {
		goto e5
	}
	jG = fI
e6:
	oJ = m.G1
	if base.B2i32(oJ == 0)|base.B2i32(aB == 4) != 0 {
		goto e7
	}
	g4 = H
e8:
	oM = m.G1
	if oM == 0 {
		goto e9
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	oW = m.G1
	if oW == 1 {
		h = b9
		i = f
		j = af
		k = d
		l = c
		n = t
		q = E
		o = e
		r = B
		s = z
		p = 9
		goto a
	}
	I = aS
	goto bu
eF:
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og - 16
	oh = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(oh)))
	oi = *(*int32)(unsafe.Add(a, uint32(ed)))
	ze = *(*float64)(unsafe.Add(a, uint32(ed)+8))
	oj = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	H = oi
	gX = oj
	at = ze
	goto eG
j:
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = ba
	oP = m.G2
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = oR + 4
	oS = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = H
	*(*int32)(unsafe.Add(a, uint32(eg)+4)) = a9
	*(*float64)(unsafe.Add(a, uint32(eg)+8)) = bK
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV + 16
	aS = float64(0)
	goto e
eH:
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on - 4
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	aB = oq
	goto eI
eJ:
	ee = gX
	goto eK
eL:
	if ee == 0 {
		goto fa
	}
fb:
	gY = 0
	gZ = base.B2i32(H&1 == gY)
	if gZ == gY {
		goto fc
	}
	ef = gZ
	goto eM
fa:
	ot = base.B2i32(H&3 == 0)
	if H&3 == 0 {
		g1 = ot
		goto eQ
	}
	goto fb
fc:
	aS = base.F64_convert_i32_s(H >> 1)
	goto e
eN:
	m.StepsLeft = b - 1
	Fn5041(m, H, 25187664)
	a = m.M
	b = m.StepsLeft
	ov = m.G1
	if ov == 1 {
		a9 = ef
		bK = at
		ba = 0
		goto j
	}
	goto eO
eP:
	base.Wasm_trap_unreachable()
	for {
	}
eR:
	oy = *(*int32)(unsafe.Add(a, uint32(H)))
	aC = oy&31 - 4
	goto eS
eT:
	switch aC {
	case 0:
		goto fd
	case 1:
		fI = at
		goto e2
	default:
		jG = at
		goto e6
	case 6:
	case 11:
		fG = at
		goto eY
	}
	goto eU
fd:
	zf = *(*float64)(unsafe.Add(a, uint32(H+12)))
	aS = zf
	goto e
eV:
	m.StepsLeft = b - 1
	zg = Fn4176(m, H)
	a = m.M
	b = m.StepsLeft
	g2 = 1
	oB = m.G1
	if oB == g2 {
		a9 = aC
		bK = at
		ba = g2
		goto j
	}
	fF = zg
	goto eW
eX:
	aS = fF
	goto e
eZ:
	m.StepsLeft = b - 1
	zh = Fn7584(m, H)
	a = m.M
	b = m.StepsLeft
	oE = m.G1
	if oE == 1 {
		a9 = aC
		bK = fG
		ba = 2
		goto j
	}
	fH = zh
	goto e0
e1:
	aS = fH
	goto e
e3:
	m.StepsLeft = b - 1
	Fn5041(m, H, 25187664)
	a = m.M
	b = m.StepsLeft
	oH = m.G1
	if oH == 1 {
		a9 = aC
		bK = fI
		ba = 3
		goto j
	}
	goto e4
e5:
	base.Wasm_trap_unreachable()
	for {
	}
e7:
	g3 = 4
	m.StepsLeft = b - 1
	oK = Fn7561(m, H, g3, 25187664, 3505)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == 1 {
		a9 = aC
		bK = jG
		ba = g3
		goto j
	}
	g4 = oK
	goto e8
e9:
	zi = *(*float64)(unsafe.Add(a, uint32(g4+12)))
	aS = zi
	goto e
bv:
	if base.F64_eq(I, float64(0)) != 0 {
		dB = math.Float64frombits(uint64(0x7ff0000000000000))
		goto A
	}
	jH = base.F64_abs(I)
	if base.F64_eq(jH, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto fe
	}
	jI = float64(0.5)
	jJ = base.F64_sub(E, B)
	jK = base.F64_mul(base.F64_div(base.F64_add(base.F64_add(base.F64_abs(B), base.F64_abs(E)), base.F64_abs(jJ)), jH), float64(2.220446049250313e-16))
	if base.F64_gt(jK, jI) != 0 {
		goto ff
	}
	fJ = jK
fg:
	bL = base.F64_div(jJ, I)
	if t != 0 {
		goto fh
	}
	jP = float64(0)
	if base.F64_lt(bL, jP) != 0 {
		dB = jP
		goto A
	}
	dA = base.F64_floor(base.F64_add(bL, fJ))
	fL = base.F64_add(dA, float64(1))
	jQ = base.F64_add(base.F64_mul(fL, I), B)
	if base.F64_lt(B, E) != 0 {
		goto fi
	}
	if base.F64_le(E, jQ) != 0 {
		goto fj
	}
	jR = dA
fk:
	if base.F64_gt(B, E) != 0 {
		goto fl
	}
	jS = dA
fm:
	aT = jS
k:
	dB = base.F64_add(aT, float64(1))
A:
	fM = dB
fn:
	bb = base.F64_ne(base.F64_abs(fM), math.Float64frombits(uint64(0x7ff0000000000000)))
	T = fM
	goto bw
fe:
	if base.F64_gt(I, float64(0)) != 0 {
		goto fo
	}
	g5 = base.F64_ge(B, E)
fp:
	fM = base.F64_convert_i32_u(g5)
	goto fn
fo:
	g5 = base.F64_le(B, E)
	goto fp
ff:
	fJ = jI
	goto fg
fh:
	jL = float64(0)
	if base.F64_le(bL, jL) != 0 {
		dB = jL
		goto A
	}
	if base.F64_lt(bL, float64(1)) != 0 {
		goto fq
	}
	bM = base.F64_floor(base.F64_sub(bL, fJ))
fr:
	fK = base.F64_add(bM, float64(1))
	jM = base.F64_add(base.F64_mul(fK, I), B)
	if base.F64_lt(B, E) != 0 {
		goto fs
	}
	if base.F64_lt(E, jM) != 0 {
		goto ft
	}
	jN = bM
fu:
	if base.F64_gt(B, E) != 0 {
		goto fv
	}
	jO = bM
fw:
	aT = jO
	goto k
fq:
	bM = float64(0)
	goto fr
fs:
	if base.F64_gt(E, jM) == 0 {
		aT = bM
		goto k
	}
	aT = fK
	goto k
ft:
	jN = fK
	goto fu
fv:
	jO = jN
	goto fw
fi:
	if base.F64_ge(E, jQ) == 0 {
		aT = dA
		goto k
	}
	aT = fL
	goto k
fj:
	jR = fL
	goto fk
fl:
	jS = jR
	goto fm
bx:
	g6 = oY
	goto by
bz:
	oZ = m.G1
	if base.B2i32(oZ == 0)|base.B2i32(g == 10) != 0 {
		goto fx
	}
	el = bb
fy:
	pB = m.G1
	if pB == 0 {
		R = el
		Y = f
		Z = af
		aa = c
		ab = T
		ac = B
		ad = I
		goto b
	}
	hh = el
	goto bA
fx:
	ca = 0
	o0 = m.G1
	if o0 == 2 {
		goto fz
	}
	fN = T
	g7 = ca
	g8 = ca
	g9 = ca
fA:
	o8 = m.G1
	if o8 == 2 {
		goto fB
	}
	eh = ca
fC:
	pf = m.G1
	if pf == 0 {
		goto fD
	}
	cc = g7
	cd = g8
	ej = g9
fE:
	pi = m.G1
	hb = 0
	if base.B2i32(pi == hb)|base.B2i32(eh == hb) != 0 {
		goto fF
	}
	ai = cc
fG:
	pl = m.G1
	if pl == 0 {
		goto fH
	}
	ek = cd
fI:
	pm = m.G1
	if pm == 0 {
		goto fJ
	}
fK:
	po = m.G1
	if base.B2i32(po == 0)|base.B2i32(eh == 1) != 0 {
		goto fL
	}
m:
	pq = m.G1
	if pq == 0 {
		goto fM
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	pA = m.G1
	if pA == 1 {
		h = bb
		i = f
		j = af
		k = d
		l = c
		n = t
		q = T
		o = e
		r = B
		s = I
		p = 10
		goto a
	}
	el = hg
	goto fy
fz:
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 - 20
	o4 = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(o4)))
	zj = *(*float64)(unsafe.Add(a, uint32(cb)))
	o5 = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	o6 = *(*int32)(unsafe.Add(a, uint32(cb)+16))
	o7 = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	fN = zj
	g7 = o7
	g8 = o5
	g9 = o6
	goto fA
S:
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = hf
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv + 4
	pw = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*float64)(unsafe.Add(a, uint32(ce))) = fN
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = hd
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = he
	*(*int32)(unsafe.Add(a, uint32(ce)+16)) = ej
	px = m.G2
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(px))) = pz + 20
	hg = 0
	goto R
fB:
	o9 = m.G2
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = pb - 4
	pc = m.G2
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	eh = pe
	goto fC
fD:
	pg = m.G0
	ei = pg - 16
	m.G0 = ei
	m.StepsLeft = b - 1
	ha = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ei)+12)) = ha
	ph = *(*int32)(unsafe.Add(a, _consts[31]))
	cc = ha
	cd = ph
	ej = ei
	goto fE
fF:
	m.StepsLeft = b - 1
	pj = Fn5541(m, cc, cd, 4, 20)
	a = m.M
	b = m.StepsLeft
	pk = m.G1
	if pk == 1 {
		hd = cc
		he = cd
		hf = 0
		goto S
	}
	ai = pj
	goto fG
fH:
	*(*float64)(unsafe.Add(a, uint32(ai+12))) = fN
	ek = base.B2i32(ai == 0)
	goto fI
fJ:
	if ek != 0 {
		goto m
	}
	if ai&3 != 0 {
		goto m
	}
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	if pn&8 != 0 {
		goto m
	}
	goto fK
fL:
	m.StepsLeft = b - 1
	Fn10498(m, ai)
	a = m.M
	b = m.StepsLeft
	hc = 1
	pp = m.G1
	if pp == hc {
		hd = ai
		he = ek
		hf = hc
		goto S
	}
	goto m
fM:
	m.G0 = ej + 16
	hg = ai
	goto R
bB:
	hi = 0
	hj = base.B2i32(base.F64_lt(T, float64(1.073741824e+09)) == hi)
	if hj != hi {
		em = hj
		goto bC
	}
	hk = 1
	R = base.I32_trunc_sat_f64_s(T)<<(uint(hk)%32) | hk
	Y = f
	Z = af
	aa = c
	ab = T
	ac = B
	ad = I
	goto b
bD:
	hl = 0
	pE = m.G1
	if pE == 2 {
		goto fN
	}
	fO = T
	en = hl
fO:
	pK = m.G1
	if pK == 2 {
		goto fP
	}
	eo = hl
fQ:
	pR = m.G1
	hn = 0
	if base.B2i32(pR == hn)|base.B2i32(eo == hn) != 0 {
		goto fR
	}
	cf = en
fS:
	pU = m.G1
	if base.B2i32(pU == 0)|base.B2i32(eo == 1) != 0 {
		goto fT
	}
	hp = cf
fU:
	pX = m.G1
	if pX == 0 {
		goto fV
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	p7 = m.G1
	if p7 == 1 {
		h = em
		i = f
		j = af
		k = d
		l = c
		n = t
		q = T
		o = e
		r = B
		s = I
		p = 11
		goto a
	}
	ep = ht
	goto bE
fN:
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH - 12
	pI = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(pI)))
	zk = *(*float64)(unsafe.Add(a, uint32(hm)))
	pJ = *(*int32)(unsafe.Add(a, uint32(hm)+8))
	fO = zk
	en = pJ
	goto fO
U:
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = hr
	p0 = m.G2
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p0))) = p2 + 4
	p3 = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*float64)(unsafe.Add(a, uint32(hs))) = fO
	*(*int32)(unsafe.Add(a, uint32(hs)+8)) = hq
	p4 = m.G2
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p6 + 12
	ht = 0
	goto T
fP:
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN - 4
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	eo = pQ
	goto fQ
fR:
	m.StepsLeft = b - 1
	pS = Fn4175(m, fO)
	a = m.M
	b = m.StepsLeft
	pT = m.G1
	if pT == 1 {
		hq = en
		hr = 0
		goto U
	}
	cf = pS
	goto fS
fT:
	m.StepsLeft = b - 1
	pV = Fn4136(m, cf)
	a = m.M
	b = m.StepsLeft
	ho = 1
	pW = m.G1
	if pW == ho {
		hq = cf
		hr = ho
		goto U
	}
	hp = pV
	goto fU
fV:
	ht = hp
	goto T
bF:
	bc = cg
	goto bG
bH:
	hu = p9
	goto bI
bJ:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(g == 12) != 0 {
		goto fW
	}
	eu = bc
fX:
	qN = m.G1
	if qN == 0 {
		R = eu
		Y = f
		Z = J
		aa = c
		ab = v
		ac = w
		ad = x
		goto b
	}
	hF = eu
	goto bK
fW:
	ch = 0
	qc = m.G1
	if qc == 2 {
		goto fY
	}
	fP = math.Float64frombits(uint64(0x7ff0000000000000))
	hv = ch
	hw = ch
	hx = ch
fZ:
	qk = m.G1
	if qk == 2 {
		goto f0
	}
	eq = ch
f1:
	qr = m.G1
	if qr == 0 {
		goto f2
	}
	cj = hv
	ck = hw
	es = hx
f3:
	qu = m.G1
	hz = 0
	if base.B2i32(qu == hz)|base.B2i32(eq == hz) != 0 {
		goto f4
	}
	aj = cj
f5:
	qx = m.G1
	if qx == 0 {
		goto f6
	}
	et = ck
f7:
	qy = m.G1
	if qy == 0 {
		goto f8
	}
f9:
	qA = m.G1
	if base.B2i32(qA == 0)|base.B2i32(eq == 1) != 0 {
		goto ga
	}
n:
	qC = m.G1
	if qC == 0 {
		goto gb
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	qM = m.G1
	if qM == 1 {
		h = bc
		i = f
		j = J
		k = d
		l = c
		n = t
		q = v
		o = e
		r = w
		s = x
		p = 12
		goto a
	}
	eu = hE
	goto fX
fY:
	qd = m.G2
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = qf - 20
	qg = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(qg)))
	zl = *(*float64)(unsafe.Add(a, uint32(ci)))
	qh = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	qi = *(*int32)(unsafe.Add(a, uint32(ci)+16))
	qj = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	fP = zl
	hv = qj
	hw = qh
	hx = qi
	goto fZ
W:
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qE))) = hD
	qF = m.G2
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(qF))) = qH + 4
	qI = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*float64)(unsafe.Add(a, uint32(cl))) = fP
	*(*int32)(unsafe.Add(a, uint32(cl)+8)) = hB
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = hC
	*(*int32)(unsafe.Add(a, uint32(cl)+16)) = es
	qJ = m.G2
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = qL + 20
	hE = 0
	goto V
f0:
	ql = m.G2
	qm = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = qn - 4
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	eq = qq
	goto f1
f2:
	qs = m.G0
	er = qs - 16
	m.G0 = er
	m.StepsLeft = b - 1
	hy = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(er)+12)) = hy
	qt = *(*int32)(unsafe.Add(a, _consts[31]))
	cj = hy
	ck = qt
	es = er
	goto f3
f4:
	m.StepsLeft = b - 1
	qv = Fn5541(m, cj, ck, 4, 20)
	a = m.M
	b = m.StepsLeft
	qw = m.G1
	if qw == 1 {
		hB = cj
		hC = ck
		hD = 0
		goto W
	}
	aj = qv
	goto f5
f6:
	*(*float64)(unsafe.Add(a, uint32(aj+12))) = fP
	et = base.B2i32(aj == 0)
	goto f7
f8:
	if et != 0 {
		goto n
	}
	if aj&3 != 0 {
		goto n
	}
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	if qz&8 != 0 {
		goto n
	}
	goto f9
ga:
	m.StepsLeft = b - 1
	Fn10498(m, aj)
	a = m.M
	b = m.StepsLeft
	hA = 1
	qB = m.G1
	if qB == hA {
		hB = aj
		hC = et
		hD = hA
		goto W
	}
	goto n
gb:
	m.G0 = es + 16
	hE = aj
	goto V
bL:
	qP = *(*int32)(unsafe.Add(a, _consts[32]))
	cm = qP
	goto bM
bN:
	m.StepsLeft = b - 1
	qR = Fn7537(m, f, cm)
	a = m.M
	b = m.StepsLeft
	qS = m.G1
	if qS == 1 {
		h = cm
		i = f
		j = J
		k = d
		l = c
		n = t
		q = v
		o = e
		r = w
		s = x
		p = 13
		goto a
	}
	cn = qR
	goto bO
bP:
	hG = qT
	goto bQ
bR:
	qU = m.G1
	if base.B2i32(qU == 0)|base.B2i32(g == 14) != 0 {
		goto gc
	}
	hH = f
gd:
	y = hH
	goto bS
gc:
	m.StepsLeft = b - 1
	qV = Fn7566(m, f)
	a = m.M
	b = m.StepsLeft
	qW = m.G1
	if qW == 1 {
		h = cn
		i = f
		j = J
		k = d
		l = c
		n = t
		q = v
		o = e
		r = w
		s = x
		p = 14
		goto a
	}
	hH = qV
	goto gd
bT:
	co = cn
	goto bU
bV:
	if co != 0 {
		eD = co
		cy = J
		goto b1
	}
	qZ = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	hI = qZ & 32
	if hI != 0 {
		ev = hI
		ew = J
		goto X
	}
	q0 = base.B2i32(y == 0)
	if y == 0 {
		aE = q0
		an = J
		goto l
	}
	hJ = y & 3
	if hJ != 0 {
		aE = hJ
		an = J
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(y+4)))
	hK = *(*int32)(unsafe.Add(a, _consts[4]))
	q1 = base.B2i32(bd == hK)
	if bd == hK {
		ev = bd
		ew = q1
		goto X
	}
	cp = *(*int32)(unsafe.Add(a, _consts[34]))
	hL = base.B2i32(cp == bd)
	if cp == bd {
		aE = hL
		an = cp
		goto l
	}
	ev = hL
	ew = cp
X:
	ex = ev
	cq = ew
	goto bW
bX:
	cr = 0
	q3 = m.G1
	if q3 == 2 {
		goto ge
	}
	aD = y
	cs = 1
	hM = cr
	hN = cr
	hO = cr
gf:
	rd = m.G1
	if rd == 2 {
		goto gg
	}
	ey = cr
gh:
	rk = m.G1
	if rk == 0 {
		goto gi
	}
	bf = hM
	ct = hN
	cu = hO
gj:
	rm = m.G1
	hQ = 0
	if base.B2i32(rm == hQ)|base.B2i32(ey == hQ) != 0 {
		goto gk
	}
	bg = ct
gl:
	rp = m.G1
	if rp != 0 {
		goto gm
	}
	ez = base.B2i32(bg == 0)
gn:
	rq = m.G1
	if rq == 0 {
		goto gp
	}
	hS = bg
gq:
	rt = m.G1
	if base.B2i32(rt == 0)|base.B2i32(ey == 1) != 0 {
		goto gr
	}
	eC = aD
gs:
	rw = m.G1
	if rw != 0 {
		goto gt
	}
	if eC&-3 != 0 {
		goto gu
	}
	hT = 0
gv:
	hU = hT
gw:
	hV = hU
gx:
	rx = m.G1
	if rx == 0 {
		goto gy
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	rH = m.G1
	if rH == 1 {
		h = ex
		i = y
		j = cq
		k = d
		l = c
		n = t
		q = v
		o = e
		r = w
		s = x
		p = 15
		goto a
	}
	cx = hZ
	goto bY
ge:
	q4 = m.G2
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(q4))) = q6 - 20
	q7 = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(q7)))
	q8 = *(*int32)(unsafe.Add(a, uint32(be)))
	q9 = *(*int32)(unsafe.Add(a, uint32(be)+8))
	ra = *(*int32)(unsafe.Add(a, uint32(be)+12))
	rb = *(*int32)(unsafe.Add(a, uint32(be)+16))
	rc = *(*int32)(unsafe.Add(a, uint32(be)+4))
	aD = q8
	cs = rc
	hM = q9
	hN = ra
	hO = rb
	goto gf
Z:
	ry = m.G2
	rz = *(*int32)(unsafe.Add(a, uint32(ry)))
	*(*int32)(unsafe.Add(a, uint32(rz))) = hY
	rA = m.G2
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	*(*int32)(unsafe.Add(a, uint32(rA))) = rC + 4
	rD = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = aD
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = hW
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = hX
	rE = m.G2
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	*(*int32)(unsafe.Add(a, uint32(rE))) = rG + 20
	hZ = 0
	goto Y
gg:
	re = m.G2
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(re))) = rg - 4
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	ey = rj
	goto gh
gi:
	rl = m.G0
	am = rl - 32
	m.G0 = am
	hP = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(am)+28)) = hP
	*(*int32)(unsafe.Add(a, uint32(am)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 303130
	bf = am
	ct = hP
	cu = am + 8
	goto gj
gk:
	m.StepsLeft = b - 1
	rn = Fn10771(m, ct, aD, 140, cu)
	a = m.M
	b = m.StepsLeft
	ro = m.G1
	if ro == 1 {
		hW = ct
		hX = cu
		hY = 0
		goto Z
	}
	bg = rn
	goto gl
gm:
	ez = cu
	goto gn
gp:
	if ez != 0 {
		cw = bg
		goto o
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	if eA == 0 {
		cw = eA
		goto o
	}
	cv = *(*int32)(unsafe.Add(a, uint32(eA+8)))
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if rr&15 != 1 {
		cw = cv
		goto o
	}
	rs = *(*int32)(unsafe.Add(a, uint32(cv+8)))
	if rs != 3633 {
		cw = cv
		goto o
	}
	if aD == cs {
		goto gz
	}
	hR = 0
gA:
	hV = hR
	goto gx
o:
	*(*int32)(unsafe.Add(a, uint32(bf))) = cs
	hS = cw
	goto gq
gz:
	hR = 6
	goto gA
gr:
	eB = 1
	m.StepsLeft = b - 1
	ru = Fn10772(m, aD, 140, eB, bf)
	a = m.M
	b = m.StepsLeft
	rv = m.G1
	if rv == eB {
		hW = hS
		hX = ez
		hY = eB
		goto Z
	}
	eC = ru
	goto gs
gt:
	hU = eC
	goto gw
gu:
	hT = 6
	goto gv
gy:
	m.G0 = bf + 32
	hZ = hV
	goto Y
bZ:
	h0 = base.B2i32(cx == 0)
	if cx == 0 {
		aE = h0
		an = cq
		goto l
	}
	h1 = h0
	goto b0
b2:
	cz = 0
	rK = m.G1
	if rK == 2 {
		goto gB
	}
	fQ = math.Float64frombits(uint64(0x7ff0000000000000))
	h2 = cz
	h3 = cz
	h4 = cz
gC:
	rS = m.G1
	if rS == 2 {
		goto gD
	}
	eE = cz
gE:
	rZ = m.G1
	if rZ == 0 {
		goto gF
	}
	cB = h2
	cC = h3
	eG = h4
gG:
	r2 = m.G1
	h6 = 0
	if base.B2i32(r2 == h6)|base.B2i32(eE == h6) != 0 {
		goto gH
	}
	ak = cB
gI:
	r5 = m.G1
	if r5 == 0 {
		goto gJ
	}
	eH = cC
gK:
	r6 = m.G1
	if r6 == 0 {
		goto gL
	}
gM:
	r8 = m.G1
	if base.B2i32(r8 == 0)|base.B2i32(eE == 1) != 0 {
		goto gN
	}
p:
	sa = m.G1
	if sa == 0 {
		goto gO
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	sk = m.G1
	if sk == 1 {
		h = eD
		i = y
		j = cy
		k = d
		l = c
		n = t
		q = v
		o = e
		r = w
		s = x
		p = 16
		goto a
	}
	eI = ib
	goto b3
gB:
	rL = m.G2
	rM = m.G2
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	*(*int32)(unsafe.Add(a, uint32(rL))) = rN - 20
	rO = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(rO)))
	zm = *(*float64)(unsafe.Add(a, uint32(cA)))
	rP = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	rQ = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	rR = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	fQ = zm
	h2 = rR
	h3 = rP
	h4 = rQ
	goto gC
ab:
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	*(*int32)(unsafe.Add(a, uint32(sc))) = ia
	sd = m.G2
	se = m.G2
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = sf + 4
	sg = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*float64)(unsafe.Add(a, uint32(cD))) = fQ
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = h8
	*(*int32)(unsafe.Add(a, uint32(cD)+12)) = h9
	*(*int32)(unsafe.Add(a, uint32(cD)+16)) = eG
	sh = m.G2
	si = m.G2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(sh))) = sj + 20
	ib = 0
	goto aa
gD:
	rT = m.G2
	rU = m.G2
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(rT))) = rV - 4
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	eE = rY
	goto gE
gF:
	r0 = m.G0
	eF = r0 - 16
	m.G0 = eF
	m.StepsLeft = b - 1
	h5 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eF)+12)) = h5
	r1 = *(*int32)(unsafe.Add(a, _consts[31]))
	cB = h5
	cC = r1
	eG = eF
	goto gG
gH:
	m.StepsLeft = b - 1
	r3 = Fn5541(m, cB, cC, 4, 20)
	a = m.M
	b = m.StepsLeft
	r4 = m.G1
	if r4 == 1 {
		h8 = cB
		h9 = cC
		ia = 0
		goto ab
	}
	ak = r3
	goto gI
gJ:
	*(*float64)(unsafe.Add(a, uint32(ak+12))) = fQ
	eH = base.B2i32(ak == 0)
	goto gK
gL:
	if eH != 0 {
		goto p
	}
	if ak&3 != 0 {
		goto p
	}
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
	if r7&8 != 0 {
		goto p
	}
	goto gM
gN:
	m.StepsLeft = b - 1
	Fn10498(m, ak)
	a = m.M
	b = m.StepsLeft
	h7 = 1
	r9 = m.G1
	if r9 == h7 {
		h8 = ak
		h9 = eH
		ia = h7
		goto ab
	}
	goto p
gO:
	m.G0 = eG + 16
	ib = ak
	goto aa
b4:
	eJ = 0
	sn = m.G1
	if sn == 2 {
		goto gP
	}
	aF = d
	ao = e
	ic = eJ
	id = eJ
gQ:
	sw = m.G1
	if sw == 2 {
		goto gR
	}
	bi = eJ
gS:
	sD = m.G1
	if sD == 0 {
		goto gT
	}
	O = ic
	cF = id
gU:
	sF = m.G1
	if cF != 0 {
		goto gV
	}
	ig = 1
gW:
	if ig != 0 {
		goto gX
	}
	U = aF
gY:
	sK = m.G1
	if sK != 0 {
		goto gZ
	}
	bj = base.B2i32(U == 0)
g0:
	sL = m.G1
	if sL == 0 {
		goto g1
	}
g2:
	sN = m.G1
	if base.B2i32(sN == 0)|base.B2i32(bi == 1) != 0 {
		goto g3
	}
	eL = U
g4:
	sQ = m.G1
	if sQ == 0 {
		eM = eL
		goto ac
	}
	bk = eL
B:
	sR = m.G1
	if sR == 0 {
		goto g5
	}
	cG = bk
	cH = ao
g6:
	sS = m.G1
	if base.B2i32(sS == 0)|base.B2i32(bi == 2) != 0 {
		goto g7
	}
g8:
	sU = m.G1
	if sU == 0 {
		goto g9
	}
	cI = cG
ha:
	sX = m.G1
	if base.B2i32(sX == 0)|base.B2i32(bi == 3) != 0 {
		goto hb
	}
	il = cI
hc:
	eM = il
ac:
	s0 = m.G1
	if s0 == 0 {
		goto hd
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	ta = m.G1
	if ta == 1 {
		h = aE
		i = y
		j = an
		k = d
		l = c
		n = t
		q = v
		o = e
		r = w
		s = x
		p = 17
		goto a
	}
	cO = im
	goto b5
gP:
	so = m.G2
	sp = m.G2
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	*(*int32)(unsafe.Add(a, uint32(so))) = sq - 16
	sr = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(sr)))
	ss = *(*int32)(unsafe.Add(a, uint32(cE)))
	st = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	su = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	sv = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	aF = ss
	ao = sv
	ic = st
	id = su
	goto gQ
q:
	s1 = m.G2
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	*(*int32)(unsafe.Add(a, uint32(s2))) = cM
	s3 = m.G2
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = s5 + 4
	s6 = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cJ
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(cN)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = cL
	s7 = m.G2
	s8 = m.G2
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)))
	*(*int32)(unsafe.Add(a, uint32(s7))) = s9 + 16
	im = 0
	goto ad
gR:
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz - 4
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	bi = sC
	goto gS
gT:
	sE = m.G0
	ie = sE - 16
	m.G0 = ie
	O = ie
	cF = base.B2i32(aF&1 == 0)
	goto gU
gV:
	ig = sF
	goto gW
gX:
	sG = m.G1
	ih = 0
	if base.B2i32(sG == ih)|base.B2i32(bi == ih) != 0 {
		goto he
	}
	eK = aF
hf:
	sJ = m.G1
	if sJ == 0 {
		eM = eK
		goto ac
	}
	U = eK
	goto gY
he:
	m.StepsLeft = b - 1
	sH = Fn7365(m, aF, ao)
	a = m.M
	b = m.StepsLeft
	sI = m.G1
	if sI == 1 {
		cJ = aF
		cK = ao
		cL = cF
		cM = 0
		goto q
	}
	eK = sH
	goto hf
gZ:
	bj = cF
	goto g0
g1:
	if bj != 0 {
		bk = U
		goto B
	}
	if U&2 != 0 {
		bk = U
		goto B
	}
	sM = *(*int32)(unsafe.Add(a, uint32(U)))
	if sM&31 != 10 {
		bk = U
		goto B
	}
	goto g2
g3:
	m.StepsLeft = b - 1
	sO = Fn4196(m, U, ao)
	a = m.M
	b = m.StepsLeft
	ii = 1
	sP = m.G1
	if sP == ii {
		cJ = U
		cK = ao
		cL = bj
		cM = ii
		goto q
	}
	eL = sO
	goto g4
g5:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ao
	cG = O + 12
	cH = O + 8
	goto g6
g7:
	ij = 1
	m.StepsLeft = b - 1
	Fn7325(m, cG, cH, ij)
	a = m.M
	b = m.StepsLeft
	sT = m.G1
	if sT == ij {
		cJ = cG
		cK = cH
		cL = bj
		cM = 2
		goto q
	}
	goto g8
g9:
	sV = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(O))) = sV
	sW = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cI = sW
	goto ha
hb:
	ik = 1
	m.StepsLeft = b - 1
	sY = Fn10772(m, cI, 45, ik, O)
	a = m.M
	b = m.StepsLeft
	sZ = m.G1
	if sZ == ik {
		cJ = cI
		cK = cH
		cL = bj
		cM = 3
		goto q
	}
	il = sY
	goto hc
hd:
	m.G0 = O + 16
	im = eM
	goto ad
b6:
	in = 0
	tc = m.G1
	if tc == 2 {
		goto hg
	}
	aG = cO
	bl = y
	io = in
hh:
	tk = m.G1
	if tk == 2 {
		goto hi
	}
	cP = in
hj:
	tr = m.G1
	ip = 1
	ts = m.G1
	if ts != 0 {
		goto hk
	}
	cQ = base.B2i32(aG&ip == 0)
hl:
	if cQ != 0 {
		goto hm
	}
	iq = ip
hn:
	if iq != 0 {
		goto ho
	}
	V = aG
hp:
	tx = m.G1
	if tx != 0 {
		goto hq
	}
	cR = base.B2i32(V == 0)
hr:
	ty = m.G1
	if ty == 0 {
		goto hs
	}
ht:
	tA = m.G1
	if base.B2i32(tA == 0)|base.B2i32(cP == 1) != 0 {
		goto hu
	}
	eP = V
hv:
	tD = m.G1
	if tD == 0 {
		goto hw
	}
	aH = eP
C:
	tE = m.G1
	if base.B2i32(tE == 0)|base.B2i32(cP == 2) != 0 {
		goto hx
	}
	it = aH
hy:
	tH = m.G1
	if tH == 0 {
		goto hz
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	tR = m.G1
	if tR == 1 {
		h = cO
		i = y
		j = an
		k = d
		l = c
		n = t
		q = v
		o = e
		r = w
		s = x
		p = 18
		goto a
	}
	u = cS
	goto b7
hg:
	td = m.G2
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	*(*int32)(unsafe.Add(a, uint32(td))) = tf - 12
	tg = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(tg)))
	th = *(*int32)(unsafe.Add(a, uint32(eN)))
	ti = *(*int32)(unsafe.Add(a, uint32(eN)+8))
	tj = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	aG = th
	bl = tj
	io = ti
	goto hh
D:
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	*(*int32)(unsafe.Add(a, uint32(tJ))) = eS
	tK = m.G2
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = tM + 4
	tN = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(tN)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eQ
	*(*int32)(unsafe.Add(a, uint32(eT)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(eT)+8)) = eR
	tO = m.G2
	tP = m.G2
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	*(*int32)(unsafe.Add(a, uint32(tO))) = tQ + 12
	cS = 0
	goto r
hi:
	tl = m.G2
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	*(*int32)(unsafe.Add(a, uint32(tl))) = tn - 4
	to = m.G2
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	cP = tq
	goto hj
hk:
	cQ = io
	goto hl
hm:
	iq = tr
	goto hn
ho:
	tt = m.G1
	ir = 0
	if base.B2i32(tt == ir)|base.B2i32(cP == ir) != 0 {
		goto hA
	}
	eO = aG
hB:
	tw = m.G1
	if tw == 0 {
		goto hC
	}
	V = eO
	goto hp
hA:
	m.StepsLeft = b - 1
	tu = Fn7357(m, aG, bl, 3697)
	a = m.M
	b = m.StepsLeft
	tv = m.G1
	if tv == 1 {
		eQ = aG
		eR = cQ
		eS = 0
		goto D
	}
	eO = tu
	goto hB
hC:
	cS = eO
	goto r
hq:
	cR = cQ
	goto hr
hs:
	if cR != 0 {
		aH = V
		goto C
	}
	if V&2 != 0 {
		aH = V
		goto C
	}
	tz = *(*int32)(unsafe.Add(a, uint32(V)))
	if tz&31 != 10 {
		aH = V
		goto C
	}
	goto ht
hu:
	m.StepsLeft = b - 1
	tB = Fn4203(m, V, bl)
	a = m.M
	b = m.StepsLeft
	is = 1
	tC = m.G1
	if tC == is {
		eQ = V
		eR = cR
		eS = is
		goto D
	}
	eP = tB
	goto hv
hw:
	cS = eP
	goto r
hx:
	m.StepsLeft = b - 1
	tF = Fn7390(m, aH, bl)
	a = m.M
	b = m.StepsLeft
	tG = m.G1
	if tG == 1 {
		eQ = aH
		eR = cR
		eS = 2
		goto D
	}
	it = tF
	goto hy
hz:
	cS = it
	goto r
b8:
	cT = cO
	goto b9
ca:
	if cT != 0 {
		iA = cT
		goto cf
	}
	tU = *(*int32)(unsafe.Add(a, _consts[30]))
	cU = tU
	goto cb
cc:
	iu = 0
	tW = m.G1
	if tW == 2 {
		goto hD
	}
	bm = cU
	eV = 60
	iv = iu
hE:
	t4 = m.G1
	if t4 == 2 {
		goto hF
	}
	iw = iu
hG:
	ub = m.G1
	if ub == 0 {
		goto hH
	}
	bn = iv
hI:
	uc = m.G1
	ix = 0
	if base.B2i32(uc == ix)|base.B2i32(iw == ix) != 0 {
		goto hJ
	}
	cV = bm
hK:
	uf = m.G1
	if uf == 0 {
		goto hL
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ur = m.G1
	if ur == 1 {
		h = cU
		i = y
		j = u
		k = d
		l = c
		n = t
		q = v
		o = e
		r = w
		s = x
		p = 19
		goto a
	}
	cX = eX
	goto cd
hD:
	tX = m.G2
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	*(*int32)(unsafe.Add(a, uint32(tX))) = tZ - 12
	t0 = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(t0)))
	t1 = *(*int32)(unsafe.Add(a, uint32(eU)))
	t2 = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	t3 = *(*int32)(unsafe.Add(a, uint32(eU)+8))
	bm = t1
	eV = t2
	iv = t3
	goto hE
hM:
	ui = m.G2
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	*(*int32)(unsafe.Add(a, uint32(uj))) = iy
	uk = m.G2
	ul = m.G2
	um = *(*int32)(unsafe.Add(a, uint32(ul)))
	*(*int32)(unsafe.Add(a, uint32(uk))) = um + 4
	un = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(un)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = bm
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = eV
	*(*int32)(unsafe.Add(a, uint32(eW)+8)) = bn
	uo = m.G2
	up = m.G2
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	*(*int32)(unsafe.Add(a, uint32(uo))) = uq + 12
	eX = 0
	goto E
hF:
	t5 = m.G2
	t6 = m.G2
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	*(*int32)(unsafe.Add(a, uint32(t5))) = t7 - 4
	t8 = m.G2
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	iw = ua
	goto hG
hH:
	if bm != 0 {
		bn = 0
		goto hI
	}
	eX = 1
	goto E
hJ:
	iy = 0
	m.StepsLeft = b - 1
	ud = Fn10763(m, bm, eV, iy)
	a = m.M
	b = m.StepsLeft
	ue = m.G1
	if ue == 1 {
		goto hM
	}
	cV = ud
	goto hK
hL:
	if cV == 0 {
		cW = bn
		goto F
	}
	iz = *(*int32)(unsafe.Add(a, uint32(cV+8)))
	if iz == 0 {
		cW = bn
		goto F
	}
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(iz))))
	if ug&15 == 7 {
		cW = bn
		goto F
	}
	uh = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = int32(uint32(uh)>>20) & 1
F:
	eX = cW
	goto E
ce:
	ut = base.B2i32(cX == 0)
	if cX == 0 {
		aI = ut
		goto g
	}
	uu = base.B2i32(0 <= u)
	if 0 <= u {
		c6 = uu
		al = c
		goto L
	}
	R = 1
	Y = y
	Z = u
	aa = c
	ab = v
	ac = w
	ad = x
	goto b
cg:
	uw = base.B2i32(u == 0)
	if u == 0 {
		aI = uw
		goto g
	}
	iB = u & 2
	if iB != 0 {
		aI = iB
		goto g
	}
	iC = *(*int32)(unsafe.Add(a, uint32(u)))
	ux = base.B2i32(iC&31 != 10)
	if iC&31 != 10 {
		aI = ux
		goto g
	}
	uy = *(*int32)(unsafe.Add(a, _consts[30]))
	cY = uy
	goto ch
ci:
	iD = 0
	uA = m.G1
	if uA == 2 {
		goto hN
	}
	bo = cY
	eZ = 60
	iE = iD
hO:
	uI = m.G1
	if uI == 2 {
		goto hP
	}
	iF = iD
hQ:
	uP = m.G1
	if uP == 0 {
		goto hR
	}
	bp = iE
hS:
	uQ = m.G1
	iG = 0
	if base.B2i32(uQ == iG)|base.B2i32(iF == iG) != 0 {
		goto hT
	}
	cZ = bo
hU:
	uT = m.G1
	if uT == 0 {
		goto hV
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	u5 = m.G1
	if u5 == 1 {
		h = cY
		i = y
		j = u
		k = d
		l = c
		n = t
		q = v
		o = e
		r = w
		s = x
		p = 20
		goto a
	}
	c1 = e1
	goto cj
hN:
	uB = m.G2
	uC = m.G2
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	*(*int32)(unsafe.Add(a, uint32(uB))) = uD - 12
	uE = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(uE)))
	uF = *(*int32)(unsafe.Add(a, uint32(eY)))
	uG = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	uH = *(*int32)(unsafe.Add(a, uint32(eY)+8))
	bo = uF
	eZ = uG
	iE = uH
	goto hO
hW:
	uW = m.G2
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	*(*int32)(unsafe.Add(a, uint32(uX))) = iH
	uY = m.G2
	uZ = m.G2
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)))
	*(*int32)(unsafe.Add(a, uint32(uY))) = u0 + 4
	u1 = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(u1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = bo
	*(*int32)(unsafe.Add(a, uint32(e0)+4)) = eZ
	*(*int32)(unsafe.Add(a, uint32(e0)+8)) = bp
	u2 = m.G2
	u3 = m.G2
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)))
	*(*int32)(unsafe.Add(a, uint32(u2))) = u4 + 12
	e1 = 0
	goto G
hP:
	uJ = m.G2
	uK = m.G2
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	*(*int32)(unsafe.Add(a, uint32(uJ))) = uL - 4
	uM = m.G2
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	iF = uO
	goto hQ
hR:
	if bo != 0 {
		bp = 0
		goto hS
	}
	e1 = 1
	goto G
hT:
	iH = 0
	m.StepsLeft = b - 1
	uR = Fn10763(m, bo, eZ, iH)
	a = m.M
	b = m.StepsLeft
	uS = m.G1
	if uS == 1 {
		goto hW
	}
	cZ = uR
	goto hU
hV:
	if cZ == 0 {
		c0 = bp
		goto H
	}
	iI = *(*int32)(unsafe.Add(a, uint32(cZ+8)))
	if iI == 0 {
		c0 = bp
		goto H
	}
	uU = int32(*(*uint8)(unsafe.Add(a, uint32(iI))))
	if uU&15 == 7 {
		c0 = bp
		goto H
	}
	uV = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = int32(uint32(uV)>>20) & 1
H:
	e1 = c0
	goto G
ck:
	u7 = base.B2i32(c1 == 0)
	if c1 == 0 {
		aI = u7
		goto g
	}
	u8 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	iJ = u8 & 32
	if iJ != 0 {
		c6 = iJ
		al = c
		goto L
	}
	R = 1
	Y = y
	Z = u
	aa = c
	ab = v
	ac = w
	ad = x
	goto b
cl:
	iK = 1
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = iK
	bq = iK
	c2 = ae + 12
	goto cm
cn:
	vb = m.G1
	if vb == 2 {
		goto hX
	}
	c4 = u
	e2 = 60
	e3 = 1
	e4 = c2
hY:
	vk = m.G1
	vl = m.G1
	if vl == 2 {
		goto hZ
	}
	iL = 0
h0:
	if base.B2i32(vk == 0)|base.B2i32(iL == 0) != 0 {
		goto h1
	}
	iN = c4
h2:
	vu = m.G1
	if vu == 0 {
		goto h3
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	vE = m.G1
	if vE == 1 {
		h = bq
		i = y
		j = u
		k = d
		l = c2
		n = t
		q = v
		o = e
		r = w
		s = x
		p = 21
		goto a
	}
	aJ = iO
	goto co
hX:
	vc = m.G2
	vd = m.G2
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	*(*int32)(unsafe.Add(a, uint32(vc))) = ve - 16
	vf = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(vf)))
	vg = *(*int32)(unsafe.Add(a, uint32(c3)))
	vh = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	vi = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	vj = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	c4 = vg
	e2 = vh
	e3 = vi
	e4 = vj
	goto hY
h4:
	vv = m.G2
	vw = *(*int32)(unsafe.Add(a, uint32(vv)))
	*(*int32)(unsafe.Add(a, uint32(vw))) = iM
	vx = m.G2
	vy = m.G2
	vz = *(*int32)(unsafe.Add(a, uint32(vy)))
	*(*int32)(unsafe.Add(a, uint32(vx))) = vz + 4
	vA = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(vA)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c4
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = e2
	*(*int32)(unsafe.Add(a, uint32(c5)+8)) = e3
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = e4
	vB = m.G2
	vC = m.G2
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	*(*int32)(unsafe.Add(a, uint32(vB))) = vD + 16
	iO = 0
	goto ae
hZ:
	vm = m.G2
	vn = m.G2
	vo = *(*int32)(unsafe.Add(a, uint32(vn)))
	*(*int32)(unsafe.Add(a, uint32(vm))) = vo - 4
	vp = m.G2
	vq = *(*int32)(unsafe.Add(a, uint32(vp)))
	vr = *(*int32)(unsafe.Add(a, uint32(vq)))
	iL = vr
	goto h0
h1:
	iM = 0
	m.StepsLeft = b - 1
	vs = Fn10787(m, c4, e2, e3, e4, 10, iM)
	a = m.M
	b = m.StepsLeft
	vt = m.G1
	if vt == 1 {
		goto h4
	}
	iN = vs
	goto h2
h3:
	iO = iN
	goto ae
cp:
	if aJ == 10 {
		jm = bq
		jn = y
		fo = u
		jo = d
		jp = aJ
		jq = t
		jT = v
		jr = e
		jU = w
		jV = x
		goto cN
	}
	if aJ&-3 != 0 {
		R = bq
		Y = y
		Z = u
		aa = aJ
		ab = v
		ac = w
		ad = x
		goto b
	}
	goto cq
cr:
	m.StepsLeft = b - 1
	vH = Fn7358(m, y, u)
	a = m.M
	b = m.StepsLeft
	vI = m.G1
	if vI == 1 {
		h = c6
		i = y
		j = u
		k = d
		l = al
		n = t
		q = v
		o = e
		r = w
		s = x
		p = 22
		goto a
	}
	c7 = vH
	goto cs
ct:
	e5 = 0
	vK = m.G1
	if vK == 2 {
		goto h5
	}
	aK = e
	ap = c7
	iP = e5
	iQ = e5
h6:
	vT = m.G1
	if vT == 2 {
		goto h7
	}
	br = e5
h8:
	v0 = m.G1
	if v0 == 0 {
		goto h9
	}
	P = iP
	c9 = iQ
ia:
	v2 = m.G1
	if c9 != 0 {
		goto ib
	}
	iS = 1
ic:
	if iS != 0 {
		goto id
	}
	W = aK
ie:
	v7 = m.G1
	if v7 != 0 {
		goto ig
	}
	bs = base.B2i32(W == 0)
ih:
	v8 = m.G1
	if v8 == 0 {
		goto ii
	}
ij:
	wa = m.G1
	if base.B2i32(wa == 0)|base.B2i32(br == 1) != 0 {
		goto ik
	}
	e7 = W
il:
	wd = m.G1
	if wd == 0 {
		e8 = e7
		goto af
	}
	bt = e7
I:
	we = m.G1
	if we == 0 {
		goto im
	}
	da = bt
	db = ap
in:
	wf = m.G1
	if base.B2i32(wf == 0)|base.B2i32(br == 2) != 0 {
		goto io
	}
ip:
	wh = m.G1
	if wh == 0 {
		goto iq
	}
	dc = da
ir:
	wk = m.G1
	if base.B2i32(wk == 0)|base.B2i32(br == 3) != 0 {
		goto is
	}
	iX = dc
it:
	e8 = iX
af:
	wn = m.G1
	if wn == 0 {
		goto iu
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	wx = m.G1
	if wx == 1 {
		h = c7
		i = y
		j = u
		k = d
		l = al
		n = t
		q = v
		o = e
		r = w
		s = x
		p = 23
		goto a
	}
	bu = iY
	goto cu
h5:
	vL = m.G2
	vM = m.G2
	vN = *(*int32)(unsafe.Add(a, uint32(vM)))
	*(*int32)(unsafe.Add(a, uint32(vL))) = vN - 16
	vO = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(vO)))
	vP = *(*int32)(unsafe.Add(a, uint32(c8)))
	vQ = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	vR = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	vS = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	aK = vP
	ap = vS
	iP = vQ
	iQ = vR
	goto h6
s:
	wo = m.G2
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	*(*int32)(unsafe.Add(a, uint32(wp))) = dg
	wq = m.G2
	wr = m.G2
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	*(*int32)(unsafe.Add(a, uint32(wq))) = ws + 4
	wt = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(wt)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dd
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = df
	wu = m.G2
	wv = m.G2
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	*(*int32)(unsafe.Add(a, uint32(wu))) = ww + 16
	iY = 0
	goto ag
h7:
	vU = m.G2
	vV = m.G2
	vW = *(*int32)(unsafe.Add(a, uint32(vV)))
	*(*int32)(unsafe.Add(a, uint32(vU))) = vW - 4
	vX = m.G2
	vY = *(*int32)(unsafe.Add(a, uint32(vX)))
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)))
	br = vZ
	goto h8
h9:
	v1 = m.G0
	iR = v1 - 16
	m.G0 = iR
	P = iR
	c9 = base.B2i32(aK&1 == 0)
	goto ia
ib:
	iS = v2
	goto ic
id:
	v3 = m.G1
	iT = 0
	if base.B2i32(v3 == iT)|base.B2i32(br == iT) != 0 {
		goto iv
	}
	e6 = aK
iw:
	v6 = m.G1
	if v6 == 0 {
		e8 = e6
		goto af
	}
	W = e6
	goto ie
iv:
	m.StepsLeft = b - 1
	v4 = Fn7364(m, aK, ap)
	a = m.M
	b = m.StepsLeft
	v5 = m.G1
	if v5 == 1 {
		dd = aK
		de = ap
		df = c9
		dg = 0
		goto s
	}
	e6 = v4
	goto iw
ig:
	bs = c9
	goto ih
ii:
	if bs != 0 {
		bt = W
		goto I
	}
	if W&2 != 0 {
		bt = W
		goto I
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if v9&31 != 10 {
		bt = W
		goto I
	}
	goto ij
ik:
	m.StepsLeft = b - 1
	wb = Fn4191(m, W, ap)
	a = m.M
	b = m.StepsLeft
	iU = 1
	wc = m.G1
	if wc == iU {
		dd = W
		de = ap
		df = bs
		dg = iU
		goto s
	}
	e7 = wb
	goto il
im:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ap
	da = P + 12
	db = P + 8
	goto in
io:
	iV = 1
	m.StepsLeft = b - 1
	Fn7325(m, da, db, iV)
	a = m.M
	b = m.StepsLeft
	wg = m.G1
	if wg == iV {
		dd = da
		de = db
		df = bs
		dg = 2
		goto s
	}
	goto ip
iq:
	wi = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(P))) = wi
	wj = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dc = wj
	goto ir
is:
	iW = 1
	m.StepsLeft = b - 1
	wl = Fn10772(m, dc, 43, iW, P)
	a = m.M
	b = m.StepsLeft
	wm = m.G1
	if wm == iW {
		dd = dc
		de = db
		df = bs
		dg = 3
		goto s
	}
	iX = wl
	goto it
iu:
	m.G0 = P + 16
	iY = e8
	goto ag
cv:
	aL = y
	goto cw
cx:
	iZ = wy
	goto cy
cz:
	m.StepsLeft = b - 1
	wB = Fn4925(m, bu, d)
	a = m.M
	b = m.StepsLeft
	wC = m.G1
	if wC == 1 {
		h = bu
		i = aL
		j = u
		k = d
		l = al
		n = t
		q = v
		o = e
		r = w
		s = x
		p = 24
		goto a
	}
	di = wB
	goto cA
cB:
	wE = base.B2i32(di == 0)
	if di == 0 {
		dj = wE
		goto M
	}
	R = u
	Y = aL
	Z = u
	aa = al
	ab = v
	ac = w
	ad = x
	goto b
cC:
	e9 = 0
	wG = m.G1
	if wG == 2 {
		goto ix
	}
	aM = u
	aq = 3
	i0 = e9
	i1 = e9
iy:
	wP = m.G1
	if wP == 2 {
		goto iz
	}
	bv = e9
iA:
	wW = m.G1
	if wW == 0 {
		goto iB
	}
	Q = i0
	dl = i1
iC:
	wY = m.G1
	if dl != 0 {
		goto iD
	}
	i3 = 1
iE:
	if i3 != 0 {
		goto iF
	}
	X = aM
iG:
	w3 = m.G1
	if w3 != 0 {
		goto iH
	}
	bw = base.B2i32(X == 0)
iI:
	w4 = m.G1
	if w4 == 0 {
		goto iJ
	}
iK:
	w6 = m.G1
	if base.B2i32(w6 == 0)|base.B2i32(bv == 1) != 0 {
		goto iL
	}
	fb = X
iM:
	w9 = m.G1
	if w9 == 0 {
		fc = fb
		goto ah
	}
	bx = fb
J:
	xa = m.G1
	if xa == 0 {
		goto iN
	}
	dm = bx
	dn = aq
iO:
	xb = m.G1
	if base.B2i32(xb == 0)|base.B2i32(bv == 2) != 0 {
		goto iP
	}
iQ:
	xd = m.G1
	if xd == 0 {
		goto iR
	}
	do = dm
iS:
	xg = m.G1
	if base.B2i32(xg == 0)|base.B2i32(bv == 3) != 0 {
		goto iT
	}
	i8 = do
iU:
	fc = i8
ah:
	xj = m.G1
	if xj == 0 {
		goto iV
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	xt = m.G1
	if xt == 1 {
		h = dj
		i = aL
		j = u
		k = d
		l = al
		n = t
		q = v
		o = e
		r = w
		s = x
		p = 25
		goto a
	}
	ja = i9
	goto cD
ix:
	wH = m.G2
	wI = m.G2
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)))
	*(*int32)(unsafe.Add(a, uint32(wH))) = wJ - 16
	wK = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(wK)))
	wL = *(*int32)(unsafe.Add(a, uint32(dk)))
	wM = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	wN = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	wO = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	aM = wL
	aq = wO
	i0 = wM
	i1 = wN
	goto iy
t:
	xk = m.G2
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	*(*int32)(unsafe.Add(a, uint32(xl))) = ds
	xm = m.G2
	xn = m.G2
	xo = *(*int32)(unsafe.Add(a, uint32(xn)))
	*(*int32)(unsafe.Add(a, uint32(xm))) = xo + 4
	xp = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(xp)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dp
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = dq
	*(*int32)(unsafe.Add(a, uint32(dt)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(dt)+12)) = dr
	xq = m.G2
	xr = m.G2
	xs = *(*int32)(unsafe.Add(a, uint32(xr)))
	*(*int32)(unsafe.Add(a, uint32(xq))) = xs + 16
	i9 = 0
	goto ai
iz:
	wQ = m.G2
	wR = m.G2
	wS = *(*int32)(unsafe.Add(a, uint32(wR)))
	*(*int32)(unsafe.Add(a, uint32(wQ))) = wS - 4
	wT = m.G2
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	wV = *(*int32)(unsafe.Add(a, uint32(wU)))
	bv = wV
	goto iA
iB:
	wX = m.G0
	i2 = wX - 16
	m.G0 = i2
	Q = i2
	dl = base.B2i32(aM&1 == 0)
	goto iC
iD:
	i3 = wY
	goto iE
iF:
	wZ = m.G1
	i4 = 0
	if base.B2i32(wZ == i4)|base.B2i32(bv == i4) != 0 {
		goto iW
	}
	fa = aM
iX:
	w2 = m.G1
	if w2 == 0 {
		fc = fa
		goto ah
	}
	X = fa
	goto iG
iW:
	m.StepsLeft = b - 1
	w0 = Fn7364(m, aM, aq)
	a = m.M
	b = m.StepsLeft
	w1 = m.G1
	if w1 == 1 {
		dp = aM
		dq = aq
		dr = dl
		ds = 0
		goto t
	}
	fa = w0
	goto iX
iH:
	bw = dl
	goto iI
iJ:
	if bw != 0 {
		bx = X
		goto J
	}
	if X&2 != 0 {
		bx = X
		goto J
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if w5&31 != 10 {
		bx = X
		goto J
	}
	goto iK
iL:
	m.StepsLeft = b - 1
	w7 = Fn4191(m, X, aq)
	a = m.M
	b = m.StepsLeft
	i5 = 1
	w8 = m.G1
	if w8 == i5 {
		dp = X
		dq = aq
		dr = bw
		ds = i5
		goto t
	}
	fb = w7
	goto iM
iN:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aq
	dm = Q + 12
	dn = Q + 8
	goto iO
iP:
	i6 = 1
	m.StepsLeft = b - 1
	Fn7325(m, dm, dn, i6)
	a = m.M
	b = m.StepsLeft
	xc = m.G1
	if xc == i6 {
		dp = dm
		dq = dn
		dr = bw
		ds = 2
		goto t
	}
	goto iQ
iR:
	xe = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(Q))) = xe
	xf = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	do = xf
	goto iS
iT:
	i7 = 1
	m.StepsLeft = b - 1
	xh = Fn10772(m, do, 43, i7, Q)
	a = m.M
	b = m.StepsLeft
	xi = m.G1
	if xi == i7 {
		dp = do
		dq = dn
		dr = bw
		ds = 3
		goto t
	}
	i8 = xh
	goto iU
iV:
	m.G0 = Q + 16
	i9 = fc
	goto ai
cE:
	m.G0 = ae + 16
	m.StepsLeft = b
	return R
cF:
	m.StepsLeft = b - 1
	Fn5020(m, aN, 25212457)
	a = m.M
	b = m.StepsLeft
	xw = m.G1
	if xw == 1 {
		h = aN
		i = by
		j = bz
		k = bA
		l = bB
		n = bC
		q = bN
		o = bD
		r = bO
		s = bP
		p = 26
		goto a
	}
	goto cG
cH:
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	xz = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dv = xz
	goto cJ
cK:
	fi = 0
	xB = m.G1
	if xB == 2 {
		goto iY
	}
	dw = du
	dx = dv
	fj = 25225959
	jc = fi
	fk = fi
iZ:
	xL = m.G1
	if xL == 2 {
		goto i0
	}
	fl = fi
i1:
	xS = m.G1
	if xS == 0 {
		goto i2
	}
	aO = jc
i3:
	xU = m.G1
	je = 0
	if base.B2i32(xU == je)|base.B2i32(fl == je) != 0 {
		goto i4
	}
	fm = dx
i5:
	xX = m.G1
	if xX == 0 {
		goto i6
	}
	jg = dw
	fn = fk
i7:
	xZ = m.G1
	if base.B2i32(xZ == 0)|base.B2i32(fl == 1) != 0 {
		goto i8
	}
i9:
	x1 = m.G1
	if x1 == 0 {
		goto ja
	}
jb:
	yb = m.G1
	if yb == 1 {
		h = dv
		i = du
		j = fd
		k = fe
		l = ff
		n = fg
		q = fR
		o = fh
		r = fS
		s = fT
		p = 27
		goto a
	}
	goto cL
iY:
	xC = m.G2
	xD = m.G2
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	*(*int32)(unsafe.Add(a, uint32(xC))) = xE - 20
	xF = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(xF)))
	xG = *(*int32)(unsafe.Add(a, uint32(bE)))
	xH = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	xI = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	xJ = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	xK = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	dw = xG
	dx = xK
	fj = xH
	jc = xI
	fk = xJ
	goto iZ
aj:
	x2 = m.G2
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)))
	*(*int32)(unsafe.Add(a, uint32(x3))) = jl
	x4 = m.G2
	x5 = m.G2
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)))
	*(*int32)(unsafe.Add(a, uint32(x4))) = x6 + 4
	x7 = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(x7)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ji
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = jj
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = fj
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(bF)+16)) = jk
	x8 = m.G2
	x9 = m.G2
	ya = *(*int32)(unsafe.Add(a, uint32(x9)))
	*(*int32)(unsafe.Add(a, uint32(x8))) = ya + 20
	goto jb
i0:
	xM = m.G2
	xN = m.G2
	xO = *(*int32)(unsafe.Add(a, uint32(xN)))
	*(*int32)(unsafe.Add(a, uint32(xM))) = xO - 4
	xP = m.G2
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)))
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)))
	fl = xR
	goto i1
i2:
	xT = m.G0
	jd = xT - 16
	m.G0 = jd
	aO = jd
	goto i3
i4:
	m.StepsLeft = b - 1
	xV = Fn4398(m, dx)
	a = m.M
	b = m.StepsLeft
	xW = m.G1
	if xW == 1 {
		ji = dw
		jj = dx
		jk = fk
		jl = 0
		goto aj
	}
	fm = xV
	goto i5
i6:
	xY = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	jf = Fn7518(m, dw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = fj
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = fm
	*(*int32)(unsafe.Add(a, uint32(aO))) = jf
	jg = jf
	fn = xY
	goto i7
i8:
	m.StepsLeft = b - 1
	Fn4979(m, fn, 25207626, aO)
	a = m.M
	b = m.StepsLeft
	jh = 1
	x0 = m.G1
	if x0 == jh {
		ji = jg
		jj = fm
		jk = fn
		jl = jh
		goto aj
	}
	goto i9
ja:
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	ye = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	fp = ye
	goto cP
cQ:
	fq = 0
	yg = m.G1
	if yg == 2 {
		goto jc
	}
	dy = fo
	dz = fp
	fr = 25225959
	js = fq
	fs = fq
jd:
	yq = m.G1
	if yq == 2 {
		goto je
	}
	ft = fq
jf:
	yx = m.G1
	if yx == 0 {
		goto jg
	}
	aP = js
jh:
	yz = m.G1
	ju = 0
	if base.B2i32(yz == ju)|base.B2i32(ft == ju) != 0 {
		goto ji
	}
	fu = dz
jj:
	yC = m.G1
	if yC == 0 {
		goto jk
	}
	jw = dy
	fv = fs
jl:
	yE = m.G1
	if base.B2i32(yE == 0)|base.B2i32(ft == 1) != 0 {
		goto jm
	}
jn:
	yG = m.G1
	if yG == 0 {
		goto jo
	}
jp:
	yQ = m.G1
	if yQ == 1 {
		h = fp
		i = jn
		j = fo
		k = jo
		l = jp
		n = jq
		q = jT
		o = jr
		r = jU
		s = jV
		p = 28
		goto a
	}
	goto cR
jc:
	yh = m.G2
	yi = m.G2
	yj = *(*int32)(unsafe.Add(a, uint32(yi)))
	*(*int32)(unsafe.Add(a, uint32(yh))) = yj - 20
	yk = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(yk)))
	yl = *(*int32)(unsafe.Add(a, uint32(bG)))
	ym = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	yn = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	yo = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	yp = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	dy = yl
	dz = yp
	fr = ym
	js = yn
	fs = yo
	goto jd
ak:
	yH = m.G2
	yI = *(*int32)(unsafe.Add(a, uint32(yH)))
	*(*int32)(unsafe.Add(a, uint32(yI))) = jB
	yJ = m.G2
	yK = m.G2
	yL = *(*int32)(unsafe.Add(a, uint32(yK)))
	*(*int32)(unsafe.Add(a, uint32(yJ))) = yL + 4
	yM = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(yM)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = jy
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = jz
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = fr
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(bH)+16)) = jA
	yN = m.G2
	yO = m.G2
	yP = *(*int32)(unsafe.Add(a, uint32(yO)))
	*(*int32)(unsafe.Add(a, uint32(yN))) = yP + 20
	goto jp
je:
	yr = m.G2
	ys = m.G2
	yt = *(*int32)(unsafe.Add(a, uint32(ys)))
	*(*int32)(unsafe.Add(a, uint32(yr))) = yt - 4
	yu = m.G2
	yv = *(*int32)(unsafe.Add(a, uint32(yu)))
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	ft = yw
	goto jf
jg:
	yy = m.G0
	jt = yy - 16
	m.G0 = jt
	aP = jt
	goto jh
ji:
	m.StepsLeft = b - 1
	yA = Fn4398(m, dz)
	a = m.M
	b = m.StepsLeft
	yB = m.G1
	if yB == 1 {
		jy = dy
		jz = dz
		jA = fs
		jB = 0
		goto ak
	}
	fu = yA
	goto jj
jk:
	yD = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	jv = Fn7518(m, dy)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = fr
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = fu
	*(*int32)(unsafe.Add(a, uint32(aP))) = jv
	jw = jv
	fv = yD
	goto jl
jm:
	m.StepsLeft = b - 1
	Fn4979(m, fv, 25207626, aP)
	a = m.M
	b = m.StepsLeft
	jx = 1
	yF = m.G1
	if yF == jx {
		jy = jw
		jz = fu
		jA = fv
		jB = jx
		goto ak
	}
	goto jn
jo:
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, cr, cs, ct, cu, cv, t, cw, cx, cy, cz, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, e, y, I, af, ay, V, P, ag int32
	var z, Q, f, bd, be, bf, bg, bh, bi, cN, cO, cP, cQ, cR, cS, cT int32
	var h, cU, cV, bj, ah, cW, cX, cY, bk, cZ, az, ai, aA, aj, aB, v int32
	var w, A, c0, bl, c1, c2, c, c3, aC, c4, bm, bn, bo, bp, c5, c6 int32
	var c7, c8, aD, ak, aE, al, c9, da, bq, db, d, dc, dd, br, bs, bt int32
	var de, df, dg, bu, dh, E, W, F, di, dj, dk, bv, aF, am, dl, aG int32
	var bw, dm, dn, bx, an, aH, do, dp, dq, B, dr, ds, by, bz, aI, dt int32
	var bA, aJ, aK, du, bB, dv, dw, X, dx, aL, bC, ao, Y, dy, bD, dz int32
	var dA, Z, dB, bE, aM, dC, bF, bG, bH, g, aN, aO, dD, bI, dE, dF int32
	var aa, dG, aP, bJ, dH, bK, aQ, C, x, dI, bL, bM, dJ, dK, J, dL int32
	var bN, bO, ap, dM, bP, dN, bQ, dO, dP, ab, dQ, bR, bS, bT, bU, aR int32
	var dR, bV, aq, ar, dS, bW, dT, dU, K, dV, aS, aT, dW, bX, as, at int32
	var au, dX, bY, dY, bZ, dZ, d0, L, d1, aU, aV, b0, av, aw, D, d2 int32
	var d3, d4, b1, d5, d6, R, d7, aW, ax, aX, d8, b2, d9, ea, S, eb int32
	var aY, b3, aZ, a0, a1, a2, ec, ed, b4, ac, a3, a4, ee, ef, eg, ad int32
	var eh, b5, ei, ej, T, ek, a5, a6, a7, G, el, b6, em, en, N, eo int32
	var b7, b8, b9, a8, ep, ca, a9, ba, eq, cb, er, cc, es, et, O, eu int32
	var cd, bb, ce, ae, ev, cf, bc, cg, ch, ew, ci, cj, ck, ex, cl, ey int32
	var ez, U, eA, cm, cn, i, j, k, l, n, o, p, q, r, s, eB int32
	var eC, eD, eE, eF, eG, u, eH, eI, eJ int32
	var co, cp, cq int64
	H = 0
	cr = m.G1
	if cr == 2 {
		goto c
	}
	e = l0
	y = l1
	I = l2
	af = l3
	ay = l4
	V = l5
	P = l6
	ag = l7
	z = l8
	Q = l9
	f = l10
	bd = H
	be = H
	bf = H
	bg = H
	bh = H
	bi = H
d:
	cN = m.G1
	if cN == 2 {
		goto e
	}
	h = H
f:
	cU = m.G1
	if cU == 0 {
		goto g
	}
	ai = ag
	aA = bd
	aj = be
	aB = bf
	v = bg
	w = bh
	A = bi
h:
	c0 = m.G1
	bl = 0
	if base.B2i32(c0 == bl)|base.B2i32(h == bl) != 0 {
		goto i
	}
	c = ai
j:
	c3 = m.G1
	if c3 == 0 {
		goto k
	}
	ak = aA
	aE = aj
	al = aB
l:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(h == 1) != 0 {
		goto m
	}
	d = aE
n:
	dc = m.G1
	if dc == 0 {
		goto o
	}
	E = V
	W = ak
	F = al
p:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(h == 2) != 0 {
		goto q
	}
r:
	dk = m.G1
	if dk == 0 {
		goto s
	}
	aF = I
	am = P
t:
	dl = m.G1
	if dl == 0 {
		goto u
	}
	an = aF
	aH = am
v:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(h == 3) != 0 {
		goto w
	}
	B = an
x:
	dr = m.G1
	if dr == 0 {
		goto y
	}
	aJ = aH
	aK = W
z:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(h == 4) != 0 {
		goto A
	}
	X = aJ
B:
	dx = m.G1
	if dx == 0 {
		goto C
	}
	ao = X
	Y = aK
D:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(h == 5) != 0 {
		goto E
	}
	Z = ao
F:
	dB = m.G1
	if dB == 0 {
		goto G
	}
	bG = Z
	bH = Y
H:
	g = B
	aN = bG
	aO = bH
I:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(h == 6) != 0 {
		goto J
	}
	aa = aN
K:
	dG = m.G1
	if dG == 0 {
		goto L
	}
	aQ = aa
	C = aO
	x = F
M:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(h == 7) != 0 {
		goto N
	}
	J = aQ
O:
	dL = m.G1
	if dL == 0 {
		goto P
	}
	ap = E
Q:
	dM = m.G1
	if Q != 0 {
		goto R
	}
	bP = 1
S:
	if bP != 0 {
		goto T
	}
	bU = ap
	aR = J
U:
	dR = m.G1
	if dR == 0 {
		goto V
	}
	aq = y
	ar = bU
W:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(h == 9) != 0 {
		goto X
	}
	K = aR
Y:
	dV = m.G1
	if dV == 0 {
		goto Z
	}
	as = aq
	at = ar
	au = C
aa:
	dX = m.G1
	if Q != 0 {
		goto ab
	}
	bY = 1
ac:
	if bY != 0 {
		goto ad
	}
	aZ = as
	a0 = at
	a1 = K
	a2 = au
ae:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(h == 14) != 0 {
		goto af
	}
ag:
	b4 = aZ
	ac = a0
	a3 = a1
	a4 = a2
ah:
	ee = m.G1
	if ee == 0 {
		goto ai
	}
	ad = b4
aj:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(h == 15) != 0 {
		goto ak
	}
	T = f
al:
	ek = m.G1
	if ek == 0 {
		goto am
	}
	a7 = a3
	G = a4
an:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(h == 16) != 0 {
		goto ao
	}
	N = T
ap:
	eo = m.G1
	if eo == 0 {
		goto aq
	}
	a9 = ad
	ba = a7
ar:
	eq = m.G1
	if Q != 0 {
		goto as
	}
	cb = 1
at:
	if cb != 0 {
		goto au
	}
	ae = d
av:
	ev = m.G1
	if ev == 0 {
		goto aw
	}
	cf = c
ax:
	bc = cf
	cg = G
	ch = ae
ay:
	ew = m.G1
	if ew == 0 {
		goto az
	}
aA:
	ci = bc
	cj = cg
	ck = ch
aB:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(h == 18) != 0 {
		goto aC
	}
	U = e
aD:
	eA = m.G1
	if eA == 0 {
		goto aE
	}
aF:
	m.StepsLeft = b
	return
c:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 68
	cv = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(t)))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cC = *(*int32)(unsafe.Add(a, uint32(t)+28))
	cD = *(*int32)(unsafe.Add(a, uint32(t)+32))
	cE = *(*int32)(unsafe.Add(a, uint32(t)+36))
	cF = *(*int32)(unsafe.Add(a, uint32(t)+40))
	cG = *(*int32)(unsafe.Add(a, uint32(t)+44))
	cH = *(*int32)(unsafe.Add(a, uint32(t)+48))
	cI = *(*int32)(unsafe.Add(a, uint32(t)+52))
	cJ = *(*int32)(unsafe.Add(a, uint32(t)+56))
	cK = *(*int32)(unsafe.Add(a, uint32(t)+60))
	cL = *(*int32)(unsafe.Add(a, uint32(t)+64))
	cM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = cw
	y = cM
	I = cx
	af = cy
	ay = cz
	V = cA
	P = cB
	ag = cC
	z = cD
	Q = cE
	f = cF
	bd = cG
	be = cH
	bf = cI
	bg = cJ
	bh = cK
	bi = cL
	goto d
a:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = s
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(u)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = A
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 68
	m.StepsLeft = b
	return
e:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	h = cT
	goto f
g:
	cV = m.G0
	bj = cV + -64
	m.G0 = bj
	ah = 0
	cW = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(ag)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	bk = base.B2i32(cY&16 == ah)
	if bk == ah {
		goto aG
	}
	az = ah
aH:
	ai = az + 44
	aA = az
	aj = ah
	aB = bk
	v = cW
	w = cX
	A = bj
	goto h
aG:
	cZ = *(*int32)(unsafe.Add(a, uint32(e+8)))
	az = cZ
	goto aH
i:
	m.StepsLeft = b - 1
	c1 = Fn6676(m, ai, 36)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		i = y
		j = I
		k = V
		l = P
		n = ai
		o = f
		p = aA
		q = aj
		r = aB
		s = 0
		goto a
	}
	c = c1
	goto j
k:
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	aC = e + 8
	c4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	bm = c4 + 68
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn + 1
	co = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c+24))) = co
	bo = 16
	*(*int64)(unsafe.Add(a, uint32(c+bo))) = co
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bn
	bp = c + 32
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	c6 = c5 & 192
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(c6)
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if c7&bo != 0 {
		goto aI
	}
	aD = aj
aJ:
	ak = aC
	aE = aD
	al = aD + 44
	goto l
aI:
	c8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = c8
	goto aJ
m:
	m.StepsLeft = b - 1
	da = Fn6676(m, al, 36)
	a = m.M
	b = m.StepsLeft
	bq = 1
	db = m.G1
	if db == bq {
		i = y
		j = I
		k = V
		l = P
		n = c
		o = f
		p = ak
		q = aE
		r = al
		s = bq
		goto a
	}
	d = da
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	dd = *(*int32)(unsafe.Add(a, uint32(ak)))
	br = dd + 68
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs + 1
	bt = d + 32
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	df = de & 192
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(df)
	cp = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d+24))) = cp
	*(*int64)(unsafe.Add(a, uint32(d+16))) = cp
	*(*int32)(unsafe.Add(a, uint32(d+12))) = bs
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	bu = *(*int32)(unsafe.Add(a, uint32(f+84)))
	dh = *(*int32)(unsafe.Add(a, uint32(bu+V<<2-4)))
	E = dh
	W = bu
	F = dg
	goto p
q:
	m.StepsLeft = b - 1
	Fn6720(m, e, I, z, 0, f)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		i = y
		j = I
		k = E
		l = P
		n = c
		o = f
		p = W
		q = d
		r = F
		s = 2
		goto a
	}
	goto r
s:
	bv = 0
	aF = bv
	am = base.B2i32(P == bv)
	goto t
u:
	if am != 0 {
		g = aF
		aN = am
		aO = W
		goto I
	}
	aG = 0
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	dm = base.B2i32(bw&16 == aG)
	if bw&16 == aG {
		goto aK
	}
	dn = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bx = dn
aL:
	an = bx + 44
	aH = dm
	goto v
aK:
	bx = aG
	goto aL
w:
	m.StepsLeft = b - 1
	dp = Fn6676(m, an, 36)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		i = y
		j = an
		k = E
		l = aH
		n = c
		o = f
		p = W
		q = d
		r = F
		s = 3
		goto a
	}
	B = dp
	goto x
y:
	*(*int64)(unsafe.Add(a, uint32(B))) = 1
	ds = *(*int32)(unsafe.Add(a, uint32(e+8)))
	by = ds + 68
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bz + 1
	cq = 4294967295
	*(*int64)(unsafe.Add(a, uint32(B+24))) = cq
	*(*int64)(unsafe.Add(a, uint32(B+16))) = cq
	*(*int32)(unsafe.Add(a, uint32(B+12))) = bz
	aI = B + 32
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	bA = dt & 192
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(bA)
	aJ = bA
	aK = aI
	goto z
A:
	bB = 0
	m.StepsLeft = b - 1
	dv = Fn6672(m, e, w, v, 18, bB, bB)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		i = y
		j = B
		k = E
		l = aJ
		n = c
		o = f
		p = aK
		q = d
		r = F
		s = 4
		goto a
	}
	X = dv
	goto B
C:
	aL = z + 12
	bC = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(X+8))) = bC
	*(*int32)(unsafe.Add(a, uint32(aL))) = X
	*(*int32)(unsafe.Add(a, uint32(bC+4))) = X
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = B
	ao = A + 48
	Y = aL
	goto D
E:
	bD = 1
	m.StepsLeft = b - 1
	dz = Fn6675(m, e, w, v, 82, bD, ao)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == bD {
		i = y
		j = B
		k = E
		l = ao
		n = c
		o = f
		p = Y
		q = d
		r = F
		s = 5
		goto a
	}
	Z = dz
	goto F
G:
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z+8))) = bE
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	*(*int32)(unsafe.Add(a, uint32(bE+4))) = Z
	aM = B + 28
	dC = *(*int32)(unsafe.Add(a, uint32(aM)))
	bF = dC + 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = bF
	bG = bF
	bH = aM
	goto H
J:
	bI = 0
	m.StepsLeft = b - 1
	dE = Fn6672(m, e, w, v, 18, bI, bI)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		i = y
		j = g
		k = E
		l = aN
		n = c
		o = f
		p = aO
		q = d
		r = F
		s = 6
		goto a
	}
	aa = dE
	goto K
L:
	aP = z + 12
	bJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aa+8))) = bJ
	*(*int32)(unsafe.Add(a, uint32(aP))) = aa
	*(*int32)(unsafe.Add(a, uint32(bJ+4))) = aa
	dH = base.B2i32(F&65535 == 134)
	if F&65535 == 134 {
		goto aM
	}
	bK = 1
aN:
	aQ = dH
	C = aP
	x = bK
	goto M
aM:
	bK = 9
	goto aN
N:
	bL = 1
	bM = 0
	m.StepsLeft = b - 1
	dJ = Fn6739(m, e, w, v, E, bL, bM, x, bM)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == bL {
		i = y
		j = g
		k = E
		l = aQ
		n = c
		o = f
		p = C
		q = d
		r = x
		s = 7
		goto a
	}
	J = dJ
	goto O
P:
	bN = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(J+8))) = bN
	*(*int32)(unsafe.Add(a, uint32(C))) = J
	bO = bN + 4
	*(*int32)(unsafe.Add(a, uint32(bO))) = J
	ap = bO
	goto Q
R:
	bP = dM
	goto S
T:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(h == 8) != 0 {
		goto aO
	}
	ab = J
aP:
	dQ = m.G1
	if dQ == 0 {
		goto aQ
	}
	bT = ap
aR:
	bU = bT
	aR = ab
	goto U
aO:
	bQ = 0
	m.StepsLeft = b - 1
	dO = Fn6672(m, e, w, v, 18, bQ, bQ)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		i = y
		j = g
		k = ap
		l = J
		n = c
		o = f
		p = C
		q = d
		r = x
		s = 8
		goto a
	}
	ab = dO
	goto aP
aQ:
	bR = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(ab+8))) = bR
	*(*int32)(unsafe.Add(a, uint32(C))) = ab
	bS = bR + 4
	*(*int32)(unsafe.Add(a, uint32(bS))) = ab
	bT = bS
	goto aR
V:
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = d
	if y != 0 {
		goto aS
	}
	bV = 21
aT:
	aq = bV
	ar = A + 32
	goto W
aS:
	bV = 15
	goto aT
X:
	bW = 1
	m.StepsLeft = b - 1
	dT = Fn6675(m, e, w, v, aq, bW, ar)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == bW {
		i = aq
		j = g
		k = ar
		l = aR
		n = c
		o = f
		p = C
		q = d
		r = x
		s = 9
		goto a
	}
	K = dT
	goto Y
Z:
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(K+8))) = aS
	*(*int32)(unsafe.Add(a, uint32(C))) = K
	*(*int32)(unsafe.Add(a, uint32(aS+4))) = K
	aT = d + 28
	dW = *(*int32)(unsafe.Add(a, uint32(aT)))
	bX = dW + 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = bX
	as = bX
	at = aS
	au = aT
	goto aa
ab:
	bY = dX
	goto ac
ad:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(h == 10) != 0 {
		goto aU
	}
	L = K
aV:
	d1 = m.G1
	if d1 == 0 {
		goto aW
	}
	av = as
	aw = at
	D = au
aX:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(h == 11) != 0 {
		goto aY
	}
aZ:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(h == 12) != 0 {
		goto a0
	}
	R = L
a1:
	d7 = m.G1
	if d7 == 0 {
		goto a2
	}
	ax = av
	aX = aw
a3:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(h == 13) != 0 {
		goto a4
	}
	S = R
a5:
	eb = m.G1
	if eb == 0 {
		goto a6
	}
	aZ = ax
	a0 = aX
	a1 = S
	a2 = D
	goto ae
aU:
	bZ = 0
	m.StepsLeft = b - 1
	dZ = Fn6672(m, e, w, v, 9, bZ, bZ)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		i = as
		j = g
		k = at
		l = K
		n = c
		o = f
		p = au
		q = d
		r = x
		s = 10
		goto a
	}
	L = dZ
	goto aV
aW:
	aU = z + 12
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = aV
	*(*int32)(unsafe.Add(a, uint32(aU))) = L
	b0 = aV + 4
	*(*int32)(unsafe.Add(a, uint32(b0))) = L
	av = b0
	aw = aV
	D = aU
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn6720(m, e, af, z, 0, f)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		i = av
		j = g
		k = aw
		l = L
		n = c
		o = f
		p = D
		q = d
		r = x
		s = 11
		goto a
	}
	goto aZ
a0:
	b1 = 0
	m.StepsLeft = b - 1
	d5 = Fn6672(m, e, w, v, 57, b1, b1)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		i = av
		j = g
		k = aw
		l = L
		n = c
		o = f
		p = D
		q = d
		r = x
		s = 12
		goto a
	}
	R = d5
	goto a1
a2:
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(R+8))) = aW
	*(*int32)(unsafe.Add(a, uint32(D))) = R
	*(*int32)(unsafe.Add(a, uint32(aW+4))) = R
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 3
	ax = A + 16
	aX = aW
	goto a3
a4:
	b2 = 1
	m.StepsLeft = b - 1
	d9 = Fn6675(m, e, w, v, 59, b2, ax)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == b2 {
		i = ax
		j = g
		k = aX
		l = R
		n = c
		o = f
		p = D
		q = d
		r = x
		s = 13
		goto a
	}
	S = d9
	goto a5
a6:
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(S+8))) = aY
	*(*int32)(unsafe.Add(a, uint32(D))) = S
	b3 = aY + 4
	*(*int32)(unsafe.Add(a, uint32(b3))) = S
	b4 = b3
	ac = aY
	a3 = S
	a4 = D
	goto ah
af:
	m.StepsLeft = b - 1
	Fn6720(m, e, af, z, 0, f)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		i = aZ
		j = g
		k = a0
		l = a1
		n = c
		o = f
		p = a2
		q = d
		r = x
		s = 14
		goto a
	}
	goto ag
ai:
	ef = *(*int32)(unsafe.Add(a, uint32(f+84)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef+ay<<2-4)))
	ad = eg
	goto aj
ak:
	b5 = 0
	m.StepsLeft = b - 1
	ei = Fn6739(m, e, w, v, ad, 3, b5, x, b5)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		i = ad
		j = g
		k = ac
		l = a3
		n = c
		o = f
		p = a4
		q = d
		r = x
		s = 15
		goto a
	}
	T = ei
	goto al
am:
	a5 = z + 12
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(T+8))) = a6
	*(*int32)(unsafe.Add(a, uint32(a5))) = T
	*(*int32)(unsafe.Add(a, uint32(a6+4))) = T
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	a7 = a6
	G = a5
	goto an
ao:
	b6 = 1
	m.StepsLeft = b - 1
	em = Fn6675(m, e, w, v, 23, b6, A)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == b6 {
		i = ad
		j = g
		k = ac
		l = a7
		n = c
		o = T
		p = G
		q = d
		r = x
		s = 16
		goto a
	}
	N = em
	goto ap
aq:
	b7 = 8
	b8 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(N+b7))) = b8
	b9 = 4
	*(*int32)(unsafe.Add(a, uint32(b8+b9))) = N
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	*(*int32)(unsafe.Add(a, uint32(d+b7))) = N
	a8 = c + 28
	ep = *(*int32)(unsafe.Add(a, uint32(a8)))
	ca = ep + 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ca
	*(*int32)(unsafe.Add(a, uint32(N+b9))) = d
	a9 = ca
	ba = a8
	goto ar
as:
	cb = eq
	goto at
au:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(h == 17) != 0 {
		goto a7
	}
	O = d
a8:
	eu = m.G1
	if eu == 0 {
		goto a9
	}
	ae = O
	goto av
a7:
	cc = 0
	m.StepsLeft = b - 1
	es = Fn6672(m, e, w, v, 57, cc, cc)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		i = a9
		j = g
		k = ac
		l = ba
		n = c
		o = N
		p = G
		q = d
		r = x
		s = 17
		goto a
	}
	O = es
	goto a8
a9:
	cd = 8
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(O+cd))) = bb
	ce = 4
	*(*int32)(unsafe.Add(a, uint32(bb+ce))) = O
	*(*int32)(unsafe.Add(a, uint32(c+cd))) = O
	*(*int32)(unsafe.Add(a, uint32(O+ce))) = c
	bc = c
	cg = bb
	ch = O
	goto ay
aw:
	*(*int32)(unsafe.Add(a, uint32(ae+4))) = c
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ae
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	if g == 0 {
		ci = c
		cj = G
		ck = ae
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = g
	*(*int32)(unsafe.Add(a, uint32(g+8))) = c
	cf = g
	goto ax
az:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = bc
	goto aA
aC:
	cl = 0
	m.StepsLeft = b - 1
	ey = Fn6672(m, e, w, v, 9, cl, cl)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		i = a9
		j = g
		k = ac
		l = ba
		n = ci
		o = N
		p = cj
		q = ck
		r = x
		s = 18
		goto a
	}
	U = ey
	goto aD
aE:
	cm = z + 12
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(U+8))) = cn
	*(*int32)(unsafe.Add(a, uint32(cm))) = U
	*(*int32)(unsafe.Add(a, uint32(cn+4))) = U
	if Q != 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(U+4))) = g
	*(*int32)(unsafe.Add(a, uint32(g+8))) = U
	*(*int32)(unsafe.Add(a, uint32(z+12))) = g
b:
	m.G0 = A - -64
	goto aF
}
func Fn6995(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g2, g3, g4, g5, g6, e, g7, g8, g9, ha, hb, hc, hd, he, hf int32
	var hg, hh, hi, hj, hk, hl, hm, n, bz, aT, al, P, Q, R, dY, dZ int32
	var S, am, T, U, V, W, X, hn, ho, hp, hq, hr, hs, ht, u, hu int32
	var hv, d0, an, g, hw, aU, d1, v, ao, ap, hx, d2, d3, hy, bA, hz int32
	var hA, aV, bB, aW, d4, d5, d6, d7, d8, aq, aX, d9, bC, bD, bE, bF int32
	var bG, ea, ar, bH, eb, bI, bJ, hB, ec, ed, as, aY, w, hC, ee, ef int32
	var j, eg, x, y, bK, eh, aZ, a0, a1, h, r, hD, ei, bL, ej, hE int32
	var hF, ek, i, a2, bM, el, em, en, bN, s, eo, hG, bO, ep, eq, er int32
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, hH, t, hI, hJ, hK, hL int32
	var hM, hN, eC, eD, bP, eE, hO, bQ, bR, eF, eG, a3, bS, bT, a4, eH int32
	var eI, eJ, eK, eL, bU, eM, eN, bV, eO, eP, bW, eQ, eR, hP, bX, a5 int32
	var Y, k, l, bY, hQ, Z, eS, bZ, hR, b0, b1, a6, eT, eU, b2, eV int32
	var eW, b3, b4, b5, eX, eY, eZ, b6, b7, b8, e0, e1, e2, e3, hS, e4 int32
	var hT, e5, hU, b9, o, a7, hV, e6, hW, hX, e7, hY, a8, e8, hZ, ca int32
	var cb, a9, e9, fa, cc, fb, fc, cd, ce, cf, fd, fe, ff, cg, ch, ci int32
	var fg, fh, fi, fj, h0, fk, h1, fl, h2, cj, ck, fm, h3, fn, h4, fo int32
	var fp, z, A, B, h5, aa, ab, ac, ad, ae, af, at, ag, ah, ai, h6 int32
	var ba, fq, fr, fs, h7, h8, ft, p, c, cl, cm, cn, bb, q, C, D int32
	var E, F, G, H, I, J, K, L, h9, fu, fv, ia, ib, ic, co, fw int32
	var fx, cp, fy, fz, fA, fB, cq, fC, fD, fE, fF, cr, id, ie, cs, ct int32
	var cu, cv, fG, cw, fH, fI, N, ig, ih, ii, ij, O, ik, fJ, au, il int32
	var cx, im, in, fK, cy, cz, cA, bc, av, io, fL, fM, fN, cB, ip, iq int32
	var ir, fO, bd, is, it, iu, iv, iw, fP, be, cC, cD, bf, bg, fQ, fR int32
	var ix, iy, iz, fS, cE, fT, iA, cF, fU, cG, fV, aj, fW, fX, iB, iC int32
	var iD, aw, ax, fY, fZ, f0, ay, f1, iE, f2, iF, f3, f4, iG, f5, iH int32
	var f6, iI, iJ, ak, f7, bh, f8, iK, f9, bi, ga, iL, gb, iM, gc, gd int32
	var ge, gf, gg, gh, cH, cI, cJ, cK, cL, cM, cN, cO, bj, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, iN, cX, cY, cZ, c0, bk, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, da, db, dc, iO, gi, iP, iQ, iR, iS, iT, gj, iU int32
	var iV, dd, gk, iW, iX, iY, iZ, i0, i1, i2, gl, i3, i4, bl, i5, de int32
	var df, i6, gm, i7, i8, i9, ja, jb, jc, jd, je, gn, jf, jg, jh, gp int32
	var ji, jj, dg, dh, di, bm, dj, dk, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, du, dv, jk, gq, jl, jm, jn, jo, jp, gr, jq, jr, dw, gs, js int32
	var jt, ju, jv, jw, jx, jy, gt, jz, jA, bn, jB, dx, dy, jC, gu, jD int32
	var jE, jF, jG, jH, jI, jJ, jK, gv, jL, jM, jN, jO, jP, dz, dA, dB int32
	var bo, dC, bp, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, jQ, gw int32
	var jR, jS, jT, jU, jV, gx, jW, jX, dO, gy, jY, jZ, j0, j1, j2, j3 int32
	var j4, gz, j5, j6, bq, j7, dP, dQ, j8, gA, j9, ka, kb, kc, kd, ke int32
	var kf, kg, gB, kh, ki, kj, kk, kl, gC, gD, gE, dR, gF, gG, gH, gI int32
	var br, gJ, gK, gL, gM, gN, gO, gP, gQ, km, kn, dS, ko, kp, kq, kr int32
	var ks, dT, kt, ku, kv, bs, dU, gR, kw, kx, ky, kz, kA, kB, kC, az int32
	var kD, kE, gS, kF, gT, dV, kG, kH, aA, kI, gU, gV, kJ, kK, gW, kL int32
	var bt, aB, kM, kN, kO, gX, kP, bu, kQ, kR, bv, kS, kT, kU, dW, kV int32
	var kW, kX, bw, bx, by, kY, kZ, k0, k1, k2, k3, dX, k4, k5, k6, k7 int32
	var k8, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, k9, la, lb, lc, ld, le, f, lf, lg, lh int32
	var gY, gZ, g0, g1, li int64
	d = 0
	g2 = m.G1
	if g2 == 2 {
		goto n
	}
	n = l0
	bz = d
	aT = d
	al = d
	P = d
	Q = d
	R = d
	dY = d
	dZ = d
	S = d
	am = d
	T = d
	U = d
	V = d
	W = d
	X = d
o:
	hn = m.G1
	if hn == 2 {
		goto p
	}
	u = d
q:
	hu = m.G1
	if hu == 0 {
		goto r
	}
	an = dY
	g = dZ
s:
	hw = m.G1
	if hw == 0 {
		goto t
	}
	v = bz
	ao = aT
	ap = an
u:
	hx = m.G1
	if hx == 0 {
		goto v
	}
	d5 = al
	d6 = P
	d7 = ap
	d8 = S
	aq = am
	aX = V
w:
	d9 = v
	bC = ao
	bD = d5
	bE = d6
	bF = Q
	bG = R
	ea = d7
	ar = d8
	bH = T
	eb = U
	bI = W
	bJ = X
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hB = m.G1
	if hB == 0 {
		goto y
	}
	as = d9
	aY = ea
	w = eb
z:
	hC = m.G1
	if hC == 0 {
		goto A
	}
	ef = bG
	j = aY
	eg = bH
	x = bI
	y = bJ
B:
	bK = as
	eh = bC
	aZ = bD
	a0 = bE
	a1 = bF
	h = ef
	r = eg
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = m.G1
	if hD == 0 {
		goto D
	}
	a5 = bK
	Y = eh
	k = aZ
	l = a0
	bY = a1
E:
	hQ = m.G1
	if hQ == 0 {
		goto F
	}
	o = a5
	a7 = bY
G:
	hV = m.G1
	e6 = 0
	if base.B2i32(hV == e6)|base.B2i32(u == e6) != 0 {
		goto H
	}
	e7 = a7
I:
	hY = m.G1
	if hY == 0 {
		goto J
	}
	fo = Y
	fp = e7
K:
	z = o
	A = fo
	B = fp
a:
	h5 = m.G1
	if h5 == 0 {
		goto L
	}
	aa = z
	ab = A
	ac = k
	ad = l
	ae = B
	af = h
	at = j
	ag = r
	ah = x
	ai = y
c:
	h6 = m.G1
	if h6 == 0 {
		goto M
	}
	fr = at
	fs = ar
N:
	h7 = m.G1
	if h7 == 0 {
		goto O
	}
	ft = aa
P:
	p = n
	c = ft
	cl = ab
	cm = ac
	cn = ad
	bb = ae
	q = af
	C = fr
	D = g
	E = fs
	F = u
	G = aq
	H = ag
	I = w
	J = aX
	K = ah
	L = ai
g:
	h9 = m.G1
	if h9 == 0 {
		goto Q
	}
	gd = cl
	ge = cm
	gf = cn
	gg = bb
	gh = q
R:
	cH = p
	cI = c
	cJ = gd
	cK = ge
	cL = gf
	cM = gg
	cN = gh
	cO = C
	bj = D
	cP = E
	cQ = F
	cR = G
	cS = H
	cT = I
	cU = J
	cV = K
	cW = L
h:
	iN = m.G1
	if iN == 0 {
		goto S
	}
	cX = cH
	cY = cI
	cZ = cJ
	c0 = cK
	bk = cL
	c1 = cM
	c2 = cN
	c3 = cO
	c4 = bj
	c5 = cP
	c6 = cQ
	c7 = cR
	c8 = cS
	c9 = cT
	da = cU
	db = cV
	dc = cW
T:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(c6 == 1) != 0 {
		goto U
	}
V:
	jj = m.G1
	if jj == 0 {
		goto W
	}
	dg = cX
	dh = cY
	di = cZ
	bm = c0
	dj = bk
	dk = c1
	dl = c2
	dm = c3
	dn = c4
	do = c5
	dp = c6
	dq = c7
	dr = c8
	ds = c9
	dt = da
	du = db
	dv = dc
X:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(dp == 2) != 0 {
		goto Y
	}
Z:
	jP = m.G1
	if jP == 0 {
		goto aa
	}
	dz = dg
	dA = dh
	dB = di
	bo = bm
	dC = dj
	bp = dk
	dD = dl
	dE = dm
	dF = dn
	dG = do
	dH = dp
	dI = dq
	dJ = dr
	dK = ds
	dL = dt
	dM = du
	dN = dv
ab:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(dH == 3) != 0 {
		goto ac
	}
ad:
	kl = m.G1
	if kl == 0 {
		goto ae
	}
	gC = dz
	gD = dA
	gE = dB
	dR = bo
	gF = dC
	gG = bp
	gH = dD
	gI = dE
	br = dF
	gJ = dG
	gK = dH
	gL = dI
	gM = dJ
	gN = dK
	gO = dL
	gP = dM
	gQ = dN
af:
	km = m.G1
	if km == 0 {
		goto ag
	}
ah:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(gK == 4) != 0 {
		goto ai
	}
aj:
	k8 = m.G1
	if k8 == 0 {
		goto ak
	}
	m.StepsLeft = b
	return
n:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + -64
	g6 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(e)))
	g8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(e)+16))
	hb = *(*int32)(unsafe.Add(a, uint32(e)+20))
	hc = *(*int32)(unsafe.Add(a, uint32(e)+28))
	hd = *(*int32)(unsafe.Add(a, uint32(e)+32))
	he = *(*int32)(unsafe.Add(a, uint32(e)+36))
	hf = *(*int32)(unsafe.Add(a, uint32(e)+40))
	hg = *(*int32)(unsafe.Add(a, uint32(e)+44))
	hh = *(*int32)(unsafe.Add(a, uint32(e)+48))
	hi = *(*int32)(unsafe.Add(a, uint32(e)+52))
	hj = *(*int32)(unsafe.Add(a, uint32(e)+56))
	hk = *(*int32)(unsafe.Add(a, uint32(e)+60))
	hl = *(*int32)(unsafe.Add(a, uint32(e)+24))
	hm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = g7
	bz = hm
	aT = g8
	al = g9
	P = ha
	Q = hb
	R = hc
	dY = hl
	dZ = hd
	S = he
	am = hf
	T = hg
	U = hh
	V = hi
	W = hj
	X = hk
	goto o
b:
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(la))) = aS
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + 4
	le = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aH
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aJ
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aI
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aK
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aL
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aM
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = aN
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aO
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = aP
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = aQ
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = aR
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh - -64
	m.StepsLeft = b
	return
p:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	u = ht
	goto q
r:
	hv = m.G0
	d0 = hv - 16
	m.G0 = d0
	an = base.B2i32(n == 0)
	g = d0
	goto s
t:
	if an != 0 {
		cH = n
		cI = bz
		cJ = aT
		cK = al
		cL = P
		cM = Q
		cN = R
		cO = an
		bj = g
		cP = S
		cQ = u
		cR = am
		cS = T
		cT = U
		cU = V
		cV = W
		cW = X
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if aU == 0 {
		cH = n
		cI = aU
		cJ = aT
		cK = al
		cL = P
		cM = Q
		cN = R
		cO = an
		bj = g
		cP = S
		cQ = u
		cR = am
		cS = T
		cT = U
		cU = V
		cV = W
		cW = X
		goto h
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aU+72)))
	v = aU
	ao = d1
	ap = base.B2i32(d1 == 0)
	goto u
v:
	if ap != 0 {
		p = n
		c = v
		cl = ao
		cm = al
		cn = P
		bb = Q
		q = R
		C = ap
		D = g
		E = S
		F = u
		G = am
		H = T
		I = U
		J = V
		K = W
		L = X
		goto g
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(v+86))))
	if d2&128 == 0 {
		goto al
	}
	bA = *(*int32)(unsafe.Add(a, uint32(v+80)))
	hz = *(*int32)(unsafe.Add(a, uint32(bA+32)))
	hA = *(*int32)(unsafe.Add(a, uint32(bA+28)))
	aV = hz
	bB = bA
	aW = hA
am:
	if aW == 0 {
		p = n
		c = v
		cl = ao
		cm = aV
		cn = bB
		bb = Q
		q = R
		C = ap
		D = g
		E = S
		F = u
		G = aW
		H = T
		I = U
		J = V
		K = W
		L = X
		goto g
	}
	d4 = aV << 3
	d5 = aV
	d6 = bB
	d7 = d4
	d8 = 0
	aq = aW
	aX = ao + d4
	goto w
al:
	d3 = 127
	hy = *(*int32)(unsafe.Add(a, uint32(v+88)))
	aV = int32(uint32(hy)>>13) & d3
	bB = P
	aW = int32(uint32(d2)>>8) & d3
	goto am
y:
	ec = aX + ar<<3
	ed = *(*int32)(unsafe.Add(a, uint32(ec+4)))
	as = ed
	aY = base.B2i32(ed == 0)
	w = ec
	goto z
A:
	if aY != 0 {
		aa = as
		ab = bC
		ac = bD
		ad = bE
		ae = bF
		af = bG
		at = aY
		ag = bH
		ah = bI
		ai = bJ
		goto c
	}
	ee = int32(uint32(as) >> 2)
	ef = 0
	j = ee
	eg = 7
	x = as & 1
	y = ee * 12
	goto B
D:
	if x != 0 {
		goto an
	}
	bL = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bL
	ej = bL + 20
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(bL+16))))
	if hE&1 != 0 {
		goto ao
	}
	hF = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = hF
ap:
	i = ek + 8
	a2 = y + i
	bM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if bM == 0 {
		goto aq
	}
	el = 1
	em = bM
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = el + 1
	bN = *(*int32)(unsafe.Add(a, uint32(em*12+i)))
	if bN != 0 {
		el = en
		em = bN
		goto ar
	}
	s = en
	eo = bN
as:
	hG = base.B2i32(uint32(s) <= uint32(h))
	if uint32(s) <= uint32(h) {
		aa = i
		ab = s
		ac = eo
		ad = a2
		ae = hG
		af = h
		at = j
		ag = r
		ah = x
		ai = y
		goto c
	}
	bO = s - 1
	if uint32(bO) <= uint32(h) {
		bP = j
		goto i
	}
	if (h^-1+s)&7 != 0 {
		goto at
	}
	ex = bO
	ey = a2
	ez = j
au:
	if uint32(s-h-2) < 7 {
		bP = ez
		goto i
	}
	eA = ex
	eB = ey
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hH = *(*int32)(unsafe.Add(a, uint32(eB)))
	t = 12
	hI = *(*int32)(unsafe.Add(a, uint32(i+hH*t)))
	hJ = *(*int32)(unsafe.Add(a, uint32(i+hI*t)))
	hK = *(*int32)(unsafe.Add(a, uint32(i+hJ*t)))
	hL = *(*int32)(unsafe.Add(a, uint32(i+hK*t)))
	hM = *(*int32)(unsafe.Add(a, uint32(i+hL*t)))
	hN = *(*int32)(unsafe.Add(a, uint32(i+hM*t)))
	eC = *(*int32)(unsafe.Add(a, uint32(i+hN*t)))
	eD = eA - 8
	if uint32(h) < uint32(eD) {
		eA = eD
		eB = i + eC*t
		goto av
	}
	bP = eC
i:
	eE = 12
	hO = *(*int32)(unsafe.Add(a, uint32(i+bP*eE+4)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + eE
	bQ = hO
aw:
	bR = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	eF = bR + 720
	eG = bQ & 1
	a3 = eG | bQ<<3 | 10
	bS = 0
	bT = *(*int32)(unsafe.Add(a, uint32(eF)))
	if bT <= bS {
		bX = bS
		goto j
	}
	if 174 < uint32(a3) {
		goto ax
	}
	a4 = a3
ay:
	eH = *(*int32)(unsafe.Add(a, uint32(bR+732)))
	eI = 2
	eJ = eH + bT<<(uint(eI)%32)
	eK = 1
	eL = bT - eK
	bU = a4 & eL
	eM = *(*int32)(unsafe.Add(a, uint32(eJ+bU<<(uint(eI)%32))))
	if a4 != int32(uint32(eM)>>(uint(eK)%32)) {
		goto az
	}
	eR = bU
aA:
	hP = *(*int32)(unsafe.Add(a, uint32(eH+eR<<2)))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = hP
	bX = 1
j:
	a5 = base.B2i32(bX == 0)
	Y = bR
	k = a3
	l = eF
	bY = eG
	goto E
an:
	ei = base.B2i32(j == 0)
	if j == 0 {
		aa = bK
		ab = ei
		ac = aZ
		ad = a0
		ae = a1
		af = h
		at = j
		ag = r
		ah = x
		ai = y
		goto c
	}
	if h != 0 {
		aa = j
		ab = ei
		ac = aZ
		ad = a0
		ae = a1
		af = h
		at = j
		ag = r
		ah = x
		ai = y
		goto c
	}
	bQ = j
	goto aw
ao:
	ek = ej
	goto ap
aq:
	s = 1
	eo = bM
	goto as
at:
	ep = (s + r) & 7
	eq = bO
	er = a2
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = 1
	et = eq - es
	eu = *(*int32)(unsafe.Add(a, uint32(er)))
	ev = eu*12 + i
	ew = ep - es
	if ew != 0 {
		ep = ew
		eq = et
		er = ev
		goto aB
	}
	ex = et
	ey = ev
	ez = eu
	goto au
ax:
	a4 = int32(uint32(a3) >> 4)
	goto ay
az:
	eN = bU
	bV = 1
	eO = eM
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eO&1 == 0 {
		bX = bS
		goto j
	}
	eP = 1
	bW = (eN + bV) & eL
	eQ = *(*int32)(unsafe.Add(a, uint32(eJ+bW<<2)))
	if a4 != int32(uint32(eQ)>>(uint(eP)%32)) {
		eN = bW
		bV = bV + eP
		eO = eQ
		goto aC
	}
	eR = bW
	goto aA
F:
	if a5 != 0 {
		z = a5
		A = Y
		B = bY
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eS = 0
	bZ = base.B2i32(Z&1 == eS)
	if bZ != eS {
		o = Z
		a7 = g + 8
		goto G
	}
	hR = base.B2i32(w != Z&-2)
	if w != Z&-2 {
		z = Z
		A = hR
		B = bZ
		goto a
	}
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if b1 <= b0 {
		b9 = b0
		goto k
	}
	if 174 < uint32(k) {
		goto aD
	}
	a6 = k
aE:
	eT = *(*int32)(unsafe.Add(a, uint32(l+12)))
	eU = 2
	b2 = eT + b1<<(uint(eU)%32)
	eV = 1
	eW = b1 - eV
	b3 = a6 & eW
	b4 = *(*int32)(unsafe.Add(a, uint32(b2+b3<<(uint(eU)%32))))
	if a6 != int32(uint32(b4)>>(uint(eV)%32)) {
		goto aF
	}
	b8 = b3
	e0 = b4
aG:
	e1 = b2 + b8<<2
	e2 = 1
	if e0&e2 == 0 {
		goto aH
	}
aI:
	e4 = l + 4
	hT = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = 1
	*(*int32)(unsafe.Add(a, uint32(e4))) = hT - e5
	*(*int32)(unsafe.Add(a, uint32(eT+b8<<2))) = 0
	hU = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = hU & e5
	b9 = e2
k:
	z = Z
	A = b9
	B = bZ
	goto a
aD:
	a6 = int32(uint32(k) >> 4)
	goto aE
aF:
	b5 = 1
	eX = b3
	eY = b4
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eY&1 == 0 {
		b9 = b0
		goto k
	}
	eZ = 1
	b6 = (b5 + eX) & eW
	b7 = *(*int32)(unsafe.Add(a, uint32(b2+b6<<2)))
	if a6 != int32(uint32(b7)>>(uint(eZ)%32)) {
		b5 = b5 + eZ
		eX = b6
		eY = b7
		goto aJ
	}
	b8 = b6
	e0 = b7
	goto aG
aH:
	e3 = l + 8
	hS = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = hS - 1
	goto aI
H:
	m.StepsLeft = b - 1
	hW = Fn9374(m, o, a7)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		aC = n
		aD = o
		aE = Y
		aF = k
		aG = l
		aH = a7
		aI = h
		aJ = j
		aK = g
		aL = ar
		aM = aq
		aN = r
		aO = w
		aP = aX
		aQ = x
		aR = y
		aS = 0
		goto b
	}
	e7 = hW
	goto I
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if a8 != 0 {
		z = o
		A = Y
		B = a8
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(Y+736)))
	hZ = base.B2i32(k == e8)
	if k == e8 {
		z = o
		A = hZ
		B = a8
		goto a
	}
	ca = 0
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	if cb <= ca {
		cj = ca
		goto l
	}
	if 174 < uint32(k) {
		goto aK
	}
	a9 = k
aL:
	e9 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	fa = 2
	cc = e9 + cb<<(uint(fa)%32)
	fb = 1
	fc = cb - fb
	cd = a9 & fc
	ce = *(*int32)(unsafe.Add(a, uint32(cc+cd<<(uint(fa)%32))))
	if a9 != int32(uint32(ce)>>(uint(fb)%32)) {
		goto aM
	}
	ci = cd
	fg = ce
aN:
	fh = cc + ci<<2
	fi = 1
	if fg&fi == 0 {
		goto aO
	}
aP:
	fk = l + 4
	h1 = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = 1
	*(*int32)(unsafe.Add(a, uint32(fk))) = h1 - fl
	*(*int32)(unsafe.Add(a, uint32(e9+ci<<2))) = 0
	h2 = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = h2 & fl
	cj = fi
l:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	fm = int32(8) << (uint(ck) % 32)
	if 5 <= uint32(ck) {
		goto aQ
	}
	fn = fm
aR:
	h4 = *(*int32)(unsafe.Add(a, uint32(o+20)))
	m.StepsLeft = b - 1
	Fn5740(m, h4, fn)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5740(m, o, 24)
	a = m.M
	b = m.StepsLeft
	fo = cj
	fp = a8
	goto K
aK:
	a9 = int32(uint32(k) >> 4)
	goto aL
aM:
	cf = 1
	fd = cd
	fe = ce
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fe&1 == 0 {
		cj = ca
		goto l
	}
	ff = 1
	cg = (cf + fd) & fc
	ch = *(*int32)(unsafe.Add(a, uint32(cc+cg<<2)))
	if a9 != int32(uint32(ch)>>(uint(ff)%32)) {
		cf = cf + ff
		fd = cg
		fe = ch
		goto aS
	}
	ci = cg
	fg = ch
	goto aN
aO:
	fj = l + 8
	h0 = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = h0 - 1
	goto aP
aQ:
	h3 = *(*int32)(unsafe.Add(a, uint32(ck<<3)+uint32(_consts[38])))
	fn = int32(int64(h3<<2) + int64(fm))
	goto aR
L:
	bK = z
	eh = A
	aZ = k
	a0 = l
	a1 = B
	h = h + 1
	r = r + 7
	goto C
M:
	ba = ar + 1
	fq = base.B2i32(aq != ba)
	if aq != ba {
		d9 = aa
		bC = ab
		bD = ac
		bE = ad
		bF = ae
		bG = af
		ea = fq
		ar = ba
		bH = ag
		eb = w
		bI = ah
		bJ = ai
		goto x
	}
	fr = fq
	fs = ba
	goto N
O:
	h8 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	ft = h8
	goto P
Q:
	fu = *(*int32)(unsafe.Add(a, uint32(c)))
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(c+86))))
	if fv&128 == 0 {
		goto aT
	}
	ib = *(*int32)(unsafe.Add(a, uint32(c+80)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib+24)))
	co = ic
aU:
	if fu != 0 {
		goto aV
	}
	cr = bb
aW:
	id = int32(*(*int8)(unsafe.Add(a, uint32(c+84))))
	if id < 0 {
		goto aX
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+60)))
	if N == 0 {
		bc = cr
		av = q
		goto e
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(c+86))))
	if ig&128 == 0 {
		goto aY
	}
	ii = *(*int32)(unsafe.Add(a, uint32(c+80)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii+24)))
	O = ij
aZ:
	ik = base.I32_div_s(O+8, int32(9))
	fJ = base.B2i32(O < 54)
	if O < 54 {
		goto a0
	}
	au = 6
a1:
	if 536870912 <= uint32(au) {
		cX = p
		cY = c
		cZ = N
		c0 = O
		bk = au
		c1 = fJ
		c2 = q
		c3 = C
		c4 = D
		c5 = E
		c6 = F
		c7 = G
		c8 = H
		c9 = I
		da = J
		db = K
		dc = L
		goto T
	}
	il = base.I32_div_s(O+457, int32(512))
	if O < 54 {
		goto a2
	}
	cx = il
a3:
	g0 = base.I64_extend_i32_u(cx) * 80
	if base.I32_wrap_i64(int64(uint64(g0)>>32)) != 0 {
		dg = p
		dh = c
		di = N
		bm = cx
		dj = au
		dk = fJ
		dl = q
		dm = C
		dn = D
		do = E
		dp = F
		dq = G
		dr = H
		ds = I
		dt = J
		du = K
		dv = L
		goto X
	}
	im = *(*int32)(unsafe.Add(a, uint32(N+4)))
	in = *(*int32)(unsafe.Add(a, uint32(N)))
	fK = 3
	cy = (im + in<<(uint(fK)%32) + 15) & -8
	cz = base.I32_wrap_i64(g0) + au<<(uint(fK)%32)
	cA = cz + cy
	if uint32(cA) < uint32(cy) {
		dz = p
		dA = c
		dB = N
		bo = cy
		dC = cA
		bp = cz
		dD = q
		dE = C
		dF = D
		dG = E
		dH = F
		dI = G
		dJ = H
		dK = I
		dL = J
		dM = K
		dN = L
		goto ab
	}
	m.StepsLeft = b - 1
	Fn5740(m, N, cA)
	a = m.M
	b = m.StepsLeft
	bc = cz
	av = q
e:
	io = *(*int32)(unsafe.Add(a, uint32(c+72)))
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(c+86))))
	if fL&128 == 0 {
		goto a4
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c+80)))
	ip = *(*int32)(unsafe.Add(a, uint32(cB+28)))
	iq = *(*int32)(unsafe.Add(a, uint32(cB+32)))
	ir = *(*int32)(unsafe.Add(a, uint32(cB+36)))
	fO = ip + iq
	bd = ir
a5:
	m.StepsLeft = b - 1
	Fn5740(m, io, bd<<2+fO<<3)
	a = m.M
	b = m.StepsLeft
	is = *(*int32)(unsafe.Add(a, uint32(c+76)))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(c+86))))
	if it&128 == 0 {
		goto a6
	}
	iv = *(*int32)(unsafe.Add(a, uint32(c+80)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv+40)))
	fP = iw
a7:
	m.StepsLeft = b - 1
	Fn5740(m, is, fP<<3)
	a = m.M
	b = m.StepsLeft
	be = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if be != 0 {
		goto a8
	}
a9:
	cD = *(*int32)(unsafe.Add(a, uint32(p+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(cD+80)))
	if bf == 0 {
		cE = bd
		goto m
	}
	bg = bf + 16
	fQ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if fQ == 0 {
		cE = bg
		goto m
	}
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(bg))) = fR
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(cD+86))))
	if ix&128 == fR {
		goto ba
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bf+24)))
	fS = iz
bb:
	m.StepsLeft = b - 1
	Fn5740(m, fQ, fS<<2)
	a = m.M
	b = m.StepsLeft
	cE = bg
m:
	fT = *(*int32)(unsafe.Add(a, uint32(c+80)))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(c+86))))
	if iA&128 != 0 {
		goto bc
	}
	if fT == 0 {
		fU = bf
		goto bd
	}
	cF = 24
be:
	m.StepsLeft = b - 1
	Fn5740(m, fT, cF)
	a = m.M
	b = m.StepsLeft
	fU = cF
bd:
	cG = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if cG != 27749948 {
		goto bf
	}
	fY = fU
	fZ = cE
	f0 = av
bg:
	li = *(*int64)(unsafe.Add(a, uint32(c+16)))
	ay = base.I32_wrap_i64(li)
	if ay&1 == 0 {
		goto bh
	}
	f4 = cG
bi:
	iG = *(*int32)(unsafe.Add(a, uint32(c+8)))
	f5 = iG + 3
	if 20 <= uint32(f5) {
		goto bj
	}
bk:
	f6 = 0
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if iI&16 != 0 {
		goto bl
	}
	ak = f6
bm:
	if ak != 0 {
		goto bn
	}
bo:
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(c+86))))
	if iM&32 != 0 {
		goto bp
	}
	gc = 104
bq:
	m.StepsLeft = b - 1
	Fn5740(m, c, gc)
	a = m.M
	b = m.StepsLeft
	gd = f6
	ge = fY
	gf = fZ
	gg = f4
	gh = f0
	goto R
aT:
	ia = *(*int32)(unsafe.Add(a, uint32(c+88)))
	co = ia & 8191
	goto aU
aV:
	fw = fv & 64
	gY = *(*int64)(unsafe.Add(a, uint32(c+16)))
	fx = base.I32_wrap_i64(gY)
	if fx&1 == 0 {
		goto br
	}
	gZ = int64(uint64(gY) >> 56)
	fA = base.I32_wrap_i64(gZ)
	if gZ == 0 {
		goto bs
	}
	fB = fA ^ -1
bt:
	cq = fA
	fC = fB
bu:
	if fw != 0 {
		goto bv
	}
	fD = 0
bw:
	fE = 0
	if fE < cq {
		goto bx
	}
	fF = fE
by:
	m.StepsLeft = b - 1
	Fn5740(m, fu+fC<<2, (co+fD+fF)<<2)
	a = m.M
	b = m.StepsLeft
	cr = fw
	goto aW
br:
	cp = *(*int32)(unsafe.Add(a, uint32(fx+12)))
	fy = 0
	if fy < cp {
		goto bz
	}
	fz = fy
bA:
	cq = cp
	fC = fz
	goto bu
bz:
	fz = cp ^ -1
	goto bA
bs:
	fB = 0
	goto bt
bv:
	fD = int32(uint32(co+31) >> 5)
	goto bw
bx:
	fF = cq + 1
	goto by
aX:
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(c+86))))
	if ie&30 != 0 {
		bc = cr
		av = q
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c+60)))
	ct = 0
	cu = ct
	cv = ct
	fG = ct
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = int32(*(*int8)(unsafe.Add(a, uint32(cu+cs))))
	fH = int32(int64(fG) | int64(cw&127<<(uint(cv)%32)))
	fI = cu + 1
	if cw < 0 {
		cu = fI
		cv = cv + 7
		fG = fH
		goto bB
	}
	m.StepsLeft = b - 1
	Fn5740(m, cs, fI+fH)
	a = m.M
	b = m.StepsLeft
	bc = cw
	av = cs
	goto e
aY:
	ih = *(*int32)(unsafe.Add(a, uint32(c+88)))
	O = ih & 8191
	goto aZ
a0:
	au = ik
	goto a1
a2:
	cx = 0
	goto a3
a4:
	fM = *(*int32)(unsafe.Add(a, uint32(c+88)))
	fN = 127
	fO = int32(uint32(fM)>>13)&fN + int32(uint32(fL)>>8)&fN
	bd = int32(uint32(fM)>>20) & 7
	goto a5
a6:
	iu = *(*int32)(unsafe.Add(a, uint32(c+88)))
	fP = int32(uint32(iu) >> 23)
	goto a7
a8:
	cC = *(*int32)(unsafe.Add(a, uint32(be)))
	if 89478486 <= cC {
		gC = p
		gD = c
		gE = be
		dR = cC
		gF = bd
		gG = bc
		gH = av
		gI = C
		br = D
		gJ = E
		gK = F
		gL = G
		gM = H
		gN = I
		gO = J
		gP = K
		gQ = L
		goto af
	}
	m.StepsLeft = b - 1
	Fn5740(m, be, cC*24|4)
	a = m.M
	b = m.StepsLeft
	goto a9
ba:
	iy = *(*int32)(unsafe.Add(a, uint32(cD+88)))
	fS = iy & 8191
	goto bb
bc:
	cF = 44
	goto be
bf:
	fV = *(*int32)(unsafe.Add(a, uint32(c+8)))
	g1 = *(*int64)(unsafe.Add(a, uint32(c+16)))
	aj = base.I32_wrap_i64(g1)
	if aj&1 == 0 {
		goto bC
	}
	aw = base.I32_wrap_i64(int64(uint64(g1)>>48)) & 255
	ax = int32(uint32(aj)>>1) & 127
f:
	m.StepsLeft = b - 1
	Fn5740(m, cG, (aw+fV-ax)<<2)
	a = m.M
	b = m.StepsLeft
	fY = ax
	fZ = aw
	f0 = fV
	goto bg
bD:
	fX = 0
	iB = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if iB&48 == fX {
		aw = fW
		ax = fX
		goto f
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aj+24)))
	iD = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	aw = iC
	ax = iD
	goto f
bC:
	fW = 0
	if aj != -24 {
		goto bD
	}
	aw = fW
	ax = 0
	goto f
bh:
	f1 = 24
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	if iE&48 != 0 {
		goto bE
	}
	f2 = f1
bF:
	iF = base.B2i32(ay == -24)
	if ay == -24 {
		goto bG
	}
	f3 = f2
bH:
	m.StepsLeft = b - 1
	Fn5740(m, ay, f3)
	a = m.M
	b = m.StepsLeft
	f4 = iF
	goto bi
bE:
	f2 = 40
	goto bF
bG:
	f3 = f1
	goto bH
bj:
	iH = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	m.StepsLeft = b - 1
	Fn5740(m, iH, int32(uint32(f5)>>2))
	a = m.M
	b = m.StepsLeft
	goto bk
bl:
	iJ = *(*int32)(unsafe.Add(a, uint32(p+8)))
	ak = iJ
	goto bm
bn:
	f7 = *(*int32)(unsafe.Add(a, uint32(ak+40)))
	if f7 != 0 {
		goto bI
	}
bJ:
	f9 = *(*int32)(unsafe.Add(a, uint32(ak+48)))
	if f9 != 0 {
		goto bK
	}
bL:
	gb = *(*int32)(unsafe.Add(a, uint32(ak+104)))
	if gb != 0 {
		goto bM
	}
bN:
	m.StepsLeft = b - 1
	Fn5740(m, ak, 120)
	a = m.M
	b = m.StepsLeft
	goto bo
bI:
	bh = f7
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bh)))
	iK = *(*int32)(unsafe.Add(a, uint32(bh+8)))
	m.StepsLeft = b - 1
	Fn5740(m, bh, iK+12)
	a = m.M
	b = m.StepsLeft
	if f8 != 0 {
		bh = f8
		goto bO
	}
	goto bJ
bK:
	bi = f9
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bi)))
	iL = *(*int32)(unsafe.Add(a, uint32(bi+8)))
	m.StepsLeft = b - 1
	Fn5740(m, bi, iL+12)
	a = m.M
	b = m.StepsLeft
	if ga != 0 {
		bi = ga
		goto bP
	}
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn9923(m, gb)
	a = m.M
	b = m.StepsLeft
	goto bN
bp:
	gc = 112
	goto bq
S:
	m.G0 = bj + 16
	m.StepsLeft = b
	return
U:
	gi = 0
	iP = m.G1
	if iP == 2 {
		goto bQ
	}
	dd = bk
	gk = gi
bR:
	iW = m.G1
	if iW == 2 {
		goto bS
	}
	gl = gi
bT:
	i3 = m.G1
	if i3 == 0 {
		goto bU
	}
	de = dd
	df = gk
bV:
	i6 = m.G1
	gm = 0
	if base.B2i32(i6 == gm)|base.B2i32(gl == gm) != 0 {
		goto bW
	}
bX:
	i8 = m.G1
	if i8 == 0 {
		goto bY
	}
bZ:
	gp = 1
	ji = m.G1
	if ji == gp {
		aC = cX
		aD = cY
		aE = cZ
		aF = c0
		aG = bk
		aH = c1
		aI = c2
		aJ = c3
		aK = c4
		aL = c5
		aM = c7
		aN = c8
		aO = c9
		aP = da
		aQ = db
		aR = dc
		aS = gp
		goto b
	}
	goto V
bQ:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 8
	iT = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(iT)))
	iU = *(*int32)(unsafe.Add(a, uint32(gj)))
	iV = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	dd = iU
	gk = iV
	goto bR
b0:
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = 0
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 4
	je = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = de
	*(*int32)(unsafe.Add(a, uint32(gn)+4)) = df
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 8
	goto bZ
bS:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 4
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	gl = i2
	goto bT
bU:
	i4 = m.G0
	bl = i4 - 16
	m.G0 = bl
	*(*int32)(unsafe.Add(a, uint32(bl))) = dd
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = 8
	i5 = *(*int32)(unsafe.Add(a, _consts[5]))
	de = i5
	df = bl
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn4979(m, de, 25349411, df)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		goto b0
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	gq = 0
	jl = m.G1
	if jl == 2 {
		goto b1
	}
	dw = bm
	gs = gq
b2:
	js = m.G1
	if js == 2 {
		goto b3
	}
	gt = gq
b4:
	jz = m.G1
	if jz == 0 {
		goto b5
	}
	dx = dw
	dy = gs
b6:
	jC = m.G1
	gu = 0
	if base.B2i32(jC == gu)|base.B2i32(gt == gu) != 0 {
		goto b7
	}
b8:
	jE = m.G1
	if jE == 0 {
		goto b9
	}
ca:
	jO = m.G1
	if jO == 1 {
		aC = dg
		aD = dh
		aE = di
		aF = bm
		aG = dj
		aH = dk
		aI = dl
		aJ = dm
		aK = dn
		aL = do
		aM = dq
		aN = dr
		aO = ds
		aP = dt
		aQ = du
		aR = dv
		aS = 2
		goto b
	}
	goto Z
b1:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 8
	jp = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(jp)))
	jq = *(*int32)(unsafe.Add(a, uint32(gr)))
	jr = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	dw = jq
	gs = jr
	goto b2
cb:
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = 0
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 4
	jK = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = dx
	*(*int32)(unsafe.Add(a, uint32(gv)+4)) = dy
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 8
	goto ca
b3:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 4
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	gt = jy
	goto b4
b5:
	jA = m.G0
	bn = jA - 16
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(bn))) = dw
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = 80
	jB = *(*int32)(unsafe.Add(a, _consts[5]))
	dx = jB
	dy = bn
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn4979(m, dx, 25349411, dy)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		goto cb
	}
	goto b8
b9:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	gw = 0
	jR = m.G1
	if jR == 2 {
		goto cc
	}
	dO = bo
	gy = gw
cd:
	jY = m.G1
	if jY == 2 {
		goto ce
	}
	gz = gw
cf:
	j5 = m.G1
	if j5 == 0 {
		goto cg
	}
	dP = dO
	dQ = gy
ch:
	j8 = m.G1
	gA = 0
	if base.B2i32(j8 == gA)|base.B2i32(gz == gA) != 0 {
		goto ci
	}
cj:
	ka = m.G1
	if ka == 0 {
		goto ck
	}
cl:
	kk = m.G1
	if kk == 1 {
		aC = dz
		aD = dA
		aE = dB
		aF = bo
		aG = dC
		aH = bp
		aI = dD
		aJ = dE
		aK = dF
		aL = dG
		aM = dI
		aN = dJ
		aO = dK
		aP = dL
		aQ = dM
		aR = dN
		aS = 3
		goto b
	}
	goto ad
cc:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 8
	jV = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(jV)))
	jW = *(*int32)(unsafe.Add(a, uint32(gx)))
	jX = *(*int32)(unsafe.Add(a, uint32(gx)+4))
	dO = jW
	gy = jX
	goto cd
cm:
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = 0
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 4
	kg = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = dP
	*(*int32)(unsafe.Add(a, uint32(gB)+4)) = dQ
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 8
	goto cl
ce:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 4
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	gz = j4
	goto cf
cg:
	j6 = m.G0
	bq = j6 - 16
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(bq))) = dO
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = bp
	j7 = *(*int32)(unsafe.Add(a, _consts[5]))
	dP = j7
	dQ = bq
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn4979(m, dP, 25349367, dQ)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		goto cm
	}
	goto cj
ck:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(br))) = dR
	goto ah
ai:
	dS = 0
	ko = m.G1
	if ko == 2 {
		goto cn
	}
	bs = 25296795
	dU = br
	gR = dS
co:
	kw = m.G1
	if kw == 2 {
		goto cp
	}
	az = dS
cq:
	kD = m.G1
	if kD == 0 {
		goto cr
	}
	gT = dS
	dV = gR
cs:
	kG = m.G1
	if kG == 0 {
		goto ct
	}
	aA = dU
cu:
	kI = m.G1
	gU = 0
	if base.B2i32(kI == gU)|base.B2i32(az == gU) != 0 {
		goto cv
	}
	gW = bs
cw:
	kL = m.G1
	if kL == 0 {
		goto cx
	}
	bt = gW
	aB = aA
cy:
	kM = m.G1
	if kM == 0 {
		goto cz
	}
cA:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(az == 1) != 0 {
		goto cB
	}
	bu = aB
cC:
	kQ = m.G1
	if kQ == 0 {
		goto cD
	}
	bv = bt
cE:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(az == 2) != 0 {
		goto cF
	}
	dW = bv
cG:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(az == 3) != 0 {
		goto cH
	}
cI:
	kX = m.G1
	if kX == 0 {
		goto cJ
	}
cK:
	k7 = m.G1
	if k7 == 1 {
		aC = gC
		aD = gD
		aE = gE
		aF = dR
		aG = gF
		aH = gG
		aI = gH
		aJ = gI
		aK = br
		aL = gJ
		aM = gL
		aN = gM
		aO = gN
		aP = gO
		aQ = gP
		aR = gQ
		aS = 4
		goto b
	}
	goto aj
cn:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 12
	ks = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(ks)))
	kt = *(*int32)(unsafe.Add(a, uint32(dT)))
	ku = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	bs = kt
	dU = ku
	gR = kv
	goto co
d:
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = by
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 4
	k3 = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = bw
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(dX)+8)) = dV
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + 12
	goto cK
cp:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 4
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	az = kC
	goto cq
cr:
	kE = m.G0
	gS = kE - 16
	m.G0 = gS
	m.StepsLeft = b - 1
	kF = Fn10104(m)
	a = m.M
	b = m.StepsLeft
	gT = kF
	dV = gS
	goto cs
ct:
	if gT != 0 {
		bt = bs
		aB = dU
		goto cy
	}
	kH = *(*int32)(unsafe.Add(a, _consts[39]))
	aA = kH
	goto cu
cv:
	gV = 1
	m.StepsLeft = b - 1
	kJ = Fn12575(m, 25398073, 34, gV, aA)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == gV {
		bw = bs
		bx = aA
		by = 0
		goto d
	}
	gW = kJ
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn11370(m, aA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	*(*int32)(unsafe.Add(a, uint32(dV)+12)) = aB
	goto cA
cB:
	m.StepsLeft = b - 1
	kO = Fn9304(m, bt, aB)
	a = m.M
	b = m.StepsLeft
	gX = 1
	kP = m.G1
	if kP == gX {
		bw = bt
		bx = aB
		by = gX
		goto d
	}
	bu = kO
	goto cC
cD:
	kR = *(*int32)(unsafe.Add(a, _consts[40]))
	bv = kR
	goto cE
cF:
	m.StepsLeft = b - 1
	kT = Fn4983(m, bv, bu)
	a = m.M
	b = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		bw = bv
		bx = bu
		by = 2
		goto d
	}
	dW = kT
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn5176(m, dW)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		bw = dW
		bx = bu
		by = 3
		goto d
	}
	goto cI
cJ:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7226(m *base.Module, l0 float64, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, fO, fP, fQ, fR, fS, z, fT, fU, fV, fW, fX, fY, fZ, f0, f1 int32
	var A, dj, aD, aq, dk, ar, o, p, q, f2, f3, f4, f5, f6, f7, f8 int32
	var d, f9, ga, dl, aE, c, gb, aF, gc, gd, ge, v, aG, gf, dm, dn int32
	var gg, gh, do, gi, dp, dq, ab, aH, J, gj, dr, ds, aI, gk, b2, gl int32
	var gm, gn, gp, gq, aJ, gr, gs, gt, gu, b3, b4, dt, du, gv, gw, gx int32
	var gy, gz, gA, gB, dv, gC, gD, aK, gE, aL, b5, b6, gF, dw, dx, gG int32
	var gH, dy, gI, gJ, gK, gL, gM, gN, gO, aM, gP, gQ, gR, dz, dA, gS int32
	var b7, gT, gU, gV, dB, aN, aO, ac, gW, gX, D, gY, gZ, g0, dC, g1 int32
	var dD, dE, g2, aP, aQ, g3, b8, g4, g5, g6, g7, g8, aR, g9, ha, hb int32
	var hc, b9, ca, dF, dG, hd, he, hf, hg, hh, hi, hj, dH, hk, hl, aS int32
	var hm, aT, cb, cc, hn, dI, dJ, ho, hp, dK, hq, hr, hs, ht, hu, hv int32
	var hw, aU, hx, hy, hz, dL, hA, cd, hB, hC, hD, dM, hE, K, dN, dO int32
	var ce, cf, hF, hG, hH, w, aV, hI, dP, hJ, hK, dQ, hL, dR, dS, ad int32
	var aW, L, hM, dT, dU, aX, hN, cg, hO, hP, hQ, hR, hS, aY, hT, hU int32
	var hV, hW, ch, ci, dV, dW, hX, hY, hZ, h0, h1, h2, h3, dX, h4, h5 int32
	var aZ, h6, a0, cj, ck, h7, dY, dZ, h8, h9, d0, ia, ib, ic, id, ie int32
	var ig, ih, a1, ii, ij, ik, d1, il, cl, im, in, io, d2, a2, a3, ae int32
	var ip, iq, E, ir, is, it, d3, iu, d4, d5, iv, a4, a5, iw, cm, ix int32
	var iy, iz, iA, iB, a6, iC, iD, iE, iF, cn, co, d6, d7, iG, iH, iI int32
	var iJ, iK, iL, iM, d8, iN, iO, a7, iP, a8, cp, cq, iQ, d9, ea, iR int32
	var iS, eb, iT, iU, iV, iW, iX, iY, iZ, a9, i0, i1, i2, ec, i3, cr int32
	var i4, i5, i6, ed, i7, t, ee, as, af, ag, i8, i9, ba, ef, ja, eg int32
	var jb, jc, jd, je, jf, bb, jg, jh, ji, jj, at, bc, T, cs, jk, jl int32
	var jm, jn, jo, jp, jq, au, jr, eh, js, jt, ju, N, jv, jw, ei, jx int32
	var ej, jy, ek, bd, be, jz, jA, jB, jC, jD, jE, jF, jG, bf, bg, bh int32
	var bi, jH, jI, jJ, jK, jL, jM, bj, jN, jO, jP, jQ, jR, jS, bk, jT int32
	var bl, jU, jV, jW, x, bm, jX, el, jY, jZ, em, j0, en, eo, ah, bn int32
	var O, j1, ep, eq, bo, j2, ct, j3, j4, j5, j6, j7, bp, j8, j9, ka int32
	var kb, cu, cv, er, es, kc, kd, ke, kf, kg, kh, ki, et, kj, kk, bq int32
	var kl, br, cw, cx, km, eu, ev, kn, ko, ew, kp, kq, kr, ks, kt, ku int32
	var kv, bs, kw, kx, ky, ex, kz, cy, kA, kB, kC, ey, bt, bu, ai, kD int32
	var kE, F, kF, kG, kH, ez, kI, eA, eB, kJ, bv, bw, kK, cz, kL, kM int32
	var kN, kO, kP, bx, kQ, kR, kS, kT, cA, cB, eC, eD, kU, kV, kW, kX int32
	var kY, kZ, k0, eE, k1, k2, by, k3, bz, cC, cD, k4, eF, eG, k5, k6 int32
	var eH, k7, k8, k9, la, lb, lc, ld, bA, le, lf, lg, eI, lh, cE, li int32
	var lj, lk, eJ, ll, P, eK, eL, cF, cG, lm, ln, lo, y, bB, lp, eM int32
	var lq, lr, eN, ls, eO, eP, aj, bC, Q, lt, eQ, eR, bD, lu, cH, lv int32
	var lw, lx, ly, lz, bE, lA, lB, lC, lD, cI, cJ, eS, eT, lE, lF, lG int32
	var lH, lI, lJ, lK, eU, lL, lM, bF, lN, bG, cK, cL, lO, eV, eW, lP int32
	var lQ, eX, lR, lS, lT, lU, lV, lW, lX, bH, lY, lZ, l2, eY, l3, cM int32
	var l4, l5, l6, eZ, bI, bJ, ak, l7, l8, G, l9, e0, ma, mb, e1, mc int32
	var e2, e3, md, bK, bL, me, cN, mf, mg, mh, mi, mj, bM, mk, ml, mm int32
	var mn, cO, cP, e4, e5, mo, mp, mq, mr, ms, mt, mu, e6, mv, mw, bN int32
	var mx, bO, cQ, cR, my, e7, e8, mz, mA, e9, mB, mC, mD, mE, mF, mG int32
	var mH, bP, mI, mJ, mK, fa, mL, cS, mM, mN, mO, fb, mP, R, fc, fd int32
	var fe, ff, mQ, cT, fg, mR, mS, fh, fi, fj, fk, fl, av, al, aw, u int32
	var cU, cV, U, mT, mU, fm, cW, ax, fn, cX, fo, mV, bQ, fp, fq, bR int32
	var cY, cZ, ay, bS, az, bT, bU, mW, c0, mX, mY, mZ, m0, m1, am, m2 int32
	var m3, m4, m5, m6, m7, V, bV, c1, bW, fr, fs, m8, m9, na, nb, nc int32
	var nd, ne, ft, nf, ng, fu, bX, r, nh, fv, fw, ni, fx, c2, c3, c4 int32
	var nj, fy, nk, nl, c5, nm, nn, no, c6, np, nq, nr, ns, nt, nu, nv int32
	var an, nw, nx, ny, fz, nz, c7, nA, s, aA, W, X, ao, nB, c8, ap int32
	var nC, fA, fB, fC, nD, nE, c9, da, db, fD, nF, nG, fE, dc, fF, fG int32
	var fH, aB, Y, Z, aa, H, nH, nI, nJ, nK, nL, S, aC, nM, nN, nO int32
	var nP, fI, nQ, bY, nR, dd, nS, nT, nU, nV, nW, bZ, nX, nY, nZ, n0 int32
	var de, df, fJ, fK, n1, n2, n3, n4, n5, n6, n7, fL, n8, n9, b0, oa int32
	var dg, dh, di, ob, fM, fN, oc, od, oe, of, og, oh, oi, oj, ok, b1 int32
	var ol, om, on, oo, op, oq, or, os, e, f, g, h, i, j, k, l int32
	var n, ot, ou, ov, ow, ox, oy, B, oz, oA, oB int32
	var oC, I float64
	_, _, _, _, _ = jC, jF, nN, oc, oq
	C = 0
	fO = m.G1
	if fO == 2 {
		goto w
	}
	I = l0
	A = l1
	dj = C
	aD = C
	aq = C
	dk = C
	ar = C
	o = C
	p = C
	q = C
x:
	f2 = m.G1
	if f2 == 2 {
		goto y
	}
	d = C
z:
	f9 = m.G1
	if f9 == 0 {
		goto A
	}
	aE = dj
	c = dk
B:
	gb = m.G1
	if gb == 0 {
		goto C
	}
	aF = aE
D:
	gc = m.G1
	if gc == 0 {
		goto E
	}
	v = aF
	aG = aD
F:
	gf = m.G1
	dm = 0
	if base.B2i32(gf == dm)|base.B2i32(d == dm) != 0 {
		goto G
	}
	do = aG
H:
	gi = m.G1
	if gi == 0 {
		goto I
	}
	ab = do
	aH = aq
	J = ar
J:
	gj = m.G1
	if gj == 0 {
		goto K
	}
	aI = aH
L:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(d == 1) != 0 {
		goto M
	}
	b7 = ab
N:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(d == 2) != 0 {
		goto O
	}
	dB = v
P:
	aN = dB
	aO = b7
	ac = aI
f:
	gW = m.G1
	if gW == 0 {
		goto Q
	}
	D = A
R:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(d == 3) != 0 {
		goto S
	}
	dC = aN
T:
	g1 = m.G1
	if g1 == 0 {
		goto U
	}
	aP = dC
	aQ = aO
V:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(d == 4) != 0 {
		goto W
	}
	cd = aP
X:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(d == 5) != 0 {
		goto Y
	}
	dM = D
Z:
	hE = m.G1
	if hE == 0 {
		goto b
	}
	K = dM
	dN = cd
	dO = aQ
	ce = ac
	cf = J
aa:
	hF = m.G1
	if hF == 0 {
		goto ab
	}
	w = dN
	aV = dO
ac:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(d == 6) != 0 {
		goto ad
	}
	dQ = aV
ae:
	hL = m.G1
	if hL == 0 {
		goto af
	}
	ad = dQ
	aW = ce
	L = cf
ag:
	hM = m.G1
	if hM == 0 {
		goto ah
	}
	aX = aW
ai:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(d == 7) != 0 {
		goto aj
	}
	cl = ad
ak:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(d == 8) != 0 {
		goto al
	}
	d2 = w
am:
	a2 = d2
	a3 = cl
	ae = aX
g:
	ip = m.G1
	if ip == 0 {
		goto an
	}
	E = K
ao:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(d == 9) != 0 {
		goto ap
	}
	d3 = a2
aq:
	iu = m.G1
	if iu == 0 {
		goto ar
	}
	a4 = d3
	a5 = a3
as:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(d == 10) != 0 {
		goto at
	}
	cr = a4
au:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(d == 11) != 0 {
		goto av
	}
	ed = E
aw:
	i7 = m.G1
	if i7 == 0 {
		goto b
	}
	t = ed
	ee = cr
	as = a5
	af = ae
	ag = L
ax:
	i8 = m.G1
	i9 = m.G1
	if i9 != 0 {
		goto ay
	}
	ba = base.F64_eq(I, I)
az:
	if ba != 0 {
		goto aA
	}
	ef = 1
aB:
	if ef != 0 {
		goto aC
	}
aD:
	jS = m.G1
	if jS != 0 {
		goto aE
	}
	bk = base.F64_ne(I, float64(0))
aF:
	jT = m.G1
	if jT == 0 {
		goto aG
	}
	bl = bk
aH:
	jU = m.G1
	if jU == 0 {
		goto aI
	}
	x = bl
	bm = as
aJ:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(d == 13) != 0 {
		goto aK
	}
	em = bm
aL:
	j0 = m.G1
	if j0 == 0 {
		goto aM
	}
	ah = em
	bn = af
	O = ag
aN:
	j1 = m.G1
	if j1 == 0 {
		goto aO
	}
	bo = bn
aP:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(d == 14) != 0 {
		goto aQ
	}
	cy = ah
aR:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(d == 15) != 0 {
		goto aS
	}
	ey = x
aT:
	bt = ey
	bu = cy
	ai = bo
h:
	kD = m.G1
	if kD == 0 {
		goto aU
	}
	F = t
aV:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(d == 16) != 0 {
		goto aW
	}
	ez = bt
aX:
	kI = m.G1
	if kI == 0 {
		goto aY
	}
	bv = ez
	bw = bu
aZ:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(d == 17) != 0 {
		goto a0
	}
	cE = bv
a1:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(d == 18) != 0 {
		goto a2
	}
	eJ = F
a3:
	ll = m.G1
	if ll == 0 {
		goto b
	}
	P = eJ
	eK = cE
	eL = bw
	cF = ai
	cG = O
a4:
	lm = m.G1
	if lm == 0 {
		goto a5
	}
	y = eK
	bB = eL
a6:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(d == 19) != 0 {
		goto a7
	}
	eN = bB
a8:
	ls = m.G1
	if ls == 0 {
		goto a9
	}
	aj = eN
	bC = cF
	Q = cG
ba:
	lt = m.G1
	if lt == 0 {
		goto bb
	}
	bD = bC
bc:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(d == 20) != 0 {
		goto bd
	}
	cM = aj
be:
	l4 = m.G1
	if base.B2i32(l4 == 0)|base.B2i32(d == 21) != 0 {
		goto bf
	}
	eZ = y
bg:
	bI = eZ
	bJ = cM
	ak = bD
i:
	l7 = m.G1
	if l7 == 0 {
		goto bh
	}
	G = P
bi:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(d == 22) != 0 {
		goto bj
	}
	e1 = bI
bk:
	mc = m.G1
	if mc == 0 {
		goto bl
	}
	bK = e1
	bL = bJ
bm:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(d == 23) != 0 {
		goto bn
	}
	cS = bK
bo:
	mM = m.G1
	if base.B2i32(mM == 0)|base.B2i32(d == 24) != 0 {
		goto bp
	}
	fb = G
bq:
	mP = m.G1
	if mP == 0 {
		goto b
	}
	R = fb
	fc = cS
	fd = bL
	fe = ak
	ff = Q
br:
	mQ = m.G1
	if mQ == 0 {
		goto bs
	}
	av = fc
	al = fd
	aw = fe
	u = ff
	cU = o
	cV = p
	U = q
bt:
	mT = m.G1
	if mT == 0 {
		goto bu
	}
	ay = av
	bS = al
	az = aw
	bT = cU
	bU = cV
bv:
	mW = m.G1
	if base.B2i32(mW == 0)|base.B2i32(d == 25) != 0 {
		goto bw
	}
	c7 = bS
bx:
	nA = m.G1
	if nA == 0 {
		aB = ay
		Y = az
		Z = bT
		aa = bU
		H = ay + c7
		goto e
	}
	s = ay
	aA = c7
	W = az
	X = bT
	ao = bU
by:
	nB = m.G1
	if nB != 0 {
		goto bz
	}
	if 0 < s {
		goto bA
	}
	nD = 48
	*(*uint8)(unsafe.Add(a, uint32(c+16|aA))) = uint8(nD)
	nE = 46
	*(*uint8)(unsafe.Add(a, uint32(X+1))) = uint8(nE)
	c9 = aA | 2
	if s != 0 {
		goto bB
	}
	db = c9
	fD = X
bC:
	nF = base.B2i32(u == ao)
	if u == ao {
		dc = nF
		goto j
	}
	nG = base.B2i32(W == 0)
	if W == 0 {
		dc = nG
		goto j
	}
	fE = c + 16 + db
	base.MemoryCopy(m, fE, u, W)
	dc = fE
j:
	fF = dc
	fG = fD
	fH = db + W
bD:
	aB = fF
	Y = W
	Z = fG
	aa = ao
	H = fH
e:
	nH = m.G1
	if nH == 0 {
		goto bE
	}
bF:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(d == 26) != 0 {
		goto bG
	}
bH:
	nK = m.G1
	if nK == 0 {
		goto bI
	}
	S = aB
	aC = u
bJ:
	nM = m.G1
	if base.B2i32(nM == 0)|base.B2i32(d == 27) != 0 {
		goto bK
	}
bL:
	nP = m.G1
	if nP == 0 {
		goto bM
	}
	bY = R
bN:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(d == 28) != 0 {
		goto bO
	}
bP:
	op = m.G1
	if base.B2i32(op == 0)|base.B2i32(d == 29) != 0 {
		goto bQ
	}
b:
	os = m.G1
	if os == 0 {
		goto bR
	}
bS:
	m.StepsLeft = b
	return
w:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 44
	fS = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fS)))
	oC = *(*float64)(unsafe.Add(a, uint32(z)))
	fT = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(z)+16))
	fV = *(*int32)(unsafe.Add(a, uint32(z)+20))
	fW = *(*int32)(unsafe.Add(a, uint32(z)+24))
	fX = *(*int32)(unsafe.Add(a, uint32(z)+28))
	fY = *(*int32)(unsafe.Add(a, uint32(z)+32))
	fZ = *(*int32)(unsafe.Add(a, uint32(z)+36))
	f0 = *(*int32)(unsafe.Add(a, uint32(z)+40))
	f1 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	I = oC
	A = f1
	dj = fT
	aD = fU
	aq = fV
	dk = fW
	ar = fX
	o = fY
	p = fZ
	q = f0
	goto x
a:
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = n
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox + 4
	oy = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*float64)(unsafe.Add(a, uint32(B))) = I
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = l
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB + 44
	m.StepsLeft = b
	return
y:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	d = f8
	goto z
A:
	ga = m.G0
	dl = ga + -64
	m.G0 = dl
	aE = base.F64_ne(base.F64_abs(I), math.Float64frombits(uint64(0x7ff0000000000000)))
	c = dl
	goto B
C:
	if aE != 0 {
		t = A
		ee = aE
		as = aD
		af = aq
		ag = ar
		goto ax
	}
	aF = base.B2i32(base.F64_lt(I, float64(0)) == 0)
	goto D
E:
	if aF != 0 {
		K = A
		dN = aF
		dO = aD
		ce = aq
		cf = ar
		goto aa
	}
	gd = 9
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(gd)
	ge = *(*int32)(unsafe.Add(a, uint32(A)))
	v = ge
	aG = c + 56
	goto F
G:
	dn = 1
	m.StepsLeft = b - 1
	gg = Fn9457(m, v, aG, dn)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == dn {
		e = A
		f = v
		g = aG
		h = aq
		i = ar
		j = o
		k = p
		l = q
		n = 0
		goto a
	}
	do = gg
	goto H
I:
	dp = A + 4
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	ab = dq
	aH = base.B2i32(dq == 0)
	J = dp
	goto J
K:
	if aH != 0 {
		aN = v
		aO = ab
		ac = aH
		goto f
	}
	dr = *(*int32)(unsafe.Add(a, uint32(v+12)))
	ds = base.B2i32(dr < 1024)
	if dr < 1024 {
		aN = v
		aO = ab
		ac = ds
		goto f
	}
	aI = ds
	goto L
M:
	b2 = 0
	gl = m.G1
	if gl == 2 {
		goto bT
	}
	b3 = ab
	b4 = v
	dt = b2
	du = b2
bU:
	gv = m.G1
	if gv == 2 {
		goto bV
	}
	dv = b2
bW:
	gC = m.G1
	if gC == 0 {
		goto bX
	}
	aL = b4
	b5 = dt
	b6 = du
bY:
	gF = m.G1
	dw = 0
	if base.B2i32(gF == dw)|base.B2i32(dv == dw) != 0 {
		goto bZ
	}
	dy = aL
b0:
	gI = m.G1
	if gI == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dA = 1
	gS = m.G1
	if gS == dA {
		e = A
		f = v
		g = ab
		h = aI
		i = J
		j = o
		k = p
		l = q
		n = dA
		goto a
	}
	b7 = dz
	goto N
bT:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 16
	gq = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = *(*int32)(unsafe.Add(a, uint32(aJ)))
	gs = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	b3 = gr
	b4 = gs
	dt = gu
	du = gt
	goto bU
b2:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = 0
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = b3
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = b5
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 16
	dz = 0
	goto k
bV:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 4
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	dv = gB
	goto bW
bX:
	gD = m.G0
	aK = gD - 16
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = b4
	gE = *(*int32)(unsafe.Add(a, _consts[41]))
	aL = gE
	b5 = aK + 12
	b6 = aK
	goto bY
bZ:
	dx = 1
	m.StepsLeft = b - 1
	gG = Fn10891(m, b3, aL, dx, b5)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == dx {
		goto b2
	}
	dy = gG
	goto b0
b1:
	m.G0 = b6 + 16
	dz = dy
	goto k
O:
	m.StepsLeft = b - 1
	gU = Fn9415(m, v, 0)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		e = A
		f = v
		g = b7
		h = aI
		i = J
		j = o
		k = p
		l = q
		n = 2
		goto a
	}
	dB = gU
	goto P
Q:
	gX = *(*int32)(unsafe.Add(a, uint32(A)))
	D = gX
	goto R
S:
	m.StepsLeft = b - 1
	gZ = Fn9457(m, D, 25252906, 4)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		e = D
		f = aN
		g = aO
		h = ac
		i = J
		j = o
		k = p
		l = q
		n = 3
		goto a
	}
	dC = gZ
	goto T
U:
	dD = *(*int32)(unsafe.Add(a, uint32(J)))
	if dD == 0 {
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(D+12)))
	g2 = base.B2i32(dE < 1024)
	if dE < 1024 {
		goto b
	}
	aP = dD
	aQ = g2
	goto V
W:
	b8 = 0
	g4 = m.G1
	if g4 == 2 {
		goto b3
	}
	b9 = aP
	ca = D
	dF = b8
	dG = b8
b4:
	hd = m.G1
	if hd == 2 {
		goto b5
	}
	dH = b8
b6:
	hk = m.G1
	if hk == 0 {
		goto b7
	}
	aT = ca
	cb = dF
	cc = dG
b8:
	hn = m.G1
	dI = 0
	if base.B2i32(hn == dI)|base.B2i32(dH == dI) != 0 {
		goto b9
	}
	dK = aT
ca:
	hq = m.G1
	if hq == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hA = m.G1
	if hA == 1 {
		e = D
		f = aP
		g = aQ
		h = ac
		i = J
		j = o
		k = p
		l = q
		n = 4
		goto a
	}
	cd = dL
	goto X
b3:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 16
	g8 = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(g8)))
	g9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	ha = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	hc = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	b9 = g9
	ca = ha
	dF = hc
	dG = hb
	goto b4
cc:
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = 0
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 4
	hw = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = b9
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = cb
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 16
	dL = 0
	goto l
b5:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 4
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	dH = hj
	goto b6
b7:
	hl = m.G0
	aS = hl - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = ca
	hm = *(*int32)(unsafe.Add(a, _consts[41]))
	aT = hm
	cb = aS + 12
	cc = aS
	goto b8
b9:
	dJ = 1
	m.StepsLeft = b - 1
	ho = Fn10891(m, b9, aT, dJ, cb)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == dJ {
		goto cc
	}
	dK = ho
	goto ca
cb:
	m.G0 = cc + 16
	dL = dK
	goto l
Y:
	m.StepsLeft = b - 1
	hC = Fn9415(m, D, 0)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		e = D
		f = cd
		g = aQ
		h = ac
		i = J
		j = o
		k = p
		l = q
		n = 5
		goto a
	}
	dM = hC
	goto Z
ab:
	hG = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(hG)
	hH = *(*int32)(unsafe.Add(a, uint32(K)))
	w = hH
	aV = c + 56
	goto ac
ad:
	dP = 1
	m.StepsLeft = b - 1
	hJ = Fn9457(m, w, aV, dP)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == dP {
		e = K
		f = w
		g = aV
		h = ce
		i = cf
		j = o
		k = p
		l = q
		n = 6
		goto a
	}
	dQ = hJ
	goto ae
af:
	dR = K + 4
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	ad = dS
	aW = base.B2i32(dS == 0)
	L = dR
	goto ag
ah:
	if aW != 0 {
		a2 = w
		a3 = ad
		ae = aW
		goto g
	}
	dT = *(*int32)(unsafe.Add(a, uint32(w+12)))
	dU = base.B2i32(dT < 1024)
	if dT < 1024 {
		a2 = w
		a3 = ad
		ae = dU
		goto g
	}
	aX = dU
	goto ai
aj:
	cg = 0
	hO = m.G1
	if hO == 2 {
		goto cd
	}
	ch = ad
	ci = w
	dV = cg
	dW = cg
ce:
	hX = m.G1
	if hX == 2 {
		goto cf
	}
	dX = cg
cg:
	h4 = m.G1
	if h4 == 0 {
		goto ch
	}
	a0 = ci
	cj = dV
	ck = dW
ci:
	h7 = m.G1
	dY = 0
	if base.B2i32(h7 == dY)|base.B2i32(dX == dY) != 0 {
		goto cj
	}
	d0 = a0
ck:
	ia = m.G1
	if ia == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	il = m.G1
	if il == 1 {
		e = K
		f = w
		g = ad
		h = aX
		i = L
		j = o
		k = p
		l = q
		n = 7
		goto a
	}
	cl = d1
	goto ak
cd:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 16
	hS = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(hS)))
	hT = *(*int32)(unsafe.Add(a, uint32(aY)))
	hU = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	ch = hT
	ci = hU
	dV = hW
	dW = hV
	goto ce
cm:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = 0
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = ch
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = cj
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 16
	d1 = 0
	goto m
cf:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 4
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	dX = h3
	goto cg
ch:
	h5 = m.G0
	aZ = h5 - 16
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = ci
	h6 = *(*int32)(unsafe.Add(a, _consts[41]))
	a0 = h6
	cj = aZ + 12
	ck = aZ
	goto ci
cj:
	dZ = 1
	m.StepsLeft = b - 1
	h8 = Fn10891(m, ch, a0, dZ, cj)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == dZ {
		goto cm
	}
	d0 = h8
	goto ck
cl:
	m.G0 = ck + 16
	d1 = d0
	goto m
al:
	m.StepsLeft = b - 1
	in = Fn9415(m, w, 0)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		e = K
		f = w
		g = cl
		h = aX
		i = L
		j = o
		k = p
		l = q
		n = 8
		goto a
	}
	d2 = in
	goto am
an:
	iq = *(*int32)(unsafe.Add(a, uint32(K)))
	E = iq
	goto ao
ap:
	m.StepsLeft = b - 1
	is = Fn9457(m, E, 25252907, 3)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		e = E
		f = a2
		g = a3
		h = ae
		i = L
		j = o
		k = p
		l = q
		n = 9
		goto a
	}
	d3 = is
	goto aq
ar:
	d4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if d4 == 0 {
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	iv = base.B2i32(d5 < 1024)
	if d5 < 1024 {
		goto b
	}
	a4 = d4
	a5 = iv
	goto as
at:
	cm = 0
	ix = m.G1
	if ix == 2 {
		goto cn
	}
	cn = a4
	co = E
	d6 = cm
	d7 = cm
co:
	iG = m.G1
	if iG == 2 {
		goto cp
	}
	d8 = cm
cq:
	iN = m.G1
	if iN == 0 {
		goto cr
	}
	a8 = co
	cp = d6
	cq = d7
cs:
	iQ = m.G1
	d9 = 0
	if base.B2i32(iQ == d9)|base.B2i32(d8 == d9) != 0 {
		goto ct
	}
	eb = a8
cu:
	iT = m.G1
	if iT == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	i3 = m.G1
	if i3 == 1 {
		e = E
		f = a4
		g = a5
		h = ae
		i = L
		j = o
		k = p
		l = q
		n = 10
		goto a
	}
	cr = ec
	goto au
cn:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 16
	iB = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(a6)))
	iD = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	cn = iC
	co = iD
	d6 = iF
	d7 = iE
	goto co
cw:
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = 0
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 4
	iZ = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = cn
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = cp
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 16
	ec = 0
	goto n
cp:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 4
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	d8 = iM
	goto cq
cr:
	iO = m.G0
	a7 = iO - 16
	m.G0 = a7
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = co
	iP = *(*int32)(unsafe.Add(a, _consts[41]))
	a8 = iP
	cp = a7 + 12
	cq = a7
	goto cs
ct:
	ea = 1
	m.StepsLeft = b - 1
	iR = Fn10891(m, cn, a8, ea, cp)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == ea {
		goto cw
	}
	eb = iR
	goto cu
cv:
	m.G0 = cq + 16
	ec = eb
	goto n
av:
	m.StepsLeft = b - 1
	i5 = Fn9415(m, E, 0)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		e = E
		f = cr
		g = a5
		h = ae
		i = L
		j = o
		k = p
		l = q
		n = 11
		goto a
	}
	ed = i5
	goto aw
ay:
	ba = ee
	goto az
aA:
	ef = i8
	goto aB
aC:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(d == 12) != 0 {
		goto cx
	}
cy:
	jR = m.G1
	if jR == 0 {
		goto b
	}
	goto aD
cx:
	eg = 0
	jb = m.G1
	if jb == 2 {
		goto cz
	}
	at = 25236493
	bc = 3
	T = t
	cs = eg
cA:
	jk = m.G1
	if jk == 2 {
		goto cB
	}
	au = eg
cC:
	jr = m.G1
	eh = 0
	if base.B2i32(jr == eh)|base.B2i32(au == eh) != 0 {
		goto cD
	}
cE:
	jt = m.G1
	if jt == 0 {
		goto cF
	}
	N = cs
cG:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(au == 1) != 0 {
		goto cH
	}
	ej = at
cI:
	jy = m.G1
	if jy == 0 {
		goto cJ
	}
	bd = ej
	be = T
cK:
	jz = m.G1
	if jz == 0 {
		goto cL
	}
cM:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(au == 2) != 0 {
		goto cN
	}
cO:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(au == 3) != 0 {
		goto cP
	}
c:
	jQ = m.G1
	if jQ == 1 {
		e = t
		f = ba
		g = as
		h = af
		i = ag
		j = o
		k = p
		l = q
		n = 12
		goto a
	}
	goto cy
cz:
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je - 16
	jf = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(jf)))
	jg = *(*int32)(unsafe.Add(a, uint32(bb)))
	jh = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	ji = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	jj = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	at = jg
	bc = jj
	T = jh
	cs = ji
	goto cA
d:
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = bi
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 4
	jM = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bf
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = bh
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + 16
	goto c
cB:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 4
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	au = jq
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn7212(m, bc, T)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		bf = at
		bg = T
		bh = cs
		bi = 0
		goto d
	}
	goto cE
cF:
	ju = *(*int32)(unsafe.Add(a, uint32(T)))
	N = ju
	goto cG
cH:
	m.StepsLeft = b - 1
	jw = Fn9457(m, N, at, bc)
	a = m.M
	b = m.StepsLeft
	ei = 1
	jx = m.G1
	if jx == ei {
		bf = at
		bg = T
		bh = N
		bi = ei
		goto d
	}
	ej = jw
	goto cI
cJ:
	ek = *(*int32)(unsafe.Add(a, uint32(T+4)))
	bd = base.B2i32(ek == 0)
	be = ek
	goto cK
cL:
	if bd != 0 {
		goto c
	}
	jA = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if jA < 1024 {
		goto c
	}
	goto cM
cN:
	m.StepsLeft = b - 1
	jC = Fn6215(m, be, N)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		bf = bd
		bg = be
		bh = N
		bi = 2
		goto d
	}
	goto cO
cP:
	m.StepsLeft = b - 1
	jF = Fn9415(m, N, 0)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		bf = bd
		bg = be
		bh = N
		bi = 3
		goto d
	}
	goto c
aE:
	bk = ba
	goto aF
aG:
	if bk != 0 {
		R = t
		fc = bk
		fd = as
		fe = af
		ff = ag
		goto br
	}
	bl = base.B2i32(0 <= base.I64_reinterpret_f64(I))
	goto aH
aI:
	if bl != 0 {
		P = t
		eK = bl
		eL = as
		cF = af
		cG = ag
		goto a4
	}
	jV = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(jV)
	jW = *(*int32)(unsafe.Add(a, uint32(t)))
	x = jW
	bm = c + 56
	goto aJ
aK:
	el = 1
	m.StepsLeft = b - 1
	jY = Fn9457(m, x, bm, el)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == el {
		e = t
		f = x
		g = bm
		h = af
		i = ag
		j = o
		k = p
		l = q
		n = 13
		goto a
	}
	em = jY
	goto aL
aM:
	en = t + 4
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ah = eo
	bn = base.B2i32(eo == 0)
	O = en
	goto aN
aO:
	if bn != 0 {
		bt = x
		bu = ah
		ai = bn
		goto h
	}
	ep = *(*int32)(unsafe.Add(a, uint32(x+12)))
	eq = base.B2i32(ep < 1024)
	if ep < 1024 {
		bt = x
		bu = ah
		ai = eq
		goto h
	}
	bo = eq
	goto aP
aQ:
	ct = 0
	j3 = m.G1
	if j3 == 2 {
		goto cQ
	}
	cu = ah
	cv = x
	er = ct
	es = ct
cR:
	kc = m.G1
	if kc == 2 {
		goto cS
	}
	et = ct
cT:
	kj = m.G1
	if kj == 0 {
		goto cU
	}
	br = cv
	cw = er
	cx = es
cV:
	km = m.G1
	eu = 0
	if base.B2i32(km == eu)|base.B2i32(et == eu) != 0 {
		goto cW
	}
	ew = br
cX:
	kp = m.G1
	if kp == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	kz = m.G1
	if kz == 1 {
		e = t
		f = x
		g = ah
		h = bo
		i = O
		j = o
		k = p
		l = q
		n = 14
		goto a
	}
	cy = ex
	goto aR
cQ:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 16
	j7 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(j7)))
	j8 = *(*int32)(unsafe.Add(a, uint32(bp)))
	j9 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	ka = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	kb = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	cu = j8
	cv = j9
	er = kb
	es = ka
	goto cR
cZ:
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = 0
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 4
	kv = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = cu
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = cw
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 16
	ex = 0
	goto o
cS:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 4
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	et = ki
	goto cT
cU:
	kk = m.G0
	bq = kk - 16
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = cv
	kl = *(*int32)(unsafe.Add(a, _consts[41]))
	br = kl
	cw = bq + 12
	cx = bq
	goto cV
cW:
	ev = 1
	m.StepsLeft = b - 1
	kn = Fn10891(m, cu, br, ev, cw)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == ev {
		goto cZ
	}
	ew = kn
	goto cX
cY:
	m.G0 = cx + 16
	ex = ew
	goto o
aS:
	m.StepsLeft = b - 1
	kB = Fn9415(m, x, 0)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		e = t
		f = x
		g = cy
		h = bo
		i = O
		j = o
		k = p
		l = q
		n = 15
		goto a
	}
	ey = kB
	goto aT
aU:
	kE = *(*int32)(unsafe.Add(a, uint32(t)))
	F = kE
	goto aV
aW:
	m.StepsLeft = b - 1
	kG = Fn9457(m, F, 25341371, 2)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		e = F
		f = bt
		g = bu
		h = ai
		i = O
		j = o
		k = p
		l = q
		n = 16
		goto a
	}
	ez = kG
	goto aX
aY:
	eA = *(*int32)(unsafe.Add(a, uint32(O)))
	if eA == 0 {
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(F+12)))
	kJ = base.B2i32(eB < 1024)
	if eB < 1024 {
		goto b
	}
	bv = eA
	bw = kJ
	goto aZ
a0:
	cz = 0
	kL = m.G1
	if kL == 2 {
		goto c0
	}
	cA = bv
	cB = F
	eC = cz
	eD = cz
c1:
	kU = m.G1
	if kU == 2 {
		goto c2
	}
	eE = cz
c3:
	k1 = m.G1
	if k1 == 0 {
		goto c4
	}
	bz = cB
	cC = eC
	cD = eD
c5:
	k4 = m.G1
	eF = 0
	if base.B2i32(k4 == eF)|base.B2i32(eE == eF) != 0 {
		goto c6
	}
	eH = bz
c7:
	k7 = m.G1
	if k7 == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	lh = m.G1
	if lh == 1 {
		e = F
		f = bv
		g = bw
		h = ai
		i = O
		j = o
		k = p
		l = q
		n = 17
		goto a
	}
	cE = eI
	goto a1
c0:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 16
	kP = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(kP)))
	kQ = *(*int32)(unsafe.Add(a, uint32(bx)))
	kR = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	kT = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	cA = kQ
	cB = kR
	eC = kT
	eD = kS
	goto c1
c9:
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = 0
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc + 4
	ld = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = cA
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = cC
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg + 16
	eI = 0
	goto p
c2:
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX - 4
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	eE = k0
	goto c3
c4:
	k2 = m.G0
	by = k2 - 16
	m.G0 = by
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = cB
	k3 = *(*int32)(unsafe.Add(a, _consts[41]))
	bz = k3
	cC = by + 12
	cD = by
	goto c5
c6:
	eG = 1
	m.StepsLeft = b - 1
	k5 = Fn10891(m, cA, bz, eG, cC)
	a = m.M
	b = m.StepsLeft
	k6 = m.G1
	if k6 == eG {
		goto c9
	}
	eH = k5
	goto c7
c8:
	m.G0 = cD + 16
	eI = eH
	goto p
a2:
	m.StepsLeft = b - 1
	lj = Fn9415(m, F, 0)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		e = F
		f = cE
		g = bw
		h = ai
		i = O
		j = o
		k = p
		l = q
		n = 18
		goto a
	}
	eJ = lj
	goto a3
a5:
	ln = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(ln)
	lo = *(*int32)(unsafe.Add(a, uint32(P)))
	y = lo
	bB = c + 56
	goto a6
a7:
	eM = 1
	m.StepsLeft = b - 1
	lq = Fn9457(m, y, bB, eM)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == eM {
		e = P
		f = y
		g = bB
		h = cF
		i = cG
		j = o
		k = p
		l = q
		n = 19
		goto a
	}
	eN = lq
	goto a8
a9:
	eO = P + 4
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	aj = eP
	bC = base.B2i32(eP == 0)
	Q = eO
	goto ba
bb:
	if bC != 0 {
		bI = y
		bJ = aj
		ak = bC
		goto i
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(y+12)))
	eR = base.B2i32(eQ < 1024)
	if eQ < 1024 {
		bI = y
		bJ = aj
		ak = eR
		goto i
	}
	bD = eR
	goto bc
bd:
	cH = 0
	lv = m.G1
	if lv == 2 {
		goto da
	}
	cI = aj
	cJ = y
	eS = cH
	eT = cH
db:
	lE = m.G1
	if lE == 2 {
		goto dc
	}
	eU = cH
dd:
	lL = m.G1
	if lL == 0 {
		goto de
	}
	bG = cJ
	cK = eS
	cL = eT
df:
	lO = m.G1
	eV = 0
	if base.B2i32(lO == eV)|base.B2i32(eU == eV) != 0 {
		goto dg
	}
	eX = bG
dh:
	lR = m.G1
	if lR == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	l3 = m.G1
	if l3 == 1 {
		e = P
		f = y
		g = aj
		h = bD
		i = Q
		j = o
		k = p
		l = q
		n = 20
		goto a
	}
	cM = eY
	goto be
da:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 16
	lz = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(lz)))
	lA = *(*int32)(unsafe.Add(a, uint32(bE)))
	lB = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	lD = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	cI = lA
	cJ = lB
	eS = lD
	eT = lC
	goto db
dj:
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = 0
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW + 4
	lX = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = cI
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = cK
	lY = m.G2
	lZ = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l2 + 16
	eY = 0
	goto q
dc:
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH - 4
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	eU = lK
	goto dd
de:
	lM = m.G0
	bF = lM - 16
	m.G0 = bF
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = cJ
	lN = *(*int32)(unsafe.Add(a, _consts[41]))
	bG = lN
	cK = bF + 12
	cL = bF
	goto df
dg:
	eW = 1
	m.StepsLeft = b - 1
	lP = Fn10891(m, cI, bG, eW, cK)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == eW {
		goto dj
	}
	eX = lP
	goto dh
di:
	m.G0 = cL + 16
	eY = eX
	goto q
bf:
	m.StepsLeft = b - 1
	l5 = Fn9415(m, y, 0)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		e = P
		f = y
		g = cM
		h = bD
		i = Q
		j = o
		k = p
		l = q
		n = 21
		goto a
	}
	eZ = l5
	goto bg
bh:
	l8 = *(*int32)(unsafe.Add(a, uint32(P)))
	G = l8
	goto bi
bj:
	e0 = 1
	m.StepsLeft = b - 1
	ma = Fn9457(m, G, 25342379, e0)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == e0 {
		e = G
		f = bI
		g = bJ
		h = ak
		i = Q
		j = o
		k = p
		l = q
		n = 22
		goto a
	}
	e1 = ma
	goto bk
bl:
	e2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if e2 == 0 {
		goto b
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(G+12)))
	md = base.B2i32(e3 < 1024)
	if e3 < 1024 {
		goto b
	}
	bK = e2
	bL = md
	goto bm
bn:
	cN = 0
	mf = m.G1
	if mf == 2 {
		goto dk
	}
	cO = bK
	cP = G
	e4 = cN
	e5 = cN
dl:
	mo = m.G1
	if mo == 2 {
		goto dm
	}
	e6 = cN
dn:
	mv = m.G1
	if mv == 0 {
		goto do
	}
	bO = cP
	cQ = e4
	cR = e5
dp:
	my = m.G1
	e7 = 0
	if base.B2i32(my == e7)|base.B2i32(e6 == e7) != 0 {
		goto dq
	}
	e9 = bO
dr:
	mB = m.G1
	if mB == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	mL = m.G1
	if mL == 1 {
		e = G
		f = bK
		g = bL
		h = ak
		i = Q
		j = o
		k = p
		l = q
		n = 23
		goto a
	}
	cS = fa
	goto bo
dk:
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi - 16
	mj = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(mj)))
	mk = *(*int32)(unsafe.Add(a, uint32(bM)))
	ml = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	mm = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	mn = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	cO = mk
	cP = ml
	e4 = mn
	e5 = mm
	goto dl
dt:
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = 0
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG + 4
	mH = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = cO
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = cQ
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK + 16
	fa = 0
	goto r
dm:
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr - 4
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	e6 = mu
	goto dn
do:
	mw = m.G0
	bN = mw - 16
	m.G0 = bN
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = cP
	mx = *(*int32)(unsafe.Add(a, _consts[41]))
	bO = mx
	cQ = bN + 12
	cR = bN
	goto dp
dq:
	e8 = 1
	m.StepsLeft = b - 1
	mz = Fn10891(m, cO, bO, e8, cQ)
	a = m.M
	b = m.StepsLeft
	mA = m.G1
	if mA == e8 {
		goto dt
	}
	e9 = mz
	goto dr
ds:
	m.G0 = cR + 16
	fa = e9
	goto r
bp:
	m.StepsLeft = b - 1
	mN = Fn9415(m, G, 0)
	a = m.M
	b = m.StepsLeft
	mO = m.G1
	if mO == 1 {
		e = G
		f = cS
		g = bL
		h = ak
		i = Q
		j = o
		k = p
		l = q
		n = 24
		goto a
	}
	fb = mN
	goto bq
bs:
	cT = 0
	m.StepsLeft = b - 1
	fg = Fn10484(m, I, cT, cT, c+56, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	mR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if mR != 0 {
		goto du
	}
	fi = cT
	fj = c + 16
dv:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = fk
	al = fi
	aw = fl - fg
	u = fg
	cU = fj
	cV = fl
	U = base.B2i32(fk < -3)
	goto bt
du:
	mS = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(mS)
	fh = 1
	fi = fh
	fj = c + 16 | fh
	goto dv
bu:
	if base.B2i32(U == 0)&base.B2i32(av <= aw) != 0 {
		s = av
		aA = al
		W = aw
		X = cU
		ao = cV
		goto by
	}
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(c+16|al))) = uint8(mU)
	fm = 1
	cW = al + fm
	ax = aw - fm
	fn = 0
	cX = base.B2i32(ax <= fn)
	if cX == fn {
		goto dw
	}
	if ax == 0 {
		bR = cW
		cY = cX
		goto s
	}
	bQ = cW
	fp = cX
dx:
	if ax == 0 {
		bR = bQ
		cY = fp
		goto s
	}
	fq = u + 1
	base.MemoryCopy(m, bQ|(c+16), fq, ax)
	bR = bQ
	cY = fq
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = av - 1
	cZ = ax + bR
	ay = cZ
	bS = cZ + (c + 16)
	az = 25 - cZ
	bT = bR
	bU = cY
	goto bv
dw:
	fo = c + 16
	mV = 46
	*(*uint8)(unsafe.Add(a, uint32(fo|cW))) = uint8(mV)
	bQ = al | 2
	fp = fo
	goto dx
bw:
	c0 = 0
	mX = m.G1
	if mX == 2 {
		goto dy
	}
	V = bS
	bV = az
	c1 = 25293955
	bW = c
	fr = c0
	fs = c0
dz:
	m8 = m.G1
	if m8 == 2 {
		goto dA
	}
	ft = c0
dB:
	nf = m.G1
	if nf == 0 {
		goto dC
	}
	bX = fr
	r = fs
dD:
	nh = m.G1
	if nh == 0 {
		goto dE
	}
	c3 = bV
	c4 = bX
dF:
	nj = m.G1
	fy = 0
	if base.B2i32(nj == fy)|base.B2i32(ft == fy) != 0 {
		goto dG
	}
	c5 = c4
dH:
	nm = m.G1
	if nm == 0 {
		goto dI
	}
dJ:
	c6 = c5
t:
	np = m.G1
	if np == 0 {
		goto dK
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	nz = m.G1
	if nz == 1 {
		e = R
		f = ay
		g = bS
		h = az
		i = u
		j = bT
		k = bU
		l = U
		n = 25
		goto a
	}
	c7 = fz
	goto bx
dy:
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 - 24
	m1 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(m1)))
	m2 = *(*int32)(unsafe.Add(a, uint32(am)))
	m3 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	m4 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	m5 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	m6 = *(*int32)(unsafe.Add(a, uint32(am)+16))
	m7 = *(*int32)(unsafe.Add(a, uint32(am)+20))
	V = m2
	bV = m3
	c1 = m4
	bW = m5
	fr = m7
	fs = m6
	goto dz
dL:
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = 0
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu + 4
	nv = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(an))) = V
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = c4
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny + 24
	fz = 0
	goto u
dA:
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb - 4
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	ft = ne
	goto dB
dC:
	ng = m.G0
	fu = ng - 32
	m.G0 = fu
	bX = base.B2i32(V == 0)
	r = fu
	goto dD
dE:
	if bX == 0 {
		goto dM
	}
	fw = bX
dN:
	*(*int32)(unsafe.Add(a, uint32(r))) = bW
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = V
	ni = 520
	*(*uint16)(unsafe.Add(a, uint32(r)+12)) = uint16(ni)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 4382
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = fx
	if V != 0 {
		goto dO
	}
	c2 = fx
dP:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = c2
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c2
	c3 = r + 4
	c4 = fw
	goto dF
dM:
	fv = -1
	if bV <= 0 {
		c6 = fv
		goto t
	}
	fw = fv
	goto dN
dO:
	c2 = bV - 1
	goto dP
dG:
	m.StepsLeft = b - 1
	nk = Fn9299(m, c3, c1, bW)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		goto dL
	}
	c5 = nk
	goto dH
dI:
	if V == 0 {
		c6 = c5
		goto t
	}
	nn = *(*int32)(unsafe.Add(a, uint32(r)+4))
	no = 0
	*(*uint8)(unsafe.Add(a, uint32(nn))) = uint8(no)
	goto dJ
dK:
	m.G0 = r + 32
	fz = c6
	goto u
bz:
	fF = s
	fG = X
	fH = aA
	goto bD
bA:
	if s != 0 {
		goto dQ
	}
dR:
	c8 = s + aA
	ap = W - s
	if ap <= 0 {
		aB = s
		Y = ap
		Z = X
		aa = ao
		H = c8
		goto e
	}
	nC = 46
	*(*uint8)(unsafe.Add(a, uint32(c+16+c8))) = uint8(nC)
	fA = c8 + 1
	if ap != 0 {
		goto dS
	}
	fC = s
dT:
	aB = fC
	Y = ap
	Z = X
	aa = ao
	H = fA + ap
	goto e
dQ:
	base.MemoryCopy(m, X, u, s)
	goto dR
dS:
	fB = s + u
	base.MemoryCopy(m, c+16+fA, fB, ap)
	fC = fB
	goto dT
bB:
	da = 0 - s
	if da != 0 {
		goto dU
	}
dV:
	db = c9 - s
	fD = da
	goto bC
dU:
	base.MemoryFill(m, c+16|c9, int32(48), da)
	goto dV
bE:
	m.StepsLeft = b - 1
	Fn12631(m, u)
	a = m.M
	b = m.StepsLeft
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn7212(m, H, R)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		e = R
		f = aB
		g = H
		h = Y
		i = u
		j = Z
		k = aa
		l = U
		n = 26
		goto a
	}
	goto bH
bI:
	nL = *(*int32)(unsafe.Add(a, uint32(R)))
	S = nL
	aC = c + 16
	goto bJ
bK:
	m.StepsLeft = b - 1
	nN = Fn9457(m, S, aC, H)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		e = R
		f = S
		g = H
		h = Y
		i = aC
		j = Z
		k = aa
		l = U
		n = 27
		goto a
	}
	goto bL
bM:
	fI = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if fI == 0 {
		goto b
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if nQ < 1024 {
		goto b
	}
	bY = fI
	goto bN
bO:
	dd = 0
	nS = m.G1
	if nS == 2 {
		goto dW
	}
	de = bY
	df = S
	fJ = dd
	fK = dd
dX:
	n1 = m.G1
	if n1 == 2 {
		goto dY
	}
	fL = dd
dZ:
	n8 = m.G1
	if n8 == 0 {
		goto d0
	}
	dg = df
	dh = fJ
	di = fK
d1:
	ob = m.G1
	fM = 0
	if base.B2i32(ob == fM)|base.B2i32(fL == fM) != 0 {
		goto d2
	}
d3:
	oe = m.G1
	if oe == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	oo = m.G1
	if oo == 1 {
		e = bY
		f = S
		g = H
		h = Y
		i = aC
		j = Z
		k = aa
		l = U
		n = 28
		goto a
	}
	goto bP
dW:
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV - 16
	nW = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(nW)))
	nX = *(*int32)(unsafe.Add(a, uint32(bZ)))
	nY = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	nZ = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	n0 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	de = nX
	df = nY
	fJ = n0
	fK = nZ
	goto dX
d5:
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(og))) = 0
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj + 4
	ok = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = de
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = di
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = dh
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on + 16
	goto v
dY:
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 - 4
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	fL = n7
	goto dZ
d0:
	n9 = m.G0
	b0 = n9 - 16
	m.G0 = b0
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = df
	oa = *(*int32)(unsafe.Add(a, _consts[41]))
	dg = oa
	dh = b0 + 12
	di = b0
	goto d1
d2:
	fN = 1
	m.StepsLeft = b - 1
	oc = Fn10891(m, de, dg, fN, dh)
	a = m.M
	b = m.StepsLeft
	od = m.G1
	if od == fN {
		goto d5
	}
	goto d3
d4:
	m.G0 = di + 16
	goto v
bQ:
	m.StepsLeft = b - 1
	oq = Fn9415(m, S, 0)
	a = m.M
	b = m.StepsLeft
	or = m.G1
	if or == 1 {
		e = bY
		f = S
		g = H
		h = Y
		i = aC
		j = Z
		k = aa
		l = U
		n = 29
		goto a
	}
	goto b
bR:
	m.G0 = c - -64
	goto bS
}
func Fn8022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, gD, gE, gF, gG, gH, v, gI, gJ, gK, gL, gM, gN, gO, gP, gQ int32
	var gR, gS, gT, gU, gV, aE, cI, cJ, cK, cL, bg, aF, bh, ee, cM, cN int32
	var ef, cO, cP, gW, gX, gY, gZ, g0, g1, g2, d, g3, eg, cQ, bi, cR int32
	var t, g4, eh, ei, s, e, A, f, aa, cS, bj, bk, cT, ab, g5, bl int32
	var aG, g6, bm, ej, aH, I, cU, w, g7, g8, aI, g9, ek, cV, bn, ha int32
	var el, em, hb, hc, hd, he, hf, bo, hg, hh, hi, hj, ae, bp, cW, en int32
	var hk, hl, hm, hn, ho, hp, hq, cX, hr, cY, hs, bq, br, eo, ht, ep int32
	var hu, bs, cZ, hv, eq, hw, hx, c0, hy, hz, c1, hA, er, hB, hC, es int32
	var et, eu, hD, hE, hF, hG, hH, hI, bt, hJ, hK, hL, hM, hN, F, c int32
	var hO, aJ, hP, aK, ev, hQ, c2, c3, G, hR, c4, ew, ex, c5, af, hS int32
	var c6, hT, hU, hV, hW, hX, ey, hY, hZ, ez, eA, h0, h1, h2, h3, h4 int32
	var h5, h6, eB, h7, h8, eC, h9, bu, bv, ia, ib, eD, bw, ic, eE, id int32
	var ie, eF, c7, ig, ih, ii, ij, ik, il, im, eG, in, io, ip, eH, eI int32
	var iq, J, ir, is, it, iu, eJ, ag, bx, iv, by, iw, ix, bz, aL, aM int32
	var iy, iz, iA, bA, iB, eK, iC, eL, eM, ah, bB, bC, bD, iD, eN, eO int32
	var eP, eQ, c8, aN, ai, bE, iE, eR, iF, K, bF, iG, c9, da, eS, eT int32
	var aj, db, iH, dc, iI, iJ, iK, iL, iM, eU, iN, iO, eV, eW, iP, iQ int32
	var iR, iS, iT, iU, iV, eX, iW, iX, eY, iY, bG, bH, iZ, i0, eZ, bI int32
	var i1, e0, i2, i3, e1, dd, i4, i5, i6, i7, i8, i9, ja, e2, jb, jc int32
	var jd, e3, je, L, jf, jg, e4, jh, e5, ak, bJ, ji, bK, jj, jk, bL int32
	var aO, aP, jl, jm, jn, bM, jo, e6, jp, e7, e8, bN, al, bO, bP, e9 int32
	var jq, fa, de, df, am, an, bQ, jr, js, jt, ju, bR, ao, ap, jv, jw int32
	var jx, jy, jz, jA, dg, jB, jC, jD, bS, dh, di, jE, jF, jG, jH, jI int32
	var jJ, jK, jL, fb, fc, jM, jN, fd, jO, jP, jQ, jR, jS, jT, jU, dj int32
	var jV, jW, jX, fe, jY, aQ, jZ, dk, ff, bT, dl, dm, j0, fg, fh, fi int32
	var B, dn, do, aR, U, j1, dp, j2, j3, j4, j5, j6, aS, j7, j8, j9 int32
	var ka, kb, dq, dr, bU, fj, fk, kc, kd, ke, kf, kg, kh, ki, fl, kj int32
	var kk, ds, fm, kl, km, kn, dt, du, ko, fn, kp, kq, fo, kr, ks, kt int32
	var ku, kv, kw, kx, aT, ky, kz, kA, fp, kB, u, kC, fq, kD, kE, fr int32
	var bV, y, kF, bW, kG, dv, dw, kH, kI, aq, kJ, kK, dx, dy, kL, kM int32
	var ac, ad, kN, dz, bX, aU, kO, dA, dB, kP, kQ, dC, kR, fs, dD, bY int32
	var bZ, ar, kS, dE, dF, kT, kU, dG, kV, ft, dH, kW, kX, kY, N, O int32
	var b0, P, dI, b1, aV, as, H, kZ, fu, k0, Q, b2, k1, dJ, dK, fv int32
	var fw, at, dL, k2, dM, k3, k4, k5, k6, k7, fx, k8, k9, fy, fz, la int32
	var lb, lc, ld, le, lf, lg, fA, lh, li, fB, lj, b3, b4, lk, ll, fC int32
	var b5, lm, fD, ln, lo, fE, dN, lp, lq, lr, ls, lt, lu, lv, fF, lw int32
	var lx, ly, fG, lz, R, lA, lB, fH, lC, fI, au, b6, lD, b7, lE, lF int32
	var b8, aW, aX, lG, lH, lI, b9, lJ, fJ, lK, fK, fL, ca, av, cb, cc int32
	var fM, lL, fN, dO, cd, aY, aw, ce, lM, fO, lN, S, cf, lO, dP, dQ int32
	var fP, fQ, ax, dR, lP, dS, lQ, lR, lS, lT, lU, fR, lV, lW, fS, fT int32
	var lX, lY, lZ, l8, l9, ma, mb, fU, mc, md, fV, me, cg, ch, mf, mg int32
	var fW, ci, mh, fX, mi, mj, fY, dT, mk, ml, mm, mn, mo, mp, mq, fZ int32
	var mr, ms, mt, f0, mu, T, mv, mw, f1, mx, f2, ay, cj, my, ck, mz int32
	var mA, cl, aZ, a0, mB, mC, mD, cm, mE, f3, mF, f4, f5, cn, az, co int32
	var cp, f6, mG, f7, dU, dV, a1, a2, cq, mH, mI, mJ, mK, cr, a3, a4 int32
	var mL, f8, mM, mN, mO, mP, mQ, cs, mR, mS, mT, mU, ct, cu, cv, f9 int32
	var mV, a5, mW, mX, mY, mZ, m0, m1, m2, dW, m3, ga, gb, m4, m5, aA int32
	var m6, dX, m7, gc, m8, dY, a6, m9, na, nb, gd, nc, a7, nd, ge, ne int32
	var gf, nf, gg, a8, ng, gh, gi, gj, gk, nh, ni, nj, nk, nl, nm, cw int32
	var nn, no, np, dZ, nq, cx, nr, gl, a9, C, ba, D, z, E, V, W int32
	var X, Y, ns, nt, gm, bb, aB, nu, gn, nv, gp, nw, nx, ny, nz, nA int32
	var d0, nB, nC, nD, bc, d1, gq, nE, nF, nG, nH, nI, nJ, nK, gr, nL int32
	var bd, nM, gs, gt, nN, nO, cy, nP, gu, nQ, nR, cz, nS, nT, nU, nV int32
	var nW, nX, d2, nY, nZ, n0, d3, n1, cA, n2, d4, d5, n3, n4, n5, be int32
	var n6, n7, n8, n9, d6, oa, cB, bf, ob, oc, d7, od, oe, of, og, oh int32
	var cC, oi, oj, ok, ol, aC, cD, d8, gv, om, on, oo, op, oq, or, os int32
	var d9, ot, ea, ou, cE, cF, gw, ov, gx, ow, cG, eb, ox, gy, oy, oz int32
	var ec, oA, oB, ed, oC, gz, oD, oE, gA, gB, gC, oF, oG, oH, oI, oJ int32
	var oK, cH, oL, oM, oN, oO, oP, aD, oQ, g, h, i, j, k, l, n int32
	var o, p, q, r, oR, oS, oT, oU, oV, oW, x, oX, oY, oZ int32
	Z = 0
	gD = m.G1
	if gD == 2 {
		goto R
	}
	aE = l0
	cI = l1
	cJ = l2
	cK = l3
	cL = l4
	bg = l5
	aF = l6
	bh = l7
	ee = Z
	cM = Z
	cN = Z
	ef = Z
	cO = Z
	cP = Z
S:
	gW = m.G1
	if gW == 2 {
		goto T
	}
	d = Z
U:
	g3 = m.G1
	if g3 == 0 {
		goto V
	}
	bi = cJ
	cR = ee
	t = ef
W:
	g4 = m.G1
	if g4 == 0 {
		goto X
	}
	eh = bi
	ei = cP
Y:
	s = aE
	e = cI
	A = eh
	f = cK
	aa = cL
	cS = cR
	bj = cM
	bk = cN
	cT = cO
	ab = ei
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = m.G1
	if g5 == 0 {
		goto Z
	}
	aH = cS
	I = bj
	cU = bk
	w = cT
aa:
	g7 = m.G1
	if g7 == 0 {
		goto ab
	}
	cV = cU
	bn = ab
ac:
	ha = m.G1
	el = 0
	if base.B2i32(ha == el)|base.B2i32(d == el) != 0 {
		goto ad
	}
ae:
	hN = m.G1
	if hN == 0 {
		goto af
	}
	F = cV
	c = bn
e:
	hO = m.G1
	if hO != 0 {
		goto ag
	}
	aJ = I - 1
ah:
	hP = m.G1
	if hP == 0 {
		goto ai
	}
	c2 = A
	c3 = aJ
	G = aH
aj:
	hR = m.G1
	if hR == 0 {
		goto ak
	}
	c5 = c2
	af = c3
al:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(d == 1) != 0 {
		goto am
	}
	J = I
an:
	ir = m.G1
	if ir == 0 {
		goto ao
	}
	ag = c5
	bx = F
ap:
	iv = m.G1
	if iv == 0 {
		goto aq
	}
	bz = af
	aL = J
	aM = bx
ar:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(d == 2) != 0 {
		goto as
	}
	bA = bz
at:
	iB = m.G1
	if iB == 0 {
		goto au
	}
	eL = ag
	eM = bA
av:
	ah = eL
	bB = eM
	bC = aL
	bD = aM
f:
	iD = m.G1
	if iD != 0 {
		goto aw
	}
	eN = G + 16
	if ah != 0 {
		goto ax
	}
	eO = eN
ay:
	eP = eN
	eQ = eO
az:
	c8 = eP
	aN = bC
	ai = bD
	bE = eQ
p:
	iE = m.G1
	if iE == 0 {
		goto aA
	}
	K = bE
	bF = c8
aB:
	iG = m.G1
	if iG == 0 {
		goto aC
	}
	aj = bF
	db = G
aD:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(d == 3) != 0 {
		goto aE
	}
	L = aN
aF:
	jf = m.G1
	if jf == 0 {
		goto aG
	}
	ak = db
	bJ = ai
aH:
	ji = m.G1
	if ji == 0 {
		goto aI
	}
	bL = aj
	aO = L
	aP = bJ
aJ:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(d == 4) != 0 {
		goto aK
	}
	bM = bL
aL:
	jo = m.G1
	if jo == 0 {
		goto aM
	}
	e7 = bM
	e8 = ak
aN:
	bN = e7
	al = e8
	bO = aO
	bP = aP
g:
	if al != 0 {
		goto aO
	}
	e9 = K + 16
aP:
	jq = m.G1
	if jq != 0 {
		goto aQ
	}
	fa = e9
aR:
	de = bN
	df = al
	am = bO
	an = bP
	bQ = fa
q:
	jr = m.G1
	if jr == 0 {
		goto aS
	}
	bR = bQ
	ao = de
	ap = df
aT:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(d == 5) != 0 {
		goto aU
	}
	aQ = bR
aV:
	jZ = m.G1
	if jZ == 0 {
		goto aW
	}
	dk = aQ
	ff = ao
	bT = ap
	dl = am
	dm = an
aX:
	j0 = m.G1
	if j0 == 0 {
		goto aY
	}
	fi = ff
aZ:
	B = dk
	dn = fi
	do = bT
	aR = dl
	U = dm
a0:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(d == 6) != 0 {
		goto a1
	}
	u = do
a2:
	kC = m.G1
	if kC == 0 {
		goto a3
	}
	bV = dn
	y = w
a4:
	kF = m.G1
	if kF == 0 {
		goto a5
	}
	bW = bV
a6:
	kG = m.G1
	if kG == 0 {
		goto a7
	}
	dw = bW
a8:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(d == 7) != 0 {
		goto a9
	}
ba:
	aq = dw
r:
	kJ = m.G1
	if kJ == 0 {
		goto bb
	}
	dy = f
bc:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(d == 8) != 0 {
		goto bd
	}
be:
	ac = dy
	ad = aq
h:
	kN = m.G1
	if kN == 0 {
		goto bf
	}
	bX = e
	aU = aR
bg:
	kO = m.G1
	if kO == 0 {
		goto bh
	}
	dB = bX
bi:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(d == 9) != 0 {
		goto bj
	}
bk:
	dC = dB
s:
	kR = m.G1
	if kR == 0 {
		goto bl
	}
	bY = s
	bZ = dC
	ar = aU
bm:
	kS = m.G1
	if kS == 0 {
		goto bn
	}
	dF = bY
bo:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(d == 10) != 0 {
		goto bp
	}
bq:
	dG = dF
t:
	kV = m.G1
	if kV == 0 {
		goto br
	}
	dH = dG
bs:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(d == 11) != 0 {
		goto bt
	}
bu:
	kY = m.G1
	if kY == 0 {
		aD = u
		goto b
	}
	N = dH
	O = bZ
	b0 = B
	P = ac
	dI = ad
	b1 = u
	aV = ar
	as = U
	H = y
u:
	kZ = m.G1
	if kZ == 0 {
		goto bv
	}
	Q = b0
	b2 = dI
bw:
	k1 = m.G1
	if k1 == 0 {
		goto bx
	}
	at = b2
	dL = b1
by:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(d == 12) != 0 {
		goto bz
	}
	R = aV
bA:
	lA = m.G1
	if lA == 0 {
		goto bB
	}
	au = dL
	b6 = as
bC:
	lD = m.G1
	if lD == 0 {
		goto bD
	}
	b8 = at
	aW = R
	aX = b6
bE:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(d == 13) != 0 {
		goto bF
	}
	b9 = b8
bG:
	lJ = m.G1
	if lJ == 0 {
		goto bH
	}
	fK = b9
	fL = au
bI:
	ca = fK
	av = fL
	cb = aW
	cc = aX
i:
	if av != 0 {
		goto bJ
	}
	fM = Q + 16
bK:
	lL = m.G1
	if lL != 0 {
		goto bL
	}
	fN = fM
bM:
	dO = ca
	cd = av
	aY = cb
	aw = cc
	ce = fN
v:
	lM = m.G1
	if lM == 0 {
		goto bN
	}
	S = ce
	cf = dO
bO:
	lO = m.G1
	if lO == 0 {
		goto bP
	}
	ax = cf
	dR = cd
bQ:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(d == 14) != 0 {
		goto bR
	}
	T = aY
bS:
	mv = m.G1
	if mv == 0 {
		goto bT
	}
	ay = dR
	cj = aw
bU:
	my = m.G1
	if my == 0 {
		goto bV
	}
	cl = ax
	aZ = T
	a0 = cj
bW:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(d == 15) != 0 {
		goto bX
	}
	cm = cl
bY:
	mE = m.G1
	if mE == 0 {
		goto bZ
	}
	f4 = cm
	f5 = ay
b0:
	cn = f4
	az = f5
	co = aZ
	cp = a0
j:
	if az != 0 {
		goto b1
	}
	f6 = S + 16
b2:
	mG = m.G1
	if mG != 0 {
		goto b3
	}
	f7 = f6
b4:
	dU = cn
	dV = az
	a1 = co
	a2 = cp
	cq = f7
w:
	mH = m.G1
	if mH == 0 {
		goto b5
	}
	cr = cq
	a3 = dU
	a4 = dV
b6:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(d == 16) != 0 {
		goto b7
	}
	cx = cr
b8:
	nr = m.G1
	if cx != 0 {
		goto b9
	}
	gl = 1
ca:
	if gl == 0 {
		s = N
		e = O
		A = cx
		f = P
		aa = a3
		cS = a4
		bj = a1
		bk = a2
		cT = H
		ab = c
		goto o
	}
	a9 = N
	C = O
	ba = cx
	D = P
	z = a3
	E = a4
	V = a1
	W = a2
	X = H
	Y = c
c:
	ns = m.G1
	if ns == 0 {
		goto cb
	}
	bb = a9
	aB = ba
cc:
	nu = m.G1
	if bb != 0 {
		goto cd
	}
	gn = 1
ce:
	if gn == 0 {
		cB = bb
		bf = E
		goto k
	}
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(d == 17) != 0 {
		goto cf
	}
	cA = bb
cg:
	n2 = m.G1
	if n2 == 0 {
		goto ch
	}
	d5 = cA
ci:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(d == 18) != 0 {
		goto cj
	}
	be = d5
ck:
	n6 = m.G1
	if n6|be&-3 == 0 {
		cB = be
		bf = E
		goto k
	}
	n7 = m.G1
	if base.B2i32(n7 == 0)|base.B2i32(d == 19) != 0 {
		goto cl
	}
	d6 = E
cm:
	oa = m.G1
	if oa == 0 {
		aD = d6
		goto b
	}
	cB = be
	bf = d6
k:
	ob = m.G1
	if ob|bh == 0 {
		goto cn
	}
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(d == 20) != 0 {
		goto co
	}
cp:
	oP = m.G1
	if oP == 0 {
		goto cq
	}
	aD = bf
b:
	oQ = m.G1
	if oQ == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 56
	gH = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(v)))
	gJ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(v)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(v)+16))
	gM = *(*int32)(unsafe.Add(a, uint32(v)+20))
	gN = *(*int32)(unsafe.Add(a, uint32(v)+24))
	gO = *(*int32)(unsafe.Add(a, uint32(v)+28))
	gP = *(*int32)(unsafe.Add(a, uint32(v)+32))
	gQ = *(*int32)(unsafe.Add(a, uint32(v)+36))
	gR = *(*int32)(unsafe.Add(a, uint32(v)+40))
	gS = *(*int32)(unsafe.Add(a, uint32(v)+44))
	gT = *(*int32)(unsafe.Add(a, uint32(v)+48))
	gU = *(*int32)(unsafe.Add(a, uint32(v)+52))
	gV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aE = gI
	cI = gV
	cJ = gJ
	cK = gK
	cL = gL
	bg = gM
	aF = gN
	bh = gO
	ee = gP
	cM = gQ
	cN = gR
	ef = gS
	cO = gT
	cP = gU
	goto S
a:
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = r
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV + 4
	oW = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = bg
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = bh
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+52)) = q
	oX = m.G2
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oX))) = oZ + 56
	m.StepsLeft = b
	return 0
T:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	d = g2
	goto U
V:
	eg = m.G0
	cQ = eg - 16
	m.G0 = cQ
	*(*int32)(unsafe.Add(a, uint32(cQ)+8)) = cJ
	bi = base.B2i32(aE == 0)
	cR = eg
	t = cQ
	goto W
X:
	if bi != 0 {
		a9 = aE
		C = cI
		ba = bi
		D = cK
		z = cL
		E = cR
		V = cM
		W = cN
		X = cO
		Y = cP
		goto c
	}
	eh = aE
	ei = 0
	goto Y
Z:
	bl = A + 8
	aG = *(*int32)(unsafe.Add(a, uint32(bl)))
	if aG == 0 {
		a9 = s
		C = e
		ba = A
		D = f
		z = aa
		E = aG
		V = bj
		W = bk
		X = bl
		Y = ab
		goto c
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	bm = g6 & 15
	ej = base.B2i32(bm == 7)
	if bm == 7 {
		a9 = s
		C = e
		ba = A
		D = f
		z = aa
		E = aG
		V = bm
		W = ej
		X = bl
		Y = ab
		goto c
	}
	aH = aG
	I = bm
	cU = ej
	w = bl
	goto aa
ab:
	if ab != 0 {
		F = cU
		c = ab
		goto e
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(A)))
	aI = int32(uint32(g8)>>18) & 3
	g9 = base.B2i32(aF == 0)
	if aF == 0 {
		F = g9
		c = aI
		goto e
	}
	ek = base.B2i32(aI == 1)
	if aI == 1 {
		F = ek
		c = aI
		goto e
	}
	if bh != 0 {
		cV = ek
		bn = aI
		goto ac
	}
	aD = 2
	goto b
ad:
	em = 0
	hb = m.G1
	if hb == 2 {
		goto cs
	}
	ae = e
	bp = aa
	cW = bn
	en = em
ct:
	hk = m.G1
	if hk == 2 {
		goto cu
	}
	cX = em
cv:
	hr = m.G1
	if hr == 0 {
		goto cw
	}
	bs = cW
	cZ = en
cx:
	hv = m.G1
	eq = 0
	if base.B2i32(hv == eq)|base.B2i32(cX == eq) != 0 {
		goto cy
	}
	c0 = bs
cz:
	hy = m.G1
	if hy == 0 {
		goto cA
	}
	c1 = bp
cB:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(cX == 1) != 0 {
		goto cC
	}
cD:
	hC = m.G1
	if hC == 0 {
		goto cE
	}
cF:
	hM = m.G1
	if hM == 1 {
		g = s
		h = e
		i = A
		j = f
		k = aa
		l = aH
		n = I
		o = cV
		p = w
		q = bn
		r = 0
		goto a
	}
	goto ae
cs:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 16
	hf = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = *(*int32)(unsafe.Add(a, uint32(bo)))
	hh = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	hj = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	ae = hg
	bp = hj
	cW = hh
	en = hi
	goto ct
x:
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = eu
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 4
	hI = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ae
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = es
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = et
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = cZ
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 16
	goto cF
cu:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 4
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	cX = hq
	goto cv
cw:
	cY = 0
	if ae == cY {
		bq = cY
		goto y
	}
	if ae&3 != 0 {
		bq = cY
		goto y
	}
	hs = *(*int32)(unsafe.Add(a, uint32(ae)))
	bq = base.B2i32(hs&31 == 3)
y:
	br = cW << 2 & 12
	if bq != 0 {
		goto cG
	}
	eo = br + 27748004
cH:
	ht = *(*int32)(unsafe.Add(a, uint32(eo)))
	if bq != 0 {
		goto cI
	}
	ep = br + 27747972
cJ:
	hu = *(*int32)(unsafe.Add(a, uint32(ep)))
	bs = hu
	cZ = ht
	goto cx
cG:
	eo = br + 27748020
	goto cH
cI:
	ep = br + 27747988
	goto cJ
cy:
	m.StepsLeft = b - 1
	hw = Fn9426(m, cZ, bs)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		es = bp
		et = bs
		eu = 0
		goto x
	}
	c0 = hw
	goto cz
cA:
	m.StepsLeft = b - 1
	hz = Fn5148(m, bp)
	a = m.M
	b = m.StepsLeft
	c1 = hz
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn5149(m, c0, ae, c1)
	a = m.M
	b = m.StepsLeft
	er = 1
	hB = m.G1
	if hB == er {
		es = c1
		et = c0
		eu = er
		goto x
	}
	goto cD
cE:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	aJ = aa
	goto ah
ai:
	switch aJ {
	case 0:
		dk = A
		ff = aJ
		bT = aH
		dl = I
		dm = F
		goto aX
	default:
		B = A
		dn = aJ
		do = aH
		aR = I
		U = F
		goto a0
	case 4:
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A+4)))
	ev = base.B2i32(aK == 0)
	if aK == 0 {
		N = s
		O = e
		b0 = A
		P = f
		dI = ev
		b1 = aK
		aV = I
		as = F
		H = w
		goto u
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+2)))
	c2 = base.B2i32(hQ&1 == 0)
	c3 = ev
	G = aK
	goto aj
ak:
	if c2 == 0 {
		goto cK
	}
	ex = c3
cL:
	c8 = ex
	aN = I
	ai = F
	bE = G + 16
	goto p
cM:
	c5 = ew
	af = c4
	goto al
cK:
	c4 = G + 96
	ew = *(*int32)(unsafe.Add(a, uint32(c4)))
	if ew != 0 {
		goto cM
	}
	ex = c4
	goto cL
am:
	c6 = 0
	hT = m.G1
	if hT == 2 {
		goto cN
	}
	ez = c6
	eA = c6
cO:
	h0 = m.G1
	if h0 == 2 {
		goto cP
	}
	eB = c6
cQ:
	h7 = m.G1
	if h7 == 0 {
		goto cR
	}
	bu = ez
	bv = eA
cS:
	ia = m.G1
	if ia == 0 {
		goto cT
	}
	bw = bu
cU:
	ic = m.G1
	eE = 0
	if base.B2i32(ic == eE)|base.B2i32(eB == eE) != 0 {
		goto cV
	}
	eF = bw
cW:
	c7 = eF
z:
	ig = m.G1
	if ig == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	eI = 1
	iq = m.G1
	if iq == eI {
		g = s
		h = e
		i = c5
		j = f
		k = af
		l = G
		n = I
		o = F
		p = w
		q = c
		r = eI
		goto a
	}
	J = eH
	goto an
cN:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 8
	hX = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(ey)))
	hZ = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	ez = hY
	eA = hZ
	goto cO
cY:
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = 0
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 4
	im = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = bw
	*(*int32)(unsafe.Add(a, uint32(eG)+4)) = bv
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 8
	eH = 0
	goto A
cP:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 4
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	eB = h6
	goto cQ
cR:
	h8 = m.G0
	eC = h8 - 16
	m.G0 = eC
	h9 = *(*int32)(unsafe.Add(a, _consts[42]))
	bu = h9
	bv = eC
	goto cS
cT:
	if bu == 0 {
		goto cZ
	}
	ib = *(*int32)(unsafe.Add(a, _consts[43]))
	if ib == 0 {
		c7 = bu
		goto z
	}
	m.StepsLeft = b - 1
	eD = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = eD
	bw = eD
	goto cU
cZ:
	c7 = 28489568
	goto z
cV:
	m.StepsLeft = b - 1
	id = Fn11085(m, bw)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		goto cY
	}
	eF = id
	goto cW
cX:
	m.G0 = bv + 16
	eH = c7
	goto A
ao:
	if J == 0 {
		goto B
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(J+72))))
	if is != 0 {
		goto B
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(J+73))))
	if it == 0 {
		c8 = af
		aN = J
		ai = F
		bE = G + 16
		goto p
	}
B:
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	eJ = 0
	ag = eJ
	bx = base.B2i32(iu&1 == eJ)
	goto ap
aq:
	if bx != 0 {
		ah = ag
		bB = af
		bC = J
		bD = bx
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(af)))
	iw = base.B2i32(by == 0)
	if by == 0 {
		ah = ag
		bB = by
		bC = J
		bD = iw
		goto f
	}
	ix = *(*int32)(unsafe.Add(a, uint32(J)))
	bz = by
	aL = ix
	aM = t + 12
	goto ar
as:
	m.StepsLeft = b - 1
	iz = Fn9322(m, bz, aL, aM)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		g = s
		h = e
		i = ag
		j = f
		k = bz
		l = G
		n = aL
		o = aM
		p = w
		q = c
		r = 2
		goto a
	}
	bA = iz
	goto at
au:
	eK = base.B2i32(bA == 0)
	if bA == 0 {
		ah = ag
		bB = eK
		bC = aL
		bD = aM
		goto f
	}
	iC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eL = iC
	eM = eK
	goto av
aw:
	eP = bB
	eQ = ah
	goto az
ax:
	eO = ah
	goto ay
aA:
	eR = *(*int32)(unsafe.Add(a, uint32(bE+44)))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+2)))
	K = eR
	bF = base.B2i32(iF&1 == 0)
	goto aB
aC:
	if bF == 0 {
		goto c0
	}
	eS = bF
	eT = G
c1:
	de = eS
	df = eT
	am = aN
	an = ai
	bQ = K + 16
	goto q
c2:
	aj = c9
	db = da
	goto aD
c0:
	c9 = K + 96
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if da != 0 {
		goto c2
	}
	eS = c9
	eT = da
	goto c1
aE:
	dc = 0
	iI = m.G1
	if iI == 2 {
		goto c3
	}
	eV = dc
	eW = dc
c4:
	iP = m.G1
	if iP == 2 {
		goto c5
	}
	eX = dc
c6:
	iW = m.G1
	if iW == 0 {
		goto c7
	}
	bG = eV
	bH = eW
c8:
	iZ = m.G1
	if iZ == 0 {
		goto c9
	}
	bI = bG
da:
	i1 = m.G1
	e0 = 0
	if base.B2i32(i1 == e0)|base.B2i32(eX == e0) != 0 {
		goto db
	}
	e1 = bI
dc:
	dd = e1
C:
	i4 = m.G1
	if i4 == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	je = m.G1
	if je == 1 {
		g = s
		h = e
		i = K
		j = f
		k = aj
		l = db
		n = aN
		o = ai
		p = w
		q = c
		r = 3
		goto a
	}
	L = e3
	goto aF
c3:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 8
	iM = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(iM)))
	iN = *(*int32)(unsafe.Add(a, uint32(eU)))
	iO = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	eV = iN
	eW = iO
	goto c4
de:
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = 0
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 4
	ja = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = bI
	*(*int32)(unsafe.Add(a, uint32(e2)+4)) = bH
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 8
	e3 = 0
	goto D
c5:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 4
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	eX = iV
	goto c6
c7:
	iX = m.G0
	eY = iX - 16
	m.G0 = eY
	iY = *(*int32)(unsafe.Add(a, _consts[42]))
	bG = iY
	bH = eY
	goto c8
c9:
	if bG == 0 {
		goto df
	}
	i0 = *(*int32)(unsafe.Add(a, _consts[43]))
	if i0 == 0 {
		dd = bG
		goto C
	}
	m.StepsLeft = b - 1
	eZ = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = eZ
	bI = eZ
	goto da
df:
	dd = 28489568
	goto C
db:
	m.StepsLeft = b - 1
	i2 = Fn11085(m, bI)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		goto de
	}
	e1 = i2
	goto dc
dd:
	m.G0 = bH + 16
	e3 = dd
	goto D
aG:
	if L == 0 {
		goto E
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(L+72))))
	if jg != 0 {
		goto E
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(L+73))))
	if e4 == 0 {
		de = aj
		df = e4
		am = L
		an = ai
		bQ = K + 16
		goto q
	}
E:
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	e5 = 0
	ak = e5
	bJ = base.B2i32(jh&1 == e5)
	goto aH
aI:
	if bJ != 0 {
		bN = aj
		al = ak
		bO = L
		bP = bJ
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aj)))
	jj = base.B2i32(bK == 0)
	if bK == 0 {
		bN = bK
		al = ak
		bO = L
		bP = jj
		goto g
	}
	jk = *(*int32)(unsafe.Add(a, uint32(L)))
	bL = bK
	aO = jk
	aP = t + 12
	goto aJ
aK:
	m.StepsLeft = b - 1
	jm = Fn9322(m, bL, aO, aP)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		g = s
		h = e
		i = K
		j = f
		k = bL
		l = ak
		n = aO
		o = aP
		p = w
		q = c
		r = 4
		goto a
	}
	bM = jm
	goto aL
aM:
	e6 = base.B2i32(bM == 0)
	if bM == 0 {
		bN = e6
		al = ak
		bO = aO
		bP = aP
		goto g
	}
	jp = *(*int32)(unsafe.Add(a, uint32(t)+12))
	e7 = e6
	e8 = jp
	goto aN
aO:
	e9 = al
	goto aP
aQ:
	fa = K
	goto aR
aS:
	js = *(*int32)(unsafe.Add(a, uint32(w)))
	jt = *(*int32)(unsafe.Add(a, uint32(js+32)))
	ju = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	bR = ju
	ao = jt
	ap = t + 8
	goto aT
aU:
	jw = m.G1
	if jw == 2 {
		goto dg
	}
	bS = bR
	dh = ao
	di = ap
dh:
	jE = m.G1
	jF = m.G1
	if jF == 2 {
		goto di
	}
	fb = 0
dj:
	if base.B2i32(jE == 0)|base.B2i32(fb == 0) != 0 {
		goto dk
	}
	fd = bS
dl:
	jO = m.G1
	if jO == 0 {
		goto dm
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	jY = m.G1
	if jY == 1 {
		g = s
		h = e
		i = bR
		j = f
		k = ao
		l = ap
		n = am
		o = an
		p = w
		q = c
		r = 5
		goto a
	}
	aQ = fe
	goto aV
dg:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 12
	jA = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(jA)))
	jB = *(*int32)(unsafe.Add(a, uint32(dg)))
	jC = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	bS = jB
	dh = jC
	di = jD
	goto dh
dn:
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = 0
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + 4
	jU = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = bS
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = dh
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = di
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 12
	fe = 0
	goto F
di:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 4
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	fb = jL
	goto dj
dk:
	fc = 1
	m.StepsLeft = b - 1
	jM = Fn10786(m, bS, dh, di, fc)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == fc {
		goto dn
	}
	fd = jM
	goto dl
dm:
	fe = fd
	goto F
aW:
	if aQ != 0 {
		A = aQ
		aa = ao
		cS = ap
		bj = am
		bk = an
		cT = w
		ab = c
		goto o
	}
	a9 = s
	C = e
	ba = aQ
	D = f
	z = ao
	E = ap
	V = am
	W = an
	X = w
	Y = c
	goto c
aY:
	fg = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	fh = base.B2i32(fg == 3773)
	if fg == 3773 {
		N = s
		O = e
		b0 = dk
		P = f
		dI = fh
		b1 = bT
		aV = dl
		as = dm
		H = w
		goto u
	}
	fi = fh
	goto aZ
a1:
	dp = 0
	j2 = m.G1
	if j2 == 2 {
		goto do
	}
	dq = bg
	dr = 20
	bU = 27854944
	fj = dp
	fk = dp
dp:
	kc = m.G1
	if kc == 2 {
		goto dq
	}
	fl = dp
dr:
	kj = m.G1
	if kj == 0 {
		goto ds
	}
	dt = fj
	du = fk
dt:
	ko = m.G1
	fn = 0
	if base.B2i32(ko == fn)|base.B2i32(fl == fn) != 0 {
		goto du
	}
	fo = bU
dv:
	kr = m.G1
	if kr == 0 {
		goto dw
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	kB = m.G1
	if kB == 1 {
		g = s
		h = e
		i = B
		j = f
		k = dn
		l = do
		n = aR
		o = U
		p = w
		q = c
		r = 6
		goto a
	}
	u = fp
	goto a2
do:
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 - 20
	j6 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(j6)))
	j7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	j8 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	ka = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	kb = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	dq = j7
	dr = j8
	bU = j9
	fj = kb
	fk = ka
	goto dp
dx:
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = 0
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw + 4
	kx = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = dq
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = dr
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = du
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = dt
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + 20
	fp = 0
	goto G
dq:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 4
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	fl = ki
	goto dr
ds:
	kk = m.G0
	ds = kk - 16
	m.G0 = ds
	m.StepsLeft = b - 1
	fm = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ds)+12)) = fm
	kl = *(*int32)(unsafe.Add(a, uint32(fm+28)))
	km = *(*int32)(unsafe.Add(a, uint32(kl+12)))
	kn = *(*int32)(unsafe.Add(a, uint32(km+328)))
	dt = kn
	du = ds
	goto dt
du:
	m.StepsLeft = b - 1
	kp = Fn5553(m, dt, dq, dr, bU)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		goto dx
	}
	fo = kp
	goto dv
dw:
	m.G0 = du + 16
	fp = fo
	goto G
a3:
	fq = u + 20
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(u+16))))
	if kD&1 == 0 {
		goto dy
	}
	fr = fq
dz:
	bV = base.B2i32(f != 10)
	y = fr
	goto a4
dy:
	kE = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = kE
	goto dz
a5:
	if bV != 0 {
		*(*int32)(unsafe.Add(a, uint32(y))) = f
		bW = base.B2i32(f == 0)
		goto a6
	}
	*(*int64)(unsafe.Add(a, uint32(y))) = 42949672970
	ac = f
	ad = bV
	goto h
a7:
	if bW != 0 {
		aq = bW
		goto r
	}
	dv = f & 3
	if dv != 0 {
		aq = dv
		goto r
	}
	dw = dv
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn5546(m, u, f)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		g = s
		h = e
		i = B
		j = f
		k = dw
		l = u
		n = aR
		o = U
		p = y
		q = c
		r = 7
		goto a
	}
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(y+4))) = e
	kK = base.B2i32(e == 0)
	if e == 0 {
		ac = kK
		ad = aq
		goto h
	}
	dx = e & 3
	if dx != 0 {
		ac = dx
		ad = aq
		goto h
	}
	dy = dx
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn5546(m, u, e)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		g = s
		h = e
		i = B
		j = dy
		k = aq
		l = u
		n = aR
		o = U
		p = y
		q = c
		r = 8
		goto a
	}
	goto be
bf:
	dz = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(y+8))) = dz
	bX = base.B2i32(dz == 0)
	aU = dz
	goto bg
bh:
	if bX != 0 {
		dC = bX
		goto s
	}
	dA = aU & 3
	if dA != 0 {
		dC = dA
		goto s
	}
	dB = dA
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn5546(m, u, aU)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		g = s
		h = dB
		i = B
		j = ac
		k = ad
		l = u
		n = aU
		o = U
		p = y
		q = c
		r = 9
		goto a
	}
	goto bk
bl:
	fs = y + 12
	dD = *(*int32)(unsafe.Add(a, uint32(s+16)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = dD
	bY = base.B2i32(dD == 0)
	bZ = fs
	ar = dD
	goto bm
bn:
	if bY != 0 {
		dG = bY
		goto t
	}
	dE = ar & 3
	if dE != 0 {
		dG = dE
		goto t
	}
	dF = dE
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn5546(m, u, ar)
	a = m.M
	b = m.StepsLeft
	kU = m.G1
	if kU == 1 {
		g = dF
		h = bZ
		i = B
		j = ac
		k = ad
		l = u
		n = ar
		o = U
		p = y
		q = c
		r = 10
		goto a
	}
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(y+16))) = B
	ft = B & 3
	if ft != 0 {
		aD = u
		goto b
	}
	dH = ft
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn5546(m, u, B)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		g = dH
		h = bZ
		i = B
		j = ac
		k = ad
		l = u
		n = ar
		o = U
		p = y
		q = c
		r = 11
		goto a
	}
	goto bu
bv:
	fu = *(*int32)(unsafe.Add(a, uint32(b0+16)))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(fu)+2)))
	Q = fu
	b2 = base.B2i32(k0&1 == 0)
	goto bw
bx:
	if b2 == 0 {
		goto dA
	}
	fv = b2
	fw = b1
dB:
	dO = fv
	cd = fw
	aY = aV
	aw = as
	ce = Q + 16
	goto v
dC:
	at = dJ
	dL = dK
	goto by
dA:
	dJ = Q + 96
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if dK != 0 {
		goto dC
	}
	fv = dJ
	fw = dK
	goto dB
bz:
	dM = 0
	k3 = m.G1
	if k3 == 2 {
		goto dD
	}
	fy = dM
	fz = dM
dE:
	la = m.G1
	if la == 2 {
		goto dF
	}
	fA = dM
dG:
	lh = m.G1
	if lh == 0 {
		goto dH
	}
	b3 = fy
	b4 = fz
dI:
	lk = m.G1
	if lk == 0 {
		goto dJ
	}
	b5 = b3
dK:
	lm = m.G1
	fD = 0
	if base.B2i32(lm == fD)|base.B2i32(fA == fD) != 0 {
		goto dL
	}
	fE = b5
dM:
	dN = fE
H:
	lp = m.G1
	if lp == 0 {
		goto dN
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	lz = m.G1
	if lz == 1 {
		g = N
		h = O
		i = Q
		j = P
		k = at
		l = dL
		n = aV
		o = as
		p = H
		q = c
		r = 12
		goto a
	}
	R = fG
	goto bA
dD:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 8
	k7 = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(k7)))
	k8 = *(*int32)(unsafe.Add(a, uint32(fx)))
	k9 = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	fy = k8
	fz = k9
	goto dE
dO:
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = 0
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 4
	lv = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = b5
	*(*int32)(unsafe.Add(a, uint32(fF)+4)) = b4
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 8
	fG = 0
	goto I
dF:
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld - 4
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	fA = lg
	goto dG
dH:
	li = m.G0
	fB = li - 16
	m.G0 = fB
	lj = *(*int32)(unsafe.Add(a, _consts[42]))
	b3 = lj
	b4 = fB
	goto dI
dJ:
	if b3 == 0 {
		goto dP
	}
	ll = *(*int32)(unsafe.Add(a, _consts[43]))
	if ll == 0 {
		dN = b3
		goto H
	}
	m.StepsLeft = b - 1
	fC = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = fC
	b5 = fC
	goto dK
dP:
	dN = 28489568
	goto H
dL:
	m.StepsLeft = b - 1
	ln = Fn11085(m, b5)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		goto dO
	}
	fE = ln
	goto dM
dN:
	m.G0 = b4 + 16
	fG = dN
	goto I
bB:
	if R == 0 {
		goto J
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(R+72))))
	if lB != 0 {
		goto J
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(R+73))))
	if fH == 0 {
		dO = at
		cd = fH
		aY = R
		aw = as
		ce = Q + 16
		goto v
	}
J:
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	fI = 0
	au = fI
	b6 = base.B2i32(lC&1 == fI)
	goto bC
bD:
	if b6 != 0 {
		ca = at
		av = au
		cb = R
		cc = b6
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(at)))
	lE = base.B2i32(b7 == 0)
	if b7 == 0 {
		ca = b7
		av = au
		cb = R
		cc = lE
		goto i
	}
	lF = *(*int32)(unsafe.Add(a, uint32(R)))
	b8 = b7
	aW = lF
	aX = t + 12
	goto bE
bF:
	m.StepsLeft = b - 1
	lH = Fn9322(m, b8, aW, aX)
	a = m.M
	b = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		g = N
		h = O
		i = Q
		j = P
		k = b8
		l = au
		n = aW
		o = aX
		p = H
		q = c
		r = 13
		goto a
	}
	b9 = lH
	goto bG
bH:
	fJ = base.B2i32(b9 == 0)
	if b9 == 0 {
		ca = fJ
		av = au
		cb = aW
		cc = aX
		goto i
	}
	lK = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fK = fJ
	fL = lK
	goto bI
bJ:
	fM = av
	goto bK
bL:
	fN = Q
	goto bM
bN:
	fO = *(*int32)(unsafe.Add(a, uint32(ce+44)))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(fO)+2)))
	S = fO
	cf = base.B2i32(lN&1 == 0)
	goto bO
bP:
	if cf == 0 {
		goto dQ
	}
	fP = cf
	fQ = cd
dR:
	dU = fP
	dV = fQ
	a1 = aY
	a2 = aw
	cq = S + 16
	goto w
dS:
	ax = dP
	dR = dQ
	goto bQ
dQ:
	dP = S + 96
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if dQ != 0 {
		goto dS
	}
	fP = dP
	fQ = dQ
	goto dR
bR:
	dS = 0
	lQ = m.G1
	if lQ == 2 {
		goto dT
	}
	fS = dS
	fT = dS
dU:
	lX = m.G1
	if lX == 2 {
		goto dV
	}
	fU = dS
dW:
	mc = m.G1
	if mc == 0 {
		goto dX
	}
	cg = fS
	ch = fT
dY:
	mf = m.G1
	if mf == 0 {
		goto dZ
	}
	ci = cg
d0:
	mh = m.G1
	fX = 0
	if base.B2i32(mh == fX)|base.B2i32(fU == fX) != 0 {
		goto d1
	}
	fY = ci
d2:
	dT = fY
K:
	mk = m.G1
	if mk == 0 {
		goto d3
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	mu = m.G1
	if mu == 1 {
		g = N
		h = O
		i = S
		j = P
		k = ax
		l = dR
		n = aY
		o = aw
		p = H
		q = c
		r = 14
		goto a
	}
	T = f0
	goto bS
dT:
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT - 8
	lU = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(lU)))
	lV = *(*int32)(unsafe.Add(a, uint32(fR)))
	lW = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	fS = lV
	fT = lW
	goto dU
d4:
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = 0
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + 4
	mq = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = ci
	*(*int32)(unsafe.Add(a, uint32(fZ)+4)) = ch
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt + 8
	f0 = 0
	goto L
dV:
	lY = m.G2
	lZ = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l8 - 4
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	fU = mb
	goto dW
dX:
	md = m.G0
	fV = md - 16
	m.G0 = fV
	me = *(*int32)(unsafe.Add(a, _consts[42]))
	cg = me
	ch = fV
	goto dY
dZ:
	if cg == 0 {
		goto d5
	}
	mg = *(*int32)(unsafe.Add(a, _consts[43]))
	if mg == 0 {
		dT = cg
		goto K
	}
	m.StepsLeft = b - 1
	fW = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = fW
	ci = fW
	goto d0
d5:
	dT = 28489568
	goto K
d1:
	m.StepsLeft = b - 1
	mi = Fn11085(m, ci)
	a = m.M
	b = m.StepsLeft
	mj = m.G1
	if mj == 1 {
		goto d4
	}
	fY = mi
	goto d2
d3:
	m.G0 = ch + 16
	f0 = dT
	goto L
bT:
	if T == 0 {
		goto M
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(T+72))))
	if mw != 0 {
		goto M
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(T+73))))
	if f1 == 0 {
		dU = ax
		dV = f1
		a1 = T
		a2 = aw
		cq = S + 16
		goto w
	}
M:
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	f2 = 0
	ay = f2
	cj = base.B2i32(mx&1 == f2)
	goto bU
bV:
	if cj != 0 {
		cn = ax
		az = ay
		co = T
		cp = cj
		goto j
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ax)))
	mz = base.B2i32(ck == 0)
	if ck == 0 {
		cn = ck
		az = ay
		co = T
		cp = mz
		goto j
	}
	mA = *(*int32)(unsafe.Add(a, uint32(T)))
	cl = ck
	aZ = mA
	a0 = t + 12
	goto bW
bX:
	m.StepsLeft = b - 1
	mC = Fn9322(m, cl, aZ, a0)
	a = m.M
	b = m.StepsLeft
	mD = m.G1
	if mD == 1 {
		g = N
		h = O
		i = S
		j = P
		k = cl
		l = ay
		n = aZ
		o = a0
		p = H
		q = c
		r = 15
		goto a
	}
	cm = mC
	goto bY
bZ:
	f3 = base.B2i32(cm == 0)
	if cm == 0 {
		cn = f3
		az = ay
		co = aZ
		cp = a0
		goto j
	}
	mF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	f4 = f3
	f5 = mF
	goto b0
b1:
	f6 = az
	goto b2
b3:
	f7 = S
	goto b4
b5:
	mI = *(*int32)(unsafe.Add(a, uint32(H)))
	mJ = *(*int32)(unsafe.Add(a, uint32(mI+32)))
	mK = *(*int32)(unsafe.Add(a, uint32(cq+4)))
	cr = mK
	a3 = mJ
	a4 = t + 8
	goto b6
b7:
	f8 = 0
	mM = m.G1
	if mM == 2 {
		goto d6
	}
	ct = cr
	cu = a3
	cv = a4
	f9 = f8
d7:
	mV = m.G1
	if mV != 0 {
		goto d8
	}
	a5 = 0
d9:
	mW = m.G1
	if mW == 2 {
		goto ea
	}
	dW = f8
eb:
	m3 = m.G1
	ga = 0
	if base.B2i32(m3 == ga)|base.B2i32(dW == ga) != 0 {
		goto ec
	}
	aA = cu
ed:
	m6 = m.G1
	if m6 != 0 {
		goto ee
	}
	dX = base.B2i32(aA == 0)
ef:
	m7 = m.G1
	if m7 == 0 {
		goto eg
	}
	dY = dX
	a6 = a5
eh:
	m9 = m.G1
	if m9 == 0 {
		goto ei
	}
ej:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(dW == 1) != 0 {
		goto ek
	}
	a7 = a6
el:
	nd = m.G1
	if nd == 0 {
		goto em
	}
	gf = a7
en:
	nf = m.G1
	if nf != 0 {
		goto eo
	}
	gg = aA
ep:
	a8 = gg
d:
	ng = m.G1
	if ng == 0 {
		goto eq
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	nq = m.G1
	if nq == 1 {
		g = N
		h = O
		i = cr
		j = P
		k = a3
		l = a4
		n = a1
		o = a2
		p = H
		q = c
		r = 16
		goto a
	}
	cx = dZ
	goto b8
d6:
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP - 16
	mQ = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mR = *(*int32)(unsafe.Add(a, uint32(cs)))
	mS = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	mT = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	mU = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ct = mR
	cu = mU
	cv = mS
	f9 = mT
	goto d7
N:
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = gk
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 4
	nm = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = gh
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = gi
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = gj
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np + 16
	dZ = 0
	goto l
d8:
	a5 = f9
	goto d9
ea:
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ - 4
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	dW = m2
	goto eb
ec:
	gb = 0
	m.StepsLeft = b - 1
	m4 = Fn10835(m, ct, cu, cv, gb)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == 1 {
		gh = ct
		gi = cu
		gj = a5
		gk = gb
		goto N
	}
	aA = m4
	goto ed
ee:
	dX = ct
	goto ef
eg:
	if dX != 0 {
		a8 = a5
		goto d
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	if gc == 0 {
		a8 = a5
		goto d
	}
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(gc))))
	dY = m8&15 - 7
	a6 = 0
	goto eh
ei:
	switch dY {
	case 0:
		a8 = a6
		goto d
	default:
		gf = a6
		goto en
	case 4:
	}
	goto ej
ek:
	m.StepsLeft = b - 1
	nb = Fn10896(m, 2, aA, cv)
	a = m.M
	b = m.StepsLeft
	gd = 1
	nc = m.G1
	if nc == gd {
		gh = dY
		gi = aA
		gj = a6
		gk = gd
		goto N
	}
	a7 = nb
	goto el
em:
	if a7 == 0 {
		goto O
	}
	ge = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	if ge == 0 {
		goto O
	}
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(ge))))
	if ne&15 != 7 {
		a8 = a7
		goto d
	}
O:
	dZ = 0
	goto l
eo:
	gg = gf
	goto ep
eq:
	dZ = a8
	goto l
b9:
	gl = nr
	goto ca
cb:
	if z&1 != 0 {
		goto er
	}
	m.StepsLeft = b - 1
	nt = Fn9892(m, z)
	a = m.M
	b = m.StepsLeft
	gm = nt
es:
	bb = base.B2i32(D == 10)
	aB = gm
	goto cc
er:
	gm = z<<8 | 14
	goto es
cd:
	gn = nu
	goto ce
cf:
	gp = 0
	nw = m.G1
	if nw == 2 {
		goto et
	}
	bc = C
	d1 = 158
	gq = gp
eu:
	nE = m.G1
	if nE == 2 {
		goto ev
	}
	gr = gp
ew:
	nL = m.G1
	if nL == 0 {
		goto ex
	}
	bd = gq
ey:
	nM = m.G1
	gs = 0
	if base.B2i32(nM == gs)|base.B2i32(gr == gs) != 0 {
		goto ez
	}
	cy = bc
eA:
	nP = m.G1
	if nP == 0 {
		goto eB
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	n1 = m.G1
	if n1 == 1 {
		g = bb
		h = C
		i = aB
		j = D
		k = z
		l = E
		n = V
		o = W
		p = X
		q = Y
		r = 17
		goto a
	}
	cA = d3
	goto cg
et:
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz - 12
	nA = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(nA)))
	nB = *(*int32)(unsafe.Add(a, uint32(d0)))
	nC = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	nD = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	bc = nB
	d1 = nC
	gq = nD
	goto eu
eC:
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = gt
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW + 4
	nX = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = bc
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = d1
	*(*int32)(unsafe.Add(a, uint32(d2)+8)) = bd
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 + 12
	d3 = 0
	goto m
ev:
	nF = m.G2
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = nH - 4
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	gr = nK
	goto ew
ex:
	if bc != 0 {
		bd = 0
		goto ey
	}
	d3 = 1
	goto m
ez:
	gt = 0
	m.StepsLeft = b - 1
	nN = Fn10763(m, bc, d1, gt)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		goto eC
	}
	cy = nN
	goto eA
eB:
	if cy == 0 {
		cz = bd
		goto n
	}
	gu = *(*int32)(unsafe.Add(a, uint32(cy+8)))
	if gu == 0 {
		cz = bd
		goto n
	}
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(gu))))
	if nQ&15 == 7 {
		cz = bd
		goto n
	}
	nR = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = int32(uint32(nR)>>20) & 1
n:
	d3 = cz
	goto m
ch:
	if cA != 0 {
		cB = cA
		bf = E
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aF != 0 {
		goto eD
	}
	d4 = 6
eE:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d4
	d5 = d4
	goto ci
eD:
	d4 = 0
	goto eE
cj:
	m.StepsLeft = b - 1
	n4 = Fn10772(m, D, 158, 2, t)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		g = d5
		h = C
		i = aB
		j = D
		k = z
		l = E
		n = V
		o = W
		p = X
		q = Y
		r = 18
		goto a
	}
	be = n4
	goto ck
cl:
	m.StepsLeft = b - 1
	n8 = Fn8021(m, C, D, z, bg)
	a = m.M
	b = m.StepsLeft
	n9 = m.G1
	if n9 == 1 {
		g = be
		h = C
		i = aB
		j = D
		k = z
		l = E
		n = V
		o = W
		p = X
		q = Y
		r = 19
		goto a
	}
	d6 = n8
	goto cm
cn:
	aD = 2
	goto b
co:
	d7 = 0
	od = m.G1
	if od == 2 {
		goto eF
	}
	aC = C
	cD = z
	d8 = d7
	gv = d7
eG:
	om = m.G1
	if om == 2 {
		goto eH
	}
	d9 = d7
eI:
	ot = m.G1
	if ot == 0 {
		goto eJ
	}
	cG = d8
	eb = gv
eK:
	ox = m.G1
	gy = 0
	if base.B2i32(ox == gy)|base.B2i32(d9 == gy) != 0 {
		goto eL
	}
	ec = cG
eM:
	oA = m.G1
	if oA == 0 {
		goto eN
	}
	ed = cD
eO:
	oC = m.G1
	if base.B2i32(oC == 0)|base.B2i32(d9 == 1) != 0 {
		goto eP
	}
eQ:
	oE = m.G1
	if oE == 0 {
		goto eR
	}
eS:
	oO = m.G1
	if oO == 1 {
		g = cB
		h = C
		i = aB
		j = D
		k = z
		l = bf
		n = V
		o = W
		p = X
		q = Y
		r = 20
		goto a
	}
	goto cp
eF:
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og - 16
	oh = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(oh)))
	oi = *(*int32)(unsafe.Add(a, uint32(cC)))
	oj = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	ok = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	ol = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	aC = oi
	cD = ol
	d8 = oj
	gv = ok
	goto eG
P:
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = gC
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ + 4
	oK = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aC
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = gA
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = gB
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = eb
	oL = m.G2
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oN + 16
	goto eS
eH:
	on = m.G2
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(on))) = op - 4
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	d9 = os
	goto eI
eJ:
	ea = 0
	if aC == ea {
		cE = ea
		goto Q
	}
	if aC&3 != 0 {
		cE = ea
		goto Q
	}
	ou = *(*int32)(unsafe.Add(a, uint32(aC)))
	cE = base.B2i32(ou&31 == 3)
Q:
	cF = d8 << 2 & 12
	if cE != 0 {
		goto eT
	}
	gw = cF + 27747940
eU:
	ov = *(*int32)(unsafe.Add(a, uint32(gw)))
	if cE != 0 {
		goto eV
	}
	gx = cF + 27747908
eW:
	ow = *(*int32)(unsafe.Add(a, uint32(gx)))
	cG = ow
	eb = ov
	goto eK
eT:
	gw = cF + 27747956
	goto eU
eV:
	gx = cF + 27747924
	goto eW
eL:
	m.StepsLeft = b - 1
	oy = Fn9426(m, eb, cG)
	a = m.M
	b = m.StepsLeft
	oz = m.G1
	if oz == 1 {
		gA = cD
		gB = cG
		gC = 0
		goto P
	}
	ec = oy
	goto eM
eN:
	m.StepsLeft = b - 1
	oB = Fn5148(m, cD)
	a = m.M
	b = m.StepsLeft
	ed = oB
	goto eO
eP:
	m.StepsLeft = b - 1
	Fn5149(m, ec, aC, ed)
	a = m.M
	b = m.StepsLeft
	gz = 1
	oD = m.G1
	if oD == gz {
		gA = ed
		gB = ec
		gC = gz
		goto P
	}
	goto eQ
eR:
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	m.G0 = t + 16
	m.StepsLeft = b
	return aD
}
func Fn8033(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, gy, gz, gA, gB, gC, O, gD, gE, gF, gG, gH, gI, gJ, gK, gL int32
	var gM, gN, gO, gP, a6, ek, el, W, ab, ac, E, F, em, ai, z, A int32
	var B, gQ, gR, gS, gT, gU, gV, gW, d, gX, gY, en, eo, ep, gZ, g0 int32
	var bX, eq, a7, a8, a9, c, g1, er, X, aD, es, et, eu, g2, g3, bY int32
	var g4, ev, g5, g6, g7, ew, g8, bZ, ex, ey, g9, x, b0, ad, ha, ez int32
	var eA, hb, hc, hd, he, hf, b1, hg, hh, hi, ba, ao, eB, hj, hk, hl int32
	var hm, hn, ho, hp, bb, hq, hr, b2, P, hs, eC, b3, ht, eD, hu, hv int32
	var bc, hw, hx, hy, bd, hz, hA, eE, hB, b4, hC, be, b5, hD, hE, hF int32
	var eF, hG, b6, b7, b8, hH, hI, hJ, hK, hL, hM, b9, hN, hO, hP, eG int32
	var hQ, t, hR, bf, hS, eH, eI, hT, eJ, eK, ca, bg, bh, hU, aE, eL int32
	var cb, cc, cd, hV, eM, hW, hX, eN, eO, hY, ce, eP, hZ, cf, h0, cg int32
	var ap, y, ch, h1, h2, h3, C, h4, h5, bi, h6, h7, h8, eQ, eR, bj int32
	var ci, cj, bk, h9, aF, eS, ck, cl, cm, ia, ib, ic, eT, eU, id, ie int32
	var cn, eV, ig, eW, eX, eY, eZ, ag, co, e0, bl, aG, aH, aI, aJ, ih int32
	var e1, ii, e2, bm, bn, at, ij, e3, ik, cp, cq, cr, cs, il, au, im int32
	var in, io, ip, iq, aK, ir, is, it, iu, iv, e4, e5, e6, e7, ct, iw int32
	var ix, iy, iz, iA, iB, iC, bo, iD, iE, cu, cv, iF, cw, ae, cx, bp int32
	var iG, e8, e9, fa, iH, iI, Y, iJ, bq, iK, iL, fb, iM, iN, iO, fc int32
	var fd, cy, iP, iQ, iR, fe, iS, ff, cz, fg, fh, iT, fi, cA, iU, iV int32
	var fj, fk, iW, cB, cC, cD, cE, iX, iY, iZ, i0, i1, i2, aL, i3, i4 int32
	var i5, fl, i6, fm, fn, S, i7, fo, i8, br, aq, i9, ja, jb, aj, jc int32
	var fp, jd, je, jf, fq, jg, aM, cF, ah, T, U, V, jh, fr, ji, jj int32
	var jk, jl, jm, cG, jn, jo, jp, cH, cI, cJ, jq, jr, js, jt, ju, jv int32
	var jw, fs, jx, bs, jy, ft, jz, jA, fu, jB, jC, jD, jE, jF, jG, jH int32
	var cK, jI, jJ, jK, fv, jL, u, jM, jN, jO, jP, jQ, jR, jS, jT, bt int32
	var jU, jV, jW, jX, jY, jZ, j0, fw, j1, j2, j3, fx, j4, j5, j6, j7 int32
	var j8, j9, fy, ka, kb, kc, kd, ke, kf, kg, aN, av, kh, aO, ki, fz int32
	var cL, cM, fA, bu, ak, al, am, kj, cN, cO, kk, kl, cP, km, bv, kn int32
	var cQ, cR, ko, kp, kq, kr, ks, aw, kt, ku, kv, kw, kx, ky, bw, cS int32
	var cT, cU, cV, cW, kz, kA, kB, kC, kD, kE, kF, kG, fB, cX, kH, kI int32
	var fC, kJ, kK, kL, kM, kN, kO, kP, ax, kQ, kR, kS, fD, kT, Z, kU int32
	var kV, cY, bx, kW, kX, kY, fE, cZ, c0, c1, c2, c3, c4, c5, c6, kZ int32
	var fF, k0, c7, c8, c9, da, by, db, dc, dd, de, k1, fG, k2, k3, k4 int32
	var k5, k6, fH, k7, k8, df, fI, k9, la, lb, lc, ld, le, lf, fJ, lg int32
	var lh, bz, li, dg, dh, lj, fK, lk, ll, lm, ln, lo, lp, lq, lr, fL int32
	var ls, lt, lu, lv, lw, bA, di, dj, dk, dl, dm, dn, do, dp, lx, ly int32
	var lz, ay, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, lA, lB, lC, fM int32
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, lD, lE, bB, lF, lG int32
	var lH, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, lI, fZ, f0 int32
	var f1, f2, aZ, af, az, aA, aa, D, G, H, I, J, K, L, lJ, lK int32
	var bC, lL, dB, lM, lN, lO, lP, lQ, a0, lR, lS, lT, lU, lV, dC, dD int32
	var bD, f3, f4, lW, lX, lY, lZ, l1, l2, l3, f5, l4, l5, dE, f6, l6 int32
	var l7, l8, dF, dG, l9, f7, ma, mb, f8, mc, md, me, mf, mg, mh, mi int32
	var a1, mj, mk, ml, f9, mm, v, mn, ga, mo, mp, dH, w, bE, mq, dI int32
	var dJ, mr, ms, dK, mt, dL, bF, an, mu, dM, dN, mv, mw, dO, mx, gb int32
	var my, bG, bH, mz, mA, mB, mC, mD, mE, gc, mF, mG, dP, bI, mH, mI int32
	var mJ, mK, mL, mM, mN, gd, mO, ge, gf, bJ, mP, mQ, gg, mR, mS, mT int32
	var mU, mV, mW, mX, gh, mY, mZ, m0, m1, m2, m3, gi, a2, bK, m4, dQ int32
	var dR, m5, m6, bL, m7, bM, m8, gj, dS, a3, bN, a4, m9, dT, dU, na int32
	var nb, nc, nd, gk, aB, bO, ne, gl, nf, ng, dV, dW, a5, nh, aC, ni int32
	var gm, nj, nk, nl, nm, nn, dX, no, np, nq, bP, ar, gn, nr, ns, nt int32
	var nu, nv, nw, nx, bQ, ny, nz, dY, Q, nA, gp, dZ, nB, gq, nC, nD int32
	var bR, nE, nF, nG, bS, nH, nI, gr, nJ, d0, nK, bT, d1, nL, nM, nN int32
	var gs, nO, d2, d3, d4, nP, nQ, nR, nS, nT, nU, d5, nV, nW, nX, gt int32
	var nY, bU, nZ, bV, n0, n1, n2, as, n3, bW, n4, n5, n6, n7, n8, gu int32
	var gv, gw, gx, n9, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh int32
	var ei, oa, ob, ej, oc, od, oe, e, f, g, h, i, j, k, l, n int32
	var o, p, q, r, s, of, og, oh, oi, oj, ok, R, ol, om, on int32
	N = 0
	gy = m.G1
	if gy == 2 {
		goto z
	}
	a6 = l0
	ek = N
	el = N
	W = N
	ab = N
	ac = N
	E = N
	F = N
	em = N
	ai = N
	z = N
	A = N
	B = N
A:
	gQ = m.G1
	if gQ == 2 {
		goto B
	}
	d = N
C:
	gX = m.G1
	if gX == 0 {
		goto D
	}
	a7 = a6
	a8 = ek
	a9 = el
	c = em
E:
	g1 = m.G1
	if g1 == 0 {
		goto F
	}
	x = a7
	b0 = a8
	ad = a9
G:
	ha = m.G1
	ez = 0
	if base.B2i32(ha == ez)|base.B2i32(d == ez) != 0 {
		goto H
	}
	t = ai
I:
	hR = m.G1
	if hR != 0 {
		goto J
	}
	bf = base.B2i32(x == 0)
K:
	hS = m.G1
	if hS == 0 {
		goto L
	}
	ca = bf
	bg = ab
	bh = ac
M:
	hU = m.G1
	if hU == 0 {
		goto N
	}
	cc = ca
	cd = W
O:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(d == 1) != 0 {
		goto P
	}
Q:
	hX = m.G1
	if hX == 0 {
		goto R
	}
	eN = cc
	eO = cd
S:
	hY = m.G1
	if hY == 0 {
		goto T
	}
	cg = eN
	ap = eO
	y = bg
	ch = bh
U:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(d == 2) != 0 {
		goto V
	}
	C = ch
W:
	h4 = m.G1
	if h4 == 0 {
		goto X
	}
	bi = cg
Y:
	h6 = m.G1
	if h6 == 0 {
		goto Z
	}
	bj = x
	ci = bi
	cj = ad
	bk = E
aa:
	h9 = m.G1
	if h9 == 0 {
		goto ab
	}
	cl = cj
	cm = F
ac:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(d == 3) != 0 {
		goto ad
	}
ae:
	ic = m.G1
	if ic == 0 {
		goto af
	}
	eT = cl
	eU = cm
ag:
	id = m.G1
	if id == 0 {
		goto ah
	}
	eW = bj
	eX = eT
	eY = ap
ai:
	eZ = eW
	ag = ci
	co = eX
	e0 = eY
	bl = bk
	aG = eU
	aH = z
	aI = A
	aJ = B
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ih = m.G1
	if ih == 0 {
		goto ak
	}
	bm = eZ
	bn = co
	at = e0
al:
	ij = m.G1
	if at != 0 {
		goto am
	}
	e3 = 1
an:
	if e3 != 0 {
		goto ao
	}
	fE = bm
	cZ = ag
	c0 = bn
	c1 = at
	c2 = bl
	c3 = aG
	c4 = aH
	c5 = aI
	c6 = aJ
ap:
	kZ = m.G1
	if kZ == 0 {
		goto aq
	}
	c7 = fE
	c8 = cZ
	c9 = c0
	da = c1
	by = c2
	db = c3
	dc = c4
	dd = c5
	de = c6
ar:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(d == 11) != 0 {
		goto as
	}
at:
	lw = m.G1
	if lw == 0 {
		goto au
	}
	bA = c7
	di = c8
	dj = c9
	dk = da
	dl = by
	dm = db
	dn = dc
	do = dd
	dp = de
av:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(d == 12) != 0 {
		goto aw
	}
ax:
	lz = m.G1
	if lz == 0 {
		goto ay
	}
	ay = bA
	aP = di
	aQ = dj
	aR = dk
	aS = y
	aT = C
	aU = dl
	aV = dm
	aW = dn
	aX = do
	aY = dp
e:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(d == 13) != 0 {
		goto az
	}
aA:
	lC = m.G1
	if lC == 0 {
		goto aB
	}
	fM = ay
	dq = aP
	dr = aQ
	ds = aR
	dt = aS
	du = aT
	dv = aU
	dw = aV
	dx = t
	dy = aW
	dz = aX
	dA = aY
aC:
	lD = m.G1
	if lD == 0 {
		goto aD
	}
	bB = fM
aE:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(d == 14) != 0 {
		goto aF
	}
aG:
	lH = m.G1
	if lH == 0 {
		goto aH
	}
	fN = bB
	fO = dq
	fP = dr
	fQ = ds
	fR = dt
	fS = du
	fT = dv
	fU = dw
	fV = dx
	fW = dy
	fX = dz
	fY = dA
aI:
	lI = m.G1
	if lI == 0 {
		goto aJ
	}
	f0 = fO
	f1 = fR
	f2 = fS
aK:
	aZ = fN
	af = f0
	az = fP
	aA = fQ
	aa = f1
	D = f2
	G = fT
	H = fU
	I = fV
	J = fW
	K = fX
	L = fY
c:
	lJ = m.G1
	if lJ == 0 {
		goto aL
	}
	bC = aZ
aM:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(d == 15) != 0 {
		goto aN
	}
	v = bC
aO:
	mn = m.G1
	if mn == 0 {
		goto aP
	}
	w = az
	bE = aA
aQ:
	mq = m.G1
	if mq == 0 {
		goto aR
	}
	dJ = bE
aS:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(d == 16) != 0 {
		goto aT
	}
aU:
	dK = dJ
j:
	mt = m.G1
	if mt == 0 {
		goto aV
	}
	bF = dK
	an = aa
aW:
	mu = m.G1
	if mu == 0 {
		goto aX
	}
	dN = bF
aY:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(d == 17) != 0 {
		goto aZ
	}
a0:
	dO = dN
k:
	mx = m.G1
	if mx == 0 {
		goto a1
	}
	bG = af
	bH = dO
a2:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(d == 18) != 0 {
		goto a3
	}
a4:
	m2 = m.G1
	if m2 == 0 {
		goto a5
	}
	a2 = bG
	bK = bH
a6:
	m4 = m.G1
	if m4 == 0 {
		goto a7
	}
	dR = bK
a8:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(d == 19) != 0 {
		goto a9
	}
ba:
	bL = dR
l:
	m7 = m.G1
	if m7 != 0 {
		goto bb
	}
	bM = base.B2i32(D == 0)
bc:
	m8 = m.G1
	if m8 == 0 {
		goto bd
	}
	a3 = bM
	bN = bL
	a4 = an
be:
	m9 = m.G1
	if m9 == 0 {
		goto bf
	}
	dU = bN
bg:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(d == 20) != 0 {
		goto bh
	}
bi:
	nc = m.G1
	if nc == 0 {
		goto bj
	}
	gk = a3
bk:
	aB = gk
	bO = dU
m:
	ne = m.G1
	if ne == 0 {
		goto bl
	}
	dV = aB
	dW = bO
	a5 = a4
bm:
	nh = m.G1
	if nh != 0 {
		goto bn
	}
	aC = w + 16
bo:
	ni = m.G1
	if base.B2i32(ni == 0)|base.B2i32(d == 21) != 0 {
		goto bp
	}
	bU = dW
bq:
	nZ = m.G1
	if nZ != 0 {
		goto br
	}
	bV = c + 15
bs:
	n0 = m.G1
	if base.B2i32(n0 == 0)|base.B2i32(d == 22) != 0 {
		goto bt
	}
	as = bV
bu:
	n3 = m.G1
	if n3 == 0 {
		goto bv
	}
	bW = bU
bw:
	n4 = m.G1
	if n4 == 0 {
		goto bx
	}
by:
	n5 = m.G1
	if base.B2i32(n5 == 0)|base.B2i32(d == 23) != 0 {
		goto bz
	}
f:
	n7 = m.G1
	if n7 == 0 {
		goto bA
	}
bB:
	gu = as
	gv = bW
	gw = a5
	gx = aC
bC:
	n9 = m.G1
	if n9 == 0 {
		goto bD
	}
	d6 = v
	d7 = gu
	d8 = w
	d9 = gv
	ea = gw
	eb = gx
	ec = G
	ed = H
	ee = c
	ef = I
	eg = J
	eh = K
	ei = L
n:
	oa = m.G1
	if oa == 0 {
		goto bE
	}
	ej = d6
bF:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(d == 24) != 0 {
		goto bG
	}
bH:
	oe = m.G1
	if oe == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 52
	gC = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(gC)))
	gD = *(*int32)(unsafe.Add(a, uint32(O)))
	gE = *(*int32)(unsafe.Add(a, uint32(O)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(O)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(O)+16))
	gH = *(*int32)(unsafe.Add(a, uint32(O)+20))
	gI = *(*int32)(unsafe.Add(a, uint32(O)+24))
	gJ = *(*int32)(unsafe.Add(a, uint32(O)+28))
	gK = *(*int32)(unsafe.Add(a, uint32(O)+32))
	gL = *(*int32)(unsafe.Add(a, uint32(O)+36))
	gM = *(*int32)(unsafe.Add(a, uint32(O)+40))
	gN = *(*int32)(unsafe.Add(a, uint32(O)+44))
	gO = *(*int32)(unsafe.Add(a, uint32(O)+48))
	gP = *(*int32)(unsafe.Add(a, uint32(O)+4))
	a6 = gD
	ek = gP
	el = gE
	W = gF
	ab = gG
	ac = gH
	E = gI
	F = gJ
	em = gK
	ai = gL
	z = gM
	A = gN
	B = gO
	goto A
a:
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(og))) = s
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj + 4
	ok = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(R))) = e
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(R)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(R)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(R)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(R)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(R)+48)) = r
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on + 52
	m.StepsLeft = b
	return 0
B:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 4
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	d = gW
	goto C
D:
	gY = m.G0
	en = 16
	eo = gY - en
	m.G0 = eo
	ep = a6 + 20
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(a6+en))))
	if gZ&1 == 0 {
		goto bJ
	}
	bX = ep
bK:
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(bX))))
	a7 = eq
	a8 = eq & 1024
	a9 = bX
	c = eo
	goto E
bJ:
	g0 = *(*int32)(unsafe.Add(a, uint32(ep)))
	bX = g0
	goto bK
F:
	if a8 != 0 {
		fM = a7
		dq = a8
		dr = a9
		ds = W
		dt = ab
		du = ac
		dv = E
		dw = F
		dx = ai
		dy = z
		dz = A
		dA = B
		goto aC
	}
	er = a7
	X = a9
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = er & 255
	es = base.B2i32(aD == 3)
	if aD == 3 {
		goto bM
	}
	switch aD {
	case 0:
		goto bN
	case 1:
	case 2:
		d6 = aD
		d7 = es
		d8 = X
		d9 = W
		ea = ab
		eb = ac
		ec = E
		ed = F
		ee = c
		ef = ai
		eg = z
		eh = A
		ei = B
		goto n
	default:
		fN = aD
		fO = es
		fP = X
		fQ = W
		fR = ab
		fS = ac
		fT = E
		fU = F
		fV = ai
		fW = z
		fX = A
		fY = B
		goto aI
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(X+12)))
	ex = *(*int32)(unsafe.Add(a, uint32(bZ+8)))
	ey = base.B2i32(ex != 3772)
	if ex != 3772 {
		d6 = bZ
		d7 = ey
		d8 = X
		d9 = W
		ea = ab
		eb = ac
		ec = E
		ed = F
		ee = c
		ef = ai
		eg = z
		eh = A
		ei = B
		goto n
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bZ+12)))
	x = g9
	b0 = ey
	ad = X
	goto G
bM:
	et = *(*int32)(unsafe.Add(a, uint32(X+4)))
	eu = et + 20
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(et+16))))
	if g2&1 == 0 {
		goto bO
	}
	bY = eu
bP:
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	er = g4
	X = bY
	goto bL
bO:
	g3 = *(*int32)(unsafe.Add(a, uint32(eu)))
	bY = g3
	goto bP
bN:
	ev = 4
	g5 = *(*int32)(unsafe.Add(a, uint32(X+ev)))
	g6 = *(*int32)(unsafe.Add(a, uint32(X+12)))
	g7 = *(*int32)(unsafe.Add(a, uint32(X+8)))
	ew = g7 + ev
	g8 = *(*int32)(unsafe.Add(a, uint32(ew)))
	aZ = ew
	af = g8
	az = X
	aA = W
	aa = g5
	D = g6
	G = E
	H = F
	I = ai
	J = z
	K = A
	L = B
	goto c
H:
	eA = 0
	hb = m.G1
	if hb == 2 {
		goto bQ
	}
	ba = 25330745
	ao = 12
	eB = eA
bR:
	hj = m.G1
	if hj == 2 {
		goto bS
	}
	bb = eA
bT:
	hq = m.G1
	if hq == 0 {
		goto bU
	}
	P = eB
bV:
	hs = m.G1
	if hs == 0 {
		goto bW
	}
	b3 = ba
bX:
	ht = m.G1
	eD = 0
	if base.B2i32(ht == eD)|base.B2i32(bb == eD) != 0 {
		goto bY
	}
bZ:
	hv = m.G1
	if hv == 0 {
		goto b0
	}
	bc = b3
o:
	hw = m.G1
	if hw == 0 {
		goto b1
	}
	bd = bc
b2:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(bb == 1) != 0 {
		goto b3
	}
	b4 = bd
b4:
	hC = m.G1
	if hC == 0 {
		goto b5
	}
	be = b4
	b5 = ao
b6:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(bb == 2) != 0 {
		goto b7
	}
	eF = be
b8:
	hG = m.G1
	if hG == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hQ = m.G1
	if hQ == 1 {
		e = x
		f = b0
		g = ad
		h = W
		i = ab
		j = ac
		k = E
		l = F
		n = c
		o = ai
		p = z
		q = A
		r = B
		s = 0
		goto a
	}
	t = eG
	goto I
bQ:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 12
	hf = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = *(*int32)(unsafe.Add(a, uint32(b1)))
	hh = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	ba = hg
	ao = hi
	eB = hh
	goto bR
g:
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = b8
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 4
	hM = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = b6
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = P
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 12
	eG = 0
	goto p
bS:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	bb = hp
	goto bT
bU:
	hr = m.G0
	b2 = hr - 32
	m.G0 = b2
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = 1610612736
	P = b2
	goto bV
bW:
	if ba != 0 {
		bc = ba
		goto o
	}
	eC = 25403579
	if ao == 0 {
		bc = eC
		goto o
	}
	b3 = eC
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn5015(m, 25298578, 755, 25209196, 25341829)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		b6 = b3
		b7 = ao
		b8 = 0
		goto g
	}
	goto bZ
b0:
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = ao
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = bc
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = ao
	hx = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = hx
	hy = 0
	*(*uint16)(unsafe.Add(a, uint32(P)+30)) = uint16(hy)
	bd = P + 4
	goto b2
b3:
	m.StepsLeft = b - 1
	hA = Fn9416(m, bd)
	a = m.M
	b = m.StepsLeft
	eE = 1
	hB = m.G1
	if hB == eE {
		b6 = bd
		b7 = ao
		b8 = eE
		goto g
	}
	b4 = hA
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = b4
	be = P + 4
	b5 = P + 30
	goto b6
b7:
	m.StepsLeft = b - 1
	hE = Fn9390(m, 28506928, be, b5)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		b6 = be
		b7 = b5
		b8 = 2
		goto g
	}
	eF = hE
	goto b8
b9:
	m.G0 = P + 32
	eG = eF
	goto p
J:
	bf = b0
	goto K
L:
	if bf != 0 {
		ay = x
		aP = bf
		aQ = ad
		aR = W
		aS = ab
		aT = ac
		aU = E
		aV = F
		aW = z
		aX = A
		aY = B
		goto e
	}
	eH = x & 3
	if eH != 0 {
		ay = x
		aP = eH
		aQ = ad
		aR = W
		aS = ab
		aT = ac
		aU = E
		aV = F
		aW = z
		aX = A
		aY = B
		goto e
	}
	eI = *(*int32)(unsafe.Add(a, uint32(x)))
	hT = base.B2i32(eI&31 != 12)
	if eI&31 != 12 {
		ay = x
		aP = hT
		aQ = ad
		aR = W
		aS = ab
		aT = ac
		aU = E
		aV = F
		aW = z
		aX = A
		aY = B
		goto e
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(x+16)))
	eK = eJ & -2
	ca = eK
	bg = eJ
	bh = eK
	goto M
N:
	aE = ca
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = base.B2i32(aE == 27854944)
	if aE == 27854944 {
		eN = aE
		eO = eL
		goto S
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aE+52)))
	if cb != 0 {
		aE = cb
		goto ca
	}
	cc = cb
	cd = eL
	goto O
P:
	m.StepsLeft = b - 1
	Fn5019(m, bh, 27854944)
	a = m.M
	b = m.StepsLeft
	eM = 1
	hW = m.G1
	if hW == eM {
		e = x
		f = cc
		g = ad
		h = cd
		i = bg
		j = bh
		k = E
		l = F
		n = c
		o = t
		p = z
		q = A
		r = B
		s = eM
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	ce = x + 20
	eP = bg & 1
	if eP == 0 {
		goto cb
	}
	cf = ce
cc:
	h0 = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = cf
	ap = ce
	y = h0
	ch = eP
	goto U
cb:
	hZ = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = hZ
	goto cc
V:
	m.StepsLeft = b - 1
	h2 = Fn8008(m, x)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		e = x
		f = cg
		g = ad
		h = ap
		i = y
		j = ch
		k = E
		l = F
		n = c
		o = t
		p = z
		q = A
		r = B
		s = 2
		goto a
	}
	C = h2
	goto W
X:
	h5 = *(*int32)(unsafe.Add(a, uint32(x)))
	bi = base.B2i32(h5&31 != 12)
	goto Y
Z:
	if bi != 0 {
		bA = x
		di = bi
		dj = ad
		dk = ap
		dl = E
		dm = F
		dn = z
		do = A
		dp = B
		goto av
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7+4)))
	eQ = *(*int32)(unsafe.Add(a, uint32(x+16)))
	eR = eQ & -2
	bj = eQ
	ci = h8
	cj = eR
	bk = eR
	goto aa
ab:
	aF = cj
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = base.B2i32(aF == 27854944)
	if aF == 27854944 {
		eT = aF
		eU = eS
		goto ag
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aF+52)))
	if ck != 0 {
		aF = ck
		goto cd
	}
	cl = ck
	cm = eS
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5019(m, bk, 27854944)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		e = bj
		f = ci
		g = cl
		h = ap
		i = y
		j = C
		k = bk
		l = cm
		n = c
		o = t
		p = z
		q = A
		r = B
		s = 3
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	if bj&1 == 0 {
		goto ce
	}
	cn = ap
cf:
	eV = cn + 16
	ig = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = eV
	eX = ig
	eY = cn
	goto ai
ce:
	ie = *(*int32)(unsafe.Add(a, uint32(ap)))
	cn = ie
	goto cf
ak:
	e1 = *(*int32)(unsafe.Add(a, uint32(co+8)))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	e2 = ii & 15
	bm = e2
	bn = e1
	at = base.B2i32(e2 == 6)
	goto al
am:
	e3 = ij
	goto an
ao:
	ik = m.G1
	if ik|bm == 0 {
		goto cg
	}
	cr = bm
	cs = bn
ch:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(d == 4) != 0 {
		goto ci
	}
	fm = cs
cj:
	fn = cr
	S = fm
ck:
	i7 = m.G1
	if i7 == 0 {
		goto cl
	}
	br = fn
	aq = bl
cm:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(d == 5) != 0 {
		goto cn
	}
	aj = at
co:
	jc = m.G1
	if jc == 0 {
		goto cp
	}
	aM = br
	cF = ag
	ah = aG
	T = aH
	U = aI
	V = aJ
cq:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(d == 6) != 0 {
		goto cr
	}
	u = cF
cs:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(d == 7) != 0 {
		goto ct
	}
cu:
	kg = m.G1
	if kg == 0 {
		goto cv
	}
	bu = aM
	ak = aj
	al = aq
	am = ah
cw:
	kj = m.G1
	if kj == 0 {
		goto cx
	}
	cO = bu
cy:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(d == 8) != 0 {
		goto cz
	}
cA:
	cP = cO
q:
	km = m.G1
	if km != 0 {
		goto cB
	}
	bv = u + 4
cC:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(d == 9) != 0 {
		goto cD
	}
	Z = S
cE:
	kU = m.G1
	if kU == 0 {
		goto cF
	}
	bx = bv
cG:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(d == 10) != 0 {
		goto cH
	}
cI:
	kY = m.G1
	if kY == 0 {
		aZ = bx
		af = u
		az = Z
		aA = ak
		aa = y
		D = C
		G = al
		H = am
		I = t
		J = T
		K = U
		L = V
		goto c
	}
	fE = bx
	cZ = u
	c0 = Z
	c1 = ak
	c2 = al
	c3 = am
	c4 = T
	c5 = U
	c6 = V
	goto ap
cg:
	cp = bn + 12
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	if cq != 0 {
		fn = cp
		S = cq
		goto ck
	}
	cr = cp
	cs = cq
	goto ch
ci:
	au = 0
	im = m.G1
	if im == 2 {
		goto cJ
	}
	e4 = au
	e5 = au
	e6 = au
	e7 = au
	ct = au
cK:
	iw = m.G1
	if iw == 2 {
		goto cL
	}
	bo = au
cM:
	iD = m.G1
	if iD == 0 {
		goto cN
	}
	cw = e4
	ae = e5
	cx = e6
	bp = e7
cO:
	iG = m.G1
	e8 = 0
	if base.B2i32(iG == e8)|base.B2i32(bo == e8) != 0 {
		goto cP
	}
	Y = cw
cQ:
	iJ = m.G1
	if iJ != 0 {
		goto cR
	}
	bq = base.B2i32(ae == 0)
cS:
	iK = m.G1
	if iK == 0 {
		goto cT
	}
cU:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(bo == 1) != 0 {
		goto cV
	}
cW:
	iN = m.G1
	if iN == 0 {
		cy = ae
		goto r
	}
cX:
	iO = m.G1
	if iO == 0 {
		goto cY
	}
	fd = ae
cZ:
	cy = fd
r:
	iP = m.G1
	iQ = m.G1
	if iQ != 0 {
		goto c0
	}
	iR = 2
	*(*uint8)(unsafe.Add(a, uint32(Y+16))) = uint8(iR)
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(Y+12))) = fe
	iS = *(*int32)(unsafe.Add(a, uint32(bp+28)))
	ff = *(*int32)(unsafe.Add(a, uint32(iS+156)))
	cz = ff
	fg = base.B2i32(ff == fe)
c1:
	if fg != 0 {
		goto c2
	}
	fh = 1
c3:
	if fh != 0 {
		goto c4
	}
	fk = Y
c5:
	iW = m.G1
	if iW == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	i6 = m.G1
	if i6 == 1 {
		e = cr
		f = ag
		g = cs
		h = at
		i = y
		j = C
		k = bl
		l = aG
		n = c
		o = t
		p = aH
		q = aI
		r = aJ
		s = 4
		goto a
	}
	fm = fl
	goto cj
cJ:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 20
	iq = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(iq)))
	ir = *(*int32)(unsafe.Add(a, uint32(aK)))
	is = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	it = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	iv = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	e4 = ir
	e5 = iv
	e6 = is
	e7 = it
	ct = iu
	goto cK
h:
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = cE
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 4
	i2 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = cB
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = cD
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 20
	fl = 0
	goto s
cL:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 4
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	bo = iC
	goto cM
cN:
	iE = m.G0
	cu = iE - 16
	m.G0 = cu
	cv = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = cv
	iF = *(*int32)(unsafe.Add(a, _consts[7]))
	cw = cv
	ae = iF
	cx = cu
	bp = cv
	goto cO
cP:
	e9 = 1
	fa = 0
	m.StepsLeft = b - 1
	iH = Fn6118(m, e9, 2, 20, fa)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == e9 {
		cB = cw
		cC = ae
		cD = ct
		cE = fa
		goto h
	}
	Y = iH
	goto cQ
cR:
	bq = ct
	goto cS
cT:
	if bq != 0 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(Y+8))) = ae
	if ae&3 != 0 {
		cy = ae
		goto r
	}
	goto cU
cV:
	m.StepsLeft = b - 1
	Fn5546(m, Y, ae)
	a = m.M
	b = m.StepsLeft
	fb = 1
	iM = m.G1
	if iM == fb {
		cB = Y
		cC = ae
		cD = bq
		cE = fb
		goto h
	}
	goto cW
cY:
	fc = Y + 8
	*(*int32)(unsafe.Add(a, uint32(fc))) = 0
	fd = fc
	goto cZ
c0:
	cz = cy
	fg = bp
	goto c1
c2:
	fh = iP
	goto c3
c4:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(bo == 2) != 0 {
		goto c7
	}
	fj = Y
c8:
	fk = fj
	goto c5
c7:
	fi = 2
	cA = 0
	m.StepsLeft = b - 1
	iU = Fn10721(m, cz, fi, cA, Y, cA, cA)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		cB = Y
		cC = cz
		cD = bq
		cE = fi
		goto h
	}
	fj = iU
	goto c8
c6:
	m.G0 = cx + 16
	fl = fk
	goto s
cl:
	fo = ag + 16
	i8 = *(*int32)(unsafe.Add(a, uint32(fo)))
	br = i8
	aq = fo
	goto cm
cn:
	m.StepsLeft = b - 1
	ja = Fn5639(m, br, 4)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		e = br
		f = ag
		g = S
		h = at
		i = y
		j = C
		k = aq
		l = aG
		n = c
		o = t
		p = aH
		q = aI
		r = aJ
		s = 5
		goto a
	}
	aj = ja
	goto co
cp:
	fp = ag + 12
	jd = *(*int32)(unsafe.Add(a, uint32(fp)))
	je = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	jf = *(*int32)(unsafe.Add(a, uint32(aq)))
	fq = ag + 4
	jg = *(*int32)(unsafe.Add(a, uint32(fq)))
	aM = jd
	cF = fq
	ah = jg
	T = fp
	U = je
	V = jf
	goto cq
cr:
	fr = 0
	ji = m.G1
	if ji == 2 {
		goto c9
	}
	cH = fr
	cI = ah
	cJ = 20
da:
	jq = m.G1
	if jq == 2 {
		goto db
	}
	fs = fr
dc:
	jx = m.G1
	if jx == 0 {
		goto dd
	}
	bs = cH
de:
	jy = m.G1
	ft = 0
	if base.B2i32(jy == ft)|base.B2i32(fs == ft) != 0 {
		goto df
	}
	fu = bs
dg:
	jB = m.G1
	if jB == 0 {
		goto dh
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jL = m.G1
	if jL == 1 {
		e = aM
		f = cF
		g = S
		h = aj
		i = y
		j = C
		k = aq
		l = ah
		n = c
		o = t
		p = T
		q = U
		r = V
		s = 6
		goto a
	}
	u = fv
	goto cs
c9:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 12
	jm = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(jm)))
	jn = *(*int32)(unsafe.Add(a, uint32(cG)))
	jo = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	cH = jn
	cI = jo
	cJ = jp
	goto da
di:
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = 0
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 4
	jH = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = bs
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = cJ
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK + 12
	fv = 0
	goto t
db:
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt - 4
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	fs = jw
	goto dc
dd:
	bs = cH<<12 | 0 | 26
	goto de
df:
	m.StepsLeft = b - 1
	jz = Fn5542(m, cI, bs, cJ)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		goto di
	}
	fu = jz
	goto dg
dh:
	fv = fu
	goto t
ct:
	jN = m.G1
	if jN == 2 {
		goto dj
	}
	bt = u
dk:
	jU = m.G1
	if jU == 2 {
		goto dl
	}
	fw = 0
dm:
	j1 = m.G1
	if j1 == 0 {
		goto dn
	}
do:
	j3 = m.G1
	fx = 0
	if base.B2i32(j3 == fx)|base.B2i32(fw == fx) != 0 {
		goto dp
	}
b:
	kf = m.G1
	if kf == 1 {
		e = aM
		f = u
		g = S
		h = aj
		i = y
		j = C
		k = aq
		l = ah
		n = c
		o = t
		p = T
		q = U
		r = V
		s = 7
		goto a
	}
	goto cu
dj:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 4
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	bt = jT
	goto dk
dq:
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = 0
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	fy = 4
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + fy
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = bt
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + fy
	goto b
dl:
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX - 4
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	fw = j0
	goto dm
dn:
	if ah == 0 {
		goto b
	}
	if bt == ah {
		goto b
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+3)))
	if j2&2 == 0 {
		goto b
	}
	goto do
dp:
	m.StepsLeft = b - 1
	Fn5557(m, bt)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		goto dq
	}
	goto b
cv:
	*(*int32)(unsafe.Add(a, uint32(u+16))) = V
	*(*int32)(unsafe.Add(a, uint32(u+12))) = aj
	aN = aj + (U - aM)
	*(*int32)(unsafe.Add(a, uint32(u+8))) = aN
	*(*int32)(unsafe.Add(a, uint32(aN+4))) = u
	av = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741824 <= uint32(av) {
		c7 = aN
		c8 = u
		c9 = S
		da = aj
		by = av
		db = ah
		dc = T
		dd = U
		de = V
		goto ar
	}
	kh = base.B2i32(av == 0)
	if av == 0 {
		cL = av
		cM = kh
		goto u
	}
	aO = av << 2
	ki = base.B2i32(aO == 0)
	if aO == 0 {
		cL = aO
		cM = ki
		goto u
	}
	fz = *(*int32)(unsafe.Add(a, uint32(T)))
	base.MemoryCopy(m, aj, fz, aO)
	cL = aO
	cM = fz
u:
	fA = aN - 8
	*(*int32)(unsafe.Add(a, uint32(fA))) = S
	*(*int32)(unsafe.Add(a, uint32(aN+4))) = u
	bu = base.B2i32(S == 0)
	ak = fA
	al = cL
	am = cM
	goto cw
cx:
	if bu != 0 {
		cP = bu
		goto q
	}
	cN = S & 3
	if cN != 0 {
		cP = cN
		goto q
	}
	cO = cN
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn5546(m, u, S)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		e = cO
		f = u
		g = S
		h = ak
		i = y
		j = C
		k = al
		l = am
		n = c
		o = t
		p = T
		q = U
		r = V
		s = 8
		goto a
	}
	goto cA
cB:
	bv = cP
	goto cC
cD:
	cQ = 2
	cR = 0
	ko = m.G1
	if ko == cQ {
		goto dr
	}
	bw = cQ
	cS = t
	cT = t
	cU = cQ
	cV = cR
	cW = cR
ds:
	kz = m.G1
	kA = m.G1
	if kA == 2 {
		goto dt
	}
	fB = cR
du:
	if base.B2i32(kz == 0)|base.B2i32(fB == 0) != 0 {
		goto dv
	}
	fC = bw
dw:
	kJ = m.G1
	if kJ == 0 {
		goto dx
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	kT = m.G1
	if kT == 1 {
		e = bv
		f = u
		g = S
		h = ak
		i = y
		j = C
		k = al
		l = am
		n = c
		o = t
		p = T
		q = U
		r = V
		s = 9
		goto a
	}
	Z = fD
	goto cE
dr:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 24
	ks = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(ks)))
	kt = *(*int32)(unsafe.Add(a, uint32(aw)))
	ku = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	kw = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	kx = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	ky = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	bw = kt
	cS = ku
	cT = kv
	cU = kw
	cV = kx
	cW = ky
	goto ds
dy:
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = cX
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO + 4
	kP = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bw
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = cU
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = cV
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = cW
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS + 24
	fD = 0
	goto v
dt:
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD - 4
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	fB = kG
	goto du
dv:
	cX = 0
	m.StepsLeft = b - 1
	kH = Fn7028(m, bw, cS, cT, cU, cX, cV, cX, cW, 28471632, 2)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		goto dy
	}
	fC = kH
	goto dw
dx:
	fD = fC
	goto v
cF:
	*(*int32)(unsafe.Add(a, uint32(bv))) = Z
	kV = base.B2i32(Z == 0)
	if Z == 0 {
		aZ = kV
		af = u
		az = Z
		aA = ak
		aa = y
		D = C
		G = al
		H = am
		I = t
		J = T
		K = U
		L = V
		goto c
	}
	cY = Z & 3
	if cY != 0 {
		aZ = cY
		af = u
		az = Z
		aA = ak
		aa = y
		D = C
		G = al
		H = am
		I = t
		J = T
		K = U
		L = V
		goto c
	}
	bx = cY
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn5546(m, u, Z)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		e = bx
		f = u
		g = Z
		h = ak
		i = y
		j = C
		k = al
		l = am
		n = c
		o = t
		p = T
		q = U
		r = V
		s = 10
		goto a
	}
	goto cI
aq:
	fF = c0 + 8
	k0 = *(*int32)(unsafe.Add(a, uint32(fF)))
	eZ = fF
	ag = cZ
	co = k0
	e0 = c1
	bl = c2
	aG = c3
	aH = c4
	aI = c5
	aJ = c6
	goto aj
as:
	fG = 0
	k2 = m.G1
	if k2 == 2 {
		goto dz
	}
	df = 4
	fI = fG
dA:
	k9 = m.G1
	if k9 == 2 {
		goto dB
	}
	fJ = fG
dC:
	lg = m.G1
	if lg == 0 {
		goto dD
	}
	dg = df
	dh = fI
dE:
	lj = m.G1
	fK = 0
	if base.B2i32(lj == fK)|base.B2i32(fJ == fK) != 0 {
		goto dF
	}
dG:
	ll = m.G1
	if ll == 0 {
		goto dH
	}
dI:
	lv = m.G1
	if lv == 1 {
		e = c7
		f = c8
		g = c9
		h = da
		i = y
		j = C
		k = by
		l = db
		n = c
		o = t
		p = dc
		q = dd
		r = de
		s = 11
		goto a
	}
	goto at
dz:
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 - 8
	k6 = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(k6)))
	k7 = *(*int32)(unsafe.Add(a, uint32(fH)))
	k8 = *(*int32)(unsafe.Add(a, uint32(fH)+4))
	df = k7
	fI = k8
	goto dA
dJ:
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = 0
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 4
	lr = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = dg
	*(*int32)(unsafe.Add(a, uint32(fL)+4)) = dh
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 8
	goto dI
dB:
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc - 4
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	fJ = lf
	goto dC
dD:
	lh = m.G0
	bz = lh - 16
	m.G0 = bz
	*(*int32)(unsafe.Add(a, uint32(bz))) = df
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = by
	li = *(*int32)(unsafe.Add(a, _consts[5]))
	dg = li
	dh = bz
	goto dE
dF:
	m.StepsLeft = b - 1
	Fn4979(m, dg, 25349411, dh)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		goto dJ
	}
	goto dG
dH:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	Fn5020(m, bA, 25281876)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		e = bA
		f = di
		g = dj
		h = dk
		i = y
		j = C
		k = dl
		l = dm
		n = c
		o = t
		p = dn
		q = do
		r = dp
		s = 12
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	m.StepsLeft = b - 1
	Fn5020(m, ay, 25281876)
	a = m.M
	b = m.StepsLeft
	lB = m.G1
	if lB == 1 {
		e = ay
		f = aP
		g = aQ
		h = aR
		i = aS
		j = aT
		k = aU
		l = aV
		n = c
		o = t
		p = aW
		q = aX
		r = aY
		s = 13
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	lE = *(*int32)(unsafe.Add(a, _consts[5]))
	bB = lE
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4979(m, bB, 25297130, 0)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		e = bB
		f = dq
		g = dr
		h = ds
		i = dt
		j = du
		k = dv
		l = dw
		n = c
		o = dx
		p = dy
		q = dz
		r = dA
		s = 14
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	fZ = 0
	f0 = fZ
	f1 = 10
	f2 = fZ
	goto aK
aL:
	lK = *(*int32)(unsafe.Add(a, _consts[44]))
	bC = lK
	goto aM
aN:
	dB = 0
	lM = m.G1
	if lM == 2 {
		goto dK
	}
	dC = bC
	dD = 28
	bD = 27854880
	f3 = dB
	f4 = dB
dL:
	lW = m.G1
	if lW == 2 {
		goto dM
	}
	f5 = dB
dN:
	l4 = m.G1
	if l4 == 0 {
		goto dO
	}
	dF = f3
	dG = f4
dP:
	l9 = m.G1
	f7 = 0
	if base.B2i32(l9 == f7)|base.B2i32(f5 == f7) != 0 {
		goto dQ
	}
	f8 = bD
dR:
	mc = m.G1
	if mc == 0 {
		goto dS
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	mm = m.G1
	if mm == 1 {
		e = bC
		f = af
		g = az
		h = aA
		i = aa
		j = D
		k = G
		l = H
		n = c
		o = I
		p = J
		q = K
		r = L
		s = 15
		goto a
	}
	v = f9
	goto aO
dK:
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP - 20
	lQ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lR = *(*int32)(unsafe.Add(a, uint32(a0)))
	lS = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	lT = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	lU = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	lV = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	dC = lR
	dD = lS
	bD = lT
	f3 = lV
	f4 = lU
	goto dL
dT:
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(me))) = 0
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh + 4
	mi = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = dC
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = dG
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = dF
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml + 20
	f9 = 0
	goto w
dM:
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ - 4
	l1 = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	f5 = l3
	goto dN
dO:
	l5 = m.G0
	dE = l5 - 16
	m.G0 = dE
	m.StepsLeft = b - 1
	f6 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dE)+12)) = f6
	l6 = *(*int32)(unsafe.Add(a, uint32(f6+28)))
	l7 = *(*int32)(unsafe.Add(a, uint32(l6+12)))
	l8 = *(*int32)(unsafe.Add(a, uint32(l7+328)))
	dF = l8
	dG = dE
	goto dP
dQ:
	m.StepsLeft = b - 1
	ma = Fn5553(m, dF, dC, dD, bD)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		goto dT
	}
	f8 = ma
	goto dR
dS:
	m.G0 = dG + 16
	f9 = f8
	goto w
aP:
	ga = v + 20
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(v+16))))
	if mo&1 == 0 {
		goto dU
	}
	dH = ga
dV:
	*(*int32)(unsafe.Add(a, uint32(dH+4))) = aa
	w = dH
	bE = base.B2i32(aa == 0)
	goto aQ
dU:
	mp = *(*int32)(unsafe.Add(a, uint32(ga)))
	dH = mp
	goto dV
aR:
	if bE != 0 {
		dK = bE
		goto j
	}
	dI = aa & 3
	if dI != 0 {
		dK = dI
		goto j
	}
	dJ = dI
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5546(m, v, aa)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		e = v
		f = af
		g = w
		h = dJ
		i = aa
		j = D
		k = G
		l = H
		n = c
		o = I
		p = J
		q = K
		r = L
		s = 16
		goto a
	}
	goto aU
aV:
	dL = *(*int32)(unsafe.Add(a, uint32(af+4)))
	*(*int32)(unsafe.Add(a, uint32(w+12))) = dL
	bF = base.B2i32(dL == 0)
	an = dL
	goto aW
aX:
	if bF != 0 {
		dO = bF
		goto k
	}
	dM = an & 3
	if dM != 0 {
		dO = dM
		goto k
	}
	dN = dM
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn5546(m, v, an)
	a = m.M
	b = m.StepsLeft
	mw = m.G1
	if mw == 1 {
		e = v
		f = af
		g = w
		h = dN
		i = an
		j = D
		k = G
		l = H
		n = c
		o = I
		p = J
		q = K
		r = L
		s = 17
		goto a
	}
	goto a0
a1:
	gb = af + 8
	my = *(*int32)(unsafe.Add(a, uint32(gb)))
	bG = gb
	bH = my
	goto a2
a3:
	mA = m.G1
	if mA == 2 {
		goto dW
	}
	dP = v
	bI = bH
dX:
	mH = m.G1
	if mH == 2 {
		goto dY
	}
	gd = 0
dZ:
	mO = m.G1
	if mO == 0 {
		goto d0
	}
	gf = w
	bJ = bI
d1:
	mP = m.G1
	if mP == 0 {
		goto d2
	}
d3:
	mQ = m.G1
	gg = 0
	if base.B2i32(mQ == gg)|base.B2i32(gd == gg) != 0 {
		goto d4
	}
d:
	m1 = m.G1
	if m1 == 1 {
		e = v
		f = bG
		g = w
		h = bH
		i = an
		j = D
		k = G
		l = H
		n = c
		o = I
		p = J
		q = K
		r = L
		s = 18
		goto a
	}
	goto a4
dW:
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD - 8
	mE = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(mE)))
	mF = *(*int32)(unsafe.Add(a, uint32(gc)))
	mG = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	dP = mF
	bI = mG
	goto dX
d5:
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = 0
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW + 4
	mX = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = dP
	*(*int32)(unsafe.Add(a, uint32(gh)+4)) = bJ
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 + 8
	goto d
dY:
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK - 4
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	gd = mN
	goto dZ
d0:
	*(*int32)(unsafe.Add(a, uint32(w+8))) = bI
	ge = *(*int32)(unsafe.Add(a, uint32(bI+4)))
	gf = base.B2i32(ge == 0)
	bJ = ge
	goto d1
d2:
	if gf != 0 {
		goto d
	}
	if bJ&3 != 0 {
		goto d
	}
	goto d3
d4:
	m.StepsLeft = b - 1
	Fn5546(m, dP, bJ)
	a = m.M
	b = m.StepsLeft
	mR = m.G1
	if mR == 1 {
		goto d5
	}
	goto d
a5:
	m3 = *(*int32)(unsafe.Add(a, uint32(bG)))
	gi = *(*int32)(unsafe.Add(a, uint32(m3+4)))
	a2 = gi
	bK = base.B2i32(gi == 0)
	goto a6
a7:
	if bK != 0 {
		bL = bK
		goto l
	}
	dQ = a2 & 3
	if dQ != 0 {
		bL = dQ
		goto l
	}
	dR = dQ
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn5546(m, v, a2)
	a = m.M
	b = m.StepsLeft
	m6 = m.G1
	if m6 == 1 {
		e = v
		f = a2
		g = w
		h = dR
		i = an
		j = D
		k = G
		l = H
		n = c
		o = I
		p = J
		q = K
		r = L
		s = 19
		goto a
	}
	goto ba
bb:
	bM = a2
	goto bc
bd:
	if bM != 0 {
		dV = bM
		dW = bL
		a5 = an
		goto bm
	}
	gj = *(*int32)(unsafe.Add(a, uint32(D+4)))
	dS = *(*int32)(unsafe.Add(a, uint32(gj+28)))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = dS
	a3 = gj
	bN = base.B2i32(dS == 0)
	a4 = dS
	goto be
bf:
	if bN != 0 {
		aB = a3
		bO = bN
		goto m
	}
	dT = a4 & 3
	if dT != 0 {
		aB = a3
		bO = dT
		goto m
	}
	dU = dT
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn5546(m, v, a4)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == 1 {
		e = v
		f = a3
		g = w
		h = dU
		i = a4
		j = D
		k = G
		l = H
		n = c
		o = I
		p = J
		q = K
		r = L
		s = 20
		goto a
	}
	goto bi
bj:
	nd = *(*int32)(unsafe.Add(a, uint32(D+4)))
	gk = nd
	goto bk
bl:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(aB+84))))
	nf = *(*int32)(unsafe.Add(a, uint32(aB+36)))
	*(*int32)(unsafe.Add(a, uint32(w+20))) = nf
	ng = int32(uint32(gl)>>6) & 1
	*(*uint8)(unsafe.Add(a, uint32(w+24))) = uint8(ng)
	gu = aB
	gv = bO
	gw = gl
	gx = D
	goto bC
bn:
	aC = D
	goto bo
bp:
	gm = 0
	nj = m.G1
	if nj == 2 {
		goto d6
	}
	bP = 25356175
	ar = 9
	gn = gm
d7:
	nr = m.G1
	if nr == 2 {
		goto d8
	}
	bQ = gm
d9:
	ny = m.G1
	if ny == 0 {
		goto ea
	}
	Q = gn
eb:
	nA = m.G1
	if nA == 0 {
		goto ec
	}
	dZ = bP
ed:
	nB = m.G1
	gq = 0
	if base.B2i32(nB == gq)|base.B2i32(bQ == gq) != 0 {
		goto ee
	}
ef:
	nD = m.G1
	if nD == 0 {
		goto eg
	}
	bR = dZ
x:
	nE = m.G1
	if nE == 0 {
		goto eh
	}
	bS = bR
ei:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(bQ == 1) != 0 {
		goto ej
	}
	d0 = bS
ek:
	nK = m.G1
	if nK == 0 {
		goto el
	}
	bT = d0
	d1 = ar
em:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(bQ == 2) != 0 {
		goto en
	}
	gs = bT
eo:
	nO = m.G1
	if nO == 0 {
		goto ep
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	nY = m.G1
	if nY == 1 {
		e = v
		f = dV
		g = w
		h = dW
		i = a5
		j = aC
		k = G
		l = H
		n = c
		o = I
		p = J
		q = K
		r = L
		s = 21
		goto a
	}
	bU = gt
	goto bq
d6:
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm - 12
	nn = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(nn)))
	no = *(*int32)(unsafe.Add(a, uint32(dX)))
	np = *(*int32)(unsafe.Add(a, uint32(dX)+8))
	nq = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	bP = no
	ar = nq
	gn = np
	goto d7
i:
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = d4
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT + 4
	nU = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d2
	*(*int32)(unsafe.Add(a, uint32(d5)+4)) = d3
	*(*int32)(unsafe.Add(a, uint32(d5)+8)) = Q
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX + 12
	gt = 0
	goto y
d8:
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu - 4
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	bQ = nx
	goto d9
ea:
	nz = m.G0
	dY = nz - 32
	m.G0 = dY
	*(*int32)(unsafe.Add(a, uint32(dY)+12)) = 1610612736
	Q = dY
	goto eb
ec:
	if bP != 0 {
		bR = bP
		goto x
	}
	gp = 25403579
	if ar == 0 {
		bR = gp
		goto x
	}
	dZ = gp
	goto ed
ee:
	m.StepsLeft = b - 1
	Fn5015(m, 25298578, 755, 25209196, 25341829)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		d2 = dZ
		d3 = ar
		d4 = 0
		goto i
	}
	goto ef
eg:
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = bR
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = ar
	nF = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = nF
	nG = 0
	*(*uint16)(unsafe.Add(a, uint32(Q)+30)) = uint16(nG)
	bS = Q + 4
	goto ei
ej:
	m.StepsLeft = b - 1
	nI = Fn9416(m, bS)
	a = m.M
	b = m.StepsLeft
	gr = 1
	nJ = m.G1
	if nJ == gr {
		d2 = bS
		d3 = ar
		d4 = gr
		goto i
	}
	d0 = nI
	goto ek
el:
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = d0
	bT = Q + 4
	d1 = Q + 30
	goto em
en:
	m.StepsLeft = b - 1
	nM = Fn9390(m, 28506928, bT, d1)
	a = m.M
	b = m.StepsLeft
	nN = m.G1
	if nN == 1 {
		d2 = bT
		d3 = d1
		d4 = 2
		goto i
	}
	gs = nM
	goto eo
ep:
	m.G0 = Q + 32
	gt = gs
	goto y
br:
	bV = dV
	goto bs
bt:
	m.StepsLeft = b - 1
	n1 = Fn7019(m, bU, 2, bV)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		e = v
		f = bV
		g = w
		h = bU
		i = a5
		j = aC
		k = G
		l = H
		n = c
		o = I
		p = J
		q = K
		r = L
		s = 22
		goto a
	}
	as = n1
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(aC))) = as
	bW = base.B2i32(as == 0)
	goto bw
bx:
	if bW != 0 {
		goto f
	}
	if as&3 != 0 {
		goto f
	}
	goto by
bz:
	m.StepsLeft = b - 1
	Fn5546(m, v, as)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		e = v
		f = as
		g = w
		h = bW
		i = a5
		j = aC
		k = G
		l = H
		n = c
		o = I
		p = J
		q = K
		r = L
		s = 23
		goto a
	}
	goto f
bA:
	*(*int32)(unsafe.Add(a, uint32(w+20))) = 1
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint8)(unsafe.Add(a, uint32(w+24))) = uint8(n8)
	goto bB
bD:
	m.G0 = c + 16
	m.StepsLeft = b
	return v
bE:
	ob = *(*int32)(unsafe.Add(a, _consts[5]))
	ej = ob
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn4979(m, ej, 25297063, 0)
	a = m.M
	b = m.StepsLeft
	od = m.G1
	if od == 1 {
		e = ej
		f = d7
		g = d8
		h = d9
		i = ea
		j = eb
		k = ec
		l = ed
		n = ee
		o = ef
		p = eg
		q = eh
		r = ei
		s = 24
		goto a
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9371(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, gQ, gR, gS, gT, gU, e, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int32
	var g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, c, S, dP int32
	var cx, cy, cz, cA, dQ, cB, cC, cD, cE, cF, cG, cH, cI, cJ, dR, cK int32
	var cL, cM, cN, hh, hi, hj, hk, hl, hm, hn, ap, ho, hp, dS, dT, hq int32
	var hr, bP, h, bn, hs, dU, ht, hu, bo, hv, hw, dV, dW, l, n, B int32
	var I, cO, cP, cQ, cR, K, cS, T, U, aq, V, W, i, X, Y, hx int32
	var dX, dY, dZ, cT, ar, as, bQ, hy, cU, hz, d0, bp, bR, hA, bq, cV int32
	var d1, d2, hB, hC, br, hD, d3, hE, d4, cW, cX, cY, d5, d6, d7, cZ int32
	var d8, hF, d9, bs, ea, bt, c0, bS, hG, eb, ec, ed, hH, hI, ee, ef int32
	var eg, hJ, bu, L, hK, hL, hM, hN, bT, eh, bU, hO, ei, ej, ek, hP int32
	var bv, hQ, el, em, bV, en, hR, at, bW, bX, bY, bZ, hS, hT, eo, au int32
	var N, hU, hV, ep, hW, b0, hX, c1, aF, hY, eq, c2, c3, c4, hZ, h0 int32
	var h1, c5, h2, b1, b2, b3, b4, h3, er, es, et, eu, ev, h4, ew, h5 int32
	var ex, ey, ez, bw, eA, bx, c6, b5, h6, eB, eC, eD, h7, h8, eE, eF int32
	var eG, h9, by, O, ia, ib, ic, id, b6, eH, b7, ie, eI, eJ, eK, c7 int32
	var eL, eM, ig, eN, ih, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int32
	var eZ, e0, ii, e1, e2, c8, ij, e3, e4, e5, e6, e7, aG, bz, e8, b8 int32
	var c9, o, ik, b9, il, im, ca, J, in, e9, fa, io, fb, fc, p, fd int32
	var av, Z, C, aa, fe, da, ff, ab, ip, iq, db, aw, ir, fg, dc, fh int32
	var fi, is, it, cb, cc, iu, iv, iw, aH, ix, dd, fj, iy, fk, iz, cd int32
	var fl, fm, fn, fo, de, bA, fp, fq, iA, bB, df, fr, ce, fs, bC, dg int32
	var iB, ft, fu, fv, fw, fx, fy, fz, fA, iC, fB, aI, P, ac, ad, ae int32
	var iD, dh, fC, iE, fD, fE, di, cf, cg, ch, bD, ci, cj, ck, cl, iF int32
	var fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, iG, dj, fP, fQ, fR, fS int32
	var fT, fU, fV, fW, D, E, F, cm, d, fX, fY, j, af, aJ, fZ, G int32
	var iH, bE, f0, iI, iJ, iK, iL, cn, H, q, r, iM, ax, iN, aK, iO int32
	var iP, f1, iQ, dk, co, aL, iR, cp, dl, f2, f3, iS, iT, iU, f4, iV int32
	var cq, cr, cs, ay, az, iW, iX, iY, aM, iZ, bF, i0, f5, i1, f6, i2 int32
	var dm, f7, f8, f9, bG, ga, ct, bH, bI, i3, aN, gb, i4, i5, i6, gc int32
	var gd, ge, gf, gg, i7, i8, gh, gi, gj, dn, do, gk, dp, cu, dq, dr int32
	var i9, gl, gm, gn, bJ, ds, bK, aA, bL, bM, bN, ja, gp, dt, du, dv int32
	var dw, dx, dy, dz, jb, gq, ag, ah, Q, ai, aj, ak, al, R, am, jc int32
	var cv, gr, jd, gs, k, aB, aC, aD, s, t, u, v, w, x, y, z int32
	var A, je, gt, cw, aO, dA, gu, bO, gv, an, jf, ao, jg, gw, gx, gy int32
	var gz, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, jh, gA int32
	var aP, aQ, aE, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, ji int32
	var gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, jj int32
	var jk, dO, jl, jm, jn, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, jo, jp, jq, jr, js, jt, f int32
	var ju, jv, jw int32
	var jx, jy int64
	g = 0
	gQ = m.G1
	if gQ == 2 {
		goto s
	}
	c = l0
	S = l1
	dP = g
	cx = g
	cy = g
	cz = g
	cA = g
	dQ = g
	cB = g
	cC = g
	cD = g
	cE = g
	cF = g
	cG = g
	cH = g
	cI = g
	cJ = g
	dR = g
	cK = g
	cL = g
	cM = g
	cN = g
t:
	hh = m.G1
	if hh == 2 {
		goto u
	}
	ap = g
v:
	ho = m.G1
	if ho == 0 {
		goto w
	}
	bP = dP
	h = dQ
	bn = dR
x:
	hs = m.G1
	dU = 0
	if base.B2i32(hs == dU)|base.B2i32(ap == dU) != 0 {
		goto y
	}
	bo = cx
z:
	hv = m.G1
	if hv == 0 {
		goto A
	}
	dW = bP
	l = cE
	n = cG
	B = cI
	I = cJ
B:
	cO = dW
	cP = bo
	cQ = cy
	cR = cz
	K = cA
	cS = cB
	T = cC
	U = cD
	aq = cF
	V = cH
	W = cK
	i = cL
	X = cM
	Y = cN
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = m.G1
	if hx == 0 {
		goto C
	}
	cT = cO
	ar = cP
	as = cR
	bQ = cS
D:
	hy = m.G1
	if hy == 0 {
		goto E
	}
	bp = cT
	bR = cQ
F:
	hA = m.G1
	if hA == 0 {
		goto G
	}
	at = bp
	bW = ar
	bX = bR
	bY = as
	bZ = bQ
H:
	hS = m.G1
	if hS == 0 {
		goto I
	}
	au = bX
	N = bY
J:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(ap == 1) != 0 {
		goto K
	}
	b0 = bW
L:
	hX = m.G1
	if hX == 0 {
		goto M
	}
	c2 = b0
	c3 = au
	c4 = N
N:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(ap == 2) != 0 {
		goto O
	}
	c5 = c2
P:
	h2 = m.G1
	if h2 == 0 {
		goto Q
	}
R:
	b1 = at
	b2 = c5
	b3 = c3
	b4 = c4
h:
	h3 = m.G1
	if h3 == 0 {
		goto S
	}
	eR = b1
	eS = b2
	eT = b3
	eU = b4
T:
	eV = eR
	eW = eS
	eX = eT
	eY = eU
	eZ = K
	e0 = bZ
U:
	ii = m.G1
	if ii == 0 {
		goto V
	}
	e4 = eV
	e5 = eX
	e6 = eY
	e7 = e0
W:
	aG = e4
	bz = eW
	e8 = e5
	b8 = e6
	c9 = eZ
	o = e7
X:
	ik = m.G1
	if ik != 0 {
		goto Y
	}
	b9 = base.B2i32(4 < uint32(bz&255))
Z:
	il = m.G1
	if il == 0 {
		goto aa
	}
	ca = b9
	J = aq
ab:
	in = m.G1
	if in == 0 {
		goto ac
	}
	fc = bz
	p = ca
	fd = c9
	av = U
	Z = V
ad:
	C = aG
	aa = fc
	fe = b8
	da = fd
	ff = T
	ab = W
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ip = m.G1
	if ip == 0 {
		goto af
	}
	db = fe
	aw = ff
ag:
	ir = m.G1
	if ir == 0 {
		goto ah
	}
	cb = db
	cc = da
ai:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(ap == 3) != 0 {
		goto aj
	}
	aH = aw
ak:
	ix = m.G1
	if ix == 0 {
		goto al
	}
	fm = cb
	fn = cc
	fo = ab
am:
	de = fm
	bA = fn
	fp = aH
	fq = fo
an:
	iA = m.G1
	if iA == 0 {
		goto ao
	}
	bC = fp
	dg = fq
ap:
	iB = m.G1
	if iB == 0 {
		goto aq
	}
	fu = C
	fv = de
ar:
	fw = fu
	fx = fv
	fy = bA
	fz = bC
	fA = dg
as:
	iC = m.G1
	if iC != 0 {
		goto at
	}
	fB = -2
au:
	aI = fw
	P = fB
	ac = fy
	ad = fz
	ae = fA
c:
	iD = m.G1
	if iD == 0 {
		goto av
	}
	fD = aI
	fE = ac
aw:
	di = fD
	cf = aa
	cg = p
	ch = P
	bD = fE
	ci = ad
	cj = av
	ck = Z
	cl = ae
m:
	iF = m.G1
	if iF == 0 {
		goto ax
	}
	fF = di
	fG = cf
	fH = cg
	fI = ch
	fJ = bD
	fK = ci
	fL = cj
	fM = J
	fN = ck
	fO = cl
ay:
	iG = m.G1
	if iG == 0 {
		goto az
	}
	fS = fF
	fT = fH
	fU = fK
	fV = fL
	fW = fM
	D = fO
	E = X
aA:
	F = fS
	cm = fG
	d = fT
	fX = fI
	fY = fJ
	j = fU
	af = fV
	aJ = fW
	fZ = fN
	G = Y
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iH = m.G1
	if iH == 0 {
		goto aC
	}
	H = fX
	q = fY
	r = fZ
aD:
	iM = m.G1
	if iM == 0 {
		goto aE
	}
	dk = cm
	co = q
	aL = af
aF:
	iR = m.G1
	if iR == 0 {
		goto aG
	}
	cq = dk
	cr = co
	cs = aL
	ay = r
	az = G
aH:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(ap == 4) != 0 {
		goto aI
	}
	aM = cq
aJ:
	iZ = m.G1
	if iZ == 0 {
		goto aK
	}
	f7 = aM
	f8 = cr
	f9 = cs
aL:
	bG = f7
	ga = f8
	ct = f9
	bH = ay
	bI = az
aM:
	i3 = m.G1
	if i3 == 0 {
		goto aN
	}
	gc = bG
	gd = ga
	ge = ct
	gf = bH
	gg = bI
aO:
	i7 = m.G1
	if i7 == 0 {
		goto aP
	}
	gi = d
	gj = gd
aQ:
	dn = gc
	do = gi
	gk = gj
	dp = j
	cu = ge
	dq = gf
	dr = gg
aR:
	i9 = m.G1
	if i9 == 0 {
		goto aS
	}
	bJ = dn
	ds = do
	bK = gk
	aA = dp
	bL = cu
	bM = dq
	bN = dr
n:
	ja = m.G1
	if ja == 0 {
		goto aT
	}
	dt = bJ
	du = ds
	dv = bK
	dw = aA
	dx = bL
	dy = bM
	dz = bN
o:
	jb = m.G1
	if jb != 0 {
		goto aU
	}
	gq = F
aV:
	ag = dt
	ah = du
	Q = H
	ai = dv
	aj = dw
	ak = dx
	al = dy
	R = gq
	am = dz
d:
	jc = m.G1
	if jc == 0 {
		goto aW
	}
	gr = F
aX:
	jd = m.G1
	if jd != 0 {
		goto aY
	}
	gs = R
aZ:
	k = gs
	aB = ag
	aC = ah
	aD = Q
	s = ai
	t = aj
	u = ak
	v = aJ
	w = al
	x = D
	y = R
	z = E
	A = am
a:
	je = m.G1
	if je == 0 {
		goto a0
	}
	dB = k
	dC = aB
	dD = aC
	dE = aD
	dF = s
	dG = t
	dH = u
	dI = v
	dJ = w
	dK = x
	dL = y
	dM = z
	dN = A
p:
	jh = m.G1
	if jh != 0 {
		goto a1
	}
	gA = 1
a2:
	aP = c
	aQ = dB
	aE = gA
	aR = dD
	aS = dE
	aT = dF
	aU = o
	aV = dG
	aW = dH
	aX = dI
	aY = dJ
	aZ = dK
	a0 = dL
	a1 = dM
	a2 = dN
e:
	ji = m.G1
	if ji == 0 {
		goto a3
	}
	gB = aP
	gC = aQ
	gD = aE
	gE = aR
	gF = aS
	gG = aT
	gH = aU
	gI = aV
	gJ = aW
	gK = aX
	gL = aY
	gM = aZ
	gN = a0
	gO = a1
	gP = a2
a4:
	jj = m.G1
	if jj == 0 {
		goto a5
	}
	dO = gB
a6:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(ap == 5) != 0 {
		goto a7
	}
a8:
	jn = m.G1
	if jn == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 88
	gU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(gU)))
	gV = *(*int32)(unsafe.Add(a, uint32(e)))
	gW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	gZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	g0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	g1 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	g2 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	g3 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	g4 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	g5 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	g6 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	g8 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	g9 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	ha = *(*int32)(unsafe.Add(a, uint32(e)+64))
	hb = *(*int32)(unsafe.Add(a, uint32(e)+68))
	hc = *(*int32)(unsafe.Add(a, uint32(e)+72))
	hd = *(*int32)(unsafe.Add(a, uint32(e)+76))
	he = *(*int32)(unsafe.Add(a, uint32(e)+80))
	hf = *(*int32)(unsafe.Add(a, uint32(e)+84))
	hg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = gV
	S = hg
	dP = gW
	cx = gX
	cy = gY
	cz = gZ
	cA = g0
	dQ = g1
	cB = g2
	cC = g3
	cD = g4
	cE = g5
	cF = g6
	cG = g7
	cH = g9
	cI = g8
	cJ = ha
	dR = hb
	cK = hc
	cL = hd
	cM = he
	cN = hf
	goto t
b:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = bm
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 4
	jt = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a7
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a8
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = a9
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ba
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = bb
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = bc
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bd
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = be
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = bg
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = bf
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = bh
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = bn
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = bj
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = bk
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = bl
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 88
	m.StepsLeft = b
	return 0
u:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 4
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ap = hn
	goto v
w:
	hp = m.G0
	dS = hp - 32
	m.G0 = dS
	dT = c + 8
	hq = *(*int32)(unsafe.Add(a, uint32(dT)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq+4)))
	bP = hr
	h = dS
	bn = dT
	goto x
y:
	m.StepsLeft = b - 1
	ht = m.T0[bP].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		a3 = c
		a4 = bP
		a5 = cx
		a6 = cy
		a7 = cz
		a8 = cA
		a9 = cB
		ba = cC
		bb = cD
		bc = cE
		bd = cF
		be = cG
		bf = cH
		bg = cI
		bh = cJ
		bi = cK
		bj = cL
		bk = cM
		bl = cN
		bm = 0
		goto b
	}
	bo = ht
	goto z
A:
	hw = base.B2i32(bo == -1)
	if bo == -1 {
		goto ba
	}
	dV = bo
bb:
	dW = hw
	l = c + 20
	n = c + 12
	B = dV
	I = c + 16
	goto B
ba:
	dV = 0
	goto bb
C:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	dY = int32(1) << (uint(dX) % 32)
	dZ = *(*int32)(unsafe.Add(a, uint32(I)))
	cT = base.B2i32(dY == dZ)
	ar = dX
	as = dY
	bQ = dZ
	goto D
E:
	if cT == 0 {
		goto bc
	}
bd:
	d0 = *(*int32)(unsafe.Add(a, uint32(n)))
	bp = d0
	bR = base.B2i32(uint32(d0) < 4)
	goto F
bc:
	cU = *(*int32)(unsafe.Add(a, uint32(c+4)))
	hz = base.B2i32(cU != -1)
	if cU != -1 {
		aG = cU
		bz = ar
		e8 = hz
		b8 = as
		c9 = K
		o = bQ
		goto X
	}
	goto bd
G:
	if bR == 0 {
		goto be
	}
	d1 = bR
	d2 = bQ
bf:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	hB = base.B2i32(uint32(ar) < 5)
	if uint32(ar) < 5 {
		cW = hB
		cX = d1
		cY = K
		goto q
	}
	hC = *(*int32)(unsafe.Add(a, uint32(ar<<3)+uint32(_consts[38])))
	br = hC << 2
	hD = base.B2i32(br == 0)
	if br == 0 {
		cW = br
		cX = hD
		cY = K
		goto q
	}
	d3 = int32(8) << (uint(ar) % 32)
	hE = *(*int32)(unsafe.Add(a, uint32(l)))
	d4 = int32(int64(d3) + int64(hE))
	base.MemoryFill(m, d4, int32(0), br)
	cW = br
	cX = d4
	cY = d3
q:
	d5 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if uint32(d5) < uint32(d6) {
		goto bg
	}
bh:
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	eV = cW
	eW = hP
	eX = cX
	eY = as
	eZ = cY
	e0 = d2
	goto U
bi:
	bv = bq - 1
	if 134217728 <= uint32(bv) {
		gB = c
		gC = bp
		gD = bv
		gE = cV
		gF = as
		gG = K
		gH = bq
		gI = T
		gJ = U
		gK = aq
		gL = V
		gM = W
		gN = i
		gO = X
		gP = Y
		goto a4
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = hQ
	el = 32 - base.I32_clz(bv)
	em = 2
	if uint32(em) < uint32(el) {
		goto bj
	}
	bV = em
bk:
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(bV)
	en = bV << 3
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(en)+uint32(_consts[45]))))
	*(*uint16)(unsafe.Add(a, uint32(h)+9)) = uint16(hR)
	at = int32(8) << (uint(bV) % 32)
	bW = bv
	bX = base.B2i32(uint32(bv) < 16)
	bY = en
	bZ = bq
	goto H
be:
	bq = bp << 1
	cV = base.B2i32(uint32(bq) <= uint32(as))
	if cV&base.B2i32(uint32(as) < uint32(bp<<2)) == 0 {
		goto bi
	}
	d1 = cV
	d2 = bq
	goto bf
bg:
	d7 = c + 20
	cZ = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = c + 2
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bs = int32(int64(cZ) + int64(int32(8)<<(uint(d9)%32)))
	ea = c + 12
	bt = 0
	c0 = d5
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = cZ + c0<<3
	hG = *(*int32)(unsafe.Add(a, uint32(bS)))
	if hG != -1 {
		goto bm
	}
	ej = bt
bn:
	ek = c0 + 1
	if ek != d6 {
		bt = ej
		c0 = ek
		goto bl
	}
	goto bh
bm:
	eb = cZ + bt<<3
	if bS != eb {
		goto bo
	}
bp:
	if base.B2i32(uint32(d9) < 5)|base.B2i32(bs == 0) != 0 {
		goto f
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ed = -1
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	ee = *(*int32)(unsafe.Add(a, uint32(bS)))
	ef = ee
	eg = ee
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 5 <= uint32(ec) {
		goto br
	}
	bu = 0
bs:
	L = ef & int32(int64(ed<<(uint(hH)%32))^int64(ed))
	switch hI {
	case 0:
		goto bt
	case 1:
		goto bu
	case 2:
		goto bv
	default:
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bu+L<<2)))
	bT = hN
i:
	if 2 <= uint32(bT) {
		goto bw
	}
	bU = bt + 2
	switch hF {
	case 0:
		goto bx
	case 1:
		goto by
	case 2:
		goto bz
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bs+L<<2))) = bU
f:
	hO = *(*int32)(unsafe.Add(a, uint32(ea)))
	ei = 1
	*(*int32)(unsafe.Add(a, uint32(ea))) = hO + ei
	ej = bt + ei
	goto bn
bo:
	jx = *(*int64)(unsafe.Add(a, uint32(bS)))
	*(*int64)(unsafe.Add(a, uint32(eb))) = jx
	goto bp
br:
	hJ = *(*int32)(unsafe.Add(a, uint32(d7)))
	bu = int32(int64(hJ) + int64(int32(8)<<(uint(ec)%32)))
	goto bs
bv:
	hM = *(*int32)(unsafe.Add(a, uint32(bu+L<<2)))
	bT = hM
	goto i
bu:
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(bu+L<<1))))
	bT = hL
	goto i
bt:
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(L+bu))))
	bT = hK
	goto i
bw:
	eh = int32(uint32(eg) >> 11)
	ef = eh + L*5 + 1
	eg = eh
	goto bq
bz:
	*(*int32)(unsafe.Add(a, uint32(bs+L<<2))) = bU
	goto f
by:
	*(*uint16)(unsafe.Add(a, uint32(bs+L<<1))) = uint16(bU)
	goto f
bx:
	*(*uint8)(unsafe.Add(a, uint32(L+bs))) = uint8(bU)
	goto f
bj:
	bV = el
	goto bk
I:
	if bX != 0 {
		c2 = bW
		c3 = bX
		c4 = bY
		goto N
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[38])))
	eo = hT << 2
	au = eo + at
	N = eo
	goto J
K:
	m.StepsLeft = b - 1
	hV = Fn5715(m, au)
	a = m.M
	b = m.StepsLeft
	ep = 1
	hW = m.G1
	if hW == ep {
		a3 = c
		a4 = at
		a5 = bW
		a6 = au
		a7 = N
		a8 = K
		a9 = bZ
		ba = T
		bb = U
		bc = l
		bd = aq
		be = n
		bf = V
		bg = B
		bh = I
		bi = W
		bj = i
		bk = X
		bl = Y
		bm = ep
		goto b
	}
	b0 = hV
	goto L
M:
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = b0
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c1
	aF = at + b0
	hY = base.B2i32(aF == c1)
	if aF == c1 {
		b1 = hY
		b2 = aF
		b3 = au
		b4 = N
		goto h
	}
	eq = base.B2i32(N == 0)
	if N == 0 {
		b1 = eq
		b2 = aF
		b3 = au
		b4 = N
		goto h
	}
	base.MemoryFill(m, aF, int32(0), N)
	b1 = eq
	b2 = aF
	b3 = au
	b4 = N
	goto h
O:
	m.StepsLeft = b - 1
	h0 = Fn5715(m, at)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		a3 = c
		a4 = at
		a5 = c2
		a6 = c3
		a7 = c4
		a8 = K
		a9 = bZ
		ba = T
		bb = U
		bc = l
		bd = aq
		be = n
		bf = V
		bg = B
		bh = I
		bi = W
		bj = i
		bk = X
		bl = Y
		bm = 2
		goto b
	}
	c5 = h0
	goto P
Q:
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = c5
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	goto R
S:
	er = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+11)) = uint8(er)
	es = h + 8
	et = *(*int32)(unsafe.Add(a, uint32(c+4)))
	eu = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if uint32(et) < uint32(eu) {
		goto bA
	}
bB:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	eL = int32(8) << (uint(c7) % 32)
	eM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 5 <= uint32(c7) {
		goto bC
	}
	eN = eL
bD:
	m.StepsLeft = b - 1
	Fn5740(m, eM, eN)
	a = m.M
	b = m.StepsLeft
	ih = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(l))) = ih
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(eO)
	eP = c + 1
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(h)+9)))
	*(*uint16)(unsafe.Add(a, uint32(eP))) = uint16(eQ)
	eR = eP
	eS = eO
	eT = eQ
	eU = eM
	goto T
bA:
	ev = 20
	h4 = *(*int32)(unsafe.Add(a, uint32(c+ev)))
	ew = h + 10
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	ey = h + 28
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	bw = int32(int64(ez) + int64(int32(8)<<(uint(ex)%32)))
	eA = h + ev
	bx = er
	c6 = et
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = h4 + c6<<3
	h6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if h6 != -1 {
		goto bF
	}
	eJ = bx
bG:
	eK = c6 + 1
	if eK != eu {
		bx = eJ
		c6 = eK
		goto bE
	}
	goto bB
bF:
	eB = ez + bx<<3
	if b5 != eB {
		goto bH
	}
bI:
	if base.B2i32(uint32(ex) < 5)|base.B2i32(bw == 0) != 0 {
		goto g
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	eD = -1
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	eE = *(*int32)(unsafe.Add(a, uint32(b5)))
	eF = eE
	eG = eE
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 5 <= uint32(eC) {
		goto bK
	}
	by = 0
bL:
	O = eF & int32(int64(eD<<(uint(h7)%32))^int64(eD))
	switch h8 {
	case 0:
		goto bM
	case 1:
		goto bN
	case 2:
		goto bO
	default:
	}
	id = *(*int32)(unsafe.Add(a, uint32(by+O<<2)))
	b6 = id
j:
	if 2 <= uint32(b6) {
		goto bP
	}
	b7 = bx + 2
	switch h5 {
	case 0:
		goto bQ
	case 1:
		goto bR
	case 2:
		goto bS
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bw+O<<2))) = b7
g:
	ie = *(*int32)(unsafe.Add(a, uint32(eA)))
	eI = 1
	*(*int32)(unsafe.Add(a, uint32(eA))) = ie + eI
	eJ = bx + eI
	goto bG
bH:
	jy = *(*int64)(unsafe.Add(a, uint32(b5)))
	*(*int64)(unsafe.Add(a, uint32(eB))) = jy
	goto bI
bK:
	h9 = *(*int32)(unsafe.Add(a, uint32(ey)))
	by = int32(int64(h9) + int64(int32(8)<<(uint(eC)%32)))
	goto bL
bO:
	ic = *(*int32)(unsafe.Add(a, uint32(by+O<<2)))
	b6 = ic
	goto j
bN:
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(by+O<<1))))
	b6 = ib
	goto j
bM:
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(O+by))))
	b6 = ia
	goto j
bP:
	eH = int32(uint32(eG) >> 11)
	eF = eH + O*5 + 1
	eG = eH
	goto bJ
bS:
	*(*int32)(unsafe.Add(a, uint32(bw+O<<2))) = b7
	goto g
bR:
	*(*uint16)(unsafe.Add(a, uint32(bw+O<<1))) = uint16(b7)
	goto g
bQ:
	*(*uint8)(unsafe.Add(a, uint32(O+bw))) = uint8(b7)
	goto g
bC:
	ig = *(*int32)(unsafe.Add(a, uint32(c7<<3)+uint32(_consts[38])))
	eN = int32(int64(eL) + int64(ig<<2))
	goto bD
V:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(c+4))) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(I))) = e2
	c8 = c + 3
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	e3 = ij + 1
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(e3)
	e4 = e1
	e5 = e3
	e6 = c8
	e7 = e2
	goto W
Y:
	b9 = e8
	goto Z
aa:
	if b9 != 0 {
		fF = aG
		fG = bz
		fH = b9
		fI = b8
		fJ = c9
		fK = T
		fL = U
		fM = aq
		fN = V
		fO = W
		goto ay
	}
	im = *(*int32)(unsafe.Add(a, uint32(n)))
	ca = base.B2i32(uint32(aG) < uint32(o))
	J = im
	goto ab
ac:
	if ca != 0 {
		e9 = 3
		fa = c + e9
		io = int32(*(*uint8)(unsafe.Add(a, uint32(fa))))
		fb = *(*int32)(unsafe.Add(a, uint32(l)))
		fc = fb + aG<<(uint(e9)%32)
		p = fb
		fd = J
		av = fa
		Z = io
		goto ad
	}
	di = aG
	cf = bz
	cg = ca
	ch = b8
	bD = J
	ci = T
	cj = U
	ck = V
	cl = W
	goto m
af:
	iq = *(*int32)(unsafe.Add(a, uint32(aa)))
	db = 0
	aw = base.B2i32(B != iq)
	goto ag
ah:
	if aw != 0 {
		de = db
		bA = da
		fp = aw
		fq = ab
		goto an
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	dc = base.B2i32(fg != S)
	if dc != 0 {
		is = *(*int32)(unsafe.Add(a, uint32(bn)))
		it = *(*int32)(unsafe.Add(a, uint32(is)))
		cb = fg
		cc = it
		goto ai
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l)))
	fi = base.B2i32(p != fh)
	if p != fh {
		fw = fi
		fx = C
		fy = dc
		fz = aw
		fA = ab
		goto as
	}
	aI = fi
	P = C
	ac = dc
	ad = aw
	ae = ab
	goto c
aj:
	m.StepsLeft = b - 1
	iv = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, S, cb)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		a3 = c
		a4 = C
		a5 = aa
		a6 = p
		a7 = cb
		a8 = cc
		a9 = o
		ba = aw
		bb = av
		bc = l
		bd = J
		be = n
		bf = Z
		bg = B
		bh = I
		bi = ab
		bj = i
		bk = X
		bl = Y
		bm = 3
		goto b
	}
	aH = iv
	goto ak
al:
	dd = -2
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	iy = base.B2i32(Z != fj)
	if Z != fj {
		aI = C
		P = dd
		ac = iy
		ad = aH
		ae = ab
		goto c
	}
	fk = *(*int32)(unsafe.Add(a, uint32(I)))
	iz = base.B2i32(o != fk)
	if o != fk {
		aI = C
		P = dd
		ac = iz
		ad = aH
		ae = ab
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(n)))
	fl = base.B2i32(J != cd)
	if J != cd {
		aI = C
		P = dd
		ac = cd
		ad = aH
		ae = fl
		goto c
	}
	fm = base.B2i32(aH == 0)
	fn = cd
	fo = fl
	goto am
ao:
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	df = base.B2i32(bB != p)
	if bB != p {
		goto r
	}
	if de != 0 {
		goto r
	}
	fr = aa + 8
	ce = C + 1
	fs = base.B2i32(o != ce)
	if o != ce {
		C = ce
		aa = fr
		fe = fs
		da = bA
		ff = bB
		ab = df
		goto ae
	}
	di = ce
	cf = fr
	cg = p
	ch = fs
	bD = bA
	ci = bB
	cj = av
	ck = Z
	cl = df
	goto m
r:
	bC = bB
	dg = df
	goto ap
aq:
	ft = base.B2i32(p == bC)
	if p == bC {
		aI = ft
		P = C
		ac = bA
		ad = bC
		ae = dg
		goto c
	}
	fu = ft
	fv = C
	goto ar
at:
	fB = fx
	goto au
av:
	dh = P + 2
	switch dh {
	case 0:
		cO = dh
		cP = aa
		cQ = p
		cR = P
		K = ac
		cS = o
		T = ad
		U = av
		aq = J
		V = Z
		W = ae
		goto l
	case 1:
	default:
		dB = dh
		dC = aa
		dD = p
		dE = P
		dF = ac
		dG = ad
		dH = av
		dI = J
		dJ = Z
		dK = ae
		dL = i
		dM = X
		dN = Y
		goto p
	}
	fC = c + 12
	iE = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = fC
	fE = iE
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bD + 1
	k = -1
	aB = cf
	aC = cg
	aD = ch
	s = bD
	t = ci
	u = cj
	v = J
	w = ck
	x = cl
	y = i
	z = X
	A = Y
	goto a
az:
	dj = -1
	fP = *(*int32)(unsafe.Add(a, uint32(l)))
	fQ = c + 1
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(fQ))))
	fS = B & int32(int64(dj<<(uint(fR)%32))^int64(dj))
	fT = dj
	fU = fP
	fV = fR
	fW = B
	D = fP
	E = fQ
	goto aA
aC:
	bE = int32(int64(j) + int64(int32(8)<<(uint(cm)%32)))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	switch f0 {
	case 0:
		goto bT
	case 1:
		goto bU
	case 2:
		goto bV
	default:
	}
	iL = *(*int32)(unsafe.Add(a, uint32(F<<2+bE)))
	cn = iL
k:
	H = cn
	q = bE
	r = f0
	goto aD
bV:
	iK = *(*int32)(unsafe.Add(a, uint32(F<<2+bE)))
	cn = iK
	goto k
bU:
	iJ = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1+bE))))
	cn = iJ
	goto k
bT:
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(F+bE))))
	cn = iI
	goto k
aE:
	switch H {
	case 0:
		goto bW
	case 1:
		gc = cm
		gd = q
		ge = af
		gf = r
		gg = G
		goto aO
	default:
	}
	f1 = D + H<<3
	iQ = *(*int32)(unsafe.Add(a, uint32(f1-16)))
	dk = 1
	co = f1
	aL = base.B2i32(B != iQ)
	goto aF
bW:
	ax = c + 12
	iN = *(*int32)(unsafe.Add(a, uint32(ax)))
	aK = iN + 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = aK
	if d == -1 {
		k = F
		aB = ax
		aC = d
		aD = H
		s = q
		t = j
		u = af
		v = aK
		w = r
		x = D
		y = i
		z = E
		A = G
		goto a
	}
	switch r {
	case 0:
		goto bX
	case 1:
		goto bY
	case 2:
		goto bZ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(q+d<<2))) = 0
	k = d
	aB = ax
	aC = d
	aD = H
	s = q
	t = j
	u = af
	v = aK
	w = r
	x = D
	y = i
	z = E
	A = G
	goto a
bZ:
	*(*int32)(unsafe.Add(a, uint32(q+d<<2))) = 0
	k = d
	aB = ax
	aC = d
	aD = H
	s = q
	t = j
	u = af
	v = aK
	w = r
	x = D
	y = i
	z = E
	A = G
	goto a
bY:
	iP = 0
	*(*uint16)(unsafe.Add(a, uint32(q+d<<1))) = uint16(iP)
	k = d
	aB = ax
	aC = d
	aD = H
	s = q
	t = j
	u = af
	v = aK
	w = r
	x = D
	y = i
	z = E
	A = G
	goto a
bX:
	iO = 0
	*(*uint8)(unsafe.Add(a, uint32(d+q))) = uint8(iO)
	k = d
	aB = ax
	aC = d
	aD = H
	s = q
	t = j
	u = af
	v = aK
	w = r
	x = D
	y = i
	z = E
	A = G
	goto a
aG:
	if aL != 0 {
		bG = dk
		ga = co
		ct = aL
		bH = r
		bI = G
		goto aM
	}
	cp = *(*int32)(unsafe.Add(a, uint32(co-12)))
	dl = base.B2i32(cp != S)
	if dl != 0 {
		iS = *(*int32)(unsafe.Add(a, uint32(n)))
		iT = *(*int32)(unsafe.Add(a, uint32(bn)))
		iU = *(*int32)(unsafe.Add(a, uint32(iT)))
		f4 = c + 3
		iV = int32(*(*uint8)(unsafe.Add(a, uint32(f4))))
		cq = cp
		cr = f4
		cs = iV
		ay = iS
		az = iU
		goto aH
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(l)))
	f3 = base.B2i32(j == f2)
	if j == f2 {
		dt = cp
		du = f3
		dv = dl
		dw = j
		dx = aL
		dy = r
		dz = G
		goto o
	}
	ag = cp
	ah = f3
	Q = -2
	ai = dl
	aj = j
	ak = aL
	al = r
	R = i
	am = G
	goto d
aI:
	m.StepsLeft = b - 1
	iX = m.T0[az].(func(*base.Module, int32, int32) int32)(m, S, cq)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		a3 = c
		a4 = F
		a5 = cq
		a6 = d
		a7 = H
		a8 = cr
		a9 = o
		ba = j
		bb = cs
		bc = l
		bd = aJ
		be = n
		bf = ay
		bg = B
		bh = I
		bi = D
		bj = i
		bk = E
		bl = az
		bm = 4
		goto b
	}
	aM = iX
	goto aJ
aK:
	bF = cs & 255
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	f5 = base.B2i32(bF == i0)
	if f5 == 0 {
		goto b0
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(I)))
	f6 = base.B2i32(o == i1)
	if f6 == 0 {
		goto b1
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(n)))
	dm = base.B2i32(ay == i2)
	if dm == 0 {
		goto b2
	}
	f7 = base.B2i32(aM != 0)
	f8 = dm
	f9 = bF
	goto aL
b0:
	ag = aM
	ah = d
	Q = -2
	ai = f5
	aj = j
	ak = bF
	al = ay
	R = i
	am = az
	goto d
b1:
	ag = aM
	ah = d
	Q = -2
	ai = f6
	aj = j
	ak = bF
	al = ay
	R = i
	am = az
	goto d
b2:
	ag = aM
	ah = d
	Q = -2
	ai = dm
	aj = j
	ak = bF
	al = ay
	R = i
	am = az
	goto d
aN:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	gb = base.B2i32(j != aN)
	if j != aN {
		bJ = bG
		ds = d
		bK = aN
		aA = gb
		bL = ct
		bM = bH
		bN = bI
		goto n
	}
	i4 = base.B2i32(bG == 0)
	if bG == 0 {
		bJ = i4
		ds = d
		bK = aN
		aA = gb
		bL = ct
		bM = bH
		bN = bI
		goto n
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	dn = i6
	do = d
	gk = aN
	dp = aN
	cu = i5
	dq = bH
	dr = bI
	goto aR
aP:
	i8 = base.B2i32(d == -1)
	if d == -1 {
		goto b3
	}
	gh = d
b4:
	gi = gh
	gj = i8
	goto aQ
b3:
	gh = F
	goto b4
aS:
	gl = -1
	gm = int32(int64(gl<<(uint(cu)%32)) ^ int64(gl))
	gn = int32(uint32(aJ) >> 11)
	F = gm & (gn + F*5 + 1)
	cm = dn
	d = do
	fX = H
	fY = gm
	j = dp
	af = cu
	aJ = gn
	fZ = dq
	G = dr
	goto aB
aT:
	gp = base.B2i32(aA == 0)
	if aA == 0 {
		dt = bJ
		du = gp
		dv = bK
		dw = aA
		dx = bL
		dy = bM
		dz = bN
		goto o
	}
	ag = bJ
	ah = gp
	Q = -2
	ai = bK
	aj = aA
	ak = bL
	al = bM
	R = i
	am = bN
	goto d
aU:
	gq = i
	goto aV
aW:
	cv = Q + 2
	switch cv {
	case 0:
		cO = cv
		cP = ag
		cQ = ah
		cR = Q
		K = ai
		cS = o
		T = aj
		U = ak
		aq = aJ
		V = al
		W = D
		i = R
		X = E
		Y = am
		goto l
	case 1:
	default:
		dB = cv
		dC = ag
		dD = ah
		dE = Q
		dF = ai
		dG = aj
		dH = ak
		dI = aJ
		dJ = al
		dK = D
		dL = R
		dM = E
		dN = am
		goto p
	}
	gr = cv
	goto aX
aY:
	gs = gr
	goto aZ
a0:
	gt = c + 16
	cw = *(*int32)(unsafe.Add(a, uint32(gt)))
	aO = cw + 1
	*(*int32)(unsafe.Add(a, uint32(gt))) = aO
	dA = *(*int32)(unsafe.Add(a, uint32(c+20)))
	gu = dA + cw<<3
	*(*int32)(unsafe.Add(a, uint32(gu))) = B
	*(*int32)(unsafe.Add(a, uint32(gu+4))) = S
	bO = 0
	if k == -1 {
		aP = c
		aQ = k
		aE = bO
		aR = aO
		aS = cw
		aT = s
		aU = dA
		aV = t
		aW = u
		aX = v
		aY = w
		aZ = x
		a0 = y
		a1 = z
		a2 = A
		goto e
	}
	gv = 2
	an = cw + gv
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ao = int32(int64(dA) + int64(int32(8)<<(uint(jf)%32)))
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(c+gv))))
	switch jg {
	case 0:
		goto b5
	case 1:
		goto b6
	case 2:
		goto b7
	default:
	}
	gz = ao + k<<2
	*(*int32)(unsafe.Add(a, uint32(gz))) = an
	aP = gz
	aQ = k
	aE = bO
	aR = aO
	aS = an
	aT = s
	aU = ao
	aV = t
	aW = u
	aX = v
	aY = w
	aZ = x
	a0 = y
	a1 = z
	a2 = A
	goto e
b7:
	gy = ao + k<<2
	*(*int32)(unsafe.Add(a, uint32(gy))) = an
	aP = gy
	aQ = k
	aE = bO
	aR = aO
	aS = an
	aT = s
	aU = ao
	aV = t
	aW = u
	aX = v
	aY = w
	aZ = x
	a0 = y
	a1 = z
	a2 = A
	goto e
b6:
	gx = ao + k<<1
	*(*uint16)(unsafe.Add(a, uint32(gx))) = uint16(an)
	aP = gx
	aQ = k
	aE = bO
	aR = aO
	aS = an
	aT = s
	aU = ao
	aV = t
	aW = u
	aX = v
	aY = w
	aZ = x
	a0 = y
	a1 = z
	a2 = A
	goto e
b5:
	gw = k + ao
	*(*uint8)(unsafe.Add(a, uint32(gw))) = uint8(an)
	aP = gw
	aQ = k
	aE = bO
	aR = aO
	aS = an
	aT = s
	aU = ao
	aV = t
	aW = u
	aX = v
	aY = w
	aZ = x
	a0 = y
	a1 = z
	a2 = A
	goto e
a1:
	gA = dC
	goto a2
a3:
	m.G0 = h + 32
	m.StepsLeft = b
	return aE
a5:
	jk = *(*int32)(unsafe.Add(a, _consts[46]))
	dO = jk
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn4979(m, dO, 25252279, 0)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		a3 = dO
		a4 = gC
		a5 = gD
		a6 = gE
		a7 = gF
		a8 = gG
		a9 = gH
		ba = gI
		bb = gJ
		bc = l
		bd = gK
		be = n
		bf = gL
		bg = B
		bh = I
		bi = gM
		bj = gN
		bk = gO
		bl = gP
		bm = 5
		goto b
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, fp, fq, fr, fs, ft, y, fu, fv, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, s, c, d, cG, cH, bS, aM, aN, X, cI, J, fF, fG, fH int32
	var fI, fJ, fK, fL, e, fM, fN, cJ, fO, S, aO, ao, fP, fQ, cK, cL int32
	var bT, aP, fR, cM, bU, fS, cN, fT, fU, aQ, fV, cO, cP, fW, fX, aR int32
	var ap, fY, cQ, cR, aS, aq, aT, aU, fZ, cS, f0, f1, cT, f2, cU, aV int32
	var f3, cV, cW, f4, f5, bV, f6, cX, cY, cZ, c0, f7, f8, c1, c2, bW int32
	var ar, G, aW, f9, ga, as, gb, at, gc, gd, ge, bX, gf, Y, aX, gg int32
	var c3, c4, c5, c6, gh, aY, u, au, gi, c7, gj, gk, c8, av, aZ, gl int32
	var gm, gn, bY, gp, c9, bZ, b0, gq, a0, gr, a1, da, db, dc, gs, dd int32
	var gt, de, b1, gu, a2, f, aw, z, w, H, gv, gw, df, gx, dg, dh int32
	var a3, a4, gy, di, gz, gA, gB, dj, gC, gD, dk, ax, b2, gE, dl, dm int32
	var ay, a5, gF, dn, gG, gH, gI, do, az, gJ, dp, dq, a6, Z, aa, gK int32
	var dr, a7, gL, b3, gM, gN, gO, gP, gQ, ab, gR, gS, gT, gU, gV, gW int32
	var b4, a8, a9, ba, ds, dt, gX, gY, gZ, g0, g1, g2, g3, b5, g4, g5 int32
	var b6, du, g6, g7, g8, bb, bc, b7, g9, dv, dw, ha, hb, L, hc, hd int32
	var dx, bd, be, b8, he, dy, dz, dA, hf, dB, dC, dD, dE, hg, dF, hh int32
	var hi, dG, dH, dI, dJ, hj, hk, hl, hm, hn, ho, ac, hp, hq, hr, dK int32
	var hs, v, ht, dL, b9, hu, hv, hw, ad, hx, hy, dM, dN, aA, bf, hz int32
	var dO, hA, hB, hC, dP, bg, hD, dQ, hE, hF, hG, hH, hI, dR, hJ, hK int32
	var N, bh, hL, hM, hN, hO, hP, hQ, hR, aB, hS, ca, hT, hU, dS, dT int32
	var dU, cb, hV, dV, hW, hX, hY, dW, hZ, h0, h1, h2, h3, h4, h5, bi int32
	var h6, h7, h8, h9, ia, ib, dX, ic, id, ie, ig, ih, ii, dY, ij, cc int32
	var ik, dZ, il, d0, d1, d2, d3, d4, im, in, d5, T, d6, bj, d7, O int32
	var bk, d8, ae, io, ip, cd, bl, U, iq, d9, ea, bm, bn, ir, eb, is int32
	var it, iu, ec, bo, iv, ed, ee, iw, ix, ce, iy, ef, cf, eg, iz, cg int32
	var ch, iA, eh, bp, ci, iB, ei, iC, cj, bq, br, aC, iD, ej, ek, bs int32
	var bt, iE, el, iF, iG, iH, em, bu, iI, en, eo, iJ, iK, ck, iL, ep int32
	var cl, eq, iM, er, cm, es, et, cn, bv, bw, iN, co, iO, iP, iQ, iR int32
	var iS, af, iT, iU, iV, iW, iX, iY, cp, bx, by, bz, eu, ev, iZ, i0 int32
	var i1, i2, i3, i4, i5, cq, i6, i7, cr, ew, i8, i9, ja, bA, bB, cs int32
	var jb, ex, ey, jc, jd, P, je, jf, ez, bC, bD, ct, jg, eA, eB, eC int32
	var jh, eD, eE, eF, eG, ji, eH, jj, jk, eI, eJ, eK, eL, jl, jm, jn int32
	var jo, jp, jq, ag, jr, js, jt, eM, ju, t, jv, aD, cu, cv, eN, bE int32
	var eO, jw, cw, eP, eQ, jx, eR, eS, aE, eT, jy, jz, eU, bF, bG, aF int32
	var jA, eV, cx, cy, jB, eW, eX, bH, Q, V, ah, ai, aj, ak, jC, eY int32
	var jD, jE, jF, eZ, bI, jG, e0, e1, jH, jI, cz, al, jJ, W, e2, cA int32
	var e3, aG, am, aH, aI, jK, e4, bJ, an, jL, e5, jM, e6, jN, bK, aJ int32
	var jO, jP, jQ, cB, jR, cC, bL, jS, jT, jU, e7, K, g, x, A, B int32
	var C, D, E, jV, bM, jW, jX, e8, e9, aK, bN, jY, fa, jZ, j0, j1 int32
	var fb, bO, j2, fc, j3, j4, j5, j6, j7, fd, j8, j9, R, bP, ka, kb int32
	var kc, kd, ke, kf, kg, aL, kh, cD, ki, kj, fe, ff, fg, cE, kk, fh int32
	var kl, km, kn, fi, ko, kp, kq, kr, ks, kt, ku, bQ, kv, kw, kx, ky int32
	var kz, kA, fj, kB, kC, kD, kE, kF, kG, kH, fk, fl, fm, fn, kI, cF int32
	var kJ, kK, kL, kM, kN, fo, bR, kO, h, i, j, k, l, n, o, p int32
	var q, r, kP, kQ, kR, kS, kT, kU, F, kV, kW, kX int32
	_, _ = hY, kn
	I = 0
	fp = m.G1
	if fp == 2 {
		goto y
	}
	s = l0
	c = l1
	d = l2
	cG = I
	cH = I
	bS = I
	aM = I
	aN = I
	X = I
	cI = I
	J = I
z:
	fF = m.G1
	if fF == 2 {
		goto A
	}
	e = I
B:
	fM = m.G1
	if fM == 0 {
		goto C
	}
	S = cG
	aO = cH
	ao = cI
D:
	fP = m.G1
	if fP == 0 {
		goto E
	}
	bT = aO
	aP = bS
F:
	fR = m.G1
	if aP != 0 {
		goto G
	}
	cM = 1
H:
	bU = 0
	fS = m.G1
	if base.B2i32(fS == bU)|base.B2i32(e == bU) != 0 {
		goto I
	}
	cN = bU
J:
	if cN != 0 {
		goto K
	}
	aQ = bT
L:
	fV = m.G1
	if fV == 0 {
		goto M
	}
	aS = aQ
	aq = aP
	aT = aM
	aU = aN
N:
	fZ = m.G1
	if aq != 0 {
		goto O
	}
	cS = 1
P:
	if cS != 0 {
		goto Q
	}
	aV = aS
R:
	f3 = m.G1
	if f3 == 0 {
		goto S
	}
	cX = aV
	cY = aq
	cZ = aT
	c0 = aU
T:
	f7 = m.G1
	if f7 != 0 {
		goto U
	}
	f8 = *(*int32)(unsafe.Add(a, _consts[47]))
	c1 = f8
	c2 = 1
V:
	bW = cY
	ar = cZ
	G = c1
	aW = c2
l:
	f9 = m.G1
	if f9 == 0 {
		goto W
	}
	as = bW
X:
	gb = m.G1
	if gb == 0 {
		goto Y
	}
	at = aW
Z:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(e == 2) != 0 {
		goto aa
	}
	bX = S
ab:
	gf = m.G1
	if gf == 0 {
		K = s
		g = bX
		x = at
		A = as
		B = ar
		C = G
		D = X
		E = J
		goto b
	}
	Y = bX
	aX = at
ac:
	gg = m.G1
	if gg == 0 {
		goto ad
	}
	aY = as
	u = ar
	au = X
ae:
	gi = m.G1
	if gi == 0 {
		goto af
	}
	av = aX
	aZ = aY
ag:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(e == 3) != 0 {
		goto ah
	}
	bY = Y
ai:
	gp = m.G1
	if gp == 0 {
		K = s
		g = bY
		x = av
		A = aZ
		B = u
		C = G
		D = au
		E = J
		goto b
	}
	c9 = bY
	bZ = av
	b0 = aZ
aj:
	gq = m.G1
	if gq != 0 {
		goto ak
	}
	a0 = base.B2i32(u&4096 == 0)
al:
	gr = m.G1
	if gr == 0 {
		goto am
	}
	a2 = a0
	f = bZ
	aw = b0
	z = G
	w = au
	H = J
an:
	gv = m.G1
	if gv == 0 {
		goto ao
	}
	a3 = a2
	a4 = aw
ap:
	gy = m.G1
	if a4 != 0 {
		goto aq
	}
	di = 1
ar:
	if di != 0 {
		goto as
	}
	ax = a3
	b2 = u
at:
	gE = m.G1
	if gE == 0 {
		goto au
	}
	ay = a4
	a5 = b2
av:
	gF = m.G1
	if ay != 0 {
		goto aw
	}
	dn = 1
ax:
	if dn != 0 {
		goto ay
	}
	az = a5
az:
	gJ = m.G1
	if gJ == 0 {
		goto aA
	}
	dq = ax
aB:
	a6 = dq
	Z = ay
	aa = az
f:
	gK = m.G1
	if gK == 0 {
		goto aC
	}
	a7 = a6
aD:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(e == 6) != 0 {
		goto aE
	}
	v = s
aF:
	ht = m.G1
	if ht == 0 {
		goto aG
	}
	b9 = a7
aH:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(e == 7) != 0 {
		goto aI
	}
	ad = b9
aJ:
	hx = m.G1
	if hx == 0 {
		goto aK
	}
	aA = Z
	bf = aa
aL:
	hz = m.G1
	if aA != 0 {
		goto aM
	}
	dO = 1
aN:
	if dO != 0 {
		goto aO
	}
	bg = bf
aP:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(e == 9) != 0 {
		goto aQ
	}
aR:
	ih = m.G1
	if ih == 0 {
		goto aS
	}
	d1 = v
	d2 = ad
	d3 = aA
	d4 = bg
aT:
	im = m.G1
	if im == 0 {
		goto aU
	}
	T = d1
	d6 = d2
	bj = f
	d7 = d3
	O = d4
	bk = z
	d8 = w
	ae = H
aV:
	io = m.G1
	if io == 0 {
		goto aW
	}
	cd = d6
	bl = d7
	U = d8
aX:
	iq = m.G1
	if iq == 0 {
		goto aY
	}
	bm = cd
	bn = bl
aZ:
	ir = m.G1
	if bn != 0 {
		goto a0
	}
	eb = 1
a1:
	if eb != 0 {
		goto a2
	}
	bo = bm
a3:
	iv = m.G1
	if iv == 0 {
		goto a4
	}
	ef = bo
a5:
	cf = ef
	eg = bn
a6:
	iz = m.G1
	if iz == 0 {
		goto a7
	}
	bp = cf
	ci = eg
a8:
	iB = m.G1
	if iB == 0 {
		goto a9
	}
	cj = bp
	bq = bj
	br = ci
	aC = bk
ba:
	iD = m.G1
	if iD == 0 {
		goto bb
	}
	bs = cj
	bt = br
bc:
	iE = m.G1
	if bt != 0 {
		goto bd
	}
	el = 1
be:
	if el != 0 {
		goto bf
	}
	bu = bs
bg:
	iI = m.G1
	if iI == 0 {
		goto bh
	}
	ep = bu
bi:
	cl = ep
	eq = bt
bj:
	iM = m.G1
	if iM == 0 {
		goto bk
	}
	cn = cl
	bv = bq
	bw = eq
bl:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(e == 12) != 0 {
		goto bm
	}
	t = cn
bn:
	jv = m.G1
	if jv == 0 {
		goto bo
	}
	bH = T
	Q = bv
	V = bw
	ah = O
	ai = aC
	aj = U
	ak = ae
bp:
	jC = m.G1
	if V != 0 {
		goto bq
	}
	eY = 1
br:
	if eY != 0 {
		goto bs
	}
	bI = bH
bt:
	jG = m.G1
	if jG == 0 {
		goto bu
	}
	W = bI
	e2 = t
	cA = Q
	e3 = V
	aG = ah
	am = ai
	aH = aj
	aI = ak
bv:
	jK = m.G1
	if jK == 0 {
		goto bw
	}
	bJ = e2
	an = e3
bx:
	jL = m.G1
	if jL == 0 {
		goto by
	}
	bK = bJ
	aJ = cA
bz:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(e == 14) != 0 {
		goto bA
	}
	cB = bK
bB:
	jR = m.G1
	if jR == 0 {
		K = W
		g = cB
		x = aJ
		A = an
		B = aG
		C = am
		D = aH
		E = aI
		goto b
	}
	cC = cB
	bL = aJ
bC:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(e == 15) != 0 {
		goto bD
	}
	e7 = cC
bE:
	K = W
	g = e7
	x = bL
	A = an
	B = aG
	C = am
	D = aH
	E = aI
b:
	jV = m.G1
	if jV != 0 {
		goto bF
	}
	bM = base.B2i32(d == 0)
bG:
	jW = m.G1
	if jW == 0 {
		goto bH
	}
	aK = bM
	bN = d
bI:
	jY = m.G1
	if aK != 0 {
		goto bJ
	}
	fa = 1
bK:
	if fa != 0 {
		goto bL
	}
	bO = bN
bM:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(e == 17) != 0 {
		goto bN
	}
bO:
	kF = m.G1
	if kF == 0 {
		goto bP
	}
	fl = aK
bQ:
	fm = fl
	fn = bO
bR:
	kI = m.G1
	if kI != 0 {
		goto bS
	}
	cF = base.B2i32(g == 0)
bT:
	kJ = m.G1
	if kJ == 0 {
		goto bU
	}
bV:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(e == 18) != 0 {
		goto bW
	}
c:
	kN = m.G1
	if kN != 0 {
		goto bX
	}
	fo = g
bY:
	bR = fo
g:
	kO = m.G1
	if kO == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 44
	ft = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = *(*int32)(unsafe.Add(a, uint32(y)))
	fv = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fy = *(*int32)(unsafe.Add(a, uint32(y)+20))
	fz = *(*int32)(unsafe.Add(a, uint32(y)+24))
	fA = *(*int32)(unsafe.Add(a, uint32(y)+28))
	fB = *(*int32)(unsafe.Add(a, uint32(y)+32))
	fC = *(*int32)(unsafe.Add(a, uint32(y)+36))
	fD = *(*int32)(unsafe.Add(a, uint32(y)+40))
	fE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	s = fu
	c = fE
	d = fv
	cG = fw
	cH = fx
	bS = fy
	aM = fz
	aN = fA
	X = fB
	cI = fC
	J = fD
	goto z
a:
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = r
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + 4
	kU = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(F))) = h
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = ao
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = q
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX + 44
	m.StepsLeft = b
	return 0
A:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	e = fL
	goto B
C:
	fN = m.G0
	cJ = fN - 16
	m.G0 = cJ
	fO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	S = fO
	aO = base.B2i32(d == 0)
	ao = cJ
	goto D
E:
	if aO != 0 {
		cX = aO
		cY = bS
		cZ = aM
		c0 = aN
		goto T
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c)))
	cK = 127
	cL = int32(uint32(fQ)>>22) & cK
	bT = cL
	aP = base.B2i32(cL != cK)
	goto F
G:
	cM = fR
	goto H
I:
	cN = cM
	goto J
K:
	m.StepsLeft = b - 1
	fT = Fn4504(m, c)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		h = s
		i = d
		j = S
		k = bT
		l = aP
		n = aM
		o = aN
		p = X
		q = J
		r = 0
		goto a
	}
	aQ = fT
	goto L
M:
	cO = 0
	if aQ < cO {
		aR = cO
		goto m
	}
	cP = aQ & 16777215
	fW = *(*int32)(unsafe.Add(a, _consts[48]))
	if fW <= cP {
		aR = 0
		goto m
	}
	fX = *(*int32)(unsafe.Add(a, uint32(cP<<4)+uint32(_consts[49])))
	aR = fX
m:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	fY = base.B2i32(uint32(ap&532676608) < 12582912)
	if uint32(ap&532676608) < 12582912 {
		bW = fY
		ar = ap
		G = aR
		aW = 1
		goto l
	}
	cQ = 127
	cR = int32(uint32(ap)>>22) & cQ
	aS = cR
	aq = base.B2i32(cR != cQ)
	aT = ap
	aU = aR
	goto N
O:
	cS = fZ
	goto P
Q:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(e == 1) != 0 {
		goto b0
	}
	cU = aS
b1:
	aV = cU
	goto R
b0:
	m.StepsLeft = b - 1
	f1 = Fn4504(m, c)
	a = m.M
	b = m.StepsLeft
	cT = 1
	f2 = m.G1
	if f2 == cT {
		h = s
		i = d
		j = S
		k = aS
		l = aq
		n = aT
		o = aU
		p = X
		q = J
		r = cT
		goto a
	}
	cU = f1
	goto b1
S:
	cV = 0
	if aV < cV {
		bV = cV
		goto n
	}
	cW = aV & 16777215
	f4 = *(*int32)(unsafe.Add(a, _consts[48]))
	if f4 <= cW {
		bV = 0
		goto n
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(cW<<4)+uint32(_consts[49])))
	bV = f5
n:
	f6 = *(*int32)(unsafe.Add(a, uint32(bV+12)))
	bW = aq
	ar = aT
	G = aU
	aW = f6
	goto l
U:
	c1 = c0
	c2 = cX
	goto V
W:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	as = ga & 32
	goto X
Y:
	if as != 0 {
		Y = S
		aX = aW
		goto ac
	}
	at = c + 16
	goto Z
aa:
	m.StepsLeft = b - 1
	gd = Fn9412(m, s, at, S, G)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		h = s
		i = d
		j = S
		k = at
		l = as
		n = ar
		o = G
		p = X
		q = J
		r = 2
		goto a
	}
	bX = gd
	goto ab
ad:
	c3 = Y + aX + 16
	c4 = 24
	if uint32(c4) < uint32(c3) {
		goto b2
	}
	c5 = c4
b3:
	c6 = base.B2i32(uint32(c5) < 513)
	gh = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = base.B2i32(c6 == 0)
	u = gh
	au = c6
	goto ae
b2:
	c5 = c3
	goto b3
af:
	if aY != 0 {
		c9 = Y
		bZ = aX
		b0 = aY
		goto aj
	}
	c7 = c + 16
	gj = base.B2i32(u&8192 == 0)
	if u&8192 == 0 {
		goto b4
	}
	gk = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = gk
b5:
	av = c8
	aZ = gj
	goto ag
b4:
	c8 = c7
	goto b5
ah:
	m.StepsLeft = b - 1
	gm = Fn9412(m, s, av, Y, G)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		h = s
		i = d
		j = Y
		k = av
		l = aZ
		n = u
		o = G
		p = au
		q = J
		r = 3
		goto a
	}
	bY = gm
	goto ai
ak:
	a0 = c9
	goto al
am:
	if a0 != 0 {
		T = s
		d6 = a0
		bj = bZ
		d7 = b0
		O = u
		bk = G
		d8 = au
		ae = J
		goto aV
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	da = 16
	db = a1 + da
	dc = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	gs = *(*int32)(unsafe.Add(a, uint32(c+da)))
	dd = *(*int32)(unsafe.Add(a, uint32(a1)))
	if dd&8192 != 0 {
		goto b6
	}
	de = db
b7:
	b1 = gs - de
	gu = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a2 = base.B2i32(0 < b1)
	f = a1
	aw = dc
	z = b1
	w = dc - (b1 + gu)
	H = dd
	goto an
b6:
	gt = *(*int32)(unsafe.Add(a, uint32(db)))
	de = gt
	goto b7
ao:
	if a2 != 0 {
		a6 = a2
		Z = aw
		aa = u
		goto f
	}
	gw = base.B2i32(0 < w)
	if 0 < w {
		a6 = gw
		Z = aw
		aa = u
		goto f
	}
	df = *(*int32)(unsafe.Add(a, uint32(f+4)))
	gx = base.B2i32(df != s)
	if df != s {
		a6 = gx
		Z = aw
		aa = u
		goto f
	}
	dg = 127
	dh = int32(uint32(H)>>22) & dg
	a3 = dh
	a4 = base.B2i32(dh != dg)
	goto ap
aq:
	di = gy
	goto ar
as:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(e == 4) != 0 {
		goto b8
	}
	dj = a3
b9:
	gC = m.G1
	if gC != 0 {
		goto ca
	}
	gD = *(*int32)(unsafe.Add(a, uint32(c)))
	dk = gD
cb:
	ax = dj
	b2 = dk
	goto at
b8:
	m.StepsLeft = b - 1
	gA = Fn4504(m, f)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		h = s
		i = d
		j = a3
		k = f
		l = a4
		n = u
		o = z
		p = w
		q = H
		r = 4
		goto a
	}
	dj = gA
	goto b9
ca:
	dk = u
	goto cb
au:
	dl = 127
	dm = int32(uint32(b2)>>22) & dl
	ay = base.B2i32(dm != dl)
	a5 = dm
	goto av
aw:
	dn = gF
	goto ax
ay:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(e == 5) != 0 {
		goto cc
	}
	do = a5
cd:
	az = do
	goto az
cc:
	m.StepsLeft = b - 1
	gH = Fn4504(m, c)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		h = s
		i = d
		j = ax
		k = f
		l = ay
		n = a5
		o = z
		p = w
		q = H
		r = 5
		goto a
	}
	do = gH
	goto cd
aA:
	dp = base.B2i32(ax == az)
	if ax == az {
		d1 = s
		d2 = dp
		d3 = ay
		d4 = az
		goto aT
	}
	dq = dp
	goto aB
aC:
	dr = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = dr
	a7 = dr
	goto aD
aE:
	b3 = 0
	gM = m.G1
	if gM == 2 {
		goto ce
	}
	b4 = a7
	a8 = s
	a9 = 8197
	ba = 24
	ds = b3
	dt = b3
cf:
	gX = m.G1
	if gX == 2 {
		goto cg
	}
	b5 = b3
ch:
	g4 = m.G1
	if g4 == 0 {
		goto ci
	}
	bb = b4
	bc = ds
	b7 = dt
cj:
	g9 = m.G1
	dv = 0
	if base.B2i32(g9 == dv)|base.B2i32(b5 == dv) != 0 {
		goto ck
	}
	L = bb
cl:
	hc = m.G1
	hd = m.G1
	if hd != 0 {
		goto cm
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if L&3 != 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	if bd&31 != 26 {
		goto h
	}
	if bd&127002 == 53274 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bd & -131078
	dz = bd
	dA = dx
cn:
	hf = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	dB = dz
	dC = dA
	dD = base.B2i32(hf&64 == 0)
co:
	if dD != 0 {
		goto cp
	}
	dE = 1
cq:
	if dE != 0 {
		goto cr
	}
cs:
	hi = m.G1
	if hi == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hs = m.G1
	if hs == 1 {
		h = s
		i = d
		j = a7
		k = f
		l = Z
		n = aa
		o = z
		p = w
		q = H
		r = 6
		goto a
	}
	v = dK
	goto aF
ce:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 24
	gQ = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(ab)))
	gS = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	gV = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	gW = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	b4 = gR
	a8 = gW
	a9 = gS
	ba = gT
	ds = gU
	dt = gV
	goto cf
p:
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = dJ
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 4
	ho = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = dG
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = dH
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = dI
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = b7
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 24
	dK = 0
	goto o
cg:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	b5 = g3
	goto ch
ci:
	g5 = m.G0
	b6 = g5 - 16
	m.G0 = b6
	du = 12
	g6 = *(*int32)(unsafe.Add(a, uint32(b4+28)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6+du)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7+328)))
	bb = g8
	bc = b6
	b7 = b6 + du
	goto cj
ck:
	dw = 1
	m.StepsLeft = b - 1
	ha = Fn5539(m, bb, a8, a9, dw, ba, b7)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == dw {
		dG = bb
		dH = a9
		dI = ba
		dJ = 0
		goto p
	}
	L = ha
	goto cl
cm:
	dB = a9
	dC = ba
	dD = a8
	goto co
h:
	be = int32(uint32(dx-12) >> 2)
	b8 = 127
	he = base.B2i32(uint32(be) < uint32(b8))
	if uint32(be) < uint32(b8) {
		goto cu
	}
	dy = b8
cv:
	*(*int32)(unsafe.Add(a, uint32(L+8))) = dy<<19 | 1610612736
	dz = he
	dA = be
	goto cn
cu:
	dy = be
	goto cv
cp:
	dE = hc
	goto cq
cr:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(b5 == 1) != 0 {
		goto cw
	}
cx:
	goto cs
cw:
	m.StepsLeft = b - 1
	Fn5540(m, L)
	a = m.M
	b = m.StepsLeft
	dF = 1
	hh = m.G1
	if hh == dF {
		dG = L
		dH = dB
		dI = dC
		dJ = dF
		goto p
	}
	goto cx
ct:
	m.G0 = bc + 16
	dK = L
	goto o
aG:
	*(*int32)(unsafe.Add(a, uint32(v+20))) = 0
	dL = v + 12
	*(*int64)(unsafe.Add(a, uint32(dL))) = 0
	b9 = dL
	goto aH
aI:
	m.StepsLeft = b - 1
	hv = Fn9417(m, v, f)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		h = v
		i = d
		j = b9
		k = f
		l = Z
		n = aa
		o = z
		p = w
		q = H
		r = 7
		goto a
	}
	ad = hv
	goto aJ
aK:
	hy = *(*int32)(unsafe.Add(a, uint32(f)))
	dM = 127
	dN = int32(uint32(hy)>>22) & dM
	aA = base.B2i32(dN != dM)
	bf = dN
	goto aL
aM:
	dO = hz
	goto aN
aO:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(e == 8) != 0 {
		goto cy
	}
	dP = bf
cz:
	bg = dP
	goto aP
cy:
	m.StepsLeft = b - 1
	hB = Fn4504(m, f)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		h = v
		i = d
		j = ad
		k = f
		l = aA
		n = bf
		o = z
		p = w
		q = H
		r = 8
		goto a
	}
	dP = hB
	goto cz
aQ:
	dQ = 0
	hE = m.G1
	if hE == 2 {
		goto cA
	}
	N = ad
	bh = bg
cB:
	hL = m.G1
	if hL == 2 {
		goto cC
	}
	aB = dQ
cD:
	hS = m.G1
	if hS != 0 {
		goto cE
	}
	ca = base.B2i32(N == 0)
cF:
	hT = m.G1
	hU = m.G1
	if hU != 0 {
		goto cG
	}
	if ca != 0 {
		goto i
	}
	if N&3 != 0 {
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(N)))
	if dS&2048 != 0 {
		goto i
	}
	dT = base.B2i32(dS&16415 != 16389)
cH:
	if dT != 0 {
		goto cI
	}
	dU = 1
cJ:
	cb = 0
	hV = m.G1
	if base.B2i32(hV == cb)|base.B2i32(aB == cb) != 0 {
		goto cK
	}
	dV = cb
cL:
	if dV != 0 {
		goto cM
	}
cN:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(aB == 1) != 0 {
		goto cO
	}
cP:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(aB == 2) != 0 {
		goto cQ
	}
cR:
	h2 = m.G1
	if h2 == 0 {
		goto q
	}
i:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(aB == 3) != 0 {
		goto cS
	}
cT:
	h5 = m.G1
	if h5 == 0 {
		goto cU
	}
q:
	ig = m.G1
	if ig == 1 {
		h = v
		i = d
		j = ad
		k = f
		l = aA
		n = bg
		o = z
		p = w
		q = H
		r = 9
		goto a
	}
	goto aR
cA:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 8
	hI = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = *(*int32)(unsafe.Add(a, uint32(dR)))
	hK = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	N = hJ
	bh = hK
	goto cB
d:
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = bi
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 4
	ib = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = N
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = bh
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 8
	goto q
cC:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 4
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	aB = hR
	goto cD
cE:
	ca = dQ
	goto cF
cG:
	dT = ca
	goto cH
cI:
	dU = hT
	goto cJ
cK:
	dV = dU
	goto cL
cM:
	m.StepsLeft = b - 1
	Fn9456(m, N)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		bi = 0
		goto d
	}
	goto cN
cO:
	m.StepsLeft = b - 1
	hY = Fn4528(m, bh)
	a = m.M
	b = m.StepsLeft
	dW = 1
	hZ = m.G1
	if hZ == dW {
		bi = dW
		goto d
	}
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn4535(m, N, bh)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		bi = 2
		goto d
	}
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn5120(m, N)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		bi = 3
		goto d
	}
	goto cT
cU:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	ii = *(*int32)(unsafe.Add(a, uint32(f)))
	dY = v + 16
	ij = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = z + ij
	cc = v + 12
	ik = *(*int32)(unsafe.Add(a, uint32(cc)))
	dZ = ik - (z + w)
	*(*int32)(unsafe.Add(a, uint32(cc))) = dZ
	il = *(*int32)(unsafe.Add(a, uint32(v)))
	d0 = il&-3145729 | ii&3145728
	*(*int32)(unsafe.Add(a, uint32(v))) = d0
	K = v
	g = ad
	x = d0
	A = dZ
	B = cc
	C = z
	D = w
	E = H
	goto b
aU:
	in = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if in != 0 {
		bR = f
		goto g
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if d5&262144 != 0 {
		bR = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d5 | 262144
	bR = f
	goto g
aW:
	ip = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cd = 1
	bl = base.B2i32(uint32(O&532676608) < 12582912)
	U = ip
	goto aX
aY:
	if bl != 0 {
		cf = cd
		eg = bl
		goto a6
	}
	d9 = 127
	ea = int32(uint32(O)>>22) & d9
	bm = ea
	bn = base.B2i32(ea != d9)
	goto aZ
a0:
	eb = ir
	goto a1
a2:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(e == 10) != 0 {
		goto cV
	}
	ec = bm
cW:
	bo = ec
	goto a3
cV:
	m.StepsLeft = b - 1
	it = Fn4504(m, c)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		h = T
		i = d
		j = bm
		k = bj
		l = bn
		n = O
		o = bk
		p = U
		q = ae
		r = 10
		goto a
	}
	ec = it
	goto cW
a4:
	ed = 0
	if bo < ed {
		ce = ed
		goto r
	}
	ee = bo & 16777215
	iw = *(*int32)(unsafe.Add(a, _consts[48]))
	if iw <= ee {
		ce = 0
		goto r
	}
	ix = *(*int32)(unsafe.Add(a, uint32(ee<<4)+uint32(_consts[49])))
	ce = ix
r:
	iy = *(*int32)(unsafe.Add(a, uint32(ce+12)))
	ef = iy
	goto a5
a7:
	cg = cf + U + 16
	ch = 24
	iA = base.B2i32(uint32(ch) < uint32(cg))
	if uint32(ch) < uint32(cg) {
		goto cX
	}
	eh = ch
cY:
	bp = base.B2i32(base.B2i32(uint32(eh) < 513) == 0)
	ci = iA
	goto a8
cX:
	eh = cg
	goto cY
a9:
	if bp != 0 {
		W = T
		e2 = bp
		cA = bj
		e3 = ci
		aG = O
		am = bk
		aH = U
		aI = ae
		goto bv
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c)))
	iC = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cj = 1
	bq = iC
	br = base.B2i32(uint32(ei&532676608) < 12582912)
	aC = ei
	goto ba
bb:
	if br != 0 {
		cl = cj
		eq = br
		goto bj
	}
	ej = 127
	ek = int32(uint32(aC)>>22) & ej
	bs = ek
	bt = base.B2i32(ek != ej)
	goto bc
bd:
	el = iE
	goto be
bf:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(e == 11) != 0 {
		goto cZ
	}
	em = bs
c0:
	bu = em
	goto bg
cZ:
	m.StepsLeft = b - 1
	iG = Fn4504(m, c)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		h = T
		i = d
		j = bs
		k = bq
		l = bt
		n = O
		o = aC
		p = U
		q = ae
		r = 11
		goto a
	}
	em = iG
	goto c0
bh:
	en = 0
	if bu < en {
		ck = en
		goto s
	}
	eo = bu & 16777215
	iJ = *(*int32)(unsafe.Add(a, _consts[48]))
	if iJ <= eo {
		ck = 0
		goto s
	}
	iK = *(*int32)(unsafe.Add(a, uint32(eo<<4)+uint32(_consts[49])))
	ck = iK
s:
	iL = *(*int32)(unsafe.Add(a, uint32(ck+12)))
	ep = iL
	goto bi
bk:
	er = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = er
	cm = cl + bq + 16
	es = 24
	if uint32(es) < uint32(cm) {
		goto c1
	}
	et = es
c2:
	cn = cm
	bv = et
	bw = er
	goto bl
c1:
	et = cm
	goto c2
bm:
	co = 0
	iO = m.G1
	if iO == 2 {
		goto c3
	}
	cp = bw
	bx = T
	by = 5
	bz = bv
	eu = co
	ev = co
c4:
	iZ = m.G1
	if iZ == 2 {
		goto c5
	}
	cq = co
c6:
	i6 = m.G1
	if i6 == 0 {
		goto c7
	}
	bA = cp
	bB = eu
	cs = ev
c8:
	jb = m.G1
	ex = 0
	if base.B2i32(jb == ex)|base.B2i32(cq == ex) != 0 {
		goto c9
	}
	P = bA
da:
	je = m.G1
	jf = m.G1
	if jf != 0 {
		goto db
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if P&3 != 0 {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	if bC&31 != 26 {
		goto j
	}
	if bC&127002 == 53274 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bC & -131078
	eB = bC
	eC = ez
dc:
	jh = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	eD = eB
	eE = eC
	eF = base.B2i32(jh&64 == 0)
dd:
	if eF != 0 {
		goto de
	}
	eG = 1
df:
	if eG != 0 {
		goto dg
	}
dh:
	jk = m.G1
	if jk == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ju = m.G1
	if ju == 1 {
		h = T
		i = d
		j = cn
		k = bv
		l = bw
		n = O
		o = aC
		p = U
		q = ae
		r = 12
		goto a
	}
	t = eM
	goto bn
c3:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 24
	iS = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = *(*int32)(unsafe.Add(a, uint32(af)))
	iU = *(*int32)(unsafe.Add(a, uint32(af)+8))
	iV = *(*int32)(unsafe.Add(a, uint32(af)+12))
	iW = *(*int32)(unsafe.Add(a, uint32(af)+16))
	iX = *(*int32)(unsafe.Add(a, uint32(af)+20))
	iY = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cp = iT
	bx = iY
	by = iU
	bz = iV
	eu = iW
	ev = iX
	goto c4
u:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = eL
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = eI
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = eJ
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = eK
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = bB
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = cs
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 24
	eM = 0
	goto t
c5:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 4
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	cq = i5
	goto c6
c7:
	i7 = m.G0
	cr = i7 - 16
	m.G0 = cr
	ew = 12
	i8 = *(*int32)(unsafe.Add(a, uint32(cp+28)))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8+ew)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9+328)))
	bA = ja
	bB = cr
	cs = cr + ew
	goto c8
c9:
	ey = 1
	m.StepsLeft = b - 1
	jc = Fn5539(m, bA, bx, by, ey, bz, cs)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == ey {
		eI = bA
		eJ = by
		eK = bz
		eL = 0
		goto u
	}
	P = jc
	goto da
db:
	eD = by
	eE = bz
	eF = bx
	goto dd
j:
	bD = int32(uint32(ez-12) >> 2)
	ct = 127
	jg = base.B2i32(uint32(bD) < uint32(ct))
	if uint32(bD) < uint32(ct) {
		goto dj
	}
	eA = ct
dk:
	*(*int32)(unsafe.Add(a, uint32(P+8))) = eA<<19 | 1610612736
	eB = jg
	eC = bD
	goto dc
dj:
	eA = bD
	goto dk
de:
	eG = je
	goto df
dg:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(cq == 1) != 0 {
		goto dl
	}
dm:
	goto dh
dl:
	m.StepsLeft = b - 1
	Fn5540(m, P)
	a = m.M
	b = m.StepsLeft
	eH = 1
	jj = m.G1
	if jj == eH {
		eI = P
		eJ = eD
		eK = eE
		eL = eH
		goto u
	}
	goto dm
di:
	m.G0 = bB + 16
	eM = P
	goto t
bo:
	aD = t + 16
	cu = 0
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(cu)
	*(*int32)(unsafe.Add(a, uint32(t+12))) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(t)))
	if t == cu {
		bE = cv
		goto v
	}
	if t&3 != 0 {
		bE = cv
		goto v
	}
	eN = cv & -1073754113
	*(*int32)(unsafe.Add(a, uint32(t))) = eN
	bE = eN
v:
	eO = bE & 8192
	if eO != 0 {
		goto dn
	}
	cw = aD
do:
	eP = c + 16
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if eQ&8192 != 0 {
		goto dp
	}
	eR = eP
dq:
	eS = 12
	aE = *(*int32)(unsafe.Add(a, uint32(c+eS)))
	if aE != 0 {
		goto dr
	}
	eU = bE
	bF = eO
	bG = eQ
	aF = 0
ds:
	*(*int32)(unsafe.Add(a, uint32(t+eS))) = aF
	*(*int32)(unsafe.Add(a, uint32(t))) = eU&-3145729 | bG&3145728
	if bF != 0 {
		goto dt
	}
	eV = aD
du:
	cx = eV + aF
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(cy&532676608) <= 12582911 {
		goto dv
	}
	eW = 127
	eX = int32(uint32(cy)>>22) & eW
	bH = eX
	Q = cx
	V = base.B2i32(eX != eW)
	ah = bF
	ai = aF
	aj = bG
	ak = aE
	goto bp
dn:
	jw = *(*int32)(unsafe.Add(a, uint32(aD)))
	cw = jw
	goto do
dp:
	jx = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = jx
	goto dq
dr:
	if aE != 0 {
		goto dw
	}
dx:
	eT = *(*int32)(unsafe.Add(a, uint32(t)))
	jy = *(*int32)(unsafe.Add(a, uint32(c)))
	jz = *(*int32)(unsafe.Add(a, uint32(c+12)))
	eU = eT
	bF = eT & 8192
	bG = jy
	aF = jz
	goto ds
dw:
	base.MemoryCopy(m, cw, eR, aE)
	goto dx
dt:
	jA = *(*int32)(unsafe.Add(a, uint32(aD)))
	eV = jA
	goto du
dv:
	jB = 0
	*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(jB)
	K = cy
	g = t
	x = cx
	A = cw
	B = bF
	C = aF
	D = bG
	E = aE
	goto b
bq:
	eY = jC
	goto br
bs:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(e == 13) != 0 {
		goto dy
	}
	eZ = bH
dz:
	bI = eZ
	goto bt
dy:
	m.StepsLeft = b - 1
	jE = Fn4504(m, c)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		h = bH
		i = d
		j = t
		k = Q
		l = V
		n = ah
		o = ai
		p = aj
		q = ak
		r = 13
		goto a
	}
	eZ = jE
	goto dz
bu:
	e0 = 0
	if bI < e0 {
		cz = e0
		goto w
	}
	e1 = bI & 16777215
	jH = *(*int32)(unsafe.Add(a, _consts[48]))
	if jH <= e1 {
		cz = 0
		goto w
	}
	jI = *(*int32)(unsafe.Add(a, uint32(e1<<4)+uint32(_consts[49])))
	cz = jI
w:
	al = *(*int32)(unsafe.Add(a, uint32(cz+12)))
	jJ = 0
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(jJ)
	if al < 2 {
		K = al
		g = t
		x = Q
		A = V
		B = ah
		C = ai
		D = aj
		E = ak
		goto b
	}
	if al == 0 {
		K = al
		g = t
		x = Q
		A = V
		B = ah
		C = ai
		D = aj
		E = ak
		goto b
	}
	base.MemoryFill(m, Q, int32(0), al)
	K = al
	g = t
	x = Q
	A = V
	B = ah
	C = ai
	D = aj
	E = ak
	goto b
bw:
	e4 = *(*int32)(unsafe.Add(a, uint32(c)))
	bJ = e4
	an = base.B2i32(e4&256 == 0)
	goto bx
by:
	if an != 0 {
		cC = bJ
		bL = cA
		goto bC
	}
	e5 = c + 16
	if bJ&8192 != 0 {
		goto dA
	}
	e6 = e5
dB:
	jN = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bK = jN
	aJ = e6
	goto bz
dA:
	jM = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = jM
	goto dB
bA:
	m.StepsLeft = b - 1
	jP = Fn9412(m, W, aJ, bK, am)
	a = m.M
	b = m.StepsLeft
	jQ = m.G1
	if jQ == 1 {
		h = W
		i = d
		j = bK
		k = aJ
		l = an
		n = aG
		o = am
		p = aH
		q = aI
		r = 14
		goto a
	}
	cB = jP
	goto bB
bD:
	m.StepsLeft = b - 1
	jT = Fn9468(m, W, c, bL)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		h = W
		i = d
		j = cC
		k = bL
		l = an
		n = aG
		o = am
		p = aH
		q = aI
		r = 15
		goto a
	}
	e7 = jT
	goto bE
bF:
	bM = K
	goto bG
bH:
	if bM != 0 {
		fm = bM
		fn = d
		goto bR
	}
	jX = *(*int32)(unsafe.Add(a, uint32(c)))
	e8 = 127
	e9 = int32(uint32(jX)>>22) & e8
	aK = base.B2i32(e9 != e8)
	bN = e9
	goto bI
bJ:
	fa = jY
	goto bK
bL:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(e == 16) != 0 {
		goto dC
	}
	fb = bN
dD:
	bO = fb
	goto bM
dC:
	m.StepsLeft = b - 1
	j0 = Fn4504(m, c)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		h = aK
		i = bN
		j = g
		k = x
		l = A
		n = B
		o = C
		p = D
		q = E
		r = 16
		goto a
	}
	fb = j0
	goto dD
bN:
	fc = 0
	j3 = m.G1
	if j3 == 2 {
		goto dE
	}
	R = g
	bP = bO
dF:
	ka = m.G1
	if ka == 2 {
		goto dG
	}
	aL = fc
dH:
	kh = m.G1
	if kh != 0 {
		goto dI
	}
	cD = base.B2i32(R == 0)
dJ:
	ki = m.G1
	kj = m.G1
	if kj != 0 {
		goto dK
	}
	if cD != 0 {
		goto k
	}
	if R&3 != 0 {
		goto k
	}
	fe = *(*int32)(unsafe.Add(a, uint32(R)))
	if fe&2048 != 0 {
		goto k
	}
	ff = base.B2i32(fe&16415 != 16389)
dL:
	if ff != 0 {
		goto dM
	}
	fg = 1
dN:
	cE = 0
	kk = m.G1
	if base.B2i32(kk == cE)|base.B2i32(aL == cE) != 0 {
		goto dO
	}
	fh = cE
dP:
	if fh != 0 {
		goto dQ
	}
dR:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(aL == 1) != 0 {
		goto dS
	}
dT:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(aL == 2) != 0 {
		goto dU
	}
dV:
	kr = m.G1
	if kr == 0 {
		goto x
	}
k:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(aL == 3) != 0 {
		goto dW
	}
dX:
	ku = m.G1
	if ku == 0 {
		goto dY
	}
x:
	kE = m.G1
	if kE == 1 {
		h = aK
		i = bO
		j = g
		k = x
		l = A
		n = B
		o = C
		p = D
		q = E
		r = 17
		goto a
	}
	goto bO
dE:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 8
	j7 = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(j7)))
	j8 = *(*int32)(unsafe.Add(a, uint32(fd)))
	j9 = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	R = j8
	bP = j9
	goto dF
e:
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = bQ
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz + 4
	kA = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = R
	*(*int32)(unsafe.Add(a, uint32(fj)+4)) = bP
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 8
	goto x
dG:
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd - 4
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	aL = kg
	goto dH
dI:
	cD = fc
	goto dJ
dK:
	ff = cD
	goto dL
dM:
	fg = ki
	goto dN
dO:
	fh = fg
	goto dP
dQ:
	m.StepsLeft = b - 1
	Fn9456(m, R)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		bQ = 0
		goto e
	}
	goto dR
dS:
	m.StepsLeft = b - 1
	kn = Fn4528(m, bP)
	a = m.M
	b = m.StepsLeft
	fi = 1
	ko = m.G1
	if ko == fi {
		bQ = fi
		goto e
	}
	goto dT
dU:
	m.StepsLeft = b - 1
	Fn4535(m, R, bP)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		bQ = 2
		goto e
	}
	goto dV
dW:
	m.StepsLeft = b - 1
	Fn5120(m, R)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		bQ = 3
		goto e
	}
	goto dX
dY:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	kG = *(*int32)(unsafe.Add(a, uint32(g)))
	kH = *(*int32)(unsafe.Add(a, uint32(c)))
	fk = kG&-3145729 | kH&3145728
	*(*int32)(unsafe.Add(a, uint32(g))) = fk
	fl = fk
	goto bQ
bS:
	cF = fm
	goto bT
bU:
	if cF != 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if kK&8 != 0 {
		goto c
	}
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn10498(m, g)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		h = cF
		i = fn
		j = g
		k = x
		l = A
		n = B
		o = C
		p = D
		q = E
		r = 18
		goto a
	}
	goto c
bX:
	fo = x
	goto bY
bZ:
	m.G0 = ao + 16
	m.StepsLeft = b
	return bR
}
func Fn9570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, eS, eT, eU, eV, eW, g, eX, eY, eZ, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, e8, e9, fa, fb, fc, fd, am, f, e, j, aL, d, aM, cK int32
	var aN, aO, ac, W, aP, K, J, E, F, fe, ff, fg, fh, fi, fj, fk int32
	var k, fl, fm, an, cL, fn, cM, fo, fp, cN, fq, b, fr, ao, fs, ft int32
	var fu, fv, fw, ap, fx, fy, fz, fA, fB, G, cO, cP, bV, bW, fC, fD int32
	var fE, fF, fG, fH, fI, aQ, fJ, cQ, aR, aS, fK, cR, fL, cS, fM, fN int32
	var U, fO, aT, bX, aU, aV, fP, cT, cU, aW, aX, fQ, cV, fR, fS, cW int32
	var fT, cX, bY, fU, fV, cY, fW, cZ, c0, bZ, b0, fX, fY, fZ, f0, c1 int32
	var X, f1, c2, b1, b2, b3, b4, b5, f2, f3, f4, f5, f6, f7, aq, f8 int32
	var f9, ga, c3, gb, gc, b6, gd, c4, ge, c5, Y, H, ar, ad, h, gf int32
	var aY, aZ, gg, c6, c7, a0, a1, gh, c8, gi, gj, gk, c9, a2, gl, da int32
	var db, gm, gn, b7, dc, gp, dd, de, df, L, dg, a3, gq, dh, gr, b8 int32
	var di, gs, gt, gu, gv, gw, ae, Z, a4, gx, a5, a6, b9, a7, I, gy int32
	var dj, dk, a8, a9, gz, dl, gA, gB, gC, dm, ba, gD, dn, do, gE, gF int32
	var ca, gG, gH, dp, dq, aa, V, gI, bb, gJ, dr, cb, cc, ds, gK, cd int32
	var dt, gL, gM, ce, bc, du, cf, cg, bd, as, gN, be, at, gO, gP, gQ int32
	var gR, gS, bf, gT, gU, gV, gW, ab, dv, dw, bg, gX, gY, gZ, g0, g1 int32
	var g2, g3, bh, g4, g5, dx, g6, ch, O, dy, g7, dz, ci, bi, g8, cj int32
	var g9, dA, ha, hb, bj, hc, hd, dB, he, ck, hf, dC, dD, hg, hh, hi int32
	var cl, cm, cn, hj, hk, hl, hm, hn, ho, bk, hp, hq, hr, dE, hs, bl int32
	var ht, bm, hu, dF, dG, dH, hv, co, dI, dJ, hw, hx, dK, bn, dL, hy int32
	var dM, au, dN, bo, dO, dP, hz, dQ, hA, dR, hB, av, cp, aw, ax, ay int32
	var az, hC, dS, dT, bp, bq, hD, dU, hE, hF, hG, dV, br, hH, dW, dX int32
	var hI, hJ, cq, dY, hK, dZ, d0, d1, bs, hL, bt, bu, hM, hN, hO, cr int32
	var hP, cs, bv, ct, bw, bx, by, bz, bA, hQ, cu, hR, d2, d3, af, bB int32
	var l, ag, P, Q, R, S, T, hS, d4, cv, hT, d5, aA, aB, aC, hU int32
	var hV, d6, aD, aE, N, hW, d7, d8, hX, d9, ea, eb, bC, aF, bD, hY int32
	var ec, hZ, h0, h1, ed, ah, h2, ee, ef, h3, h4, cw, aG, h5, h6, h7 int32
	var cx, h8, bE, bF, cy, h9, eg, eh, bG, bH, ia, ei, ib, ic, id, ej int32
	var bI, ie, ek, el, em, ig, ih, cz, ii, ij, ik, en, bJ, bK, bL, il int32
	var im, in, cA, io, ip, cB, aH, cC, eo, iq, ep, ai, aI, aJ, aj, ir int32
	var bM, cD, bN, cE, eq, bO, bP, er, is, it, bQ, cF, es, et, aK, bR int32
	var ak, cG, cH, iu, iv, iw, eu, ev, bS, ew, ex, ix, iy, iz, ey, bT int32
	var iA, ez, eA, iB, iC, cI, al, iD, eB, bU, iE, iF, eC, eD, eE, eF int32
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, iG, iH, cJ, iI, iJ, iK, n int32
	var o, p, q, r, s, t, u, v, w, x, y, z, A, B, C, iL int32
	var iM, iN, iO, iP, iQ, i, iR, iS, iT int32
	var eP, eQ, eR int64
	D = 0
	eS = m.G1
	if eS == 2 {
		goto B
	}
	am = l0
	f = l1
	e = l2
	j = l3
	aL = l4
	d = l5
	aM = D
	cK = D
	aN = D
	aO = D
	ac = D
	W = D
	aP = D
	K = D
	J = D
	E = D
	F = D
C:
	fe = m.G1
	if fe == 2 {
		goto D
	}
	k = D
E:
	fl = m.G1
	fm = m.G1
	if fm != 0 {
		goto F
	}
	an = f | d
G:
	if an != 0 {
		goto H
	}
	cL = 1
I:
	if cL != 0 {
		goto J
	}
	b = am
K:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(k == 1) != 0 {
		goto L
	}
M:
	gc = m.G1
	if gc == 0 {
		goto N
	}
	Y = aM
	H = an
	ar = aN
	ad = aO
	h = aP
O:
	gf = m.G1
	if gf == 0 {
		goto P
	}
	aY = ar
	aZ = ac
Q:
	gg = m.G1
	if gg == 0 {
		goto R
	}
	a0 = Y
	a1 = aY
S:
	gh = m.G1
	if a1 != 0 {
		goto T
	}
	c8 = 1
U:
	if c8 != 0 {
		goto V
	}
	a2 = a0
W:
	gl = m.G1
	if gl == 0 {
		goto X
	}
	dd = a2
	de = a1
	df = aZ
Y:
	L = dd
	dg = de
	a3 = df
Z:
	gq = m.G1
	if gq == 0 {
		goto aa
	}
	a5 = L
	a6 = dg
	b9 = ad
	a7 = a3
	I = W
ab:
	gy = m.G1
	if gy == 0 {
		goto ac
	}
	a8 = a5
	a9 = b9
ad:
	gz = m.G1
	if a9 != 0 {
		goto ae
	}
	dl = 1
af:
	if dl != 0 {
		goto ag
	}
	ba = a8
ah:
	gD = m.G1
	if gD == 0 {
		goto ai
	}
	dp = ba
	dq = a9
aj:
	aa = dp
	V = dq
ak:
	gI = m.G1
	if gI != 0 {
		goto al
	}
	bb = aa & 8192
am:
	gJ = m.G1
	if gJ == 0 {
		goto an
	}
	cf = aa
	cg = bb
	bd = a7
	as = K
ao:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(k == 4) != 0 {
		goto ap
	}
	bl = V
aq:
	ht = m.G1
	if ht == 0 {
		goto ar
	}
	au = cf
	dN = cg
	bo = bl
	dO = bd
	dP = as
as:
	hz = m.G1
	if hz == 0 {
		goto at
	}
	av = dN
	cp = dO
	aw = dP
	ax = J
	ay = E
	az = F
au:
	hC = m.G1
	if hC == 0 {
		goto av
	}
	bp = au
	bq = cp
aw:
	hD = m.G1
	if bq != 0 {
		goto ax
	}
	dU = 1
ay:
	if dU != 0 {
		goto az
	}
	br = bp
aA:
	hH = m.G1
	if hH == 0 {
		goto aB
	}
	dZ = br
	d0 = bq
aC:
	d1 = dZ
	bs = d0
aD:
	hL = m.G1
	if hL == 0 {
		goto aE
	}
	bt = d1
	bu = bo
aF:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(k == 6) != 0 {
		goto aG
	}
	cr = bt
aH:
	hP = m.G1
	if hP == 0 {
		goto aI
	}
aJ:
	cs = cr
	bv = av
	ct = bu
	bw = bs
	bx = aw
	by = ax
	bz = ay
	bA = az
m:
	hQ = m.G1
	if hQ == 0 {
		goto aK
	}
	d2 = cs
	d3 = ct
aL:
	af = d2
	bB = bv
	l = d3
	ag = bw
	P = I
	Q = bx
	R = by
	S = bz
	T = bA
d:
	hS = m.G1
	if hS == 0 {
		goto aM
	}
	aA = af
	aB = H
	aC = bB
aN:
	hU = m.G1
	if hU == 0 {
		goto aO
	}
	aD = aB
	aE = aC
	N = ag
aP:
	hW = m.G1
	if hW == 0 {
		goto aQ
	}
	bC = aA
	aF = aD
	bD = aE
aR:
	hY = m.G1
	if bD != 0 {
		goto aS
	}
	ec = 1
aT:
	if ec != 0 {
		goto aU
	}
	ah = bC
aV:
	h2 = m.G1
	if h2 == 0 {
		goto aW
	}
	aG = bD
aX:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(k == 8) != 0 {
		goto aY
	}
	cx = aF
aZ:
	h8 = m.G1
	if h8 == 0 {
		cB = ah
		aH = cx
		cC = aG
		goto n
	}
	bE = ah
	bF = cx
	cy = aG
a0:
	h9 = m.G1
	if h9 == 0 {
		goto a1
	}
	bG = bF
	bH = cy
a2:
	ia = m.G1
	if bH != 0 {
		goto a3
	}
	ei = 1
a4:
	if ei != 0 {
		goto a5
	}
	bI = bG
a6:
	ie = m.G1
	if ie == 0 {
		goto a7
	}
	bJ = bE
	bK = bI
	bL = bH
a8:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(k == 10) != 0 {
		goto a9
	}
	cA = bK
ba:
	io = m.G1
	if io == 0 {
		goto bb
	}
bc:
	cB = bJ
	aH = cA
	cC = bL
n:
	if aH != 3145728 {
		goto bd
	}
	eo = 0
be:
	iq = m.G1
	if iq != 0 {
		goto bf
	}
	ep = eo
bg:
	ai = ep
	aI = aH
	aJ = cC
	aj = N
e:
	ir = m.G1
	if ir == 0 {
		goto bh
	}
	aK = f
	bR = e
	ak = d
	cG = aI
	cH = aj
bi:
	iu = m.G1
	iv = m.G1
	if iv != 0 {
		goto bj
	}
	if aK == 0 {
		goto bk
	}
	eu = 127
	ev = int32(uint32(bR)>>22) & eu
	bS = ev
	ew = base.B2i32(ev != eu)
bl:
	if ew != 0 {
		goto bm
	}
	ex = 1
bn:
	if ex != 0 {
		goto bo
	}
	bT = bS
bp:
	iA = m.G1
	if iA == 0 {
		goto bq
	}
	eB = bT
br:
	bU = eB
f:
	iE = m.G1
	if iE == 0 {
		goto bs
	}
	eC = aK
	eD = bU
	eE = ak
	eF = ai
	eG = cG
	eH = aJ
	eI = l
	eJ = cH
	eK = P
	eL = Q
	eM = R
	eN = S
	eO = T
bt:
	iG = m.G1
	if iG == 0 {
		goto bu
	}
	cJ = b
bv:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(k == 12) != 0 {
		goto bw
	}
bx:
	iK = m.G1
	if iK == 0 {
		goto by
	}
	m.StepsLeft = c
	return
B:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 68
	eW = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(g)))
	eY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	e4 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	e6 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	e8 = *(*int32)(unsafe.Add(a, uint32(g)+48))
	e9 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	fa = *(*int32)(unsafe.Add(a, uint32(g)+56))
	fb = *(*int32)(unsafe.Add(a, uint32(g)+60))
	fc = *(*int32)(unsafe.Add(a, uint32(g)+64))
	fd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	am = eX
	f = fd
	e = eY
	j = eZ
	aL = e0
	d = e1
	aM = e2
	cK = e4
	aN = e3
	aO = e5
	ac = e6
	W = e7
	aP = e8
	K = e9
	J = fa
	E = fb
	F = fc
	goto C
a:
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = C
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 4
	iQ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = B
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 68
	m.StepsLeft = c
	return
D:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	k = fk
	goto E
F:
	an = cK
	goto G
H:
	cL = fl
	goto I
J:
	fn = m.G1
	cM = 0
	if base.B2i32(fn == cM)|base.B2i32(k == cM) != 0 {
		goto bz
	}
	cN = am
bA:
	fq = m.G1
	if fq == 0 {
		goto bB
	}
	b = cN
	goto K
bz:
	m.StepsLeft = c - 1
	fo = Fn9568(m, am, e)
	a = m.M
	c = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		n = am
		o = f
		p = e
		q = d
		r = aM
		s = an
		t = aN
		u = aO
		v = ac
		w = W
		x = aP
		y = K
		z = J
		A = E
		B = F
		C = 0
		goto a
	}
	cN = fo
	goto bA
bB:
	m.StepsLeft = c
	return
L:
	ao = 0
	fs = m.G1
	if fs == 2 {
		goto bC
	}
	G = b
	cO = ao
	cP = ao
	bV = ao
	bW = ao
bD:
	fC = m.G1
	if fC == 2 {
		goto bE
	}
	aQ = ao
bF:
	fJ = m.G1
	if fJ == 0 {
		goto bG
	}
	aR = cO
	aS = cP
bH:
	fK = m.G1
	if aS != 0 {
		goto bI
	}
	cR = 1
bJ:
	if cR == 0 {
		X = aR
		goto b
	}
	fL = m.G1
	cS = 0
	if base.B2i32(fL == cS)|base.B2i32(aQ == cS) != 0 {
		goto bK
	}
bL:
	fN = m.G1
	if fN == 0 {
		goto bM
	}
	aT = aR
	bX = aS
	aU = bV
	aV = bW
bN:
	fP = m.G1
	if fP == 0 {
		goto bO
	}
	aW = aT
	aX = bX
bP:
	fQ = m.G1
	if aX != 0 {
		goto bQ
	}
	cV = 1
bR:
	if cV != 0 {
		goto bS
	}
	bY = aW
bT:
	fU = m.G1
	if fU == 0 {
		goto bU
	}
	cZ = bY
	c0 = aX
bV:
	bZ = cZ
	b0 = c0
bW:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(aQ == 2) != 0 {
		goto bX
	}
bY:
	fZ = m.G1
	if fZ == 0 {
		goto bZ
	}
	c1 = bZ
b0:
	X = c1
b:
	f1 = m.G1
	c2 = 3145728
	if base.B2i32(f1 == 0)&base.B2i32(X&c2 == c2) != 0 {
		goto b1
	}
o:
	c3 = 1
	gb = m.G1
	if gb == c3 {
		n = b
		o = f
		p = e
		q = d
		r = aM
		s = an
		t = aN
		u = aO
		v = ac
		w = W
		x = aP
		y = K
		z = J
		A = E
		B = F
		C = c3
		goto a
	}
	goto M
bC:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 20
	fw = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(ap)))
	fy = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	fB = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	G = fx
	cO = fB
	cP = fy
	bV = fz
	bW = fA
	goto bD
g:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = b5
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = G
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = b3
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = b4
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 20
	goto o
bE:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	aQ = fI
	goto bF
bG:
	cQ = *(*int32)(unsafe.Add(a, uint32(G)))
	aR = cQ
	aS = base.B2i32(cQ&1074288640 == 0)
	goto bH
bI:
	cR = fK
	goto bJ
bK:
	m.StepsLeft = c - 1
	Fn9418(m, G)
	a = m.M
	c = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		b1 = aR
		b2 = aS
		b3 = bV
		b4 = bW
		b5 = 0
		goto g
	}
	goto bL
bM:
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if U&8192 == 0 {
		X = U
		goto b
	}
	if G == 0 {
		X = U
		goto b
	}
	if G&3 != 0 {
		X = U
		goto b
	}
	if U&1073745920 == 0 {
		X = U
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(G+12)))
	aT = U
	bX = 1
	aU = fO
	aV = base.B2i32(uint32(U&532676608) < 12582912)
	goto bN
bO:
	if aV != 0 {
		bZ = aT
		b0 = bX
		goto bW
	}
	cT = 127
	cU = int32(uint32(aT)>>22) & cT
	aW = cU
	aX = base.B2i32(cU != cT)
	goto bP
bQ:
	cV = fQ
	goto bR
bS:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(aQ == 1) != 0 {
		goto b2
	}
	cX = aW
b3:
	bY = cX
	goto bT
b2:
	m.StepsLeft = c - 1
	fS = Fn4504(m, G)
	a = m.M
	c = m.StepsLeft
	cW = 1
	fT = m.G1
	if fT == cW {
		b1 = aW
		b2 = aX
		b3 = aU
		b4 = aV
		b5 = cW
		goto g
	}
	cX = fS
	goto b3
bU:
	m.StepsLeft = c - 1
	fV = Fn4511(m, bY)
	a = m.M
	c = m.StepsLeft
	cY = fV + 12
	fW = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = cY
	c0 = fW
	goto bV
bX:
	m.StepsLeft = c - 1
	Fn9402(m, G, aU, 0, b0)
	a = m.M
	c = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		b1 = bZ
		b2 = b0
		b3 = aU
		b4 = aV
		b5 = 2
		goto g
	}
	goto bY
bZ:
	f0 = *(*int32)(unsafe.Add(a, uint32(G)))
	c1 = f0
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(G))) = X & -3145729
	goto o
N:
	b6 = b + 16
	gd = *(*int32)(unsafe.Add(a, uint32(b+12)))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if c4&8192 != 0 {
		goto b4
	}
	c5 = b6
b5:
	Y = c4
	H = b6
	ar = base.B2i32(d <= e)
	ad = c5
	h = gd
	goto O
b4:
	ge = *(*int32)(unsafe.Add(a, uint32(b6)))
	c5 = ge
	goto b5
P:
	if ar != 0 {
		af = Y
		bB = ar
		l = ad
		ag = ac
		P = W
		Q = K
		R = J
		S = E
		T = F
		goto d
	}
	if e-d+2147483647 < h {
		eC = f
		eD = e
		eE = d
		eF = Y
		eG = H
		eH = ar
		eI = ad
		eJ = ac
		eK = W
		eL = K
		eM = J
		eN = E
		eO = F
		goto bt
	}
	aY = base.B2i32(uint32(Y&532676608) < 12582912)
	aZ = -17
	goto Q
R:
	if aY != 0 {
		L = Y
		dg = aY
		a3 = aZ
		goto Z
	}
	c6 = 127
	c7 = int32(uint32(Y)>>22) & c6
	a0 = c7
	a1 = base.B2i32(c7 != c6)
	goto S
T:
	c8 = gh
	goto U
V:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(k == 2) != 0 {
		goto b6
	}
	c9 = a0
b7:
	a2 = c9
	goto W
b6:
	m.StepsLeft = c - 1
	gj = Fn4504(m, b)
	a = m.M
	c = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		n = b
		o = f
		p = e
		q = d
		r = a0
		s = H
		t = a1
		u = ad
		v = aZ
		w = W
		x = h
		y = K
		z = J
		A = E
		B = F
		C = 2
		goto a
	}
	c9 = gj
	goto b7
X:
	da = 0
	if a2 < da {
		b7 = da
		goto p
	}
	db = a2 & 16777215
	gm = *(*int32)(unsafe.Add(a, _consts[48]))
	if gm <= db {
		b7 = 0
		goto p
	}
	gn = *(*int32)(unsafe.Add(a, uint32(db<<4)+uint32(_consts[49])))
	b7 = gn
p:
	dc = *(*int32)(unsafe.Add(a, uint32(b7+12)))
	gp = *(*int32)(unsafe.Add(a, uint32(b)))
	dd = gp
	de = dc
	df = -16 - dc
	goto Y
aa:
	if L&8192 == 0 {
		goto b8
	}
	if L&1073745920 != 0 {
		goto b9
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ae = L
	Z = gw
h:
	a4 = h + (d - e)
	gx = base.B2i32(a4 <= Z)
	if a4 <= Z {
		af = ae
		bB = gx
		l = ad
		ag = Z
		P = a4
		Q = K
		R = J
		S = E
		T = F
		goto d
	}
	a5 = ae
	a6 = base.B2i32(uint32(ae&532676608) < 12582912)
	b9 = 1
	a7 = Z
	I = a4
	goto ab
b8:
	if b == 0 {
		goto c
	}
	if b&3 != 0 {
		goto c
	}
	if L&31 != 26 {
		goto c
	}
	if L&118810 == 53274 {
		goto c
	}
	if L&131072 != 0 {
		goto ca
	}
	dh = 1610612736
cb:
	b8 = dh
cc:
	di = 66584576
	if b8&di != di {
		goto cd
	}
	gs = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(gs+16))))
	gu = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = gu
	Z = a3 + gt
	goto h
c:
	gr = *(*int32)(unsafe.Add(a, uint32(b+8)))
	b8 = gr
	goto cc
ca:
	dh = 1879048193
	goto cb
cd:
	ae = L
	Z = a3 + (int32(uint32(b8)>>17)&508 + 12)
	goto h
b9:
	gv = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ae = L
	Z = gv
	goto h
ac:
	if a6 != 0 {
		aa = a5
		V = b9
		goto ak
	}
	dj = 127
	dk = int32(uint32(a5)>>22) & dj
	a8 = dk
	a9 = base.B2i32(dk != dj)
	goto ad
ae:
	dl = gz
	goto af
ag:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(k == 3) != 0 {
		goto ce
	}
	dm = a8
cf:
	ba = dm
	goto ah
ce:
	m.StepsLeft = c - 1
	gB = Fn4504(m, b)
	a = m.M
	c = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		n = b
		o = f
		p = e
		q = d
		r = a8
		s = H
		t = a6
		u = a9
		v = a7
		w = I
		x = h
		y = K
		z = J
		A = E
		B = F
		C = 3
		goto a
	}
	dm = gB
	goto cf
ai:
	dn = 0
	if ba < dn {
		ca = dn
		goto q
	}
	do = ba & 16777215
	gE = *(*int32)(unsafe.Add(a, _consts[48]))
	if gE <= do {
		ca = 0
		goto q
	}
	gF = *(*int32)(unsafe.Add(a, uint32(do<<4)+uint32(_consts[49])))
	ca = gF
q:
	gG = *(*int32)(unsafe.Add(a, uint32(ca+12)))
	gH = *(*int32)(unsafe.Add(a, uint32(b)))
	dp = gH
	dq = gG
	goto aj
al:
	bb = a6
	goto am
an:
	if bb != 0 {
		au = aa
		dN = bb
		bo = V
		dO = a7
		dP = K
		goto as
	}
	dr = 0
	cb = b & 3
	cc = base.B2i32(b == dr) | base.B2i32(cb != dr)
	if cc != 0 {
		goto i
	}
	if aa&31 != 26 {
		goto i
	}
	if aa&118810 == 53274 {
		goto i
	}
	if aa&131072 != 0 {
		goto cg
	}
	ds = 1610612736
ch:
	cd = ds
ci:
	dt = 66584576
	if cd&dt != dt {
		goto cj
	}
	gL = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(gL+16))))
	ce = gM
ck:
	bc = V + I
	du = base.B2i32(bc <= ce-16)
	if bc <= ce-16 {
		cs = bc
		bv = du
		ct = V
		bw = cc
		bx = cb
		by = J
		bz = E
		bA = F
		goto m
	}
	cf = bc
	cg = du
	bd = cc
	as = cb
	goto ao
i:
	gK = *(*int32)(unsafe.Add(a, uint32(b+8)))
	cd = gK
	goto ci
cg:
	ds = 1879048193
	goto ch
cj:
	ce = int32(uint32(cd)>>17)&508 + 12
	goto ck
ap:
	be = 1
	at = 0
	gO = m.G1
	if gO == 2 {
		goto cl
	}
	ab = I
	dv = at
	dw = at
	bg = at
cm:
	gX = m.G1
	if gX == 2 {
		goto cn
	}
	bh = at
co:
	g4 = m.G1
	if g4 == 0 {
		goto cp
	}
	ch = dv
	O = dw
	dy = at
	eQ = 0
cq:
	g7 = m.G1
	if g7 == 0 {
		goto cr
	}
	cj = bg
cs:
	g9 = m.G1
	dA = 0
	if base.B2i32(g9 == dA)|base.B2i32(bh == dA) != 0 {
		goto ct
	}
cu:
	hb = m.G1
	if hb == 0 {
		goto cv
	}
	bj = cj
cw:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(bh == 1) != 0 {
		goto cx
	}
	ck = ab
cy:
	hf = m.G1
	if hf == 0 {
		goto cz
	}
	dC = ck
	dD = bj
cA:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(bh == 2) != 0 {
		goto cB
	}
cC:
	hi = m.G1
	if hi == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hs = m.G1
	if hs == 1 {
		n = b
		o = f
		p = e
		q = d
		r = cf
		s = H
		t = cg
		u = V
		v = bd
		w = I
		x = h
		y = as
		z = J
		A = E
		B = F
		C = 4
		goto a
	}
	bl = dE
	goto aq
cl:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 16
	gS = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = *(*int32)(unsafe.Add(a, uint32(bf)))
	gU = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ab = gT
	dv = gW
	dw = gU
	bg = gV
	goto cm
j:
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = cn
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 4
	ho = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = cl
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = ch
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 16
	dE = 0
	goto r
cn:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	bh = g3
	goto co
cp:
	g5 = m.G0
	dx = g5 - 32
	m.G0 = dx
	eP = base.I64_extend_i32_u(ab) * base.I64_extend_i32_u(be)
	g6 = *(*int32)(unsafe.Add(a, _consts[5]))
	ch = g6
	O = dx
	dy = base.I32_wrap_i64(int64(uint64(eP) >> 32))
	eQ = eP
	goto cq
cr:
	if dy != 0 {
		bi = bg
		goto s
	}
	eR = base.I64_extend_i32_u(be) * base.I64_extend_i32_u(V)
	if base.I32_wrap_i64(int64(uint64(eR)>>32)) != 0 {
		bi = bg
		goto s
	}
	dz = base.I32_wrap_i64(eQ)
	ci = dz + base.I32_wrap_i64(eR)
	if uint32(dz) <= uint32(ci) {
		bj = ci
		goto cw
	}
	bi = ci
s:
	m.StepsLeft = c - 1
	g8 = Fn5525(m)
	a = m.M
	c = m.StepsLeft
	if g8 != 0 {
		dC = ab
		dD = bi
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(O+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(O))) = be
	cj = bi
	goto cs
ct:
	m.StepsLeft = c - 1
	Fn5526(m, ch, 25280774, O)
	a = m.M
	c = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		cl = ab
		cm = cj
		cn = 0
		goto j
	}
	goto cu
cv:
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	m.StepsLeft = c - 1
	hd = Fn5715(m, bj)
	a = m.M
	c = m.StepsLeft
	dB = 1
	he = m.G1
	if he == dB {
		cl = ab
		cm = bj
		cn = dB
		goto j
	}
	ck = hd
	goto cy
cz:
	m.G0 = O + 32
	dE = ck
	goto r
cB:
	m.StepsLeft = c - 1
	Fn5527(m)
	a = m.M
	c = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		cl = dC
		cm = dD
		cn = 2
		goto j
	}
	goto cC
cD:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	if bm&8192 != 0 {
		goto cE
	}
	dF = H
cF:
	dG = b + 12
	if bd != 0 {
		goto k
	}
	if bm&31 != 26 {
		goto k
	}
	if bm&127002 == 53274 {
		goto k
	}
	if bm&131072 != 0 {
		goto cG
	}
	dH = 1610612736
cH:
	co = dH
cI:
	dI = *(*int32)(unsafe.Add(a, uint32(dG)))
	dJ = 66584576
	if co&dJ != dJ {
		goto cJ
	}
	hw = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	hx = int32(*(*uint16)(unsafe.Add(a, uint32(hw+16))))
	dK = hx
cK:
	bn = dK - 16
	if bn == 0 {
		goto t
	}
	if bn == 0 {
		goto t
	}
	base.MemoryCopy(m, bl, dF, bn)
t:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = dI
	dL = b + 16
	*(*int32)(unsafe.Add(a, uint32(dL))) = bl
	if b == 0 {
		goto u
	}
	if as != 0 {
		goto u
	}
	hy = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = hy&-405505 | 8192
u:
	dM = b + 20
	*(*int32)(unsafe.Add(a, uint32(dM))) = I
	cs = bn
	bv = dL
	ct = dM
	bw = dI
	bx = as
	by = dG
	bz = E
	bA = F
	goto m
cE:
	hu = *(*int32)(unsafe.Add(a, uint32(H)))
	dF = hu
	goto cF
k:
	hv = *(*int32)(unsafe.Add(a, uint32(b+8)))
	co = hv
	goto cI
cG:
	dH = 1879048193
	goto cH
cJ:
	dK = int32(uint32(co)>>17)&508 + 12
	goto cK
at:
	dQ = b + 20
	hA = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = b + 16
	hB = *(*int32)(unsafe.Add(a, uint32(dR)))
	av = dR
	cp = 1
	aw = dQ
	ax = hA
	ay = hB
	az = base.B2i32(uint32(au&532676608) < 12582912)
	goto au
av:
	if az != 0 {
		d1 = au
		bs = cp
		goto aD
	}
	dS = 127
	dT = int32(uint32(au)>>22) & dS
	bp = dT
	bq = base.B2i32(dT != dS)
	goto aw
ax:
	dU = hD
	goto ay
az:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(k == 5) != 0 {
		goto cL
	}
	dV = bp
cM:
	br = dV
	goto aA
cL:
	m.StepsLeft = c - 1
	hF = Fn4504(m, b)
	a = m.M
	c = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		n = b
		o = f
		p = e
		q = d
		r = bp
		s = H
		t = av
		u = bo
		v = bq
		w = I
		x = h
		y = aw
		z = ax
		A = ay
		B = az
		C = 5
		goto a
	}
	dV = hF
	goto cM
aB:
	dW = 0
	if br < dW {
		cq = dW
		goto v
	}
	dX = br & 16777215
	hI = *(*int32)(unsafe.Add(a, _consts[48]))
	if hI <= dX {
		cq = 0
		goto v
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(dX<<4)+uint32(_consts[49])))
	cq = hJ
v:
	dY = cq + 12
	hK = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = dY
	d0 = hK
	goto aC
aE:
	bt = bs + ax
	bu = bo + I
	goto aF
aG:
	m.StepsLeft = c - 1
	hN = Fn5735(m, ay, bu, bt)
	a = m.M
	c = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		n = b
		o = f
		p = e
		q = d
		r = bt
		s = H
		t = av
		u = bu
		v = bs
		w = I
		x = h
		y = aw
		z = ax
		A = ay
		B = az
		C = 6
		goto a
	}
	cr = hN
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(aw))) = I
	*(*int32)(unsafe.Add(a, uint32(av))) = cr
	goto aJ
aK:
	cu = *(*int32)(unsafe.Add(a, uint32(b)))
	if cu&8192 != 0 {
		hR = *(*int32)(unsafe.Add(a, uint32(H)))
		d2 = cu
		d3 = hR
		goto aL
	}
	af = cu
	bB = bv
	l = H
	ag = bw
	P = I
	Q = bx
	R = by
	S = bz
	T = bA
	goto d
aM:
	d4 = 0
	cv = 1048576
	hT = base.B2i32(af&3145728 != cv)
	if af&3145728 != cv {
		goto cN
	}
	d5 = cv
cO:
	aA = d5
	aB = hT
	aC = base.B2i32(d == d4)
	goto aN
cN:
	d5 = d4
	goto cO
aO:
	if aC != 0 {
		ai = aA
		aI = aB
		aJ = aC
		aj = ag
		goto e
	}
	if aB != 0 {
		ai = aA
		aI = aB
		aJ = aC
		aj = ag
		goto e
	}
	hV = *(*int32)(unsafe.Add(a, uint32(j+12)))
	d6 = *(*int32)(unsafe.Add(a, uint32(j)))
	aD = d6 & 3145728
	aE = base.B2i32(hV == d)
	N = d6
	goto aP
aQ:
	if aE != 0 {
		bE = aA
		bF = aD
		cy = aE
		goto a0
	}
	d7 = 1048576
	if aD == d7 {
		ai = d7
		aI = aD
		aJ = aE
		aj = N
		goto e
	}
	d8 = j + 16
	if N&8192 != 0 {
		goto cP
	}
	d9 = d8
cQ:
	ea = 127
	eb = int32(uint32(N)>>22) & ea
	bC = eb
	aF = d9 + aL
	bD = base.B2i32(eb != ea)
	goto aR
cP:
	hX = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = hX
	goto cQ
aS:
	ec = hY
	goto aT
aU:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(k == 7) != 0 {
		goto cR
	}
	ed = bC
cS:
	ah = ed
	goto aV
cR:
	m.StepsLeft = c - 1
	h0 = Fn4504(m, j)
	a = m.M
	c = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		n = b
		o = f
		p = e
		q = d
		r = bC
		s = aF
		t = bD
		u = l
		v = N
		w = P
		x = h
		y = Q
		z = R
		A = S
		B = T
		C = 7
		goto a
	}
	ed = h0
	goto cS
aW:
	ee = 0
	if ah < ee {
		cw = ee
		goto w
	}
	ef = ah & 16777215
	h3 = *(*int32)(unsafe.Add(a, _consts[48]))
	if h3 <= ef {
		cw = 0
		goto w
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(ef<<4)+uint32(_consts[49])))
	cw = h4
w:
	aG = cw
	goto aX
aY:
	m.StepsLeft = c - 1
	h6 = Fn9431(m, aF, d, aG)
	a = m.M
	c = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		n = b
		o = f
		p = e
		q = d
		r = ah
		s = aF
		t = aG
		u = l
		v = N
		w = P
		x = h
		y = Q
		z = R
		A = S
		B = T
		C = 8
		goto a
	}
	cx = h6
	goto aZ
a1:
	if bF != 0 {
		cB = bE
		aH = bF
		cC = cy
		goto n
	}
	eg = 127
	eh = int32(uint32(N)>>22) & eg
	bG = eh
	bH = base.B2i32(eh != eg)
	goto a2
a3:
	ei = ia
	goto a4
a5:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(k == 9) != 0 {
		goto cT
	}
	ej = bG
cU:
	bI = ej
	goto a6
cT:
	m.StepsLeft = c - 1
	ic = Fn4504(m, j)
	a = m.M
	c = m.StepsLeft
	id = m.G1
	if id == 1 {
		n = b
		o = f
		p = e
		q = d
		r = bE
		s = bG
		t = bH
		u = l
		v = N
		w = P
		x = h
		y = Q
		z = R
		A = S
		B = T
		C = 9
		goto a
	}
	ej = ic
	goto cU
a7:
	ek = j + 16
	el = 0
	if bI < el {
		cz = el
		goto x
	}
	em = bI & 16777215
	ig = *(*int32)(unsafe.Add(a, _consts[48]))
	if ig <= em {
		cz = 0
		goto x
	}
	ih = *(*int32)(unsafe.Add(a, uint32(em<<4)+uint32(_consts[49])))
	cz = ih
x:
	ii = *(*int32)(unsafe.Add(a, uint32(j+12)))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ij&32 != 0 {
		goto cV
	}
	en = ek
cW:
	bJ = en
	bK = cz
	bL = ii
	goto a8
cV:
	ik = *(*int32)(unsafe.Add(a, uint32(ek)))
	en = ik
	goto cW
a9:
	m.StepsLeft = c - 1
	im = Fn9431(m, bJ, bL, bK)
	a = m.M
	c = m.StepsLeft
	in = m.G1
	if in == 1 {
		n = b
		o = f
		p = e
		q = d
		r = bJ
		s = bK
		t = bL
		u = l
		v = N
		w = P
		x = h
		y = Q
		z = R
		A = S
		B = T
		C = 10
		goto a
	}
	cA = im
	goto ba
bb:
	ip = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cA | ip&-3145729
	goto bc
bd:
	eo = aH
	goto be
bf:
	ep = cB
	goto bg
bh:
	if e == d {
		bN = aI
		cE = aj
		goto y
	}
	bM = h - (f + e)
	if bM == 0 {
		bN = bM
		cE = aj
		goto y
	}
	cD = f + l
	base.MemoryCopy(m, cD+d, e+cD, bM)
	bN = bM
	cE = cD
y:
	if 0 <= e {
		bP = bN
		goto l
	}
	if f <= d {
		bP = bN
		goto l
	}
	eq = 0
	bO = eq - e
	if bO == eq {
		bP = bO
		goto l
	}
	base.MemoryFill(m, l+h, int32(0), bO)
	bP = bO
l:
	if d <= 0 {
		cF = bP
		goto z
	}
	er = j + 16
	is = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if is&32 != 0 {
		goto cX
	}
	bQ = er
cY:
	if d == 0 {
		cF = bQ
		goto z
	}
	base.MemoryCopy(m, f+l, aL+bQ, d)
	cF = bQ
z:
	es = h + (d - e)
	*(*int32)(unsafe.Add(a, uint32(b+12))) = es
	et = *(*int32)(unsafe.Add(a, uint32(b)))
	aK = base.B2i32(12582911 < uint32(et&532676608))
	bR = et
	ak = es + l
	cG = cF
	cH = cE
	goto bi
cX:
	it = *(*int32)(unsafe.Add(a, uint32(er)))
	bQ = it
	goto cY
bj:
	bS = bR
	ew = aK
	goto bl
bk:
	iw = 0
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(iw)
	bU = bR
	goto f
bm:
	ex = iu
	goto bn
bo:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(k == 11) != 0 {
		goto cZ
	}
	ey = bS
c0:
	bT = ey
	goto bp
cZ:
	m.StepsLeft = c - 1
	iy = Fn4504(m, b)
	a = m.M
	c = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		n = b
		o = aK
		p = bS
		q = ak
		r = ai
		s = cG
		t = aJ
		u = l
		v = cH
		w = P
		x = h
		y = Q
		z = R
		A = S
		B = T
		C = 11
		goto a
	}
	ey = iy
	goto c0
bq:
	ez = 0
	if bT < ez {
		cI = ez
		goto A
	}
	eA = bT & 16777215
	iB = *(*int32)(unsafe.Add(a, _consts[48]))
	if iB <= eA {
		cI = 0
		goto A
	}
	iC = *(*int32)(unsafe.Add(a, uint32(eA<<4)+uint32(_consts[49])))
	cI = iC
A:
	al = *(*int32)(unsafe.Add(a, uint32(cI+12)))
	iD = 0
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(iD)
	if al < 2 {
		bU = al
		goto f
	}
	if al == 0 {
		bU = al
		goto f
	}
	base.MemoryFill(m, ak, int32(0), al)
	eB = al
	goto br
bs:
	iF = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai | iF&-3145729
	m.StepsLeft = c
	return
bu:
	iH = *(*int32)(unsafe.Add(a, _consts[5]))
	cJ = iH
	goto bv
bw:
	m.StepsLeft = c - 1
	Fn4979(m, cJ, 25252119, 0)
	a = m.M
	c = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		n = cJ
		o = eC
		p = eD
		q = eE
		r = eF
		s = eG
		t = eH
		u = eI
		v = eJ
		w = eK
		x = h
		y = eL
		z = eM
		A = eN
		B = eO
		C = 12
		goto a
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9787(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, fm, fn, fo, fp, fq, H, fr, fs, ft, fu, fv, fw, fx, fy, fz int32
	var f, aa, cJ, aW, bQ, Q, cK, R, cL, fA, fB, fC, fD, fE, fF, fG int32
	var e, fH, fI, cM, cN, aX, c, aY, fJ, fK, cO, aZ, a0, fL, fM, a1 int32
	var G, fN, cP, cQ, bR, a2, fO, cR, bS, fP, cS, fQ, fR, a3, fS, cT int32
	var cU, fT, fU, bT, fV, cV, aE, bU, fW, cW, fX, a4, fY, cX, cY, aF int32
	var fZ, f0, cZ, a5, a6, a7, f1, bV, f2, f3, f4, f5, f6, ar, f7, f8 int32
	var f9, ga, gb, gc, bW, a8, a9, ba, c0, c1, gd, ge, gf, gg, gh, gi int32
	var gj, bX, gk, gl, bY, c2, gm, gn, gp, bb, bc, bZ, gq, c3, c4, gr int32
	var gs, S, gt, gu, c5, bd, be, b0, gv, c6, c7, c8, gw, c9, da, db int32
	var dc, gx, dd, gy, gz, de, df, dg, dh, gA, gB, gC, gD, gE, gF, as int32
	var gG, gH, gI, di, dj, gJ, d, gK, at, dk, gL, dl, gM, dm, dn, gN int32
	var gO, do, gP, dp, dq, b1, gQ, dr, ds, ab, bf, T, bg, I, gR, gS int32
	var dt, du, bh, bi, gT, dv, gU, gV, gW, dw, bj, gX, dx, dy, gY, gZ int32
	var b2, U, g0, g1, dz, dA, dB, au, av, g2, g3, g4, g5, g6, g7, dC int32
	var g8, g9, b3, bk, ha, hb, hc, hd, he, hf, hg, b4, hh, dD, hi, hj int32
	var b5, hk, hl, dE, hm, dF, dG, hn, ho, hp, hq, hr, hs, dH, ht, hu int32
	var hv, hw, hx, hy, hz, ac, hA, b6, hB, dI, hC, bl, b7, ad, ae, hD int32
	var dJ, dK, bm, bn, hE, dL, hF, hG, hH, dM, bo, hI, dN, dO, hJ, hK int32
	var b8, dP, hL, dQ, dR, dS, aw, hM, hN, dT, hO, dU, B, b9, V, ca int32
	var cb, cc, cd, hP, hQ, hR, dV, hS, hT, bp, ax, ay, af, C, hU, hV int32
	var hW, r, hX, hY, hZ, h0, h1, h2, dW, h3, h4, ce, bq, h5, h6, h7 int32
	var h8, h9, ia, ib, cf, ic, dX, id, ie, cg, ig, ih, dY, ii, dZ, d0 int32
	var ij, ik, il, im, in, io, d1, ip, iq, ir, is, it, br, iu, iv, iw int32
	var ix, iy, ch, iz, iA, iB, D, d2, d3, iC, iD, iE, iF, iG, iH, iI int32
	var d4, iJ, d5, bs, ci, d6, iK, d7, d8, cj, bt, iL, d9, ck, iM, ea int32
	var iN, iO, cl, iP, iQ, iR, iS, eb, ec, az, cm, iT, ed, iU, cn, ee int32
	var iV, iW, iX, iY, iZ, i0, i1, i2, i3, co, i4, i5, i6, aG, i7, aH int32
	var i8, cp, i9, ef, ja, cq, jb, eg, jc, bu, cr, ag, ah, ai, jd, eh int32
	var ei, bv, bw, je, ej, jf, jg, jh, ek, bx, ji, el, em, jj, jk, cs int32
	var en, jl, eo, ep, eq, aA, jm, jn, er, jo, es, aj, et, eu, ev, ew int32
	var ex, by, jp, jq, jr, ey, ez, js, bz, aI, aJ, aK, aL, jt, eA, ju int32
	var jv, jw, eB, bA, jx, jy, jz, eC, W, s, v, w, x, y, z, jA int32
	var jB, eD, jC, ct, bB, jD, jE, jF, t, eE, eF, aM, aN, E, F, jG int32
	var ak, cu, jH, jI, bC, jJ, eG, jK, bD, bE, jL, eH, jM, jN, cv, jO int32
	var bF, aO, jP, eI, jQ, jR, jS, jT, bG, J, K, L, jU, jV, jW, A int32
	var jX, jY, jZ, j0, j1, j2, eJ, j3, j4, cw, bH, j5, j6, j7, j8, j9 int32
	var ka, kb, cx, kc, eK, kd, ke, cy, kf, kg, eL, kh, eM, eN, ki, kj int32
	var kk, kl, km, kn, eO, ko, kp, kq, kr, ks, kt, eP, ku, cz, cA, kv int32
	var kw, aB, g, aC, al, am, kx, eQ, eR, aD, bI, ky, kz, cB, aP, aQ int32
	var kA, eS, eT, bJ, bK, kB, eU, kC, kD, kE, eV, bL, kF, eW, eX, kG int32
	var kH, cC, eY, kI, eZ, e0, cD, bM, kJ, kK, e1, aR, aS, aT, kL, bN int32
	var kM, aU, aV, kN, e2, bO, cE, kO, e3, kP, kQ, e4, X, u, an, ao int32
	var Y, ap, aq, kR, kS, cF, e5, bP, cG, kT, Z, e6, e7, cH, N, e8 int32
	var e9, kU, fa, fb, fc, fd, kV, fe, ff, fg, fh, fi, fj, kW, kX, kY int32
	var kZ, k0, k1, k2, k3, cI, k4, k5, k6, k7, k8, k9, la, lb, fk, lc int32
	var ld, le, lf, lg, lh, li, fl, lj, lk, ll, lm, ln, lo, lp, h, i int32
	var j, k, l, n, o, p, q, lq, lr, ls, lt, lu, lv, O, lw, lx int32
	var ly int32
	_, _, _ = hl, ih, kg
	P = 0
	fm = m.G1
	if fm == 2 {
		goto A
	}
	f = l0
	aa = l1
	cJ = P
	aW = P
	bQ = P
	Q = P
	cK = P
	R = P
	cL = P
B:
	fA = m.G1
	if fA == 2 {
		goto C
	}
	e = P
D:
	fH = m.G1
	if fH == 0 {
		goto E
	}
	aX = cJ
	c = cK
	aY = cL
F:
	fJ = m.G1
	if fJ == 0 {
		goto G
	}
	aZ = aX
	a0 = bQ
H:
	fL = m.G1
	if fL == 0 {
		goto I
	}
	a1 = aW
	G = a0
J:
	fN = m.G1
	if fN == 0 {
		goto K
	}
	bR = aZ
	a2 = a1
L:
	fO = m.G1
	if a2 != 0 {
		goto M
	}
	cR = 1
N:
	bS = 0
	fP = m.G1
	if base.B2i32(fP == bS)|base.B2i32(e == bS) != 0 {
		goto O
	}
	cS = bS
P:
	if cS != 0 {
		goto Q
	}
	a3 = bR
R:
	fS = m.G1
	if fS == 0 {
		goto S
	}
	cV = a3
T:
	aE = cV
	bU = a2
U:
	fW = m.G1
	if fW == 0 {
		goto V
	}
	a4 = aa
W:
	fY = m.G1
	if fY == 0 {
		goto X
	}
	a5 = a4
	a6 = aE
	a7 = bU
Y:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(e == 1) != 0 {
		goto Z
	}
	d = a5
aa:
	gK = m.G1
	if gK == 0 {
		goto ab
	}
	ab = a6
	bf = a7
	T = G
	bg = Q
	I = R
ac:
	gR = m.G1
	if gR == 0 {
		goto ad
	}
	bh = bf
	bi = bg
ae:
	gT = m.G1
	if bh != 0 {
		goto af
	}
	dv = 1
ag:
	if dv != 0 {
		goto ah
	}
	bj = bi
ai:
	gX = m.G1
	if gX == 0 {
		goto aj
	}
	dA = bh
	dB = bj
ak:
	au = dA
	av = dB
g:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(e == 3) != 0 {
		goto al
	}
am:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(e == 4) != 0 {
		goto an
	}
	ac = T
ao:
	hA = m.G1
	if hA == 0 {
		goto ap
	}
	bl = f
	b7 = ab
	ad = au
	ae = av
aq:
	hD = m.G1
	if hD == 0 {
		goto ar
	}
	bm = bl
	bn = b7
as:
	hE = m.G1
	if bn != 0 {
		goto at
	}
	dL = 1
au:
	if dL != 0 {
		goto av
	}
	bo = bm
aw:
	hI = m.G1
	if hI == 0 {
		goto ax
	}
	dQ = bo
	dR = bn
ay:
	dS = dQ
	aw = dR
az:
	hM = m.G1
	if hM == 0 {
		goto aA
	}
	B = dS
	b9 = d
	V = aw
	ca = ad
	cb = ac
	cc = ae
	cd = I
k:
	hP = m.G1
	if hP == 0 {
		goto aB
	}
	bp = b9
	ax = ca
	ay = cb
	af = cc
	C = cd
aC:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(e == 6) != 0 {
		goto aD
	}
	r = bp
aE:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(e == 7) != 0 {
		goto aF
	}
aG:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(e == 8) != 0 {
		goto aH
	}
	aH = ax
aI:
	i8 = m.G1
	if i8 == 0 {
		goto aJ
	}
	bu = B
	cr = V
	ag = aH
	ah = ay
	ai = af
aK:
	jd = m.G1
	if jd == 0 {
		goto aL
	}
	bv = bu
	bw = cr
aM:
	je = m.G1
	if bw != 0 {
		goto aN
	}
	ej = 1
aO:
	if ej != 0 {
		goto aP
	}
	bx = bv
aQ:
	ji = m.G1
	if ji == 0 {
		goto aR
	}
	eo = bx
	ep = bw
aS:
	eq = eo
	aA = ep
aT:
	jm = m.G1
	if jm == 0 {
		goto aU
	}
	aj = eq
	et = r
	eu = aA
	ev = ag
	ew = ah
	ex = ai
	by = C
aV:
	jp = m.G1
	if jp == 0 {
		goto aW
	}
	bz = et
	aI = eu
	aJ = ev
	aK = ew
	aL = ex
aX:
	jt = m.G1
	if aJ != 0 {
		goto aY
	}
	eA = 1
aZ:
	if eA != 0 {
		goto a0
	}
	bA = bz
a1:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(e == 11) != 0 {
		goto a2
	}
	eC = bA
a3:
	W = aj
	s = eC
	v = aI
	w = aJ
	x = aK
	y = aL
	z = by
b:
	jA = m.G1
	if jA == 0 {
		goto a4
	}
	bB = W
a5:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(e == 12) != 0 {
		goto a6
	}
a7:
	jF = m.G1
	if jF == 0 {
		X = bB
		u = s
		an = v
		ao = w
		Y = x
		ap = y
		aq = z
		goto c
	}
	t = bB
	eE = s
	eF = v
	aM = w
	aN = x
	E = y
	F = z
a8:
	jG = m.G1
	if jG == 0 {
		goto a9
	}
	ak = eE
	cu = eF
ba:
	jH = m.G1
	if jH == 0 {
		goto bb
	}
	bD = ak
	bE = cu
bc:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(e == 13) != 0 {
		goto bd
	}
	cv = bD
be:
	jO = m.G1
	if jO == 0 {
		aB = t
		g = cv
		aC = bE
		al = aM
		am = aN
		goto d
	}
	bF = cv
	aO = bE
h:
	jP = m.G1
	if jP == 0 {
		goto bf
	}
	bG = bF
	J = aO
	K = aM
	L = aN
bg:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(e == 14) != 0 {
		goto bh
	}
	A = bG
bi:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(e == 15) != 0 {
		goto bj
	}
bk:
	ks = m.G1
	if ks == 0 {
		goto bl
	}
	cA = t
bm:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(e == 16) != 0 {
		goto bn
	}
bo:
	aB = cA
	g = A
	aC = J
	al = K
	am = L
d:
	kx = m.G1
	if kx == 0 {
		goto bp
	}
	aD = aB
	bI = aC
bq:
	ky = m.G1
	if ky == 0 {
		goto br
	}
	cB = bI
	aP = al
	aQ = am
bs:
	kA = m.G1
	if kA == 0 {
		goto bt
	}
	bJ = aD
	bK = cB
bu:
	kB = m.G1
	if bK != 0 {
		goto bv
	}
	eU = 1
bw:
	if eU != 0 {
		goto bx
	}
	bL = bJ
by:
	kF = m.G1
	if kF == 0 {
		goto bz
	}
	eZ = bL
	e0 = bK
bA:
	cD = eZ
	bM = e0
bB:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(e == 18) != 0 {
		goto bC
	}
bD:
	e1 = cD
	aR = bM
	aS = aP
	aT = aQ
bE:
	kL = m.G1
	if kL == 0 {
		goto bF
	}
	bO = e1
	cE = aR
bG:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(e == 19) != 0 {
		goto bH
	}
	e4 = g
bI:
	X = bO
	u = e4
	an = cE
	ao = aS
	Y = aT
	ap = E
	aq = F
c:
	kR = m.G1
	kS = m.G1
	if kS != 0 {
		goto bJ
	}
	cF = *(*int32)(unsafe.Add(a, uint32(u)))
	if cF&256 != 0 {
		cG = c
		goto l
	}
	e5 = 3145728
	bP = c & e5
	if bP == cF&e5 {
		cG = bP
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bP | cF&-3145985
	cG = bP
l:
	kT = *(*int32)(unsafe.Add(a, uint32(u)))
	Z = kT
	e6 = Y
	e7 = cG
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = Z | 536870912
	if Z != cH {
		goto bL
	}
	fa = Z
	fb = cH
	fc = e6
	fd = e7
bM:
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	fe = fa
	ff = fb
	fg = fc
	fh = fd
	fi = kV & 1
bN:
	if fi != 0 {
		goto bO
	}
	fj = 1
bP:
	if fj != 0 {
		goto bQ
	}
bR:
	lp = m.G1
	if lp == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 36
	fq = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(H)))
	fs = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(H)+16))
	fv = *(*int32)(unsafe.Add(a, uint32(H)+20))
	fw = *(*int32)(unsafe.Add(a, uint32(H)+24))
	fx = *(*int32)(unsafe.Add(a, uint32(H)+28))
	fy = *(*int32)(unsafe.Add(a, uint32(H)+32))
	fz = *(*int32)(unsafe.Add(a, uint32(H)+4))
	f = fr
	aa = fz
	cJ = fs
	aW = ft
	bQ = fu
	Q = fv
	cK = fw
	R = fx
	cL = fy
	goto B
a:
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = q
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 4
	lv = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(O))) = h
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = aY
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 36
	m.StepsLeft = b
	return 0
C:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	e = fG
	goto D
E:
	fI = m.G0
	cM = fI - 16
	m.G0 = cM
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	aX = base.B2i32(0 <= cN)
	c = cN
	aY = cM
	goto F
G:
	if aX != 0 {
		t = f
		eE = aa
		eF = aX
		aM = aW
		aN = bQ
		E = Q
		F = R
		goto a8
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	cO = 1
	aZ = cO
	a0 = base.B2i32(fK != cO)
	goto H
I:
	if a0 != 0 {
		aj = f
		et = aa
		eu = aZ
		ev = aW
		ew = a0
		ex = Q
		by = R
		goto aV
	}
	fM = *(*int32)(unsafe.Add(a, uint32(f+12)))
	a1 = base.B2i32(uint32(c&532676608) < 12582912)
	G = fM
	goto J
K:
	if a1 != 0 {
		aE = aZ
		bU = a1
		goto U
	}
	cP = 127
	cQ = int32(uint32(c)>>22) & cP
	bR = cQ
	a2 = base.B2i32(cQ != cP)
	goto L
M:
	cR = fO
	goto N
O:
	cS = cR
	goto P
Q:
	m.StepsLeft = b - 1
	fQ = Fn4504(m, f)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		h = f
		i = aa
		j = bR
		k = a2
		l = G
		n = Q
		o = c
		p = R
		q = 0
		goto a
	}
	a3 = fQ
	goto R
S:
	cT = 0
	if a3 < cT {
		bT = cT
		goto m
	}
	cU = a3 & 16777215
	fT = *(*int32)(unsafe.Add(a, _consts[48]))
	if fT <= cU {
		bT = 0
		goto m
	}
	fU = *(*int32)(unsafe.Add(a, uint32(cU<<4)+uint32(_consts[49])))
	bT = fU
m:
	fV = *(*int32)(unsafe.Add(a, uint32(bT+12)))
	cV = fV
	goto T
V:
	cW = 1
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(aa+cW))))
	a4 = base.B2i32(fX != cW)
	goto W
X:
	if a4 != 0 {
		B = f
		b9 = a4
		V = aE
		ca = bU
		cb = G
		cc = Q
		cd = R
		goto k
	}
	cX = aE + G + 20
	cY = 24
	if uint32(cY) < uint32(cX) {
		goto bT
	}
	aF = cY
bU:
	fZ = base.B2i32(base.B2i32(uint32(aF) < 513) == 0)
	if base.B2i32(uint32(aF) < 513) == 0 {
		B = f
		b9 = aF
		V = aE
		ca = fZ
		cb = G
		cc = Q
		cd = R
		goto k
	}
	f0 = *(*int32)(unsafe.Add(a, _consts[4]))
	cZ = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = cZ
	a5 = aF
	a6 = f0
	a7 = cZ
	goto Y
bT:
	aF = cX
	goto bU
Z:
	bV = 0
	f2 = m.G1
	if f2 == 2 {
		goto bV
	}
	bW = a7
	a8 = a6
	a9 = 5
	ba = a5
	c0 = bV
	c1 = bV
bW:
	gd = m.G1
	if gd == 2 {
		goto bX
	}
	bX = bV
bY:
	gk = m.G1
	if gk == 0 {
		goto bZ
	}
	bb = bW
	bc = c0
	bZ = c1
b0:
	gq = m.G1
	c3 = 0
	if base.B2i32(gq == c3)|base.B2i32(bX == c3) != 0 {
		goto b1
	}
	S = bb
b2:
	gt = m.G1
	gu = m.G1
	if gu != 0 {
		goto b3
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if S&3 != 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(S)))
	if bd&31 != 26 {
		goto i
	}
	if bd&127002 == 53274 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bd & -131078
	c7 = bd
	c8 = c5
b4:
	gw = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	c9 = c7
	da = c8
	db = base.B2i32(gw&64 == 0)
b5:
	if db != 0 {
		goto b6
	}
	dc = 1
b7:
	if dc != 0 {
		goto b8
	}
b9:
	gz = m.G1
	if gz == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dj = 1
	gJ = m.G1
	if gJ == dj {
		h = f
		i = a5
		j = a6
		k = a7
		l = G
		n = Q
		o = c
		p = R
		q = dj
		goto a
	}
	d = di
	goto aa
bV:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 24
	f6 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	f8 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	gb = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	gc = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bW = f7
	a8 = gc
	a9 = f8
	ba = f9
	c0 = ga
	c1 = gb
	goto bW
o:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = dh
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(as))) = de
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = dg
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = bZ
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 24
	di = 0
	goto n
bX:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	bX = gj
	goto bY
bZ:
	gl = m.G0
	bY = gl - 16
	m.G0 = bY
	c2 = 12
	gm = *(*int32)(unsafe.Add(a, uint32(bW+28)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm+c2)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn+328)))
	bb = gp
	bc = bY
	bZ = bY + c2
	goto b0
b1:
	c4 = 1
	m.StepsLeft = b - 1
	gr = Fn5539(m, bb, a8, a9, c4, ba, bZ)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == c4 {
		de = bb
		df = a9
		dg = ba
		dh = 0
		goto o
	}
	S = gr
	goto b2
b3:
	c9 = a9
	da = ba
	db = a8
	goto b5
i:
	be = int32(uint32(c5-12) >> 2)
	b0 = 127
	gv = base.B2i32(uint32(be) < uint32(b0))
	if uint32(be) < uint32(b0) {
		goto cb
	}
	c6 = b0
cc:
	*(*int32)(unsafe.Add(a, uint32(S+8))) = c6<<19 | 1610612736
	c7 = gv
	c8 = be
	goto b4
cb:
	c6 = be
	goto cc
b6:
	dc = gt
	goto b7
b8:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(bX == 1) != 0 {
		goto cd
	}
ce:
	goto b9
cd:
	m.StepsLeft = b - 1
	Fn5540(m, S)
	a = m.M
	b = m.StepsLeft
	dd = 1
	gy = m.G1
	if gy == dd {
		de = S
		df = c9
		dg = da
		dh = dd
		goto o
	}
	goto ce
ca:
	m.G0 = bc + 16
	di = S
	goto n
ab:
	at = d + 16
	dk = 0
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(dk)
	*(*int32)(unsafe.Add(a, uint32(d+12))) = dk
	gL = *(*int32)(unsafe.Add(a, uint32(d)))
	dl = gL & 8192
	if dl != 0 {
		goto cf
	}
	dm = at
cg:
	dn = f + 16
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if gN&32 != 0 {
		goto ch
	}
	do = dn
ci:
	if G != 0 {
		goto cj
	}
	dp = dl
ck:
	dq = 12
	b1 = *(*int32)(unsafe.Add(a, uint32(f+dq)))
	*(*int32)(unsafe.Add(a, uint32(d+dq))) = b1
	if dp != 0 {
		goto cl
	}
	dr = at
cm:
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = at
	bf = base.B2i32(12582911 < uint32(ds&532676608))
	T = dr + b1
	bg = ds
	I = b1
	goto ac
cf:
	gM = *(*int32)(unsafe.Add(a, uint32(at)))
	dm = gM
	goto cg
ch:
	gO = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = gO
	goto ci
cj:
	if G != 0 {
		goto cn
	}
co:
	gP = *(*int32)(unsafe.Add(a, uint32(d)))
	dp = gP & 8192
	goto ck
cn:
	base.MemoryCopy(m, dm, do, G)
	goto co
cl:
	gQ = *(*int32)(unsafe.Add(a, uint32(at)))
	dr = gQ
	goto cm
ad:
	if bf != 0 {
		dt = 127
		du = int32(uint32(bg)>>22) & dt
		bh = base.B2i32(du != dt)
		bi = du
		goto ae
	}
	gS = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(gS)
	au = bf
	av = bg
	goto g
af:
	dv = gT
	goto ag
ah:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(e == 2) != 0 {
		goto cp
	}
	dw = bi
cq:
	bj = dw
	goto ai
cp:
	m.StepsLeft = b - 1
	gV = Fn4504(m, f)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		h = f
		i = d
		j = ab
		k = bh
		l = T
		n = bi
		o = c
		p = I
		q = 2
		goto a
	}
	dw = gV
	goto cq
aj:
	dx = 0
	if bj < dx {
		b2 = dx
		goto p
	}
	dy = bj & 16777215
	gY = *(*int32)(unsafe.Add(a, _consts[48]))
	if gY <= dy {
		b2 = 0
		goto p
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(dy<<4)+uint32(_consts[49])))
	b2 = gZ
p:
	U = *(*int32)(unsafe.Add(a, uint32(b2+12)))
	g0 = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(g0)
	g1 = base.B2i32(U < 2)
	if U < 2 {
		au = g1
		av = U
		goto g
	}
	dz = base.B2i32(U == 0)
	if U == 0 {
		au = dz
		av = U
		goto g
	}
	base.MemoryFill(m, T, int32(0), U)
	dA = dz
	dB = U
	goto ak
al:
	g3 = m.G1
	if g3 == 2 {
		goto cr
	}
	b3 = d
	bk = f
cs:
	ha = m.G1
	if ha == 2 {
		goto ct
	}
	b4 = 0
cu:
	hh = m.G1
	dD = 0
	if base.B2i32(hh == dD)|base.B2i32(b4 == dD) != 0 {
		goto cv
	}
	b5 = bk
cw:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(b4 == 1) != 0 {
		goto cx
	}
q:
	hw = m.G1
	if hw == 1 {
		h = f
		i = d
		j = ab
		k = au
		l = T
		n = av
		o = c
		p = I
		q = 3
		goto a
	}
	goto am
cr:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 8
	g7 = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(g7)))
	g8 = *(*int32)(unsafe.Add(a, uint32(dC)))
	g9 = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	b3 = g8
	bk = g9
	goto cs
r:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = dG
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 4
	hs = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = b3
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = dF
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 8
	goto q
ct:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	b4 = hg
	goto cu
cv:
	m.StepsLeft = b - 1
	hi = Fn4504(m, bk)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		dF = bk
		dG = 0
		goto r
	}
	b5 = hi
	goto cw
cx:
	m.StepsLeft = b - 1
	hl = Fn4536(m, b3, b5)
	a = m.M
	b = m.StepsLeft
	dE = 1
	hm = m.G1
	if hm == dE {
		dF = b5
		dG = dE
		goto r
	}
	goto q
an:
	m.StepsLeft = b - 1
	hy = Fn9416(m, f)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		h = f
		i = d
		j = ab
		k = au
		l = T
		n = av
		o = c
		p = I
		q = 4
		goto a
	}
	ac = hy
	goto ao
ap:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b6&8192 != 0 {
		goto cy
	}
	dI = ab
cz:
	hC = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bl = b6
	b7 = 1
	ad = base.B2i32(uint32(b6&532676608) < 12582912)
	ae = dI + hC
	goto aq
cy:
	hB = *(*int32)(unsafe.Add(a, uint32(ab)))
	dI = hB
	goto cz
ar:
	if ad != 0 {
		dS = bl
		aw = b7
		goto az
	}
	dJ = 127
	dK = int32(uint32(bl)>>22) & dJ
	bm = dK
	bn = base.B2i32(dK != dJ)
	goto as
at:
	dL = hE
	goto au
av:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(e == 5) != 0 {
		goto cA
	}
	dM = bm
cB:
	bo = dM
	goto aw
cA:
	m.StepsLeft = b - 1
	hG = Fn4504(m, d)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		h = bm
		i = d
		j = bn
		k = ad
		l = ac
		n = ae
		o = c
		p = I
		q = 5
		goto a
	}
	dM = hG
	goto cB
ax:
	dN = 0
	if bo < dN {
		b8 = dN
		goto s
	}
	dO = bo & 16777215
	hJ = *(*int32)(unsafe.Add(a, _consts[48]))
	if hJ <= dO {
		b8 = 0
		goto s
	}
	hK = *(*int32)(unsafe.Add(a, uint32(dO<<4)+uint32(_consts[49])))
	b8 = hK
s:
	dP = b8 + 12
	hL = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = dP
	dR = hL
	goto ay
aA:
	*(*int32)(unsafe.Add(a, uint32(aw+ae))) = ac
	hN = base.B2i32(d == 0)
	if d == 0 {
		W = hN
		s = d
		v = aw
		w = ad
		x = ac
		y = ae
		z = I
		goto b
	}
	dT = d & 3
	if dT != 0 {
		W = dT
		s = d
		v = aw
		w = ad
		x = ac
		y = ae
		z = I
		goto b
	}
	hO = *(*int32)(unsafe.Add(a, uint32(d)))
	dU = hO | 65536
	*(*int32)(unsafe.Add(a, uint32(d))) = dU
	W = dU
	s = d
	v = aw
	w = ad
	x = ac
	y = ae
	z = I
	goto b
aB:
	hQ = *(*int32)(unsafe.Add(a, _consts[4]))
	hR = *(*int32)(unsafe.Add(a, uint32(B+16)))
	dV = B + 12
	hS = *(*int32)(unsafe.Add(a, uint32(dV)))
	hT = *(*int32)(unsafe.Add(a, _consts[47]))
	bp = hQ
	ax = hR
	ay = dV
	af = hS
	C = hT
	goto aC
aD:
	m.StepsLeft = b - 1
	hV = Fn9412(m, bp, ax, af, C)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		h = B
		i = bp
		j = V
		k = ax
		l = ay
		n = af
		o = c
		p = C
		q = 6
		goto a
	}
	r = hV
	goto aE
aF:
	hY = m.G1
	if hY == 2 {
		goto cC
	}
	ce = r
	bq = B
cD:
	h5 = m.G1
	if h5 == 2 {
		goto cE
	}
	cf = 0
cF:
	ic = m.G1
	dX = 0
	if base.B2i32(ic == dX)|base.B2i32(cf == dX) != 0 {
		goto cG
	}
	cg = bq
cH:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(cf == 1) != 0 {
		goto cI
	}
t:
	is = m.G1
	if is == 1 {
		h = B
		i = r
		j = V
		k = ax
		l = ay
		n = af
		o = c
		p = C
		q = 7
		goto a
	}
	goto aG
cC:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 8
	h2 = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(dW)))
	h4 = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	ce = h3
	bq = h4
	goto cD
u:
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = d0
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 4
	io = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = ce
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = dZ
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 8
	goto t
cE:
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 - 4
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	cf = ib
	goto cF
cG:
	m.StepsLeft = b - 1
	id = Fn4504(m, bq)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		dZ = bq
		d0 = 0
		goto u
	}
	cg = id
	goto cH
cI:
	m.StepsLeft = b - 1
	ih = Fn4536(m, ce, cg)
	a = m.M
	b = m.StepsLeft
	dY = 1
	ii = m.G1
	if ii == dY {
		dZ = cg
		d0 = dY
		goto u
	}
	goto t
aH:
	br = 0
	iu = m.G1
	if iu == 2 {
		goto cJ
	}
	D = r
	d2 = br
	d3 = br
cK:
	iC = m.G1
	if iC == 2 {
		goto cL
	}
	d4 = br
cM:
	iJ = m.G1
	if iJ == 0 {
		goto cN
	}
	bs = d2
	ci = d3
	d6 = br
cO:
	iK = m.G1
	if iK == 0 {
		goto cP
	}
	cj = bs
	bt = ci
cQ:
	iL = m.G1
	if bt != 0 {
		goto cR
	}
	d9 = 1
cS:
	ck = 0
	iM = m.G1
	if base.B2i32(iM == ck)|base.B2i32(d4 == ck) != 0 {
		goto cT
	}
	ea = ck
cU:
	if ea != 0 {
		goto cV
	}
	cl = cj
cW:
	iP = m.G1
	if iP == 0 {
		goto cX
	}
	eb = cl
	ec = bt
cY:
	az = eb
	cm = ec
cZ:
	iT = m.G1
	if iT == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i7 = m.G1
	if i7 == 1 {
		h = B
		i = r
		j = V
		k = ax
		l = ay
		n = af
		o = c
		p = C
		q = 8
		goto a
	}
	aH = aG
	goto aI
cJ:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 12
	iy = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(iy)))
	iz = *(*int32)(unsafe.Add(a, uint32(ch)))
	iA = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	D = iz
	d2 = iA
	d3 = iB
	goto cK
c1:
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = 0
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 4
	i3 = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(co))) = D
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = bt
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 12
	aG = 0
	goto e
cL:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 4
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	d4 = iI
	goto cM
cN:
	d5 = *(*int32)(unsafe.Add(a, uint32(D)))
	bs = d5
	ci = -17
	d6 = base.B2i32(uint32(d5&532676608) < 12582912)
	goto cO
cP:
	if d6 != 0 {
		az = bs
		cm = ci
		goto cZ
	}
	d7 = 127
	d8 = int32(uint32(bs)>>22) & d7
	cj = d8
	bt = base.B2i32(d8 != d7)
	goto cQ
cR:
	d9 = iL
	goto cS
cT:
	ea = d9
	goto cU
cV:
	m.StepsLeft = b - 1
	iN = Fn4504(m, D)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		goto c1
	}
	cl = iN
	goto cW
cX:
	m.StepsLeft = b - 1
	iQ = Fn4511(m, cl)
	a = m.M
	b = m.StepsLeft
	iR = *(*int32)(unsafe.Add(a, uint32(iQ+12)))
	iS = *(*int32)(unsafe.Add(a, uint32(D)))
	eb = iS
	ec = -16 - iR
	goto cY
c0:
	if az&8192 == 0 {
		goto c2
	}
	if az&1073745920 != 0 {
		goto c3
	}
	iX = *(*int32)(unsafe.Add(a, uint32(D+20)))
	aG = iX
	goto e
c2:
	if D == 0 {
		goto f
	}
	if D&3 != 0 {
		goto f
	}
	if az&31 != 26 {
		goto f
	}
	if az&118810 == 53274 {
		goto f
	}
	if az&131072 != 0 {
		goto c4
	}
	ed = 1610612736
c5:
	cn = ed
c6:
	ee = 66584576
	if cn&ee != ee {
		goto c7
	}
	m.StepsLeft = b - 1
	iV = Fn5537(m, D)
	a = m.M
	b = m.StepsLeft
	aG = iV + cm
	goto e
f:
	iU = *(*int32)(unsafe.Add(a, uint32(D+8)))
	cn = iU
	goto c6
c4:
	ed = 1879048193
	goto c5
c7:
	aG = cm + (int32(uint32(cn)>>17)&508 + 12)
	goto e
c3:
	iW = *(*int32)(unsafe.Add(a, uint32(D+12)))
	aG = iW
	goto e
aJ:
	cp = *(*int32)(unsafe.Add(a, uint32(ay)))
	i9 = base.B2i32(uint32(aH) < uint32(cp+V+4))
	if uint32(aH) < uint32(cp+V+4) {
		W = B
		s = r
		v = i9
		w = aH
		x = cp
		y = af
		z = C
		goto b
	}
	ef = r + 16
	ja = *(*int32)(unsafe.Add(a, uint32(B+20)))
	cq = *(*int32)(unsafe.Add(a, uint32(r)))
	if cq&8192 != 0 {
		goto c8
	}
	eg = ef
c9:
	jc = *(*int32)(unsafe.Add(a, uint32(r+12)))
	bu = cq
	cr = 1
	ag = base.B2i32(uint32(cq&532676608) < 12582912)
	ah = ja
	ai = eg + jc
	goto aK
c8:
	jb = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = jb
	goto c9
aL:
	if ag != 0 {
		eq = bu
		aA = cr
		goto aT
	}
	eh = 127
	ei = int32(uint32(bu)>>22) & eh
	bv = ei
	bw = base.B2i32(ei != eh)
	goto aM
aN:
	ej = je
	goto aO
aP:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(e == 9) != 0 {
		goto da
	}
	ek = bv
db:
	bx = ek
	goto aQ
da:
	m.StepsLeft = b - 1
	jg = Fn4504(m, r)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		h = bv
		i = r
		j = bw
		k = ag
		l = ah
		n = ai
		o = c
		p = C
		q = 9
		goto a
	}
	ek = jg
	goto db
aR:
	el = 0
	if bx < el {
		cs = el
		goto v
	}
	em = bx & 16777215
	jj = *(*int32)(unsafe.Add(a, _consts[48]))
	if jj <= em {
		cs = 0
		goto v
	}
	jk = *(*int32)(unsafe.Add(a, uint32(em<<4)+uint32(_consts[49])))
	cs = jk
v:
	en = cs + 12
	jl = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = en
	ep = jl
	goto aS
aU:
	*(*int32)(unsafe.Add(a, uint32(aA+ai))) = ah
	jn = base.B2i32(r == 0)
	if r == 0 {
		W = jn
		s = r
		v = aA
		w = ag
		x = ah
		y = ai
		z = C
		goto b
	}
	er = r & 3
	if er != 0 {
		W = er
		s = r
		v = aA
		w = ag
		x = ah
		y = ai
		z = C
		goto b
	}
	jo = *(*int32)(unsafe.Add(a, uint32(r)))
	es = jo | 65536
	*(*int32)(unsafe.Add(a, uint32(r))) = es
	W = es
	s = r
	v = aA
	w = ag
	x = ah
	y = ai
	z = C
	goto b
aW:
	jq = *(*int32)(unsafe.Add(a, uint32(aj+16)))
	jr = *(*int32)(unsafe.Add(a, _consts[4]))
	ey = 127
	ez = int32(uint32(c)>>22) & ey
	js = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	bz = ez
	aI = js
	aJ = base.B2i32(ez != ey)
	aK = jq
	aL = jr
	goto aX
aY:
	eA = jt
	goto aZ
a0:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(e == 10) != 0 {
		goto dc
	}
	eB = bz
dd:
	bA = eB
	goto a1
dc:
	m.StepsLeft = b - 1
	jv = Fn4504(m, aj)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		h = aj
		i = bz
		j = aI
		k = aJ
		l = aK
		n = aL
		o = c
		p = by
		q = 10
		goto a
	}
	eB = jv
	goto dd
a2:
	m.StepsLeft = b - 1
	jy = Fn9443(m, aL, aK, aI, bA)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		h = aj
		i = bA
		j = aI
		k = aJ
		l = aK
		n = aL
		o = c
		p = by
		q = 11
		goto a
	}
	eC = jy
	goto a3
a4:
	jB = base.B2i32(s == 0)
	if s == 0 {
		X = jB
		u = s
		an = v
		ao = w
		Y = x
		ap = y
		aq = z
		goto c
	}
	eD = s & 3
	if eD != 0 {
		X = eD
		u = s
		an = v
		ao = w
		Y = x
		ap = y
		aq = z
		goto c
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	ct = jC & 8
	if ct != 0 {
		X = ct
		u = s
		an = v
		ao = w
		Y = x
		ap = y
		aq = z
		goto c
	}
	bB = ct
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn10498(m, s)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		h = bB
		i = s
		j = v
		k = w
		l = x
		n = y
		o = c
		p = z
		q = 12
		goto a
	}
	goto a7
a9:
	ak = t & 3
	cu = base.B2i32(t == 0)
	goto ba
bb:
	if cu == 0 {
		goto de
	}
df:
	bC = base.B2i32(t == 0)
	if t == 0 {
		bF = ak
		aO = bC
		goto h
	}
	if ak != 0 {
		bF = ak
		aO = bC
		goto h
	}
	jJ = base.B2i32(c&16415 != 16389)
	if c&16415 != 16389 {
		bF = jJ
		aO = bC
		goto h
	}
	eG = bC
dg:
	jK = *(*int32)(unsafe.Add(a, _consts[4]))
	bD = jK
	bE = eG
	goto bc
de:
	jI = base.B2i32(c&2048|ak == 0)
	if c&2048|ak == 0 {
		eG = jI
		goto dg
	}
	goto df
bd:
	eH = 1
	m.StepsLeft = b - 1
	jM = Fn9419(m, bD, t, eH)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == eH {
		h = t
		i = bD
		j = bE
		k = aM
		l = aN
		n = E
		o = c
		p = F
		q = 13
		goto a
	}
	cv = jM
	goto be
bf:
	eI = 12288
	if c&eI == eI {
		jQ = *(*int32)(unsafe.Add(a, _consts[4]))
		jR = *(*int32)(unsafe.Add(a, uint32(t+16)))
		jS = *(*int32)(unsafe.Add(a, uint32(t+12)))
		jT = *(*int32)(unsafe.Add(a, _consts[47]))
		bG = jQ
		J = jR
		K = jT
		L = jS
		goto bg
	}
	aB = t
	g = t
	aC = aO
	al = aM
	am = aN
	goto d
bh:
	m.StepsLeft = b - 1
	jV = Fn9412(m, bG, J, L, K)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		h = t
		i = bG
		j = J
		k = K
		l = L
		n = E
		o = c
		p = F
		q = 14
		goto a
	}
	A = jV
	goto bi
bj:
	jY = m.G1
	if jY == 2 {
		goto dh
	}
	cw = A
	bH = t
di:
	j5 = m.G1
	if j5 == 2 {
		goto dj
	}
	cx = 0
dk:
	kc = m.G1
	eK = 0
	if base.B2i32(kc == eK)|base.B2i32(cx == eK) != 0 {
		goto dl
	}
	cy = bH
dm:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(cx == 1) != 0 {
		goto dn
	}
w:
	kr = m.G1
	if kr == 1 {
		h = t
		i = A
		j = J
		k = K
		l = L
		n = E
		o = c
		p = F
		q = 15
		goto a
	}
	goto bk
dh:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 8
	j2 = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(j2)))
	j3 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	j4 = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	cw = j3
	bH = j4
	goto di
x:
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = eN
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km + 4
	kn = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = cw
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = eM
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq + 8
	goto w
dj:
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 - 4
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	cx = kb
	goto dk
dl:
	m.StepsLeft = b - 1
	kd = Fn4504(m, bH)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		eM = bH
		eN = 0
		goto x
	}
	cy = kd
	goto dm
dn:
	m.StepsLeft = b - 1
	kg = Fn4536(m, cw, cy)
	a = m.M
	b = m.StepsLeft
	eL = 1
	kh = m.G1
	if kh == eL {
		eM = cy
		eN = eL
		goto x
	}
	goto w
bl:
	kt = base.B2i32(A == 0)
	if A == 0 {
		aB = kt
		g = A
		aC = J
		al = K
		am = L
		goto d
	}
	eP = A & 3
	if eP != 0 {
		aB = eP
		g = A
		aC = J
		al = K
		am = L
		goto d
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	cz = ku & 8
	if cz != 0 {
		aB = cz
		g = A
		aC = J
		al = K
		am = L
		goto d
	}
	cA = cz
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn10498(m, A)
	a = m.M
	b = m.StepsLeft
	kw = m.G1
	if kw == 1 {
		h = cA
		i = A
		j = J
		k = K
		l = L
		n = E
		o = c
		p = F
		q = 16
		goto a
	}
	goto bo
bp:
	eQ = *(*int32)(unsafe.Add(a, uint32(g)))
	eR = 12288
	aD = eQ
	bI = base.B2i32(eQ&eR != eR)
	goto bq
br:
	if bI != 0 {
		e1 = aD
		aR = bI
		aS = al
		aT = am
		goto bE
	}
	kz = *(*int32)(unsafe.Add(a, uint32(g+12)))
	cB = 1
	aP = base.B2i32(uint32(aD&532676608) < 12582912)
	aQ = kz
	goto bs
bt:
	if aP != 0 {
		cD = aD
		bM = cB
		goto bB
	}
	eS = 127
	eT = int32(uint32(aD)>>22) & eS
	bJ = eT
	bK = base.B2i32(eT != eS)
	goto bu
bv:
	eU = kB
	goto bw
bx:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(e == 17) != 0 {
		goto do
	}
	eV = bJ
dp:
	bL = eV
	goto by
do:
	m.StepsLeft = b - 1
	kD = Fn4504(m, g)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		h = bJ
		i = g
		j = bK
		k = aP
		l = aQ
		n = E
		o = c
		p = F
		q = 17
		goto a
	}
	eV = kD
	goto dp
bz:
	eW = 0
	if bL < eW {
		cC = eW
		goto y
	}
	eX = bL & 16777215
	kG = *(*int32)(unsafe.Add(a, _consts[48]))
	if kG <= eX {
		cC = 0
		goto y
	}
	kH = *(*int32)(unsafe.Add(a, uint32(eX<<4)+uint32(_consts[49])))
	cC = kH
y:
	eY = cC + 12
	kI = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = eY
	e0 = kI
	goto bA
bC:
	m.StepsLeft = b - 1
	Fn9402(m, g, aQ, 0, bM)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == 1 {
		h = cD
		i = g
		j = bM
		k = aP
		l = aQ
		n = E
		o = c
		p = F
		q = 18
		goto a
	}
	goto bD
bF:
	bN = *(*int32)(unsafe.Add(a, _consts[4]))
	kM = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bN == kM {
		goto dq
	}
	e2 = aR
dr:
	bO = bN
	cE = e2
	goto bG
dq:
	if g == 0 {
		aV = aR
		goto j
	}
	if g&3 != 0 {
		aV = aR
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if aU&31 != 26 {
		aV = aU
		goto j
	}
	if aU&127002 != 53274 {
		X = bN
		u = g
		an = aU
		ao = aS
		Y = aT
		ap = E
		aq = F
		goto c
	}
	aV = aU
j:
	kN = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if kN&67633150 == 0 {
		X = bN
		u = g
		an = aV
		ao = aS
		Y = aT
		ap = E
		aq = F
		goto c
	}
	e2 = aV
	goto dr
bH:
	e3 = 1
	m.StepsLeft = b - 1
	kP = Fn9419(m, bO, g, e3)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == e3 {
		h = bO
		i = g
		j = cE
		k = aS
		l = aT
		n = E
		o = c
		p = F
		q = 19
		goto a
	}
	e4 = kP
	goto bI
bJ:
	fe = X
	ff = an
	fg = Y
	fh = c
	fi = X
	goto bN
bL:
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	e8 = base.B2i32(N == Z)
	if N == Z {
		goto ds
	}
	e9 = N
dt:
	*(*int32)(unsafe.Add(a, uint32(u))) = e9
	kU = base.B2i32(Z != N)
	if Z != N {
		Z = N
		e6 = e8
		e7 = N
		goto bK
	}
	fa = N
	fb = kU
	fc = e8
	fd = N
	goto bM
ds:
	e9 = cH
	goto dt
bO:
	fj = kR
	goto bP
bQ:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(e == 20) != 0 {
		goto du
	}
dv:
	goto bR
du:
	kX = m.G1
	if kX == 2 {
		goto dw
	}
	cI = u
dx:
	k4 = m.G1
	k5 = m.G1
	if k5 == 2 {
		goto dy
	}
	fk = 0
dz:
	if base.B2i32(k4 == 0)|base.B2i32(fk == 0) != 0 {
		goto dA
	}
dB:
	ld = m.G1
	if ld == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	lo = m.G1
	if lo == 1 {
		h = fe
		i = u
		j = ff
		k = ao
		l = fg
		n = ap
		o = fh
		p = aq
		q = 20
		goto a
	}
	goto dv
dw:
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 - 4
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	cI = k3
	goto dx
dC:
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = 0
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	fl = 4
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + fl
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = cI
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln + fl
	goto z
dy:
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 - 4
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	fk = lb
	goto dz
dA:
	m.StepsLeft = b - 1
	Fn8255(m, cI)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		goto dC
	}
	goto dB
bS:
	m.G0 = aY + 16
	m.StepsLeft = b
	return u
}
func Fn10586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, gF, gG, gH, gI, gJ, G, gK, gL, gM, gN, gO, gP, gQ, gR, gS int32
	var gT, gU, gV, gW, c, E, A, by, d4, an, R, d5, ab, ac, I, aI int32
	var ad, gX, gY, gZ, g0, g1, g2, g3, h, g4, g5, d6, aV, d, g6, co int32
	var cp, cq, bz, g7, d7, cr, g8, d8, g9, ha, d9, ea, aJ, aW, i, hb int32
	var eb, hc, cs, hd, he, hf, hg, hh, bA, hi, hj, hk, hl, ar, aX, ec int32
	var ed, hm, hn, ho, hp, hq, hr, hs, bB, ht, hu, ee, ct, aK, hv, ef int32
	var eg, eh, cu, cv, hw, ei, hx, bC, hy, ej, hz, hA, hB, bD, bE, hC int32
	var hD, ek, hE, cw, hF, hG, hH, hI, cx, cy, cz, cA, hJ, hK, hL, hM int32
	var hN, hO, bF, hP, hQ, hR, el, hS, hT, hU, hV, e, hW, bG, hX, em int32
	var aL, en, eo, cB, ep, hY, eq, er, es, bH, bI, cC, S, j, k, hZ int32
	var h0, h1, g, h2, bJ, h3, aY, bK, h4, et, h5, eu, h6, h7, h8, h9 int32
	var ia, aZ, ib, ic, id, ie, ig, as, at, cD, cE, ev, ih, ii, ij, ik int32
	var il, im, in, cF, io, ew, ip, cG, ex, iq, ey, ir, ez, eA, eB, bL int32
	var cH, cI, is, eC, it, iu, bM, iv, eD, iw, ix, eE, eF, iy, iz, iA int32
	var iB, iC, iD, a0, iE, iF, iG, eG, iH, eH, au, iI, eI, bN, aM, aN int32
	var iJ, iK, iL, iM, iN, iO, cJ, iP, iQ, iR, bO, cK, cL, iS, iT, iU int32
	var iV, iW, iX, iY, iZ, eJ, i0, i1, eK, i2, i3, i4, i5, i6, i7, i8 int32
	var cM, i9, ja, jb, eL, jc, a1, jd, cN, cO, cP, cQ, je, eM, eN, eO int32
	var jf, eP, eQ, eR, jg, eS, eT, jh, eU, P, bP, bQ, ao, T, U, ji int32
	var cR, eV, bR, eW, cS, eX, jj, eY, eZ, bS, a2, jk, jl, a3, jm, e0 int32
	var e1, e2, jn, e3, cT, jo, e4, cU, e5, e6, e7, e8, e9, bT, a4, fa int32
	var fb, jp, fc, aO, bU, jq, cV, cW, jr, js, a5, jt, fd, cX, cY, cZ int32
	var ju, c0, c1, c2, c3, jv, jw, bV, J, f, B, C, D, jx, jy, av int32
	var jz, fe, c4, bW, jA, jB, jC, ff, jD, jE, a6, jF, jG, c5, jH, jI int32
	var jJ, jK, jL, fg, jM, jN, fh, fi, jO, jP, jQ, jR, jS, jT, jU, fj int32
	var jV, jW, fk, jX, bX, bY, jY, jZ, fl, bZ, j0, fm, j1, j2, fn, c6 int32
	var j3, j4, j5, j6, j7, j8, j9, fo, ka, kb, kc, fp, kd, ap, ke, kf int32
	var fq, c7, c8, c9, kg, kh, ki, fr, da, ae, kj, fs, kk, b0, Q, kl int32
	var db, dc, km, kn, dd, ko, de, kp, ft, df, kq, dg, fu, dh, fv, kr int32
	var b1, ks, di, kt, ku, fw, a7, kv, kw, kx, fx, fy, fz, fA, ky, fB int32
	var fC, dj, b2, kz, a8, kA, kB, kC, kD, kE, a9, kF, kG, kH, kI, kJ int32
	var dk, ba, fD, fE, fF, kK, kL, kM, kN, kO, kP, kQ, b3, kR, kS, fG int32
	var kT, aw, dl, kU, bb, kV, dm, fH, kW, dn, do, b4, fI, kX, b5, bc int32
	var kY, fJ, kZ, k0, dp, k1, b6, fK, k2, b7, k3, k4, fL, k5, fM, fN int32
	var k6, k7, k8, k9, la, lb, dq, dr, ds, lc, ld, le, lf, lg, lh, bd int32
	var li, lj, lk, ll, lm, b8, aP, V, ax, W, X, Y, ln, Z, lo, lp int32
	var fO, lq, lr, dt, ls, lt, lu, lv, lw, fP, lx, ly, fQ, fR, lz, lA int32
	var lB, lC, lD, lE, lF, fS, lG, lH, fT, lI, b9, ca, lJ, lK, fU, cb int32
	var lL, fV, lM, lN, fW, du, lO, lP, lQ, lR, lS, lT, lU, fX, lV, lW int32
	var lX, fY, lY, ay, lZ, l3, l4, l5, l6, l7, fZ, aq, l8, cc, l9, cd int32
	var ma, be, mb, mc, md, me, mf, bf, mg, mh, mi, mj, mk, dv, bg, f0 int32
	var f1, f2, ml, mm, mn, mo, mp, mq, mr, ce, ms, mt, f3, mu, az, dw int32
	var mv, bh, mw, dx, f4, mx, dy, dz, cf, f5, my, cg, bi, mz, f6, mA int32
	var mB, dA, mC, ch, f7, mD, ci, mE, mF, f8, mG, f9, ga, mH, mI, mJ int32
	var mK, mL, mM, dB, dC, dD, mN, mO, mP, mQ, mR, mS, bj, mT, mU, mV int32
	var mW, mX, dE, dF, mY, aQ, aR, aS, F, K, L, N, mZ, aa, aA, aB int32
	var gb, dG, m0, gc, gd, dH, m1, ge, dI, dJ, cj, ck, dK, dL, dM, m2 int32
	var m3, aC, bk, aD, aE, aF, aG, aH, m4, aT, dN, m5, gf, gg, gh, af int32
	var ag, ah, ai, aj, ak, al, am, m6, m7, gi, dO, dP, cl, dQ, dR, dS int32
	var dT, dU, cm, dV, dW, dX, dY, dZ, m8, aU, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, m9, na, nb, gj, gk, d0, gl, gm, gn int32
	var gp, gq, gr, gs, gt, gu, gv, gw, nc, gx, nd, ne, nf, ng, nh, gy int32
	var ni, nj, d1, gz, nk, nl, nm, nn, no, np, nq, gA, nr, ns, cn, nt int32
	var d2, d3, nu, gB, nv, nw, nx, ny, nz, nA, nB, nC, gC, nD, nE, nF int32
	var nG, nH, l, n, o, p, q, r, s, t, u, v, w, x, y, z int32
	var nI, nJ, nK, nL, nM, nN, H, nO, nP, nQ int32
	var gD, gE, nR int64
	_, _, _, _ = k4, k9, mF, mK
	O = 0
	gF = m.G1
	if gF == 2 {
		goto Q
	}
	c = l0
	E = l1
	A = l2
	by = O
	d4 = O
	an = O
	R = O
	d5 = O
	ab = O
	ac = O
	I = O
	aI = O
	ad = O
R:
	gX = m.G1
	if gX == 2 {
		goto S
	}
	h = O
T:
	g4 = m.G1
	if g4 == 0 {
		goto U
	}
	aV = d4
	d = d5
V:
	g6 = m.G1
	if g6 == 0 {
		goto W
	}
	cq = by
	bz = aV
X:
	g7 = m.G1
	if bz != 0 {
		goto Y
	}
	d7 = 1
Z:
	cr = 0
	g8 = m.G1
	if base.B2i32(g8 == cr)|base.B2i32(h == cr) != 0 {
		goto aa
	}
	d8 = cr
ab:
	if d8 != 0 {
		goto ac
	}
ad:
	ha = m.G1
	if ha == 0 {
		goto ae
	}
	aJ = cq
	aW = bz
	i = aI
af:
	hb = m.G1
	if aW != 0 {
		goto ag
	}
	eb = 1
ah:
	if eb != 0 {
		goto ai
	}
aj:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(h == 2) != 0 {
		goto ak
	}
	e = aW
al:
	hW = m.G1
	if hW != 0 {
		goto am
	}
	bG = base.B2i32(e == 0)
an:
	hX = m.G1
	if hX == 0 {
		goto ao
	}
	bH = aJ
	bI = bG
	cC = R
	S = ab
	j = ac
	k = ad
ap:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(h == 3) != 0 {
		goto aq
	}
	g = cC
ar:
	h2 = m.G1
	if h2 != 0 {
		goto as
	}
	bJ = base.B2i32(g&67108864 == 0)
at:
	h3 = m.G1
	if h3 == 0 {
		goto au
	}
	aY = bJ
	bK = bI
av:
	h4 = m.G1
	if bK != 0 {
		goto aw
	}
	et = 1
ax:
	if et != 0 {
		goto ay
	}
	au = aY
az:
	iI = m.G1
	if iI == 0 {
		goto aA
	}
	bN = E
	aM = bK
	aN = I
aB:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(h == 5) != 0 {
		goto aC
	}
	a1 = bN
aD:
	jd = m.G1
	if jd == 0 {
		goto aE
	}
	cN = a1
	cO = au
	cP = aM
	cQ = aN
aF:
	je = m.G1
	if je == 0 {
		goto aG
	}
	P = cN
	bP = A
	bQ = cO
	ao = cP
	T = S
	U = cQ
aH:
	ji = m.G1
	if ji == 0 {
		goto aI
	}
	e7 = bP
	e8 = bQ
	e9 = ao
aJ:
	bT = P
	a4 = e7
	fa = e8
	fb = e9
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jp = m.G1
	if jp == 0 {
		goto aL
	}
	aO = fa
	bU = fb
aM:
	jq = m.G1
	if jq == 0 {
		goto aN
	}
	cW = bU
aO:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(h == 6) != 0 {
		goto aP
	}
aQ:
	a5 = cW
v:
	jt = m.G1
	if jt == 0 {
		goto aR
	}
	cY = bT
	cZ = a4
aS:
	ju = m.G1
	if ju == 0 {
		goto aT
	}
	c0 = cY
	c1 = cZ
	c2 = aO
	c3 = a5
aU:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(h == 7) != 0 {
		goto aV
	}
aW:
	bV = c0
	J = c1
	f = c2
	B = c3
	C = T
	D = U
g:
	jx = m.G1
	if jx == 0 {
		goto aX
	}
	av = bV
aY:
	jz = m.G1
	if jz == 0 {
		goto aZ
	}
	bW = av
a0:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(h == 8) != 0 {
		goto a1
	}
a2:
	jC = m.G1
	if jC == 0 {
		goto a3
	}
	ff = bW
a4:
	jD = m.G1
	if jD == 0 {
		goto a5
	}
	a6 = ff
a6:
	jF = m.G1
	if jF|a6 == 0 {
		da = a6
		ae = c + 16
		goto w
	}
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(h == 9) != 0 {
		goto a7
	}
	ap = J
a8:
	ke = m.G1
	if ke == 0 {
		goto a9
	}
	c9 = a6
ba:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(h == 10) != 0 {
		goto bb
	}
	fr = ap
bc:
	da = c9
	ae = fr
w:
	kj = m.G1
	if kj == 0 {
		goto bd
	}
	b0 = da
	Q = e
be:
	kl = m.G1
	if kl == 0 {
		goto bf
	}
	dc = b0
bg:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(h == 11) != 0 {
		goto bh
	}
bi:
	dd = dc
x:
	ko = m.G1
	if ko == 0 {
		goto bj
	}
	b2 = dd
bk:
	kz = m.G1
	if base.B2i32(kz == 0)|base.B2i32(h == 12) != 0 {
		goto bl
	}
bm:
	lm = m.G1
	if lm == 0 {
		aC = b2
		bk = ae
		aD = f
		aE = Q
		aF = B
		aG = C
		aH = D
		goto d
	}
	b8 = b2
	aP = ae
	V = f
	ax = Q
	W = B
	X = C
	Y = D
h:
	ln = m.G1
	if ln != 0 {
		goto bn
	}
	Z = base.B2i32(i != 2)
bo:
	lo = m.G1
	if lo != 0 {
		goto bp
	}
	if Z != 0 {
		dE = aP
		dF = ax
		goto bq
	}
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	fO = base.B2i32(lp&64 == 0)
br:
	lq = m.G1
	if fO|lq == 0 {
		aq = c + 16
		goto y
	}
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(h == 13) != 0 {
		goto bs
	}
	ay = aP
bt:
	lZ = m.G1
	if lZ == 0 {
		goto bu
	}
bv:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(h == 14) != 0 {
		goto bw
	}
	fZ = ay
bx:
	aq = fZ
y:
	l8 = m.G1
	if l8 == 0 {
		goto by
	}
	cd = ax
bz:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(h == 15) != 0 {
		goto bA
	}
bB:
	mX = m.G1
	if mX == 0 {
		aC = Z
		bk = aq
		aD = V
		aE = cd
		aF = W
		aG = X
		aH = Y
		goto d
	}
	dE = aq
	dF = cd
bq:
	mY = m.G1
	if base.B2i32(mY == 0)&base.B2i32(j != 1) != 0 {
		aC = Z
		bk = dE
		aD = V
		aE = dF
		aF = W
		aG = X
		aH = Y
		goto d
	}
	aQ = Z
	aR = dE
	aS = V
	F = dF
	K = W
	L = X
	N = Y
c:
	mZ = m.G1
	if mZ == 0 {
		goto bC
	}
	dI = aQ
	dJ = aR
	cj = aS
	ck = F
	dK = K
	dL = L
	dM = N
bD:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(h == 16) != 0 {
		goto bE
	}
bF:
	aC = dI
	bk = dJ
	aD = cj
	aE = ck
	aF = dK
	aG = dL
	aH = dM
d:
	m4 = m.G1
	if m4 == 0 {
		goto bG
	}
	gg = c
	gh = bk
bH:
	af = gg
	ag = aC
	ah = gh
	ai = aD
	aj = aE
	ak = aF
	al = aG
	am = aH
b:
	m6 = m.G1
	if m6 == 0 {
		goto bI
	}
	gi = ah
bJ:
	dO = af
	dP = ag
	cl = gi
	dQ = ai
	dR = aj
	dS = ak
	dT = h
	dU = g
	cm = d
	dV = al
	dW = j
	dX = am
	dY = i
	dZ = k
z:
	m8 = m.G1
	if m8 == 0 {
		goto bK
	}
	aU = dO
	bl = dP
	bm = cl
	bn = dQ
	bo = dR
	bp = dS
	bq = dT
	br = dU
	bs = cm
	bt = dV
	bu = dW
	bv = dX
	bw = dY
	bx = dZ
i:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(bq == 17) != 0 {
		goto bL
	}
bM:
	nb = m.G1
	if nb == 0 {
		goto bN
	}
	gj = aU
	gk = bl
	d0 = bm
	gl = bn
	gm = bo
	gn = bp
	gp = bq
	gq = br
	gr = bs
	gs = bt
	gt = bu
	gu = bv
	gv = bw
	gw = bx
bO:
	nc = m.G1
	if base.B2i32(nc == 0)|base.B2i32(gp == 18) != 0 {
		goto bP
	}
bQ:
	nH = m.G1
	if nH == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 52
	gJ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(G)))
	gL = *(*int32)(unsafe.Add(a, uint32(G)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gN = *(*int32)(unsafe.Add(a, uint32(G)+16))
	gO = *(*int32)(unsafe.Add(a, uint32(G)+20))
	gP = *(*int32)(unsafe.Add(a, uint32(G)+24))
	gQ = *(*int32)(unsafe.Add(a, uint32(G)+28))
	gR = *(*int32)(unsafe.Add(a, uint32(G)+32))
	gS = *(*int32)(unsafe.Add(a, uint32(G)+36))
	gT = *(*int32)(unsafe.Add(a, uint32(G)+40))
	gU = *(*int32)(unsafe.Add(a, uint32(G)+44))
	gV = *(*int32)(unsafe.Add(a, uint32(G)+48))
	gW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c = gK
	E = gW
	A = gL
	by = gM
	d4 = gN
	an = gO
	R = gP
	d5 = gQ
	ab = gR
	ac = gS
	I = gT
	aI = gU
	ad = gV
	goto R
a:
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = z
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM + 4
	nN = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(H))) = l
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(H)+48)) = y
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ + 52
	m.StepsLeft = b
	return 0
S:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	h = g3
	goto T
U:
	g5 = m.G0
	d6 = g5 - 16
	m.G0 = d6
	aV = base.B2i32(c == 0)
	d = d6
	goto V
W:
	if aV != 0 {
		aU = c
		bl = E
		bm = A
		bn = by
		bo = aV
		bp = an
		bq = h
		br = R
		bs = d
		bt = ab
		bu = ac
		bv = I
		bw = aI
		bx = ad
		goto i
	}
	if c&3 != 0 {
		aU = c
		bl = E
		bm = A
		bn = by
		bo = aV
		bp = an
		bq = h
		br = R
		bs = d
		bt = ab
		bu = ac
		bv = I
		bw = aI
		bx = ad
		goto i
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	cp = co & 2048
	if cp != 0 {
		aU = c
		bl = E
		bm = A
		bn = cp
		bo = co
		bp = an
		bq = h
		br = R
		bs = d
		bt = ab
		bu = ac
		bv = I
		bw = aI
		bx = ad
		goto i
	}
	cq = cp
	bz = base.B2i32(co&16415 != 16389)
	goto X
Y:
	d7 = g7
	goto Z
aa:
	d8 = d7
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn9456(m, c)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		l = c
		n = E
		o = A
		p = cq
		q = bz
		r = an
		s = R
		t = d
		u = ab
		v = ac
		w = I
		x = aI
		y = ad
		z = 0
		goto a
	}
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	d9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ea = d9 & 30
	aJ = d9
	aW = base.B2i32(ea != 2)
	i = ea
	goto af
ag:
	eb = hb
	goto ah
ai:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(h == 1) != 0 {
		goto bS
	}
bT:
	goto aj
bS:
	cs = 0
	hd = m.G1
	if hd == 2 {
		goto bU
	}
	ar = c
	aX = E
	ec = cs
	ed = cs
bV:
	hm = m.G1
	if hm == 2 {
		goto bW
	}
	bB = cs
bX:
	ht = m.G1
	if ht == 0 {
		goto bY
	}
	ct = ec
	aK = ed
	gE = 0
bZ:
	hv = m.G1
	if hv == 0 {
		goto b0
	}
	cv = ct
b1:
	hw = m.G1
	ei = 0
	if base.B2i32(hw == ei)|base.B2i32(bB == ei) != 0 {
		goto b2
	}
b3:
	bC = cv
j:
	hy = m.G1
	if hy == 0 {
		goto b4
	}
	ej = bC
b5:
	hz = m.G1
	if hz == 0 {
		goto b6
	}
	bD = aX
	bE = ej
b7:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(bB == 1) != 0 {
		goto b8
	}
	cw = ar
b9:
	hF = m.G1
	if hF == 0 {
		goto ca
	}
cb:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(bB == 2) != 0 {
		goto cc
	}
cd:
	hI = m.G1
	if hI == 0 {
		goto ce
	}
A:
	el = 1
	hS = m.G1
	if hS == el {
		l = c
		n = E
		o = A
		p = aJ
		q = aW
		r = an
		s = R
		t = d
		u = ab
		v = ac
		w = I
		x = i
		y = ad
		z = el
		goto a
	}
	goto bT
bU:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 16
	hh = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(bA)))
	hj = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	hk = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	ar = hi
	aX = hl
	ec = hj
	ed = hk
	goto bV
k:
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = cA
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 4
	hO = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = cx
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = aK
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 16
	goto A
bW:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	bB = hs
	goto bX
bY:
	hu = m.G0
	ee = hu - 16
	m.G0 = ee
	gD = *(*int64)(unsafe.Add(a, uint32(ar+80)))
	ct = base.B2i32(gD != 0)
	aK = ee
	gE = gD
	goto bZ
b0:
	if ct == 0 {
		goto cf
	}
	m.StepsLeft = b - 1
	eh = Fn4304(m, gE)
	a = m.M
	b = m.StepsLeft
	if eh != 0 {
		bC = eh
		goto j
	}
cg:
	m.StepsLeft = b - 1
	cu = Fn9902(m, aX)
	a = m.M
	b = m.StepsLeft
	if cu != 0 {
		ej = cu
		goto b5
	}
	cv = cu
	goto b1
cf:
	ef = *(*int32)(unsafe.Add(a, _consts[51]))
	if ef != 0 {
		bC = ef
		goto j
	}
	m.StepsLeft = b - 1
	eg = Fn8268(m)
	a = m.M
	b = m.StepsLeft
	if eg != 0 {
		bC = eg
		goto j
	}
	goto cg
b2:
	m.StepsLeft = b - 1
	Fn4306(m, ar)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		cx = ar
		cy = aX
		cz = cv
		cA = 0
		goto k
	}
	goto b3
b4:
	m.G0 = aK + 16
	goto A
b6:
	hA = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	hB = Fn9871(m, aX)
	a = m.M
	b = m.StepsLeft
	bD = hB
	bE = hA
	goto b7
b8:
	m.StepsLeft = b - 1
	hD = Fn10495(m, ar)
	a = m.M
	b = m.StepsLeft
	ek = 1
	hE = m.G1
	if hE == ek {
		cx = ar
		cy = bD
		cz = bE
		cA = ek
		goto k
	}
	cw = hD
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(aK))) = bD
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn4979(m, bE, 25366056, aK)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		cx = cw
		cy = bD
		cz = bE
		cA = 2
		goto k
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.StepsLeft = b - 1
	hU = Fn10567(m, c)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		l = c
		n = E
		o = A
		p = aJ
		q = aW
		r = an
		s = R
		t = d
		u = ab
		v = ac
		w = I
		x = i
		y = ad
		z = 2
		goto a
	}
	e = hU
	goto al
am:
	bG = an
	goto an
ao:
	if bG != 0 {
		dO = c
		dP = E
		cl = A
		dQ = aJ
		dR = e
		dS = bG
		dT = h
		dU = R
		cm = d
		dV = ab
		dW = ac
		dX = I
		dY = i
		dZ = ad
		goto z
	}
	em = e & 3
	if em != 0 {
		cB = R
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if aL&31 != 26 {
		cB = aL
		goto l
	}
	if aL&127002 == 53274 {
		cB = aL
		goto l
	}
	en = aL & 131072
	if en != 0 {
		goto ch
	}
	eo = 1610612736
ci:
	eq = en
	er = aL
	es = eo
cj:
	bH = d + 8
	bI = eq
	cC = er
	S = es
	j = aJ & 31
	k = em
	goto ap
l:
	ep = e + 8
	hY = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = ep
	er = cB
	es = hY
	goto cj
ch:
	eo = 1879048193
	goto ci
aq:
	m.StepsLeft = b - 1
	h0 = Fn9240(m, e, E, bH)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		l = c
		n = E
		o = A
		p = bH
		q = e
		r = bI
		s = cC
		t = d
		u = S
		v = j
		w = I
		x = i
		y = k
		z = 3
		goto a
	}
	g = h0
	goto ar
as:
	bJ = bH
	goto at
au:
	if bJ != 0 {
		cN = E
		cO = bJ
		cP = bI
		cQ = I
		goto aF
	}
	aY = e
	bK = S & 67108864
	goto av
aw:
	et = h4
	goto ax
ay:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(h == 4) != 0 {
		goto ck
	}
	eH = aY
cl:
	au = eH
	goto az
ck:
	eu = 0
	h6 = m.G1
	if h6 == 2 {
		goto cm
	}
	as = c
	at = aY
	cD = g
	cE = -1
	ev = eu
cn:
	ih = m.G1
	if ih == 2 {
		goto co
	}
	cF = eu
cp:
	io = m.G1
	if io == 0 {
		goto cq
	}
	cH = cE
	cI = ev
cr:
	is = m.G1
	eC = 0
	if base.B2i32(is == eC)|base.B2i32(cF == eC) != 0 {
		goto cs
	}
	bM = as
ct:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(cF == 1) != 0 {
		goto cu
	}
cv:
	ix = m.G1
	if ix == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	iH = m.G1
	if iH == 1 {
		l = c
		n = E
		o = A
		p = aY
		q = e
		r = bK
		s = g
		t = d
		u = S
		v = j
		w = I
		x = i
		y = k
		z = 4
		goto a
	}
	eH = eG
	goto cl
cm:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 20
	ia = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(ia)))
	ib = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ic = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	id = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	ie = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	ig = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	as = ib
	at = ig
	cD = ic
	cE = id
	ev = ie
	goto cn
C:
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = eF
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 4
	iD = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = eE
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = cI
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 20
	eG = 0
	goto B
co:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 4
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	cF = in
	goto cp
cq:
	ew = 0
	if at != 0 {
		goto cx
	}
	ez = ew
cy:
	eA = *(*int32)(unsafe.Add(a, uint32(as)))
	if eA&256 == 0 {
		bL = ew
		goto m
	}
	eB = 1
	if as == 0 {
		bL = eB
		goto m
	}
	if as&3 != 0 {
		bL = eB
		goto m
	}
	bL = base.B2i32(eA&30 != 2)
m:
	cH = cE + ez
	cI = bL
	goto cr
cx:
	ip = *(*int32)(unsafe.Add(a, _consts[53]))
	if at&3 != 0 {
		goto n
	}
	cG = *(*int32)(unsafe.Add(a, uint32(at)))
	if cG&31 != 26 {
		goto n
	}
	if cG&127002 == 53274 {
		goto n
	}
	if cG&131072 != 0 {
		goto cz
	}
	ex = 1610612736
cA:
	ey = ex
cB:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(ip+ey&524287*20+16))))
	ez = ir
	goto cy
n:
	iq = *(*int32)(unsafe.Add(a, uint32(at+8)))
	ey = iq
	goto cB
cz:
	ex = 1879048193
	goto cA
cs:
	m.StepsLeft = b - 1
	it = Fn6126(m, as, cD, cH, cI)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		eE = as
		eF = 0
		goto C
	}
	bM = it
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn10591(m, at, 4899, bM, 0)
	a = m.M
	b = m.StepsLeft
	eD = 1
	iw = m.G1
	if iw == eD {
		eE = bM
		eF = eD
		goto C
	}
	goto cv
cw:
	eG = bM
	goto B
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = E
	if au != 0 {
		goto cC
	}
	eI = 0
cD:
	bN = d + 12
	aM = d + 4
	aN = eI
	goto aB
cC:
	eI = au + 12
	goto cD
aC:
	iK = m.G1
	if iK == 2 {
		goto cE
	}
	bO = aN
	cK = aM
	cL = bN
cF:
	iS = m.G1
	iT = m.G1
	if iT == 2 {
		goto cG
	}
	eJ = 0
cH:
	if base.B2i32(iS == 0)|base.B2i32(eJ == 0) != 0 {
		goto cI
	}
	eK = bO
cJ:
	i2 = m.G1
	if i2 == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	jc = m.G1
	if jc == 1 {
		l = c
		n = bN
		o = A
		p = au
		q = e
		r = aM
		s = g
		t = d
		u = S
		v = j
		w = aN
		x = i
		y = k
		z = 5
		goto a
	}
	a1 = eL
	goto aD
cE:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 12
	iO = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(iO)))
	iP = *(*int32)(unsafe.Add(a, uint32(cJ)))
	iQ = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	bO = iP
	cK = iQ
	cL = iR
	goto cF
cL:
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = 0
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 4
	i8 = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = bO
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = cL
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 12
	eL = 0
	goto D
cG:
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW - 4
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	eJ = iZ
	goto cH
cI:
	m.StepsLeft = b - 1
	i0 = Fn9336(m, bO, cK, cL)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		goto cL
	}
	eK = i0
	goto cJ
cK:
	eL = eK
	goto D
aE:
	if a1 != 0 {
		bV = a1
		J = A
		f = au
		B = aM
		C = S
		D = aN
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	bV = a1
	J = A
	f = au
	B = aM
	C = S
	D = aN
	goto g
aG:
	if g == S {
		dO = c
		dP = cN
		cl = A
		dQ = cO
		dR = e
		dS = cP
		dT = h
		dU = g
		cm = d
		dV = S
		dW = j
		dX = cQ
		dY = i
		dZ = k
		goto z
	}
	eM = 0
	eN = e + 12
	eO = *(*int32)(unsafe.Add(a, _consts[53]))
	jf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eP = 524287
	eQ = 20
	eR = 16
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(eO+jf&eP*eQ+eR))))
	eS = (jg - 1) & 255
	eT = eN + eS<<2
	jh = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = jh
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(eO+g&eP*eQ+eR))))
	P = eU
	bP = base.B2i32(eU == eM)
	bQ = eM
	ao = eT
	T = eS
	U = eN
	goto aH
aI:
	if bP != 0 {
		c0 = P
		c1 = bP
		c2 = bQ
		c3 = ao
		goto aU
	}
	cR = P - T
	if 1073741824 <= uint32(cR) {
		gj = c
		gk = P
		d0 = cR
		gl = bQ
		gm = e
		gn = ao
		gp = h
		gq = g
		gr = d
		gs = T
		gt = j
		gu = U
		gv = i
		gw = k
		goto bO
	}
	eV = cR << 2
	if eV != 0 {
		goto cM
	}
cN:
	if k != 0 {
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if bR&31 != 26 {
		goto o
	}
	if bR&127002 == 53274 {
		goto o
	}
	eW = 0
	cS = base.B2i32(g&268435456 == eW)
	if cS == eW {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bR & -131078
	bS = cS
	a2 = ao
E:
	jk = base.B2i32(j != 1)
	if j != 1 {
		b8 = P
		aP = jk
		V = bS
		ax = e
		W = a2
		X = T
		Y = U
		goto h
	}
	jl = base.B2i32(c == e)
	if c == e {
		b8 = P
		aP = jl
		V = bS
		ax = e
		W = a2
		X = T
		Y = U
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	jm = base.B2i32(a3&31 != 26)
	if a3&31 != 26 {
		e2 = jm
		goto F
	}
	e0 = base.B2i32(a3&127002 == 53274)
	if a3&127002 == 53274 {
		e2 = e0
		goto F
	}
	if a3&131072 != 0 {
		goto cP
	}
	e1 = 1610612736
cQ:
	e3 = e0
	cT = e1
cR:
	jo = base.B2i32(int32(uint32(cT)>>19)&127 != P)
	if int32(uint32(cT)>>19)&127 != P {
		aQ = P
		aR = jo
		aS = e3
		F = e
		K = a2
		L = T
		N = U
		goto c
	}
	e4 = c + 12
	cU = P << 2
	e5 = 0
	e6 = base.B2i32(cU == e5)
	if e6 == e5 {
		goto cS
	}
cT:
	e7 = e4
	e8 = cU
	e9 = e6
	goto aJ
cM:
	base.MemoryCopy(m, ao, ao+4, eV)
	goto cN
o:
	eX = e + 8
	jj = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = jj & 1677197312
	eZ = eY | g&-1744306177
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ
	bS = eZ
	a2 = eY
	goto E
cO:
	*(*int32)(unsafe.Add(a, uint32(e))) = bR | 131072
	bS = cS
	a2 = ao
	goto E
F:
	jn = *(*int32)(unsafe.Add(a, uint32(c+8)))
	e3 = e2
	cT = jn
	goto cR
cP:
	e1 = 1879048193
	goto cQ
cS:
	base.MemoryCopy(m, e4, U, cU)
	goto cT
aL:
	fc = *(*int32)(unsafe.Add(a, uint32(a4)))
	aO = fc
	bU = base.B2i32(fc == 0)
	goto aM
aN:
	if bU != 0 {
		a5 = bU
		goto v
	}
	cV = aO & 3
	if cV != 0 {
		a5 = cV
		goto v
	}
	cW = cV
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5546(m, c, aO)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		l = c
		n = bT
		o = a4
		p = aO
		q = e
		r = cW
		s = g
		t = d
		u = T
		v = j
		w = U
		x = i
		y = k
		z = 6
		goto a
	}
	goto aQ
aR:
	fd = a4 + 4
	cX = bT - 1
	if cX != 0 {
		bT = cX
		a4 = fd
		fa = aO
		fb = a5
		goto aK
	}
	cY = cX
	cZ = fd
	goto aS
aT:
	bV = cY
	J = cZ
	f = 0
	B = a5
	C = T
	D = U
	goto g
aV:
	m.StepsLeft = b - 1
	Fn10569(m, c)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		l = c
		n = c0
		o = c1
		p = c2
		q = e
		r = c3
		s = g
		t = d
		u = T
		v = j
		w = U
		x = i
		y = k
		z = 7
		goto a
	}
	goto aW
aX:
	jy = base.B2i32(f == e)
	if f == e {
		b8 = jy
		aP = J
		V = f
		ax = e
		W = B
		X = C
		Y = D
		goto h
	}
	av = j - 1
	goto aY
aZ:
	switch av {
	case 0:
	case 1, 2:
		ff = av
		goto a4
	default:
		dI = av
		dJ = J
		cj = f
		ck = e
		dK = B
		dL = C
		dM = D
		goto bD
	}
	if f == 0 {
		goto cU
	}
	if c == f {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = f
	fe = 0
	c4 = base.B2i32(f&3 == fe)
	if c4 == fe {
		goto cW
	}
	bW = c4
	goto a0
cU:
	aQ = av
	aR = J
	aS = f
	F = f
	K = B
	L = C
	N = D
	goto c
cV:
	aQ = av
	aR = J
	aS = f
	F = f
	K = B
	L = C
	N = D
	goto c
cW:
	aQ = c4
	aR = J
	aS = f
	F = f
	K = B
	L = C
	N = D
	goto c
a1:
	m.StepsLeft = b - 1
	Fn5546(m, c, f)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		l = c
		n = bW
		o = J
		p = f
		q = e
		r = B
		s = g
		t = d
		u = C
		v = j
		w = D
		x = i
		y = k
		z = 8
		goto a
	}
	goto a2
a3:
	aQ = bW
	aR = J
	aS = f
	F = f
	K = B
	L = C
	N = D
	goto c
a5:
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	a6 = base.B2i32(jE&64 == 0)
	goto a6
a7:
	c5 = 0
	jH = m.G1
	if jH == 2 {
		goto cX
	}
	fh = c5
	fi = c5
cY:
	jO = m.G1
	if jO == 2 {
		goto cZ
	}
	fj = c5
c0:
	jV = m.G1
	if jV == 0 {
		goto c1
	}
	bX = fh
	bY = fi
c2:
	jY = m.G1
	if jY == 0 {
		goto c3
	}
	bZ = bX
c4:
	j0 = m.G1
	fm = 0
	if base.B2i32(j0 == fm)|base.B2i32(fj == fm) != 0 {
		goto c5
	}
	fn = bZ
c6:
	c6 = fn
G:
	j3 = m.G1
	if j3 == 0 {
		goto c7
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	kd = m.G1
	if kd == 1 {
		l = c
		n = a6
		o = J
		p = f
		q = e
		r = B
		s = g
		t = d
		u = C
		v = j
		w = D
		x = i
		y = k
		z = 9
		goto a
	}
	ap = fp
	goto a8
cX:
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK - 8
	jL = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(jL)))
	jM = *(*int32)(unsafe.Add(a, uint32(fg)))
	jN = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	fh = jM
	fi = jN
	goto cY
c8:
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = 0
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 4
	j9 = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = bZ
	*(*int32)(unsafe.Add(a, uint32(fo)+4)) = bY
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 8
	fp = 0
	goto H
cZ:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 4
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	fj = jU
	goto c0
c1:
	jW = m.G0
	fk = jW - 16
	m.G0 = fk
	jX = *(*int32)(unsafe.Add(a, _consts[42]))
	bX = jX
	bY = fk
	goto c2
c3:
	if bX == 0 {
		goto c9
	}
	jZ = *(*int32)(unsafe.Add(a, _consts[43]))
	if jZ == 0 {
		c6 = bX
		goto G
	}
	m.StepsLeft = b - 1
	fl = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = fl
	bZ = fl
	goto c4
c9:
	c6 = 28489568
	goto G
c5:
	m.StepsLeft = b - 1
	j1 = Fn11085(m, bZ)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		goto c8
	}
	fn = j1
	goto c6
c7:
	m.G0 = bY + 16
	fp = c6
	goto H
a9:
	kf = base.B2i32(ap == 0)
	if ap == 0 {
		c8 = kf
		goto p
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+72))))
	if fq != 0 {
		c8 = fq
		goto p
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ap+73))))
	if c7 != 0 {
		c8 = c7
		goto p
	}
	da = c7
	ae = c + 16
	goto w
p:
	c9 = c8
	goto ba
bb:
	m.StepsLeft = b - 1
	kh = Fn10564(m, c, ap)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		l = c
		n = c9
		o = ap
		p = f
		q = e
		r = B
		s = g
		t = d
		u = C
		v = j
		w = D
		x = i
		y = k
		z = 10
		goto a
	}
	fr = kh
	goto bc
bd:
	fs = ae + 8
	kk = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = f
	b0 = base.B2i32(f == 0)
	Q = kk
	goto be
bf:
	if b0 != 0 {
		dd = b0
		goto x
	}
	db = f & 3
	if db != 0 {
		dd = db
		goto x
	}
	dc = db
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn5546(m, c, f)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == 1 {
		l = c
		n = dc
		o = ae
		p = f
		q = Q
		r = B
		s = g
		t = d
		u = C
		v = j
		w = D
		x = i
		y = k
		z = 11
		goto a
	}
	goto bi
bj:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(ae+12))) = de
	kp = base.B2i32(Q == de)
	if Q == de {
		dj = kp
		goto I
	}
	ft = base.B2i32(f == Q)
	if f == Q {
		dj = ft
		goto I
	}
	df = 0
	kq = m.G0
	dg = kq - 16
	m.G0 = dg
	fu = *(*int32)(unsafe.Add(a, _consts[51]))
	if fu == df {
		goto da
	}
	b1 = fu
db:
	if b1 != 0 {
		goto dc
	}
dd:
	di = b1
J:
	m.StepsLeft = b - 1
	kt = Fn5522(m, di)
	a = m.M
	b = m.StepsLeft
	fw = kt
de:
	a7 = *(*int32)(unsafe.Add(a, uint32(Q&-65536)))
	kv = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if kv != 0 {
		goto df
	}
dg:
	nR = *(*int64)(unsafe.Add(a, uint32(a7+8)))
	kx = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	fx = base.I32_wrap_i64(int64(uint64(nR*base.I64_extend_i32_u(Q-kx)) >> 48))
	fy = int32(1) << (uint(fx) % 32)
	fz = a7 + int32(uint32(fx)>>3)&8188 + 1596
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	if fy&fA == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = fA & int32(int64(fy)^int64(int32(-1)))
	ky = *(*int32)(unsafe.Add(a, uint32(a7+36)))
	fB = ky + 512
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	if fC == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = fC - 1
q:
	m.G0 = dg + 16
	dj = ft
I:
	b2 = dj
	goto bk
dh:
	ku = *(*int32)(unsafe.Add(a, uint32(b1+328)))
	fw = ku
	goto de
da:
	m.StepsLeft = b - 1
	dh = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dg)+12)) = dh
	if dh == 0 {
		di = df
		goto J
	}
	fv = *(*int32)(unsafe.Add(a, uint32(dh+28)))
	if fv == 0 {
		di = df
		goto J
	}
	kr = *(*int32)(unsafe.Add(a, uint32(fv+12)))
	b1 = kr
	goto db
dc:
	ks = *(*int32)(unsafe.Add(a, _consts[55]))
	if ks == 0 {
		goto dh
	}
	goto dd
df:
	kw = *(*int32)(unsafe.Add(a, uint32(a7+36)))
	if kw != fw {
		goto q
	}
	goto dg
bl:
	a8 = 0
	kA = m.G1
	if kA == 2 {
		goto di
	}
	dk = c
	ba = ae
	fD = a8
	fE = a8
	fF = a8
dj:
	kK = m.G1
	if kK == 2 {
		goto dk
	}
	b3 = a8
dl:
	kR = m.G1
	if kR == 0 {
		goto dm
	}
	aw = fD
	dl = fE
dn:
	kU = m.G1
	if kU == 0 {
		goto do
	}
	do = dl
	b4 = fF
	fI = a8
dp:
	kX = m.G1
	if kX == 0 {
		goto dq
	}
	b5 = do
	bc = b4
dr:
	kY = m.G1
	fJ = 0
	if base.B2i32(kY == fJ)|base.B2i32(b3 == fJ) != 0 {
		goto ds
	}
	dp = b5
dt:
	k1 = m.G1
	if k1 == 0 {
		fM = dp
		fN = bc
		goto du
	}
	b6 = dp
	fK = bc
dv:
	k2 = m.G1
	if k2 != 0 {
		goto dw
	}
	b7 = aw + 15
dx:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(b3 == 1) != 0 {
		goto dy
	}
dz:
	fM = b6
	fN = b7
du:
	k6 = m.G1
	if k6 == 0 {
		goto dA
	}
dB:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(b3 == 2) != 0 {
		goto dC
	}
e:
	lb = m.G1
	if lb == 0 {
		goto dD
	}
K:
	ll = m.G1
	if ll == 1 {
		l = c
		n = b2
		o = ae
		p = f
		q = Q
		r = B
		s = g
		t = d
		u = C
		v = j
		w = D
		x = i
		y = k
		z = 12
		goto a
	}
	goto bm
di:
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD - 20
	kE = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(kE)))
	kF = *(*int32)(unsafe.Add(a, uint32(a9)))
	kG = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	kI = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	kJ = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	dk = kF
	ba = kG
	fD = kJ
	fE = kH
	fF = kI
	goto dj
r:
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = ds
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg + 4
	lh = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = dk
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = dr
	*(*int32)(unsafe.Add(a, uint32(bd)+16)) = aw
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk + 20
	goto K
dk:
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN - 4
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	b3 = kQ
	goto dl
dm:
	kS = m.G0
	fG = kS - 16
	m.G0 = fG
	kT = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	aw = fG
	dl = kT
	goto dn
do:
	if dl != 0 {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	if bb == 0 {
		goto e
	}
	kV = 0
	*(*uint8)(unsafe.Add(a, uint32(aw)+15)) = uint8(kV)
	if bb&3 != 0 {
		goto s
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bb)))
	if dm&31 != 26 {
		goto s
	}
	if dm&127002 == 53274 {
		goto s
	}
	if dm&131072 != 0 {
		goto dE
	}
	fH = 1610612736
dF:
	dn = fH
dG:
	do = dn
	b4 = bb
	fI = base.B2i32(dn&67108864 == 0)
	goto dp
s:
	kW = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	dn = kW
	goto dG
dE:
	fH = 1879048193
	goto dF
dq:
	if fI != 0 {
		b6 = do
		fK = b4
		goto dv
	}
	b5 = b4 + 12
	bc = aw + 15
	goto dr
ds:
	m.StepsLeft = b - 1
	kZ = Fn9343(m, b5, 4897, bc)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		dq = b5
		dr = bc
		ds = 0
		goto r
	}
	dp = kZ
	goto dt
dw:
	b7 = fK
	goto dx
dy:
	m.StepsLeft = b - 1
	k4 = Fn9251(m, b6, 4898, b7)
	a = m.M
	b = m.StepsLeft
	fL = 1
	k5 = m.G1
	if k5 == fL {
		dq = b6
		dr = b7
		ds = fL
		goto r
	}
	goto dz
dA:
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+15)))
	if k7 != 1 {
		goto e
	}
	goto dB
dC:
	m.StepsLeft = b - 1
	k9 = Fn10555(m, dk, ba)
	a = m.M
	b = m.StepsLeft
	la = m.G1
	if la == 1 {
		dq = fM
		dr = fN
		ds = 2
		goto r
	}
	goto e
dD:
	m.G0 = aw + 16
	goto K
bn:
	Z = b8
	goto bo
bp:
	fO = Z
	goto br
bs:
	dt = 0
	ls = m.G1
	if ls == 2 {
		goto dH
	}
	fQ = dt
	fR = dt
dI:
	lz = m.G1
	if lz == 2 {
		goto dJ
	}
	fS = dt
dK:
	lG = m.G1
	if lG == 0 {
		goto dL
	}
	b9 = fQ
	ca = fR
dM:
	lJ = m.G1
	if lJ == 0 {
		goto dN
	}
	cb = b9
dO:
	lL = m.G1
	fV = 0
	if base.B2i32(lL == fV)|base.B2i32(fS == fV) != 0 {
		goto dP
	}
	fW = cb
dQ:
	du = fW
L:
	lO = m.G1
	if lO == 0 {
		goto dR
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	lY = m.G1
	if lY == 1 {
		l = c
		n = Z
		o = aP
		p = V
		q = ax
		r = W
		s = g
		t = d
		u = X
		v = j
		w = Y
		x = i
		y = k
		z = 13
		goto a
	}
	ay = fY
	goto bt
dH:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 8
	lw = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(lw)))
	lx = *(*int32)(unsafe.Add(a, uint32(fP)))
	ly = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	fQ = lx
	fR = ly
	goto dI
dS:
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = 0
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + 4
	lU = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = cb
	*(*int32)(unsafe.Add(a, uint32(fX)+4)) = ca
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX + 8
	fY = 0
	goto M
dJ:
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC - 4
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	fS = lF
	goto dK
dL:
	lH = m.G0
	fT = lH - 16
	m.G0 = fT
	lI = *(*int32)(unsafe.Add(a, _consts[42]))
	b9 = lI
	ca = fT
	goto dM
dN:
	if b9 == 0 {
		goto dT
	}
	lK = *(*int32)(unsafe.Add(a, _consts[43]))
	if lK == 0 {
		du = b9
		goto L
	}
	m.StepsLeft = b - 1
	fU = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = fU
	cb = fU
	goto dO
dT:
	du = 28489568
	goto L
dP:
	m.StepsLeft = b - 1
	lM = Fn11085(m, cb)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == 1 {
		goto dS
	}
	fW = lM
	goto dQ
dR:
	m.G0 = ca + 16
	fY = du
	goto M
bu:
	if ay == 0 {
		goto N
	}
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(ay+72))))
	if l3 != 0 {
		goto N
	}
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(ay+73))))
	if l4 == 0 {
		aq = c + 16
		goto y
	}
N:
	goto bv
bw:
	m.StepsLeft = b - 1
	l6 = Fn10564(m, c, ay)
	a = m.M
	b = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		l = c
		n = Z
		o = ay
		p = V
		q = ax
		r = W
		s = g
		t = d
		u = X
		v = j
		w = Y
		x = i
		y = k
		z = 14
		goto a
	}
	fZ = l6
	goto bx
by:
	cc = aq + 12
	l9 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if l9 == 0 {
		aC = Z
		bk = aq
		aD = V
		aE = cc
		aF = W
		aG = X
		aH = Y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = cc
	goto bz
bA:
	be = 0
	mb = m.G1
	if mb == 2 {
		goto dU
	}
	dv = c
	bg = aq
	f0 = be
	f1 = be
	f2 = be
dV:
	ml = m.G1
	if ml == 2 {
		goto dW
	}
	ce = be
dX:
	ms = m.G1
	if ms == 0 {
		goto dY
	}
	az = f0
	dw = f1
dZ:
	mv = m.G1
	if mv == 0 {
		goto d0
	}
	dz = dw
	cf = f2
	f5 = be
d1:
	my = m.G1
	if my == 0 {
		goto d2
	}
	cg = dz
	bi = cf
d3:
	mz = m.G1
	f6 = 0
	if base.B2i32(mz == f6)|base.B2i32(ce == f6) != 0 {
		goto d4
	}
	dA = cg
d5:
	mC = m.G1
	if mC == 0 {
		f9 = dA
		ga = bi
		goto d6
	}
	ch = dA
	f7 = bi
d7:
	mD = m.G1
	if mD != 0 {
		goto d8
	}
	ci = az + 15
d9:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(ce == 1) != 0 {
		goto ea
	}
eb:
	f9 = ch
	ga = ci
d6:
	mH = m.G1
	if mH == 0 {
		goto ec
	}
ed:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(ce == 2) != 0 {
		goto ee
	}
f:
	mM = m.G1
	if mM == 0 {
		goto ef
	}
O:
	mW = m.G1
	if mW == 1 {
		l = c
		n = Z
		o = aq
		p = V
		q = cd
		r = W
		s = g
		t = d
		u = X
		v = j
		w = Y
		x = i
		y = k
		z = 15
		goto a
	}
	goto bB
dU:
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me - 20
	mf = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(mf)))
	mg = *(*int32)(unsafe.Add(a, uint32(bf)))
	mh = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	mj = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	mk = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	dv = mg
	bg = mh
	f0 = mk
	f1 = mi
	f2 = mj
	goto dV
t:
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = dD
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR + 4
	mS = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = dv
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = dC
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = az
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 20
	goto O
dW:
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo - 4
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ce = mr
	goto dX
dY:
	mt = m.G0
	f3 = mt - 16
	m.G0 = f3
	mu = *(*int32)(unsafe.Add(a, uint32(bg+12)))
	az = f3
	dw = mu
	goto dZ
d0:
	if dw != 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	if bh == 0 {
		goto f
	}
	mw = 0
	*(*uint8)(unsafe.Add(a, uint32(az)+15)) = uint8(mw)
	if bh&3 != 0 {
		goto u
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bh)))
	if dx&31 != 26 {
		goto u
	}
	if dx&127002 == 53274 {
		goto u
	}
	if dx&131072 != 0 {
		goto eg
	}
	f4 = 1610612736
eh:
	dy = f4
ei:
	dz = dy
	cf = bh
	f5 = base.B2i32(dy&67108864 == 0)
	goto d1
u:
	mx = *(*int32)(unsafe.Add(a, uint32(bh+8)))
	dy = mx
	goto ei
eg:
	f4 = 1879048193
	goto eh
d2:
	if f5 != 0 {
		ch = dz
		f7 = cf
		goto d7
	}
	cg = cf + 12
	bi = az + 15
	goto d3
d4:
	m.StepsLeft = b - 1
	mA = Fn9343(m, cg, 4897, bi)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		dB = cg
		dC = bi
		dD = 0
		goto t
	}
	dA = mA
	goto d5
d8:
	ci = f7
	goto d9
ea:
	m.StepsLeft = b - 1
	mF = Fn9251(m, ch, 4898, ci)
	a = m.M
	b = m.StepsLeft
	f8 = 1
	mG = m.G1
	if mG == f8 {
		dB = ch
		dC = ci
		dD = f8
		goto t
	}
	goto eb
ec:
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(az)+15)))
	if mI != 1 {
		goto f
	}
	goto ed
ee:
	m.StepsLeft = b - 1
	mK = Fn10555(m, dv, bg)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		dB = f9
		dC = ga
		dD = 2
		goto t
	}
	goto f
ef:
	m.G0 = az + 16
	goto O
bC:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = base.B2i32(aa&31 != 26)
	aB = aA | base.B2i32(aa&127002 == 53274)
	gb = 0
	if base.B2i32(F != gb)&base.B2i32(c != F) == gb {
		goto ej
	}
	if aB == 0 {
		goto ek
	}
	gd = g & -1677197313
	dH = c + 8
	m1 = *(*int32)(unsafe.Add(a, uint32(dH)))
	ge = gd | m1&66584576 | 1073741824
	*(*int32)(unsafe.Add(a, uint32(dH))) = ge
	af = dH
	ag = ge
	ah = gd
	ai = aA
	aj = F
	ak = K
	al = L
	am = N
	goto b
ej:
	if aB != 0 {
		dG = c + 8
		m0 = *(*int32)(unsafe.Add(a, uint32(dG)))
		gc = m0 & 66584576
		*(*int32)(unsafe.Add(a, uint32(dG))) = gc | g&-1677197313
		af = dG
		ag = aB
		ah = gc
		ai = aA
		aj = F
		ak = K
		al = L
		am = N
		goto b
	}
	if g&268435456 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = aa & -131078
		af = c
		ag = aB
		ah = aa
		ai = aA
		aj = F
		ak = K
		al = L
		am = N
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa | 131072
	af = c
	ag = aB
	ah = aa
	ai = aA
	aj = F
	ak = K
	al = L
	am = N
	goto b
ek:
	if g&268435456 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = aa & -131078
		af = c
		ag = aB
		ah = aa
		ai = aA
		aj = F
		ak = K
		al = L
		am = N
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa | 131072
	af = c
	ag = aB
	ah = aa
	ai = aA
	aj = F
	ak = K
	al = L
	am = N
	goto b
bE:
	m.StepsLeft = b - 1
	Fn10577(m, c, cj, ck)
	a = m.M
	b = m.StepsLeft
	m3 = m.G1
	if m3 == 1 {
		l = c
		n = dI
		o = dJ
		p = cj
		q = ck
		r = dK
		s = g
		t = d
		u = dL
		v = j
		w = dM
		x = i
		y = k
		z = 16
		goto a
	}
	goto bF
bG:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT&31 != 26 {
		goto P
	}
	if aT&127002 == 53274 {
		goto P
	}
	if g&268435456 != 0 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT & -131078
	af = c
	ag = aC
	ah = aT
	ai = aD
	aj = aE
	ak = aF
	al = aG
	am = aH
	goto b
P:
	dN = c + 8
	m5 = *(*int32)(unsafe.Add(a, uint32(dN)))
	gf = m5 & 1677197312
	*(*int32)(unsafe.Add(a, uint32(dN))) = gf | g&-1677197313
	gg = dN
	gh = gf
	goto bH
el:
	*(*int32)(unsafe.Add(a, uint32(c))) = aT | 131072
	af = c
	ag = aC
	ah = aT
	ai = aD
	aj = aE
	ak = aF
	al = aG
	am = aH
	goto b
bI:
	m7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gi = m7
	goto bJ
bK:
	m.G0 = cm + 16
	m.StepsLeft = b
	return cl
bL:
	m.StepsLeft = b - 1
	Fn5120(m, aU)
	a = m.M
	b = m.StepsLeft
	na = m.G1
	if na == 1 {
		l = aU
		n = bl
		o = bm
		p = bn
		q = bo
		r = bp
		s = br
		t = bs
		u = bt
		v = bu
		w = bv
		x = bw
		y = bx
		z = 17
		goto a
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	gx = 0
	nd = m.G1
	if nd == 2 {
		goto em
	}
	d1 = 4
	gz = gx
en:
	nk = m.G1
	if nk == 2 {
		goto eo
	}
	gA = gx
ep:
	nr = m.G1
	if nr == 0 {
		goto eq
	}
	d2 = d1
	d3 = gz
er:
	nu = m.G1
	gB = 0
	if base.B2i32(nu == gB)|base.B2i32(gA == gB) != 0 {
		goto es
	}
et:
	nw = m.G1
	if nw == 0 {
		goto eu
	}
ev:
	nG = m.G1
	if nG == 1 {
		l = gj
		n = gk
		o = d0
		p = gl
		q = gm
		r = gn
		s = gq
		t = gr
		u = gs
		v = gt
		w = gu
		x = gv
		y = gw
		z = 18
		goto a
	}
	goto bQ
em:
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng - 8
	nh = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(nh)))
	ni = *(*int32)(unsafe.Add(a, uint32(gy)))
	nj = *(*int32)(unsafe.Add(a, uint32(gy)+4))
	d1 = ni
	gz = nj
	goto en
ew:
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = 0
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB + 4
	nC = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = d2
	*(*int32)(unsafe.Add(a, uint32(gC)+4)) = d3
	nD = m.G2
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = nF + 8
	goto ev
eo:
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn - 4
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	gA = nq
	goto ep
eq:
	ns = m.G0
	cn = ns - 16
	m.G0 = cn
	*(*int32)(unsafe.Add(a, uint32(cn))) = d1
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = d0
	nt = *(*int32)(unsafe.Add(a, _consts[5]))
	d2 = nt
	d3 = cn
	goto er
es:
	m.StepsLeft = b - 1
	Fn4979(m, d2, 25349411, d3)
	a = m.M
	b = m.StepsLeft
	nv = m.G1
	if nv == 1 {
		goto ew
	}
	goto et
eu:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11988(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, dH, dI, dJ, dK, dL, y, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, b, L, b5, b6, b7, ak, b8, b9, al, am, ca, v, dY int32
	var dZ, d0, d1, d2, d3, d4, e, d5, d6, an, d7, cb, cc, d8, d9, ea int32
	var eb, ao, cd, ec, ed, ap, bc, aq, ar, ee, as, bd, ce, cf, cg, ch int32
	var J, at, d, au, f, g, ef, ci, eg, cj, eh, av, aw, ax, ay, az int32
	var ei, ck, ej, ek, be, el, cl, cm, em, cn, co, cp, cq, bf, cr, bg int32
	var N, D, en, cs, bh, aA, bi, ct, cu, aa, G, aB, S, eo, bj, aC int32
	var bk, ep, cv, eq, er, es, cw, aD, aE, et, cx, bl, eu, ev, ew, cy int32
	var ab, T, x, ex, ey, ez, eA, h, eB, cz, eC, eD, U, eE, aF, eF int32
	var eG, eH, aG, aH, aI, aJ, eI, eJ, bm, cA, cB, O, eK, bn, cC, aK int32
	var ac, eL, aL, aM, eM, cD, eN, cE, cF, cG, ad, V, W, eO, cH, bo int32
	var eP, eQ, eR, cI, eS, eT, aN, eU, eV, eW, cJ, bp, eX, cK, eY, aO int32
	var aP, bq, aQ, aR, eZ, e0, e1, cL, cM, cN, cO, br, bs, w, aS, z int32
	var e2, e3, bt, aT, e4, cP, cQ, ae, P, H, Q, e5, aU, e6, e7, e8 int32
	var e9, cR, aV, fa, aW, fb, fc, fd, aX, fe, bu, ff, af, cS, fg, cT int32
	var cU, cV, ag, ah, fh, bv, bw, bx, by, fi, fj, I, bz, X, Y, K int32
	var fk, aY, fl, cW, fm, fn, fo, aZ, fp, cX, fq, fr, fs, cY, cZ, ft int32
	var bA, fu, fv, bB, a0, a1, a2, a3, fw, fx, fy, c0, c1, c2, c3, ai int32
	var bC, bD, bE, aj, fz, fA, fB, c4, fC, c5, bF, bG, c6, c7, c8, c9 int32
	var fD, a4, a5, a6, a7, a8, bH, fE, a9, fF, fG, fH, fI, fJ, E, fK int32
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, ba, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, da, fU, fV, fW, fX, fY, fZ, f0, db, f1, dc, R, dd, f2 int32
	var f3, bQ, de, df, bb, f4, dg, f5, f6, dh, C, f7, f8, f9, ga, gb int32
	var gc, gd, ge, F, gf, gg, gh, di, gi, bR, gj, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, gk, dj, gl, gm, gn, gp, gq, gr, gs, dk int32
	var gt, gu, gv, gw, gx, gy, gz, dl, gA, gB, b3, gC, dm, dn, gD, gE int32
	var gF, gG, gH, gI, gJ, gK, do, gL, gM, gN, gO, gP, gQ, gR, dp, dq int32
	var dr, ds, dt, du, dv, dw, dx, dy, dz, gS, dA, gT, gU, gV, gW, gX int32
	var gY, gZ, dB, g0, g1, g2, g3, g4, g5, g6, dC, g7, g8, Z, b4, g9 int32
	var dD, ha, hb, hc, hd, he, hf, hg, hh, dE, hi, hj, hk, hl, hm, hn int32
	var ho, i, j, k, l, n, o, p, q, r, s, t, u, hp, hq, hr int32
	var hs, ht, hu, A, hv, hw, hx int32
	var hy, hz, dF, hA, hB, dG, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL int64
	var hM, hN, hO, hP, hQ int64
	_, _, _ = ee, gD, ha
	B = 0
	dH = m.G1
	if dH == 2 {
		goto k
	}
	b = l0
	L = l1
	b5 = B
	b6 = B
	b7 = B
	ak = B
	b8 = B
	b9 = B
	al = B
	am = B
	ca = B
	v = B
l:
	dY = m.G1
	if dY == 2 {
		goto m
	}
	e = B
n:
	d5 = m.G1
	if d5 == 0 {
		goto o
	}
	J = b5
	at = b6
	d = b7
	au = b8
	f = b9
	g = ca
p:
	ef = m.G1
	if ef == 0 {
		goto q
	}
	av = at
	aw = ak
	ax = au
	ay = al
	az = am
r:
	ei = m.G1
	ck = 0
	if base.B2i32(ei == ck)|base.B2i32(e == ck) != 0 {
		goto s
	}
	be = ax
t:
	el = m.G1
	if el == 0 {
		goto u
	}
	cn = J
	co = av
	cp = aw
v:
	cq = cn
	bf = co
	cr = cp
	bg = be
	N = ay
	D = az
w:
	en = m.G1
	if en == 0 {
		goto x
	}
	aa = cq
	G = bf
	aB = cr
	S = bg
y:
	eo = m.G1
	if eo == 0 {
		goto z
	}
	aC = aa
	bk = aB
A:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
C:
	er = m.G1
	if er == 0 {
		goto D
	}
	cw = aC
E:
	aD = cw
	aE = bk
d:
	et = m.G1
	if et == 0 {
		goto F
	}
	bl = aD
G:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
I:
	ew = m.G1
	if ew == 0 {
		goto J
	}
	ab = L
	T = bl
	x = aE
K:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(e == 3) != 0 {
		goto L
	}
M:
	ez = m.G1
	if ez == 0 {
		goto N
	}
	h = S
O:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
	U = G
Q:
	eE = m.G1
	if eE != 0 {
		goto R
	}
	aF = base.B2i32(U == 0)
S:
	eF = m.G1
	if eF == 0 {
		goto T
	}
	aG = aF
	aH = T
	aI = U
	aJ = N
U:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(e == 5) != 0 {
		goto V
	}
W:
	bm = aG
	cA = aH
	cB = aI
	O = aJ
X:
	eK = m.G1
	if eK == 0 {
		goto Y
	}
	ad = bm
	V = cA
	W = cB
Z:
	eO = m.G1
	if eO == 0 {
		goto aa
	}
	bo = ad
ab:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(e == 6) != 0 {
		goto ac
	}
ad:
	eR = m.G1
	if eR == 0 {
		goto ae
	}
	aN = bo
af:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(e == 7) != 0 {
		goto ag
	}
ah:
	eW = m.G1
	if eW == 0 {
		goto ai
	}
	bp = aN
e:
	eX = m.G1
	if eX == 0 {
		goto aj
	}
	aO = bp
	aP = V
	bq = W
	aQ = O
	aR = D
ak:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(e == 8) != 0 {
		goto al
	}
am:
	e1 = m.G1
	if e1 != 0 {
		goto an
	}
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b+184))) = cL
	cM = b + 188
	*(*int32)(unsafe.Add(a, uint32(cM))) = aP
	cN = cM
	cO = cL
ao:
	br = cN
	bs = aP
	w = bq
	aS = aQ
	z = cO
f:
	e2 = m.G1
	if e2 == 0 {
		goto ap
	}
	bt = br
	aT = bs
aq:
	e4 = m.G1
	if e4 == 0 {
		goto ar
	}
	ae = bt
	P = aT
	H = aS
	Q = v
as:
	e5 = m.G1
	if e5 == 0 {
		goto at
	}
	aU = ae
au:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(e == 9) != 0 {
		goto av
	}
aw:
	e8 = m.G1
	if e8 == 0 {
		goto ax
	}
	cR = aU
ay:
	aV = cR
g:
	fa = m.G1
	if fa == 0 {
		goto az
	}
	aW = aV
aA:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(e == 10) != 0 {
		goto aB
	}
	aX = aW
aC:
	fe = m.G1
	if fe == 0 {
		goto aD
	}
	bw = P
	bx = x
	by = H
aE:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(e == 11) != 0 {
		goto aF
	}
aG:
	I = aX
	bz = bw
	X = bx
	Y = by
	K = Q
h:
	fk = m.G1
	if fk != 0 {
		goto aH
	}
	aY = d + 32
aI:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(e == 12) != 0 {
		goto aJ
	}
aK:
	fn = m.G1
	if fn == 0 {
		goto aL
	}
	aZ = aY
aM:
	fp = m.G1
	if aZ != 0 {
		goto aN
	}
	cX = 1
aO:
	if cX != 0 {
		goto aP
	}
aQ:
	ft = m.G1
	if ft == 0 {
		goto aR
	}
	bB = aZ
	a0 = X
	a1 = f
	a2 = Y
	a3 = g
aS:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(e == 14) != 0 {
		goto aT
	}
aU:
	fy = m.G1
	if fy == 0 {
		goto aV
	}
	c2 = a0
	c3 = a1
aW:
	ai = bB
	bC = c2
	bD = c3
	bE = a2
	aj = a3
aX:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(e == 15) != 0 {
		goto aY
	}
aZ:
	fB = m.G1
	if fB == 0 {
		goto a0
	}
	a4 = b
	a5 = ai
	a6 = w
	a7 = bC
	a8 = bD
	bH = bE
a1:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(e == 16) != 0 {
		goto a2
	}
	bR = a4
a3:
	gj = m.G1
	if gj == 0 {
		goto a4
	}
	bS = bR
	bT = I
	bU = a5
	bV = a6
	bW = a7
	bX = h
	bY = a8
	bZ = bH
	b0 = z
	b1 = aj
	b2 = K
a5:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(e == 17) != 0 {
		goto a6
	}
a7:
	gR = m.G1
	if gR == 0 {
		goto a8
	}
	dp = bS
	dq = bT
	dr = bU
	ds = bV
	dt = bW
	du = bX
	dv = bY
	dw = bZ
	dx = b0
	dy = b1
	dz = b2
a9:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(e == 18) != 0 {
		goto ba
	}
bb:
	ho = m.G1
	if ho == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 48
	dL = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(y)))
	dN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(y)+24))
	dS = *(*int32)(unsafe.Add(a, uint32(y)+28))
	dT = *(*int32)(unsafe.Add(a, uint32(y)+32))
	dU = *(*int32)(unsafe.Add(a, uint32(y)+36))
	dV = *(*int32)(unsafe.Add(a, uint32(y)+40))
	dW = *(*int32)(unsafe.Add(a, uint32(y)+44))
	dX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b = dM
	L = dX
	b5 = dN
	b6 = dO
	b7 = dP
	ak = dQ
	b8 = dR
	b9 = dS
	al = dT
	am = dU
	ca = dV
	v = dW
	goto l
a:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = u
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = t
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 48
	m.StepsLeft = c
	return 0
m:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	e = d4
	goto n
o:
	d6 = m.G0
	an = d6 - 80
	m.G0 = an
	d7 = *(*int32)(unsafe.Add(a, uint32(b+204)))
	*(*int32)(unsafe.Add(a, uint32(an)+40)) = d7
	cb = b + 196
	hy = *(*int64)(unsafe.Add(a, uint32(cb)))
	*(*int64)(unsafe.Add(a, uint32(an)+32)) = hy
	cc = b + 380
	d8 = *(*int32)(unsafe.Add(a, uint32(b+212)))
	if d8 == 0 {
		goto bd
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b+200)))
	eb = *(*int32)(unsafe.Add(a, uint32(b+172)))
	ao = ea - eb
	cd = 0
	ec = *(*int32)(unsafe.Add(a, uint32(cc)))
	ed = *(*int32)(unsafe.Add(a, uint32(b+388)))
	ap = cd
	bc = ec - 1
be:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aq = int32(uint32(bc-ap)>>1) + ap
	ar = *(*int32)(unsafe.Add(a, uint32(ed+aq<<2)))
	if ar == ao {
		ce = aq
		goto bf
	}
	ee = base.B2i32(uint32(ar) < uint32(ao))
	if uint32(ar) < uint32(ao) {
		goto bg
	}
	as = ap
bh:
	if uint32(ar) < uint32(ao) {
		goto bi
	}
	bd = aq - 1
bj:
	if uint32(as) <= uint32(bd) {
		ap = as
		bc = bd
		goto be
	}
	ce = as - 1
bf:
	cf = cd + ce
bk:
	cg = *(*int32)(unsafe.Add(a, uint32(b+320)))
	ch = *(*int32)(unsafe.Add(a, uint32(b+324)))
	J = ch
	at = cg
	d = an
	au = base.B2i32(cg == ch-1)
	f = cb
	g = cf
	goto p
bd:
	d9 = *(*int32)(unsafe.Add(a, uint32(cc)))
	cf = d9 - 1
	goto bk
bg:
	as = aq + 1
	goto bh
bi:
	bd = bc
	goto bj
q:
	if au == 0 {
		goto bl
	}
	if 268435456 <= uint32(J) {
		bS = b
		bT = L
		bU = J
		bV = at
		bW = ak
		bX = au
		bY = f
		bZ = al
		b0 = am
		b1 = g
		b2 = v
		goto a5
	}
	cj = b + 316
	eh = *(*int32)(unsafe.Add(a, uint32(cj)))
	av = cj
	aw = eh
	ax = b + 16
	ay = J << 4
	az = J << 3
	goto r
bl:
	ci = b + 316
	eg = *(*int32)(unsafe.Add(a, uint32(ci)))
	cq = ci
	bf = at
	cr = ak
	bg = eg
	N = al
	D = am
	goto w
s:
	m.StepsLeft = c - 1
	ej = Fn11883(m, ax, aw, ay, az, 4)
	a = m.M
	c = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		i = b
		j = L
		k = J
		l = av
		n = aw
		o = ax
		p = f
		q = ay
		r = az
		s = g
		t = v
		u = 0
		goto a
	}
	be = ej
	goto t
u:
	cl = b + 324
	*(*int32)(unsafe.Add(a, uint32(cl))) = J << 1
	*(*int32)(unsafe.Add(a, uint32(av))) = be
	cm = b + 320
	em = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = cm
	co = em
	cp = cl
	goto v
x:
	cs = bf + 1
	*(*int32)(unsafe.Add(a, uint32(b+320))) = cs
	bh = b + 328
	hz = *(*int64)(unsafe.Add(a, uint32(bh)))
	aA = bg + cs<<3
	bi = 0
	*(*uint16)(unsafe.Add(a, uint32(aA)+6)) = uint16(bi)
	*(*int32)(unsafe.Add(a, uint32(aA))) = 21
	*(*uint8)(unsafe.Add(a, uint32(aA)+5)) = uint8(bi)
	dF = 2097152
	*(*uint8)(unsafe.Add(a, uint32(aA)+4)) = uint8(base.B2i32(hz&dF == 0))
	hA = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(bh))) = hA | dF
	ct = b + 72
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aa = cu
	G = b - -64
	aB = base.B2i32(cu == bi)
	S = ct
	goto y
z:
	if aB != 0 {
		aD = aa
		aE = aB
		goto d
	}
	bj = aa & 63
	if bj != 0 {
		aD = aa
		aE = bj
		goto d
	}
	aC = b + 16
	bk = bj
	goto A
B:
	m.StepsLeft = c - 1
	Fn11867(m, aC, G)
	a = m.M
	c = m.StepsLeft
	cv = 1
	eq = m.G1
	if eq == cv {
		i = b
		j = L
		k = aC
		l = G
		n = bk
		o = S
		p = f
		q = N
		r = D
		s = g
		t = v
		u = cv
		goto a
	}
	goto C
D:
	es = *(*int32)(unsafe.Add(a, uint32(b+72)))
	cw = es
	goto E
F:
	cx = aD + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = cx
	hB = *(*int64)(unsafe.Add(a, uint32(G)))
	dG = 1
	*(*int64)(unsafe.Add(a, uint32(G))) = hB<<(uint(dG)%64) | dG
	bl = cx
	goto G
H:
	m.StepsLeft = c - 1
	Fn11874(m, b)
	a = m.M
	c = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		i = b
		j = L
		k = bl
		l = G
		n = aE
		o = S
		p = f
		q = N
		r = D
		s = g
		t = v
		u = 2
		goto a
	}
	goto I
J:
	cy = L + 1
	ab = cy & 65535
	T = d + 72
	x = cy
	goto K
L:
	m.StepsLeft = c - 1
	Fn11914(m, T, b, 8, 5, 58, ab)
	a = m.M
	c = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		i = b
		j = ab
		k = T
		l = G
		n = x
		o = S
		p = f
		q = N
		r = D
		s = g
		t = v
		u = 3
		goto a
	}
	goto M
N:
	eA = *(*int32)(unsafe.Add(a, uint32(d)+72))
	h = eA
	goto O
P:
	cz = 1
	m.StepsLeft = c - 1
	eC = Fn12016(m, b, h, cz)
	a = m.M
	c = m.StepsLeft
	eD = m.G1
	if eD == cz {
		i = b
		j = ab
		k = T
		l = G
		n = x
		o = h
		p = f
		q = N
		r = D
		s = g
		t = v
		u = 4
		goto a
	}
	U = eC
	goto Q
R:
	aF = ab
	goto S
T:
	if aF != 0 {
		bm = aF
		cA = T
		cB = U
		O = N
		goto X
	}
	eG = *(*int32)(unsafe.Add(a, uint32(U+8)))
	eH = *(*int32)(unsafe.Add(a, uint32(U+12)))
	aG = b + 4
	aH = b + 276
	aI = eH
	aJ = eG
	goto U
V:
	m.StepsLeft = c - 1
	Fn11569(m, aG, aH, aJ, aI, 295)
	a = m.M
	c = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		i = b
		j = aG
		k = aH
		l = aI
		n = x
		o = h
		p = f
		q = aJ
		r = D
		s = g
		t = v
		u = 5
		goto a
	}
	goto W
Y:
	bn = b + 72
	cC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if cC == 0 {
		aL = bn
		goto b
	}
	aK = cC - 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = aK
	ac = b - -64
	hC = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = int64(uint64(hC) >> 1)
	if aK == 0 {
		aL = ac
		goto b
	}
	if aK&63 != 0 {
		aL = ac
		goto b
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b+80)))
	hD = *(*int64)(unsafe.Add(a, uint32(eL+int32(uint32(aK)>>3)-8)))
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = hD
	aL = ac
b:
	aM = *(*int32)(unsafe.Add(a, uint32(b+320)))
	if aM == 0 {
		dp = b
		dq = bm
		dr = aL
		ds = aM
		dt = x
		du = h
		dv = f
		dw = O
		dx = D
		dy = g
		dz = v
		goto a9
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b+316)))
	cD = eM + aM<<3
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(cD+4))))
	if eN == 1 {
		goto bm
	}
bn:
	cF = aM - 1
	*(*int32)(unsafe.Add(a, uint32(b+320))) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(b+196)))
	ad = cG - 15
	V = cF
	W = cG
	goto Z
bm:
	cE = b + 328
	hE = *(*int64)(unsafe.Add(a, uint32(cE)))
	hF = int64(*(*uint32)(unsafe.Add(a, uint32(cD))))
	*(*int64)(unsafe.Add(a, uint32(cE))) = hE & base.I64_rotl(int64(-2), hF)
	goto bn
aa:
	switch ad {
	case 0, 4:
		aN = ad
		goto af
	case 1, 2, 3:
		bp = ad
		goto e
	default:
	}
	cH = base.B2i32(W != 87)
	if W != 87 {
		bp = cH
		goto e
	}
	bo = cH
	goto ab
ac:
	m.StepsLeft = c - 1
	Fn11874(m, b)
	a = m.M
	c = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		i = b
		j = bo
		k = V
		l = W
		n = x
		o = h
		p = f
		q = O
		r = D
		s = g
		t = v
		u = 6
		goto a
	}
	goto ad
ae:
	cI = b + 188
	eS = *(*int32)(unsafe.Add(a, uint32(cI)))
	eT = *(*int32)(unsafe.Add(a, uint32(b+192)))
	br = cI
	bs = V
	w = eS
	aS = O
	z = eT
	goto f
ag:
	m.StepsLeft = c - 1
	Fn11874(m, b)
	a = m.M
	c = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		i = b
		j = aN
		k = V
		l = W
		n = x
		o = h
		p = f
		q = O
		r = D
		s = g
		t = v
		u = 7
		goto a
	}
	goto ah
ai:
	cJ = 0
	br = aN
	bs = V
	w = cJ
	aS = O
	z = cJ
	goto f
aj:
	cK = *(*int32)(unsafe.Add(a, uint32(b+192)))
	eY = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aO = b + 4
	aP = cK
	bq = 0
	aQ = b + 276
	aR = cK - eY
	goto ak
al:
	m.StepsLeft = c - 1
	Fn11569(m, aO, aQ, aR, 0, 58)
	a = m.M
	c = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		i = b
		j = aO
		k = aP
		l = bq
		n = x
		o = h
		p = f
		q = aQ
		r = aR
		s = g
		t = v
		u = 8
		goto a
	}
	goto am
an:
	cN = aO
	cO = aR
	goto ao
ap:
	e3 = *(*int32)(unsafe.Add(a, uint32(f)))
	bt = 0
	aT = base.B2i32(e3 == 9)
	goto aq
ar:
	if aT != 0 {
		I = bt
		bz = aT
		X = x
		Y = aS
		K = v
		goto h
	}
	cP = b + 96
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	ae = cQ
	P = b + 88
	H = cP
	Q = base.B2i32(cQ == 0)
	goto as
at:
	if Q != 0 {
		aV = ae
		goto g
	}
	if ae&63 != 0 {
		aV = ae
		goto g
	}
	aU = b + 16
	goto au
av:
	m.StepsLeft = c - 1
	Fn11867(m, aU, P)
	a = m.M
	c = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		i = b
		j = aU
		k = P
		l = w
		n = x
		o = h
		p = f
		q = H
		r = z
		s = g
		t = Q
		u = 9
		goto a
	}
	goto aw
ax:
	e9 = *(*int32)(unsafe.Add(a, uint32(b+96)))
	cR = e9
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(H))) = aV + 1
	hG = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(P))) = hG << 1
	aW = x & 65535
	goto aA
aB:
	m.StepsLeft = c - 1
	fc = Fn11875(m, b, 37, aW)
	a = m.M
	c = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		i = b
		j = aW
		k = P
		l = w
		n = x
		o = h
		p = f
		q = H
		r = z
		s = g
		t = Q
		u = 10
		goto a
	}
	aX = fc
	goto aC
aD:
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	ff = base.B2i32(bu == 0)
	if bu == 0 {
		ag = ff
		ah = H
		goto c
	}
	af = bu - 1
	*(*int32)(unsafe.Add(a, uint32(b+96))) = af
	cS = b + 88
	hH = *(*int64)(unsafe.Add(a, uint32(cS)))
	*(*int64)(unsafe.Add(a, uint32(cS))) = int64(uint64(hH) >> 1)
	fg = base.B2i32(af == 0)
	if af == 0 {
		ag = fg
		ah = H
		goto c
	}
	cT = af & 63
	if cT != 0 {
		ag = cT
		ah = H
		goto c
	}
	cU = b + 88
	cV = *(*int32)(unsafe.Add(a, uint32(b+104)))
	hI = *(*int64)(unsafe.Add(a, uint32(cV+int32(uint32(af)>>3)-8)))
	*(*int64)(unsafe.Add(a, uint32(cU))) = hI
	ag = cU
	ah = cV
c:
	fh = *(*int32)(unsafe.Add(a, uint32(f)))
	bv = fh - 15
	switch bv {
	case 0, 4:
	default:
		I = aX
		bz = bv
		X = ag
		Y = ah
		K = Q
		goto h
	}
	bw = bv
	bx = ag
	by = ah
	goto aE
aF:
	m.StepsLeft = c - 1
	Fn11874(m, b)
	a = m.M
	c = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		i = b
		j = aX
		k = bw
		l = w
		n = bx
		o = h
		p = f
		q = by
		r = z
		s = g
		t = Q
		u = 11
		goto a
	}
	goto aG
aH:
	aY = bz
	goto aI
aJ:
	cW = 0
	m.StepsLeft = c - 1
	Fn12053(m, b, g, aY, cW, cW)
	a = m.M
	c = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		i = b
		j = I
		k = aY
		l = w
		n = X
		o = h
		p = f
		q = Y
		r = z
		s = g
		t = K
		u = 12
		goto a
	}
	goto aK
aL:
	fo = *(*int32)(unsafe.Add(a, uint32(b+196)))
	aZ = base.B2i32(fo != 9)
	goto aM
aN:
	cX = fp
	goto aO
aP:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(e == 13) != 0 {
		goto bo
	}
bp:
	fs = m.G1
	if fs == 0 {
		goto bq
	}
	goto aQ
bo:
	m.StepsLeft = c - 1
	Fn11874(m, b)
	a = m.M
	c = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		i = b
		j = I
		k = aZ
		l = w
		n = X
		o = h
		p = f
		q = Y
		r = z
		s = g
		t = K
		u = 13
		goto a
	}
	goto bp
bq:
	cY = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ai = cZ
	bC = X
	bD = cY
	bE = Y
	aj = cY - cZ
	goto aX
aR:
	bA = *(*int32)(unsafe.Add(a, uint32(d)+36))
	fu = *(*int32)(unsafe.Add(a, uint32(b+172)))
	fv = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bB = bA
	a0 = b + 276
	a1 = b + 4
	a2 = bA - fu
	a3 = fv - bA
	goto aS
aT:
	m.StepsLeft = c - 1
	Fn11569(m, a1, a0, a2, a3, 294)
	a = m.M
	c = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		i = b
		j = I
		k = bB
		l = w
		n = a0
		o = h
		p = a1
		q = a2
		r = z
		s = a3
		t = K
		u = 14
		goto a
	}
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(b+184))) = 0
	c0 = b + 188
	c1 = *(*int32)(unsafe.Add(a, uint32(b+192)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c1
	c2 = c1
	c3 = c0
	goto aW
aY:
	m.StepsLeft = c - 1
	Fn12037(m, b, h, 0)
	a = m.M
	c = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		i = b
		j = I
		k = ai
		l = w
		n = bC
		o = h
		p = bD
		q = bE
		r = z
		s = aj
		t = K
		u = 15
		goto a
	}
	goto aZ
a0:
	c4 = b + 28
	fC = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = fC + 1
	*(*int32)(unsafe.Add(a, uint32(c4))) = c5
	bF = *(*int32)(unsafe.Add(a, uint32(b+192)))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = bF - ai
	bG = *(*int32)(unsafe.Add(a, uint32(b+172)))
	c6 = ai - bG
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = c6
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(b+188)))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bF - c7
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c7 - bG
	if w != 0 {
		goto br
	}
	c8 = 0
bs:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = c8
	if w != 0 {
		goto bt
	}
	c9 = 0
bu:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = c9
	fD = *(*int32)(unsafe.Add(a, uint32(b)))
	hJ = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(d))) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = hM
	a4 = fD
	a5 = d + 24
	a6 = d + 16
	a7 = c5
	a8 = d + 8
	bH = bF
	goto a1
br:
	c8 = z - w
	goto bs
bt:
	c9 = w - bG
	goto bu
a2:
	a9 = 0
	fF = m.G1
	if fF == 2 {
		goto bv
	}
	ba = a4
	bI = a7
	bJ = a9
	bK = a5
	bL = a6
	bM = a8
	bN = d
	bO = h
	bP = I
	da = a9
bw:
	fU = m.G1
	if fU == 2 {
		goto bx
	}
	db = a9
by:
	f1 = m.G1
	if f1 == 0 {
		goto bz
	}
	R = da
	dd = a9
bA:
	f2 = m.G1
	if f2 == 0 {
		goto bB
	}
bC:
	f4 = m.G1
	dg = 0
	if base.B2i32(f4 == dg)|base.B2i32(db == dg) != 0 {
		goto bD
	}
	dh = R
bE:
	C = dh
bF:
	f7 = m.G1
	if f7 == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gi = m.G1
	if gi == 1 {
		i = a4
		j = I
		k = a5
		l = a6
		n = a7
		o = h
		p = a8
		q = bH
		r = z
		s = aj
		t = K
		u = 16
		goto a
	}
	bR = di
	goto a3
bv:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 40
	fJ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(E)))
	fL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(E)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(E)+20))
	fP = *(*int32)(unsafe.Add(a, uint32(E)+24))
	fQ = *(*int32)(unsafe.Add(a, uint32(E)+28))
	fR = *(*int32)(unsafe.Add(a, uint32(E)+32))
	fS = *(*int32)(unsafe.Add(a, uint32(E)+36))
	fT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ba = fK
	bI = fT
	bJ = fL
	bK = fM
	bL = fN
	bM = fO
	bN = fP
	bO = fQ
	bP = fR
	da = fS
	goto bw
bH:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = 0
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ba
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = bM
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = bN
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = bO
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = bP
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = R
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 40
	di = 0
	goto i
bx:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	db = f0
	goto by
bz:
	dc = *(*int32)(unsafe.Add(a, uint32(ba)))
	R = dc
	dd = base.B2i32(dc == 0)
	goto bA
bB:
	if dd != 0 {
		goto j
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(R+4)))
	bQ = *(*int32)(unsafe.Add(a, uint32(R+8)))
	de = f3 - bQ
	df = R + bQ
	bb = (-12 - df) & 3
	if uint32(de) < uint32(bb) {
		goto j
	}
	if !(uint32(de-bb) < 48) {
		*(*int32)(unsafe.Add(a, uint32(R+8))) = bb + bQ + 48
		C = bb + (df + 12)
		goto bF
	}
j:
	goto bC
bD:
	m.StepsLeft = c - 1
	f5 = Fn11503(m, ba, 48, 4)
	a = m.M
	c = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		goto bH
	}
	dh = f5
	goto bE
bG:
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = bP
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = bO
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = bI
	*(*uint16)(unsafe.Add(a, uint32(C)+2)) = uint16(bJ)
	f8 = 148
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(f8)
	hN = *(*int64)(unsafe.Add(a, uint32(bN)))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(bM)))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(bL)))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(bK)))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = hQ
	di = C
	goto i
a4:
	m.G0 = d + 80
	m.StepsLeft = c
	return bR
a6:
	dj = 0
	gl = m.G1
	if gl == 2 {
		goto bI
	}
	dk = dj
bJ:
	gt = m.G1
	if gt == 2 {
		goto bK
	}
	dl = dj
bL:
	gA = m.G1
	if gA == 0 {
		goto bM
	}
	b3 = dk
bN:
	gC = m.G1
	dm = 0
	if base.B2i32(gC == dm)|base.B2i32(dl == dm) != 0 {
		goto bO
	}
bP:
	gF = m.G1
	if gF == 0 {
		goto bQ
	}
bR:
	gQ = m.G1
	if gQ == 1 {
		i = bS
		j = bT
		k = bU
		l = bV
		n = bW
		o = bX
		p = bY
		q = bZ
		r = b0
		s = b1
		t = b2
		u = 17
		goto a
	}
	goto a7
bI:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	dk = gs
	goto bJ
bS:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = 0
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	do = 4
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + do
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = b3
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + do
	goto bR
bK:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	dl = gz
	goto bL
bM:
	gB = *(*int32)(unsafe.Add(a, _consts[39]))
	b3 = gB
	goto bN
bO:
	dn = 1
	m.StepsLeft = c - 1
	gD = Fn12575(m, 25392768, 33, dn, b3)
	a = m.M
	c = m.StepsLeft
	gE = m.G1
	if gE == dn {
		goto bS
	}
	goto bP
bQ:
	m.StepsLeft = c - 1
	Fn12422(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	dA = 0
	gT = m.G1
	if gT == 2 {
		goto bT
	}
	dB = dA
bU:
	g0 = m.G1
	if g0 == 2 {
		goto bV
	}
	dC = dA
bW:
	g7 = m.G1
	if g7 == 0 {
		goto bX
	}
	b4 = dB
bY:
	g9 = m.G1
	dD = 0
	if base.B2i32(g9 == dD)|base.B2i32(dC == dD) != 0 {
		goto bZ
	}
b0:
	hc = m.G1
	if hc == 0 {
		goto b1
	}
b2:
	hn = m.G1
	if hn == 1 {
		i = dp
		j = dq
		k = dr
		l = ds
		n = dt
		o = du
		p = dv
		q = dw
		r = dx
		s = dy
		t = dz
		u = 18
		goto a
	}
	goto bb
bT:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	dB = gZ
	goto bU
b3:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = 0
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	dE = 4
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + dE
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = b4
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + dE
	goto b2
bV:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 4
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	dC = g6
	goto bW
bX:
	g8 = m.G0
	Z = g8 - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = 8071
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 25221877
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 25298506
	*(*int32)(unsafe.Add(a, uint32(Z))) = 25341555
	b4 = Z
	goto bY
bZ:
	m.StepsLeft = c - 1
	ha = Fn12569(m, 28474384, 25401602, b4)
	a = m.M
	c = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		goto b3
	}
	goto b0
b1:
	m.StepsLeft = c - 1
	Fn12422(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11989(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, dH, dI, dJ, dK, dL, y, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, b, L, b5, b6, b7, ak, b8, b9, al, am, ca, v, dY int32
	var dZ, d0, d1, d2, d3, d4, e, d5, d6, an, d7, cb, cc, d8, d9, ea int32
	var eb, ao, cd, ec, ed, ap, bc, aq, ar, ee, as, bd, ce, cf, cg, ch int32
	var J, at, d, au, f, g, ef, ci, eg, cj, eh, av, aw, ax, ay, az int32
	var ei, ck, ej, ek, be, el, cl, cm, em, cn, co, cp, cq, bf, cr, bg int32
	var N, D, en, cs, bh, aA, bi, ct, cu, aa, G, aB, S, eo, bj, aC int32
	var bk, ep, cv, eq, er, es, cw, aD, aE, et, cx, bl, eu, ev, ew, cy int32
	var ab, T, x, ex, ey, ez, eA, h, eB, cz, eC, eD, U, eE, aF, eF int32
	var eG, eH, aG, aH, aI, aJ, eI, eJ, bm, cA, cB, O, eK, bn, cC, aK int32
	var ac, eL, aL, aM, eM, cD, eN, cE, cF, cG, ad, V, W, eO, cH, bo int32
	var eP, eQ, eR, cI, eS, eT, aN, eU, eV, eW, cJ, bp, eX, cK, eY, aO int32
	var aP, bq, aQ, aR, eZ, e0, e1, cL, cM, cN, cO, br, bs, w, aS, z int32
	var e2, e3, bt, aT, e4, cP, cQ, ae, P, H, Q, e5, aU, e6, e7, e8 int32
	var e9, cR, aV, fa, aW, fb, fc, fd, aX, fe, bu, ff, af, cS, fg, cT int32
	var cU, cV, ag, ah, fh, bv, bw, bx, by, fi, fj, I, bz, X, Y, K int32
	var fk, aY, fl, cW, fm, fn, fo, aZ, fp, cX, fq, fr, fs, cY, cZ, ft int32
	var bA, fu, fv, bB, a0, a1, a2, a3, fw, fx, fy, c0, c1, c2, c3, ai int32
	var bC, bD, bE, aj, fz, fA, fB, c4, fC, c5, bF, bG, c6, c7, c8, c9 int32
	var fD, a4, a5, a6, a7, a8, bH, fE, a9, fF, fG, fH, fI, fJ, E, fK int32
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, ba, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, da, fU, fV, fW, fX, fY, fZ, f0, db, f1, dc, R, dd, f2 int32
	var f3, bQ, de, df, bb, f4, dg, f5, f6, dh, C, f7, f8, f9, ga, gb int32
	var gc, gd, ge, F, gf, gg, gh, di, gi, bR, gj, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, gk, dj, gl, gm, gn, gp, gq, gr, gs, dk int32
	var gt, gu, gv, gw, gx, gy, gz, dl, gA, gB, b3, gC, dm, dn, gD, gE int32
	var gF, gG, gH, gI, gJ, gK, do, gL, gM, gN, gO, gP, gQ, gR, dp, dq int32
	var dr, ds, dt, du, dv, dw, dx, dy, dz, gS, dA, gT, gU, gV, gW, gX int32
	var gY, gZ, dB, g0, g1, g2, g3, g4, g5, g6, dC, g7, g8, Z, b4, g9 int32
	var dD, ha, hb, hc, hd, he, hf, hg, hh, dE, hi, hj, hk, hl, hm, hn int32
	var ho, i, j, k, l, n, o, p, q, r, s, t, u, hp, hq, hr int32
	var hs, ht, hu, A, hv, hw, hx int32
	var hy, hz, dF, hA, hB, dG, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL int64
	var hM, hN, hO, hP, hQ int64
	_, _, _ = ee, gD, ha
	B = 0
	dH = m.G1
	if dH == 2 {
		goto k
	}
	b = l0
	L = l1
	b5 = B
	b6 = B
	b7 = B
	ak = B
	b8 = B
	b9 = B
	al = B
	am = B
	ca = B
	v = B
l:
	dY = m.G1
	if dY == 2 {
		goto m
	}
	e = B
n:
	d5 = m.G1
	if d5 == 0 {
		goto o
	}
	J = b5
	at = b6
	d = b7
	au = b8
	f = b9
	g = ca
p:
	ef = m.G1
	if ef == 0 {
		goto q
	}
	av = at
	aw = ak
	ax = au
	ay = al
	az = am
r:
	ei = m.G1
	ck = 0
	if base.B2i32(ei == ck)|base.B2i32(e == ck) != 0 {
		goto s
	}
	be = ax
t:
	el = m.G1
	if el == 0 {
		goto u
	}
	cn = J
	co = av
	cp = aw
v:
	cq = cn
	bf = co
	cr = cp
	bg = be
	N = ay
	D = az
w:
	en = m.G1
	if en == 0 {
		goto x
	}
	aa = cq
	G = bf
	aB = cr
	S = bg
y:
	eo = m.G1
	if eo == 0 {
		goto z
	}
	aC = aa
	bk = aB
A:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
C:
	er = m.G1
	if er == 0 {
		goto D
	}
	cw = aC
E:
	aD = cw
	aE = bk
d:
	et = m.G1
	if et == 0 {
		goto F
	}
	bl = aD
G:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
I:
	ew = m.G1
	if ew == 0 {
		goto J
	}
	ab = L
	T = bl
	x = aE
K:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(e == 3) != 0 {
		goto L
	}
M:
	ez = m.G1
	if ez == 0 {
		goto N
	}
	h = S
O:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
	U = G
Q:
	eE = m.G1
	if eE != 0 {
		goto R
	}
	aF = base.B2i32(U == 0)
S:
	eF = m.G1
	if eF == 0 {
		goto T
	}
	aG = aF
	aH = T
	aI = U
	aJ = N
U:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(e == 5) != 0 {
		goto V
	}
W:
	bm = aG
	cA = aH
	cB = aI
	O = aJ
X:
	eK = m.G1
	if eK == 0 {
		goto Y
	}
	ad = bm
	V = cA
	W = cB
Z:
	eO = m.G1
	if eO == 0 {
		goto aa
	}
	bo = ad
ab:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(e == 6) != 0 {
		goto ac
	}
ad:
	eR = m.G1
	if eR == 0 {
		goto ae
	}
	aN = bo
af:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(e == 7) != 0 {
		goto ag
	}
ah:
	eW = m.G1
	if eW == 0 {
		goto ai
	}
	bp = aN
e:
	eX = m.G1
	if eX == 0 {
		goto aj
	}
	aO = bp
	aP = V
	bq = W
	aQ = O
	aR = D
ak:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(e == 8) != 0 {
		goto al
	}
am:
	e1 = m.G1
	if e1 != 0 {
		goto an
	}
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b+184))) = cL
	cM = b + 188
	*(*int32)(unsafe.Add(a, uint32(cM))) = aP
	cN = cM
	cO = cL
ao:
	br = cN
	bs = aP
	w = bq
	aS = aQ
	z = cO
f:
	e2 = m.G1
	if e2 == 0 {
		goto ap
	}
	bt = br
	aT = bs
aq:
	e4 = m.G1
	if e4 == 0 {
		goto ar
	}
	ae = bt
	P = aT
	H = aS
	Q = v
as:
	e5 = m.G1
	if e5 == 0 {
		goto at
	}
	aU = ae
au:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(e == 9) != 0 {
		goto av
	}
aw:
	e8 = m.G1
	if e8 == 0 {
		goto ax
	}
	cR = aU
ay:
	aV = cR
g:
	fa = m.G1
	if fa == 0 {
		goto az
	}
	aW = aV
aA:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(e == 10) != 0 {
		goto aB
	}
	aX = aW
aC:
	fe = m.G1
	if fe == 0 {
		goto aD
	}
	bw = P
	bx = x
	by = H
aE:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(e == 11) != 0 {
		goto aF
	}
aG:
	I = aX
	bz = bw
	X = bx
	Y = by
	K = Q
h:
	fk = m.G1
	if fk != 0 {
		goto aH
	}
	aY = d + 32
aI:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(e == 12) != 0 {
		goto aJ
	}
aK:
	fn = m.G1
	if fn == 0 {
		goto aL
	}
	aZ = aY
aM:
	fp = m.G1
	if aZ != 0 {
		goto aN
	}
	cX = 1
aO:
	if cX != 0 {
		goto aP
	}
aQ:
	ft = m.G1
	if ft == 0 {
		goto aR
	}
	bB = aZ
	a0 = X
	a1 = f
	a2 = Y
	a3 = g
aS:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(e == 14) != 0 {
		goto aT
	}
aU:
	fy = m.G1
	if fy == 0 {
		goto aV
	}
	c2 = a0
	c3 = a1
aW:
	ai = bB
	bC = c2
	bD = c3
	bE = a2
	aj = a3
aX:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(e == 15) != 0 {
		goto aY
	}
aZ:
	fB = m.G1
	if fB == 0 {
		goto a0
	}
	a4 = b
	a5 = ai
	a6 = w
	a7 = bC
	a8 = bD
	bH = bE
a1:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(e == 16) != 0 {
		goto a2
	}
	bR = a4
a3:
	gj = m.G1
	if gj == 0 {
		goto a4
	}
	bS = bR
	bT = I
	bU = a5
	bV = a6
	bW = a7
	bX = h
	bY = a8
	bZ = bH
	b0 = z
	b1 = aj
	b2 = K
a5:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(e == 17) != 0 {
		goto a6
	}
a7:
	gR = m.G1
	if gR == 0 {
		goto a8
	}
	dp = bS
	dq = bT
	dr = bU
	ds = bV
	dt = bW
	du = bX
	dv = bY
	dw = bZ
	dx = b0
	dy = b1
	dz = b2
a9:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(e == 18) != 0 {
		goto ba
	}
bb:
	ho = m.G1
	if ho == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 48
	dL = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(y)))
	dN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(y)+24))
	dS = *(*int32)(unsafe.Add(a, uint32(y)+28))
	dT = *(*int32)(unsafe.Add(a, uint32(y)+32))
	dU = *(*int32)(unsafe.Add(a, uint32(y)+36))
	dV = *(*int32)(unsafe.Add(a, uint32(y)+40))
	dW = *(*int32)(unsafe.Add(a, uint32(y)+44))
	dX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b = dM
	L = dX
	b5 = dN
	b6 = dO
	b7 = dP
	ak = dQ
	b8 = dR
	b9 = dS
	al = dT
	am = dU
	ca = dV
	v = dW
	goto l
a:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = u
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = t
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 48
	m.StepsLeft = c
	return 0
m:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	e = d4
	goto n
o:
	d6 = m.G0
	an = d6 - 80
	m.G0 = an
	d7 = *(*int32)(unsafe.Add(a, uint32(b+204)))
	*(*int32)(unsafe.Add(a, uint32(an)+40)) = d7
	cb = b + 196
	hy = *(*int64)(unsafe.Add(a, uint32(cb)))
	*(*int64)(unsafe.Add(a, uint32(an)+32)) = hy
	cc = b + 380
	d8 = *(*int32)(unsafe.Add(a, uint32(b+212)))
	if d8 == 0 {
		goto bd
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b+200)))
	eb = *(*int32)(unsafe.Add(a, uint32(b+172)))
	ao = ea - eb
	cd = 0
	ec = *(*int32)(unsafe.Add(a, uint32(cc)))
	ed = *(*int32)(unsafe.Add(a, uint32(b+388)))
	ap = cd
	bc = ec - 1
be:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aq = int32(uint32(bc-ap)>>1) + ap
	ar = *(*int32)(unsafe.Add(a, uint32(ed+aq<<2)))
	if ar == ao {
		ce = aq
		goto bf
	}
	ee = base.B2i32(uint32(ar) < uint32(ao))
	if uint32(ar) < uint32(ao) {
		goto bg
	}
	as = ap
bh:
	if uint32(ar) < uint32(ao) {
		goto bi
	}
	bd = aq - 1
bj:
	if uint32(as) <= uint32(bd) {
		ap = as
		bc = bd
		goto be
	}
	ce = as - 1
bf:
	cf = cd + ce
bk:
	cg = *(*int32)(unsafe.Add(a, uint32(b+320)))
	ch = *(*int32)(unsafe.Add(a, uint32(b+324)))
	J = ch
	at = cg
	d = an
	au = base.B2i32(cg == ch-1)
	f = cb
	g = cf
	goto p
bd:
	d9 = *(*int32)(unsafe.Add(a, uint32(cc)))
	cf = d9 - 1
	goto bk
bg:
	as = aq + 1
	goto bh
bi:
	bd = bc
	goto bj
q:
	if au == 0 {
		goto bl
	}
	if 268435456 <= uint32(J) {
		bS = b
		bT = L
		bU = J
		bV = at
		bW = ak
		bX = au
		bY = f
		bZ = al
		b0 = am
		b1 = g
		b2 = v
		goto a5
	}
	cj = b + 316
	eh = *(*int32)(unsafe.Add(a, uint32(cj)))
	av = cj
	aw = eh
	ax = b + 16
	ay = J << 4
	az = J << 3
	goto r
bl:
	ci = b + 316
	eg = *(*int32)(unsafe.Add(a, uint32(ci)))
	cq = ci
	bf = at
	cr = ak
	bg = eg
	N = al
	D = am
	goto w
s:
	m.StepsLeft = c - 1
	ej = Fn11883(m, ax, aw, ay, az, 4)
	a = m.M
	c = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		i = b
		j = L
		k = J
		l = av
		n = aw
		o = ax
		p = f
		q = ay
		r = az
		s = g
		t = v
		u = 0
		goto a
	}
	be = ej
	goto t
u:
	cl = b + 324
	*(*int32)(unsafe.Add(a, uint32(cl))) = J << 1
	*(*int32)(unsafe.Add(a, uint32(av))) = be
	cm = b + 320
	em = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = cm
	co = em
	cp = cl
	goto v
x:
	cs = bf + 1
	*(*int32)(unsafe.Add(a, uint32(b+320))) = cs
	bh = b + 328
	hz = *(*int64)(unsafe.Add(a, uint32(bh)))
	aA = bg + cs<<3
	bi = 0
	*(*uint16)(unsafe.Add(a, uint32(aA)+6)) = uint16(bi)
	*(*int32)(unsafe.Add(a, uint32(aA))) = 21
	*(*uint8)(unsafe.Add(a, uint32(aA)+5)) = uint8(bi)
	dF = 2097152
	*(*uint8)(unsafe.Add(a, uint32(aA)+4)) = uint8(base.B2i32(hz&dF == 0))
	hA = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(bh))) = hA | dF
	ct = b + 72
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aa = cu
	G = b - -64
	aB = base.B2i32(cu == bi)
	S = ct
	goto y
z:
	if aB != 0 {
		aD = aa
		aE = aB
		goto d
	}
	bj = aa & 63
	if bj != 0 {
		aD = aa
		aE = bj
		goto d
	}
	aC = b + 16
	bk = bj
	goto A
B:
	m.StepsLeft = c - 1
	Fn11867(m, aC, G)
	a = m.M
	c = m.StepsLeft
	cv = 1
	eq = m.G1
	if eq == cv {
		i = b
		j = L
		k = aC
		l = G
		n = bk
		o = S
		p = f
		q = N
		r = D
		s = g
		t = v
		u = cv
		goto a
	}
	goto C
D:
	es = *(*int32)(unsafe.Add(a, uint32(b+72)))
	cw = es
	goto E
F:
	cx = aD + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = cx
	hB = *(*int64)(unsafe.Add(a, uint32(G)))
	dG = 1
	*(*int64)(unsafe.Add(a, uint32(G))) = hB<<(uint(dG)%64) | dG
	bl = cx
	goto G
H:
	m.StepsLeft = c - 1
	Fn11874(m, b)
	a = m.M
	c = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		i = b
		j = L
		k = bl
		l = G
		n = aE
		o = S
		p = f
		q = N
		r = D
		s = g
		t = v
		u = 2
		goto a
	}
	goto I
J:
	cy = L + 1
	ab = cy & 65535
	T = d + 72
	x = cy
	goto K
L:
	m.StepsLeft = c - 1
	Fn11914(m, T, b, 8, 5, 59, ab)
	a = m.M
	c = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		i = b
		j = ab
		k = T
		l = G
		n = x
		o = S
		p = f
		q = N
		r = D
		s = g
		t = v
		u = 3
		goto a
	}
	goto M
N:
	eA = *(*int32)(unsafe.Add(a, uint32(d)+72))
	h = eA
	goto O
P:
	cz = 1
	m.StepsLeft = c - 1
	eC = Fn12016(m, b, h, cz)
	a = m.M
	c = m.StepsLeft
	eD = m.G1
	if eD == cz {
		i = b
		j = ab
		k = T
		l = G
		n = x
		o = h
		p = f
		q = N
		r = D
		s = g
		t = v
		u = 4
		goto a
	}
	U = eC
	goto Q
R:
	aF = ab
	goto S
T:
	if aF != 0 {
		bm = aF
		cA = T
		cB = U
		O = N
		goto X
	}
	eG = *(*int32)(unsafe.Add(a, uint32(U+8)))
	eH = *(*int32)(unsafe.Add(a, uint32(U+12)))
	aG = b + 4
	aH = b + 276
	aI = eH
	aJ = eG
	goto U
V:
	m.StepsLeft = c - 1
	Fn11569(m, aG, aH, aJ, aI, 295)
	a = m.M
	c = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		i = b
		j = aG
		k = aH
		l = aI
		n = x
		o = h
		p = f
		q = aJ
		r = D
		s = g
		t = v
		u = 5
		goto a
	}
	goto W
Y:
	bn = b + 72
	cC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if cC == 0 {
		aL = bn
		goto b
	}
	aK = cC - 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = aK
	ac = b - -64
	hC = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = int64(uint64(hC) >> 1)
	if aK == 0 {
		aL = ac
		goto b
	}
	if aK&63 != 0 {
		aL = ac
		goto b
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b+80)))
	hD = *(*int64)(unsafe.Add(a, uint32(eL+int32(uint32(aK)>>3)-8)))
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = hD
	aL = ac
b:
	aM = *(*int32)(unsafe.Add(a, uint32(b+320)))
	if aM == 0 {
		dp = b
		dq = bm
		dr = aL
		ds = aM
		dt = x
		du = h
		dv = f
		dw = O
		dx = D
		dy = g
		dz = v
		goto a9
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b+316)))
	cD = eM + aM<<3
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(cD+4))))
	if eN == 1 {
		goto bm
	}
bn:
	cF = aM - 1
	*(*int32)(unsafe.Add(a, uint32(b+320))) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(b+196)))
	ad = cG - 15
	V = cF
	W = cG
	goto Z
bm:
	cE = b + 328
	hE = *(*int64)(unsafe.Add(a, uint32(cE)))
	hF = int64(*(*uint32)(unsafe.Add(a, uint32(cD))))
	*(*int64)(unsafe.Add(a, uint32(cE))) = hE & base.I64_rotl(int64(-2), hF)
	goto bn
aa:
	switch ad {
	case 0, 4:
		aN = ad
		goto af
	case 1, 2, 3:
		bp = ad
		goto e
	default:
	}
	cH = base.B2i32(W != 87)
	if W != 87 {
		bp = cH
		goto e
	}
	bo = cH
	goto ab
ac:
	m.StepsLeft = c - 1
	Fn11874(m, b)
	a = m.M
	c = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		i = b
		j = bo
		k = V
		l = W
		n = x
		o = h
		p = f
		q = O
		r = D
		s = g
		t = v
		u = 6
		goto a
	}
	goto ad
ae:
	cI = b + 188
	eS = *(*int32)(unsafe.Add(a, uint32(cI)))
	eT = *(*int32)(unsafe.Add(a, uint32(b+192)))
	br = cI
	bs = V
	w = eS
	aS = O
	z = eT
	goto f
ag:
	m.StepsLeft = c - 1
	Fn11874(m, b)
	a = m.M
	c = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		i = b
		j = aN
		k = V
		l = W
		n = x
		o = h
		p = f
		q = O
		r = D
		s = g
		t = v
		u = 7
		goto a
	}
	goto ah
ai:
	cJ = 0
	br = aN
	bs = V
	w = cJ
	aS = O
	z = cJ
	goto f
aj:
	cK = *(*int32)(unsafe.Add(a, uint32(b+192)))
	eY = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aO = b + 4
	aP = cK
	bq = 0
	aQ = b + 276
	aR = cK - eY
	goto ak
al:
	m.StepsLeft = c - 1
	Fn11569(m, aO, aQ, aR, 0, 59)
	a = m.M
	c = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		i = b
		j = aO
		k = aP
		l = bq
		n = x
		o = h
		p = f
		q = aQ
		r = aR
		s = g
		t = v
		u = 8
		goto a
	}
	goto am
an:
	cN = aO
	cO = aR
	goto ao
ap:
	e3 = *(*int32)(unsafe.Add(a, uint32(f)))
	bt = 0
	aT = base.B2i32(e3 == 9)
	goto aq
ar:
	if aT != 0 {
		I = bt
		bz = aT
		X = x
		Y = aS
		K = v
		goto h
	}
	cP = b + 96
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	ae = cQ
	P = b + 88
	H = cP
	Q = base.B2i32(cQ == 0)
	goto as
at:
	if Q != 0 {
		aV = ae
		goto g
	}
	if ae&63 != 0 {
		aV = ae
		goto g
	}
	aU = b + 16
	goto au
av:
	m.StepsLeft = c - 1
	Fn11867(m, aU, P)
	a = m.M
	c = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		i = b
		j = aU
		k = P
		l = w
		n = x
		o = h
		p = f
		q = H
		r = z
		s = g
		t = Q
		u = 9
		goto a
	}
	goto aw
ax:
	e9 = *(*int32)(unsafe.Add(a, uint32(b+96)))
	cR = e9
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(H))) = aV + 1
	hG = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(P))) = hG << 1
	aW = x & 65535
	goto aA
aB:
	m.StepsLeft = c - 1
	fc = Fn11875(m, b, 38, aW)
	a = m.M
	c = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		i = b
		j = aW
		k = P
		l = w
		n = x
		o = h
		p = f
		q = H
		r = z
		s = g
		t = Q
		u = 10
		goto a
	}
	aX = fc
	goto aC
aD:
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	ff = base.B2i32(bu == 0)
	if bu == 0 {
		ag = ff
		ah = H
		goto c
	}
	af = bu - 1
	*(*int32)(unsafe.Add(a, uint32(b+96))) = af
	cS = b + 88
	hH = *(*int64)(unsafe.Add(a, uint32(cS)))
	*(*int64)(unsafe.Add(a, uint32(cS))) = int64(uint64(hH) >> 1)
	fg = base.B2i32(af == 0)
	if af == 0 {
		ag = fg
		ah = H
		goto c
	}
	cT = af & 63
	if cT != 0 {
		ag = cT
		ah = H
		goto c
	}
	cU = b + 88
	cV = *(*int32)(unsafe.Add(a, uint32(b+104)))
	hI = *(*int64)(unsafe.Add(a, uint32(cV+int32(uint32(af)>>3)-8)))
	*(*int64)(unsafe.Add(a, uint32(cU))) = hI
	ag = cU
	ah = cV
c:
	fh = *(*int32)(unsafe.Add(a, uint32(f)))
	bv = fh - 15
	switch bv {
	case 0, 4:
	default:
		I = aX
		bz = bv
		X = ag
		Y = ah
		K = Q
		goto h
	}
	bw = bv
	bx = ag
	by = ah
	goto aE
aF:
	m.StepsLeft = c - 1
	Fn11874(m, b)
	a = m.M
	c = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		i = b
		j = aX
		k = bw
		l = w
		n = bx
		o = h
		p = f
		q = by
		r = z
		s = g
		t = Q
		u = 11
		goto a
	}
	goto aG
aH:
	aY = bz
	goto aI
aJ:
	cW = 0
	m.StepsLeft = c - 1
	Fn12053(m, b, g, aY, cW, cW)
	a = m.M
	c = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		i = b
		j = I
		k = aY
		l = w
		n = X
		o = h
		p = f
		q = Y
		r = z
		s = g
		t = K
		u = 12
		goto a
	}
	goto aK
aL:
	fo = *(*int32)(unsafe.Add(a, uint32(b+196)))
	aZ = base.B2i32(fo != 9)
	goto aM
aN:
	cX = fp
	goto aO
aP:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(e == 13) != 0 {
		goto bo
	}
bp:
	fs = m.G1
	if fs == 0 {
		goto bq
	}
	goto aQ
bo:
	m.StepsLeft = c - 1
	Fn11874(m, b)
	a = m.M
	c = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		i = b
		j = I
		k = aZ
		l = w
		n = X
		o = h
		p = f
		q = Y
		r = z
		s = g
		t = K
		u = 13
		goto a
	}
	goto bp
bq:
	cY = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ai = cZ
	bC = X
	bD = cY
	bE = Y
	aj = cY - cZ
	goto aX
aR:
	bA = *(*int32)(unsafe.Add(a, uint32(d)+36))
	fu = *(*int32)(unsafe.Add(a, uint32(b+172)))
	fv = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bB = bA
	a0 = b + 276
	a1 = b + 4
	a2 = bA - fu
	a3 = fv - bA
	goto aS
aT:
	m.StepsLeft = c - 1
	Fn11569(m, a1, a0, a2, a3, 296)
	a = m.M
	c = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		i = b
		j = I
		k = bB
		l = w
		n = a0
		o = h
		p = a1
		q = a2
		r = z
		s = a3
		t = K
		u = 14
		goto a
	}
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(b+184))) = 0
	c0 = b + 188
	c1 = *(*int32)(unsafe.Add(a, uint32(b+192)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c1
	c2 = c1
	c3 = c0
	goto aW
aY:
	m.StepsLeft = c - 1
	Fn12037(m, b, h, 0)
	a = m.M
	c = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		i = b
		j = I
		k = ai
		l = w
		n = bC
		o = h
		p = bD
		q = bE
		r = z
		s = aj
		t = K
		u = 15
		goto a
	}
	goto aZ
a0:
	c4 = b + 28
	fC = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = fC + 1
	*(*int32)(unsafe.Add(a, uint32(c4))) = c5
	bF = *(*int32)(unsafe.Add(a, uint32(b+192)))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = bF - ai
	bG = *(*int32)(unsafe.Add(a, uint32(b+172)))
	c6 = ai - bG
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = c6
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(b+188)))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bF - c7
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c7 - bG
	if w != 0 {
		goto br
	}
	c8 = 0
bs:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = c8
	if w != 0 {
		goto bt
	}
	c9 = 0
bu:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = c9
	fD = *(*int32)(unsafe.Add(a, uint32(b)))
	hJ = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(d))) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = hM
	a4 = fD
	a5 = d + 24
	a6 = d + 16
	a7 = c5
	a8 = d + 8
	bH = bF
	goto a1
br:
	c8 = z - w
	goto bs
bt:
	c9 = w - bG
	goto bu
a2:
	a9 = 0
	fF = m.G1
	if fF == 2 {
		goto bv
	}
	ba = a4
	bI = a7
	bJ = a9
	bK = a5
	bL = a6
	bM = a8
	bN = d
	bO = h
	bP = I
	da = a9
bw:
	fU = m.G1
	if fU == 2 {
		goto bx
	}
	db = a9
by:
	f1 = m.G1
	if f1 == 0 {
		goto bz
	}
	R = da
	dd = a9
bA:
	f2 = m.G1
	if f2 == 0 {
		goto bB
	}
bC:
	f4 = m.G1
	dg = 0
	if base.B2i32(f4 == dg)|base.B2i32(db == dg) != 0 {
		goto bD
	}
	dh = R
bE:
	C = dh
bF:
	f7 = m.G1
	if f7 == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gi = m.G1
	if gi == 1 {
		i = a4
		j = I
		k = a5
		l = a6
		n = a7
		o = h
		p = a8
		q = bH
		r = z
		s = aj
		t = K
		u = 16
		goto a
	}
	bR = di
	goto a3
bv:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 40
	fJ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(E)))
	fL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(E)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(E)+20))
	fP = *(*int32)(unsafe.Add(a, uint32(E)+24))
	fQ = *(*int32)(unsafe.Add(a, uint32(E)+28))
	fR = *(*int32)(unsafe.Add(a, uint32(E)+32))
	fS = *(*int32)(unsafe.Add(a, uint32(E)+36))
	fT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ba = fK
	bI = fT
	bJ = fL
	bK = fM
	bL = fN
	bM = fO
	bN = fP
	bO = fQ
	bP = fR
	da = fS
	goto bw
bH:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = 0
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ba
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = bM
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = bN
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = bO
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = bP
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = R
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 40
	di = 0
	goto i
bx:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	db = f0
	goto by
bz:
	dc = *(*int32)(unsafe.Add(a, uint32(ba)))
	R = dc
	dd = base.B2i32(dc == 0)
	goto bA
bB:
	if dd != 0 {
		goto j
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(R+4)))
	bQ = *(*int32)(unsafe.Add(a, uint32(R+8)))
	de = f3 - bQ
	df = R + bQ
	bb = (-12 - df) & 3
	if uint32(de) < uint32(bb) {
		goto j
	}
	if !(uint32(de-bb) < 48) {
		*(*int32)(unsafe.Add(a, uint32(R+8))) = bb + bQ + 48
		C = bb + (df + 12)
		goto bF
	}
j:
	goto bC
bD:
	m.StepsLeft = c - 1
	f5 = Fn11503(m, ba, 48, 4)
	a = m.M
	c = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		goto bH
	}
	dh = f5
	goto bE
bG:
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = bP
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = bO
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = bI
	*(*uint16)(unsafe.Add(a, uint32(C)+2)) = uint16(bJ)
	f8 = 150
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(f8)
	hN = *(*int64)(unsafe.Add(a, uint32(bN)))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(bM)))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(bL)))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(bK)))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = hQ
	di = C
	goto i
a4:
	m.G0 = d + 80
	m.StepsLeft = c
	return bR
a6:
	dj = 0
	gl = m.G1
	if gl == 2 {
		goto bI
	}
	dk = dj
bJ:
	gt = m.G1
	if gt == 2 {
		goto bK
	}
	dl = dj
bL:
	gA = m.G1
	if gA == 0 {
		goto bM
	}
	b3 = dk
bN:
	gC = m.G1
	dm = 0
	if base.B2i32(gC == dm)|base.B2i32(dl == dm) != 0 {
		goto bO
	}
bP:
	gF = m.G1
	if gF == 0 {
		goto bQ
	}
bR:
	gQ = m.G1
	if gQ == 1 {
		i = bS
		j = bT
		k = bU
		l = bV
		n = bW
		o = bX
		p = bY
		q = bZ
		r = b0
		s = b1
		t = b2
		u = 17
		goto a
	}
	goto a7
bI:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	dk = gs
	goto bJ
bS:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = 0
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	do = 4
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + do
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = b3
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + do
	goto bR
bK:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	dl = gz
	goto bL
bM:
	gB = *(*int32)(unsafe.Add(a, _consts[39]))
	b3 = gB
	goto bN
bO:
	dn = 1
	m.StepsLeft = c - 1
	gD = Fn12575(m, 25392768, 33, dn, b3)
	a = m.M
	c = m.StepsLeft
	gE = m.G1
	if gE == dn {
		goto bS
	}
	goto bP
bQ:
	m.StepsLeft = c - 1
	Fn12422(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	dA = 0
	gT = m.G1
	if gT == 2 {
		goto bT
	}
	dB = dA
bU:
	g0 = m.G1
	if g0 == 2 {
		goto bV
	}
	dC = dA
bW:
	g7 = m.G1
	if g7 == 0 {
		goto bX
	}
	b4 = dB
bY:
	g9 = m.G1
	dD = 0
	if base.B2i32(g9 == dD)|base.B2i32(dC == dD) != 0 {
		goto bZ
	}
b0:
	hc = m.G1
	if hc == 0 {
		goto b1
	}
b2:
	hn = m.G1
	if hn == 1 {
		i = dp
		j = dq
		k = dr
		l = ds
		n = dt
		o = du
		p = dv
		q = dw
		r = dx
		s = dy
		t = dz
		u = 18
		goto a
	}
	goto bb
bT:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	dB = gZ
	goto bU
b3:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = 0
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	dE = 4
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + dE
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = b4
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + dE
	goto b2
bV:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 4
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	dC = g6
	goto bW
bX:
	g8 = m.G0
	Z = g8 - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = 8071
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 25221877
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 25298506
	*(*int32)(unsafe.Add(a, uint32(Z))) = 25341555
	b4 = Z
	goto bY
bZ:
	m.StepsLeft = c - 1
	ha = Fn12569(m, 28474384, 25401602, b4)
	a = m.M
	c = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		goto b3
	}
	goto b0
b1:
	m.StepsLeft = c - 1
	Fn12422(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, en, eo, ep, eq, er, D, es, et, eu, ev, ew, ex, ey, ez, H int32
	var c, E, bk, cn, co, bl, n, eA, eB, eC, eD, eE, eF, eG, e, eH int32
	var eI, cp, eJ, d, r, eK, cq, eL, eM, p, eN, eO, o, eP, eQ, cr int32
	var cs, eR, ct, eS, eT, O, eU, eV, eW, cu, eX, y, eY, eZ, cv, e0 int32
	var e1, cw, B, e2, ap, e3, aq, e4, cx, ar, e5, bm, P, cy, cz, cA int32
	var cB, bn, cC, cD, cE, bo, cF, cG, e6, V, cH, cI, e7, e8, as, e9 int32
	var cJ, cK, bp, fa, fb, fc, bq, fd, br, fe, ff, cL, fg, W, fh, fi int32
	var bs, fj, bt, fk, fl, fm, fn, fo, cM, fp, fq, cN, cO, fr, fs, ft int32
	var fu, fv, fw, fx, cP, fy, fz, at, cQ, cR, fA, cS, fB, fC, bu, bv int32
	var fD, cT, fE, fF, fG, fH, fI, fJ, fK, fL, cU, fM, fN, fO, cV, fP int32
	var z, fQ, cW, au, av, fR, cX, cY, bw, Q, bx, X, cZ, by, c0, c1 int32
	var aw, ax, c2, c3, fS, Y, fT, fU, fV, ay, fW, bz, fX, fY, fZ, f0 int32
	var f1, az, f2, f3, f4, f5, bA, Z, c4, c5, f6, f7, f8, f9, ga, gb int32
	var gc, bB, gd, ge, c6, gf, aa, bC, gg, c7, gh, gi, bD, gj, aA, gk int32
	var bE, gl, gm, c8, gn, c9, da, gp, gq, gr, gs, gt, gu, aB, gv, gw int32
	var gx, db, gy, aC, gz, gA, gB, gC, gD, gE, gF, gG, bF, gH, gI, gJ int32
	var gK, gL, gM, gN, gO, dc, gP, gQ, gR, gS, gT, gU, gV, dd, gW, gX int32
	var gY, gZ, g0, g1, g2, bG, g3, de, df, bH, R, bI, ab, dg, bJ, dh int32
	var di, aD, aE, dj, dk, g4, dl, g5, dm, g6, aF, aG, g7, g8, g9, aH int32
	var aI, ha, hb, hc, bK, s, dn, I, hd, he, aJ, hf, hg, bL, hh, hi int32
	var hj, bM, hk, hl, ac, hm, hn, bN, ho, bO, hp, hq, hr, hs, ht, do int32
	var hu, hv, dp, dq, hw, hx, hy, hz, hA, hB, hC, dr, hD, hE, aK, ds int32
	var dt, hF, du, hG, hH, bP, bQ, hI, dv, hJ, hK, hL, hM, hN, hO, hP int32
	var hQ, dw, hR, hS, hT, dx, hU, dy, hV, aL, bR, hW, dz, dA, dB, F int32
	var dC, ad, aM, dD, dE, hX, dF, aN, ae, af, hY, hZ, aO, aP, h0, h1 int32
	var h2, dG, dH, h3, dI, J, K, h4, dJ, dK, bS, h5, bT, t, dL, q int32
	var u, v, h6, h7, h8, h9, ia, ib, w, ic, aQ, id, ie, ag, ig, ih int32
	var ii, S, ij, bU, ik, il, im, in, io, aR, ip, iq, ir, is, bV, aS int32
	var dM, dN, it, iu, iv, iw, ix, iy, iz, dO, iA, iB, bW, dP, bX, bY int32
	var iC, dQ, dR, iD, iE, dS, iF, iG, iH, iI, iJ, iK, iL, aT, iM, iN int32
	var iO, dT, iP, bZ, iQ, aU, iR, iS, ah, iT, iU, iV, T, iW, dU, iX int32
	var iY, aV, iZ, dV, b0, i0, ai, i1, i2, i3, i4, i5, i6, i7, L, i8 int32
	var i9, ja, jb, jc, jd, je, jf, dW, jg, jh, dX, b1, ji, b2, dY, b3 int32
	var b4, jj, dZ, jk, d0, aj, jl, jm, jn, jo, jp, d1, jq, jr, js, jt int32
	var ju, b5, jv, aW, jw, jx, jy, jz, b6, b7, jA, jB, d2, x, jC, d3 int32
	var jD, d4, d5, d6, d7, b8, jE, jF, jG, U, jH, jI, jJ, jK, jL, jM int32
	var jN, jO, aX, aY, jP, jQ, jR, b9, d8, ca, jS, jT, aZ, a0, jU, jV int32
	var jW, d9, ea, eb, ec, ed, ee, jX, jY, a1, A, a2, ak, al, am, jZ int32
	var j0, ef, an, a3, j1, eg, cb, j2, eh, cc, cd, a4, j3, j4, j5, ei int32
	var ce, cf, cg, ch, ci, j6, j7, a5, a6, j8, j9, ka, cj, a7, a8, a9 int32
	var ba, bb, kb, kc, bc, kd, ke, kf, bd, C, be, bf, bg, bh, kg, kh int32
	var ej, ao, bi, ki, ek, ck, kj, el, em, bj, cl, kk, kl, km, cm, kn int32
	var ko, kp, f, g, h, i, j, k, l, kq, kr, ks, kt, ku, kv, G int32
	var kw, kx, ky int32
	N = 0
	en = m.G1
	if en == 2 {
		goto C
	}
	H = l0
	c = l1
	E = l2
	bk = N
	cn = N
	co = N
	bl = N
	n = N
D:
	eA = m.G1
	if eA == 2 {
		goto E
	}
	e = N
F:
	eH = m.G1
	if eH == 0 {
		goto G
	}
	d = cn
	r = co
H:
	eK = m.G1
	cq = 0
	if base.B2i32(eK == cq)|base.B2i32(e == cq) != 0 {
		goto I
	}
	p = bk
J:
	eN = m.G1
	if eN == 0 {
		goto K
	}
	o = bl
L:
	eP = m.G1
	if eP == 0 {
		goto M
	}
	O = E
N:
	eU = m.G1
	if eU == 0 {
		goto O
	}
P:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(e == 1) != 0 {
		goto Q
	}
	y = O
R:
	eY = m.G1
	if eY == 0 {
		goto S
	}
	cI = y
T:
	e7 = m.G1
	if e7 == 0 {
		goto U
	}
	as = cI
V:
	e9 = m.G1
	if e9 == 0 {
		goto W
	}
	bp = H
X:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(e == 2) != 0 {
		goto Y
	}
	bq = bp
Z:
	fd = m.G1
	if fd == 0 {
		goto aa
	}
	br = bq
ab:
	fe = m.G1
	if fe == 0 {
		goto ac
	}
	W = as
ad:
	fh = m.G1
	if fh == 0 {
		goto ae
	}
	bs = br
af:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(e == 3) != 0 {
		goto ag
	}
	z = W
ah:
	fQ = m.G1
	if fQ == 0 {
		goto ai
	}
	au = bs
	av = p
aj:
	fR = m.G1
	if fR == 0 {
		goto ak
	}
	Y = av
al:
	fT = m.G1
	if fT == 0 {
		goto am
	}
	ay = au
an:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(e == 4) != 0 {
		goto ao
	}
	aC = ay
ap:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(e == 5) != 0 {
		goto aq
	}
ar:
	g2 = m.G1
	if g2 == 0 {
		goto as
	}
	bG = aC
at:
	g3 = m.G1
	if g3 == 0 {
		goto au
	}
	aF = bG
	aG = Y
p:
	g7 = m.G1
	if g7 == 0 {
		goto av
	}
	aH = aF
	aI = c
aw:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(e == 6) != 0 {
		goto ax
	}
ay:
	hc = m.G1
	if hc == 0 {
		goto az
	}
	bK = aH
	s = aI
	dn = z
	I = aG
aA:
	hd = m.G1
	if hd == 0 {
		goto aB
	}
	aJ = dn
aC:
	hf = m.G1
	if hf == 0 {
		goto aD
	}
	bL = bK
aE:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(e == 7) != 0 {
		goto aF
	}
aG:
	hj = m.G1
	if hj == 0 {
		goto a
	}
	bM = bL
aH:
	hk = m.G1
	if hk == 0 {
		goto aI
	}
	ac = aJ
aJ:
	hm = m.G1
	if hm == 0 {
		goto aK
	}
	bN = bM
aL:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(e == 8) != 0 {
		goto aM
	}
	dy = ac
aN:
	hV = m.G1
	if hV == 0 {
		goto aO
	}
	dz = bN
	dA = s
	dB = I
aP:
	F = dz
	dC = dA
	ad = dy
	aM = dB
	dD = o
	dE = n
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hX = m.G1
	if hX == 0 {
		goto aR
	}
	aN = dC
	ae = dD
	af = dE
aS:
	hY = m.G1
	if hY == 0 {
		goto aT
	}
	aO = F
	aP = aN
aU:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(e == 9) != 0 {
		goto aV
	}
aW:
	h2 = m.G1
	if h2 == 0 {
		goto aX
	}
	dG = aO
	dH = aP
aY:
	h3 = m.G1
	if h3 != 0 {
		goto aZ
	}
	dI = 2
a0:
	J = dG
	K = dI
c:
	h4 = m.G1
	if h4 == 0 {
		goto a1
	}
	bT = J
	t = K
	dL = ad
	q = aM
	u = ae
	v = af
a2:
	h6 = m.G1
	if h6 == 0 {
		goto a3
	}
	w = dL
a4:
	ic = m.G1
	if ic == 0 {
		goto a5
	}
	aQ = bT
a6:
	id = m.G1
	if id == 0 {
		goto a7
	}
	ag = aQ
a8:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(e == 10) != 0 {
		goto a9
	}
	S = t
ba:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(e == 11) != 0 {
		goto bb
	}
	bZ = ag
bc:
	iQ = m.G1
	if iQ != 0 {
		goto bd
	}
	aU = base.B2i32(bZ == 0)
be:
	iR = m.G1
	if iR == 0 {
		goto bf
	}
	ah = aU
bg:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(e == 12) != 0 {
		goto bh
	}
	T = S
bi:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(e == 13) != 0 {
		goto bj
	}
	aV = ah
bk:
	iZ = m.G1
	if iZ == 0 {
		goto bl
	}
	b0 = aV
bm:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(e == 14) != 0 {
		goto bn
	}
	aW = T
bo:
	jw = m.G1
	if jw == 0 {
		goto bp
	}
	b6 = b0
	b7 = aW
q:
	jA = m.G1
	if jA == 0 {
		goto bq
	}
	d2 = b6
	x = b7
br:
	jC = m.G1
	if jC == 0 {
		goto bs
	}
	b8 = d2
bt:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(e == 15) != 0 {
		goto bu
	}
	U = w
bv:
	jH = m.G1
	if jH == 0 {
		goto bw
	}
	aX = b8
	aY = x
bx:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(e == 16) != 0 {
		goto by
	}
bz:
	jR = m.G1
	if jR == 0 {
		goto bA
	}
	b9 = aX
	d8 = aY
	ca = U
bB:
	jS = m.G1
	if jS == 0 {
		goto bC
	}
	aZ = b9
	a0 = d8
bD:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(e == 17) != 0 {
		goto bE
	}
bF:
	jW = m.G1
	if jW == 0 {
		goto bG
	}
	d9 = aZ
	ea = a0
	eb = ca
	ec = q
	ed = u
	ee = v
bH:
	jX = m.G1
	if jX == 0 {
		goto bI
	}
	a1 = d9
	A = ea
	a2 = eb
	ak = ec
	al = ed
	am = ee
i:
	jZ = m.G1
	if jZ == 0 {
		goto bJ
	}
	cd = a1
	a4 = a2
bK:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(e == 18) != 0 {
		goto bL
	}
bM:
	j5 = m.G1
	if j5 == 0 {
		goto bN
	}
	ei = cd
	ce = A
	cf = a4
	cg = ak
	ch = al
	ci = am
bO:
	j6 = m.G1
	if j6 == 0 {
		goto bP
	}
	a5 = ei
	a6 = ce
bQ:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(e == 19) != 0 {
		goto bR
	}
bS:
	ka = m.G1
	if ka == 0 {
		goto bT
	}
	cj = a5
	a7 = a6
	a8 = cf
	a9 = cg
	ba = ch
	bb = ci
r:
	kb = m.G1
	if kb == 0 {
		goto bU
	}
	bc = cj
bV:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(e == 20) != 0 {
		goto bW
	}
bX:
	kf = m.G1
	if kf == 0 {
		goto bY
	}
	bd = bc
	C = a7
	be = a8
	bf = a9
	bg = ba
	bh = bb
j:
	kg = m.G1
	if kg == 0 {
		goto bZ
	}
	bj = bd
	cl = be
b0:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(e == 21) != 0 {
		goto b1
	}
b2:
	km = m.G1
	if km == 0 {
		goto b3
	}
	cm = bj
s:
	kn = m.G1
	if kn == 0 {
		goto b4
	}
a:
	kp = m.G1
	if kp == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 32
	er = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(D)))
	et = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ew = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ex = *(*int32)(unsafe.Add(a, uint32(D)+24))
	ey = *(*int32)(unsafe.Add(a, uint32(D)+28))
	ez = *(*int32)(unsafe.Add(a, uint32(D)+4))
	H = es
	c = ez
	E = et
	bk = eu
	cn = ev
	co = ew
	bl = ex
	n = ey
	goto D
b:
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = l
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 4
	kv = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = k
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 32
	m.StepsLeft = b
	return 0
E:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	e = eG
	goto F
G:
	eI = m.G0
	cp = eI - 112
	m.G0 = cp
	eJ = *(*int32)(unsafe.Add(a, uint32(E)))
	d = eJ
	r = cp
	goto H
I:
	m.StepsLeft = b - 1
	eL = Fn9874(m, H)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		f = H
		g = c
		h = E
		i = bk
		j = bl
		k = n
		l = 0
		goto b
	}
	p = eL
	goto J
K:
	eO = *(*int32)(unsafe.Add(a, _consts[56]))
	o = base.B2i32(eO != p)
	goto L
M:
	if o != 0 {
		eT = *(*int32)(unsafe.Add(a, _consts[57]))
		O = base.B2i32(p != eT)
		goto N
	}
	if c == 2 {
		goto a
	}
	eQ = base.B2i32(c == 0)
	if c == 0 {
		a1 = eQ
		A = c
		a2 = E
		ak = p
		al = o
		am = n
		goto i
	}
	cr = c & 3
	if cr != 0 {
		a1 = cr
		A = c
		a2 = E
		ak = p
		al = o
		am = n
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	eR = base.B2i32(cs&31 != 5)
	if cs&31 != 5 {
		a1 = eR
		A = c
		a2 = E
		ak = p
		al = o
		am = n
		goto i
	}
	ct = E + 8
	eS = *(*int32)(unsafe.Add(a, uint32(ct)))
	if eS != 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = c
	goto a
O:
	if O != 0 {
		cI = O
		goto T
	}
	switch c {
	case 0:
		d9 = H
		ea = c
		eb = O
		ec = p
		ed = o
		ee = n
		goto bH
	default:
	case 2:
		goto a
	}
	goto P
Q:
	m.StepsLeft = b - 1
	eW = Fn4508(m, c)
	a = m.M
	b = m.StepsLeft
	cu = 1
	eX = m.G1
	if eX == cu {
		f = H
		g = c
		h = O
		i = p
		j = o
		k = n
		l = cu
		goto b
	}
	y = eW
	goto R
S:
	eZ = base.B2i32(y == 0)
	if y == 0 {
		ei = eZ
		ce = c
		cf = y
		cg = p
		ch = o
		ci = n
		goto bO
	}
	cv = *(*int32)(unsafe.Add(a, uint32(y+12)))
	e0 = base.B2i32(cv != 1)
	if cv != 1 {
		cj = e0
		a7 = c
		a8 = y
		a9 = p
		ba = o
		bb = n
		goto r
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(y+71))))
	cw = e1 & 1
	if cw != 0 {
		cj = cw
		a7 = c
		a8 = y
		a9 = p
		ba = o
		bb = n
		goto r
	}
	B = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if B&3 == 0 {
		P = B
		goto d
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if e2 == 0 {
		goto b6
	}
	ap = B + 1
	if ap&3 == 0 {
		P = ap
		goto d
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if e3 == 0 {
		V = ap
		goto e
	}
	aq = B + 2
	if aq&3 == 0 {
		P = aq
		goto d
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if e4 == 0 {
		V = aq
		goto e
	}
	cx = 3
	ar = B + cx
	if ar&cx == 0 {
		P = ar
		goto d
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if e5 == 0 {
		V = ar
		goto e
	}
	bm = B + 4
	if bm&3 != 0 {
		V = bm
		goto e
	}
	P = bm
d:
	cy = P - 5
	cz = P - 4
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = 4
	cB = cy + cA
	bn = cz + cA
	cC = *(*int32)(unsafe.Add(a, uint32(bn)))
	cD = -2139062144
	if (16843008-cC|cC)&cD == cD {
		cy = cB
		cz = bn
		goto b7
	}
	cE = cB
	bo = bn
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = 1
	cG = cE + cF
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if e6 != 0 {
		cE = cG
		bo = bo + cF
		goto b8
	}
	V = cG
e:
	cH = V - B
b9:
	m.StepsLeft = b - 1
	Fn12176(m, d+20, B, cH)
	a = m.M
	b = m.StepsLeft
	goto a
b6:
	cH = 0
	goto b9
U:
	e8 = *(*int32)(unsafe.Add(a, _consts[58]))
	as = base.B2i32(p != e8)
	goto V
W:
	if as != 0 {
		br = H
		goto ab
	}
	if c == 2 {
		goto a
	}
	cJ = 0
	cK = base.B2i32(c&1 == cJ)
	if cK != cJ {
		bp = cK
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d+16))) = c >> 1
	goto a
Y:
	m.StepsLeft = b - 1
	fb = Fn7346(m, c)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		f = bp
		g = c
		h = as
		i = p
		j = o
		k = n
		l = 2
		goto b
	}
	bq = fb
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = bq
	goto a
ac:
	ff = *(*int32)(unsafe.Add(a, _consts[59]))
	if ff != p {
		fg = *(*int32)(unsafe.Add(a, _consts[60]))
		W = base.B2i32(p != fg)
		goto ad
	}
	if c == 2 {
		goto a
	}
	if c&-3 != 0 {
		goto ca
	}
	cL = -1
cb:
	*(*uint8)(unsafe.Add(a, uint32(d+45))) = uint8(cL)
	goto a
ca:
	cL = 1
	goto cb
ae:
	if W != 0 {
		bK = br
		s = c
		dn = W
		I = p
		goto aA
	}
	fi = base.B2i32(c == 2)
	if c == 2 {
		goto a
	}
	bs = fi
	goto af
ag:
	bt = 0
	fk = m.G1
	if fk == 2 {
		goto cc
	}
	cN = bt
	cO = bt
cd:
	fr = m.G1
	if fr == 2 {
		goto ce
	}
	cP = bt
cf:
	fy = m.G1
	if fy == 0 {
		goto cg
	}
	bu = cN
	bv = cO
ch:
	fD = m.G1
	cT = 0
	if base.B2i32(fD == cT)|base.B2i32(cP == cT) != 0 {
		goto ci
	}
cj:
	fF = m.G1
	if fF == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	fP = m.G1
	if fP == 1 {
		f = bs
		g = c
		h = W
		i = p
		j = o
		k = n
		l = 3
		goto b
	}
	z = cV
	goto ah
cc:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 8
	fo = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(cM)))
	fq = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	cN = fq
	cO = fp
	goto cd
cl:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = 0
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = bv
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = bu
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 8
	cV = 0
	goto t
ce:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	cP = fx
	goto cf
cg:
	fz = m.G0
	at = fz - 16
	m.G0 = at
	if c == 0 {
		goto k
	}
	if c&3 != 0 {
		goto k
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if cQ&31 != 5 {
		goto k
	}
	cR = c + 16
	if cQ&8192 != 0 {
		goto cm
	}
	cS = cR
cn:
	m.G0 = at + 16
	cV = cS
	goto t
k:
	fB = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	fC = Fn7518(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(at))) = fC
	bu = fB
	bv = at
	goto ch
cm:
	fA = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = fA
	goto cn
ci:
	m.StepsLeft = b - 1
	Fn4979(m, bu, 25355994, bv)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		goto cl
	}
	goto cj
ck:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	cW = *(*int32)(unsafe.Add(a, uint32(c+12)))
	au = cW
	av = base.B2i32(cW != 7)
	goto aj
ak:
	if av != 0 {
		aF = au
		aG = av
		goto p
	}
	cX = 25178707
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cY == 0 {
		goto co
	}
	bw = z + 1
	Q = cX
	bx = 6
	X = cY
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if X != cZ {
		aw = Q
		ax = X
		goto l
	}
	if cZ == 0 {
		aw = Q
		ax = X
		goto l
	}
	if bx == 0 {
		aw = Q
		ax = X
		goto l
	}
	by = 1
	c0 = Q + by
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if c1 != 0 {
		bw = bw + by
		Q = c0
		bx = bx - by
		X = c1
		goto cp
	}
	aw = c0
	ax = 0
l:
	c2 = aw
	c3 = ax
cq:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	Y = c3 - fS
	goto al
co:
	c2 = cX
	c3 = 0
	goto cq
am:
	if Y != 0 {
		bG = au
		goto at
	}
	m.StepsLeft = b - 1
	fU = Fn11771(m, 27869108, 3, d+40)
	a = m.M
	b = m.StepsLeft
	if fU != 0 {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, _consts[61]))
	ay = fV
	goto an
ao:
	bz = 0
	fX = m.G1
	if fX == 2 {
		goto cr
	}
	bA = ay
	Z = 27869108
	c4 = bz
	c5 = bz
cs:
	f6 = m.G1
	if f6 == 2 {
		goto ct
	}
	bB = bz
cu:
	gd = m.G1
	if gd == 0 {
		goto cv
	}
	aa = c4
	bC = c5
cw:
	gg = m.G1
	c7 = 0
	if base.B2i32(gg == c7)|base.B2i32(bB == c7) != 0 {
		goto cx
	}
	bD = Z
cy:
	gj = m.G1
	if gj == 0 {
		goto cz
	}
	aA = bD
cA:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(bB == 1) != 0 {
		goto cB
	}
	c8 = aA
cC:
	gn = m.G1
	if gn == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	gy = m.G1
	if gy == 1 {
		f = ay
		g = c
		h = z
		i = Y
		j = o
		k = n
		l = 4
		goto b
	}
	aC = db
	goto ap
cr:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 16
	f1 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(az)))
	f3 = *(*int32)(unsafe.Add(a, uint32(az)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	bA = f2
	Z = f5
	c4 = f3
	c5 = f4
	goto cs
v:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = da
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bA
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bC
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 16
	db = 0
	goto u
ct:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	bB = gc
	goto cu
cv:
	ge = m.G0
	c6 = ge - 16
	m.G0 = c6
	m.StepsLeft = b - 1
	gf = Fn12614(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = c6
	bC = gf
	goto cw
cx:
	m.StepsLeft = b - 1
	gh = Fn9434(m, Z, bC)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		c9 = Z
		da = 0
		goto v
	}
	bD = gh
	goto cy
cz:
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bD
	aA = aa + 12
	goto cA
cB:
	bE = 1
	m.StepsLeft = b - 1
	gl = Fn7552(m, bE, aA, bA)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == bE {
		c9 = aA
		da = bE
		goto v
	}
	c8 = gl
	goto cC
cD:
	m.G0 = aa + 16
	db = c8
	goto u
aq:
	gA = m.G1
	if gA == 2 {
		goto cE
	}
	bF = aC
cF:
	gH = m.G1
	gI = m.G1
	if gI == 2 {
		goto cG
	}
	dc = 0
cH:
	if base.B2i32(gH == 0)|base.B2i32(dc == 0) != 0 {
		goto cI
	}
cJ:
	gQ = m.G1
	if gQ == 0 {
		goto cK
	}
cL:
	g1 = m.G1
	if g1 == 1 {
		f = aC
		g = c
		h = z
		i = Y
		j = o
		k = n
		l = 5
		goto b
	}
	goto ar
cE:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 4
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	bF = gG
	goto cF
cM:
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = 0
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	dd = 4
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + dd
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = bF
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + dd
	goto cL
cG:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 4
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	dc = gO
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn5174(m, bF, 6, 10)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		goto cM
	}
	goto cJ
cK:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	de = 25175740
	df = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if df == 0 {
		goto cN
	}
	bH = z + 1
	R = de
	bI = 6
	ab = df
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if ab != dg {
		aD = R
		aE = ab
		goto m
	}
	if dg == 0 {
		aD = R
		aE = ab
		goto m
	}
	if bI == 0 {
		aD = R
		aE = ab
		goto m
	}
	bJ = 1
	dh = R + bJ
	di = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if di != 0 {
		bH = bH + bJ
		R = dh
		bI = bI - bJ
		ab = di
		goto cO
	}
	aD = dh
	aE = 0
m:
	dj = aD
	dk = aE
cP:
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	dl = dk - g4
	if dl != 0 {
		aF = bG
		aG = dl
		goto p
	}
	m.StepsLeft = b - 1
	g5 = Fn11772(m, d, 27869108, 3)
	a = m.M
	b = m.StepsLeft
	if g5 == 0 {
		goto cQ
	}
w:
	goto a
cN:
	dj = de
	dk = 0
	goto cP
cQ:
	dm = int32(*(*int8)(unsafe.Add(a, _consts[62])))
	if 51 <= dm {
		goto cR
	}
cS:
	m.StepsLeft = b - 1
	Fn11774(m, d)
	a = m.M
	b = m.StepsLeft
	goto w
x:
	m.StepsLeft = b - 1
	Fn11775(m, d)
	a = m.M
	b = m.StepsLeft
	goto w
cR:
	if dm != 51 {
		goto x
	}
	g6 = int32(*(*int8)(unsafe.Add(a, _consts[63])))
	if 50 < g6 {
		goto x
	}
	goto cS
av:
	m.StepsLeft = b - 1
	g8 = Fn11771(m, z, aF, d+40)
	a = m.M
	b = m.StepsLeft
	if g8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = c
	g9 = *(*int32)(unsafe.Add(a, _consts[5]))
	aH = g9
	aI = r + 32
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4979(m, aH, 25386559, aI)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		f = aH
		g = aI
		h = z
		i = aG
		j = o
		k = n
		l = 6
		goto b
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	he = *(*int32)(unsafe.Add(a, _consts[64]))
	aJ = base.B2i32(I != he)
	goto aC
aD:
	if aJ != 0 {
		bM = bK
		goto aH
	}
	hg = base.B2i32(s == 2)
	if s == 2 {
		goto a
	}
	bL = hg
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn12237(m, d, s)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		f = bL
		g = s
		h = aJ
		i = I
		j = o
		k = n
		l = 7
		goto b
	}
	goto aG
aI:
	hl = *(*int32)(unsafe.Add(a, _consts[65]))
	ac = base.B2i32(I != hl)
	goto aJ
aK:
	if ac != 0 {
		bT = bM
		t = s
		dL = ac
		q = I
		u = o
		v = n
		goto a2
	}
	hn = base.B2i32(s == 2)
	if s == 2 {
		goto a
	}
	bN = hn
	goto aL
aM:
	bO = 0
	hp = m.G1
	if hp == 2 {
		goto cT
	}
	dp = bO
	dq = bO
cU:
	hw = m.G1
	if hw == 2 {
		goto cV
	}
	dr = bO
cW:
	hD = m.G1
	if hD == 0 {
		goto cX
	}
	bP = dp
	bQ = dq
cY:
	hI = m.G1
	dv = 0
	if base.B2i32(hI == dv)|base.B2i32(dr == dv) != 0 {
		goto cZ
	}
c0:
	hK = m.G1
	if hK == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	hU = m.G1
	if hU == 1 {
		f = bN
		g = s
		h = ac
		i = I
		j = o
		k = n
		l = 8
		goto b
	}
	dy = dx
	goto aN
cT:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 8
	ht = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(do)))
	hv = *(*int32)(unsafe.Add(a, uint32(do)+4))
	dp = hv
	dq = hu
	goto cU
c2:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = 0
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = bQ
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = bP
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 8
	dx = 0
	goto y
cV:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 4
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	dr = hC
	goto cW
cX:
	hE = m.G0
	aK = hE - 16
	m.G0 = aK
	if s == 0 {
		goto n
	}
	if s&3 != 0 {
		goto n
	}
	ds = *(*int32)(unsafe.Add(a, uint32(s)))
	if ds&31 != 5 {
		goto n
	}
	dt = s + 16
	if ds&8192 != 0 {
		goto c3
	}
	du = dt
c4:
	m.G0 = aK + 16
	dx = du
	goto y
n:
	hG = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	hH = Fn7518(m, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aK))) = hH
	bP = hG
	bQ = aK
	goto cY
c3:
	hF = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = hF
	goto c4
cZ:
	m.StepsLeft = b - 1
	Fn4979(m, bP, 25355994, bQ)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		goto c2
	}
	goto c0
c1:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	aL = 0
	bR = *(*int32)(unsafe.Add(a, uint32(s+12)))
	hW = base.B2i32(bR <= aL)
	if bR <= aL {
		cm = aL
		goto s
	}
	dz = aL
	dA = hW
	dB = bR
	goto aP
aR:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	aN = 1
	ae = dF
	af = dF - 97
	goto aS
aT:
	switch af {
	case 0:
		J = F
		K = aN
		goto c
	default:
	case 4:
		dG = F
		dH = aN
		goto aY
	case 11:
		goto c5
	case 13:
		goto c6
	case 15:
		goto c7
	case 23:
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = base.I32_extend8_s(ae)
	hZ = *(*int32)(unsafe.Add(a, _consts[5]))
	aO = hZ
	aP = r + 48
	goto aU
c8:
	J = F
	K = 32
	goto c
c7:
	J = F
	K = 16
	goto c
c6:
	J = F
	K = 8
	goto c
c5:
	J = F
	K = 4
	goto c
aV:
	m.StepsLeft = b - 1
	Fn4979(m, aO, 25368723, aP)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		f = aO
		g = aP
		h = ad
		i = aM
		j = ae
		k = af
		l = 9
		goto b
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	dI = dH
	goto a0
a1:
	dJ = 1
	dK = J | K
	bS = aM - dJ
	h5 = base.B2i32(bS == 0)
	if bS == 0 {
		cm = dK
		goto s
	}
	F = dK
	dC = h5
	ad = ad + dJ
	aM = bS
	dD = ae
	dE = af
	goto aQ
a3:
	h7 = *(*int32)(unsafe.Add(a, _consts[66]))
	if h7 == q {
		goto c9
	}
	h8 = *(*int32)(unsafe.Add(a, _consts[67]))
	if h8 == q {
		goto da
	}
	h9 = *(*int32)(unsafe.Add(a, _consts[68]))
	if h9 == q {
		goto db
	}
	ia = *(*int32)(unsafe.Add(a, _consts[69]))
	if ia == q {
		goto dc
	}
	ib = *(*int32)(unsafe.Add(a, _consts[70]))
	w = base.B2i32(q != ib)
	goto a4
c9:
	if t == 2 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d+48))) = uint8(base.B2i32(t&-3 != 0))
	goto a
da:
	if t == 2 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d+49))) = uint8(base.B2i32(t&-3 != 0))
	goto a
db:
	if t == 2 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d+50))) = uint8(base.B2i32(t&-3 != 0))
	goto a
dc:
	if t == 2 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d+51))) = uint8(base.B2i32(t&-3 != 0))
	goto a
a5:
	if w != 0 {
		b9 = bT
		d8 = t
		ca = w
		goto bB
	}
	aQ = t - 2
	goto a6
a7:
	switch aQ {
	case 0:
		goto a
	default:
		d2 = aQ
		x = t
		goto br
	case 4:
	}
	ie = *(*int32)(unsafe.Add(a, _consts[71]))
	ag = ie
	goto a8
a9:
	m.StepsLeft = b - 1
	ih = Fn9884(m, 25327821, 4)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		f = ag
		g = t
		h = w
		i = q
		j = u
		k = v
		l = 10
		goto b
	}
	S = ih
	goto ba
bb:
	bU = 0
	ik = m.G1
	if ik == 2 {
		goto dd
	}
	bV = ag
	aS = S
	dM = bU
	dN = bU
de:
	it = m.G1
	if it == 2 {
		goto df
	}
	dO = bU
dg:
	iA = m.G1
	if iA == 0 {
		goto dh
	}
	bX = dM
	bY = dN
di:
	iC = m.G1
	dQ = 0
	if base.B2i32(iC == dQ)|base.B2i32(dO == dQ) != 0 {
		goto dj
	}
	dS = aS
dk:
	iF = m.G1
	if iF == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	iP = m.G1
	if iP == 1 {
		f = ag
		g = S
		h = w
		i = q
		j = u
		k = v
		l = 11
		goto b
	}
	bZ = dT
	goto bc
dd:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 16
	io = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(io)))
	ip = *(*int32)(unsafe.Add(a, uint32(aR)))
	iq = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	is = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	bV = ip
	aS = iq
	dM = is
	dN = ir
	goto de
dm:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = dR
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = bV
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = bX
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 16
	dT = 0
	goto z
df:
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw - 4
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	dO = iz
	goto dg
dh:
	iB = m.G0
	bW = iB - 16
	m.G0 = bW
	dP = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = dP
	bX = dP
	bY = bW
	goto di
dj:
	dR = 0
	m.StepsLeft = b - 1
	iD = Fn10785(m, bX, bV, aS, dR)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		goto dm
	}
	dS = iD
	goto dk
dl:
	m.G0 = bY + 16
	dT = dS
	goto z
bd:
	aU = bZ
	goto be
bf:
	if aU != 0 {
		b6 = aU
		b7 = S
		goto q
	}
	iS = *(*int32)(unsafe.Add(a, _consts[71]))
	ah = iS
	goto bg
bh:
	m.StepsLeft = b - 1
	iU = Fn9884(m, 25327821, 4)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		f = ah
		g = S
		h = w
		i = q
		j = u
		k = v
		l = 12
		goto b
	}
	T = iU
	goto bi
bj:
	dU = 0
	m.StepsLeft = b - 1
	iX = Fn10772(m, ah, T, dU, dU)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		f = ah
		g = T
		h = w
		i = q
		j = u
		k = v
		l = 13
		goto b
	}
	aV = iX
	goto bk
bl:
	dV = base.B2i32(aV&-3 == 0)
	if aV&-3 == 0 {
		b6 = dV
		b7 = T
		goto q
	}
	b0 = dV
	goto bm
bn:
	ai = 0
	i1 = m.G1
	if i1 == 2 {
		goto dn
	}
	L = 25310734
do:
	i8 = m.G1
	i9 = m.G1
	if i9 == 2 {
		goto dp
	}
	dW = ai
dq:
	if base.B2i32(i8 == 0)|base.B2i32(dW == 0) != 0 {
		goto dr
	}
ds:
	jh = m.G1
	if jh == 0 {
		goto dt
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	jv = m.G1
	if jv == 1 {
		f = b0
		g = T
		h = w
		i = q
		j = u
		k = v
		l = 14
		goto b
	}
	aW = b5
	goto bo
dn:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 4
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	L = i7
	goto do
du:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = 0
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	d1 = 4
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + d1
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = L
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + d1
	b5 = 0
	goto o
dp:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 4
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	dW = jf
	goto dq
dr:
	m.StepsLeft = b - 1
	Fn12443(m)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		goto du
	}
	goto ds
dt:
	m.StepsLeft = b - 1
	dX = Fn12606(m, L, 61)
	a = m.M
	b = m.StepsLeft
	if L == dX {
		goto dv
	}
	b1 = dX - L
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(b1+L))))
	if ji != 0 {
		aj = ai
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[72]))
	if b2 == 0 {
		aj = ai
		goto f
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b2)))
	if dY == 0 {
		aj = ai
		goto f
	}
	b3 = dY
	b4 = b2 + 4
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	jj = Fn12616(m, L, b3, b1)
	a = m.M
	b = m.StepsLeft
	if jj == 0 {
		goto dx
	}
dy:
	d0 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if d0 != 0 {
		b3 = d0
		b4 = b4 + 4
		goto dw
	}
	aj = ai
f:
	b5 = aj
	goto o
dv:
	b5 = 0
	goto o
dz:
	aj = dZ + 1
	goto f
dx:
	dZ = b3 + b1
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if jk == 61 {
		goto dz
	}
	goto dy
bp:
	if aW != 0 {
		goto dA
	}
dB:
	jy = 3
	*(*uint8)(unsafe.Add(a, uint32(d+46))) = uint8(jy)
	goto a
dC:
	jz = 2
	*(*uint8)(unsafe.Add(a, uint32(d+46))) = uint8(jz)
	goto a
dA:
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if jx != 0 {
		goto dC
	}
	goto dB
bq:
	jB = 1
	*(*uint8)(unsafe.Add(a, uint32(d+46))) = uint8(jB)
	goto a
bs:
	d3 = base.B2i32(x&255 == 14)
	if d3 == 0 {
		goto dD
	}
	d7 = d3
dE:
	b8 = d7
	goto bt
dD:
	jD = base.B2i32(x == 0)
	if x == 0 {
		bd = jD
		C = x
		be = w
		bf = q
		bg = u
		bh = v
		goto j
	}
	d4 = x & 3
	if d4 != 0 {
		bd = d4
		C = x
		be = w
		bf = q
		bg = u
		bh = v
		goto j
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(x)))
	d6 = base.B2i32(d5&31 != 20)
	if d5&31 != 20 {
		bd = d6
		C = x
		be = w
		bf = q
		bg = u
		bh = v
		goto j
	}
	d7 = d6
	goto dE
bu:
	m.StepsLeft = b - 1
	jF = Fn9874(m, x)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		f = b8
		g = x
		h = w
		i = q
		j = u
		k = v
		l = 15
		goto b
	}
	U = jF
	goto bv
bw:
	jI = *(*int32)(unsafe.Add(a, _consts[73]))
	if jI == U {
		goto dF
	}
	jK = *(*int32)(unsafe.Add(a, _consts[74]))
	if jK == U {
		goto dG
	}
	jM = *(*int32)(unsafe.Add(a, _consts[75]))
	if jM == U {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = x
	jO = *(*int32)(unsafe.Add(a, _consts[5]))
	aX = jO
	aY = r - -64
	goto bx
dF:
	jJ = 1
	*(*uint8)(unsafe.Add(a, uint32(d+46))) = uint8(jJ)
	goto a
dG:
	jL = 2
	*(*uint8)(unsafe.Add(a, uint32(d+46))) = uint8(jL)
	goto a
dH:
	jN = 3
	*(*uint8)(unsafe.Add(a, uint32(d+46))) = uint8(jN)
	goto a
by:
	m.StepsLeft = b - 1
	Fn4979(m, aX, 25386813, aY)
	a = m.M
	b = m.StepsLeft
	jQ = m.G1
	if jQ == 1 {
		f = aX
		g = aY
		h = U
		i = q
		j = u
		k = v
		l = 16
		goto b
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(r)+96)) = b9
	jT = *(*int32)(unsafe.Add(a, _consts[5]))
	aZ = jT
	a0 = r + 96
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn4979(m, aZ, 25387018, a0)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		f = aZ
		g = a0
		h = ca
		i = q
		j = u
		k = v
		l = 17
		goto b
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	jY = 1
	*(*uint8)(unsafe.Add(a, uint32(d+47))) = uint8(jY)
	goto a
bJ:
	j0 = *(*int32)(unsafe.Add(a, _consts[9]))
	if A == 0 {
		goto A
	}
	if A&3 != 0 {
		goto A
	}
	an = A + 4
g:
	a3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if a3 == 0 {
		goto dI
	}
	j1 = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	if j1&8220 != 0 {
		goto dJ
	}
	eh = a3
dK:
	cc = eh
dL:
	*(*int32)(unsafe.Add(a, uint32(r))) = cc
	cd = cc
	a4 = j0
	goto bK
A:
	switch A {
	case 0:
		an = 28505444
		goto g
	default:
	case 2:
		goto dM
	case 6:
		goto dN
	}
	if A&1 != 0 {
		goto dO
	}
	ef = 28506972
dP:
	an = ef
	goto g
dN:
	an = 28505440
	goto g
dM:
	an = 28505436
	goto g
dO:
	ef = 28505372
	goto dP
dI:
	cc = 0
	goto dL
dJ:
	eg = a3
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(eg+20)))
	j2 = int32(*(*uint16)(unsafe.Add(a, uint32(cb))))
	if j2&8220 != 0 {
		eg = cb
		goto dQ
	}
	eh = cb
	goto dK
bL:
	m.StepsLeft = b - 1
	Fn4979(m, a4, 25355994, r)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		f = cd
		g = A
		h = a4
		i = ak
		j = al
		k = am
		l = 18
		goto b
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ce
	j7 = *(*int32)(unsafe.Add(a, _consts[5]))
	a5 = j7
	a6 = r + 16
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn4979(m, a5, 25387261, a6)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		f = a5
		g = a6
		h = cf
		i = cg
		j = ch
		k = ci
		l = 19
		goto b
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	kc = *(*int32)(unsafe.Add(a, _consts[5]))
	bc = kc
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn4979(m, bc, 25251724, 0)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		f = bc
		g = a7
		h = a8
		i = a9
		j = ba
		k = bb
		l = 20
		goto b
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	kh = *(*int32)(unsafe.Add(a, _consts[9]))
	if C == 0 {
		goto B
	}
	if C&3 != 0 {
		goto B
	}
	ao = C + 4
h:
	bi = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bi == 0 {
		goto dR
	}
	ki = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	if ki&8220 != 0 {
		goto dS
	}
	el = bi
dT:
	em = el
dU:
	*(*int32)(unsafe.Add(a, uint32(r)+80)) = em
	bj = r + 80
	cl = kh
	goto b0
B:
	switch C {
	case 0:
		ao = 28505444
		goto h
	default:
	case 2:
		goto dV
	case 6:
		goto dW
	}
	if C&1 != 0 {
		goto dX
	}
	ej = 28506972
dY:
	ao = ej
	goto h
dW:
	ao = 28505440
	goto h
dV:
	ao = 28505436
	goto h
dX:
	ej = 28505372
	goto dY
dR:
	em = 0
	goto dU
dS:
	ek = bi
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ek+20)))
	kj = int32(*(*uint16)(unsafe.Add(a, uint32(ck))))
	if kj&8220 != 0 {
		ek = ck
		goto dZ
	}
	el = ck
	goto dT
b1:
	m.StepsLeft = b - 1
	Fn4979(m, cl, 25354980, bj)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		f = bj
		g = C
		h = cl
		i = bf
		j = bg
		k = bh
		l = 21
		goto b
	}
	goto b2
b3:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	ko = cm & 255
	*(*uint8)(unsafe.Add(a, uint32(d+44))) = uint8(ko)
	goto a
b5:
	m.G0 = r + 112
	m.StepsLeft = b
	return 0
}
func Fn12592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var am, kH, kI, kJ, kK, kL, s, kM, kN, kO, kP, kQ, kR, kS, kT, kU int32
	var kV, b, t, y, fp, bA, ay, az, fq, z, A, kW, kX, kY, kZ, k0 int32
	var k1, k2, C, k3, k4, fr, bB, aA, k5, fs, ft, dw, dx, k6, fu, k7 int32
	var aN, bC, k8, fv, k9, la, fw, bD, lb, lc, ld, le, lf, bE, lg, lh int32
	var li, e, fx, fy, lj, lk, ll, lm, ln, lo, lp, fz, lq, fA, fB, bF int32
	var bG, fC, lr, fD, ls, fE, lt, lu, bH, lv, lw, lx, fF, fG, dy, dz int32
	var ly, dA, lz, aO, dB, dC, fH, lA, lB, lC, lD, lE, lF, bI, lG, lH int32
	var lI, dD, lJ, fI, fJ, ah, lK, lL, bJ, fK, lM, dE, bK, lN, fL, fM int32
	var lO, dF, bL, bM, lP, bN, lQ, lR, lS, lT, lU, bO, lV, lW, lX, f int32
	var fN, fO, lY, lZ, l4, l5, l6, l7, l8, fP, l9, fQ, fR, bP, bQ, fS int32
	var ma, fT, mb, fU, mc, md, bR, me, mf, mg, fV, fW, dG, dH, mh, dI int32
	var mi, aP, dJ, dK, fX, mj, mk, ml, mm, mn, mo, bS, mp, mq, mr, dL int32
	var fY, ms, dM, mt, fZ, f0, f1, mu, f2, ap, dN, w, mv, f3, bT, P int32
	var mw, mx, f4, my, aQ, bU, mz, f5, mA, mB, bV, mC, mD, mE, mF, mG int32
	var bW, mH, mI, mJ, g, f6, f7, mK, mL, mM, mN, mO, mP, mQ, f8, mR int32
	var f9, ga, bX, bY, gb, mS, gc, mT, gd, mU, mV, bZ, mW, mX, mY, ge int32
	var gf, dO, dP, mZ, dQ, m0, aR, dR, dS, gg, m1, m2, m3, m4, m5, m6 int32
	var b0, m7, m8, m9, dT, na, gh, gi, b1, nb, aB, nc, gj, nd, b2, aS int32
	var ne, gk, nf, ng, b3, nh, ni, nj, nk, nl, b4, nm, nn, no, h, gl int32
	var gm, np, nq, nr, ns, nt, nu, nv, gn, nw, gp, gq, b5, b6, gr, nx int32
	var gs, ny, gt, nz, nA, b7, nB, nC, nD, gu, gv, dU, dV, nE, dW, nF int32
	var aT, dX, dY, gw, nG, nH, nI, nJ, nK, nL, b8, nM, nN, nO, dZ, nP int32
	var gx, gy, b9, nQ, d0, gz, nR, gA, nS, nT, nU, ca, cb, nV, aU, aV int32
	var cc, nW, cd, gB, nX, nY, nZ, n0, n1, aC, d1, aD, aW, n2, n3, gC int32
	var ce, d2, n4, gD, gE, cf, cg, gF, n5, gG, n6, aX, ch, n7, gH, n8 int32
	var n9, ci, oa, ob, oc, od, oe, cj, of, og, oh, i, gI, gJ, oi, oj int32
	var ok, ol, om, on, oo, gK, op, gL, gM, ck, cl, gN, oq, gO, or, gP int32
	var os, ot, cm, ou, ov, ow, gQ, gR, d3, d4, ox, d5, oy, aY, d6, d7 int32
	var gS, oz, oA, oB, oC, oD, oE, cn, oF, oG, oH, d8, oI, gT, d9, ea int32
	var oJ, co, eb, gU, gV, gW, gX, gY, ec, oK, gZ, aZ, g0, a0, oL, oM int32
	var g1, g2, ed, g3, oN, g4, oO, cp, a1, oP, g5, oQ, oR, cq, oS, oT int32
	var oU, oV, oW, cr, oX, oY, oZ, j, g6, g7, o0, o1, o2, o3, o4, o5 int32
	var o6, g8, o7, g9, ha, cs, ct, hb, o8, hc, o9, hd, pa, pb, cu, pc int32
	var pd, pe, he, hf, ee, ef, pf, eg, pg, a2, eh, ei, hg, ph, pi, pj int32
	var pk, pl, pm, cv, pn, po, pp, ej, pq, hh, hi, aE, pr, ek, hj, el int32
	var hk, hl, hm, em, ps, en, eo, ep, eq, er, es, pt, d, cw, ai, a3 int32
	var aq, q, pu, et, pv, cx, hn, eu, ho, pw, hp, hq, hr, ae, cy, hs int32
	var cz, ht, ev, px, hu, py, a4, cA, pz, hv, pA, pB, cB, pC, pD, pE int32
	var pF, pG, cC, pH, pI, pJ, k, hw, hx, pK, pL, pM, pN, pO, pP, pQ int32
	var hy, pR, hz, hA, cD, cE, hB, pS, hC, pT, hD, pU, pV, cF, pW, pX int32
	var pY, hE, hF, ew, ex, pZ, ey, p0, a5, ez, eA, hG, p1, p2, p3, p4 int32
	var p5, p6, cG, p7, p8, p9, eB, qa, hH, hI, aF, qb, cH, hJ, eC, eD int32
	var hK, hL, cI, cJ, ar, an, qc, hM, hN, eE, hO, cK, qd, hP, qe, cL int32
	var a6, qf, hQ, qg, qh, cM, qi, qj, qk, ql, qm, cN, qn, qo, qp, l int32
	var hR, hS, qq, qr, qs, qt, qu, qv, qw, hT, qx, hU, hV, cO, cP, hW int32
	var qy, hX, qz, hY, qA, qB, cQ, qC, qD, qE, hZ, h0, eF, eG, qF, eH int32
	var qG, a7, eI, eJ, h1, qH, qI, qJ, qK, qL, qM, cR, qN, qO, qP, eK int32
	var qQ, h2, h3, aG, qR, cS, h4, eL, eM, qS, h5, h6, h7, h8, as, at int32
	var qT, h9, cT, ia, cU, ib, qU, ic, qV, a8, cV, qW, id, qX, qY, cW int32
	var qZ, q0, q1, q2, q3, cX, q4, q5, q6, n, ie, ig, q7, q8, q9, ra int32
	var rb, rc, rd, ih, re, ii, ij, cY, cZ, ik, rf, il, rg, im, rh, ri int32
	var c0, rj, rk, rl, in, io, eN, eO, rm, eP, rn, a9, eQ, eR, ip, ro int32
	var rp, rq, rr, rs, rt, c1, ru, rv, rw, eS, rx, iq, ir, ba, ry, eT int32
	var eU, eV, c2, eW, au, rz, is, eX, bb, rA, rB, it, rC, c3, bc, rD int32
	var iu, rE, rF, c4, rG, rH, rI, rJ, rK, c5, rL, rM, rN, o, iv, iw int32
	var rO, rP, rQ, rR, rS, rT, rU, ix, rV, iy, iz, c6, c7, iA, rW, iB int32
	var rX, iC, rY, rZ, c8, r0, r1, r2, iD, iE, eY, eZ, r3, e0, r4, bd int32
	var e1, e2, iF, r5, r6, r7, r8, r9, sa, c9, sb, sc, sd, e3, se, iG int32
	var iH, be, sf, bf, sg, iI, iJ, iK, r, D, B, E, F, u, G, H int32
	var sh, iL, si, iM, e4, iN, sj, iO, sk, bg, iP, sl, sm, sn, da, so int32
	var sp, sq, sr, ss, db, st, su, sv, p, iQ, iR, sw, sx, sy, sz, sA int32
	var sB, sC, iS, sD, iT, iU, dc, dd, iV, sE, iW, sF, iX, sG, sH, de int32
	var sI, sJ, sK, iY, iZ, e5, e6, sL, e7, sM, bh, e8, e9, i0, sN, sO int32
	var sP, sQ, sR, sS, df, sT, sU, sV, fa, sW, i1, fb, sX, i2, sY, sZ int32
	var i3, i4, bi, s0, s1, s2, Q, R, S, T, U, V, W, X, Y, s3 int32
	var s4, s5, s6, s7, s8, v, s9, ta, tb int32
	var dg, tc, td, te, tf, tg, af, Z, I, J, K, i5, th, i6, ti, i7 int64
	var bj, i8, i9, ja, jb, jc, tj, jd, tk, je, bk, jf, jg, jh, ji, jj int64
	var tl, jk, tm, jl, bl, jm, jn, jo, jp, jq, tn, jr, to, js, bm, jt int64
	var ju, jv, jw, dh, tp, jx, tq, di, jy, tr, jz, ts, jA, bn, jB, jC int64
	var jD, jE, jF, dj, jG, jH, fc, bo, bp, dk, jI, tt, jJ, tu, jK, bq int64
	var jL, jM, jN, jO, av, dl, fd, dm, fe, ff, fg, fh, fi, fj, fk, fl int64
	var aH, ag, aj, ak, jP, tv, jQ, tw, jR, br, jS, jT, jU, jV, bs, fm int64
	var dn, jW, aI, aw, do, jX, ax, jY, tx, jZ, ty, j0, bt, j1, j2, j3 int64
	var j4, bu, fn, fo, dp, dq, dr, j5, tz, j6, tA, j7, bv, j8, j9, ka int64
	var kb, kc, kd, al, bw, ke, kf, ds, dt, bx, aJ, kg, tB, kh, tC, ki int64
	var by, kj, kk, kl, km, aK, kn, aL, ko, kp, du, kq, kr, ks, kt, ku int64
	var dv, kv, kw, x, L, N, O, kx, tD, ky, tE, kz, bz, kA, kB, kC int64
	var kD, kE, aM, tF, kF, kG, ao, aa, ab, ac, ad int64
	am = 0
	dg = 0
	kH = m.G1
	if kH == 2 {
		goto I
	}
	b = l0
	t = l1
	y = l2
	af = l3
	fp = am
	bA = am
	Z = dg
	ay = am
	I = dg
	J = dg
	az = am
	K = dg
	fq = am
	z = am
	A = am
J:
	kW = m.G1
	if kW == 2 {
		goto K
	}
	C = am
L:
	k3 = m.G1
	if k3 == 0 {
		goto M
	}
	bB = fp
	aA = fq
N:
	k5 = m.G1
	if k5 == 0 {
		goto O
	}
	ft = bB
P:
	dw = ft
	dx = bA
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	k6 = m.G1
	if k6 == 0 {
		goto Q
	}
	aN = dw
	bC = dx
R:
	k8 = m.G1
	if k8|bC == 0 {
		goto S
	}
	la = m.G1
	fw = 0
	if base.B2i32(la == fw)|base.B2i32(C == fw) != 0 {
		goto T
	}
	fI = aN
U:
	fJ = bC
	ah = fI
V:
	lK = m.G1
	if lK == 0 {
		goto W
	}
	fK = fJ
X:
	lM = m.G1
	if lM == 0 {
		goto Y
	}
	dF = ah
	bL = fK
	bM = az
Z:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(C == 1) != 0 {
		goto aa
	}
	dM = dF
ab:
	mt = m.G1
	if mt == 0 {
		ap = dM
		dN = bL
		w = bM
		goto r
	}
	fZ = dM
	f0 = bL
	f1 = bM
ac:
	mu = m.G1
	if mu != 0 {
		goto ad
	}
	f2 = 0
ae:
	ap = fZ
	dN = f0
	w = f2
r:
	mv = m.G1
	if mv == 0 {
		goto af
	}
	bT = dN
	P = ay
ag:
	mw = m.G1
	if mw == 0 {
		goto ah
	}
	aQ = ap
	bU = bT
ai:
	mz = m.G1
	if mz|bU == 0 {
		goto aj
	}
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(C == 2) != 0 {
		goto ak
	}
	gh = aQ
al:
	gi = bU
	b1 = gh
am:
	nb = m.G1
	if nb != 0 {
		goto an
	}
	aB = base.B2i32(b1&-33 != 88)
ao:
	nc = m.G1
	if nc == 0 {
		goto ap
	}
	b2 = t
	aS = b1
aq:
	ne = m.G1
	if ne|b2 == 0 {
		goto ar
	}
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(C == 3) != 0 {
		goto as
	}
	gx = aS
at:
	gy = b2
	b9 = gx
au:
	nQ = m.G1
	if nQ == 0 {
		goto av
	}
	ca = gy
	cb = b9
aw:
	nV = m.G1
	if nV == 0 {
		goto ax
	}
	aU = ca
	aV = cb
	cc = aB
s:
	nW = m.G1
	if nW == 0 {
		goto ay
	}
	aC = aU
	d1 = y
	aD = aV
	aW = cc
t:
	n2 = m.G1
	if n2 == 0 {
		goto az
	}
	ce = aC
	d2 = d1
	di = Z
aA:
	n4 = m.G1
	if n4 == 0 {
		goto aB
	}
	gD = aD
aC:
	gE = ce
	cf = d2
	cg = gD
	gF = aW
aD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n5 = m.G1
	if n5 == 0 {
		goto aE
	}
	aX = gE
	ch = gF
aF:
	n7 = m.G1
	if n7|ch == 0 {
		goto aG
	}
	n9 = m.G1
	if base.B2i32(n9 == 0)|base.B2i32(C == 4) != 0 {
		goto aH
	}
	gT = aX
aI:
	d9 = ch
	ea = gT
aJ:
	oJ = m.G1
	if oJ == 0 {
		goto aK
	}
	gX = ea
	gY = cf
	ec = cg
aL:
	oK = m.G1
	if oK != 0 {
		goto aM
	}
	jF = base.I64_extend_i32_u(ec)
aN:
	gZ = gX
	aZ = gY
	g0 = ec
	a0 = d9
	dj = jF
aO:
	oL = m.G1
	if oL == 0 {
		goto aP
	}
	g1 = gZ
	jG = I
	jH = J
aQ:
	g2 = g1
	ed = aZ
	g3 = g0
	fc = dj
	bo = jG
	bp = jH
	dk = K
aR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	oN = m.G1
	if oN == 0 {
		goto aS
	}
	cp = g2
	a1 = g3
aT:
	oP = m.G1
	if oP|cp == 0 {
		goto aU
	}
	oR = m.G1
	if base.B2i32(oR == 0)|base.B2i32(C == 5) != 0 {
		goto aV
	}
	hh = a1
aW:
	hi = cp
	aE = hh
aX:
	pr = m.G1
	if pr == 0 {
		goto aY
	}
	hm = hi
	em = ed
	fe = fc
	ff = bo
	fg = bp
	fh = dk
aZ:
	ps = m.G1
	if ps == 0 {
		goto a0
	}
	en = hm
	eo = em
	ep = aE
	eq = a0
	fi = fe
	er = P
	fj = ff
	fk = fg
	es = w
	fl = fh
u:
	pt = m.G1
	if pt == 0 {
		goto a1
	}
	d = en
	cw = eo
	ai = ep
	a3 = eq
	aH = fi
	aq = er
	ag = fj
	aj = fk
	q = es
	ak = fl
d:
	pu = m.G1
	if pu != 0 {
		goto a2
	}
	et = base.B2i32((d-1)&d == 0)
a3:
	pv = m.G1
	if pv == 0 {
		goto a4
	}
	hp = et
	hq = ai
	hr = a3
	ae = z
a5:
	cy = hp
	hs = hq
	cz = hr
	ht = aq
	ev = A
a6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	px = m.G1
	if px == 0 {
		goto a7
	}
	a4 = hs
	cA = ht
a8:
	pz = m.G1
	if pz|cA == 0 {
		goto a9
	}
	pB = m.G1
	if base.B2i32(pB == 0)|base.B2i32(C == 6) != 0 {
		goto ba
	}
	hH = a4
bb:
	hI = cA
	aF = hH
bc:
	qb = m.G1
	if qb == 0 {
		goto bd
	}
	cI = cy
	cJ = cz
	ar = hI
	an = ev
be:
	qc = m.G1
	if qc == 0 {
		goto bf
	}
	hN = cJ
	jW = aH
	aI = aj
	aw = ak
bg:
	eE = cI
	hO = aF
	cK = hN
	do = jW
	jX = ag
bh:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	qd = m.G1
	if qd == 0 {
		goto bi
	}
	cL = eE
	a6 = hO
	ax = jX
bj:
	qf = m.G1
	if qf|cL == 0 {
		goto bk
	}
	qh = m.G1
	if base.B2i32(qh == 0)|base.B2i32(C == 7) != 0 {
		goto bl
	}
	h2 = a6
bm:
	h3 = cL
	aG = h2
bn:
	qR = m.G1
	if qR == 0 {
		goto bo
	}
	eL = h3
	eM = cK
	fn = do
bp:
	qS = m.G1
	if qS == 0 {
		r = d
		D = eL
		B = aG
		E = eM
		x = fn
		F = ar
		L = ax
		N = aI
		u = q
		O = aw
		G = ae
		H = an
		goto a
	}
	h5 = eL
	h6 = aG
	h7 = eM
	fo = fn
	h8 = ar
	dp = ax
	dq = aI
	dr = aw
	as = ae
	at = an
bq:
	qT = m.G1
	if qT != 0 {
		goto br
	}
	h9 = 0
bs:
	cT = h9
	ia = h6
	cU = h7
	ib = h8
bt:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	qU = m.G1
	if qU == 0 {
		goto bu
	}
	a8 = ia
	cV = ib
bv:
	qW = m.G1
	if qW|cV == 0 {
		goto bw
	}
	qY = m.G1
	if base.B2i32(qY == 0)|base.B2i32(C == 8) != 0 {
		goto bx
	}
	iq = a8
by:
	ir = cV
	ba = iq
bz:
	ry = m.G1
	if ry == 0 {
		goto bA
	}
	c2 = cT
	eW = cU
	au = ir
bB:
	rz = m.G1
	if rz == 0 {
		goto bC
	}
	kd = fo
	al = dp
bD:
	is = c2
	eX = ba
	bb = eW
	bw = kd
	ke = dq
	kf = dr
bE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	rA = m.G1
	if rA == 0 {
		goto bF
	}
	c3 = is
	bc = eX
	bx = ke
	aJ = kf
bG:
	rD = m.G1
	if rD|c3 == 0 {
		goto bH
	}
	rF = m.G1
	if base.B2i32(rF == 0)|base.B2i32(C == 9) != 0 {
		goto bI
	}
	iG = bc
bJ:
	iH = c3
	be = iG
bK:
	sf = m.G1
	if sf == 0 {
		goto bL
	}
	iJ = iH
	iK = bb
	kv = bw
	kw = bx
bM:
	r = d
	D = iJ
	B = be
	E = iK
	x = kv
	F = au
	L = al
	N = kw
	u = q
	O = aJ
	G = as
	H = at
a:
	sh = m.G1
	if sh == 0 {
		goto bN
	}
	iM = D
bO:
	e4 = iM
	iN = B
bP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	sj = m.G1
	if sj != 0 {
		goto bQ
	}
	iO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bg = iO
	iP = base.B2i32(iO == sk)
bR:
	sl = m.G1
	if iP|sl == 0 {
		goto bS
	}
	sn = m.G1
	if base.B2i32(sn == 0)|base.B2i32(C == 10) != 0 {
		goto bT
	}
	i1 = bg
bU:
	fb = i1
bV:
	sX = m.G1
	if sX == 0 {
		goto bW
	}
bX:
	sZ = m.G1
	if sZ == 0 {
		goto bY
	}
	kE = x
	i4 = u
bZ:
	aM = kE
	bi = i4
e:
	s0 = m.G1
	if s0 == 0 {
		goto b0
	}
	kG = af
b1:
	ao = kG
c:
	s2 = m.G1
	if s2 == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK - 80
	kL = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(kL)))
	kM = *(*int32)(unsafe.Add(a, uint32(s)))
	kN = *(*int32)(unsafe.Add(a, uint32(s)+8))
	tc = *(*int64)(unsafe.Add(a, uint32(s)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(s)+20))
	kP = *(*int32)(unsafe.Add(a, uint32(s)+24))
	td = *(*int64)(unsafe.Add(a, uint32(s)+28))
	kQ = *(*int32)(unsafe.Add(a, uint32(s)+36))
	te = *(*int64)(unsafe.Add(a, uint32(s)+40))
	tf = *(*int64)(unsafe.Add(a, uint32(s)+48))
	kR = *(*int32)(unsafe.Add(a, uint32(s)+56))
	tg = *(*int64)(unsafe.Add(a, uint32(s)+60))
	kS = *(*int32)(unsafe.Add(a, uint32(s)+68))
	kT = *(*int32)(unsafe.Add(a, uint32(s)+72))
	kU = *(*int32)(unsafe.Add(a, uint32(s)+76))
	kV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b = kM
	t = kV
	y = kN
	af = tc
	fp = kO
	bA = kP
	Z = td
	ay = kQ
	I = te
	J = tf
	az = kR
	K = tg
	fq = kS
	z = kT
	A = kU
	goto J
b:
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(s4))) = Y
	s5 = m.G2
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = s7 + 4
	s8 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(s8)))
	*(*int32)(unsafe.Add(a, uint32(v))) = b
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(v)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = U
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = ab
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = ac
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(v)+60)) = ad
	*(*int32)(unsafe.Add(a, uint32(v)+68)) = aA
	*(*int32)(unsafe.Add(a, uint32(v)+72)) = W
	*(*int32)(unsafe.Add(a, uint32(v)+76)) = X
	s9 = m.G2
	ta = m.G2
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(s9))) = tb + 80
	m.StepsLeft = c
	return 0
K:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 4
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	C = k2
	goto L
M:
	k4 = m.G0
	fr = k4 - 16
	m.G0 = fr
	bB = base.B2i32(36 < uint32(t))
	aA = fr
	goto N
O:
	if bB != 0 {
		en = t
		eo = y
		ep = bB
		eq = bA
		fi = Z
		er = ay
		fj = I
		fk = J
		es = az
		fl = K
		goto u
	}
	fs = base.B2i32(t == 1)
	if t == 1 {
		en = t
		eo = y
		ep = fs
		eq = bA
		fi = Z
		er = ay
		fj = I
		fk = J
		es = az
		fl = K
		goto u
	}
	ft = fs
	goto P
Q:
	fu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aN = fu
	bC = base.B2i32(fu == k7)
	goto R
S:
	fv = aN + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fv
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	fJ = fv
	ah = k9
	goto V
T:
	bD = 0
	i5 = 0
	lb = m.G1
	if lb == 2 {
		goto b3
	}
	e = b
	fx = bD
	fy = bD
	i6 = i5
b4:
	lj = m.G1
	if lj == 2 {
		goto b5
	}
	fz = bD
b6:
	lq = m.G1
	if lq != 0 {
		goto b7
	}
	ti = *(*int64)(unsafe.Add(a, uint32(e)+96))
	fA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(e)+40))
	i7 = *(*int64)(unsafe.Add(a, uint32(e)+88))
	bF = fB
	bG = fA
	bj = ti + base.I64_extend_i32_s(fA-fB)
	i8 = i7
	fC = base.B2i32(i7 == 0)
b8:
	lr = m.G1
	fD = 0
	if base.B2i32(fC|lr == fD)&base.B2i32(i8 <= bj) == fD {
		goto b9
	}
	dy = bF
	dz = bG
ca:
	ly = m.G1
	if ly == 0 {
		goto cb
	}
	dA = dy
cc:
	lz = m.G1
	if lz == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	lJ = m.G1
	if lJ == 1 {
		Q = t
		R = y
		S = aN
		T = bC
		aa = Z
		U = ay
		ab = I
		ac = J
		V = az
		ad = K
		W = z
		X = A
		Y = 0
		goto b
	}
	fI = dD
	goto U
b3:
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le - 20
	lf = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(lf)))
	lg = *(*int32)(unsafe.Add(a, uint32(bE)))
	lh = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	th = *(*int64)(unsafe.Add(a, uint32(bE)+12))
	li = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	e = lg
	fx = li
	fy = lh
	i6 = th
	goto b4
ce:
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = 0
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE + 4
	lF = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = e
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(bI)+12)) = bj
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI + 20
	dD = 0
	goto f
b5:
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm - 4
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	fz = lp
	goto b6
b7:
	bF = fx
	bG = fy
	bj = i6
	i8 = i5
	fC = bD
	goto b8
b9:
	ls = m.G1
	fE = 0
	if base.B2i32(ls == fE)|base.B2i32(fz == fE) != 0 {
		goto cf
	}
	bH = bF
cg:
	lv = m.G1
	if lv != 0 {
		goto ch
	}
	if 0 <= bH {
		dA = bH
		goto cc
	}
	lw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(e)+40))
	fF = lw
	fG = lx
ci:
	dy = fG
	dz = fF
	goto ca
cf:
	m.StepsLeft = c - 1
	lt = Fn12562(m, e)
	a = m.M
	c = m.StepsLeft
	lu = m.G1
	if lu == 1 {
		goto ce
	}
	bH = lt
	goto cg
ch:
	fF = bG
	fG = bH
	goto ci
cb:
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = dz
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = bj + base.I64_extend_i32_s(dy-dz)
	dD = -1
	goto f
cd:
	i9 = bj + 1
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ja = *(*int64)(unsafe.Add(a, uint32(e)+88))
	if ja == 0 {
		dC = dB
		goto v
	}
	jb = ja - i9
	if base.I64_extend_i32_s(dB-aO) <= jb {
		dC = dB
		goto v
	}
	dC = base.I32_wrap_i64(jb) + aO
v:
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = dC
	fH = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = i9 + base.I64_extend_i32_s(fH-aO)
	if uint32(aO) <= uint32(fH) {
		goto cj
	}
ck:
	dD = dA
	goto f
cj:
	*(*uint8)(unsafe.Add(a, uint32(aO-1))) = uint8(dA)
	goto ck
W:
	lL = base.B2i32(uint32(ah-9) < 5)
	if uint32(ah-9) < 5 {
		dw = ah
		dx = lL
		goto q
	}
	bJ = ah - 32
	switch bJ {
	case 0:
		dw = ah
		dx = bJ
		goto q
	default:
		fZ = ah
		f0 = bJ
		f1 = az
		goto ac
	case 11, 13:
	}
	fK = bJ
	goto X
Y:
	if ah == 45 {
		goto cl
	}
	dE = 0
cm:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fL = base.B2i32(bK == lN)
	if fL == 0 {
		goto cn
	}
	dF = bK
	bL = fL
	bM = dE
	goto Z
cl:
	dE = -1
	goto cm
cn:
	fM = bK + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fM
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	ap = lO
	dN = fM
	w = dE
	goto r
aa:
	bN = 0
	jc = 0
	lQ = m.G1
	if lQ == 2 {
		goto co
	}
	f = b
	fN = bN
	fO = bN
	jd = jc
cp:
	lY = m.G1
	if lY == 2 {
		goto cq
	}
	fP = bN
cr:
	l9 = m.G1
	if l9 != 0 {
		goto cs
	}
	tk = *(*int64)(unsafe.Add(a, uint32(f)+96))
	fQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(f)+40))
	je = *(*int64)(unsafe.Add(a, uint32(f)+88))
	bP = fR
	bQ = fQ
	bk = tk + base.I64_extend_i32_s(fQ-fR)
	jf = je
	fS = base.B2i32(je == 0)
ct:
	ma = m.G1
	fT = 0
	if base.B2i32(fS|ma == fT)&base.B2i32(jf <= bk) == fT {
		goto cu
	}
	dG = bP
	dH = bQ
cv:
	mh = m.G1
	if mh == 0 {
		goto cw
	}
	dI = dG
cx:
	mi = m.G1
	if mi == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fY = 1
	ms = m.G1
	if ms == fY {
		Q = t
		R = y
		S = dF
		T = bL
		aa = Z
		U = ay
		ab = I
		ac = J
		V = bM
		ad = K
		W = z
		X = A
		Y = fY
		goto b
	}
	dM = dL
	goto ab
co:
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT - 20
	lU = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(lU)))
	lV = *(*int32)(unsafe.Add(a, uint32(bO)))
	lW = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	tj = *(*int64)(unsafe.Add(a, uint32(bO)+12))
	lX = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	f = lV
	fN = lX
	fO = lW
	jd = tj
	goto cp
cz:
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = 0
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 4
	mo = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = f
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(bS)+12)) = bk
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 20
	dL = 0
	goto g
cq:
	lZ = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l5 - 4
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	fP = l8
	goto cr
cs:
	bP = fN
	bQ = fO
	bk = jd
	jf = jc
	fS = bN
	goto ct
cu:
	mb = m.G1
	fU = 0
	if base.B2i32(mb == fU)|base.B2i32(fP == fU) != 0 {
		goto cA
	}
	bR = bP
cB:
	me = m.G1
	if me != 0 {
		goto cC
	}
	if 0 <= bR {
		dI = bR
		goto cx
	}
	mf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mg = *(*int32)(unsafe.Add(a, uint32(f)+40))
	fV = mf
	fW = mg
cD:
	dG = fW
	dH = fV
	goto cv
cA:
	m.StepsLeft = c - 1
	mc = Fn12562(m, f)
	a = m.M
	c = m.StepsLeft
	md = m.G1
	if md == 1 {
		goto cz
	}
	bR = mc
	goto cB
cC:
	fV = bQ
	fW = bR
	goto cD
cw:
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = dH
	*(*int64)(unsafe.Add(a, uint32(f)+96)) = bk + base.I64_extend_i32_s(dG-dH)
	dL = -1
	goto g
cy:
	jg = bk + 1
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	jh = *(*int64)(unsafe.Add(a, uint32(f)+88))
	if jh == 0 {
		dK = dJ
		goto w
	}
	ji = jh - jg
	if base.I64_extend_i32_s(dJ-aP) <= ji {
		dK = dJ
		goto w
	}
	dK = base.I32_wrap_i64(ji) + aP
w:
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = dK
	fX = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+96)) = jg + base.I64_extend_i32_s(fX-aP)
	if uint32(aP) <= uint32(fX) {
		goto cE
	}
cF:
	dL = dI
	goto g
cE:
	*(*uint8)(unsafe.Add(a, uint32(aP-1))) = uint8(dI)
	goto cF
ad:
	f2 = f1
	goto ae
af:
	f3 = base.B2i32(t != 16)
	bT = f3 & base.B2i32(t != 0)
	P = f3
	goto ag
ah:
	if bT != 0 {
		aU = t
		aV = ap
		cc = bT
		goto s
	}
	mx = base.B2i32(ap != 48)
	if ap != 48 {
		aU = t
		aV = ap
		cc = mx
		goto s
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	my = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aQ = f4
	bU = base.B2i32(f4 == my)
	goto ai
aj:
	f5 = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f5
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	gi = f5
	b1 = mA
	goto am
ak:
	bV = 0
	jj = 0
	mC = m.G1
	if mC == 2 {
		goto cG
	}
	g = b
	f6 = bV
	f7 = bV
	jk = jj
cH:
	mK = m.G1
	if mK == 2 {
		goto cI
	}
	f8 = bV
cJ:
	mR = m.G1
	if mR != 0 {
		goto cK
	}
	tm = *(*int64)(unsafe.Add(a, uint32(g)+96))
	f9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(g)+40))
	jl = *(*int64)(unsafe.Add(a, uint32(g)+88))
	bX = ga
	bY = f9
	bl = tm + base.I64_extend_i32_s(f9-ga)
	jm = jl
	gb = base.B2i32(jl == 0)
cL:
	mS = m.G1
	gc = 0
	if base.B2i32(gb|mS == gc)&base.B2i32(jm <= bl) == gc {
		goto cM
	}
	dO = bX
	dP = bY
cN:
	mZ = m.G1
	if mZ == 0 {
		goto cO
	}
	dQ = dO
cP:
	m0 = m.G1
	if m0 == 0 {
		goto cQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	na = m.G1
	if na == 1 {
		Q = t
		R = y
		S = aQ
		T = bU
		aa = Z
		U = P
		ab = I
		ac = J
		V = w
		ad = K
		W = z
		X = A
		Y = 2
		goto b
	}
	gh = dT
	goto al
cG:
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF - 20
	mG = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(mG)))
	mH = *(*int32)(unsafe.Add(a, uint32(bW)))
	mI = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	tl = *(*int64)(unsafe.Add(a, uint32(bW)+12))
	mJ = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	g = mH
	f6 = mJ
	f7 = mI
	jk = tl
	goto cH
cR:
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = 0
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 + 4
	m6 = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = g
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = bX
	*(*int64)(unsafe.Add(a, uint32(b0)+12)) = bl
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 + 20
	dT = 0
	goto h
cI:
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - 4
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	f8 = mQ
	goto cJ
cK:
	bX = f6
	bY = f7
	bl = jk
	jm = jj
	gb = bV
	goto cL
cM:
	mT = m.G1
	gd = 0
	if base.B2i32(mT == gd)|base.B2i32(f8 == gd) != 0 {
		goto cS
	}
	bZ = bX
cT:
	mW = m.G1
	if mW != 0 {
		goto cU
	}
	if 0 <= bZ {
		dQ = bZ
		goto cP
	}
	mX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mY = *(*int32)(unsafe.Add(a, uint32(g)+40))
	ge = mX
	gf = mY
cV:
	dO = gf
	dP = ge
	goto cN
cS:
	m.StepsLeft = c - 1
	mU = Fn12562(m, g)
	a = m.M
	c = m.StepsLeft
	mV = m.G1
	if mV == 1 {
		goto cR
	}
	bZ = mU
	goto cT
cU:
	ge = bY
	gf = bZ
	goto cV
cO:
	*(*int64)(unsafe.Add(a, uint32(g)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = dP
	*(*int64)(unsafe.Add(a, uint32(g)+96)) = bl + base.I64_extend_i32_s(dO-dP)
	dT = -1
	goto h
cQ:
	jn = bl + 1
	aR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	jo = *(*int64)(unsafe.Add(a, uint32(g)+88))
	if jo == 0 {
		dS = dR
		goto x
	}
	jp = jo - jn
	if base.I64_extend_i32_s(dR-aR) <= jp {
		dS = dR
		goto x
	}
	dS = base.I32_wrap_i64(jp) + aR
x:
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = dS
	gg = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+96)) = jn + base.I64_extend_i32_s(gg-aR)
	if uint32(aR) <= uint32(gg) {
		goto cW
	}
cX:
	dT = dQ
	goto h
cW:
	*(*uint8)(unsafe.Add(a, uint32(aR-1))) = uint8(dQ)
	goto cX
an:
	aB = gi
	goto ao
ap:
	if aB != 0 {
		ca = t
		cb = b1
		goto aw
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	b2 = base.B2i32(gj == nd)
	aS = gj
	goto aq
ar:
	gk = aS + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gk
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	gy = gk
	b9 = nf
	goto au
as:
	b3 = 0
	jq = 0
	nh = m.G1
	if nh == 2 {
		goto cY
	}
	h = b
	gl = b3
	gm = b3
	jr = jq
cZ:
	np = m.G1
	if np == 2 {
		goto c0
	}
	gn = b3
c1:
	nw = m.G1
	if nw != 0 {
		goto c2
	}
	to = *(*int64)(unsafe.Add(a, uint32(h)+96))
	gp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(h)+40))
	js = *(*int64)(unsafe.Add(a, uint32(h)+88))
	b5 = gq
	b6 = gp
	bm = to + base.I64_extend_i32_s(gp-gq)
	jt = js
	gr = base.B2i32(js == 0)
c3:
	nx = m.G1
	gs = 0
	if base.B2i32(gr|nx == gs)&base.B2i32(jt <= bm) == gs {
		goto c4
	}
	dU = b5
	dV = b6
c5:
	nE = m.G1
	if nE == 0 {
		goto c6
	}
	dW = dU
c7:
	nF = m.G1
	if nF == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	nP = m.G1
	if nP == 1 {
		Q = b2
		R = y
		S = aS
		T = aB
		aa = Z
		U = P
		ab = I
		ac = J
		V = w
		ad = K
		W = z
		X = A
		Y = 3
		goto b
	}
	gx = dZ
	goto at
cY:
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk - 20
	nl = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(nl)))
	nm = *(*int32)(unsafe.Add(a, uint32(b4)))
	nn = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	tn = *(*int64)(unsafe.Add(a, uint32(b4)+12))
	no = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	h = nm
	gl = no
	gm = nn
	jr = tn
	goto cZ
c9:
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = 0
	nI = m.G2
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = nK + 4
	nL = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = h
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = b5
	*(*int64)(unsafe.Add(a, uint32(b8)+12)) = bm
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO + 20
	dZ = 0
	goto i
c0:
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns - 4
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	gn = nv
	goto c1
c2:
	b5 = gl
	b6 = gm
	bm = jr
	jt = jq
	gr = b3
	goto c3
c4:
	ny = m.G1
	gt = 0
	if base.B2i32(ny == gt)|base.B2i32(gn == gt) != 0 {
		goto da
	}
	b7 = b5
db:
	nB = m.G1
	if nB != 0 {
		goto dc
	}
	if 0 <= b7 {
		dW = b7
		goto c7
	}
	nC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nD = *(*int32)(unsafe.Add(a, uint32(h)+40))
	gu = nC
	gv = nD
dd:
	dU = gv
	dV = gu
	goto c5
da:
	m.StepsLeft = c - 1
	nz = Fn12562(m, h)
	a = m.M
	c = m.StepsLeft
	nA = m.G1
	if nA == 1 {
		goto c9
	}
	b7 = nz
	goto db
dc:
	gu = b6
	gv = b7
	goto dd
c6:
	*(*int64)(unsafe.Add(a, uint32(h)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = dV
	*(*int64)(unsafe.Add(a, uint32(h)+96)) = bm + base.I64_extend_i32_s(dU-dV)
	dZ = -1
	goto i
c8:
	ju = bm + 1
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	jv = *(*int64)(unsafe.Add(a, uint32(h)+88))
	if jv == 0 {
		dY = dX
		goto y
	}
	jw = jv - ju
	if base.I64_extend_i32_s(dX-aT) <= jw {
		dY = dX
		goto y
	}
	dY = base.I32_wrap_i64(jw) + aT
y:
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = dY
	gw = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+96)) = ju + base.I64_extend_i32_s(gw-aT)
	if uint32(aT) <= uint32(gw) {
		goto de
	}
df:
	dZ = dW
	goto i
de:
	*(*uint8)(unsafe.Add(a, uint32(aT-1))) = uint8(dW)
	goto df
av:
	d0 = 16
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[76]))))
	nR = base.B2i32(uint32(gz) < uint32(d0))
	if uint32(gz) < uint32(d0) {
		d = d0
		cw = y
		ai = b9
		a3 = nR
		aH = Z
		aq = P
		ag = I
		aj = J
		q = w
		ak = K
		goto d
	}
	dh = 0
	tp = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if dh <= tp {
		goto dg
	}
	if y != 0 {
		ao = dh
		goto c
	}
dh:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	nS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	nT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_s(nS - nT)
	nU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nU
	ao = dh
	goto c
dg:
	gA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gA - 1
	if y == 0 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gA - 2
	ao = dh
	goto c
ax:
	if ca != 0 {
		aC = ca
		d1 = y
		aD = cb
		aW = aB
		goto t
	}
	d = 8
	cw = y
	ai = cb
	a3 = aB
	aH = Z
	aq = P
	ag = I
	aj = J
	q = w
	ak = K
	goto d
ay:
	if aU != 0 {
		goto di
	}
	cd = 10
dj:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[76]))))
	nX = base.B2i32(uint32(gB) < uint32(cd))
	if uint32(gB) < uint32(cd) {
		aC = cd
		d1 = nX
		aD = aV
		aW = cc
		goto t
	}
	jx = 0
	tq = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if jx <= tq {
		goto dk
	}
dl:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_s(nZ - n0)
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n1
	*(*int32)(unsafe.Add(a, _consts[77])) = 28
	ao = jx
	goto c
di:
	cd = aU
	goto dj
dk:
	nY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = nY - 1
	goto dl
az:
	n3 = base.B2i32(aC != 10)
	if aC != 10 {
		d = aC
		cw = n3
		ai = aD
		a3 = aW
		aH = Z
		aq = P
		ag = I
		aj = J
		q = w
		ak = K
		goto d
	}
	gC = aD - 48
	ce = base.B2i32(9 < uint32(gC))
	d2 = gC
	di = 0
	goto aA
aB:
	if ce != 0 {
		gZ = ce
		aZ = d2
		g0 = aD
		a0 = aW
		dj = di
		goto aO
	}
	gD = 0
	goto aC
aE:
	gG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aX = gG
	ch = base.B2i32(gG == n6)
	goto aF
aG:
	gH = aX + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gH
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	d9 = gH
	ea = n8
	goto aJ
aH:
	ci = 0
	jy = 0
	oa = m.G1
	if oa == 2 {
		goto dm
	}
	i = b
	gI = ci
	gJ = ci
	jz = jy
dn:
	oi = m.G1
	if oi == 2 {
		goto do
	}
	gK = ci
dp:
	op = m.G1
	if op != 0 {
		goto dq
	}
	ts = *(*int64)(unsafe.Add(a, uint32(i)+96))
	gL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(i)+40))
	jA = *(*int64)(unsafe.Add(a, uint32(i)+88))
	ck = gM
	cl = gL
	bn = ts + base.I64_extend_i32_s(gL-gM)
	jB = jA
	gN = base.B2i32(jA == 0)
dr:
	oq = m.G1
	gO = 0
	if base.B2i32(gN|oq == gO)&base.B2i32(jB <= bn) == gO {
		goto ds
	}
	d3 = ck
	d4 = cl
dt:
	ox = m.G1
	if ox == 0 {
		goto du
	}
	d5 = d3
dv:
	oy = m.G1
	if oy == 0 {
		goto dw
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	oI = m.G1
	if oI == 1 {
		Q = aX
		R = cf
		S = cg
		T = ch
		aa = di
		U = P
		ab = I
		ac = J
		V = w
		ad = K
		W = z
		X = A
		Y = 4
		goto b
	}
	gT = d8
	goto aI
dm:
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = od - 20
	oe = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(oe)))
	of = *(*int32)(unsafe.Add(a, uint32(cj)))
	og = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	tr = *(*int64)(unsafe.Add(a, uint32(cj)+12))
	oh = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	i = of
	gI = oh
	gJ = og
	jz = tr
	goto dn
dx:
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = 0
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD + 4
	oE = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = i
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = ck
	*(*int64)(unsafe.Add(a, uint32(cn)+12)) = bn
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH + 20
	d8 = 0
	goto j
do:
	oj = m.G2
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = ol - 4
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	gK = oo
	goto dp
dq:
	ck = gI
	cl = gJ
	bn = jz
	jB = jy
	gN = ci
	goto dr
ds:
	or = m.G1
	gP = 0
	if base.B2i32(or == gP)|base.B2i32(gK == gP) != 0 {
		goto dy
	}
	cm = ck
dz:
	ou = m.G1
	if ou != 0 {
		goto dA
	}
	if 0 <= cm {
		d5 = cm
		goto dv
	}
	ov = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ow = *(*int32)(unsafe.Add(a, uint32(i)+40))
	gQ = ov
	gR = ow
dB:
	d3 = gR
	d4 = gQ
	goto dt
dy:
	m.StepsLeft = c - 1
	os = Fn12562(m, i)
	a = m.M
	c = m.StepsLeft
	ot = m.G1
	if ot == 1 {
		goto dx
	}
	cm = os
	goto dz
dA:
	gQ = cl
	gR = cm
	goto dB
du:
	*(*int64)(unsafe.Add(a, uint32(i)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = d4
	*(*int64)(unsafe.Add(a, uint32(i)+96)) = bn + base.I64_extend_i32_s(d3-d4)
	d8 = -1
	goto j
dw:
	jC = bn + 1
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	jD = *(*int64)(unsafe.Add(a, uint32(i)+88))
	if jD == 0 {
		d7 = d6
		goto z
	}
	jE = jD - jC
	if base.I64_extend_i32_s(d6-aY) <= jE {
		d7 = d6
		goto z
	}
	d7 = base.I32_wrap_i64(jE) + aY
z:
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = d7
	gS = *(*int32)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+96)) = jC + base.I64_extend_i32_s(gS-aY)
	if uint32(aY) <= uint32(gS) {
		goto dC
	}
dD:
	d8 = d5
	goto j
dC:
	*(*uint8)(unsafe.Add(a, uint32(aY-1))) = uint8(d5)
	goto dD
aK:
	co = cg*10 + cf
	eb = ea - 48
	gU = base.B2i32(9 < uint32(eb))
	if gU == 0 {
		goto dE
	}
	gW = gU
dF:
	gX = gW
	gY = eb
	ec = co
	goto aL
dE:
	gV = base.B2i32(uint32(co) < 429496729)
	if uint32(co) < 429496729 {
		gE = gV
		cf = eb
		cg = co
		gF = d9
		goto aD
	}
	gW = gV
	goto dF
aM:
	jF = di
	goto aN
aP:
	oM = base.B2i32(9 < uint32(aZ))
	if 9 < uint32(aZ) {
		aM = dj
		bi = w
		goto e
	}
	g1 = oM
	jG = dj * 10
	jH = base.I64_extend_i32_u(aZ)
	goto aQ
aS:
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cp = base.B2i32(g4 == oO)
	a1 = g4
	goto aT
aU:
	g5 = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g5
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	hi = g5
	aE = oQ
	goto aX
aV:
	cq = 0
	jI = 0
	oS = m.G1
	if oS == 2 {
		goto dG
	}
	j = b
	g6 = cq
	g7 = cq
	jJ = jI
dH:
	o0 = m.G1
	if o0 == 2 {
		goto dI
	}
	g8 = cq
dJ:
	o7 = m.G1
	if o7 != 0 {
		goto dK
	}
	tu = *(*int64)(unsafe.Add(a, uint32(j)+96))
	g9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(j)+40))
	jK = *(*int64)(unsafe.Add(a, uint32(j)+88))
	cs = ha
	ct = g9
	bq = tu + base.I64_extend_i32_s(g9-ha)
	jL = jK
	hb = base.B2i32(jK == 0)
dL:
	o8 = m.G1
	hc = 0
	if base.B2i32(hb|o8 == hc)&base.B2i32(jL <= bq) == hc {
		goto dM
	}
	ee = cs
	ef = ct
dN:
	pf = m.G1
	if pf == 0 {
		goto dO
	}
	eg = ee
dP:
	pg = m.G1
	if pg == 0 {
		goto dQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	pq = m.G1
	if pq == 1 {
		Q = cp
		R = ed
		S = a1
		T = a0
		aa = fc
		U = P
		ab = bo
		ac = bp
		V = w
		ad = dk
		W = z
		X = A
		Y = 5
		goto b
	}
	hh = ej
	goto aW
dG:
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV - 20
	oW = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(oW)))
	oX = *(*int32)(unsafe.Add(a, uint32(cr)))
	oY = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	tt = *(*int64)(unsafe.Add(a, uint32(cr)+12))
	oZ = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	j = oX
	g6 = oZ
	g7 = oY
	jJ = tt
	goto dH
dR:
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = 0
	pj = m.G2
	pk = m.G2
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = pl + 4
	pm = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = j
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = cs
	*(*int64)(unsafe.Add(a, uint32(cv)+12)) = bq
	pn = m.G2
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = pp + 20
	ej = 0
	goto k
dI:
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 - 4
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	g8 = o6
	goto dJ
dK:
	cs = g6
	ct = g7
	bq = jJ
	jL = jI
	hb = cq
	goto dL
dM:
	o9 = m.G1
	hd = 0
	if base.B2i32(o9 == hd)|base.B2i32(g8 == hd) != 0 {
		goto dS
	}
	cu = cs
dT:
	pc = m.G1
	if pc != 0 {
		goto dU
	}
	if 0 <= cu {
		eg = cu
		goto dP
	}
	pd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pe = *(*int32)(unsafe.Add(a, uint32(j)+40))
	he = pd
	hf = pe
dV:
	ee = hf
	ef = he
	goto dN
dS:
	m.StepsLeft = c - 1
	pa = Fn12562(m, j)
	a = m.M
	c = m.StepsLeft
	pb = m.G1
	if pb == 1 {
		goto dR
	}
	cu = pa
	goto dT
dU:
	he = ct
	hf = cu
	goto dV
dO:
	*(*int64)(unsafe.Add(a, uint32(j)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = ef
	*(*int64)(unsafe.Add(a, uint32(j)+96)) = bq + base.I64_extend_i32_s(ee-ef)
	ej = -1
	goto k
dQ:
	jM = bq + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	jN = *(*int64)(unsafe.Add(a, uint32(j)+88))
	if jN == 0 {
		ei = eh
		goto A
	}
	jO = jN - jM
	if base.I64_extend_i32_s(eh-a2) <= jO {
		ei = eh
		goto A
	}
	ei = base.I32_wrap_i64(jO) + a2
A:
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = ei
	hg = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+96)) = jM + base.I64_extend_i32_s(hg-a2)
	if uint32(a2) <= uint32(hg) {
		goto dW
	}
dX:
	ej = eg
	goto k
dW:
	*(*uint8)(unsafe.Add(a, uint32(a2-1))) = uint8(eg)
	goto dX
aY:
	av = bo + bp
	ek = aE - 48
	hj = base.B2i32(9 < uint32(ek))
	if hj == 0 {
		goto dY
	}
	hk = hj
dZ:
	if 9 < uint32(ek) {
		aM = av
		bi = w
		goto e
	}
	r = 10
	D = hk
	B = aE
	E = a0
	x = av
	F = P
	L = bo
	N = bp
	u = w
	O = dk
	G = z
	H = A
	goto a
d0:
	dl = av * 10
	fd = base.I64_extend_i32_u(ek)
	dm = fd ^ -1
	hl = base.B2i32(uint64(dl) <= uint64(dm))
	if uint64(dl) <= uint64(dm) {
		g2 = hl
		ed = el
		g3 = aE
		fc = av
		bo = dl
		bp = fd
		dk = dm
		goto aR
	}
	hm = hl
	em = el
	fe = av
	ff = dl
	fg = fd
	fh = dm
	goto aZ
dY:
	el = base.B2i32(uint64(av) < 1844674407370955162)
	if uint64(av) < 1844674407370955162 {
		goto d0
	}
	hk = el
	goto dZ
a0:
	r = 10
	D = em
	B = aE
	E = a0
	x = fe
	F = P
	L = ff
	N = fg
	u = w
	O = fh
	G = z
	H = A
	goto a
a1:
	*(*int32)(unsafe.Add(a, _consts[77])) = 28
	ao = 0
	goto c
a2:
	et = cw
	goto a3
a4:
	if et == 0 {
		goto d1
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[76]))))
	if uint32(d) <= uint32(eu) {
		goto d2
	}
	ho = int32(uint32(d*23)>>5) & 7
	pw = int32(*(*int8)(unsafe.Add(a, uint32(ho)+uint32(_consts[78]))))
	hp = eu
	hq = ho
	hr = 0
	ae = pw
	goto a5
d1:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[76]))))
	hn = base.B2i32(uint32(cx) < uint32(d))
	if uint32(cx) < uint32(d) {
		h5 = hn
		h6 = ai
		h7 = cx
		fo = aH
		h8 = aq
		dp = ag
		dq = aj
		dr = ak
		as = z
		at = A
		goto bq
	}
	r = d
	D = hn
	B = ai
	E = cx
	x = 0
	F = aq
	L = ag
	N = aj
	u = q
	O = ak
	G = z
	H = A
	goto a
d2:
	r = d
	D = eu
	B = ai
	E = a3
	x = 0
	F = aq
	L = ag
	N = aj
	u = q
	O = ak
	G = z
	H = A
	goto a
a7:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	py = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a4 = hu
	cA = base.B2i32(hu == py)
	goto a8
a9:
	hv = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hv
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	hI = hv
	aF = pA
	goto bc
ba:
	cB = 0
	jP = 0
	pC = m.G1
	if pC == 2 {
		goto d3
	}
	k = b
	hw = cB
	hx = cB
	jQ = jP
d4:
	pK = m.G1
	if pK == 2 {
		goto d5
	}
	hy = cB
d6:
	pR = m.G1
	if pR != 0 {
		goto d7
	}
	tw = *(*int64)(unsafe.Add(a, uint32(k)+96))
	hz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(k)+40))
	jR = *(*int64)(unsafe.Add(a, uint32(k)+88))
	cD = hA
	cE = hz
	br = tw + base.I64_extend_i32_s(hz-hA)
	jS = jR
	hB = base.B2i32(jR == 0)
d8:
	pS = m.G1
	hC = 0
	if base.B2i32(hB|pS == hC)&base.B2i32(jS <= br) == hC {
		goto d9
	}
	ew = cD
	ex = cE
ea:
	pZ = m.G1
	if pZ == 0 {
		goto eb
	}
	ey = ew
ec:
	p0 = m.G1
	if p0 == 0 {
		goto ed
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	qa = m.G1
	if qa == 1 {
		Q = d
		R = cy
		S = a4
		T = cz
		aa = aH
		U = cA
		ab = ag
		ac = aj
		V = q
		ad = ak
		W = ae
		X = ev
		Y = 6
		goto b
	}
	hH = eB
	goto bb
d3:
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF - 20
	pG = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(pG)))
	pH = *(*int32)(unsafe.Add(a, uint32(cC)))
	pI = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	tv = *(*int64)(unsafe.Add(a, uint32(cC)+12))
	pJ = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	k = pH
	hw = pJ
	hx = pI
	jQ = tv
	goto d4
ee:
	p1 = m.G2
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = 0
	p3 = m.G2
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = p5 + 4
	p6 = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = k
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = cD
	*(*int64)(unsafe.Add(a, uint32(cG)+12)) = br
	p7 = m.G2
	p8 = m.G2
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = p9 + 20
	eB = 0
	goto l
d5:
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN - 4
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	hy = pQ
	goto d6
d7:
	cD = hw
	cE = hx
	br = jQ
	jS = jP
	hB = cB
	goto d8
d9:
	pT = m.G1
	hD = 0
	if base.B2i32(pT == hD)|base.B2i32(hy == hD) != 0 {
		goto ef
	}
	cF = cD
eg:
	pW = m.G1
	if pW != 0 {
		goto eh
	}
	if 0 <= cF {
		ey = cF
		goto ec
	}
	pX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	pY = *(*int32)(unsafe.Add(a, uint32(k)+40))
	hE = pX
	hF = pY
ei:
	ew = hF
	ex = hE
	goto ea
ef:
	m.StepsLeft = c - 1
	pU = Fn12562(m, k)
	a = m.M
	c = m.StepsLeft
	pV = m.G1
	if pV == 1 {
		goto ee
	}
	cF = pU
	goto eg
eh:
	hE = cE
	hF = cF
	goto ei
eb:
	*(*int64)(unsafe.Add(a, uint32(k)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(k)+84)) = ex
	*(*int64)(unsafe.Add(a, uint32(k)+96)) = br + base.I64_extend_i32_s(ew-ex)
	eB = -1
	goto l
ed:
	jT = br + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(k)+8))
	jU = *(*int64)(unsafe.Add(a, uint32(k)+88))
	if jU == 0 {
		eA = ez
		goto B
	}
	jV = jU - jT
	if base.I64_extend_i32_s(ez-a5) <= jV {
		eA = ez
		goto B
	}
	eA = base.I32_wrap_i64(jV) + a5
B:
	*(*int32)(unsafe.Add(a, uint32(k)+84)) = eA
	hG = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+96)) = jT + base.I64_extend_i32_s(hG-a5)
	if uint32(a5) <= uint32(hG) {
		goto ej
	}
ek:
	eB = ey
	goto l
ej:
	*(*uint8)(unsafe.Add(a, uint32(a5-1))) = uint8(ey)
	goto ek
bd:
	cH = cz << (uint(ae) % 32)
	hJ = int32(int64(cH) | int64(cy))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[76]))))
	eD = base.B2i32(uint32(d) <= uint32(eC))
	if eD == 0 {
		goto el
	}
	hL = cH
em:
	cI = eC
	cJ = hJ
	ar = hL
	an = eD
	goto be
el:
	hK = base.B2i32(uint32(cH) < 134217728)
	if uint32(cH) < 134217728 {
		cy = eC
		hs = aF
		cz = hJ
		ht = hK
		ev = eD
		goto a6
	}
	hL = hK
	goto em
bf:
	bs = base.I64_extend_i32_u(cJ)
	if an != 0 {
		r = d
		D = cI
		B = aF
		E = cJ
		x = bs
		F = ar
		L = ag
		N = aj
		u = q
		O = ak
		G = ae
		H = an
		goto a
	}
	fm = base.I64_extend_i32_u(ae)
	dn = int64(base.Ui64(int64(-1)) >> (uint(fm) % 64))
	hM = base.B2i32(uint64(dn) < uint64(bs))
	if uint64(dn) < uint64(bs) {
		r = d
		D = cI
		B = aF
		E = hM
		x = bs
		F = ar
		L = ag
		N = fm
		u = q
		O = dn
		G = ae
		H = an
		goto a
	}
	hN = hM
	jW = bs
	aI = fm
	aw = dn
	goto bg
bi:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qe = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cL = base.B2i32(hP == qe)
	a6 = hP
	ax = base.I64_extend_i32_u(eE) & 255
	goto bj
bk:
	hQ = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hQ
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	h3 = hQ
	aG = qg
	goto bn
bl:
	cM = 0
	jY = 0
	qi = m.G1
	if qi == 2 {
		goto en
	}
	l = b
	hR = cM
	hS = cM
	jZ = jY
eo:
	qq = m.G1
	if qq == 2 {
		goto ep
	}
	hT = cM
eq:
	qx = m.G1
	if qx != 0 {
		goto er
	}
	ty = *(*int64)(unsafe.Add(a, uint32(l)+96))
	hU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(l)+40))
	j0 = *(*int64)(unsafe.Add(a, uint32(l)+88))
	cO = hV
	cP = hU
	bt = ty + base.I64_extend_i32_s(hU-hV)
	j1 = j0
	hW = base.B2i32(j0 == 0)
es:
	qy = m.G1
	hX = 0
	if base.B2i32(hW|qy == hX)&base.B2i32(j1 <= bt) == hX {
		goto et
	}
	eF = cO
	eG = cP
eu:
	qF = m.G1
	if qF == 0 {
		goto ev
	}
	eH = eF
ew:
	qG = m.G1
	if qG == 0 {
		goto ex
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	qQ = m.G1
	if qQ == 1 {
		Q = d
		R = cL
		S = a6
		T = cK
		aa = do
		U = ar
		ab = ax
		ac = aI
		V = q
		ad = aw
		W = ae
		X = an
		Y = 7
		goto b
	}
	h2 = eK
	goto bm
en:
	qj = m.G2
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = ql - 20
	qm = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(qm)))
	qn = *(*int32)(unsafe.Add(a, uint32(cN)))
	qo = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	tx = *(*int64)(unsafe.Add(a, uint32(cN)+12))
	qp = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	l = qn
	hR = qp
	hS = qo
	jZ = tx
	goto eo
ey:
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qI))) = 0
	qJ = m.G2
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = qL + 4
	qM = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = l
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(cR)+8)) = cO
	*(*int64)(unsafe.Add(a, uint32(cR)+12)) = bt
	qN = m.G2
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = qP + 20
	eK = 0
	goto m
ep:
	qr = m.G2
	qs = m.G2
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(qr))) = qt - 4
	qu = m.G2
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	hT = qw
	goto eq
er:
	cO = hR
	cP = hS
	bt = jZ
	j1 = jY
	hW = cM
	goto es
et:
	qz = m.G1
	hY = 0
	if base.B2i32(qz == hY)|base.B2i32(hT == hY) != 0 {
		goto ez
	}
	cQ = cO
eA:
	qC = m.G1
	if qC != 0 {
		goto eB
	}
	if 0 <= cQ {
		eH = cQ
		goto ew
	}
	qD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	qE = *(*int32)(unsafe.Add(a, uint32(l)+40))
	hZ = qD
	h0 = qE
eC:
	eF = h0
	eG = hZ
	goto eu
ez:
	m.StepsLeft = c - 1
	qA = Fn12562(m, l)
	a = m.M
	c = m.StepsLeft
	qB = m.G1
	if qB == 1 {
		goto ey
	}
	cQ = qA
	goto eA
eB:
	hZ = cP
	h0 = cQ
	goto eC
ev:
	*(*int64)(unsafe.Add(a, uint32(l)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l)+84)) = eG
	*(*int64)(unsafe.Add(a, uint32(l)+96)) = bt + base.I64_extend_i32_s(eF-eG)
	eK = -1
	goto m
ex:
	j2 = bt + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	j3 = *(*int64)(unsafe.Add(a, uint32(l)+88))
	if j3 == 0 {
		eJ = eI
		goto C
	}
	j4 = j3 - j2
	if base.I64_extend_i32_s(eI-a7) <= j4 {
		eJ = eI
		goto C
	}
	eJ = base.I32_wrap_i64(j4) + a7
C:
	*(*int32)(unsafe.Add(a, uint32(l)+84)) = eJ
	h1 = *(*int32)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(l)+96)) = j2 + base.I64_extend_i32_s(h1-a7)
	if uint32(a7) <= uint32(h1) {
		goto eD
	}
eE:
	eK = eH
	goto m
eD:
	*(*uint8)(unsafe.Add(a, uint32(a7-1))) = uint8(eH)
	goto eE
bo:
	bu = ax | do<<(uint(aI)%64)
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[76]))))
	if uint32(d) <= uint32(cS) {
		r = d
		D = cS
		B = aG
		E = cK
		x = bu
		F = ar
		L = ax
		N = aI
		u = q
		O = aw
		G = ae
		H = an
		goto a
	}
	h4 = base.B2i32(uint64(bu) <= uint64(aw))
	if uint64(bu) <= uint64(aw) {
		eE = cS
		hO = aG
		cK = h4
		do = bu
		jX = ax
		goto bh
	}
	eL = cS
	eM = h4
	fn = bu
	goto bp
br:
	h9 = h5
	goto bs
bu:
	ic = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a8 = ic
	cV = base.B2i32(ic == qV)
	goto bv
bw:
	id = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = id
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	ir = id
	ba = qX
	goto bz
bx:
	cW = 0
	j5 = 0
	qZ = m.G1
	if qZ == 2 {
		goto eF
	}
	n = b
	ie = cW
	ig = cW
	j6 = j5
eG:
	q7 = m.G1
	if q7 == 2 {
		goto eH
	}
	ih = cW
eI:
	re = m.G1
	if re != 0 {
		goto eJ
	}
	tA = *(*int64)(unsafe.Add(a, uint32(n)+96))
	ii = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(n)+40))
	j7 = *(*int64)(unsafe.Add(a, uint32(n)+88))
	cY = ij
	cZ = ii
	bv = tA + base.I64_extend_i32_s(ii-ij)
	j8 = j7
	ik = base.B2i32(j7 == 0)
eK:
	rf = m.G1
	il = 0
	if base.B2i32(ik|rf == il)&base.B2i32(j8 <= bv) == il {
		goto eL
	}
	eN = cY
	eO = cZ
eM:
	rm = m.G1
	if rm == 0 {
		goto eN
	}
	eP = eN
eO:
	rn = m.G1
	if rn == 0 {
		goto eP
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	rx = m.G1
	if rx == 1 {
		Q = d
		R = cT
		S = a8
		T = cU
		aa = fo
		U = cV
		ab = dp
		ac = dq
		V = q
		ad = dr
		W = as
		X = at
		Y = 8
		goto b
	}
	iq = eS
	goto by
eF:
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 - 20
	q3 = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(q3)))
	q4 = *(*int32)(unsafe.Add(a, uint32(cX)))
	q5 = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	tz = *(*int64)(unsafe.Add(a, uint32(cX)+12))
	q6 = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	n = q4
	ie = q6
	ig = q5
	j6 = tz
	goto eG
eQ:
	ro = m.G2
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(rp))) = 0
	rq = m.G2
	rr = m.G2
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(rq))) = rs + 4
	rt = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = n
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = cY
	*(*int64)(unsafe.Add(a, uint32(c1)+12)) = bv
	ru = m.G2
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	*(*int32)(unsafe.Add(a, uint32(ru))) = rw + 20
	eS = 0
	goto n
eH:
	q8 = m.G2
	q9 = m.G2
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = ra - 4
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	ih = rd
	goto eI
eJ:
	cY = ie
	cZ = ig
	bv = j6
	j8 = j5
	ik = cW
	goto eK
eL:
	rg = m.G1
	im = 0
	if base.B2i32(rg == im)|base.B2i32(ih == im) != 0 {
		goto eR
	}
	c0 = cY
eS:
	rj = m.G1
	if rj != 0 {
		goto eT
	}
	if 0 <= c0 {
		eP = c0
		goto eO
	}
	rk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	rl = *(*int32)(unsafe.Add(a, uint32(n)+40))
	in = rk
	io = rl
eU:
	eN = io
	eO = in
	goto eM
eR:
	m.StepsLeft = c - 1
	rh = Fn12562(m, n)
	a = m.M
	c = m.StepsLeft
	ri = m.G1
	if ri == 1 {
		goto eQ
	}
	c0 = rh
	goto eS
eT:
	in = cZ
	io = c0
	goto eU
eN:
	*(*int64)(unsafe.Add(a, uint32(n)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(n)+84)) = eO
	*(*int64)(unsafe.Add(a, uint32(n)+96)) = bv + base.I64_extend_i32_s(eN-eO)
	eS = -1
	goto n
eP:
	j9 = bv + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ka = *(*int64)(unsafe.Add(a, uint32(n)+88))
	if ka == 0 {
		eR = eQ
		goto D
	}
	kb = ka - j9
	if base.I64_extend_i32_s(eQ-a9) <= kb {
		eR = eQ
		goto D
	}
	eR = base.I32_wrap_i64(kb) + a9
D:
	*(*int32)(unsafe.Add(a, uint32(n)+84)) = eR
	ip = *(*int32)(unsafe.Add(a, uint32(n)+40))
	*(*int64)(unsafe.Add(a, uint32(n)+96)) = j9 + base.I64_extend_i32_s(ip-a9)
	if uint32(a9) <= uint32(ip) {
		goto eV
	}
eW:
	eS = eP
	goto n
eV:
	*(*uint8)(unsafe.Add(a, uint32(a9-1))) = uint8(eP)
	goto eW
bA:
	eT = cU + d*cT
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[76]))))
	eV = base.B2i32(uint32(d) <= uint32(eU))
	if base.B2i32(eV == 0)&base.B2i32(uint32(eT) < 119304647) != 0 {
		cT = eT
		ia = ba
		cU = eU
		ib = eV
		goto bt
	}
	c2 = eT
	eW = eU
	au = eV
	goto bB
bC:
	kc = base.I64_extend_i32_u(c2)
	if au != 0 {
		r = d
		D = c2
		B = ba
		E = eW
		x = kc
		F = au
		L = dp
		N = dq
		u = q
		O = dr
		G = as
		H = at
		goto a
	}
	kd = kc
	al = base.I64_extend_i32_u(d)
	goto bD
bF:
	ds = bw * al
	dt = base.I64_extend_i32_u(bb) & 255
	rB = base.B2i32(uint64(dt^-1) < uint64(ds))
	if uint64(dt^-1) < uint64(ds) {
		r = d
		D = rB
		B = eX
		E = bb
		x = bw
		F = au
		L = al
		N = ds
		u = q
		O = dt
		G = as
		H = at
		goto a
	}
	it = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c3 = base.B2i32(it == rC)
	bc = it
	bx = ds
	aJ = dt
	goto bG
bH:
	iu = bc + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iu
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	iH = iu
	be = rE
	goto bK
bI:
	c4 = 0
	kg = 0
	rG = m.G1
	if rG == 2 {
		goto eX
	}
	o = b
	iv = c4
	iw = c4
	kh = kg
eY:
	rO = m.G1
	if rO == 2 {
		goto eZ
	}
	ix = c4
e0:
	rV = m.G1
	if rV != 0 {
		goto e1
	}
	tC = *(*int64)(unsafe.Add(a, uint32(o)+96))
	iy = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iz = *(*int32)(unsafe.Add(a, uint32(o)+40))
	ki = *(*int64)(unsafe.Add(a, uint32(o)+88))
	c6 = iz
	c7 = iy
	by = tC + base.I64_extend_i32_s(iy-iz)
	kj = ki
	iA = base.B2i32(ki == 0)
e2:
	rW = m.G1
	iB = 0
	if base.B2i32(iA|rW == iB)&base.B2i32(kj <= by) == iB {
		goto e3
	}
	eY = c6
	eZ = c7
e4:
	r3 = m.G1
	if r3 == 0 {
		goto e5
	}
	e0 = eY
e6:
	r4 = m.G1
	if r4 == 0 {
		goto e7
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	se = m.G1
	if se == 1 {
		Q = d
		R = c3
		S = bc
		T = bb
		aa = bw
		U = au
		ab = al
		ac = bx
		V = q
		ad = aJ
		W = as
		X = at
		Y = 9
		goto b
	}
	iG = e3
	goto bJ
eX:
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ - 20
	rK = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(rK)))
	rL = *(*int32)(unsafe.Add(a, uint32(c5)))
	rM = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	tB = *(*int64)(unsafe.Add(a, uint32(c5)+12))
	rN = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	o = rL
	iv = rN
	iw = rM
	kh = tB
	goto eY
e8:
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = 0
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 + 4
	sa = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(sa)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = o
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(c9)+8)) = c6
	*(*int64)(unsafe.Add(a, uint32(c9)+12)) = by
	sb = m.G2
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sb))) = sd + 20
	e3 = 0
	goto o
eZ:
	rP = m.G2
	rQ = m.G2
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	*(*int32)(unsafe.Add(a, uint32(rP))) = rR - 4
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	ix = rU
	goto e0
e1:
	c6 = iv
	c7 = iw
	by = kh
	kj = kg
	iA = c4
	goto e2
e3:
	rX = m.G1
	iC = 0
	if base.B2i32(rX == iC)|base.B2i32(ix == iC) != 0 {
		goto e9
	}
	c8 = c6
fa:
	r0 = m.G1
	if r0 != 0 {
		goto fb
	}
	if 0 <= c8 {
		e0 = c8
		goto e6
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	r2 = *(*int32)(unsafe.Add(a, uint32(o)+40))
	iD = r1
	iE = r2
fc:
	eY = iE
	eZ = iD
	goto e4
e9:
	m.StepsLeft = c - 1
	rY = Fn12562(m, o)
	a = m.M
	c = m.StepsLeft
	rZ = m.G1
	if rZ == 1 {
		goto e8
	}
	c8 = rY
	goto fa
fb:
	iD = c7
	iE = c8
	goto fc
e5:
	*(*int64)(unsafe.Add(a, uint32(o)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(o)+84)) = eZ
	*(*int64)(unsafe.Add(a, uint32(o)+96)) = by + base.I64_extend_i32_s(eY-eZ)
	e3 = -1
	goto o
e7:
	kk = by + 1
	bd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	kl = *(*int64)(unsafe.Add(a, uint32(o)+88))
	if kl == 0 {
		e2 = e1
		goto E
	}
	km = kl - kk
	if base.I64_extend_i32_s(e1-bd) <= km {
		e2 = e1
		goto E
	}
	e2 = base.I32_wrap_i64(km) + bd
E:
	*(*int32)(unsafe.Add(a, uint32(o)+84)) = e2
	iF = *(*int32)(unsafe.Add(a, uint32(o)+40))
	*(*int64)(unsafe.Add(a, uint32(o)+96)) = kk + base.I64_extend_i32_s(iF-bd)
	if uint32(bd) <= uint32(iF) {
		goto fd
	}
fe:
	e3 = e0
	goto o
fd:
	*(*uint8)(unsafe.Add(a, uint32(bd-1))) = uint8(e0)
	goto fe
bL:
	aK = bx + aJ
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[76]))))
	sg = base.B2i32(uint32(d) <= uint32(bf))
	if uint32(d) <= uint32(bf) {
		r = d
		D = sg
		B = be
		E = bf
		x = aK
		F = au
		L = al
		N = bx
		u = q
		O = aJ
		G = as
		H = at
		goto a
	}
	kn = 0
	aL = 32
	ko = int64(uint64(aK) >> (uint(aL) % 64))
	kp = int64(uint64(al) >> (uint(aL) % 64))
	du = 4294967295
	kq = aK & du
	kr = al & du
	ks = kq * kr
	kt = int64(uint64(ks)>>(uint(aL)%64)) + kq*kp
	ku = kr*ko + kt&du
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = al*kn + kn*aK + ko*kp + int64(uint64(kt)>>(uint(aL)%64)) + int64(uint64(ku)>>(uint(aL)%64))
	*(*int64)(unsafe.Add(a, uint32(aA))) = ks&du | ku<<(uint(aL)%64)
	dv = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	iI = base.B2i32(dv == 0)
	if dv == 0 {
		is = iI
		eX = be
		bb = bf
		bw = aK
		ke = dv
		kf = aJ
		goto bE
	}
	iJ = iI
	iK = bf
	kv = aK
	kw = dv
	goto bM
bN:
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[76]))))
	si = base.B2i32(uint32(r) <= uint32(iL))
	if uint32(r) <= uint32(iL) {
		aM = x
		bi = u
		goto e
	}
	iM = si
	goto bO
bQ:
	bg = iN
	iP = e4
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg + 1
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	fb = sm
	goto bV
bT:
	da = 0
	kx = 0
	so = m.G1
	if so == 2 {
		goto ff
	}
	p = b
	iQ = da
	iR = da
	ky = kx
fg:
	sw = m.G1
	if sw == 2 {
		goto fh
	}
	iS = da
fi:
	sD = m.G1
	if sD != 0 {
		goto fj
	}
	tE = *(*int64)(unsafe.Add(a, uint32(p)+96))
	iT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(p)+40))
	kz = *(*int64)(unsafe.Add(a, uint32(p)+88))
	dc = iU
	dd = iT
	bz = tE + base.I64_extend_i32_s(iT-iU)
	kA = kz
	iV = base.B2i32(kz == 0)
fk:
	sE = m.G1
	iW = 0
	if base.B2i32(iV|sE == iW)&base.B2i32(kA <= bz) == iW {
		goto fl
	}
	e5 = dc
	e6 = dd
fm:
	sL = m.G1
	if sL == 0 {
		goto fn
	}
	e7 = e5
fo:
	sM = m.G1
	if sM == 0 {
		goto fp
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	sW = m.G1
	if sW == 1 {
		Q = r
		R = e4
		S = bg
		T = E
		aa = x
		U = F
		ab = L
		ac = N
		V = u
		ad = O
		W = G
		X = H
		Y = 10
		goto b
	}
	i1 = fa
	goto bU
ff:
	sp = m.G2
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sr - 20
	ss = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(ss)))
	st = *(*int32)(unsafe.Add(a, uint32(db)))
	su = *(*int32)(unsafe.Add(a, uint32(db)+4))
	tD = *(*int64)(unsafe.Add(a, uint32(db)+12))
	sv = *(*int32)(unsafe.Add(a, uint32(db)+8))
	p = st
	iQ = sv
	iR = su
	ky = tD
	goto fg
fq:
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	*(*int32)(unsafe.Add(a, uint32(sO))) = 0
	sP = m.G2
	sQ = m.G2
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	*(*int32)(unsafe.Add(a, uint32(sP))) = sR + 4
	sS = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(df))) = p
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = dd
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = dc
	*(*int64)(unsafe.Add(a, uint32(df)+12)) = bz
	sT = m.G2
	sU = m.G2
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	*(*int32)(unsafe.Add(a, uint32(sT))) = sV + 20
	fa = 0
	goto p
fh:
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz - 4
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	iS = sC
	goto fi
fj:
	dc = iQ
	dd = iR
	bz = ky
	kA = kx
	iV = da
	goto fk
fl:
	sF = m.G1
	iX = 0
	if base.B2i32(sF == iX)|base.B2i32(iS == iX) != 0 {
		goto fr
	}
	de = dc
fs:
	sI = m.G1
	if sI != 0 {
		goto ft
	}
	if 0 <= de {
		e7 = de
		goto fo
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	sK = *(*int32)(unsafe.Add(a, uint32(p)+40))
	iY = sJ
	iZ = sK
fu:
	e5 = iZ
	e6 = iY
	goto fm
fr:
	m.StepsLeft = c - 1
	sG = Fn12562(m, p)
	a = m.M
	c = m.StepsLeft
	sH = m.G1
	if sH == 1 {
		goto fq
	}
	de = sG
	goto fs
ft:
	iY = dd
	iZ = de
	goto fu
fn:
	*(*int64)(unsafe.Add(a, uint32(p)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(p)+84)) = e6
	*(*int64)(unsafe.Add(a, uint32(p)+96)) = bz + base.I64_extend_i32_s(e5-e6)
	fa = -1
	goto p
fp:
	kB = bz + 1
	bh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	kC = *(*int64)(unsafe.Add(a, uint32(p)+88))
	if kC == 0 {
		e9 = e8
		goto F
	}
	kD = kC - kB
	if base.I64_extend_i32_s(e8-bh) <= kD {
		e9 = e8
		goto F
	}
	e9 = base.I32_wrap_i64(kD) + bh
F:
	*(*int32)(unsafe.Add(a, uint32(p)+84)) = e9
	i0 = *(*int32)(unsafe.Add(a, uint32(p)+40))
	*(*int64)(unsafe.Add(a, uint32(p)+96)) = kB + base.I64_extend_i32_s(i0-bh)
	if uint32(bh) <= uint32(i0) {
		goto fv
	}
fw:
	fa = e7
	goto p
fv:
	*(*uint8)(unsafe.Add(a, uint32(bh-1))) = uint8(e7)
	goto fw
bW:
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(fb)+uint32(_consts[76]))))
	sY = base.B2i32(uint32(i2) < uint32(r))
	if uint32(i2) < uint32(r) {
		e4 = sY
		iN = fb
		goto bP
	}
	goto bX
bY:
	*(*int32)(unsafe.Add(a, _consts[77])) = 68
	if af&1 == 0 {
		goto fx
	}
	i3 = 0
fy:
	kE = af
	i4 = i3
	goto bZ
fx:
	i3 = u
	goto fy
b0:
	tF = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if 0 <= tF {
		goto fz
	}
fA:
	if uint64(aM) < uint64(af) {
		goto G
	}
	if base.I32_wrap_i64(af)&1 != 0 {
		goto H
	}
	if bi != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = 68
	ao = af - 1
	goto c
fz:
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s1 - 1
	goto fA
G:
	kF = base.I64_extend_i32_s(bi)
	kG = aM ^ kF - kF
	goto b1
H:
	if uint64(aM) <= uint64(af) {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = 68
	ao = af
	goto c
b2:
	m.G0 = aA + 16
	m.StepsLeft = c
	return ao
}
