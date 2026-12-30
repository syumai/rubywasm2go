package p90

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p80"
	"math"
	"unsafe"
)

func Fn344(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, cW, cX, cY, cZ, c0, B, c1, c2, c3, c4, c5, c6, c7, c8, c int32
	var ab, g, bL, bM, aW, bN, aX, c9, da, db, dc, dd, de, df, h, dg int32
	var dh, bO, bP, av, ac, e, di, bQ, dj, Q, aY, dk, aZ, a0, dl, a1 int32
	var ad, E, C, z, i, dm, dn, bR, bS, do, dp, dq, dr, ds, a2, dt int32
	var du, f, bT, dv, dw, dx, dy, dz, dA, dB, R, dC, a3, dD, dE, bU int32
	var bV, a4, dF, bW, dG, dH, bX, dI, dJ, S, dK, dL, bY, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, bZ, dV, dW, b0, dX, ae, af, dY, dZ, d0 int32
	var d1, d2, d3, a5, d4, d5, d6, d7, d8, b1, b2, b3, b4, a6, a7, d9 int32
	var ag, ea, eb, ec, ed, ee, ah, ef, eg, eh, ei, ej, ai, T, b5, b6 int32
	var a8, ek, el, em, en, eo, ep, eq, aw, er, es, b7, et, eu, a9, F int32
	var ev, ax, ew, b8, ex, ey, ay, ez, eA, az, eB, eC, b9, eD, ba, eE int32
	var eF, eG, bb, bc, bd, eH, ca, eI, eJ, eK, be, bf, bg, bh, bi, eL int32
	var eM, eN, eO, eP, eQ, aj, eR, eS, eT, cb, eU, eV, aA, eW, eX, aB int32
	var eY, eZ, e0, aC, e1, e2, aD, e3, e4, e5, I, e6, cc, t, bj, e7 int32
	var e8, bk, cd, G, ce, cf, cg, ch, ci, e9, aE, ak, U, fa, cj, fb int32
	var fc, aF, fd, ck, V, W, X, fe, bl, cl, al, H, d, am, Y, A int32
	var ff, an, aG, fg, fh, fi, fj, fk, J, u, fl, bm, fm, fn, fo, fp int32
	var fq, ao, fr, fs, ft, fu, fv, bn, bo, aH, cm, cn, fw, fx, fy, fz int32
	var fA, fB, fC, co, fD, fE, bp, cp, fF, fG, fH, bq, br, fI, cq, fJ int32
	var fK, cr, fL, fM, fN, fO, fP, fQ, fR, ap, fS, fT, fU, cs, fV, v int32
	var fW, ct, fX, fY, bs, fZ, f0, f1, K, L, Z, N, f2, f3, f4, f5 int32
	var bt, f6, f7, cu, cv, cw, cx, cy, cz, cA, f8, aI, f9, cB, ga, gb int32
	var aJ, gc, cC, aq, gd, ge, gf, cD, aK, ar, gg, as, aL, aM, aN, aO int32
	var aP, aQ, gh, cE, cF, gi, gj, gk, gl, gm, bu, gn, gp, gq, aR, bv int32
	var bw, gr, gs, gt, gu, gv, gw, gx, bx, gy, cG, gz, gA, by, gB, cH int32
	var gC, gD, cI, cJ, gE, gF, gG, gH, gI, gJ, bz, gK, gL, gM, gN, gO int32
	var cK, cL, bA, bB, bC, bD, bE, gP, gQ, aS, aT, gR, gS, gT, cM, cN int32
	var cO, cP, cQ, cR, cS, gU, gV, bF, gW, gX, gY, j, k, l, n, o int32
	var p, q, r, gZ, g0, g1, g2, g3, g4, D, g5, g6, g7 int32
	var g8, aU, at, g9, O, ha, hb, bG, bH, hc, bI, bJ, cT, hd, au, aa float64
	var x, cU, w, he, y, aV, bK, cV, s float64
	_ = eI
	P = 0
	cW = m.G1
	if cW == 2 {
		goto t
	}
	c = l0
	ab = l1
	g = l2
	bL = P
	bM = P
	aW = P
	bN = P
	aU = float64(0)
	aX = P
u:
	c9 = m.G1
	if c9 == 2 {
		goto v
	}
	h = P
w:
	dg = m.G1
	if dg == 0 {
		goto x
	}
	av = bL
	ac = bM
	e = bN
y:
	di = m.G1
	if di == 0 {
		goto z
	}
	ad = ab
	E = av
	C = ac
	z = aW
	at = aU
	i = aX
A:
	dm = m.G1
	if dm == 0 {
		goto B
	}
C:
	dn = m.G1
	bR = 0
	if base.B2i32(dn == bR)|base.B2i32(h == bR) != 0 {
		goto D
	}
	x = at
E:
	d8 = m.G1
	if d8 == 0 {
		goto F
	}
	a7 = ad
G:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(h == 1) != 0 {
		goto H
	}
I:
	eV = m.G1
	if eV != 0 {
		goto J
	}
	cU = float64(2.299161e+06)
K:
	aA = a7
	w = cU
g:
	eW = m.G1
	if eW == 0 {
		goto L
	}
	aB = aA
M:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(h == 2) != 0 {
		goto N
	}
	aC = aB
O:
	e1 = m.G1
	if e1 == 0 {
		goto P
	}
	aD = aC
Q:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(h == 3) != 0 {
		goto R
	}
	I = aD
S:
	e6 = m.G1
	if e6 == 0 {
		goto T
	}
	t = E
	bj = C
U:
	e7 = m.G1
	if e7 == 0 {
		goto V
	}
	aE = bj
	ak = z
	U = i
W:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(h == 4) != 0 {
		goto X
	}
	aF = aE
Y:
	fd = m.G1
	if fd == 0 {
		goto Z
	}
	V = aF
	W = ak
	X = U
d:
	fe = m.G1
	if fe == 0 {
		goto aa
	}
	cl = c
ab:
	al = cl
	H = I
	d = t
	am = V
	Y = W
	y = w
	A = X
e:
	ff = m.G1
	if ff == 0 {
		goto ac
	}
	an = al
	aG = am
ad:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(h == 5) != 0 {
		goto ae
	}
af:
	fi = m.G1
	if fi == 0 {
		goto ag
	}
	J = aG
	u = Y
ah:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(h == 6) != 0 {
		goto ai
	}
	v = H
aj:
	fW = m.G1
	if fW == 0 {
		goto ak
	}
	L = an
	Z = g
	N = u
al:
	f2 = m.G1
	if f2 == 0 {
		goto am
	}
an:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(h == 7) != 0 {
		goto ao
	}
h:
	f5 = m.G1
	if f5 == 0 {
		goto ap
	}
	bt = L
aq:
	f6 = m.G1
	if f6 == 0 {
		goto ar
	}
	aI = bt
as:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(h == 8) != 0 {
		goto at
	}
	aJ = aI
au:
	gc = m.G1
	if aJ != 0 {
		goto av
	}
	cC = 1
aw:
	if cC == 0 {
		aK = aJ
		ar = v
		goto i
	}
	aq = aJ
j:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(h == 9) != 0 {
		goto ax
	}
	cD = v
ay:
	aK = aq
	ar = cD
i:
	gg = m.G1
	if gg == 0 {
		goto az
	}
	as = aK
	aL = ar
	aM = Z
	aN = d
	aO = J
	aP = N
	aV = y
	aQ = A
l:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(h == 10) != 0 {
		goto aA
	}
aB:
	gO = m.G1
	if gO == 0 {
		goto aC
	}
	cK = as
	cL = aL
	bA = aM
	bB = aN
	bC = aO
	bD = aP
	bK = aV
	bE = aQ
aD:
	gP = m.G1
	if gP == 0 {
		goto aE
	}
	aS = cK
	aT = cL
aF:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(h == 11) != 0 {
		goto aG
	}
aH:
	gT = m.G1
	if gT == 0 {
		goto aI
	}
	cM = aS
	cN = aT
	cO = bA
	cP = bB
	cQ = bC
	cR = bD
	cV = bK
	cS = bE
aJ:
	gU = m.G1
	if gU == 0 {
		goto aK
	}
	bF = cM
aL:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(h == 12) != 0 {
		goto aM
	}
aN:
	gY = m.G1
	if gY == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 40
	c0 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(B)))
	c2 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(B)+24))
	g8 = *(*float64)(unsafe.Add(a, uint32(B)+28))
	c7 = *(*int32)(unsafe.Add(a, uint32(B)+36))
	c8 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c = c1
	ab = c8
	g = c2
	bL = c3
	bM = c4
	aW = c5
	bN = c6
	aU = g8
	aX = c7
	goto u
a:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = r
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = e
	*(*float64)(unsafe.Add(a, uint32(D)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = q
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 40
	m.StepsLeft = b
	return 0
v:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	h = df
	goto w
x:
	dh = m.G0
	bO = dh - 48
	m.G0 = bO
	bP = 0
	av = bP
	ac = base.B2i32(c < bP)
	e = bO
	goto y
z:
	if ac != 0 {
		as = c
		aL = ab
		aM = g
		aN = av
		aO = ac
		aP = aW
		aV = aU
		aQ = aX
		goto l
	}
	bQ = 2
	if c != 0 {
		goto aP
	}
	Q = av
	aY = bQ
aQ:
	if uint32(c) <= uint32(Q) {
		aZ = bQ
		a0 = Q
		goto aR
	}
	dk = *(*int32)(unsafe.Add(a, uint32(Q<<2+ab)))
	aZ = dk
	a0 = Q + 1
aR:
	dl = base.B2i32(a0 != c)
	if a0 != c {
		as = c
		aL = dl
		aM = g
		aN = Q
		aO = ac
		aP = aY
		aV = aU
		aQ = aZ
		goto l
	}
	a1 = 1
	ad = a1
	E = a1
	C = c - a1
	z = aY
	at = float64(2.299161e+06)
	i = aZ
	goto A
aP:
	dj = *(*int32)(unsafe.Add(a, uint32(ab)))
	Q = 1
	aY = dj
	goto aQ
B:
	switch C {
	case 0:
		aA = ad
		w = at
		goto g
	case 1:
	default:
		al = c
		H = ad
		d = E
		am = C
		Y = z
		y = at
		A = i
		goto e
	}
	goto C
D:
	bS = 0
	do = m.G1
	if do == 2 {
		goto aS
	}
	f = i
	bT = bS
	O = float64(0)
aT:
	dv = m.G1
	if dv == 2 {
		goto aU
	}
	R = bS
aV:
	dC = m.G1
	if dC != 0 {
		goto aW
	}
	a3 = base.B2i32(f == 0)
aX:
	dD = m.G1
	if dD == 0 {
		goto aY
	}
	a4 = a3
aZ:
	dF = m.G1
	bW = 0
	if base.B2i32(dF == bW)|base.B2i32(R == bW) != 0 {
		goto a0
	}
a1:
	dH = m.G1
	if dH == 0 {
		goto a2
	}
	bX = a4
a3:
	dI = m.G1
	if dI == 0 {
		goto a4
	}
	S = bX
a5:
	dK = m.G1
	if dK == 0 {
		goto a6
	}
a7:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(R == 1) != 0 {
		goto a8
	}
	bG = O
a9:
	dN = m.G1
	if dN == 0 {
		goto ba
	}
	bH = bG
bb:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(R == 2) != 0 {
		goto bc
	}
	bI = bH
bd:
	dQ = m.G1
	if dQ == 0 {
		goto be
	}
	bJ = bI
bf:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(R == 3) != 0 {
		goto bg
	}
bh:
	dT = m.G1
	if dT == 0 {
		goto bi
	}
	cT = bJ
bj:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(R == 4) != 0 {
		goto bk
	}
	b0 = f
bl:
	dX = m.G1
	if dX == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d7 = m.G1
	if d7 == 1 {
		j = c
		k = ad
		l = g
		n = E
		o = C
		p = z
		s = at
		q = i
		r = 0
		goto a
	}
	x = aa
	goto E
aS:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 16
	ds = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(a2)))
	g9 = *(*float64)(unsafe.Add(a, uint32(a2)+8))
	du = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	f = dt
	bT = du
	O = g9
	goto aT
c:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = af
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = f
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = ae
	*(*float64)(unsafe.Add(a, uint32(a5)+8)) = au
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 16
	aa = float64(0)
	goto b
aU:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	R = dB
	goto aV
aW:
	a3 = bT
	goto aX
aY:
	if a3 == 0 {
		goto bn
	}
bo:
	bU = 0
	bV = base.B2i32(f&1 == bU)
	if bV == bU {
		goto bp
	}
	a4 = bV
	goto aZ
bn:
	dE = base.B2i32(f&3 == 0)
	if f&3 == 0 {
		bX = dE
		goto a3
	}
	goto bo
bp:
	aa = base.F64_convert_i32_s(f >> 1)
	goto b
a0:
	m.StepsLeft = b - 1
	Fn5098(m, f, 25187701)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		ae = a4
		au = O
		af = 0
		goto c
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	dJ = *(*int32)(unsafe.Add(a, uint32(f)))
	S = dJ&31 - 4
	goto a5
a6:
	switch S {
	case 0:
		goto bq
	case 1:
		bJ = O
		goto bf
	default:
		cT = O
		goto bj
	case 6:
	case 11:
		bH = O
		goto bb
	}
	goto a7
bq:
	ha = *(*float64)(unsafe.Add(a, uint32(f+12)))
	aa = ha
	goto b
a8:
	m.StepsLeft = b - 1
	hb = Fn4233(m, f)
	a = m.M
	b = m.StepsLeft
	bY = 1
	dM = m.G1
	if dM == bY {
		ae = S
		au = O
		af = bY
		goto c
	}
	bG = hb
	goto a9
ba:
	aa = bG
	goto b
bc:
	m.StepsLeft = b - 1
	hc = Fn7645(m, f)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		ae = S
		au = bH
		af = 2
		goto c
	}
	bI = hc
	goto bd
be:
	aa = bI
	goto b
bg:
	m.StepsLeft = b - 1
	Fn5098(m, f, 25187701)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		ae = S
		au = bJ
		af = 3
		goto c
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	bZ = 4
	m.StepsLeft = b - 1
	dV = Fn7622(m, f, bZ, 25187701, 3505)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		ae = S
		au = cT
		af = bZ
		goto c
	}
	b0 = dV
	goto bl
bm:
	hd = *(*float64)(unsafe.Add(a, uint32(b0+12)))
	aa = hd
	goto b
F:
	b1 = base.F64_ne(x, x)
	if b1 != 0 {
		a6 = b1
		goto m
	}
	b2 = base.F64_eq(base.F64_abs(x), math.Float64frombits(uint64(0x7ff0000000000000)))
	if b2 != 0 {
		aA = b2
		w = x
		goto g
	}
	b3 = base.F64_lt(x, float64(2.298874e+06))
	if b3 != 0 {
		a6 = b3
		goto m
	}
	b4 = base.B2i32(base.F64_gt(x, float64(2.426355e+06)) == 0)
	if base.F64_gt(x, float64(2.426355e+06)) == 0 {
		aA = b4
		w = x
		goto g
	}
	a6 = b4
m:
	a7 = a6
	goto G
H:
	ag = 0
	ea = m.G1
	if ea == 2 {
		goto br
	}
	ai = 25288944
	T = ag
	b5 = ag
	b6 = ag
	a8 = ag
bs:
	ek = m.G1
	if ek == 2 {
		goto bt
	}
	aw = ag
bu:
	er = m.G1
	if er == 0 {
		goto bv
	}
	a9 = b5
	F = b6
bw:
	ev = m.G1
	if ev == 0 {
		goto bx
	}
	ax = a9
by:
	ew = m.G1
	b8 = 0
	if base.B2i32(ew == b8)|base.B2i32(aw == b8) != 0 {
		goto bz
	}
	ay = ax
bA:
	ez = m.G1
	if ez == 0 {
		goto bB
	}
	az = a8
bC:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(aw == 1) != 0 {
		goto bD
	}
	ba = T
bE:
	eE = m.G1
	if eE == 0 {
		goto bF
	}
	bb = ai
	bc = ba
	bd = ay
bG:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(aw == 2) != 0 {
		goto bH
	}
n:
	eK = m.G1
	if eK == 0 {
		goto bI
	}
o:
	cb = 1
	eU = m.G1
	if eU == cb {
		j = c
		k = a7
		l = g
		n = E
		o = C
		p = z
		s = x
		q = i
		r = cb
		goto a
	}
	goto I
br:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 20
	ee = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(ah)))
	eg = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = ef
	T = ej
	b5 = eg
	b6 = eh
	a8 = ei
	goto bs
k:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = bi
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = be
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = bh
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 20
	goto o
bt:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	aw = eq
	goto bu
bv:
	es = m.G0
	b7 = es - 16
	m.G0 = b7
	m.StepsLeft = b - 1
	et = Fn10976(m)
	a = m.M
	b = m.StepsLeft
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	a9 = base.B2i32(eu&-3 == 0)
	F = b7
	goto bw
bx:
	if a9 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = T
	ax = F + 8
	goto by
bz:
	m.StepsLeft = b - 1
	ex = Fn11098(m, ax)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		be = ai
		bf = T
		bg = ax
		bh = a8
		bi = 0
		goto k
	}
	ay = ex
	goto bA
bB:
	eA = *(*int32)(unsafe.Add(a, uint32(F)+8))
	az = eA
	goto bC
bD:
	m.StepsLeft = b - 1
	eC = Fn5044(m, 0, ay, az, ai, T)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	eD = m.G1
	if eD == b9 {
		be = ai
		bf = T
		bg = ay
		bh = az
		bi = b9
		goto k
	}
	ba = eC
	goto bE
bF:
	eF = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ba
	eG = *(*int32)(unsafe.Add(a, _consts[2]))
	bb = eF
	bc = eG
	bd = F + 12
	goto bG
bH:
	ca = 1
	m.StepsLeft = b - 1
	eI = Fn10953(m, bb, bc, ca, bd)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == ca {
		be = bb
		bf = bc
		bg = bd
		bh = az
		bi = 2
		goto k
	}
	goto n
bI:
	m.G0 = F + 16
	goto o
J:
	cU = x
	goto K
L:
	eX = *(*int32)(unsafe.Add(a, _consts[3]))
	aB = eX
	goto M
N:
	m.StepsLeft = b - 1
	eZ = Fn7598(m, z, aB)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		j = c
		k = aB
		l = g
		n = E
		o = C
		p = z
		s = w
		q = i
		r = 2
		goto a
	}
	aC = eZ
	goto O
P:
	e2 = base.B2i32(aC&-3 == 0)
	if aC&-3 == 0 {
		cK = c
		cL = e2
		bA = g
		bB = E
		bC = C
		bD = z
		bK = w
		bE = i
		goto aD
	}
	aD = e + 44
	goto Q
R:
	m.StepsLeft = b - 1
	e4 = Fn470(m, z, aD)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		j = c
		k = aD
		l = g
		n = E
		o = C
		p = z
		s = w
		q = i
		r = 3
		goto a
	}
	I = e4
	goto S
T:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+44))
	t = cc
	bj = base.B2i32(cc == 0)
	goto U
V:
	if bj != 0 {
		goto p
	}
	if t&3 != 0 {
		goto p
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(t)))
	G = e8 & 31
bJ:
	ce = G - 10
	switch ce {
	case 0:
		V = ce
		W = G
		X = i
		goto d
	default:
		ci = G
	case 5:
		goto bK
	case 11:
		goto bL
	}
bM:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 1
	e9 = *(*int32)(unsafe.Add(a, _consts[4]))
	aE = e + 32
	ak = ci
	U = e9
	goto W
bK:
	cg = *(*int32)(unsafe.Add(a, uint32(t+12)))
	ch = base.B2i32(cg != 1)
	if cg != 1 {
		V = ch
		W = G
		X = i
		goto d
	}
	al = c
	H = I
	d = 1
	am = ch
	Y = G
	y = w
	A = i
	goto e
bL:
	cf = base.B2i32(2 <= uint32(t))
	if 2 <= uint32(t) {
		V = cf
		W = G
		X = i
		goto d
	}
	al = c
	H = I
	d = 1
	am = cf
	Y = G
	y = w
	A = i
	goto e
p:
	bk = base.I32_rotl(t, int32(31))
	if int32(1)<<(uint(bk)%32)&43 != 0 {
		goto bN
	}
	cd = 0
bO:
	if cd != 0 {
		ci = bk
		goto bM
	}
	G = t&1 | 20
	goto bJ
bN:
	cd = base.B2i32(uint32(bk) <= 5)
	goto bO
X:
	cj = 1
	m.StepsLeft = b - 1
	fb = Fn10834(m, t, U, cj, aE)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == cj {
		j = c
		k = I
		l = g
		n = t
		o = aE
		p = ak
		s = w
		q = U
		r = 4
		goto a
	}
	aF = fb
	goto Y
Z:
	ck = base.B2i32(aF == 0)
	if aF == 0 {
		V = ck
		W = ak
		X = U
		goto d
	}
	al = c
	H = I
	d = 1
	am = ck
	Y = ak
	y = w
	A = U
	goto e
aa:
	he = *(*float64)(unsafe.Add(a, _consts[5]))
	bl = base.F64_lt(he, base.F64_convert_i32_u(c))
	if bl != 0 {
		cM = bl
		cN = I
		cO = g
		cP = t
		cQ = V
		cR = W
		cV = w
		cS = X
		goto aJ
	}
	cl = bl
	goto ab
ac:
	an = e + 36
	aG = e + 40
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn471(m, H, aG, an)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		j = an
		k = H
		l = g
		n = d
		o = aG
		p = Y
		s = y
		q = A
		r = 5
		goto a
	}
	goto af
ag:
	fj = *(*int32)(unsafe.Add(a, uint32(e)+40))
	fk = *(*int32)(unsafe.Add(a, uint32(e)+36))
	J = fk
	u = fj
	goto ah
ai:
	bm = 0
	fm = m.G1
	if fm == 2 {
		goto bP
	}
	bn = g
	bo = 36
	aH = 25600628
	cm = bm
	cn = bm
bQ:
	fw = m.G1
	if fw == 2 {
		goto bR
	}
	co = bm
bS:
	fD = m.G1
	if fD == 0 {
		goto bT
	}
	bq = cm
	br = cn
bU:
	fI = m.G1
	cq = 0
	if base.B2i32(fI == cq)|base.B2i32(co == cq) != 0 {
		goto bV
	}
	cr = aH
bW:
	fL = m.G1
	if fL == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fV = m.G1
	if fV == 1 {
		j = an
		k = H
		l = g
		n = d
		o = J
		p = u
		s = y
		q = A
		r = 6
		goto a
	}
	v = cs
	goto aj
bP:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 20
	fq = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(ao)))
	fs = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	bn = fr
	bo = fs
	aH = ft
	cm = fv
	cn = fu
	goto bQ
bY:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = 0
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bn
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = bq
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 20
	cs = 0
	goto q
bR:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	co = fC
	goto bS
bT:
	fE = m.G0
	bp = fE - 16
	m.G0 = bp
	m.StepsLeft = b - 1
	cp = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = cp
	fF = *(*int32)(unsafe.Add(a, uint32(cp+28)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF+12)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG+328)))
	bq = fH
	br = bp
	goto bU
bV:
	m.StepsLeft = b - 1
	fJ = Fn5613(m, bq, bn, bo, aH)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		goto bY
	}
	cr = fJ
	goto bW
bX:
	m.G0 = br + 16
	cs = cr
	goto q
ak:
	ct = v + 20
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if fX&1 == 0 {
		goto bZ
	}
	bs = ct
b0:
	if u == 0 {
		K = u
		goto f
	}
	if u&3 != 0 {
		K = u
		goto f
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if fZ&31 != 15 {
		K = u
		goto f
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(u+16)))
	if f0 != 3 {
		K = u
		goto f
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(u+12)))
	K = f1
f:
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = K
	L = bs
	Z = base.B2i32(K == 0)
	N = K
	goto al
bZ:
	fY = *(*int32)(unsafe.Add(a, uint32(ct)))
	bs = fY
	goto b0
am:
	if Z != 0 {
		goto h
	}
	if N&3 != 0 {
		goto h
	}
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5606(m, v, N)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		j = L
		k = v
		l = Z
		n = d
		o = J
		p = N
		s = y
		q = A
		r = 7
		goto a
	}
	goto h
ap:
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	*(*float32)(unsafe.Add(a, uint32(L)+12)) = base.F32_demote_f64(y)
	bt = base.B2i32(d == 0)
	goto aq
ar:
	if bt != 0 {
		goto r
	}
	if d&3 != 0 {
		goto r
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(d)))
	cw = f7 & 31
b1:
	cx = cw - 10
	switch cx {
	case 0:
		aq = cx
		goto j
	default:
	case 5:
		goto b2
	case 11:
		goto b3
	}
b4:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	f8 = *(*int32)(unsafe.Add(a, _consts[4]))
	aI = f8
	goto as
b2:
	cz = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cA = base.B2i32(cz != 1)
	if cz != 1 {
		aq = cA
		goto j
	}
	aK = cA
	ar = v
	goto i
b3:
	cy = base.B2i32(2 <= uint32(d))
	if 2 <= uint32(d) {
		aq = cy
		goto j
	}
	aK = cy
	ar = v
	goto i
r:
	cu = base.I32_rotl(d, int32(31))
	if int32(1)<<(uint(cu)%32)&43 != 0 {
		goto b5
	}
	cv = 0
b6:
	if cv != 0 {
		goto b4
	}
	cw = d&1 | 20
	goto b1
b5:
	cv = base.B2i32(uint32(cu) <= 5)
	goto b6
at:
	cB = 1
	m.StepsLeft = b - 1
	ga = Fn10834(m, d, aI, cB, e)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == cB {
		j = aI
		k = v
		l = Z
		n = d
		o = J
		p = N
		s = y
		q = A
		r = 8
		goto a
	}
	aJ = ga
	goto au
av:
	cC = gc
	goto aw
ax:
	m.StepsLeft = b - 1
	ge = Fn398(m, v, d)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		j = aq
		k = v
		l = Z
		n = d
		o = J
		p = N
		s = y
		q = A
		r = 9
		goto a
	}
	cD = ge
	goto ay
az:
	m.G0 = e + 48
	m.StepsLeft = b
	return ar
aA:
	cE = 0
	cF = 2
	gi = m.G1
	if gi == cF {
		goto b7
	}
	aR = as
	bv = cE
	bw = cF
b8:
	gr = m.G1
	if gr == 2 {
		goto b9
	}
	bx = cE
ca:
	gy = m.G1
	cG = 0
	if base.B2i32(gy == cG)|base.B2i32(bx == cG) != 0 {
		goto cb
	}
	by = aR
cc:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(bx == 1) != 0 {
		goto cd
	}
ce:
	gD = m.G1
	if gD == 0 {
		goto cf
	}
cg:
	gN = m.G1
	if gN == 1 {
		j = as
		k = aL
		l = aM
		n = aN
		o = aO
		p = aP
		s = aV
		q = aQ
		r = 10
		goto a
	}
	goto aB
b7:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 12
	gm = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(gm)))
	gn = *(*int32)(unsafe.Add(a, uint32(bu)))
	gp = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	aR = gn
	bv = gp
	bw = gq
	goto b8
s:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = cJ
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = cI
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = bw
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 12
	goto cg
b9:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	bx = gx
	goto ca
cb:
	m.StepsLeft = b - 1
	gz = Fn10800(m, aR, bv, bw)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		cI = aR
		cJ = 0
		goto s
	}
	by = gz
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn5210(m, by)
	a = m.M
	b = m.StepsLeft
	cH = 1
	gC = m.G1
	if gC == cH {
		cI = by
		cJ = cH
		goto s
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 25284613
	gQ = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = e + 16
	aT = gQ
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5036(m, aT, 25360572, aS)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		j = aS
		k = aT
		l = bA
		n = bB
		o = bC
		p = bD
		s = bK
		q = bE
		r = 11
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	gV = *(*int32)(unsafe.Add(a, _consts[6]))
	bF = gV
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5036(m, bF, 25230642, 0)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		j = bF
		k = cN
		l = cO
		n = cP
		o = cQ
		p = cR
		s = cV
		q = cS
		r = 12
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, bO, bP, bQ, bR, bS, e, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b, z, k, C, q, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, b6, b7, b8, b9, ca, cb, cc, D, cd, aS, aT, d, aU, r, l int32
	var aV, ab, ac, j, ad, ce, cf, A, cg, aW, ch, aX, aY, ci, cj, E int32
	var ck, ae, af, ag, ah, F, cl, s, n, cm, G, cn, co, aZ, a0, ai int32
	var a1, aj, a2, H, cp, cq, I, ak, al, a3, am, a4, B, t, an, ao int32
	var J, K, L, cr, ap, cs, ct, N, cu, a5, cv, a6, a7, O, a8, a9 int32
	var cw, ba, aq, P, bb, Q, ar, cx, cy, cz, bc, bd, R, S, be, cA int32
	var bf, bg, cB, bh, bi, bj, bk, u, bl, o, as, at, cC, bm, T, U int32
	var cD, V, cE, cF, cG, cH, W, cI, X, h, cJ, bn, cK, bo, cL, cM int32
	var bp, cN, cO, cP, cQ, au, cR, av, bq, aw, cS, cT, v, cU, br, ax int32
	var cV, cW, cX, bs, bt, g, Y, bu, Z, cY, cZ, p, c0, bv, bw, c1 int32
	var bx, by, c2, bz, bA, ay, c3, c4, bB, c5, c6, az, aA, c7, c8, c9 int32
	var bC, bD, da, db, aB, aC, aD, bE, bF, dc, dd, bG, w, x, y, bH int32
	var de, bI, bJ, bK, aa, bL, bM, bN, aE, aF, aG, aH, aI, aJ, df, dg int32
	var dh, di, dj, dk, f, dl, dm, dn int32
	var do, dp, dq, dr int64
	i = 0
	bO = m.G1
	if bO == 2 {
		goto k
	}
	b = l0
	z = l1
	k = l2
	C = l3
	q = l4
	aK = i
	aL = i
	aM = i
	aN = i
	aO = i
	aP = i
	aQ = i
	aR = i
l:
	b6 = m.G1
	if b6 == 2 {
		goto m
	}
	D = i
n:
	cd = m.G1
	if cd == 0 {
		goto o
	}
	aT = aK
	d = aN
	aU = aO
	r = aQ
	l = aR
p:
	aV = aT
	ab = aL
	ac = aM
	j = aU
	ad = aP
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ce = m.G1
	if ce == 0 {
		goto r
	}
	A = aV
s:
	cg = m.G1
	if A != 0 {
		goto t
	}
	aW = 1
u:
	if aW == 0 {
		ae = A
		goto f
	}
	ch = m.G1
	aX = 0
	if base.B2i32(ch == aX)|base.B2i32(D == aX) != 0 {
		goto v
	}
	E = A
w:
	ck = m.G1
	if ck == 0 {
		goto x
	}
	ae = E
f:
	af = ae
	ag = ab
	ah = ac
	F = ad
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cl = m.G1
	if cl == 0 {
		goto y
	}
	ao = af
	J = ag
	K = ah
	L = F
z:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(D == 1) != 0 {
		goto A
	}
	N = ao
B:
	cu = m.G1
	if N != 0 {
		goto C
	}
	a5 = 1
D:
	if a5 == 0 {
		af = N
		ag = J
		ah = K
		F = L
		goto g
	}
	cv = m.G1
	if cv == 0 {
		goto E
	}
	a6 = N
	a7 = J
	O = K
	a8 = L
F:
	if j < O {
		goto G
	}
	a9 = j
H:
	cw = m.G1
	if cw != 0 {
		goto I
	}
	ba = a9
J:
	aq = a6
	P = a7
	bb = O
	Q = a8
	ar = ba
K:
	cx = m.G1
	if cx == 0 {
		goto L
	}
	bc = aq
	bd = P
	R = bb
	S = ar
	be = Q
M:
	cA = m.G1
	if cA != 0 {
		goto N
	}
	if S < R {
		goto O
	}
	bf = S
P:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	bh = bg
	bi = bf
	bj = cB
	bk = 0
Q:
	u = bh
	bl = bd
	o = bi
	as = bj
	at = bk
R:
	cC = m.G1
	if cC == 0 {
		goto S
	}
	T = bl
	U = as
T:
	cD = m.G1
	if cD == 0 {
		goto U
	}
	X = u
	h = U
V:
	cJ = m.G1
	if X != 0 {
		goto W
	}
	bn = 1
X:
	if bn == 0 {
		goto h
	}
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(D == 2) != 0 {
		goto Y
	}
	bp = X
Z:
	cN = m.G1
	if cN == 0 {
		goto aa
	}
h:
	cO = m.G1
	if cO == 0 {
		goto ab
	}
a:
	de = m.G1
	if de == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 52
	bS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = bT
	z = b5
	k = bU
	C = bV
	q = bW
	aK = bX
	aL = bY
	aM = bZ
	aN = b0
	aO = b1
	aP = b2
	aQ = b3
	aR = b4
	goto l
c:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = aJ
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aH
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aI
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = l
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 52
	m.StepsLeft = c
	return 0
m:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	D = cc
	goto n
o:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aS
	do = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(q))) = do
	aT = aS
	d = k + 8
	aU = 0
	r = b + 112
	l = k + 4
	goto p
r:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	A = cf
	goto s
t:
	aW = cg
	goto u
v:
	aY = 1
	m.StepsLeft = c - 1
	ci = Fn1124(m, b, aY)
	a = m.M
	c = m.StepsLeft
	cj = m.G1
	if cj == aY {
		aE = A
		aF = ab
		aG = ac
		aH = j
		aI = ad
		aJ = 0
		goto c
	}
	E = ci
	goto w
x:
	if E != 0 {
		ae = E
		goto f
	}
	m.StepsLeft = c
	return 0
y:
	s = *(*int32)(unsafe.Add(a, uint32(z)))
	if s != 0 {
		goto ad
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if a1 != 32 {
		a6 = ai
		a7 = s
		O = a0
		a8 = a1
		goto F
	}
	aj = ai
	a2 = a0
ae:
	H = 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2 + H
	cp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cp + H
	cq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	I = cq - H
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	ak = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	if 0 <= ak {
		B = ak
		t = H
		goto d
	}
	al = ak & 255
	a3 = base.B2i32(al&224 != 192)
	if a3 == 0 {
		B = a3
		t = 2
		goto d
	}
	am = base.B2i32(al&240 != 224)
	if am == 0 {
		B = am
		t = 3
		goto d
	}
	if al&248 == 240 {
		goto af
	}
	a4 = 0
ag:
	B = am
	t = a4
d:
	an = t + aj
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	if I != 0 {
		af = an
		ag = t
		ah = I
		F = B
		goto g
	}
	ao = an
	J = t
	K = I
	L = B
	goto z
ad:
	n = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cm = base.B2i32(s <= n)
	if s <= n {
		bc = cm
		bd = s
		R = n
		S = j
		be = F
		goto M
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cn == 32 {
		aj = G
		a2 = n
		goto ae
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if j < n {
		goto ah
	}
	aZ = j
ai:
	aq = G
	P = s
	bb = n
	Q = co
	ar = aZ
	goto K
ah:
	aZ = n
	goto ai
af:
	a4 = 4
	goto ag
A:
	ap = 1
	m.StepsLeft = c - 1
	cs = Fn1124(m, b, ap)
	a = m.M
	c = m.StepsLeft
	ct = m.G1
	if ct == ap {
		aE = ao
		aF = J
		aG = K
		aH = j
		aI = L
		aJ = ap
		goto c
	}
	N = cs
	goto B
C:
	a5 = cu
	goto D
E:
	m.StepsLeft = c
	return 0
G:
	a9 = O
	goto H
I:
	ba = j
	goto J
L:
	if Q&255 != 9 {
		u = aq
		bl = P
		o = ar
		as = Q
		at = base.B2i32(P == 0)
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25220692
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25287791
	dp = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dp
	cy = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cy
	dq = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dq
	cz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cz
	m.StepsLeft = c
	return 0
N:
	bh = bc
	bi = S
	bj = be
	bk = R
	goto Q
O:
	bf = R
	goto P
S:
	bm = as & 255
	T = bm
	U = bm - 10
	goto T
U:
	switch U {
	case 0, 3:
		W = U
		goto e
	case 1, 2:
		goto a
	default:
	}
	V = base.B2i32(T == 226)
	if V == 0 {
		goto aj
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if cF != 128 {
		goto a
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if cG == 168 {
		W = V
		goto e
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if cH != 169 {
		goto a
	}
	W = V
e:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	X = base.B2i32(1 < uint32(cI))
	h = W
	goto V
aj:
	if T != 194 {
		goto a
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if cE == 133 {
		W = V
		goto e
	}
	goto a
W:
	bn = cJ
	goto X
Y:
	bo = 2
	m.StepsLeft = c - 1
	cL = Fn1124(m, b, bo)
	a = m.M
	c = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		aE = X
		aF = T
		aG = at
		aH = o
		aI = h
		aJ = bo
		goto c
	}
	bp = cL
	goto Z
aa:
	if bp != 0 {
		goto h
	}
	m.StepsLeft = c
	return 0
ab:
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(cQ+5) < uint32(cP) {
		goto ak
	}
	au = 1
	cR = *(*int32)(unsafe.Add(a, uint32(l)))
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	bq = (cR - av) << (uint(au) % 32)
	if uint32(bq) <= uint32(au) {
		goto al
	}
	aw = bq
am:
	if av != 0 {
		goto an
	}
	m.StepsLeft = c - 1
	cT = Fn12689(m, aw)
	a = m.M
	c = m.StepsLeft
	v = cT
ao:
	if v == 0 {
		goto ap
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l)))
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	ax = cU - br
	if ax != 0 {
		goto aq
	}
ar:
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v + (cV - br)
	cW = *(*int32)(unsafe.Add(a, uint32(l)))
	cX = *(*int32)(unsafe.Add(a, uint32(k)))
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = v + (cW-cX)<<(uint(bs)%32)
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	bt = bs
as:
	if bt == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 1
		m.StepsLeft = c
		return 0
	}
ak:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bu = Y - 10
	switch bu {
	case 0:
		goto at
	case 1, 2:
		w = g
		x = bu
		y = h
		goto b
	case 3:
		goto au
	default:
	}
	Z = base.B2i32(Y == 194)
	if Y == 194 {
		goto av
	}
	if Y != 226 {
		w = g
		x = Z
		y = h
		goto b
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cY != 128 {
		w = g
		x = Z
		y = h
		goto b
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if cZ&254 != 168 {
		w = g
		x = Z
		y = h
		goto b
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g + p
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bv + p
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(c0)
	bw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw + p
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bx + p
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(c1)
	by = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by + p
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	bA = bz + p
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(c2)
	aB = bA
	aC = p
i:
	aD = aC
	bE = aB
	bF = -1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD + dc
	dd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dd + 1
	bG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG + bF
	w = bG
	x = aD
	y = bE
b:
	bH = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bH
	dr = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(q))) = dr
	aV = bH
	ab = w
	ac = x
	j = o
	ad = y
	goto q
al:
	aw = au
	goto am
an:
	m.StepsLeft = c - 1
	cS = Fn12695(m, av, aw)
	a = m.M
	c = m.StepsLeft
	v = cS
	goto ao
ap:
	bt = 0
	goto as
aq:
	base.MemoryFill(m, v+ax, int32(0), ax)
	goto ar
av:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if c9 != 133 {
		w = g
		x = Z
		y = h
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	bD = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC + bD
	da = 10
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(da)
	db = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = db + 2
	aB = h
	aC = bD
	goto i
j:
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = az + aA
	c7 = 10
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(c7)
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c8 + aA
	aB = h
	aC = aA
	goto i
at:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	az = c6
	goto j
au:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if c3 != 10 {
		az = ay
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + 1
	c4 = 10
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(c4)
	bB = 2
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c5 + bB
	aD = bB
	bE = h
	bF = -2
	goto aw
ac:
	if at == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = o
	bI = 1
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bK = bJ + bI
	if bK < o {
		goto ay
	}
	aa = bK
az:
	if base.B2i32(bJ < o)&base.B2i32(0 < aa) != 0 {
		goto aA
	}
	bL = 1
	if aa <= bL {
		goto aB
	}
	bM = aa
aC:
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	bN = 1
aD:
	m.StepsLeft = c
	return bN
ax:
	m.StepsLeft = c
	return 1
ay:
	aa = o
	goto az
aA:
	bN = bI
	goto aD
aB:
	bM = bL
	goto aC
}
func Fn1980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, ep, eq, er, es, et, B, eu, ev, ew, ex, ey, ez, eA, eB, eC int32
	var aR, C, t, ct, cu, cv, cw, cx, K, eD, eE, eF, eG, eH, eI, eJ int32
	var e, eK, cy, cz, u, ab, aS, aT, L, eL, eM, cA, eN, cB, cC, cD int32
	var eO, aU, g, c, d, eP, cE, eQ, eR, eS, eT, eU, cF, eV, eW, aV int32
	var bq, eX, eY, eZ, e0, e1, e2, e3, e4, cG, e5, e6, cH, e7, e8, e9 int32
	var fa, fb, fc, fd, cI, fe, ff, fg, cJ, fh, br, fi, ac, fj, cK, cL int32
	var ad, bs, f, h, fk, aW, bt, bu, fl, cM, fm, fn, bv, fo, cN, bw int32
	var cO, cP, E, ae, aX, fp, cQ, fq, cR, fr, fs, ft, fu, fv, fw, fx int32
	var F, fy, fz, fA, fB, fC, fD, fE, cS, fF, cT, fG, fH, fI, cU, fJ int32
	var fK, cV, cW, fL, fM, fN, fO, fP, fQ, cX, fR, fS, fT, fU, fV, cY int32
	var fW, af, fX, cZ, c0, c1, ag, fY, fZ, z, c2, f0, f1, f2, bx, f3 int32
	var O, f4, P, f5, c3, f6, Q, f7, f8, f9, ga, gb, ah, gc, gd, ge int32
	var gf, gg, aY, c4, c5, c6, c7, gh, gi, gj, gk, gl, gm, gn, aZ, gp int32
	var gq, c8, c9, da, by, gr, gs, ai, aj, ak, a0, gt, db, a1, gu, dc int32
	var gv, gw, al, gx, dd, R, de, gy, df, a2, gz, gA, dg, gB, S, gC int32
	var bz, gD, a3, gE, gF, bA, gG, gH, dh, gI, bB, bC, bD, bE, gJ, gK int32
	var gL, gM, gN, gO, am, gP, gQ, gR, di, gS, bF, gT, an, gU, gV, gW int32
	var bG, gX, v, N, gY, x, gZ, dj, g0, bH, g1, g2, dk, dl, dm, dn int32
	var a4, g3, g4, do, bI, dp, ao, g5, g6, g7, ap, g8, bJ, g9, ha, hb int32
	var hc, hd, bK, he, hf, hg, w, dq, dr, hh, hi, hj, hk, hl, hm, hn int32
	var ds, ho, hp, dt, bL, a5, hq, hr, hs, du, ht, hu, a6, bM, hv, hw int32
	var hx, hy, hz, hA, hB, hC, hD, bN, hE, hF, hG, hH, hI, dv, dw, a7 int32
	var a8, hJ, dx, a9, bO, hK, T, hL, hM, hN, hO, hP, aq, hQ, hR, hS int32
	var hT, hU, ba, dy, dz, dA, dB, hV, hW, hX, hY, hZ, h0, h1, bb, h2 int32
	var h3, dC, dD, dE, bP, h4, h5, ar, as, at, bc, h6, dF, bd, h7, dG int32
	var h8, h9, au, ia, dH, U, dI, ib, dJ, be, ic, id, dK, ie, V, ig int32
	var bQ, ih, bf, ii, ij, bR, ik, il, dL, im, bS, bT, bU, bV, in, io int32
	var ip, iq, ir, is, av, it, iu, iv, dM, iw, bW, ix, bX, bg, iy, iz int32
	var iA, dN, dO, y, iB, iC, bh, iD, dP, iE, dQ, bi, aw, ax, iF, dR int32
	var iG, iH, iI, iJ, iK, W, iL, iM, iN, iO, iP, iQ, bY, bZ, b0, b1 int32
	var ay, dS, iR, iS, iT, iU, iV, iW, iX, dT, iY, iZ, b2, b3, i0, dU int32
	var i1, i2, dV, i3, i4, i5, i6, i7, i8, i9, X, ja, jb, jc, dW, jd int32
	var b4, je, G, dX, H, jf, A, jg, jh, ji, dY, dZ, I, az, d0, d1 int32
	var jj, jk, jl, b5, jm, Y, jn, bj, bk, jo, d2, jp, jq, jr, js, jt int32
	var d3, ju, jv, s, d4, jw, jx, jy, jz, jA, jB, jC, d5, jD, jE, d6 int32
	var b6, jF, d7, jG, jH, bl, b7, b8, d8, jI, jJ, jK, jL, jM, jN, jO int32
	var jP, d9, jQ, jR, jS, b9, jT, ca, jU, bm, cb, cc, jV, jW, jX, ea int32
	var aA, aB, aC, aD, aE, jY, eb, ec, ed, ee, aF, aG, Z, aH, aI, aJ int32
	var jZ, cd, ce, cf, cg, ch, ci, cj, ck, j0, j1, bn, j2, j3, j4, aK int32
	var aL, aa, aM, aN, aO, aP, aQ, j5, j6, bo, j7, j8, j9, ef, cl, cm int32
	var cn, co, cp, cq, cr, ka, kb, bp, kc, kd, ke, eg, eh, ei, ej, ek int32
	var el, em, en, kf, kg, cs, kh, ki, kj, i, j, k, l, n, o, p int32
	var q, r, kk, kl, km, kn, ko, kp, D, kq, kr, ks int32
	var eo int64
	J = 0
	ep = m.G1
	if ep == 2 {
		goto q
	}
	aR = l0
	C = l1
	t = l2
	ct = J
	cu = J
	cv = J
	cw = J
	cx = J
	K = J
r:
	eD = m.G1
	if eD == 2 {
		goto s
	}
	e = J
t:
	eK = m.G1
	if eK == 0 {
		goto u
	}
	u = ct
	ab = cu
	aS = cv
	aT = cw
	L = cx
v:
	eL = m.G1
	if eL == 0 {
		goto w
	}
	aU = aR
	g = ab
	c = aS
	d = aT
x:
	eP = m.G1
	cE = 0
	if base.B2i32(eP == cE)|base.B2i32(e == cE) != 0 {
		goto y
	}
	br = aU
z:
	fi = m.G1
	if fi == 0 {
		goto A
	}
	ad = br
	bs = C
	f = L
	h = K
B:
	fk = m.G1
	if fk == 0 {
		goto C
	}
	bu = bs
D:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(e == 1) != 0 {
		goto E
	}
F:
	fn = m.G1
	if fn == 0 {
		goto G
	}
	bv = bu
H:
	fo = m.G1
	if fo == 0 {
		goto I
	}
	E = ad
	ae = bv
	aX = t
J:
	fp = m.G1
	if ae != 0 {
		goto K
	}
	cQ = 1
L:
	if cQ != 0 {
		goto M
	}
	c1 = ae
	ag = aX
N:
	fY = m.G1
	fZ = m.G1
	if fZ != 0 {
		goto O
	}
	z = base.B2i32(d == 0)
P:
	if z != 0 {
		goto Q
	}
	c2 = 1
R:
	if c2 != 0 {
		goto S
	}
	O = ag
T:
	f4 = m.G1
	if f4 == 0 {
		goto U
	}
	P = E
V:
	f5 = m.G1
	if P != 0 {
		goto W
	}
	c3 = 1
X:
	if c3 != 0 {
		goto Y
	}
	an = O
Z:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(e == 5) != 0 {
		goto aa
	}
	bG = P
ab:
	gX = m.G1
	if gX == 0 {
		aF = bG
		aG = z
		Z = an
		aH = g
		aI = d
		aJ = f
		goto b
	}
	v = bG
	N = an
ac:
	gY = m.G1
	if gY != 0 {
		goto ad
	}
	x = base.B2i32(N != 2)
ae:
	gZ = m.G1
	if gZ == 0 {
		goto af
	}
	ao = z
ag:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(e == 6) != 0 {
		goto ah
	}
	ap = N
ai:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(e == 7) != 0 {
		goto aj
	}
ak:
	hI = m.G1
	if hI == 0 {
		goto al
	}
	a7 = ao
	a8 = ap
h:
	hJ = m.G1
	if x != 0 {
		goto am
	}
	dx = 1
an:
	if dx == 0 {
		bX = a7
		bg = a8
		goto ao
	}
	a9 = a7
	bO = a8
ap:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(e == 8) != 0 {
		goto aq
	}
	bW = bO
ar:
	ix = m.G1
	if ix == 0 {
		dO = a9
		y = bW
		goto as
	}
	bX = a9
	bg = bW
ao:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(e == 9) != 0 {
		goto at
	}
	dN = bX
au:
	dO = dN
	y = bg
as:
	iB = m.G1
	if iB == 0 {
		goto av
	}
	bh = dO
aw:
	iD = m.G1
	if iD == 0 {
		goto ax
	}
	bi = v
	aw = bh
	ax = f
ay:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(e == 10) != 0 {
		goto az
	}
	b4 = bi
aA:
	je = m.G1
	if je == 0 {
		aA = b4
		aB = aw
		aC = x
		aD = d
		aE = ax
		goto c
	}
	G = b4
	dX = aw
	H = ax
aB:
	jf = m.G1
	if jf != 0 {
		goto aC
	}
	A = base.B2i32(y != 2)
aD:
	jg = m.G1
	jh = m.G1
	if jh != 0 {
		goto aE
	}
	if A != 0 {
		bm = G
		cb = x
		cc = d
		goto aF
	}
	ji = *(*int32)(unsafe.Add(a, uint32(G)+32))
	dY = *(*int32)(unsafe.Add(a, uint32(ji)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(G)))
	I = dY
	az = dZ
	d0 = base.B2i32(uint32(c) <= uint32(dY-dZ))
aG:
	if d0 != 0 {
		goto aH
	}
	d1 = 1
aI:
	if d1 != 0 {
		goto aJ
	}
	Y = G
aK:
	jn = m.G1
	if jn == 0 {
		goto aL
	}
	bk = az
aM:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(e == 12) != 0 {
		goto aN
	}
	ca = Y
aO:
	jU = m.G1
	if jU == 0 {
		aA = ca
		aB = A
		aC = I
		aD = bk
		aE = H
		goto c
	}
	bm = ca
	cb = I
	cc = bk
aF:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(e == 13) != 0 {
		goto aP
	}
	ea = bm
aQ:
	aA = ea
	aB = A
	aC = cb
	aD = cc
	aE = H
c:
	jY = m.G1
	if jY == 0 {
		goto aR
	}
	ed = aA
	ee = y
aS:
	aF = ed
	aG = aB
	Z = ee
	aH = aC
	aI = aD
	aJ = aE
b:
	jZ = m.G1
	if jZ == 0 {
		goto aT
	}
	cd = aF
	ce = aG
	cf = Z
	cg = aH
	ch = c
	ci = aI
	cj = aJ
	ck = h
aU:
	j0 = m.G1
	if j0 == 0 {
		goto aV
	}
	bn = cd
aW:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(e == 14) != 0 {
		goto aX
	}
aY:
	j4 = m.G1
	if j4 == 0 {
		goto aZ
	}
	aK = bn
	aL = ce
	aa = cf
	aM = cg
	aN = ch
	aO = ci
	aP = cj
	aQ = ck
d:
	j5 = m.G1
	if j5 == 0 {
		goto a0
	}
	bo = aK
a1:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(e == 15) != 0 {
		goto a2
	}
a3:
	j9 = m.G1
	if j9 == 0 {
		goto a4
	}
	ef = bo
	cl = aL
	cm = aa
	cn = aM
	co = aN
	cp = aO
	cq = aP
	cr = aQ
a5:
	ka = m.G1
	if ka == 0 {
		goto a6
	}
	bp = ef
a7:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(e == 16) != 0 {
		goto a8
	}
a9:
	ke = m.G1
	if ke == 0 {
		goto ba
	}
	eg = bp
	eh = cl
	ei = cm
	ej = cn
	ek = co
	el = cp
	em = cq
	en = cr
bb:
	kf = m.G1
	if kf == 0 {
		goto bc
	}
	cs = eg
bd:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(e == 17) != 0 {
		goto be
	}
bf:
	kj = m.G1
	if kj == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 36
	et = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(B)))
	ev = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(B)+20))
	ez = *(*int32)(unsafe.Add(a, uint32(B)+24))
	eA = *(*int32)(unsafe.Add(a, uint32(B)+28))
	eB = *(*int32)(unsafe.Add(a, uint32(B)+32))
	eC = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aR = eu
	C = eC
	t = ev
	ct = ew
	cu = ex
	cv = ey
	cw = ez
	cx = eA
	K = eB
	goto r
a:
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = r
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko + 4
	kp = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = q
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks + 36
	m.StepsLeft = b
	return 0
s:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	e = eJ
	goto t
u:
	cy = m.G0
	cz = cy + -64
	m.G0 = cz
	u = cz
	ab = 2
	aS = -1
	aT = 1
	L = cy
	goto v
w:
	switch aR {
	case 0:
		cB = ab
		cC = aS
		cD = aT
	case 1:
		cA = ab
		goto i
	case 2:
		goto bh
	default:
		cd = aR
		ce = C
		cf = t
		cg = ab
		ch = aS
		ci = aT
		cj = L
		ck = K
		goto aU
	}
bi:
	eO = *(*int32)(unsafe.Add(a, _consts[7]))
	aU = eO
	g = cB
	c = cC
	d = cD
	goto x
i:
	eN = *(*int32)(unsafe.Add(a, uint32(C)))
	cB = cA
	cC = eN >> 1
	cD = 0
	goto bi
bh:
	eM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cA = eM
	goto i
y:
	eQ = m.G1
	if eQ == 2 {
		goto bj
	}
	aV = t
	bq = aU
bk:
	eX = m.G1
	eY = m.G1
	if eY == 2 {
		goto bl
	}
	cG = 0
bm:
	if base.B2i32(eX == 0)|base.B2i32(cG == 0) != 0 {
		goto bn
	}
	cH = aV
bo:
	e7 = m.G1
	if e7 == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fh = m.G1
	if fh == 1 {
		i = aU
		j = C
		k = t
		l = g
		n = c
		o = d
		p = L
		q = K
		r = 0
		goto a
	}
	br = cJ
	goto z
bj:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 8
	eU = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(cF)))
	eW = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	aV = eV
	bq = eW
	goto bk
bq:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = 0
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = aV
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = bq
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 8
	cJ = 0
	goto j
bl:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	cG = e4
	goto bm
bn:
	m.StepsLeft = b - 1
	e5 = Fn10642(m, aV, bq, 2)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		goto bq
	}
	cH = e5
	goto bo
bp:
	cJ = cH
	goto j
A:
	if br&-3 != 0 {
		goto br
	}
	ac = 27705828
bs:
	if t == 0 {
		aK = ac
		aL = C
		aa = t
		aM = g
		aN = c
		aO = d
		aP = L
		aQ = K
		goto d
	}
	if t&3 != 0 {
		aK = ac
		aL = C
		aa = t
		aM = g
		aN = c
		aO = d
		aP = L
		aQ = K
		goto d
	}
	fj = *(*int32)(unsafe.Add(a, uint32(t)))
	if fj&31 != 12 {
		aK = ac
		aL = C
		aa = t
		aM = g
		aN = c
		aO = d
		aP = L
		aQ = K
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cL = cK & -2
	ad = ac
	bs = cL
	f = cL
	h = cK
	goto B
br:
	ac = 27705764
	goto bs
C:
	aW = bs
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == aW {
		bv = aW
		goto H
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aW)+52))
	if bt != 0 {
		aW = bt
		goto bt
	}
	bu = bt
	goto D
E:
	m.StepsLeft = b - 1
	Fn5076(m, f, ad)
	a = m.M
	b = m.StepsLeft
	cM = 1
	fm = m.G1
	if fm == cM {
		i = ad
		j = bu
		k = t
		l = g
		n = c
		o = d
		p = f
		q = h
		r = cM
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cN = t + 20
	if h&1 == 0 {
		goto bu
	}
	cO = cN
bv:
	cP = 2
	E = cO
	ae = base.B2i32(g == cP)
	aX = cP
	goto J
bu:
	bw = *(*int32)(unsafe.Add(a, uint32(cN)))
	if bw == 0 {
		ef = bw
		cl = bv
		cm = t
		cn = g
		co = c
		cp = d
		cq = f
		cr = h
		goto a5
	}
	cO = bw
	goto bv
K:
	cQ = fp
	goto L
M:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(e == 2) != 0 {
		goto bw
	}
	af = aX
bx:
	fX = m.G1
	if fX == 0 {
		goto by
	}
	c0 = ae
bz:
	c1 = c0
	ag = af
	goto N
bw:
	cR = 0
	fr = m.G1
	if fr == 2 {
		goto bA
	}
	F = g
bB:
	fy = m.G1
	if fy == 2 {
		goto bC
	}
	cS = cR
bD:
	fF = m.G1
	if fF != 0 {
		goto bE
	}
	cT = base.B2i32(F == 0)
bF:
	fG = m.G1
	if fG == 0 {
		goto bG
	}
bH:
	fI = m.G1
	cU = 0
	if base.B2i32(fI == cU)|base.B2i32(cS == cU) != 0 {
		goto bI
	}
	cV = F
bJ:
	cW = cV
bK:
	fL = m.G1
	if fL == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fW = m.G1
	if fW == 1 {
		i = E
		j = ae
		k = aX
		l = g
		n = c
		o = d
		p = f
		q = h
		r = 2
		goto a
	}
	af = cY
	goto bx
bA:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	F = fx
	goto bB
bM:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = 0
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	cX = 4
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + cX
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = F
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + cX
	cY = 0
	goto k
bC:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	cS = fE
	goto bD
bE:
	cT = cR
	goto bF
bG:
	if cT != 0 {
		goto l
	}
	if F&3 != 0 {
		goto l
	}
	fH = *(*int32)(unsafe.Add(a, uint32(F)))
	if fH&31 == 5 {
		cW = F
		goto bK
	}
l:
	goto bH
bI:
	m.StepsLeft = b - 1
	fJ = Fn7625(m, F, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		goto bM
	}
	cV = fJ
	goto bJ
bL:
	cY = cW
	goto k
by:
	cZ = base.B2i32(af == 2)
	if af == 2 {
		eg = E
		eh = cZ
		ei = af
		ej = g
		ek = c
		el = d
		em = f
		en = h
		goto bb
	}
	c0 = cZ
	goto bz
O:
	z = c1
	goto P
Q:
	c2 = fY
	goto R
S:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(e == 3) != 0 {
		goto bN
	}
	bx = ag
bO:
	f3 = m.G1
	if f3 == 0 {
		aF = E
		aG = z
		Z = bx
		aH = g
		aI = d
		aJ = f
		goto b
	}
	O = bx
	goto T
bN:
	m.StepsLeft = b - 1
	f1 = Fn1990(m, E, ag)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		i = E
		j = z
		k = ag
		l = g
		n = c
		o = d
		p = f
		q = h
		r = 3
		goto a
	}
	bx = f1
	goto bO
U:
	if c != 0 {
		v = E
		N = O
		goto ac
	}
	P = base.B2i32(O != 2)
	goto V
W:
	c3 = f5
	goto X
Y:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(e == 4) != 0 {
		goto bP
	}
	bF = O
bQ:
	gT = m.G1
	if gT == 0 {
		aF = P
		aG = z
		Z = bF
		aH = g
		aI = d
		aJ = f
		goto b
	}
	an = bF
	goto Z
bP:
	Q = 0
	f7 = m.G1
	if f7 == 2 {
		goto bR
	}
	aY = Q
	c4 = Q
	c5 = Q
	c6 = Q
	c7 = Q
bS:
	gh = m.G1
	if gh == 2 {
		goto bT
	}
	aZ = Q
bU:
	gp = m.G1
	if gp == 0 {
		goto bV
	}
	ai = c4
	aj = c5
	ak = c6
	a0 = c7
bW:
	gt = m.G1
	if gt == 0 {
		goto bX
	}
	a1 = aY
bY:
	gu = m.G1
	dc = 0
	if base.B2i32(gu == dc)|base.B2i32(aZ == dc) != 0 {
		goto bZ
	}
	al = ai
b0:
	gx = m.G1
	if gx == 0 {
		goto b1
	}
	R = a1
	de = al
b2:
	gy = m.G1
	if gy == 0 {
		goto b3
	}
	a2 = de
b4:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(aZ == 1) != 0 {
		goto b5
	}
	S = a2
b6:
	gC = m.G1
	if gC == 0 {
		goto b7
	}
	bz = aj
b8:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(aZ == 2) != 0 {
		goto b9
	}
	bA = R
ca:
	gG = m.G1
	if gG == 0 {
		goto cb
	}
cc:
	dh = S
cd:
	gI = m.G1
	if gI == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gS = m.G1
	if gS == 1 {
		i = P
		j = z
		k = O
		l = g
		n = c
		o = d
		p = f
		q = h
		r = 4
		goto a
	}
	bF = di
	goto bQ
bR:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 20
	gb = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(ah)))
	gd = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	gg = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aY = gc
	c4 = gg
	c5 = gd
	c6 = ge
	c7 = gf
	goto bS
e:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = bE
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bB
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = a0
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 20
	di = 0
	goto m
bT:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	aZ = gn
	goto bU
bV:
	gq = m.G0
	c8 = gq - 16
	m.G0 = c8
	c9 = aY + 17
	da = 24
	if uint32(da) < uint32(c9) {
		goto cf
	}
	by = da
cg:
	m.StepsLeft = b - 1
	gr = Fn5755(m, by)
	a = m.M
	b = m.StepsLeft
	gs = *(*int32)(unsafe.Add(a, _consts[8]))
	ai = base.B2i32(gr == 0)
	aj = by
	ak = c8
	a0 = gs
	goto bW
cf:
	by = c9
	goto cg
bX:
	if ai != 0 {
		R = aY
		de = ai
		goto b2
	}
	m.StepsLeft = b - 1
	db = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = db
	a1 = db
	goto bY
bZ:
	m.StepsLeft = b - 1
	gv = Fn5601(m, a1, a0, 5, aj)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		bB = a1
		bC = ai
		bD = aj
		bE = 0
		goto e
	}
	al = gv
	goto b0
b1:
	dd = 0
	*(*uint8)(unsafe.Add(a, uint32(al+16))) = uint8(dd)
	*(*int32)(unsafe.Add(a, uint32(al+12))) = dd
	dh = al
	goto cd
b3:
	m.StepsLeft = b - 1
	df = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = df
	a2 = df
	goto b4
b5:
	m.StepsLeft = b - 1
	gA = Fn5601(m, a2, a0, 8197, 24)
	a = m.M
	b = m.StepsLeft
	dg = 1
	gB = m.G1
	if gB == dg {
		bB = R
		bC = a2
		bD = aj
		bE = dg
		goto e
	}
	S = gA
	goto b6
b7:
	*(*int32)(unsafe.Add(a, uint32(S+20))) = R
	*(*int64)(unsafe.Add(a, uint32(S+12))) = 0
	bz = S + 16
	goto b8
b9:
	a3 = 1
	m.StepsLeft = b - 1
	gE = Fn5803(m, a3, R, a3, a3)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == a3 {
		bB = R
		bC = S
		bD = bz
		bE = 2
		goto e
	}
	bA = gE
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	gH = 0
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(gH)
	goto cc
ce:
	m.G0 = ak + 16
	di = dh
	goto m
aa:
	m.StepsLeft = b - 1
	gV = Fn9476(m, an, 0)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		i = P
		j = z
		k = an
		l = g
		n = c
		o = d
		p = f
		q = h
		r = 5
		goto a
	}
	bG = gV
	goto ab
ad:
	x = g
	goto ae
af:
	if x != 0 {
		a7 = z
		a8 = N
		goto h
	}
	dj = *(*int32)(unsafe.Add(a, uint32(v)+52))
	g0 = base.B2i32(dj != 2)
	if dj != 2 {
		a7 = g0
		a8 = N
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(v)+32))
	g1 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(v)))
	dk = g1 - g2
	dl = v + 8
	if dl != bH {
		goto ch
	}
	bI = dk
ci:
	dp = base.B2i32(uint32(c) < uint32(bI))
	if uint32(c) < uint32(bI) {
		a9 = dp
		bO = N
		goto ap
	}
	ao = dp
	goto ag
ch:
	dm = bH
	dn = dk
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(a4)))
	do = g3 - g4 + dn
	if dl != a4 {
		dm = a4
		dn = do
		goto cj
	}
	bI = do
	goto ci
ah:
	m.StepsLeft = b - 1
	g6 = Fn1963(m, v)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		i = v
		j = ao
		k = N
		l = x
		n = c
		o = d
		p = f
		q = h
		r = 6
		goto a
	}
	ap = g6
	goto ai
aj:
	bJ = 0
	g9 = m.G1
	if g9 == 2 {
		goto ck
	}
	w = v
	dq = bJ
	dr = bJ
cl:
	hh = m.G1
	if hh == 2 {
		goto cm
	}
	ds = bJ
cn:
	ho = m.G1
	if ho == 0 {
		goto co
	}
	dt = dq
	bL = dr
cp:
	a5 = dt
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = m.G1
	if hq == 0 {
		goto cr
	}
cs:
	hs = m.G1
	du = 0
	if base.B2i32(hs == du)|base.B2i32(ds == du) != 0 {
		goto ct
	}
cu:
	hu = m.G1
	if hu == 0 {
		goto cv
	}
cw:
	hx = m.G1
	if hx == 0 {
		goto cx
	}
n:
	hH = m.G1
	if hH == 1 {
		i = v
		j = ao
		k = ap
		l = x
		n = c
		o = d
		p = f
		q = h
		r = 7
		goto a
	}
	goto ak
ck:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 12
	hd = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = *(*int32)(unsafe.Add(a, uint32(bK)))
	hf = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	w = he
	dq = hf
	dr = hg
	goto cl
cy:
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = 0
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 4
	hD = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = w
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = bL
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 12
	goto n
cm:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 4
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ds = hn
	goto cn
co:
	hp = *(*int32)(unsafe.Add(a, uint32(w)+32))
	dt = hp
	bL = w + 8
	goto cp
cr:
	hr = *(*int32)(unsafe.Add(a, uint32(w)+48))
	if hr == a5+8 {
		goto cz
	}
cA:
	goto cs
cz:
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = 0
	goto cA
ct:
	m.StepsLeft = b - 1
	Fn1950(m, a5)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		goto cy
	}
	goto cu
cv:
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if a6 == bL {
		goto cw
	}
	bM = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	hv = *(*int32)(unsafe.Add(a, uint32(w)+36))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = hv
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = a6
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = bM
	hw = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(w))) = hw
	a5 = bM
	goto cq
cx:
	eo = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = eo
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = eo
	goto n
al:
	dv = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if dv != 0 {
		goto cB
	}
	dw = 2
cC:
	aF = dv
	aG = ao
	Z = dw
	aH = x
	aI = d
	aJ = f
	goto b
cB:
	dw = ap
	goto cC
am:
	dx = hJ
	goto an
aq:
	T = 0
	hL = m.G1
	if hL == 2 {
		goto cD
	}
	ba = T
	dy = T
	dz = T
	dA = T
	dB = T
cE:
	hV = m.G1
	if hV == 2 {
		goto cF
	}
	bb = T
cG:
	h2 = m.G1
	if h2 == 0 {
		goto cH
	}
	ar = dy
	as = dz
	at = dA
	bc = dB
cI:
	h6 = m.G1
	if h6 == 0 {
		goto cJ
	}
	bd = ba
cK:
	h7 = m.G1
	dG = 0
	if base.B2i32(h7 == dG)|base.B2i32(bb == dG) != 0 {
		goto cL
	}
	au = ar
cM:
	ia = m.G1
	if ia == 0 {
		goto cN
	}
	U = bd
	dI = au
cO:
	ib = m.G1
	if ib == 0 {
		goto cP
	}
	be = dI
cQ:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(bb == 1) != 0 {
		goto cR
	}
	V = be
cS:
	ig = m.G1
	if ig == 0 {
		goto cT
	}
	bQ = as
cU:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(bb == 2) != 0 {
		goto cV
	}
	bR = U
cW:
	ik = m.G1
	if ik == 0 {
		goto cX
	}
cY:
	dL = V
cZ:
	im = m.G1
	if im == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iw = m.G1
	if iw == 1 {
		i = v
		j = a9
		k = bO
		l = x
		n = c
		o = d
		p = f
		q = h
		r = 8
		goto a
	}
	bW = dM
	goto ar
cD:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 20
	hP = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	hR = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	hT = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	hU = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ba = hQ
	dy = hU
	dz = hR
	dA = hS
	dB = hT
	goto cE
f:
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(io))) = bV
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 4
	is = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bS
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = bc
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 20
	dM = 0
	goto o
cF:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 4
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	bb = h1
	goto cG
cH:
	h3 = m.G0
	dC = h3 - 16
	m.G0 = dC
	dD = ba + 17
	dE = 24
	if uint32(dE) < uint32(dD) {
		goto c1
	}
	bP = dE
c2:
	m.StepsLeft = b - 1
	h4 = Fn5755(m, bP)
	a = m.M
	b = m.StepsLeft
	h5 = *(*int32)(unsafe.Add(a, _consts[8]))
	ar = base.B2i32(h4 == 0)
	as = bP
	at = dC
	bc = h5
	goto cI
c1:
	bP = dD
	goto c2
cJ:
	if ar != 0 {
		U = ba
		dI = ar
		goto cO
	}
	m.StepsLeft = b - 1
	dF = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = dF
	bd = dF
	goto cK
cL:
	m.StepsLeft = b - 1
	h8 = Fn5601(m, bd, bc, 5, as)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		bS = bd
		bT = ar
		bU = as
		bV = 0
		goto f
	}
	au = h8
	goto cM
cN:
	dH = 0
	*(*uint8)(unsafe.Add(a, uint32(au+16))) = uint8(dH)
	*(*int32)(unsafe.Add(a, uint32(au+12))) = dH
	dL = au
	goto cZ
cP:
	m.StepsLeft = b - 1
	dJ = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = dJ
	be = dJ
	goto cQ
cR:
	m.StepsLeft = b - 1
	id = Fn5601(m, be, bc, 8197, 24)
	a = m.M
	b = m.StepsLeft
	dK = 1
	ie = m.G1
	if ie == dK {
		bS = U
		bT = be
		bU = as
		bV = dK
		goto f
	}
	V = id
	goto cS
cT:
	*(*int32)(unsafe.Add(a, uint32(V+20))) = U
	*(*int64)(unsafe.Add(a, uint32(V+12))) = 0
	bQ = V + 16
	goto cU
cV:
	bf = 1
	m.StepsLeft = b - 1
	ii = Fn5803(m, bf, U, bf, bf)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == bf {
		bS = U
		bT = V
		bU = bQ
		bV = 2
		goto f
	}
	bR = ii
	goto cW
cX:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	il = 0
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(il)
	goto cY
c0:
	m.G0 = at + 16
	dM = dL
	goto o
at:
	m.StepsLeft = b - 1
	iz = Fn9476(m, bg, 0)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		i = v
		j = bX
		k = bg
		l = x
		n = c
		o = d
		p = f
		q = h
		r = 9
		goto a
	}
	dN = iz
	goto au
av:
	iC = *(*int32)(unsafe.Add(a, uint32(v)+52))
	bh = base.B2i32(iC == 2)
	goto aw
ax:
	if bh != 0 {
		G = v
		dX = bh
		H = f
		goto aB
	}
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(u)+60)) = dP
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = dP
	iE = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = iE
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = u + 60
	dQ = u + 32
	bi = dQ
	aw = dQ
	ax = u + 16
	goto ay
az:
	dR = 0
	iG = m.G1
	if iG == 2 {
		goto c3
	}
	bY = 1248
	bZ = bi
	b0 = 1249
	b1 = aw
	ay = ax
	dS = dR
c4:
	iR = m.G1
	if iR == 2 {
		goto c5
	}
	dT = dR
c6:
	iY = m.G1
	if iY == 0 {
		goto c7
	}
	b3 = dS
c8:
	i0 = m.G1
	dU = 0
	if base.B2i32(i0 == dU)|base.B2i32(dT == dU) != 0 {
		goto c9
	}
	dV = ay
da:
	i3 = m.G1
	if i3 == 0 {
		goto db
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jd = m.G1
	if jd == 1 {
		i = bi
		j = aw
		k = y
		l = x
		n = c
		o = d
		p = ax
		q = h
		r = 10
		goto a
	}
	b4 = dW
	goto aA
c3:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 24
	iK = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(iK)))
	iL = *(*int32)(unsafe.Add(a, uint32(W)))
	iM = *(*int32)(unsafe.Add(a, uint32(W)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(W)+8))
	iO = *(*int32)(unsafe.Add(a, uint32(W)+12))
	iP = *(*int32)(unsafe.Add(a, uint32(W)+16))
	iQ = *(*int32)(unsafe.Add(a, uint32(W)+20))
	bY = iL
	bZ = iM
	b0 = iN
	b1 = iO
	ay = iP
	dS = iQ
	goto c4
dc:
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = 0
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 4
	i9 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bY
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = b3
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 24
	dW = 0
	goto p
c5:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 4
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	dT = iX
	goto c6
c7:
	iZ = m.G0
	b2 = iZ - 16
	m.G0 = b2
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = ay
	b3 = b2
	goto c8
c9:
	m.StepsLeft = b - 1
	i1 = Fn5250(m, bY, bZ, b0, b1, ay)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		goto dc
	}
	dV = i1
	goto da
db:
	m.G0 = b3 + 16
	dW = dV
	goto p
aC:
	A = dX
	goto aD
aE:
	I = x
	az = d
	d0 = A
	goto aG
aH:
	d1 = jg
	goto aI
aJ:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(e == 11) != 0 {
		goto dd
	}
	b5 = G
de:
	jm = m.G1
	if jm == 0 {
		aA = b5
		aB = A
		aC = I
		aD = az
		aE = H
		goto c
	}
	Y = b5
	goto aK
dd:
	m.StepsLeft = b - 1
	jk = Fn1956(m, G, 0, c)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		i = G
		j = A
		k = y
		l = I
		n = c
		o = az
		p = H
		q = h
		r = 11
		goto a
	}
	b5 = jk
	goto de
aL:
	bj = c + az
	*(*int32)(unsafe.Add(a, uint32(Y))) = bj
	if uint32(bj) < uint32(I) {
		aA = Y
		aB = A
		aC = I
		aD = bj
		aE = H
		goto c
	}
	bk = bj
	goto aM
aN:
	d2 = 0
	jp = m.G1
	if jp == 2 {
		goto df
	}
	s = Y
	d4 = d2
dg:
	jw = m.G1
	if jw == 2 {
		goto dh
	}
	d5 = d2
di:
	jD = m.G1
	if jD == 0 {
		goto dj
	}
	b6 = d4
dk:
	jF = m.G1
	d7 = 0
	if base.B2i32(jF == d7)|base.B2i32(d5 == d7) != 0 {
		goto dl
	}
dm:
	jH = m.G1
	if jH == 0 {
		goto dn
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	jT = m.G1
	if jT == 1 {
		i = Y
		j = A
		k = y
		l = I
		n = c
		o = bk
		p = H
		q = h
		r = 12
		goto a
	}
	ca = b9
	goto aO
df:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 8
	jt = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(jt)))
	ju = *(*int32)(unsafe.Add(a, uint32(d3)))
	jv = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	s = ju
	d4 = jv
	goto dg
do:
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = 0
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + 4
	jP = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = s
	*(*int32)(unsafe.Add(a, uint32(d9)+4)) = b6
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + 8
	b9 = 0
	goto g
dh:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 4
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	d5 = jC
	goto di
dj:
	jE = *(*int32)(unsafe.Add(a, uint32(s)+48))
	d6 = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if jE == d6+8 {
		goto dp
	}
dq:
	b6 = d6
	goto dk
dp:
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = 0
	goto dq
dl:
	m.StepsLeft = b - 1
	Fn1950(m, b6)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		goto do
	}
	goto dm
dn:
	bl = *(*int32)(unsafe.Add(a, uint32(s)+32))
	b7 = base.B2i32(bl != s+8)
	if b7 != 0 {
		d8 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
		jI = *(*int32)(unsafe.Add(a, uint32(s)+36))
		*(*int32)(unsafe.Add(a, uint32(bl)+12)) = jI
		*(*int32)(unsafe.Add(a, uint32(s)+36)) = bl
		*(*int32)(unsafe.Add(a, uint32(s)+32)) = d8
		jJ = *(*int32)(unsafe.Add(a, uint32(d8)))
		*(*int32)(unsafe.Add(a, uint32(s))) = jJ
		b9 = b7
		goto g
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = b8
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = b8
	b9 = b7
	goto g
aP:
	m.StepsLeft = b - 1
	jW = Fn1955(m, bm, y, c)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		i = bm
		j = A
		k = y
		l = cb
		n = c
		o = cc
		p = H
		q = h
		r = 13
		goto a
	}
	ea = jW
	goto aQ
aR:
	eb = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if eb != 0 {
		goto dr
	}
	ec = 2
ds:
	ed = eb
	ee = ec
	goto aS
dr:
	ec = y
	goto ds
aT:
	m.G0 = u - -64
	m.StepsLeft = b
	return Z
aV:
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	j1 = *(*int32)(unsafe.Add(a, _consts[10]))
	bn = j1
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5036(m, bn, 25362035, u)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		i = bn
		j = ce
		k = cf
		l = cg
		n = ch
		o = ci
		p = cj
		q = ck
		r = 14
		goto a
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	j6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	bo = j6
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn5077(m, aa, bo)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		i = bo
		j = aL
		k = aa
		l = aM
		n = aN
		o = aO
		p = aP
		q = aQ
		r = 15
		goto a
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	kb = *(*int32)(unsafe.Add(a, _consts[10]))
	bp = kb
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn5036(m, bp, 25186681, 0)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		i = bp
		j = cl
		k = cm
		l = cn
		n = co
		o = cp
		p = cq
		q = cr
		r = 16
		goto a
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	kg = *(*int32)(unsafe.Add(a, _consts[0]))
	cs = kg
	goto bd
be:
	m.StepsLeft = b - 1
	Fn5036(m, cs, 25292784, 0)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		i = cs
		j = eh
		k = ei
		l = ej
		n = ek
		o = el
		p = em
		q = en
		r = 17
		goto a
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2342(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bV, bW, bX, bY, bZ, f, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, i, aY, aZ, ap, aq, a0, a1, a2, a3, a4, ca, cb, cc, cd, ce int32
	var cf, cg, u, ch, ci, a5, a6, a7, ar, d, e, v, cj, as, a8, at int32
	var n, au, av, aw, ax, a9, ck, ba, cl, r, o, w, bb, bc, bd, be int32
	var cm, ay, cn, x, az, bf, bg, aA, bh, H, bi, aB, aC, bj, y, z int32
	var aD, aE, bk, bl, aF, aG, I, j, bm, k, bn, bo, aH, aI, bp, aJ int32
	var A, B, J, K, s, co, bq, cp, c, C, cq, cr, cs, t, aK, ct int32
	var cu, br, aL, aM, bs, aN, cv, L, N, aO, cw, bt, aP, cx, cy, O int32
	var cz, bu, aQ, P, aR, aS, cA, cB, bv, bw, bx, cC, cD, Q, R, D int32
	var S, cE, cF, by, cG, E, cH, bz, cI, cJ, cK, T, U, V, cL, cM int32
	var cN, W, cO, cP, cQ, bA, bB, bC, bD, bE, bF, bG, aT, X, cR, cS int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, Y, aU, F, bP, Z, cT, cU, bQ int32
	var cV, aV, aa, cW, cX, ab, cY, cZ, c0, bR, c1, c2, bS, bT, aW, ac int32
	var c3, aX, c4, p, c5, ad, ae, af, ag, ah, ai, aj, ak, al, c6, c7 int32
	var c8, c9, da, db, g, dc, dd, de int32
	var df, am, q, l, dg, dh, G, an, bU, ao int64
	h = 0
	bV = m.G1
	if bV == 2 {
		goto g
	}
	i = l0
	aY = h
	aZ = h
	ap = h
	aq = h
	a0 = h
	a1 = h
	a2 = h
	am = 0
	a3 = h
	a4 = h
h:
	ca = m.G1
	if ca == 2 {
		goto i
	}
	u = h
j:
	ch = m.G1
	if ch == 0 {
		goto k
	}
	ar = aZ
	d = a0
	e = a2
	v = a4
l:
	cj = m.G1
	if cj == 0 {
		goto m
	}
	aJ = aY
	A = ar
	B = ap
	J = aq
	K = a1
	s = a3
n:
	co = m.G1
	if co == 0 {
		goto o
	}
	c = aJ
	C = K
p:
	cq = m.G1
	if cq == 0 {
		goto q
	}
	L = A
	N = J
	aO = C
r:
	cw = m.G1
	bt = 0
	if base.B2i32(cw == bt)|base.B2i32(u == bt) != 0 {
		goto s
	}
	O = B
t:
	cz = m.G1
	if O != 0 {
		goto u
	}
	bu = 1
v:
	if bu == 0 {
		p = O
		goto a
	}
	aQ = L
	P = O
	aR = N
	aS = aO
e:
	cA = m.G1
	if cA == 0 {
		goto w
	}
	Q = c
	R = aQ
	D = aR
	S = aS
	G = am
x:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(u == 1) != 0 {
		goto y
	}
	E = P
z:
	cH = m.G1
	if cH == 0 {
		goto A
	}
	T = Q
	U = R
	V = S
	an = G
B:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(u == 2) != 0 {
		goto C
	}
	W = E
D:
	cO = m.G1
	if cO == 0 {
		goto E
	}
	bA = e
	bB = s
F:
	bC = T
	bD = U
	bE = W
	bF = D
	bG = V
	aT = bA
	bU = an
	X = bB
G:
	cR = m.G1
	if cR == 0 {
		goto H
	}
	bK = i
	bL = bC
	bM = bD
	bN = bE
I:
	bO = bK
	Y = bL
	aU = bM
	F = bN
	bP = bF
	Z = aT
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = m.G1
	if cT == 0 {
		goto K
	}
	aV = bO
	aa = bP
L:
	cW = m.G1
	if cW == 0 {
		goto M
	}
	ab = aV
N:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(u == 3) != 0 {
		goto O
	}
	bR = ab
P:
	c1 = m.G1
	if c1 == 0 {
		goto Q
	}
	bS = F
	bT = Z
R:
	aW = bS
	ac = bT
S:
	c3 = m.G1
	if c3 == 0 {
		goto T
	}
U:
	p = aW
a:
	c5 = m.G1
	if c5 == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 48
	bZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	df = *(*int64)(unsafe.Add(a, uint32(f)+32))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = b0
	aY = b9
	aZ = b1
	ap = b8
	aq = b2
	a0 = b3
	a1 = b4
	a2 = b5
	am = df
	a3 = b6
	a4 = b7
	goto h
b:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = al
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aj
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = ao
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = v
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 48
	m.StepsLeft = b
	return 0
i:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	u = cg
	goto j
k:
	ci = m.G0
	a5 = ci - 16
	m.G0 = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+104))
	ar = base.B2i32(0 < a7)
	d = a6
	e = a7
	v = a5
	goto l
m:
	if ar == 0 {
		goto W
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)+24))
	a8 = as - 1
	at = *(*int32)(unsafe.Add(a, uint32(d)+100))
	n = 0
	au = ap
	av = aq
	aw = at + 76
	ax = e + 7
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = at + n*48
	ck = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	if uint32(ck) < uint32(as) {
		aB = au
		aC = av
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(ba)))
	if uint32(cl) <= uint32(a8) {
		y = au
		z = av
		goto c
	}
	r = ba
	o = a8
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if w == 0 {
		goto Z
	}
	bb = base.I32_div_u_s(o, w)
	bc = w * bb
	bd = bb << 2
	be = *(*int32)(unsafe.Add(a, uint32(bd+r)+12))
	if be != 0 {
		r = be
		o = o - bc
		goto Y
	}
	y = bd
	z = bc
c:
	aD = n + 1
	if e <= aD {
		aH = aD
		aI = z
		goto f
	}
	aE = e - n - 2
	if (e+(n^-1))&7 != 0 {
		goto aa
	}
	I = aD
ab:
	if uint32(aE) < 7 {
		aH = I
		aI = aE
		goto f
	}
	j = at + I*48
	bm = e - I
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(j+364))) = k
	*(*int32)(unsafe.Add(a, uint32(j+316))) = k
	*(*int32)(unsafe.Add(a, uint32(j+268))) = k
	*(*int32)(unsafe.Add(a, uint32(j+220))) = k
	*(*int32)(unsafe.Add(a, uint32(j+172))) = k
	*(*int32)(unsafe.Add(a, uint32(j+124))) = k
	*(*int32)(unsafe.Add(a, uint32(j+76))) = k
	*(*int32)(unsafe.Add(a, uint32(j+28))) = k
	bn = j + 384
	bo = bm - 8
	if bo != 0 {
		j = bn
		bm = bo
		goto ac
	}
	aH = bn
	aI = aE
f:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	aJ = aH
	A = bp
	B = y
	J = aI
	K = base.B2i32(bp == 2)
	s = as
	goto n
W:
	p = 0
	goto a
ad:
	p = 0
	goto a
d:
	bj = n + 1
	if bj != e {
		n = bj
		au = aB
		av = aC
		aw = aw + 48
		ax = ax + 7
		goto X
	}
	goto ad
Z:
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(cm) <= 4000 {
		goto ae
	}
	x = r + 12
	az = base.I32_rem_u_s(o, int32(125))
	bf = *(*int32)(unsafe.Add(a, uint32(x+az<<2)))
	if bf == 0 {
		y = x
		z = az
		goto c
	}
	bg = bf
	aA = az
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bg == o+1 {
		aB = x
		aC = aA
		goto d
	}
	bh = aA + 1
	if bh == 125 {
		goto ag
	}
	H = bh
ah:
	bi = *(*int32)(unsafe.Add(a, uint32(x+H<<2)))
	if bi != 0 {
		bg = bi
		aA = H
		goto af
	}
	y = x
	z = H
	goto c
ae:
	ay = int32(uint32(o) >> 3)
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(ay+r)+12)))
	if int32(uint32(cn)>>(uint(o&7)%32))&1 == 0 {
		y = ay
		z = w
		goto c
	}
	aB = ay
	aC = w
	goto d
ag:
	H = 0
	goto ah
aa:
	bk = 0
	bl = bk
	aF = aw
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = bl - 1
	if aG != bk-ax&7 {
		bl = aG
		aF = aF + 48
		goto ai
	}
	I = n - aG + 1
	goto ab
o:
	if K != 0 {
		bC = aJ
		bD = A
		bE = B
		bF = J
		bG = K
		aT = e
		bU = am
		X = s
		goto G
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cp = *(*int32)(unsafe.Add(a, uint32(bq)))
	c = bq
	C = cp
	goto p
q:
	if C != 0 {
		aQ = A
		P = B
		aR = J
		aS = C
		goto e
	}
	if A != 4 {
		goto aj
	}
ak:
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	aL = -1
	aM = cs
	bs = C
	aN = 1020
al:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8222
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(c))) = 27709960
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aM
	aQ = aL
	P = aN
	aR = aM
	aS = bs
	goto e
am:
	cv = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	L = cv
	N = aK
	aO = ct
	goto r
an:
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	ct = base.B2i32(t == 0)
	if t == 0 {
		goto am
	}
	cu = base.B2i32(0 < t)
	if 0 < t {
		goto ao
	}
	br = 1020
ap:
	aL = t
	aM = aK
	bs = cu
	aN = br
	goto al
aj:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	if cr == 0 {
		goto an
	}
	goto ak
ao:
	br = t
	goto ap
s:
	aP = 0
	m.StepsLeft = b - 1
	cx = m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, N, aP, c, 8222, aP)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		ad = i
		ae = c
		af = L
		ag = B
		ah = N
		ai = aO
		aj = e
		ao = am
		ak = s
		al = aP
		goto b
	}
	O = cx
	goto t
u:
	bu = cz
	goto v
w:
	cB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+72))
	dg = int64(*(*uint32)(unsafe.Add(a, uint32(d)+56)))
	dh = *(*int64)(unsafe.Add(a, uint32(d)+168))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bx = 16711935
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = base.I32_rotr(bw&bx, int32(8)) | base.I32_rotr(bw, int32(24))&bx
	cC = *(*int32)(unsafe.Add(a, uint32(bv)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	Q = bv
	R = v + 12
	D = cB
	S = cD
	G = (dh + 4) * dg
	goto x
y:
	m.StepsLeft = b - 1
	cF = m.T0[S].(func(*base.Module, int32, int32, int32, int64) int32)(m, Q, R, 4, G)
	a = m.M
	b = m.StepsLeft
	by = 1
	cG = m.G1
	if cG == by {
		ad = i
		ae = Q
		af = R
		ag = P
		ah = D
		ai = S
		aj = e
		ao = G
		ak = s
		al = by
		goto b
	}
	E = cF
	goto z
A:
	if E != 0 {
		p = E
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cI = *(*int32)(unsafe.Add(a, uint32(bz)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+168))
	T = bz
	U = cK
	V = cJ
	an = G + 4
	goto B
C:
	m.StepsLeft = b - 1
	cM = m.T0[V].(func(*base.Module, int32, int32, int32, int64) int32)(m, T, D, U, an)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		ad = i
		ae = T
		af = U
		ag = E
		ah = D
		ai = V
		aj = e
		ao = an
		ak = s
		al = 2
		goto b
	}
	W = cM
	goto D
E:
	if W != 0 {
		p = W
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bA = cQ
	bB = cP
	goto F
H:
	cS = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = cS + 1
	bH = 0
	bI = base.B2i32(bH < aT)
	if bI != bH {
		bJ = 0
		bK = bI
		bL = 16
		bM = bJ
		bN = bJ
		goto I
	}
	p = 0
	goto a
K:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+100))
	bQ = Y + cU
	cV = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	aV = base.B2i32(uint32(cV) < uint32(X))
	aa = bQ
	goto L
M:
	if aV != 0 {
		aW = F
		ac = Z
		goto S
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = cX
	goto N
O:
	m.StepsLeft = b - 1
	cZ = Fn2574(m, ab, X)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		ad = ab
		ae = Y
		af = aU
		ag = F
		ah = aa
		ai = bG
		aj = Z
		ao = bU
		ak = X
		al = 3
		goto b
	}
	bR = cZ
	goto P
Q:
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bS = bR | F
	bT = c2
	goto R
T:
	aX = aU + 1
	c4 = base.B2i32(aX < ac)
	if aX < ac {
		bO = c4
		Y = Y + 48
		aU = aX
		F = aW
		bP = aa
		Z = ac
		goto J
	}
	goto U
V:
	m.G0 = v + 16
	m.StepsLeft = b
	return p
}
func Fn2547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ec, ed, ee, ef, eg, d, eh, ei, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, ew, ex, ey, c, h, ar, o, p, as, bP int32
	var cU, x, y, U, bQ, cV, V, W, X, Y, Z, ez, eA, eB, eC, eD int32
	var eE, eF, q, eG, eH, cW, aO, k, eI, aP, eJ, cX, eK, eL, aQ, eM int32
	var aR, at, eN, cY, eO, bR, aS, eP, cZ, c0, eQ, c1, c2, c3, l, aa int32
	var bS, eR, au, ab, bT, aT, aU, c4, bU, c5, eS, c6, c7, c8, aV, c9 int32
	var av, bV, aW, bW, bX, da, eT, db, bY, bZ, dc, eU, dd, b0, b1, b2 int32
	var b3, b4, b5, b6, aw, aX, aY, aZ, a0, a1, a2, a3, a4, eV, b7, eW int32
	var eX, ax, ac, ad, ay, az, ae, af, i, ag, eY, b8, de, b9, a5, ca int32
	var eZ, df, dg, r, ah, z, ai, dh, aj, di, cb, cc, A, a6, s, t int32
	var u, e0, e1, dj, cd, ce, a7, aA, a8, e2, a9, cf, dk, dl, dm, e3 int32
	var cg, j, ba, v, e4, dn, do, dp, bb, ch, e5, ci, e6, e7, dq, e8 int32
	var bc, dr, ds, dt, du, bd, dv, e9, fa, dw, fb, fc, fd, fe, be, bf int32
	var bg, bh, bi, ff, fg, fh, dx, n, aB, aC, aD, aE, aF, aG, fi, fj int32
	var dy, dz, fk, dA, dB, dC, dD, dE, B, cj, ak, w, aH, C, al, am int32
	var an, ao, ap, fl, ck, dF, dG, dH, dI, dJ, aI, aJ, aK, aL, fm, dK int32
	var bj, fn, fo, fp, aq, fq, cl, cm, cn, dL, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, fr, cy, fs, dM, bk, bl, bm, aM, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, ft, fu, fv, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, fw, d1, bx, by, bz, aN, bA, bB, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, fx, cz, fy, d2, cA, cB, cC, bK, bL int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, fz, cN, fA, fB, fC, fD int32
	var fE, d3, fF, fG, g, bM, fH, fI, fJ, fK, fL, fM, fN, d4, fO, fP int32
	var bN, d5, fQ, fR, d6, bO, fS, d7, fT, cO, cP, cQ, fU, d8, fV, fW int32
	var d9, fX, fY, fZ, f0, f1, f2, f3, f4, ea, f5, f6, f7, cR, f8, eb int32
	var cS, f9, ga, cT, gb, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, gc, gd, ge, gf, gg, gh, e, gi, gj, gk int32
	f = 0
	ec = m.G1
	if ec == 2 {
		goto m
	}
	c = l0
	h = l1
	ar = l2
	o = l3
	p = l4
	as = f
	bP = f
	cU = f
	x = f
	y = f
	U = f
	bQ = f
	cV = f
	V = f
	W = f
	X = f
	Y = f
	Z = f
n:
	ez = m.G1
	if ez == 2 {
		goto o
	}
	q = f
p:
	eG = m.G1
	if eG == 0 {
		goto q
	}
	aO = cU
	k = cV
r:
	eI = m.G1
	if eI == 0 {
		goto s
	}
	aP = bP
t:
	eJ = m.G1
	cX = 0
	if base.B2i32(eJ == cX)|base.B2i32(q == cX) != 0 {
		goto u
	}
v:
	eL = m.G1
	if eL == 0 {
		cT = aP
		goto f
	}
	aQ = aP
w:
	eM = m.G1
	if eM == 0 {
		goto x
	}
	aR = aO
	at = bQ
y:
	eN = m.G1
	if eN == 0 {
		goto z
	}
	aw = h
	aX = as
	aY = aQ
	aZ = aR
	a0 = x
	a1 = y
	a2 = U
	a3 = at
	a4 = V
A:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(q == 1) != 0 {
		goto B
	}
C:
	eX = m.G1
	if eX == 0 {
		cA = aw
		cB = o
		cC = p
		bK = aX
		bL = aY
		cD = aZ
		cE = a0
		cF = a1
		cG = a2
		cH = a3
		cI = a4
		cJ = W
		cK = X
		cL = Y
		cM = Z
		goto g
	}
	ax = aw
	ac = aX
	ad = aY
	ay = aZ
	az = a0
	ae = a1
	af = a2
	i = a3
	ag = a4
b:
	eY = m.G1
	if eY == 0 {
		goto D
	}
	b9 = ax
	a5 = ay
	ca = az
E:
	eZ = m.G1
	if eZ == 0 {
		goto F
	}
	df = ad
	dg = af
	r = ag
G:
	ah = b9
	z = o
	ai = p
	dh = ac
	aj = df
	di = a5
	cb = ca
	cc = ae
	A = dg
	a6 = W
	s = X
	t = Y
	u = Z
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = m.G1
	if e0 == 0 {
		goto I
	}
	ce = dh
	a7 = di
	aA = cb
	a8 = cc
J:
	e2 = m.G1
	if e2 == 0 {
		goto K
	}
	cg = ce
	j = aA
	ba = a8
	v = a6
L:
	e4 = m.G1
	if e4 == 0 {
		goto M
	}
	bb = cg
	ch = ba
N:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(q == 2) != 0 {
		goto O
	}
	dq = ch
P:
	e8 = m.G1
	if e8 == 0 {
		goto Q
	}
	ds = dq
	dt = s
R:
	du = bb
	bd = ds
	dv = dt
S:
	e9 = m.G1
	if e9 == 0 {
		goto T
	}
	be = du
	bf = j
	bg = dv
	bh = t
	bi = u
U:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(q == 3) != 0 {
		goto V
	}
	dx = be
W:
	n = dx
	aB = bf
	aC = bd
	aD = v
	aE = bg
	aF = bh
	aG = bi
c:
	fi = m.G1
	if fi == 0 {
		goto X
	}
	dA = ah
	dB = z
	dC = ai
	dD = n
	dE = aB
Y:
	B = dA
	cj = dB
	ak = dC
	w = dD
	aH = a7
	C = dE
	al = aC
	am = aD
	an = aE
	ao = aF
	ap = aG
Z:
	fl = m.G1
	if fl == 0 {
		goto aa
	}
	aI = cj
	aJ = aj
	aK = aH
	aL = A
ab:
	fm = m.G1
	if fm == 0 {
		goto ac
	}
	bj = w
ad:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(q == 4) != 0 {
		goto ae
	}
af:
	fp = m.G1
	if fp == 0 {
		bx = B
		by = aI
		bz = ak
		aN = bj
		bA = aJ
		bB = aK
		bC = C
		bD = al
		bE = aL
		bF = r
		bG = am
		bH = an
		bI = ao
		bJ = ap
		goto h
	}
	aq = bj
i:
	fq = m.G1
	if fq == 0 {
		goto ag
	}
ah:
	cl = B
	cm = aI
	cn = ak
	dL = aq
	co = aJ
	cp = aK
	cq = C
	cr = al
	cs = aL
	ct = r
	cu = am
	cv = an
	cw = ao
	cx = ap
ai:
	fr = m.G1
	if fr == 0 {
		goto aj
	}
	dM = dL
ak:
	bk = cl
	bl = cm
	bm = cn
	aM = dM
	bn = co
	bo = cp
	bp = cq
	bq = cr
	br = cs
	bs = ct
	bt = cu
	bu = cv
	bv = cw
	bw = cx
al:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(q == 5) != 0 {
		goto am
	}
an:
	fv = m.G1
	if fv == 0 {
		bx = bk
		by = bl
		bz = bm
		aN = aM
		bA = bn
		bB = bo
		bC = bp
		bD = bq
		bE = br
		bF = bs
		bG = bt
		bH = bu
		bI = bv
		bJ = bw
		goto h
	}
	dN = bk
	dO = bl
	dP = bm
	dQ = aM
	dR = bn
	dS = bo
	dT = bp
	dU = bq
	dV = br
	dW = bs
	dX = bt
	dY = bu
	dZ = bv
	d0 = bw
ao:
	fw = m.G1
	if fw == 0 {
		goto ap
	}
	d1 = dQ
aq:
	bx = dN
	by = dO
	bz = dP
	aN = d1
	bA = dR
	bB = dS
	bC = dT
	bD = dU
	bE = dV
	bF = dW
	bG = dX
	bH = dY
	bI = dZ
	bJ = d0
h:
	fx = m.G1
	if fx == 0 {
		goto ar
	}
	d2 = bA
as:
	cA = bx
	cB = by
	cC = bz
	bK = aN
	bL = d2
	cD = bB
	cE = bC
	cF = bD
	cG = bE
	cH = i
	cI = bF
	cJ = bG
	cK = bH
	cL = bI
	cM = bJ
g:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(q == 6) != 0 {
		goto at
	}
	eb = bL
au:
	cS = eb
av:
	f9 = m.G1
	if f9 == 0 {
		goto aw
	}
ax:
	cT = cS
f:
	gb = m.G1
	if gb == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 72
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
	ev = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ew = *(*int32)(unsafe.Add(a, uint32(d)+64))
	ex = *(*int32)(unsafe.Add(a, uint32(d)+68))
	ey = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = eh
	h = ey
	ar = ei
	o = ej
	p = ek
	as = el
	bP = en
	cU = em
	x = eo
	y = eq
	U = ep
	bQ = er
	cV = es
	V = et
	W = eu
	X = ev
	Y = ew
	Z = ex
	goto n
a:
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = T
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 4
	gh = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = S
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 72
	m.StepsLeft = b
	return 0
o:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	q = eF
	goto p
q:
	eH = m.G0
	cW = eH - 32
	m.G0 = cW
	if o != 0 {
		goto az
	}
aA:
	if p != 0 {
		goto aB
	}
aC:
	aO = base.B2i32(4294967290 < uint32(ar-4))
	k = cW
	goto r
az:
	*(*int32)(unsafe.Add(a, uint32(o))) = -1
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(p))) = -1
	goto aC
s:
	if aO != 0 {
		aQ = bP
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 25337390
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 195229
	*(*int32)(unsafe.Add(a, uint32(k))) = 25261302
	aP = 21
	goto t
u:
	m.StepsLeft = b - 1
	Fn2236(m, 21, 25302969, k)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		D = h
		E = o
		F = p
		G = as
		H = aP
		I = aO
		J = x
		K = y
		L = U
		N = bQ
		O = V
		P = W
		Q = X
		R = Y
		S = Z
		T = 0
		goto a
	}
	goto v
x:
	aR = base.B2i32(h == 0)
	at = 12
	goto y
z:
	if aR != 0 {
		ax = h
		ac = as
		ad = aQ
		ay = aR
		az = x
		ae = y
		af = U
		i = at
		ag = V
		goto b
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	eO = base.B2i32(cY == 0)
	if cY == 0 {
		ax = h
		ac = as
		ad = aQ
		ay = eO
		az = x
		ae = y
		af = U
		i = at
		ag = V
		goto b
	}
	bR = 1
	aS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eP = base.B2i32(aS <= 0)
	if aS <= 0 {
		b0 = aS
		b1 = eP
		b2 = x
		b3 = y
		b4 = U
		b5 = at
		b6 = V
		goto d
	}
	cZ = aS - 1
	c0 = cZ << 4
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c1 = x
	c2 = y
	c3 = c0
	l = cZ
	aa = c0 + eQ
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aa)))
	eR = base.B2i32(bS == 0)
	if bS == 0 {
		c7 = eR
		c8 = c1
		aV = c2
		c9 = c3
		goto j
	}
	au = bS
	ab = h
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aU = base.B2i32(bT != aT)
	if aU == 0 {
		goto aF
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[12]))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[12]))))
	eS = base.B2i32(bU != c5)
	if bU != c5 {
		c7 = eS
		c8 = bU
		aV = aU
		c9 = ab
		goto j
	}
aG:
	c6 = 1
	au = au + c6
	ab = ab + c6
	goto aE
d:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = h
	aw = k + 16
	aX = bR
	aY = b0
	aZ = b1
	a0 = b2
	a1 = b3
	a2 = b4
	a3 = b5
	a4 = b6
	goto A
aH:
	b0 = eU
	b1 = db
	b2 = bY
	b3 = aV
	b4 = bZ
	b5 = dd
	b6 = dc
	goto d
j:
	if l != 0 {
		db = c7
		bY = c8
		bZ = c9
		goto k
	}
	av = 0
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(h+av))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[13]))))
	bW = base.B2i32(bV != aW)
	if bW == 0 {
		goto aJ
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[12]))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[12]))))
	eT = base.B2i32(bX != da)
	if bX != da {
		db = eT
		bY = bW
		bZ = bX
		goto k
	}
aK:
	av = av + 1
	goto aI
aF:
	if bT != 0 {
		goto aG
	}
	c4 = base.B2i32(l < 0)
	if l < 0 {
		b0 = au
		b1 = c4
		b2 = aT
		b3 = aU
		b4 = ab
		b5 = l
		b6 = aa
		goto d
	}
	ax = h
	ac = bR
	ad = au
	ay = c4
	az = aT
	ae = aU
	af = ab
	i = l
	ag = aa
	goto b
k:
	dc = aa - 16
	eU = base.B2i32(0 < l)
	dd = l - 1
	if 0 < l {
		c1 = bY
		c2 = aV
		c3 = bZ
		l = dd
		aa = dc
		goto aD
	}
	goto aH
aJ:
	if aW != 0 {
		goto aK
	}
	ax = h
	ac = bR
	ad = av
	ay = bV
	az = bW
	ae = aV
	af = aW
	i = 0
	ag = aa
	goto b
B:
	b7 = 1
	m.StepsLeft = b - 1
	Fn2326(m, c, b7, 25206154, aw)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == b7 {
		D = aw
		E = o
		F = p
		G = aX
		H = aY
		I = aZ
		J = a0
		K = a1
		L = a2
		N = a3
		O = a4
		P = W
		Q = X
		R = Y
		S = Z
		T = b7
		goto a
	}
	goto C
D:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = b8
	de = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b9 = b8
	a5 = base.B2i32(b8 < de)
	ca = de
	goto E
F:
	if a5 != 0 {
		df = 0
		dg = 4
		r = base.B2i32(i == 12)
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	cl = b9
	cm = o
	cn = p
	dL = ac
	co = ad
	cp = a5
	cq = ca
	cr = ae
	cs = af
	ct = ag
	cu = W
	cv = X
	cw = Y
	cx = Z
	goto ai
I:
	if r != 0 {
		goto aL
	}
	if aj != i {
		B = ah
		cj = z
		ak = ai
		w = 0
		aH = z
		C = cb
		al = cc
		am = a6
		an = s
		ao = t
		ap = u
		goto Z
	}
aL:
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dj = *(*int32)(unsafe.Add(a, uint32(A+e1)))
	cd = 0
	ce = cd
	a7 = cd
	aA = dj
	a8 = base.B2i32(dj == cd)
	goto J
K:
	if a8 != 0 {
		n = ce
		aB = aA
		aC = a8
		aD = a6
		aE = s
		aF = t
		aG = u
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = cf
	dk = 6
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+20)))
	if dl != 0 {
		n = dk
		aB = dl
		aC = a9
		aD = cf
		aE = s
		aF = t
		aG = u
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(a9)))
	e3 = *(*int32)(unsafe.Add(a, uint32(dm)+232))
	cg = dk
	j = dm
	ba = e3
	v = cf
	goto L
M:
	if ba != 0 {
		du = cg
		bd = ba
		dv = s
		goto S
	}
	dn = 0
	do = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	dp = base.B2i32(do != 5)
	if do != 5 {
		n = dn
		aB = j
		aC = dp
		aD = v
		aE = s
		aF = t
		aG = u
		goto c
	}
	bb = dn
	ch = dp
	goto N
O:
	ci = 0
	m.StepsLeft = b - 1
	e6 = Fn2302(m, v, 25175356, ci, ci, ci)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		D = ah
		E = z
		F = ai
		G = bb
		H = aj
		I = a7
		J = j
		K = ch
		L = A
		N = i
		O = r
		P = v
		Q = s
		R = t
		S = u
		T = 2
		goto a
	}
	dq = e6
	goto P
Q:
	bc = *(*int32)(unsafe.Add(a, uint32(j)+232))
	dr = base.B2i32(bc == 0)
	if bc == 0 {
		n = bb
		aB = j
		aC = bc
		aD = v
		aE = dr
		aF = t
		aG = u
		goto c
	}
	ds = bc
	dt = dr
	goto R
T:
	if ar <= 0 {
		goto aM
	}
	fa = *(*int32)(unsafe.Add(a, uint32(j)+192))
	dw = fa
aN:
	fb = *(*int32)(unsafe.Add(a, uint32(j)+196))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(j)+11)))
	fd = *(*int32)(unsafe.Add(a, uint32(j)+168))
	fe = *(*int32)(unsafe.Add(a, uint32(j)+224))
	be = dw
	bf = fe
	bg = fb
	bh = fc
	bi = fd
	goto U
aM:
	dw = 0
	goto aN
V:
	m.StepsLeft = b - 1
	fg = Fn2548(m, bd, v, ar, be, bg, bh, bi, bf, z, ai)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		D = ah
		E = z
		F = ai
		G = be
		H = aj
		I = a7
		J = bf
		K = bd
		L = A
		N = i
		O = r
		P = v
		Q = bg
		R = bh
		S = bi
		T = 3
		goto a
	}
	dx = fg
	goto W
X:
	fj = base.B2i32(n == 5)
	if n == 5 {
		goto aO
	}
	dy = ah
aP:
	if n == 5 {
		goto aQ
	}
	dz = n
aR:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dA = dy
	dB = fj
	dC = 0
	dD = dz
	dE = fk
	goto Y
aO:
	dy = 1
	goto aP
aQ:
	dz = 0
	goto aR
aa:
	ck = aj + 1
	if ck < C {
		goto aS
	}
	dH = cj
	dI = aH
	dJ = A
aT:
	aI = dH
	aJ = ck
	aK = dI
	aL = dJ
	goto ab
aS:
	dF = A + 16
	dG = base.B2i32(w == 0)
	if w == 0 {
		ah = B
		z = aH
		ai = ak
		dh = w
		aj = ck
		di = dG
		cb = C
		cc = al
		A = dF
		a6 = am
		s = an
		t = ao
		u = ap
		goto H
	}
	dH = aH
	dI = dG
	dJ = dF
	goto aT
ac:
	if w != 0 {
		aq = w
		goto i
	}
	if B == 0 {
		aq = w
		goto i
	}
	dK = 5
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dK
	bj = dK
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn2319(m, c, 5)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		D = B
		E = aI
		F = ak
		G = bj
		H = aJ
		I = aK
		J = C
		K = al
		L = aL
		N = i
		O = r
		P = am
		Q = an
		R = ao
		S = ap
		T = 4
		goto a
	}
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aq
	if aq != 0 {
		bk = B
		bl = aI
		bm = ak
		aM = aq
		bn = aJ
		bo = aK
		bp = C
		bq = al
		br = aL
		bs = r
		bt = am
		bu = an
		bv = ao
		bw = ap
		goto al
	}
	goto ah
aj:
	cy = 0
	fs = *(*int32)(unsafe.Add(a, uint32(c)+312))
	if fs == cy {
		dN = cl
		dO = cm
		dP = cn
		dQ = cy
		dR = co
		dS = cp
		dT = cq
		dU = cr
		dV = cs
		dW = ct
		dX = cu
		dY = cv
		dZ = cw
		d0 = cx
		goto ao
	}
	dM = cy
	goto ak
am:
	m.StepsLeft = b - 1
	Fn2319(m, c, aM)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		D = bk
		E = bl
		F = bm
		G = aM
		H = bn
		I = bo
		J = bp
		K = bq
		L = br
		N = i
		O = bs
		P = bt
		Q = bu
		R = bv
		S = bw
		T = 5
		goto a
	}
	goto an
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = -1
	d1 = 0
	goto aq
ar:
	if aN != 0 {
		cA = bx
		cB = by
		cC = bz
		bK = aN
		bL = bA
		cD = bB
		cE = bC
		cF = bD
		cG = bE
		cH = i
		cI = bF
		cJ = bG
		cK = bH
		cL = bI
		cM = bJ
		goto g
	}
	cz = 0
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if fy == cz {
		cS = cz
		goto av
	}
	d2 = cz
	goto as
at:
	cN = 0
	fA = m.G1
	if fA == 2 {
		goto aU
	}
	g = c
	bM = bK
aV:
	fH = m.G1
	if fH == 2 {
		goto aW
	}
	d4 = cN
aX:
	fO = m.G1
	if fO == 0 {
		goto aY
	}
	bN = cN
	d5 = cN
aZ:
	fQ = m.G1
	if fQ == 0 {
		goto a0
	}
	cQ = bM
a1:
	fU = m.G1
	d8 = 0
	if base.B2i32(fU == d8)|base.B2i32(d4 == d8) != 0 {
		goto a2
	}
a3:
	fW = m.G1
	if fW == 0 {
		goto a4
	}
	d9 = cQ
a5:
	fX = m.G1
	if fX == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f8 = m.G1
	if f8 == 1 {
		D = cA
		E = cB
		F = cC
		G = bK
		H = bL
		I = cD
		J = cE
		K = cF
		L = cG
		N = cH
		O = cI
		P = cJ
		Q = cK
		R = cL
		S = cM
		T = 6
		goto a
	}
	eb = cR
	goto au
aU:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 8
	fE = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(d3)))
	fG = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	g = fF
	bM = fG
	goto aV
a7:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = 0
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 4
	f4 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = g
	*(*int32)(unsafe.Add(a, uint32(ea)+4)) = cQ
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 8
	cR = 0
	goto e
aW:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	d4 = fN
	goto aX
aY:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+83)))
	bN = fP
	d5 = base.B2i32(bM == 3082)
	goto aZ
a0:
	if d5|bN&255 == 0 {
		d9 = bM
		goto a5
	}
	fR = base.B2i32(bN&255 == 0)
	if bN&255 == 0 {
		cP = fR
		goto l
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(g)+220))
	if d6 != 0 {
		cP = d6
		goto l
	}
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(g)+320)) = bO
	*(*uint8)(unsafe.Add(a, uint32(g)+83)) = uint8(bO)
	fS = *(*int32)(unsafe.Add(a, uint32(g)+328))
	d7 = fS - 1
	*(*int32)(unsafe.Add(a, uint32(g)+328)) = d7
	if d7 == bO {
		goto a8
	}
	cO = bO
a9:
	*(*uint16)(unsafe.Add(a, uint32(g)+332)) = uint16(cO)
	cP = cO
l:
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = 7
	cQ = cP
	goto a1
a8:
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(g)+334)))
	cO = fT
	goto a9
a2:
	m.StepsLeft = b - 1
	Fn2319(m, g, 7)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		goto a7
	}
	goto a3
a4:
	cR = 7
	goto e
a6:
	fY = *(*int32)(unsafe.Add(a, uint32(g)+72))
	cR = d9 & fY
	goto e
aw:
	ga = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if ga != 0 {
		cT = cS
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 0
	goto ax
ay:
	m.G0 = k + 32
	m.StepsLeft = b
	return cT
}
func Fn2789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var F, b0, b1, b2, b3, b4, g, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, f, i, j, V, W, b, a7, a8, a9, ba, bb, l, ch int32
	var ci, cj, ck, cl, cm, cn, n, co, cp, aK, bc, cq, aL, I, J, A int32
	var cr, cs, ag, X, ct, bd, cu, Y, cv, cw, cx, be, cy, cz, B, cA int32
	var cB, bf, bg, bh, e, cC, bi, ah, C, cD, cE, ai, cF, bj, cG, bk int32
	var cH, bl, cI, cJ, aj, cK, cL, cM, cN, cO, cP, cQ, cR, K, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, bm, c0, c1, c2, bn, c3, c4, c5, c6, c7 int32
	var c8, c9, bo, da, db, dc, dd, de, bp, df, dg, Z, dh, bq, br, bs int32
	var aa, L, di, ak, bt, dj, N, al, dk, dl, am, dm, dn, do, aM, dp int32
	var dq, bu, dr, ds, bv, bw, bx, by, aN, dt, du, an, dv, dw, ao, O int32
	var P, dx, dy, ab, dz, bz, dA, dB, dC, ap, dD, bA, bB, dE, bC, aO int32
	var dF, dG, dH, aq, dI, bD, bE, dJ, ar, dK, bF, dL, as, Q, ac, dM int32
	var dN, dO, at, dP, aP, bG, dQ, au, aQ, dR, dS, dT, dU, dV, dW, dX int32
	var dY, R, dZ, d0, d1, d2, d3, d4, d5, d6, bH, d7, d8, d9, bI, ea int32
	var eb, ec, ed, ee, ef, eg, bJ, eh, ei, ej, ek, el, em, en, bK, bL int32
	var G, av, eo, aR, aw, ax, ep, ay, eq, er, es, aS, et, eu, ev, aT int32
	var aU, ew, ex, ey, aV, ez, az, aA, aW, aX, aY, eA, eB, aZ, a0, eC int32
	var eD, eE, aB, eF, c, bM, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP int32
	var bN, eQ, bO, eR, eS, eT, eU, bP, bQ, bR, eV, a1, eW, aC, eX, eY int32
	var eZ, e0, bS, ad, e1, e2, e3, aD, e4, o, p, q, r, s, t, u int32
	var e5, e6, e7, e8, e9, fa, h, fb, fc, fd int32
	var bT, fe, ff, fg, k, z, v, aE, fh, H, fi, fj, bU, S, ae, D int64
	var a2, bV, aF, T, E, af, bW, aG, fk, fl, bX, a3, bY, aH, aI, fm int64
	var U, aJ, a4, a5, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy int64
	var fz, fA, fB, fC, fD, fE, fF, fG, fH, a6, bZ, w, x, y int64
	_, _ = dq, dr
	F = 0
	bT = 0
	b0 = m.G1
	if b0 == 2 {
		goto j
	}
	f = l0
	i = l1
	j = l2
	k = l3
	V = l4
	W = l5
	b = l6
	a7 = F
	a8 = F
	a9 = F
	ba = F
	z = bT
	bb = F
	l = F
	v = bT
k:
	ch = m.G1
	if ch == 2 {
		goto l
	}
	n = F
m:
	co = m.G1
	if co == 0 {
		goto n
	}
	aL = a7
	I = a8
	J = a9
	A = ba
o:
	cr = m.G1
	if cr == 0 {
		goto p
	}
	ag = aL
	X = bb
q:
	ct = m.G1
	if ct == 0 {
		goto r
	}
	Y = ag
s:
	cv = m.G1
	if cv|Y == 0 {
		goto t
	}
	cx = m.G1
	be = 0
	if base.B2i32(cx == be)|base.B2i32(n == be) != 0 {
		goto u
	}
	B = J
v:
	cA = m.G1
	if cA == 0 {
		goto w
	}
	bg = Y
x:
	bh = bg
	e = B
y:
	cC = m.G1
	if cC == 0 {
		goto z
	}
	ah = bh
	C = I
A:
	cD = m.G1
	if cD == 0 {
		goto B
	}
	ai = ah
C:
	cF = m.G1
	if cF == 0 {
		goto D
	}
	aj = ai
	H = z
E:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(n == 1) != 0 {
		goto F
	}
	S = v
G:
	dg = m.G1
	if dg == 0 {
		goto H
	}
	br = aj
	bs = C
I:
	aa = br
	L = bs
	ae = H
	D = S
c:
	di = m.G1
	if di == 0 {
		goto J
	}
	N = aa
	al = L
	aF = ae
K:
	dk = m.G1
	if dk == 0 {
		goto L
	}
	am = al
M:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(n == 2) != 0 {
		goto N
	}
	aM = am
O:
	dp = m.G1
	if dp == 0 {
		goto P
	}
	bw = aM
	bx = l
Q:
	by = bw
	aN = bx
R:
	dt = m.G1
	if dt == 0 {
		goto S
	}
	an = by
T:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(n == 3) != 0 {
		goto U
	}
V:
	ao = N
	O = an
	T = aF
	P = aN
	E = D
e:
	dx = m.G1
	if dx == 0 {
		goto W
	}
	ab = ao
X:
	dz = m.G1
	if ab != 0 {
		goto Y
	}
	bz = 1
Z:
	if bz != 0 {
		goto aa
	}
	bB = ab
ab:
	dE = m.G1
	if dE == 0 {
		goto ac
	}
	aO = bB
	af = T
ad:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(n == 5) != 0 {
		goto ae
	}
	aq = aO
af:
	dI = m.G1
	if aq != 0 {
		goto ag
	}
	bD = 1
ah:
	if bD == 0 {
		ar = aq
		aG = af
		goto ai
	}
	bE = aq
	bW = af
aj:
	dJ = m.G1
	if dJ == 0 {
		goto ak
	}
	ar = bE
	aG = bW
ai:
	dK = m.G1
	if dK == 0 {
		goto al
	}
	as = ar
	Q = O
	ac = P
am:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(n == 6) != 0 {
		goto an
	}
	at = as
ao:
	dP = m.G1
	if dP == 0 {
		goto ap
	}
	au = f
	aQ = at
aq:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(n == 7) != 0 {
		goto ar
	}
	a3 = k
as:
	en = m.G1
	if en == 0 {
		goto at
	}
au:
	bK = au
	bY = a3
	bL = aQ
	G = Q
	aH = aG
	av = ac
	aI = E
av:
	eo = m.G1
	if eo == 0 {
		goto aw
	}
	aw = bK
	U = bY
	ax = bL
ax:
	ep = m.G1
	if ep == 0 {
		goto ay
	}
	ay = aw
az:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(n == 8) != 0 {
		goto aA
	}
	aS = ax
aB:
	et = m.G1
	if et == 0 {
		goto aC
	}
	aT = ay
	aU = aS
aD:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(n == 9) != 0 {
		goto aE
	}
	aV = aU
aF:
	ez = m.G1
	if ez == 0 {
		goto aG
	}
	az = aT
	aJ = U
	aA = aV
	aW = G
	aX = e
	a4 = aH
	aY = av
	a5 = aI
g:
	eA = m.G1
	if eA == 0 {
		goto aH
	}
	aZ = az
	a0 = i
aI:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(n == 10) != 0 {
		goto aJ
	}
	aB = aA
aK:
	eF = m.G1
	if eF == 0 {
		goto aL
	}
	bS = aB
aM:
	ad = bS
d:
	e1 = m.G1
	if e1 == 0 {
		goto aN
	}
aO:
	aD = ad
f:
	e4 = m.G1
	if e4 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 72
	b4 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fe = *(*int64)(unsafe.Add(a, uint32(g)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+44))
	ff = *(*int64)(unsafe.Add(a, uint32(g)+48))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+56))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+60))
	fg = *(*int64)(unsafe.Add(a, uint32(g)+64))
	cg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = b5
	i = cg
	j = b6
	k = fe
	V = b7
	W = b8
	b = b9
	a7 = ca
	a8 = cb
	a9 = cc
	ba = cd
	z = ff
	bb = ce
	l = cf
	v = fg
	goto k
a:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = u
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = A
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = t
	*(*int64)(unsafe.Add(a, uint32(h)+64)) = y
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 72
	m.StepsLeft = d
	return 0
l:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	n = cn
	goto m
n:
	if 128 <= uint32(j) {
		goto aQ
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[14]))))
	aK = cp
aR:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(bc)+128))
	aL = 18
	I = base.B2i32(cq < aK)
	J = bc
	A = aK
	goto o
aQ:
	aK = int32(uint32(j-12) >> 1)
	goto aR
p:
	if I != 0 {
		aD = aL
		goto f
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	ag = base.B2i32(uint32(A) < 4001)
	X = cs
	goto q
r:
	if ag != 0 {
		az = f
		aJ = k
		aA = ag
		aW = I
		aX = J
		a4 = z
		aY = l
		a5 = v
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if bd != 0 {
		az = f
		aJ = k
		aA = bd
		aW = I
		aX = J
		a4 = z
		aY = l
		a5 = v
		goto g
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	Y = base.B2i32(cu&16 == 0)
	goto s
t:
	cw = *(*int32)(unsafe.Add(a, uint32(f)+80))
	bh = Y
	e = cw
	goto y
u:
	m.StepsLeft = d - 1
	cy = Fn2267(m, J, 32)
	a = m.M
	d = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		o = f
		p = i
		w = k
		q = Y
		r = I
		s = J
		x = z
		t = l
		y = v
		u = 0
		goto a
	}
	B = cy
	goto v
w:
	if B != 0 {
		aE = 0
		*(*int64)(unsafe.Add(a, uint32(B)+24)) = aE
		*(*int64)(unsafe.Add(a, uint32(B)+16)) = aE
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = aE
		*(*int64)(unsafe.Add(a, uint32(B))) = aE
		*(*int32)(unsafe.Add(a, uint32(f)+80)) = B
		cB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
		bf = cB | 16
		*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(bf)
		bg = bf
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = 0
	m.StepsLeft = d
	return 7
z:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = base.B2i32(bi == 0)
	C = bi
	goto A
B:
	if ah != 0 {
		ao = ah
		O = C
		T = z
		P = l
		E = v
		goto e
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ai = base.B2i32(cE != i)
	goto C
D:
	if ai != 0 {
		aa = ai
		L = C
		ae = z
		D = v
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cG = base.B2i32(bj != V)
	if bj != V {
		aa = cG
		L = C
		ae = z
		D = v
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cH = base.B2i32(bk != W)
	if bk != W {
		aa = cH
		L = C
		ae = z
		D = v
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cI = base.B2i32(bl != j)
	if bl != j {
		aa = cI
		L = C
		ae = z
		D = v
		goto c
	}
	fh = *(*int64)(unsafe.Add(a, uint32(e)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	aj = cJ
	H = fh
	goto E
F:
	cL = m.G1
	if cL == 2 {
		goto aS
	}
	K = aj
aT:
	cS = m.G1
	cT = m.G1
	if cT == 2 {
		goto aU
	}
	bm = 0
aV:
	if base.B2i32(cS == 0)|base.B2i32(bm == 0) != 0 {
		goto aW
	}
aX:
	c1 = m.G1
	if c1 == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bp = 1
	df = m.G1
	if df == bp {
		o = f
		p = i
		w = k
		q = aj
		r = C
		s = e
		x = H
		t = l
		y = v
		u = bp
		goto a
	}
	S = bU
	goto G
aS:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	K = cR
	goto aT
aZ:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	bo = 4
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + bo
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = K
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + bo
	bU = 0
	goto h
aU:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	bm = cZ
	goto aV
aW:
	m.StepsLeft = d - 1
	Fn2420(m, K)
	a = m.M
	d = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto aZ
	}
	goto aX
aY:
	c2 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	fi = int64(*(*uint32)(unsafe.Add(a, uint32(c2)+36)))
	bn = *(*int32)(unsafe.Add(a, uint32(K)+116))
	fj = int64(*(*uint32)(unsafe.Add(a, uint32(bn)+4)))
	c3 = *(*int32)(unsafe.Add(a, uint32(K)+40))
	c4 = *(*int32)(unsafe.Add(a, uint32(bn)+56))
	bU = fi*(fj-1) + base.I64_extend_i32_s(c3-c4)
	goto h
H:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	dh = base.B2i32(H == S)
	if H == S {
		bK = f
		bY = k
		bL = dh
		G = Z
		aH = H
		av = l
		aI = S
		goto av
	}
	bq = base.B2i32(Z == 0)
	if Z == 0 {
		ao = bq
		O = Z
		T = H
		P = l
		E = S
		goto e
	}
	br = bq
	bs = Z
	goto I
J:
	ak = L - 8
	a2 = *(*int64)(unsafe.Add(a, uint32(ak)))
	bt = base.B2i32(uint64(a2) < 2)
	if bt != 0 {
		dj = *(*int32)(unsafe.Add(a, _consts[16]))
		N = ak
		al = base.B2i32(dj == 0)
		aF = a2
		goto K
	}
	bV = a2 - 1
	*(*int64)(unsafe.Add(a, uint32(ak))) = bV
	ao = ak
	O = bt
	T = bV
	P = l
	E = D
	goto e
L:
	if al != 0 {
		by = al
		aN = l
		goto R
	}
	dl = *(*int32)(unsafe.Add(a, _consts[17]))
	am = dl
	goto M
N:
	m.StepsLeft = d - 1
	dn = m.T0[am].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	d = m.StepsLeft
	do = m.G1
	if do == 1 {
		o = f
		p = i
		w = k
		q = N
		r = am
		s = e
		x = aF
		t = l
		y = D
		u = 2
		goto a
	}
	aM = dn
	goto O
P:
	dq = 28480488
	bu = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = bu - aM
	dr = 28480524
	ds = *(*int32)(unsafe.Add(a, _consts[19]))
	bv = ds - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = bv
	bw = bv
	bx = bu
	goto Q
S:
	du = *(*int32)(unsafe.Add(a, _consts[20]))
	an = du
	goto T
U:
	m.StepsLeft = d - 1
	m.T0[an].(func(*base.Module, int32))(m, N)
	a = m.M
	d = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		o = f
		p = i
		w = k
		q = N
		r = an
		s = e
		x = aF
		t = aN
		y = D
		u = 3
		goto a
	}
	goto V
W:
	dy = *(*int32)(unsafe.Add(a, _consts[21]))
	ab = dy
	goto X
Y:
	bz = dz
	goto Z
aa:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(n == 4) != 0 {
		goto a0
	}
	ap = ab
a1:
	dD = m.G1
	if ap != 0 {
		goto a2
	}
	bA = 1
a3:
	if bA == 0 {
		bE = ap
		bW = T
		goto aj
	}
	bB = ap
	goto ab
a0:
	m.StepsLeft = d - 1
	dB = Fn2247(m)
	a = m.M
	d = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		o = f
		p = i
		w = k
		q = ab
		r = O
		s = e
		x = T
		t = P
		y = E
		u = 4
		goto a
	}
	ap = dB
	goto a1
a2:
	bA = dD
	goto a3
ac:
	bC = A + 12
	aO = bC
	af = base.I64_extend_i32_u(bC)
	goto ad
ae:
	m.StepsLeft = d - 1
	dG = Fn2251(m, af)
	a = m.M
	d = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		o = f
		p = i
		w = k
		q = aO
		r = O
		s = e
		x = af
		t = P
		y = E
		u = 5
		goto a
	}
	aq = dG
	goto af
ag:
	bD = dI
	goto ah
ak:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = d
	return 7
al:
	*(*int64)(unsafe.Add(a, uint32(ar))) = 1
	bF = ar + 8
	*(*int32)(unsafe.Add(a, uint32(e))) = bF
	dL = *(*int32)(unsafe.Add(a, uint32(f)+36))
	as = dL
	Q = bF
	ac = base.I32_wrap_i64(k)
	goto am
an:
	m.StepsLeft = d - 1
	dN = Fn2493(m, as, ac, A, Q, 0)
	a = m.M
	d = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		o = f
		p = i
		w = k
		q = as
		r = Q
		s = e
		x = aG
		t = ac
		y = E
		u = 6
		goto a
	}
	at = dN
	goto ao
ap:
	if at != 0 {
		aD = at
		goto f
	}
	aP = Q + A
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(aP)+2)) = uint8(bG)
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(bG)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	au = dQ
	aQ = aP
	goto aq
ar:
	dS = m.G1
	if dS == 2 {
		goto a4
	}
	R = au
a5:
	dZ = m.G1
	d0 = m.G1
	if d0 == 2 {
		goto a6
	}
	bH = 0
a7:
	if base.B2i32(dZ == 0)|base.B2i32(bH == 0) != 0 {
		goto a8
	}
a9:
	d8 = m.G1
	if d8 == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	em = m.G1
	if em == 1 {
		o = au
		p = i
		w = k
		q = aQ
		r = Q
		s = e
		x = aG
		t = ac
		y = E
		u = 7
		goto a
	}
	a3 = bX
	goto as
a4:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	R = dY
	goto a5
bb:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = 0
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bJ = 4
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + bJ
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = R
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + bJ
	bX = 0
	goto i
a6:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bH = d6
	goto a7
a8:
	m.StepsLeft = d - 1
	Fn2420(m, R)
	a = m.M
	d = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		goto bb
	}
	goto a9
ba:
	d9 = *(*int32)(unsafe.Add(a, uint32(R)+20))
	fk = int64(*(*uint32)(unsafe.Add(a, uint32(d9)+36)))
	bI = *(*int32)(unsafe.Add(a, uint32(R)+116))
	fl = int64(*(*uint32)(unsafe.Add(a, uint32(bI)+4)))
	ea = *(*int32)(unsafe.Add(a, uint32(R)+40))
	eb = *(*int32)(unsafe.Add(a, uint32(bI)+56))
	bX = fk*(fl-1) + base.I64_extend_i32_s(ea-eb)
	goto i
at:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a3
	goto au
aw:
	aR = G - 8
	fm = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(aR))) = fm + 1
	aw = base.B2i32(j&1 == 0)
	U = base.I64_extend_i32_u(A)
	ax = aR
	goto ax
ay:
	if aw != 0 {
		aT = aw
		aU = ax
		goto aD
	}
	ay = X | 128
	goto az
aA:
	m.StepsLeft = d - 1
	er = Fn2315(m, b, G, U, ay, 1419)
	a = m.M
	d = m.StepsLeft
	es = m.G1
	if es == 1 {
		o = ay
		p = i
		w = U
		q = ax
		r = G
		s = e
		x = aH
		t = av
		y = aI
		u = 8
		goto a
	}
	aS = er
	goto aB
aC:
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	ev = eu | 512
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ev)
	ad = aS
	goto d
aE:
	m.StepsLeft = d - 1
	ex = Fn2315(m, b, G, U, 0, 1419)
	a = m.M
	d = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		o = aT
		p = i
		w = U
		q = aU
		r = G
		s = e
		x = aH
		t = av
		y = aI
		u = 9
		goto a
	}
	aV = ex
	goto aF
aG:
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(X)
	ad = aV
	goto d
aH:
	eB = *(*int32)(unsafe.Add(a, uint32(az)+36))
	aZ = eB
	a0 = base.I32_wrap_i64(aJ)
	goto aI
aJ:
	m.StepsLeft = d - 1
	eD = Fn2421(m, aZ, a0, A, b)
	a = m.M
	d = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		o = aZ
		p = a0
		w = aJ
		q = aA
		r = aW
		s = aX
		x = a4
		t = aY
		y = a5
		u = 10
		goto a
	}
	aB = eD
	goto aK
aL:
	if aB != 0 {
		aD = aB
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch j {
	case 0, 11:
		goto bc
	case 1:
		goto bd
	case 2:
		goto be
	case 3:
		goto bf
	case 4:
		goto bg
	case 5:
		goto bh
	case 6:
		goto bi
	case 7:
		goto bj
	case 8, 9:
		goto bk
	case 10:
		goto bl
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	a1 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32(j-12) >> (uint(a1) % 32))
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(j&a1<<(uint(a1)%32))+uint32(_consts[15]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(eW)
b:
	aC = 0
	if j&1 == aC {
		ad = aC
		goto d
	}
	if X != 1 {
		ad = aC
		goto d
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eY = 0
	*(*uint8)(unsafe.Add(a, uint32(A+eX))) = uint8(eY)
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	e0 = eZ | 512
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(e0)
	bS = aC
	goto aM
bk:
	eV = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(eV)
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(j - 8)
	goto b
bj:
	fA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	fB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	fC = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	fD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	fE = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	fF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	fG = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	fH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	a6 = fA + (fB<<48 | fC<<56 | fD<<40 | fE<<32 | fF<<24 | fG<<16 | fH<<8)
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	bP = 8
	if a6&4503599627370495 != 0 {
		goto bm
	}
	bQ = bP
bn:
	bZ = 9218868437227405312
	if a6&bZ != bZ {
		goto bo
	}
	bR = bQ
bp:
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bR)
	goto b
bi:
	fs = int64(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	ft = int64(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	fu = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	fv = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	fw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	fx = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	fy = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	fz = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	eU = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(eU)
	*(*int64)(unsafe.Add(a, uint32(b))) = fs + (fy<<48 | fz<<56 | fx<<40 | fw<<32 | fv<<24 | fu<<16 | ft<<8)
	goto b
bh:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	eS = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	fo = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	fp = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	fq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	fr = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	eT = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(eT)
	*(*int64)(unsafe.Add(a, uint32(b))) = fo | (fq<<16 | fr<<24 | fp<<8) | base.I64_extend_i32_u(eR|eS<<8)<<32
	goto b
bg:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	eQ = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(eQ)
	bO = 16711935
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_s(base.I32_rotr(bN, int32(24))&bO | base.I32_rotr(bN&bO, int32(8)))
	goto b
bf:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	eO = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	eP = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(eP)
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_s(eM | (eN<<8 | eO<<16))
	goto b
be:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	eK = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	eL = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(eL)
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_s(eJ | eK<<8)
	goto b
bd:
	fn = int64(*(*int8)(unsafe.Add(a, uint32(c))))
	eI = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(eI)
	*(*int64)(unsafe.Add(a, uint32(b))) = fn
	goto b
bc:
	eH = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(eH)
	goto b
bl:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bM
	eG = 1025
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(eG)
	*(*int32)(unsafe.Add(a, uint32(b))) = bM
	goto b
bm:
	bQ = 1
	goto bn
bo:
	bR = bP
	goto bp
aN:
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	e3 = e2 & 49151
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(e3)
	goto aO
aP:
	m.StepsLeft = d
	return aD
}
func Fn2815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, b8, b9, ca, cb, cc, j, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, cp, b, e, J, d, K, h, bk, bl, aF, ad, L, G int32
	var aG, cq, cr, cs, ct, cu, cv, cw, q, cx, cy, bm, cz, ae, f, cA int32
	var aH, cB, bn, Q, bo, af, bp, cC, bq, aI, cD, cE, ag, p, r, g int32
	var cF, R, br, cG, bs, bt, aJ, ah, cH, bu, cI, cJ, aK, cK, aL, N int32
	var cL, bv, cM, bw, S, T, cN, bx, cO, cP, by, cQ, aM, cR, aN, cS int32
	var cT, cU, bz, U, aO, aP, cV, bA, bB, bC, bD, cW, cX, V, H, cY int32
	var cZ, I, c0, c1, W, bE, ai, c2, bF, bG, c3, bH, bI, bJ, bK, c4 int32
	var aQ, l, n, o, i, O, c5, bL, c6, c7, c8, aj, c9, da, db, X int32
	var dc, Y, dd, aR, bM, ak, aS, de, df, dg, bN, bO, dh, aT, bP, al int32
	var P, Z, di, am, dj, dk, aU, aV, dl, bQ, an, aW, dm, dn, do, ao int32
	var dp, dq, dr, bR, bS, bT, bU, bV, aX, ds, aY, bW, dt, bX, aa, bY int32
	var ap, du, dv, aq, bZ, b0, b1, dw, ab, aZ, ar, as, b2, dx, dy, b3 int32
	var dz, dA, b4, dB, at, dC, a0, dD, b5, b6, a1, dE, dF, au, a2, a3 int32
	var a4, a5, dG, dH, dI, a6, b7, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, dJ, av, aw, ax, ac, ay, az, aA, aB, aC, aD, aE, dK, bi int32
	var bj, dL, dM, t, dN, u, v, w, x, y, z, A, B, C, D, E int32
	var F, dO, dP, dQ, dR, dS, dT, k, dU, dV, dW int32
	s = 0
	b8 = m.G1
	if b8 == 2 {
		goto j
	}
	b = l0
	e = l1
	J = l2
	d = l3
	K = l4
	h = l5
	bk = s
	bl = s
	aF = s
	ad = s
	L = s
	G = s
	aG = s
k:
	cq = m.G1
	if cq == 2 {
		goto l
	}
	q = s
m:
	cx = m.G1
	if cx == 0 {
		goto n
	}
	ae = bk
	f = bl
o:
	cA = m.G1
	if cA == 0 {
		goto p
	}
	ag = K
	p = ae
	r = aF
	g = aG
q:
	cF = m.G1
	if cF == 0 {
		goto r
	}
	aJ = ag
	ah = ad
s:
	cH = m.G1
	bu = 0
	if base.B2i32(cH == bu)|base.B2i32(q == bu) != 0 {
		goto t
	}
	aK = aJ
u:
	cK = m.G1
	if cK == 0 {
		U = aK
		aO = p
		aP = ah
		goto e
	}
	aL = aK
	N = ah
f:
	cL = m.G1
	if cL == 0 {
		goto v
	}
	S = aL
	T = p
w:
	cN = m.G1
	if S != 0 {
		goto x
	}
	bx = 1
y:
	if bx != 0 {
		goto z
	}
	aN = S
A:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(q == 2) != 0 {
		goto B
	}
	bz = aN
C:
	U = bz
	aO = T
	aP = N
e:
	cV = m.G1
	if U != 0 {
		goto D
	}
	bA = 1
E:
	if bA == 0 {
		t = U
		goto b
	}
	bB = U
	bC = aO
	bD = aP
F:
	cW = m.G1
	if cW == 0 {
		goto G
	}
	aQ = bB
	l = bC
	n = r
	o = bD
	i = L
	O = G
H:
	c5 = m.G1
	if c5 == 0 {
		goto I
	}
	aj = aQ
J:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(q == 3) != 0 {
		goto K
	}
	X = aj
L:
	dc = m.G1
	if dc != 0 {
		goto M
	}
	Y = base.B2i32(X == 0)
N:
	dd = m.G1
	if dd == 0 {
		goto O
	}
	ak = X
	aS = l
P:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(q == 4) != 0 {
		goto Q
	}
R:
	dg = m.G1
	if dg == 0 {
		t = ak
		goto b
	}
	bN = ak
	bO = aS
S:
	dh = m.G1
	if dh == 0 {
		goto T
	}
	bP = bN
U:
	al = bP
	P = bO
	Z = Y
c:
	di = m.G1
	if di != 0 {
		goto V
	}
	am = base.B2i32(i+g <= P)
W:
	dj = m.G1
	if dj == 0 {
		goto X
	}
	an = am
	aW = P
Y:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(q == 5) != 0 {
		goto Z
	}
	ao = an
aa:
	dp = m.G1
	if dp == 0 {
		goto ab
	}
	bT = ao
	bU = aW
ac:
	bV = bT
	aX = bU
ad:
	ds = m.G1
	if ds == 0 {
		goto ae
	}
	bX = bV
af:
	aa = bX
	bY = aX
	ap = Z
ag:
	du = m.G1
	if du == 0 {
		goto ah
	}
	au = e
	a2 = d
	a3 = aa
	a4 = h
	a5 = bY
ai:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(q == 6) != 0 {
		goto aj
	}
ak:
	dI = m.G1
	if dI == 0 {
		goto al
	}
	b7 = a3
am:
	a7 = b
	a8 = au
	a9 = a2
	ba = b7
	bb = a4
	bc = a5
	bd = n
	be = o
	bf = i
	bg = ap
	bh = g
g:
	dJ = m.G1
	if dJ == 0 {
		goto an
	}
	av = a7
	aw = a8
	ax = a9
	ac = ba
	ay = bb
	az = bc
	aA = bd
	aB = be
	aC = bf
	aD = bg
	aE = bh
d:
	dK = m.G1
	if dK == 0 {
		goto ao
	}
	bi = av
	bj = ac
ap:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(q == 7) != 0 {
		goto aq
	}
ar:
	t = bj
b:
	dN = m.G1
	if dN == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 52
	cc = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	ce = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(j)+32))
	cl = *(*int32)(unsafe.Add(a, uint32(j)+36))
	cm = *(*int32)(unsafe.Add(a, uint32(j)+40))
	cn = *(*int32)(unsafe.Add(a, uint32(j)+44))
	co = *(*int32)(unsafe.Add(a, uint32(j)+48))
	cp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b = cd
	e = cp
	J = ce
	d = cf
	K = cg
	h = ch
	bk = ci
	bl = cj
	aF = ck
	ad = cl
	L = cm
	G = cn
	aG = co
	goto k
a:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = F
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = E
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 52
	m.StepsLeft = c
	return 0
l:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	q = cw
	goto m
n:
	cy = m.G0
	bm = cy - 32
	m.G0 = bm
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	ae = cz
	f = bm
	goto o
p:
	if ae == 0 {
		goto at
	}
	bn = aG
au:
	if K == 0 {
		goto av
	}
	if d == 0 {
		Q = K
		goto h
	}
	base.MemoryCopy(m, K, J, d)
	Q = K
h:
	bo = 16711935
	*(*int32)(unsafe.Add(a, uint32(Q))) = base.I32_rotr(h, int32(24))&bo | base.I32_rotr(h&bo, int32(8))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	bp = 1
	cC = af + bp
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(cC)
	*(*int32)(unsafe.Add(a, uint32(af<<2+b)+36)) = Q
	bq = af<<(uint(bp)%32) + b
	*(*uint16)(unsafe.Add(a, uint32(bq)+28)) = uint16(e)
	a7 = bq
	a8 = e
	a9 = d
	ba = Q
	bb = af
	bc = ae
	bd = aF
	be = ad
	bf = L
	bg = G
	bh = bn
	goto g
aw:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cD = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+28)))
	ag = base.B2i32(cE&4 == 0)
	p = cD
	r = aI
	g = aH
	goto q
at:
	aH = d + 2
	cB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aH <= cB {
		goto aw
	}
	bn = aH
	goto au
av:
	Q = J
	goto h
r:
	if ag != 0 {
		aL = ag
		N = ad
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)+24))
	br = *(*int32)(unsafe.Add(a, uint32(p)+28))
	cG = base.B2i32(uint32(br) < uint32(R))
	if uint32(br) < uint32(R) {
		aL = cG
		N = R
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)+104))
	bt = base.B2i32(bs == 0)
	if bs == 0 {
		bB = bt
		bC = p
		bD = R
		goto F
	}
	aJ = bt
	ah = R
	goto s
t:
	m.StepsLeft = c - 1
	cI = Fn2342(m, r)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		u = b
		v = e
		w = d
		x = aJ
		y = h
		z = p
		A = r
		B = ah
		C = L
		D = G
		E = g
		F = 0
		goto a
	}
	aK = cI
	goto u
v:
	bv = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if bv != 0 {
		t = bv
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(p)+156))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+168))
	S = base.B2i32(uint32(cM) <= uint32(bw))
	T = bw
	goto w
x:
	bx = cN
	goto y
z:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(q == 1) != 0 {
		goto ax
	}
	aM = S
ay:
	cR = m.G1
	if cR == 0 {
		U = aM
		aO = T
		aP = N
		goto e
	}
	aN = aM
	goto A
ax:
	m.StepsLeft = c - 1
	cP = Fn2343(m, r)
	a = m.M
	c = m.StepsLeft
	by = 1
	cQ = m.G1
	if cQ == by {
		u = b
		v = e
		w = d
		x = S
		y = h
		z = T
		A = r
		B = N
		C = L
		D = G
		E = g
		F = by
		goto a
	}
	aM = cP
	goto ay
B:
	m.StepsLeft = c - 1
	cT = Fn2344(m, r)
	a = m.M
	c = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		u = b
		v = e
		w = d
		x = aN
		y = h
		z = T
		A = r
		B = N
		C = L
		D = G
		E = g
		F = 2
		goto a
	}
	bz = cT
	goto C
D:
	bA = cV
	goto E
G:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	H = cX + V
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(H)+5)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+6)))
	I = cY<<8 | cZ
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	W = c0 + c1<<1
	if uint32(I) < uint32(W) {
		goto az
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bH = *(*int32)(unsafe.Add(a, uint32(c3)+40))
	bI = base.B2i32(bH < I)
	if bH < I {
		av = b
		aw = e
		ax = d
		ac = 76009
		ay = h
		az = I
		aA = H
		aB = V
		aC = W
		aD = bI
		aE = g
		goto d
	}
	bJ = I
	bK = bI
aA:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	aQ = c4
	l = bJ
	n = H
	o = V
	i = W
	O = bK
	goto H
az:
	bE = 76006
	if I != 0 {
		av = b
		aw = e
		ax = d
		ac = bE
		ay = h
		az = I
		aA = H
		aB = V
		aC = W
		aD = G
		aE = g
		goto d
	}
	ai = 65536
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bF = *(*int32)(unsafe.Add(a, uint32(c2)+40))
	bG = base.B2i32(bF == ai)
	if bF == ai {
		bJ = ai
		bK = bG
		goto aA
	}
	av = b
	aw = e
	ax = d
	ac = bE
	ay = h
	az = ai
	aA = H
	aB = V
	aC = W
	aD = bG
	aE = g
	goto d
I:
	if aQ == 0 {
		goto aB
	}
	c8 = base.B2i32(uint32(l) < uint32(i+2))
	if uint32(l) < uint32(i+2) {
		al = c8
		P = l
		Z = O
		goto c
	}
aC:
	aj = f + 28
	goto J
aB:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	c6 = base.B2i32(bL == 0)
	if bL == 0 {
		al = c6
		P = l
		Z = O
		goto c
	}
	c7 = base.B2i32(uint32(i+2) <= uint32(l))
	if uint32(i+2) <= uint32(l) {
		goto aC
	}
	al = c7
	P = l
	Z = O
	goto c
K:
	m.StepsLeft = c - 1
	da = Fn2811(m, b, d, aj)
	a = m.M
	c = m.StepsLeft
	db = m.G1
	if db == 1 {
		u = b
		v = e
		w = d
		x = aj
		y = h
		z = l
		A = n
		B = o
		C = i
		D = O
		E = g
		F = 3
		goto a
	}
	X = da
	goto L
M:
	Y = O
	goto N
O:
	if Y != 0 {
		bN = X
		bO = l
		goto S
	}
	aR = X - o
	bM = base.B2i32(i < aR)
	if i < aR {
		aa = aR
		bY = bM
		ap = Y
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25337390
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 76026
	*(*int32)(unsafe.Add(a, uint32(f))) = 25227828
	ak = 11
	aS = bM
	goto P
Q:
	m.StepsLeft = c - 1
	Fn2236(m, 11, 25302969, f)
	a = m.M
	c = m.StepsLeft
	df = m.G1
	if df == 1 {
		u = b
		v = e
		w = d
		x = ak
		y = h
		z = aS
		A = n
		B = o
		C = i
		D = Y
		E = g
		F = 4
		goto a
	}
	goto R
T:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if aT != 0 {
		t = aT
		goto b
	}
	bP = aT
	goto U
V:
	am = al
	goto W
X:
	if am != 0 {
		bV = am
		aX = P
		goto ad
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aU = dk - g
	aV = 4
	dl = base.B2i32(aU < aV)
	if aU < aV {
		goto aD
	}
	bQ = aV
aE:
	an = bQ
	aW = dl
	goto Y
aD:
	bQ = aU
	goto aE
Z:
	m.StepsLeft = c - 1
	dn = Fn2812(m, b, an)
	a = m.M
	c = m.StepsLeft
	do = m.G1
	if do == 1 {
		u = b
		v = e
		w = d
		x = an
		y = h
		z = aW
		A = n
		B = o
		C = i
		D = Z
		E = g
		F = 5
		goto a
	}
	ao = dn
	goto aa
ab:
	if ao != 0 {
		t = ao
		goto b
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	bR = 1
	bS = (dq | dr<<8 - bR) & 65535
	bT = bS
	bU = bS + bR
	goto ac
ae:
	aY = aX - d
	bW = 8
	dt = aY<<(uint(bW)%32) | int32(uint32(aY&65280)>>(uint(bW)%32))
	*(*uint16)(unsafe.Add(a, uint32(n)+5)) = uint16(dt)
	bX = aY
	goto af
ah:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dv - g&65535
	aq = aa + o
	bZ = d - 4
	if bZ != 0 {
		goto aF
	}
aG:
	b1 = 16711935
	*(*int32)(unsafe.Add(a, uint32(aq))) = base.I32_rotr(h, int32(24))&b1 | base.I32_rotr(h&b1, int32(8))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ab = dw + e<<1
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if aZ <= e {
		as = aZ
		goto i
	}
	ar = (aZ - e) << 1
	if ar == 0 {
		as = ar
		goto i
	}
	base.MemoryCopy(m, ab+2, ab, ar)
	as = ar
i:
	b2 = 8
	dx = aa<<(uint(b2)%32) | int32(uint32(aa&65280)>>(uint(b2)%32))
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(dx)
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	b3 = 1
	dz = dy + b3
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(dz)
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	b4 = o + dA
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+4)))
	at = dB + b3
	*(*uint8)(unsafe.Add(a, uint32(b4)+4)) = uint8(at)
	if at&255 != at {
		goto aH
	}
	b6 = e
	a1 = at
aI:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+17)))
	if dF == 0 {
		a7 = b
		a8 = b6
		a9 = as
		ba = a1
		bb = ab
		bc = aq
		bd = n
		be = o
		bf = i
		bg = ap
		bh = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	au = f + 28
	a2 = as
	a3 = a1
	a4 = ab
	a5 = aq
	goto ai
aF:
	b0 = 4
	base.MemoryCopy(m, aq+b0, J+b0, bZ)
	goto aG
aH:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	a0 = o + dC
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+3)))
	b5 = dD + 1
	*(*uint8)(unsafe.Add(a, uint32(a0)+3)) = uint8(b5)
	b6 = b5
	a1 = a0
	goto aI
aj:
	m.StepsLeft = c - 1
	Fn2698(m, b, b, J, au)
	a = m.M
	c = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		u = b
		v = au
		w = a2
		x = a3
		y = a4
		z = a5
		A = n
		B = o
		C = i
		D = ap
		E = g
		F = 6
		goto a
	}
	goto ak
al:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if a6 != 0 {
		t = a6
		goto b
	}
	b7 = a6
	goto am
an:
	t = 0
	goto b
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 25337390
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 25227828
	bi = f + 16
	bj = 11
	goto ap
aq:
	m.StepsLeft = c - 1
	Fn2236(m, 11, 25302969, bi)
	a = m.M
	c = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		u = bi
		v = aw
		w = ax
		x = bj
		y = ay
		z = az
		A = aA
		B = aB
		C = aC
		D = aD
		E = aE
		F = 7
		goto a
	}
	goto ar
as:
	m.G0 = f + 32
	m.StepsLeft = c
	return t
}
func Fn2956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bc, bd, be, bf, bg, l, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, h, n, N, o, ax, ay, aj, az, ak, aA, al, bs, bt, bu int32
	var bv, bw, bx, by, i, bz, bA, aB, bB, aC, c, V, f, R, bC, bD int32
	var bE, aD, bF, aE, aF, bG, aG, aH, O, W, H, e, bH, X, bI, aI int32
	var bJ, bK, aJ, bL, am, aK, Y, Z, bM, aL, bN, bO, I, S, bP, bQ int32
	var T, bR, aM, bS, bT, bU, bV, bW, aN, aO, aP, an, ao, ap, bX, bY int32
	var aQ, aq, aR, ar, aS, bZ, aT, b0, aU, as, at, g, j, b1, b2, b3 int32
	var d, b4, b5, aa, b6, aV, b7, b8, J, b9, P, ca, cb, cc, cd, ce int32
	var cf, cg, U, ch, aW, ci, cj, ck, cl, cm, ab, cn, co, ac, cp, cq int32
	var cr, au, cs, ct, cu, cv, cw, aX, aY, aZ, av, cx, cy, ad, cz, cA int32
	var y, z, cB, cC, cD, a0, a1, cE, aw, cF, ae, cG, cH, cI, a2, K int32
	var B, L, C, D, E, cJ, a3, af, ag, cK, cL, ah, cM, ai, cN, cO int32
	var cP, a4, cQ, a5, cR, cS, a6, a7, cT, cU, cV, p, q, r, s, t int32
	var u, v, cW, cX, cY, cZ, c0, c1, w, c2, c3, c4 int32
	var c5, F, Q, a8, a9, k, ba, G, bb, x int64
	_, _, _ = ct, cv, cO
	A = 0
	bc = m.G1
	if bc == 2 {
		goto e
	}
	h = l0
	n = l1
	N = l2
	o = l3
	ax = A
	ay = A
	aj = A
	az = A
	ak = A
	aA = A
	F = 0
	al = A
f:
	bs = m.G1
	if bs == 2 {
		goto g
	}
	i = A
h:
	bz = m.G1
	if bz == 0 {
		goto i
	}
	c = ax
	V = ay
	f = az
	R = aA
j:
	bC = m.G1
	if bC == 0 {
		goto k
	}
	O = V
	W = aj
	H = ak
	e = al
l:
	bH = m.G1
	if bH == 0 {
		goto m
	}
	X = W
n:
	bI = m.G1
	aI = 0
	if base.B2i32(bI == aI)|base.B2i32(i == aI) != 0 {
		goto o
	}
	aJ = X
p:
	bL = m.G1
	if bL == 0 {
		goto q
	}
	Y = N
	Z = aJ
r:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
t:
	bO = m.G1
	if bO == 0 {
		K = Y
		B = o
		L = O
		C = Z
		D = H
		G = F
		E = e
		goto b
	}
	I = Y
	S = Z
d:
	bP = m.G1
	if bP == 0 {
		goto u
	}
	T = O
v:
	bR = m.G1
	if T != 0 {
		goto w
	}
	aM = 1
x:
	if aM != 0 {
		goto y
	}
z:
	bV = m.G1
	if bV == 0 {
		goto A
	}
	as = I
	at = T
	g = S
	j = H
	k = F
B:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
	d = at
D:
	b4 = m.G1
	if b4 == 0 {
		goto E
	}
	aa = as
F:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(i == 4) != 0 {
		goto G
	}
	J = aa
H:
	b9 = m.G1
	if b9 != 0 {
		goto I
	}
	P = base.B2i32(d == 0)
J:
	ca = m.G1
	if ca == 0 {
		goto K
	}
	U = P
L:
	ch = m.G1
	if U != 0 {
		goto M
	}
	aW = 1
N:
	if aW != 0 {
		goto O
	}
P:
	cl = m.G1
	if cl == 0 {
		goto Q
	}
	ab = U
R:
	cn = m.G1
	if cn == 0 {
		goto S
	}
	ac = ab
T:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(i == 6) != 0 {
		goto U
	}
	au = g
V:
	cs = m.G1
	if cs == 0 {
		goto W
	}
	aY = ac
X:
	aZ = aY
	av = au
Y:
	cx = m.G1
	if cx == 0 {
		goto Z
	}
	ad = aZ
aa:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(i == 7) != 0 {
		goto ab
	}
ac:
	y = ad
	z = av
c:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(i == 8) != 0 {
		goto ad
	}
ae:
	cD = m.G1
	if cD == 0 {
		goto af
	}
	ae = J
ag:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(i == 9) != 0 {
		goto ah
	}
	a2 = ae
ai:
	K = a2
	B = y
	L = d
	C = z
	D = j
	G = k
	E = e
b:
	cJ = m.G1
	if cJ == 0 {
		goto aj
	}
	af = K
	ag = L
ak:
	cK = m.G1
	if cK == 0 {
		goto al
	}
	ah = af
am:
	cM = m.G1
	if cM == 0 {
		goto an
	}
	ai = ah
ao:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(i == 10) != 0 {
		goto ap
	}
aq:
	a4 = ai
ar:
	cQ = m.G1
	if cQ == 0 {
		goto as
	}
at:
	a5 = a4
au:
	cR = m.G1
	cS = m.G1
	if cS != 0 {
		goto av
	}
	a6 = base.B2i32(n == 0)
aw:
	if a6 != 0 {
		goto ax
	}
	a7 = 1
ay:
	if a7 != 0 {
		goto az
	}
aA:
	cV = m.G1
	if cV == 0 {
		goto aB
	}
aC:
	m.StepsLeft = b
	return
e:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 52
	bg = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bn = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+32))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+36))
	c5 = *(*int64)(unsafe.Add(a, uint32(l)+40))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+48))
	br = *(*int32)(unsafe.Add(a, uint32(l)+4))
	h = bh
	n = br
	N = bi
	o = bj
	ax = bk
	ay = bl
	aj = bm
	az = bn
	ak = bo
	aA = bp
	F = c5
	al = bq
	goto f
a:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = v
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = R
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = u
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 52
	m.StepsLeft = b
	return
g:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	i = by
	goto h
i:
	bA = m.G0
	aB = bA - 96
	m.G0 = aB
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+268))
	c = aB
	V = base.B2i32(aC == 0)
	f = bB
	R = aC
	goto j
k:
	if V != 0 {
		K = N
		B = o
		L = V
		C = aj
		D = ak
		G = F
		E = al
		goto b
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+201)))
	if bD != 0 {
		goto aD
	}
	aD = 0
aE:
	bF = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aE = int32(*(*int16)(unsafe.Add(a, uint32(R)+34)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1432
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1433
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aF
	bG = aD | 4
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(bG)
	aG = 12
	aH = bF + aE*aG
	O = aH
	W = base.B2i32(n == aF)
	H = aE
	e = aH - aG
	goto l
aD:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+200)))
	aD = base.B2i32(bE != 1)
	goto aE
m:
	if W != 0 {
		I = N
		S = W
		goto d
	}
	X = c + 16
	goto n
o:
	m.StepsLeft = b - 1
	bJ = Fn2466(m, X, n)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		p = N
		q = o
		r = O
		s = X
		t = H
		x = F
		u = e
		v = 0
		goto a
	}
	aJ = bJ
	goto p
q:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c)+36)))
	if am != 0 {
		I = N
		S = am
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	Y = aK
	Z = am
	goto r
s:
	m.StepsLeft = b - 1
	Fn2311(m, h, 25182309, c)
	a = m.M
	b = m.StepsLeft
	aL = 1
	bN = m.G1
	if bN == aL {
		p = Y
		q = o
		r = O
		s = Z
		t = H
		x = F
		u = e
		v = aL
		goto a
	}
	goto t
u:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(O-2))))
	T = base.B2i32(bQ&96 == 0)
	goto v
w:
	aM = bR
	goto x
y:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(i == 2) != 0 {
		goto aF
	}
aG:
	bU = m.G1
	if bU == 0 {
		K = I
		B = o
		L = T
		C = S
		D = H
		G = F
		E = e
		goto b
	}
	goto z
aF:
	m.StepsLeft = b - 1
	Fn2311(m, h, 25233985, 0)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		p = I
		q = o
		r = T
		s = S
		t = H
		x = F
		u = e
		v = 2
		goto a
	}
	goto aG
A:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Q
	bW = 181
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(bW)
	aN = 1
	aO = o - I + aN
	aP = I - aN
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 1
	ao = aO - an
	ap = aP + an
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[22]))))
	if bY&an != 0 {
		aO = ao
		aP = ap
		goto aH
	}
	aQ = 1
	aq = o - aQ
	aR = ao + aQ
	a8 = base.I64_extend_i32_s(ao) + 2
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = a8 - 1
	ar = 1
	aS = aR - ar
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	aT = aq - ar
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+uint32(_consts[22]))))
	aU = b0 & ar
	if aU != 0 {
		aq = aT
		aR = aS
		a8 = a9
		goto aI
	}
	as = aU
	at = aT
	g = aS
	j = ap
	k = a9
	goto B
C:
	m.StepsLeft = b - 1
	b2 = Fn2267(m, f, k)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		p = as
		q = o
		r = at
		s = g
		t = j
		x = k
		u = e
		v = 3
		goto a
	}
	d = b2
	goto D
E:
	if d != 0 {
		goto aJ
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8192
	aa = c + 16
	goto F
aJ:
	if g != 0 {
		goto aL
	}
aM:
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(d+g))) = uint8(b5)
	goto aK
aL:
	base.MemoryCopy(m, d, j, g)
	goto aM
G:
	aV = 1
	m.StepsLeft = b - 1
	b7 = Fn3070(m, f, aa, aV, 0)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == aV {
		p = aa
		q = o
		r = d
		s = g
		t = j
		x = k
		u = e
		v = 4
		goto a
	}
	J = b7
	goto H
I:
	P = o
	goto J
K:
	if P != 0 {
		y = P
		z = g
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f)+380))
	if uint32(cb) <= uint32(d) {
		goto aN
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)+372))
	if uint32(cc) <= uint32(d) {
		goto aO
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)+376))
	if !(uint32(d) < uint32(ce)) {
		cf = *(*int32)(unsafe.Add(a, uint32(f)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = cf
		*(*int32)(unsafe.Add(a, uint32(f)+360)) = d
		y = P
		z = g
		goto c
	}
aN:
	cg = *(*int32)(unsafe.Add(a, uint32(f)+552))
	U = base.B2i32(cg == 0)
	goto L
aO:
	cd = *(*int32)(unsafe.Add(a, uint32(f)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	*(*int32)(unsafe.Add(a, uint32(f)+368)) = d
	y = P
	z = g
	goto c
M:
	aW = ch
	goto N
O:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(i == 5) != 0 {
		goto aP
	}
aQ:
	ck = m.G1
	if ck == 0 {
		y = U
		z = g
		goto c
	}
	goto P
aP:
	m.StepsLeft = b - 1
	Fn2242(m, f, d)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		p = J
		q = U
		r = d
		s = g
		t = j
		x = k
		u = e
		v = 5
		goto a
	}
	goto aQ
Q:
	cm = *(*int32)(unsafe.Add(a, _consts[16]))
	ab = base.B2i32(cm == 0)
	goto R
S:
	if ab != 0 {
		aZ = ab
		av = g
		goto Y
	}
	co = *(*int32)(unsafe.Add(a, _consts[17]))
	ac = co
	goto T
U:
	m.StepsLeft = b - 1
	cq = m.T0[ac].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		p = J
		q = ac
		r = d
		s = g
		t = j
		x = k
		u = e
		v = 6
		goto a
	}
	au = cq
	goto V
W:
	ct = 28480488
	cu = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = cu - au
	cv = 28480524
	cw = *(*int32)(unsafe.Add(a, _consts[19]))
	aX = cw - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = aX
	aY = aX
	goto X
Z:
	cy = *(*int32)(unsafe.Add(a, _consts[20]))
	ad = cy
	goto aa
ab:
	m.StepsLeft = b - 1
	m.T0[ad].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		p = J
		q = ad
		r = d
		s = av
		t = j
		x = k
		u = e
		v = 7
		goto a
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn3061(m, h, R, e, J)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		p = J
		q = y
		r = d
		s = z
		t = j
		x = k
		u = e
		v = 8
		goto a
	}
	goto ae
af:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+201)))
	if a0 != 0 {
		K = a0
		B = y
		L = d
		C = z
		D = j
		G = k
		E = e
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+388))
	cE = base.B2i32(a1 == 0)
	if a1 == 0 {
		K = cE
		B = y
		L = d
		C = z
		D = j
		G = k
		E = e
		goto b
	}
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aw
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = ba
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 1458
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = h
	cF = base.B2i32(n == aw)
	if n == aw {
		K = cF
		B = y
		L = d
		C = z
		D = j
		G = k
		E = e
		goto b
	}
	ae = c + 68
	goto ag
ah:
	m.StepsLeft = b - 1
	cH = Fn2466(m, ae, n)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		p = ae
		q = y
		r = d
		s = z
		t = j
		x = k
		u = e
		v = 9
		goto a
	}
	a2 = cH
	goto ai
aj:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+242)))
	af = base.B2i32(uint32(a3) < 2)
	ag = a3
	goto ak
al:
	if af != 0 {
		a5 = af
		goto au
	}
	cL = 3
	*(*uint8)(unsafe.Add(a, uint32(h)+242)) = uint8(cL)
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = bb
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1459
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1460
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	ah = base.B2i32(n == 0)
	goto am
an:
	if ah != 0 {
		a4 = ah
		goto ar
	}
	ai = c + 16
	goto ao
ap:
	m.StepsLeft = b - 1
	cO = Fn2466(m, ai, n)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		p = ai
		q = B
		r = ag
		s = C
		t = D
		x = G
		u = E
		v = 10
		goto a
	}
	goto aq
as:
	*(*uint8)(unsafe.Add(a, uint32(h)+242)) = uint8(ag)
	goto at
av:
	a6 = h
	goto aw
ax:
	a7 = cR
	goto ay
az:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(i == 11) != 0 {
		goto aR
	}
aS:
	goto aA
aR:
	m.StepsLeft = b - 1
	Fn2243(m, f, n)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		p = a5
		q = B
		r = ag
		s = C
		t = D
		x = G
		u = E
		v = 11
		goto a
	}
	goto aS
aB:
	m.G0 = c + 96
	goto aC
}
func Fn2997(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, dr, ds, dt, du, dv, g, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, dG, dH, c, B, d, aE, bb, an, b5, C, v, b6, b7, b8, dI int32
	var dJ, dK, dL, dM, dN, dO, ao, dP, dQ, b9, bc, D, dR, dS, ca, aF int32
	var p, E, dT, dU, cb, dV, aG, dW, cc, aH, aI, aJ, cd, F, G, aa int32
	var ce, dX, bd, be, ab, H, aK, dY, bf, t, aL, dZ, bg, bh, bi, cf int32
	var cg, ch, ci, ap, bj, cj, d0, d1, ck, ac, cl, aM, bk, bl, bm, d2 int32
	var d3, bn, cm, cn, bo, bp, co, cp, cq, d4, I, aq, bq, br, d5, d6 int32
	var cr, bs, bt, d7, cs, d8, d9, ea, aN, bu, ct, cu, cv, eb, e, ec int32
	var cw, ed, w, ee, cx, ar, J, ef, eg, bv, cy, bw, cz, cA, cB, eh int32
	var as, ei, at, bx, K, au, cC, by, ad, bz, av, cD, bA, cE, cF, aO int32
	var aP, cG, cH, ej, cI, cJ, cK, ek, bB, el, cL, bC, bD, bE, bF, em int32
	var bG, bH, aw, cM, bI, en, bJ, cN, ae, l, af, j, ag, ah, eo, cO int32
	var cP, f, bK, ax, q, ep, x, cQ, cR, cS, eq, er, cT, cU, es, cV int32
	var cW, ay, et, eu, cX, ev, ai, ew, cY, y, aj, L, ex, ey, ez, ak int32
	var eA, eB, cZ, c0, az, aQ, aA, eC, c1, aR, bL, bM, eD, aS, bN, eE int32
	var c2, c3, aT, bO, bP, bQ, eF, bR, c4, N, O, u, P, Q, R, S int32
	var eG, eH, eI, eJ, eK, eL, aU, bS, c5, c6, eM, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, eN, eO, eP, eQ, eR, eS, h, eT, eU, eV int32
	var bT, eW, eX, eY, c7, al, n, c8, aB, c9, bU, da, bV, db, bW, dc int64
	var dd, de, df, eZ, dg, i, a3, bX, bY, z, a4, a5, bZ, dh, b0, b1 int64
	var di, dj, T, k, r, U, s, dk, dl, aC, am, V, W, A, aD, a6 int64
	var a7, dm, dn, do, b2, b3, b4, e0, dp, dq, X, Y, Z, a8, a9, ba int64
	o = 0
	bT = 0
	dr = m.G1
	if dr == 2 {
		goto q
	}
	c = l0
	B = l1
	d = l2
	aE = o
	bb = o
	an = o
	b5 = o
	C = o
	v = o
	b6 = o
	c7 = bT
	al = bT
	b7 = o
	b8 = o
	n = bT
r:
	dI = m.G1
	if dI == 2 {
		goto s
	}
	ao = o
t:
	dP = m.G1
	if dP == 0 {
		goto u
	}
	bc = b5
	D = b7
v:
	dR = m.G1
	if dR == 0 {
		goto w
	}
	aF = bc
	p = b6
	aB = c7
	E = b8
x:
	dT = m.G1
	if dT == 0 {
		goto y
	}
	aG = aF
z:
	dW = m.G1
	if dW == 0 {
		goto A
	}
	I = aE
	aq = bb
	bq = an
	br = aG
	i = aB
B:
	d5 = m.G1
	if d5 == 0 {
		goto C
	}
	bt = br
	bY = al
D:
	d7 = m.G1
	cs = 0
	if base.B2i32(d7 == cs)|base.B2i32(ao == cs) != 0 {
		goto E
	}
F:
	d9 = m.G1
	if d9 == 0 {
		goto G
	}
	cv = bt
	z = bY
H:
	eb = m.G1
	if eb == 0 {
		goto I
	}
	bw = I
	cz = aq
	cA = bq
	cB = cv
	a4 = i
	a5 = z
J:
	eh = m.G1
	if eh == 0 {
		goto K
	}
	bH = bw
	aw = cz
	cM = cA
	bI = cB
	bZ = a4
	dh = a5
L:
	en = m.G1
	if en == 0 {
		goto M
	}
	cN = cM
	di = dh
	dj = n
N:
	ae = bH
	l = aw
	af = cN
	j = bI
	ag = C
	ah = v
	T = bZ
	k = di
	r = dj
c:
	eo = m.G1
	if eo == 0 {
		goto O
	}
	f = ae
	bK = af
	ax = ag
	q = ah
P:
	ep = m.G1
	if ep == 0 {
		goto Q
	}
	ay = bK
	aC = T
	am = k
R:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(ao == 1) != 0 {
		goto S
	}
	ai = f
T:
	ew = m.G1
	if ew == 0 {
		goto U
	}
	y = ai
	aj = ay
	L = ax
	V = aC
	W = am
	A = r
d:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(ao == 2) != 0 {
		goto V
	}
	ak = aj
W:
	eA = m.G1
	if eA == 0 {
		goto X
	}
	cZ = y
	c0 = L
Y:
	az = cZ
	aQ = ak
	aA = c0
	aD = V
	a6 = W
	a7 = A
f:
	eC = m.G1
	if eC == 0 {
		goto Z
	}
	c1 = aQ
aa:
	aR = az
	bL = c1
	bM = aA
	dm = aD
	dn = a6
	do = a7
ab:
	eD = m.G1
	if eD == 0 {
		goto ac
	}
	c2 = bM
	c3 = q
ad:
	aT = aR
	bO = bL
	bP = c2
	bQ = c3
	b2 = dm
	b3 = dn
	b4 = do
ae:
	eF = m.G1
	if eF == 0 {
		goto af
	}
	c4 = d
	dq = b3
ag:
	N = c4
	O = aT
	u = l
	P = bO
	Q = j
	R = bP
	S = bQ
	X = b2
	Y = dq
	Z = b4
b:
	eG = m.G1
	if eG == 0 {
		goto ah
	}
ai:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(ao == 3) != 0 {
		goto aj
	}
ak:
	eK = m.G1
	if eK == 0 {
		goto al
	}
a:
	eM = m.G1
	if eM == 0 {
		goto am
	}
an:
	m.StepsLeft = b
	return
q:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 72
	dv = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(g)))
	dx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(g)+24))
	dC = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dD = *(*int32)(unsafe.Add(a, uint32(g)+32))
	dE = *(*int32)(unsafe.Add(a, uint32(g)+36))
	eW = *(*int64)(unsafe.Add(a, uint32(g)+40))
	eX = *(*int64)(unsafe.Add(a, uint32(g)+48))
	dF = *(*int32)(unsafe.Add(a, uint32(g)+56))
	dG = *(*int32)(unsafe.Add(a, uint32(g)+60))
	eY = *(*int64)(unsafe.Add(a, uint32(g)+64))
	dH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = dw
	B = dH
	d = dx
	aE = dy
	bb = dz
	an = dA
	b5 = dB
	C = dC
	v = dD
	b6 = dE
	c7 = eW
	al = eX
	b7 = dF
	b8 = dG
	n = eY
	goto r
e:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = a2
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aY
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aZ
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = a0
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = a1
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = p
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = a8
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = a9
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = E
	*(*int64)(unsafe.Add(a, uint32(h)+64)) = ba
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 72
	m.StepsLeft = b
	return
s:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	ao = dO
	goto t
u:
	dQ = m.G0
	b9 = dQ - 16
	m.G0 = b9
	bc = base.B2i32(B == 0)
	D = b9
	goto v
w:
	if bc != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	ca = *(*int32)(unsafe.Add(a, uint32(B)+8))
	c8 = int64(*(*int8)(unsafe.Add(a, uint32(ca)+1)))
	aF = base.B2i32(c8 != 0)
	p = dS
	aB = c8
	E = ca
	goto x
y:
	if aF != 0 {
		dV = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
		aG = base.B2i32(dV != 63)
		goto z
	}
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+220)))
	cb = dU + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+220)) = uint16(cb)
	N = d
	O = aE
	u = cb
	P = an
	Q = aF
	R = C
	S = v
	X = aB
	Y = al
	Z = n
	goto b
A:
	if aG != 0 {
		bw = aE
		cz = bb
		cA = an
		cB = aG
		a4 = aB
		a5 = al
		goto J
	}
	cc = base.B2i32(d != 2)
	if cc == 0 {
		goto ao
	}
	aH = 1
	aI = E + aH
	aJ = D + 8
	cd = 0
	c9 = 0
	F = 1
	G = aI + (d - aH)
	if uint32(G) <= uint32(aI) {
		ab = aI
		H = aH
		goto i
	}
	aa = aI
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+uint32(_consts[22]))))
	if dX&1 != 0 {
		goto aq
	}
	switch ce - 43 {
	case 0:
		goto ar
	default:
		be = aa
	case 2:
		goto as
	}
j:
	ab = be
	H = aH
i:
	if uint32(G) <= uint32(ab) {
		t = ab
		goto k
	}
	aK = ab
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if dY != 48 {
		t = aK
		goto k
	}
	bf = aK + F
	if uint32(bf) < uint32(G) {
		aK = bf
		goto at
	}
	t = bf
k:
	if uint32(G) <= uint32(t) {
		goto au
	}
	aL = 0
	bU = c9
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = int32(*(*int8)(unsafe.Add(a, uint32(aL+t))))
	bg = dZ - 48
	if uint32(bg) <= 9 {
		goto aw
	}
	bi = aL
	bV = bU
ax:
	cf = base.B2i32(uint32(bg) < 10)
	if 0 <= bV {
		cg = cf
		ch = bi
		bW = bV
		goto l
	}
	if H != 0 {
		goto ay
	}
	db = int64(-9223372036854775807 - 1)
az:
	ci = cf
	ap = bi
	dd = db
aA:
	*(*int64)(unsafe.Add(a, uint32(aJ))) = dd
	if ap != 0 {
		goto m
	}
	if ab != t {
		goto m
	}
	ac = -1
g:
	cl = 19
	if uint32(ap) < uint32(cl) {
		bo = ac
		goto n
	}
	if uint32(cl) < uint32(ap) {
		goto aB
	}
	aM = 0
	bk = t
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[23]))))
	d2 = base.B2i32(bl != bm)
	if d2 == 0 {
		goto aD
	}
aE:
	if bl != bm {
		goto aF
	}
	d3 = int32(*(*int8)(unsafe.Add(a, uint32(t+18))))
	bn = d3 - 56
aG:
	if bn < 0 {
		bo = ac
		goto n
	}
	if H != 0 {
		goto aH
	}
	de = int64(-9223372036854775807 - 1)
aI:
	*(*int64)(unsafe.Add(a, uint32(aJ))) = de
	if H != 0 {
		goto aJ
	}
	cm = ac
aK:
	if bn != 0 {
		goto aL
	}
	cn = cm
aM:
	bo = cn
n:
	bp = bo
aN:
	eZ = *(*int64)(unsafe.Add(a, uint32(D)+8))
	co = base.B2i32(bp != 0)
	cp = aJ
	cq = bp
	dg = eZ
aO:
	d4 = *(*int32)(unsafe.Add(a, uint32(p)+164))
	I = co
	aq = d4
	bq = cp
	br = cq
	i = dg
	goto B
ao:
	co = 0
	cp = an
	cq = cc
	dg = aB - 48
	goto aO
aq:
	bd = aa + F
	if uint32(bd) < uint32(G) {
		aa = bd
		goto ap
	}
	be = bd
	goto j
ar:
	be = aa + F
	goto j
as:
	ab = aa + F
	H = 0
	goto i
l:
	if H != 0 {
		goto aP
	}
	dc = 0 - bW
aQ:
	ci = cg
	ap = ch
	dd = dc
	goto aA
au:
	cg = 1
	ch = 0
	bW = c9
	goto l
aw:
	da = base.I64_extend_i32_u(bg) + bU*10
	bh = aL + F
	if uint32(t+bh) < uint32(G) {
		aL = bh
		bU = da
		goto av
	}
	bi = bh
	bV = da
	goto ax
ay:
	db = 9223372036854775807
	goto az
aP:
	dc = bW
	goto aQ
m:
	if ci|cd != 0 {
		ac = cd
		goto g
	}
	bj = ap + t
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = 1
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d0)+uint32(_consts[22]))))
	if d1&cj == 0 {
		ac = cj
		goto g
	}
	ck = bj + F
	if uint32(ck) < uint32(G) {
		bj = ck
		goto aR
	}
	ac = 0
	goto g
aB:
	if H != 0 {
		goto aS
	}
	df = int64(-9223372036854775807 - 1)
aT:
	*(*int64)(unsafe.Add(a, uint32(aJ))) = df
	bp = 2
	goto aN
aD:
	if uint32(aM) < 17 {
		aM = aM + 1
		bk = bk + F
		goto aC
	}
	goto aE
aF:
	bn = (base.I32_extend8_s(bl) - base.I32_extend8_s(bm)) * 10
	goto aG
aH:
	de = 9223372036854775807
	goto aI
aJ:
	cm = 3
	goto aK
aL:
	cn = 2
	goto aM
aS:
	df = 9223372036854775807
	goto aT
C:
	if I != 0 {
		bs = br
		bX = al
		goto o
	}
	d6 = base.B2i32(i <= 0)
	if i <= 0 {
		bs = d6
		bX = al
		goto o
	}
	a3 = base.I64_extend_i32_s(aq)
	cr = base.B2i32(i <= a3)
	if i <= a3 {
		cv = cr
		z = a3
		goto H
	}
	bs = cr
	bX = a3
o:
	*(*int32)(unsafe.Add(a, uint32(D))) = aq
	bt = bs
	bY = bX
	goto D
E:
	m.StepsLeft = b - 1
	Fn2311(m, c, 25294294, D)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		aV = d
		aW = I
		aX = aq
		aY = bq
		aZ = bt
		a0 = C
		a1 = v
		a8 = i
		a9 = bY
		ba = n
		a2 = 0
		goto e
	}
	goto F
G:
	ea = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = B
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if bu&81920 != 0 {
		goto a
	}
	if bu&3 == 0 {
		goto aV
	}
aW:
	cu = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if cu != 0 {
		aN = cu
		goto aU
	}
	goto a
aX:
	if bu&1073741824 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ea)+68)) = ct
	goto a
aV:
	ct = *(*int32)(unsafe.Add(a, uint32(aN)+36))
	if 0 < ct {
		goto aX
	}
	goto aW
I:
	e = base.I32_extend16_s(base.I32_wrap_i64(i))
	ec = int32(*(*int16)(unsafe.Add(a, uint32(c)+220)))
	cw = base.B2i32(e <= ec)
	if cw == 0 {
		goto aY
	}
	ed = base.B2i32(e < 128)
	if e < 128 {
		bH = I
		aw = e
		cM = ed
		bI = e
		bZ = i
		dh = z
		goto L
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+256))
	ee = base.B2i32(w == 0)
	if w == 0 {
		ae = I
		l = e
		af = ee
		j = e
		ag = w
		ah = v
		T = i
		k = z
		r = n
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ar = 2
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = w + ar<<2
	ef = *(*int32)(unsafe.Add(a, uint32(J)))
	if ef == e {
		goto a0
	}
	eg = *(*int32)(unsafe.Add(a, uint32(J+4)))
	bv = eg + ar
	if bv < cx {
		ar = bv
		goto aZ
	}
	ae = bv
	l = e
	af = cx
	j = e
	ag = w
	ah = J
	T = i
	k = z
	r = n
	goto c
aY:
	*(*uint16)(unsafe.Add(a, uint32(c)+220)) = uint16(e)
	ae = I
	l = e
	af = cw
	j = e
	ag = C
	ah = v
	T = i
	k = z
	r = n
	goto c
a0:
	cy = base.B2i32(J == -8)
	if J == -8 {
		ae = ar
		l = e
		af = cy
		j = e
		ag = w
		ah = J
		T = i
		k = z
		r = n
		goto c
	}
	N = d
	O = ar
	u = e
	P = cy
	Q = e
	R = w
	S = J
	X = i
	Y = z
	Z = n
	goto b
K:
	as = *(*int32)(unsafe.Add(a, uint32(c)+256))
	ei = base.B2i32(as == 0)
	if as == 0 {
		bC = bw
		bD = ei
		bE = C
		bF = v
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bx = 2
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = as + bx<<2
	au = K + 8
	if d == 0 {
		goto a2
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if cC == 0 {
		goto a3
	}
	by = K + 9
	ad = E
	bz = d - 1
	av = cC
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if av != cD {
		aO = ad
		aP = av
		goto h
	}
	if cD == 0 {
		aO = ad
		aP = av
		goto h
	}
	if bz == 0 {
		aO = ad
		aP = av
		goto h
	}
	bA = 1
	cE = ad + bA
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if cF != 0 {
		by = by + bA
		ad = cE
		bz = bz - bA
		av = cF
		goto a4
	}
	aO = cE
	aP = 0
h:
	cG = aO
	cH = aP
a5:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	cI = cH - ej
a6:
	if cI == 0 {
		goto a7
	}
a8:
	ek = *(*int32)(unsafe.Add(a, uint32(K+4)))
	bB = bx + ek
	el = base.B2i32(bB < at)
	if bB < at {
		bx = bB
		goto a1
	}
	bC = K
	bD = el
	bE = at
	bF = au
p:
	em = int32(*(*uint16)(unsafe.Add(a, uint32(c)+220)))
	bG = em + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+220)) = uint16(bG)
	ae = bC
	l = bG
	af = bD
	j = base.I32_extend16_s(bG)
	ag = bE
	ah = bF
	T = a4
	k = a5
	r = n
	goto c
a9:
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if cL != 0 {
		N = d
		O = K
		u = cL
		P = cK
		Q = as
		R = at
		S = au
		X = a4
		Y = a5
		Z = n
		goto b
	}
	bC = K
	bD = cK
	bE = at
	bF = au
	goto p
a2:
	cI = 0
	goto a6
a3:
	cG = E
	cH = 0
	goto a5
a7:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+au))))
	cK = base.B2i32(cJ == 0)
	if cJ == 0 {
		goto a9
	}
	goto a8
M:
	b0 = *(*int64)(unsafe.Add(a, uint32(aw>>6<<3+c+224)))
	b1 = int64(uint64(b0) >> (uint(base.I64_extend_i32_u(aw)) % 64))
	bJ = base.I32_wrap_i64(b1) & 1
	if bJ != 0 {
		N = d
		O = bH
		u = aw
		P = bJ
		Q = bI
		R = C
		S = v
		X = bZ
		Y = b1
		Z = b0
		goto b
	}
	cN = bJ
	di = b1
	dj = b0
	goto N
O:
	cO = base.I32_div_s(d, int32(4))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+256))
	f = cP
	bK = base.B2i32(cP == 0)
	ax = cO
	q = cO + 3
	goto P
Q:
	if bK != 0 {
		cW = ax + 13
		dl = base.I64_extend_i32_s(cW)
		ay = cW
		aC = dl
		am = dl << 2
		goto R
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cQ = q + x
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if cQ <= cR {
		aR = f
		bL = cQ
		bM = x
		dm = T
		dn = k
		do = r
		goto ab
	}
	U = base.I64_extend_i32_s(q) + base.I64_extend_i32_s(cR)<<1
	s = U << 2
	cS = *(*int32)(unsafe.Add(a, uint32(p)+380))
	eq = base.B2i32(uint32(cS) <= uint32(f))
	if uint32(cS) <= uint32(f) {
		y = f
		aj = eq
		L = x
		V = U
		W = k
		A = s
		goto d
	}
	er = *(*int32)(unsafe.Add(a, uint32(p)+372))
	if uint32(er) <= uint32(f) {
		goto ba
	}
	cU = *(*int32)(unsafe.Add(a, uint32(p)+376))
	es = base.B2i32(uint32(f) < uint32(cU))
	if uint32(f) < uint32(cU) {
		y = f
		aj = es
		L = x
		V = U
		W = k
		A = s
		goto d
	}
	dk = int64(*(*uint16)(unsafe.Add(a, uint32(p)+334)))
	cV = base.B2i32(uint64(dk) < uint64(s))
	if uint64(dk) < uint64(s) {
		y = f
		aj = cV
		L = x
		V = U
		W = k
		A = s
		goto d
	}
	az = f
	aQ = cV
	aA = x
	aD = U
	a6 = k
	a7 = s
	goto f
ba:
	cT = base.B2i32(uint64(s) < 129)
	if uint64(s) < 129 {
		az = f
		aQ = cT
		aA = x
		aD = U
		a6 = k
		a7 = s
		goto f
	}
	y = f
	aj = cT
	L = x
	V = U
	W = k
	A = s
	goto d
S:
	m.StepsLeft = b - 1
	eu = Fn2267(m, p, am)
	a = m.M
	b = m.StepsLeft
	cX = 1
	ev = m.G1
	if ev == cX {
		aV = d
		aW = f
		aX = l
		aY = ay
		aZ = j
		a0 = ax
		a1 = q
		a8 = aC
		a9 = am
		ba = r
		a2 = cX
		goto e
	}
	ai = eu
	goto T
U:
	if ai != 0 {
		cY = 2
		*(*int32)(unsafe.Add(a, uint32(ai)+4)) = cY
		az = ai
		aQ = ay
		aA = cY
		aD = aC
		a6 = am
		a7 = r
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 0
	N = d
	O = ai
	u = l
	P = ay
	Q = j
	R = ax
	S = q
	X = aC
	Y = am
	Z = r
	goto b
V:
	m.StepsLeft = b - 1
	ey = Fn2268(m, p, y, A)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		aV = d
		aW = y
		aX = l
		aY = aj
		aZ = j
		a0 = L
		a1 = q
		a8 = V
		a9 = W
		ba = A
		a2 = 2
		goto e
	}
	ak = ey
	goto W
X:
	if ak == 0 {
		aT = y
		bO = ak
		bP = L
		bQ = q
		b2 = V
		b3 = W
		b4 = A
		goto ae
	}
	eB = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cZ = ak
	c0 = eB
	goto Y
Z:
	*(*uint32)(unsafe.Add(a, uint32(az))) = uint32(aD)
	c1 = aA + q
	goto aa
ac:
	aS = bM<<2 + aR
	*(*int32)(unsafe.Add(a, uint32(aS))) = j
	*(*int32)(unsafe.Add(a, uint32(aS+4))) = q
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = bL
	bN = aS + 8
	if d != 0 {
		goto bb
	}
bc:
	eE = 0
	*(*uint8)(unsafe.Add(a, uint32(d+bN))) = uint8(eE)
	c2 = aS
	c3 = bN
	goto ad
bb:
	base.MemoryCopy(m, bN, E, d)
	goto bc
af:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = aT
	if 127 < base.I32_extend16_s(l) {
		N = d
		O = aT
		u = l
		P = bO
		Q = j
		R = bP
		S = bQ
		X = b2
		Y = b3
		Z = b4
		goto b
	}
	bR = j>>6<<3 + c + 224
	e0 = *(*int64)(unsafe.Add(a, uint32(bR)))
	dp = e0 | int64(1)<<(uint(base.I64_extend_i32_u(j))%64)
	*(*int64)(unsafe.Add(a, uint32(bR))) = dp
	c4 = bR
	dq = dp
	goto ag
ah:
	*(*uint16)(unsafe.Add(a, uint32(B)+32)) = uint16(u)
	eH = *(*int32)(unsafe.Add(a, uint32(p)+164))
	if base.I32_extend16_s(u) <= eH {
		goto a
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn2311(m, c, 25198747, 0)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		aV = N
		aW = O
		aX = u
		aY = P
		aZ = Q
		a0 = R
		a1 = S
		a8 = X
		a9 = Y
		ba = Z
		a2 = 3
		goto e
	}
	goto ak
al:
	eL = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = B
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if bS&81920 != 0 {
		goto a
	}
	if bS&3 == 0 {
		goto be
	}
bf:
	c6 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	if c6 != 0 {
		aU = c6
		goto bd
	}
	goto a
bg:
	if bS&1073741824 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(eL)+68)) = c5
	goto a
be:
	c5 = *(*int32)(unsafe.Add(a, uint32(aU)+36))
	if 0 < c5 {
		goto bg
	}
	goto bf
am:
	m.G0 = D + 16
	goto an
}
func Fn3187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bD, bE, bF, bG, bH, d, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, p, X, e, E, f, Y, aO, Z, F, aP, aa, bT, bU, bV int32
	var bW, bX, bY, bZ, q, b0, b1, aQ, ab, N, b2, aR, aS, aT, aU, b3 int32
	var ac, O, aA, b4, aV, b5, aW, aX, b6, b7, aY, b8, ad, b9, ca, P int32
	var aZ, r, ae, t, a0, cb, cc, af, cd, a1, ce, Q, ag, cf, a2, cg int32
	var ch, a3, ci, a4, cj, ah, ck, cl, R, ai, S, a5, cm, a6, a7, a8 int32
	var j, k, s, l, cn, co, n, aj, cp, a9, aB, cq, cr, cs, ak, ct int32
	var cu, cv, ba, aC, al, cw, cx, cy, cz, cA, c, h, T, o, cB, cC int32
	var bb, aD, bc, am, cD, bd, U, be, bf, cE, aE, an, cF, aF, G, bg int32
	var aG, bh, H, bi, bj, cG, ao, ap, aq, cH, cI, cJ, aH, aI, bk, bl int32
	var bm, aJ, bn, cK, bo, bp, bq, I, cL, cM, ar, V, as, at, au, br int32
	var cN, J, av, aw, K, bs, bt, cO, cP, cQ, aK, cR, aL, cS, cT, L int32
	var bu, ax, aM, cU, cV, cW, bv, cX, W, bw, bx, cY, cZ, c0, c1, c2 int32
	var by, c3, ay, bz, bA, c4, bB, c5, c6, bC, c7, aN, c8, c9, az, da int32
	var u, v, w, x, y, z, A, B, C, D, db, dc, dd, de, df, dg int32
	var g, dh, di, dj int32
	i = 0
	bD = m.G1
	if bD == 2 {
		goto g
	}
	p = l0
	X = l1
	e = l2
	E = l3
	f = l4
	Y = i
	aO = i
	Z = i
	F = i
	aP = i
	aa = i
h:
	bT = m.G1
	if bT == 2 {
		goto i
	}
	q = i
j:
	b0 = m.G1
	if b0 == 0 {
		goto k
	}
	ab = aO
	N = aP
l:
	b2 = m.G1
	if b2 == 0 {
		goto m
	}
	ac = X
	O = E
	aA = ab
n:
	b4 = m.G1
	if ac != 0 {
		goto o
	}
	aV = 1
p:
	if aV != 0 {
		goto q
	}
	ad = p
r:
	b9 = m.G1
	if b9 == 0 {
		goto s
	}
	r = ad
	ae = ac
	t = O
	a0 = aA
t:
	cb = m.G1
	if cb == 0 {
		goto u
	}
	af = a0
v:
	cd = m.G1
	if cd == 0 {
		goto w
	}
	Q = ae
	ag = af
x:
	cf = m.G1
	if ag != 0 {
		goto y
	}
	a2 = 1
z:
	if a2 != 0 {
		goto A
	}
	ah = r
B:
	ck = m.G1
	if ck == 0 {
		goto C
	}
	ai = ah
	S = Q
	a5 = ag
D:
	cm = m.G1
	if cm == 0 {
		goto E
	}
	j = Y
	k = a5
	s = Z
	l = aa
F:
	cn = m.G1
	if cn == 0 {
		goto G
	}
	n = ai
	aj = t
H:
	cp = m.G1
	if cp == 0 {
		goto I
	}
	aB = S
J:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(q == 2) != 0 {
		goto K
	}
L:
	cs = m.G1
	if cs == 0 {
		goto a
	}
	ak = aB
M:
	ct = m.G1
	if ct == 0 {
		goto N
	}
	aC = e
	al = aj
O:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(q == 3) != 0 {
		goto P
	}
Q:
	cy = m.G1
	if cy == 0 {
		goto R
	}
	c = n
	h = ak
	T = aC
	o = al
S:
	cB = m.G1
	cC = m.G1
	if cC != 0 {
		goto T
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if bb&128 != 0 {
		goto U
	}
	G = base.I32_extend16_s(o)
	if G < 0 {
		ar = k
		V = G
		goto c
	}
	if bb&32 == 0 {
		ar = k
		V = G
		goto c
	}
	if o&65535 == 0 {
		goto V
	}
	bg = 3
	aG = o & bg
	bh = 0
	if uint32(bg) <= uint32(G-1) {
		goto W
	}
	bk = bh
	bl = i
X:
	bm = aG
	aJ = l + bl*12 + 10
	bn = bk
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	bo = 1
	bp = int32(uint32(cK^-1)>>5)&bo + bn
	bq = bm - bo
	if bq != 0 {
		bm = bq
		aJ = aJ + 12
		bn = bp
		goto Y
	}
	I = bp
e:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l+G*12)+10)))
	if cL&32 == 0 {
		goto Z
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(h)+36)))
	ar = I
	V = cM + (o - I)
c:
	as = ar
	at = V
	au = base.I32_extend16_s(V)
d:
	br = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+112))
	J = br
	av = as
	aw = at
	K = au
	bs = base.B2i32(br < cN)
aa:
	if bs != 0 {
		goto ab
	}
	bt = 1
ac:
	if bt != 0 {
		goto ad
	}
	aL = T
ae:
	cS = m.G1
	if cS == 0 {
		goto af
	}
	bu = J
ag:
	ax = aL
	aM = bu
ah:
	cU = m.G1
	cV = m.G1
	if cV != 0 {
		goto ai
	}
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bv = cW + o*12
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(bv)+8)))
	W = bv
	bw = base.B2i32(cX == 0)
aj:
	if bw != 0 {
		goto ak
	}
	bx = 1
al:
	if bx != 0 {
		goto am
	}
an:
	c0 = m.G1
	c1 = m.G1
	if c1 != 0 {
		goto ao
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+5)))
	if c2 != 69 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+108))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ay = by
	bz = base.B2i32(by < c3)
ap:
	if bz != 0 {
		goto aq
	}
	bA = 1
ar:
	if bA != 0 {
		goto as
	}
	aN = c
at:
	c8 = m.G1
	if c8 == 0 {
		goto au
	}
a:
	da = m.G1
	if da == 0 {
		goto av
	}
aw:
	m.StepsLeft = b
	return
g:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 44
	bH = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = bI
	X = bS
	e = bJ
	E = bK
	f = bL
	Y = bM
	aO = bN
	Z = bO
	F = bP
	aP = bQ
	aa = bR
	goto h
b:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = D
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = C
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 44
	m.StepsLeft = b
	return
i:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	q = bZ
	goto j
k:
	b1 = m.G0
	aQ = b1 - 16
	m.G0 = aQ
	ab = base.B2i32(E < 0)
	N = aQ
	goto l
m:
	if ab == 0 {
		goto ax
	}
	aT = ab
ay:
	aU = *(*int32)(unsafe.Add(a, uint32(p)+108))
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+112))
	ac = base.B2i32(aU < b3)
	O = aU
	aA = aT
	goto n
ax:
	aR = int32(*(*int16)(unsafe.Add(a, uint32(X)+32)))
	aS = base.B2i32(aR != E)
	if aR != E {
		r = p
		ae = X
		t = E
		a0 = aS
		goto t
	}
	aT = aS
	goto ay
o:
	aV = b4
	goto p
q:
	b5 = m.G1
	aW = 0
	if base.B2i32(b5 == aW)|base.B2i32(q == aW) != 0 {
		goto az
	}
	aY = p
aA:
	b8 = m.G1
	if b8 == 0 {
		goto a
	}
	ad = aY
	goto r
az:
	aX = 0
	m.StepsLeft = b - 1
	b6 = Fn2482(m, p, 136, e, f, aX)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		u = p
		v = ac
		w = e
		x = O
		y = Y
		z = aA
		A = Z
		B = F
		C = aa
		D = aX
		goto b
	}
	aY = b6
	goto aA
s:
	*(*int32)(unsafe.Add(a, uint32(ad)+108)) = O + 1
	ca = *(*int32)(unsafe.Add(a, uint32(ad)+104))
	P = ca + O*20
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(P))) = 136
	goto a
u:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+43)))
	af = base.B2i32(cc != 1)
	goto v
w:
	if af != 0 {
		ai = r
		S = ae
		a5 = af
		goto D
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+108))
	ce = *(*int32)(unsafe.Add(a, uint32(r)+112))
	Q = a1
	ag = base.B2i32(a1 < ce)
	goto x
y:
	a2 = cf
	goto z
A:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(q == 1) != 0 {
		goto aB
	}
	a4 = r
aC:
	cj = m.G1
	if cj == 0 {
		goto a
	}
	ah = a4
	goto B
aB:
	m.StepsLeft = b - 1
	ch = Fn2482(m, r, 180, e, t, f)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	ci = m.G1
	if ci == a3 {
		u = r
		v = Q
		w = e
		x = t
		y = Y
		z = ag
		A = Z
		B = F
		C = aa
		D = a3
		goto b
	}
	a4 = ch
	goto aC
C:
	*(*int32)(unsafe.Add(a, uint32(ah)+108)) = Q + 1
	cl = *(*int32)(unsafe.Add(a, uint32(ah)+104))
	R = cl + Q*20
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(R))) = 180
	goto a
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	a7 = a6 + t*12
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+10)))
	j = a7
	k = a8
	s = base.B2i32(a8&32 == 0)
	l = a6
	goto F
G:
	if s != 0 {
		c = ai
		h = S
		T = e
		o = t
		goto S
	}
	co = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	n = co
	aj = base.B2i32(k&256 == 0)
	goto H
I:
	if aj != 0 {
		ak = S
		goto M
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(N))) = a9
	aB = a9
	goto J
K:
	m.StepsLeft = b - 1
	Fn2311(m, n, 25371841, N)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		u = n
		v = aB
		w = e
		x = aj
		y = j
		z = k
		A = s
		B = F
		C = l
		D = 2
		goto b
	}
	goto L
N:
	cu = k | 256
	*(*uint16)(unsafe.Add(a, uint32(j)+10)) = uint16(cu)
	cv = *(*int32)(unsafe.Add(a, uint32(n)+56))
	ba = e + 1
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = ba
	aC = ba
	al = cv
	goto O
P:
	m.StepsLeft = b - 1
	Fn3263(m, n, ak, j, f)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		u = n
		v = ak
		w = aC
		x = al
		y = j
		z = k
		A = s
		B = F
		C = l
		D = 3
		goto b
	}
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = al
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(j)+10)))
	cA = cz & 65279
	*(*uint16)(unsafe.Add(a, uint32(j)+10)) = uint16(cA)
	goto a
T:
	J = j
	av = k
	aw = s
	K = F
	bs = k
	goto aa
U:
	aD = 0
	bc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bc == aD {
		U = aD
		goto f
	}
	am = bc
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(am)+55)))
	if cD&3 == 2 {
		goto aE
	}
	bd = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if bd != 0 {
		am = bd
		goto aD
	}
	U = aD
f:
	be = -1
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(U)+52)))
	if bf == 0 {
		as = U
		at = s
		au = be
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aE = cE
	an = 0
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = int32(*(*int16)(unsafe.Add(a, uint32(aE))))
	if cF == base.I32_extend16_s(o) {
		goto aG
	}
	aF = an + 1
	if bf != aF {
		aE = aE + 2
		an = aF
		goto aF
	}
	as = aF
	at = s
	au = be
	goto d
aE:
	U = am
	goto f
aG:
	as = an
	at = s
	au = an
	goto d
V:
	I = 0
	goto e
W:
	H = l + 46
	bi = bh
	bj = i
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(H-36))))
	ao = -1
	ap = 5
	aq = 1
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(H-24))))
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(H-12))))
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	aH = int32(uint32(cG^ao)>>(uint(ap)%32))&aq + bi + int32(uint32(cH^ao)>>(uint(ap)%32))&aq + int32(uint32(cI^ao)>>(uint(ap)%32))&aq + int32(uint32(cJ^ao)>>(uint(ap)%32))&aq
	aI = bj + 4
	if aI != G-aG {
		H = H + 48
		bi = aH
		bj = aI
		goto aH
	}
	if aG == 0 {
		I = aH
		goto e
	}
	bk = aH
	bl = aI
	goto X
Z:
	ar = I
	V = I
	goto c
ab:
	bt = cB
	goto ac
ad:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(q == 4) != 0 {
		goto aI
	}
	aK = T
aJ:
	cR = m.G1
	if cR == 0 {
		ax = aK
		aM = J
		goto ah
	}
	aL = aK
	goto ae
aI:
	m.StepsLeft = b - 1
	cP = Fn2482(m, c, 95, T, K, f)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		u = c
		v = h
		w = T
		x = o
		y = J
		z = av
		A = aw
		B = K
		C = l
		D = 4
		goto b
	}
	aK = cP
	goto aJ
af:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = J + 1
	cT = *(*int32)(unsafe.Add(a, uint32(c)+104))
	L = cT + J*20
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(L))) = 95
	bu = L
	goto ag
ai:
	W = o
	bw = ax
	goto aj
ak:
	bx = cU
	goto al
am:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(q == 5) != 0 {
		goto aK
	}
aL:
	goto an
aK:
	m.StepsLeft = b - 1
	Fn3293(m, c, h, W)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		u = c
		v = h
		w = ax
		x = W
		y = aM
		z = av
		A = aw
		B = K
		C = l
		D = 5
		goto b
	}
	goto aL
ao:
	ay = W
	bz = h
	goto ap
aq:
	bA = c0
	goto ar
as:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(q == 6) != 0 {
		goto aM
	}
	bC = c
aN:
	c7 = m.G1
	if c7 == 0 {
		goto a
	}
	aN = bC
	goto at
aM:
	bB = 0
	m.StepsLeft = b - 1
	c5 = Fn2482(m, c, 88, f, bB, bB)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		u = c
		v = h
		w = ax
		x = ay
		y = aM
		z = av
		A = aw
		B = K
		C = l
		D = 6
		goto b
	}
	bC = c5
	goto aN
au:
	*(*int32)(unsafe.Add(a, uint32(aN)+108)) = ay + 1
	c9 = *(*int32)(unsafe.Add(a, uint32(aN)+104))
	az = c9 + ay*20
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(az))) = 88
	goto a
av:
	m.G0 = N + 16
	goto aw
}
func Fn3273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, bM, bN, bO, bP, bQ, h, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, G, t, d, ac, aY, aZ, L, a0, ad, a1, v, b2, b3, b4 int32
	var b5, b6, b7, b8, f, b9, ca, ae, cb, ax, cc, ay, a2, a3, a4, a5 int32
	var az, aA, b, N, O, P, cd, a6, ce, a7, cf, cg, B, ch, a8, ci int32
	var af, ag, cj, a9, ck, cl, ba, cm, bb, cn, ah, co, cp, Q, g, w int32
	var u, cq, bc, bd, cr, ai, R, e, cs, aB, ct, aC, aj, aD, cu, cv int32
	var cw, y, cx, be, cy, S, ak, cz, bf, cA, bg, cB, cC, aE, cD, al int32
	var cE, bh, cF, C, aF, bi, bj, aG, am, an, cG, cH, T, cI, cJ, cK int32
	var aH, cL, D, ao, ap, U, aq, cM, cN, cO, E, cP, aI, cQ, cR, aJ int32
	var aK, V, cS, bk, cT, W, ar, cU, bl, cV, bm, cW, cX, aL, cY, as int32
	var cZ, c0, F, aM, bn, bo, bp, c1, bq, aN, aO, c2, c3, at, c4, c5 int32
	var c6, br, bs, z, H, I, au, X, c7, bt, c8, J, Y, c9, bu, da int32
	var db, dc, aP, dd, aQ, de, bv, A, aR, bw, bx, by, bz, av, df, aS int32
	var dg, dh, aT, di, Z, K, bA, bB, dj, bC, bD, dk, dl, aU, dm, aV int32
	var dn, do, aa, bE, bF, aW, bG, dp, dq, aX, bH, dr, ds, dt, bI, du int32
	var bJ, aw, bK, bL, dv, dw, dx, dy, dz, dA, ab, dB, i, j, k, l int32
	var n, o, p, q, r, dC, dD, dE, dF, dG, dH, s, dI, dJ, dK int32
	_ = dw
	x = 0
	bM = m.G1
	if bM == 2 {
		goto e
	}
	G = l0
	t = l1
	d = l2
	ac = l3
	aY = x
	aZ = x
	L = x
	a0 = x
	ad = x
	a1 = x
	v = x
f:
	b2 = m.G1
	if b2 == 2 {
		goto g
	}
	f = x
h:
	b9 = m.G1
	if b9 == 0 {
		goto i
	}
	b = aY
	N = aZ
	O = a0
	P = a1
j:
	cd = m.G1
	if N != 0 {
		goto k
	}
	a6 = 1
l:
	if a6 != 0 {
		goto m
	}
	g = G
	w = t
	u = ac
n:
	cq = m.G1
	if cq == 0 {
		goto o
	}
	ai = N
	R = O
	e = ad
p:
	cs = m.G1
	if cs == 0 {
		goto q
	}
	aj = ai
	aD = L
r:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 2) != 0 {
		goto s
	}
	y = aj
t:
	cx = m.G1
	if cx == 0 {
		goto u
	}
	S = aD
	ak = R
v:
	cz = m.G1
	if S != 0 {
		goto w
	}
	bf = 1
x:
	if bf != 0 {
		goto y
	}
	al = ak
z:
	cE = m.G1
	if cE == 0 {
		goto A
	}
	bi = S
	bj = v
B:
	aG = bi
	am = al
	an = bj
C:
	cG = m.G1
	if cG == 0 {
		goto D
	}
	T = w
E:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
	aH = aG
G:
	cL = m.G1
	if cL == 0 {
		bs = T
		z = y
		H = aH
		I = am
		au = an
		X = y
		goto H
	}
	D = T
	ao = y
	ap = aH
	U = am
	aq = an
c:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(f == 5) != 0 {
		goto I
	}
	E = ap
J:
	cP = m.G1
	if cP == 0 {
		goto K
	}
	aJ = ao
	aK = U
	V = aq
L:
	cS = m.G1
	if cS == 0 {
		goto M
	}
	W = aJ
	ar = aK
N:
	cU = m.G1
	if W != 0 {
		goto O
	}
	bl = 1
P:
	if bl != 0 {
		goto Q
	}
	as = ar
R:
	cZ = m.G1
	if cZ == 0 {
		goto S
	}
	bn = W
T:
	bo = bn
	bp = as
U:
	c1 = m.G1
	if c1 != 0 {
		goto V
	}
	bq = E
W:
	aN = bq
	aO = bp
X:
	c2 = m.G1
	if c2 == 0 {
		goto Y
	}
	at = D
Z:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 7) != 0 {
		goto aa
	}
	br = g
ab:
	bs = at
	z = aN
	H = E
	I = aO
	au = V
	X = br
H:
	c7 = m.G1
	if c7 == 0 {
		goto ac
	}
	J = bs
	Y = u
ad:
	c9 = m.G1
	if Y != 0 {
		goto ae
	}
	bu = 1
af:
	if bu != 0 {
		goto ag
	}
	aQ = X
ah:
	de = m.G1
	if de == 0 {
		goto ai
	}
	bw = J
	bx = Y
aj:
	by = aQ
	bz = bw
	av = bx
ak:
	df = m.G1
	if df != 0 {
		goto al
	}
	aS = base.B2i32(I == 0)
am:
	dg = m.G1
	dh = m.G1
	if dh != 0 {
		goto an
	}
	if aS != 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	di = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Z = aT + 2
	K = aT
	bA = base.B2i32(aT < di)
ao:
	if bA != 0 {
		goto ap
	}
	bB = 1
aq:
	if bB != 0 {
		goto ar
	}
	aV = Z
as:
	dn = m.G1
	if dn == 0 {
		goto at
	}
	bF = K
au:
	aW = aV
	bG = bF
av:
	dp = m.G1
	dq = m.G1
	if dq != 0 {
		goto aw
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bH = 28480904
	dr = *(*int32)(unsafe.Add(a, uint32(b)))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+83)))
	if ds != 0 {
		goto ax
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bI = dt + I*20
ay:
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = aX
	du = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bJ = bH
	aw = aX
	bK = base.B2i32(aX < du)
az:
	if bK != 0 {
		goto aA
	}
	bL = 1
aB:
	if bL != 0 {
		goto aC
	}
aD:
	dz = m.G1
	if dz == 0 {
		goto aE
	}
d:
	dB = m.G1
	if dB == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 44
	bQ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	bS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+36))
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = bR
	t = b1
	d = bS
	ac = bT
	aY = bU
	aZ = bV
	L = bW
	a0 = bX
	ad = bY
	a1 = bZ
	v = b0
	goto f
a:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = r
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = q
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 44
	m.StepsLeft = c
	return 0
g:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	f = b8
	goto h
i:
	ca = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if 1 < uint32((ae-43)&255) {
		az = t
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(t)+16))
	m.StepsLeft = c - 1
	ax = Fn3285(m, cb)
	a = m.M
	c = m.StepsLeft
	cc = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = c - 1
	ay = Fn3285(m, cc)
	a = m.M
	c = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if a2&268435457 != 268435456 {
		goto aG
	}
aH:
	if ae == 44 {
		goto aI
	}
	a4 = ay
aJ:
	aA = a4
aK:
	b = ca
	N = base.B2i32(aA == t)
	O = aA
	P = ae
	goto j
b:
	aA = az
	goto aK
aL:
	if base.B2i32(a2&536870913 != 536870912)&base.B2i32(a3&268435457 != 268435456) != 0 {
		az = t
		goto b
	}
	if ae == 44 {
		goto aM
	}
	a5 = ax
aN:
	az = a5
	goto b
aG:
	a3 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if a3&536870913 != 536870912 {
		goto aL
	}
	goto aH
aI:
	a4 = ax
	goto aJ
aM:
	a5 = ay
	goto aN
k:
	a6 = cd
	goto l
m:
	ce = m.G1
	a7 = 0
	if base.B2i32(ce == a7)|base.B2i32(f == a7) != 0 {
		goto aO
	}
	B = t
aP:
	ch = m.G1
	if ch == 0 {
		goto aQ
	}
	af = G
	ag = ac
aR:
	cj = m.G1
	if ag != 0 {
		goto aS
	}
	a9 = 1
aT:
	if a9 != 0 {
		goto aU
	}
	ah = af
aV:
	co = m.G1
	if co == 0 {
		goto aW
	}
	g = ah
	w = B
	u = ag
	goto n
aO:
	m.StepsLeft = c - 1
	cf = Fn3216(m, G, O, d)
	a = m.M
	c = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		i = G
		j = t
		k = ac
		l = N
		n = L
		o = O
		p = ad
		q = v
		r = 0
		goto a
	}
	B = cf
	goto aP
aQ:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+112))
	af = a8
	ag = base.B2i32(a8 < ci)
	goto aR
aS:
	a9 = cj
	goto aT
aU:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 1) != 0 {
		goto aX
	}
	bb = af
aY:
	cn = m.G1
	if cn == 0 {
		goto aZ
	}
	ah = bb
	goto aV
aX:
	m.StepsLeft = c - 1
	cl = Fn2482(m, b, 44, B, B, d)
	a = m.M
	c = m.StepsLeft
	ba = 1
	cm = m.G1
	if cm == ba {
		i = af
		j = B
		k = ag
		l = N
		n = L
		o = O
		p = ad
		q = v
		r = ba
		goto a
	}
	bb = cl
	goto aY
aZ:
	m.StepsLeft = c
	return d
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah + 1
	cp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = cp + ah*20
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(Q))) = 44
	m.StepsLeft = c
	return d
o:
	if P == 44 {
		goto a0
	}
	bc = 16
a1:
	bd = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+6)))
	ai = base.B2i32(cr&64 == 0)
	R = bd
	e = bc
	goto p
a0:
	bc = 17
	goto a1
q:
	if ai != 0 {
		D = w
		ao = ai
		ap = L
		U = R
		aq = v
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+6)))
	aC = ct & 64
	if aC != 0 {
		D = w
		ao = aB
		ap = aC
		U = R
		aq = v
		goto c
	}
	aj = aB
	aD = aC
	goto r
s:
	m.StepsLeft = c - 1
	cv = Fn3216(m, g, aj, d)
	a = m.M
	c = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		i = g
		j = w
		k = u
		l = aj
		n = aD
		o = R
		p = e
		q = v
		r = 2
		goto a
	}
	y = cv
	goto t
u:
	be = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+112))
	S = base.B2i32(be < cy)
	ak = be
	goto v
w:
	bf = cz
	goto x
y:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 3) != 0 {
		goto a2
	}
	aE = ak
a3:
	cD = m.G1
	if cD == 0 {
		aG = S
		am = aE
		an = v
		goto C
	}
	al = aE
	goto z
a2:
	bg = 0
	m.StepsLeft = c - 1
	cB = Fn2482(m, b, e, y, bg, bg)
	a = m.M
	c = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		i = g
		j = w
		k = u
		l = y
		n = S
		o = ak
		p = e
		q = v
		r = 3
		goto a
	}
	aE = cB
	goto a3
A:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al + 1
	bh = al * 20
	cF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	C = bh + cF
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aF
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = y
	*(*uint16)(unsafe.Add(a, uint32(C)+2)) = uint16(aF)
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(C)+1)) = uint8(aF)
	bi = C
	bj = bh
	goto B
D:
	cH = *(*int32)(unsafe.Add(a, uint32(w)+12))
	T = cH
	goto E
F:
	m.StepsLeft = c - 1
	cJ = Fn3270(m, g, T, u)
	a = m.M
	c = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		i = g
		j = T
		k = u
		l = y
		n = aG
		o = am
		p = e
		q = an
		r = 4
		goto a
	}
	aH = cJ
	goto G
I:
	m.StepsLeft = c - 1
	cN = Fn3216(m, g, U, d)
	a = m.M
	c = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		i = g
		j = D
		k = u
		l = ao
		n = ap
		o = U
		p = e
		q = aq
		r = 5
		goto a
	}
	E = cN
	goto J
K:
	aI = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+6)))
	aJ = aI
	aK = aI
	V = base.B2i32(cR&64 == aI)
	goto L
M:
	if V != 0 {
		aN = aJ
		aO = aK
		goto X
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	W = base.B2i32(bk < cT)
	ar = bk
	goto N
O:
	bl = cU
	goto P
Q:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 6) != 0 {
		goto a4
	}
	aL = ar
a5:
	cY = m.G1
	if cY == 0 {
		bo = W
		bp = aL
		goto U
	}
	as = aL
	goto R
a4:
	bm = 0
	m.StepsLeft = c - 1
	cW = Fn2482(m, b, e, E, bm, bm)
	a = m.M
	c = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		i = g
		j = D
		k = u
		l = W
		n = E
		o = ar
		p = e
		q = V
		r = 6
		goto a
	}
	aL = cW
	goto a5
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as + 1
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	F = c0 + as*20
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aM
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = E
	*(*uint16)(unsafe.Add(a, uint32(F)+2)) = uint16(aM)
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(F)+1)) = uint8(aM)
	bn = F
	goto T
V:
	bq = bo
	goto W
Y:
	c3 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	at = c3
	goto Z
aa:
	m.StepsLeft = c - 1
	c5 = Fn3270(m, g, at, u)
	a = m.M
	c = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		i = g
		j = at
		k = u
		l = aN
		n = E
		o = aO
		p = e
		q = V
		r = 7
		goto a
	}
	br = c5
	goto ab
ac:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	J = bt
	Y = base.B2i32(bt < c8)
	goto ad
ae:
	bu = c9
	goto af
ag:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(f == 8) != 0 {
		goto a6
	}
	aP = X
a7:
	dd = m.G1
	if dd == 0 {
		by = aP
		bz = J
		av = Y
		goto ak
	}
	aQ = aP
	goto ah
a6:
	m.StepsLeft = c - 1
	db = Fn2482(m, b, P, X, H, d)
	a = m.M
	c = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		i = X
		j = J
		k = Y
		l = z
		n = H
		o = I
		p = e
		q = au
		r = 8
		goto a
	}
	aP = db
	goto a7
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J + 1
	bv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	A = bv + J*20
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aQ
	*(*uint16)(unsafe.Add(a, uint32(A)+2)) = uint16(aR)
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(A)+1)) = uint8(aR)
	bw = A
	bx = bv
	goto aj
al:
	aS = by
	goto am
an:
	Z = aS
	K = bz
	bA = av
	goto ao
ap:
	bB = dg
	goto aq
ar:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(f == 9) != 0 {
		goto a8
	}
	aU = Z
a9:
	dm = m.G1
	if dm == 0 {
		aW = aU
		bG = K
		goto av
	}
	aV = aU
	goto as
a8:
	bC = 9
	bD = 0
	m.StepsLeft = c - 1
	dk = Fn2482(m, b, bC, bD, Z, bD)
	a = m.M
	c = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		i = Z
		j = K
		k = av
		l = z
		n = H
		o = I
		p = e
		q = au
		r = bC
		goto a
	}
	aU = dk
	goto a9
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K + 1
	do = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aa = do + K*20
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = bE
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(aa))) = 9
	bF = aa
	goto au
aw:
	bJ = aW
	aw = bG
	bK = aW
	goto az
ax:
	bI = bH
	goto ay
aA:
	bL = dp
	goto aB
aC:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(f == 10) != 0 {
		goto ba
	}
bb:
	dy = m.G1
	if dy == 0 {
		goto bc
	}
	goto aD
ba:
	m.StepsLeft = c - 1
	dw = Fn2482(m, b, 43, z, z, d)
	a = m.M
	c = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		i = bJ
		j = aw
		k = av
		l = z
		n = H
		o = I
		p = e
		q = au
		r = 10
		goto a
	}
	goto bb
bc:
	m.StepsLeft = c
	return d
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw + 1
	dA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ab = dA + aw*20
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(ab))) = 43
	goto d
aF:
	m.StepsLeft = c
	return d
}
func Fn3315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, b7, b8, b9, ca, cb, j, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var cl, cm, d, E, c, L, N, a4, a5, O, a6, P, Q, cn, co, cp int32
	var cq, cr, cs, ct, i, cu, cv, a7, a8, Y, R, S, cw, a9, Z, cx int32
	var ba, e, bb, bc, ay, bd, be, bf, cy, cz, bg, bh, T, U, aa, bi int32
	var bj, bk, cA, bl, bm, C, x, v, cB, cC, cD, D, ab, ac, cE, bn int32
	var bo, cF, cG, az, cH, cI, cJ, ad, ae, cK, cL, bp, cM, aA, cN, bq int32
	var br, aB, af, F, cO, cP, ag, cQ, bs, cR, cS, bt, aC, cT, bu, ah int32
	var ai, cU, cV, aj, cW, bv, cX, cY, bw, aD, aE, cZ, bx, by, bz, aF int32
	var aG, aH, aI, c0, ak, bA, bB, bC, bD, aJ, aK, aL, aM, aN, c1, bE int32
	var aO, aP, aQ, aR, aS, c2, aT, bF, aU, aV, aW, al, aX, aY, aZ, c3 int32
	var c4, c5, c6, V, am, an, ao, ap, aq, ar, c7, c8, c9, da, bG, bH int32
	var W, as, G, at, H, I, db, au, dc, dd, bI, de, av, bJ, bK, bL int32
	var bM, bN, a0, a1, df, dg, dh, z, X, di, dj, dk, bO, dl, bP, a2 int32
	var bQ, dm, dn, do, bR, w, A, dp, bS, bT, bU, bV, bW, bX, dq, bY int32
	var bZ, B, h, g, dr, b0, J, aw, ds, b1, dt, du, dv, dw, b2, ax int32
	var b3, b4, dx, dy, dz, dA, dB, a3, dC, b5, dD, dE, dF, f, dG, dH int32
	var dI, b6, dJ, dK, k, l, n, o, p, q, r, s, t, dL, dM, dN int32
	var dO, dP, dQ, u, dR, dS, dT int32
	var K int64
	y = 0
	b7 = m.G1
	if b7 == 2 {
		goto g
	}
	d = l0
	E = l1
	c = l2
	L = l3
	N = y
	a4 = y
	a5 = y
	O = y
	a6 = y
	P = y
	Q = y
h:
	cn = m.G1
	if cn == 2 {
		goto i
	}
	i = y
j:
	cu = m.G1
	if cu == 0 {
		goto k
	}
	Y = a4
	R = a5
	S = a6
l:
	cw = m.G1
	if cw == 0 {
		goto m
	}
	Z = Y
n:
	cx = m.G1
	if Z != 0 {
		goto o
	}
	ba = 1
p:
	if ba != 0 {
		goto q
	}
	aU = E
	aV = N
	aW = Z
	al = R
	aX = O
	aY = P
	aZ = Q
r:
	c3 = m.G1
	if c3 == 0 {
		goto s
	}
t:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(i == 4) != 0 {
		goto u
	}
v:
	c6 = m.G1
	if c6 == 0 {
		goto e
	}
	V = aU
	am = aV
	an = aW
	ao = al
	ap = aX
	aq = aY
	ar = aZ
f:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(i == 5) != 0 {
		goto w
	}
x:
	c9 = m.G1
	if c9 == 0 {
		goto y
	}
	bG = am
z:
	bH = V
	W = bG
	as = an
	G = ao
	at = ap
	H = aq
	I = ar
A:
	db = m.G1
	if db != 0 {
		goto B
	}
	au = base.B2i32(W&255 != 90)
C:
	dc = m.G1
	if dc == 0 {
		goto D
	}
	a0 = au
	a1 = W
E:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(i == 6) != 0 {
		goto F
	}
G:
	dh = m.G1
	if dh == 0 {
		goto c
	}
	z = a0
	X = a1
d:
	di = m.G1
	if di != 0 {
		goto H
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(L)+6)))
	if dj&1 == 0 {
		goto c
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bO = dk
I:
	dl = m.G1
	if bO|dl == 0 {
		goto J
	}
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(i == 7) != 0 {
		goto K
	}
L:
	do = m.G1
	if do == 0 {
		goto c
	}
	bR = d
	w = X
	A = as
M:
	dp = m.G1
	if dp != 0 {
		goto N
	}
	bS = base.B2i32(w != 27728633)
	if bS == 0 {
		B = bS
		h = A
		g = 27728704
		goto b
	}
	bT = base.B2i32(w != 27731160)
	if bT == 0 {
		B = bT
		h = A
		g = 27728720
		goto b
	}
	bU = base.B2i32(w != 27728644)
	if bU == 0 {
		B = bU
		h = A
		g = 27728736
		goto b
	}
	bV = base.B2i32(w != 27728657)
	if bV == 0 {
		B = bV
		h = A
		g = 27728752
		goto b
	}
	bW = base.B2i32(w != 27728667)
	if bW == 0 {
		B = bW
		h = A
		g = 27728768
		goto b
	}
	bX = base.B2i32(w != 27728673)
	if bX == 0 {
		B = bX
		h = A
		g = 27728784
		goto b
	}
	dq = base.B2i32(w != 27728678)
	if w != 27728678 {
		goto c
	}
	bY = dq
	bZ = 27728800
O:
	B = bY
	h = A
	g = bZ
b:
	dr = m.G1
	if dr == 0 {
		goto P
	}
	J = B
	aw = at
Q:
	ds = m.G1
	if J != 0 {
		goto R
	}
	b1 = 1
S:
	if b1 != 0 {
		goto T
	}
U:
	dv = m.G1
	dw = m.G1
	if dw != 0 {
		goto V
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ax = b2
	b3 = base.B2i32(b2 == 0)
W:
	if b3 != 0 {
		goto X
	}
	b4 = 1
Y:
	if b4 != 0 {
		goto Z
	}
aa:
	dz = m.G1
	if dz == 0 {
		goto ab
	}
	b5 = ax
ac:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(i == 10) != 0 {
		goto ad
	}
	f = g
ae:
	dG = m.G1
	if dG == 0 {
		goto af
	}
c:
	dJ = m.G1
	if dJ == 0 {
		goto ag
	}
e:
	dK = m.G1
	if dK == 0 {
		goto ah
	}
ai:
	m.StepsLeft = b
	return
g:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 44
	cb = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(j)))
	cd = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(j)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cj = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ck = *(*int32)(unsafe.Add(a, uint32(j)+36))
	cl = *(*int32)(unsafe.Add(a, uint32(j)+40))
	cm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = cc
	E = cm
	c = cd
	L = ce
	N = cf
	a4 = cg
	a5 = ch
	O = ci
	a6 = cj
	P = ck
	Q = cl
	goto h
a:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = t
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = s
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 44
	m.StepsLeft = b
	return
i:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	i = ct
	goto j
k:
	cv = m.G0
	a7 = cv - 16
	m.G0 = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = base.B2i32(a8 == 0)
	R = a8
	S = a7
	goto l
m:
	if Y != 0 {
		V = E
		am = N
		an = Y
		ao = R
		ap = O
		aq = P
		ar = Q
		goto f
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if a9 != 0 {
		V = E
		am = N
		an = a9
		ao = R
		ap = O
		aq = P
		ar = Q
		goto f
	}
	Z = base.B2i32(E == 0)
	goto n
o:
	ba = cx
	goto p
q:
	e = E
	bb = N
	bc = Z
	ay = R
	bd = O
	be = P
	bf = Q
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = m.G1
	if cy == 0 {
		goto ak
	}
	bg = bb
	bh = bc
al:
	T = bg
	U = bh
	aa = ay
	bi = bd
	bj = be
	bk = bf
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = m.G1
	if cA == 0 {
		goto an
	}
	C = bi
	x = bj
	v = bk
ao:
	cB = m.G1
	if cB == 0 {
		goto ap
	}
	D = T
	ab = U
	ac = aa
aq:
	cE = m.G1
	bn = 0
	if base.B2i32(cE == bn)|base.B2i32(i == bn) != 0 {
		goto ar
	}
	az = ab
as:
	cH = m.G1
	if cH == 0 {
		goto at
	}
	ad = az
	ae = ac
au:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(i == 1) != 0 {
		goto av
	}
	aA = ad
aw:
	cN = m.G1
	if cN == 0 {
		goto ax
	}
	aB = aA
	af = ae
	F = C
ay:
	cO = m.G1
	if cO == 0 {
		goto az
	}
	ag = aB
aA:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(i == 2) != 0 {
		goto aB
	}
	bt = ag
aC:
	aC = bt
aD:
	cT = m.G1
	if cT == 0 {
		goto aE
	}
	ah = aC
	ai = af
aF:
	cU = m.G1
	if cU == 0 {
		goto aG
	}
	aj = ai
aH:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(i == 3) != 0 {
		goto aI
	}
	bw = D
aJ:
	aD = bw
	aE = aj
aK:
	cZ = m.G1
	if cZ == 0 {
		goto aL
	}
	aF = aD
	aG = ah
	aH = aE
	aI = F
aM:
	c0 = m.G1
	if c0 == 0 {
		goto aN
	}
	bC = aI
	bD = x
aO:
	aJ = aF
	aK = aG
	aL = aH
	aM = bC
	aN = bD
aP:
	c1 = m.G1
	if c1 == 0 {
		goto aQ
	}
	aO = aJ
	aP = aK
	aQ = aL
	aR = aM
	aS = aN
aR:
	c2 = m.G1
	if c2 == 0 {
		goto aS
	}
	bF = e
aT:
	aU = bF
	aV = aO
	aW = aP
	al = aQ
	aX = aR
	aY = aS
	aZ = v
	goto r
ak:
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	bg = cz
	bh = ay
	goto al
an:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	C = bl
	x = bm
	v = base.B2i32(bl != bm)
	goto ao
ap:
	if v != 0 {
		aF = T
		aG = U
		aH = aa
		aI = C
		goto aM
	}
	if C != 0 {
		aJ = T
		aK = U
		aL = aa
		aM = C
		aN = x
		goto aP
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	D = 0
	ab = cD
	ac = cC
	goto aq
ar:
	bo = 0
	m.StepsLeft = b - 1
	cF = Fn3096(m, ab, ac, bo)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		k = d
		l = e
		n = D
		o = ab
		p = ac
		q = C
		r = x
		s = v
		t = bo
		goto a
	}
	az = cF
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = az
	cI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = cJ
	ae = cI
	goto au
av:
	m.StepsLeft = b - 1
	cL = Fn3096(m, ad, ae, 0)
	a = m.M
	b = m.StepsLeft
	bp = 1
	cM = m.G1
	if cM == bp {
		k = d
		l = e
		n = D
		o = ad
		p = ae
		q = C
		r = x
		s = v
		t = bp
		goto a
	}
	aA = cL
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aA
	bq = *(*int32)(unsafe.Add(a, uint32(e)+24))
	br = 0
	aB = br
	af = base.B2i32(bq == br)
	F = bq
	goto ay
az:
	if af != 0 {
		aC = aB
		goto aD
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = cP
	goto aA
aB:
	bs = 0
	m.StepsLeft = b - 1
	cR = Fn3070(m, ag, F, bs, bs)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		k = d
		l = e
		n = D
		o = ag
		p = af
		q = F
		r = x
		s = v
		t = 2
		goto a
	}
	bt = cR
	goto aC
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aC
	bu = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ah = bu
	ai = base.B2i32(bu == 0)
	goto aF
aG:
	if ai != 0 {
		aD = D
		aE = ai
		goto aK
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = cV
	goto aH
aI:
	bv = 0
	m.StepsLeft = b - 1
	cX = Fn3070(m, aj, ah, bv, bv)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		k = d
		l = e
		n = D
		o = ah
		p = aj
		q = F
		r = x
		s = v
		t = 3
		goto a
	}
	bw = cX
	goto aJ
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aD
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(e)+17)))
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(bx)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(by)
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(bz)
	bH = bz
	W = by
	as = bx
	G = aE
	at = F
	H = x
	I = v
	goto A
aN:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[12]))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[12]))))
	bB = base.B2i32(ak != bA)
	if ak != bA {
		aO = aF
		aP = aG
		aQ = aH
		aR = bB
		aS = ak
		goto aR
	}
	bC = bB
	bD = ak
	goto aO
aQ:
	bE = 1
	T = aJ + bE
	U = aK + bE
	aa = aL
	bi = aM
	bj = aN
	bk = v
	goto am
aS:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if aT != 0 {
		e = aT
		bb = aO
		bc = aP
		ay = aQ
		bd = aR
		be = aS
		bf = v
		goto aj
	}
	bF = aT
	goto aT
s:
	*(*int32)(unsafe.Add(a, uint32(S))) = al
	goto t
u:
	m.StepsLeft = b - 1
	Fn2311(m, d, 25204120, S)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		k = d
		l = aU
		n = aV
		o = aW
		p = al
		q = aX
		r = aY
		s = aZ
		t = 4
		goto a
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn3040(m, d, c, V)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		k = d
		l = V
		n = am
		o = an
		p = ao
		q = ap
		r = aq
		s = ar
		t = 5
		goto a
	}
	goto x
y:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bG = da
	goto z
B:
	au = bH
	goto C
D:
	if au != 0 {
		z = au
		X = W
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if dd == 0 {
		goto aU
	}
aV:
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bJ = 0
	bK = base.B2i32(av == bJ)
	if bK == bJ {
		goto aW
	}
	bN = bK
aX:
	a0 = bN
	a1 = av
	goto E
aU:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	de = base.B2i32(bI == 0)
	if bI == 0 {
		z = de
		X = W
		goto d
	}
	goto aV
aW:
	bL = *(*int32)(unsafe.Add(a, uint32(av)))
	bM = base.B2i32(bL == 1)
	if bL == 1 {
		z = bM
		X = av
		goto d
	}
	bN = bM
	goto aX
F:
	m.StepsLeft = b - 1
	Fn2311(m, d, 25233121, 0)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		k = d
		l = a0
		n = a1
		o = as
		p = G
		q = at
		r = H
		s = I
		t = 6
		goto a
	}
	goto G
H:
	bO = z
	goto I
J:
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(L)+32))
	bQ = base.B2i32(a2 != 27728622)
	if a2 != 27728622 {
		bR = bQ
		w = a2
		A = bP
		goto M
	}
	B = bQ
	h = bP
	g = 27728688
	goto b
K:
	m.StepsLeft = b - 1
	Fn2311(m, d, 25194786, 0)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		k = d
		l = z
		n = X
		o = as
		p = G
		q = at
		r = H
		s = I
		t = 7
		goto a
	}
	goto L
N:
	bY = bR
	bZ = w
	goto O
P:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	J = base.B2i32(b0 == 0)
	aw = b0
	goto Q
R:
	b1 = ds
	goto S
T:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(i == 8) != 0 {
		goto aY
	}
aZ:
	goto U
aY:
	m.StepsLeft = b - 1
	Fn2243(m, h, aw)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		k = J
		l = z
		n = g
		o = h
		p = G
		q = aw
		r = H
		s = I
		t = 8
		goto a
	}
	goto aZ
V:
	ax = aw
	b3 = J
	goto W
X:
	b4 = dv
	goto Y
Z:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(i == 9) != 0 {
		goto a0
	}
a1:
	goto aa
a0:
	m.StepsLeft = b - 1
	Fn2243(m, h, ax)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		k = J
		l = z
		n = g
		o = h
		p = G
		q = ax
		r = H
		s = I
		t = 9
		goto a
	}
	goto a1
ab:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	dA = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(dA)
	dB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(dB)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(a3)
	dC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(dC)
	if a3 != 87 {
		goto c
	}
	b5 = a3
	goto ac
ad:
	m.StepsLeft = b - 1
	dE = Fn2267(m, h, 52)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		k = J
		l = z
		n = g
		o = h
		p = G
		q = b5
		r = H
		s = I
		t = 10
		goto a
	}
	f = dE
	goto ae
af:
	if f != 0 {
		goto a2
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	goto c
a2:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(f))) = K
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = K
	dH = 65535
	*(*uint16)(unsafe.Add(a, uint32(f)+34)) = uint16(dH)
	dI = 156
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(dI)
	b6 = 1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = b6
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 276826112
	goto a3
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = L
	goto e
ah:
	m.G0 = S + 16
	goto ai
}
func Fn3376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, bA, bB, bC, bD, bE, g, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, f, k, F, G, H, az, ao, O, B, aa, C, bQ, bR, bS int32
	var bT, bU, bV, bW, h, bX, bY, ab, bZ, aA, b0, aB, aC, ap, b1, aD int32
	var b2, b3, aE, b, b4, ac, b5, b6, b7, ad, e, b8, aq, b9, ca, d int32
	var cb, ae, cc, cd, aF, aG, aH, I, P, aI, Q, ce, cf, af, cg, ch int32
	var ci, ag, cj, ck, cl, aJ, cm, cn, aK, aL, ah, aM, aN, aO, aP, aQ int32
	var ar, D, v, w, co, aR, cp, R, J, cq, aS, cr, cs, ct, as, cu int32
	var aT, cv, aU, K, aV, aW, aX, aY, cw, aZ, cx, ai, L, cy, cz, a0 int32
	var a1, at, i, cA, cB, a2, cC, a3, cD, S, E, cE, a4, cF, cG, cH int32
	var cI, cJ, aj, cK, cL, ak, cM, cN, cO, au, cP, cQ, cR, cS, cT, a5 int32
	var a6, a7, al, cU, cV, T, cW, cX, cY, a8, a9, cZ, c0, c1, av, ba int32
	var c2, bb, bc, x, y, c3, aw, c4, U, z, V, c5, bd, c6, c7, c8 int32
	var ax, c9, be, da, bf, N, bg, bh, bi, bj, db, bk, dc, W, X, Y int32
	var dd, bl, de, df, dg, bm, dh, bn, di, dj, Z, ay, bo, bp, bq, br int32
	var bs, bt, dk, dl, bu, dm, am, bv, bw, dn, bx, by, do, dp, dq, dr int32
	var ds, an, bz, l, n, o, p, q, r, s, t, u, dt, du, dv, dw int32
	var dx, dy, j, dz, dA, dB int32
	_, _, _ = cQ, cS, do
	A = 0
	bA = m.G1
	if bA == 2 {
		goto d
	}
	f = l0
	k = l1
	F = l2
	G = l3
	H = l4
	az = A
	ao = A
	O = A
	B = A
	aa = A
	C = A
e:
	bQ = m.G1
	if bQ == 2 {
		goto f
	}
	h = A
g:
	bX = m.G1
	if bX == 0 {
		goto h
	}
	ab = az
i:
	bZ = m.G1
	if bZ == 0 {
		goto j
	}
	ap = ab
k:
	b1 = m.G1
	aD = 0
	if base.B2i32(b1 == aD)|base.B2i32(h == aD) != 0 {
		goto l
	}
	aE = ap
m:
	b = aE
n:
	b4 = m.G1
	if b4 != 0 {
		goto o
	}
	ac = base.B2i32(k == 0)
p:
	b5 = m.G1
	if b5 == 0 {
		goto q
	}
	ad = ac
	e = aa
r:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	d = ad
t:
	cb = m.G1
	if cb != 0 {
		goto u
	}
	ae = base.B2i32(e <= 0)
v:
	cc = m.G1
	if cc == 0 {
		goto w
	}
	aF = k
	aG = ae
	aH = C
x:
	I = aF
	P = aG
	aI = B
	Q = aH
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ce = m.G1
	if ce == 0 {
		goto z
	}
	af = aI
A:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(h == 2) != 0 {
		goto B
	}
	ag = af
C:
	cj = m.G1
	if cj == 0 {
		goto D
	}
	aN = I
	aO = P
	aP = ag
	aQ = Q
E:
	ar = aN
	D = aO
	v = aP
	w = aQ
c:
	co = m.G1
	if co == 0 {
		goto F
	}
	R = f
	J = ar
G:
	cq = m.G1
	if R != 0 {
		goto H
	}
	aS = 1
I:
	if aS != 0 {
		goto J
	}
	aT = R
K:
	cv = m.G1
	if cv == 0 {
		goto L
	}
	aV = aT
	aW = J
M:
	aX = aV
	aY = aW
N:
	cw = m.G1
	if cw == 0 {
		goto O
	}
	ai = aX
	L = aY
P:
	cy = m.G1
	if cy == 0 {
		goto Q
	}
	S = ai
	E = L
R:
	cE = m.G1
	if S != 0 {
		goto S
	}
	a4 = 1
T:
	if a4 != 0 {
		goto U
	}
V:
	cI = m.G1
	if cI == 0 {
		goto W
	}
	aj = S
X:
	cK = m.G1
	if cK == 0 {
		goto Y
	}
	ak = aj
Z:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 5) != 0 {
		goto aa
	}
	au = E
ab:
	cP = m.G1
	if cP == 0 {
		goto ac
	}
	a6 = ak
ad:
	a7 = a6
	al = au
ae:
	cU = m.G1
	if cU == 0 {
		goto af
	}
	T = a7
ag:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(h == 6) != 0 {
		goto ah
	}
ai:
	cY = m.G1
	if cY == 0 {
		x = T
		y = al
		goto b
	}
	a8 = T
	a9 = al
aj:
	cZ = m.G1
	if cZ == 0 {
		goto ak
	}
	bb = a8
	bc = a9
al:
	x = bb
	y = bc
b:
	c3 = m.G1
	if c3 == 0 {
		goto am
	}
	U = x
	z = y
	V = D
an:
	c5 = m.G1
	if U != 0 {
		goto ao
	}
	bd = 1
ap:
	if bd != 0 {
		goto aq
	}
	be = U
ar:
	da = m.G1
	if da == 0 {
		goto as
	}
	bg = be
	bh = V
at:
	bi = bg
	bj = bh
au:
	db = m.G1
	if db == 0 {
		goto av
	}
	W = bi
	X = z
	Y = bj
aw:
	dd = m.G1
	if W != 0 {
		goto ax
	}
	bl = 1
ay:
	if bl != 0 {
		goto az
	}
	bn = W
aA:
	di = m.G1
	if di == 0 {
		goto aB
	}
	ay = bn
	bo = X
	bp = d
	bq = Y
	br = v
	bs = e
	bt = w
aC:
	dk = m.G1
	dl = m.G1
	if dl != 0 {
		goto aD
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	am = bu
	bv = base.B2i32(bu < dm)
aE:
	if bv != 0 {
		goto aF
	}
	bw = 1
aG:
	if bw != 0 {
		goto aH
	}
aI:
	dr = m.G1
	if dr == 0 {
		goto aJ
	}
aK:
	m.StepsLeft = c
	return
d:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 44
	bE = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	bG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = bF
	k = bP
	F = bG
	G = bH
	H = bI
	az = bJ
	ao = bK
	O = bL
	B = bN
	aa = bM
	C = bO
	goto e
a:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = u
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = t
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 44
	m.StepsLeft = c
	return
f:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	h = bW
	goto g
h:
	bY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = bY
	goto i
j:
	if ab != 0 {
		b = ab
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if aA == 0 {
		goto aL
	}
	aC = aA
aM:
	ap = aC
	goto k
aL:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+27)))
	aB = b0 | 128
	*(*uint16)(unsafe.Add(a, uint32(f)+27)) = uint16(aB)
	aC = aB
	goto aM
l:
	m.StepsLeft = c - 1
	b2 = Fn2467(m, f)
	a = m.M
	c = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		l = f
		n = k
		o = ap
		p = ao
		q = O
		r = B
		s = aa
		t = C
		u = 0
		goto a
	}
	aE = b2
	goto m
o:
	ac = ao
	goto p
q:
	if ac != 0 {
		ay = f
		bo = k
		bp = ac
		bq = O
		br = B
		bs = aa
		bt = C
		goto aC
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = b7
	e = b6
	goto r
s:
	aq = 1
	m.StepsLeft = c - 1
	b9 = Fn3174(m, ad, e, aq)
	a = m.M
	c = m.StepsLeft
	ca = m.G1
	if ca == aq {
		l = f
		n = k
		o = b
		p = ad
		q = O
		r = B
		s = e
		t = C
		u = aq
		goto a
	}
	d = b9
	goto t
u:
	ae = O
	goto v
w:
	if ae != 0 {
		ar = k
		D = ae
		v = B
		w = C
		goto c
	}
	cd = base.B2i32(d == 0)
	if d == 0 {
		ar = k
		D = cd
		v = B
		w = C
		goto c
	}
	aF = k + 8
	aG = d + 20
	aH = 0
	goto x
z:
	cf = *(*int32)(unsafe.Add(a, uint32(I)))
	af = cf
	goto A
B:
	m.StepsLeft = c - 1
	ch = Fn2514(m, f, af)
	a = m.M
	c = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		l = f
		n = I
		o = b
		p = d
		q = P
		r = af
		s = e
		t = Q
		u = 2
		goto a
	}
	ag = ch
	goto C
D:
	if ag != 0 {
		goto aN
	}
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	aJ = cl
aO:
	*(*int32)(unsafe.Add(a, uint32(P))) = aJ
	cm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(I+8))))
	*(*uint8)(unsafe.Add(a, uint32(Q+cm))) = uint8(cn)
	aK = P + 4
	aL = I + 16
	ah = Q + 1
	aM = base.B2i32(ah != e)
	if ah != e {
		I = aL
		P = aK
		aI = aM
		Q = ah
		goto y
	}
	aN = aL
	aO = aK
	aP = aM
	aQ = ah
	goto E
aN:
	aJ = ag
	goto aO
F:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	R = base.B2i32(aR < cp)
	J = aR
	goto G
H:
	aS = cq
	goto I
J:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(h == 3) != 0 {
		goto aP
	}
	as = R
aQ:
	cu = m.G1
	if cu == 0 {
		aX = as
		aY = J
		goto N
	}
	aT = as
	goto K
aP:
	m.StepsLeft = c - 1
	cs = Fn2482(m, b, 91, G, F, e)
	a = m.M
	c = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		l = R
		n = J
		o = b
		p = d
		q = D
		r = v
		s = e
		t = w
		u = 3
		goto a
	}
	as = cs
	goto aQ
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J + 1
	aU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	K = aU + J*20
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(K))) = 91
	aV = aU
	aW = K
	goto M
O:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+83)))
	ai = base.B2i32(cx == 0)
	L = aZ
	goto P
Q:
	if ai != 0 {
		a8 = ai
		a9 = L
		goto aj
	}
	cz = base.B2i32(d == 0)
	if d == 0 {
		x = cz
		y = L
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(L)+552))
	if a0 != 0 {
		x = a0
		y = L
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	at = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		x = a1
		y = at
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(i)+380))
	if uint32(cA) <= uint32(d) {
		goto aR
	}
	cB = *(*int32)(unsafe.Add(a, uint32(i)+372))
	if uint32(cB) <= uint32(d) {
		goto aS
	}
	cC = *(*int32)(unsafe.Add(a, uint32(i)+376))
	if !(uint32(d) < uint32(cC)) {
		a3 = *(*int32)(unsafe.Add(a, uint32(i)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = a3
		*(*int32)(unsafe.Add(a, uint32(i)+360)) = d
		x = a3
		y = i
		goto b
	}
aR:
	cD = *(*int32)(unsafe.Add(a, uint32(i)+552))
	S = base.B2i32(cD == 0)
	E = i
	goto R
aS:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	*(*int32)(unsafe.Add(a, uint32(i)+368)) = d
	x = a2
	y = i
	goto b
S:
	a4 = cE
	goto T
U:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(h == 4) != 0 {
		goto aT
	}
aU:
	cH = m.G1
	if cH == 0 {
		x = S
		y = E
		goto b
	}
	goto V
aT:
	m.StepsLeft = c - 1
	Fn2242(m, E, d)
	a = m.M
	c = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		l = S
		n = E
		o = b
		p = d
		q = D
		r = v
		s = e
		t = w
		u = 4
		goto a
	}
	goto aU
W:
	cJ = *(*int32)(unsafe.Add(a, _consts[16]))
	aj = base.B2i32(cJ == 0)
	goto X
Y:
	if aj != 0 {
		a7 = aj
		al = E
		goto ae
	}
	cL = *(*int32)(unsafe.Add(a, _consts[17]))
	ak = cL
	goto Z
aa:
	m.StepsLeft = c - 1
	cN = m.T0[ak].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		l = ak
		n = E
		o = b
		p = d
		q = D
		r = v
		s = e
		t = w
		u = 5
		goto a
	}
	au = cN
	goto ab
ac:
	cQ = 28480488
	cR = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = cR - au
	cS = 28480524
	cT = *(*int32)(unsafe.Add(a, _consts[19]))
	a5 = cT - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = a5
	a6 = a5
	goto ad
af:
	cV = *(*int32)(unsafe.Add(a, _consts[20]))
	T = cV
	goto ag
ah:
	m.StepsLeft = c - 1
	m.T0[T].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		l = T
		n = al
		o = b
		p = d
		q = D
		r = v
		s = e
		t = w
		u = 6
		goto a
	}
	goto ai
ak:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	av = c0 + c1*20
	*(*int32)(unsafe.Add(a, uint32(av-4))) = d
	ba = av - 19
	c2 = 247
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(c2)
	bb = ba
	bc = av
	goto al
am:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	U = base.B2i32(aw < c4)
	z = aw + 1
	V = aw
	goto an
ao:
	bd = c5
	goto ap
aq:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(h == 7) != 0 {
		goto aV
	}
	ax = U
aW:
	c9 = m.G1
	if c9 == 0 {
		bi = ax
		bj = V
		goto au
	}
	be = ax
	goto ar
aV:
	m.StepsLeft = c - 1
	c7 = Fn2482(m, b, 14, z, H, z)
	a = m.M
	c = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		l = U
		n = z
		o = b
		p = d
		q = V
		r = v
		s = e
		t = w
		u = 7
		goto a
	}
	ax = c7
	goto aW
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	bf = *(*int32)(unsafe.Add(a, uint32(b)+104))
	N = bf + V*20
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(N))) = 14
	bg = bf
	bh = N
	goto at
av:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	W = base.B2i32(bk < dc)
	X = bk
	Y = e - 1
	goto aw
ax:
	bl = dd
	goto ay
az:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(h == 8) != 0 {
		goto aX
	}
	bm = W
aY:
	dh = m.G1
	if dh == 0 {
		goto aZ
	}
	bn = bm
	goto aA
aX:
	m.StepsLeft = c - 1
	df = Fn2482(m, b, 81, F, G, Y)
	a = m.M
	c = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		l = W
		n = X
		o = b
		p = d
		q = Y
		r = v
		s = e
		t = w
		u = 8
		goto a
	}
	bm = df
	goto aY
aZ:
	m.StepsLeft = c
	return
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X + 1
	dj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Z = dj + X*20
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(Z))) = 81
	m.StepsLeft = c
	return
aD:
	am = bo
	bv = ay
	goto aE
aF:
	bw = dk
	goto aG
aH:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(h == 9) != 0 {
		goto a0
	}
a1:
	dq = m.G1
	if dq == 0 {
		goto a2
	}
	goto aI
a0:
	bx = 9
	by = 0
	m.StepsLeft = c - 1
	do = Fn2482(m, b, bx, by, H, by)
	a = m.M
	c = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		l = ay
		n = am
		o = b
		p = bp
		q = bq
		r = br
		s = bs
		t = bt
		u = bx
		goto a
	}
	goto a1
a2:
	m.StepsLeft = c
	return
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am + 1
	ds = *(*int32)(unsafe.Add(a, uint32(b)+104))
	an = ds + am*20
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(an))) = 9
	goto aK
}
func Fn3472(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, dg, dh, di, dj, dk, d, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, i, e, G, bL, bM, au, bN, U, H, a6, l, n, dx int32
	var dy, dz, dA, dB, dC, dD, o, dE, bO, a7, bP, av, a8, V, dF, bQ int32
	var dG, dH, bR, a9, dI, bS, bT, dJ, dK, bU, bV, f, dL, bW, bX, q int32
	var ba, p, dM, dN, dO, bY, dP, bZ, b0, bb, bc, bd, dQ, dR, dS, dT int32
	var dU, dV, b1, dW, dX, aw, ax, dY, dZ, d0, d1, d2, d3, d4, d5, b2 int32
	var d6, d7, b3, d8, d9, ea, eb, ec, ed, ee, ef, b4, eg, eh, ei, be int32
	var b5, ej, b6, ak, c, ek, ay, el, bf, b7, b8, J, az, bg, em, b9 int32
	var en, eo, ca, bh, ep, cb, eq, er, cc, cd, h, es, bi, bj, ce, cf int32
	var cg, et, ch, bk, ci, cj, aA, bl, ck, eu, K, W, X, L, ev, ew int32
	var cl, ex, ey, cm, ez, Y, eA, eB, eC, N, eD, cn, eE, co, eF, eG int32
	var eH, eI, eJ, cp, eK, eL, Z, bm, eM, eN, eO, eP, eQ, eR, eS, bn int32
	var eT, eU, cq, eV, al, cr, cs, eW, ct, eX, eY, eZ, e0, e1, bo, e2 int32
	var cu, e3, j, bp, e4, e5, e6, e7, cv, e8, cw, bq, e9, cx, fa, fb int32
	var cy, cz, am, fc, cA, cB, cC, cD, fd, fe, ff, fg, fh, fi, cE, fj int32
	var fk, fl, fm, fn, fo, fp, cF, aa, br, bs, fq, cG, bt, fr, an, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, ab, cQ, aB, cR, aC, aD, r, O int32
	var P, fs, ft, cS, aE, aF, bu, aG, bv, Q, fu, bw, bx, cT, fv, fw int32
	var cU, by, cV, cW, cX, cY, bz, cZ, bA, bB, c0, aH, I, aI, aJ, R int32
	var bC, ao, aK, aL, c1, bD, ac, ap, fx, bE, bF, c2, fy, fz, c3, bG int32
	var c4, c5, bH, c6, c7, c8, bI, ad, ae, af, ag, ah, ai, aj, fA, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, fB, fC, aU, fD, fE, fF, bJ, fG, fH int32
	var fI, fJ, fK, c9, da, db, bK, fL, fM, aV, fN, fO, aq, aW, aX, aY int32
	var aZ, ar, a0, a1, a2, as, a3, a4, fP, dc, fQ, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, fR, fS, fT, fU, fV, fW, g, fX int32
	var fY, fZ int32
	var f0, dd, de, S, df, f1, T, at, a5, F int64
	_, _ = fH, fJ
	k = 0
	dg = m.G1
	if dg == 2 {
		goto j
	}
	i = l0
	e = l1
	G = l2
	bL = k
	bM = k
	au = k
	bN = k
	U = k
	H = k
	a6 = k
	l = k
	n = k
	dd = 0
k:
	dx = m.G1
	if dx == 2 {
		goto l
	}
	o = k
m:
	dE = m.G1
	if dE == 0 {
		goto n
	}
	av = bL
	a8 = bM
	V = bN
	S = dd
o:
	dF = m.G1
	if dF == 0 {
		goto p
	}
	a9 = a8
q:
	dI = m.G1
	bS = 0
	if base.B2i32(dI == bS)|base.B2i32(o == bS) != 0 {
		goto r
	}
	bU = a6
s:
	bV = a9
	f = bU
t:
	dL = m.G1
	if dL == 0 {
		goto u
	}
	q = av
	ba = bV
	p = V
v:
	dM = m.G1
	if dM == 0 {
		goto w
	}
	bc = ba
	bd = au
x:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(o == 1) != 0 {
		goto y
	}
	b6 = bc
z:
	ak = bd
	c = b6
d:
	ek = m.G1
	if ek != 0 {
		goto A
	}
	ay = base.B2i32(e != 1)
B:
	el = m.G1
	if el == 0 {
		goto C
	}
	J = G
	az = q
	bg = ay
D:
	em = m.G1
	if em == 0 {
		goto E
	}
	bh = bg
F:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(o == 2) != 0 {
		goto G
	}
	cc = U
H:
	cd = bh
	h = cc
I:
	es = m.G1
	if es == 0 {
		goto J
	}
	K = J
	W = az
	X = cd
	L = p
	T = S
K:
	ev = m.G1
	if ev == 0 {
		goto L
	}
M:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(o == 3) != 0 {
		goto N
	}
	cm = i
O:
	ez = m.G1
	if ez == 0 {
		goto P
	}
	Y = cm
Q:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(o == 4) != 0 {
		goto R
	}
	N = H
S:
	eD = m.G1
	if N != 0 {
		goto T
	}
	cn = 1
U:
	if cn != 0 {
		goto V
	}
W:
	fo = m.G1
	if fo == 0 {
		goto X
	}
	cK = K
	cL = W
	cM = X
	cN = h
	cO = l
	cP = n
Y:
	ab = Y
	cQ = cK
	aB = cL
	cR = cM
	aC = L
	aD = cN
	r = N
	O = cO
	P = cP
	at = T
Z:
	fs = m.G1
	if fs == 0 {
		goto aa
	}
	aM = e
	aN = cQ
	aO = aB
	aP = c
	aQ = cR
	aR = aC
	aS = aD
	aT = f
ab:
	fB = m.G1
	if fB == 0 {
		goto ac
	}
	aU = aM
ad:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(o == 6) != 0 {
		goto ae
	}
	bJ = aN
af:
	fG = m.G1
	if fG == 0 {
		goto ag
	}
	da = aU
ah:
	db = da
	bK = bJ
ai:
	fL = m.G1
	if fL == 0 {
		goto aj
	}
	aV = db
ak:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(o == 7) != 0 {
		goto al
	}
am:
	aq = ab
	aW = aV
	aX = bK
	aY = aO
	aZ = aP
	ar = aQ
	a0 = aR
	a1 = aS
	a2 = r
	as = aT
	a3 = O
	a4 = P
	a5 = at
f:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(o == 8) != 0 {
		goto an
	}
b:
	m.StepsLeft = b
	return
j:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 56
	dk = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	dm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	do = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ds = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dt = *(*int32)(unsafe.Add(a, uint32(d)+36))
	du = *(*int32)(unsafe.Add(a, uint32(d)+40))
	dv = *(*int32)(unsafe.Add(a, uint32(d)+44))
	f0 = *(*int64)(unsafe.Add(a, uint32(d)+48))
	dw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = dl
	e = dw
	G = dm
	bL = dn
	bM = do
	au = dp
	bN = dq
	U = dr
	H = ds
	a6 = dt
	l = du
	n = dv
	dd = f0
	goto k
a:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = E
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = D
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = F
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 56
	m.StepsLeft = b
	return
l:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	o = dD
	goto m
n:
	bO = *(*int32)(unsafe.Add(a, uint32(G)))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(bO)+16)))
	de = int64(1) << (uint(base.I64_extend_i32_u(a7)) % 64) & -6148914691236517206
	if de != 0 {
		goto b
	}
	bP = 514
	av = a7
	a8 = base.B2i32(a7&bP != bP)
	V = bO
	S = de
	goto o
p:
	if a8 != 0 {
		goto ao
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(V)+18)))
	dG = base.B2i32(bQ != 1)
	if bQ == 1 {
		dH = *(*int32)(unsafe.Add(a, uint32(V)+8))
		bV = dG
		f = dH
		goto t
	}
ao:
	bR = av & 1
	if bR != 0 {
		goto b
	}
	a9 = bR
	goto q
r:
	bT = 1
	m.StepsLeft = b - 1
	dJ = Fn2260(m, V, bT)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == bT {
		s = i
		t = e
		u = G
		v = av
		w = a9
		x = au
		y = V
		z = U
		A = H
		B = a6
		C = l
		D = n
		F = S
		E = 0
		goto a
	}
	bU = dJ
	goto s
u:
	if f == 0 {
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(G)))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(bW)+16)))
	q = bW
	ba = base.B2i32(bX&2 == 0)
	p = bX
	goto v
w:
	if ba != 0 {
		goto ap
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+18)))
	if dN == 1 {
		dO = *(*int32)(unsafe.Add(a, uint32(q)+12))
		ak = au
		c = dO
		goto d
	}
ap:
	if p&16 != 0 {
		goto aq
	}
	b0 = 0
	bb = p & 1
	if bb != 0 {
		ak = bb
		c = b0
		goto d
	}
	bc = b0
	bd = bb
	goto x
aq:
	bY = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dP = base.B2i32(p&1024 == 0)
	if p&1024 == 0 {
		ak = dP
		c = bY
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = bZ
	c = bY + bZ
	goto d
y:
	dR = m.G1
	if dR == 2 {
		goto ar
	}
	aw = q
	ax = 1
as:
	dY = m.G1
	dZ = m.G1
	if dZ == 2 {
		goto at
	}
	b2 = 0
au:
	if base.B2i32(dY == 0)|base.B2i32(b2 == 0) != 0 {
		goto av
	}
	b3 = ax
aw:
	d8 = m.G1
	if d8 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b5 = 1
	ej = m.G1
	if ej == b5 {
		s = i
		t = e
		u = G
		v = q
		w = bc
		x = bd
		y = p
		z = U
		A = H
		B = f
		C = l
		D = n
		F = S
		E = b5
		goto a
	}
	b6 = be
	goto z
ar:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 8
	dV = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(b1)))
	dX = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	aw = dW
	ax = dX
	goto as
ay:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = 0
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aw
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = ax
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 8
	be = 0
	goto g
at:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	b2 = d5
	goto au
av:
	m.StepsLeft = b - 1
	d6 = Fn2260(m, aw, ax)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		goto ay
	}
	b3 = d6
	goto aw
ax:
	if b3 != 0 {
		d9 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
		be = d9
		goto g
	}
	be = 0
	goto g
A:
	ay = ak
	goto B
C:
	if ay == 0 {
		goto az
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if bf == 0 {
		goto b
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(bf)+16)))
	b8 = 514
	J = bf
	az = b7
	bg = base.B2i32(b7&b8 != b8)
	goto D
az:
	ab = i
	cQ = G
	aB = q
	cR = ay
	aC = p
	aD = U
	r = 27730612
	O = 1
	P = 27730608
	at = S
	goto Z
E:
	if bg != 0 {
		goto aA
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+18)))
	en = base.B2i32(b9 != 1)
	if b9 == 1 {
		eo = *(*int32)(unsafe.Add(a, uint32(J)+8))
		cd = en
		h = eo
		goto I
	}
aA:
	ca = az & 1
	if ca != 0 {
		goto b
	}
	bh = ca
	goto F
G:
	cb = 1
	m.StepsLeft = b - 1
	eq = Fn2260(m, J, cb)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == cb {
		s = i
		t = e
		u = J
		v = az
		w = c
		x = bh
		y = p
		z = U
		A = H
		B = f
		C = l
		D = n
		F = S
		E = 2
		goto a
	}
	cc = eq
	goto H
J:
	if h == 0 {
		goto b
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bi == 0 {
		goto aB
	}
	bj = h
	ce = bi
	cf = 0
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ce&255) < 192 {
		goto aD
	}
	ch = bj
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = ch + 1
	ci = int32(*(*int8)(unsafe.Add(a, uint32(bk))))
	if ci < -64 {
		ch = bk
		goto aE
	}
	cj = bk
	aA = ci
aF:
	bl = cf + 1
	if aA&255 != 0 {
		bj = cj
		ce = aA
		cf = bl
		goto aC
	}
	df = base.I64_extend_i32_u(bl) << 3
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	eu = *(*int32)(unsafe.Add(a, uint32(ck)+20))
	f1 = int64(*(*int32)(unsafe.Add(a, uint32(eu)+128)))
	K = ck
	W = aA
	X = base.B2i32(df <= f1)
	L = bl
	T = df
	goto K
aB:
	aq = i
	aW = e
	aX = J
	aY = bi
	aZ = c
	ar = c
	a0 = p
	a1 = h
	a2 = H
	as = f
	a3 = l
	a4 = n
	a5 = S
	goto f
aD:
	cg = bj + 1
	et = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	cj = cg
	aA = et
	goto aF
L:
	if X != 0 {
		Y = i
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 18
	goto M
N:
	cl = 1
	m.StepsLeft = b - 1
	ex = Fn2315(m, K, 25252510, -1, cl, 0)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == cl {
		s = i
		t = e
		u = K
		v = W
		w = c
		x = X
		y = L
		z = h
		A = H
		B = f
		C = l
		D = n
		F = T
		E = 3
		goto a
	}
	cm = ex
	goto O
P:
	m.StepsLeft = b
	return
R:
	m.StepsLeft = b - 1
	eB = Fn2251(m, T)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		s = Y
		t = e
		u = K
		v = W
		w = c
		x = X
		y = L
		z = h
		A = H
		B = f
		C = l
		D = n
		F = T
		E = 4
		goto a
	}
	N = eB
	goto S
T:
	cn = eD
	goto U
V:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(o == 5) != 0 {
		goto aG
	}
aH:
	fn = m.G1
	if fn == 0 {
		goto aI
	}
	goto W
aG:
	co = 0
	eF = m.G1
	if eF == 2 {
		goto aJ
	}
	Z = Y
	bm = co
aK:
	eM = m.G1
	if eM == 2 {
		goto aL
	}
	bn = co
aM:
	eT = m.G1
	eU = m.G1
	if eU != 0 {
		goto aN
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+17)))
	al = cq
	cr = base.B2i32(eV&144 == 0)
aO:
	if cr != 0 {
		goto aP
	}
	cs = 1
aQ:
	if cs != 0 {
		goto aR
	}
aS:
	e0 = m.G1
	if e0 == 0 {
		goto aT
	}
aU:
	bo = al
aV:
	e2 = m.G1
	if e2 == 0 {
		goto aW
	}
	j = Z
	bp = bo
aX:
	e4 = m.G1
	if e4 == 0 {
		goto aY
	}
	bq = bp
aZ:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(bn == 1) != 0 {
		goto a0
	}
a1:
	fb = m.G1
	if fb == 0 {
		goto a2
	}
c:
	fm = m.G1
	if fm == 1 {
		s = Y
		t = e
		u = K
		v = W
		w = c
		x = X
		y = L
		z = h
		A = N
		B = f
		C = l
		D = n
		F = T
		E = 5
		goto a
	}
	goto aH
aJ:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 8
	eJ = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(cp)))
	eL = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	Z = eK
	bm = eL
	goto aK
h:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = cD
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cB
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = cC
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 8
	goto c
aL:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	bn = eS
	goto aM
aN:
	al = bm
	cr = bm
	goto aO
aP:
	cs = eT
	goto aQ
aR:
	eW = m.G1
	ct = 0
	if base.B2i32(eW == ct)|base.B2i32(bn == ct) != 0 {
		goto a3
	}
a4:
	eY = m.G1
	if eY == 0 {
		goto a5
	}
	goto aS
a3:
	m.StepsLeft = b - 1
	Fn2316(m, al)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		cB = Z
		cC = al
		cD = 0
		goto h
	}
	goto a4
a5:
	eZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	bo = eZ
	goto aV
aT:
	e1 = 1
	*(*uint16)(unsafe.Add(a, uint32(al)+16)) = uint16(e1)
	goto aU
aW:
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = 7
	cu = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+83)))
	j = cu
	bp = e3
	goto aX
aY:
	if bp != 0 {
		goto c
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+84)))
	if e5 != 0 {
		goto c
	}
	e6 = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+83)) = uint8(e6)
	e7 = *(*int32)(unsafe.Add(a, uint32(j)+220))
	if 0 < e7 {
		goto a6
	}
a7:
	cv = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+332)) = uint16(cv)
	e8 = *(*int32)(unsafe.Add(a, uint32(j)+328))
	*(*int32)(unsafe.Add(a, uint32(j)+328)) = e8 + 1
	cw = *(*int32)(unsafe.Add(a, uint32(j)+288))
	if cw == cv {
		goto c
	}
	bq = cw
	goto aZ
a6:
	*(*int32)(unsafe.Add(a, uint32(j)+320)) = 1
	goto a7
a0:
	m.StepsLeft = b - 1
	Fn2311(m, bq, 25167726, 0)
	a = m.M
	b = m.StepsLeft
	cx = 1
	fa = m.G1
	if fa == cx {
		cB = j
		cC = bq
		cD = cx
		goto h
	}
	goto a1
a2:
	cy = *(*int32)(unsafe.Add(a, uint32(j)+288))
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = 7
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+164))
	if cz == 0 {
		goto c
	}
	am = cz
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = 7
	fc = *(*int32)(unsafe.Add(a, uint32(am)+40))
	*(*int32)(unsafe.Add(a, uint32(am)+40)) = fc + 1
	cA = *(*int32)(unsafe.Add(a, uint32(am)+164))
	if cA != 0 {
		am = cA
		goto a8
	}
	goto c
aI:
	m.StepsLeft = b
	return
X:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if fp == 0 {
		goto a9
	}
	cF = N + L<<2
	aa = h
	br = 0
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = br << 2
	*(*int32)(unsafe.Add(a, uint32(N+bs))) = aa
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if uint32(fq) < 192 {
		goto bb
	}
	cG = aa
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = cG + 1
	fr = int32(*(*int8)(unsafe.Add(a, uint32(bt))))
	if fr < -64 {
		cG = bt
		goto bc
	}
	an = bt
bd:
	cH = bs + cF
	*(*int32)(unsafe.Add(a, uint32(cH))) = an - aa
	cI = br + 1
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if cJ != 0 {
		aa = an
		br = cI
		goto ba
	}
	cK = cJ
	cL = bs
	cM = cH
	cN = an
	cO = cI
	cP = cF
	goto Y
a9:
	aq = Y
	aW = e
	aX = K
	aY = W
	aZ = c
	ar = c
	a0 = L
	a1 = h
	a2 = N
	as = f
	a3 = l
	a4 = n
	a5 = T
	goto f
bb:
	an = aa + 1
	goto bd
aa:
	ft = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	if cS&1 == 0 {
		aH = aB
		I = c
		aI = aC
		aJ = aD
		R = f
		goto i
	}
	if c == 0 {
		aH = aB
		I = c
		aI = aC
		aJ = aD
		R = f
		goto i
	}
	aE = c
	aF = f
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = P
	aG = r
	bv = O
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(bu)))
	if uint32(Q) <= uint32(aE) {
		goto bg
	}
bh:
	cX = 4
	cY = aG + cX
	bz = bv - 1
	if bz != 0 {
		bu = bu + cX
		aG = cY
		bv = bz
		goto bf
	}
	aH = cY
	I = aE
	aI = bz
	aJ = Q
	R = aF
i:
	bC = cS & 2
	if bC == 0 {
		goto bi
	}
	if I == 0 {
		goto bj
	}
	ao = I
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = P
	aL = r
	c1 = ao
	bD = O
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aK)))
	if uint32(ac) <= uint32(ao) {
		goto bm
	}
	bH = c1
bn:
	c6 = 4
	c7 = aK + c6
	c8 = aL + c6
	bI = bD - 1
	if bI != 0 {
		aK = c7
		aL = c8
		c1 = bH
		bD = bI
		goto bl
	}
	ad = c7
	ae = c8
	af = bH
	ag = ao
	ah = bI
	ai = ac
	aj = R
e:
	if e == 1 {
		aq = ab
		aW = e
		aX = ad
		aY = ae
		aZ = af
		ar = ag
		a0 = ah
		a1 = ai
		a2 = r
		as = aj
		a3 = O
		a4 = P
		a5 = at
		goto f
	}
	fA = *(*int32)(unsafe.Add(a, _consts[16]))
	aM = base.B2i32(fA == 0)
	aN = ad
	aO = ae
	aP = af
	aQ = ag
	aR = ah
	aS = ai
	aT = aj
	goto ab
bo:
	ad = c0
	ae = aG
	af = bB
	ag = bA
	ah = bv
	ai = Q
	aj = cZ
	goto e
bp:
	cZ = Q + aF
	bA = 0
	bB = aE - Q
	c0 = base.B2i32(bB == bA)
	if c0 == bA {
		aE = bB
		aF = cZ
		goto be
	}
	goto bo
bg:
	fu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if Q != 0 {
		goto bq
	}
br:
	cW = 0
bs:
	if cW == 0 {
		goto bp
	}
	goto bh
bq:
	bw = aF
	bx = fu
	cT = Q
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	cU = fv - fw
	if cU != 0 {
		cW = cU
		goto bs
	}
	by = 1
	cV = cT - by
	if cV != 0 {
		bw = bw + by
		bx = bx + by
		cT = cV
		goto bt
	}
	goto br
bi:
	ad = bC
	ae = aH
	af = I
	ag = I
	ah = aI
	ai = aJ
	aj = R
	goto e
bj:
	ad = bC
	ae = aH
	af = I
	ag = I
	ah = aI
	ai = aJ
	aj = R
	goto e
bu:
	ad = aK
	ae = aL
	af = ap
	ag = 0
	ah = bD
	ai = ac
	aj = R
	goto e
bv:
	if ap != 0 {
		ao = ap
		goto bk
	}
	goto bu
bm:
	ap = ao - ac
	fx = *(*int32)(unsafe.Add(a, uint32(aL)))
	if ac != 0 {
		goto bw
	}
bx:
	c5 = 0
by:
	if c5 == 0 {
		goto bv
	}
	bH = ap
	goto bn
bw:
	bE = R + ap
	bF = fx
	c2 = ac
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	c3 = fy - fz
	if c3 != 0 {
		c5 = c3
		goto by
	}
	bG = 1
	c4 = c2 - bG
	if c4 != 0 {
		bE = bE + bG
		bF = bF + bG
		c2 = c4
		goto bz
	}
	goto bx
ac:
	if aM != 0 {
		db = aM
		bK = aN
		goto ai
	}
	fC = *(*int32)(unsafe.Add(a, _consts[17]))
	aU = fC
	goto ad
ae:
	m.StepsLeft = b - 1
	fE = m.T0[aU].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		s = ab
		t = aU
		u = aN
		v = aO
		w = aP
		x = aQ
		y = aR
		z = aS
		A = r
		B = aT
		C = O
		D = P
		F = at
		E = 6
		goto a
	}
	bJ = fE
	goto af
ag:
	fH = 28480488
	fI = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = fI - bJ
	fJ = 28480524
	fK = *(*int32)(unsafe.Add(a, _consts[19]))
	c9 = fK - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = c9
	da = c9
	goto ah
aj:
	fM = *(*int32)(unsafe.Add(a, _consts[20]))
	aV = fM
	goto ak
al:
	m.StepsLeft = b - 1
	m.T0[aV].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		s = ab
		t = aV
		u = bK
		v = aO
		w = aP
		x = aQ
		y = aR
		z = aS
		A = r
		B = aT
		C = O
		D = P
		F = at
		E = 7
		goto a
	}
	goto am
an:
	dc = 1
	m.StepsLeft = b - 1
	Fn2400(m, aq, as, ar, dc, -1)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == dc {
		s = aq
		t = aW
		u = aX
		v = aY
		w = aZ
		x = ar
		y = a0
		z = a1
		A = a2
		B = as
		C = a3
		D = a4
		F = a5
		E = 8
		goto a
	}
	goto b
	goto b
}
func Fn3528(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c8, c9, da, db, dc, y, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, d, ai, bt, bu, a3, a4, a5, a6, a7, a8, dn, do, dp, dq, dr int32
	var ds, dt, e, du, bv, av, aw, dv, bw, a9, dw, bx, dx, dy, by, dz int32
	var bz, ba, bA, dA, bB, bC, bb, aj, S, c, T, f, g, h, dB, dC int32
	var ax, dD, dE, bD, dF, bE, dG, bF, ak, ay, dH, bG, dI, dJ, dK, bH int32
	var bI, dL, bJ, az, U, dM, aA, bK, bL, bM, bN, i, D, bO, bP, dN int32
	var bQ, al, E, dO, bR, dP, dQ, dR, aB, dS, bS, bT, dT, bU, bV, bc int32
	var dU, V, N, O, W, dV, bW, aC, bd, dW, bX, bY, bZ, be, j, aD int32
	var dX, b0, aE, X, dY, aF, b1, b2, b3, b4, k, F, b5, b6, dZ, b7 int32
	var am, G, d0, b8, d1, d2, d3, aG, d4, b9, ca, d5, cb, cc, bf, d6 int32
	var Y, Z, P, H, d7, cd, aH, aa, d8, aI, ce, cf, cg, ch, l, I int32
	var ci, cj, d9, ck, an, J, ea, cl, eb, ec, ed, aJ, ee, cm, cn, ef int32
	var co, cp, bg, eg, ab, ac, B, C, eh, cq, ao, aK, ei, cr, ej, ek int32
	var el, cs, ct, em, cu, ap, aq, en, cv, eo, ep, eq, cw, bh, er, bi int32
	var cx, cy, aL, aM, aN, cz, es, cA, aO, K, et, cB, cC, cD, cE, ad int32
	var cF, cG, aP, cH, Q, ar, eu, cI, cJ, aQ, aR, n, ev, ew, ex, aS int32
	var ey, ez, eA, cK, eB, eC, cL, cM, ae, eD, aT, eE, R, eF, aU, cN int32
	var cO, cP, cQ, cR, L, as, cS, cT, eG, cU, at, au, eH, cV, eI, eJ int32
	var eK, aV, eL, cW, cX, eM, cY, cZ, bj, eN, aW, eO, eP, c0, aX, af int32
	var ag, ah, eQ, aY, eR, aZ, c1, a0, bk, eS, eT, eU, c2, bl, a1, eV int32
	var a2, c3, c4, c5, c6, bm, bn, bo, bp, bq, br, bs, eW, c7, o, p int32
	var q, r, s, t, u, v, w, x, eX, eY, eZ, e0, e1, e2, z, e3 int32
	var e4, e5 int32
	A = 0
	c8 = m.G1
	if c8 == 2 {
		goto j
	}
	d = l0
	ai = l1
	bt = A
	bu = A
	a3 = A
	a4 = A
	a5 = A
	a6 = A
	a7 = A
	a8 = A
k:
	dn = m.G1
	if dn == 2 {
		goto l
	}
	e = A
m:
	du = m.G1
	if du == 0 {
		goto n
	}
	av = bt
	aw = bu
o:
	dv = m.G1
	if aw != 0 {
		goto p
	}
	bw = 1
q:
	a9 = 0
	dw = m.G1
	if base.B2i32(dw == a9)|base.B2i32(e == a9) != 0 {
		goto r
	}
	bx = a9
s:
	if bx != 0 {
		goto t
	}
	by = av
u:
	dz = m.G1
	if dz == 0 {
		goto v
	}
	ba = ai
	bA = a4
w:
	dA = m.G1
	if ba != 0 {
		goto x
	}
	bB = 1
y:
	if bB != 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return
j:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 40
	dc = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(y)))
	de = *(*int32)(unsafe.Add(a, uint32(y)+8))
	df = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(y)+20))
	di = *(*int32)(unsafe.Add(a, uint32(y)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(y)+28))
	dk = *(*int32)(unsafe.Add(a, uint32(y)+32))
	dl = *(*int32)(unsafe.Add(a, uint32(y)+36))
	dm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = dd
	ai = dm
	bt = de
	bu = df
	a3 = dg
	a4 = dh
	a5 = di
	a6 = dj
	a7 = dk
	a8 = dl
	goto k
a:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = x
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = w
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 40
	m.StepsLeft = b
	return
l:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	e = dt
	goto m
n:
	bv = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	av = bv
	aw = base.B2i32(bv == 0)
	goto o
p:
	bw = dv
	goto q
r:
	bx = bw
	goto s
t:
	m.StepsLeft = b - 1
	dx = Fn2466(m, d, av)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		o = ai
		p = av
		q = aw
		r = a3
		s = a4
		t = a5
		u = a6
		v = a7
		w = a8
		x = 0
		goto a
	}
	by = dx
	goto u
v:
	bz = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	ba = base.B2i32(bz == 0)
	bA = bz
	goto w
x:
	bB = dA
	goto y
z:
	bC = ba
	bb = by
	aj = aw
	S = a3
	c = bA
	T = a5
	f = a6
	g = a7
	h = a8
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = m.G1
	if dB == 0 {
		goto C
	}
	ax = bC
D:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(e == 1) != 0 {
		goto E
	}
	bE = ax
F:
	dG = m.G1
	if dG == 0 {
		goto G
	}
	ak = bE
	ay = bb
H:
	dH = m.G1
	if ay != 0 {
		goto I
	}
	bG = 1
J:
	if bG != 0 {
		goto K
	}
	bI = ak
L:
	dL = m.G1
	if dL == 0 {
		goto M
	}
	az = bI
	U = ay
N:
	dM = m.G1
	if dM == 0 {
		goto O
	}
	bL = az
	bM = U
	bN = aj
P:
	i = bL
	D = bM
	bO = bN
	bP = S
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = m.G1
	if dN == 0 {
		goto R
	}
	al = bO
	E = bP
S:
	dO = m.G1
	if E != 0 {
		goto T
	}
	bR = 1
U:
	if bR != 0 {
		goto V
	}
	bT = al
W:
	dT = m.G1
	if dT == 0 {
		goto X
	}
	bV = bT
Y:
	bc = bV
Z:
	dU = m.G1
	if dU == 0 {
		goto aa
	}
	V = i
	N = D
	O = bc
	W = E
b:
	dV = m.G1
	if dV == 0 {
		goto ab
	}
	aC = V
	bd = W
ac:
	dW = m.G1
	if aC != 0 {
		goto ad
	}
	bX = 1
ae:
	if bX != 0 {
		goto af
	}
	cy = aC
	aL = N
	aM = O
	aN = bd
	cz = T
ag:
	es = m.G1
	if es == 0 {
		goto ah
	}
	aO = cy
	K = cz
ai:
	et = m.G1
	if et == 0 {
		goto aj
	}
	cD = aO
	cE = f
	ad = h
ak:
	cF = cD
	cG = aL
	aP = aM
	cH = aN
	Q = cE
	ar = g
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = m.G1
	if eu == 0 {
		goto am
	}
	aQ = cF
	aR = cG
	n = cH
an:
	ev = m.G1
	if ev == 0 {
		goto ao
	}
	aS = aQ
ap:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 8) != 0 {
		goto aq
	}
	cK = aS
ar:
	eB = m.G1
	if eB == 0 {
		goto as
	}
	cL = aR
at:
	cM = cK
	ae = cL
au:
	eD = m.G1
	if eD != 0 {
		goto av
	}
	aT = base.B2i32(ae&8 == 0)
aw:
	eE = m.G1
	if eE == 0 {
		goto ax
	}
	cO = aT
	cP = ae
	cQ = aP
	cR = ar
ay:
	L = cO
	as = cP
	cS = cQ
	cT = cR
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = m.G1
	if eG == 0 {
		goto aA
	}
	at = cS
	au = cT
aB:
	eH = m.G1
	cV = 0
	if au&base.B2i32(eH == cV) == cV {
		goto aC
	}
	cX = at
aD:
	eM = m.G1
	if eM == 0 {
		goto aE
	}
	cZ = cX
aF:
	bj = cZ
aG:
	eN = m.G1
	if eN == 0 {
		goto aH
	}
	aW = bj
e:
	eO = m.G1
	if eO == 0 {
		goto aI
	}
	c0 = as
aJ:
	aX = L
	af = c0
	ag = aW
	ah = au
f:
	eQ = m.G1
	if eQ != 0 {
		goto aK
	}
	aY = af & 2048
aL:
	eR = m.G1
	if eR == 0 {
		goto aM
	}
	a0 = aY
	bk = af
aN:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(e == 10) != 0 {
		goto aO
	}
	c2 = a0
aP:
	bl = c2
	a1 = bk
g:
	eV = m.G1
	if eV == 0 {
		goto aQ
	}
	c5 = bl
	c6 = Q
aR:
	bm = c5
	bn = a1
	bo = ag
	bp = n
	bq = c6
	br = ah
	bs = ad
h:
	eW = m.G1
	if eW == 0 {
		goto aS
	}
i:
	goto A
C:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = dC
	goto D
E:
	m.StepsLeft = b - 1
	dE = Fn2877(m, d, ax)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dF = m.G1
	if dF == bD {
		o = ax
		p = bb
		q = aj
		r = S
		s = c
		t = T
		u = f
		v = g
		w = h
		x = bD
		goto a
	}
	bE = dE
	goto F
G:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = bF
	ay = base.B2i32(bF == 0)
	goto H
I:
	bG = dH
	goto J
K:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(e == 2) != 0 {
		goto aT
	}
	bH = ak
aU:
	bI = bH
	goto L
aT:
	m.StepsLeft = b - 1
	dJ = Fn2466(m, d, ak)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		o = ak
		p = ay
		q = aj
		r = S
		s = c
		t = T
		u = f
		v = g
		w = h
		x = 2
		goto a
	}
	bH = dJ
	goto aU
M:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	az = base.B2i32(bJ == 0)
	U = bJ
	goto N
O:
	if az != 0 {
		V = az
		N = U
		O = aj
		W = S
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(U)))
	bK = base.B2i32(aA <= 0)
	if aA <= 0 {
		V = aA
		N = U
		O = bK
		W = S
		goto b
	}
	bL = aA
	bM = U + 8
	bN = bK
	goto P
R:
	bQ = *(*int32)(unsafe.Add(a, uint32(D)))
	al = bQ
	E = base.B2i32(bQ == 0)
	goto S
T:
	bR = dO
	goto U
V:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(e == 3) != 0 {
		goto aV
	}
	aB = al
aW:
	dS = m.G1
	if dS == 0 {
		goto aX
	}
	bT = aB
	goto W
aV:
	m.StepsLeft = b - 1
	dQ = Fn2466(m, d, al)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		o = i
		p = D
		q = al
		r = E
		s = c
		t = T
		u = f
		v = g
		w = h
		x = 3
		goto a
	}
	aB = dQ
	goto aW
aX:
	if aB != 0 {
		V = i
		N = D
		O = aB
		W = E
		goto b
	}
	bS = base.B2i32(1 < i)
	if 1 < i {
		bc = bS
		goto Z
	}
	V = i
	N = D
	O = bS
	W = E
	goto b
X:
	bU = base.B2i32(i < 2)
	if i < 2 {
		V = i
		N = D
		O = bU
		W = E
		goto b
	}
	bV = bU
	goto Y
aa:
	i = i - 1
	D = D + 16
	bO = bc
	bP = E
	goto Q
ab:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aC = base.B2i32(bW == 0)
	bd = bW
	goto ac
ad:
	bX = dW
	goto ae
af:
	bY = aC
	bZ = N
	be = O
	j = bd
	aD = T
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = m.G1
	if dX == 0 {
		goto aZ
	}
	aE = bY
	X = bZ
a0:
	dY = m.G1
	if dY == 0 {
		goto a1
	}
	b2 = aE
	b3 = X
	b4 = be
a2:
	k = b2
	F = b3
	b5 = b4
	b6 = aD
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = m.G1
	if dZ == 0 {
		goto a4
	}
	am = b5
	G = b6
a5:
	d0 = m.G1
	if G != 0 {
		goto a6
	}
	b8 = 1
a7:
	if b8 != 0 {
		goto a8
	}
	ca = am
a9:
	d5 = m.G1
	if d5 == 0 {
		goto ba
	}
	cc = ca
bb:
	bf = cc
bc:
	d6 = m.G1
	if d6 == 0 {
		goto bd
	}
	Y = k
	Z = F
	P = bf
	H = G
c:
	d7 = m.G1
	if d7 == 0 {
		goto be
	}
	aH = Y
	aa = Z
bf:
	d8 = m.G1
	if d8 == 0 {
		goto bg
	}
	cf = aH
	cg = aa
	ch = P
bh:
	l = cf
	I = cg
	ci = ch
	cj = H
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = m.G1
	if d9 == 0 {
		goto bj
	}
	an = ci
	J = cj
bk:
	ea = m.G1
	if J != 0 {
		goto bl
	}
	cl = 1
bm:
	if cl != 0 {
		goto bn
	}
	cn = an
bo:
	ef = m.G1
	if ef == 0 {
		goto bp
	}
	cp = cn
bq:
	bg = cp
br:
	eg = m.G1
	if eg == 0 {
		goto bs
	}
	ab = l
	ac = I
	B = bg
	C = J
d:
	eh = m.G1
	if eh == 0 {
		goto bt
	}
	ao = ab
	aK = ac
bu:
	ei = m.G1
	if aK != 0 {
		goto bv
	}
	cr = 1
bw:
	if cr != 0 {
		goto bx
	}
	ct = ao
by:
	em = m.G1
	if em == 0 {
		goto bz
	}
	ap = ct
	aq = aK
bA:
	en = m.G1
	if aq != 0 {
		goto bB
	}
	cv = 1
bC:
	if cv != 0 {
		goto bD
	}
	bh = ap
bE:
	er = m.G1
	if er == 0 {
		goto bF
	}
	cx = j
bG:
	cy = bh
	aL = aq
	aM = B
	aN = cx
	cz = C
	goto ag
aZ:
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	aE = base.B2i32(b0 == 0)
	X = b0
	goto a0
a1:
	if aE != 0 {
		Y = aE
		Z = X
		P = be
		H = aD
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(X)))
	b1 = base.B2i32(aF <= 0)
	if aF <= 0 {
		Y = aF
		Z = X
		P = b1
		H = aD
		goto c
	}
	b2 = aF
	b3 = X + 8
	b4 = b1
	goto a2
a4:
	b7 = *(*int32)(unsafe.Add(a, uint32(F)))
	am = b7
	G = base.B2i32(b7 == 0)
	goto a5
a6:
	b8 = d0
	goto a7
a8:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(e == 4) != 0 {
		goto bH
	}
	aG = am
bI:
	d4 = m.G1
	if d4 == 0 {
		goto bJ
	}
	ca = aG
	goto a9
bH:
	m.StepsLeft = b - 1
	d2 = Fn2466(m, d, am)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		o = k
		p = F
		q = am
		r = j
		s = c
		t = G
		u = f
		v = g
		w = h
		x = 4
		goto a
	}
	aG = d2
	goto bI
bJ:
	if aG != 0 {
		Y = k
		Z = F
		P = aG
		H = G
		goto c
	}
	b9 = base.B2i32(1 < k)
	if 1 < k {
		bf = b9
		goto bc
	}
	Y = k
	Z = F
	P = b9
	H = G
	goto c
ba:
	cb = base.B2i32(k < 2)
	if k < 2 {
		Y = k
		Z = F
		P = cb
		H = G
		goto c
	}
	cc = cb
	goto bb
bd:
	k = k - 1
	F = F + 16
	b5 = bf
	b6 = G
	goto a3
be:
	cd = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aH = base.B2i32(cd == 0)
	aa = cd
	goto bf
bg:
	if aH != 0 {
		ab = aH
		ac = aa
		B = P
		C = H
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	ce = base.B2i32(aI <= 0)
	if aI <= 0 {
		ab = aI
		ac = aa
		B = ce
		C = H
		goto d
	}
	cf = aI
	cg = aa + 8
	ch = ce
	goto bh
bj:
	ck = *(*int32)(unsafe.Add(a, uint32(I)))
	an = ck
	J = base.B2i32(ck == 0)
	goto bk
bl:
	cl = ea
	goto bm
bn:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(e == 5) != 0 {
		goto bK
	}
	aJ = an
bL:
	ee = m.G1
	if ee == 0 {
		goto bM
	}
	cn = aJ
	goto bo
bK:
	m.StepsLeft = b - 1
	ec = Fn2466(m, d, an)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		o = l
		p = I
		q = an
		r = j
		s = c
		t = J
		u = f
		v = g
		w = h
		x = 5
		goto a
	}
	aJ = ec
	goto bL
bM:
	if aJ != 0 {
		ab = l
		ac = I
		B = aJ
		C = J
		goto d
	}
	cm = base.B2i32(1 < l)
	if 1 < l {
		bg = cm
		goto br
	}
	ab = l
	ac = I
	B = cm
	C = J
	goto d
bp:
	co = base.B2i32(l < 2)
	if l < 2 {
		ab = l
		ac = I
		B = co
		C = J
		goto d
	}
	cp = co
	goto bq
bs:
	l = l - 1
	I = I + 16
	ci = bg
	cj = J
	goto bi
bt:
	cq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ao = cq
	aK = base.B2i32(cq == 0)
	goto bu
bv:
	cr = ei
	goto bw
bx:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(e == 6) != 0 {
		goto bN
	}
	cs = ao
bO:
	ct = cs
	goto by
bN:
	m.StepsLeft = b - 1
	ek = Fn2466(m, d, ao)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		o = ao
		p = aK
		q = B
		r = j
		s = c
		t = C
		u = f
		v = g
		w = h
		x = 6
		goto a
	}
	cs = ek
	goto bO
bz:
	cu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ap = cu
	aq = base.B2i32(cu == 0)
	goto bA
bB:
	cv = en
	goto bC
bD:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 7) != 0 {
		goto bP
	}
	cw = ap
bQ:
	bh = cw
	goto bE
bP:
	m.StepsLeft = b - 1
	ep = Fn2466(m, d, ap)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		o = ap
		p = aq
		q = B
		r = j
		s = c
		t = C
		u = f
		v = g
		w = h
		x = 7
		goto a
	}
	cw = ep
	goto bQ
bF:
	bi = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bi != 0 {
		bY = bh
		bZ = aq
		be = B
		j = bi
		aD = C
		goto aY
	}
	cx = bi
	goto bG
ah:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aO = base.B2i32(cA == 0)
	K = cA
	goto ai
aj:
	if aO != 0 {
		bm = aO
		bn = aL
		bo = aM
		bp = aN
		bq = f
		br = g
		bs = h
		goto h
	}
	cB = *(*int32)(unsafe.Add(a, uint32(K)))
	cC = base.B2i32(cB <= 0)
	if cB <= 0 {
		bm = cC
		bn = aL
		bo = aM
		bp = aN
		bq = f
		br = g
		bs = h
		goto h
	}
	cD = cC
	cE = 0
	ad = K + 8
	goto ak
am:
	cI = ad + Q*48
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(cI)+13)))
	aQ = base.B2i32(cJ&4 == 0)
	aR = cJ
	n = cI
	goto an
ao:
	if aQ != 0 {
		cM = aQ
		ae = aR
		goto au
	}
	ew = *(*int32)(unsafe.Add(a, uint32(n)+44))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	aS = ex
	goto ap
aq:
	m.StepsLeft = b - 1
	ez = Fn2877(m, d, aS)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		o = aS
		p = aR
		q = aP
		r = n
		s = c
		t = K
		u = Q
		v = ar
		w = ad
		x = 8
		goto a
	}
	cK = ez
	goto ar
as:
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(n)+13)))
	cL = eC
	goto at
av:
	aT = cM
	goto aw
ax:
	if aT != 0 {
		aX = aT
		af = ae
		ag = aP
		ah = ar
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+32))
	eF = base.B2i32(R == 0)
	if R == 0 {
		aX = eF
		af = ae
		ag = R
		ah = ar
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	cN = base.B2i32(aU <= 0)
	if aU <= 0 {
		aX = aU
		af = ae
		ag = R
		ah = cN
		goto f
	}
	cO = aU
	cP = R + 8
	cQ = R
	cR = cN
	goto ay
aA:
	cU = *(*int32)(unsafe.Add(a, uint32(as)))
	at = cU
	au = base.B2i32(cU == 0)
	goto aB
aC:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(e == 9) != 0 {
		goto bR
	}
	aV = at
bS:
	eL = m.G1
	if eL == 0 {
		goto bT
	}
	cX = aV
	goto aD
bR:
	m.StepsLeft = b - 1
	eJ = Fn2466(m, d, at)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		o = L
		p = as
		q = at
		r = n
		s = c
		t = K
		u = Q
		v = au
		w = ad
		x = 9
		goto a
	}
	aV = eJ
	goto bS
bT:
	if aV != 0 {
		aW = aV
		goto e
	}
	cW = base.B2i32(1 < L)
	if 1 < L {
		bj = cW
		goto aG
	}
	aW = cW
	goto e
aE:
	cY = base.B2i32(L < 2)
	if L < 2 {
		aW = cY
		goto e
	}
	cZ = cY
	goto aF
aH:
	L = L - 1
	as = as + 16
	cS = bj
	cT = au
	goto az
aI:
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(n)+13)))
	c0 = eP
	goto aJ
aK:
	aY = aX
	goto aL
aM:
	if aY != 0 {
		bl = aY
		a1 = af
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+40))
	c1 = base.B2i32(aZ == 0)
	if aZ == 0 {
		bl = aZ
		a1 = c1
		goto g
	}
	a0 = aZ
	bk = c1
	goto aN
aO:
	m.StepsLeft = b - 1
	eT = Fn2466(m, d, a0)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		o = a0
		p = bk
		q = ag
		r = n
		s = c
		t = K
		u = Q
		v = ah
		w = ad
		x = 10
		goto a
	}
	c2 = eT
	goto aP
aQ:
	a2 = Q + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(K)))
	c4 = base.B2i32(a2 < c3)
	if a2 < c3 {
		cF = c4
		cG = a1
		aP = ag
		cH = n
		Q = a2
		ar = ah
		goto al
	}
	c5 = c4
	c6 = a2
	goto aR
aS:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if c7 != 0 {
		bC = bm
		bb = bn
		aj = bo
		S = bp
		c = c7
		T = K
		f = bq
		g = br
		h = bs
		goto B
	}
	goto i
	goto i
}
func Fn3647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, cF, cG, cH, cI, cJ, w, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, a2, e, H, a3, I, bO, a4, a5, a6, a7, cU, cV, cW, cX, cY int32
	var cZ, c0, f, c1, c2, bP, aq, c, c3, c4, ar, c5, bQ, bR, c6, c7 int32
	var bS, c8, g, c9, d, u, da, db, X, O, P, dc, dd, J, Y, de int32
	var df, Q, dg, z, a8, bT, a9, D, R, i, as, dh, Z, bU, di, dj int32
	var bV, ba, bb, dk, bc, dl, dm, bW, aa, h, dn, bX, at, K, do, au int32
	var av, dp, bY, bZ, dq, bd, be, bf, bg, dr, b0, ds, dt, b1, aw, ax int32
	var v, du, dv, ay, az, E, dw, dx, dy, F, dz, dA, aA, b2, dB, b3 int32
	var dC, dD, dE, dF, ab, dG, b4, dH, aB, dI, dJ, dK, b5, bh, aC, dL int32
	var dM, ac, aD, ad, dN, dO, dP, aE, dQ, dR, dS, dT, dU, dV, aF, aG int32
	var aH, aI, aJ, aK, dW, dX, dY, b6, bi, ae, G, A, B, C, dZ, d0 int32
	var af, d1, t, d2, d3, aL, d4, aM, d5, b7, aN, d6, bj, S, b8, b9 int32
	var ca, cb, bk, cc, cd, ce, bl, cf, cg, d7, ag, ch, d8, aO, bm, d9 int32
	var ea, eb, aP, ec, ci, cj, ah, ai, L, ed, aQ, ee, bn, x, ef, ck int32
	var eg, aR, eh, aS, ei, cl, aT, ej, bo, T, cm, cn, co, cp, bp, cq int32
	var cr, cs, bq, ct, cu, ek, aj, cv, br, cw, ak, al, am, bs, el, em int32
	var en, an, eo, aU, aV, aW, ao, ep, eq, cx, bt, bu, bv, aX, er, cy int32
	var cz, es, et, cA, aY, U, bw, V, eu, bx, ev, aZ, W, ew, ex, a0 int32
	var ey, ez, eA, by, eB, eC, eD, eE, eF, cB, cC, cD, bz, eG, eH, a1 int32
	var eI, eJ, bA, bB, bC, ap, bD, bE, bF, eK, eL, eM, eN, j, k, l int32
	var n, o, p, q, r, s, eO, eP, eQ, eR, eS, eT, y, eU, eV, eW int32
	var eX, eY, bG, eZ, e0, bH, e1, e2, bI, e3, cE, e4, bJ int64
	var bK, bL, bM, bN float64
	_, _ = eC, eE
	N = 0
	cF = m.G1
	if cF == 2 {
		goto w
	}
	a2 = l0
	e = l1
	H = l2
	a3 = l3
	I = l4
	bO = N
	a4 = N
	a5 = N
	a6 = N
	a7 = N
x:
	cU = m.G1
	if cU == 2 {
		goto y
	}
	f = N
z:
	c1 = m.G1
	if c1 == 0 {
		goto A
	}
	aq = a3
	c = bO
B:
	c3 = m.G1
	if c3 == 0 {
		goto C
	}
	ar = a2
D:
	c5 = m.G1
	bQ = 0
	if base.B2i32(c5 == bQ)|base.B2i32(f == bQ) != 0 {
		goto E
	}
	bS = ar
F:
	c8 = m.G1
	if c8 == 0 {
		goto d
	}
	g = bS
G:
	c9 = m.G1
	if c9 == 0 {
		goto H
	}
	a9 = aq
	D = a4
	R = a5
	i = a6
	as = a7
I:
	dh = m.G1
	if dh == 0 {
		goto J
	}
	ba = a9
	bb = as
K:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 1) != 0 {
		goto L
	}
	bW = ba
M:
	aa = bW
	h = bb
i:
	dn = m.G1
	if dn == 0 {
		goto N
	}
	at = aa
	K = I
O:
	do = m.G1
	if do == 0 {
		goto P
	}
	bf = at
	bg = D
Q:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(f == 2) != 0 {
		goto R
	}
	b1 = R
S:
	aw = bf
	ax = bg
	v = b1
j:
	du = m.G1
	if du == 0 {
		goto T
	}
	ay = aw
	az = K
	E = ax
U:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 3) != 0 {
		goto V
	}
	F = az
W:
	dz = m.G1
	dA = m.G1
	if dA != 0 {
		goto X
	}
	aA = base.B2i32(F != 25)
Y:
	if aA != 0 {
		goto Z
	}
	b2 = 1
aa:
	if b2 != 0 {
		goto ab
	}
ac:
	dE = m.G1
	if dE == 0 {
		goto ad
	}
	ab = aA
ae:
	dG = m.G1
	if dG == 0 {
		goto af
	}
ag:
	dH = m.G1
	if dH == 0 {
		goto ah
	}
	aB = ab
ai:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(f == 5) != 0 {
		goto aj
	}
	b5 = F
ak:
	bh = aB
	aC = b5
al:
	dL = m.G1
	if dL == 0 {
		goto am
	}
	ac = bh
	aD = aC
	ad = E
an:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 6) != 0 {
		goto ao
	}
	aE = aD
ap:
	dQ = m.G1
	if dQ == 0 {
		goto aq
	}
	aF = g
	aG = ac
	aH = aE
	aI = ad
	aJ = v
	aK = i
ar:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(f == 7) != 0 {
		goto as
	}
	b6 = aH
at:
	bi = aF
	ae = aG
	G = b6
	A = aI
	B = aJ
	C = aK
n:
	dZ = m.G1
	if dZ == 0 {
		goto au
	}
	af = bi
av:
	d1 = m.G1
	if d1 == 0 {
		goto aw
	}
	aO = af
	bm = ae
ax:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(f == 8) != 0 {
		goto ay
	}
	aP = G
az:
	ec = m.G1
	if ec == 0 {
		goto aA
	}
	cj = aP
aB:
	ah = aO
	ai = bm
	L = cj
k:
	ed = m.G1
	if ed == 0 {
		goto aC
	}
	ak = ah
	al = e
	am = ai
	bs = L
aD:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(f == 9) != 0 {
		goto aE
	}
	an = bs
aF:
	eo = m.G1
	if eo == 0 {
		goto aG
	}
	aU = ak
	aV = al
	aW = am
	ao = an
o:
	ep = m.G1
	if ep == 0 {
		goto aH
	}
	cx = ao
aI:
	bt = aU
	bu = aV
	bv = aW
	aX = cx
aJ:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(f == 10) != 0 {
		goto aK
	}
aL:
	et = m.G1
	if et != 0 {
		goto aM
	}
	cA = 0
aN:
	aY = bt
	U = bu
	bw = bv
	V = cA
p:
	eu = m.G1
	if eu == 0 {
		goto aO
	}
	aZ = aY
	W = bw
aP:
	ew = m.G1
	if ew == 0 {
		goto aQ
	}
	a0 = aZ
aR:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(f == 11) != 0 {
		goto aS
	}
	by = U
aT:
	eB = m.G1
	if eB == 0 {
		goto aU
	}
	cC = a0
aV:
	cD = cC
	bz = by
aW:
	eG = m.G1
	if eG == 0 {
		goto aX
	}
	a1 = cD
aY:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(f == 12) != 0 {
		goto aZ
	}
a0:
	bA = a1
	bB = bz
	bC = W
	ap = V
	bD = A
	bE = B
	bF = C
q:
	eK = m.G1
	if eK|ap == 0 {
		goto d
	}
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 13) != 0 {
		goto a1
	}
d:
	eN = m.G1
	if eN == 0 {
		goto a2
	}
a3:
	m.StepsLeft = b
	return
w:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 40
	cJ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(w)))
	cL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(w)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+28))
	cR = *(*int32)(unsafe.Add(a, uint32(w)+32))
	cS = *(*int32)(unsafe.Add(a, uint32(w)+36))
	cT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a2 = cK
	e = cT
	H = cL
	a3 = cM
	I = cN
	bO = cO
	a4 = cP
	a5 = cQ
	a6 = cR
	a7 = cS
	goto x
a:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = s
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = r
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 40
	m.StepsLeft = b
	return
y:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	f = c0
	goto z
A:
	c2 = m.G0
	bP = c2 - 112
	m.G0 = bP
	aq = base.B2i32(a3 == 3)
	c = bP
	goto B
C:
	if aq != 0 {
		g = a2
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = 1
	c4 = *(*int32)(unsafe.Add(a, uint32(H)))
	ar = c4
	goto D
E:
	bR = 1
	m.StepsLeft = b - 1
	c6 = Fn2315(m, ar, 25364429, -1, bR, -1)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == bR {
		j = ar
		k = e
		l = aq
		n = I
		o = a4
		p = a5
		q = a6
		r = a7
		s = 0
		goto a
	}
	bS = c6
	goto F
H:
	d = *(*int32)(unsafe.Add(a, uint32(I)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if u&36 != 0 {
		goto a4
	}
	if u&8 != 0 {
		goto a5
	}
	if u&18 == 0 {
		goto a6
	}
	da = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if da == 0 {
		O = u
		P = u
		goto l
	}
	m.StepsLeft = b - 1
	eY = Fn2258(m, d)
	a = m.M
	b = m.StepsLeft
	db = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	bG = eY
	X = db
r:
	if bG < 0 {
		J = X
		goto c
	}
	O = X & 65535
	P = X
l:
	if O&36 != 0 {
		goto a7
	}
	if O&8 != 0 {
		goto a8
	}
	if O&18 == 0 {
		J = P
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dc == 0 {
		J = P
		goto c
	}
	m.StepsLeft = b - 1
	e0 = Fn2258(m, d)
	a = m.M
	b = m.StepsLeft
	bH = e0
s:
	if 2147483646 < bH {
		goto a9
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	J = dd
c:
	if J&36 != 0 {
		goto ba
	}
	Y = J & 65535
	if Y&8 != 0 {
		goto bb
	}
	if Y&18 == 0 {
		Q = Y
		goto m
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if de == 0 {
		Q = Y
		goto m
	}
	m.StepsLeft = b - 1
	e2 = Fn2258(m, d)
	a = m.M
	b = m.StepsLeft
	bI = e2
t:
	if bI < 0 {
		goto bc
	}
	df = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	Q = df
m:
	if Q&36 != 0 {
		goto bd
	}
	if Q&8 != 0 {
		goto be
	}
	cE = 0
	if Q&18 == 0 {
		bJ = cE
		goto u
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dg == 0 {
		bJ = cE
		goto u
	}
	m.StepsLeft = b - 1
	e4 = Fn2258(m, d)
	a = m.M
	b = m.StepsLeft
	bJ = e4
u:
	z = base.I32_wrap_i64(bJ)
b:
	a8 = 0
	base.MemoryFill(m, c+44, a8, int32(68))
	bT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a9 = a8
	D = bT
	R = 0
	i = z
	as = base.B2i32(bT == a8)
	goto I
a4:
	eX = *(*int64)(unsafe.Add(a, uint32(d)))
	bG = eX
	X = u
	goto r
a5:
	bK = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(bK, float64(-9.223372036854775e+18)) != 0 {
		goto bf
	}
	if base.F64_gt(bK, float64(9.223372036854775e+18)) != 0 {
		goto bg
	}
	bG = base.I64_trunc_sat_f64_s(bK)
	X = u
	goto r
bf:
	J = u
	goto c
bg:
	O = u
	P = u
	goto l
a6:
	O = u
	P = u
	goto l
a7:
	eZ = *(*int64)(unsafe.Add(a, uint32(d)))
	bH = eZ
	goto s
a8:
	bL = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(bL, float64(-9.223372036854775e+18)) != 0 {
		J = P
		goto c
	}
	if base.F64_gt(bL, float64(9.223372036854775e+18)) == 0 {
		bH = base.I64_trunc_sat_f64_s(bL)
		goto s
	}
	z = 2147483647
	goto b
a9:
	z = 2147483647
	goto b
ba:
	e1 = *(*int64)(unsafe.Add(a, uint32(d)))
	bI = e1
	goto t
bb:
	bM = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(bM, float64(-9.223372036854775e+18)) != 0 {
		goto bh
	}
	if base.F64_gt(bM, float64(9.223372036854775e+18)) != 0 {
		Q = Y
		goto m
	}
	bI = base.I64_trunc_sat_f64_s(bM)
	goto t
bh:
	z = -1
	goto b
bc:
	z = -1
	goto b
bd:
	e3 = *(*int64)(unsafe.Add(a, uint32(d)))
	z = base.I32_wrap_i64(e3)
	goto b
be:
	bN = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(bN, float64(-9.223372036854775e+18)) != 0 {
		goto bi
	}
	if base.F64_gt(bN, float64(9.223372036854775e+18)) != 0 {
		goto bj
	}
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bN))
	goto b
bi:
	z = 0
	goto b
bj:
	z = -1
	goto b
J:
	if as != 0 {
		aa = a9
		h = as
		goto i
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	bU = 514
	if Z&bU != bU {
		goto bk
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(D)+18)))
	if di == 1 {
		dj = *(*int32)(unsafe.Add(a, uint32(D)+8))
		aa = dj
		h = Z
		goto i
	}
bk:
	bV = 0
	if Z&1 != 0 {
		aa = bV
		h = Z
		goto i
	}
	ba = bV
	bb = Z
	goto K
L:
	bc = 1
	m.StepsLeft = b - 1
	dl = Fn2260(m, D, bc)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == bc {
		j = g
		k = e
		l = ba
		n = I
		o = D
		p = R
		q = i
		r = bb
		s = bc
		goto a
	}
	bW = dl
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aa
	bX = *(*int32)(unsafe.Add(a, uint32(I)+8))
	at = base.B2i32(bX == 0)
	K = bX
	goto O
P:
	if at != 0 {
		aw = at
		ax = D
		v = R
		goto j
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(K)+16)))
	av = 514
	dp = base.B2i32(au&av != av)
	if au&av != av {
		bd = dp
		goto v
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(K)+18)))
	bZ = base.B2i32(bY != 1)
	if bY != 1 {
		bd = bZ
		goto v
	}
	dq = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aw = au
	ax = bZ
	v = dq
	goto j
v:
	be = au & 1
	if be != 0 {
		aw = be
		ax = bd
		v = R
		goto j
	}
	bf = be
	bg = bd
	goto Q
R:
	b0 = 1
	m.StepsLeft = b - 1
	ds = Fn2260(m, K, b0)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == b0 {
		j = g
		k = e
		l = bf
		n = K
		o = bg
		p = R
		q = i
		r = h
		s = 2
		goto a
	}
	b1 = ds
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = v
	dv = *(*int32)(unsafe.Add(a, uint32(g)+44))
	ay = c + 60
	az = c - -64
	E = dv
	goto U
V:
	m.StepsLeft = b - 1
	dx = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, i, ay, az)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		j = g
		k = e
		l = ay
		n = az
		o = E
		p = v
		q = i
		r = h
		s = 3
		goto a
	}
	F = dx
	goto W
X:
	aA = ay
	goto Y
Z:
	b2 = dz
	goto aa
ab:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(f == 4) != 0 {
		goto bl
	}
bm:
	dD = m.G1
	if dD == 0 {
		goto d
	}
	goto ac
bl:
	b3 = 1
	m.StepsLeft = b - 1
	Fn2400(m, H, 25404065, -1, b3, 0)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == b3 {
		j = g
		k = e
		l = aA
		n = F
		o = E
		p = v
		q = i
		r = h
		s = 4
		goto a
	}
	goto bm
ad:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ab = base.B2i32(dF == 0)
	goto ae
af:
	if ab != 0 {
		bA = g
		bB = e
		bC = ab
		ap = F
		bD = E
		bE = v
		bF = i
		goto q
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b4
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b4
	goto ag
ah:
	if F != 0 {
		bh = ab
		aC = F
		goto al
	}
	aB = c + 68
	goto ai
aj:
	m.StepsLeft = b - 1
	dJ = Fn3884(m, g, e, i, aB)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		j = g
		k = e
		l = aB
		n = F
		o = E
		p = v
		q = i
		r = h
		s = 5
		goto a
	}
	b5 = dJ
	goto ak
am:
	if aC != 0 {
		bi = g
		ae = bh
		G = aC
		A = E
		B = v
		C = i
		goto n
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g)+88))
	ac = c + 40
	aD = c + 36
	ad = dM
	goto an
ao:
	m.StepsLeft = b - 1
	dO = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, i, ac, aD)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		j = g
		k = e
		l = ac
		n = aD
		o = ad
		p = v
		q = i
		r = h
		s = 6
		goto a
	}
	aE = dO
	goto ap
aq:
	if aE != 0 {
		bi = g
		ae = ac
		G = aE
		A = ad
		B = v
		C = i
		goto n
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dV = *(*int32)(unsafe.Add(a, uint32(g)+92))
	aF = dV
	aG = dR
	aH = dS
	aI = dT
	aJ = dU
	aK = c + 44
	goto ar
as:
	m.StepsLeft = b - 1
	dX = m.T0[aF].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, e, aG, aH, aI, aJ, aK, 1545)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		j = aF
		k = e
		l = aG
		n = aH
		o = aI
		p = aJ
		q = aK
		r = h
		s = 7
		goto a
	}
	b6 = dX
	goto at
au:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	af = base.B2i32(d0 == 0)
	goto av
aw:
	if af != 0 {
		ah = af
		ai = ae
		L = G
		goto k
	}
	if G != 0 {
		ah = af
		ai = ae
		L = G
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d2 = base.B2i32(t == 0)
	if t == 0 {
		ah = d2
		ai = t
		L = G
		goto k
	}
	if t&3 == 0 {
		S = t
		goto e
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if d3 == 0 {
		goto bn
	}
	aL = t + 1
	if aL&3 == 0 {
		S = aL
		goto e
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if d4 == 0 {
		ag = aL
		goto f
	}
	aM = t + 2
	if aM&3 == 0 {
		S = aM
		goto e
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if d5 == 0 {
		ag = aM
		goto f
	}
	b7 = 3
	aN = t + b7
	if aN&b7 == 0 {
		S = aN
		goto e
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if d6 == 0 {
		ag = aN
		goto f
	}
	bj = t + 4
	if bj&3 != 0 {
		ag = bj
		goto f
	}
	S = bj
e:
	b8 = S - 5
	b9 = S - 4
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = 4
	cb = b8 + ca
	bk = b9 + ca
	cc = *(*int32)(unsafe.Add(a, uint32(bk)))
	cd = -2139062144
	if (16843008-cc|cc)&cd == cd {
		b8 = cb
		b9 = bk
		goto bo
	}
	ce = cb
	bl = bk
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = 1
	cg = ce + cf
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if d7 != 0 {
		ce = cg
		bl = bl + cf
		goto bp
	}
	ag = cg
f:
	ch = ag - t
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ch
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d8
	aO = c + 16
	bm = t
	goto ax
bn:
	ch = 0
	goto bq
ay:
	m.StepsLeft = b - 1
	ea = Fn2272(m, 25200182, aO)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		j = aO
		k = e
		l = bm
		n = G
		o = A
		p = B
		q = C
		r = h
		s = 8
		goto a
	}
	aP = ea
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aP
	if aP != 0 {
		goto br
	}
	ci = 7
bs:
	cj = ci
	goto aB
br:
	ci = 0
	goto bs
aC:
	if L != 0 {
		aU = ah
		aV = e
		aW = ai
		ao = L
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ee = base.B2i32(aQ == 0)
	if aQ == 0 {
		aU = ee
		aV = e
		aW = aQ
		ao = L
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+100))
	x = aQ + bn
	ef = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ck = ef - bn
	if ck < 0 {
		goto bt
	}
	br = ck
bu:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	ak = cw
	al = bn
	am = br
	bs = x
	goto aD
bt:
	if x&3 == 0 {
		T = x
		goto g
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if eg == 0 {
		goto bv
	}
	aR = x + 1
	if aR&3 == 0 {
		T = aR
		goto g
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if eh == 0 {
		aj = aR
		goto h
	}
	aS = x + 2
	if aS&3 == 0 {
		T = aS
		goto g
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if ei == 0 {
		aj = aS
		goto h
	}
	cl = 3
	aT = x + cl
	if aT&cl == 0 {
		T = aT
		goto g
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if ej == 0 {
		aj = aT
		goto h
	}
	bo = x + 4
	if bo&3 != 0 {
		aj = bo
		goto h
	}
	T = bo
g:
	cm = T - 5
	cn = T - 4
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = 4
	cp = cm + co
	bp = cn + co
	cq = *(*int32)(unsafe.Add(a, uint32(bp)))
	cr = -2139062144
	if (16843008-cq|cq)&cr == cr {
		cm = cp
		cn = bp
		goto bw
	}
	cs = cp
	bq = bp
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = 1
	cu = cs + ct
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if ek != 0 {
		cs = cu
		bq = bq + ct
		goto bx
	}
	aj = cu
h:
	cv = aj - x
by:
	br = cv
	goto bu
bv:
	cv = 0
	goto by
aE:
	m.StepsLeft = b - 1
	em = Fn2272(m, 25200182, c)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		j = ak
		k = al
		l = am
		n = bs
		o = A
		p = B
		q = C
		r = h
		s = 9
		goto a
	}
	an = em
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = an
	if an != 0 {
		bt = ak
		bu = al
		bv = am
		aX = an
		goto aJ
	}
	aY = ak
	U = al
	bw = am
	V = 7
	goto p
aH:
	if ao != 0 {
		aY = aU
		U = aV
		bw = aW
		V = ao
		goto p
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cx = eq
	goto aI
aK:
	cy = -1
	cz = 1
	m.StepsLeft = b - 1
	Fn2400(m, H, aX, cy, cz, cy)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == cz {
		j = bt
		k = bu
		l = bv
		n = aX
		o = A
		p = B
		q = C
		r = h
		s = 10
		goto a
	}
	goto aL
aM:
	cA = aX
	goto aN
aO:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if bx == 0 {
		bA = aY
		bB = U
		bC = bx
		ap = V
		bD = A
		bE = B
		bF = C
		goto q
	}
	ev = *(*int32)(unsafe.Add(a, _consts[16]))
	aZ = base.B2i32(ev == 0)
	W = bx
	goto aP
aQ:
	if aZ != 0 {
		cD = aZ
		bz = U
		goto aW
	}
	ex = *(*int32)(unsafe.Add(a, _consts[17]))
	a0 = ex
	goto aR
aS:
	m.StepsLeft = b - 1
	ez = m.T0[a0].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		j = a0
		k = U
		l = W
		n = V
		o = A
		p = B
		q = C
		r = h
		s = 11
		goto a
	}
	by = ez
	goto aT
aU:
	eC = 28480488
	eD = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = eD - by
	eE = 28480524
	eF = *(*int32)(unsafe.Add(a, _consts[19]))
	cB = eF - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = cB
	cC = cB
	goto aV
aX:
	eH = *(*int32)(unsafe.Add(a, _consts[20]))
	a1 = eH
	goto aY
aZ:
	m.StepsLeft = b - 1
	m.T0[a1].(func(*base.Module, int32))(m, W)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		j = a1
		k = bz
		l = W
		n = V
		o = A
		p = B
		q = C
		r = h
		s = 12
		goto a
	}
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn3886(m, H, ap)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		j = bA
		k = bB
		l = bC
		n = ap
		o = bD
		p = bE
		q = bF
		r = h
		s = 13
		goto a
	}
	goto d
a2:
	m.G0 = c + 112
	goto a3
}
func Fn3813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bM, bN, bO, bP, bQ, l, bR, bS, bT, bU, bV, bW, bX, bY, d int32
	var g, e, aP, H, n, C, aQ, bZ, b0, b1, b2, b3, b4, b5, o, b6 int32
	var b7, aR, b8, I, c, b9, aS, ca, aT, cb, cc, O, cd, ce, ag, cf int32
	var cg, P, ch, ci, Q, cj, ck, aU, cl, D, cm, cn, co, R, cp, cq int32
	var cr, r, cs, ct, S, cu, cv, cw, ah, cx, cy, ai, aj, cz, cA, cB int32
	var E, aV, aW, aX, T, ak, cC, cD, J, cE, cF, cG, U, cH, V, W int32
	var X, f, cI, aY, aZ, cJ, al, a0, s, cK, am, an, a1, cL, cM, a2 int32
	var ao, a3, a4, a5, a6, a7, ap, h, i, F, aq, ar, a8, as, at, au int32
	var a9, cN, cO, ba, av, bb, aw, bc, cP, cQ, bd, be, ax, bf, ay, az int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, aA, aB, br, bs, j int32
	var k, G, aC, aD, bt, aE, aF, aG, bu, cR, cS, bv, aH, bw, aI, bx int32
	var cT, cU, by, bz, aJ, bA, aK, aL, bB, cV, Y, bC, bD, cW, Z, aa int32
	var aM, ab, ac, ad, K, ae, cX, cY, af, cZ, c0, c1, aN, c2, c3, c4 int32
	var c5, c6, bE, bF, bG, bH, c7, c8, aO, c9, da, db, L, N, dc, t int32
	var u, v, w, x, y, z, A, B, dd, de, df, dg, dh, di, p, dj int32
	var dk, dl int32
	var bI, bJ, bK, bL int64
	_, _, _, _ = cy, cA, c3, c5
	q = 0
	bM = m.G1
	if bM == 2 {
		goto i
	}
	d = l0
	g = l1
	e = l2
	aP = q
	H = q
	n = q
	C = q
	aQ = q
j:
	bZ = m.G1
	if bZ == 2 {
		goto k
	}
	o = q
l:
	b6 = m.G1
	if b6 == 0 {
		goto m
	}
	I = aP
	c = aQ
n:
	b9 = m.G1
	if I != 0 {
		goto o
	}
	aS = 1
p:
	if aS == 0 {
		ag = I
		goto e
	}
	ca = m.G1
	aT = 0
	if base.B2i32(ca == aT)|base.B2i32(o == aT) != 0 {
		goto q
	}
	O = I
r:
	cd = m.G1
	if cd == 0 {
		goto s
	}
	ag = O
e:
	cf = m.G1
	if cf == 0 {
		goto t
	}
	P = ag
u:
	ch = m.G1
	if ch == 0 {
		goto v
	}
	Q = P
w:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
	D = H
y:
	cm = m.G1
	if cm == 0 {
		goto z
	}
	R = Q
A:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(o == 2) != 0 {
		goto B
	}
	r = C
C:
	cs = m.G1
	if cs == 0 {
		goto D
	}
	S = R
E:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(o == 3) != 0 {
		goto F
	}
	ah = S
G:
	cx = m.G1
	if cx == 0 {
		goto H
	}
	aX = ah
	T = D
	ak = r
I:
	cC = m.G1
	if cC == 0 {
		goto J
	}
	J = aX
K:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(o == 4) != 0 {
		goto L
	}
	U = ak
M:
	cH = m.G1
	if cH == 0 {
		goto N
	}
	V = J
	W = T
	X = n
	f = U
c:
	cI = m.G1
	if cI == 0 {
		goto O
	}
	Z = d
	aa = g
	aM = e
	ab = V
	ac = W
	ad = X
	K = f
	ae = c
P:
	cX = m.G1
	if cX == 0 {
		goto Q
	}
	af = aa
R:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(o == 5) != 0 {
		goto S
	}
	aN = ab
T:
	c2 = m.G1
	if c2 == 0 {
		goto U
	}
	bF = af
V:
	bG = bF
	bH = aN
W:
	c7 = m.G1
	if c7 == 0 {
		goto X
	}
	aO = bG
Y:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(o == 6) != 0 {
		goto Z
	}
aa:
	db = m.G1
	if db == 0 {
		goto ab
	}
ac:
	L = ac
	N = ae
b:
	dc = m.G1
	if dc == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 32
	bQ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	bS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = bR
	g = bY
	e = bS
	aP = bT
	H = bU
	n = bV
	C = bW
	aQ = bX
	goto j
a:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = B
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(p))) = t
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = A
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 32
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
	aR = b7 - 16
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[21]))
	I = b8
	c = aR
	goto n
o:
	aS = b9
	goto p
q:
	m.StepsLeft = b - 1
	cb = Fn2247(m)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		t = d
		u = g
		v = e
		w = I
		x = H
		y = n
		z = C
		A = c
		B = 0
		goto a
	}
	O = cb
	goto r
s:
	ce = base.B2i32(O == 0)
	if O == 0 {
		ag = ce
		goto e
	}
	L = 7
	N = c
	goto b
t:
	cg = *(*int32)(unsafe.Add(a, _consts[16]))
	P = base.B2i32(cg == 0)
	goto u
v:
	if P != 0 {
		aX = P
		T = H
		ak = C
		goto I
	}
	ci = *(*int32)(unsafe.Add(a, _consts[24]))
	Q = ci
	goto w
x:
	m.StepsLeft = b - 1
	ck = m.T0[Q].(func(*base.Module, int32) int32)(m, 128)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cl = m.G1
	if cl == aU {
		t = d
		u = g
		v = e
		w = Q
		x = H
		y = n
		z = C
		A = c
		B = aU
		goto a
	}
	D = ck
	goto y
z:
	cn = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(cn) <= 127 {
		goto ae
	}
af:
	bI = *(*int64)(unsafe.Add(a, _consts[26]))
	if bI <= 0 {
		goto d
	}
	bJ = base.I64_extend_i32_s(D)
	bK = int64(*(*uint32)(unsafe.Add(a, _consts[18])))
	if bI-bJ <= bK {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = 0
d:
	co = *(*int32)(unsafe.Add(a, _consts[28]))
	R = co
	goto A
ae:
	*(*int32)(unsafe.Add(a, _consts[25])) = 128
	goto af
ag:
	*(*int32)(unsafe.Add(a, _consts[27])) = 1
	bL = *(*int64)(unsafe.Add(a, _consts[29]))
	if bL == 0 {
		goto d
	}
	if bK < bL-bJ {
		goto d
	}
	L = 7
	N = c
	goto b
B:
	m.StepsLeft = b - 1
	cq = m.T0[R].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		t = d
		u = g
		v = e
		w = R
		x = D
		y = n
		z = C
		A = c
		B = 2
		goto a
	}
	r = cq
	goto C
D:
	if r != 0 {
		ct = *(*int32)(unsafe.Add(a, _consts[17]))
		S = ct
		goto E
	}
	L = 7
	N = c
	goto b
F:
	m.StepsLeft = b - 1
	cv = m.T0[S].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		t = d
		u = g
		v = e
		w = S
		x = D
		y = n
		z = r
		A = c
		B = 3
		goto a
	}
	ah = cv
	goto G
H:
	cy = 28480488
	ai = *(*int32)(unsafe.Add(a, _consts[18]))
	aj = ai + ah
	*(*int32)(unsafe.Add(a, _consts[18])) = aj
	cz = *(*int32)(unsafe.Add(a, _consts[30]))
	if uint32(cz) < uint32(aj) {
		goto ah
	}
ai:
	cA = 28480524
	cB = *(*int32)(unsafe.Add(a, _consts[19]))
	E = cB + 1
	*(*int32)(unsafe.Add(a, _consts[19])) = E
	aV = *(*int32)(unsafe.Add(a, _consts[31]))
	aW = base.B2i32(uint32(E) <= uint32(aV))
	if uint32(E) <= uint32(aV) {
		V = aW
		W = E
		X = ai
		f = r
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = E
	V = aW
	W = E
	X = ai
	f = r
	goto c
ah:
	*(*int32)(unsafe.Add(a, _consts[30])) = aj
	goto ai
J:
	cD = *(*int32)(unsafe.Add(a, _consts[28]))
	J = cD
	goto K
L:
	m.StepsLeft = b - 1
	cF = m.T0[J].(func(*base.Module, int32) int32)(m, 128)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		t = d
		u = g
		v = e
		w = J
		x = T
		y = n
		z = ak
		A = c
		B = 4
		goto a
	}
	U = cF
	goto M
N:
	if U != 0 {
		V = J
		W = T
		X = n
		f = U
		goto c
	}
	L = 7
	N = c
	goto b
O:
	aY = 0
	base.MemoryFill(m, f, aY, int32(128))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aY < aZ {
		goto aj
	}
ak:
	bq = 0
	aA = bq
	aB = bq
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(f+aB<<2)))
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bs
	if aA|br != 0 {
		goto am
	}
	Y = bs
an:
	bC = aB + 1
	if bC != 32 {
		aA = Y
		aB = bC
		goto al
	}
	bD = 0
	cW = *(*int32)(unsafe.Add(a, _consts[16]))
	Z = d
	aa = base.B2i32(cW == bD)
	aM = e
	ab = Y
	ac = bD
	ad = Y
	K = f
	ae = c
	goto P
aj:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	al = q
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(cJ+al<<2)))
	if a0 != 0 {
		goto ap
	}
aq:
	bp = al + 1
	if aZ != bp {
		al = bp
		goto ao
	}
	goto ak
ap:
	s = a0
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a5 != 0 {
		goto au
	}
	bm = s
	bn = f
av:
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm
f:
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	if bo != 0 {
		s = bo
		goto ar
	}
	goto aq
as:
	cK = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if cK < e {
		goto f
	}
	if e != 0 {
		goto aw
	}
ax:
	a4 = 0
ay:
	if a4 != 0 {
		goto f
	}
	goto at
aw:
	am = s + 40
	an = g
	a1 = e
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	a2 = cL - cM
	if a2 != 0 {
		a4 = a2
		goto ay
	}
	ao = 1
	a3 = a1 - ao
	if a3 != 0 {
		am = am + ao
		an = an + ao
		a1 = a3
		goto az
	}
	goto ax
au:
	a6 = s
	a7 = a5
	ap = 0
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	h = a6
	i = a7
	F = c + 8
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto aC
	}
	if i == 0 {
		goto aD
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a8 = 40
	if aq < ar {
		goto aE
	}
	as = ar
aF:
	if as != 0 {
		goto aG
	}
aH:
	aw = 0
aI:
	if aw != 0 {
		goto aJ
	}
	bc = aq - ar
aK:
	if 0 < bc {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = h
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bd = cQ
	be = i
	ax = h + 4
aM:
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	ay = bd
	az = be
	bg = ax
aN:
	if ay|az != 0 {
		h = ay
		i = az
		F = bg
		goto aB
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bi = 2
	*(*int32)(unsafe.Add(a, uint32(f+ap<<(uint(bi)%32)))) = 0
	bj = ap + 1
	bk = f + bj<<(uint(bi)%32)
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl != 0 {
		a6 = bh
		a7 = bl
		ap = bj
		goto aA
	}
	bm = bh
	bn = bk
	goto av
g:
	bf = 0
	ay = bf
	az = bf
	bg = F
	goto aN
aC:
	*(*int32)(unsafe.Add(a, uint32(F))) = i
	goto g
aD:
	*(*int32)(unsafe.Add(a, uint32(F))) = h
	goto g
aE:
	as = aq
	goto aF
aG:
	at = h + a8
	au = i + a8
	a9 = as
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	ba = cN - cO
	if ba != 0 {
		aw = ba
		goto aI
	}
	av = 1
	bb = a9 - av
	if bb != 0 {
		at = at + av
		au = au + av
		a9 = bb
		goto aO
	}
	goto aH
aJ:
	bc = aw
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(F))) = i
	cP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bd = h
	be = cP
	ax = i + 4
	goto aM
am:
	j = aA
	k = br
	G = c + 12
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto aQ
	}
	if k == 0 {
		goto aR
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bt = 40
	if aC < aD {
		goto aS
	}
	aE = aD
aT:
	if aE != 0 {
		goto aU
	}
aV:
	aI = 0
aW:
	if aI != 0 {
		goto aX
	}
	bx = aC - aD
aY:
	if 0 < bx {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = j
	cU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	by = cU
	bz = k
	aJ = j + 4
a0:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = by
	aL = bz
	bB = aJ
a1:
	if aK|aL != 0 {
		j = aK
		k = aL
		G = bB
		goto aP
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = cV
	goto an
h:
	bA = 0
	aK = bA
	aL = bA
	bB = G
	goto a1
aQ:
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	goto h
aR:
	*(*int32)(unsafe.Add(a, uint32(G))) = j
	goto h
aS:
	aE = aC
	goto aT
aU:
	aF = j + bt
	aG = k + bt
	bu = aE
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	bv = cR - cS
	if bv != 0 {
		aI = bv
		goto aW
	}
	aH = 1
	bw = bu - aH
	if bw != 0 {
		aF = aF + aH
		aG = aG + aH
		bu = bw
		goto a2
	}
	goto aV
aX:
	bx = aI
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	cT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	by = j
	bz = cT
	aJ = k + 4
	goto a0
Q:
	if aa != 0 {
		bG = aa
		bH = ab
		goto W
	}
	cY = *(*int32)(unsafe.Add(a, _consts[17]))
	af = cY
	goto R
S:
	m.StepsLeft = b - 1
	c0 = m.T0[af].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		t = Z
		u = af
		v = aM
		w = ab
		x = ac
		y = ad
		z = K
		A = ae
		B = 5
		goto a
	}
	aN = c0
	goto T
U:
	c3 = 28480488
	c4 = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = c4 - aN
	c5 = 28480524
	c6 = *(*int32)(unsafe.Add(a, _consts[19]))
	bE = c6 - 1
	*(*int32)(unsafe.Add(a, _consts[19])) = bE
	bF = bE
	goto V
X:
	c8 = *(*int32)(unsafe.Add(a, _consts[20]))
	aO = c8
	goto Y
Z:
	m.StepsLeft = b - 1
	m.T0[aO].(func(*base.Module, int32))(m, K)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		t = Z
		u = aO
		v = aM
		w = bH
		x = ac
		y = ad
		z = K
		A = ae
		B = 6
		goto a
	}
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = ad
	goto ac
ad:
	m.G0 = N + 16
	m.StepsLeft = b
	return L
}
func Fn3817(m *base.Module, l0 int32, l1 int32, l2 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ek, el, em, en, eo, e, ep, eq, er, es, et, eu, ev, ew, ex int32
	var ey, ez, eA, eB, aN, bH, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, eC, eD, eE, eF, eG, eH, eI, cI, eJ, eK, cJ, eL, bI, bJ, eM int32
	var cK, cL, h, d, cM, cN, cO, cP, g, o, i, U, V, p, cQ, cR int32
	var eN, cS, cT, eO, cU, cV, eP, cW, ac, ag, aO, l, q, r, eQ, eR int32
	var eS, eT, eU, aP, ap, eV, cX, eW, eX, eY, aQ, eZ, cY, bK, e0, cZ int32
	var e1, ah, ai, aq, e2, c0, e3, e4, c1, e5, aR, e6, c2, c3, e7, c4 int32
	var aS, e8, e9, fa, aT, fb, c5, c6, c7, fc, c8, bL, bM, fd, fe, ar int32
	var aU, c9, ff, bN, aV, da, bO, db, bP, dc, bQ, dd, de, df, dg, dh int32
	var c, di, bR, bS, bT, fg, dj, fh, s, N, bU, dk, dl, dm, bV, dn int32
	var as, do, aW, dp, bW, dq, dr, bX, aX, ds, dt, du, dv, dw, dx, fi int32
	var dy, O, P, Q, bY, dz, dA, dB, bZ, dC, at, dD, aY, dE, b0, dF int32
	var dG, b1, aZ, dH, dI, dJ, dK, dL, fj, dM, fk, dN, dO, dP, a0, b2 int32
	var R, W, X, fl, fm, dQ, fn, fo, aj, au, fp, dR, fq, fr, fs, a1 int32
	var ft, dS, b3, fu, fv, fw, ak, fx, fy, fz, dT, b4, a2, fA, fB, fC int32
	var dU, av, dV, a3, b5, a4, a5, fD, b6, a6, a7, a8, a9, ba, bb, fE int32
	var bc, b7, b8, dW, b9, ca, fF, Y, aw, ax, ad, ay, az, fG, fH, fI int32
	var fJ, fK, fL, Z, bd, be, bf, bg, bh, fM, cb, fN, dX, dY, dZ, bi int32
	var bj, al, d0, d1, am, bk, bl, bm, bn, aA, aB, aC, bo, fO, d2, d3 int32
	var an, bp, fP, fQ, fR, fS, fT, cc, cd, aD, d4, ce, aE, aF, cf, bq int32
	var cg, ch, ci, cj, ck, fU, br, fV, fW, fX, d5, fY, d6, fZ, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, f0, f1, f2, f3 int32
	var f4, f5, f, f6, f7, f8 int32
	var bs, f9, ga, gb, gc, gd, d7, d8, d9, ea, eb, ec, n, cl, j, cm int64
	var S, ed, ge, aa, T, aG, ee, cn, co, bt, gf, ae, bu, ef, ab, ao int64
	var cp, cq, bv, bw, bx, by, bz, bA, eg, cr, cs, gg, ct, aH, af, gh int64
	var aI, bB, bC, bD, aJ, eh, aK, ei, bE, gi, aL, aM, ej, bF, cu, cv int64
	var cw, bG, H, I, J, K, L int64
	k = 0
	bs = 0
	ek = m.G1
	if ek == 2 {
		goto g
	}
	aN = l0
	bH = l1
	d7 = l2
	cx = k
	cy = k
	cz = k
	d8 = bs
	cA = k
	cB = k
	d9 = bs
	ea = bs
	cC = k
	cD = k
	cE = k
	eb = bs
	cF = k
	cG = k
	cH = k
h:
	eC = m.G1
	if eC == 2 {
		goto i
	}
	cI = k
j:
	eJ = m.G1
	if eJ == 0 {
		goto k
	}
	bI = cx
	bJ = cC
l:
	eM = m.G1
	if eM == 0 {
		goto m
	}
	cK = cB
	ec = d9
	cL = cF
n:
	h = aN
	d = bH
	n = d7
	cM = bI
	cN = cy
	cO = cz
	cl = d8
	cP = cA
	g = cK
	o = cI
	j = ec
	cm = ea
	i = bJ
	U = cD
	V = cE
	S = eb
	p = cL
	cQ = cG
	cR = cH
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = m.G1
	if eN == 0 {
		goto p
	}
	ac = cM
	ag = cN
	aO = cO
	l = cP
	q = cQ
	r = cR
q:
	eQ = m.G1
	if eQ == 0 {
		goto r
	}
	aP = ac
	ap = aO
	aa = cl
	T = cm
s:
	eV = m.G1
	cX = 0
	if base.B2i32(eV == cX)|base.B2i32(o == cX) != 0 {
		goto t
	}
u:
	eX = m.G1
	if eX == 0 {
		goto v
	}
	aQ = aP
w:
	eZ = m.G1
	if eZ == 0 {
		goto x
	}
	ah = aQ
	ai = ag
	aq = ap
y:
	e2 = m.G1
	if aq != 0 {
		goto z
	}
	c0 = 1
A:
	if c0 != 0 {
		goto B
	}
	c3 = aq
C:
	e7 = m.G1
	if e7 == 0 {
		goto D
	}
	aS = c3
	aG = aa
E:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(o == 2) != 0 {
		goto F
	}
	aT = ah
G:
	fb = m.G1
	if aT != 0 {
		goto H
	}
	c5 = 1
I:
	if c5 == 0 {
		ar = aT
		aU = ai
		c9 = aS
		co = aG
		goto J
	}
	c6 = aT
	c7 = aS
	ee = aG
K:
	fc = m.G1
	if fc == 0 {
		goto L
	}
M:
	c8 = c6
	bL = ai
	bM = c7
	cn = ee
N:
	fd = m.G1
	if fd == 0 {
		goto O
	}
	ar = c8
	aU = bL
	c9 = bM
	co = cn
J:
	ff = m.G1
	if ff == 0 {
		goto P
	}
	dd = ar
	de = aU
	df = c9
	dg = U
	dh = V
Q:
	c = dd
	di = de
	bR = df
	bt = co
	bS = dg
	bT = dh
R:
	fg = m.G1
	if fg == 0 {
		goto S
	}
	a0 = di
	b2 = bR
	R = l
	W = bS
	X = bT
	ae = S
T:
	fl = m.G1
	if fl == 0 {
		goto U
	}
	aj = a0
	au = b2
	ab = bt
	ao = T
V:
	fp = m.G1
	if au != 0 {
		goto W
	}
	dR = 1
X:
	if dR != 0 {
		goto Y
	}
	b3 = au
Z:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(o == 4) != 0 {
		goto aa
	}
	ak = aj
ab:
	fx = m.G1
	if fx == 0 {
		goto ac
	}
	dT = b3
ad:
	b4 = ak
	a2 = dT
	cp = ab
	cq = ao
ae:
	fA = m.G1
	if fA == 0 {
		goto af
	}
	av = c
	dV = b4
	a3 = a2
	bv = cp
	b5 = R
	bw = cq
	a4 = W
	a5 = X
	bx = ae
ag:
	fD = m.G1
	if fD == 0 {
		goto ah
	}
	a6 = av
	a7 = dV
	a8 = a3
	by = bv
	a9 = b5
	bz = bw
	ba = a4
	bb = a5
	bA = bx
e:
	fE = m.G1
	if fE == 0 {
		goto ai
	}
	bc = a6
	b7 = a7
	b8 = a8
	eg = by
	dW = a9
	cr = bz
	b9 = ba
	ca = bb
	cs = bA
aj:
	fF = m.G1
	if fF == 0 {
		goto ak
	}
	Y = bc
	aw = b7
	ax = b8
	ct = eg
	ad = dW
	aH = cr
	ay = b9
	az = ca
	af = cs
f:
	fG = m.G1
	if fG == 0 {
		goto al
	}
	aI = ct
am:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(o == 5) != 0 {
		goto an
	}
ao:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(o == 6) != 0 {
		goto ap
	}
aq:
	fL = m.G1
	if fL == 0 {
		goto ar
	}
as:
	Z = Y
	bd = aw
	be = ax
	bB = aI
	bf = ad
	bC = aH
	bg = ay
	bh = az
	bD = af
d:
	fM = m.G1
	if fM != 0 {
		goto at
	}
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = cb
	fN = *(*int32)(unsafe.Add(a, uint32(Z)))
	dX = fN + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dX
	dY = dX
	dZ = cb
au:
	bi = h
	bj = d
	aJ = n
	al = Z
	d0 = dY
	d1 = be
	eh = bB
	am = g
	bk = o
	aK = j
	ei = bC
	bl = i
	bm = bg
	bn = bh
	bE = bD
	aA = p
	aB = q
	aC = r
	bo = dZ
av:
	fO = m.G1
	if fO == 0 {
		goto aw
	}
	an = d0
	bp = d1
	aL = eh
	aM = ei
ax:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(bk == 7) != 0 {
		goto ay
	}
az:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(bk == 8) != 0 {
		goto aA
	}
aB:
	fT = m.G1
	if fT != 0 {
		goto aC
	}
	ej = aJ
aD:
	cc = bi
	cd = bj
	bF = aJ
	aD = al
	d4 = an
	ce = bp
	aE = bo
	aF = am
	cf = bk
	cu = aK
	cv = aM
	bq = bl
	cg = bm
	ch = bn
	cw = bE
	ci = aA
	cj = aB
	ck = aC
	bG = ej
aE:
	fU = m.G1
	if fU != 0 {
		goto aF
	}
	br = aD + 16
aG:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(cf == 9) != 0 {
		goto aH
	}
aI:
	fX = m.G1
	if fX == 0 {
		goto aJ
	}
aK:
	d6 = bq
aL:
	fZ = m.G1
	if fZ == 0 {
		goto aM
	}
aN:
	m.StepsLeft = b
	return
g:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 92
	eo = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(e)))
	f9 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	er = *(*int32)(unsafe.Add(a, uint32(e)+20))
	es = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ga = *(*int64)(unsafe.Add(a, uint32(e)+28))
	et = *(*int32)(unsafe.Add(a, uint32(e)+36))
	eu = *(*int32)(unsafe.Add(a, uint32(e)+40))
	gb = *(*int64)(unsafe.Add(a, uint32(e)+44))
	gc = *(*int64)(unsafe.Add(a, uint32(e)+52))
	ev = *(*int32)(unsafe.Add(a, uint32(e)+60))
	ew = *(*int32)(unsafe.Add(a, uint32(e)+64))
	ex = *(*int32)(unsafe.Add(a, uint32(e)+68))
	gd = *(*int64)(unsafe.Add(a, uint32(e)+72))
	ey = *(*int32)(unsafe.Add(a, uint32(e)+80))
	ez = *(*int32)(unsafe.Add(a, uint32(e)+84))
	eA = *(*int32)(unsafe.Add(a, uint32(e)+88))
	eB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = ep
	bH = eB
	d7 = f9
	cx = eq
	cy = er
	cz = es
	d8 = ga
	cA = et
	cB = eu
	d9 = gb
	ea = gc
	cC = ev
	cD = ew
	cE = ex
	eb = gd
	cF = ey
	cG = ez
	cH = eA
	goto h
a:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = G
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(f)+44)) = J
	*(*int64)(unsafe.Add(a, uint32(f)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = C
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = F
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 92
	m.StepsLeft = b
	return
i:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	cI = eI
	goto j
k:
	eK = m.G0
	cJ = eK - 16
	m.G0 = cJ
	eL = *(*int32)(unsafe.Add(a, uint32(aN)+44))
	bI = eL
	bJ = cJ
	goto l
m:
	if bI != 0 {
		d6 = bJ
		goto aL
	}
	cK = aN + 44
	ec = 0
	cL = bH + 4
	goto n
p:
	cS = base.I32_wrap_i64(j)
	cT = cS << 5
	eO = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cU = cT + eO
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+20))
	eP = *(*int32)(unsafe.Add(a, uint32(h)))
	cW = *(*int32)(unsafe.Add(a, uint32(eP)+124))
	ac = cU
	ag = cS
	aO = base.B2i32(cV < cW)
	l = cT
	q = cV
	r = cW
	goto q
r:
	if aO != 0 {
		av = ac
		dV = ag
		a3 = aO
		bv = cl
		b5 = l
		bw = cm
		a4 = U
		a5 = V
		bx = S
		goto ag
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	eS = 1
	*(*uint8)(unsafe.Add(a, uint32(eR))) = uint8(eS)
	ed = int64(*(*int32)(unsafe.Add(a, uint32(ac))))
	ge = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	eT = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	eU = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	aP = eU
	ap = eT
	aa = ed + (j<<31 + ge<<37) + 68719476736
	T = ed
	goto s
t:
	m.StepsLeft = b - 1
	Fn3743(m, h, aa, ap, aP)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		t = h
		u = d
		H = n
		v = aP
		w = ag
		x = ap
		I = aa
		y = l
		z = g
		J = j
		K = T
		A = i
		B = U
		C = V
		L = S
		D = p
		E = q
		F = r
		G = 0
		goto a
	}
	goto u
v:
	eY = *(*int32)(unsafe.Add(a, uint32(h)+44))
	aQ = eY
	goto w
x:
	if aQ != 0 {
		c8 = aQ
		bL = ag
		bM = ap
		cn = aa
		goto N
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)+72))
	bK = ag + 2
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	cZ = base.B2i32(e0 <= bK)
	if cZ != 0 {
		e1 = *(*int32)(unsafe.Add(a, _consts[21]))
		ah = cY
		ai = bK
		aq = e1
		goto y
	}
	c = cY + l
	di = bK
	bR = cZ
	bt = aa
	bS = U
	bT = V
	goto R
z:
	c0 = e2
	goto A
B:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(o == 1) != 0 {
		goto aO
	}
	aR = aq
aP:
	e6 = m.G1
	if aR != 0 {
		goto aQ
	}
	c2 = 1
aR:
	if c2 == 0 {
		c6 = ah
		c7 = aR
		ee = aa
		goto K
	}
	c3 = aR
	goto C
aO:
	m.StepsLeft = b - 1
	e4 = Fn2247(m)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	e5 = m.G1
	if e5 == c1 {
		t = h
		u = d
		H = n
		v = ah
		w = ai
		x = aq
		I = aa
		y = l
		z = g
		J = j
		K = T
		A = i
		B = U
		C = V
		L = S
		D = p
		E = q
		F = r
		G = c1
		goto a
	}
	aR = e4
	goto aP
aQ:
	c2 = e6
	goto aR
D:
	c4 = ai << 5
	aS = c4
	aG = base.I64_extend_i32_u(c4)
	goto E
F:
	m.StepsLeft = b - 1
	e9 = Fn2254(m, ah, aG)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		t = h
		u = d
		H = n
		v = ah
		w = ai
		x = aS
		I = aG
		y = l
		z = g
		J = j
		K = T
		A = i
		B = U
		C = V
		L = S
		D = p
		E = q
		F = r
		G = 2
		goto a
	}
	aT = e9
	goto G
H:
	c5 = fb
	goto I
L:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	goto M
O:
	fe = *(*int32)(unsafe.Add(a, uint32(d)+72))
	Z = l + fe
	bd = bL
	be = bM
	bB = cn
	bf = l
	bC = T
	bg = U
	bh = V
	bD = S
	goto d
P:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+68))
	aV = (aU - bN) << 5
	da = 0
	bO = base.B2i32(aV == da)
	if bO == da {
		goto aS
	}
	bP = bN
aT:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aU
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = ar
	dc = ar + l
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if bQ != 0 {
		Z = dc
		bd = bQ
		be = bP
		bB = co
		bf = l
		bC = T
		bg = aV
		bh = bO
		bD = S
		goto d
	}
	dd = dc
	de = bQ
	df = bP
	dg = aV
	dh = bO
	goto Q
aS:
	db = bN<<5 + ar
	base.MemoryFill(m, db, int32(0), aV)
	bP = db
	goto aT
S:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if dj != 0 {
		Z = c
		bd = dj
		be = bR
		bB = bt
		bf = l
		bC = T
		bg = bS
		bh = bT
		bD = S
		goto d
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = fh + 1
	N = i + 8
	bU = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if 0 <= bU {
		goto aU
	}
	dk = 255
	dl = bU & dk
	dm = int32(*(*int8)(unsafe.Add(a, uint32(s)+1)))
	bV = dm & dk
	if 0 <= dm {
		goto aV
	}
	dn = int32(*(*int8)(unsafe.Add(a, uint32(s)+2)))
	as = (dn&127 | dl<<14) & 2080895
	if 0 <= dn {
		goto aW
	}
	do = int32(*(*int8)(unsafe.Add(a, uint32(s)+3)))
	aW = (bV<<14 | do&127) & 2080895
	if 0 <= do {
		goto aX
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	bW = dp | as<<14
	dq = base.I32_extend8_s(dp)
	if 0 <= dq {
		goto aY
	}
	dr = int32(*(*int8)(unsafe.Add(a, uint32(s)+5)))
	bX = dr&255 | aW<<14
	aX = aW | as<<7
	if 0 <= dr {
		goto aZ
	}
	ds = int32(*(*int8)(unsafe.Add(a, uint32(s)+6)))
	dt = ds&255 | bW<<14
	if 0 <= ds {
		goto a0
	}
	dv = int32(*(*int8)(unsafe.Add(a, uint32(s)+7)))
	dw = dv&255 | bX<<14
	dx = dt & 2080895
	if 0 <= dv {
		goto a1
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	dy = 15
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(dw<<8&532709120|(fi|dx<<(uint(dy)%32))) | base.I64_extend_i32_u(int32(uint32(dq)>>3)&dy|aX<<4)<<32
	O = 9
b:
	P = O + s
	Q = i + 8
	bY = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	if 0 <= bY {
		goto a2
	}
	dz = 255
	dA = bY & dz
	dB = int32(*(*int8)(unsafe.Add(a, uint32(P)+1)))
	bZ = dB & dz
	if 0 <= dB {
		goto a3
	}
	dC = int32(*(*int8)(unsafe.Add(a, uint32(P)+2)))
	at = (dC&127 | dA<<14) & 2080895
	if 0 <= dC {
		goto a4
	}
	dD = int32(*(*int8)(unsafe.Add(a, uint32(P)+3)))
	aY = (bZ<<14 | dD&127) & 2080895
	if 0 <= dD {
		goto a5
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	b0 = dE | at<<14
	dF = base.I32_extend8_s(dE)
	if 0 <= dF {
		goto a6
	}
	dG = int32(*(*int8)(unsafe.Add(a, uint32(P)+5)))
	b1 = dG&255 | aY<<14
	aZ = aY | at<<7
	if 0 <= dG {
		goto a7
	}
	dH = int32(*(*int8)(unsafe.Add(a, uint32(P)+6)))
	dI = dH&255 | b0<<14
	if 0 <= dH {
		goto a8
	}
	dJ = int32(*(*int8)(unsafe.Add(a, uint32(P)+7)))
	dK = dJ&255 | b1<<14
	dL = dI & 2080895
	if 0 <= dJ {
		goto a9
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	dM = 15
	*(*int64)(unsafe.Add(a, uint32(Q))) = base.I64_extend_i32_u(dK<<8&532709120|(fj|dL<<(uint(dM)%32))) | base.I64_extend_i32_u(int32(uint32(dF)>>3)&dM|aZ<<4)<<32
c:
	gf = *(*int64)(unsafe.Add(a, uint32(i)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fk
	dN = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dP = dO + 9
	a0 = dN
	b2 = dO
	R = c + 48
	W = dP
	X = base.B2i32(uint32(dN) < uint32(dP))
	ae = gf
	goto T
aU:
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(bU) & 255
	O = 1
	goto b
aV:
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(dl<<7&16256 | bV)
	O = 2
	goto b
aW:
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(as | bV<<7&16256)
	O = 3
	goto b
aX:
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(aW | as<<7)
	O = 4
	goto b
aY:
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(bW|aW<<7) | base.I64_extend_i32_u(int32(uint32(as)>>18))<<32
	O = 5
	goto b
aZ:
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(bX|bW<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aX)>>18))<<32
	O = 6
	goto b
a0:
	du = 7
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(dt&-266354561|bX<<(uint(du)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aX)>>11))<<32
	O = du
	goto b
a1:
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(dw&-266354561|dx<<7) | base.I64_extend_i32_u(int32(uint32(aX)>>4))<<32
	O = 8
	goto b
a2:
	*(*int64)(unsafe.Add(a, uint32(Q))) = base.I64_extend_i32_u(bY) & 255
	goto c
a3:
	*(*int64)(unsafe.Add(a, uint32(Q))) = base.I64_extend_i32_u(dA<<7&16256 | bZ)
	goto c
a4:
	*(*int64)(unsafe.Add(a, uint32(Q))) = base.I64_extend_i32_u(at | bZ<<7&16256)
	goto c
a5:
	*(*int64)(unsafe.Add(a, uint32(Q))) = base.I64_extend_i32_u(aY | at<<7)
	goto c
a6:
	*(*int64)(unsafe.Add(a, uint32(Q))) = base.I64_extend_i32_u(b0|aY<<7) | base.I64_extend_i32_u(int32(uint32(at)>>18))<<32
	goto c
a7:
	*(*int64)(unsafe.Add(a, uint32(Q))) = base.I64_extend_i32_u(b1|b0<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aZ)>>18))<<32
	goto c
a8:
	*(*int64)(unsafe.Add(a, uint32(Q))) = base.I64_extend_i32_u(dI&-266354561|b1<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aZ)>>11))<<32
	goto c
a9:
	*(*int64)(unsafe.Add(a, uint32(Q))) = base.I64_extend_i32_u(dK&-266354561|dL<<7) | base.I64_extend_i32_u(int32(uint32(aZ)>>4))<<32
	goto c
U:
	if X == 0 {
		goto ba
	}
	if a0 != 0 {
		goto bb
	}
	dQ = 64
bc:
	bu = base.I64_extend_i32_s(dQ)
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = bu << 1
	if uint64(bu) < uint64(base.I64_extend_i32_u(W)) {
		bu = ef
		goto bd
	}
	fn = *(*int32)(unsafe.Add(a, _consts[21]))
	fo = *(*int32)(unsafe.Add(a, uint32(R)))
	aj = fo
	au = fn
	ab = bu
	ao = ef
	goto V
ba:
	fm = *(*int32)(unsafe.Add(a, uint32(R)))
	b4 = fm
	a2 = b2
	cp = bt
	cq = T
	goto ae
bb:
	dQ = a0
	goto bc
W:
	dR = fp
	goto X
Y:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(o == 3) != 0 {
		goto be
	}
	a1 = au
bf:
	ft = m.G1
	if a1 != 0 {
		goto bg
	}
	dS = 1
bh:
	if dS == 0 {
		a6 = c
		a7 = aj
		a8 = a1
		by = ab
		a9 = R
		bz = ao
		ba = W
		bb = X
		bA = ae
		goto e
	}
	b3 = a1
	goto Z
be:
	m.StepsLeft = b - 1
	fr = Fn2247(m)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		t = h
		u = d
		H = n
		v = c
		w = aj
		x = au
		I = ab
		y = R
		z = g
		J = j
		K = ao
		A = i
		B = W
		C = X
		L = ae
		D = p
		E = q
		F = r
		G = 3
		goto a
	}
	a1 = fr
	goto bf
bg:
	dS = ft
	goto bh
aa:
	m.StepsLeft = b - 1
	fv = Fn2254(m, aj, ab)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		t = h
		u = d
		H = n
		v = c
		w = aj
		x = b3
		I = ab
		y = R
		z = g
		J = j
		K = ao
		A = i
		B = W
		C = X
		L = ae
		D = p
		E = q
		F = r
		G = 4
		goto a
	}
	ak = fv
	goto ab
ac:
	fy = base.B2i32(ak == 0)
	if ak == 0 {
		a6 = c
		a7 = ak
		a8 = fy
		by = ab
		a9 = R
		bz = ao
		ba = W
		bb = X
		bA = ae
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ak
	*(*uint32)(unsafe.Add(a, uint32(c)+56)) = uint32(ab)
	fz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dT = fz
	goto ad
af:
	fB = 0
	*(*uint8)(unsafe.Add(a, uint32(b4+a2))) = uint8(fB)
	fC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dU = fC + 1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dU
	Y = c
	aw = dU
	ax = a2
	ct = cp
	ad = R
	aH = cq
	ay = W
	az = X
	af = ae
	goto f
ah:
	b6 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if b6 != 0 {
		bc = av
		b7 = b6
		b8 = a3
		eg = bv
		dW = b5
		cr = bw
		b9 = a4
		ca = a5
		cs = bx
		goto aj
	}
	bi = h
	bj = d
	aJ = n
	al = av
	d0 = b6
	d1 = a3
	eh = bv
	am = g
	bk = o
	aK = j
	ei = bw
	bl = i
	bm = a4
	bn = a5
	bE = bx
	aA = p
	aB = q
	aC = r
	bo = 1
	goto av
ai:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	Y = a6
	aw = a7
	ax = a8
	ct = by
	ad = a9
	aH = bz
	ay = ba
	az = bb
	af = bA
	goto f
ak:
	gg = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	cc = h
	cd = d
	bF = n
	aD = bc
	d4 = b7
	ce = b8
	aE = 1
	aF = g
	cf = o
	cu = j
	cv = cr
	bq = i
	cg = b9
	ch = ca
	cw = cs
	ci = p
	cj = q
	ck = r
	bG = n - gg
	goto aE
al:
	gh = int64(*(*int32)(unsafe.Add(a, uint32(Y))))
	aI = gh
	goto am
an:
	m.StepsLeft = b - 1
	Fn3687(m, g, ad, aI)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		t = h
		u = d
		H = n
		v = Y
		w = aw
		x = ax
		I = aI
		y = ad
		z = g
		J = j
		K = aH
		A = i
		B = ay
		C = az
		L = af
		D = p
		E = q
		F = r
		G = 5
		goto a
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn3687(m, g, ad, af)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		t = h
		u = d
		H = n
		v = Y
		w = aw
		x = ax
		I = aI
		y = ad
		z = g
		J = j
		K = aH
		A = i
		B = ay
		C = az
		L = af
		D = p
		E = q
		F = r
		G = 6
		goto a
	}
	goto aq
ar:
	*(*int64)(unsafe.Add(a, uint32(Y)+40)) = af
	*(*int32)(unsafe.Add(a, uint32(Y)+36)) = 1
	goto as
at:
	dY = bd
	dZ = bf
	goto au
aw:
	d2 = base.B2i32(aC <= aB)
	if aK == 0 {
		goto bi
	}
	d3 = al - 32
bj:
	gi = int64(*(*int32)(unsafe.Add(a, uint32(d3))))
	an = al + 16
	bp = d2
	aL = gi
	aM = base.I64_extend_i32_u(d2)
	goto ax
bi:
	d3 = aA
	goto bj
ay:
	m.StepsLeft = b - 1
	Fn3687(m, am, an, aM)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		t = bi
		u = bj
		H = aJ
		v = al
		w = an
		x = bp
		I = aL
		y = bo
		z = am
		J = aK
		K = aM
		A = bl
		B = bm
		C = bn
		L = bE
		D = aA
		E = aB
		F = aC
		G = 7
		goto a
	}
	goto az
aA:
	m.StepsLeft = b - 1
	Fn3687(m, am, an, aL)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		t = bi
		u = bj
		H = aJ
		v = al
		w = an
		x = bp
		I = aL
		y = bo
		z = am
		J = aK
		K = aM
		A = bl
		B = bm
		C = bn
		L = bE
		D = aA
		E = aB
		F = aC
		G = 8
		goto a
	}
	goto aB
aC:
	ej = aL
	goto aD
aF:
	br = d4
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn3687(m, aF, br, bG)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		t = cc
		u = cd
		H = bF
		v = aD
		w = br
		x = ce
		I = bG
		y = aE
		z = aF
		J = cu
		K = cv
		A = bq
		B = cg
		C = ch
		L = cw
		D = ci
		E = cj
		F = ck
		G = 9
		goto a
	}
	goto aI
aJ:
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = 1
	d5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	fY = base.B2i32(aE|d5 == 0)
	if aE|d5 == 0 {
		h = cc
		d = cd
		n = bF
		cM = fY
		cN = br
		cO = ce
		cl = bG
		cP = aE
		g = aF
		o = cf
		j = cu + 1
		cm = cv
		i = bq
		U = cg
		V = ch
		S = cw
		p = ci
		cQ = cj
		cR = ck
		goto o
	}
	goto aK
aM:
	m.G0 = d6 + 16
	goto aN
}
func Fn3940(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cr, cs, ct, cu, cv, ak, cw, cx, cy, al, y, am, cz, cA, cB int32
	var cC, cD, cE, cF, c, cG, cH, cI, a8, an, a9, cJ, cK, ba, cL, cM int32
	var n, cN, cO, z, cP, cQ, cR, cS, cT, cU, bb, cV, cW, A, ao, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, bc, ap, bd, c5, c6, be, c7, c8, c9 int32
	var da, db, dc, dd, bf, de, df, dg, bg, bh, dh, aq, di, dj, k, p int32
	var dk, bi, dl, dm, dn, do, dp, dq, bj, dr, ds, B, ar, dt, du, dv int32
	var dw, dx, dy, dz, dA, bk, as, bl, dB, dC, bm, dD, dE, dF, dG, dH int32
	var dI, dJ, bn, dK, dL, dM, bo, dN, o, dO, dP, dQ, C, dR, dS, dT int32
	var dU, dV, dW, bp, dX, dY, D, at, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var bq, br, au, d7, d8, bs, d9, ea, eb, ec, ed, ee, ef, bt, eg, eh int32
	var ei, bu, ej, av, ek, aw, E, el, em, en, q, eo, ep, eq, r, er int32
	var es, et, F, eu, ev, G, ew, ex, ey, ez, eA, eB, ax, eC, eD, eE int32
	var ay, az, H, eF, eG, eH, eI, eJ, eK, eL, aA, eM, bv, eN, eO, I int32
	var eP, bw, eQ, eR, bx, by, eS, eT, eU, eV, eW, eX, aB, eY, eZ, e0 int32
	var bz, e1, bA, j, s, h, e2, bB, e3, e4, e5, e6, e7, J, e8, e9 int32
	var fa, fb, aC, K, aD, aE, fc, fd, fe, ff, fg, fh, fi, aF, fj, bC int32
	var fk, fl, aG, fm, bD, fn, bE, bF, fo, fp, fq, fr, fs, ft, L, fu int32
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, N, fE, fF, fG, fH, aH, O int32
	var aI, aJ, fI, fJ, fK, fL, fM, fN, fO, aK, fP, bG, fQ, fR, aL, fS int32
	var bH, fT, bI, bJ, fU, fV, fW, fX, fY, fZ, P, f0, f1, f2, f3, f4 int32
	var bK, f5, f6, f7, f8, f9, aM, ga, gb, gc, Q, aN, bL, gd, ge, gf int32
	var gg, gh, gi, gj, bM, gk, gl, aO, gm, bN, bO, gn, gp, bP, gq, gr int32
	var gs, gt, gu, gv, gw, aP, gx, gy, gz, bQ, gA, t, gB, gC, gD, bR int32
	var gE, gF, gG, gH, gI, aQ, gJ, gK, gL, R, aR, bS, gM, gN, gO, gP int32
	var gQ, gR, gS, bT, gT, gU, aS, gV, bU, bV, gW, gX, bW, gY, gZ, g0 int32
	var g1, g2, g3, g4, aT, g5, g6, g7, bX, g8, u, g9, ha, hb, hc, hd int32
	var S, he, hf, i, hg, hh, hi, hj, hk, hl, aU, hm, hn, ho, aV, aW int32
	var T, hp, hq, hr, hs, ht, hu, hv, aX, hw, bY, hx, hy, U, hz, bZ int32
	var hA, hB, b0, b1, hC, hD, hE, hF, hG, hH, aY, hI, hJ, hK, b2, hL int32
	var v, hM, hN, b3, hO, hP, hQ, hR, hS, hT, hU, l, hV, hW, hX, hY int32
	var hZ, h0, h1, aZ, h2, b4, h3, h4, h5, w, b5, V, b6, h6, b7, h7 int32
	var h8, h9, b8, ia, ib, b9, ic, id, ie, ig, ih, ca, ii, ij, ik, il int32
	var im, in, io, ip, W, iq, ir, is, it, iu, iv, cb, iw, ix, a0, X int32
	var iy, iz, iA, iB, iC, iD, iE, a1, iF, cc, iG, iH, a2, iI, cd, ce int32
	var iJ, cf, cg, iK, iL, iM, iN, iO, iP, ch, iQ, iR, iS, iT, iU, iV int32
	var Y, iW, iX, iY, iZ, i0, i1, ci, i2, i3, a3, Z, i4, i5, i6, i7 int32
	var i8, i9, ja, a4, jb, cj, jc, jd, a5, je, ck, cl, jf, cm, cn, jg int32
	var jh, ji, jj, jk, jl, co, jm, jn, jo, jp, jq, cp, a6, jr, js, jt int32
	var aa, ju, jv, jw, jx, ab, jy, jz, jA, jB, ac, jC, jD, jE, jF, ad int32
	var jG, jH, jI, jJ, ae, jK, jL, jM, jN, af, jO, jP, jQ, jR, ag, jS int32
	var jT, jU, jV, ah, jW, jX, jY, jZ, ai, j0, j1, j2, j3, aj, j4, j5 int32
	var j6, j7, cq, j8, d, e, f, g, j9, ka, kb, kc, kd, ke, a7, kf int32
	var kg, kh int32
	x = 0
	cr = m.G1
	if cr == 2 {
		goto v
	}
	al = x
	y = x
	am = x
w:
	cz = m.G1
	if cz == 2 {
		goto x
	}
	c = x
y:
	cG = m.G1
	if cG == 0 {
		goto z
	}
A:
	cK = m.G1
	ba = 0
	if base.B2i32(cK == ba)|base.B2i32(c == ba) != 0 {
		goto B
	}
	n = al
C:
	cN = m.G1
	if cN == 0 {
		goto D
	}
	z = am
E:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(c == 1) != 0 {
		goto F
	}
	aq = z
G:
	di = m.G1
	if di == 0 {
		goto H
	}
	k = y
	p = aq
I:
	dk = m.G1
	if p != 0 {
		goto J
	}
	bi = 1
K:
	if bi != 0 {
		goto L
	}
	aw = n
	E = p
M:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(c == 5) != 0 {
		goto N
	}
	q = aw
O:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(c == 6) != 0 {
		goto P
	}
	r = E
Q:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(c == 7) != 0 {
		goto R
	}
	F = q
S:
	eu = m.G1
	if eu == 0 {
		goto T
	}
	G = k
U:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(c == 8) != 0 {
		goto V
	}
	bA = F
W:
	j = bA
	s = G
	h = r
X:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(c == 9) != 0 {
		goto Y
	}
Z:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(c == 10) != 0 {
		goto aa
	}
ab:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(c == 11) != 0 {
		goto ac
	}
	t = s
ad:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(c == 12) != 0 {
		goto ae
	}
af:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(c == 13) != 0 {
		goto ag
	}
	u = t
ah:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(c == 14) != 0 {
		goto ai
	}
aj:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(c == 15) != 0 {
		goto ak
	}
	S = j
al:
	he = m.G1
	if he == 0 {
		goto am
	}
	i = u
an:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(c == 16) != 0 {
		goto ao
	}
	v = S
ap:
	hM = m.G1
	if hM == 0 {
		goto aq
	}
ar:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(c == 17) != 0 {
		goto as
	}
at:
	io = m.G1
	if io == 0 {
		goto au
	}
	W = v
av:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(c == 18) != 0 {
		goto aw
	}
ax:
	iU = m.G1
	if iU == 0 {
		goto ay
	}
	Y = W
az:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(c == 19) != 0 {
		goto aA
	}
aB:
	jq = m.G1
	if jq == 0 {
		goto aC
	}
	a6 = Y
aD:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(c == 20) != 0 {
		goto aE
	}
	aa = a6
aF:
	ju = m.G1
	if ju == 0 {
		goto aG
	}
aH:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(c == 21) != 0 {
		goto aI
	}
	ab = aa
aJ:
	jy = m.G1
	if jy == 0 {
		goto aK
	}
aL:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(c == 22) != 0 {
		goto aM
	}
	ac = ab
aN:
	jC = m.G1
	if jC == 0 {
		goto aO
	}
aP:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(c == 23) != 0 {
		goto aQ
	}
	ad = ac
aR:
	jG = m.G1
	if jG == 0 {
		goto aS
	}
aT:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(c == 24) != 0 {
		goto aU
	}
	ae = ad
aV:
	jK = m.G1
	if jK == 0 {
		goto aW
	}
aX:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(c == 25) != 0 {
		goto aY
	}
	af = ae
aZ:
	jO = m.G1
	if jO == 0 {
		goto a0
	}
a1:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(c == 26) != 0 {
		goto a2
	}
	ag = af
a3:
	jS = m.G1
	if jS == 0 {
		goto a4
	}
a5:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(c == 27) != 0 {
		goto a6
	}
	ah = ag
a7:
	jW = m.G1
	if jW == 0 {
		goto a8
	}
a9:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(c == 28) != 0 {
		goto ba
	}
	ai = ah
bb:
	j0 = m.G1
	if j0 == 0 {
		goto bc
	}
bd:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(c == 29) != 0 {
		goto be
	}
	aj = ai
bf:
	j4 = m.G1
	if j4 == 0 {
		goto bg
	}
bh:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(c == 30) != 0 {
		goto bi
	}
	cq = aj
bj:
	j8 = m.G1
	if j8 == 0 {
		goto bk
	}
bl:
	m.StepsLeft = b
	return
v:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 12
	cv = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(ak)))
	cx = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	al = cw
	y = cy
	am = cx
	goto w
a:
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = g
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 4
	ke = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = d
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = f
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 12
	m.StepsLeft = b
	return
x:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	c = cF
	goto y
z:
	cH = 1
	cI = m.G0
	a8 = 16
	an = cI - a8
	m.G0 = an
	m.StepsLeft = b - 1
	a9 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a9
	cJ = *(*int32)(unsafe.Add(a, uint32(a9+28)))
	*(*uint8)(unsafe.Add(a, uint32(cJ+260))) = uint8(cH)
	m.G0 = an + a8
	goto A
B:
	m.StepsLeft = b - 1
	cL = Fn9946(m, 25298353, 4)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		d = al
		e = y
		f = am
		g = 0
		goto a
	}
	n = cL
	goto C
D:
	cO = *(*int32)(unsafe.Add(a, _consts[32]))
	z = cO
	goto E
F:
	cQ = m.G1
	if cQ == 2 {
		goto bm
	}
	A = z
	ao = n
bn:
	cX = m.G1
	cY = m.G1
	if cY == 2 {
		goto bo
	}
	bc = 0
bp:
	if base.B2i32(cX == 0)|base.B2i32(bc == 0) != 0 {
		goto bq
	}
	be = A
br:
	c7 = m.G1
	if c7 == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bh = 1
	dh = m.G1
	if dh == bh {
		d = n
		e = y
		f = z
		g = bh
		goto a
	}
	aq = bg
	goto G
bm:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 8
	cU = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(bb)))
	cW = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	A = cV
	ao = cW
	goto bn
bt:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = ap
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = A
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = ao
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 8
	bg = 0
	goto c
bo:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bc = c4
	goto bp
bq:
	ap = 0
	bd = 1
	m.StepsLeft = b - 1
	c5 = Fn10732(m, A, ao, ap, bd, ap)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == bd {
		goto bt
	}
	be = c5
	goto br
bs:
	bg = be
	goto c
H:
	dj = *(*int32)(unsafe.Add(a, _consts[32]))
	k = dj
	p = base.B2i32(aq == 0)
	goto I
J:
	bi = dk
	goto K
L:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(c == 2) != 0 {
		goto bu
	}
	o = p
bv:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(c == 3) != 0 {
		goto bw
	}
	C = n
bx:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(c == 4) != 0 {
		goto by
	}
	av = C
bz:
	ek = m.G1
	if ek == 0 {
		j = av
		s = k
		h = o
		goto X
	}
	aw = av
	E = o
	goto M
bu:
	dm = m.G1
	if dm == 2 {
		goto bA
	}
	B = k
	ar = n
bB:
	dt = m.G1
	du = m.G1
	if du == 2 {
		goto bC
	}
	bk = 0
bD:
	if base.B2i32(dt == 0)|base.B2i32(bk == 0) != 0 {
		goto bE
	}
	bm = B
bF:
	dD = m.G1
	if dD == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dN = m.G1
	if dN == 1 {
		d = n
		e = k
		f = p
		g = 2
		goto a
	}
	o = bo
	goto bv
bA:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 8
	dq = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(bj)))
	ds = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	B = dr
	ar = ds
	goto bB
bH:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = as
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = B
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = ar
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 8
	bo = 0
	goto d
bC:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bk = dA
	goto bD
bE:
	as = 0
	bl = 1
	m.StepsLeft = b - 1
	dB = Fn10711(m, B, ar, as, bl, as)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == bl {
		goto bH
	}
	bm = dB
	goto bF
bG:
	bo = bm
	goto d
bw:
	m.StepsLeft = b - 1
	dP = Fn9946(m, 25217190, 6)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		d = n
		e = k
		f = o
		g = 3
		goto a
	}
	C = dP
	goto bx
by:
	dS = m.G1
	if dS == 2 {
		goto bI
	}
	D = o
	at = C
bJ:
	dZ = m.G1
	d0 = m.G1
	if d0 == 2 {
		goto bK
	}
	bq = 0
bL:
	if base.B2i32(dZ == 0)|base.B2i32(bq == 0) != 0 {
		goto bM
	}
	bs = D
bN:
	d9 = m.G1
	if d9 == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ej = m.G1
	if ej == 1 {
		d = C
		e = k
		f = o
		g = 4
		goto a
	}
	av = bu
	goto bz
bI:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 8
	dW = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(bp)))
	dY = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	D = dX
	at = dY
	goto bJ
bP:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = au
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = D
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = at
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 8
	bu = 0
	goto e
bK:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bq = d6
	goto bL
bM:
	br = 1
	au = 0
	m.StepsLeft = b - 1
	d7 = Fn10711(m, D, at, br, au, au)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == br {
		goto bP
	}
	bs = d7
	goto bN
bO:
	bu = bs
	goto e
N:
	m.StepsLeft = b - 1
	em = Fn9946(m, 25298353, 4)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		d = aw
		e = k
		f = E
		g = 5
		goto a
	}
	q = em
	goto O
P:
	m.StepsLeft = b - 1
	ep = Fn4396(m, k, q)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		d = q
		e = k
		f = E
		g = 6
		goto a
	}
	r = ep
	goto Q
R:
	m.StepsLeft = b - 1
	es = Fn9946(m, 25217190, 6)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		d = q
		e = k
		f = r
		g = 7
		goto a
	}
	F = es
	goto S
T:
	ev = *(*int32)(unsafe.Add(a, _consts[32]))
	G = ev
	goto U
V:
	ex = m.G1
	if ex == 2 {
		goto bQ
	}
	ay = r
	az = F
	H = G
bR:
	eF = m.G1
	if eF == 2 {
		goto bS
	}
	aA = 0
bT:
	eM = m.G1
	bv = 0
	if base.B2i32(eM == bv)|base.B2i32(aA == bv) != 0 {
		goto bU
	}
	I = H
bV:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(aA == 1) != 0 {
		goto bW
	}
bX:
	eR = m.G1
	if eR == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e1 = m.G1
	if e1 == 1 {
		d = F
		e = G
		f = r
		g = 8
		goto a
	}
	bA = bz
	goto W
bQ:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 12
	eB = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(ax)))
	eD = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	ay = eC
	az = eD
	H = eE
	goto bR
g:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = by
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = bx
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 12
	bz = 0
	goto f
bS:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	aA = eL
	goto bT
bU:
	m.StepsLeft = b - 1
	eN = Fn4391(m, ay, az, H)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		bx = H
		by = 0
		goto g
	}
	I = eN
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn11071(m, I)
	a = m.M
	b = m.StepsLeft
	bw = 1
	eQ = m.G1
	if eQ == bw {
		bx = I
		by = bw
		goto g
	}
	goto bX
bY:
	bz = I
	goto f
Y:
	bB = 2
	e3 = m.G1
	if e3 == bB {
		goto bZ
	}
	aC = j
	K = 25298433
	aD = 1902
	aE = bB
b0:
	fc = m.G1
	if fc == 2 {
		goto b1
	}
	aF = 0
b2:
	fj = m.G1
	bC = 0
	if base.B2i32(fj == bC)|base.B2i32(aF == bC) != 0 {
		goto b3
	}
	aG = K
b4:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(aF == 1) != 0 {
		goto b5
	}
h:
	fx = m.G1
	if fx == 1 {
		d = j
		e = s
		f = h
		g = 9
		goto a
	}
	goto Z
bZ:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 16
	e7 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(J)))
	e9 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(J)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aC = e8
	K = e9
	aD = fa
	aE = fb
	goto b0
i:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = bF
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aC
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aE
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 16
	goto h
b1:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	aF = fi
	goto b2
b3:
	m.StepsLeft = b - 1
	fk = Fn9947(m, K)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		bE = K
		bF = 0
		goto i
	}
	aG = fk
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn10914(m, aC, aG, aD, aE, 2)
	a = m.M
	b = m.StepsLeft
	bD = 1
	fn = m.G1
	if fn == bD {
		bE = aG
		bF = bD
		goto i
	}
	goto h
aa:
	fz = m.G1
	if fz == 2 {
		goto b6
	}
	aH = j
	O = 25298417
	aI = 1903
	aJ = 4
b7:
	fI = m.G1
	if fI == 2 {
		goto b8
	}
	aK = 0
b9:
	fP = m.G1
	bG = 0
	if base.B2i32(fP == bG)|base.B2i32(aK == bG) != 0 {
		goto ca
	}
	aL = O
cb:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(aK == 1) != 0 {
		goto cc
	}
j:
	f3 = m.G1
	if f3 == 1 {
		d = j
		e = s
		f = h
		g = 10
		goto a
	}
	goto ab
b6:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 16
	fD = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(N)))
	fF = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(N)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aH = fE
	O = fF
	aI = fG
	aJ = fH
	goto b7
k:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = bJ
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aH
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aJ
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 16
	goto j
b8:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	aK = fO
	goto b9
ca:
	m.StepsLeft = b - 1
	fQ = Fn9947(m, O)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		bI = O
		bJ = 0
		goto k
	}
	aL = fQ
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn10914(m, aH, aL, aI, aJ, 2)
	a = m.M
	b = m.StepsLeft
	bH = 1
	fT = m.G1
	if fT == bH {
		bI = aL
		bJ = bH
		goto k
	}
	goto j
ac:
	bK = 0
	f5 = m.G1
	if f5 == 2 {
		goto cd
	}
	Q = 25340006
	aN = 5
	bL = bK
ce:
	gd = m.G1
	if gd == 2 {
		goto cf
	}
	bM = bK
cg:
	gk = m.G1
	if gk == 0 {
		goto ch
	}
	aO = bL
ci:
	gm = m.G1
	bN = 0
	if base.B2i32(gm == bN)|base.B2i32(bM == bN) != 0 {
		goto cj
	}
	bP = Q
ck:
	gq = m.G1
	if gq == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gA = m.G1
	if gA == 1 {
		d = j
		e = s
		f = h
		g = 11
		goto a
	}
	t = bQ
	goto ad
cd:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 12
	f9 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(aM)))
	gb = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	Q = ga
	aN = gb
	bL = gc
	goto ce
cm:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = bO
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = Q
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = aO
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 12
	bQ = 0
	goto l
cf:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	bM = gj
	goto cg
ch:
	gl = *(*int32)(unsafe.Add(a, _consts[8]))
	aO = gl
	goto ci
cj:
	bO = 0
	m.StepsLeft = b - 1
	gn = Fn9504(m, aO, Q, aN, bO)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		goto cm
	}
	bP = gn
	goto ck
cl:
	bQ = bP
	goto l
ae:
	m.StepsLeft = b - 1
	Fn10736(m, j, 25326920, t)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		d = j
		e = t
		f = h
		g = 12
		goto a
	}
	goto af
ag:
	bR = 0
	gE = m.G1
	if gE == 2 {
		goto cn
	}
	R = 25371092
	aR = 60
	bS = bR
co:
	gM = m.G1
	if gM == 2 {
		goto cp
	}
	bT = bR
cq:
	gT = m.G1
	if gT == 0 {
		goto cr
	}
	aS = bS
cs:
	gV = m.G1
	bU = 0
	if base.B2i32(gV == bU)|base.B2i32(bT == bU) != 0 {
		goto ct
	}
	bW = R
cu:
	gY = m.G1
	if gY == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	g8 = m.G1
	if g8 == 1 {
		d = j
		e = t
		f = h
		g = 13
		goto a
	}
	u = bX
	goto ah
cn:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 12
	gI = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	gK = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	R = gJ
	aR = gK
	bS = gL
	goto co
cw:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = bV
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = R
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = aS
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 12
	bX = 0
	goto m
cp:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	bT = gS
	goto cq
cr:
	gU = *(*int32)(unsafe.Add(a, _consts[8]))
	aS = gU
	goto cs
ct:
	bV = 0
	m.StepsLeft = b - 1
	gW = Fn9504(m, aS, R, aR, bV)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		goto cw
	}
	bW = gW
	goto cu
cv:
	bX = bW
	goto m
ai:
	m.StepsLeft = b - 1
	Fn10736(m, j, 25326948, u)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		d = j
		e = u
		f = h
		g = 14
		goto a
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	hc = Fn9946(m, 25196075, 12)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		d = j
		e = u
		f = h
		g = 15
		goto a
	}
	S = hc
	goto al
am:
	hf = *(*int32)(unsafe.Add(a, _consts[32]))
	i = hf
	goto an
ao:
	hh = m.G1
	if hh == 2 {
		goto cx
	}
	aV = h
	aW = S
	T = i
cy:
	hp = m.G1
	if hp == 2 {
		goto cz
	}
	aX = 0
cA:
	hw = m.G1
	bY = 0
	if base.B2i32(hw == bY)|base.B2i32(aX == bY) != 0 {
		goto cB
	}
	U = T
cC:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(aX == 1) != 0 {
		goto cD
	}
cE:
	hB = m.G1
	if hB == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hL = m.G1
	if hL == 1 {
		d = S
		e = i
		f = h
		g = 16
		goto a
	}
	v = b2
	goto ap
cx:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 12
	hl = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = *(*int32)(unsafe.Add(a, uint32(aU)))
	hn = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	aV = hm
	aW = hn
	T = ho
	goto cy
o:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = b1
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 4
	hH = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aV
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = b0
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 12
	b2 = 0
	goto n
cz:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 4
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	aX = hv
	goto cA
cB:
	m.StepsLeft = b - 1
	hx = Fn4391(m, aV, aW, T)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		b0 = T
		b1 = 0
		goto o
	}
	U = hx
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn11071(m, U)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	hA = m.G1
	if hA == bZ {
		b0 = U
		b1 = bZ
		goto o
	}
	goto cE
cF:
	b2 = U
	goto n
aq:
	*(*int32)(unsafe.Add(a, _consts[33])) = v
	goto ar
as:
	b3 = 0
	hO = m.G1
	if hO == 2 {
		goto cG
	}
	l = v
cH:
	hV = m.G1
	if hV == 2 {
		goto cI
	}
	aZ = b3
cJ:
	h2 = m.G1
	if h2 != 0 {
		goto cK
	}
	b4 = base.B2i32(l == 0)
cL:
	h3 = m.G1
	if h3 == 0 {
		goto cM
	}
cN:
	h6 = m.G1
	b7 = 0
	if base.B2i32(h6 == b7)|base.B2i32(aZ == b7) != 0 {
		goto cO
	}
cP:
	h8 = m.G1
	if h8 == 0 {
		goto p
	}
b:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(aZ == 1) != 0 {
		goto cQ
	}
cR:
	ib = m.G1
	if ib == 0 {
		goto cS
	}
p:
	in = m.G1
	if in == 1 {
		d = v
		e = i
		f = h
		g = 17
		goto a
	}
	goto at
cG:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 4
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	l = hU
	goto cH
q:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = b9
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ca = 4
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + ca
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = l
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + ca
	goto p
cI:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 4
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	aZ = h1
	goto cJ
cK:
	b4 = b3
	goto cL
cM:
	if b4 != 0 {
		goto b
	}
	if l&3 != 0 {
		goto b
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if h4&31 != 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l+68))) = -1
	h5 = *(*int32)(unsafe.Add(a, uint32(l)))
	w = h5
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = w | 131072
	if w != b5 {
		goto cU
	}
cV:
	goto cN
cU:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if w == V {
		goto cW
	}
	b6 = V
cX:
	*(*int32)(unsafe.Add(a, uint32(l))) = b6
	if w != V {
		w = V
		goto cT
	}
	goto cV
cW:
	b6 = b5
	goto cX
cO:
	m.StepsLeft = b - 1
	Fn4360(m, l, 4997, -1)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		b9 = 0
		goto q
	}
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn5039(m, l, 2)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	ia = m.G1
	if ia == b8 {
		b9 = b8
		goto q
	}
	goto cR
cS:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	ip = *(*int32)(unsafe.Add(a, _consts[33]))
	W = ip
	goto av
aw:
	ir = m.G1
	if ir == 2 {
		goto cY
	}
	a0 = W
	X = 25254970
cZ:
	iy = m.G1
	if iy == 2 {
		goto c0
	}
	a1 = 0
c1:
	iF = m.G1
	cc = 0
	if base.B2i32(iF == cc)|base.B2i32(a1 == cc) != 0 {
		goto c2
	}
	a2 = X
c3:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(a1 == 1) != 0 {
		goto c4
	}
r:
	iT = m.G1
	if iT == 1 {
		d = W
		e = i
		f = h
		g = 18
		goto a
	}
	goto ax
cY:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 8
	iv = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(iv)))
	iw = *(*int32)(unsafe.Add(a, uint32(cb)))
	ix = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	a0 = iw
	X = ix
	goto cZ
s:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = cg
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = a0
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = cf
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 8
	goto r
c0:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 4
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	a1 = iE
	goto c1
c2:
	m.StepsLeft = b - 1
	iG = Fn9947(m, X)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		cf = X
		cg = 0
		goto s
	}
	a2 = iG
	goto c3
c4:
	cd = 0
	m.StepsLeft = b - 1
	Fn10915(m, a0, a2, 7, cd, cd)
	a = m.M
	b = m.StepsLeft
	ce = 1
	iJ = m.G1
	if iJ == ce {
		cf = a2
		cg = ce
		goto s
	}
	goto r
ay:
	iV = *(*int32)(unsafe.Add(a, _consts[33]))
	Y = iV
	goto az
aA:
	iX = m.G1
	if iX == 2 {
		goto c5
	}
	a3 = Y
	Z = 25168202
c6:
	i4 = m.G1
	if i4 == 2 {
		goto c7
	}
	a4 = 0
c8:
	jb = m.G1
	cj = 0
	if base.B2i32(jb == cj)|base.B2i32(a4 == cj) != 0 {
		goto c9
	}
	a5 = Z
da:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(a4 == 1) != 0 {
		goto db
	}
t:
	jp = m.G1
	if jp == 1 {
		d = Y
		e = i
		f = h
		g = 19
		goto a
	}
	goto aB
c5:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 8
	i1 = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(i1)))
	i2 = *(*int32)(unsafe.Add(a, uint32(ci)))
	i3 = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	a3 = i2
	Z = i3
	goto c6
u:
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = cn
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 4
	jl = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(co))) = a3
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = cm
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 8
	goto t
c7:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 4
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	a4 = ja
	goto c8
c9:
	m.StepsLeft = b - 1
	jc = Fn9947(m, Z)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		cm = Z
		cn = 0
		goto u
	}
	a5 = jc
	goto da
db:
	ck = 0
	m.StepsLeft = b - 1
	Fn10915(m, a3, a5, 7, ck, ck)
	a = m.M
	b = m.StepsLeft
	cl = 1
	jf = m.G1
	if jf == cl {
		cm = a5
		cn = cl
		goto u
	}
	goto t
aC:
	cp = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[35])) = cp
	a6 = cp
	goto aD
aE:
	m.StepsLeft = b - 1
	js = Fn9946(m, 25248035, 8)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		d = a6
		e = i
		f = h
		g = 20
		goto a
	}
	aa = js
	goto aF
aG:
	*(*int32)(unsafe.Add(a, _consts[36])) = aa
	goto aH
aI:
	m.StepsLeft = b - 1
	jw = Fn9946(m, 25236243, 10)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		d = aa
		e = i
		f = h
		g = 21
		goto a
	}
	ab = jw
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, _consts[37])) = ab
	goto aL
aM:
	m.StepsLeft = b - 1
	jA = Fn9946(m, 25212905, 8)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		d = ab
		e = i
		f = h
		g = 22
		goto a
	}
	ac = jA
	goto aN
aO:
	*(*int32)(unsafe.Add(a, _consts[38])) = ac
	goto aP
aQ:
	m.StepsLeft = b - 1
	jE = Fn9946(m, 25265967, 12)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		d = ac
		e = i
		f = h
		g = 23
		goto a
	}
	ad = jE
	goto aR
aS:
	*(*int32)(unsafe.Add(a, _consts[39])) = ad
	goto aT
aU:
	m.StepsLeft = b - 1
	jI = Fn9946(m, 25188802, 18)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		d = ad
		e = i
		f = h
		g = 24
		goto a
	}
	ae = jI
	goto aV
aW:
	*(*int32)(unsafe.Add(a, _consts[40])) = ae
	goto aX
aY:
	m.StepsLeft = b - 1
	jM = Fn9946(m, 25183824, 10)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		d = ae
		e = i
		f = h
		g = 25
		goto a
	}
	af = jM
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, _consts[41])) = af
	goto a1
a2:
	m.StepsLeft = b - 1
	jQ = Fn9946(m, 25278524, 11)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		d = af
		e = i
		f = h
		g = 26
		goto a
	}
	ag = jQ
	goto a3
a4:
	*(*int32)(unsafe.Add(a, _consts[42])) = ag
	goto a5
a6:
	m.StepsLeft = b - 1
	jU = Fn9946(m, 25177125, 11)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		d = ag
		e = i
		f = h
		g = 27
		goto a
	}
	ah = jU
	goto a7
a8:
	*(*int32)(unsafe.Add(a, _consts[43])) = ah
	goto a9
ba:
	m.StepsLeft = b - 1
	jY = Fn9946(m, 25236254, 15)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		d = ah
		e = i
		f = h
		g = 28
		goto a
	}
	ai = jY
	goto bb
bc:
	*(*int32)(unsafe.Add(a, _consts[44])) = ai
	goto bd
be:
	m.StepsLeft = b - 1
	j2 = Fn9946(m, 25258450, 15)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		d = ai
		e = i
		f = h
		g = 29
		goto a
	}
	aj = j2
	goto bf
bg:
	*(*int32)(unsafe.Add(a, _consts[45])) = aj
	goto bh
bi:
	m.StepsLeft = b - 1
	j6 = Fn9946(m, 25221991, 10)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		d = aj
		e = i
		f = h
		g = 30
		goto a
	}
	cq = j6
	goto bj
bk:
	*(*int32)(unsafe.Add(a, _consts[46])) = cq
	goto bl
}
func Fn5187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, e2, e3, e4, e5, e6, t, e7, e8, e9, fa, fb, fc, fd, fe, ff int32
	var u, bB, K, o, aC, cT, cU, cV, k, fg, fh, fi, fj, fk, fl, fm int32
	var d, fn, fo, cW, cX, fp, fq, cY, cZ, fr, c0, c1, c2, c3, fs, bC int32
	var ft, aD, c, p, aE, fu, fv, aF, fw, aG, fx, fy, c4, fz, fA, c5 int32
	var L, fB, c6, aH, ae, fC, c7, fD, fE, fF, fG, fH, aI, fI, fJ, fK int32
	var fL, aJ, bD, bE, bF, fM, fN, fO, fP, fQ, fR, fS, bG, fT, c8, bH int32
	var fU, fV, aK, fW, fX, c9, fY, da, fZ, db, dc, f0, f1, f2, f3, f4 int32
	var f5, aL, f6, f7, f8, dd, de, f9, af, ga, aM, gb, aN, df, gc, aO int32
	var N, ag, gd, dg, ge, gf, gg, bI, gh, aP, gi, dh, gj, gk, O, gl int32
	var di, dj, ah, aQ, ai, gm, dk, gn, gp, gq, gr, gs, bJ, gt, gu, gv int32
	var aR, bK, dl, gw, gx, gy, gz, gA, gB, gC, dm, gD, gE, bL, gF, dn int32
	var do, gG, gH, dp, gI, gJ, gK, gL, gM, gN, gO, bM, gP, gQ, gR, dq int32
	var gS, bN, gT, dr, bO, P, gU, aS, gV, y, gW, ds, dt, du, bP, aj int32
	var gX, Q, gY, gZ, g0, g1, g2, R, g3, g4, g5, g6, g7, g8, B, aT int32
	var dv, dw, dx, dy, g9, ha, hb, hc, hd, he, hf, bQ, hg, hh, hi, dz int32
	var dA, dB, hj, dC, hk, dD, dE, dF, bR, ak, S, C, dG, dH, bS, hl int32
	var dI, hm, hn, bT, ho, hp, al, hq, dJ, bU, hr, dK, hs, bV, bW, bX int32
	var ht, hu, dL, hv, bY, hw, dM, bZ, hx, dN, dO, dP, dQ, dR, hy, hz int32
	var hA, hB, hC, hD, T, hE, hF, hG, dS, hH, aU, hI, dT, D, U, hJ int32
	var b0, hK, hL, hM, hN, hO, dU, hP, hQ, aV, dV, hR, hS, hT, hU, hV int32
	var hW, hX, dW, hY, hZ, b1, h0, dX, b2, h1, h2, dY, h3, h4, h5, h6 int32
	var h7, h8, h9, dZ, ia, ib, ic, d0, id, b3, ie, d1, V, b4, ig, aW int32
	var ih, b5, ii, ij, ik, il, im, b6, in, io, ip, aX, d2, d3, iq, ir int32
	var is, it, iu, iv, iw, d4, ix, d5, aY, E, iy, d6, b7, b8, b9, iz int32
	var d7, iA, iB, aZ, iC, iD, d8, d9, ea, iE, eb, iF, ec, iG, iH, iI int32
	var iJ, iK, iL, ca, iM, iN, iO, ed, iP, W, iQ, iR, am, iS, ee, iT int32
	var iU, iV, cb, iW, a0, iX, ef, iY, iZ, X, eg, i0, an, i1, i2, i3 int32
	var i4, eh, a1, i5, a2, i6, a3, i7, i8, i9, ja, jb, ao, jc, jd, je int32
	var jf, jg, cc, a4, ei, cd, ej, jh, ji, jj, jk, jl, jm, jn, ce, jo int32
	var ek, cf, cg, ch, jp, el, jq, jr, Y, js, em, jt, ju, en, ci, jv int32
	var eo, jw, jx, ep, eq, er, jy, jz, jA, jB, jC, jD, ap, jE, jF, jG int32
	var es, jH, et, cj, n, ck, jI, eu, cl, aq, v, z, jJ, jK, jL, jM int32
	var jN, jO, jP, F, jQ, cm, cn, a5, jR, jS, a6, l, q, a7, r, jT int32
	var ev, Z, a8, jU, ew, jV, jW, jX, jY, jZ, j0, j1, j2, a9, j3, j4 int32
	var j5, j6, j7, j8, j9, ka, ex, kb, kc, ey, kd, ke, kf, kg, kh, ki int32
	var ez, kj, kk, kl, km, kn, eA, ko, ba, kp, bb, kq, kr, ks, kt, ku int32
	var bc, kv, kw, kx, ky, s, eB, eC, G, kz, kA, kB, kC, kD, kE, kF int32
	var ar, kG, kH, co, w, aa, kI, eD, eE, eF, bd, be, kJ, eG, kK, kL int32
	var ab, kM, kN, as, at, kO, kP, eH, kQ, bf, kR, kS, kT, ac, au, av int32
	var kU, kV, kW, cp, cq, cr, kX, kY, kZ, cs, k0, k1, k2, bg, bh, bi int32
	var bj, k3, k4, k5, k6, k7, k8, bk, k9, la, lb, eI, lc, eJ, eK, H int32
	var ld, le, I, lf, eL, lg, ct, lh, li, lj, lk, ll, cu, lm, ln, lo int32
	var bl, eM, cv, lp, lq, lr, ls, lt, lu, lv, bm, lw, lx, eN, aw, ly int32
	var eO, lz, lA, ax, lB, bn, lC, bo, lD, lE, lF, bp, lG, eP, lH, lI int32
	var bq, lJ, lK, lL, cw, lM, lN, lO, cx, cy, cz, lP, lQ, lR, lS, lT int32
	var lU, cA, lV, lW, lX, lY, lZ, ay, l5, l6, l7, l8, l9, az, ma, mb int32
	var mc, md, me, A, cB, eQ, cC, cD, mf, mg, mh, mi, mj, mk, ml, br int32
	var mm, mn, cE, J, mo, eR, mp, mq, bs, mr, eS, cF, bt, ms, mt, eT int32
	var mu, eU, mv, mw, mx, eV, my, bu, bv, aA, mz, cG, mA, mB, cH, mC int32
	var cI, cJ, eW, mD, mE, cK, cL, mF, eX, mG, mH, mI, cM, cN, cO, cP int32
	var cQ, mJ, mK, mL, mM, mN, mO, aB, mP, mQ, mR, mS, mT, mU, mV, bw int32
	var bx, by, bz, bA, mW, eY, cR, eZ, e0, e1, mX, mY, cS, mZ, m0, m1 int32
	var e, f, g, h, i, j, m2, m3, m4, m5, m6, m7, x, m8, m9, na int32
	_, _ = jN, mG
	ad = 0
	e2 = m.G1
	if e2 == 2 {
		goto E
	}
	u = l0
	bB = l1
	K = l2
	o = l3
	aC = l4
	cT = ad
	cU = ad
	cV = ad
	k = ad
F:
	fg = m.G1
	if fg == 2 {
		goto G
	}
	d = ad
H:
	fn = m.G1
	if fn == 0 {
		goto I
	}
	aD = K
	c = cT
	p = cU
	aE = cV
J:
	fu = m.G1
	if fu == 0 {
		goto K
	}
	aF = aD
L:
	fw = m.G1
	if fw == 0 {
		goto M
	}
	aG = aF
N:
	fx = m.G1
	if fx|aG != 0 {
		goto O
	}
	L = o >> 1
P:
	fB = m.G1
	if fB == 0 {
		goto Q
	}
	aH = L
	ae = o
R:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(d == 1) != 0 {
		goto S
	}
	af = aH
T:
	ga = m.G1
	if ga != 0 {
		goto U
	}
	aM = base.B2i32(af == 2)
V:
	gb = m.G1
	if gb == 0 {
		goto W
	}
	aO = aM
	N = af
	ag = ae
X:
	gd = m.G1
	if ag != 0 {
		goto Y
	}
	dg = 1
Z:
	if dg != 0 {
		goto aa
	}
	aP = ag
ab:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(d == 3) != 0 {
		goto ac
	}
	O = aP
ad:
	gl = m.G1
	if gl == 0 {
		goto ae
	}
	dj = aO
af:
	ah = dj
	aQ = N
	ai = O
k:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(d == 4) != 0 {
		goto ag
	}
	bN = aQ
ah:
	gT = m.G1
	if gT == 0 {
		cj = ah
		n = bN
		ck = ai
		goto l
	}
	dr = ah
	bO = bN
	P = ai
ai:
	gU = m.G1
	if gU != 0 {
		goto aj
	}
	aS = base.B2i32(1 < uint32(c))
ak:
	gV = m.G1
	if gV == 0 {
		goto al
	}
	bP = aS
	aj = bO
am:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(d == 5) != 0 {
		goto an
	}
	aU = bP
ao:
	hI = m.G1
	if aU != 0 {
		goto ap
	}
	dT = 1
aq:
	if dT == 0 {
		a6 = aU
		l = aj
		q = P
		a7 = c
		r = k
		goto d
	}
	D = aU
	U = aj
b:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(d == 6) != 0 {
		goto ar
	}
	b3 = U
as:
	ie = m.G1
	if ie == 0 {
		cj = D
		n = b3
		ck = P
		goto l
	}
	d1 = D
	V = b3
	b4 = P
at:
	ig = m.G1
	if ig != 0 {
		goto au
	}
	aW = p + 28
av:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(d == 7) != 0 {
		goto aw
	}
	W = aW
ax:
	iQ = m.G1
	if iQ == 0 {
		goto ay
	}
	am = b4
az:
	iS = m.G1
	if am != 0 {
		goto aA
	}
	ee = 1
aB:
	if ee != 0 {
		goto aC
	}
	a0 = am
aD:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(d == 9) != 0 {
		goto aE
	}
	X = V
aF:
	eg = 1
	i0 = m.G1
	if i0 != 0 {
		goto aG
	}
	an = base.B2i32(X&eg == 0)
aH:
	i1 = m.G1
	if an|i1 == 0 {
		a1 = X >> (uint(eg) % 32)
		goto aI
	}
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(d == 10) != 0 {
		goto aJ
	}
	eh = X
aK:
	a1 = eh
aI:
	i5 = m.G1
	if i5 == 0 {
		goto aL
	}
	a2 = W
aM:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(d == 11) != 0 {
		goto aN
	}
	et = a1
aO:
	cj = a2
	n = et
	ck = an
l:
	jI = m.G1
	if jI == 0 {
		goto aP
	}
	aq = cj
	v = ck
	z = k
aQ:
	jJ = m.G1
	if jJ == 0 {
		goto aR
	}
aS:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(d == 12) != 0 {
		goto aT
	}
e:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(d == 13) != 0 {
		goto aU
	}
aV:
	jP = m.G1
	if jP == 0 {
		goto aW
	}
	cn = aq
	a5 = c
aX:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(d == 14) != 0 {
		goto aY
	}
aZ:
	a6 = cn
	l = n
	q = v
	a7 = a5
	r = z
d:
	jT = m.G1
	if jT == 0 {
		goto a0
	}
	Z = a6
	a8 = a7
a1:
	jU = m.G1
	if Z != 0 {
		goto a2
	}
	ew = 1
a3:
	if ew != 0 {
		goto a4
	}
	eK = Z
	H = a8
a5:
	ld = m.G1
	if ld == 0 {
		goto a6
	}
	I = eK
a7:
	lf = m.G1
	if I != 0 {
		goto a8
	}
	eL = 1
a9:
	if eL != 0 {
		goto ba
	}
bb:
	mU = m.G1
	if base.B2i32(mU == 0)|base.B2i32(d == 19) != 0 {
		goto bc
	}
bd:
	bw = I
	bx = l
	by = q
	bz = H
	bA = r
f:
	mW = m.G1
	if mW == 0 {
		goto be
	}
	eY = bw
	cR = bx
	eZ = by
	e0 = bz
	e1 = bA
bf:
	mX = m.G1
	if mX == 0 {
		goto bg
	}
	cS = eY
bh:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(d == 20) != 0 {
		goto bi
	}
bj:
	m1 = m.G1
	if m1 == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 36
	e6 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(t)))
	e8 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(t)+16))
	fb = *(*int32)(unsafe.Add(a, uint32(t)+20))
	fc = *(*int32)(unsafe.Add(a, uint32(t)+24))
	fd = *(*int32)(unsafe.Add(a, uint32(t)+28))
	fe = *(*int32)(unsafe.Add(a, uint32(t)+32))
	ff = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = e7
	bB = ff
	K = e8
	o = e9
	aC = fa
	cT = fb
	cU = fc
	cV = fd
	k = fe
	goto F
a:
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = j
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 + 4
	m7 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(x))) = e
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = i
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na + 36
	m.StepsLeft = b
	return 0
G:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	d = fm
	goto H
I:
	fo = m.G0
	cW = fo - 32
	m.G0 = cW
	cX = *(*int32)(unsafe.Add(a, uint32(K)))
	if cX&8192 != 0 {
		goto bl
	}
	fp = *(*int32)(unsafe.Add(a, uint32(K+20)))
	fq = *(*int32)(unsafe.Add(a, uint32(K+12)))
	cY = fp
	cZ = fq
bm:
	fr = m.G0
	c0 = *(*int32)(unsafe.Add(a, _consts[47]))
	if c0 != 0 {
		bC = c0
		goto m
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(fr-16)+12)) = c1
	c2 = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(c1+28)))
	if c3 == c2 {
		bC = c2
		goto m
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c3+12)))
	bC = fs
m:
	ft = *(*int32)(unsafe.Add(a, uint32(bC+312)))
	aD = base.B2i32(ft == 2)
	c = cZ
	p = cW
	aE = cY
	goto J
bl:
	cY = K + 12
	cZ = int32(uint32(cX)>>15) & 127
	goto bm
K:
	if aD != 0 {
		bw = u
		bx = aD
		by = o
		bz = c
		bA = k
		goto f
	}
	fv = base.B2i32(c <= 0)
	if c <= 0 {
		bw = u
		bx = fv
		by = o
		bz = c
		bA = k
		goto f
	}
	aF = base.B2i32(o == 2)
	goto L
M:
	if aF != 0 {
		dr = u
		bO = aF
		P = o
		goto ai
	}
	aG = base.B2i32(o&1 == 0)
	goto N
O:
	fy = m.G1
	c4 = 0
	if base.B2i32(fy == c4)|base.B2i32(d == c4) != 0 {
		goto bn
	}
	c5 = aG
bo:
	L = c5
	goto P
bn:
	m.StepsLeft = b - 1
	fz = Fn7407(m, o)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		e = u
		f = aG
		g = o
		h = c
		i = k
		j = 0
		goto a
	}
	c5 = fz
	goto bo
Q:
	c6 = base.B2i32(L < 0)
	if L < 0 {
		eY = u
		cR = L
		eZ = c6
		e0 = c
		e1 = k
		goto bf
	}
	aH = L + 1
	ae = c6
	goto R
S:
	c7 = 1
	fD = m.G1
	if fD == 2 {
		goto bp
	}
	aJ = u
	bD = aH
	bE = c7
	bF = c7
bq:
	fM = m.G1
	if fM == 2 {
		goto br
	}
	bG = 0
bs:
	fT = m.G1
	c8 = 0
	if base.B2i32(fT == c8)|base.B2i32(bG == c8) != 0 {
		goto bt
	}
	aK = aJ
bu:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(bG == 1) != 0 {
		goto bv
	}
	da = aK
bw:
	fZ = m.G1
	if fZ == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	de = 1
	f9 = m.G1
	if f9 == de {
		e = u
		f = aH
		g = ae
		h = c
		i = k
		j = de
		goto a
	}
	af = dd
	goto T
bp:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 16
	fH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(aI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aJ = fI
	bD = fJ
	bE = fK
	bF = fL
	goto bq
o:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = dc
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = db
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bF
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 16
	dd = 0
	goto n
br:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	bG = fS
	goto bs
bt:
	bH = 0
	m.StepsLeft = b - 1
	fU = Fn11387(m, aJ, bD, bE, bH, bF, bH)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		db = aJ
		dc = bH
		goto o
	}
	aK = fU
	goto bu
bv:
	m.StepsLeft = b - 1
	fX = Fn11391(m, aK)
	a = m.M
	b = m.StepsLeft
	c9 = 1
	fY = m.G1
	if fY == c9 {
		db = aK
		dc = c9
		goto o
	}
	da = fX
	goto bw
bx:
	dd = da
	goto n
U:
	aM = u
	goto V
W:
	if aM != 0 {
		ah = aM
		aQ = af
		ai = ae
		goto k
	}
	m.StepsLeft = b - 1
	aN = Fn3994(m, af, 0)
	a = m.M
	b = m.StepsLeft
	df = base.B2i32(aN == 2)
	if aN == 2 {
		ah = df
		aQ = aN
		ai = ae
		goto k
	}
	gc = *(*int32)(unsafe.Add(a, _consts[49]))
	aO = df
	N = aN
	ag = gc
	goto X
Y:
	dg = gd
	goto Z
aa:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(d == 2) != 0 {
		goto by
	}
	bI = ag
bz:
	gh = m.G1
	if gh == 0 {
		goto bA
	}
bB:
	aP = bI
	goto ab
by:
	m.StepsLeft = b - 1
	gf = Fn9946(m, 25246549, 4)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		e = aO
		f = N
		g = ag
		h = c
		i = k
		j = 2
		goto a
	}
	bI = gf
	goto bz
bA:
	*(*int32)(unsafe.Add(a, _consts[49])) = bI
	goto bB
ac:
	dh = 0
	m.StepsLeft = b - 1
	gj = Fn10834(m, N, aP, dh, dh)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		e = aO
		f = N
		g = aP
		h = c
		i = k
		j = 3
		goto a
	}
	O = gj
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = O
	di = base.B2i32(O != 2)
	if O != 2 {
		d1 = di
		V = N
		b4 = O
		goto at
	}
	dj = di
	goto af
ag:
	dk = 0
	gn = m.G1
	if gn == 2 {
		goto bC
	}
	aR = 25383910
	bK = 9
	dl = dk
bD:
	gw = m.G1
	if gw == 2 {
		goto bE
	}
	dm = dk
bF:
	gD = m.G1
	if gD == 0 {
		goto bG
	}
	bL = dl
bH:
	gF = m.G1
	dn = 0
	if base.B2i32(gF == dn)|base.B2i32(dm == dn) != 0 {
		goto bI
	}
	dp = aR
bJ:
	gI = m.G1
	if gI == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gS = m.G1
	if gS == 1 {
		e = ah
		f = aQ
		g = ai
		h = c
		i = k
		j = 4
		goto a
	}
	bN = dq
	goto ah
bC:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 12
	gs = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(bJ)))
	gu = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	aR = gt
	bK = gu
	dl = gv
	goto bD
bL:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = do
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aR
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = bL
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 12
	dq = 0
	goto p
bE:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	dm = gC
	goto bF
bG:
	gE = *(*int32)(unsafe.Add(a, _consts[8]))
	bL = gE
	goto bH
bI:
	do = 0
	m.StepsLeft = b - 1
	gG = Fn9504(m, bL, aR, bK, do)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		goto bL
	}
	dp = gG
	goto bJ
bK:
	dq = dp
	goto p
aj:
	aS = dr
	goto ak
al:
	if aS != 0 {
		D = aS
		U = bO
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(aE)))
	gW = base.B2i32(y == 0)
	if y == 0 {
		D = gW
		U = y
		goto b
	}
	ds = y & 3
	if ds != 0 {
		D = ds
		U = y
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(y)))
	du = base.B2i32(dt&31 != 5)
	if dt&31 != 5 {
		D = du
		U = y
		goto b
	}
	bP = du
	aj = y
	goto am
an:
	Q = 0
	gY = m.G1
	if gY == 2 {
		goto bM
	}
	B = aj
	aT = 10
	dv = Q
	dw = Q
	dx = Q
	dy = Q
bN:
	g9 = m.G1
	if g9 == 2 {
		goto bO
	}
	bQ = Q
bP:
	hg = m.G1
	hh = m.G1
	if hh != 0 {
		goto bQ
	}
	hi = m.G0
	dz = 16
	dA = hi - dz
	m.G0 = dA
	dB = B + dz
	hj = *(*int32)(unsafe.Add(a, uint32(B+12)))
	dC = *(*int32)(unsafe.Add(a, uint32(B)))
	if dC&8192 != 0 {
		goto bR
	}
	dD = dB
bS:
	dE = 127
	dF = int32(uint32(dC)>>22) & dE
	bR = dF
	ak = dA
	S = dD
	C = hj
	dG = base.B2i32(dF != dE)
bT:
	if dG != 0 {
		goto bU
	}
	dH = 1
bV:
	bS = 0
	hl = m.G1
	if base.B2i32(hl == bS)|base.B2i32(bQ == bS) != 0 {
		goto bW
	}
	dI = bS
bX:
	if dI != 0 {
		goto bY
	}
	bT = bR
bZ:
	ho = m.G1
	if ho == 0 {
		goto b0
	}
	al = B
b1:
	hq = m.G1
	if hq == 0 {
		goto b2
	}
	bV = bT
	bW = S
	bX = C
b3:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(bQ == 1) != 0 {
		goto b4
	}
	bY = al
b5:
	hw = m.G1
	if hw != 0 {
		goto b6
	}
	dM = base.B2i32(bY == aT)
b7:
	bZ = dM
q:
	hx = m.G1
	if hx == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hH = m.G1
	if hH == 1 {
		e = bP
		f = aj
		g = P
		h = c
		i = k
		j = 5
		goto a
	}
	aU = dS
	goto ao
bM:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 24
	g2 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(g2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(R)))
	g4 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	g6 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	g8 = *(*int32)(unsafe.Add(a, uint32(R)+20))
	B = g3
	aT = g4
	dv = g5
	dw = g8
	dx = g6
	dy = g7
	goto bN
s:
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = dR
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 4
	hD = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(T))) = dN
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = dO
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = dP
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = dQ
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = ak
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 24
	dS = 0
	goto r
bO:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	bQ = hf
	goto bP
bQ:
	bR = dv
	ak = dw
	S = dx
	C = dy
	dG = Q
	goto bT
bR:
	hk = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = hk
	goto bS
bU:
	dH = hg
	goto bV
bW:
	dI = dH
	goto bX
bY:
	m.StepsLeft = b - 1
	hm = Fn4561(m, B)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		dN = B
		dO = bR
		dP = S
		dQ = C
		dR = 0
		goto s
	}
	bT = hm
	goto bZ
b0:
	m.StepsLeft = b - 1
	hp = Fn4568(m, bT)
	a = m.M
	b = m.StepsLeft
	al = hp
	goto b1
b2:
	dJ = 0
	if C == dJ {
		bZ = dJ
		goto q
	}
	bU = *(*int32)(unsafe.Add(a, uint32(al+12)))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bU
	if bU != 1 {
		dK = C - 1
		hs = base.I32_rem_s(dK, bU)
		bV = S + (dK - hs)
		bW = S + C
		bX = ak + 12
		goto b3
	}
	hr = int32(*(*int8)(unsafe.Add(a, uint32(S+C-1))))
	bZ = base.B2i32(aT == hr)
	goto q
b4:
	m.StepsLeft = b - 1
	hu = Fn4606(m, bV, bW, bX, al)
	a = m.M
	b = m.StepsLeft
	dL = 1
	hv = m.G1
	if hv == dL {
		dN = al
		dO = bV
		dP = bW
		dQ = bX
		dR = dL
		goto s
	}
	bY = hu
	goto b5
b6:
	dM = bY
	goto b7
b8:
	m.G0 = ak + 16
	dS = bZ
	goto r
ap:
	dT = hI
	goto aq
ar:
	b0 = 0
	hK = m.G1
	if hK == 2 {
		goto b9
	}
	aV = b0
	dV = b0
ca:
	hR = m.G1
	if hR == 2 {
		goto cb
	}
	dW = b0
cc:
	hY = m.G1
	if hY == 0 {
		goto cd
	}
	b1 = dV
ce:
	h0 = m.G1
	dX = 0
	if base.B2i32(h0 == dX)|base.B2i32(dW == dX) != 0 {
		goto cf
	}
	dY = aV
cg:
	h3 = m.G1
	if h3 == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	id = m.G1
	if id == 1 {
		e = D
		f = U
		g = P
		h = c
		i = k
		j = 6
		goto a
	}
	b3 = d0
	goto as
b9:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 8
	hO = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(dU)))
	hQ = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	aV = hP
	dV = hQ
	goto ca
ci:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = b2
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aV
	*(*int32)(unsafe.Add(a, uint32(dZ)+4)) = b1
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 8
	d0 = 0
	goto t
cb:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	dW = hX
	goto cc
cd:
	m.StepsLeft = b - 1
	hZ = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	b1 = hZ
	goto ce
cf:
	b2 = 0
	m.StepsLeft = b - 1
	h1 = Fn9473(m, b2, b2, aV, b1)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		goto ci
	}
	dY = h1
	goto cg
ch:
	d0 = dY
	goto t
au:
	aW = d1
	goto av
aw:
	b5 = 0
	ii = m.G1
	if ii == 2 {
		goto cj
	}
	aX = aW
	d2 = b5
	d3 = b5
ck:
	iq = m.G1
	if iq == 2 {
		goto cl
	}
	d4 = b5
cm:
	ix = m.G1
	if ix == 0 {
		goto cn
	}
	aY = d2
	E = d3
co:
	iy = m.G1
	if iy == 0 {
		goto cp
	}
	b9 = aY
cq:
	iz = m.G1
	d7 = 0
	if base.B2i32(iz == d7)|base.B2i32(d4 == d7) != 0 {
		goto cr
	}
	aZ = E
cs:
	iC = m.G1
	if iC == 0 {
		goto ct
	}
	d8 = b9
cu:
	d9 = d8
	ea = aZ
cv:
	iE = m.G1
	if iE == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	iP = m.G1
	if iP == 1 {
		e = aW
		f = V
		g = b4
		h = c
		i = k
		j = 7
		goto a
	}
	W = ed
	goto ax
cj:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 12
	im = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(im)))
	in = *(*int32)(unsafe.Add(a, uint32(b6)))
	io = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	aX = in
	d2 = ip
	d3 = io
	goto ck
cx:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = 0
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aX
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = b9
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 12
	ed = 0
	goto u
cl:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 4
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	d4 = iw
	goto cm
cn:
	d5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = base.B2i32(d5 == 0)
	E = d5
	goto co
cp:
	if aY != 0 {
		b8 = aY
		goto v
	}
	d6 = E & 3
	if d6 != 0 {
		b8 = d6
		goto v
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if b7&31 == 5 {
		d9 = b7
		ea = E
		goto cv
	}
	b8 = b7
v:
	b9 = b8
	goto cq
cr:
	m.StepsLeft = b - 1
	iA = Fn7622(m, E, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		goto cx
	}
	aZ = iA
	goto cs
ct:
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ
	iD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	d8 = iD
	goto cu
cw:
	eb = ea + 16
	if d9&8192 != 0 {
		goto cy
	}
	ec = eb
cz:
	ed = ec
	goto u
cy:
	iF = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = iF
	goto cz
ay:
	iR = *(*int32)(unsafe.Add(a, _consts[50]))
	am = iR
	goto az
aA:
	ee = iS
	goto aB
aC:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(d == 8) != 0 {
		goto cA
	}
	cb = am
cB:
	iW = m.G1
	if iW == 0 {
		goto cC
	}
cD:
	a0 = cb
	goto aD
cA:
	m.StepsLeft = b - 1
	iU = Fn9946(m, 25226375, 6)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		e = W
		f = V
		g = am
		h = c
		i = k
		j = 8
		goto a
	}
	cb = iU
	goto cB
cC:
	*(*int32)(unsafe.Add(a, _consts[50])) = cb
	goto cD
aE:
	ef = 0
	m.StepsLeft = b - 1
	iY = Fn10834(m, V, a0, ef, ef)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		e = W
		f = V
		g = a0
		h = c
		i = k
		j = 9
		goto a
	}
	X = iY
	goto aF
aG:
	an = a0
	goto aH
aJ:
	m.StepsLeft = b - 1
	i3 = Fn7407(m, X)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		e = W
		f = X
		g = an
		h = c
		i = k
		j = 10
		goto a
	}
	eh = i3
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = a1
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = W
	a2 = p + 16
	goto aM
aN:
	a3 = 0
	i7 = m.G1
	if i7 == 2 {
		goto cE
	}
	cc = 25383902
	a4 = a2
	ei = a3
	cd = a3
	ej = a3
cF:
	jh = m.G1
	if jh == 2 {
		goto cG
	}
	ce = a3
cH:
	jo = m.G1
	if jo == 0 {
		goto cI
	}
	cg = ei
	ch = ej
cJ:
	jp = m.G1
	el = 0
	if base.B2i32(jp == el)|base.B2i32(ce == el) != 0 {
		goto cK
	}
	Y = cg
cL:
	js = m.G1
	if js == 0 {
		goto cM
	}
	ci = cd
cN:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(ce == 1) != 0 {
		goto cO
	}
cP:
	jx = m.G1
	if jx == 0 {
		goto cQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	jH = m.G1
	if jH == 1 {
		e = a2
		f = a1
		g = an
		h = c
		i = k
		j = 11
		goto a
	}
	et = es
	goto aO
cE:
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja - 20
	jb = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(jb)))
	jc = *(*int32)(unsafe.Add(a, uint32(ao)))
	jd = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	je = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	jg = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cc = jc
	a4 = jg
	ei = jd
	cd = je
	ej = jf
	goto cF
x:
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = er
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 4
	jD = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = cc
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ep
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = eq
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = ch
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 20
	es = 0
	goto w
cG:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 4
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	ce = jn
	goto cH
cI:
	ek = m.G0
	cf = ek - 16
	m.G0 = cf
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = a4
	cg = ek
	ch = cf
	goto cJ
cK:
	m.StepsLeft = b - 1
	jq = Fn9511(m, 120)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		ep = cg
		eq = cd
		er = 0
		goto x
	}
	Y = jq
	goto cL
cM:
	em = Y + 16
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if jt&32 != 0 {
		goto cR
	}
	en = em
cS:
	ci = en
	goto cN
cR:
	ju = *(*int32)(unsafe.Add(a, uint32(em)))
	en = ju
	goto cS
cO:
	m.StepsLeft = b - 1
	Fn9362(m, Y, ci, cc, a4)
	a = m.M
	b = m.StepsLeft
	eo = 1
	jw = m.G1
	if jw == eo {
		ep = Y
		eq = ci
		er = eo
		goto x
	}
	goto cP
cQ:
	m.G0 = ch + 16
	es = Y
	goto w
aP:
	eu = n + 4
	cl = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(eu))) = cl
	aq = eu
	v = cl
	z = base.B2i32(cl == 0)
	goto aQ
aR:
	if z != 0 {
		goto e
	}
	if v&3 != 0 {
		goto e
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5606(m, n, v)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		e = aq
		f = n
		g = v
		h = c
		i = z
		j = 12
		goto a
	}
	goto e
aU:
	m.StepsLeft = b - 1
	jN = Fn6334(m, c, aE, n)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		e = aq
		f = n
		g = v
		h = c
		i = z
		j = 13
		goto a
	}
	goto aV
aW:
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aq))) = F
	jQ = base.B2i32(F == 0)
	if F == 0 {
		a6 = jQ
		l = n
		q = v
		a7 = F
		r = z
		goto d
	}
	cm = F & 3
	if cm != 0 {
		a6 = cm
		l = n
		q = v
		a7 = F
		r = z
		goto d
	}
	cn = cm
	a5 = F
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn5606(m, n, a5)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		e = cn
		f = n
		g = v
		h = a5
		i = z
		j = 14
		goto a
	}
	goto aZ
a0:
	ev = 2
	Z = base.B2i32(aC == ev)
	a8 = ev
	goto a1
a2:
	ew = jU
	goto a3
a4:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(d == 15) != 0 {
		goto cT
	}
	ba = a8
cU:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(d == 16) != 0 {
		goto cV
	}
	eJ = Z
cW:
	eK = eJ
	H = ba
	goto a5
cT:
	jW = m.G1
	if jW == 2 {
		goto cX
	}
	a9 = aC
cY:
	j3 = m.G1
	j4 = m.G1
	if j4 == 2 {
		goto cZ
	}
	ex = 0
c0:
	if base.B2i32(j3 == 0)|base.B2i32(ex == 0) != 0 {
		goto c1
	}
	ey = a9
c2:
	kd = m.G1
	if kd == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ko = m.G1
	if ko == 1 {
		e = Z
		f = l
		g = q
		h = a8
		i = r
		j = 15
		goto a
	}
	ba = eA
	goto cU
cX:
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ - 4
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	a9 = j2
	goto cY
c4:
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = 0
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	ez = 4
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + ez
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = a9
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + ez
	eA = 0
	goto y
cZ:
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 - 4
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	ex = ka
	goto c0
c1:
	m.StepsLeft = b - 1
	kb = Fn7622(m, a9, 20, 25238873, 3393)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		goto c4
	}
	ey = kb
	goto c2
c3:
	eA = ey
	goto y
cV:
	bb = 0
	kq = m.G1
	if kq == 2 {
		goto c5
	}
	s = ba
	eB = bb
	eC = bb
	G = bb
c6:
	kz = m.G1
	if kz == 2 {
		goto c7
	}
	ar = bb
c8:
	kG = m.G1
	if kG == 0 {
		goto c9
	}
	w = eB
	aa = eC
da:
	kI = m.G1
	if kI == 0 {
		goto db
	}
	bd = s
	be = aa
dc:
	kJ = m.G1
	eG = 0
	if base.B2i32(kJ == eG)|base.B2i32(ar == eG) != 0 {
		goto dd
	}
	ab = bd
de:
	kM = m.G1
	if kM == 0 {
		goto df
	}
	as = be
	at = G
dg:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(ar == 1) != 0 {
		goto dh
	}
	bf = ab
di:
	kR = m.G1
	if kR == 0 {
		goto dj
	}
	ac = bf
	au = as
	av = at
g:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(ar == 2) != 0 {
		goto dk
	}
dl:
	kW = m.G1
	if kW == 0 {
		goto dm
	}
	cp = ac
	cq = au
	cr = av
z:
	kX = m.G1
	if kX == 0 {
		goto dn
	}
	cs = cp
do:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(ar == 3) != 0 {
		goto dp
	}
dq:
	k2 = m.G1
	if k2 == 0 {
		goto dr
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	lc = m.G1
	if lc == 1 {
		e = Z
		f = l
		g = q
		h = ba
		i = r
		j = 16
		goto a
	}
	eJ = eI
	goto cW
c5:
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt - 16
	ku = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(ku)))
	kv = *(*int32)(unsafe.Add(a, uint32(bc)))
	kw = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	kx = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ky = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	s = kv
	eB = ky
	eC = kw
	G = kx
	goto c6
c:
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = bj
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + 4
	k8 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bg
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = bi
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + 16
	eI = 0
	goto A
c7:
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC - 4
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	ar = kF
	goto c8
c9:
	kH = m.G0
	co = kH - 16
	m.G0 = co
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = s
	w = co
	aa = base.B2i32(s&255 == 14)
	goto da
db:
	if aa == 0 {
		goto ds
	}
	eF = aa
dt:
	bd = w + 12
	be = eF
	goto dc
ds:
	if s == 0 {
		ac = s
		au = aa
		av = G
		goto g
	}
	if s&3 != 0 {
		ac = s
		au = aa
		av = G
		goto g
	}
	eD = *(*int32)(unsafe.Add(a, uint32(s)))
	eE = base.B2i32(eD&31 != 20)
	if eD&31 != 20 {
		ac = s
		au = eE
		av = G
		goto g
	}
	eF = eE
	goto dt
dd:
	m.StepsLeft = b - 1
	kK = Fn9969(m, bd)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		bg = bd
		bh = be
		bi = G
		bj = 0
		goto c
	}
	ab = kK
	goto de
df:
	if ab == 0 {
		cp = ab
		cq = be
		cr = G
		goto z
	}
	kN = *(*int32)(unsafe.Add(a, _consts[52]))
	as = kN
	at = w + 8
	goto dg
dh:
	m.StepsLeft = b - 1
	kP = Fn9383(m, as, ab, at)
	a = m.M
	b = m.StepsLeft
	eH = 1
	kQ = m.G1
	if kQ == eH {
		bg = ab
		bh = as
		bi = at
		bj = eH
		goto c
	}
	bf = kP
	goto di
dj:
	kS = base.B2i32(bf == 0)
	if bf == 0 {
		cp = kS
		cq = as
		cr = at
		goto z
	}
	kT = *(*int32)(unsafe.Add(a, uint32(w)+8))
	m.G0 = w + 16
	eI = kT
	goto A
dk:
	m.StepsLeft = b - 1
	Fn5039(m, ac, 20)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		bg = ac
		bh = au
		bi = av
		bj = 2
		goto c
	}
	goto dl
dm:
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	kY = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(w))) = kY
	kZ = *(*int32)(unsafe.Add(a, _consts[10]))
	cs = kZ
	goto do
dp:
	m.StepsLeft = b - 1
	Fn5036(m, cs, 25386519, w)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		bg = cs
		bh = cq
		bi = cr
		bj = 3
		goto c
	}
	goto dq
dr:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	le = *(*int32)(unsafe.Add(a, _consts[1]))
	I = base.B2i32(bB != le)
	goto a7
a8:
	eL = lf
	goto a9
ba:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(d == 17) != 0 {
		goto du
	}
dv:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(d == 18) != 0 {
		goto dw
	}
dx:
	mT = m.G1
	if mT == 0 {
		bw = I
		bx = l
		by = q
		bz = H
		bA = r
		goto f
	}
	goto bb
du:
	ct = 0
	lh = m.G1
	if lh == 2 {
		goto dy
	}
	bl = l
	eM = ct
	cv = ct
dz:
	lp = m.G1
	if lp == 2 {
		goto dA
	}
	bm = ct
dB:
	lw = m.G1
	if lw == 0 {
		goto dC
	}
	aw = eM
dD:
	ly = m.G1
	eO = 0
	if base.B2i32(ly == eO)|base.B2i32(bm == eO) != 0 {
		goto dE
	}
	ax = bl
dF:
	lB = m.G1
	if lB != 0 {
		goto dG
	}
	bn = base.B2i32(ax == -1)
dH:
	lC = m.G1
	if lC == 0 {
		goto dI
	}
	bp = ax
dJ:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(bm == 1) != 0 {
		goto dK
	}
dL:
	lI = m.G1
	if lI == 0 {
		goto dM
	}
	bq = bp
B:
	lJ = m.G1
	if lJ == 0 {
		goto dN
	}
	cw = bq
dO:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(bm == 2) != 0 {
		goto dP
	}
dQ:
	lO = m.G1
	if lO == 0 {
		goto dR
	}
C:
	lY = m.G1
	if lY == 1 {
		e = I
		f = l
		g = q
		h = H
		i = r
		j = 17
		goto a
	}
	goto dv
dy:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 12
	ll = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ll)))
	lm = *(*int32)(unsafe.Add(a, uint32(cu)))
	ln = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	lo = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	bl = lm
	eM = lo
	cv = ln
	goto dz
h:
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = cz
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + 4
	lU = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cx
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = cy
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX + 12
	goto C
dA:
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls - 4
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	bm = lv
	goto dB
dC:
	lx = m.G0
	eN = lx - 16
	m.G0 = eN
	aw = eN
	goto dD
dE:
	m.StepsLeft = b - 1
	lz = Fn4561(m, bl)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		cx = bl
		cy = cv
		cz = 0
		goto h
	}
	ax = lz
	goto dF
dG:
	bn = cv
	goto dH
dI:
	if bn != 0 {
		lF = *(*int32)(unsafe.Add(a, _consts[0]))
		bp = lF
		goto dJ
	}
	if 3 <= uint32(ax) {
		goto dS
	}
dT:
	m.G0 = aw + 16
	goto C
dS:
	m.StepsLeft = b - 1
	bo = Fn4568(m, ax)
	a = m.M
	b = m.StepsLeft
	lD = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	if lD != 1 {
		bq = bo
		goto B
	}
	m.StepsLeft = b - 1
	lE = Fn4558(m, bo)
	a = m.M
	b = m.StepsLeft
	if lE != 0 {
		bq = bo
		goto B
	}
	goto dT
dK:
	m.StepsLeft = b - 1
	Fn5036(m, bp, 25186911, 0)
	a = m.M
	b = m.StepsLeft
	eP = 1
	lH = m.G1
	if lH == eP {
		cx = bp
		cy = bn
		cz = eP
		goto h
	}
	goto dL
dM:
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	lK = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = lK
	lL = *(*int32)(unsafe.Add(a, _consts[53]))
	cw = lL
	goto dO
dP:
	m.StepsLeft = b - 1
	Fn5036(m, cw, 25205852, aw)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == 1 {
		cx = cw
		cy = bn
		cz = 2
		goto h
	}
	goto dQ
dR:
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	ay = 0
	l5 = m.G1
	if l5 == 2 {
		goto dU
	}
	A = l
	cB = ay
	eQ = ay
	cC = ay
	cD = ay
dV:
	mf = m.G1
	if mf == 2 {
		goto dW
	}
	br = ay
dX:
	mm = m.G1
	if mm == 0 {
		goto dY
	}
	J = eQ
dZ:
	mo = m.G1
	eR = 0
	if base.B2i32(mo == eR)|base.B2i32(br == eR) != 0 {
		goto d0
	}
	bs = cB
d1:
	mr = m.G1
	if mr == 0 {
		goto d2
	}
	cF = cC
	bt = cD
d3:
	ms = m.G1
	if ms == 0 {
		goto d4
	}
	bu = A
	bv = bs
	aA = cF
d5:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(br == 1) != 0 {
		goto d6
	}
	cH = bu
d7:
	mC = m.G1
	if mC == 0 {
		goto d8
	}
	cI = cH
	cJ = bv
	eW = aA
d9:
	mD = m.G1
	if mD == 0 {
		goto ea
	}
	cK = cI
	cL = eW
eb:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(br == 2) != 0 {
		goto ec
	}
i:
	mI = m.G1
	if mI == 0 {
		goto ed
	}
D:
	mS = m.G1
	if mS == 1 {
		e = I
		f = l
		g = q
		h = H
		i = r
		j = 18
		goto a
	}
	goto dx
dU:
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 - 20
	l9 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(l9)))
	ma = *(*int32)(unsafe.Add(a, uint32(az)))
	mb = *(*int32)(unsafe.Add(a, uint32(az)+12))
	mc = *(*int32)(unsafe.Add(a, uint32(az)+16))
	md = *(*int32)(unsafe.Add(a, uint32(az)+8))
	me = *(*int32)(unsafe.Add(a, uint32(az)+4))
	A = ma
	cB = md
	eQ = me
	cC = mb
	cD = mc
	goto dV
j:
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = cQ
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN + 4
	mO = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = cM
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = cO
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = cP
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR + 20
	goto D
dW:
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi - 4
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	br = ml
	goto dX
dY:
	mn = m.G0
	cE = mn - 16
	m.G0 = cE
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = A
	J = cE
	goto dZ
d0:
	m.StepsLeft = b - 1
	mp = Fn8346(m)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == 1 {
		cM = A
		cN = cB
		cO = cC
		cP = cD
		cQ = 0
		goto j
	}
	bs = mp
	goto d1
d2:
	eS = *(*int32)(unsafe.Add(a, _consts[54]))
	cF = eS
	bt = base.B2i32(bs == eS)
	goto d3
d4:
	if bt == 0 {
		goto ee
	}
ef:
	eU = A + 16
	mv = *(*int32)(unsafe.Add(a, uint32(A+12)))
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if mw&32 != 0 {
		goto eg
	}
	eV = eU
eh:
	my = *(*int32)(unsafe.Add(a, _consts[55]))
	bu = my
	bv = eV
	aA = mv
	goto d5
ee:
	mt = *(*int32)(unsafe.Add(a, uint32(cF+12)))
	eT = *(*int32)(unsafe.Add(a, uint32(mt+8)))
	mu = base.B2i32(0 <= eT)
	if 0 <= eT {
		cI = A
		cJ = bs
		eW = mu
		goto d9
	}
	goto ef
eg:
	mx = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = mx
	goto eh
d6:
	cG = 1
	m.StepsLeft = b - 1
	mA = Fn12637(m, bv, cG, aA, bu)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == cG {
		cM = bu
		cN = bv
		cO = aA
		cP = bt
		cQ = cG
		goto j
	}
	cH = mA
	goto d7
d8:
	if uint32(aA) <= uint32(cH) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = J + 8
	goto i
ea:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cI
	mE = *(*int32)(unsafe.Add(a, _consts[56]))
	cK = mE
	cL = J + 12
	goto eb
ec:
	eX = 1
	m.StepsLeft = b - 1
	mG = Fn10953(m, cJ, cK, eX, cL)
	a = m.M
	b = m.StepsLeft
	mH = m.G1
	if mH == eX {
		cM = cK
		cN = cJ
		cO = cL
		cP = bt
		cQ = 2
		goto j
	}
	goto i
ed:
	m.G0 = J + 16
	goto D
bc:
	m.StepsLeft = b - 1
	Fn5049(m, l, H)
	a = m.M
	b = m.StepsLeft
	mV = m.G1
	if mV == 1 {
		e = I
		f = l
		g = q
		h = H
		i = r
		j = 19
		goto a
	}
	goto bd
be:
	m.G0 = p + 32
	m.StepsLeft = b
	return 2
bg:
	*(*int32)(unsafe.Add(a, uint32(p))) = cR
	mY = *(*int32)(unsafe.Add(a, _consts[10]))
	cS = mY
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn5036(m, cS, 25358696, p)
	a = m.M
	b = m.StepsLeft
	m0 = m.G1
	if m0 == 1 {
		e = cS
		f = cR
		g = eZ
		h = e0
		i = e1
		j = 20
		goto a
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5528(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, fp, fq, fr, fs, ft, z, fu, fv, fw, fx, fy, fz, fA, t, c2 int32
	var U, V, o, W, c3, fB, fC, fD, fE, fF, fG, fH, d, fI, fJ, c4 int32
	var O, w, fK, fL, c5, c6, aE, bz, q, fM, X, c7, bA, bB, bC, fN int32
	var c8, fO, fP, r, c9, fQ, da, fR, bD, fS, F, Y, fT, db, fU, aF int32
	var fV, fW, fX, fY, fZ, aG, f0, f1, f2, f3, G, dc, dd, de, f4, f5 int32
	var f6, f7, f8, f9, ga, df, gb, gc, bE, dg, Z, gd, ge, bF, aH, bG int32
	var bH, gf, dh, gg, gh, aI, gi, di, gj, gk, bI, gl, gm, gn, gp, gq int32
	var gr, aJ, gs, gt, gu, dj, dk, gv, bJ, gw, aa, gx, aK, gy, gz, gA int32
	var gB, gC, ab, gD, gE, gF, gG, gH, bK, aL, dl, bL, dm, gI, gJ, gK int32
	var gL, gM, gN, gO, bM, gP, dn, bN, bO, bP, gQ, do, gR, gS, P, gT int32
	var dp, gU, gV, dq, bQ, gW, dr, gX, gY, ds, dt, du, gZ, g0, g1, g2 int32
	var g3, g4, ac, g5, g6, g7, dv, g8, bR, g9, e, aM, ha, dw, ad, hb int32
	var hc, hd, he, hf, ae, hg, hh, hi, hj, hk, aN, dx, dy, dz, dA, hl int32
	var hm, hn, ho, hp, hq, hr, aO, hs, ht, dB, dC, dD, bS, hu, hv, af int32
	var ag, ah, aP, hw, dE, aQ, hx, dF, hy, hz, ai, hA, dG, Q, dH, hB int32
	var dI, aR, hC, hD, dJ, hE, R, hF, bT, hG, aS, hH, hI, bU, hJ, hK int32
	var dK, hL, bV, bW, bX, bY, hM, hN, hO, hP, hQ, hR, aj, hS, hT, hU int32
	var dL, hV, ak, hW, hX, hY, c, hZ, aT, h0, h1, h2, h3, h4, aU, h5 int32
	var h6, h7, h8, H, dM, dN, dO, h9, ia, ib, ic, id, ie, ig, dP, ih int32
	var ii, bZ, dQ, al, ij, ik, b0, aV, b1, b2, il, dR, im, in, aW, io int32
	var dS, ip, iq, b3, ir, is, it, iu, iv, iw, aX, ix, iy, iz, dT, iA int32
	var aY, iB, dU, iC, iD, iE, iF, iG, b4, iH, iI, iJ, b5, am, b6, iK int32
	var iL, iM, iN, iO, iP, iQ, b7, iR, iS, aZ, iT, dV, dW, iU, iV, a0 int32
	var iW, iX, b8, iY, iZ, dX, i0, dY, i1, dZ, d0, d1, i2, i3, i4, i5 int32
	var i6, i7, b9, i8, i9, ja, d2, jb, ca, jc, d3, jd, je, cb, jf, d4 int32
	var jg, jh, ji, jj, jk, cc, jl, jm, jn, cd, an, ce, jo, jp, jq, jr int32
	var js, jt, ju, cf, jv, jw, a1, jx, d5, d6, jy, jz, a2, jA, jB, cg int32
	var jC, jD, d7, jE, d8, jF, d9, ea, eb, jG, jH, jI, jJ, jK, jL, ch int32
	var jM, jN, jO, ec, jP, ci, jQ, ed, jR, jS, cj, jT, jU, jV, I, jW int32
	var a3, jX, ee, jY, jZ, ef, j0, a4, j1, eg, j2, j3, j4, j5, j6, a5 int32
	var j7, j8, j9, ka, ck, cl, ao, eh, kb, kc, kd, ke, kf, kg, kh, ei int32
	var ki, kj, cm, cn, kk, ej, kl, km, ek, kn, ko, kp, kq, kr, ks, kt int32
	var a6, ku, kv, kw, el, kx, em, ky, en, eo, u, co, S, s, kz, kA int32
	var kB, ep, kC, kD, a7, kE, eq, kF, kG, kH, kI, kJ, cp, kK, kL, kM int32
	var cq, ap, cr, kN, kO, kP, kQ, kR, kS, kT, cs, kU, kV, a8, kW, er int32
	var es, kX, kY, a9, kZ, k0, ct, k1, k2, et, k3, eu, k4, ev, ew, ex int32
	var k5, k6, k7, k8, k9, la, cu, lb, lc, ld, ey, le, cv, lf, ez, lg int32
	var lh, eA, li, lj, ba, lk, ll, lm, A, ln, aq, lo, ar, lp, lq, lr int32
	var ls, lt, lu, lv, lw, lx, bb, ly, lz, lA, lB, lC, lD, lE, lF, eB int32
	var eC, lG, lH, eD, lI, lJ, lK, lL, lM, lN, eE, lO, lP, lQ, lR, lS int32
	var eF, lT, eG, as, lU, lV, eH, lW, lX, lY, lZ, l1, bc, l2, l3, l4 int32
	var l5, cw, cx, at, eI, l6, l7, l8, l9, ma, mb, mc, eJ, md, me, cy int32
	var cz, mf, eK, mg, mh, eL, mi, mj, mk, ml, mm, mn, mo, bd, mp, mq int32
	var mr, eM, ms, cA, mt, eN, B, mu, be, mv, eO, mw, mx, eP, my, bf int32
	var mz, eQ, mA, mB, mC, mD, mE, bg, mF, mG, mH, mI, cB, cC, au, eR int32
	var mJ, mK, mL, mM, mN, mO, mP, eS, mQ, mR, cD, cE, mS, eT, mT, mU int32
	var eU, mV, mW, mX, mY, mZ, m0, m1, bh, m2, m3, m4, eV, m5, cF, m6 int32
	var cG, av, m7, cH, m8, m9, na, nb, nc, cI, nd, ne, nf, bi, bj, aw int32
	var ng, nh, ni, nj, nk, nl, nm, C, nn, eW, cJ, no, np, bk, nq, nr int32
	var eX, ns, v, nt, nu, ax, nv, eY, nw, nx, ny, eZ, T, nz, nA, cK int32
	var nB, e0, e1, bl, nC, nD, nE, bm, nF, ay, cL, nG, nH, nI, az, nJ int32
	var nK, cM, nL, nM, nN, cN, nO, e2, e3, e4, nP, nQ, nR, e5, bn, nS int32
	var J, K, L, N, nT, nU, nV, nW, nX, nY, cO, nZ, n0, n1, e6, n2 int32
	var bo, n3, cP, n4, n5, n6, n7, n8, cQ, n9, oa, ob, cR, y, e7, oc int32
	var od, oe, of, og, oh, oi, cS, oj, ok, cT, e8, bp, ol, om, on, e9 int32
	var oo, op, cU, oq, cV, or, os, fa, ot, ou, fb, fc, ov, ow, ox, oy int32
	var oz, oA, cW, oB, oC, oD, oE, cX, aA, oF, fd, bq, fe, cY, cZ, c0 int32
	var oG, ff, oH, oI, fg, fh, fi, fj, c1, fk, fl, oJ, aB, br, bs, bt int32
	var bu, bv, oK, oL, oM, f, g, h, i, j, k, l, oN, oO, oP, oQ int32
	var oR, oS, D, oT, oU, oV int32
	var oW, p, oX, fm, bw, x, oY, fn, aC, bx, aD, fo, by, n int64
	_ = os
	E = 0
	fp = m.G1
	if fp == 2 {
		goto F
	}
	t = l0
	c2 = E
	U = E
	V = E
	o = E
	W = E
	c3 = E
	p = 0
G:
	fB = m.G1
	if fB == 2 {
		goto H
	}
	d = E
I:
	fI = m.G1
	if fI == 0 {
		goto J
	}
	O = c2
	w = c3
K:
	fK = m.G1
	if fK == 0 {
		goto L
	}
	aE = O
	bz = V
	q = W
M:
	fM = m.G1
	if fM == 0 {
		goto N
	}
	bB = U
	bC = bz
O:
	fN = m.G1
	c8 = 0
	if base.B2i32(fN == c8)|base.B2i32(d == c8) != 0 {
		goto P
	}
Q:
	fP = m.G1
	if fP == 0 {
		goto R
	}
	r = bB
	c9 = bC
S:
	fQ = m.G1
	if fQ == 0 {
		goto T
	}
	F = aE
	Y = c9
U:
	fT = m.G1
	if F != 0 {
		goto V
	}
	db = 1
W:
	if db != 0 {
		goto X
	}
	e = t
	aM = Y
Y:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(d == 3) != 0 {
		goto Z
	}
	ak = F
aa:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(d == 4) != 0 {
		goto ab
	}
	c = aM
ac:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(d == 5) != 0 {
		goto ad
	}
	aY = ak
ae:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(d == 6) != 0 {
		goto af
	}
	ca = aY
ag:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(d == 7) != 0 {
		goto ah
	}
	cb = ca
ai:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(d == 8) != 0 {
		goto aj
	}
	ci = cb
ak:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(d == 9) != 0 {
		goto al
	}
	cj = ci
am:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(d == 10) != 0 {
		goto an
	}
	I = q
ao:
	jW = m.G1
	if jW != 0 {
		goto ap
	}
	a3 = base.B2i32(I&1 == 0)
aq:
	jX = m.G1
	if a3|jX == 0 {
		goto ar
	}
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(d == 11) != 0 {
		goto as
	}
	fm = p
at:
	ef = a3
	bw = fm
au:
	j0 = m.G1
	if j0 == 0 {
		goto av
	}
	a4 = ef
aw:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(d == 12) != 0 {
		goto ax
	}
	em = a4
ay:
	ky = m.G1
	if ky == 0 {
		goto az
	}
	en = em
	eo = I
aA:
	u = en
	co = r
	S = o
	s = eo
	x = bw
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kz = m.G1
	if base.B2i32(kz == 0)|base.B2i32(d == 13) != 0 {
		goto aC
	}
	ep = co
aD:
	kC = m.G1
	if kC == 0 {
		goto aE
	}
	a7 = ep
aF:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(d == 14) != 0 {
		goto aG
	}
	cv = a7
aH:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(d == 15) != 0 {
		goto aI
	}
	eA = cv
aJ:
	li = m.G1
	if li == 0 {
		goto aK
	}
	ba = eA
aL:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(d == 16) != 0 {
		goto aM
	}
	A = S
aN:
	ln = m.G1
	if ln != 0 {
		goto aO
	}
	aq = u - 2
aP:
	lo = m.G1
	if lo == 0 {
		goto aQ
	}
	ar = aq
aR:
	lp = m.G1
	if lp|ar != 0 {
		goto aS
	}
	as = A >> 1
aT:
	lU = m.G1
	if lU == 0 {
		goto aU
	}
aV:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(d == 18) != 0 {
		goto aW
	}
	cA = ar
aX:
	mt = m.G1
	if mt == 0 {
		cX = cA
		aA = as
		aD = x
		goto h
	}
	eN = cA
	B = as
aY:
	mu = m.G1
	if mu != 0 {
		goto aZ
	}
	be = base.B2i32(B&1 == 0)
a0:
	mv = m.G1
	if be|mv == 0 {
		goto a1
	}
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(d == 19) != 0 {
		goto a2
	}
	fn = x
a3:
	eP = be
	aC = fn
a4:
	my = m.G1
	if my == 0 {
		goto a5
	}
	bf = eP
a6:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(d == 20) != 0 {
		goto a7
	}
	cF = bf
a8:
	m6 = m.G1
	if m6 == 0 {
		cX = cF
		aA = B
		aD = aC
		goto h
	}
	cG = cF
	av = B
	bx = aC
a9:
	m7 = m.G1
	if base.B2i32(m7 == 0)|base.B2i32(d == 21) != 0 {
		goto ba
	}
	bo = cG
bb:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(d == 22) != 0 {
		goto bc
	}
bd:
	cX = bo
	aA = av
	aD = bx
h:
	oF = m.G1
	if oF == 0 {
		goto be
	}
	cY = u
	cZ = cX
	c0 = s
bf:
	oG = m.G1
	if base.B2i32(oG == 0)|base.B2i32(d == 23) != 0 {
		goto bg
	}
	fg = e
bh:
	fh = fg
	fi = cY
	fj = cZ
	c1 = c
	fk = aA
	fl = c0
	fo = aD
bi:
	oJ = m.G1
	if oJ == 0 {
		goto bj
	}
	aB = fh
	br = fi
	bs = fj
	bt = c1
	bu = fk
	bv = fl
	by = fo
e:
	oK = m.G1
	if base.B2i32(oK == 0)|base.B2i32(d == 24) != 0 {
		goto bk
	}
bl:
	oM = m.G1
	if oM == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 36
	ft = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = *(*int32)(unsafe.Add(a, uint32(z)))
	fv = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(z)+16))
	fy = *(*int32)(unsafe.Add(a, uint32(z)+20))
	fz = *(*int32)(unsafe.Add(a, uint32(z)+24))
	oW = *(*int64)(unsafe.Add(a, uint32(z)+28))
	fA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	t = fu
	c2 = fA
	U = fv
	V = fw
	o = fy
	W = fx
	c3 = fz
	p = oW
	goto G
a:
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = l
	oP = m.G2
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = oR + 4
	oS = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(D)+28)) = n
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV + 36
	m.StepsLeft = b
	return 0
H:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	d = fH
	goto I
J:
	fJ = m.G0
	c4 = fJ + -64
	m.G0 = c4
	O = base.B2i32(t == 0)
	w = c4
	goto K
L:
	if O != 0 {
		aB = t
		br = O
		bs = U
		bt = V
		bu = o
		bv = W
		by = p
		goto e
	}
	if t&3 != 0 {
		aB = t
		br = O
		bs = U
		bt = V
		bu = o
		bv = W
		by = p
		goto e
	}
	fL = *(*int32)(unsafe.Add(a, uint32(t)))
	if fL&31 != 12 {
		aB = t
		br = O
		bs = U
		bt = V
		bu = o
		bv = W
		by = p
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(t+16)))
	c6 = c5 & -2
	aE = c6
	bz = c6
	q = c5
	goto M
N:
	X = bz
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = base.B2i32(X == 27748984)
	if X == 27748984 {
		r = c7
		c9 = X
		goto S
	}
	bA = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if bA != 0 {
		X = bA
		goto bn
	}
	bB = c7
	bC = bA
	goto O
P:
	m.StepsLeft = b - 1
	Fn5076(m, aE, 27748984)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		f = t
		g = aE
		h = bB
		i = bC
		j = o
		k = q
		n = p
		l = 0
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	da = t + 20
	if q&1 == 0 {
		goto bo
	}
	bD = da
bp:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(bD+144))))
	F = fS
	Y = bD
	goto U
bo:
	fR = *(*int32)(unsafe.Add(a, uint32(da)))
	bD = fR
	goto bp
V:
	db = fT
	goto W
X:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(d == 1) != 0 {
		goto bq
	}
	bJ = t
br:
	gw = m.G1
	if gw == 0 {
		goto bs
	}
	aa = bJ
bt:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(d == 2) != 0 {
		goto bu
	}
	bR = Y
bv:
	g9 = m.G1
	if g9 == 0 {
		fh = aa
		fi = F
		fj = r
		c1 = bR
		fk = o
		fl = q
		fo = p
		goto bi
	}
	e = aa
	aM = bR
	goto Y
bq:
	aF = 0
	fV = m.G1
	if fV == 2 {
		goto bw
	}
	G = t
	dc = aF
	dd = aF
	de = aF
bx:
	f4 = m.G1
	if f4 == 2 {
		goto by
	}
	df = aF
bz:
	gb = m.G1
	if gb == 0 {
		goto bA
	}
	bF = G
	aH = dc
	bG = dd
	bH = de
bB:
	gf = m.G1
	dh = 0
	if base.B2i32(gf == dh)|base.B2i32(df == dh) != 0 {
		goto bC
	}
	aI = aH
bD:
	gi = m.G1
	if gi == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dk = 1
	gv = m.G1
	if gv == dk {
		f = t
		g = F
		h = r
		i = Y
		j = o
		k = q
		n = p
		l = dk
		goto a
	}
	bJ = dj
	goto br
bw:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 16
	fZ = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	f1 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	G = f0
	dc = f1
	dd = f3
	de = f2
	goto bx
bF:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = 0
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bF
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bG
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 16
	dj = 0
	goto i
by:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	df = ga
	goto bz
bA:
	gc = m.G0
	bE = gc - 16
	m.G0 = bE
	if G == 0 {
		goto j
	}
	if G&3 != 0 {
		goto j
	}
	Z = G + 4
c:
	gd = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.StepsLeft = b - 1
	ge = Fn7578(m, gd)
	a = m.M
	b = m.StepsLeft
	bF = 0
	aH = ge
	bG = bE + 15
	bH = bE
	goto bB
j:
	switch G {
	case 0:
		Z = 28506244
		goto c
	default:
	case 2:
		goto bG
	case 6:
		goto bH
	}
	if G&1 != 0 {
		goto bI
	}
	dg = 28507740
bJ:
	Z = dg
	goto c
bH:
	Z = 28506240
	goto c
bG:
	Z = 28506236
	goto c
bI:
	dg = 28506172
	goto bJ
bC:
	m.StepsLeft = b - 1
	gg = Fn10559(m, aH, bG, 4920)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		goto bF
	}
	aI = gg
	goto bD
bE:
	if aI == 2 {
		bI = bF
		goto k
	}
	di = aI + 16
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+1)))
	if gj&32 == 0 {
		bI = di
		goto k
	}
	gk = *(*int32)(unsafe.Add(a, uint32(di)))
	bI = gk
k:
	m.G0 = bH + 16
	dj = bI
	goto i
bs:
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = bJ
	aa = w + 48
	goto bt
bu:
	aK = 0
	gy = m.G1
	if gy == 2 {
		goto bK
	}
	bK = 25331341
	aL = aa
	dl = aK
	bL = aK
	dm = aK
bL:
	gI = m.G1
	if gI == 2 {
		goto bM
	}
	bM = aK
bN:
	gP = m.G1
	if gP == 0 {
		goto bO
	}
	bO = dl
	bP = dm
bP:
	gQ = m.G1
	do = 0
	if base.B2i32(gQ == do)|base.B2i32(bM == do) != 0 {
		goto bQ
	}
	P = bO
bR:
	gT = m.G1
	if gT == 0 {
		goto bS
	}
	bQ = bL
bT:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(bM == 1) != 0 {
		goto bU
	}
bV:
	gY = m.G1
	if gY == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	g8 = m.G1
	if g8 == 1 {
		f = aa
		g = F
		h = r
		i = Y
		j = o
		k = q
		n = p
		l = 2
		goto a
	}
	bR = dv
	goto bv
bK:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 20
	gC = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(gC)))
	gD = *(*int32)(unsafe.Add(a, uint32(ab)))
	gE = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	gH = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bK = gD
	aL = gH
	dl = gE
	bL = gF
	dm = gG
	goto bL
m:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = du
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bK
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ds
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = dt
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = bP
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 20
	dv = 0
	goto l
bM:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 4
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	bM = gO
	goto bN
bO:
	dn = m.G0
	bN = dn - 16
	m.G0 = bN
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = aL
	bO = dn
	bP = bN
	goto bP
bQ:
	m.StepsLeft = b - 1
	gR = Fn9511(m, 120)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		ds = bO
		dt = bL
		du = 0
		goto m
	}
	P = gR
	goto bR
bS:
	dp = P + 16
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if gU&32 != 0 {
		goto bX
	}
	dq = dp
bY:
	bQ = dq
	goto bT
bX:
	gV = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = gV
	goto bY
bU:
	m.StepsLeft = b - 1
	Fn9362(m, P, bQ, bK, aL)
	a = m.M
	b = m.StepsLeft
	dr = 1
	gX = m.G1
	if gX == dr {
		ds = P
		dt = bQ
		du = dr
		goto m
	}
	goto bV
bW:
	m.G0 = bP + 16
	dv = P
	goto l
Z:
	dw = 2
	ad = 0
	hb = m.G1
	if hb == dw {
		goto bZ
	}
	aN = dw
	dx = ad
	dy = ad
	dz = ad
	dA = ad
b0:
	hl = m.G1
	if hl == 2 {
		goto b1
	}
	aO = ad
b2:
	hs = m.G1
	if hs == 0 {
		goto b3
	}
	af = dx
	ag = dy
	ah = dz
	aP = dA
b4:
	hw = m.G1
	if hw == 0 {
		goto b5
	}
	aQ = aN
b6:
	hx = m.G1
	dF = 0
	if base.B2i32(hx == dF)|base.B2i32(aO == dF) != 0 {
		goto b7
	}
	ai = af
b8:
	hA = m.G1
	if hA == 0 {
		goto b9
	}
	Q = aQ
	dH = ai
ca:
	hB = m.G1
	if hB == 0 {
		goto cb
	}
	aR = dH
cc:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(aO == 1) != 0 {
		goto cd
	}
	R = aR
ce:
	hF = m.G1
	if hF == 0 {
		goto cf
	}
	bT = ag
cg:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(aO == 2) != 0 {
		goto ch
	}
	bU = Q
ci:
	hJ = m.G1
	if hJ == 0 {
		goto cj
	}
ck:
	dK = R
cl:
	hL = m.G1
	if hL == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hV = m.G1
	if hV == 1 {
		f = e
		g = F
		h = r
		i = aM
		j = o
		k = q
		n = p
		l = 3
		goto a
	}
	ak = dL
	goto aa
bZ:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 20
	hf = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = *(*int32)(unsafe.Add(a, uint32(ae)))
	hh = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	hj = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	hk = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aN = hg
	dx = hk
	dy = hh
	dz = hi
	dA = hj
	goto b0
f:
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = bY
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 4
	hR = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bV
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = aP
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 20
	dL = 0
	goto n
b1:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	aO = hr
	goto b2
b3:
	ht = m.G0
	dB = ht - 16
	m.G0 = dB
	dC = aN + 17
	dD = 24
	if uint32(dD) < uint32(dC) {
		goto cn
	}
	bS = dD
co:
	m.StepsLeft = b - 1
	hu = Fn5755(m, bS)
	a = m.M
	b = m.StepsLeft
	hv = *(*int32)(unsafe.Add(a, _consts[8]))
	af = base.B2i32(hu == 0)
	ag = bS
	ah = dB
	aP = hv
	goto b4
cn:
	bS = dC
	goto co
b5:
	if af != 0 {
		Q = aN
		dH = af
		goto ca
	}
	m.StepsLeft = b - 1
	dE = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = dE
	aQ = dE
	goto b6
b7:
	m.StepsLeft = b - 1
	hy = Fn5601(m, aQ, aP, 5, ag)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		bV = aQ
		bW = af
		bX = ag
		bY = 0
		goto f
	}
	ai = hy
	goto b8
b9:
	dG = 0
	*(*uint8)(unsafe.Add(a, uint32(ai+16))) = uint8(dG)
	*(*int32)(unsafe.Add(a, uint32(ai+12))) = dG
	dK = ai
	goto cl
cb:
	m.StepsLeft = b - 1
	dI = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = dI
	aR = dI
	goto cc
cd:
	m.StepsLeft = b - 1
	hD = Fn5601(m, aR, aP, 8197, 24)
	a = m.M
	b = m.StepsLeft
	dJ = 1
	hE = m.G1
	if hE == dJ {
		bV = Q
		bW = aR
		bX = ag
		bY = dJ
		goto f
	}
	R = hD
	goto ce
cf:
	*(*int32)(unsafe.Add(a, uint32(R+20))) = Q
	*(*int64)(unsafe.Add(a, uint32(R+12))) = 0
	bT = R + 16
	goto cg
ch:
	aS = 1
	m.StepsLeft = b - 1
	hH = Fn5803(m, aS, Q, aS, aS)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == aS {
		bV = Q
		bW = R
		bX = bT
		bY = 2
		goto f
	}
	bU = hH
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	hK = 0
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(hK)
	goto ck
cm:
	m.G0 = ah + 16
	dL = dK
	goto n
ab:
	m.StepsLeft = b - 1
	hX = Fn9518(m, ak, 25332956, 2)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		f = e
		g = ak
		h = r
		i = aM
		j = o
		k = q
		n = p
		l = 4
		goto a
	}
	c = hX
	goto ac
ad:
	aT = 0
	h0 = m.G1
	if h0 == 2 {
		goto cp
	}
	H = e
	dM = aT
	dN = aT
	dO = aT
cq:
	h9 = m.G1
	if h9 == 2 {
		goto cr
	}
	dP = aT
cs:
	ih = m.G1
	if ih == 0 {
		goto ct
	}
	b0 = H
	aV = dM
	b1 = dN
	b2 = dO
cu:
	il = m.G1
	dR = 0
	if base.B2i32(il == dR)|base.B2i32(dP == dR) != 0 {
		goto cv
	}
	aW = aV
cw:
	io = m.G1
	if io == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iA = m.G1
	if iA == 1 {
		f = e
		g = ak
		h = r
		i = c
		j = o
		k = q
		n = p
		l = 5
		goto a
	}
	aY = dT
	goto ae
cp:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 16
	h4 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	h6 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	h8 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	H = h5
	dM = h6
	dN = h8
	dO = h7
	goto cq
cy:
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(is))) = 0
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 4
	iw = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = b0
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = b1
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 16
	dT = 0
	goto o
cr:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 4
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	dP = ig
	goto cs
ct:
	ii = m.G0
	bZ = ii - 16
	m.G0 = bZ
	if H == 0 {
		goto p
	}
	if H&3 != 0 {
		goto p
	}
	al = H + 4
d:
	ij = *(*int32)(unsafe.Add(a, uint32(al)))
	m.StepsLeft = b - 1
	ik = Fn7578(m, ij)
	a = m.M
	b = m.StepsLeft
	b0 = 0
	aV = ik
	b1 = bZ + 15
	b2 = bZ
	goto cu
p:
	switch H {
	case 0:
		al = 28506244
		goto d
	default:
	case 2:
		goto cz
	case 6:
		goto cA
	}
	if H&1 != 0 {
		goto cB
	}
	dQ = 28507740
cC:
	al = dQ
	goto d
cA:
	al = 28506240
	goto d
cz:
	al = 28506236
	goto d
cB:
	dQ = 28506172
	goto cC
cv:
	m.StepsLeft = b - 1
	im = Fn10559(m, aV, b1, 4920)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		goto cy
	}
	aW = im
	goto cw
cx:
	if aW == 2 {
		b3 = b0
		goto q
	}
	dS = aW + 16
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+1)))
	if ip&32 == 0 {
		b3 = dS
		goto q
	}
	iq = *(*int32)(unsafe.Add(a, uint32(dS)))
	b3 = iq
q:
	m.G0 = b2 + 16
	dT = b3
	goto o
af:
	dU = 0
	iC = m.G1
	if iC == 2 {
		goto cD
	}
	b5 = c
	am = aY
	b6 = dU
cE:
	iK = m.G1
	if iK == 2 {
		goto cF
	}
	b7 = dU
cG:
	iR = m.G1
	if iR == 0 {
		goto cH
	}
	aZ = b5
cI:
	iT = m.G1
	dV = 0
	if base.B2i32(iT == dV)|base.B2i32(b7 == dV) != 0 {
		goto cJ
	}
cK:
	iV = m.G1
	if iV == 0 {
		goto cL
	}
	a0 = aZ
cM:
	iW = m.G1
	if iW == 0 {
		goto cN
	}
	b8 = b6
cO:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(b7 == 1) != 0 {
		goto cP
	}
	dY = a0
cQ:
	i1 = m.G1
	if i1 == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jb = m.G1
	if jb == 1 {
		f = e
		g = aY
		h = r
		i = c
		j = o
		k = q
		n = p
		l = 6
		goto a
	}
	ca = d2
	goto ag
cD:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 12
	iG = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(iG)))
	iH = *(*int32)(unsafe.Add(a, uint32(b4)))
	iI = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	b5 = iH
	am = iI
	b6 = iJ
	goto cE
s:
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = d1
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 4
	i7 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = dZ
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = d0
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 12
	d2 = 0
	goto r
cF:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 4
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	b7 = iQ
	goto cG
cH:
	if am != 0 {
		a0 = b5
		goto cM
	}
	iS = *(*int32)(unsafe.Add(a, _consts[10]))
	aZ = iS
	goto cI
cJ:
	dW = 0
	m.StepsLeft = b - 1
	Fn5036(m, aZ, 25235067, dW)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		dZ = aZ
		d0 = b6
		d1 = dW
		goto s
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	m.StepsLeft = b - 1
	iX = Fn12676(m, am)
	a = m.M
	b = m.StepsLeft
	b8 = iX
	goto cO
cP:
	m.StepsLeft = b - 1
	iZ = Fn9518(m, a0, am, b8)
	a = m.M
	b = m.StepsLeft
	dX = 1
	i0 = m.G1
	if i0 == dX {
		dZ = a0
		d0 = b8
		d1 = dX
		goto s
	}
	dY = iZ
	goto cQ
cR:
	d2 = dY
	goto r
ah:
	d3 = 1
	m.StepsLeft = b - 1
	jd = Fn9518(m, c, 25384374, d3)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == d3 {
		f = e
		g = ca
		h = r
		i = c
		j = o
		k = q
		n = p
		l = 7
		goto a
	}
	cb = jd
	goto ai
aj:
	d4 = 0
	jg = m.G1
	if jg == 2 {
		goto cS
	}
	cd = c
	an = 25172645
	ce = d4
cT:
	jo = m.G1
	if jo == 2 {
		goto cU
	}
	cf = d4
cV:
	jv = m.G1
	if jv == 0 {
		goto cW
	}
	a1 = cd
cX:
	jx = m.G1
	d5 = 0
	if base.B2i32(jx == d5)|base.B2i32(cf == d5) != 0 {
		goto cY
	}
cZ:
	jz = m.G1
	if jz == 0 {
		goto c0
	}
	a2 = a1
c1:
	jA = m.G1
	if jA == 0 {
		goto c2
	}
	cg = ce
c3:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(cf == 1) != 0 {
		goto c4
	}
	d8 = a2
c5:
	jF = m.G1
	if jF == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jP = m.G1
	if jP == 1 {
		f = e
		g = cb
		h = r
		i = c
		j = o
		k = q
		n = p
		l = 8
		goto a
	}
	ci = ec
	goto ak
cS:
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj - 12
	jk = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(jk)))
	jl = *(*int32)(unsafe.Add(a, uint32(cc)))
	jm = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	cd = jl
	an = jm
	ce = jn
	goto cT
u:
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = eb
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK + 4
	jL = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = d9
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = ea
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + 12
	ec = 0
	goto t
cU:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 4
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	cf = ju
	goto cV
cW:
	if an != 0 {
		a2 = cd
		goto c1
	}
	jw = *(*int32)(unsafe.Add(a, _consts[10]))
	a1 = jw
	goto cX
cY:
	d6 = 0
	m.StepsLeft = b - 1
	Fn5036(m, a1, 25235067, d6)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		d9 = a1
		ea = ce
		eb = d6
		goto u
	}
	goto cZ
c0:
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	m.StepsLeft = b - 1
	jB = Fn12676(m, an)
	a = m.M
	b = m.StepsLeft
	cg = jB
	goto c3
c4:
	m.StepsLeft = b - 1
	jD = Fn9518(m, a2, an, cg)
	a = m.M
	b = m.StepsLeft
	d7 = 1
	jE = m.G1
	if jE == d7 {
		d9 = a2
		ea = cg
		eb = d7
		goto u
	}
	d8 = jD
	goto c5
c6:
	ec = d8
	goto t
al:
	ed = 1
	m.StepsLeft = b - 1
	jR = Fn9518(m, c, 25332948, ed)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == ed {
		f = e
		g = ci
		h = r
		i = c
		j = o
		k = q
		n = p
		l = 9
		goto a
	}
	cj = jR
	goto am
an:
	m.StepsLeft = b - 1
	jU = Fn5511(m, e)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		f = e
		g = cj
		h = r
		i = c
		j = o
		k = q
		n = p
		l = 10
		goto a
	}
	I = jU
	goto ao
ap:
	a3 = cj
	goto aq
ar:
	ee = I >> 1
	ef = ee
	bw = base.I64_extend_i32_s(ee)
	goto au
as:
	m.StepsLeft = b - 1
	oX = Fn7436(m, I)
	a = m.M
	b = m.StepsLeft
	jZ = m.G1
	if jZ == 1 {
		f = e
		g = a3
		h = r
		i = c
		j = o
		k = I
		n = p
		l = 11
		goto a
	}
	fm = oX
	goto at
av:
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = bw
	a4 = w + 32
	goto aw
ax:
	eg = 0
	j2 = m.G1
	if j2 == 2 {
		goto c7
	}
	ck = c
	cl = 25170446
	ao = a4
	eh = eg
c8:
	kb = m.G1
	if kb == 2 {
		goto c9
	}
	ei = eg
da:
	ki = m.G1
	if ki == 0 {
		goto db
	}
	cn = eh
dc:
	kk = m.G1
	ej = 0
	if base.B2i32(kk == ej)|base.B2i32(ei == ej) != 0 {
		goto dd
	}
	ek = ao
de:
	kn = m.G1
	if kn == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	kx = m.G1
	if kx == 1 {
		f = e
		g = a4
		h = r
		i = c
		j = o
		k = I
		n = bw
		l = 12
		goto a
	}
	em = el
	goto ay
c7:
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 - 16
	j6 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	j8 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	ka = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	ck = j7
	cl = j8
	ao = j9
	eh = ka
	goto c8
dg:
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = 0
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks + 4
	kt = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = ck
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = cn
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw + 16
	el = 0
	goto v
c9:
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke - 4
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ei = kh
	goto da
db:
	kj = m.G0
	cm = kj - 16
	m.G0 = cm
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = ao
	cn = cm
	goto dc
dd:
	m.StepsLeft = b - 1
	kl = Fn9357(m, ck, cl, ao)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		goto dg
	}
	ek = kl
	goto de
df:
	m.G0 = cn + 16
	el = ek
	goto v
az:
	en = 1
	eo = 27749068
	goto aA
aC:
	m.StepsLeft = b - 1
	kA = Fn9518(m, c, 25384331, 2)
	a = m.M
	b = m.StepsLeft
	kB = m.G1
	if kB == 1 {
		f = e
		g = u
		h = co
		i = c
		j = S
		k = s
		n = x
		l = 13
		goto a
	}
	ep = kA
	goto aD
aE:
	kD = *(*int32)(unsafe.Add(a, uint32(s-4)))
	a7 = kD
	goto aF
aG:
	eq = 0
	kF = m.G1
	if kF == 2 {
		goto dh
	}
	cq = c
	ap = a7
	cr = eq
di:
	kN = m.G1
	if kN == 2 {
		goto dj
	}
	cs = eq
dk:
	kU = m.G1
	if kU == 0 {
		goto dl
	}
	a8 = cq
dm:
	kW = m.G1
	er = 0
	if base.B2i32(kW == er)|base.B2i32(cs == er) != 0 {
		goto dn
	}
do:
	kY = m.G1
	if kY == 0 {
		goto dp
	}
	a9 = a8
dq:
	kZ = m.G1
	if kZ == 0 {
		goto dr
	}
	ct = cr
ds:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(cs == 1) != 0 {
		goto dt
	}
	eu = a9
du:
	k4 = m.G1
	if k4 == 0 {
		goto dv
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	le = m.G1
	if le == 1 {
		f = e
		g = u
		h = a7
		i = c
		j = S
		k = s
		n = x
		l = 14
		goto a
	}
	cv = ey
	goto aH
dh:
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI - 12
	kJ = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kK = *(*int32)(unsafe.Add(a, uint32(cp)))
	kL = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	kM = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	cq = kK
	ap = kL
	cr = kM
	goto di
x:
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = ex
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + 4
	la = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ev
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = ew
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + 12
	ey = 0
	goto w
dj:
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ - 4
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	cs = kT
	goto dk
dl:
	if ap != 0 {
		a9 = cq
		goto dq
	}
	kV = *(*int32)(unsafe.Add(a, _consts[10]))
	a8 = kV
	goto dm
dn:
	es = 0
	m.StepsLeft = b - 1
	Fn5036(m, a8, 25235067, es)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		ev = a8
		ew = cr
		ex = es
		goto x
	}
	goto do
dp:
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	m.StepsLeft = b - 1
	k0 = Fn12676(m, ap)
	a = m.M
	b = m.StepsLeft
	ct = k0
	goto ds
dt:
	m.StepsLeft = b - 1
	k2 = Fn9518(m, a9, ap, ct)
	a = m.M
	b = m.StepsLeft
	et = 1
	k3 = m.G1
	if k3 == et {
		ev = a9
		ew = ct
		ex = et
		goto x
	}
	eu = k2
	goto du
dv:
	ey = eu
	goto w
aI:
	ez = 1
	m.StepsLeft = b - 1
	lg = Fn9518(m, c, 25332948, ez)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == ez {
		f = e
		g = u
		h = cv
		i = c
		j = S
		k = s
		n = x
		l = 15
		goto a
	}
	eA = lg
	goto aJ
aK:
	lj = *(*int32)(unsafe.Add(a, uint32(s)))
	ba = lj
	goto aL
aM:
	m.StepsLeft = b - 1
	ll = m.T0[ba].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	lm = m.G1
	if lm == 1 {
		f = e
		g = u
		h = ba
		i = c
		j = S
		k = s
		n = x
		l = 16
		goto a
	}
	A = ll
	goto aN
aO:
	aq = ba
	goto aP
aQ:
	switch aq {
	case 0:
	default:
		cG = aq
		av = A
		bx = x
		goto a9
	case 4:
		eN = aq
		B = A
		goto aY
	}
	ar = base.B2i32(A&1 == 0)
	goto aR
aS:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(d == 17) != 0 {
		goto dw
	}
	eG = A
dx:
	as = eG
	goto aT
dw:
	lr = m.G1
	if lr == 2 {
		goto dy
	}
	bb = A
dz:
	ly = m.G1
	lz = m.G1
	if lz == 2 {
		goto dA
	}
	eB = 0
dB:
	if base.B2i32(ly == 0)|base.B2i32(eB == 0) != 0 {
		goto dC
	}
	eD = bb
dD:
	lI = m.G1
	if lI == 0 {
		goto dE
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lT = m.G1
	if lT == 1 {
		f = e
		g = u
		h = ar
		i = c
		j = A
		k = s
		n = x
		l = 17
		goto a
	}
	eG = eF
	goto dx
dy:
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 4
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	bb = lx
	goto dz
dF:
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = eC
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	eE = 4
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN + eE
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = bb
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + eE
	eF = 0
	goto y
dA:
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC - 4
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	eB = lF
	goto dB
dC:
	eC = 0
	m.StepsLeft = b - 1
	lG = Fn7433(m, bb, eC)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		goto dF
	}
	eD = lG
	goto dD
dE:
	eF = eD
	goto y
aU:
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	goto aV
aW:
	eH = 0
	lW = m.G1
	if lW == 2 {
		goto dG
	}
	cw = c
	cx = 25226441
	at = w
	eI = eH
dH:
	l6 = m.G1
	if l6 == 2 {
		goto dI
	}
	eJ = eH
dJ:
	md = m.G1
	if md == 0 {
		goto dK
	}
	cz = eI
dL:
	mf = m.G1
	eK = 0
	if base.B2i32(mf == eK)|base.B2i32(eJ == eK) != 0 {
		goto dM
	}
	eL = at
dN:
	mi = m.G1
	if mi == 0 {
		goto dO
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ms = m.G1
	if ms == 1 {
		f = e
		g = u
		h = ar
		i = c
		j = as
		k = s
		n = x
		l = 18
		goto a
	}
	cA = eM
	goto aX
dG:
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ - 16
	l1 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	l2 = *(*int32)(unsafe.Add(a, uint32(bc)))
	l3 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	l4 = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	l5 = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	cw = l2
	cx = l3
	at = l4
	eI = l5
	goto dH
dP:
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = 0
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 4
	mo = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = cw
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = cz
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 16
	eM = 0
	goto z
dI:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 4
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	eJ = mc
	goto dJ
dK:
	me = m.G0
	cy = me - 16
	m.G0 = cy
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = at
	cz = cy
	goto dL
dM:
	m.StepsLeft = b - 1
	mg = Fn9357(m, cw, cx, at)
	a = m.M
	b = m.StepsLeft
	mh = m.G1
	if mh == 1 {
		goto dP
	}
	eL = mg
	goto dN
dO:
	m.G0 = cz + 16
	eM = eL
	goto z
aZ:
	be = eN
	goto a0
a1:
	eO = B >> 1
	eP = eO
	aC = base.I64_extend_i32_s(eO)
	goto a4
a2:
	m.StepsLeft = b - 1
	oY = Fn7436(m, B)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		f = e
		g = u
		h = be
		i = c
		j = B
		k = s
		n = x
		l = 19
		goto a
	}
	fn = oY
	goto a3
a5:
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = aC
	bf = w + 16
	goto a6
a7:
	eQ = 0
	mA = m.G1
	if mA == 2 {
		goto dQ
	}
	cB = c
	cC = 25170446
	au = bf
	eR = eQ
dR:
	mJ = m.G1
	if mJ == 2 {
		goto dS
	}
	eS = eQ
dT:
	mQ = m.G1
	if mQ == 0 {
		goto dU
	}
	cE = eR
dV:
	mS = m.G1
	eT = 0
	if base.B2i32(mS == eT)|base.B2i32(eS == eT) != 0 {
		goto dW
	}
	eU = au
dX:
	mV = m.G1
	if mV == 0 {
		goto dY
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m5 = m.G1
	if m5 == 1 {
		f = e
		g = u
		h = bf
		i = c
		j = B
		k = s
		n = aC
		l = 20
		goto a
	}
	cF = eV
	goto a8
dQ:
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD - 16
	mE = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(mE)))
	mF = *(*int32)(unsafe.Add(a, uint32(bg)))
	mG = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	mH = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	mI = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	cB = mF
	cC = mG
	au = mH
	eR = mI
	goto dR
dZ:
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = 0
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 + 4
	m1 = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = cB
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = cE
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 + 16
	eV = 0
	goto A
dS:
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM - 4
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	eS = mP
	goto dT
dU:
	mR = m.G0
	cD = mR - 16
	m.G0 = cD
	*(*int32)(unsafe.Add(a, uint32(cD)+12)) = au
	cE = cD
	goto dV
dW:
	m.StepsLeft = b - 1
	mT = Fn9357(m, cB, cC, au)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		goto dZ
	}
	eU = mT
	goto dX
dY:
	m.G0 = cE + 16
	eV = eU
	goto A
ba:
	cH = 0
	m8 = m.G1
	if m8 == 2 {
		goto d0
	}
	bi = av
	bj = cH
	aw = cH
d1:
	ng = m.G1
	if ng == 2 {
		goto d2
	}
	C = cH
d3:
	nn = m.G1
	eW = 0
	if base.B2i32(nn == eW)|base.B2i32(C == eW) != 0 {
		goto d4
	}
	bk = bi
d5:
	nq = m.G1
	if base.B2i32(nq == 0)|base.B2i32(C == 1) != 0 {
		goto d6
	}
	v = bk
d7:
	nt = m.G1
	if nt == 0 {
		goto d8
	}
	ax = bj
d9:
	nv = m.G1
	if ax != 0 {
		goto ea
	}
	eY = 1
eb:
	if eY != 0 {
		goto ec
	}
	T = ax
ed:
	nz = m.G1
	if nz == 0 {
		goto ee
	}
	cK = aw
ef:
	nB = m.G1
	if nB|cK == 0 {
		goto eg
	}
	bl = cK
eh:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(C == 3) != 0 {
		goto ei
	}
	bm = T
ej:
	nF = m.G1
	if nF == 0 {
		goto ek
	}
	ay = bm
	cL = bl
el:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(C == 4) != 0 {
		goto em
	}
	az = cL
en:
	nJ = m.G1
	if nJ == 0 {
		goto eo
	}
	cM = ay
ep:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(C == 5) != 0 {
		goto eq
	}
	cN = cM
er:
	nO = m.G1
	if cN != 0 {
		goto es
	}
	e2 = 1
et:
	if e2 == 0 {
		bn = v
		goto g
	}
	e3 = cN
	e4 = az
eu:
	nP = m.G1
	if base.B2i32(nP == 0)|base.B2i32(C == 6) != 0 {
		goto ev
	}
	e5 = v
ew:
	bn = e5
g:
	nS = m.G1
	if nS == 0 {
		goto ex
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	n2 = m.G1
	if n2 == 1 {
		f = e
		g = u
		h = cG
		i = c
		j = av
		k = s
		n = bx
		l = 21
		goto a
	}
	bo = e6
	goto bb
d0:
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb - 12
	nc = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(nc)))
	nd = *(*int32)(unsafe.Add(a, uint32(cI)))
	ne = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	nf = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	bi = nd
	bj = nf
	aw = ne
	goto d1
b:
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = N
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX + 4
	nY = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = J
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = L
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 + 12
	e6 = 0
	goto B
d2:
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj - 4
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	C = nm
	goto d3
d4:
	cJ = 0
	m.StepsLeft = b - 1
	no = Fn10953(m, bi, 2865, cJ, cJ)
	a = m.M
	b = m.StepsLeft
	np = m.G1
	if np == 1 {
		J = bi
		K = bj
		L = aw
		N = cJ
		goto b
	}
	bk = no
	goto d5
d6:
	m.StepsLeft = b - 1
	nr = Fn9546(m, bk)
	a = m.M
	b = m.StepsLeft
	eX = 1
	ns = m.G1
	if ns == eX {
		J = bk
		K = bj
		L = aw
		N = eX
		goto b
	}
	v = nr
	goto d7
d8:
	m.StepsLeft = b - 1
	nu = Fn4623(m)
	a = m.M
	b = m.StepsLeft
	ax = nu
	goto d9
ea:
	eY = nv
	goto eb
ec:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(C == 2) != 0 {
		goto ey
	}
	eZ = ax
ez:
	T = eZ
	goto ed
ey:
	m.StepsLeft = b - 1
	nx = Fn4619(m)
	a = m.M
	b = m.StepsLeft
	ny = m.G1
	if ny == 1 {
		J = v
		K = ax
		L = aw
		N = 2
		goto b
	}
	eZ = nx
	goto ez
ee:
	nA = *(*int32)(unsafe.Add(a, uint32(T+12)))
	cK = base.B2i32(nA != 1)
	goto ef
eg:
	m.StepsLeft = b - 1
	e0 = Fn4558(m, T)
	a = m.M
	b = m.StepsLeft
	e1 = base.B2i32(e0 == 0)
	if e0 == 0 {
		ay = T
		cL = e1
		goto el
	}
	bl = e1
	goto eh
ei:
	m.StepsLeft = b - 1
	nD = Fn9494(m, v)
	a = m.M
	b = m.StepsLeft
	nE = m.G1
	if nE == 1 {
		J = v
		K = T
		L = bl
		N = 3
		goto b
	}
	bm = nD
	goto ej
ek:
	if bm == 0 {
		e3 = bm
		e4 = bl
		goto eu
	}
	bn = v
	goto g
em:
	m.StepsLeft = b - 1
	nH = Fn4563(m, v)
	a = m.M
	b = m.StepsLeft
	nI = m.G1
	if nI == 1 {
		J = v
		K = ay
		L = cL
		N = 4
		goto b
	}
	az = nH
	goto en
eo:
	nK = base.B2i32(ay == az)
	if ay == az {
		bn = v
		goto g
	}
	cM = nK
	goto ep
eq:
	m.StepsLeft = b - 1
	nM = Fn9494(m, v)
	a = m.M
	b = m.StepsLeft
	nN = m.G1
	if nN == 1 {
		J = v
		K = cM
		L = az
		N = 5
		goto b
	}
	cN = nM
	goto er
es:
	e2 = nO
	goto et
ev:
	m.StepsLeft = b - 1
	nQ = Fn9640(m, v)
	a = m.M
	b = m.StepsLeft
	nR = m.G1
	if nR == 1 {
		J = v
		K = e3
		L = e4
		N = 6
		goto b
	}
	e5 = nQ
	goto ew
ex:
	e6 = bn
	goto B
bc:
	cP = 0
	n4 = m.G1
	if n4 == 2 {
		goto eA
	}
	cR = c
	y = bo
	e7 = cP
eB:
	oc = m.G1
	if oc == 2 {
		goto eC
	}
	cS = cP
eD:
	oj = m.G1
	if oj == 0 {
		goto eE
	}
	e8 = cP
	bp = e7
eF:
	ol = m.G1
	if ol == 0 {
		goto eG
	}
eH:
	on = m.G1
	e9 = 0
	if base.B2i32(on == e9)|base.B2i32(cS == e9) != 0 {
		goto eI
	}
	cU = y
eJ:
	oq = m.G1
	if oq == 0 {
		goto eK
	}
eL:
	cV = cU
eM:
	or = m.G1
	if base.B2i32(or == 0)|base.B2i32(cS == 1) != 0 {
		goto eN
	}
eO:
	ou = m.G1
	if ou == 0 {
		goto eP
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	oE = m.G1
	if oE == 1 {
		f = e
		g = u
		h = bo
		i = c
		j = av
		k = s
		n = bx
		l = 22
		goto a
	}
	goto bd
eA:
	n5 = m.G2
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n7 - 12
	n8 = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(n8)))
	n9 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	oa = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	cR = n9
	y = oa
	e7 = ob
	goto eB
D:
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = fc
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz + 4
	oA = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cR
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = fb
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = bp
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD + 12
	goto C
eC:
	od = m.G2
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(od))) = of - 4
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	cS = oi
	goto eD
eE:
	ok = m.G0
	cT = ok - 16
	m.G0 = cT
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = y
	e8 = base.B2i32(y == 0)
	bp = cT
	goto eF
eG:
	if e8 != 0 {
		goto E
	}
	if y&3 != 0 {
		goto E
	}
	om = *(*int32)(unsafe.Add(a, uint32(y)))
	if om&31 == 5 {
		cV = y
		goto eM
	}
E:
	goto eH
eI:
	m.StepsLeft = b - 1
	oo = Fn7622(m, y, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == 1 {
		fb = y
		fc = 0
		goto D
	}
	cU = oo
	goto eJ
eK:
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = cU
	goto eL
eN:
	m.StepsLeft = b - 1
	os = Fn9607(m, cR, cV)
	a = m.M
	b = m.StepsLeft
	fa = 1
	ot = m.G1
	if ot == fa {
		fb = cV
		fc = fa
		goto D
	}
	goto eO
eP:
	m.G0 = bp + 16
	goto C
be:
	fd = s + 8
	bq = u + 1
	fe = base.B2i32(bq != 13)
	if bq != 13 {
		u = bq
		co = fe
		S = aA
		s = fd
		x = aD
		goto aB
	}
	cY = bq
	cZ = fe
	c0 = fd
	goto bf
bg:
	ff = 1
	m.StepsLeft = b - 1
	oH = Fn9518(m, c, 25332089, ff)
	a = m.M
	b = m.StepsLeft
	oI = m.G1
	if oI == ff {
		f = e
		g = cY
		h = cZ
		i = c
		j = aA
		k = c0
		n = aD
		l = 23
		goto a
	}
	fg = oH
	goto bh
bj:
	m.G0 = w - -64
	m.StepsLeft = b
	return c1
bk:
	m.StepsLeft = b - 1
	Fn5077(m, aB, 25187558)
	a = m.M
	b = m.StepsLeft
	oL = m.G1
	if oL == 1 {
		f = aB
		g = br
		h = bs
		i = bt
		j = bu
		k = bv
		n = by
		l = 24
		goto a
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5762(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bs, bt, bu, bv, bw, j, bx, by, bz, bA, bB, bC, bD, bE, e int32
	var h, g, az, x, aA, ac, ad, bF, bG, bH, bI, bJ, bK, bL, i, bM int32
	var bN, aB, c, K, bO, bP, aC, aD, bQ, aE, aF, aG, ae, af, ag, ah int32
	var bR, aH, aI, bS, bT, bU, bV, bW, aJ, bX, bY, ai, L, bZ, b0, b1 int32
	var b2, b3, b4, b5, aK, b6, b7, aL, b8, aM, b9, ca, cb, cc, cd, ce int32
	var cf, cg, aN, ch, ci, cj, ck, cl, aj, ak, cm, aO, aP, f, aQ, d int32
	var cn, aR, co, cp, cq, cr, cs, aS, A, y, B, al, ct, C, cu, aT int32
	var cv, cw, aU, cx, aV, am, cy, cz, D, cA, cB, cC, cD, cE, aW, E int32
	var F, v, N, cF, cG, cH, cI, cJ, cK, aX, aY, aZ, z, cL, a0, cM int32
	var cN, cO, cP, cQ, a1, G, O, cR, cS, cT, cU, cV, cW, a2, H, P int32
	var cX, cY, cZ, a3, c0, an, c1, a4, Q, c2, c3, a5, a6, R, a7, c4 int32
	var I, c5, c6, c7, a8, c8, ao, a9, ba, bb, c9, S, ap, da, T, db int32
	var dc, dd, bc, aq, U, ar, de, V, df, bd, dg, be, dh, di, bf, dj int32
	var dk, bg, dl, bh, J, W, dm, dn, do, dp, as, bi, bj, dq, X, bk int32
	var bl, Y, dr, ds, bm, Z, dt, du, dv, bn, at, au, dw, dx, bo, bp int32
	var bq, av, aw, ax, dy, aa, ab, dz, dA, br, ay, dB, k, l, n, o int32
	var p, q, r, s, t, dC, dD, dE, dF, dG, dH, u, dI, dJ, dK int32
	_, _ = cH, dn
	w = 0
	bs = m.G1
	if bs == 2 {
		goto m
	}
	e = l0
	h = l1
	g = l2
	az = w
	x = w
	aA = w
	ac = w
	ad = w
n:
	bF = m.G1
	if bF == 2 {
		goto o
	}
	i = w
p:
	bM = m.G1
	if bM == 0 {
		goto q
	}
	c = az
	K = aA
r:
	bO = m.G1
	if bO == 0 {
		goto s
	}
	ag = x
	ah = K
t:
	bR = m.G1
	aH = 0
	if base.B2i32(bR == aH)|base.B2i32(i == aH) != 0 {
		goto u
	}
v:
	cl = m.G1
	if cl == 0 {
		goto w
	}
	aj = ag
	ak = ah
g:
	cm = m.G1
	if cm == 0 {
		goto x
	}
	aO = h
	aP = ak
y:
	f = aO
	aQ = aj
	d = aP
z:
	cn = m.G1
	if cn == 0 {
		goto A
	}
	y = aQ
	B = ac
	al = ad
B:
	ct = m.G1
	if ct == 0 {
		goto C
	}
	C = al
D:
	cu = m.G1
	aT = 0
	if C&base.B2i32(cu == aT) == aT {
		goto E
	}
	am = y
F:
	cy = m.G1
	if cy == 0 {
		goto G
	}
	F = am
	v = B
	N = C
H:
	cF = m.G1
	if cF == 0 {
		goto I
	}
J:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(i == 2) != 0 {
		goto K
	}
e:
	cJ = m.G1
	if cJ == 0 {
		goto L
	}
	aX = v
M:
	aY = F
	aZ = aX
	z = N
N:
	cL = m.G1
	if cL == 0 {
		goto O
	}
	G = aY
	O = aZ
P:
	cR = m.G1
	if cR == 0 {
		goto Q
	}
	P = O
R:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(i == 3) != 0 {
		goto S
	}
	a3 = G
T:
	c0 = m.G1
	if c0 == 0 {
		goto U
	}
	a4 = a3
	Q = P
V:
	c2 = m.G1
	if c2 == 0 {
		goto W
	}
	R = a4
	a7 = Q
X:
	c4 = m.G1
	if c4 == 0 {
		goto Y
	}
	I = a7
Z:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(i == 4) != 0 {
		goto aa
	}
	a8 = R
ab:
	c8 = m.G1
	if c8 == 0 {
		goto ac
	}
	a9 = a8
ad:
	ba = a9
	bb = I
ae:
	c9 = m.G1
	if c9 == 0 {
		goto af
	}
	S = ba
	ap = bb
ag:
	da = m.G1
	if da == 0 {
		goto ah
	}
	T = c
ai:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(i == 5) != 0 {
		goto aj
	}
	bc = T
ak:
	aq = bc
	U = S
	ar = ap
al:
	de = m.G1
	if de == 0 {
		goto am
	}
	J = g
	W = aq
an:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(i == 6) != 0 {
		goto ao
	}
ap:
	dp = m.G1
	if dp == 0 {
		goto aq
	}
	bi = J
	bj = W
ar:
	dq = m.G1
	if dq == 0 {
		goto as
	}
	bk = bj
at:
	bl = bi
	Y = bk
au:
	dr = m.G1
	if dr == 0 {
		goto av
	}
	Z = e
aw:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(i == 7) != 0 {
		goto ax
	}
	bn = Z
ay:
	at = bn
	au = Y
h:
	dw = m.G1
	if dw == 0 {
		goto az
	}
	bp = at
	bq = U
aA:
	av = bp
	aw = au
	ax = bq
i:
	dy = m.G1
	if dy == 0 {
		goto aB
	}
	aa = av
	ab = aw
f:
	dz = m.G1
	if dz == 0 {
		goto aC
	}
	ay = ab
j:
	dB = m.G1
	if dB == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 32
	bw = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	by = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = bx
	h = bE
	g = by
	az = bz
	x = bA
	aA = bB
	ac = bC
	ad = bD
	goto n
a:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = t
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = s
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 32
	m.StepsLeft = b
	return 0
o:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	i = bL
	goto p
q:
	if g != 0 {
		goto aE
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e+564)))
	aB = bN
aF:
	c = aB
	K = base.B2i32(h&255 == 14)
	goto r
aE:
	aB = g
	goto aF
s:
	if K != 0 {
		aj = x
		ak = K
		goto g
	}
	bP = base.B2i32(h == 0)
	if h == 0 {
		ae = x
		af = bP
		goto k
	}
	aC = h & 3
	if aC != 0 {
		ae = x
		af = aC
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	bQ = base.B2i32(aD&31 == 20)
	if aD&31 == 20 {
		aj = x
		ak = bQ
		goto g
	}
	aE = 2
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	aG = base.B2i32(aF&31 == 8)
	if aF&31 == 8 {
		f = h
		aQ = aG
		d = aE
		goto z
	}
	ae = aG
	af = aE
k:
	ag = ae
	ah = af
	goto t
u:
	aI = 0
	bS = m.G1
	if bS == 2 {
		goto aG
	}
	ai = 25235103
	L = aI
aH:
	bZ = m.G1
	if bZ == 2 {
		goto aI
	}
	aK = aI
aJ:
	b6 = m.G1
	if b6 == 0 {
		goto aK
	}
aL:
	b8 = m.G1
	aM = 0
	if base.B2i32(b8 == aM)|base.B2i32(aK == aM) != 0 {
		goto aM
	}
aN:
	ca = m.G1
	if ca == 0 {
		goto aO
	}
aP:
	ck = m.G1
	if ck == 1 {
		k = e
		l = h
		n = g
		o = c
		p = ag
		q = ah
		r = ac
		s = ad
		t = 0
		goto a
	}
	goto v
aG:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 8
	bW = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bY = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	ai = bX
	L = bY
	goto aH
aQ:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = ai
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = L
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 8
	goto aP
aI:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aK = b5
	goto aJ
aK:
	b7 = m.G0
	aL = b7 - 16
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = L
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5064(m, ai, L)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto aQ
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aO = 2
	aP = h
	goto y
A:
	aR = *(*int32)(unsafe.Add(a, _consts[57]))
	if c&1 != 0 {
		goto aR
	}
	if c&2 != 0 {
		goto aS
	}
	if c&4 != 0 {
		goto aT
	}
	if c&8 != 0 {
		goto aU
	}
	cs = *(*int32)(unsafe.Add(a, _consts[62]))
	if c&32 != 0 {
		goto aV
	}
	aS = 2
aW:
	A = aS
b:
	y = A
	B = aR
	al = base.B2i32(d == aR)
	goto B
aR:
	co = *(*int32)(unsafe.Add(a, _consts[58]))
	A = co
	goto b
aS:
	cp = *(*int32)(unsafe.Add(a, _consts[59]))
	A = cp
	goto b
aT:
	cq = *(*int32)(unsafe.Add(a, _consts[60]))
	A = cq
	goto b
aU:
	cr = *(*int32)(unsafe.Add(a, _consts[61]))
	A = cr
	goto b
aV:
	aS = cs
	goto aW
C:
	if al != 0 {
		av = e
		aw = c
		ax = y
		goto i
	}
	C = base.B2i32(f == 2)
	goto D
E:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(i == 1) != 0 {
		goto aX
	}
	aV = y
aY:
	am = aV
	goto F
aX:
	m.StepsLeft = b - 1
	cw = Fn5990(m, f, B, y)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cx = m.G1
	if cx == aU {
		k = e
		l = f
		n = g
		o = c
		p = y
		q = d
		r = B
		s = C
		t = aU
		goto a
	}
	aV = cw
	goto aY
G:
	if g != 0 {
		aY = am
		aZ = B
		z = C
		goto N
	}
	cz = *(*int32)(unsafe.Add(a, _consts[70]))
	D = *(*int32)(unsafe.Add(a, uint32(e+784)))
	if D&1 != 0 {
		goto aZ
	}
	if D&2 != 0 {
		goto a0
	}
	if D&4 != 0 {
		goto a1
	}
	if D&8 != 0 {
		goto a2
	}
	cE = *(*int32)(unsafe.Add(a, _consts[62]))
	if D&32 != 0 {
		goto a3
	}
	aW = 2
a4:
	E = aW
c:
	F = E
	v = cz
	N = base.B2i32(f == 2)
	goto H
aZ:
	cA = *(*int32)(unsafe.Add(a, _consts[58]))
	E = cA
	goto c
a0:
	cB = *(*int32)(unsafe.Add(a, _consts[59]))
	E = cB
	goto c
a1:
	cC = *(*int32)(unsafe.Add(a, _consts[60]))
	E = cC
	goto c
a2:
	cD = *(*int32)(unsafe.Add(a, _consts[61]))
	E = cD
	goto c
a3:
	aW = cE
	goto a4
I:
	if N != 0 {
		goto e
	}
	if d == v {
		goto e
	}
	goto J
K:
	m.StepsLeft = b - 1
	cH = Fn5990(m, f, v, F)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		k = e
		l = f
		n = g
		o = c
		p = F
		q = d
		r = v
		s = N
		t = 2
		goto a
	}
	goto e
L:
	cK = base.B2i32(d == v)
	if d == v {
		av = e
		aw = c
		ax = F
		goto i
	}
	aX = cK
	goto M
O:
	a0 = *(*int32)(unsafe.Add(a, _consts[63]))
	if a0 != d {
		G = a0
		O = base.B2i32(f == 2)
		goto P
	}
	if c&256 != 0 {
		goto a5
	}
	if c&512 != 0 {
		goto a6
	}
	if c&1024 != 0 {
		goto a7
	}
	if c&2048 != 0 {
		goto a8
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[68]))
	if c&4096 != 0 {
		goto a9
	}
	a1 = 2
ba:
	m.StepsLeft = b
	return a1
a5:
	cM = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b
	return cM
a6:
	cN = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b
	return cN
a7:
	cO = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b
	return cO
a8:
	cP = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b
	return cP
a9:
	a1 = cQ
	goto ba
Q:
	if O != 0 {
		a4 = G
		Q = O
		goto V
	}
	if c&256 != 0 {
		goto bb
	}
	if c&512 != 0 {
		goto bc
	}
	if c&1024 != 0 {
		goto bd
	}
	if c&2048 != 0 {
		goto be
	}
	cW = *(*int32)(unsafe.Add(a, _consts[68]))
	if c&4096 != 0 {
		goto bf
	}
	a2 = 2
bg:
	H = a2
d:
	P = H
	goto R
bb:
	cS = *(*int32)(unsafe.Add(a, _consts[64]))
	H = cS
	goto d
bc:
	cT = *(*int32)(unsafe.Add(a, _consts[65]))
	H = cT
	goto d
bd:
	cU = *(*int32)(unsafe.Add(a, _consts[66]))
	H = cU
	goto d
be:
	cV = *(*int32)(unsafe.Add(a, _consts[67]))
	H = cV
	goto d
bf:
	a2 = cW
	goto bg
S:
	m.StepsLeft = b - 1
	cY = Fn5990(m, f, G, P)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		k = e
		l = f
		n = g
		o = c
		p = G
		q = d
		r = P
		s = z
		t = 3
		goto a
	}
	a3 = cY
	goto T
U:
	an = *(*int32)(unsafe.Add(a, _consts[69]))
	c1 = base.B2i32(d != an)
	if d != an {
		R = an
		a7 = c1
		goto X
	}
	ay = c
	goto j
W:
	c3 = *(*int32)(unsafe.Add(a, _consts[69]))
	if d == c3 {
		ay = c
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[71]))
	a6 = base.B2i32(d == a5)
	if d == a5 {
		ba = a6
		bb = Q
		goto ae
	}
	aq = c
	U = a6
	ar = Q
	goto al
Y:
	I = c << 17 >> 31 & 6
	goto Z
aa:
	m.StepsLeft = b - 1
	c6 = Fn5990(m, f, R, I)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		k = e
		l = f
		n = g
		o = c
		p = R
		q = d
		r = I
		s = z
		t = 4
		goto a
	}
	a8 = c6
	goto ab
ac:
	ao = *(*int32)(unsafe.Add(a, _consts[71]))
	if d != ao {
		S = ao
		ap = I
		goto ag
	}
	a9 = ao
	goto ad
af:
	m.StepsLeft = b
	return c << 18 >> 31 & 6
ah:
	T = c << 18 >> 31 & 6
	goto ai
aj:
	m.StepsLeft = b - 1
	dc = Fn5990(m, f, S, T)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		k = e
		l = f
		n = g
		o = T
		p = S
		q = d
		r = ap
		s = z
		t = 5
		goto a
	}
	bc = dc
	goto ak
am:
	if g != 0 {
		bi = g
		bj = aq
		goto ar
	}
	V = *(*int32)(unsafe.Add(a, _consts[72]))
	if V == d {
		goto bh
	}
	if f != 2 {
		goto bi
	}
	dk = *(*int32)(unsafe.Add(a, _consts[73]))
	if d == dk {
		aa = e
		ab = V
		goto f
	}
	at = e
	au = V
	goto h
bh:
	df = int32(*(*uint16)(unsafe.Add(a, uint32(e+16))))
	bd = df & 3
	if bd == 0 {
		goto bj
	}
	if bd == 1 {
		goto bk
	}
	be = 28502176
bl:
	dh = *(*int32)(unsafe.Add(a, uint32(be)))
	m.StepsLeft = b
	return dh
bj:
	dg = *(*int32)(unsafe.Add(a, _consts[74]))
	m.StepsLeft = b
	return dg
bk:
	be = 28502172
	goto bl
l:
	J = bh
	W = V
	goto an
bm:
	if bf == 1 {
		goto bn
	}
	bg = 28502176
bo:
	dl = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = dl
	goto l
bi:
	di = int32(*(*uint16)(unsafe.Add(a, uint32(e+16))))
	bf = di & 3
	if bf != 0 {
		goto bm
	}
	dj = *(*int32)(unsafe.Add(a, _consts[74]))
	bh = dj
	goto l
bn:
	bg = 28502172
	goto bo
ao:
	m.StepsLeft = b - 1
	dn = Fn5990(m, f, W, J)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		k = e
		l = f
		n = J
		o = W
		p = U
		q = d
		r = ar
		s = z
		t = 6
		goto a
	}
	goto ap
aq:
	as = *(*int32)(unsafe.Add(a, _consts[73]))
	if d != as {
		bl = J
		Y = as
		goto au
	}
	aa = e
	ab = as
	goto f
as:
	X = *(*int32)(unsafe.Add(a, _consts[73]))
	if d == X {
		aa = e
		ab = X
		goto f
	}
	if f == 2 {
		at = e
		au = X
		goto h
	}
	bk = X
	goto at
av:
	ds = *(*int32)(unsafe.Add(a, uint32(e+768)))
	bm = 1
	Z = ds<<(uint(bm)%32) | bm
	goto aw
ax:
	m.StepsLeft = b - 1
	du = Fn5990(m, f, Y, Z)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		k = Z
		l = f
		n = bl
		o = Y
		p = U
		q = d
		r = ar
		s = z
		t = 7
		goto a
	}
	bn = du
	goto ay
az:
	dx = base.B2i32(d == 2)
	if d == 2 {
		goto bp
	}
	bo = 10
bq:
	bp = dx
	bq = bo
	goto aA
bp:
	bo = f
	goto bq
aB:
	m.StepsLeft = b
	return ax
aC:
	dA = *(*int32)(unsafe.Add(a, uint32(aa+768)))
	br = 1
	m.StepsLeft = b
	return dA<<(uint(br)%32) | br
aD:
	m.StepsLeft = b
	return ay << 17 >> 31 & 6
}
func Fn5961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, cw, cx, cy, cz, cA, g, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, b, d, f, h, bi, w, bj, au, ad, bk, ae, x int32
	var av, cO, cP, cQ, cR, cS, cT, cU, t, cV, cW, bl, bm, aw, e, y int32
	var cX, bn, ax, cY, cZ, bo, c0, bp, c1, c2, bq, br, i, c3, bs, ay int32
	var z, c4, aQ, az, u, c5, aA, bt, c6, aB, bu, bv, aC, bw, bx, c7 int32
	var af, ag, A, ah, ai, B, c8, by, c9, da, bz, db, aj, dc, bA, bB int32
	var bC, C, dd, bD, bE, de, bF, bG, bH, bI, p, aD, aE, j, k, n int32
	var r, df, aF, aG, dg, dh, di, s, dj, o, aR, aS, aT, aU, aV, bJ int32
	var dk, aW, bK, dl, dm, bL, aH, bM, bN, bO, aX, bP, dn, aY, bQ, do int32
	var dp, bR, bS, bT, bU, bV, bW, bX, aZ, ak, bY, bZ, D, aI, aJ, aK int32
	var b0, dq, a0, b1, aL, aM, a1, dr, ds, dt, b2, b3, du, al, aN, a2 int32
	var dv, b4, b5, b6, a3, b7, a4, b8, dw, a5, b9, dx, aO, a6, ca, am int32
	var an, ao, ap, aq, ar, as, dy, dz, dA, a7, a8, a9, ba, bb, bc, bd int32
	var be, dB, aP, dC, dD, dE, cb, E, F, G, H, I, J, K, L, v int32
	var N, O, P, dF, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var dG, dH, bf, dI, dJ, dK, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, dL, dM, dN, dO, dP, dQ, l, dR, dS, dT int32
	var bg, co, at, cp, cq, bh, cr, cs, ct, cu, cv, dU, dV, dW int64
	_ = dz
	q = 0
	cw = m.G1
	if cw == 2 {
		goto i
	}
	b = l0
	d = l1
	f = l2
	h = l3
	bi = q
	w = q
	bj = q
	au = q
	ad = q
	bk = q
	ae = q
	x = q
	av = q
j:
	cO = m.G1
	if cO == 2 {
		goto k
	}
	t = q
l:
	cV = m.G1
	if cV == 0 {
		goto m
	}
	aw = bi
	e = bj
	y = bk
n:
	cX = m.G1
	if cX == 0 {
		goto o
	}
	ax = aw
p:
	cY = m.G1
	if cY|ax == 0 {
		goto q
	}
	c0 = m.G1
	bp = 0
	if base.B2i32(c0 == bp)|base.B2i32(t == bp) != 0 {
		goto r
	}
	bq = av
s:
	br = ax
	i = bq
t:
	c3 = m.G1
	if c3 == 0 {
		goto u
	}
	ay = br
	z = au
v:
	c4 = m.G1
	if c4 == 0 {
		goto w
	}
	aQ = ay
	az = ad
	u = y
x:
	c5 = m.G1
	if c5 == 0 {
		goto y
	}
	af = aQ
	ag = w
	A = z
	ah = az
	ai = ae
	B = x
z:
	c8 = m.G1
	if af != 0 {
		goto A
	}
	by = 1
B:
	if by != 0 {
		goto C
	}
	bC = af
	C = ag
D:
	dd = m.G1
	if dd == 0 {
		goto E
	}
	bF = bC
	bG = ah
	bH = u
	bI = ai
F:
	p = bF
	aD = C
	aE = A
	j = bG
	k = bH
	n = bI
	r = B
c:
	df = m.G1
	if df == 0 {
		goto G
	}
	aF = aD
	aG = aE
H:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(t == 2) != 0 {
		goto I
	}
	s = aG
J:
	dj = m.G1
	if dj == 0 {
		goto K
	}
	am = p
	an = aF
	ao = s
	ap = j
	aq = k
	ar = n
	as = r
d:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(t == 3) != 0 {
		goto L
	}
M:
	a7 = am
	a8 = an
	a9 = ao
	ba = ap
	bb = aq
	bc = ar
	bd = as
	be = i
N:
	dB = m.G1
	if dB != 0 {
		goto O
	}
	aP = b + 16
P:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(t == 4) != 0 {
		goto Q
	}
	cb = bb
R:
	E = aP
	F = d
	G = f
	H = h
	I = a7
	J = a8
	K = a9
	L = ba
	v = cb
	N = bc
	O = bd
	P = be
b:
	dF = m.G1
	if dF == 0 {
		goto S
	}
	cc = E
	cd = F
	ce = G
	cf = H
	cg = I
	ch = J
	ci = K
	cj = L
	ck = v
	cl = N
	cm = O
	cn = P
T:
	dG = m.G1
	if dG == 0 {
		goto U
	}
	bf = cc
V:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(t == 5) != 0 {
		goto W
	}
X:
	dK = m.G1
	if dK == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 52
	cA = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	cC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cH = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cI = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cK = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cL = *(*int32)(unsafe.Add(a, uint32(g)+44))
	cM = *(*int32)(unsafe.Add(a, uint32(g)+48))
	cN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = cB
	d = cN
	f = cC
	h = cD
	bi = cE
	w = cF
	bj = cG
	au = cH
	ad = cI
	bk = cJ
	ae = cK
	x = cL
	av = cM
	goto j
a:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = ac
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = X
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = ab
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 52
	m.StepsLeft = c
	return 0
k:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	t = cU
	goto l
m:
	cW = m.G0
	bl = cW - 32
	m.G0 = bl
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = bm & 32768
	e = bl
	y = bm
	goto n
o:
	if aw != 0 {
		a7 = aw
		a8 = w
		a9 = au
		ba = ad
		bb = y
		bc = ae
		bd = x
		be = av
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = d
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bn
	ax = base.B2i32(y&16777216 == bn)
	goto p
q:
	cZ = *(*int32)(unsafe.Add(a, _consts[75]))
	bo = cZ + d
	bg = base.I64_extend_i32_u(bo) + 2198850233
	co = 0
	at = 32
	cp = 772520036
	cq = int64(uint64(bg) >> (uint(at) % 64))
	bh = 4294967295
	cr = 3924458997
	cs = bg & bh
	ct = cr * cs
	cu = int64(uint64(ct)>>(uint(at)%64)) + cr*cq
	cv = cs*cp + cu&bh
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bg*co + co + cp*cq + int64(uint64(cu)>>(uint(at)%64)) + int64(uint64(cv)>>(uint(at)%64))
	*(*int64)(unsafe.Add(a, uint32(e))) = ct&bh | cv<<(uint(at)%64)
	dU = *(*int64)(unsafe.Add(a, uint32(e)+8))
	dV = *(*int64)(unsafe.Add(a, uint32(e)))
	br = bo
	i = base.I32_wrap_i64(dU ^ dV)
	goto t
r:
	m.StepsLeft = c - 1
	c1 = Fn5934(m, d, 2883)
	a = m.M
	c = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		Q = b
		R = d
		S = f
		T = h
		U = ax
		V = w
		W = au
		X = ad
		Y = y
		Z = ae
		aa = x
		ab = av
		ac = 0
		goto a
	}
	bq = c1
	goto s
u:
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	ay = bs & 32768
	z = bs
	goto v
w:
	if ay != 0 {
		am = ay
		an = w
		ao = z
		ap = ad
		aq = y
		ar = ae
		as = x
		goto d
	}
	aQ = z & 983040
	az = 4
	u = 0
	goto x
y:
	if aQ == 0 {
		goto Z
	}
	aA = 1
	bt = i & 255
	c6 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if uint32(aA) < uint32(bt) {
		goto aa
	}
	aB = aA
ab:
	bu = c6 ^ aB*16843009
	bv = 2139062143
	aC = int32(uint32(base.I32_ctz((bu&bv+bv|bu^-1)&-2139062144)) >> 3)
	bw = base.B2i32(uint32(aC) < uint32(int32(uint32(z)>>20)&15))
	if bw == 0 {
		goto ac
	}
	bx = b + 20
	c7 = *(*int32)(unsafe.Add(a, uint32(bx+aC<<3)))
	af = base.B2i32(c7 == d)
	ag = aC
	A = bx
	ah = 4
	ai = aA
	B = aB
	goto z
Z:
	p = d
	aD = w
	aE = z
	j = az
	k = u
	n = 1
	r = x
	goto c
aa:
	aB = bt
	goto ab
ac:
	p = d
	aD = aC
	aE = bw
	j = az
	k = u
	n = aA
	r = aB
	goto c
A:
	by = c8
	goto B
C:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(t == 1) != 0 {
		goto ad
	}
	aj = ag
ae:
	dc = m.G1
	if dc == 0 {
		goto af
	}
	bB = af
ag:
	bC = bB
	C = aj
	goto D
ad:
	m.StepsLeft = c - 1
	da = Fn5947(m, b, B, d, ag)
	a = m.M
	c = m.StepsLeft
	bz = 1
	db = m.G1
	if db == bz {
		Q = b
		R = d
		S = f
		T = h
		U = af
		V = ag
		W = A
		X = ah
		Y = u
		Z = ai
		aa = B
		ab = i
		ac = bz
		goto a
	}
	aj = da
	goto ae
af:
	bA = base.B2i32(aj == 5)
	if aj == 5 {
		am = bA
		an = aj
		ao = A
		ap = ah
		aq = u
		ar = ai
		as = B
		goto d
	}
	bB = bA
	goto ag
E:
	if C == 4 {
		p = d
		aD = C
		aE = A
		j = ah
		k = u
		n = ai
		r = B
		goto c
	}
	bD = A + C<<3
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bE
	de = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = de
	bF = bE
	bG = C
	bH = 1
	bI = 0
	goto F
G:
	aF = e + 28
	aG = e + 24
	goto H
I:
	m.StepsLeft = c - 1
	dh = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, aF, aG, h, k)
	a = m.M
	c = m.StepsLeft
	di = m.G1
	if di == 1 {
		Q = b
		R = d
		S = f
		T = h
		U = p
		V = aF
		W = aG
		X = j
		Y = k
		Z = n
		aa = r
		ab = i
		ac = 2
		goto a
	}
	s = dh
	goto J
K:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o&32768 != 0 {
		cc = b
		cd = d
		ce = f
		cf = h
		cg = p
		ch = o
		ci = s
		cj = j
		ck = k
		cl = n
		cm = r
		cn = i
		goto T
	}
	switch s {
	case 0:
		goto ah
	default:
		E = b
		F = d
		G = f
		H = h
		I = p
		J = o
		K = s
		L = j
		v = k
		N = n
		O = r
		P = i
		goto b
	case 2:
	}
	if n != 0 {
		E = b
		F = d
		G = f
		H = h
		I = p
		J = o
		K = s
		L = j
		v = k
		N = n
		O = r
		P = i
		goto b
	}
	a5 = 16
	b9 = b + a5
	*(*int32)(unsafe.Add(a, uint32(b9+j<<3+4))) = 10
	dx = 0
	*(*uint8)(unsafe.Add(a, uint32(b9+j))) = uint8(dx)
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	a6 = int32(uint32(aO)>>(uint(a5)%32))&15 - 1
	if a6 != 0 {
		goto ai
	}
	ca = aO & -16711681
aj:
	*(*int32)(unsafe.Add(a, uint32(b))) = ca
	E = b
	F = aO
	G = f
	H = a6
	I = p
	J = o
	K = s
	L = j
	v = k
	N = n
	O = r
	P = i
	goto b
ah:
	if n != 0 {
		goto ak
	}
	b7 = j<<3 + b
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if a4 != p {
		goto al
	}
am:
	b8 = b7 + 24
	dw = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b8))) = dw
	E = b8
	F = a4
	G = f
	H = h
	I = p
	J = o
	K = s
	L = j
	v = k
	N = n
	O = r
	P = i
	goto b
ak:
	aR = int32(uint32(o)>>16) & 15
	aS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aU = 0
	aV = base.B2i32(b&3 == aU) & base.B2i32(b != aU)
	if aV == aU {
		goto g
	}
	if o&31 != 26 {
		goto g
	}
	if o&131072 != 0 {
		goto an
	}
	bJ = 1610612736
ao:
	aW = bJ
ap:
	bK = 66584576
	if aW&bK != bK {
		goto aq
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(dl+16))))
	bL = dm
ar:
	aH = bL - 20
	bM = 39
	if uint32(aH) < uint32(bM) {
		goto as
	}
	bN = bM
at:
	if uint32(int32(uint32(bN)>>3)) <= uint32(aR) {
		am = aS
		an = o
		ao = aH
		ap = aV
		aq = k
		ar = aR
		as = aT
		goto d
	}
	bO = int32(uint32(o)>>20) & 15
	if aV == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	if aX&31 != 26 {
		goto e
	}
	if aX&127002 == 53274 {
		goto e
	}
	if aX&131072 != 0 {
		goto au
	}
	bP = 1610612736
av:
	aY = bP
aw:
	bQ = 66584576
	if aY&bQ != bQ {
		goto ax
	}
	do = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(do+16))))
	bR = dp
ay:
	bS = bR - 20
	bT = 39
	if uint32(bS) < uint32(bT) {
		goto az
	}
	bU = bT
aA:
	if uint32(int32(uint32(bU)>>3)) <= uint32(bO) {
		goto aB
	}
	al = bO
aC:
	aN = i & 255
	a2 = 1
	dv = base.B2i32(uint32(a2) < uint32(aN))
	b4 = b + 16
	if uint32(a2) < uint32(aN) {
		goto aD
	}
	b5 = a2
aE:
	*(*uint8)(unsafe.Add(a, uint32(b4+al))) = uint8(b5)
	b6 = b4 + al<<3
	*(*int32)(unsafe.Add(a, uint32(b6+8))) = aS
	*(*int32)(unsafe.Add(a, uint32(b6+4))) = aT
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = al<<20 - -1048576 | a3&-16711681 | (a3&983040 + 65536)
	E = b
	F = al
	G = aN
	H = a3
	I = aS
	J = o
	K = aH
	L = dv
	v = k
	N = aR
	O = aT
	P = i
	goto b
g:
	dk = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aW = dk
	goto ap
an:
	bJ = 1879048193
	goto ao
aq:
	bL = int32(uint32(aW)>>17)&508 + 12
	goto ar
as:
	bN = aH
	goto at
e:
	dn = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aY = dn
	goto aw
au:
	bP = 1879048193
	goto av
ax:
	bR = int32(uint32(aY)>>17)&508 + 12
	goto ay
az:
	bU = bS
	goto aA
aB:
	bV = 0
	bW = *(*int32)(unsafe.Add(a, uint32(b)))
	bX = 15
	aZ = int32(uint32(bW)>>16) & bX
	ak = int32(uint32(bW)>>20) & bX
	if aZ != ak {
		goto aF
	}
aG:
	al = aZ
	goto aC
aF:
	if ak == 0 {
		goto f
	}
	bY = b + 20
	bZ = b + 16
	D = bV
	aI = 1
	aJ = bV
aH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aK = aJ + 1
	b0 = aJ + bZ
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if dq != 0 {
		b3 = D
		goto h
	}
	if uint32(aK) < uint32(D) {
		goto aI
	}
	a0 = aK
aJ:
	if uint32(ak) <= uint32(a0) {
		goto f
	}
	if uint32(aI) < uint32(D) {
		goto aK
	}
	b1 = aI
aL:
	aL = bY + b1<<3
	aM = a0
aM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a1 = aM + bZ
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if dr != 0 {
		goto aN
	}
	b2 = aM + 1
	if uint32(b2) < uint32(ak) {
		aL = aL + 8
		aM = b2
		goto aM
	}
f:
	du = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = du&-15728641 | aZ<<20
	goto aG
h:
	if ak != aK {
		D = b3
		aI = aI + 1
		aJ = aK
		goto aH
	}
	goto f
aI:
	a0 = D
	goto aJ
aK:
	b1 = D
	goto aL
aN:
	dW = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(bY+aJ<<3))) = dW
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	*(*uint8)(unsafe.Add(a, uint32(b0))) = uint8(ds)
	*(*int32)(unsafe.Add(a, uint32(aL))) = 10
	dt = 0
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(dt)
	b3 = aM + 1
	goto h
aD:
	b5 = aN
	goto aE
al:
	*(*int32)(unsafe.Add(a, uint32(b7+20))) = a4
	goto am
ai:
	ca = a6<<(uint(a5)%32) | aO&-983041
	goto aj
L:
	m.StepsLeft = c - 1
	dz = Fn5960(m, b)
	a = m.M
	c = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		Q = b
		R = d
		S = f
		T = h
		U = am
		V = an
		W = ao
		X = ap
		Y = aq
		Z = ar
		aa = as
		ab = i
		ac = 3
		goto a
	}
	goto M
O:
	aP = b
	goto P
Q:
	m.StepsLeft = c - 1
	dD = Fn9400(m, aP, d, f, h)
	a = m.M
	c = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		Q = aP
		R = d
		S = f
		T = h
		U = a7
		V = a8
		W = a9
		X = ba
		Y = bb
		Z = bc
		aa = bd
		ab = be
		ac = 4
		goto a
	}
	cb = dD
	goto R
S:
	m.G0 = e + 32
	m.StepsLeft = c
	return v
U:
	dH = *(*int32)(unsafe.Add(a, _consts[34]))
	bf = dH
	goto V
W:
	m.StepsLeft = c - 1
	Fn5036(m, bf, 25231524, 0)
	a = m.M
	c = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		Q = bf
		R = cd
		S = ce
		T = cf
		U = cg
		V = ch
		W = ci
		X = cj
		Y = ck
		Z = cl
		aa = cm
		ab = cn
		ac = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6103(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d3, d4, d5, d6, d7, x, d8, d9, ea, eb, ec, ed, ee, ef, eg int32
	var eh, b4, H, I, X, D, r, b5, ar, P, s, ei, ej, ek, el, em int32
	var en, eo, e, ep, b6, b7, bb, E, eq, b8, Y, er, es, et, eu, ev int32
	var Z, ew, ex, ey, ez, eA, as, b9, ca, cb, cc, eB, eC, eD, eE, eF int32
	var eG, eH, at, eI, eJ, cd, ce, cf, bc, eK, eL, aa, ab, ac, au, eM int32
	var cg, av, eN, ch, eO, eP, ad, eQ, ci, Q, cj, eR, ck, aw, eS, eT int32
	var cl, eU, R, eV, bd, eW, ax, eX, eY, be, eZ, e0, cm, e1, bf, bg int32
	var bh, bi, e2, e3, e4, e5, e6, e7, ae, e8, e9, fa, cn, fb, S, fc int32
	var bj, fd, fe, d, ff, T, fg, fh, fi, fj, fk, af, fl, fm, fn, fo int32
	var fp, co, cp, cq, bk, ay, fq, fr, fs, ft, fu, fv, fw, az, fx, fy int32
	var cr, fz, fA, ag, aA, aB, fB, cs, fC, ct, fD, fE, bl, fF, aC, fG int32
	var cu, aD, fH, fI, cv, fJ, ah, fK, cw, cx, bm, bn, fL, fM, fN, cy int32
	var fO, cz, fP, bo, bp, bq, br, fQ, fR, fS, fT, fU, fV, ai, fW, fX int32
	var fY, cA, fZ, c, f0, bs, f1, f2, f3, f4, f5, cB, f6, f7, bt, cC int32
	var f8, bu, f9, ga, gb, gc, gd, ge, gf, gg, cD, gh, gi, bv, gj, cE int32
	var gk, gl, bw, gm, gn, gp, gq, gr, gs, cF, gt, gu, gv, cG, gw, F int32
	var gx, gy, aE, gz, aF, gA, aj, gB, gC, gD, gE, gF, aG, gG, gH, gI int32
	var gJ, aH, cH, cI, cJ, gK, gL, gM, gN, gO, gP, gQ, cK, gR, gS, bx int32
	var cL, cM, cN, cO, cP, gT, aI, gU, cQ, aJ, cR, aK, gV, cS, gW, cT int32
	var cU, cV, cW, cX, gX, by, bz, gY, cY, bA, gZ, g0, g1, g2, g3, g4 int32
	var g5, g6, aL, g7, g8, g9, ha, cZ, hb, c0, c1, aM, aN, bB, hc, c2 int32
	var A, c3, B, c4, hd, c5, c6, he, bC, aO, y, hf, aP, hg, bD, hh int32
	var hi, hj, hk, hl, aQ, hm, hn, ho, hp, aR, bE, c7, c8, hq, hr, hs int32
	var ht, hu, hv, hw, c9, hx, hy, hz, bF, bG, hA, da, hB, hC, db, hD int32
	var hE, hF, hG, hH, hI, hJ, aS, hK, hL, hM, dc, hN, aT, hO, hP, hQ int32
	var dd, hR, ak, hS, aU, hT, hU, hV, hW, hX, aV, hY, hZ, h0, h1, aW int32
	var bH, bI, bJ, h2, h3, h4, h5, h6, h7, h8, bK, h9, ia, aX, ib, de int32
	var df, ic, id, al, ie, ig, ih, ii, bL, bM, bN, ij, ik, dg, il, dh int32
	var im, di, dj, dk, dl, dm, in, io, ip, iq, ir, is, aY, it, iu, iv int32
	var dn, iw, bO, ix, bP, do, iy, bQ, iz, iA, iB, dp, bR, aZ, iC, iD int32
	var iE, bS, iF, bT, dq, dr, ds, dt, du, dv, dw, iG, dx, iH, G, iI int32
	var dy, iJ, iK, bU, iL, dz, iM, dA, dB, dC, dD, q, dE, dF, a0, J int32
	var a1, am, iN, dG, bV, an, iO, dH, iP, iQ, dI, dJ, dK, dL, dM, v int32
	var dN, K, t, u, a2, iR, iS, dO, a3, iT, ao, iU, dP, iV, iW, iX int32
	var dQ, iY, iZ, dR, dS, L, i0, i1, dT, dU, ap, C, i2, dV, i3, i4 int32
	var i5, a4, i6, i7, i8, bW, i9, ja, jb, dW, jc, jd, je, bX, jf, a5 int32
	var a6, jg, jh, ji, a7, jj, jk, jl, dX, jm, jn, dY, bY, bZ, jo, b0 int32
	var b1, b2, jp, dZ, jq, jr, d0, js, U, a8, a9, N, aq, V, W, jt int32
	var ju, ba, jv, jw, jx, O, jy, jz, jA, d1, b3, jB, jC, jD, jE, d2 int32
	var jF, f, g, h, i, j, k, l, n, o, p, jG, jH, jI, jJ, jK int32
	var jL, z, jM, jN, jO int32
	w = 0
	d3 = m.G1
	if d3 == 2 {
		goto r
	}
	b4 = l0
	H = w
	I = w
	X = w
	D = w
	r = w
	b5 = w
	ar = w
	P = w
	s = w
s:
	ei = m.G1
	if ei == 2 {
		goto t
	}
	e = w
u:
	ep = m.G1
	if ep == 0 {
		goto v
	}
	bb = b4
	E = b5
w:
	eq = m.G1
	b8 = 0
	if base.B2i32(eq == b8)|base.B2i32(e == b8) != 0 {
		goto x
	}
	S = bb
y:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
	d = ar
A:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	c = X
C:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
	F = P
E:
	gx = m.G1
	if gx == 0 {
		goto F
	}
	aE = S
G:
	gz = m.G1
	if gz == 0 {
		goto H
	}
	aF = aE
I:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	cZ = aF
L:
	hb = m.G1
	if hb == 0 {
		goto M
	}
	aM = cZ
	aN = H
	bB = I
N:
	hc = m.G1
	if hc == 0 {
		goto O
	}
	c2 = aM
P:
	A = c2
	c3 = aN
	B = bB
	c4 = D
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = m.G1
	if hd == 0 {
		goto R
	}
	aO = c3
	y = c4
S:
	hf = m.G1
	if hf == 0 {
		goto T
	}
	aP = aO
U:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(e == 5) != 0 {
		goto V
	}
	aT = aP
W:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
	dd = aT
Y:
	hR = m.G1
	if hR != 0 {
		goto Z
	}
	ak = y + 1
aa:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
	bO = B
ac:
	ix = m.G1
	if ix == 0 {
		bR = ak
		aZ = bO
		goto ad
	}
	bP = ak
	do = bO
ae:
	iy = m.G1
	if iy != 0 {
		goto af
	}
	bQ = 2
ag:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(e == 8) != 0 {
		goto ah
	}
	dp = bP
ai:
	bR = dp
	aZ = bQ
ad:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(e == 9) != 0 {
		goto aj
	}
	bS = bR
ak:
	iF = m.G1
	if iF == 0 {
		goto al
	}
	dr = A
	ds = aZ
am:
	dt = dr
	du = bS
	dv = ds
	dw = y
an:
	iG = m.G1
	if iG == 0 {
		goto ao
	}
	dA = dt
	dB = dw
	dC = r
	dD = s
ap:
	q = dA
	dE = du
	dF = dv
	a0 = dB
	J = dC
	a1 = F
	am = dD
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iN = m.G1
	if iN == 0 {
		goto ar
	}
	bV = dE
	an = dF
as:
	iO = m.G1
	if iO == 0 {
		goto at
	}
	dK = bV
	dL = a0
	dM = J
	v = a1
au:
	dN = dK
	K = an
	t = dL
	u = dM
	a2 = am
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iR = m.G1
	if iR == 0 {
		goto aw
	}
	a3 = dN
ax:
	iT = m.G1
	if iT == 0 {
		goto ay
	}
	ao = a3
az:
	iU = m.G1
	if ao != 0 {
		goto aA
	}
	dP = 1
aB:
	if dP != 0 {
		goto aC
	}
	dS = ao
	L = K
aD:
	i0 = m.G1
	if i0 == 0 {
		goto aE
	}
	ap = dS
	C = a2
aF:
	i2 = m.G1
	if C != 0 {
		goto aG
	}
	dV = 1
aH:
	if dV != 0 {
		goto aI
	}
	bY = ap
	bZ = L
aJ:
	jo = m.G1
	if jo == 0 {
		goto aK
	}
	b0 = bY
	b1 = bZ
	b2 = C
aL:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(e == 16) != 0 {
		goto aM
	}
	d0 = q
aN:
	js = m.G1
	if js == 0 {
		goto aO
	}
	U = d0
	a8 = b0
	a9 = b1
	N = t
	aq = u
	V = v
	W = b2
e:
	jt = m.G1
	if jt == 0 {
		goto aP
	}
	ba = a8
aQ:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(e == 17) != 0 {
		goto aR
	}
	O = a9
aS:
	jy = m.G1
	if jy == 0 {
		goto aT
	}
	b3 = ba
aU:
	jB = m.G1
	if jB == 0 {
		goto aV
	}
aW:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(e == 18) != 0 {
		goto aX
	}
b:
	jE = m.G1
	if jE == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 40
	d7 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(x)))
	d9 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(x)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(x)+20))
	ed = *(*int32)(unsafe.Add(a, uint32(x)+24))
	ee = *(*int32)(unsafe.Add(a, uint32(x)+28))
	ef = *(*int32)(unsafe.Add(a, uint32(x)+32))
	eg = *(*int32)(unsafe.Add(a, uint32(x)+36))
	eh = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b4 = d8
	H = eh
	I = d9
	X = ea
	D = eb
	r = ec
	b5 = ed
	ar = ee
	P = ef
	s = eg
	goto s
a:
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = p
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK + 4
	jL = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = o
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + 40
	m.StepsLeft = b
	return 0
t:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	e = eo
	goto u
v:
	b6 = m.G0
	b7 = b6 - 16
	m.G0 = b7
	bb = b6
	E = b7
	goto w
x:
	Y = 0
	er = m.G1
	if er == 2 {
		goto aZ
	}
	as = 1
	b9 = Y
	ca = Y
	cb = Y
	cc = Y
a0:
	eB = m.G1
	if eB == 2 {
		goto a1
	}
	at = Y
a2:
	eI = m.G1
	if eI == 0 {
		goto a3
	}
	aa = b9
	ab = ca
	ac = cb
	au = cc
a4:
	eM = m.G1
	if eM == 0 {
		goto a5
	}
	av = as
a6:
	eN = m.G1
	ch = 0
	if base.B2i32(eN == ch)|base.B2i32(at == ch) != 0 {
		goto a7
	}
	ad = aa
a8:
	eQ = m.G1
	if eQ == 0 {
		goto a9
	}
	Q = av
	cj = ad
ba:
	eR = m.G1
	if eR == 0 {
		goto bb
	}
	aw = cj
bc:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(at == 1) != 0 {
		goto bd
	}
	R = aw
be:
	eV = m.G1
	if eV == 0 {
		goto bf
	}
	bd = ab
bg:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(at == 2) != 0 {
		goto bh
	}
	be = Q
bi:
	eZ = m.G1
	if eZ == 0 {
		goto bj
	}
bk:
	cm = R
bl:
	e1 = m.G1
	if e1 == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fb = m.G1
	if fb == 1 {
		f = bb
		g = H
		h = I
		i = X
		j = D
		k = r
		l = ar
		n = P
		o = s
		p = 0
		goto a
	}
	S = cn
	goto y
aZ:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 20
	ev = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(Z)))
	ex = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	eA = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	as = ew
	b9 = eA
	ca = ex
	cb = ey
	cc = ez
	goto a0
c:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = bi
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bf
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = au
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 20
	cn = 0
	goto f
a1:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	at = eH
	goto a2
a3:
	eJ = m.G0
	cd = eJ - 16
	m.G0 = cd
	ce = as + 17
	cf = 24
	if uint32(cf) < uint32(ce) {
		goto bn
	}
	bc = cf
bo:
	m.StepsLeft = b - 1
	eK = Fn5755(m, bc)
	a = m.M
	b = m.StepsLeft
	eL = *(*int32)(unsafe.Add(a, _consts[8]))
	aa = base.B2i32(eK == 0)
	ab = bc
	ac = cd
	au = eL
	goto a4
bn:
	bc = ce
	goto bo
a5:
	if aa != 0 {
		Q = as
		cj = aa
		goto ba
	}
	m.StepsLeft = b - 1
	cg = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = cg
	av = cg
	goto a6
a7:
	m.StepsLeft = b - 1
	eO = Fn5601(m, av, au, 5, ab)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		bf = av
		bg = aa
		bh = ab
		bi = 0
		goto c
	}
	ad = eO
	goto a8
a9:
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+16))) = uint8(ci)
	*(*int32)(unsafe.Add(a, uint32(ad+12))) = ci
	cm = ad
	goto bl
bb:
	m.StepsLeft = b - 1
	ck = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = ck
	aw = ck
	goto bc
bd:
	m.StepsLeft = b - 1
	eT = Fn5601(m, aw, au, 8197, 24)
	a = m.M
	b = m.StepsLeft
	cl = 1
	eU = m.G1
	if eU == cl {
		bf = Q
		bg = aw
		bh = ab
		bi = cl
		goto c
	}
	R = eT
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(R+20))) = Q
	*(*int64)(unsafe.Add(a, uint32(R+12))) = 0
	bd = R + 16
	goto bg
bh:
	ax = 1
	m.StepsLeft = b - 1
	eX = Fn5803(m, ax, Q, ax, ax)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == ax {
		bf = Q
		bg = R
		bh = bd
		bi = 2
		goto c
	}
	be = eX
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	e0 = 0
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(e0)
	goto bk
bm:
	m.G0 = ac + 16
	cn = cm
	goto f
z:
	bj = 1
	m.StepsLeft = b - 1
	fd = Fn9518(m, S, 25165998, bj)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == bj {
		f = S
		g = H
		h = I
		i = X
		j = D
		k = r
		l = ar
		n = P
		o = s
		p = bj
		goto a
	}
	d = fd
	goto A
B:
	T = 0
	fg = m.G1
	if fg == 2 {
		goto bp
	}
	co = T
	cp = T
	cq = T
	bk = T
	ay = T
bq:
	fq = m.G1
	if fq == 2 {
		goto br
	}
	az = T
bs:
	fx = m.G1
	if fx == 0 {
		goto bt
	}
	ag = co
	aA = cp
	aB = cq
bu:
	fB = m.G1
	if aA != 0 {
		goto bv
	}
	cs = 1
bw:
	if cs != 0 {
		goto bx
	}
	aC = ag
by:
	fG = m.G1
	if fG == 0 {
		goto bz
	}
	aD = aA
bA:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(az == 1) != 0 {
		goto bB
	}
	ah = aC
bC:
	fK = m.G1
	if fK == 0 {
		goto bD
	}
	bm = aD
	bn = ay
bE:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(az == 2) != 0 {
		goto bF
	}
	cy = bk
bG:
	fO = m.G1
	if fO == 0 {
		goto bH
	}
bI:
	cz = ah
bJ:
	fP = m.G1
	if fP == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fZ = m.G1
	if fZ == 1 {
		f = S
		g = H
		h = I
		i = X
		j = D
		k = r
		l = d
		n = P
		o = s
		p = 2
		goto a
	}
	c = cA
	goto C
bp:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 20
	fk = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(af)))
	fm = *(*int32)(unsafe.Add(a, uint32(af)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(af)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(af)+16))
	fp = *(*int32)(unsafe.Add(a, uint32(af)+4))
	co = fl
	cp = fp
	cq = fm
	bk = fo
	ay = fn
	goto bq
d:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = br
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bo
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = bk
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 20
	cA = 0
	goto g
br:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	az = fw
	goto bs
bt:
	fy = m.G0
	cr = fy - 16
	m.G0 = cr
	fz = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	fA = Fn5755(m, 24)
	a = m.M
	b = m.StepsLeft
	ag = fz
	aA = base.B2i32(fA == 0)
	aB = cr
	goto bu
bv:
	cs = fB
	goto bw
bx:
	fC = m.G1
	ct = 0
	if base.B2i32(fC == ct)|base.B2i32(az == ct) != 0 {
		goto bL
	}
	bl = ag
bM:
	fF = m.G1
	if fF == 0 {
		cz = bl
		goto bJ
	}
	aC = bl
	goto by
bL:
	m.StepsLeft = b - 1
	fD = Fn5602(m, ag, 8199, 24)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		bo = ag
		bp = aA
		bq = ay
		br = 0
		goto d
	}
	bl = fD
	goto bM
bz:
	m.StepsLeft = b - 1
	cu = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = cu
	aD = cu
	goto bA
bB:
	m.StepsLeft = b - 1
	fI = Fn5601(m, aD, aC, 7, 24)
	a = m.M
	b = m.StepsLeft
	cv = 1
	fJ = m.G1
	if fJ == cv {
		bo = aC
		bp = aD
		bq = ay
		br = cv
		goto d
	}
	ah = fI
	goto bC
bD:
	cw = ah + 20
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = ah + 12
	*(*int64)(unsafe.Add(a, uint32(cx))) = 0
	bm = cw
	bn = cx
	goto bE
bF:
	m.StepsLeft = b - 1
	fM = Fn5699(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		bo = ah
		bp = bm
		bq = bn
		br = 2
		goto d
	}
	cy = fM
	goto bG
bH:
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	*(*int32)(unsafe.Add(a, uint32(bm))) = cy
	goto bI
bK:
	m.G0 = aB + 16
	cA = cz
	goto g
D:
	bs = 0
	f1 = m.G1
	if f1 == 2 {
		goto bN
	}
	bt = bs
	cC = bs
bO:
	f8 = m.G1
	if f8 != 0 {
		goto bP
	}
	bu = 0
bQ:
	f9 = m.G1
	ga = m.G1
	if ga == 2 {
		goto bR
	}
	cD = bs
bS:
	if base.B2i32(f9 == 0)|base.B2i32(cD == 0) != 0 {
		goto bT
	}
	bv = bt
bU:
	gj = m.G1
	if gj == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gw = m.G1
	if gw == 1 {
		f = S
		g = H
		h = I
		i = c
		j = D
		k = r
		l = d
		n = P
		o = s
		p = 3
		goto a
	}
	F = cG
	goto E
bN:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 8
	f5 = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(cB)))
	f7 = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	bt = f7
	cC = f6
	goto bO
bW:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = 0
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = bu
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = bt
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 8
	cG = 0
	goto h
bP:
	bu = cC
	goto bQ
bR:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	cD = gg
	goto bS
bT:
	m.StepsLeft = b - 1
	gh = Fn4615(m)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		goto bW
	}
	bv = gh
	goto bU
bV:
	if bv < 0 {
		bw = bu
		goto i
	}
	cE = bv & 16777215
	gk = *(*int32)(unsafe.Add(a, _consts[77]))
	if gk <= cE {
		bw = 0
		goto i
	}
	gl = *(*int32)(unsafe.Add(a, uint32(cE<<4)+uint32(_consts[78])))
	bw = gl
i:
	cG = bw
	goto h
F:
	gy = *(*int32)(unsafe.Add(a, _consts[47]))
	aE = gy
	goto G
H:
	if aE != 0 {
		cZ = aE
		goto L
	}
	aF = E + 4
	goto I
J:
	aj = 0
	gB = m.G1
	if gB == 2 {
		goto bX
	}
	aH = aF
	cH = aj
	cI = aj
	cJ = aj
bY:
	gK = m.G1
	if gK == 2 {
		goto bZ
	}
	cK = aj
b0:
	gR = m.G1
	if gR == 0 {
		goto b1
	}
	cQ = aj
	aJ = cH
	cR = cI
	aK = cJ
b2:
	gV = m.G1
	if gV == 0 {
		goto b3
	}
	bz = cR
b4:
	gY = m.G1
	cY = 0
	if base.B2i32(gY == cY)|base.B2i32(cK == cY) != 0 {
		goto b5
	}
j:
	g0 = m.G1
	if g0 == 0 {
		goto b6
	}
k:
	ha = m.G1
	if ha == 1 {
		f = aF
		g = H
		h = I
		i = c
		j = D
		k = r
		l = d
		n = F
		o = s
		p = 4
		goto a
	}
	goto K
bX:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 16
	gF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(aG)))
	gH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = gG
	cH = gJ
	cI = gH
	cJ = gI
	goto bY
b7:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = bA
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aH
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = aJ
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 16
	goto k
bZ:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	cK = gQ
	goto b0
b1:
	gS = m.G0
	bx = gS - 16
	m.G0 = bx
	cL = *(*int32)(unsafe.Add(a, _consts[79]))
	cM = *(*int32)(unsafe.Add(a, _consts[47]))
	if cM != 0 {
		aI = cM
		goto l
	}
	m.StepsLeft = b - 1
	cN = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = cN
	cO = 0
	cP = *(*int32)(unsafe.Add(a, uint32(cN+28)))
	if cP == cO {
		aI = cO
		goto l
	}
	gT = *(*int32)(unsafe.Add(a, uint32(cP+12)))
	aI = gT
l:
	gU = *(*int32)(unsafe.Add(a, uint32(cL+44)))
	cQ = base.B2i32(aI != gU)
	aJ = bx
	cR = aI
	aK = cL
	goto b2
b3:
	if cQ == 0 {
		goto b8
	}
	cU = *(*int32)(unsafe.Add(a, _consts[47]))
	if cU != 0 {
		by = cU
		goto m
	}
	m.StepsLeft = b - 1
	cV = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = cV
	cW = 0
	cX = *(*int32)(unsafe.Add(a, uint32(cV+28)))
	if cX == cW {
		by = cW
		goto m
	}
	gX = *(*int32)(unsafe.Add(a, uint32(cX+12)))
	by = gX
m:
	bz = by
	goto b4
b8:
	cS = aK + 48
	gW = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = gW + 1
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT
	*(*int32)(unsafe.Add(a, uint32(aH))) = cT
	goto j
b5:
	bA = 0
	m.StepsLeft = b - 1
	Fn11437(m, bz, aK, bA, bA, aH)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		goto b7
	}
	goto j
b6:
	m.G0 = aJ + 16
	goto k
M:
	c0 = *(*int32)(unsafe.Add(a, _consts[80]))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	aM = c0
	aN = base.B2i32(c1 == 0)
	bB = c1
	goto N
O:
	if aN != 0 {
		dt = aM
		du = aN
		dv = bB
		dw = D
		goto an
	}
	c2 = aM + 4
	goto P
R:
	c5 = 61
	m.StepsLeft = b - 1
	c6 = Fn12668(m, B, c5)
	a = m.M
	b = m.StepsLeft
	he = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if he == c5 {
		goto b9
	}
	bC = 0
ca:
	aO = base.B2i32(bC == 0)
	y = bC
	goto S
b9:
	bC = c6
	goto ca
T:
	if aO != 0 {
		bP = aO
		do = B
		goto ae
	}
	aP = y - B
	goto U
V:
	bD = 0
	hh = m.G1
	if hh == 2 {
		goto cb
	}
	aR = B
	bE = aP
	c7 = bD
	c8 = bD
cc:
	hq = m.G1
	if hq == 2 {
		goto cd
	}
	c9 = bD
ce:
	hx = m.G1
	if hx == 0 {
		goto cf
	}
	bF = c7
	bG = c8
cg:
	hA = m.G1
	da = 0
	if base.B2i32(hA == da)|base.B2i32(c9 == da) != 0 {
		goto ch
	}
	db = aR
ci:
	hD = m.G1
	if hD == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hN = m.G1
	if hN == 1 {
		f = A
		g = aP
		h = B
		i = c
		j = y
		k = r
		l = d
		n = F
		o = s
		p = 5
		goto a
	}
	aT = dc
	goto W
cb:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 16
	hl = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	hn = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	aR = hm
	bE = hn
	c7 = hp
	c8 = ho
	goto cc
ck:
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = 0
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 4
	hJ = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = bF
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 16
	dc = 0
	goto n
cd:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 4
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	c9 = hw
	goto ce
cf:
	hy = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	hz = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	bF = hy
	bG = hz
	goto cg
ch:
	m.StepsLeft = b - 1
	hB = Fn9473(m, bF, aR, bE, bG)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		goto ck
	}
	db = hB
	goto ci
cj:
	dc = db
	goto n
X:
	m.StepsLeft = b - 1
	hP = Fn3984(m, c, aT)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		f = A
		g = aT
		h = B
		i = c
		j = y
		k = r
		l = d
		n = F
		o = s
		p = 6
		goto a
	}
	dd = hP
	goto Y
Z:
	ak = dd
	goto aa
ab:
	aU = 0
	hT = m.G1
	if hT == 2 {
		goto cl
	}
	aW = ak
	bH = aU
	bI = aU
	bJ = aU
cm:
	h2 = m.G1
	if h2 == 2 {
		goto cn
	}
	bK = aU
co:
	h9 = m.G1
	if h9 == 0 {
		goto cp
	}
	aX = aW
cq:
	ib = m.G1
	de = 0
	if base.B2i32(ib == de)|base.B2i32(bK == de) != 0 {
		goto cr
	}
cs:
	id = m.G1
	if id == 0 {
		goto ct
	}
	al = aX
cu:
	ie = m.G1
	if ie == 0 {
		goto cv
	}
	bL = bH
	bM = bI
	bN = bJ
cw:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(bK == 1) != 0 {
		goto cx
	}
	dh = al
cy:
	im = m.G1
	if im == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iw = m.G1
	if iw == 1 {
		f = A
		g = ak
		h = B
		i = c
		j = y
		k = r
		l = d
		n = F
		o = s
		p = 7
		goto a
	}
	bO = dn
	goto ac
cl:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 16
	hX = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(aV)))
	hZ = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = hY
	bH = h1
	bI = hZ
	bJ = h0
	goto cm
p:
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(io))) = dm
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 4
	is = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = di
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = dj
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 16
	dn = 0
	goto o
cn:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 4
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	bK = h8
	goto co
cp:
	if aW != 0 {
		al = aW
		goto cu
	}
	ia = *(*int32)(unsafe.Add(a, _consts[10]))
	aX = ia
	goto cq
cr:
	df = 0
	m.StepsLeft = b - 1
	Fn5036(m, aX, 25235067, df)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		di = aX
		dj = bH
		dk = bI
		dl = bJ
		dm = df
		goto p
	}
	goto cs
ct:
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	ig = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	ih = Fn12676(m, al)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ii = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	bL = ih
	bM = ii
	bN = ig
	goto cw
cx:
	m.StepsLeft = b - 1
	ik = Fn9473(m, bN, al, bL, bM)
	a = m.M
	b = m.StepsLeft
	dg = 1
	il = m.G1
	if il == dg {
		di = al
		dj = bL
		dk = bM
		dl = bN
		dm = dg
		goto p
	}
	dh = ik
	goto cy
cz:
	dn = dh
	goto o
af:
	bQ = do
	goto ag
ah:
	m.StepsLeft = b - 1
	iA = Fn3984(m, c, 2)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		f = A
		g = bP
		h = bQ
		i = c
		j = y
		k = r
		l = d
		n = F
		o = s
		p = 8
		goto a
	}
	dp = iA
	goto ai
aj:
	m.StepsLeft = b - 1
	iD = Fn3984(m, c, aZ)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		f = A
		g = bR
		h = aZ
		i = c
		j = y
		k = r
		l = d
		n = F
		o = s
		p = 9
		goto a
	}
	bS = iD
	goto ak
al:
	bT = *(*int32)(unsafe.Add(a, uint32(A)))
	dq = A + 4
	if bT != 0 {
		A = dq
		c3 = bS
		B = bT
		c4 = y
		goto Q
	}
	dr = dq
	ds = bT
	goto am
ao:
	dx = 0
	iH = *(*int32)(unsafe.Add(a, _consts[47]))
	if iH == dx {
		goto cA
	}
cB:
	dA = c + 12
	dB = dx
	dC = 0
	dD = c + 20
	goto ap
cA:
	G = *(*int32)(unsafe.Add(a, _consts[79]))
	iI = *(*int32)(unsafe.Add(a, uint32(G+184)))
	dy = *(*int32)(unsafe.Add(a, uint32(G+44)))
	if iI != dy {
		goto q
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(G+188)))
	iK = *(*int32)(unsafe.Add(a, uint32(G+48)))
	if iJ != iK {
		goto q
	}
	m.StepsLeft = b - 1
	Fn10052(m, G, dy)
	a = m.M
	b = m.StepsLeft
q:
	bU = G + 48
	iL = *(*int32)(unsafe.Add(a, uint32(bU)))
	dz = iL - 1
	*(*int32)(unsafe.Add(a, uint32(bU))) = dz
	*(*int32)(unsafe.Add(a, uint32(E+4))) = dz
	iM = *(*int32)(unsafe.Add(a, uint32(bU)))
	if iM == 0 {
		goto cC
	}
cD:
	goto cB
cC:
	*(*int32)(unsafe.Add(a, uint32(G+44))) = 0
	m.StepsLeft = b - 1
	Fn10034(m, G+40)
	a = m.M
	b = m.StepsLeft
	goto cD
ar:
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	bV = dG & 8192
	an = dG
	goto as
at:
	if bV == 0 {
		goto cE
	}
	if uint32(J) < uint32(int32(uint32(an)>>15)&127) {
		U = q
		a8 = q
		a9 = an
		N = a0
		aq = J
		V = a1
		W = am
		goto e
	}
	dI = q
cF:
	dJ = 0
	dK = dI
	dL = dJ
	dM = dJ
	v = c + 20
	goto au
cE:
	dH = *(*int32)(unsafe.Add(a, uint32(q)))
	iP = base.B2i32(dH <= J)
	if dH <= J {
		dI = iP
		goto cF
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(am)))
	U = q
	a8 = iQ
	a9 = an
	N = a0
	aq = J
	V = a1
	W = am
	goto e
aw:
	if K&8192 != 0 {
		goto cG
	}
	iS = *(*int32)(unsafe.Add(a, uint32(q)))
	dO = iS
cH:
	a3 = base.B2i32(dO <= t)
	goto ax
cG:
	dO = int32(uint32(K)>>15) & 127
	goto cH
ay:
	if a3 != 0 {
		b0 = a3
		b1 = K
		b2 = a2
		goto aL
	}
	ao = base.B2i32(t <= 0)
	goto az
aA:
	dP = iU
	goto aB
aC:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(e == 10) != 0 {
		goto cI
	}
	dQ = ao
cJ:
	iY = m.G1
	if iY != 0 {
		goto cK
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(c)))
	dR = iZ
cL:
	dS = dQ
	L = dR
	goto aD
cI:
	m.StepsLeft = b - 1
	iW = Fn9518(m, d, 25384331, 2)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		f = q
		g = ao
		h = K
		i = c
		j = t
		k = u
		l = d
		n = v
		o = a2
		p = 10
		goto a
	}
	dQ = iW
	goto cJ
cK:
	dR = K
	goto cL
aE:
	if L&8192 != 0 {
		goto cM
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(v)))
	dT = i1
cN:
	dU = *(*int32)(unsafe.Add(a, uint32(dT+u)))
	ap = dU
	C = base.B2i32(dU == 2)
	goto aF
cM:
	dT = q
	goto cN
aG:
	dV = i2
	goto aH
aI:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(e == 11) != 0 {
		goto cO
	}
	a4 = ap
cP:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(e == 12) != 0 {
		goto cQ
	}
	bW = a4
cR:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(e == 13) != 0 {
		goto cS
	}
	dW = bW
cT:
	jc = m.G1
	if jc == 0 {
		goto cU
	}
	a5 = dW
	a6 = L
cV:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(e == 14) != 0 {
		goto cW
	}
	a7 = a5
cX:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(e == 15) != 0 {
		goto cY
	}
	dX = a7
cZ:
	jm = m.G1
	if jm != 0 {
		goto c0
	}
	jn = *(*int32)(unsafe.Add(a, uint32(c)))
	dY = jn
c1:
	bY = dX
	bZ = dY
	goto aJ
cO:
	m.StepsLeft = b - 1
	i4 = Fn9641(m, ap)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		f = q
		g = ap
		h = L
		i = c
		j = t
		k = u
		l = d
		n = v
		o = C
		p = 11
		goto a
	}
	a4 = i4
	goto cP
cQ:
	m.StepsLeft = b - 1
	i7 = Fn9607(m, d, a4)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		f = q
		g = a4
		h = L
		i = c
		j = t
		k = u
		l = d
		n = v
		o = C
		p = 12
		goto a
	}
	bW = i7
	goto cR
cS:
	m.StepsLeft = b - 1
	ja = Fn9518(m, d, 25378844, 4)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		f = q
		g = bW
		h = L
		i = c
		j = t
		k = u
		l = d
		n = v
		o = C
		p = 13
		goto a
	}
	dW = ja
	goto cT
cU:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if jd&32 == 0 {
		goto c2
	}
	bX = q
c3:
	jf = *(*int32)(unsafe.Add(a, uint32(bX+u+4)))
	a5 = jf
	a6 = bX
	goto cV
c2:
	je = *(*int32)(unsafe.Add(a, uint32(v)))
	bX = je
	goto c3
cW:
	m.StepsLeft = b - 1
	jh = Fn9641(m, a5)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		f = q
		g = a5
		h = a6
		i = c
		j = t
		k = u
		l = d
		n = v
		o = C
		p = 14
		goto a
	}
	a7 = jh
	goto cX
cY:
	m.StepsLeft = b - 1
	jk = Fn9607(m, d, a7)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		f = q
		g = a7
		h = a6
		i = c
		j = t
		k = u
		l = d
		n = v
		o = C
		p = 15
		goto a
	}
	dX = jk
	goto cZ
c0:
	dY = a6
	goto c1
aK:
	dN = bY
	K = bZ
	t = t + 2
	u = u + 8
	a2 = C
	goto av
aM:
	dZ = 1
	m.StepsLeft = b - 1
	jq = Fn9518(m, d, 25165942, dZ)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == dZ {
		f = q
		g = b0
		h = b1
		i = c
		j = t
		k = u
		l = d
		n = v
		o = b2
		p = 16
		goto a
	}
	d0 = jq
	goto aN
aO:
	m.G0 = E + 16
	m.StepsLeft = b
	return d
aP:
	ju = *(*int32)(unsafe.Add(a, uint32(a8+N)))
	ba = ju
	goto aQ
aR:
	m.StepsLeft = b - 1
	jw = Fn6025(m, ba, V)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		f = U
		g = ba
		h = a9
		i = c
		j = N
		k = aq
		l = d
		n = V
		o = W
		p = 17
		goto a
	}
	O = jw
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = c
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if jz&32 != 0 {
		goto c4
	}
	jA = *(*int32)(unsafe.Add(a, uint32(W)))
	d1 = jA
c5:
	*(*int32)(unsafe.Add(a, uint32(d1+N))) = O
	b3 = base.B2i32(O == 0)
	goto aU
c4:
	d1 = U
	goto c5
aV:
	if b3 != 0 {
		goto b
	}
	if O&3 != 0 {
		goto b
	}
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5606(m, c, O)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		f = U
		g = b3
		h = O
		i = c
		j = N
		k = aq
		l = d
		n = V
		o = W
		p = 18
		goto a
	}
	goto b
aY:
	d2 = E + 12
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = d2
	jF = *(*int32)(unsafe.Add(a, uint32(d2)))
	q = U
	dE = jF
	dF = O
	a0 = N + 4
	J = aq + 1
	a1 = V
	am = W
	goto aq
}
func Fn6555(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, eA, eB, eC, eD, eE, c, eF, eG, eH, eI, eJ, eK, eL, eM, eN int32
	var eO, eP, eQ, eR, eS, eT, P, Q, cM, bz, bA, bB, cN, bC, bD, bE int32
	var bF, bG, cO, bH, bI, eU, eV, eW, eX, eY, eZ, e0, h, e1, e2, cP int32
	var cQ, e3, aO, d, W, e4, cR, cS, cT, I, R, X, Y, Z, aP, bJ int32
	var S, bK, an, ao, ap, e5, cU, cV, aQ, aq, ar, e6, cW, e7, cX, e8 int32
	var e9, bL, fa, fb, fc, bM, cY, cZ, c0, bN, aR, fd, bO, fe, ff, fg int32
	var fh, fi, bP, fj, fk, fl, as, c1, c2, fm, fn, fo, fp, fq, fr, fs int32
	var c3, ft, c4, fu, aS, aT, fv, c5, bQ, fw, fx, aa, fy, bR, c6, fz int32
	var c7, c8, fA, fB, fC, fD, fE, fF, bS, fG, fH, fI, c9, da, fJ, bT int32
	var fK, ab, aU, ac, T, fL, bU, fM, db, fN, aV, aW, ag, aX, ad, fO int32
	var bV, fP, fQ, N, fR, fS, aY, fT, fU, dc, bW, bX, fV, dd, de, fW int32
	var aZ, bY, fX, fY, fZ, f0, f1, f2, f3, f4, a0, f5, f6, f7, f8, f9 int32
	var ga, gb, gc, df, gd, ge, dg, gf, gg, gh, gi, gj, gk, dh, gl, gm int32
	var gn, gp, gq, di, gr, bZ, gs, a1, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, J, K, gt, dt, du, dv, D, E, F, at, au, b0, b1, ah int32
	var av, aw, ax, ay, gu, gv, a2, a3, gw, b2, gx, gy, e, gz, dw, a4 int32
	var a5, gA, dx, dy, G, B, C, b3, j, O, b4, az, gB, gC, gD, k int32
	var gE, b5, gF, dz, gG, gH, a6, L, gI, dA, b6, gJ, gK, gL, gM, gN int32
	var a7, gO, gP, gQ, gR, U, ai, a8, b7, gS, gT, gU, gV, gW, gX, gY int32
	var aj, gZ, dB, b8, dC, g0, g1, dD, g2, dE, dF, b9, ca, g3, dG, g4 int32
	var g5, cb, a9, g6, g7, dH, g8, dI, g9, dJ, dK, dL, cc, ha, dM, cd int32
	var hb, hc, ba, hd, he, hf, ce, cf, hg, hh, hi, hj, cg, hk, hl, hm int32
	var aA, aB, aC, hn, ho, hp, hq, hr, hs, bb, ht, hu, hv, ch, hw, H int32
	var hx, aD, hy, dN, hz, bc, hA, hB, hC, ci, cj, hD, hE, hF, dO, bd int32
	var dP, V, hG, hH, dQ, dR, dS, dT, hI, ck, aE, be, hJ, bf, hK, hL int32
	var hM, hN, hO, bg, hP, hQ, hR, hS, bh, cl, cm, cn, hT, hU, hV, hW int32
	var hX, hY, hZ, co, h0, h1, bi, h2, dU, dV, h3, h4, aF, h5, h6, h7 int32
	var h8, cp, cq, cr, h9, ia, dW, ib, dX, ic, dY, dZ, d0, d1, d2, id int32
	var ie, ig, ih, ii, ij, bj, ik, il, im, d3, in, bk, io, d4, ip, iq int32
	var ir, is, it, cs, iu, iv, iw, ct, cu, d5, ix, iy, iz, iA, iB, iC int32
	var iD, cv, iE, iF, aG, iG, bl, bm, iH, d6, iI, iJ, d7, iK, bn, iL int32
	var cw, iM, iN, d8, iO, d9, ea, iP, iQ, iR, iS, iT, iU, cx, iV, iW int32
	var iX, eb, iY, cy, iZ, cz, aH, bo, bp, bq, i0, cA, ec, ed, ee, cB int32
	var br, i1, cC, i2, i3, i4, i5, i6, cD, i7, i8, i9, aI, ef, eg, ja int32
	var jb, jc, jd, je, jf, jg, eh, jh, ei, ji, bs, bt, jj, ej, cE, jk int32
	var jl, ae, jm, cF, ek, jn, el, em, jo, jp, jq, jr, js, jt, cG, ju int32
	var jv, jw, en, jx, cH, jy, bu, bv, af, cI, bw, cJ, bx, jz, aJ, eo int32
	var ep, eq, er, es, ak, al, cK, aK, am, aL, aM, aN, jA, jB, et, eu int32
	var jC, jD, cL, jE, jF, jG, jH, jI, jJ, jK, jL, by, jM, jN, jO, jP int32
	var jQ, jR, jS, jT, ev, jU, jV, ew, jW, jX, jY, jZ, j0, j1, ex, j2 int32
	var j3, j4, j5, j6, ey, j7, ez, i, j8, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, j9, ka, kb, kc, kd, ke, f, kf int32
	var kg, kh int32
	g = 0
	eA = m.G1
	if eA == 2 {
		goto s
	}
	P = l0
	Q = l1
	cM = g
	bz = g
	bA = g
	bB = g
	cN = g
	bC = g
	bD = g
	bE = g
	bF = g
	bG = g
	cO = g
	bH = g
	bI = g
t:
	eU = m.G1
	if eU == 2 {
		goto u
	}
	h = g
v:
	e1 = m.G1
	if e1 == 0 {
		goto w
	}
	aO = cM
	d = cN
	W = cO
x:
	e4 = m.G1
	if e4 == 0 {
		goto y
	}
	cS = aO
	cT = bA
	I = bB
	R = bE
	X = bH
	Y = bI
z:
	Z = P
	aP = cS
	bJ = bz
	S = cT
	bK = bC
	an = bD
	ao = bF
	ap = bG
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = m.G1
	if e5 == 0 {
		goto A
	}
	aQ = aP
	aq = bJ
	ar = bK
B:
	e6 = m.G1
	if aq != 0 {
		goto C
	}
	cW = 1
D:
	if cW == 0 {
		ab = Z
		aU = aQ
		ac = S
		T = ar
		goto f
	}
	e7 = m.G1
	cX = 0
	if base.B2i32(e7 == cX)|base.B2i32(h == cX) != 0 {
		goto E
	}
	bL = aQ
F:
	fa = m.G1
	if fa == 0 {
		goto G
	}
	bN = Z
	aR = bL
H:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(h == 1) != 0 {
		goto I
	}
	bT = S
J:
	fK = m.G1
	if fK == 0 {
		i = bT
		goto a
	}
	ab = bN
	aU = aR
	ac = bT
	T = ar
f:
	fL = m.G1
	if fL == 0 {
		goto K
	}
	aV = aU
	aW = aq
	ag = an
	aX = ao
	ad = ap
L:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(h == 2) != 0 {
		goto M
	}
	N = aV
N:
	fR = m.G1
	if fR == 0 {
		goto O
	}
	bW = aW
	bX = aX
P:
	fV = m.G1
	if fV == 0 {
		goto Q
	}
	aZ = ab
	bY = Q
R:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(h == 3) != 0 {
		goto S
	}
	bZ = ac
T:
	gs = m.G1
	if gs == 0 {
		i = bZ
		goto a
	}
	a1 = aZ
	dj = bY
	dk = N
	dl = bW
	dm = bZ
	dn = I
	do = T
	dp = ag
	dq = R
	dr = bX
	ds = ad
	J = X
	K = Y
U:
	gt = m.G1
	if gt == 0 {
		goto V
	}
	du = dm
	dv = dp
	D = dq
	E = ds
	F = W
W:
	at = a1
	au = dj
	b0 = dk
	b1 = dl
	ah = du
	av = dn
	aw = do
	ax = dv
	ay = dr
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gu = m.G1
	if gu == 0 {
		goto X
	}
	a2 = b0
	a3 = b1
Y:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(h == 4) != 0 {
		goto Z
	}
	e = ax
aa:
	gz = m.G1
	if gz == 0 {
		goto ab
	}
	a4 = a2
	a5 = a3
ac:
	gA = m.G1
	if gA == 0 {
		goto ad
	}
	dx = a4
	dy = av
ae:
	G = at
	B = au
	C = dx
	b3 = a5
	j = ah
	O = dy
	b4 = aw
	az = ay
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(h == 5) != 0 {
		goto ag
	}
	k = b4
ah:
	gE = m.G1
	if gE != 0 {
		goto ai
	}
	b5 = base.B2i32(k <= 0)
aj:
	gF = m.G1
	if gF == 0 {
		goto ak
	}
	a6 = b5
	L = az
al:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(h == 6) != 0 {
		goto am
	}
	H = O
an:
	hx = m.G1
	if hx != 0 {
		goto ao
	}
	aD = base.B2i32(H&-3 == 0)
ap:
	hy = m.G1
	if hy == 0 {
		goto aq
	}
	bc = G
ar:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(h == 7) != 0 {
		goto as
	}
at:
	hC = m.G1
	if hC == 0 {
		goto au
	}
	ci = bc
	cj = aD
av:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(h == 8) != 0 {
		goto aw
	}
	dO = H
ax:
	bd = ci
	dP = cj
	V = dO
ay:
	hG = m.G1
	if hG == 0 {
		goto az
	}
	ck = bd
	aE = B
	be = dP
aA:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(h == 9) != 0 {
		goto aB
	}
	bk = ck
aC:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(h == 10) != 0 {
		goto aD
	}
	cy = j
aE:
	iZ = m.G1
	if iZ == 0 {
		i = cy
		goto a
	}
	cz = bk
	aH = aE
	bo = be
	bp = cy
	bq = V
h:
	i0 = m.G1
	if i0 == 0 {
		goto aF
	}
	cB = cz
	br = C
aG:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(h == 11) != 0 {
		goto aH
	}
	cH = bp
aI:
	jy = m.G1
	if jy == 0 {
		i = cH
		goto a
	}
	bu = cB
	bv = aH
	af = br
	cI = bo
	bw = cH
	cJ = bq
	bx = L
i:
	jz = m.G1
	if jz == 0 {
		goto aJ
	}
	eq = cI
	er = cJ
	es = k
aK:
	ak = bu
	al = bv
	cK = af
	aK = eq
	am = bw
	aL = er
	aM = es
	aN = bx
j:
	jA = m.G1
	if jA == 0 {
		goto aL
	}
	eu = cK
aM:
	jC = m.G1
	if jC == 0 {
		goto aN
	}
	cL = ak
aO:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(h == 12) != 0 {
		goto aP
	}
	ez = am
aQ:
	i = ez
a:
	j8 = m.G1
	if j8 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 60
	eE = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(c)))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	eR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = eF
	Q = eT
	cM = eG
	bz = eH
	bA = eJ
	bB = eI
	cN = eK
	bC = eL
	bD = eM
	bE = eN
	bF = eP
	bG = eO
	cO = eQ
	bH = eR
	bI = eS
	goto t
b:
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = A
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 4
	ke = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = z
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 60
	m.StepsLeft = b
	return 0
u:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	h = e0
	goto v
w:
	e2 = m.G0
	cP = e2 - 1040
	m.G0 = cP
	cQ = P + 32
	e3 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aO = base.B2i32(e3 == 0)
	d = cP
	W = cQ
	goto x
y:
	if aO != 0 {
		a1 = P
		dj = Q
		dk = aO
		dl = bz
		dm = bA
		dn = bB
		do = bC
		dp = bD
		dq = bE
		dr = bF
		ds = bG
		J = bH
		K = bI
		goto U
	}
	cR = 2
	cS = cR
	cT = cR
	I = P + 40
	R = P + 44
	X = P + 36
	Y = P + 104
	goto z
A:
	if aP != 2 {
		i = S
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(I)))
	cV = *(*int32)(unsafe.Add(a, uint32(R)))
	aQ = cU
	aq = base.B2i32(cU != cV)
	ar = cV
	goto B
C:
	cW = e6
	goto D
E:
	m.StepsLeft = b - 1
	e8 = Fn6262(m, Z)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		l = Z
		n = Q
		o = aQ
		p = aq
		q = S
		r = I
		s = ar
		t = an
		u = R
		v = ao
		w = ap
		x = W
		y = X
		z = Y
		A = 0
		goto b
	}
	bL = e8
	goto F
G:
	if 0 <= bL {
		goto aS
	}
	if Q != 0 {
		goto aT
	}
	bM = *(*int32)(unsafe.Add(a, _consts[81]))
	cY = 0
	cZ = base.B2i32(bM+1073741824 < cY)
	if cZ == cY {
		goto aU
	}
	bN = cZ
	aR = bM
	goto H
aS:
	fb = *(*int32)(unsafe.Add(a, uint32(R)))
	fc = *(*int32)(unsafe.Add(a, uint32(I)))
	ab = Z
	aU = fc
	ac = S
	T = fb
	goto f
aT:
	i = 6
	goto a
aU:
	c0 = 1
	i = bM<<(uint(c0)%32) | c0
	goto a
I:
	bO = 0
	fe = m.G1
	if fe == 2 {
		goto aV
	}
	as = aR
	c1 = bO
	c2 = bO
aW:
	fm = m.G1
	if fm == 2 {
		goto aX
	}
	c3 = bO
aY:
	ft = m.G1
	if ft == 0 {
		goto aZ
	}
	aS = c1
	aT = c2
a0:
	fv = m.G1
	c5 = 0
	if base.B2i32(fv == c5)|base.B2i32(c3 == c5) != 0 {
		goto a1
	}
	aa = aS
a2:
	fy = m.G1
	if fy == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	da = 1
	fJ = m.G1
	if fJ == da {
		l = bN
		n = Q
		o = aR
		p = aq
		q = S
		r = I
		s = ar
		t = an
		u = R
		v = ao
		w = ap
		x = W
		y = X
		z = Y
		A = da
		goto b
	}
	bT = c9
	goto J
aV:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 12
	fi = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(bP)))
	fk = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	as = fj
	c1 = fk
	c2 = fl
	goto aW
a4:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = 0
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = as
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = aT
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 12
	c9 = 0
	goto k
aX:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	c3 = fs
	goto aY
aZ:
	c4 = as >> 31
	fu = *(*int32)(unsafe.Add(a, _consts[82]))
	aS = fu
	aT = c4 ^ as - c4
	goto a0
a1:
	bQ = 1
	m.StepsLeft = b - 1
	fw = Fn4174(m, aS, bQ, bQ)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == bQ {
		goto a4
	}
	aa = fw
	goto a2
a3:
	bR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bR&16384 != 0 {
		goto a5
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = aT
	c7 = bR
	c8 = 1
a6:
	*(*int32)(unsafe.Add(a, uint32(aa+12))) = c8
	if as < 0 {
		goto a7
	}
a8:
	c9 = aa
	goto k
a5:
	c6 = bR&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(aa))) = c6
	c7 = c6
	c8 = aT
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(aa))) = c7 & -8193
	goto a8
K:
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	fM = *(*int32)(unsafe.Add(a, uint32(X)))
	db = bU + fM + aU
	*(*int32)(unsafe.Add(a, uint32(d)+1036)) = db
	fN = *(*int32)(unsafe.Add(a, uint32(Y)))
	aV = T + bU
	aW = d + 1036
	ag = bU
	aX = fN
	ad = db
	goto L
M:
	bV = 0
	m.StepsLeft = b - 1
	fP = Fn10459(m, aX, bV, bV, aW, aV, bV)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		l = ab
		n = Q
		o = aV
		p = aW
		q = ac
		r = I
		s = T
		t = ag
		u = R
		v = aX
		w = ad
		x = W
		y = X
		z = Y
		A = 2
		goto b
	}
	N = fP
	goto N
O:
	fS = *(*int32)(unsafe.Add(a, uint32(d)+1036))
	aY = fS - ad
	fT = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aY + fT
	fU = base.B2i32(6 < uint32(N))
	if 6 < uint32(N) {
		Z = ab
		aP = N
		bJ = fU
		S = ac
		bK = T
		an = ag
		ao = aY
		ap = ad
		goto e
	}
	dc = base.B2i32(int32(1)<<(uint(N)%32)&67 == 0)
	if int32(1)<<(uint(N)%32)&67 == 0 {
		Z = ab
		aP = N
		bJ = dc
		S = ac
		bK = T
		an = ag
		ao = aY
		ap = ad
		goto e
	}
	bW = dc
	bX = aY
	goto P
Q:
	dd = 0
	de = base.B2i32(Q == dd)
	if de != dd {
		fW = *(*int32)(unsafe.Add(a, uint32(ab+104)))
		aZ = fW
		bY = de
		goto R
	}
	i = 6
	goto a
S:
	fY = m.G1
	if fY == 2 {
		goto a9
	}
	a0 = aZ
ba:
	f5 = m.G1
	f6 = m.G1
	if f6 == 2 {
		goto bb
	}
	df = 0
bc:
	if base.B2i32(f5 == 0)|base.B2i32(df == 0) != 0 {
		goto bd
	}
	dg = a0
be:
	gf = m.G1
	if gf == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gr = m.G1
	if gr == 1 {
		l = aZ
		n = bY
		o = N
		p = bW
		q = ac
		r = I
		s = T
		t = ag
		u = R
		v = bX
		w = ad
		x = W
		y = X
		z = Y
		A = 3
		goto b
	}
	bZ = di
	goto T
a9:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	a0 = f4
	goto ba
bg:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = 0
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	dh = 4
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + dh
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = a0
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + dh
	di = 0
	goto l
bb:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	df = gc
	goto bc
bd:
	m.StepsLeft = b - 1
	gd = Fn10471(m, a0)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		goto bg
	}
	dg = gd
	goto be
bf:
	di = dg
	goto l
V:
	dt = 2
	du = dt
	dv = dt
	D = d + 1024
	E = a1 + 8
	F = a1 + 104
	goto W
X:
	if ax != 2 {
		i = ah
		goto a
	}
	gv = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(d)+1036)) = d
	a2 = gv
	a3 = d + 1036
	goto Y
Z:
	b2 = 0
	m.StepsLeft = b - 1
	gx = Fn10459(m, a2, b2, b2, a3, D, b2)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		l = at
		n = au
		o = a2
		p = a3
		q = ah
		r = av
		s = aw
		t = ax
		u = D
		v = ay
		w = E
		x = F
		y = J
		z = K
		A = 4
		goto b
	}
	e = gx
	goto aa
ab:
	dw = *(*int32)(unsafe.Add(a, uint32(d)+1036))
	a4 = dw
	a5 = base.B2i32(d == dw)
	goto ac
ad:
	if a5 != 0 {
		ak = at
		al = au
		cK = a4
		aK = a5
		am = ah
		aL = av
		aM = aw
		aN = ay
		goto j
	}
	dx = d
	dy = a4 - d
	goto ae
ag:
	m.StepsLeft = b - 1
	gC = Fn6524(m, G, C, O)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		l = G
		n = B
		o = C
		p = b3
		q = j
		r = O
		s = b4
		t = e
		u = D
		v = az
		w = E
		x = F
		y = J
		z = K
		A = 5
		goto b
	}
	k = gC
	goto ah
ai:
	b5 = b3
	goto aj
ak:
	if b5 != 0 {
		gG = *(*int32)(unsafe.Add(a, _consts[81]))
		gH = *(*int32)(unsafe.Add(a, uint32(G)))
		a6 = gH
		L = gG
		goto al
	}
	dz = base.B2i32(O == k)
	if O == k {
		ak = G
		al = B
		cK = C
		aK = dz
		am = j
		aL = O
		aM = k
		aN = az
		goto j
	}
	bu = G
	bv = B
	af = C + k
	cI = dz
	bw = j
	cJ = O
	bx = az
	goto i
am:
	dA = 2
	b6 = 0
	gJ = m.G1
	if gJ == dA {
		goto bh
	}
	U = L
	ai = a6
	a8 = 5
	b7 = dA
bi:
	gS = m.G1
	if gS == 2 {
		goto bj
	}
	aj = b6
bk:
	gZ = m.G1
	if gZ == 0 {
		goto bl
	}
	b8 = b6
	dC = b6
bm:
	g0 = m.G1
	if g0 == 0 {
		goto bn
	}
	dD = b8
bo:
	g2 = m.G1
	if g2 == 0 {
		goto bp
	}
	b9 = U
	ca = ai
bq:
	g3 = m.G1
	dG = 0
	if base.B2i32(g3 == dG)|base.B2i32(aj == dG) != 0 {
		goto br
	}
bs:
	g5 = m.G1
	if g5 == 0 {
		goto bt
	}
	cb = b9
	a9 = ca
bu:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(aj == 1) != 0 {
		goto bv
	}
	dI = a9
bw:
	g9 = m.G1
	if g9 == 0 {
		goto bx
	}
	dK = cb
by:
	dL = dK
	cc = dI
bz:
	ha = m.G1
	if ha == 0 {
		goto bA
	}
	dM = dL
	cd = cc
bB:
	hb = m.G1
	if hb == 0 {
		goto bC
	}
	ba = dM
bD:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(aj == 2) != 0 {
		goto bE
	}
bF:
	hf = m.G1
	if hf == 0 {
		goto bG
	}
	ce = ba
	cf = cd
bH:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(aj == 3) != 0 {
		goto bI
	}
bJ:
	hi = m.G1
	if hi == 0 {
		goto bK
	}
	cg = ce
bL:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(aj == 4) != 0 {
		goto bM
	}
bN:
	hm = m.G1
	if hm == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	hw = m.G1
	if hw == 1 {
		l = G
		n = B
		o = C
		p = a6
		q = j
		r = O
		s = k
		t = e
		u = D
		v = L
		w = E
		x = F
		y = J
		z = K
		A = 6
		goto b
	}
	H = ch
	goto an
bh:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 16
	gN = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(a7)))
	gP = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	U = gO
	ai = gP
	a8 = gQ
	b7 = gR
	goto bi
c:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = aC
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 4
	hs = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = aA
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = b7
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 16
	ch = 0
	goto d
bj:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 4
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	aj = gY
	goto bk
bl:
	dB = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	b8 = dB
	dC = base.B2i32(dB == 0)
	goto bm
bn:
	if dC != 0 {
		dM = U
		cd = ai
		goto bB
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b8+8)))
	if g1 < 0 {
		ce = U
		cf = ai
		goto bH
	}
	dD = base.B2i32(U == 6)
	goto bo
bp:
	if dD != 0 {
		cb = U
		a9 = ai
		goto bu
	}
	dE = 2
	dF = base.B2i32(U != 27)
	if U != 27 {
		dL = dF
		cc = dE
		goto bz
	}
	b9 = dF
	ca = dE
	goto bq
br:
	m.StepsLeft = b - 1
	Fn10146(m)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		aA = b9
		aB = ca
		aC = 0
		goto c
	}
	goto bs
bt:
	ch = a8
	goto d
bv:
	m.StepsLeft = b - 1
	g7 = Fn6268(m, a9, a8, b7)
	a = m.M
	b = m.StepsLeft
	dH = 1
	g8 = m.G1
	if g8 == dH {
		aA = cb
		aB = a9
		aC = dH
		goto c
	}
	dI = g7
	goto bw
bx:
	m.StepsLeft = b - 1
	dJ = Fn5302(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 6
	dK = dJ
	goto by
bA:
	ch = cc
	goto d
bC:
	hc = *(*int32)(unsafe.Add(a, _consts[83]))
	ba = hc
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn5036(m, ba, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		aA = ba
		aB = cd
		aC = 2
		goto c
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	m.StepsLeft = b - 1
	Fn10146(m)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		aA = ce
		aB = cf
		aC = 3
		goto c
	}
	goto bJ
bK:
	hj = *(*int32)(unsafe.Add(a, _consts[83]))
	cg = hj
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn5036(m, cg, 27750368, 0)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		aA = cg
		aB = cf
		aC = 4
		goto c
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	aD = a6
	goto ap
aq:
	if aD == 0 {
		goto bP
	}
	if H != 0 {
		cz = G
		aH = B
		bo = aD
		bp = j
		bq = H
		goto h
	}
	hz = *(*int32)(unsafe.Add(a, _consts[84]))
	bc = hz
	goto ar
bP:
	dN = base.B2i32(H&1 == 0)
	if H&1 == 0 {
		ci = G
		cj = dN
		goto av
	}
	bd = G
	dP = dN
	V = H >> 1
	goto ay
as:
	m.StepsLeft = b - 1
	Fn5036(m, bc, 25376396, 0)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		l = bc
		n = B
		o = C
		p = aD
		q = j
		r = H
		s = k
		t = e
		u = D
		v = L
		w = E
		x = F
		y = J
		z = K
		A = 7
		goto b
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	hE = Fn7407(m, H)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		l = ci
		n = B
		o = C
		p = cj
		q = j
		r = H
		s = k
		t = e
		u = D
		v = L
		w = E
		x = F
		y = J
		z = K
		A = 8
		goto b
	}
	dO = hE
	goto ax
az:
	hH = base.B2i32(V == 0)
	if V == 0 {
		cz = bd
		aH = B
		bo = hH
		bp = j
		bq = V
		goto h
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(E)))
	dR = base.B2i32(0 <= dQ)
	if 0 <= dQ {
		bu = bd
		bv = B
		af = C
		cI = dR
		bw = j
		cJ = V
		bx = L
		goto i
	}
	dS = 0
	dT = base.B2i32(B == dS)
	if dT != dS {
		hI = *(*int32)(unsafe.Add(a, _consts[83]))
		ck = dT
		aE = hI
		be = dR
		goto aA
	}
	i = 6
	goto a
aB:
	bf = 0
	hK = m.G1
	if hK == 2 {
		goto bQ
	}
	bh = 27750368
	cl = bf
	cm = bf
	cn = bf
bR:
	hT = m.G1
	if hT == 2 {
		goto bS
	}
	co = bf
bT:
	h0 = m.G1
	if h0 == 0 {
		goto bU
	}
	bi = bh
bV:
	h2 = m.G1
	dU = 0
	if base.B2i32(h2 == dU)|base.B2i32(co == dU) != 0 {
		goto bW
	}
bX:
	h4 = m.G1
	if h4 == 0 {
		goto bY
	}
	aF = bi
bZ:
	h5 = m.G1
	if h5 == 0 {
		goto b0
	}
	cp = cl
	cq = cm
	cr = cn
b1:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(co == 1) != 0 {
		goto b2
	}
	dX = aF
b3:
	ic = m.G1
	if ic == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	in = m.G1
	if in == 1 {
		l = ck
		n = aE
		o = C
		p = be
		q = j
		r = V
		s = k
		t = e
		u = D
		v = L
		w = E
		x = F
		y = J
		z = K
		A = 9
		goto b
	}
	bk = d3
	goto aC
bQ:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 16
	hO = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(bg)))
	hQ = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bh = hP
	cl = hS
	cm = hQ
	cn = hR
	goto bR
n:
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = d2
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 4
	ij = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = dY
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = d0
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = d1
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = dZ
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 16
	d3 = 0
	goto m
bS:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 4
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	co = hZ
	goto bT
bU:
	if bh != 0 {
		aF = bh
		goto bZ
	}
	h1 = *(*int32)(unsafe.Add(a, _consts[10]))
	bi = h1
	goto bV
bW:
	dV = 0
	m.StepsLeft = b - 1
	Fn5036(m, bi, 25235067, dV)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		dY = bi
		dZ = cl
		d0 = cm
		d1 = cn
		d2 = dV
		goto n
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	h6 = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	h7 = Fn12676(m, aF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h8 = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	cp = h7
	cq = h8
	cr = h6
	goto b1
b2:
	m.StepsLeft = b - 1
	ia = Fn9473(m, cr, aF, cp, cq)
	a = m.M
	b = m.StepsLeft
	dW = 1
	ib = m.G1
	if ib == dW {
		dY = aF
		dZ = cp
		d0 = cq
		d1 = cr
		d2 = dW
		goto n
	}
	dX = ia
	goto b3
b4:
	d3 = dX
	goto m
aD:
	d4 = 0
	ip = m.G1
	if ip == 2 {
		goto b5
	}
	ct = aE
	cu = bk
	d5 = d4
b6:
	ix = m.G1
	if ix == 2 {
		goto b7
	}
	cv = d4
b8:
	iE = m.G1
	if iE == 0 {
		goto b9
	}
	bl = cu
	bm = d5
ca:
	iH = m.G1
	d6 = 0
	if base.B2i32(iH == d6)|base.B2i32(cv == d6) != 0 {
		goto cb
	}
	d7 = bl
cc:
	iK = m.G1
	if iK != 0 {
		goto cd
	}
	bn = bm + 8
ce:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(cv == 1) != 0 {
		goto cf
	}
	d8 = bn
cg:
	iO = m.G1
	if iO == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iY = m.G1
	if iY == 1 {
		l = bk
		n = aE
		o = C
		p = be
		q = j
		r = V
		s = k
		t = e
		u = D
		v = L
		w = E
		x = F
		y = J
		z = K
		A = 10
		goto b
	}
	cy = eb
	goto aE
b5:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 12
	it = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(it)))
	iu = *(*int32)(unsafe.Add(a, uint32(cs)))
	iv = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	iw = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ct = iu
	cu = iw
	d5 = iv
	goto b6
p:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = ea
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 4
	iU = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = ct
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = d9
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = bm
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 12
	eb = 0
	goto o
b7:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 4
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	cv = iD
	goto b8
b9:
	iF = m.G0
	aG = iF - 16
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = cu
	m.StepsLeft = b - 1
	iG = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = iG
	bl = aG + 8
	bm = aG
	goto ca
cb:
	m.StepsLeft = b - 1
	iI = Fn9568(m, bl)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		d9 = bl
		ea = 0
		goto p
	}
	d7 = iI
	goto cc
cd:
	bn = d7
	goto ce
cf:
	cw = 1
	m.StepsLeft = b - 1
	iM = Fn7613(m, cw, bn, ct)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == cw {
		d9 = bn
		ea = cw
		goto p
	}
	d8 = iM
	goto cg
ch:
	m.G0 = bm + 16
	eb = d8
	goto o
aF:
	if aH != 0 {
		goto ci
	}
	cA = *(*int32)(unsafe.Add(a, _consts[81]))
	ec = 0
	ed = base.B2i32(cA+1073741824 < ec)
	if ed == ec {
		goto cj
	}
	cB = ed
	br = cA
	goto aG
ci:
	i = 6
	goto a
cj:
	ee = 1
	i = cA<<(uint(ee)%32) | ee
	goto a
aH:
	cC = 0
	i2 = m.G1
	if i2 == 2 {
		goto ck
	}
	aI = br
	ef = cC
	eg = cC
cl:
	ja = m.G1
	if ja == 2 {
		goto cm
	}
	eh = cC
cn:
	jh = m.G1
	if jh == 0 {
		goto co
	}
	bs = ef
	bt = eg
cp:
	jj = m.G1
	ej = 0
	if base.B2i32(jj == ej)|base.B2i32(eh == ej) != 0 {
		goto cq
	}
	ae = bs
cr:
	jm = m.G1
	if jm == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	jx = m.G1
	if jx == 1 {
		l = cB
		n = aH
		o = br
		p = bo
		q = bp
		r = bq
		s = k
		t = e
		u = D
		v = L
		w = E
		x = F
		y = J
		z = K
		A = 11
		goto b
	}
	cH = en
	goto aI
ck:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 12
	i6 = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(i6)))
	i7 = *(*int32)(unsafe.Add(a, uint32(cD)))
	i8 = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	aI = i7
	ef = i8
	eg = i9
	goto cl
ct:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = 0
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 4
	jt = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aI
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = bt
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 12
	en = 0
	goto q
cm:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 4
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	eh = jg
	goto cn
co:
	ei = aI >> 31
	ji = *(*int32)(unsafe.Add(a, _consts[82]))
	bs = ji
	bt = ei ^ aI - ei
	goto cp
cq:
	cE = 1
	m.StepsLeft = b - 1
	jk = Fn4174(m, bs, cE, cE)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == cE {
		goto ct
	}
	ae = jk
	goto cr
cs:
	cF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cF&16384 != 0 {
		goto cu
	}
	jn = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = bt
	el = cF
	em = 1
cv:
	*(*int32)(unsafe.Add(a, uint32(ae+12))) = em
	if aI < 0 {
		goto cw
	}
cx:
	en = ae
	goto q
cu:
	ek = cF&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(ae))) = ek
	el = ek
	em = bt
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(ae))) = el & -8193
	goto cx
aJ:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+1036))
	eo = aJ - af
	ep = base.B2i32(af != aJ)
	if af != aJ {
		G = bu
		B = bv
		C = af
		b3 = ep
		j = bw
		O = eo
		b4 = aJ
		az = bx
		goto af
	}
	eq = ep
	er = eo
	es = aJ
	goto aK
aL:
	jB = base.B2i32(6 < uint32(e))
	if 6 < uint32(e) {
		at = ak
		au = al
		b0 = jB
		b1 = aK
		ah = am
		av = aL
		aw = aM
		ax = e
		ay = aN
		goto g
	}
	et = base.B2i32(int32(1)<<(uint(e)%32)&67 == 0)
	if int32(1)<<(uint(e)%32)&67 == 0 {
		at = ak
		au = al
		b0 = et
		b1 = aK
		ah = am
		av = aL
		aw = aM
		ax = e
		ay = aN
		goto g
	}
	eu = et
	goto aM
aN:
	if al == 0 {
		jD = *(*int32)(unsafe.Add(a, uint32(ak+104)))
		cL = jD
		goto aO
	}
	i = 6
	goto a
aP:
	jF = m.G1
	if jF == 2 {
		goto cy
	}
	by = cL
cz:
	jM = m.G1
	jN = m.G1
	if jN == 2 {
		goto cA
	}
	ev = 0
cB:
	if base.B2i32(jM == 0)|base.B2i32(ev == 0) != 0 {
		goto cC
	}
	ew = by
cD:
	jW = m.G1
	if jW == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	j7 = m.G1
	if j7 == 1 {
		l = cL
		n = al
		o = eu
		p = aK
		q = am
		r = aL
		s = aM
		t = e
		u = D
		v = aN
		w = E
		x = F
		y = J
		z = K
		A = 12
		goto b
	}
	ez = ey
	goto aQ
cy:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 4
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	by = jL
	goto cz
cF:
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = 0
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	ex = 4
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + ex
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = by
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + ex
	ey = 0
	goto r
cA:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 4
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	ev = jT
	goto cB
cC:
	m.StepsLeft = b - 1
	jU = Fn10471(m, by)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		goto cF
	}
	ew = jU
	goto cD
cE:
	ey = ew
	goto r
aR:
	m.G0 = d + 1040
	m.StepsLeft = b
	return i
}
func Fn6596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, cw, cx, cy, cz, cA, A, cB, cC, cD, cE, cF, cG, l, n, c int32
	var S, bx, q, cH, cI, cJ, cK, cL, cM, cN, d, cO, B, cP, T, H int32
	var I, cQ, by, ap, cR, bz, cS, cT, J, cU, cV, r, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, x, c4, c5, c6, c7, c8, c9, da, bA, db, bB, dc int32
	var aq, dd, bC, bD, de, df, dg, dh, di, dj, dk, bE, dl, dm, dn, do int32
	var dp, ar, bF, dq, U, dr, bG, bH, as, ds, dt, V, at, du, dv, dw int32
	var dx, dy, dz, dA, dB, W, dC, dD, dE, dF, dG, dH, dI, dJ, bI, bJ int32
	var dK, dL, bK, dM, dN, dO, dP, dQ, dR, bL, dS, dT, dU, dV, dW, bM int32
	var dX, bN, bO, C, D, dY, bP, dZ, d0, t, K, d1, d2, d3, d4, d5 int32
	var d6, d7, d8, y, d9, ea, eb, ec, ed, ee, ef, bQ, eg, bR, eh, au int32
	var ei, bS, bT, ej, ek, el, em, en, eo, ep, bU, eq, er, es, et, eu int32
	var av, ev, X, ew, Y, ex, ey, ez, eA, eB, eC, eD, eE, eF, Z, eG int32
	var eH, eI, eJ, eK, eL, eM, eN, bV, bW, eO, eP, bX, eQ, eR, eS, eT int32
	var eU, eV, bY, eW, eX, eY, eZ, e0, bZ, e1, b0, aw, e2, b1, ax, aa int32
	var u, o, v, e3, e4, b2, s, ay, w, e5, b3, ab, e6, b4, az, b5 int32
	var e7, b6, b7, aA, ac, z, E, e8, ad, aB, aC, e9, fa, fb, b8, fc int32
	var b9, fd, p, F, fe, aD, ff, ca, cb, fg, fh, ae, aE, aF, fi, fj int32
	var fk, L, N, O, P, Q, fl, fm, fn, af, aG, aH, aI, aJ, fo, cc int32
	var cd, fp, fq, fr, fs, ft, aK, fu, fv, fw, ag, aL, aM, fx, fy, fz int32
	var fA, fB, fC, fD, aN, fE, ce, fF, fG, aO, fH, cf, fI, fJ, cg, ch int32
	var fK, fL, fM, fN, fO, fP, aP, fQ, fR, fS, fT, fU, ci, aQ, aR, aS int32
	var aT, fV, fW, ah, fX, fY, fZ, cj, aU, aV, aW, aX, f0, f1, ai, f2 int32
	var f3, f4, ck, aY, aZ, a0, a1, f5, f6, aj, f7, f8, f9, cl, a2, a3 int32
	var a4, a5, a6, a7, ga, gb, ak, gc, gd, ge, cm, a8, a9, ba, bb, bc int32
	var bd, gf, gg, al, gh, gi, gj, cn, be, bf, bg, bh, bi, bj, gk, gl int32
	var am, gm, gn, gp, bk, bl, an, bm, bn, bo, bp, gq, gr, gs, co, bq int32
	var br, bs, bt, bu, bv, gt, gu, ao, gv, gw, gx, cp, cq, cr, cs, ct int32
	var cu, cv, gy, gz, bw, gA, gB, gC, e, f, g, h, i, j, k, gD int32
	var gE, gF, gG, gH, gI, G, gJ, gK, gL int32
	R = 0
	cw = m.G1
	if cw == 2 {
		goto m
	}
	l = l0
	n = l1
	c = l2
	S = R
	bx = R
	q = R
n:
	cH = m.G1
	if cH == 2 {
		goto o
	}
	d = R
p:
	cO = m.G1
	if cO != 0 {
		goto q
	}
	B = base.B2i32(c == 0)
r:
	cP = m.G1
	if cP == 0 {
		goto s
	}
	H = S
	I = B
t:
	cQ = m.G1
	if I != 0 {
		goto u
	}
	by = 1
v:
	ap = 0
	cR = m.G1
	if base.B2i32(cR == ap)|base.B2i32(d == ap) != 0 {
		goto w
	}
	bz = ap
x:
	if bz != 0 {
		goto y
	}
z:
	cT = m.G1
	if cT == 0 {
		goto A
	}
	J = I
B:
	cU = m.G1
	if cU == 0 {
		goto C
	}
	r = H
D:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(d == 1) != 0 {
		goto E
	}
	U = J
F:
	dr = m.G1
	if dr == 0 {
		goto G
	}
	bH = r
	as = U
H:
	ds = m.G1
	if ds == 0 {
		goto I
	}
	V = bH
	at = as
J:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(d == 2) != 0 {
		goto K
	}
	bN = q
L:
	bO = V
	C = at
	D = bN
M:
	dY = m.G1
	if dY == 0 {
		goto N
	}
	t = l
	K = bO
O:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(d == 3) != 0 {
		goto P
	}
	X = n
Q:
	ew = m.G1
	if ew == 0 {
		goto R
	}
	Y = X
S:
	ex = m.G1
	if ex|Y != 0 {
		goto T
	}
	aw = t >> 1
U:
	e2 = m.G1
	if e2 != 0 {
		goto V
	}
	b1 = aw & 207
W:
	ax = aw
	aa = Y
	u = C
	o = D
	v = b1
h:
	e3 = m.G1
	if e3 == 0 {
		goto X
	}
	aA = ax
	ac = aa
	z = v
	E = u
Y:
	e8 = m.G1
	if e8 == 0 {
		goto Z
	}
	aC = aA
aa:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(d == 5) != 0 {
		goto ab
	}
ac:
	fb = m.G1
	if fb == 0 {
		goto ad
	}
	b8 = aC
ae:
	fc = m.G1
	if fc == 0 {
		goto af
	}
	ae = b8
	aE = ac
	aF = E
ag:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(d == 6) != 0 {
		goto ah
	}
ai:
	fk = m.G1
	if fk == 0 {
		goto aj
	}
	L = ae
	N = aE
	O = z
	P = aF
	Q = o
b:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(d == 7) != 0 {
		goto ak
	}
al:
	fn = m.G1
	if fn == 0 {
		goto am
	}
	af = L
	aG = N
	aH = O
	aI = P
	aJ = Q
an:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(d == 8) != 0 {
		goto ao
	}
ap:
	fU = m.G1
	if fU == 0 {
		goto aq
	}
	ci = af
	aQ = aG
	aR = aH
	aS = aI
	aT = aJ
ar:
	fV = m.G1
	if fV == 0 {
		goto as
	}
	ah = ci
at:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(d == 9) != 0 {
		goto au
	}
av:
	fZ = m.G1
	if fZ == 0 {
		goto aw
	}
	cj = ah
	aU = aQ
	aV = aR
	aW = aS
	aX = aT
ax:
	f0 = m.G1
	if f0 == 0 {
		goto ay
	}
	ai = cj
az:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(d == 10) != 0 {
		goto aA
	}
aB:
	f4 = m.G1
	if f4 == 0 {
		goto aC
	}
	ck = ai
	aY = aU
	aZ = aV
	a0 = aW
	a1 = aX
aD:
	f5 = m.G1
	if f5 == 0 {
		goto aE
	}
	aj = ck
aF:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(d == 11) != 0 {
		goto aG
	}
aH:
	f9 = m.G1
	if f9 == 0 {
		goto aI
	}
	cl = aj
	a2 = aY
	a3 = c
	a4 = aZ
	a5 = d
	a6 = a0
	a7 = a1
aJ:
	ga = m.G1
	if ga == 0 {
		goto aK
	}
	ak = cl
aL:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(a5 == 12) != 0 {
		goto aM
	}
aN:
	ge = m.G1
	if ge == 0 {
		goto aO
	}
	cm = ak
	a8 = a2
	a9 = a3
	ba = a4
	bb = a5
	bc = a6
	bd = a7
aP:
	gf = m.G1
	if gf == 0 {
		goto aQ
	}
	al = cm
aR:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(bb == 13) != 0 {
		goto aS
	}
aT:
	gj = m.G1
	if gj == 0 {
		goto aU
	}
	cn = al
	be = a8
	bf = a9
	bg = ba
	bh = bb
	bi = bc
	bj = bd
aV:
	gk = m.G1
	if gk == 0 {
		goto aW
	}
	am = cn
aX:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(bh == 14) != 0 {
		goto aY
	}
aZ:
	gp = m.G1
	if gp == 0 {
		goto a0
	}
	bk = am
	bl = be
	an = bf
	bm = bg
	bn = bh
	bo = bi
	bp = bj
a1:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(bn == 15) != 0 {
		goto a2
	}
a3:
	gs = m.G1
	if gs == 0 {
		goto a4
	}
	co = bk
	bq = bl
	br = an
	bs = bm
	bt = bn
	bu = bo
	bv = bp
a5:
	gt = m.G1
	if gt == 0 {
		goto a6
	}
	ao = co
a7:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(bt == 16) != 0 {
		goto a8
	}
a9:
	gx = m.G1
	if gx == 0 {
		goto ba
	}
	cp = ao
	cq = bq
	cr = br
	cs = bs
	ct = bt
	cu = bu
	cv = bv
bb:
	gy = m.G1
	if gy == 0 {
		goto bc
	}
	bw = cp
bd:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(ct == 17) != 0 {
		goto be
	}
bf:
	gC = m.G1
	if gC == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 24
	cA = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(A)))
	cC = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(A)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	l = cB
	n = cG
	c = cC
	S = cD
	bx = cE
	q = cF
	goto n
a:
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = k
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 4
	gI = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(G))) = e
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = j
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 24
	m.StepsLeft = b
	return 0
o:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	d = cN
	goto p
q:
	B = bx
	goto r
s:
	if B != 0 {
		L = l
		N = n
		O = S
		P = B
		Q = q
		goto b
	}
	if c&3 != 0 {
		L = l
		N = n
		O = S
		P = B
		Q = q
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T&2048 != 0 {
		L = l
		N = n
		O = T
		P = B
		Q = q
		goto b
	}
	H = T
	I = base.B2i32(T&16415 != 16389)
	goto t
u:
	by = cQ
	goto v
w:
	bz = by
	goto x
y:
	m.StepsLeft = b - 1
	Fn9517(m, c)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		e = l
		f = n
		g = c
		h = H
		i = I
		j = q
		k = 0
		goto a
	}
	goto z
A:
	if 3 <= uint32(l) {
		af = l
		aG = n
		aH = H
		aI = I
		aJ = q
		goto an
	}
	J = base.B2i32(l == 0)
	goto B
C:
	if J != 0 {
		bH = H
		as = J
		goto H
	}
	cV = *(*int32)(unsafe.Add(a, uint32(n)))
	r = cV
	goto D
E:
	cX = m.G1
	if cX == 2 {
		goto bh
	}
	x = r
bi:
	c4 = m.G1
	if c4 == 2 {
		goto bj
	}
	bA = 0
bk:
	db = m.G1
	if db == 0 {
		goto bl
	}
	aq = x
bm:
	dd = m.G1
	bC = 0
	if base.B2i32(dd == bC)|base.B2i32(bA == bC) != 0 {
		goto bn
	}
bo:
	df = m.G1
	if df == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bF = 1
	dq = m.G1
	if dq == bF {
		e = l
		f = n
		g = c
		h = r
		i = J
		j = q
		k = bF
		goto a
	}
	U = ar
	goto F
bh:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	x = c3
	goto bi
bq:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = bD
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	bE = 4
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + bE
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = aq
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + bE
	ar = 0
	goto c
bj:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	bA = da
	goto bk
bl:
	if x&1 != 0 {
		goto br
	}
	if x == 0 {
		goto d
	}
	if x&2 != 0 {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(x)))
	if bB&31 != 10 {
		goto d
	}
	ar = base.B2i32(bB&8192 == 0)
	goto c
br:
	ar = int32(uint32(x) >> 31)
	goto c
d:
	dc = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = dc
	goto bm
bn:
	bD = 0
	m.StepsLeft = b - 1
	Fn5036(m, aq, 25218600, bD)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto bq
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if U != 0 {
		ci = l
		aQ = n
		aR = r
		aS = U
		aT = q
		goto ar
	}
	bG = base.B2i32(r&1 == 0)
	if r&1 == 0 {
		V = r
		at = bG
		goto J
	}
	bO = r
	C = bG
	D = r >> 1
	goto M
I:
	dt = *(*int32)(unsafe.Add(a, _consts[85]))
	ax = l
	aa = n
	u = as
	o = dt
	v = 0
	goto h
K:
	dv = m.G1
	if dv == 2 {
		goto bs
	}
	W = V
bt:
	dC = m.G1
	dD = m.G1
	if dD == 2 {
		goto bu
	}
	bI = 0
bv:
	if base.B2i32(dC == 0)|base.B2i32(bI == 0) != 0 {
		goto bw
	}
	bK = W
bx:
	dM = m.G1
	if dM == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dX = m.G1
	if dX == 1 {
		e = l
		f = n
		g = c
		h = V
		i = at
		j = q
		k = 2
		goto a
	}
	bN = bM
	goto L
bs:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	W = dB
	goto bt
bz:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = bJ
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bL = 4
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + bL
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = W
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + bL
	bM = 0
	goto i
bu:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bI = dJ
	goto bv
bw:
	bJ = 0
	m.StepsLeft = b - 1
	dK = Fn7433(m, W, bJ)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		goto bz
	}
	bK = dK
	goto bx
by:
	bM = bK
	goto i
N:
	bP = 0
	dZ = base.B2i32(l != 2)
	if l != 2 {
		ax = dZ
		aa = n
		u = C
		o = D
		v = bP
		goto h
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	t = d0
	K = bP
	goto O
P:
	d2 = m.G1
	if d2 == 2 {
		goto bA
	}
	y = t
bB:
	d9 = m.G1
	if d9 == 2 {
		goto bC
	}
	bQ = 0
bD:
	eg = m.G1
	if eg == 0 {
		goto bE
	}
	au = y
bF:
	ei = m.G1
	bS = 0
	if base.B2i32(ei == bS)|base.B2i32(bQ == bS) != 0 {
		goto bG
	}
bH:
	ek = m.G1
	if ek == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ev = m.G1
	if ev == 1 {
		e = t
		f = n
		g = c
		h = K
		i = C
		j = D
		k = 3
		goto a
	}
	X = av
	goto Q
bA:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	y = d8
	goto bB
bJ:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = bT
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bU = 4
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + bU
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = au
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + bU
	av = 0
	goto e
bC:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	bQ = ef
	goto bD
bE:
	if y&1 != 0 {
		goto bK
	}
	if y == 0 {
		goto f
	}
	if y&2 != 0 {
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(y)))
	if bR&31 != 10 {
		goto f
	}
	av = base.B2i32(bR&8192 == 0)
	goto e
bK:
	av = int32(uint32(y) >> 31)
	goto e
f:
	eh = *(*int32)(unsafe.Add(a, _consts[0]))
	au = eh
	goto bF
bG:
	bT = 0
	m.StepsLeft = b - 1
	Fn5036(m, au, 25218600, bT)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		goto bJ
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if X != 0 {
		cj = t
		aU = X
		aV = K
		aW = C
		aX = D
		goto ax
	}
	Y = base.B2i32(t&1 == 0)
	goto S
T:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(d == 4) != 0 {
		goto bL
	}
	b0 = t
bM:
	aw = b0
	goto U
bL:
	ez = m.G1
	if ez == 2 {
		goto bN
	}
	Z = t
bO:
	eG = m.G1
	eH = m.G1
	if eH == 2 {
		goto bP
	}
	bV = 0
bQ:
	if base.B2i32(eG == 0)|base.B2i32(bV == 0) != 0 {
		goto bR
	}
	bX = Z
bS:
	eQ = m.G1
	if eQ == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e1 = m.G1
	if e1 == 1 {
		e = t
		f = Y
		g = c
		h = K
		i = C
		j = D
		k = 4
		goto a
	}
	b0 = bZ
	goto bM
bN:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	Z = eF
	goto bO
bU:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = bW
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	bY = 4
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + bY
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = Z
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + bY
	bZ = 0
	goto j
bP:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	bV = eN
	goto bQ
bR:
	bW = 0
	m.StepsLeft = b - 1
	eO = Fn7433(m, Z, bW)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		goto bU
	}
	bX = eO
	goto bS
bT:
	bZ = bX
	goto j
V:
	b1 = K
	goto W
X:
	if o == 0 {
		goto bV
	}
	if v&6 != 0 {
		s = v
		goto k
	}
	if v&72 != 0 {
		goto bW
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[86]))
	if uint32(o) < uint32(e4) {
		goto bX
	}
	b2 = 4
bY:
	s = v | b2
k:
	ay = 6
	w = s & ay
	e5 = base.B2i32(w == ay)
	if w == ay {
		ck = e5
		aY = w
		aZ = s
		a0 = u
		a1 = o
		goto aD
	}
	b3 = s & 1
	if b3 != 0 {
		cl = b3
		a2 = w
		a3 = c
		a4 = s
		a5 = d
		a6 = u
		a7 = o
		goto aJ
	}
	ab = s & 72
	if base.B2i32(ab != 0)&base.B2i32(w != 4) != 0 {
		cm = ab
		a8 = w
		a9 = c
		ba = s
		bb = d
		bc = u
		bd = o
		goto aP
	}
	e6 = base.B2i32(ab == 72)
	if ab == 72 {
		cn = e6
		be = w
		bf = c
		bg = s
		bh = d
		bi = u
		bj = o
		goto aV
	}
	b4 = w
	az = s
bZ:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	e7 = base.B2i32(b5&31 != 12)
	if b5&31 != 12 {
		bk = e7
		bl = b4
		an = c
		bm = az
		bn = d
		bo = u
		bp = o
		goto a1
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	b7 = b6 & -2
	aA = b7
	ac = b6
	z = az
	E = b7
	goto Y
bV:
	b4 = aa
	az = 0
	goto bZ
bW:
	s = v | 4
	goto k
bX:
	b2 = 2
	goto bY
Z:
	ad = aA
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 27750592 {
		b8 = ad
		goto ae
	}
	aB = *(*int32)(unsafe.Add(a, uint32(ad+52)))
	if aB != 0 {
		ad = aB
		goto b0
	}
	aC = aB
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5076(m, E, 27750592)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		e = aC
		f = ac
		g = c
		h = z
		i = E
		j = o
		k = 5
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	b9 = c + 20
	if ac&1 == 0 {
		goto b1
	}
	p = b9
b2:
	F = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if F&512 != 0 {
		co = p
		bq = F
		br = c
		bs = z
		bt = d
		bu = E
		bv = o
		goto a5
	}
	fe = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if fe != 0 {
		cp = p
		cq = F
		cr = c
		cs = z
		ct = d
		cu = E
		cv = o
		goto bb
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if aD == 0 {
		goto g
	}
	if F&2 != 0 {
		goto b3
	}
	ca = F
b4:
	if ca&4 == 0 {
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(p)))
	fg = *(*int32)(unsafe.Add(a, uint32(p+4)))
	fh = *(*int32)(unsafe.Add(a, uint32(cb-8)))
	if fg != fh {
		goto b5
	}
	m.StepsLeft = b - 1
	Fn12692(m, cb-24)
	a = m.M
	b = m.StepsLeft
g:
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	*(*int32)(unsafe.Add(a, uint32(p+16))) = 0
	*(*int64)(unsafe.Add(a, uint32(p+8))) = 8589934592
	ae = p
	aE = F
	aF = aD
	goto ag
b1:
	fd = *(*int32)(unsafe.Add(a, uint32(b9)))
	p = fd
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn12693(m, aD)
	a = m.M
	b = m.StepsLeft
	ff = *(*int32)(unsafe.Add(a, uint32(p+8)))
	ca = ff
	goto b4
b5:
	*(*int32)(unsafe.Add(a, _consts[81])) = 28
	goto g
ah:
	m.StepsLeft = b - 1
	Fn6589(m, c, ae, 0, o, z, 2)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		e = ae
		f = aE
		g = c
		h = z
		i = aF
		j = o
		k = 6
		goto a
	}
	goto ai
aj:
	m.StepsLeft = b
	return c
ak:
	m.StepsLeft = b - 1
	Fn5180(m, c)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		e = L
		f = N
		g = c
		h = O
		i = P
		j = Q
		k = 7
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	cc = 0
	cd = 2
	fp = m.G1
	if fp == cd {
		goto b6
	}
	ag = af
	aL = cc
	aM = cd
b7:
	fx = m.G1
	if fx == 2 {
		goto b8
	}
	aN = cc
b9:
	fE = m.G1
	ce = 0
	if base.B2i32(fE == ce)|base.B2i32(aN == ce) != 0 {
		goto ca
	}
	aO = ag
cb:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(aN == 1) != 0 {
		goto cc
	}
cd:
	fJ = m.G1
	if fJ == 0 {
		goto ce
	}
cf:
	fT = m.G1
	if fT == 1 {
		e = af
		f = aG
		g = c
		h = aH
		i = aI
		j = aJ
		k = 8
		goto a
	}
	goto ap
b6:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 12
	ft = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = *(*int32)(unsafe.Add(a, uint32(aK)))
	fv = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	ag = fu
	aL = fv
	aM = fw
	goto b7
l:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = ch
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = cg
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = aM
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 12
	goto cf
b8:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	aN = fD
	goto b9
ca:
	m.StepsLeft = b - 1
	fF = Fn10800(m, ag, aL, aM)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		cg = ag
		ch = 0
		goto l
	}
	aO = fF
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn5210(m, aO)
	a = m.M
	b = m.StepsLeft
	cf = 1
	fI = m.G1
	if fI == cf {
		cg = aO
		ch = cf
		goto l
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	fW = *(*int32)(unsafe.Add(a, _consts[10]))
	ah = fW
	goto at
au:
	m.StepsLeft = b - 1
	Fn5036(m, ah, 25376131, 0)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		e = ah
		f = aQ
		g = c
		h = aR
		i = aS
		j = aT
		k = 9
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	f1 = *(*int32)(unsafe.Add(a, _consts[10]))
	ai = f1
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5036(m, ai, 25376055, 0)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		e = ai
		f = aU
		g = c
		h = aV
		i = aW
		j = aX
		k = 10
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	f6 = *(*int32)(unsafe.Add(a, _consts[10]))
	aj = f6
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5036(m, aj, 25376988, 0)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		e = aj
		f = aY
		g = c
		h = aZ
		i = a0
		j = a1
		k = 11
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	gb = *(*int32)(unsafe.Add(a, _consts[10]))
	ak = gb
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5036(m, ak, 25374531, 0)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		e = ak
		f = a2
		g = a3
		h = a4
		i = a6
		j = a7
		k = 12
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	gg = *(*int32)(unsafe.Add(a, _consts[10]))
	al = gg
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5036(m, al, 25376917, 0)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		e = al
		f = a8
		g = a9
		h = ba
		i = bc
		j = bd
		k = 13
		goto a
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	gl = *(*int32)(unsafe.Add(a, _consts[10]))
	am = gl
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn5036(m, am, 25376848, 0)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		e = am
		f = be
		g = bf
		h = bg
		i = bi
		j = bj
		k = 14
		goto a
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	m.StepsLeft = b - 1
	Fn5077(m, an, 25218793)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		e = bk
		f = bl
		g = an
		h = bm
		i = bo
		j = bp
		k = 15
		goto a
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	gu = *(*int32)(unsafe.Add(a, _consts[87]))
	ao = gu
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn5036(m, ao, 25375511, 0)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		e = ao
		f = bq
		g = br
		h = bs
		i = bu
		j = bv
		k = 16
		goto a
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	gz = *(*int32)(unsafe.Add(a, _consts[88]))
	bw = gz
	goto bd
be:
	m.StepsLeft = b - 1
	Fn5036(m, bw, 25375282, 0)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		e = bw
		f = cq
		g = cr
		h = cs
		i = cu
		j = cv
		k = 17
		goto a
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cv, cw, cx, cy, cz, g, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, d, af, c, j, bs, bt, bu, ag, ah, ai, aj, cL, cM, cN int32
	var cO, cP, cQ, cR, h, cS, cT, bv, A, aO, aP, cU, cV, cW, bw, cX int32
	var bx, J, ak, f, cY, cZ, c0, al, am, c1, by, D, c2, c3, c4, c5 int32
	var c6, x, c7, c8, c9, da, db, dc, dd, de, df, K, an, aQ, L, bz int32
	var bA, bB, bC, bD, dg, dh, di, dj, dk, dl, dm, ao, dn, do, aR, bE int32
	var dp, aS, dq, bF, aT, aU, ap, aV, aW, dr, bG, bH, ds, dt, B, du int32
	var dv, aq, dw, dx, bI, dy, dz, dA, dB, dC, dD, dE, aX, aY, aZ, dF int32
	var dG, dH, dI, dJ, dK, y, dL, dM, dN, dO, dP, e, a0, dQ, bJ, dR int32
	var a1, N, dS, ar, as, O, P, dT, dU, bK, dV, at, dW, bL, au, dX int32
	var a2, a3, bM, dY, dZ, bN, bO, bP, bQ, bR, bS, a4, Q, a5, a6, a7 int32
	var d0, bT, a8, d1, av, bU, d2, d3, d4, bV, d5, a9, R, H, S, I int32
	var k, l, d6, bW, bX, d7, d8, d9, bY, bZ, C, ea, T, aw, eb, ba int32
	var bb, ec, ed, ax, ee, ef, b0, eg, eh, U, ei, b1, b2, b3, bc, ej int32
	var ek, el, ay, bd, b4, V, az, E, F, em, en, b5, eo, ep, aA, W int32
	var eq, be, er, es, et, eu, ev, bf, ew, ex, ey, bg, b6, bh, ez, eA int32
	var eB, eC, eD, eE, eF, X, eG, eH, Y, aB, bi, eI, b7, b8, eJ, eK int32
	var Z, eL, aa, eM, bj, bk, eN, b9, eO, eP, G, eQ, eR, eS, eT, eU int32
	var ab, eV, eW, eX, ca, eY, aC, aD, aE, eZ, e0, e1, e2, e3, e4, bl int32
	var e5, e6, e7, cb, e8, aF, e9, fa, fb, cc, ac, aG, fc, aH, fd, fe int32
	var ff, aI, aJ, fg, cd, fh, fi, ad, fj, bm, ce, cf, cg, ch, ci, cj int32
	var ck, cl, fk, cm, fl, cn, co, aK, bn, fm, cp, cq, fn, fo, cr, cs int32
	var fp, aL, ae, bo, aM, bp, fq, ct, fr, fs, ft, bq, fu, br, fv, fw int32
	var aN, fx, n, o, p, q, r, s, t, u, v, w, fy, fz, fA, fB int32
	var fC, fD, i, fE, fF, fG int32
	var cu int64
	z = 0
	cv = m.G1
	if cv == 2 {
		goto p
	}
	d = l0
	af = l1
	c = l2
	j = l3
	bs = z
	bt = z
	bu = z
	ag = z
	ah = z
	ai = z
	aj = z
q:
	cL = m.G1
	if cL == 2 {
		goto r
	}
	h = z
s:
	cS = m.G1
	if cS == 0 {
		goto t
	}
	J = bs
	ak = bt
	f = bu
u:
	cY = m.G1
	if cY == 0 {
		goto v
	}
	al = af
	am = J
w:
	c1 = m.G1
	by = 0
	if base.B2i32(c1 == by)|base.B2i32(h == by) != 0 {
		goto x
	}
y:
	dP = m.G1
	if dP == 0 {
		aN = am
		goto c
	}
	e = al
	a0 = am
g:
	dQ = m.G1
	if dQ == 0 {
		goto z
	}
	a1 = a0
	N = ak
A:
	dS = m.G1
	if dS == 0 {
		goto B
	}
	ar = a1
	as = ag
	O = ah
	P = ai
C:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(h == 1) != 0 {
		goto D
	}
	at = N
E:
	dW = m.G1
	if dW == 0 {
		goto F
	}
	bO = ar
	bP = at
	bQ = as
	bR = O
	bS = P
G:
	a4 = bO
	Q = bP
	a5 = bQ
	a6 = bR
	a7 = bS
h:
	d0 = m.G1
	if d0 == 0 {
		goto H
	}
	R = a4
	H = Q
	S = a5
	I = a6
	k = a7
	l = aj
I:
	d6 = m.G1
	if d6 == 0 {
		goto J
	}
K:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(h == 2) != 0 {
		goto L
	}
	bY = R
M:
	bZ = H
	C = bY
N:
	ea = m.G1
	if ea == 0 {
		goto O
	}
	T = bZ
	aw = S
P:
	eb = m.G1
	if eb == 0 {
		goto Q
	}
	bb = aw
R:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(h == 3) != 0 {
		goto S
	}
T:
	ax = bb
i:
	ee = m.G1
	if ee == 0 {
		goto U
	}
V:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(h == 4) != 0 {
		goto W
	}
	U = C
X:
	ei = m.G1
	if ei == 0 {
		goto Y
	}
	V = U
	az = T
	E = ax
	F = I
Z:
	em = m.G1
	if em == 0 {
		goto aa
	}
	aA = V
	W = az
ab:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(h == 5) != 0 {
		goto ac
	}
	aF = aA
ad:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(h == 6) != 0 {
		goto ae
	}
	cc = aF
af:
	ac = cc
	aG = W
j:
	fc = m.G1
	if fc != 0 {
		goto ag
	}
	aH = base.B2i32(j == 0)
ah:
	fd = m.G1
	if fd == 0 {
		goto ai
	}
	aI = c
	aJ = aH
aj:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(h == 7) != 0 {
		goto ak
	}
	ad = ac
al:
	fj = m.G1
	if fj == 0 {
		goto am
	}
	cg = e
	ch = aI
an:
	ci = cg
	cj = ch
	ck = aJ
	cl = ad
ao:
	fk = m.G1
	if fk == 0 {
		goto ap
	}
	aL = ci
	ae = cj
	bo = ck
	aM = cl
	bp = aG
aq:
	fq = m.G1
	if ae != 0 {
		goto ar
	}
	ct = 1
as:
	if ct != 0 {
		goto at
	}
	br = ae
au:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(h == 9) != 0 {
		goto av
	}
aw:
	aN = aM
c:
	fx = m.G1
	if fx == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 44
	cz = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(g)))
	cB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cG = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cH = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cI = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = cA
	af = cK
	c = cB
	j = cC
	bs = cD
	bt = cE
	bu = cF
	ag = cG
	ah = cH
	ai = cI
	aj = cJ
	goto q
a:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = w
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = v
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 44
	m.StepsLeft = b
	return 0
r:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	h = cR
	goto s
t:
	cT = m.G0
	bv = 32
	A = cT - bv
	m.G0 = A
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = aO
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = A + 16
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aP+86))))
	if cU&bv != 0 {
		goto ay
	}
	bw = aP
az:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(bw+84))))
	bx = cX & 31
	J = bx
	ak = base.B2i32(7 < uint32(bx))
	f = A
	goto u
ay:
	cV = *(*int32)(unsafe.Add(a, uint32(aP+108)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV+4)))
	bw = cW
	goto az
v:
	if ak != 0 {
		e = af
		a0 = J
		goto g
	}
	cZ = base.B2i32(int32(1)<<(uint(J)%32)&137 == 0)
	if int32(1)<<(uint(J)%32)&137 == 0 {
		e = af
		a0 = cZ
		goto g
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	al = c0 >> 15
	am = 0
	goto w
x:
	D = 0
	c2 = m.G1
	if c2 == 2 {
		goto aA
	}
	K = d
	an = al
	aQ = 25283535
	L = D
	bz = D
	bA = D
	bB = D
	bC = D
	bD = D
aB:
	dg = m.G1
	if dg == 2 {
		goto aC
	}
	ao = D
aD:
	dn = m.G1
	if dn == 0 {
		goto aE
	}
	aT = bz
	aU = bA
	ap = bB
	aV = bC
	aW = bD
aF:
	dr = m.G1
	bG = 0
	if base.B2i32(dr == bG)|base.B2i32(ao == bG) != 0 {
		goto aG
	}
	B = L
aH:
	du = m.G1
	if du == 0 {
		goto aI
	}
	aq = an
aJ:
	dw = m.G1
	if dw == 0 {
		goto aK
	}
aL:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(ao == 1) != 0 {
		goto aM
	}
d:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(ao == 2) != 0 {
		goto aN
	}
aO:
	dB = m.G1
	if dB == 0 {
		goto e
	}
aP:
	dC = m.G1
	if dC == 0 {
		goto aQ
	}
e:
	dE = m.G1
	if dE == 0 {
		goto aR
	}
k:
	dO = m.G1
	if dO == 1 {
		n = al
		o = c
		p = j
		q = am
		r = ak
		s = ag
		t = ah
		u = ai
		v = aj
		w = 0
		goto a
	}
	goto y
aA:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 36
	c6 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(x)))
	c8 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	da = *(*int32)(unsafe.Add(a, uint32(x)+16))
	db = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(x)+24))
	dd = *(*int32)(unsafe.Add(a, uint32(x)+28))
	de = *(*int32)(unsafe.Add(a, uint32(x)+32))
	df = *(*int32)(unsafe.Add(a, uint32(x)+4))
	K = c7
	an = df
	aQ = c8
	L = c9
	bz = da
	bA = db
	bB = dc
	bC = dd
	bD = de
	goto aB
f:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = aZ
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(y))) = K
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = aV
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = aW
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 36
	goto k
aC:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	ao = dm
	goto aD
aE:
	do = m.G0
	aR = do - 16
	m.G0 = aR
	bE = K + 8
	dp = *(*int32)(unsafe.Add(a, uint32(bE)))
	aS = *(*int32)(unsafe.Add(a, uint32(dp)))
	m.StepsLeft = b - 1
	dq = Fn7109(m, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = L
	if aS != 6 {
		goto aS
	}
	bF = 0
aT:
	aT = aS
	aU = aR
	ap = bE
	aV = bF
	aW = dq
	goto aF
aS:
	bF = aS
	goto aT
aG:
	bH = 0
	m.StepsLeft = b - 1
	ds = Fn5035(m, aV, aW, an, -1, bH, aQ, L)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		aX = an
		aY = L
		aZ = bH
		goto f
	}
	B = ds
	goto aH
aI:
	switch aT {
	case 0:
		goto aP
	default:
		goto e
	case 2:
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = B
	aq = base.B2i32(B == 0)
	goto aJ
aK:
	if aq != 0 {
		goto d
	}
	if B&3 != 0 {
		goto d
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5606(m, K, B)
	a = m.M
	b = m.StepsLeft
	bI = 1
	dy = m.G1
	if dy == bI {
		aX = aq
		aY = B
		aZ = bI
		goto f
	}
	goto d
aN:
	m.StepsLeft = b - 1
	Fn5268(m, B)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		aX = aq
		aY = B
		aZ = 2
		goto f
	}
	goto aO
aQ:
	dD = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = 6
	goto e
aR:
	m.G0 = aU + 16
	goto k
z:
	bJ = c + 24
	dR = *(*int32)(unsafe.Add(a, uint32(bJ)))
	a1 = bJ
	N = dR
	goto A
B:
	if N != 0 {
		ar = 0
		as = f + 16
		O = f + 12
		P = f + 8
		goto C
	}
	a4 = a1
	Q = 0
	a5 = ag
	a6 = ah
	a7 = ai
	goto h
D:
	m.StepsLeft = b - 1
	dU = Fn6943(m, d, as, N, O, P)
	a = m.M
	b = m.StepsLeft
	bK = 1
	dV = m.G1
	if dV == bK {
		n = e
		o = c
		p = j
		q = ar
		r = N
		s = as
		t = O
		u = P
		v = aj
		w = bK
		goto a
	}
	at = dU
	goto E
F:
	if at == 2 {
		aN = ar
		goto c
	}
	bL = at >> 1
	au = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dX = base.B2i32(au == 0)
	if au == 0 {
		a4 = au
		Q = bL
		a5 = dX
		a6 = O
		a7 = P
		goto h
	}
	a2 = e + 12
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	bM = a3 + 4
	*(*int32)(unsafe.Add(a, uint32(bM))) = au
	dY = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(a2))) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bN = dZ + 8
	*(*int32)(unsafe.Add(a, uint32(bN))) = a3
	bO = bN
	bP = bL
	bQ = a2
	bR = a3
	bS = bM
	goto G
H:
	bT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a8 != 0 {
		goto aU
	}
	av = bT
	bU = Q
aV:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	d3 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bV = d4 + 96
	d5 = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = d5 + 1
	if av&8291 != 0 {
		goto aW
	}
	a9 = av | 16
aX:
	R = a9
	H = bU
	S = a8
	I = d3
	k = base.B2i32(8191 < uint32(a9))
	l = d2
	goto I
aU:
	d1 = *(*int32)(unsafe.Add(a, uint32(a8)))
	av = bT | 32
	bU = d1 + Q
	goto aV
aW:
	a9 = av
	goto aX
J:
	if k != 0 {
		goto l
	}
	if S != 0 {
		goto l
	}
	if !(7 < uint32(H)) {
		bW = 1
		bX = H << (uint(bW) % 32)
		bZ = bX
		C = bX | R<<4 | bW
		goto N
	}
l:
	goto K
L:
	m.StepsLeft = b - 1
	d8 = Fn10905(m, 0, R, H, S)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		n = e
		o = c
		p = j
		q = R
		r = H
		s = S
		t = I
		u = k
		v = l
		w = 2
		goto a
	}
	bY = d8
	goto M
O:
	T = l >> 15
	aw = base.B2i32(C == 0)
	goto P
Q:
	if aw != 0 {
		ax = aw
		goto i
	}
	ba = C & 3
	if ba != 0 {
		ax = ba
		goto i
	}
	bb = ba
	goto R
S:
	m.StepsLeft = b - 1
	Fn5606(m, d, C)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		n = e
		o = c
		p = j
		q = C
		r = T
		s = bb
		t = I
		u = k
		v = l
		w = 3
		goto a
	}
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	goto V
W:
	b0 = 1
	m.StepsLeft = b - 1
	eg = Fn6736(m, d, T, I, 80, b0, f)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == b0 {
		n = e
		o = c
		p = j
		q = C
		r = T
		s = ax
		t = I
		u = k
		v = l
		w = 4
		goto a
	}
	U = eg
	goto X
Y:
	b1 = e + 12
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(U+8))) = b2
	*(*int32)(unsafe.Add(a, uint32(b1))) = U
	b3 = 4
	*(*int32)(unsafe.Add(a, uint32(b2+b3))) = U
	bc = *(*int32)(unsafe.Add(a, uint32(d+b3)))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(bc+86))))
	if ej&32 != 0 {
		goto aY
	}
	ay = bc
aZ:
	cu = *(*int64)(unsafe.Add(a, uint32(ay+16)))
	if cu&1 == 0 {
		goto a0
	}
	bd = ay + 17
a1:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	V = ay
	az = bd
	E = b4
	F = b4 & 4096
	goto Z
aY:
	ek = *(*int32)(unsafe.Add(a, uint32(bc+108)))
	el = *(*int32)(unsafe.Add(a, uint32(ek+4)))
	ay = el
	goto aZ
a0:
	bd = base.I32_wrap_i64(cu)
	goto a1
aa:
	if F != 0 {
		ac = V
		aG = az
		goto j
	}
	en = E | 4096
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(en)
	b5 = *(*int32)(unsafe.Add(a, _consts[79]))
	eo = *(*int32)(unsafe.Add(a, _consts[89]))
	if int32(uint32(eo)>>4)&1 == 0 {
		ac = V
		aG = b5
		goto j
	}
	ep = *(*int32)(unsafe.Add(a, uint32(V+32)))
	aA = ep
	W = b5 + 692
	goto ab
ac:
	be = 0
	er = m.G1
	if er == 2 {
		goto a2
	}
	bg = aA
	b6 = be
	bh = be
a3:
	ez = m.G1
	if ez == 2 {
		goto a4
	}
	X = be
a5:
	eG = m.G1
	if eG == 0 {
		goto a6
	}
	aB = bg
	bi = b6
a7:
	eI = m.G1
	b7 = 0
	if base.B2i32(eI == b7)|base.B2i32(X == b7) != 0 {
		goto a8
	}
	Z = aB
a9:
	eL = m.G1
	if eL != 0 {
		goto ba
	}
	aa = base.B2i32(Z&1 == 0)
bb:
	eM = m.G1
	if eM == 0 {
		goto bc
	}
	bk = Z
bd:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(X == 1) != 0 {
		goto be
	}
bf:
	eP = m.G1
	if eP == 0 {
		goto bg
	}
	G = bk
bh:
	eQ = m.G1
	if eQ == 0 {
		goto bi
	}
bj:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(X == 2) != 0 {
		goto bk
	}
bl:
	eU = m.G1
	if eU == 0 {
		goto bm
	}
	ab = G
m:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(X == 3) != 0 {
		goto bn
	}
	ca = ab
bo:
	eY = m.G1
	if eY == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	e8 = m.G1
	if e8 == 1 {
		n = e
		o = c
		p = j
		q = aA
		r = W
		s = E
		t = F
		u = k
		v = l
		w = 5
		goto a
	}
	aF = cb
	goto ad
a2:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 12
	ev = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(bf)))
	ex = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	bg = ew
	b6 = ey
	bh = ex
	goto a3
b:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = aE
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = aC
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = aD
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 12
	cb = 0
	goto n
a4:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	X = eF
	goto a5
a6:
	eH = m.G0
	Y = eH - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = 0
	aB = Y + 8 | 1
	bi = Y
	goto a7
a8:
	b8 = 0
	m.StepsLeft = b - 1
	eJ = Fn9451(m, 28472744, aB, b8)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		aC = aB
		aD = bh
		aE = b8
		goto b
	}
	Z = eJ
	goto a9
ba:
	aa = bh
	goto bb
bc:
	if aa != 0 {
		G = Z
		goto bh
	}
	bj = *(*int32)(unsafe.Add(a, uint32(Z&-2)))
	if bj&255 == 14 {
		ab = bj
		goto m
	}
	bk = bj
	goto bd
be:
	m.StepsLeft = b - 1
	Fn5066(m, 25236760, 0)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	eO = m.G1
	if eO == b9 {
		aC = bk
		aD = aa
		aE = b9
		goto b
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	if G == 0 {
		goto o
	}
	if G&2 != 0 {
		goto o
	}
	eR = *(*int32)(unsafe.Add(a, uint32(G)))
	if eR&31 == 20 {
		ab = G
		goto m
	}
o:
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn5066(m, 25236760, 0)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		aC = G
		aD = aa
		aE = 2
		goto b
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	m.StepsLeft = b - 1
	eW = Fn9936(m, ab)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		aC = ab
		aD = aa
		aE = 3
		goto b
	}
	ca = eW
	goto bo
bp:
	m.G0 = bi + 16
	cb = ca
	goto n
ae:
	m.StepsLeft = b - 1
	fa = Fn9432(m, W, aF)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		n = e
		o = c
		p = j
		q = aF
		r = W
		s = E
		t = F
		u = k
		v = l
		w = 6
		goto a
	}
	cc = fa
	goto af
ag:
	aH = j
	goto ah
ai:
	if aH != 0 {
		ci = e
		cj = c
		ck = aH
		cl = ac
		goto ao
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)))
	ff = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aI = ff
	aJ = fe >> 15
	goto aj
ak:
	cd = 0
	m.StepsLeft = b - 1
	fh = Fn6733(m, d, aJ, aI, 9, cd, cd)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		n = e
		o = aI
		p = aJ
		q = ac
		r = aG
		s = E
		t = F
		u = k
		v = l
		w = 7
		goto a
	}
	ad = fh
	goto al
am:
	bm = e + 12
	ce = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(ad+8))) = ce
	*(*int32)(unsafe.Add(a, uint32(bm))) = ad
	cf = ce + 4
	*(*int32)(unsafe.Add(a, uint32(cf))) = ad
	cg = cf
	ch = bm
	goto an
ap:
	cm = *(*int32)(unsafe.Add(a, uint32(d+4)))
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(cm+86))))
	cn = fl & 32
	co = cm + 108
	aK = 0
	bn = d
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cn != 0 {
		goto br
	}
	cp = d
bs:
	if cp != bn {
		goto bt
	}
	cs = 1
	if aK <= 0 {
		aN = cs
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, _consts[90]))
	aL = aK
	ae = fp
	bo = cn
	aM = cs
	bp = co
	goto aq
br:
	fm = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = fm
	goto bs
bt:
	cq = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(cq+86))))
	if fn&32 != 0 {
		goto bu
	}
	cr = 0
bv:
	aK = aK + 1
	bn = cr
	goto bq
bu:
	fo = *(*int32)(unsafe.Add(a, uint32(cq+104)))
	cr = fo
	goto bv
ar:
	ct = fq
	goto as
at:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(h == 8) != 0 {
		goto bw
	}
	bq = ae
bx:
	fu = m.G1
	if fu == 0 {
		goto by
	}
bz:
	br = bq
	goto au
bw:
	m.StepsLeft = b - 1
	fs = Fn9946(m, 25283543, 5)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		n = aL
		o = ae
		p = bo
		q = aM
		r = bp
		s = E
		t = F
		u = k
		v = l
		w = 8
		goto a
	}
	bq = fs
	goto bx
by:
	*(*int32)(unsafe.Add(a, _consts[90])) = bq
	goto bz
av:
	m.StepsLeft = b - 1
	Fn6749(m, d, aL, br)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		n = aL
		o = br
		p = bo
		q = aM
		r = bp
		s = E
		t = F
		u = k
		v = l
		w = 9
		goto a
	}
	goto aw
ax:
	m.G0 = f + 32
	m.StepsLeft = b
	return aN
}
func Fn7173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, hK, hL, hM, hN, hO, E, hP, hQ, hR, hS, hT, hU, hV, hW, al int32
	var x, ep, eq, am, an, ao, q, hX, hY, hZ, h0, h1, h2, h3, d, h4 int32
	var h5, er, h6, ap, c, h7, es, h8, et, h9, ia, cd, ib, A, ic, aS int32
	var id, ce, eu, ie, ev, cf, ew, ig, ex, ey, aT, cg, aU, aq, ih, ch int32
	var ii, ij, ik, il, im, ez, in, io, U, eA, ip, iq, ir, is, it, iu int32
	var iv, ci, iw, eB, aV, eC, ix, aW, iy, eD, iz, iA, cj, iB, ar, eE int32
	var iC, iD, ck, iE, iF, eF, iG, eG, iH, eH, eI, eJ, iI, iJ, iK, iL int32
	var iM, iN, eK, iO, iP, iQ, cl, eL, iR, cm, iS, cn, eM, eN, aX, co int32
	var cp, cq, cr, iT, iU, iV, iW, iX, iY, cs, iZ, i0, i1, aY, ct, cu int32
	var i2, i3, i4, i5, i6, i7, i8, cv, i9, eO, ja, jb, cw, jc, eP, jd int32
	var je, eQ, eR, jf, jg, jh, ji, jj, jk, cx, jl, jm, jn, jo, jp, as int32
	var o, K, cy, cz, jq, cA, jr, eS, cB, cC, js, eT, jt, cD, cE, cF int32
	var cG, s, B, L, ju, cH, jv, jw, jx, jy, jz, cI, jA, jB, jC, C int32
	var eU, eV, jD, jE, jF, jG, jH, jI, jJ, at, jK, jL, eW, aZ, V, jM int32
	var jN, jO, au, jP, eX, jQ, eY, jR, jS, cJ, jT, av, jU, eZ, jV, e0 int32
	var jW, cK, jX, a0, jY, jZ, j0, e1, j1, j2, e2, a1, e3, j3, j4, j5 int32
	var e4, j6, a2, a3, a4, j7, j8, j9, ka, kb, kc, cL, kd, ke, kf, e5 int32
	var kg, cM, kh, cN, ki, a5, aw, kj, kk, kl, cO, km, a6, kn, ko, kp int32
	var kq, a7, kr, cP, ks, kt, ku, kv, kw, a8, kx, ky, kz, kA, ax, cQ int32
	var e6, cR, kB, kC, kD, kE, kF, kG, kH, a9, kI, kJ, cS, N, kK, e7 int32
	var kL, kM, cT, kN, e8, kO, e9, ba, bb, kP, kQ, fa, kR, ay, kS, kT int32
	var cU, kU, kV, kW, fb, kX, cV, cW, cX, kY, kZ, k0, k1, k2, k3, bc int32
	var k4, k5, k6, fc, k7, y, k8, fd, k9, bd, n, la, az, lb, lc, ld int32
	var le, lf, W, lg, lh, li, lj, lk, ll, be, bf, cY, cZ, c0, c1, lm int32
	var ln, lo, lp, lq, lr, ls, c2, lt, fe, lu, lv, bg, lw, lx, ff, c3 int32
	var fg, fh, fi, F, aA, bh, c4, fj, fk, ly, fl, lz, lA, lB, fm, c5 int32
	var lC, fn, fo, fp, fq, fr, fs, ft, lD, lE, lF, lG, lH, lI, X, lJ int32
	var lK, lL, fu, lM, bi, lN, lO, c6, lP, lQ, lR, lS, lT, fv, lU, lV int32
	var c7, c8, lW, lX, lY, lZ, l3, l4, l5, c9, l6, fw, l7, l8, da, l9 int32
	var ma, fx, mb, bj, mc, fy, md, me, fz, fA, fB, mf, mg, mh, mi, mj int32
	var mk, fC, ml, mm, mn, fD, mo, Y, mp, Z, mq, mr, ms, mt, mu, aB int32
	var mv, mw, mx, my, mz, D, db, dc, aC, fE, mA, mB, mC, mD, mE, mF int32
	var mG, dd, mH, aa, mI, mJ, fF, fG, fH, bk, bl, mK, de, fI, mL, fJ int32
	var mM, mN, mO, fK, mP, fL, mQ, mR, bm, bn, mS, fM, mT, mU, fN, fO int32
	var fP, mV, mW, mX, mY, mZ, m0, aD, m1, m2, m3, fQ, m4, fR, m5, m6 int32
	var bo, m7, df, m8, m9, na, nb, nc, bp, nd, ne, nf, ng, bq, aE, fS int32
	var dg, nh, ni, nj, nk, nl, nm, nn, dh, no, np, fT, p, nq, fU, nr int32
	var ns, di, nt, fV, nu, nv, nw, nx, fW, ny, nz, dj, fX, fY, dk, br int32
	var nA, nB, fZ, nC, f0, nD, f1, f2, f3, f4, nE, nF, nG, nH, nI, nJ int32
	var bs, nK, nL, nM, f5, nN, r, nO, f6, nP, aF, O, nQ, nR, G, nS int32
	var bt, nT, nU, nV, nW, nX, bu, nY, nZ, n0, n1, t, f7, ab, f8, n2 int32
	var n3, n4, n5, n6, n7, n8, dl, n9, ac, P, oa, ob, f9, ga, dm, aG int32
	var aH, oc, bv, dn, do, od, gb, oe, of, gc, og, gd, dp, oh, ge, gf int32
	var dq, bw, dr, ds, oi, aI, bx, by, bz, oj, gg, ok, ol, gh, gi, gj int32
	var gk, gl, om, on, oo, op, oq, or, bA, os, ot, ou, gm, ov, dt, ow int32
	var bB, ox, bC, oy, oz, gn, bD, aJ, oA, oB, oC, bE, oD, oE, oF, gp int32
	var aK, aL, aM, oG, bF, oH, oI, oJ, oK, oL, bG, oM, oN, oO, oP, u int32
	var gq, ad, gr, oQ, oR, oS, oT, oU, oV, oW, du, oX, ae, Q, oY, oZ int32
	var gs, gt, dv, aN, aO, o0, bH, dw, dx, o1, gu, o2, o3, gv, o4, gw int32
	var dy, o5, gx, gy, dz, bI, dA, dB, o6, aP, bJ, bK, bL, o7, gz, o8 int32
	var o9, gA, gB, gC, gD, gE, pa, pb, pc, pd, pe, pf, bM, pg, ph, pi int32
	var gF, pj, z, pk, gG, gH, gI, pl, gJ, af, ag, ah, pm, bN, pn, po int32
	var pp, pq, pr, bO, ps, pt, pu, pv, bP, dC, gK, dD, pw, px, py, pz int32
	var pA, pB, pC, dE, pD, pE, gL, bQ, pF, gM, pG, pH, bR, pI, dF, pJ int32
	var dG, pK, pL, dH, dI, dJ, pM, pN, gN, pO, pP, pQ, gO, gP, gQ, gR int32
	var pR, pS, pT, pU, pV, pW, bS, pX, pY, pZ, gS, p0, gT, p1, gU, gV int32
	var dK, p2, gW, p3, p4, p5, p6, p7, dL, p8, p9, qa, bT, R, gX, qb int32
	var qc, qd, qe, qf, qg, qh, bU, qi, qj, dM, v, qk, gY, dN, ql, gZ int32
	var qm, qn, bV, qo, qp, qq, bW, qr, qs, g0, qt, dO, qu, bX, dP, qv int32
	var qw, qx, g1, qy, dQ, dR, dS, qz, qA, qB, qC, qD, qE, dT, qF, qG int32
	var qH, g2, qI, S, qJ, qK, H, qL, g3, g4, qM, qN, qO, qP, qQ, bY int32
	var qR, qS, qT, qU, bZ, b0, b1, dU, qV, qW, qX, qY, qZ, q0, q1, dV int32
	var q2, g5, q3, q4, dW, g6, q5, dX, q6, q7, g7, q8, g8, q9, g9, ha int32
	var hb, ra, rb, rc, rd, re, rf, b2, rg, rh, ri, hc, rj, ai, rk, aj int32
	var rl, hd, dY, rm, rn, b3, ro, dZ, rp, rq, rr, rs, rt, d0, ru, rv int32
	var rw, I, he, d1, rx, ry, rz, rA, rB, rC, rD, aQ, rE, rF, b4, rG int32
	var hf, rH, rI, w, rJ, hg, rK, rL, hh, aR, rM, rN, hi, rO, rP, b5 int32
	var rQ, rR, rS, rT, rU, rV, rW, rX, b6, b7, b8, b9, rY, rZ, r0, r1 int32
	var r2, r3, d2, r4, r5, r6, hj, r7, d3, r8, r9, ca, sa, sb, sc, sd int32
	var se, d4, sf, sg, sh, ak, hk, hl, si, sj, sk, sl, sm, sn, so, hm int32
	var sp, sq, sr, hn, ss, d5, d6, ho, st, su, d7, sv, hp, hq, sw, sx int32
	var sy, sz, sA, sB, sC, sD, sE, d8, sF, sG, sH, sI, sJ, d9, hr, hs int32
	var ht, hu, hv, hw, sK, cb, ea, eb, ec, ed, ee, ef, sL, hx, sM, sN int32
	var sO, sP, sQ, eg, sR, sS, sT, cc, eh, ei, sU, sV, sW, sX, sY, sZ int32
	var s0, ej, s1, hy, s2, s3, ek, s4, hz, s5, s6, hA, hB, s7, s8, s9 int32
	var ta, tb, tc, el, td, te, tf, tg, th, hC, hD, em, hE, en, hF, hG int32
	var ti, tj, tk, tl, tm, tn, to, tp, tq, eo, tr, ts, tt, tu, tv, tw int32
	var tx, ty, hH, tz, tA, tB, tC, tD, tE, tF, hI, tG, tH, tI, tJ, tK int32
	var tL, tM, e, f, g, h, i, j, k, l, tN, tO, tP, tQ, tR, tS int32
	var J, tT, tU, tV int32
	var hJ int64
	_, _, _, _ = mR, pN, rV, sw
	T = 0
	hK = m.G1
	if hK == 2 {
		goto S
	}
	al = l0
	x = l1
	ep = l2
	eq = T
	am = T
	an = T
	ao = T
	q = T
T:
	hX = m.G1
	if hX == 2 {
		goto U
	}
	d = T
V:
	h4 = m.G1
	if h4 == 0 {
		goto W
	}
	ap = ep
	c = eq
X:
	h7 = m.G1
	if ap != 0 {
		goto Y
	}
	es = 1
Z:
	if es != 0 {
		goto aa
	}
	A = al
ab:
	ic = m.G1
	if ic != 0 {
		goto ac
	}
	aS = base.B2i32(A <= 0)
ad:
	id = m.G1
	if id == 0 {
		goto ae
	}
	aT = aS
	cg = am
	aU = an
	aq = ao
af:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(d == 1) != 0 {
		goto ag
	}
	cm = cg
ah:
	iS = m.G1
	if iS == 0 {
		goto ai
	}
	eM = A
	eN = aT
aj:
	aX = eM
	co = eN
	cp = cm
	cq = aU
	cr = aq
ak:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(d == 2) != 0 {
		goto al
	}
am:
	jp = m.G1
	if jp == 0 {
		goto an
	}
	as = aX
	o = co
	K = cp
	cy = cq
	cz = cr
n:
	jq = m.G1
	if jq == 0 {
		goto ao
	}
	cG = as
	s = K
	B = cy
	L = cz
ap:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(d == 3) != 0 {
		goto aq
	}
	cM = cG
ar:
	kh = m.G1
	if kh == 0 {
		goto as
	}
	a5 = cM
	aw = x
at:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(d == 4) != 0 {
		goto au
	}
	cO = a5
av:
	km = m.G1
	if km == 0 {
		goto aw
	}
	a6 = cO
ax:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(d == 5) != 0 {
		goto ay
	}
az:
	kp = m.G1
	if kp == 0 {
		goto aA
	}
	a7 = a6
aB:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(d == 6) != 0 {
		goto aC
	}
	y = aw
aD:
	k8 = m.G1
	if k8 == 0 {
		goto aE
	}
	bd = a7
	n = L
aF:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(d == 7) != 0 {
		goto aG
	}
	bi = bd
aH:
	lN = m.G1
	if lN == 0 {
		goto aI
	}
aJ:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(d == 8) != 0 {
		goto aK
	}
	Y = bi
aL:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(d == 9) != 0 {
		goto aM
	}
	fR = o
aN:
	m5 = m.G1
	if m5 == 0 {
		goto aO
	}
	bo = fR
aP:
	m7 = m.G1
	if base.B2i32(m7 == 0)|base.B2i32(d == 10) != 0 {
		goto aQ
	}
	r = Y
aR:
	nO = m.G1
	if nO == 0 {
		goto aS
	}
	aF = bo
	O = B
aT:
	nQ = m.G1
	if nQ == 0 {
		goto aU
	}
	G = q
aV:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(d == 11) != 0 {
		goto aW
	}
	dt = aF
aX:
	ow = m.G1
	if ow == 0 {
		goto aY
	}
	bD = dt
	aJ = s
aZ:
	oA = m.G1
	if base.B2i32(oA == 0)|base.B2i32(d == 12) != 0 {
		goto a0
	}
	bE = bD
a1:
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(d == 13) != 0 {
		goto a2
	}
	gp = bE
a3:
	aK = gp
	aL = aJ
	aM = G
e:
	oG = m.G1
	if base.B2i32(oG == 0)|base.B2i32(d == 14) != 0 {
		goto a4
	}
	z = aK
a5:
	pk = m.G1
	if pk == 0 {
		goto a6
	}
	af = aL
	ag = O
	ah = aM
a7:
	pm = m.G1
	if base.B2i32(pm == 0)|base.B2i32(d == 15) != 0 {
		goto a8
	}
	gT = y
a9:
	p1 = m.G1
	if p1 == 0 {
		goto ba
	}
	dK = gT
bb:
	p2 = m.G1
	if base.B2i32(p2 == 0)|base.B2i32(d == 16) != 0 {
		goto bc
	}
	S = af
bd:
	qJ = m.G1
	if qJ == 0 {
		goto be
	}
	H = dK
bf:
	qL = m.G1
	if base.B2i32(qL == 0)|base.B2i32(d == 17) != 0 {
		goto bg
	}
	ai = ag
bh:
	rk = m.G1
	if rk != 0 {
		goto bi
	}
	aj = c + 12
bj:
	rl = m.G1
	if base.B2i32(rl == 0)|base.B2i32(d == 18) != 0 {
		goto bk
	}
	b3 = r
bl:
	ro = m.G1
	if base.B2i32(ro == 0)|base.B2i32(d == 19) != 0 {
		goto bm
	}
	d3 = b3
bn:
	r8 = m.G1
	if r8 == 0 {
		goto bo
	}
bp:
	r9 = m.G1
	if base.B2i32(r9 == 0)|base.B2i32(d == 20) != 0 {
		goto bq
	}
br:
	sJ = m.G1
	if sJ == 0 {
		goto bs
	}
bt:
	d9 = d3
	hr = H
	hs = z
	ht = S
	hu = ai
	hv = n
	hw = aj
bu:
	sK = m.G1
	if sK == 0 {
		goto bv
	}
	cb = d9
	ea = hr
	eb = hs
	ec = ht
	ed = hu
	ee = hv
	ef = hw
bw:
	sL = m.G1
	if base.B2i32(sL == 0)|base.B2i32(d == 21) != 0 {
		goto bx
	}
by:
	th = m.G1
	if th == 0 {
		goto bz
	}
	hC = cb
	hD = ea
	em = eb
	hE = ec
	en = ed
	hF = ee
	hG = ef
bA:
	ti = m.G1
	if ti == 0 {
		goto bB
	}
bC:
	tj = m.G1
	if base.B2i32(tj == 0)|base.B2i32(d == 22) != 0 {
		goto bD
	}
bE:
	tM = m.G1
	if tM == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 32
	hO = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(E)))
	hQ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(E)+12))
	hS = *(*int32)(unsafe.Add(a, uint32(E)+16))
	hT = *(*int32)(unsafe.Add(a, uint32(E)+20))
	hU = *(*int32)(unsafe.Add(a, uint32(E)+24))
	hV = *(*int32)(unsafe.Add(a, uint32(E)+28))
	hW = *(*int32)(unsafe.Add(a, uint32(E)+4))
	al = hP
	x = hW
	ep = hQ
	eq = hR
	am = hS
	an = hT
	ao = hU
	q = hV
	goto T
a:
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	*(*int32)(unsafe.Add(a, uint32(tO))) = l
	tP = m.G2
	tQ = m.G2
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	*(*int32)(unsafe.Add(a, uint32(tP))) = tR + 4
	tS = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(tS)))
	*(*int32)(unsafe.Add(a, uint32(J))) = e
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = k
	tT = m.G2
	tU = m.G2
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	*(*int32)(unsafe.Add(a, uint32(tT))) = tV + 32
	m.StepsLeft = b
	return 0
U:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 4
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	d = h3
	goto V
W:
	h5 = m.G0
	er = h5 - 32
	m.G0 = er
	h6 = *(*int32)(unsafe.Add(a, _consts[91]))
	ap = base.B2i32(h6 != 1)
	c = er
	goto X
Y:
	es = h7
	goto Z
aa:
	h8 = m.G1
	et = 0
	if base.B2i32(h8 == et)|base.B2i32(d == et) != 0 {
		goto bG
	}
	cd = al
bH:
	ib = m.G1
	if ib == 0 {
		d9 = cd
		hr = x
		hs = ap
		ht = am
		hu = an
		hv = ao
		hw = q
		goto bu
	}
	A = cd
	goto ab
bG:
	m.StepsLeft = b - 1
	h9 = Fn7172(m, al, x, c)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		e = al
		f = x
		g = ap
		h = am
		i = an
		j = ao
		k = q
		l = 0
		goto a
	}
	cd = h9
	goto bH
ac:
	aS = ap
	goto ad
ae:
	if aS != 0 {
		aX = A
		co = aS
		cp = am
		cq = an
		cr = ao
		goto ak
	}
	ce = 2
	eu = *(*int32)(unsafe.Add(a, uint32(A<<(uint(ce)%32)+x-4)))
	ie = m.G0
	ev = 16
	cf = ie - ev
	m.G0 = cf
	m.StepsLeft = b - 1
	ew = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = ew
	ig = *(*int32)(unsafe.Add(a, uint32(ew+8)))
	m.StepsLeft = b - 1
	ex = Fn10780(m, ig)
	a = m.M
	b = m.StepsLeft
	m.G0 = cf + ev
	ey = base.B2i32(ex == 0)
	if ex == 0 {
		as = A
		o = A
		K = ce
		cy = ey
		cz = eu
		goto n
	}
	aT = A
	cg = ce
	aU = ey
	aq = eu
	goto af
ag:
	ch = 0
	ii = m.G1
	if ii == 2 {
		goto bI
	}
	U = aq
	eA = ch
bJ:
	ip = m.G1
	if ip == 2 {
		goto bK
	}
	ci = ch
bL:
	iw = m.G1
	if iw == 0 {
		goto bM
	}
	aV = eA
	eC = ch
bN:
	ix = m.G1
	if ix == 0 {
		goto bO
	}
	aW = aV
bP:
	iy = m.G1
	eD = 0
	if base.B2i32(iy == eD)|base.B2i32(ci == eD) != 0 {
		goto bQ
	}
	cj = U
bR:
	iB = m.G1
	if iB == 0 {
		goto bS
	}
	ar = cj
	eE = aW
bT:
	iC = m.G1
	if iC == 0 {
		goto bU
	}
	ck = eE
bV:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(ci == 1) != 0 {
		goto bW
	}
	eG = ar
bX:
	iH = m.G1
	if iH == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eL = 1
	iR = m.G1
	if iR == eL {
		e = A
		f = x
		g = aT
		h = cg
		i = aU
		j = aq
		k = q
		l = eL
		goto a
	}
	cm = cl
	goto ah
bI:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 8
	im = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(im)))
	in = *(*int32)(unsafe.Add(a, uint32(ez)))
	io = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	U = in
	eA = io
	goto bJ
o:
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = eJ
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 4
	iN = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eH
	*(*int32)(unsafe.Add(a, uint32(eK)+4)) = eI
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 8
	cl = 0
	goto f
bK:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 4
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	ci = iv
	goto bL
bM:
	eB = *(*int32)(unsafe.Add(a, uint32(U)))
	aV = eB
	eC = eB & 32768
	goto bN
bO:
	if eC != 0 {
		ar = U
		eE = aV
		goto bT
	}
	aW = int32(uint32(aV)>>16) & 15
	goto bP
bQ:
	m.StepsLeft = b - 1
	iz = Fn5956(m, U, aW)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		eH = U
		eI = aW
		eJ = 0
		goto o
	}
	cj = iz
	goto bR
bS:
	cl = cj
	goto f
bU:
	iD = *(*int32)(unsafe.Add(a, uint32(ar+28)))
	ck = iD
	goto bV
bW:
	m.StepsLeft = b - 1
	iF = Fn5956(m, ar, ck)
	a = m.M
	b = m.StepsLeft
	eF = 1
	iG = m.G1
	if iG == eF {
		eH = ar
		eI = ck
		eJ = eF
		goto o
	}
	eG = iF
	goto bX
bY:
	cl = eG
	goto f
ai:
	cn = aT - 1
	if cn != 0 {
		as = A
		o = cn
		K = cm
		cy = aU
		cz = aq
		goto n
	}
	eM = 0
	eN = cn
	goto aj
al:
	iU = m.G1
	if iU == 2 {
		goto bZ
	}
	aY = aX
	ct = 1
	cu = -1
b0:
	i2 = m.G1
	if i2 == 2 {
		goto b1
	}
	cv = 0
b2:
	i9 = m.G1
	eO = 0
	if base.B2i32(i9 == eO)|base.B2i32(cv == eO) != 0 {
		goto b3
	}
	cw = aY
b4:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(cv == 1) != 0 {
		goto b5
	}
b6:
	je = m.G1
	if je == 0 {
		goto b7
	}
b8:
	jo = m.G1
	if jo == 1 {
		e = aX
		f = x
		g = co
		h = cp
		i = cq
		j = cr
		k = q
		l = 2
		goto a
	}
	goto am
bZ:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 12
	iY = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(iY)))
	iZ = *(*int32)(unsafe.Add(a, uint32(cs)))
	i0 = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	aY = iZ
	ct = i0
	cu = i1
	goto b0
p:
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = eR
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 4
	jk = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = eQ
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = cu
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 12
	goto b8
b1:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 4
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	cv = i8
	goto b2
b3:
	m.StepsLeft = b - 1
	ja = Fn10800(m, aY, ct, cu)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		eQ = aY
		eR = 0
		goto p
	}
	cw = ja
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn5210(m, cw)
	a = m.M
	b = m.StepsLeft
	eP = 1
	jd = m.G1
	if jd == eP {
		eQ = cw
		eR = eP
		goto p
	}
	goto b6
b7:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	cA = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cA
	jr = base.B2i32(uint32(o) <= 1)
	if uint32(o) <= 1 {
		cD = as
		cE = K
		cF = jr
		goto q
	}
	eS = 2
	if K == eS {
		goto b9
	}
	cB = 1
ca:
	cC = base.B2i32(uint32(cB) < uint32(o))
	if uint32(cB) < uint32(o) {
		cb = as
		ea = x
		eb = o
		ec = K
		ed = cC
		ee = cA
		ef = q
		goto bw
	}
	js = base.B2i32(o != 2)
	if o != 2 {
		cD = js
		cE = K
		cF = cC
		goto q
	}
	eT = x + 4
	jt = *(*int32)(unsafe.Add(a, uint32(eT)))
	cD = eT
	cE = jt
	cF = cC
q:
	cG = cD
	s = cE
	B = cF
	L = cA
	goto ap
b9:
	cB = eS
	goto ca
aq:
	cH = 0
	jv = m.G1
	if jv == 2 {
		goto cb
	}
	C = L
	eU = cH
	eV = cH
cc:
	jD = m.G1
	if jD == 2 {
		goto cd
	}
	at = cH
ce:
	jK = m.G1
	if jK == 0 {
		goto cf
	}
	aZ = eU
	V = eV
cg:
	jM = m.G1
	if jM == 0 {
		goto ch
	}
	au = aZ
ci:
	jP = m.G1
	if au != 0 {
		goto cj
	}
	eX = 1
ck:
	if eX != 0 {
		goto cl
	}
	av = au
cm:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(at == 1) != 0 {
		goto cn
	}
	cK = C
co:
	jX = m.G1
	if jX == 0 {
		goto cp
	}
	a0 = cK
cq:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(at == 2) != 0 {
		goto cr
	}
	e1 = a0
cs:
	j1 = m.G1
	if j1 == 0 {
		goto ct
	}
	e2 = e1
cu:
	a1 = e2
	e3 = av
cv:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(at == 3) != 0 {
		goto cw
	}
	e4 = a1
cx:
	j6 = m.G1
	if j6 == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	kg = m.G1
	if kg == 1 {
		e = cG
		f = x
		g = o
		h = s
		i = B
		j = L
		k = q
		l = 3
		goto a
	}
	cM = e5
	goto ar
cb:
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy - 12
	jz = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(jz)))
	jA = *(*int32)(unsafe.Add(a, uint32(cI)))
	jB = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	jC = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	C = jA
	eU = jC
	eV = jB
	goto cc
b:
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = a4
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 4
	kc = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = a2
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(cL)+8)) = V
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 12
	e5 = 0
	goto r
cd:
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG - 4
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	at = jJ
	goto ce
cf:
	jL = m.G0
	eW = jL - 16
	m.G0 = eW
	aZ = base.B2i32(C == 0)
	V = eW
	goto cg
ch:
	if aZ != 0 {
		goto s
	}
	if C&3 != 0 {
		goto s
	}
	jN = *(*int32)(unsafe.Add(a, uint32(C)))
	if jN&31 == 5 {
		a1 = C
		e3 = aZ
		goto cv
	}
s:
	jO = *(*int32)(unsafe.Add(a, _consts[92]))
	au = jO
	goto ci
cj:
	eX = jP
	goto ck
cl:
	jQ = m.G1
	eY = 0
	if base.B2i32(jQ == eY)|base.B2i32(at == eY) != 0 {
		goto cz
	}
	cJ = au
cA:
	jT = m.G1
	if jT == 0 {
		goto cB
	}
cC:
	av = cJ
	goto cm
cz:
	m.StepsLeft = b - 1
	jR = Fn9946(m, 25246307, 7)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		a2 = C
		a3 = au
		a4 = 0
		goto b
	}
	cJ = jR
	goto cA
cB:
	*(*int32)(unsafe.Add(a, _consts[92])) = cJ
	goto cC
cn:
	eZ = 0
	m.StepsLeft = b - 1
	jV = Fn11015(m, C, av, eZ, eZ, C)
	a = m.M
	b = m.StepsLeft
	e0 = 1
	jW = m.G1
	if jW == e0 {
		a2 = C
		a3 = av
		a4 = e0
		goto b
	}
	cK = jV
	goto co
cp:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = cK
	a0 = V + 12
	goto cq
cr:
	m.StepsLeft = b - 1
	jZ = Fn9568(m, a0)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		a2 = a0
		a3 = av
		a4 = 2
		goto b
	}
	e1 = jZ
	goto cs
ct:
	j2 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	e2 = j2
	goto cu
cw:
	m.StepsLeft = b - 1
	j4 = Fn5397(m, a1)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		a2 = a1
		a3 = e3
		a4 = 3
		goto b
	}
	e4 = j4
	goto cx
cy:
	m.G0 = V + 16
	e5 = e4
	goto r
as:
	cN = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cN
	*(*int32)(unsafe.Add(a, uint32(cN))) = cM
	ki = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a5 = ki
	aw = cN
	goto at
au:
	m.StepsLeft = b - 1
	kk = Fn9472(m, a5)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		e = a5
		f = aw
		g = o
		h = s
		i = B
		j = L
		k = q
		l = 4
		goto a
	}
	cO = kk
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cO
	a6 = c + 12
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn7108(m, a6, s)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		e = a6
		f = aw
		g = o
		h = s
		i = B
		j = L
		k = q
		l = 5
		goto a
	}
	goto az
aA:
	kq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a7 = kq
	goto aB
aC:
	cP = 0
	ks = m.G1
	if ks == 2 {
		goto cD
	}
	ax = a7
	cQ = 25221005
	e6 = cP
	cR = cP
cE:
	kB = m.G1
	if kB == 2 {
		goto cF
	}
	a9 = cP
cG:
	kI = m.G1
	if kI == 0 {
		goto cH
	}
	N = e6
cI:
	kK = m.G1
	e7 = 0
	if base.B2i32(kK == e7)|base.B2i32(a9 == e7) != 0 {
		goto cJ
	}
	cT = ax
cK:
	kN = m.G1
	if kN == 0 {
		goto cL
	}
	ba = cT
	bb = cR
cM:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(a9 == 1) != 0 {
		goto cN
	}
	ay = ba
cO:
	kS = m.G1
	if kS == 0 {
		goto cP
	}
	cU = bb
cQ:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(a9 == 2) != 0 {
		goto cR
	}
	fb = ay
cS:
	kX = m.G1
	if kX == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	k7 = m.G1
	if k7 == 1 {
		e = a7
		f = aw
		g = o
		h = s
		i = B
		j = L
		k = q
		l = 6
		goto a
	}
	y = fc
	goto aD
cD:
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv - 16
	kw = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(kw)))
	kx = *(*int32)(unsafe.Add(a, uint32(a8)))
	ky = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	kA = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ax = kx
	cQ = kA
	e6 = ky
	cR = kz
	goto cE
g:
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = cX
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 4
	k3 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = cV
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = cW
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 + 16
	fc = 0
	goto t
cF:
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE - 4
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	a9 = kH
	goto cG
cH:
	kJ = m.G0
	cS = kJ - 16
	m.G0 = cS
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = ax
	N = cS
	goto cI
cJ:
	m.StepsLeft = b - 1
	kL = Fn5400(m, ax)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		cV = ax
		cW = cR
		cX = 0
		goto g
	}
	cT = kL
	goto cK
cL:
	e8 = N + 8
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = e8
	*(*int32)(unsafe.Add(a, uint32(e8))) = cT
	kO = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	e9 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = e9
	ba = kO
	bb = e9
	goto cM
cN:
	m.StepsLeft = b - 1
	kQ = Fn5598(m, bb, ba, 11, 1610612736, 0, 16)
	a = m.M
	b = m.StepsLeft
	fa = 1
	kR = m.G1
	if kR == fa {
		cV = ba
		cW = bb
		cX = fa
		goto g
	}
	ay = kQ
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(ay+12))) = 0
	kT = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cU = kT
	goto cQ
cR:
	m.StepsLeft = b - 1
	kV = Fn6322(m, ay, cU, cQ)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		cV = ay
		cW = cU
		cX = 2
		goto g
	}
	fb = kV
	goto cS
cT:
	m.G0 = N + 16
	fc = fb
	goto t
aE:
	fd = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fd
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bd = k9
	n = fd
	goto aF
aG:
	az = 0
	lb = m.G1
	if lb == 2 {
		goto cU
	}
	be = n
	bf = bd
	cY = az
	cZ = az
	c0 = az
	c1 = az
cV:
	lm = m.G1
	if lm == 2 {
		goto cW
	}
	c2 = az
cX:
	lt = m.G1
	fe = 0
	if base.B2i32(lt == fe)|base.B2i32(c2 == fe) != 0 {
		goto cY
	}
	bg = cZ
cZ:
	lw = m.G1
	lx = m.G1
	if lx != 0 {
		goto c0
	}
	ff = be + 8
	c3 = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = 28
	fh = c3 - fg
	fi = *(*int32)(unsafe.Add(a, uint32(c3+4)))
	F = c3
	aA = fi
	bh = fh
	c4 = ff
	fj = base.B2i32(uint32(fi+fg) < uint32(fh))
c1:
	if fj != 0 {
		goto c2
	}
	fk = 1
c3:
	if fk != 0 {
		goto c4
	}
c5:
	lB = m.G1
	if lB == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	lM = m.G1
	if lM == 1 {
		e = bd
		f = y
		g = o
		h = s
		i = B
		j = n
		k = q
		l = 7
		goto a
	}
	bi = fu
	goto aH
cU:
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le - 24
	lf = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(lf)))
	lg = *(*int32)(unsafe.Add(a, uint32(W)))
	lh = *(*int32)(unsafe.Add(a, uint32(W)+8))
	li = *(*int32)(unsafe.Add(a, uint32(W)+12))
	lj = *(*int32)(unsafe.Add(a, uint32(W)+16))
	lk = *(*int32)(unsafe.Add(a, uint32(W)+20))
	ll = *(*int32)(unsafe.Add(a, uint32(W)+4))
	be = lg
	bf = ll
	cY = lh
	cZ = li
	c0 = lj
	c1 = lk
	goto cV
v:
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = ft
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH + 4
	lI = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(X))) = fo
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = fp
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = fq
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = fr
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = fs
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL + 24
	fu = 0
	goto u
cW:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 4
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	c2 = ls
	goto cX
cY:
	m.StepsLeft = b - 1
	lu = Fn7082(m, bf)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		fo = be
		fp = bf
		fq = cY
		fr = cZ
		fs = c1
		ft = 0
		goto v
	}
	bg = lu
	goto cZ
c0:
	F = be
	aA = bf
	bh = cY
	c4 = c1
	fj = c0
	goto c1
c2:
	fk = lw
	goto c3
c4:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(c2 == 1) != 0 {
		goto c7
	}
c8:
	lA = m.G1
	if lA == 0 {
		goto c9
	}
	goto c5
c7:
	m.StepsLeft = b - 1
	Fn10797(m)
	a = m.M
	b = m.StepsLeft
	fl = 1
	lz = m.G1
	if lz == fl {
		fo = F
		fp = aA
		fq = bh
		fr = bg
		fs = c4
		ft = fl
		goto v
	}
	goto c8
c9:
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	fm = 8
	hJ = 0
	*(*int64)(unsafe.Add(a, uint32(F-fm))) = hJ
	c5 = 12
	lC = *(*int32)(unsafe.Add(a, uint32(F+c5)))
	fn = aA + fm
	*(*int32)(unsafe.Add(a, uint32(fn))) = 2040070179
	*(*int64)(unsafe.Add(a, uint32(aA))) = hJ
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	*(*int32)(unsafe.Add(a, uint32(F-c5))) = fn
	*(*int32)(unsafe.Add(a, uint32(F-20))) = bg
	*(*int32)(unsafe.Add(a, uint32(F-24))) = aA + c5
	*(*int32)(unsafe.Add(a, uint32(c4))) = bh
	*(*int32)(unsafe.Add(a, uint32(F-16))) = lC
	fu = bg
	goto u
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bi
	goto aJ
aK:
	c6 = 0
	lP = m.G1
	if lP == 2 {
		goto da
	}
	c7 = c6
	c8 = c6
db:
	lW = m.G1
	if lW == 2 {
		goto dc
	}
	c9 = c6
dd:
	l6 = m.G1
	fw = 0
	if base.B2i32(l6 == fw)|base.B2i32(c9 == fw) != 0 {
		goto de
	}
	da = c8
df:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(c9 == 1) != 0 {
		goto dg
	}
	bj = c7
dh:
	mc = m.G1
	if mc == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	mo = m.G1
	if mo == 1 {
		e = bi
		f = y
		g = o
		h = s
		i = B
		j = n
		k = q
		l = 8
		goto a
	}
	Y = fD
	goto aL
da:
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS - 8
	lT = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(lT)))
	lU = *(*int32)(unsafe.Add(a, uint32(fv)))
	lV = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	c7 = lU
	c8 = lV
	goto db
x:
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = fB
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj + 4
	mk = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = c7
	*(*int32)(unsafe.Add(a, uint32(fC)+4)) = fA
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 8
	fD = 0
	goto w
dc:
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ - 4
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	c9 = l5
	goto dd
de:
	m.StepsLeft = b - 1
	l7 = Fn7975(m)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		fA = c8
		fB = 0
		goto x
	}
	da = l7
	goto df
dg:
	m.StepsLeft = b - 1
	ma = Fn5612(m, 0, 16, 27861964)
	a = m.M
	b = m.StepsLeft
	fx = 1
	mb = m.G1
	if mb == fx {
		fA = da
		fB = fx
		goto x
	}
	bj = ma
	goto dh
di:
	fy = bj + 20
	md = int32(*(*uint8)(unsafe.Add(a, uint32(bj+16))))
	if md&1 != 0 {
		goto dj
	}
	me = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = me
dk:
	*(*int32)(unsafe.Add(a, uint32(fz))) = da
	fD = bj
	goto w
dj:
	fz = fy
	goto dk
aM:
	Z = 0
	mq = m.G1
	if mq == 2 {
		goto dl
	}
	D = Y
	db = Z
	dc = Z
	aC = Z
	fE = Z
dm:
	mA = m.G1
	if mA == 2 {
		goto dn
	}
	dd = Z
do:
	mH = m.G1
	if mH != 0 {
		goto dp
	}
	aa = base.B2i32(D == 0)
dq:
	mI = m.G1
	if mI == 0 {
		goto dr
	}
	fH = Z
	bk = aC
	bl = aa
ds:
	mK = m.G1
	if mK == 0 {
		goto dt
	}
du:
	mL = m.G1
	fJ = 0
	if base.B2i32(mL == fJ)|base.B2i32(dd == fJ) != 0 {
		goto dv
	}
dw:
	mN = m.G1
	if mN == 0 {
		goto dx
	}
dy:
	mO = m.G1
	if mO == 0 {
		goto dz
	}
	bm = bk
	bn = bl
h:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(dd == 1) != 0 {
		goto dA
	}
dB:
	mU = m.G1
	if mU == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m4 = m.G1
	if m4 == 1 {
		e = Y
		f = y
		g = o
		h = s
		i = B
		j = n
		k = q
		l = 9
		goto a
	}
	fR = fQ
	goto aN
dl:
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt - 20
	mu = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(mu)))
	mv = *(*int32)(unsafe.Add(a, uint32(aB)))
	mw = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	mx = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	my = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	mz = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	D = mv
	db = mw
	dc = mx
	aC = mz
	fE = my
	goto dm
z:
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = fP
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + 4
	m0 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = D
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = fO
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = fN
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 + 20
	fQ = 0
	goto y
dn:
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD - 4
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	dd = mG
	goto do
dp:
	aa = fE
	goto dq
dr:
	if aa != 0 {
		bm = aC
		bn = aa
		goto h
	}
	if D&3 != 0 {
		bm = aC
		bn = aa
		goto h
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if mJ&31 != 12 {
		bm = aC
		bn = aa
		goto h
	}
	fF = *(*int32)(unsafe.Add(a, uint32(D+16)))
	fG = fF & -2
	fH = fG
	bk = fF
	bl = fG
	goto ds
dt:
	de = fH
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if de == 27861964 {
		goto dy
	}
	fI = *(*int32)(unsafe.Add(a, uint32(de+52)))
	if fI != 0 {
		de = fI
		goto dD
	}
	goto du
dv:
	m.StepsLeft = b - 1
	Fn5076(m, bl, 27861964)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == 1 {
		fN = bk
		fO = bl
		fP = 0
		goto z
	}
	goto dw
dx:
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	fK = D + 20
	if bk&1 != 0 {
		goto dE
	}
	mP = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = mP
dF:
	mQ = *(*int32)(unsafe.Add(a, uint32(fL)))
	m.StepsLeft = b - 1
	mR = Fn7976(m, mQ, db, dc)
	a = m.M
	b = m.StepsLeft
	fQ = D
	goto y
dE:
	fL = fK
	goto dF
dA:
	m.StepsLeft = b - 1
	Fn5077(m, D, 25217163)
	a = m.M
	b = m.StepsLeft
	fM = 1
	mT = m.G1
	if mT == fM {
		fN = bm
		fO = bn
		fP = fM
		goto z
	}
	goto dB
dC:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bo = m6
	goto aP
aQ:
	df = 0
	m8 = m.G1
	if m8 == 2 {
		goto dG
	}
	bq = Y
	aE = bo
	fS = df
	dg = df
dH:
	nh = m.G1
	if nh == 2 {
		goto dI
	}
	dh = df
dJ:
	no = m.G1
	if no == 0 {
		goto dK
	}
	p = fS
dL:
	nq = m.G1
	fU = 0
	if base.B2i32(nq == fU)|base.B2i32(dh == fU) != 0 {
		goto dM
	}
	di = dg
dN:
	nt = m.G1
	if nt == 0 {
		goto dO
	}
	dk = bq
	br = aE
dP:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(dh == 1) != 0 {
		goto dQ
	}
	f0 = br
dR:
	nD = m.G1
	if nD == 0 {
		goto dS
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	nN = m.G1
	if nN == 1 {
		e = Y
		f = y
		g = bo
		h = s
		i = B
		j = n
		k = q
		l = 10
		goto a
	}
	r = f5
	goto aR
dG:
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb - 16
	nc = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(nc)))
	nd = *(*int32)(unsafe.Add(a, uint32(bp)))
	ne = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	nf = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ng = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	bq = nd
	aE = ng
	fS = ne
	dg = nf
	goto dH
B:
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = f4
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 4
	nJ = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = f1
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = f2
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = f3
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM + 16
	f5 = 0
	goto A
dI:
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk - 4
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	dh = nn
	goto dJ
dK:
	np = m.G0
	fT = np - 96
	m.G0 = fT
	p = fT
	goto dL
dM:
	m.StepsLeft = b - 1
	nr = Fn9043(m, aE)
	a = m.M
	b = m.StepsLeft
	ns = m.G1
	if ns == 1 {
		f1 = bq
		f2 = aE
		f3 = dg
		f4 = 0
		goto B
	}
	di = nr
	goto dN
dO:
	fV = 0
	base.MemoryFill(m, p+4, fV, int32(72))
	m.StepsLeft = b - 1
	nu = Fn12339(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	nv = Fn12338(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	nw = Fn12342(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	nx = Fn12341(m)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(p)+60)) = -9223372036854775800
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = 30
	fW = -1
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = fW
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = fW
	ny = *(*int32)(unsafe.Add(a, _consts[79]))
	nz = *(*int32)(unsafe.Add(a, uint32(ny+540)))
	if nu != nv {
		goto dT
	}
	dj = fV
dU:
	if nw == nx {
		goto dV
	}
	fX = dj | 2048
dW:
	*(*uint16)(unsafe.Add(a, uint32(p)+72)) = uint16(fX)
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = nz
	*(*int32)(unsafe.Add(a, uint32(p)+92)) = di
	*(*int32)(unsafe.Add(a, uint32(p)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+80)) = aE
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = bq
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = p + 4
	fY = p + 76
	dk = fY
	br = fY
	goto dP
dT:
	dj = 1024
	goto dU
dV:
	fX = dj
	goto dW
dQ:
	m.StepsLeft = b - 1
	nB = Fn5254(m, 4275, dk, 4276, br)
	a = m.M
	b = m.StepsLeft
	fZ = 1
	nC = m.G1
	if nC == fZ {
		f1 = dk
		f2 = br
		f3 = di
		f4 = fZ
		goto B
	}
	f0 = nB
	goto dR
dS:
	m.G0 = p + 96
	f5 = f0
	goto A
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	f6 = 2
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	aF = base.B2i32(nP&f6 == 0)
	O = f6
	goto aT
aU:
	if aF != 0 {
		aK = aF
		aL = s
		aM = q
		goto e
	}
	nR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	G = nR
	goto aV
aW:
	bt = 0
	nT = m.G1
	if nT == 2 {
		goto dX
	}
	t = r
	f7 = bt
	ab = bt
	f8 = bt
dY:
	n2 = m.G1
	if n2 == 2 {
		goto dZ
	}
	dl = bt
d0:
	n9 = m.G1
	if n9 == 0 {
		goto d1
	}
	ac = f7
	P = f8
d2:
	oa = m.G1
	if oa == 0 {
		goto d3
	}
	dm = ac
	aG = ab
	aH = P
d4:
	oc = m.G1
	if oc == 0 {
		goto d5
	}
	do = dm
d6:
	od = m.G1
	gb = 0
	if base.B2i32(od == gb)|base.B2i32(dl == gb) != 0 {
		goto d7
	}
d8:
	of = m.G1
	if of == 0 {
		goto d9
	}
	gc = do
ea:
	og = m.G1
	if og == 0 {
		goto eb
	}
	ge = t
	gf = gc
ec:
	dq = ge
	bw = gf
	dr = aG
	ds = aH
C:
	oi = m.G1
	if oi == 0 {
		goto ed
	}
	aI = dq
	bx = bw
	by = dr
	bz = ds
i:
	oj = m.G1
	if base.B2i32(oj == 0)|base.B2i32(dl == 1) != 0 {
		goto ee
	}
ef:
	ol = m.G1
	if ol == 0 {
		goto eg
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ov = m.G1
	if ov == 1 {
		e = r
		f = y
		g = aF
		h = s
		i = O
		j = n
		k = G
		l = 11
		goto a
	}
	dt = gm
	goto aX
dX:
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW - 16
	nX = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(nX)))
	nY = *(*int32)(unsafe.Add(a, uint32(bu)))
	nZ = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	n0 = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	n1 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	t = nY
	f7 = nZ
	ab = n1
	f8 = n0
	goto dY
E:
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(on))) = gl
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq + 4
	or = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = gh
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = gi
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = gk
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = gj
	os = m.G2
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(os))) = ou + 16
	gm = 0
	goto D
dZ:
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 - 4
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	dl = n8
	goto d0
d1:
	ac = 0
	P = base.B2i32(t == 2)
	goto d2
d3:
	if P != 0 {
		dq = t
		bw = ac
		dr = ab
		ds = P
		goto C
	}
	if t == 0 {
		aI = t
		bx = ac
		by = ab
		bz = P
		goto i
	}
	if t&3 != 0 {
		aI = t
		bx = ac
		by = ab
		bz = P
		goto i
	}
	ob = *(*int32)(unsafe.Add(a, uint32(t)))
	if ob&31 != 12 {
		aI = t
		bx = ac
		by = ab
		bz = P
		goto i
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(t+16)))
	ga = f9 & -2
	dm = ga
	aG = f9
	aH = ga
	goto d4
d5:
	bv = dm
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bv == 27862028 {
		gc = bv
		goto ea
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bv+52)))
	if dn != 0 {
		bv = dn
		goto eh
	}
	do = dn
	goto d6
d7:
	m.StepsLeft = b - 1
	Fn5076(m, aH, 27862028)
	a = m.M
	b = m.StepsLeft
	oe = m.G1
	if oe == 1 {
		gh = t
		gi = do
		gj = aG
		gk = aH
		gl = 0
		goto E
	}
	goto d8
d9:
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	gd = t + 20
	dp = aG & 1
	if dp != 0 {
		dq = dp
		bw = gd
		dr = aG
		ds = aH
		goto C
	}
	oh = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = dp
	gf = oh
	goto ec
ed:
	gm = bw
	goto D
ee:
	m.StepsLeft = b - 1
	Fn5077(m, aI, 25306208)
	a = m.M
	b = m.StepsLeft
	gg = 1
	ok = m.G1
	if ok == gg {
		gh = aI
		gi = bx
		gj = by
		gk = bz
		gl = gg
		goto E
	}
	goto ef
eg:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	bB = *(*int32)(unsafe.Add(a, uint32(dt+16)))
	ox = *(*int32)(unsafe.Add(a, _consts[79]))
	bC = *(*int32)(unsafe.Add(a, uint32(ox+560)))
	if bB < 0 {
		aK = bB
		aL = bC
		aM = G
		goto e
	}
	if bC&-3 == 0 {
		aK = bB
		aL = bC
		aM = G
		goto e
	}
	oy = *(*int32)(unsafe.Add(a, _consts[79]))
	oz = *(*int32)(unsafe.Add(a, uint32(oy+572)))
	if oz&8 != 0 {
		goto ei
	}
	gn = bB
ej:
	bD = gn
	aJ = bC
	goto aZ
ei:
	gn = 0
	goto ej
a0:
	m.StepsLeft = b - 1
	oB = Fn10287(m, bD)
	a = m.M
	b = m.StepsLeft
	oC = m.G1
	if oC == 1 {
		e = r
		f = y
		g = bD
		h = aJ
		i = O
		j = n
		k = G
		l = 12
		goto a
	}
	bE = oB
	goto a1
a2:
	m.StepsLeft = b - 1
	oE = Fn5990(m, aJ, G, bE)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == 1 {
		e = r
		f = y
		g = bE
		h = aJ
		i = O
		j = n
		k = G
		l = 13
		goto a
	}
	gp = oE
	goto a3
a4:
	bF = 0
	oH = m.G1
	if oH == 2 {
		goto ek
	}
	u = r
	gq = bF
	ad = bF
	gr = bF
el:
	oQ = m.G1
	if oQ == 2 {
		goto em
	}
	du = bF
en:
	oX = m.G1
	if oX == 0 {
		goto eo
	}
	ae = gq
	Q = gr
ep:
	oY = m.G1
	if oY == 0 {
		goto eq
	}
	dv = ae
	aN = ad
	aO = Q
er:
	o0 = m.G1
	if o0 == 0 {
		goto es
	}
	dx = dv
et:
	o1 = m.G1
	gu = 0
	if base.B2i32(o1 == gu)|base.B2i32(du == gu) != 0 {
		goto eu
	}
ev:
	o3 = m.G1
	if o3 == 0 {
		goto ew
	}
	gv = dx
ex:
	o4 = m.G1
	if o4 == 0 {
		goto ey
	}
	gx = u
	gy = gv
ez:
	dz = gx
	bI = gy
	dA = aN
	dB = aO
F:
	o6 = m.G1
	if o6 == 0 {
		goto eA
	}
	aP = dz
	bJ = bI
	bK = dA
	bL = dB
j:
	o7 = m.G1
	if base.B2i32(o7 == 0)|base.B2i32(du == 1) != 0 {
		goto eB
	}
eC:
	o9 = m.G1
	if o9 == 0 {
		goto eD
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	pj = m.G1
	if pj == 1 {
		e = r
		f = y
		g = aK
		h = aL
		i = O
		j = n
		k = aM
		l = 14
		goto a
	}
	z = gF
	goto a5
ek:
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK - 16
	oL = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(oL)))
	oM = *(*int32)(unsafe.Add(a, uint32(bG)))
	oN = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	oO = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	oP = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	u = oM
	gq = oN
	ad = oP
	gr = oO
	goto el
H:
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = gE
	pc = m.G2
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pe + 4
	pf = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = gA
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = gB
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = gD
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = gC
	pg = m.G2
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = pi + 16
	gF = 0
	goto G
em:
	oR = m.G2
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = oT - 4
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	du = oW
	goto en
eo:
	ae = 0
	Q = base.B2i32(u == 2)
	goto ep
eq:
	if Q != 0 {
		dz = u
		bI = ae
		dA = ad
		dB = Q
		goto F
	}
	if u == 0 {
		aP = u
		bJ = ae
		bK = ad
		bL = Q
		goto j
	}
	if u&3 != 0 {
		aP = u
		bJ = ae
		bK = ad
		bL = Q
		goto j
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if oZ&31 != 12 {
		aP = u
		bJ = ae
		bK = ad
		bL = Q
		goto j
	}
	gs = *(*int32)(unsafe.Add(a, uint32(u+16)))
	gt = gs & -2
	dv = gt
	aN = gs
	aO = gt
	goto er
es:
	bH = dv
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bH == 27862028 {
		gv = bH
		goto ex
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bH+52)))
	if dw != 0 {
		bH = dw
		goto eE
	}
	dx = dw
	goto et
eu:
	m.StepsLeft = b - 1
	Fn5076(m, aO, 27862028)
	a = m.M
	b = m.StepsLeft
	o2 = m.G1
	if o2 == 1 {
		gA = u
		gB = dx
		gC = aN
		gD = aO
		gE = 0
		goto H
	}
	goto ev
ew:
	base.Wasm_trap_unreachable()
	for {
	}
ey:
	gw = u + 20
	dy = aN & 1
	if dy != 0 {
		dz = dy
		bI = gw
		dA = aN
		dB = aO
		goto F
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = dy
	gy = o5
	goto ez
eA:
	gF = bI
	goto G
eB:
	m.StepsLeft = b - 1
	Fn5077(m, aP, 25306208)
	a = m.M
	b = m.StepsLeft
	gz = 1
	o8 = m.G1
	if o8 == gz {
		gA = aP
		gB = bJ
		gC = bK
		gD = bL
		gE = gz
		goto H
	}
	goto eC
eD:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	gG = z + 8
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	if gH == 0 {
		goto eF
	}
	gJ = O
eG:
	af = gG
	ag = gJ
	ah = gH
	goto a7
eF:
	gI = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = gI
	pl = *(*int32)(unsafe.Add(a, uint32(gI+76)))
	gJ = pl
	goto eG
a8:
	bN = 0
	pn = m.G1
	if pn == 2 {
		goto eH
	}
	bP = y
	dC = bN
	gK = bN
	dD = bN
eI:
	pw = m.G1
	if pw == 2 {
		goto eJ
	}
	dE = bN
eK:
	pD = m.G1
	if pD == 0 {
		goto eL
	}
	bQ = gK
eM:
	pF = m.G1
	gM = 0
	if base.B2i32(pF == gM)|base.B2i32(dE == gM) != 0 {
		goto eN
	}
	bR = bP
eO:
	pI = m.G1
	if pI != 0 {
		goto eP
	}
	dF = base.B2i32(bR == 0)
eQ:
	pJ = m.G1
	if pJ == 0 {
		goto eR
	}
	dH = bR
	dI = dF
	dJ = dD
eS:
	pM = m.G1
	if base.B2i32(pM == 0)|base.B2i32(dE == 1) != 0 {
		goto eT
	}
eU:
	pP = m.G1
	if pP == 0 {
		goto eV
	}
k:
	pQ = m.G1
	if pQ == 0 {
		goto eW
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	p0 = m.G1
	if p0 == 1 {
		e = r
		f = y
		g = z
		h = af
		i = ag
		j = n
		k = ah
		l = 15
		goto a
	}
	gT = gS
	goto a9
eH:
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq - 16
	pr = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(pr)))
	ps = *(*int32)(unsafe.Add(a, uint32(bO)))
	pt = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	pu = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	pv = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	bP = ps
	dC = pv
	gK = pt
	dD = pu
	goto eI
J:
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = gR
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV + 4
	pW = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = gO
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = gP
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = gQ
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ + 16
	gS = 0
	goto I
eJ:
	px = m.G2
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(px))) = pz - 4
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	dE = pC
	goto eK
eL:
	pE = m.G0
	gL = pE - 16
	m.G0 = gL
	bQ = gL
	goto eM
eN:
	m.StepsLeft = b - 1
	pG = Fn6308(m, bP)
	a = m.M
	b = m.StepsLeft
	pH = m.G1
	if pH == 1 {
		gO = bP
		gP = dC
		gQ = dD
		gR = 0
		goto J
	}
	bR = pG
	goto eO
eP:
	dF = dC
	goto eQ
eR:
	if dF != 0 {
		goto k
	}
	dG = bR + 16
	pK = *(*int32)(unsafe.Add(a, uint32(dG)))
	if pK == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn8188(m)
	a = m.M
	b = m.StepsLeft
	pL = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = dG
	dI = pL
	dJ = bQ + 12
	goto eS
eT:
	m.StepsLeft = b - 1
	pN = Fn8191(m, dI, dJ, 0)
	a = m.M
	b = m.StepsLeft
	gN = 1
	pO = m.G1
	if pO == gN {
		gO = dH
		gP = dI
		gQ = dJ
		gR = gN
		goto J
	}
	goto eU
eV:
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	goto k
eW:
	m.G0 = bQ + 16
	gS = 2
	goto I
ba:
	gU = *(*int32)(unsafe.Add(a, uint32(af)))
	gV = base.B2i32(gU == 0)
	if gU == 0 {
		hC = r
		hD = gV
		em = z
		hE = af
		en = ag
		hF = n
		hG = ah
		goto bA
	}
	dK = gV
	goto bb
bc:
	gW = 0
	p3 = m.G1
	if p3 == 2 {
		goto eX
	}
	bT = 25331195
	R = 6
	gX = gW
eY:
	qb = m.G1
	if qb == 2 {
		goto eZ
	}
	bU = gW
e0:
	qi = m.G1
	if qi == 0 {
		goto e1
	}
	v = gX
e2:
	qk = m.G1
	if qk == 0 {
		goto e3
	}
	dN = bT
e4:
	ql = m.G1
	gZ = 0
	if base.B2i32(ql == gZ)|base.B2i32(bU == gZ) != 0 {
		goto e5
	}
e6:
	qn = m.G1
	if qn == 0 {
		goto e7
	}
	bV = dN
K:
	qo = m.G1
	if qo == 0 {
		goto e8
	}
	bW = bV
e9:
	qr = m.G1
	if base.B2i32(qr == 0)|base.B2i32(bU == 1) != 0 {
		goto fa
	}
	dO = bW
fb:
	qu = m.G1
	if qu == 0 {
		goto fc
	}
	bX = dO
	dP = R
fd:
	qv = m.G1
	if base.B2i32(qv == 0)|base.B2i32(bU == 2) != 0 {
		goto fe
	}
	g1 = bX
ff:
	qy = m.G1
	if qy == 0 {
		goto fg
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	qI = m.G1
	if qI == 1 {
		e = r
		f = dK
		g = z
		h = af
		i = ag
		j = n
		k = ah
		l = 16
		goto a
	}
	S = g2
	goto bd
eX:
	p4 = m.G2
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p6 - 12
	p7 = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(p7)))
	p8 = *(*int32)(unsafe.Add(a, uint32(dL)))
	p9 = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	qa = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	bT = p8
	R = qa
	gX = p9
	goto eY
l:
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = dS
	qB = m.G2
	qC = m.G2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = qD + 4
	qE = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dQ
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = dR
	*(*int32)(unsafe.Add(a, uint32(dT)+8)) = v
	qF = m.G2
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(qF))) = qH + 12
	g2 = 0
	goto L
eZ:
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe - 4
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	bU = qh
	goto e0
e1:
	qj = m.G0
	dM = qj - 32
	m.G0 = dM
	*(*int32)(unsafe.Add(a, uint32(dM)+12)) = 1610612736
	v = dM
	goto e2
e3:
	if bT != 0 {
		bV = bT
		goto K
	}
	gY = 25404065
	if R == 0 {
		bV = gY
		goto K
	}
	dN = gY
	goto e4
e5:
	m.StepsLeft = b - 1
	Fn5072(m, 25298818, 755, 25209256, 25342255)
	a = m.M
	b = m.StepsLeft
	qm = m.G1
	if qm == 1 {
		dQ = dN
		dR = R
		dS = 0
		goto l
	}
	goto e6
e7:
	base.Wasm_trap_unreachable()
	for {
	}
e8:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = bV
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = R
	qp = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = qp
	qq = 0
	*(*uint16)(unsafe.Add(a, uint32(v)+30)) = uint16(qq)
	bW = v + 4
	goto e9
fa:
	m.StepsLeft = b - 1
	qs = Fn9477(m, bW)
	a = m.M
	b = m.StepsLeft
	g0 = 1
	qt = m.G1
	if qt == g0 {
		dQ = bW
		dR = R
		dS = g0
		goto l
	}
	dO = qs
	goto fb
fc:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = dO
	bX = v + 4
	dP = v + 30
	goto fd
fe:
	m.StepsLeft = b - 1
	qw = Fn9451(m, 28507696, bX, dP)
	a = m.M
	b = m.StepsLeft
	qx = m.G1
	if qx == 1 {
		dQ = bX
		dR = dP
		dS = 2
		goto l
	}
	g1 = qw
	goto ff
fg:
	m.G0 = v + 32
	g2 = g1
	goto L
be:
	qK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	H = qK
	goto bf
bg:
	g3 = 2
	g4 = 0
	qM = m.G1
	if qM == g3 {
		goto fh
	}
	bZ = g3
	b0 = H
	b1 = 1
	dU = g4
fi:
	qV = m.G1
	if qV == 2 {
		goto fj
	}
	dV = g4
fk:
	q2 = m.G1
	g5 = 0
	if base.B2i32(q2 == g5)|base.B2i32(dV == g5) != 0 {
		goto fl
	}
	dW = dU
fm:
	if b1 != 0 {
		goto fn
	}
	g6 = 1
fo:
	q5 = m.G1
	if q5 != 0 {
		goto fp
	}
	dX = g6
fq:
	q6 = m.G1
	if base.B2i32(q6 == 0)|base.B2i32(dV == 1) != 0 {
		goto fr
	}
	g8 = bZ
fs:
	q9 = m.G1
	if q9 == 0 {
		goto ft
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	rj = m.G1
	if rj == 1 {
		e = r
		f = H
		g = z
		h = S
		i = ag
		j = n
		k = ah
		l = 17
		goto a
	}
	ai = hc
	goto bh
fh:
	qN = m.G2
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = qP - 16
	qQ = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(qQ)))
	qR = *(*int32)(unsafe.Add(a, uint32(bY)))
	qS = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	qT = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	qU = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	bZ = qR
	b0 = qU
	b1 = qS
	dU = qT
	goto fi
N:
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(rb))) = hb
	rc = m.G2
	rd = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(rc))) = re + 4
	rf = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = g9
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = ha
	rg = m.G2
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(rg))) = ri + 16
	hc = 0
	goto M
fj:
	qW = m.G2
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qY - 4
	qZ = m.G2
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	dV = q1
	goto fk
fl:
	m.StepsLeft = b - 1
	q3 = Fn4563(m, b0)
	a = m.M
	b = m.StepsLeft
	q4 = m.G1
	if q4 == 1 {
		g9 = b1
		ha = dU
		hb = 0
		goto N
	}
	dW = q3
	goto fm
fn:
	g6 = 2
	goto fo
fp:
	dX = b1
	goto fq
fr:
	m.StepsLeft = b - 1
	q7 = Fn5425(m, bZ, b0, dW, dX)
	a = m.M
	b = m.StepsLeft
	g7 = 1
	q8 = m.G1
	if q8 == g7 {
		g9 = dX
		ha = dW
		hb = g7
		goto N
	}
	g8 = q7
	goto fs
ft:
	hc = g8
	goto M
bi:
	aj = ah
	goto bj
bk:
	hd = 1
	dY = 0
	m.StepsLeft = b - 1
	rm = Fn7089(m, r, S, H, ai, hd, dY, dY, dY, aj, 2)
	a = m.M
	b = m.StepsLeft
	rn = m.G1
	if rn == hd {
		e = r
		f = H
		g = z
		h = S
		i = ai
		j = n
		k = aj
		l = 18
		goto a
	}
	b3 = rm
	goto bl
bm:
	dZ = 0
	rp = m.G1
	if rp == 2 {
		goto fu
	}
	I = b3
	he = dZ
	d1 = dZ
fv:
	rx = m.G1
	if rx == 2 {
		goto fw
	}
	aQ = dZ
fx:
	rE = m.G1
	if rE == 0 {
		goto fy
	}
	b4 = he
fz:
	rG = m.G1
	hf = 0
	if base.B2i32(rG == hf)|base.B2i32(aQ == hf) != 0 {
		goto fA
	}
	w = b4
fB:
	rJ = m.G1
	if rJ == 0 {
		goto fC
	}
	aR = d1
fD:
	rM = m.G1
	if rM == 0 {
		goto fE
	}
fF:
	rN = m.G1
	if base.B2i32(rN == 0)|base.B2i32(aQ == 1) != 0 {
		goto fG
	}
m:
	rP = m.G1
	if rP != 0 {
		goto fH
	}
	b5 = base.B2i32(w == 0)
fI:
	rQ = m.G1
	if rQ == 0 {
		goto fJ
	}
fK:
	rS = m.G1
	if base.B2i32(rS == 0)|base.B2i32(aQ == 2) != 0 {
		goto fL
	}
c:
	rU = m.G1
	if base.B2i32(rU == 0)|base.B2i32(aQ == 3) != 0 {
		goto fM
	}
fN:
	rX = m.G1
	if rX == 0 {
		goto fO
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	r7 = m.G1
	if r7 == 1 {
		e = b3
		f = H
		g = z
		h = S
		i = ai
		j = n
		k = aj
		l = 19
		goto a
	}
	d3 = hj
	goto bn
fu:
	rq = m.G2
	rr = m.G2
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(rq))) = rs - 12
	rt = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(rt)))
	ru = *(*int32)(unsafe.Add(a, uint32(d0)))
	rv = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	rw = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	I = ru
	he = rw
	d1 = rv
	goto fv
d:
	rY = m.G2
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(rZ))) = b9
	r0 = m.G2
	r1 = m.G2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = r2 + 4
	r3 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = b6
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(d2)+8)) = b8
	r4 = m.G2
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r4))) = r6 + 12
	hj = 0
	goto O
fw:
	ry = m.G2
	rz = m.G2
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	*(*int32)(unsafe.Add(a, uint32(ry))) = rA - 4
	rB = m.G2
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	aQ = rD
	goto fx
fy:
	rF = *(*int32)(unsafe.Add(a, _consts[94]))
	b4 = rF
	goto fz
fA:
	m.StepsLeft = b - 1
	rH = Fn5612(m, b4, 4, 27756804)
	a = m.M
	b = m.StepsLeft
	rI = m.G1
	if rI == 1 {
		b6 = I
		b7 = b4
		b8 = d1
		b9 = 0
		goto d
	}
	w = rH
	goto fB
fC:
	hg = w + 20
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if rK&1 != 0 {
		goto fP
	}
	rL = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = rL
fQ:
	*(*int32)(unsafe.Add(a, uint32(hh))) = I
	aR = base.B2i32(I == 0)
	goto fD
fP:
	hh = hg
	goto fQ
fE:
	if aR != 0 {
		goto m
	}
	if I&3 != 0 {
		goto m
	}
	goto fF
fG:
	m.StepsLeft = b - 1
	Fn5606(m, w, I)
	a = m.M
	b = m.StepsLeft
	hi = 1
	rO = m.G1
	if rO == hi {
		b6 = I
		b7 = w
		b8 = aR
		b9 = hi
		goto d
	}
	goto m
fH:
	b5 = I
	goto fI
fJ:
	if b5 != 0 {
		goto c
	}
	if w&3 != 0 {
		goto c
	}
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if rR&8 != 0 {
		goto c
	}
	goto fK
fL:
	m.StepsLeft = b - 1
	Fn10560(m, w)
	a = m.M
	b = m.StepsLeft
	rT = m.G1
	if rT == 1 {
		b6 = b5
		b7 = w
		b8 = aR
		b9 = 2
		goto d
	}
	goto c
fM:
	m.StepsLeft = b - 1
	rV = Fn8317(m, w)
	a = m.M
	b = m.StepsLeft
	rW = m.G1
	if rW == 1 {
		b6 = b5
		b7 = w
		b8 = aR
		b9 = 3
		goto d
	}
	goto fN
fO:
	hj = w
	goto O
bo:
	m.StepsLeft = b - 1
	Fn7372(m, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 20
	goto bp
bq:
	ca = 0
	sa = m.G1
	if sa == 2 {
		goto fR
	}
	ak = n
	hk = ca
	hl = ca
fS:
	si = m.G1
	if si == 2 {
		goto fT
	}
	hm = ca
fU:
	sp = m.G1
	if sp == 0 {
		goto fV
	}
	d5 = hk
	d6 = hl
	ho = ca
fW:
	st = m.G1
	if st == 0 {
		goto fX
	}
	d7 = ak
fY:
	sv = m.G1
	hp = 0
	if base.B2i32(sv == hp)|base.B2i32(hm == hp) != 0 {
		goto fZ
	}
P:
	sy = m.G1
	if sy == 0 {
		goto f0
	}
Q:
	sI = m.G1
	if sI == 1 {
		e = d3
		f = H
		g = z
		h = S
		i = ai
		j = n
		k = aj
		l = 20
		goto a
	}
	goto br
fR:
	sb = m.G2
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sb))) = sd - 12
	se = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(se)))
	sf = *(*int32)(unsafe.Add(a, uint32(d4)))
	sg = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	sh = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	ak = sf
	hk = sh
	hl = sg
	goto fS
f1:
	sz = m.G2
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(sA))) = hq
	sB = m.G2
	sC = m.G2
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	*(*int32)(unsafe.Add(a, uint32(sB))) = sD + 4
	sE = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = d7
	*(*int32)(unsafe.Add(a, uint32(d8)+4)) = d6
	*(*int32)(unsafe.Add(a, uint32(d8)+8)) = d5
	sF = m.G2
	sG = m.G2
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(sF))) = sH + 12
	goto Q
fT:
	sj = m.G2
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = sl - 4
	sm = m.G2
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	hm = so
	goto fU
fV:
	sq = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	sr = *(*int32)(unsafe.Add(a, uint32(ak+20)))
	hn = ak + 8
	ss = *(*int32)(unsafe.Add(a, uint32(hn)))
	d5 = ss
	d6 = hn
	ho = base.B2i32(sq&(sr^-1) == 0)
	goto fW
fX:
	if ho != 0 {
		goto P
	}
	su = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	d7 = su
	goto fY
fZ:
	hq = 0
	m.StepsLeft = b - 1
	sw = Fn10030(m, d7, hq)
	a = m.M
	b = m.StepsLeft
	sx = m.G1
	if sx == 1 {
		goto f1
	}
	goto P
f0:
	*(*int32)(unsafe.Add(a, uint32(d6))) = d5 + 28
	goto Q
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 8
	goto bt
bv:
	m.G0 = c + 32
	m.StepsLeft = b
	return d9
bx:
	hx = 2
	sM = m.G1
	if sM == hx {
		goto f2
	}
	cc = cb
	eh = 1
	ei = hx
f3:
	sU = m.G1
	if sU == 2 {
		goto f4
	}
	ej = 0
f5:
	s1 = m.G1
	hy = 0
	if base.B2i32(s1 == hy)|base.B2i32(ej == hy) != 0 {
		goto f6
	}
	ek = cc
f7:
	s4 = m.G1
	if base.B2i32(s4 == 0)|base.B2i32(ej == 1) != 0 {
		goto f8
	}
f9:
	s6 = m.G1
	if s6 == 0 {
		goto ga
	}
gb:
	tg = m.G1
	if tg == 1 {
		e = cb
		f = ea
		g = eb
		h = ec
		i = ed
		j = ee
		k = ef
		l = 21
		goto a
	}
	goto by
f2:
	sN = m.G2
	sO = m.G2
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	*(*int32)(unsafe.Add(a, uint32(sN))) = sP - 12
	sQ = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(sQ)))
	sR = *(*int32)(unsafe.Add(a, uint32(eg)))
	sS = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	sT = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	cc = sR
	eh = sS
	ei = sT
	goto f3
R:
	s7 = m.G2
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	*(*int32)(unsafe.Add(a, uint32(s8))) = hB
	s9 = m.G2
	ta = m.G2
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(s9))) = tb + 4
	tc = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(el))) = hA
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = eh
	*(*int32)(unsafe.Add(a, uint32(el)+8)) = ei
	td = m.G2
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	*(*int32)(unsafe.Add(a, uint32(td))) = tf + 12
	goto gb
f4:
	sV = m.G2
	sW = m.G2
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	*(*int32)(unsafe.Add(a, uint32(sV))) = sX - 4
	sY = m.G2
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	ej = s0
	goto f5
f6:
	m.StepsLeft = b - 1
	s2 = Fn10800(m, cc, eh, ei)
	a = m.M
	b = m.StepsLeft
	s3 = m.G1
	if s3 == 1 {
		hA = cc
		hB = 0
		goto R
	}
	ek = s2
	goto f7
f8:
	m.StepsLeft = b - 1
	Fn5210(m, ek)
	a = m.M
	b = m.StepsLeft
	hz = 1
	s5 = m.G1
	if s5 == hz {
		hA = ek
		hB = hz
		goto R
	}
	goto f9
ga:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	m.StepsLeft = b - 1
	Fn7372(m, em)
	a = m.M
	b = m.StepsLeft
	goto bC
bD:
	tk = m.G1
	if tk == 2 {
		goto gc
	}
	eo = en
gd:
	tr = m.G1
	ts = m.G1
	if ts == 2 {
		goto ge
	}
	hH = 0
gf:
	if base.B2i32(tr == 0)|base.B2i32(hH == 0) != 0 {
		goto gg
	}
gh:
	tA = m.G1
	if tA == 0 {
		goto gi
	}
gj:
	tL = m.G1
	if tL == 1 {
		e = hC
		f = hD
		g = em
		h = hE
		i = en
		j = hF
		k = hG
		l = 22
		goto a
	}
	goto bE
gc:
	tl = m.G2
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	*(*int32)(unsafe.Add(a, uint32(tl))) = tn - 4
	to = m.G2
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	eo = tq
	goto gd
gk:
	tB = m.G2
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	*(*int32)(unsafe.Add(a, uint32(tC))) = 0
	tD = m.G2
	tE = m.G2
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	hI = 4
	*(*int32)(unsafe.Add(a, uint32(tD))) = tF + hI
	tG = m.G2
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	*(*int32)(unsafe.Add(a, uint32(tH))) = eo
	tI = m.G2
	tJ = m.G2
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	*(*int32)(unsafe.Add(a, uint32(tI))) = tK + hI
	goto gj
ge:
	tt = m.G2
	tu = m.G2
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	*(*int32)(unsafe.Add(a, uint32(tt))) = tv - 4
	tw = m.G2
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	hH = ty
	goto gf
gg:
	m.StepsLeft = b - 1
	Fn5234(m, eo, 6, 10)
	a = m.M
	b = m.StepsLeft
	tz = m.G1
	if tz == 1 {
		goto gk
	}
	goto gh
gi:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7470(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bc, dn, do, dp, dq, dr, al, ds, dt, du, dv, E, c, bR, v, dw int32
	var dx, dy, dz, dA, dB, dC, h, dD, F, dE, G, dF, bS, dG, bT, dH int32
	var dI, bU, dJ, H, dK, bV, dL, I, bW, dM, bd, dN, dO, dP, dQ, dR int32
	var be, dS, dT, dU, J, bX, bY, dV, dW, dX, dY, dZ, d0, d1, bZ, d2 int32
	var b0, d3, am, an, d4, b1, bf, d5, d6, j, d7, bg, b2, d8, b3, b4 int32
	var d9, ea, eb, ec, ed, ee, bh, ef, eg, eh, b5, b6, ei, ao, ej, bi int32
	var ek, el, em, en, eo, ap, ep, eq, er, es, bj, aq, b7, K, et, eu int32
	var ev, ew, ex, ey, ez, w, eA, b8, eB, ar, b9, k, d, ca, eC, as int32
	var eD, cb, cc, cd, at, eE, ce, cf, eF, eG, au, eH, eI, cg, eJ, bk int32
	var eK, x, L, eL, eM, eN, N, eO, ch, ci, av, aw, cj, eP, ck, bl int32
	var cl, cm, ax, ay, az, eQ, eR, eS, aA, eT, eU, eV, cn, eW, O, P int32
	var Q, R, S, eX, eY, eZ, e0, e1, e2, aB, e3, e4, e5, bm, e6, bn int32
	var e7, g, e8, aC, co, cp, i, bo, e9, cq, aD, fa, bp, fb, fc, fd int32
	var fe, ff, bq, fg, fh, fi, T, cr, cs, fj, fk, fl, fm, fn, fo, fp int32
	var ct, fq, cu, fr, aE, aF, fs, cv, br, ft, fu, l, fv, bs, cw, fw int32
	var cx, cy, fx, fy, fz, fA, fB, fC, bt, fD, fE, fF, cz, fG, aG, fH int32
	var bu, fI, fJ, fK, fL, fM, aH, fN, fO, fP, fQ, bv, aI, cA, U, fR int32
	var fS, fT, fU, fV, fW, fX, y, fY, cB, fZ, aJ, cC, n, e, cD, f0 int32
	var aK, f1, cE, cF, cG, aL, f2, cH, cI, f3, f4, aM, f5, f6, cJ, f7 int32
	var bw, f8, z, V, f9, ga, gb, W, gc, cK, cL, aN, aO, cM, gd, cN int32
	var bx, cO, cP, aP, aQ, aR, ge, gf, gg, aS, gh, gi, gj, cQ, gk, X int32
	var Y, Z, aa, ab, gl, gm, gn, gp, gq, gr, aT, gs, gt, gu, by, gv int32
	var bz, gw, bA, bB, gx, bC, cR, cS, cT, aU, bD, gy, bE, gz, gA, gB int32
	var gC, gD, bF, gE, gF, gG, ac, cU, cV, gH, gI, gJ, gK, gL, gM, gN int32
	var cW, gO, cX, gP, aV, aW, gQ, cY, bG, gR, gS, o, gT, bH, cZ, gU int32
	var c0, c1, gV, gW, gX, gY, gZ, g0, bI, g1, g2, g3, c2, g4, bJ, g5 int32
	var A, bK, c3, c4, g6, B, bL, g7, g8, g9, bM, ha, hb, hc, hd, he int32
	var aX, hf, hg, hh, hi, bN, aY, c5, ad, hj, hk, hl, hm, hn, ho, hp int32
	var C, hq, c6, hr, aZ, c7, p, f, c8, hs, a0, ht, c9, da, db, a1 int32
	var hu, dc, dd, hv, hw, a2, hx, hy, de, hz, bO, hA, D, ae, hB, hC int32
	var hD, af, hE, df, dg, a3, a4, dh, hF, di, bP, dj, dk, a5, a6, a7 int32
	var hG, hH, hI, a8, hJ, hK, hL, dl, hM, ag, ah, ai, aj, ak, hN, hO int32
	var hP, hQ, hR, hS, a9, hT, hU, hV, bQ, hW, dm, ba, hX, q, r, s int32
	var t, u, hY, hZ, h0, h1, h2, h3, bb, h4, h5, h6 int32
	bc = 0
	dn = m.G1
	if dn == 2 {
		goto o
	}
	E = l0
	c = l1
	bR = bc
	v = bc
p:
	dw = m.G1
	if dw == 2 {
		goto q
	}
	h = bc
r:
	dD = m.G1
	if dD != 0 {
		goto s
	}
	F = base.B2i32(E&1 == 0)
t:
	dE = m.G1
	if dE == 0 {
		goto u
	}
	G = E
v:
	dF = m.G1
	if G != 0 {
		goto w
	}
	bS = 1
x:
	if bS != 0 {
		goto y
	}
	H = G
z:
	dK = m.G1
	bV = 1
	dL = m.G1
	if dL != 0 {
		goto A
	}
	I = c & bV
B:
	if I != 0 {
		goto C
	}
	bW = bV
D:
	if bW != 0 {
		goto E
	}
	g = H
F:
	e8 = m.G1
	if e8 == 0 {
		goto G
	}
	i = I
	bo = v
H:
	e9 = m.G1
	if e9|bo == 0 {
		goto I
	}
	aD = bo
J:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
	aG = g
L:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
	bz = aG
N:
	gw = m.G1
	if gw == 0 {
		goto O
	}
	bA = bz
	bB = aD
P:
	gx = m.G1
	if gx == 0 {
		goto Q
	}
	aU = bA
	bD = c
R:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(h == 5) != 0 {
		goto S
	}
	bJ = aU
T:
	g5 = m.G1
	if g5 == 0 {
		goto U
	}
	A = bJ
	bK = bD
	c3 = i
	c4 = bB
V:
	g6 = m.G1
	if g6 == 0 {
		goto W
	}
	B = c3
	bL = c4
X:
	g7 = m.G1
	if g7 == 0 {
		goto Y
	}
Z:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(h == 6) != 0 {
		goto aa
	}
	dm = B
ab:
	ba = dm
e:
	hX = m.G1
	if hX == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 16
	dr = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(al)))
	dt = *(*int32)(unsafe.Add(a, uint32(al)+8))
	du = *(*int32)(unsafe.Add(a, uint32(al)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(al)+4))
	E = ds
	c = dv
	bR = dt
	v = du
	goto p
a:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = u
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = q
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = t
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 16
	m.StepsLeft = b
	return 0
q:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	h = dC
	goto r
s:
	F = bR
	goto t
u:
	if F != 0 {
		A = E
		bK = c
		c3 = F
		c4 = v
		goto V
	}
	G = E >> 1
	goto v
w:
	bS = dF
	goto x
y:
	dG = m.G1
	bT = 0
	if base.B2i32(dG == bT)|base.B2i32(h == bT) != 0 {
		goto ad
	}
	bU = G
ae:
	dJ = m.G1
	if dJ == 0 {
		goto af
	}
	H = bU
	goto z
ad:
	m.StepsLeft = b - 1
	dH = Fn7627(m, c)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		q = G
		r = c
		s = F
		t = v
		u = 0
		goto a
	}
	bU = dH
	goto ae
af:
	m.StepsLeft = b
	return 1
A:
	I = F
	goto B
C:
	bW = dK
	goto D
E:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(h == 1) != 0 {
		goto ag
	}
	ao = H
ah:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(h == 2) != 0 {
		goto ai
	}
	bn = ao
aj:
	e7 = m.G1
	if e7 == 0 {
		goto ak
	}
	g = bn
	goto F
ag:
	bd = 0
	dN = m.G1
	if dN == 2 {
		goto al
	}
	J = H
	bX = bd
	bY = bd
am:
	dV = m.G1
	if dV == 2 {
		goto an
	}
	bZ = bd
ao:
	d2 = m.G1
	if d2 == 0 {
		goto ap
	}
	am = bX
	an = bY
aq:
	d4 = m.G1
	b1 = 0
	if base.B2i32(d4 == b1)|base.B2i32(bZ == b1) != 0 {
		goto ar
	}
	j = am
as:
	d7 = m.G1
	if d7 == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b6 = 1
	ei = m.G1
	if ei == b6 {
		q = H
		r = c
		s = I
		t = v
		u = b6
		goto a
	}
	ao = b5
	goto ah
al:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 12
	dR = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(be)))
	dT = *(*int32)(unsafe.Add(a, uint32(be)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(be)+8))
	J = dS
	bX = dT
	bY = dU
	goto am
au:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = 0
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = J
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = an
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 12
	b5 = 0
	goto l
an:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	bZ = d1
	goto ao
ap:
	b0 = J >> 31
	d3 = *(*int32)(unsafe.Add(a, _consts[82]))
	am = d3
	an = b0 ^ J - b0
	goto aq
ar:
	bf = 1
	m.StepsLeft = b - 1
	d5 = Fn4174(m, am, bf, bf)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == bf {
		goto au
	}
	j = d5
	goto as
at:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if bg&16384 != 0 {
		goto av
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = an
	b3 = bg
	b4 = 1
aw:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = b4
	if J < 0 {
		goto ax
	}
ay:
	b5 = j
	goto l
av:
	b2 = bg&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	b3 = b2
	b4 = an
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(j))) = b3 & -8193
	goto ay
ai:
	bi = 0
	ek = m.G1
	if ek == 2 {
		goto az
	}
	bj = ao
	aq = c
	b7 = bi
	K = bi
aA:
	et = m.G1
	if et == 2 {
		goto aB
	}
	w = bi
aC:
	eA = m.G1
	b8 = 1
	eB = m.G1
	if eB != 0 {
		goto aD
	}
	ar = aq & b8
aE:
	if ar != 0 {
		goto aF
	}
	b9 = b8
aG:
	if b9 != 0 {
		goto aH
	}
	av = bj
	aw = aq
	cj = ar
aI:
	eP = m.G1
	if eP == 0 {
		goto aJ
	}
	ax = aw
	ay = cj
	az = K
aK:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(w == 3) != 0 {
		goto aL
	}
	aA = av
aM:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(w == 4) != 0 {
		goto aN
	}
	cn = aA
aO:
	eW = m.G1
	if eW == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e6 = m.G1
	if e6 == 1 {
		q = ao
		r = c
		s = I
		t = v
		u = 2
		goto a
	}
	bn = bm
	goto aj
az:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 16
	eo = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(ap)))
	eq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	er = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	es = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	bj = ep
	aq = es
	b7 = eq
	K = er
	goto aA
b:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = S
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = O
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = R
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 16
	bm = 0
	goto f
aB:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	w = ez
	goto aC
aD:
	ar = b7
	goto aE
aF:
	b9 = eA
	goto aG
aH:
	k = bj
	d = aq
	ca = ar
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = m.G1
	if eC != 0 {
		goto aR
	}
	as = base.B2i32(d == 0)
aS:
	eD = m.G1
	if eD == 0 {
		goto aT
	}
	at = as
aU:
	eE = m.G1
	ce = 0
	if base.B2i32(eE == ce)|base.B2i32(w == ce) != 0 {
		goto aV
	}
	au = k
aW:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(w == 1) != 0 {
		goto aX
	}
	bk = au
aY:
	eK = m.G1
	if eK == 0 {
		goto aZ
	}
	x = bk
	L = at
g:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(w == 2) != 0 {
		goto a0
	}
	N = d
a1:
	eO = m.G1
	if eO == 0 {
		goto a2
	}
	ci = L
a3:
	av = x
	aw = N
	cj = ci
	goto aI
aR:
	as = ca
	goto aS
aT:
	if as != 0 {
		x = k
		L = as
		goto g
	}
	cb = d & 2
	if cb != 0 {
		x = k
		L = cb
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	cd = base.B2i32(cc&31 != 10)
	if cc&31 != 10 {
		x = k
		L = cd
		goto g
	}
	at = cd
	goto aU
aV:
	cf = 1
	m.StepsLeft = b - 1
	eF = Fn4275(m, k, cf, d)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == cf {
		O = k
		P = d
		Q = at
		R = K
		S = 0
		goto b
	}
	au = eF
	goto aW
aX:
	m.StepsLeft = b - 1
	eI = Fn4193(m, au)
	a = m.M
	b = m.StepsLeft
	cg = 1
	eJ = m.G1
	if eJ == cg {
		O = au
		P = d
		Q = at
		R = K
		S = cg
		goto b
	}
	bk = eI
	goto aY
aZ:
	bm = bk
	goto f
a0:
	m.StepsLeft = b - 1
	eM = Fn7627(m, d)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		O = x
		P = d
		Q = L
		R = K
		S = 2
		goto b
	}
	N = eM
	goto a1
a2:
	ch = base.B2i32(N&1 == 0)
	if N&1 == 0 {
		k = x
		d = N
		ca = ch
		goto aQ
	}
	ci = ch
	goto a3
aJ:
	ck = aw >> 1
	bl = 31
	cl = aw >> (uint(bl) % 32)
	cm = ck ^ cl - cl
	ax = cm & bl
	ay = int32(uint32(cm) >> 5)
	az = int32(uint32(ck^-1) >> (uint(bl) % 32))
	goto aK
aL:
	m.StepsLeft = b - 1
	eR = Fn4268(m, av, az, ay, ax)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		O = av
		P = ax
		Q = ay
		R = az
		S = 3
		goto b
	}
	aA = eR
	goto aM
aN:
	m.StepsLeft = b - 1
	eU = Fn4193(m, aA)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		O = aA
		P = ax
		Q = ay
		R = az
		S = 4
		goto b
	}
	cn = eU
	goto aO
aP:
	bm = cn
	goto f
ak:
	m.StepsLeft = b
	return bn
G:
	aC = c >> 1
	if !(aC < 0) {
		i = aC
		bo = base.B2i32(31 < uint32(aC))
		goto H
	}
	co = 0 - aC
	if !(31 <= uint32(co)) {
		cp = 1
		m.StepsLeft = b
		return g>>(uint(co)%32)<<(uint(cp)%32) | cp
	}
	m.StepsLeft = b
	return g>>31 | 1
I:
	cq = base.B2i32(int32(uint32(g)>>(uint(31-i)%32)) == 0)
	if int32(uint32(g)>>(uint(31-i)%32)) == 0 {
		bA = g
		bB = cq
		goto P
	}
	aD = cq
	goto J
K:
	bp = 0
	fb = m.G1
	if fb == 2 {
		goto a4
	}
	T = g
	cr = bp
	cs = bp
a5:
	fj = m.G1
	if fj == 2 {
		goto a6
	}
	ct = bp
a7:
	fq = m.G1
	if fq == 0 {
		goto a8
	}
	aE = cr
	aF = cs
a9:
	fs = m.G1
	cv = 0
	if base.B2i32(fs == cv)|base.B2i32(ct == cv) != 0 {
		goto ba
	}
	l = aE
bb:
	fv = m.G1
	if fv == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fG = m.G1
	if fG == 1 {
		q = g
		r = c
		s = i
		t = aD
		u = 3
		goto a
	}
	aG = cz
	goto L
a4:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 12
	ff = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(bq)))
	fh = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	T = fg
	cr = fh
	cs = fi
	goto a5
bd:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = 0
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = T
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = aF
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 12
	cz = 0
	goto m
a6:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	ct = fp
	goto a7
a8:
	cu = T >> 31
	fr = *(*int32)(unsafe.Add(a, _consts[82]))
	aE = fr
	aF = cu ^ T - cu
	goto a9
ba:
	br = 1
	m.StepsLeft = b - 1
	ft = Fn4174(m, aE, br, br)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == br {
		goto bd
	}
	l = ft
	goto bb
bc:
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	if bs&16384 != 0 {
		goto be
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l+16)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = aF
	cx = bs
	cy = 1
bf:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = cy
	if T < 0 {
		goto bg
	}
bh:
	cz = l
	goto m
be:
	cw = bs&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(l))) = cw
	cx = cw
	cy = aF
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(l))) = cx & -8193
	goto bh
M:
	bu = 0
	fI = m.G1
	if fI == 2 {
		goto bi
	}
	bv = aG
	aI = c
	cA = bu
	U = bu
bj:
	fR = m.G1
	if fR == 2 {
		goto bk
	}
	y = bu
bl:
	fY = m.G1
	cB = 1
	fZ = m.G1
	if fZ != 0 {
		goto bm
	}
	aJ = aI & cB
bn:
	if aJ != 0 {
		goto bo
	}
	cC = cB
bp:
	if cC != 0 {
		goto bq
	}
	aN = bv
	aO = aI
	cM = aJ
br:
	gd = m.G1
	if gd == 0 {
		goto bs
	}
	aP = aO
	aQ = cM
	aR = U
bt:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(y == 3) != 0 {
		goto bu
	}
	aS = aN
bv:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(y == 4) != 0 {
		goto bw
	}
	cQ = aS
bx:
	gk = m.G1
	if gk == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gv = m.G1
	if gv == 1 {
		q = aG
		r = c
		s = i
		t = aD
		u = 4
		goto a
	}
	bz = by
	goto N
bi:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 16
	fM = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(aH)))
	fO = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	bv = fN
	aI = fQ
	cA = fO
	U = fP
	goto bj
c:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = ab
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = X
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = aa
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 16
	by = 0
	goto h
bk:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	y = fX
	goto bl
bm:
	aJ = cA
	goto bn
bo:
	cC = fY
	goto bp
bq:
	n = bv
	e = aI
	cD = aJ
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = m.G1
	if f0 != 0 {
		goto bA
	}
	aK = base.B2i32(e == 0)
bB:
	f1 = m.G1
	if f1 == 0 {
		goto bC
	}
	aL = aK
bD:
	f2 = m.G1
	cH = 0
	if base.B2i32(f2 == cH)|base.B2i32(y == cH) != 0 {
		goto bE
	}
	aM = n
bF:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(y == 1) != 0 {
		goto bG
	}
	bw = aM
bH:
	f8 = m.G1
	if f8 == 0 {
		goto bI
	}
	z = bw
	V = aL
i:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(y == 2) != 0 {
		goto bJ
	}
	W = e
bK:
	gc = m.G1
	if gc == 0 {
		goto bL
	}
	cL = V
bM:
	aN = z
	aO = W
	cM = cL
	goto br
bA:
	aK = cD
	goto bB
bC:
	if aK != 0 {
		z = n
		V = aK
		goto i
	}
	cE = e & 2
	if cE != 0 {
		z = n
		V = cE
		goto i
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	cG = base.B2i32(cF&31 != 10)
	if cF&31 != 10 {
		z = n
		V = cG
		goto i
	}
	aL = cG
	goto bD
bE:
	cI = 1
	m.StepsLeft = b - 1
	f3 = Fn4275(m, n, cI, e)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == cI {
		X = n
		Y = e
		Z = aL
		aa = U
		ab = 0
		goto c
	}
	aM = f3
	goto bF
bG:
	m.StepsLeft = b - 1
	f6 = Fn4193(m, aM)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	f7 = m.G1
	if f7 == cJ {
		X = aM
		Y = e
		Z = aL
		aa = U
		ab = cJ
		goto c
	}
	bw = f6
	goto bH
bI:
	by = bw
	goto h
bJ:
	m.StepsLeft = b - 1
	ga = Fn7627(m, e)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		X = z
		Y = e
		Z = V
		aa = U
		ab = 2
		goto c
	}
	W = ga
	goto bK
bL:
	cK = base.B2i32(W&1 == 0)
	if W&1 == 0 {
		n = z
		e = W
		cD = cK
		goto bz
	}
	cL = cK
	goto bM
bs:
	cN = aO >> 1
	bx = 31
	cO = aO >> (uint(bx) % 32)
	cP = cN ^ cO - cO
	aP = cP & bx
	aQ = int32(uint32(cP) >> 5)
	aR = int32(uint32(cN^-1) >> (uint(bx) % 32))
	goto bt
bu:
	m.StepsLeft = b - 1
	gf = Fn4268(m, aN, aR, aQ, aP)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		X = aN
		Y = aP
		Z = aQ
		aa = aR
		ab = 3
		goto c
	}
	aS = gf
	goto bv
bw:
	m.StepsLeft = b - 1
	gi = Fn4193(m, aS)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		X = aS
		Y = aP
		Z = aQ
		aa = aR
		ab = 4
		goto c
	}
	cQ = gi
	goto bx
by:
	by = cQ
	goto h
O:
	m.StepsLeft = b
	return bz
Q:
	bC = bA << (uint(i) % 32)
	cR = 0
	cS = base.B2i32(int32(int64(bC)+int64(int32(1073741824))) < cR)
	if cS != cR {
		aU = bC
		bD = cS
		goto R
	}
	cT = 1
	m.StepsLeft = b
	return bC<<(uint(cT)%32) | cT
S:
	bE = 0
	gz = m.G1
	if gz == 2 {
		goto bN
	}
	ac = aU
	cU = bE
	cV = bE
bO:
	gH = m.G1
	if gH == 2 {
		goto bP
	}
	cW = bE
bQ:
	gO = m.G1
	if gO == 0 {
		goto bR
	}
	aV = cU
	aW = cV
bS:
	gQ = m.G1
	cY = 0
	if base.B2i32(gQ == cY)|base.B2i32(cW == cY) != 0 {
		goto bT
	}
	o = aV
bU:
	gT = m.G1
	if gT == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	g4 = m.G1
	if g4 == 1 {
		q = aU
		r = bD
		s = i
		t = bB
		u = 5
		goto a
	}
	bJ = c2
	goto T
bN:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 12
	gD = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(bF)))
	gF = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	ac = gE
	cU = gF
	cV = gG
	goto bO
bW:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = 0
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = ac
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = aW
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 12
	c2 = 0
	goto n
bP:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	cW = gN
	goto bQ
bR:
	cX = ac >> 31
	gP = *(*int32)(unsafe.Add(a, _consts[82]))
	aV = gP
	aW = cX ^ ac - cX
	goto bS
bT:
	bG = 1
	m.StepsLeft = b - 1
	gR = Fn4174(m, aV, bG, bG)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == bG {
		goto bW
	}
	o = gR
	goto bU
bV:
	bH = *(*int32)(unsafe.Add(a, uint32(o)))
	if bH&16384 != 0 {
		goto bX
	}
	gU = *(*int32)(unsafe.Add(a, uint32(o+16)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = aW
	c0 = bH
	c1 = 1
bY:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = c1
	if ac < 0 {
		goto bZ
	}
b0:
	c2 = o
	goto n
bX:
	cZ = bH&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(o))) = cZ
	c0 = cZ
	c1 = aW
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(o))) = c0 & -8193
	goto b0
U:
	m.StepsLeft = b
	return bJ
W:
	B = 2
	bL = base.B2i32(A == 0)
	goto X
Y:
	if bL != 0 {
		ba = B
		goto e
	}
	if A&2 != 0 {
		ba = B
		goto e
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if g8&31 != 10 {
		ba = B
		goto e
	}
	goto Z
aa:
	bM = 0
	ha = m.G1
	if ha == 2 {
		goto b1
	}
	bN = A
	aY = bK
	c5 = bM
	ad = bM
b2:
	hj = m.G1
	if hj == 2 {
		goto b3
	}
	C = bM
b4:
	hq = m.G1
	c6 = 1
	hr = m.G1
	if hr != 0 {
		goto b5
	}
	aZ = aY & c6
b6:
	if aZ != 0 {
		goto b7
	}
	c7 = c6
b8:
	if c7 != 0 {
		goto b9
	}
	a3 = bN
	a4 = aY
	dh = aZ
ca:
	hF = m.G1
	if hF == 0 {
		goto cb
	}
	a5 = a4
	a6 = dh
	a7 = ad
cc:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(C == 3) != 0 {
		goto cd
	}
	a8 = a3
ce:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(C == 4) != 0 {
		goto cf
	}
	dl = a8
cg:
	hM = m.G1
	if hM == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hW = m.G1
	if hW == 1 {
		q = A
		r = bK
		s = B
		t = bL
		u = 6
		goto a
	}
	dm = bQ
	goto ab
b1:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 16
	he = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(he)))
	hf = *(*int32)(unsafe.Add(a, uint32(aX)))
	hg = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	bN = hf
	aY = hi
	c5 = hg
	ad = hh
	goto b2
d:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = ak
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ag
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = aj
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 16
	bQ = 0
	goto j
b3:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	C = hp
	goto b4
b5:
	aZ = c5
	goto b6
b7:
	c7 = hq
	goto b8
b9:
	p = bN
	f = aY
	c8 = aZ
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = m.G1
	if hs != 0 {
		goto cj
	}
	a0 = base.B2i32(f == 0)
ck:
	ht = m.G1
	if ht == 0 {
		goto cl
	}
	a1 = a0
cm:
	hu = m.G1
	dc = 0
	if base.B2i32(hu == dc)|base.B2i32(C == dc) != 0 {
		goto cn
	}
	a2 = p
co:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(C == 1) != 0 {
		goto cp
	}
	bO = a2
cq:
	hA = m.G1
	if hA == 0 {
		goto cr
	}
	D = bO
	ae = a1
k:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(C == 2) != 0 {
		goto cs
	}
	af = f
ct:
	hE = m.G1
	if hE == 0 {
		goto cu
	}
	dg = ae
cv:
	a3 = D
	a4 = af
	dh = dg
	goto ca
cj:
	a0 = c8
	goto ck
cl:
	if a0 != 0 {
		D = p
		ae = a0
		goto k
	}
	c9 = f & 2
	if c9 != 0 {
		D = p
		ae = c9
		goto k
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	db = base.B2i32(da&31 != 10)
	if da&31 != 10 {
		D = p
		ae = db
		goto k
	}
	a1 = db
	goto cm
cn:
	dd = 1
	m.StepsLeft = b - 1
	hv = Fn4275(m, p, dd, f)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == dd {
		ag = p
		ah = f
		ai = a1
		aj = ad
		ak = 0
		goto d
	}
	a2 = hv
	goto co
cp:
	m.StepsLeft = b - 1
	hy = Fn4193(m, a2)
	a = m.M
	b = m.StepsLeft
	de = 1
	hz = m.G1
	if hz == de {
		ag = a2
		ah = f
		ai = a1
		aj = ad
		ak = de
		goto d
	}
	bO = hy
	goto cq
cr:
	bQ = bO
	goto j
cs:
	m.StepsLeft = b - 1
	hC = Fn7627(m, f)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		ag = D
		ah = f
		ai = ae
		aj = ad
		ak = 2
		goto d
	}
	af = hC
	goto ct
cu:
	df = base.B2i32(af&1 == 0)
	if af&1 == 0 {
		p = D
		f = af
		c8 = df
		goto ci
	}
	dg = df
	goto cv
cb:
	di = a4 >> 1
	bP = 31
	dj = a4 >> (uint(bP) % 32)
	dk = di ^ dj - dj
	a5 = dk & bP
	a6 = int32(uint32(dk) >> 5)
	a7 = int32(uint32(di^-1) >> (uint(bP) % 32))
	goto cc
cd:
	m.StepsLeft = b - 1
	hH = Fn4268(m, a3, a7, a6, a5)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		ag = a3
		ah = a5
		ai = a6
		aj = a7
		ak = 3
		goto d
	}
	a8 = hH
	goto ce
cf:
	m.StepsLeft = b - 1
	hK = Fn4193(m, a8)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		ag = a8
		ah = a5
		ai = a6
		aj = a7
		ak = 4
		goto d
	}
	dl = hK
	goto cg
ch:
	bQ = dl
	goto j
ac:
	m.StepsLeft = b
	return ba
}
func Fn8827(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, fE, fF, fG, fH, fI, i, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int32
	var fS, fT, fU, fV, fW, fX, fY, fZ, aQ, aJ, dC, bF, u, v, dD, aK int32
	var w, x, H, I, y, z, A, B, C, f0, f1, f2, f3, f4, f5, f6 int32
	var D, f7, f8, dE, dF, f9, t, e, ga, gb, bG, gc, dG, dH, gd, ge int32
	var aL, gf, ae, gg, dI, gh, dJ, bH, gi, bI, gj, gk, gl, gm, gn, bJ int32
	var gp, gq, gr, gs, E, dK, cF, aR, gt, gu, gv, gw, gx, gy, gz, bK int32
	var gA, bL, gB, gC, dL, bM, bN, gD, dM, gE, gF, af, gG, bO, gH, gI int32
	var dN, bP, bQ, gJ, gK, dO, gL, dP, gM, gN, dQ, dR, dS, dT, dU, gO int32
	var dV, dW, dX, dY, gP, gQ, cG, gR, gS, gT, cH, cI, cJ, cK, cL, gU int32
	var gV, gW, gX, gY, gZ, bR, g0, g1, g2, dZ, d0, g3, aS, g4, g5, bS int32
	var aT, g6, aU, g7, g8, g9, ha, hb, bT, hc, hd, he, hf, aV, d1, d2 int32
	var d3, hg, hh, hi, hj, hk, hl, hm, d4, hn, ho, cM, cN, d5, ag, cO int32
	var bU, d6, hp, hq, cP, hr, d7, hs, ht, hu, hv, d8, d9, hw, hx, hy int32
	var hz, hA, hB, hC, bV, hD, hE, hF, ea, hG, cQ, hH, c, d, aB, hI int32
	var hJ, eb, hK, cR, ec, hL, aW, ed, bW, cS, f, g, hM, bX, hN, hO int32
	var hP, hQ, hR, bY, hS, hT, hU, hV, F, ee, cT, aX, hW, hX, hY, hZ int32
	var h0, h1, h2, bZ, h3, b0, h4, h5, ef, b1, b2, h6, eg, h7, h8, ah int32
	var h9, b3, ia, ib, eh, b4, b5, ic, id, ei, ie, ej, ig, ih, ek, el int32
	var em, en, eo, ii, ep, eq, er, es, ij, ik, cU, il, im, in, cV, cW int32
	var cX, cY, cZ, io, ip, iq, ir, is, it, b6, iu, iv, iw, et, ix, o int32
	var iy, eu, j, k, p, q, r, c0, ev, aC, aj, b7, h, iz, ak, iA int32
	var iB, aY, s, iC, aZ, iD, c1, iE, iF, ew, b8, iG, c2, ex, iH, iI int32
	var c3, ey, iJ, iK, c4, ez, iL, iM, eA, b9, iN, c5, aM, c6, eB, iO int32
	var iP, c7, iQ, aD, aE, ca, aN, J, iR, eC, iS, iT, iU, iV, iW, a0 int32
	var iX, iY, iZ, i0, i1, c8, c9, da, a1, eD, i2, i3, i4, i5, i6, i7 int32
	var i8, eE, i9, ja, db, jb, a2, al, jc, dc, dd, jd, eF, je, jf, eG int32
	var jg, cb, eH, eI, jh, eJ, a3, ji, jj, jk, jl, jm, jn, jo, a4, jp int32
	var jq, jr, eK, js, ad, jt, ju, jv, jw, eL, cc, de, jx, eM, eN, jy int32
	var eO, df, jz, dg, dh, cd, a5, eP, a6, a7, ce, G, jA, jB, a8, jC int32
	var jD, eQ, di, eR, jE, cf, jF, jG, dj, eS, eT, jH, jI, cg, ch, ci int32
	var dk, jJ, jK, jL, jM, jN, jO, dl, jP, jQ, jR, cj, dm, ck, jS, jT int32
	var jU, jV, jW, jX, jY, dn, jZ, eU, j0, j1, cl, j2, eV, j3, j4, eW int32
	var eX, j5, j6, j7, j8, j9, ka, do, kb, kc, kd, eY, ke, eZ, aF, aG int32
	var aH, aI, kf, kg, kh, dp, ki, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, kj, e0, kk, kl, km, kn, ko, kp, kq int32
	var e1, kr, ks, kt, ku, kv, kw, kx, e2, ky, kz, cC, kA, e3, kB, kC int32
	var dq, kD, kE, kF, kG, kH, kI, e4, kJ, kK, kL, kM, kN, e5, kO, e6 int32
	var am, an, ao, ap, aq, ar, ai, as, at, au, av, aw, ax, ay, az, aA int32
	var kP, a9, aO, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, kQ, e7, kR, kS, kT, kU, kV, dr, kW, kX, kY, bo, ds, e8, kZ int32
	var k0, k1, k2, k3, k4, k5, dt, k6, k7, cD, e9, k8, fa, fb, k9, la int32
	var lb, lc, du, ld, fc, le, lf, fd, fe, lg, lh, li, lj, lk, ll, dv int32
	var lm, ln, lo, lp, lq, bp, bq, br, bs, bt, bu, bv, aP, bw, bx, by int32
	var bz, bA, bB, bC, bD, lr, ff, ls, lt, lu, lv, lw, dw, lx, ly, lz int32
	var bE, dx, fg, lA, lB, lC, lD, lE, lF, lG, dy, lH, lI, cE, fh, lJ int32
	var fi, fj, lK, lL, lM, lN, dz, lO, fk, lP, lQ, fl, fm, lR, lS, lT int32
	var lU, lV, lW, dA, lX, lY, lZ, l2, l3, fn, fo, fp, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, l4, l5, dB, l6, l7, l8 int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, l9, ma, mb, mc, md, me, l, mf, mg, mh int32
	_ = hs
	n = 0
	fE = m.G1
	if fE == 2 {
		goto z
	}
	aQ = l0
	aJ = l1
	dC = n
	bF = n
	u = n
	v = n
	dD = n
	aK = n
	w = n
	x = n
	H = n
	I = n
	y = n
	z = n
	A = n
	B = n
	C = n
A:
	f0 = m.G1
	if f0 == 2 {
		goto B
	}
	D = n
C:
	f7 = m.G1
	if f7 == 0 {
		goto D
	}
	t = dC
	e = dD
E:
	ga = m.G1
	if ga == 0 {
		goto F
	}
	bG = aQ
G:
	gc = m.G1
	dG = 0
	if base.B2i32(gc == dG)|base.B2i32(D == dG) != 0 {
		goto H
	}
I:
	ge = m.G1
	if ge == 0 {
		goto J
	}
	aL = bG
K:
	gf = m.G1
	if gf != 0 {
		goto L
	}
	ae = base.B2i32(aJ != 2)
M:
	gg = m.G1
	if gg == 0 {
		goto N
	}
	bH = aJ
O:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(D == 1) != 0 {
		goto P
	}
	aS = aK
Q:
	g4 = m.G1
	if g4 == 0 {
		goto R
	}
	bS = aL
	aT = bH
S:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(D == 2) != 0 {
		goto T
	}
	cQ = bS
U:
	hH = m.G1
	if hH == 0 {
		am = cQ
		an = aT
		ao = t
		ap = ae
		aq = u
		ar = v
		ai = aS
		as = w
		at = x
		au = H
		av = I
		aw = y
		ax = z
		ay = A
		az = B
		aA = C
		goto b
	}
	c = cQ
	d = aT
	aB = aS
V:
	hI = m.G1
	if hI == 0 {
		goto W
	}
	bW = t
	cS = ae
	f = H
	g = I
X:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(D == 3) != 0 {
		goto Y
	}
	o = aB
Z:
	iy = m.G1
	if iy == 0 {
		goto aa
	}
	eu = x
	j = y
	k = z
	p = A
	q = B
	r = C
ab:
	c0 = bW
	ev = cS
	aC = u
	aj = v
	b7 = w
	h = eu
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iz = m.G1
	if iz == 0 {
		goto ad
	}
	aD = c0
	aE = ev
	ca = aC
	aN = aj
	J = b7
ae:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(D == 4) != 0 {
		goto af
	}
	ad = ca
ag:
	jt = m.G1
	if jt == 0 {
		goto ah
	}
	a6 = aD
	a7 = aE
	ce = ad
	G = aN
ai:
	jA = m.G1
	if jA == 0 {
		goto aj
	}
	cg = a6
	ch = a7
	ci = ce
	dk = G
ak:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(D == 5) != 0 {
		goto al
	}
	eZ = cg
am:
	aF = eZ
	aG = ch
	aH = ci
	aI = dk
c:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(D == 6) != 0 {
		goto an
	}
	dp = aF
ao:
	ki = m.G1
	if ki == 0 {
		goto ap
	}
	cm = c
	cn = d
	co = dp
	cp = aG
	cq = aH
	cr = aI
	cs = o
	ct = J
	cu = h
	cv = f
	cw = g
	cx = j
	cy = k
	cz = p
	cA = q
	cB = r
j:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(D == 7) != 0 {
		goto aq
	}
	e6 = cs
ar:
	am = cm
	an = cn
	ao = co
	ap = cp
	aq = cq
	ar = cr
	ai = e6
	as = ct
	at = cu
	au = cv
	av = cw
	aw = cx
	ax = cy
	ay = cz
	az = cA
	aA = cB
b:
	kP = m.G1
	if kP == 0 {
		goto as
	}
	a9 = am
	aO = an
	ba = ao
	bb = ap
	bc = aq
	bd = ar
	be = ai
	bf = as
	bg = at
	bh = au
	bi = av
	bj = aw
	bk = ax
	bl = ay
	bm = az
	bn = aA
e:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(D == 8) != 0 {
		goto at
	}
au:
	lq = m.G1
	if lq == 0 {
		goto av
	}
	bp = a9
	bq = aO
	br = ba
	bs = bb
	bt = bc
	bu = bd
	bv = be
	aP = bf
	bw = bg
	bx = bh
	by = bi
	bz = bj
	bA = bk
	bB = bl
	bC = bm
	bD = bn
f:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(D == 9) != 0 {
		goto aw
	}
ax:
	l3 = m.G1
	if l3 == 0 {
		goto ay
	}
	fn = bp
	fo = bq
	fp = br
	fq = bs
	fr = bt
	fs = bu
	ft = e
	fu = bv
	fv = aP
	fw = bw
	fx = bx
	fy = by
	fz = bz
	fA = bA
	fB = bB
	fC = bC
	fD = bD
az:
	l4 = m.G1
	if l4 == 0 {
		goto aA
	}
	dB = fn
aB:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(D == 10) != 0 {
		goto aC
	}
aD:
	l8 = m.G1
	if l8 == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 68
	fI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(i)))
	fK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(i)+16))
	fN = *(*int32)(unsafe.Add(a, uint32(i)+20))
	fO = *(*int32)(unsafe.Add(a, uint32(i)+24))
	fP = *(*int32)(unsafe.Add(a, uint32(i)+28))
	fQ = *(*int32)(unsafe.Add(a, uint32(i)+32))
	fR = *(*int32)(unsafe.Add(a, uint32(i)+36))
	fS = *(*int32)(unsafe.Add(a, uint32(i)+40))
	fT = *(*int32)(unsafe.Add(a, uint32(i)+44))
	fU = *(*int32)(unsafe.Add(a, uint32(i)+48))
	fV = *(*int32)(unsafe.Add(a, uint32(i)+52))
	fW = *(*int32)(unsafe.Add(a, uint32(i)+56))
	fX = *(*int32)(unsafe.Add(a, uint32(i)+60))
	fY = *(*int32)(unsafe.Add(a, uint32(i)+64))
	fZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = fJ
	aJ = fZ
	dC = fK
	bF = fL
	u = fM
	v = fN
	dD = fO
	aK = fQ
	w = fP
	x = fR
	H = fS
	I = fT
	y = fU
	z = fV
	A = fW
	B = fX
	C = fY
	goto A
a:
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = ac
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md + 4
	me = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = X
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = Z
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = ab
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh + 68
	m.StepsLeft = b
	return 0
B:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	D = f6
	goto C
D:
	f8 = m.G0
	dE = 16
	dF = f8 - dE
	m.G0 = dF
	f9 = *(*int32)(unsafe.Add(a, uint32(aQ+dE)))
	t = f9
	e = dF
	goto E
F:
	switch t {
	case 0:
	default:
		aL = aQ
		goto K
	case 2:
		cm = aQ
		cn = aJ
		co = t
		cp = bF
		cq = u
		cr = v
		cs = aK
		ct = w
		cu = x
		cv = H
		cw = I
		cx = y
		cy = z
		cz = A
		cA = B
		cB = C
		goto j
	}
	gb = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = gb
	goto G
H:
	dH = 0
	m.StepsLeft = b - 1
	Fn5036(m, bG, 25299985, dH)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		K = bG
		L = aJ
		N = t
		O = bF
		P = u
		Q = v
		R = e
		S = aK
		T = w
		U = x
		V = H
		W = I
		X = y
		Y = z
		Z = A
		aa = B
		ab = C
		ac = dH
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ae = bF
	goto M
N:
	if ae != 0 {
		c = aL
		d = aJ
		aB = aK
		goto V
	}
	dI = *(*int32)(unsafe.Add(a, uint32(t+88)))
	if dI == 0 {
		goto aF
	}
	gh = *(*int32)(unsafe.Add(a, uint32(dI+12)))
	dJ = gh
aG:
	bH = dJ
	goto O
aF:
	dJ = 0
	goto aG
P:
	bI = 0
	gj = m.G1
	if gj == 2 {
		goto aH
	}
	E = bH
	dK = bI
	cF = bI
	aR = bI
aI:
	gt = m.G1
	if gt == 2 {
		goto aJ
	}
	bK = bI
aK:
	gA = m.G1
	if gA != 0 {
		goto aL
	}
	bL = base.B2i32(E < 0)
aM:
	gB = m.G1
	if gB == 0 {
		goto aN
	}
	bM = bL
	bN = cF
aO:
	gD = m.G1
	dM = 0
	if base.B2i32(gD == dM)|base.B2i32(bK == dM) != 0 {
		goto aP
	}
	af = bM
aQ:
	gG = m.G1
	if gG == 0 {
		goto aR
	}
	bO = bN
aS:
	gH = m.G1
	if gH == 0 {
		goto aT
	}
	bP = bO
	bQ = aR
aU:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(bK == 1) != 0 {
		goto aV
	}
	dP = E
aW:
	gM = m.G1
	if gM == 0 {
		goto aX
	}
	dR = dP
aY:
	dS = dR
	dT = bP
	dU = bQ
aZ:
	gO = m.G1
	if gO == 0 {
		goto a0
	}
	dV = dS
	dW = af
	dX = dT
	dY = dU
a1:
	gP = m.G1
	if gP == 0 {
		goto a2
	}
	cG = dV
a3:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(bK == 2) != 0 {
		goto a4
	}
a5:
	gT = m.G1
	if gT == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d0 = 1
	g3 = m.G1
	if g3 == d0 {
		K = aL
		L = bH
		N = t
		O = ae
		P = u
		Q = v
		R = e
		S = aK
		T = w
		U = x
		V = H
		W = I
		X = y
		Y = z
		Z = A
		aa = B
		ab = C
		ac = d0
		goto a
	}
	aS = dZ
	goto Q
aH:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 16
	gn = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(bJ)))
	gq = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	E = gp
	dK = gs
	cF = gq
	aR = gr
	goto aI
g:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = cL
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = cH
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = cK
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 16
	dZ = 0
	goto k
aJ:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	bK = gz
	goto aK
aL:
	bL = dK
	goto aM
aN:
	if bL != 0 {
		dV = E
		dW = bL
		dX = cF
		dY = aR
		goto a1
	}
	gC = *(*int32)(unsafe.Add(a, _consts[95]))
	if 4 < uint32(E) {
		goto l
	}
	if uint32(E) <= 2 {
		goto l
	}
	dL = E<<3 + 20
a7:
	bM = gC
	bN = dL
	goto aO
l:
	dL = 40
	goto a7
aP:
	m.StepsLeft = b - 1
	gE = Fn5602(m, bM, 8, bN)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		cH = E
		cI = bM
		cJ = bN
		cK = aR
		cL = 0
		goto g
	}
	af = gE
	goto aQ
aR:
	*(*int64)(unsafe.Add(a, uint32(af+12))) = 2
	bO = base.B2i32(uint32(E) < 5)
	goto aS
aT:
	if bO != 0 {
		dS = E
		dT = bO
		dU = aR
		goto aZ
	}
	gI = *(*int32)(unsafe.Add(a, uint32(af)))
	if gI&16777216 != 0 {
		goto a8
	}
	dN = 27749744
a9:
	bP = af + 16
	bQ = dN
	goto aU
a8:
	dN = 27749632
	goto a9
aV:
	m.StepsLeft = b - 1
	gK = Fn9367(m, bP, bQ, E)
	a = m.M
	b = m.StepsLeft
	dO = 1
	gL = m.G1
	if gL == dO {
		cH = E
		cI = af
		cJ = bP
		cK = bQ
		cL = dO
		goto g
	}
	dP = gK
	goto aW
aX:
	gN = *(*int32)(unsafe.Add(a, uint32(af)))
	dQ = gN | 32768
	*(*int32)(unsafe.Add(a, uint32(af))) = dQ
	dR = dQ
	goto aY
a0:
	dZ = af
	goto k
a2:
	gQ = *(*int32)(unsafe.Add(a, _consts[10]))
	cG = gQ
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn5036(m, cG, 25356703, 0)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		cH = cG
		cI = dW
		cJ = dX
		cK = dY
		cL = 2
		goto g
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aL
	g5 = *(*int32)(unsafe.Add(a, uint32(aL+16)))
	bS = g5 + 20
	aT = e + 4
	goto S
T:
	aU = 0
	g7 = m.G1
	if g7 == 2 {
		goto ba
	}
	aV = bS
	d1 = aU
	d2 = aU
	d3 = aU
bb:
	hg = m.G1
	if hg == 2 {
		goto bc
	}
	d4 = aU
bd:
	hn = m.G1
	if hn == 0 {
		goto be
	}
	ag = d1
	cO = d2
	bU = d3
	d6 = aU
bf:
	hp = m.G1
	if hp == 0 {
		goto bg
	}
	cP = aV
bh:
	hr = m.G1
	d7 = 0
	if base.B2i32(hr == d7)|base.B2i32(d4 == d7) != 0 {
		goto bi
	}
bj:
	hu = m.G1
	if hu == 0 {
		goto bk
	}
	d8 = bU
bl:
	d9 = d8
bm:
	hw = m.G1
	if hw == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hG = m.G1
	if hG == 1 {
		K = bS
		L = aT
		N = t
		O = ae
		P = u
		Q = v
		R = e
		S = aS
		T = w
		U = x
		V = H
		W = I
		X = y
		Y = z
		Z = A
		aa = B
		ab = C
		ac = 2
		goto a
	}
	cQ = ea
	goto U
ba:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 16
	hb = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(bT)))
	hd = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	he = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	hf = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aV = hc
	d1 = hd
	d2 = hf
	d3 = he
	goto bb
bo:
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = 0
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 4
	hC = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = cP
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = cO
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 16
	ea = 0
	goto m
bc:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 4
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	d4 = hm
	goto bd
be:
	ho = m.G0
	cM = ho - 32
	m.G0 = cM
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(cM)+24)) = cN
	d5 = *(*int32)(unsafe.Add(a, uint32(aV+68)))
	ag = cM
	cO = d5
	bU = cN
	d6 = base.B2i32(d5 == cN)
	goto bf
bg:
	if d6 != 0 {
		d9 = bU
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = 4264
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = aV
	hq = *(*int32)(unsafe.Add(a, uint32(aV+60)))
	*(*int32)(unsafe.Add(a, uint32(ag)+28)) = hq
	cP = ag + 12
	goto bh
bi:
	m.StepsLeft = b - 1
	hs = Fn9404(m, cO, 4269, cP)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		goto bo
	}
	goto bj
bk:
	hv = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	d8 = hv
	goto bl
bn:
	m.G0 = ag + 32
	ea = d9
	goto m
W:
	if d == 0 {
		a9 = c
		aO = d
		ba = t
		bb = ae
		bc = u
		bd = v
		be = aB
		bf = w
		bg = x
		bh = H
		bi = I
		bj = y
		bk = z
		bl = A
		bm = B
		bn = C
		goto e
	}
	if d&3 != 0 {
		a9 = c
		aO = d
		ba = t
		bb = ae
		bc = u
		bd = v
		be = aB
		bf = w
		bg = x
		bh = H
		bi = I
		bj = y
		bk = z
		bl = A
		bm = B
		bn = C
		goto e
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if hJ&31 != 7 {
		a9 = c
		aO = d
		ba = t
		bb = ae
		bc = u
		bd = v
		be = aB
		bf = w
		bg = x
		bh = H
		bi = I
		bj = y
		bk = z
		bl = A
		bm = B
		bn = C
		goto e
	}
	eb = *(*int32)(unsafe.Add(a, uint32(t+88)))
	if eb == 0 {
		goto bp
	}
	hK = *(*int32)(unsafe.Add(a, uint32(eb+12)))
	cR = hK
bq:
	ec = *(*int32)(unsafe.Add(a, uint32(d)))
	if ec&8192 != 0 {
		goto br
	}
	hL = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aW = hL
bs:
	ed = base.B2i32(cR < aW)
	if cR < aW {
		cm = c
		cn = d
		co = aW
		cp = ed
		cq = u
		cr = v
		cs = aB
		ct = w
		cu = x
		cv = H
		cw = I
		cx = y
		cy = z
		cz = A
		cA = B
		cB = C
		goto j
	}
	bW = aW
	cS = ed
	f = c + 36
	g = d + 12
	goto X
bp:
	cR = 0
	goto bq
br:
	aW = int32(uint32(ec)>>15) & 127
	goto bs
Y:
	bX = 0
	hN = m.G1
	if hN == 2 {
		goto bt
	}
	F = bW
	ee = bX
	cT = bX
	aX = bX
bu:
	hW = m.G1
	if hW == 2 {
		goto bv
	}
	bZ = bX
bw:
	h3 = m.G1
	if h3 != 0 {
		goto bx
	}
	b0 = base.B2i32(F < 0)
by:
	h4 = m.G1
	if h4 == 0 {
		goto bz
	}
	b1 = b0
	b2 = cT
bA:
	h6 = m.G1
	eg = 0
	if base.B2i32(h6 == eg)|base.B2i32(bZ == eg) != 0 {
		goto bB
	}
	ah = b1
bC:
	h9 = m.G1
	if h9 == 0 {
		goto bD
	}
	b3 = b2
bE:
	ia = m.G1
	if ia == 0 {
		goto bF
	}
	b4 = b3
	b5 = aX
bG:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(bZ == 1) != 0 {
		goto bH
	}
	ej = F
bI:
	ig = m.G1
	if ig == 0 {
		goto bJ
	}
	el = ej
bK:
	em = el
	en = b4
	eo = b5
bL:
	ii = m.G1
	if ii == 0 {
		goto bM
	}
	ep = em
	eq = ah
	er = en
	es = eo
bN:
	ij = m.G1
	if ij == 0 {
		goto bO
	}
	cU = ep
bP:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(bZ == 2) != 0 {
		goto bQ
	}
bR:
	in = m.G1
	if in == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ix = m.G1
	if ix == 1 {
		K = c
		L = d
		N = bW
		O = cS
		P = u
		Q = v
		R = e
		S = aB
		T = w
		U = x
		V = f
		W = g
		X = y
		Y = z
		Z = A
		aa = B
		ab = C
		ac = 3
		goto a
	}
	o = et
	goto Z
bt:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 16
	hR = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(bY)))
	hT = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	hU = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	hV = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	F = hS
	ee = hV
	cT = hT
	aX = hU
	goto bu
h:
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = cZ
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 4
	it = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = cV
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = cY
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 16
	et = 0
	goto n
bv:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 4
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	bZ = h2
	goto bw
bx:
	b0 = ee
	goto by
bz:
	if b0 != 0 {
		ep = F
		eq = b0
		er = cT
		es = aX
		goto bN
	}
	h5 = *(*int32)(unsafe.Add(a, _consts[95]))
	if 4 < uint32(F) {
		goto o
	}
	if uint32(F) <= 2 {
		goto o
	}
	ef = F<<3 + 20
bT:
	b1 = h5
	b2 = ef
	goto bA
o:
	ef = 40
	goto bT
bB:
	m.StepsLeft = b - 1
	h7 = Fn5602(m, b1, 8, b2)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		cV = F
		cW = b1
		cX = b2
		cY = aX
		cZ = 0
		goto h
	}
	ah = h7
	goto bC
bD:
	*(*int64)(unsafe.Add(a, uint32(ah+12))) = 2
	b3 = base.B2i32(uint32(F) < 5)
	goto bE
bF:
	if b3 != 0 {
		em = F
		en = b3
		eo = aX
		goto bL
	}
	ib = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ib&16777216 != 0 {
		goto bU
	}
	eh = 27749744
bV:
	b4 = ah + 16
	b5 = eh
	goto bG
bU:
	eh = 27749632
	goto bV
bH:
	m.StepsLeft = b - 1
	id = Fn9367(m, b4, b5, F)
	a = m.M
	b = m.StepsLeft
	ei = 1
	ie = m.G1
	if ie == ei {
		cV = F
		cW = ah
		cX = b4
		cY = b5
		cZ = ei
		goto h
	}
	ej = id
	goto bI
bJ:
	ih = *(*int32)(unsafe.Add(a, uint32(ah)))
	ek = ih | 32768
	*(*int32)(unsafe.Add(a, uint32(ah))) = ek
	el = ek
	goto bK
bM:
	et = ah
	goto n
bO:
	ik = *(*int32)(unsafe.Add(a, _consts[10]))
	cU = ik
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn5036(m, cU, 25356703, 0)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		cV = cU
		cW = eq
		cX = er
		cY = es
		cZ = 2
		goto h
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	eu = 0
	j = c + 16
	k = c + 44
	p = c + 48
	q = d + 20
	r = c + 28
	goto ab
ad:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak&8192 == 0 {
		goto bW
	}
	if int32(uint32(ak)>>15)&127 <= h {
		am = c
		an = d
		ao = g
		ap = ak
		aq = aC
		ar = aj
		ai = o
		as = b7
		at = h
		au = f
		av = g
		aw = j
		ax = k
		ay = p
		az = q
		aA = r
		goto b
	}
	aY = g
bX:
	s = *(*int32)(unsafe.Add(a, uint32(h<<2+aY)))
	if s&255 != 14 {
		goto bY
	}
bZ:
	aZ = 0
	iD = m.G0
	c1 = iD - 16
	if s == aZ {
		goto i
	}
	if s&3 != 0 {
		goto i
	}
	iE = *(*int32)(unsafe.Add(a, uint32(s)))
	if iE&31 != 20 {
		goto i
	}
	iF = *(*int32)(unsafe.Add(a, uint32(s+16)))
	aM = iF
p:
	c6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if c6 == 2 {
		am = c
		an = d
		ao = aM
		ap = ak
		aq = c6
		ar = aj
		ai = o
		as = s
		at = h
		au = f
		av = g
		aw = j
		ax = k
		ay = p
		az = q
		aA = r
		goto b
	}
	eB = aM + 16
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+1)))
	if iO&32 != 0 {
		goto b0
	}
	c7 = eB
b1:
	iQ = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	aD = c7 + iQ
	aE = c7
	ca = c6 + 20
	aN = e + 4
	J = s
	goto ae
bW:
	iA = *(*int32)(unsafe.Add(a, uint32(g)))
	if iA <= h {
		am = c
		an = d
		ao = c0
		ap = ak
		aq = aC
		ar = aj
		ai = o
		as = b7
		at = h
		au = f
		av = g
		aw = j
		ax = k
		ay = p
		az = q
		aA = r
		goto b
	}
	iB = *(*int32)(unsafe.Add(a, uint32(q)))
	aY = iB
	goto bX
bY:
	if s == 0 {
		bp = c
		bq = d
		br = aY
		bs = ak
		bt = aC
		bu = aj
		bv = o
		aP = s
		bw = h
		bx = f
		by = g
		bz = j
		bA = k
		bB = p
		bC = q
		bD = r
		goto f
	}
	if s&3 != 0 {
		bp = c
		bq = d
		br = aY
		bs = ak
		bt = aC
		bu = aj
		bv = o
		aP = s
		bw = h
		bx = f
		by = g
		bz = j
		bA = k
		bB = p
		bC = q
		bD = r
		goto f
	}
	iC = *(*int32)(unsafe.Add(a, uint32(s)))
	if iC&31 != 20 {
		bp = c
		bq = d
		br = aY
		bs = ak
		bt = aC
		bu = aj
		bv = o
		aP = s
		bw = h
		bx = f
		by = g
		bz = j
		bA = k
		bB = p
		bC = q
		bD = r
		goto f
	}
	goto bZ
i:
	if 44799 < uint32(s) {
		goto b2
	}
	ew = 8
b3:
	b8 = int32(uint32(s) >> (uint(ew) % 32))
	if b8 == 0 {
		c5 = aZ
		goto q
	}
	iG = *(*int32)(unsafe.Add(a, _consts[96]))
	if uint32(iG) <= uint32(b8) {
		c5 = aZ
		goto q
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = c2
	ex = c2 + 20
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(c2+16))))
	if iH&1 == 0 {
		goto b4
	}
	c3 = ex
b5:
	ey = int32(uint32(b8) >> 9)
	iJ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if uint32(iJ) <= uint32(ey) {
		b9 = aZ
		goto r
	}
	iK = *(*int32)(unsafe.Add(a, uint32(c3+4)))
	c4 = *(*int32)(unsafe.Add(a, uint32(iK+ey<<2)))
	if c4 == 0 {
		b9 = aZ
		goto r
	}
	ez = c4 + 20
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(c4+16))))
	if iL&1 == 0 {
		goto b6
	}
	eA = ez
b7:
	b9 = eA + b8&511<<3 + 8
r:
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = c1 + 12
	if b9 == 0 {
		goto b8
	}
	iN = *(*int32)(unsafe.Add(a, uint32(b9+4)))
	c5 = iN
q:
	aM = c5
	goto p
b2:
	ew = 12
	goto b3
b4:
	iI = *(*int32)(unsafe.Add(a, uint32(ex)))
	c3 = iI
	goto b5
b6:
	iM = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = iM
	goto b7
b8:
	aM = 0
	goto p
b0:
	iP = *(*int32)(unsafe.Add(a, uint32(eB)))
	c7 = iP
	goto b1
af:
	eC = 0
	iS = m.G1
	if iS == 2 {
		goto b9
	}
	c8 = ca
	c9 = aE
	da = aD
	a1 = aN
	eD = eC
ca:
	i2 = m.G1
	if i2 == 2 {
		goto cb
	}
	eE = eC
cc:
	i9 = m.G1
	if i9 == 0 {
		goto cd
	}
	a2 = c8
	al = eD
ce:
	jc = m.G1
	if jc == 0 {
		goto cf
	}
	dc = c9
	dd = da
cg:
	jd = m.G1
	eF = 0
	if base.B2i32(jd == eF)|base.B2i32(eE == eF) != 0 {
		goto ch
	}
	eG = a2
ci:
	jg = m.G1
	if jg == 0 {
		goto cj
	}
	eJ = eG
ck:
	a3 = eJ
d:
	ji = m.G1
	if ji == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	js = m.G1
	if js == 1 {
		K = c
		L = d
		N = aD
		O = aE
		P = ca
		Q = aN
		R = e
		S = o
		T = J
		U = h
		V = f
		W = g
		X = j
		Y = k
		Z = p
		aa = q
		ab = r
		ac = 4
		goto a
	}
	ad = eK
	goto ag
b9:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 20
	iW = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(iW)))
	iX = *(*int32)(unsafe.Add(a, uint32(a0)))
	iY = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	i0 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	i1 = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	c8 = iX
	c9 = iY
	da = iZ
	a1 = i0
	eD = i1
	goto ca
cm:
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = 0
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 4
	jo = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a2
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = al
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr + 20
	eK = 0
	goto s
cb:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 4
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	eE = i8
	goto cc
cd:
	ja = m.G0
	db = ja - 16
	m.G0 = db
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = 0
	jb = *(*int32)(unsafe.Add(a, uint32(c8+68)))
	a2 = jb
	al = db
	goto ce
cf:
	if a2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(al)+12)) = da
		*(*int32)(unsafe.Add(a, uint32(al)+8)) = c9
		dc = al + 8
		dd = al + 4
		goto cg
	}
	a3 = -217
	goto d
ch:
	m.StepsLeft = b - 1
	je = Fn9383(m, a2, dc, dd)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		goto cm
	}
	eG = je
	goto ci
cj:
	cb = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if cb == 0 {
		goto cn
	}
	eH = *(*int32)(unsafe.Add(a, uint32(cb+8)))
	switch eH {
	case 0:
		goto co
	case 1:
		goto cp
	default:
	}
	jh = *(*int32)(unsafe.Add(a, uint32(cb+20)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = jh
	eJ = eH
	goto ck
cn:
	a3 = -217
	goto d
cp:
	*(*int32)(unsafe.Add(a, uint32(a1))) = cb + 16
	a3 = 1
	goto d
co:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(a1))) = eI
	a3 = eI
	goto d
cl:
	m.G0 = al + 16
	eK = a3
	goto s
ah:
	if ad < 0 {
		am = c
		an = d
		ao = aD
		ap = aE
		aq = ad
		ar = aN
		ai = o
		as = J
		at = h
		au = f
		av = g
		aw = j
		ax = k
		ay = p
		az = q
		aA = r
		goto b
	}
	switch ad {
	case 0:
		am = c
		an = d
		ao = aD
		ap = aE
		aq = ad
		ar = aN
		ai = o
		as = J
		at = h
		au = f
		av = g
		aw = j
		ax = k
		ay = p
		az = q
		aA = r
		goto b
	case 1:
		goto cq
	default:
	}
	jw = *(*int32)(unsafe.Add(a, uint32(c)))
	eL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cc = eL + ad<<2 - 4
	de = ad
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jw&8192 != 0 {
		goto cs
	}
	eM = f
ct:
	eN = *(*int32)(unsafe.Add(a, uint32(cc)))
	jy = *(*int32)(unsafe.Add(a, uint32(eM+eN<<2)))
	if jy != -1 {
		dg = cc
		dh = f
		cd = de
		a5 = eN
		goto t
	}
	eO = cc - 4
	df = de - 1
	if 0 < df {
		cc = eO
		de = df
		goto cr
	}
	jz = *(*int32)(unsafe.Add(a, uint32(eL+(ad-1)<<2)))
	dg = eO
	dh = f
	cd = df
	a5 = jz
t:
	if a5 < 0 {
		am = c
		an = d
		ao = dg
		ap = dh
		aq = cd
		ar = a5
		ai = o
		as = J
		at = h
		au = f
		av = g
		aw = j
		ax = k
		ay = p
		az = q
		aA = r
		goto b
	}
	eP = 2
	a6 = eP
	a7 = base.B2i32(c == eP)
	ce = cd
	G = a5
	goto ai
cq:
	ju = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	dg = aD
	dh = aE
	cd = ad
	a5 = jv
	goto t
cs:
	jx = *(*int32)(unsafe.Add(a, uint32(k)))
	eM = jx
	goto ct
aj:
	if a7 != 0 {
		aF = a6
		aG = a7
		aH = ce
		aI = G
		goto c
	}
	jB = *(*int32)(unsafe.Add(a, uint32(j)))
	if jB == 0 {
		fn = c
		fo = d
		fp = a6
		fq = a7
		fr = ce
		fs = G
		ft = e
		fu = o
		fv = J
		fw = h
		fx = f
		fy = g
		fz = j
		fA = k
		fB = p
		fC = q
		fD = r
		goto az
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	jC = base.B2i32(a8 <= G)
	if a8 <= G {
		aF = a6
		aG = a8
		aH = jC
		aI = G
		goto c
	}
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if jD&32 == 0 {
		goto cu
	}
	eR = 2
	jE = *(*int32)(unsafe.Add(a, uint32(k)))
	cf = *(*int32)(unsafe.Add(a, uint32(jE+G<<(uint(eR)%32))))
	jF = base.B2i32(cf == -1)
	if cf == -1 {
		aF = eR
		aG = jF
		aH = cf
		aI = G
		goto c
	}
	jG = *(*int32)(unsafe.Add(a, uint32(p)))
	dj = cf
	eS = jG
cv:
	eT = G << 2
	jH = *(*int32)(unsafe.Add(a, uint32(eS+eT)))
	jI = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cg = jH - dj
	ch = jI
	ci = dj
	dk = eT
	goto ak
cu:
	eQ = 2
	di = *(*int32)(unsafe.Add(a, uint32(f+G<<(uint(eQ)%32))))
	if di == -1 {
		aF = eQ
		aG = a8
		aH = di
		aI = G
		goto c
	}
	dj = di
	eS = f + a8<<2
	goto cv
al:
	jK = m.G1
	if jK == 2 {
		goto cw
	}
	cj = ch
	dm = ci
	ck = cg
cx:
	jS = m.G1
	if jS == 2 {
		goto cy
	}
	dn = 0
cz:
	jZ = m.G1
	eU = 0
	if base.B2i32(jZ == eU)|base.B2i32(dn == eU) != 0 {
		goto cA
	}
	cl = ck
cB:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(dn == 1) != 0 {
		goto cC
	}
cD:
	j4 = m.G1
	if j4 == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ke = m.G1
	if ke == 1 {
		K = c
		L = d
		N = cg
		O = ch
		P = ci
		Q = dk
		R = e
		S = o
		T = J
		U = h
		V = f
		W = g
		X = j
		Y = k
		Z = p
		aa = q
		ab = r
		ac = 5
		goto a
	}
	eZ = eY
	goto am
cw:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 12
	jO = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = *(*int32)(unsafe.Add(a, uint32(dl)))
	jQ = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	cj = jP
	dm = jQ
	ck = jR
	goto cx
v:
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = eX
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 4
	ka = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(do))) = cj
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = dm
	*(*int32)(unsafe.Add(a, uint32(do)+8)) = eW
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 12
	eY = 0
	goto u
cy:
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV - 4
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	dn = jY
	goto cz
cA:
	m.StepsLeft = b - 1
	j0 = Fn9591(m, cj, dm, ck)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		eW = ck
		eX = 0
		goto v
	}
	cl = j0
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn9571(m, cl, cj)
	a = m.M
	b = m.StepsLeft
	eV = 1
	j3 = m.G1
	if j3 == eV {
		eW = cl
		eX = eV
		goto v
	}
	goto cD
cE:
	eY = cl
	goto u
an:
	m.StepsLeft = b - 1
	kg = Fn5990(m, o, J, aF)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		K = c
		L = d
		N = aF
		O = aG
		P = aH
		Q = aI
		R = e
		S = o
		T = J
		U = h
		V = f
		W = g
		X = j
		Y = k
		Z = p
		aa = q
		ab = r
		ac = 6
		goto a
	}
	dp = kg
	goto ao
ap:
	c0 = dp
	ev = aG
	aC = aH
	aj = aI
	b7 = J
	h = h + 1
	goto ac
aq:
	e0 = 0
	kk = m.G1
	if kk == 2 {
		goto cF
	}
	e1 = e0
cG:
	kr = m.G1
	if kr == 2 {
		goto cH
	}
	e2 = e0
cI:
	ky = m.G1
	if ky == 0 {
		goto cJ
	}
	cC = e1
cK:
	kA = m.G1
	e3 = 0
	if base.B2i32(kA == e3)|base.B2i32(e2 == e3) != 0 {
		goto cL
	}
	dq = cC
cM:
	kD = m.G1
	if kD == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	kO = m.G1
	if kO == 1 {
		K = cm
		L = cn
		N = co
		O = cp
		P = cq
		Q = cr
		R = e
		S = cs
		T = ct
		U = cu
		V = cv
		W = cw
		X = cx
		Y = cy
		Z = cz
		aa = cA
		ab = cB
		ac = 7
		goto a
	}
	e6 = e5
	goto ar
cF:
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn - 4
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	e1 = kq
	goto cG
cO:
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = 0
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	e4 = 4
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + e4
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = cC
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + e4
	e5 = 0
	goto w
cH:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 4
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	e2 = kx
	goto cI
cJ:
	kz = *(*int32)(unsafe.Add(a, _consts[95]))
	cC = kz
	goto cK
cL:
	m.StepsLeft = b - 1
	kB = Fn5602(m, cC, 8, 40)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		goto cO
	}
	dq = kB
	goto cM
cN:
	*(*int64)(unsafe.Add(a, uint32(dq+12))) = 2
	e5 = dq
	goto w
as:
	m.G0 = e + 16
	m.StepsLeft = b
	return ai
at:
	e7 = 0
	kR = m.G1
	if kR == 2 {
		goto cP
	}
	bo = aO
	ds = 7
	e8 = e7
cQ:
	kZ = m.G1
	if kZ == 2 {
		goto cR
	}
	dt = e7
cS:
	k6 = m.G1
	k7 = m.G1
	if k7 != 0 {
		goto cT
	}
	cD = base.B2i32(bo != 10)
cU:
	if cD != 0 {
		goto cV
	}
	e9 = 1
cW:
	if e9 != 0 {
		goto cX
	}
cY:
	lb = m.G1
	if lb == 0 {
		goto cZ
	}
	du = cD
c0:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(dt == 1) != 0 {
		goto c1
	}
c2:
	lf = m.G1
	if lf == 0 {
		goto c3
	}
c4:
	lp = m.G1
	if lp == 1 {
		K = a9
		L = aO
		N = ba
		O = bb
		P = bc
		Q = bd
		R = e
		S = be
		T = bf
		U = bg
		V = bh
		W = bi
		X = bj
		Y = bk
		Z = bl
		aa = bm
		ab = bn
		ac = 8
		goto a
	}
	goto au
cP:
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU - 12
	kV = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(kV)))
	kW = *(*int32)(unsafe.Add(a, uint32(dr)))
	kX = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	kY = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	bo = kW
	ds = kX
	e8 = kY
	goto cQ
x:
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = fe
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk + 4
	ll = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = bo
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(dv)+8)) = fd
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 12
	goto c4
cR:
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 - 4
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	dt = k5
	goto cS
cT:
	cD = e8
	goto cU
cV:
	e9 = k6
	goto cW
cX:
	k8 = m.G1
	fa = 0
	if base.B2i32(k8 == fa)|base.B2i32(dt == fa) != 0 {
		goto c5
	}
c6:
	la = m.G1
	if la == 0 {
		goto c7
	}
	goto cY
c5:
	fb = 0
	m.StepsLeft = b - 1
	Fn5066(m, 25280635, fb)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		fd = cD
		fe = fb
		goto x
	}
	goto c6
c7:
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	m.StepsLeft = b - 1
	lc = Fn5080(m, bo)
	a = m.M
	b = m.StepsLeft
	du = lc
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn5079(m, bo, du, ds)
	a = m.M
	b = m.StepsLeft
	fc = 1
	le = m.G1
	if le == fc {
		fd = du
		fe = fc
		goto x
	}
	goto c2
c3:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	ff = 0
	ls = m.G1
	if ls == 2 {
		goto c8
	}
	bE = aP
	dx = 20
	fg = ff
c9:
	lA = m.G1
	if lA == 2 {
		goto da
	}
	dy = ff
db:
	lH = m.G1
	lI = m.G1
	if lI != 0 {
		goto dc
	}
	cE = base.B2i32(bE != 10)
dd:
	if cE != 0 {
		goto de
	}
	fh = 1
df:
	if fh != 0 {
		goto dg
	}
dh:
	lM = m.G1
	if lM == 0 {
		goto di
	}
	dz = cE
dj:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(dy == 1) != 0 {
		goto dk
	}
dl:
	lQ = m.G1
	if lQ == 0 {
		goto dm
	}
dn:
	l2 = m.G1
	if l2 == 1 {
		K = bp
		L = bq
		N = br
		O = bs
		P = bt
		Q = bu
		R = e
		S = bv
		T = aP
		U = bw
		V = bx
		W = by
		X = bz
		Y = bA
		Z = bB
		aa = bC
		ab = bD
		ac = 9
		goto a
	}
	goto ax
c8:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 12
	lw = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(lw)))
	lx = *(*int32)(unsafe.Add(a, uint32(dw)))
	ly = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	lz = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	bE = lx
	dx = ly
	fg = lz
	goto c9
y:
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = fm
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + 4
	lW = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = bE
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = dx
	*(*int32)(unsafe.Add(a, uint32(dA)+8)) = fl
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ + 12
	goto dn
da:
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD - 4
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	dy = lG
	goto db
dc:
	cE = fg
	goto dd
de:
	fh = lH
	goto df
dg:
	lJ = m.G1
	fi = 0
	if base.B2i32(lJ == fi)|base.B2i32(dy == fi) != 0 {
		goto do
	}
dp:
	lL = m.G1
	if lL == 0 {
		goto dq
	}
	goto dh
do:
	fj = 0
	m.StepsLeft = b - 1
	Fn5066(m, 25280635, fj)
	a = m.M
	b = m.StepsLeft
	lK = m.G1
	if lK == 1 {
		fl = cE
		fm = fj
		goto y
	}
	goto dp
dq:
	base.Wasm_trap_unreachable()
	for {
	}
di:
	m.StepsLeft = b - 1
	lN = Fn5080(m, bE)
	a = m.M
	b = m.StepsLeft
	dz = lN
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn5079(m, bE, dz, dx)
	a = m.M
	b = m.StepsLeft
	fk = 1
	lP = m.G1
	if lP == fk {
		fl = dz
		fm = fk
		goto y
	}
	goto dl
dm:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	l5 = *(*int32)(unsafe.Add(a, _consts[0]))
	dB = l5
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5036(m, dB, 25299985, 0)
	a = m.M
	b = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		K = dB
		L = fo
		N = fp
		O = fq
		P = fr
		Q = fs
		R = ft
		S = fu
		T = fv
		U = fw
		V = fx
		W = fy
		X = fz
		Y = fA
		Z = fB
		aa = fC
		ab = fD
		ac = 10
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var bb, bc, Y, bd, Z, t, aa, ab, G, ac, ad, be, ae, af, H, ag int32
	var ah, ai, aj, bf, b, c, d, g, I, i, J, K, u, L, ak, al int32
	var am, an, ao, ap, aq, ar, bg, as, v, at, au, av, aw, ax, ay, az int32
	var aA, bh, N, O, w, P, aB, aC, aD, aE, aF, aG, bi, aH, aI, aJ int32
	var x, aK, aL, aM, aN, aO, bj, aP, aQ, aR, j, y, z, A, k, B int32
	var C, l, D, n, Q, bk, bl, bm, aS, aT, R, o, S, aU, aV, bn int32
	var bo, aW, aX, T, p, U, aY, aZ, bp, bq, a0, V, E, F, a1, br int32
	var bs, a2, a3, W, q, a4, a5, bt, bu, a6, a7, X, r, a8, a9, ba int32
	var h, s, e int32
	_, _, _, _, _, _ = bc, bm, bo, bq, bs, bu
	if l0 == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(l1) < uint32(ab) {
		goto j
	}
	if uint32(l1) <= uint32(ab) {
		e = l0
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[99]))
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ag != 0 {
		goto k
	}
	ah = 0
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ai != 0 {
		goto m
	}
	aj = 0
n:
	m.StepsLeft = f - 1
	bf = Fn9317(m, aj, l1, l2)
	a = m.M
	f = m.StepsLeft
	b = H
	c = ah
	d = bf
o:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if I&67108864 == 0 {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, _consts[98]))
	if uint32(br-16777215) < 4278190080 {
		e = 0
		goto a
	}
	bs = 28507264
	a2 = *(*int32)(unsafe.Add(a, _consts[98]))
	a3 = 1
	*(*int32)(unsafe.Add(a, _consts[98])) = a2 + a3
	W = 4
	q = b + a2<<(uint(W)%32)
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	*(*int32)(unsafe.Add(a, uint32(q+W))) = I
	a4 = *(*int32)(unsafe.Add(a, _consts[99]))
	if c != 0 {
		goto q
	}
	a5 = 0
r:
	*(*int32)(unsafe.Add(a, uint32(q+8))) = a5
	if d == 0 {
		ba = q
		goto h
	}
	h = q
	s = (d-a4)>>4 + 1
d:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = s
	e = h
a:
	m.StepsLeft = f
	return e
i:
	bb = *(*int32)(unsafe.Add(a, _consts[98]))
	if uint32(bb-16777215) < 4278190080 {
		e = 0
		goto a
	}
	bc = 28507264
	Y = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = Y + 1
	bd = *(*int32)(unsafe.Add(a, _consts[99]))
	Z = 4
	t = bd + Y<<(uint(Z)%32)
	*(*int32)(unsafe.Add(a, uint32(t))) = l1
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(t+8))) = aa
	*(*int32)(unsafe.Add(a, uint32(t+Z))) = l2 | 67108864
	h = t
	s = aa
	goto d
j:
	G = *(*int32)(unsafe.Add(a, _consts[99]))
	ac = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ac != 0 {
		goto s
	}
	ad = 0
t:
	m.StepsLeft = f - 1
	be = Fn9317(m, ad, l1, l2)
	a = m.M
	f = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ae != 0 {
		goto u
	}
	af = 0
v:
	b = G
	c = be
	d = af
	goto o
s:
	ad = G + ac<<4 - 16
	goto t
u:
	af = G + ae<<4 - 16
	goto v
k:
	ah = H + ag<<4 - 16
	goto l
m:
	aj = H + ai<<4 - 16
	goto n
h:
	h = ba
	s = 0
	goto d
b:
	bt = *(*int32)(unsafe.Add(a, _consts[98]))
	if uint32(bt-16777215) < 4278190080 {
		e = 0
		goto a
	}
	bu = 28507264
	a6 = *(*int32)(unsafe.Add(a, _consts[98]))
	a7 = 1
	*(*int32)(unsafe.Add(a, _consts[98])) = a6 + a7
	X = 4
	r = b + a6<<(uint(X)%32)
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r+X))) = i
	a8 = *(*int32)(unsafe.Add(a, _consts[99]))
	if c != 0 {
		goto w
	}
	a9 = 0
x:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = a9
	if d == 0 {
		ba = r
		goto h
	}
	h = r
	s = (d-a8)>>4 + 1
	goto d
p:
	i = I & -67108865
	if c == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if J&67108864 == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+8)))
	u = b + K<<4
	L = u - 16
	if K == 0 {
		goto e
	}
	if L == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u-12)))
	if ak&67108864 == 0 {
		goto e
	}
	al = 4
	am = *(*int32)(unsafe.Add(a, uint32(u-al)))
	if am != 0 {
		goto y
	}
	an = 0
z:
	ao = *(*int32)(unsafe.Add(a, uint32(u-8)))
	if ao != 0 {
		goto A
	}
	ap = 0
B:
	aq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aq != 0 {
		goto C
	}
	ar = 0
D:
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	j = d
	y = i
	z = bg
	A = c
	k = an
	B = g
	C = J
	l = ap
	D = ak & -67108865
	n = ar
f:
	Q = 0
	bk = *(*int32)(unsafe.Add(a, _consts[98]))
	if uint32(bk-16777215) < 4278190080 {
		e = Q
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	bm = 28507264
	aS = *(*int32)(unsafe.Add(a, _consts[98]))
	aT = 1
	*(*int32)(unsafe.Add(a, _consts[98])) = aS + aT
	R = 4
	o = b + aS<<(uint(R)%32)
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	*(*int32)(unsafe.Add(a, uint32(o+R))) = D
	S = *(*int32)(unsafe.Add(a, _consts[99]))
	if k != 0 {
		goto E
	}
	aU = 0
F:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = aU
	if l != 0 {
		goto G
	}
	aV = 0
H:
	*(*int32)(unsafe.Add(a, uint32(o+8))) = aV
	bn = *(*int32)(unsafe.Add(a, _consts[98]))
	if uint32(bn-16777215) < 4278190080 {
		e = Q
		goto a
	}
	bo = 28507264
	aW = *(*int32)(unsafe.Add(a, _consts[98]))
	aX = 1
	*(*int32)(unsafe.Add(a, _consts[98])) = aW + aX
	T = 4
	p = S + aW<<(uint(T)%32)
	*(*int32)(unsafe.Add(a, uint32(p))) = B
	*(*int32)(unsafe.Add(a, uint32(p+T))) = y
	U = *(*int32)(unsafe.Add(a, _consts[99]))
	if j != 0 {
		goto I
	}
	aY = 0
J:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = aY
	if n != 0 {
		goto K
	}
	aZ = 0
L:
	*(*int32)(unsafe.Add(a, uint32(p+8))) = aZ
	bp = *(*int32)(unsafe.Add(a, _consts[98]))
	if uint32(bp-16777215) < 4278190080 {
		e = Q
		goto a
	}
	bq = 28507264
	a0 = *(*int32)(unsafe.Add(a, _consts[98]))
	V = 1
	*(*int32)(unsafe.Add(a, _consts[98])) = a0 + V
	E = 4
	F = U + a0<<(uint(E)%32)
	*(*int32)(unsafe.Add(a, uint32(F))) = bl
	*(*int32)(unsafe.Add(a, uint32(F+E))) = C
	a1 = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = (o-a1)>>(uint(E)%32) + V
	h = F
	s = (p-a1)>>(uint(E)%32) + V
	goto d
c:
	if d == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if N&67108864 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+8)))
	w = b + O<<4
	P = w - 16
	if O == 0 {
		goto g
	}
	if P == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w-12)))
	if aB&67108864 == 0 {
		goto g
	}
	aC = 4
	aD = *(*int32)(unsafe.Add(a, uint32(w-aC)))
	if aD != 0 {
		goto M
	}
	aE = 0
N:
	aF = *(*int32)(unsafe.Add(a, uint32(w-8)))
	if aF != 0 {
		goto O
	}
	aG = 0
P:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aH != 0 {
		goto Q
	}
	aI = 0
R:
	j = aI
	y = N & -67108865
	z = g
	A = P
	k = aG
	B = bi
	C = aB
	l = c
	D = i
	n = aE
	goto f
e:
	as = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if as == 0 {
		goto c
	}
	v = b + as<<4
	at = v - 16
	if at == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(v-12)))
	if au&67108864 == 0 {
		goto c
	}
	if K != 0 {
		goto S
	}
	av = 0
T:
	aw = 4
	ax = *(*int32)(unsafe.Add(a, uint32(v-aw)))
	if ax != 0 {
		goto U
	}
	ay = 0
V:
	az = *(*int32)(unsafe.Add(a, uint32(v-8)))
	if az != 0 {
		goto W
	}
	aA = 0
X:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	j = d
	y = i
	z = bh
	A = at
	k = aA
	B = g
	C = au
	l = av
	D = J & -67108865
	n = ay
	goto f
y:
	an = b + am<<(uint(al)%32) - 16
	goto z
A:
	ap = b + ao<<4 - 16
	goto B
C:
	ar = b + aq<<4 - 16
	goto D
S:
	av = L
	goto T
U:
	ay = b + ax<<(uint(aw)%32) - 16
	goto V
W:
	aA = b + az<<4 - 16
	goto X
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aJ == 0 {
		goto b
	}
	x = b + aJ<<4
	aK = x - 16
	if aK == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x-12)))
	if aL&67108864 == 0 {
		goto b
	}
	if O != 0 {
		goto Y
	}
	aM = 0
Z:
	aN = *(*int32)(unsafe.Add(a, uint32(x-8)))
	if aN != 0 {
		goto aa
	}
	aO = 0
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(aK)))
	aP = 4
	aQ = *(*int32)(unsafe.Add(a, uint32(x-aP)))
	if aQ != 0 {
		goto ac
	}
	aR = 0
ad:
	j = aR
	y = aL & -67108865
	z = g
	A = d
	k = aM
	B = bj
	C = N
	l = c
	D = i
	n = aO
	goto f
M:
	aE = b + aD<<(uint(aC)%32) - 16
	goto N
O:
	aG = b + aF<<4 - 16
	goto P
Q:
	aI = b + aH<<4 - 16
	goto R
Y:
	aM = P
	goto Z
aa:
	aO = b + aN<<4 - 16
	goto ab
ac:
	aR = b + aQ<<(uint(aP)%32) - 16
	goto ad
E:
	aU = (k-S)>>(uint(R)%32) + aT
	goto F
G:
	aV = (l-S)>>4 + 1
	goto H
I:
	aY = (j-U)>>(uint(T)%32) + aX
	goto J
K:
	aZ = (n-U)>>4 + 1
	goto L
q:
	a5 = (c-a4)>>(uint(W)%32) + a3
	goto r
w:
	a9 = (c-a8)>>(uint(X)%32) + a7
	goto x
}
func Fn9630(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, cs, ct, cu, cv, cw, u, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var cG, b, C, a8, K, a9, L, N, O, P, Q, cH, cI, cJ, cK, cL int32
	var cM, cN, g, cO, ba, z, ad, cP, ae, cQ, bb, cR, bc, aE, cS, bd int32
	var cT, G, cU, cV, cW, cX, cY, cZ, c0, c1, R, c2, c3, c4, c5, c6 int32
	var c7, c8, be, c9, da, db, aF, dc, bf, bg, dd, de, df, dg, dh, di int32
	var dj, bh, dk, dl, dm, dn, do, bi, dp, dq, bj, dr, ds, dt, du, dv int32
	var dw, dx, D, dy, dz, dA, dB, dC, dD, dE, aG, dF, aH, dG, dH, bk int32
	var bl, bm, aI, dI, bn, dJ, dK, dL, bo, dM, dN, bp, dO, dP, dQ, dR int32
	var dS, bq, dT, dU, dV, dW, dX, dY, dZ, d0, br, E, bs, d1, aJ, d2 int32
	var bt, aK, bu, aL, bv, d3, aM, bw, d4, d5, d6, aN, bx, d, af, aO int32
	var e, S, A, h, T, v, d7, by, bz, ag, ah, d8, bA, d9, ea, eb int32
	var bB, ai, ec, bC, bD, ed, ee, aP, bE, ef, bF, bG, bH, aj, eg, ak int32
	var eh, ei, bI, al, aQ, H, I, ej, bJ, bK, am, an, ek, bL, el, em int32
	var en, bM, ao, eo, bN, bO, ep, eq, aR, er, es, bP, bQ, ap, U, et int32
	var bR, aS, aT, F, eu, ev, bS, aq, ew, bT, V, ar, ex, bU, aU, ey int32
	var bV, bW, bX, aV, W, i, as, ez, bY, bZ, at, au, eA, b0, eB, eC int32
	var eD, b1, av, eE, b2, b3, eF, eG, aW, eH, b4, aw, w, eI, eJ, eK int32
	var f, eL, eM, eN, b5, b6, ax, b7, b8, eO, eP, eQ, b9, ay, eR, ca int32
	var eS, eT, eU, eV, eW, cb, eX, eY, B, az, eZ, e0, e1, e2, e3, e4 int32
	var e5, X, e6, aX, e7, e8, cc, cd, ce, aY, e9, cf, fa, fb, fc, cg int32
	var fd, fe, ff, fg, fh, fi, fj, aA, fk, fl, fm, fn, fo, fp, ch, fq int32
	var fr, fs, ft, fu, fv, J, aZ, fw, fx, Y, Z, aa, ab, fy, fz, ci int32
	var cj, aB, a0, a1, a2, a3, fA, ck, a4, ac, aC, fB, fC, fD, cl, cm int32
	var aD, cn, co, fE, fF, fG, cp, a5, fH, cq, cr, fI, fJ, a6, a7, fK int32
	var fL, fM, j, k, l, n, o, p, q, r, s, t, fN, fO, fP, fQ int32
	var fR, fS, x, fT, fU, fV int32
	_ = fc
	y = 0
	cs = m.G1
	if cs == 2 {
		goto u
	}
	b = l0
	C = l1
	a8 = y
	K = y
	a9 = y
	L = y
	N = y
	O = y
	P = y
	Q = y
v:
	cH = m.G1
	if cH == 2 {
		goto w
	}
	g = y
x:
	cO = m.G1
	if cO == 0 {
		goto y
	}
	z = a8
	ad = a9
z:
	cP = m.G1
	if cP == 0 {
		goto A
	}
	ae = ad
B:
	cQ = m.G1
	if cQ == 0 {
		goto C
	}
	aE = ae
D:
	cS = m.G1
	bd = 0
	if base.B2i32(cS == bd)|base.B2i32(g == bd) != 0 {
		goto E
	}
F:
	G = aE
h:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(g == 1) != 0 {
		goto G
	}
H:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(g == 2) != 0 {
		goto I
	}
J:
	dZ = m.G1
	if dZ == 0 {
		goto K
	}
	br = z
L:
	E = br
	bs = G
M:
	d1 = m.G1
	if d1 == 0 {
		goto N
	}
	d = C
	af = E
	aO = K
	e = bs
	S = L
	A = N
	h = O
	T = P
	v = Q
O:
	d7 = m.G1
	if d7 == 0 {
		goto P
	}
	ag = af
	ah = aO
Q:
	d8 = m.G1
	if ah != 0 {
		goto R
	}
	bA = 1
S:
	if bA != 0 {
		goto T
	}
	ai = ag
U:
	ec = m.G1
	if ec == 0 {
		goto V
	}
	bF = ai
	bG = ah
W:
	bH = bF
	aj = bG
X:
	eg = m.G1
	if eg != 0 {
		goto Y
	}
	ak = base.B2i32(S < d+aj)
Z:
	eh = m.G1
	if eh == 0 {
		goto aa
	}
	al = ak
	aQ = aj
	H = S
	I = T
ab:
	ej = m.G1
	if ej == 0 {
		goto ac
	}
	am = al
	an = aQ
ad:
	ek = m.G1
	if an != 0 {
		goto ae
	}
	bL = 1
af:
	if bL != 0 {
		goto ag
	}
	ao = am
ah:
	eo = m.G1
	if eo == 0 {
		goto ai
	}
	bP = ao
	bQ = an
aj:
	ap = bP
	U = bQ
ak:
	et = m.G1
	if et == 0 {
		goto al
	}
	bR = ap
	aS = U
	aT = H
	F = I
am:
	eu = m.G1
	if eu == 0 {
		goto an
	}
	aq = bR
ao:
	ew = m.G1
	if ew == 0 {
		goto ap
	}
	aV = aq
	W = aS
	i = aT
	as = A
aq:
	ez = m.G1
	if ez == 0 {
		goto ar
	}
	at = aV
	au = as
as:
	eA = m.G1
	if au != 0 {
		goto at
	}
	b0 = 1
au:
	if b0 != 0 {
		goto av
	}
	av = at
aw:
	eE = m.G1
	if eE == 0 {
		goto ax
	}
	b4 = av
ay:
	aw = b4
	w = au
az:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(g == 6) != 0 {
		goto aA
	}
	f = aw
aB:
	eL = m.G1
	eM = m.G1
	if eM != 0 {
		goto aC
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b)))
	b5 = 127
	b6 = int32(uint32(eN)>>22) & b5
	ax = b6
	b7 = base.B2i32(b6 != b5)
aD:
	if b7 != 0 {
		goto aE
	}
	b8 = 1
aF:
	if b8 != 0 {
		goto aG
	}
	ay = ax
aH:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(g == 8) != 0 {
		goto aI
	}
aJ:
	fu = m.G1
	if fu == 0 {
		goto aK
	}
	aZ = ay
aL:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(g == 9) != 0 {
		goto aM
	}
aN:
	Y = f
	Z = aZ
	aa = i
	ab = w
b:
	fy = m.G1
	if fy == 0 {
		goto aO
	}
	cj = Y
aP:
	aB = cj
	a0 = Z
	a1 = aa
	a2 = ab
	a3 = F
k:
	fA = m.G1
	if fA == 0 {
		goto aQ
	}
	a4 = d
	ac = aB
	aC = e
aR:
	fB = m.G1
	fC = m.G1
	if fC != 0 {
		goto aS
	}
	if aC == 0 {
		goto aT
	}
	cl = 127
	cm = int32(uint32(a4)>>22) & cl
	aD = cm
	cn = base.B2i32(cm != cl)
aU:
	if cn != 0 {
		goto aV
	}
	co = 1
aW:
	if co != 0 {
		goto aX
	}
	a5 = aD
aY:
	fH = m.G1
	if fH == 0 {
		goto aZ
	}
c:
	fL = m.G1
	if fL == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 40
	cw = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(u)))
	cy = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cD = *(*int32)(unsafe.Add(a, uint32(u)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(u)+32))
	cF = *(*int32)(unsafe.Add(a, uint32(u)+36))
	cG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b = cx
	C = cG
	a8 = cy
	K = cz
	a9 = cA
	L = cB
	N = cC
	O = cD
	P = cE
	Q = cF
	goto v
a:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = t
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(x))) = b
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = s
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 40
	m.StepsLeft = c
	return 0
w:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	g = cN
	goto x
y:
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	z = ba
	ad = base.B2i32(ba&542720 == 0)
	goto z
A:
	if ad != 0 {
		E = z
		bs = ad
		goto M
	}
	ae = base.B2i32(b == 0)
	goto B
C:
	if ae != 0 {
		G = ae
		goto h
	}
	bb = b & 3
	if bb != 0 {
		G = bb
		goto h
	}
	cR = base.B2i32(z&16415 != 16389)
	if z&16415 != 16389 {
		G = cR
		goto h
	}
	bc = z & -16411
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	aE = bc
	goto D
E:
	m.StepsLeft = c - 1
	Fn5182(m, b)
	a = m.M
	c = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		j = C
		k = z
		l = K
		n = aE
		o = L
		p = N
		q = O
		r = P
		s = Q
		t = 0
		goto a
	}
	goto F
G:
	cV = m.G1
	if cV == 2 {
		goto a1
	}
	R = b
a2:
	c2 = m.G1
	if c2 == 2 {
		goto a3
	}
	be = 0
a4:
	c9 = m.G1
	if c9 == 0 {
		goto a5
	}
	aF = R
a6:
	dc = m.G1
	bf = 0
	if base.B2i32(dc == bf)|base.B2i32(be == bf) != 0 {
		goto a7
	}
a8:
	de = m.G1
	if de == 0 {
		goto a9
	}
d:
	bi = 1
	dp = m.G1
	if dp == bi {
		j = C
		k = z
		l = K
		n = G
		o = L
		p = N
		q = O
		r = P
		s = Q
		t = bi
		goto a
	}
	goto H
a1:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	R = c1
	goto a2
ba:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = bg
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	bh = 4
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + bh
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = aF
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + bh
	goto d
a3:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	be = c8
	goto a4
a5:
	if R == 0 {
		goto d
	}
	if R&3 != 0 {
		goto d
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	if da&8 == 0 {
		goto d
	}
	db = *(*int32)(unsafe.Add(a, _consts[34]))
	aF = db
	goto a6
a7:
	bg = 0
	m.StepsLeft = c - 1
	Fn5036(m, aF, 25291298, bg)
	a = m.M
	c = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		goto ba
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bj = 0
	dr = m.G1
	if dr == 2 {
		goto bb
	}
	D = b
bc:
	dy = m.G1
	if dy == 2 {
		goto bd
	}
	aG = bj
be:
	dF = m.G1
	if dF != 0 {
		goto bf
	}
	aH = base.B2i32(D == 0)
bg:
	dG = m.G1
	dH = m.G1
	if dH != 0 {
		goto bh
	}
	if aH != 0 {
		goto i
	}
	if D&3 != 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if bk&2048 != 0 {
		goto i
	}
	bl = base.B2i32(bk&16415 != 16389)
bi:
	if bl != 0 {
		goto bj
	}
	bm = 1
bk:
	aI = 0
	dI = m.G1
	if base.B2i32(dI == aI)|base.B2i32(aG == aI) != 0 {
		goto bl
	}
	bn = aI
bm:
	if bn != 0 {
		goto bn
	}
bo:
	dK = m.G1
	if dK == 0 {
		goto l
	}
i:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(aG == 1) != 0 {
		goto bp
	}
bq:
	dN = m.G1
	if dN == 0 {
		goto br
	}
l:
	dY = m.G1
	if dY == 1 {
		j = C
		k = z
		l = K
		n = G
		o = L
		p = N
		q = O
		r = P
		s = Q
		t = 2
		goto a
	}
	goto J
bb:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	D = dx
	goto bc
m:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = bp
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bq = 4
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + bq
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = D
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + bq
	goto l
bd:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	aG = dE
	goto be
bf:
	aH = bj
	goto bg
bh:
	bl = aH
	goto bi
bj:
	bm = dG
	goto bk
bl:
	bn = bm
	goto bm
bn:
	m.StepsLeft = c - 1
	Fn9517(m, D)
	a = m.M
	c = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		bp = 0
		goto m
	}
	goto bo
bp:
	m.StepsLeft = c - 1
	Fn5180(m, D)
	a = m.M
	c = m.StepsLeft
	bo = 1
	dM = m.G1
	if dM == bo {
		bp = bo
		goto m
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)))
	br = d0
	goto L
N:
	aJ = b + 16
	if E&8192 != 0 {
		goto bs
	}
	bt = aJ
bt:
	aK = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bu = b & 3
	if C < aK {
		goto bu
	}
	aL = aK
bv:
	if b == 0 {
		goto e
	}
	if bu != 0 {
		goto e
	}
	if E&31 != 26 {
		goto e
	}
	if E&127002 == 53274 {
		goto e
	}
	if E&131072 != 0 {
		goto bw
	}
	bv = 1610612736
bx:
	aM = bv
by:
	bw = 66584576
	if aM&bw != bw {
		goto bz
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(d4+16))))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)))
	aN = d6
	bx = d5
bA:
	d = aK - aL
	af = aN
	aO = 1
	e = aJ
	S = bx - 16
	A = bt
	h = aL
	T = base.B2i32(uint32(aN&532676608) < 12582912)
	v = bu
	goto O
bs:
	d2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bt = d2
	goto bt
bu:
	aL = C
	goto bv
e:
	d3 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aM = d3
	goto by
bw:
	bv = 1879048193
	goto bx
bz:
	aN = E
	bx = int32(uint32(aM)>>17)&508 + 12
	goto bA
P:
	if T != 0 {
		bH = af
		aj = aO
		goto X
	}
	by = 127
	bz = int32(uint32(af)>>22) & by
	ag = bz
	ah = base.B2i32(bz != by)
	goto Q
R:
	bA = d8
	goto S
T:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(g == 3) != 0 {
		goto bB
	}
	bB = ag
bC:
	ai = bB
	goto U
bB:
	m.StepsLeft = c - 1
	ea = Fn4561(m, b)
	a = m.M
	c = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		j = d
		k = ag
		l = ah
		n = e
		o = S
		p = A
		q = h
		r = T
		s = v
		t = 3
		goto a
	}
	bB = ea
	goto bC
V:
	bC = 0
	if ai < bC {
		aP = bC
		goto n
	}
	bD = ai & 16777215
	ed = *(*int32)(unsafe.Add(a, _consts[77]))
	if ed <= bD {
		aP = 0
		goto n
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bD<<4)+uint32(_consts[78])))
	aP = ee
n:
	bE = aP + 12
	ef = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = bE
	bG = ef
	goto W
Y:
	ak = bH
	goto Z
aa:
	if ak != 0 {
		bR = ak
		aS = aj
		aT = S
		F = T
		goto am
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	al = bI
	aQ = 1
	H = ei
	I = base.B2i32(uint32(bI&532676608) < 12582912)
	goto ab
ac:
	if I != 0 {
		ap = al
		U = aQ
		goto ak
	}
	bJ = 127
	bK = int32(uint32(al)>>22) & bJ
	am = bK
	an = base.B2i32(bK != bJ)
	goto ad
ae:
	bL = ek
	goto af
ag:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(g == 4) != 0 {
		goto bD
	}
	bM = am
bE:
	ao = bM
	goto ah
bD:
	m.StepsLeft = c - 1
	em = Fn4561(m, b)
	a = m.M
	c = m.StepsLeft
	en = m.G1
	if en == 1 {
		j = d
		k = am
		l = an
		n = e
		o = H
		p = A
		q = h
		r = I
		s = v
		t = 4
		goto a
	}
	bM = em
	goto bE
ai:
	bN = 0
	if ao < bN {
		aR = bN
		goto o
	}
	bO = ao & 16777215
	ep = *(*int32)(unsafe.Add(a, _consts[77]))
	if ep <= bO {
		aR = 0
		goto o
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bO<<4)+uint32(_consts[78])))
	aR = eq
o:
	er = *(*int32)(unsafe.Add(a, uint32(aR+12)))
	es = *(*int32)(unsafe.Add(a, uint32(b)))
	bP = es
	bQ = er
	goto aj
al:
	if b == 0 {
		goto p
	}
	if v != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ap & -1073754113
p:
	if d != 0 {
		goto bF
	}
bG:
	if ap&1073754112 != 8192 {
		goto bH
	}
	m.StepsLeft = c - 1
	Fn5800(m, A, U+H)
	a = m.M
	c = m.StepsLeft
	aB = e
	a0 = U
	a1 = H
	a2 = A
	a3 = I
	goto k
bF:
	base.MemoryCopy(m, e, A+h, d)
	goto bG
bH:
	aB = e
	a0 = U
	a1 = H
	a2 = A
	a3 = I
	goto k
an:
	ev = *(*int32)(unsafe.Add(a, uint32(b)))
	bS = 12288
	aq = base.B2i32(ev&bS == bS)
	goto ao
ap:
	if aq != 0 {
		Y = aq
		Z = aS
		aa = aT
		ab = A
		goto b
	}
	if b == 0 {
		goto q
	}
	if b&3 != 0 {
		goto q
	}
	V = b + 4
f:
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if ar == 0 {
		goto bI
	}
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if ex&8220 != 0 {
		goto bJ
	}
	bV = ar
bK:
	bW = bV
bL:
	bX = *(*int32)(unsafe.Add(a, uint32(b)))
	aV = 1
	W = bW
	i = bX
	as = base.B2i32(uint32(bX&532676608) < 12582912)
	goto aq
q:
	switch b {
	case 0:
		V = 28506244
		goto f
	default:
	case 2:
		goto bM
	case 6:
		goto bN
	}
	if b&1 != 0 {
		goto bO
	}
	bT = 28507740
bP:
	V = bT
	goto f
bN:
	V = 28506240
	goto f
bM:
	V = 28506236
	goto f
bO:
	bT = 28506172
	goto bP
bI:
	bW = 0
	goto bL
bJ:
	bU = ar
bQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(bU+20)))
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	if ey&8220 != 0 {
		bU = aU
		goto bQ
	}
	bV = aU
	goto bK
ar:
	if as != 0 {
		aw = aV
		w = as
		goto az
	}
	bY = 127
	bZ = int32(uint32(i)>>22) & bY
	at = bZ
	au = base.B2i32(bZ != bY)
	goto as
at:
	b0 = eA
	goto au
av:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(g == 5) != 0 {
		goto bR
	}
	b1 = at
bS:
	av = b1
	goto aw
bR:
	m.StepsLeft = c - 1
	eC = Fn4561(m, b)
	a = m.M
	c = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		j = d
		k = at
		l = W
		n = e
		o = i
		p = au
		q = h
		r = F
		s = v
		t = 5
		goto a
	}
	b1 = eC
	goto bS
ax:
	b2 = 0
	if av < b2 {
		aW = b2
		goto r
	}
	b3 = av & 16777215
	eF = *(*int32)(unsafe.Add(a, _consts[77]))
	if eF <= b3 {
		aW = 0
		goto r
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b3<<4)+uint32(_consts[78])))
	aW = eG
r:
	eH = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	b4 = eH
	goto ay
aA:
	m.StepsLeft = c - 1
	eJ = Fn9530(m, W, b, aw)
	a = m.M
	c = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		j = d
		k = aw
		l = W
		n = e
		o = i
		p = w
		q = h
		r = F
		s = v
		t = 6
		goto a
	}
	f = eJ
	goto aB
aC:
	ax = W
	b7 = w
	goto aD
aE:
	b8 = eL
	goto aF
aG:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(g == 7) != 0 {
		goto bT
	}
	b9 = ax
bU:
	ay = b9
	goto aH
bT:
	m.StepsLeft = c - 1
	eP = Fn4561(m, b)
	a = m.M
	c = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		j = d
		k = f
		l = ax
		n = e
		o = i
		p = w
		q = h
		r = F
		s = v
		t = 7
		goto a
	}
	b9 = eP
	goto bU
aI:
	ca = 0
	eS = m.G1
	if eS == 2 {
		goto bV
	}
	B = f
	az = ay
bW:
	eZ = m.G1
	if eZ == 2 {
		goto bX
	}
	X = ca
bY:
	e6 = m.G1
	if e6 != 0 {
		goto bZ
	}
	aX = base.B2i32(B == 0)
b0:
	e7 = m.G1
	e8 = m.G1
	if e8 != 0 {
		goto b1
	}
	if aX != 0 {
		goto j
	}
	if B&3 != 0 {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(B)))
	if cc&2048 != 0 {
		goto j
	}
	cd = base.B2i32(cc&16415 != 16389)
b2:
	if cd != 0 {
		goto b3
	}
	ce = 1
b4:
	aY = 0
	e9 = m.G1
	if base.B2i32(e9 == aY)|base.B2i32(X == aY) != 0 {
		goto b5
	}
	cf = aY
b6:
	if cf != 0 {
		goto b7
	}
b8:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(X == 1) != 0 {
		goto b9
	}
ca:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(X == 2) != 0 {
		goto cb
	}
cc:
	fg = m.G1
	if fg == 0 {
		goto s
	}
j:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(X == 3) != 0 {
		goto cd
	}
ce:
	fj = m.G1
	if fj == 0 {
		goto cf
	}
s:
	ft = m.G1
	if ft == 1 {
		j = d
		k = f
		l = ay
		n = e
		o = i
		p = w
		q = h
		r = F
		s = v
		t = 8
		goto a
	}
	goto aJ
bV:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 8
	eW = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(cb)))
	eY = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	B = eX
	az = eY
	goto bW
g:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = aA
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = B
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = az
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 8
	goto s
bX:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	X = e5
	goto bY
bZ:
	aX = ca
	goto b0
b1:
	cd = aX
	goto b2
b3:
	ce = e7
	goto b4
b5:
	cf = ce
	goto b6
b7:
	m.StepsLeft = c - 1
	Fn9517(m, B)
	a = m.M
	c = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		aA = 0
		goto g
	}
	goto b8
b9:
	m.StepsLeft = c - 1
	fc = Fn4585(m, az)
	a = m.M
	c = m.StepsLeft
	cg = 1
	fd = m.G1
	if fd == cg {
		aA = cg
		goto g
	}
	goto ca
cb:
	m.StepsLeft = c - 1
	Fn4592(m, B, az)
	a = m.M
	c = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		aA = 2
		goto g
	}
	goto cc
cd:
	m.StepsLeft = c - 1
	Fn5180(m, B)
	a = m.M
	c = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		aA = 3
		goto g
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	fv = *(*int32)(unsafe.Add(a, uint32(b)))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = fv&3145728 | J&-3145729
	if f == 0 {
		Y = f
		Z = J
		aa = i
		ab = w
		goto b
	}
	if f&3 != 0 {
		Y = f
		Z = J
		aa = i
		ab = w
		goto b
	}
	if J&2048 != 0 {
		Y = f
		Z = J
		aa = i
		ab = w
		goto b
	}
	aZ = J
	goto aL
aM:
	m.StepsLeft = c - 1
	Fn10560(m, f)
	a = m.M
	c = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		j = d
		k = f
		l = aZ
		n = e
		o = i
		p = w
		q = h
		r = F
		s = v
		t = 9
		goto a
	}
	goto aN
aO:
	fz = *(*int32)(unsafe.Add(a, uint32(e)))
	ci = h + fz
	*(*int32)(unsafe.Add(a, uint32(e))) = ci
	cj = ci
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = d
	ck = *(*int32)(unsafe.Add(a, uint32(b)))
	a4 = ck
	ac = d + aB
	aC = base.B2i32(12582911 < uint32(ck&532676608))
	goto aR
aS:
	aD = a4
	cn = aC
	goto aU
aT:
	fD = 0
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(fD)
	goto c
aV:
	co = fB
	goto aW
aX:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(g == 10) != 0 {
		goto cg
	}
	cp = aD
ch:
	a5 = cp
	goto aY
cg:
	m.StepsLeft = c - 1
	fF = Fn4561(m, b)
	a = m.M
	c = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		j = aD
		k = ac
		l = a0
		n = aC
		o = a1
		p = a2
		q = h
		r = a3
		s = v
		t = 10
		goto a
	}
	cp = fF
	goto ch
aZ:
	cq = 0
	if a5 < cq {
		a6 = cq
		goto t
	}
	cr = a5 & 16777215
	fI = *(*int32)(unsafe.Add(a, _consts[77]))
	if fI <= cr {
		a6 = 0
		goto t
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(cr<<4)+uint32(_consts[78])))
	a6 = fJ
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	fK = 0
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(fK)
	if a7 < 2 {
		goto c
	}
	if a7 == 0 {
		goto c
	}
	base.MemoryFill(m, ac, int32(0), a7)
	goto c
a0:
	fM = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = fM & -3145729
	m.StepsLeft = c
	return b
}
func Fn9647(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, b9, ca, cb, cc, cd, x, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, f, c, bc, ak, bd, be, al, bf, K, am, bg, L int32
	var N, cr, cs, ct, cu, cv, cw, cx, i, cy, cz, bh, aK, bi, bj, cA int32
	var cB, cC, bk, bl, O, g, U, cD, cE, d, V, cF, bm, cG, bn, cH int32
	var cI, aL, cJ, j, cK, bo, cL, cM, cN, cO, cP, bp, cQ, cR, an, bq int32
	var cS, aM, cT, cU, cV, cW, cX, cY, cZ, c0, br, c1, c2, aN, c3, bs int32
	var c4, c5, aO, c6, c7, c8, c9, da, db, bt, dc, dd, de, bu, bv, df int32
	var ao, dg, aP, dh, di, dj, bw, e, B, h, dk, aQ, dl, ap, aq, dm int32
	var bx, dn, by, ar, do, aR, dp, bz, dq, dr, ds, dt, du, bA, dv, dw int32
	var as, bB, dx, aS, dy, dz, dA, dB, dC, dD, dE, dF, bC, dG, dH, aT int32
	var dI, bD, dJ, dK, aU, dL, dM, dN, dO, dP, dQ, bE, dR, dS, dT, bF int32
	var dU, W, dV, bG, dW, dX, at, J, C, dY, X, dZ, bH, aV, d0, d1 int32
	var d2, aW, d3, Y, Z, d4, d5, P, d6, d7, d8, au, d9, bI, aX, ea int32
	var eb, ec, aY, ed, aa, y, H, ee, ef, eg, Q, eh, bJ, av, aw, ei int32
	var bK, bL, ax, ay, ej, bM, ek, el, em, bN, az, en, bO, bP, eo, ep int32
	var aZ, eq, er, bQ, es, aA, aB, aC, et, eu, ev, a0, ew, ex, bR, bS int32
	var a1, a2, a3, ey, ez, bT, bU, a4, a5, bV, eA, eB, bW, a6, bX, a7 int32
	var bY, ab, a8, eC, eD, eE, a9, eF, bZ, aD, D, ac, b0, ad, ae, af int32
	var eG, eH, b1, G, R, b2, aE, I, aF, eI, aG, eJ, eK, eL, F, eM int32
	var eN, aH, eO, eP, eQ, ba, eR, b3, b4, ag, aI, ah, eS, eT, eU, eV int32
	var ai, eW, eX, eY, bb, eZ, b5, e0, b6, b7, aJ, aj, e1, e2, S, T int32
	var e3, b8, E, e4, k, l, n, o, p, q, r, s, t, u, v, w int32
	var e5, e6, e7, e8, e9, fa, z, fb, fc, fd int32
	A = 0
	b9 = m.G1
	if b9 == 2 {
		goto j
	}
	f = l0
	c = l1
	bc = A
	ak = A
	bd = A
	be = A
	al = A
	bf = A
	K = A
	am = A
	bg = A
	L = A
	N = A
k:
	cr = m.G1
	if cr == 2 {
		goto l
	}
	i = A
m:
	cy = m.G1
	if cy == 0 {
		goto n
	}
	bl = bc
	O = bd
	g = be
	U = bg
o:
	cD = m.G1
	if cD == 0 {
		goto p
	}
	d = bl
	V = bf
q:
	cF = m.G1
	if V != 0 {
		goto r
	}
	bm = 1
s:
	if bm != 0 {
		goto t
	}
	j = O
u:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	ao = ak
w:
	dg = m.G1
	if dg == 0 {
		goto x
	}
	e = al
	B = V
	h = am
y:
	dk = m.G1
	if dk == 0 {
		goto z
	}
	aR = ao
A:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
	W = aR
C:
	dV = m.G1
	if dV == 0 {
		goto D
	}
	at = K
	J = L
	C = N
E:
	dY = m.G1
	if dY == 0 {
		goto F
	}
	X = at
G:
	dZ = m.G1
	if dZ == 0 {
		goto H
	}
	aV = W
I:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
	aW = j
K:
	d3 = m.G1
	if d3 == 0 {
		E = aW
		goto b
	}
	Y = aV
	Z = aW
L:
	d4 = m.G1
	if d4 == 0 {
		goto M
	}
	P = X
N:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(i == 4) != 0 {
		goto O
	}
	au = Y
P:
	d9 = m.G1
	if d9 == 0 {
		goto Q
	}
	aX = au
R:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(i == 5) != 0 {
		goto S
	}
	aY = Z
T:
	ed = m.G1
	if ed == 0 {
		E = aY
		goto b
	}
	aa = aX
	y = aY
	H = P
d:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(i == 6) != 0 {
		goto U
	}
	Q = J
V:
	eh = m.G1
	if eh == 0 {
		goto W
	}
	av = f
	aw = aa
X:
	ei = m.G1
	if ei == 0 {
		goto Y
	}
	ax = av
	ay = aw
Z:
	ej = m.G1
	if ay != 0 {
		goto aa
	}
	bM = 1
ab:
	if bM != 0 {
		goto ac
	}
	az = ax
ad:
	en = m.G1
	if en == 0 {
		goto ae
	}
	aA = az
	aB = ay
	aC = B
af:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(i == 8) != 0 {
		goto ag
	}
	a0 = aA
ah:
	ew = m.G1
	if ew == 0 {
		goto ai
	}
	bS = aC
aj:
	a1 = a0
	a2 = aB
	a3 = bS
ak:
	ey = m.G1
	if ey == 0 {
		goto al
	}
	ab = a1
	a8 = c
am:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(i == 9) != 0 {
		goto an
	}
	a9 = a8
ao:
	eF = m.G1
	if eF == 0 {
		goto ap
	}
	bZ = ab
	aD = a9
	D = a2
	ac = y
	b0 = a3
	ad = H
	ae = Q
	af = C
aq:
	eG = m.G1
	if eG == 0 {
		goto ar
	}
	b1 = bZ
	G = ac
	R = e
as:
	b2 = b1
	aE = aD
	I = d
	aF = b0
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = m.G1
	if eI != 0 {
		goto au
	}
	aG = I - aE
av:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(i == 10) != 0 {
		goto aw
	}
	F = aG
ax:
	eM = m.G1
	if eM == 0 {
		goto ay
	}
	aH = aE
az:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(i == 11) != 0 {
		goto aA
	}
	ba = aH
aB:
	eR = m.G1
	if eR == 0 {
		goto aC
	}
	ag = ba
	aI = I
	ah = aF
aD:
	eS = m.G1
	if eS|ah == 0 {
		goto aE
	}
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(i == 12) != 0 {
		goto aF
	}
	ai = aI
aG:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(i == 13) != 0 {
		goto aH
	}
	bb = ag
aI:
	eZ = m.G1
	if eZ == 0 {
		goto aJ
	}
	b6 = bb
	b7 = ai
aK:
	aJ = b6
	aj = b7
aL:
	e1 = m.G1
	if e1 == 0 {
		goto aM
	}
aN:
	S = aj
	T = G
c:
	e3 = m.G1
	if e3 != 0 {
		goto aO
	}
	b8 = S - g
aP:
	E = b8
b:
	e4 = m.G1
	if e4 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 52
	cd = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(x)))
	cf = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(x)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(x)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(x)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(x)+32))
	cm = *(*int32)(unsafe.Add(a, uint32(x)+36))
	cn = *(*int32)(unsafe.Add(a, uint32(x)+40))
	co = *(*int32)(unsafe.Add(a, uint32(x)+44))
	cp = *(*int32)(unsafe.Add(a, uint32(x)+48))
	cq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	f = ce
	c = cq
	bc = cf
	ak = cg
	bd = ci
	be = ch
	al = cj
	bf = ck
	K = cl
	am = cn
	bg = cm
	L = co
	N = cp
	goto k
a:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = w
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = v
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 52
	m.StepsLeft = b
	return 0
l:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	i = cx
	goto m
n:
	cz = m.G0
	bh = 16
	aK = cz - bh
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = c
	bi = f + bh
	bj = f + 12
	cA = *(*int32)(unsafe.Add(a, uint32(bj)))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cB&32 != 0 {
		goto aR
	}
	bk = bi
aS:
	bl = bj
	O = cA
	g = bk
	U = aK
	goto o
aR:
	cC = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = cC
	goto aS
p:
	if O != 0 {
		cE = *(*int32)(unsafe.Add(a, _consts[100]))
		d = O + g
		V = base.B2i32(cE != c)
		goto q
	}
	E = 0
	goto b
r:
	bm = cF
	goto s
t:
	cG = m.G1
	bn = 0
	if base.B2i32(cG == bn)|base.B2i32(i == bn) != 0 {
		goto aT
	}
	aL = O
aU:
	cJ = m.G1
	if cJ == 0 {
		E = aL
		goto b
	}
	j = aL
	goto u
aT:
	m.StepsLeft = b - 1
	cH = Fn9648(m, f, d, g)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		k = f
		l = c
		n = d
		o = ak
		p = O
		q = al
		r = V
		s = K
		t = am
		u = L
		v = N
		w = 0
		goto a
	}
	aL = cH
	goto aU
v:
	bo = 0
	cL = m.G1
	if cL == 2 {
		goto aV
	}
	an = f
	bq = bo
aW:
	cS = m.G1
	if cS != 0 {
		goto aX
	}
	aM = 0
aY:
	cT = m.G1
	cU = m.G1
	if cU == 2 {
		goto aZ
	}
	br = bo
a0:
	if base.B2i32(cT == 0)|base.B2i32(br == 0) != 0 {
		goto a1
	}
	aN = an
a2:
	c3 = m.G1
	if c3 == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bv = 1
	df = m.G1
	if df == bv {
		k = f
		l = c
		n = d
		o = ak
		p = j
		q = al
		r = V
		s = K
		t = am
		u = L
		v = N
		w = bv
		goto a
	}
	ao = bu
	goto w
a4:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = an
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = aM
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 8
	bu = 0
	goto e
aV:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 8
	cP = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bp)))
	cR = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	an = cQ
	bq = cR
	goto aW
aX:
	aM = bq
	goto aY
aZ:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	br = c0
	goto a0
a1:
	m.StepsLeft = b - 1
	c1 = Fn4561(m, an)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto a4
	}
	aN = c1
	goto a2
a3:
	if aN < 0 {
		aO = aM
		goto f
	}
	bs = aN & 16777215
	c4 = *(*int32)(unsafe.Add(a, _consts[77]))
	if c4 <= bs {
		aO = 0
		goto f
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bs<<4)+uint32(_consts[78])))
	aO = c5
f:
	bu = aO
	goto e
x:
	aP = c + 16
	dh = *(*int32)(unsafe.Add(a, uint32(c+12)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if di&32 != 0 {
		goto a5
	}
	bw = aP
a6:
	e = dh
	B = aP
	h = bw
	goto y
a5:
	dj = *(*int32)(unsafe.Add(a, uint32(aP)))
	bw = dj
	goto a6
z:
	if e == 0 {
		goto a7
	}
	do = base.B2i32(j < e)
	if j < e {
		E = j
		goto b
	}
	aR = do
	goto A
a7:
	aQ = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	dl = base.B2i32(1 < aQ)
	if 1 < aQ {
		bZ = dl
		aD = aQ
		D = ao
		ac = j
		b0 = B
		ad = K
		ae = L
		af = N
		goto aq
	}
	if uint32(d) <= uint32(g) {
		S = d
		T = j
		goto c
	}
	ap = d
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = ap - 1
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if dm != 10 {
		S = ap
		T = j
		goto c
	}
	if uint32(aq) <= uint32(g) {
		goto a9
	}
	bx = ap - 2
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if dn == 13 {
		goto ba
	}
	by = aq
bb:
	ar = by
bc:
	if uint32(g) < uint32(ar) {
		ap = ar
		goto a8
	}
	S = ar
	T = j
	goto c
a9:
	ar = aq
	goto bc
ba:
	by = bx
	goto bb
B:
	bz = 0
	dq = m.G1
	if dq == 2 {
		goto bd
	}
	as = c
	bB = bz
be:
	dx = m.G1
	if dx != 0 {
		goto bf
	}
	aS = 0
bg:
	dy = m.G1
	dz = m.G1
	if dz == 2 {
		goto bh
	}
	bC = bz
bi:
	if base.B2i32(dy == 0)|base.B2i32(bC == 0) != 0 {
		goto bj
	}
	aT = as
bk:
	dI = m.G1
	if dI == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dU = m.G1
	if dU == 1 {
		k = f
		l = c
		n = d
		o = aR
		p = j
		q = e
		r = B
		s = K
		t = h
		u = L
		v = N
		w = 2
		goto a
	}
	W = bF
	goto C
bm:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = 0
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = as
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = aS
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 8
	bF = 0
	goto g
bd:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 8
	du = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(bA)))
	dw = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	as = dv
	bB = dw
	goto be
bf:
	aS = bB
	goto bg
bh:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bC = dF
	goto bi
bj:
	m.StepsLeft = b - 1
	dG = Fn4561(m, as)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		goto bm
	}
	aT = dG
	goto bk
bl:
	if aT < 0 {
		aU = aS
		goto h
	}
	bD = aT & 16777215
	dJ = *(*int32)(unsafe.Add(a, _consts[77]))
	if dJ <= bD {
		aU = 0
		goto h
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bD<<4)+uint32(_consts[78])))
	aU = dK
h:
	bF = aU
	goto g
D:
	bG = e + h
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bG-1))))
	dX = *(*int32)(unsafe.Add(a, uint32(W+12)))
	at = base.B2i32(dX != e)
	J = bG
	C = dW
	goto E
F:
	if at != 0 {
		aa = W
		y = j
		H = at
		goto d
	}
	X = base.B2i32(e != 1)
	goto G
H:
	if X != 0 {
		Y = W
		Z = j
		goto L
	}
	bH = base.B2i32(C != 10)
	if C != 10 {
		aa = bH
		y = j
		H = X
		goto d
	}
	aV = bH
	goto I
J:
	m.StepsLeft = b - 1
	d1 = Fn9648(m, f, d, g)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		k = f
		l = c
		n = d
		o = aV
		p = j
		q = e
		r = B
		s = X
		t = h
		u = J
		v = C
		w = 3
		goto a
	}
	aW = d1
	goto K
M:
	d5 = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	P = d5
	goto N
O:
	m.StepsLeft = b - 1
	d7 = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, h, J, Y)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		k = f
		l = c
		n = d
		o = Y
		p = Z
		q = e
		r = B
		s = P
		t = h
		u = J
		v = C
		w = 4
		goto a
	}
	au = d7
	goto P
Q:
	bI = base.B2i32(au == 0)
	if au == 0 {
		aa = bI
		y = Z
		H = P
		goto d
	}
	aX = bI
	goto R
S:
	m.StepsLeft = b - 1
	eb = Fn9648(m, f, d, g)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		k = f
		l = c
		n = d
		o = aX
		p = Z
		q = e
		r = B
		s = P
		t = h
		u = J
		v = C
		w = 5
		goto a
	}
	aY = eb
	goto T
U:
	m.StepsLeft = b - 1
	ef = Fn4598(m, f, c)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		k = f
		l = c
		n = d
		o = aa
		p = y
		q = e
		r = B
		s = H
		t = h
		u = J
		v = C
		w = 6
		goto a
	}
	Q = ef
	goto V
W:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	av = bJ & 3145728
	aw = bJ
	goto X
Y:
	if av != 0 {
		a1 = av
		a2 = aw
		a3 = B
		goto ak
	}
	bK = 127
	bL = int32(uint32(aw)>>22) & bK
	ax = bL
	ay = base.B2i32(bL != bK)
	goto Z
aa:
	bM = ej
	goto ab
ac:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(i == 7) != 0 {
		goto bn
	}
	bN = ax
bo:
	az = bN
	goto ad
bn:
	m.StepsLeft = b - 1
	el = Fn4561(m, c)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		k = ax
		l = c
		n = d
		o = ay
		p = y
		q = e
		r = B
		s = H
		t = h
		u = Q
		v = C
		w = 7
		goto a
	}
	bN = el
	goto bo
ae:
	bO = 0
	if az < bO {
		aZ = bO
		goto i
	}
	bP = az & 16777215
	eo = *(*int32)(unsafe.Add(a, _consts[77]))
	if eo <= bP {
		aZ = 0
		goto i
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bP<<4)+uint32(_consts[78])))
	aZ = ep
i:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eq&32 != 0 {
		goto bp
	}
	bQ = B
bq:
	es = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aA = aZ
	aB = es
	aC = bQ
	goto af
bp:
	er = *(*int32)(unsafe.Add(a, uint32(B)))
	bQ = er
	goto bq
ag:
	m.StepsLeft = b - 1
	eu = Fn9492(m, aC, aB, aA)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		k = aA
		l = c
		n = d
		o = aB
		p = y
		q = e
		r = aC
		s = H
		t = h
		u = Q
		v = C
		w = 8
		goto a
	}
	a0 = eu
	goto ah
ai:
	ex = *(*int32)(unsafe.Add(a, uint32(c)))
	bR = ex&-3145729 | a0
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	bS = bR
	goto aj
al:
	if a1 == 3145728 {
		E = y
		goto b
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(d-1))))
	if C != ez {
		E = y
		goto b
	}
	bT = d - e
	bU = base.B2i32(e < 2)
	if bU == 0 {
		goto br
	}
	bY = bU
bs:
	ab = bT
	a8 = bY
	goto am
br:
	if e != 0 {
		goto bt
	}
bu:
	a7 = 0
bv:
	if a7 != 0 {
		E = y
		goto b
	}
	bY = a7
	goto bs
bt:
	a4 = h
	a5 = bT
	bV = e
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	bW = eA - eB
	if bW != 0 {
		a7 = bW
		goto bv
	}
	a6 = 1
	bX = bV - a6
	if bX != 0 {
		a4 = a4 + a6
		a5 = a5 + a6
		bV = bX
		goto bw
	}
	goto bu
an:
	m.StepsLeft = b - 1
	eD = Fn8916(m, Q, g, ab, d)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		k = ab
		l = a8
		n = d
		o = a2
		p = y
		q = e
		r = a3
		s = H
		t = h
		u = Q
		v = C
		w = 9
		goto a
	}
	a9 = eD
	goto ao
ap:
	if ab != a9 {
		*(*int32)(unsafe.Add(a, uint32(U)+8)) = U + 12
		E = y
		goto b
	}
	E = y - e
	goto b
ar:
	eH = base.B2i32(ac < aD)
	if ac < aD {
		S = d
		T = ac
		goto c
	}
	b1 = eH
	G = D + 12
	R = D + 16
	goto as
au:
	aG = b2
	goto av
aw:
	m.StepsLeft = b - 1
	eK = Fn8916(m, D, g, aG, I)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		k = aG
		l = aE
		n = I
		o = D
		p = G
		q = R
		r = aF
		s = ad
		t = h
		u = ae
		v = af
		w = 10
		goto a
	}
	F = eK
	goto ax
ay:
	eN = *(*int32)(unsafe.Add(a, uint32(R)))
	aH = eN
	goto az
aA:
	m.StepsLeft = b - 1
	eP = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, F, I, D)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		k = F
		l = aH
		n = I
		o = D
		p = G
		q = R
		r = aF
		s = ad
		t = h
		u = ae
		v = af
		w = 11
		goto a
	}
	ba = eP
	goto aB
aC:
	if ba == 0 {
		S = I
		T = G
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(G)))
	b4 = F - b3
	ag = b3
	aI = b4
	ah = base.B2i32(uint32(g) <= uint32(b4))
	goto aD
aE:
	aJ = ag
	aj = F
	goto aL
aF:
	m.StepsLeft = b - 1
	eU = Fn8916(m, D, g, aI, F)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		k = F
		l = ag
		n = aI
		o = D
		p = G
		q = R
		r = ah
		s = ad
		t = h
		u = ae
		v = af
		w = 12
		goto a
	}
	ai = eU
	goto aG
aH:
	m.StepsLeft = b - 1
	eX = Fn4606(m, ai, F, 0, D)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		k = F
		l = ag
		n = ai
		o = D
		p = G
		q = R
		r = ah
		s = ad
		t = h
		u = ae
		v = af
		w = 13
		goto a
	}
	bb = eX
	goto aI
aJ:
	if bb == 13 {
		goto bx
	}
	b5 = F
by:
	e0 = *(*int32)(unsafe.Add(a, uint32(G)))
	b6 = e0
	b7 = b5
	goto aK
bx:
	b5 = ai
	goto by
aM:
	e2 = base.B2i32(aJ <= aj-g)
	if aJ <= aj-g {
		b2 = e2
		aE = aJ
		I = aj
		aF = ah
		goto at
	}
	goto aN
aO:
	b8 = T
	goto aP
aQ:
	m.G0 = U + 16
	m.StepsLeft = b
	return E
}
func Fn10367(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bB, fc, fd, fe, ff, fg, U, fh, fi, fj, fk, fl, ae, af, u, cR int32
	var cS, fm, fn, fo, fp, fq, fr, fs, d, ft, fu, cT, aL, D, fv, aM int32
	var v, fw, ag, fx, ah, ai, fy, fz, cU, fA, fB, cV, w, fC, cW, aN int32
	var fD, fE, fF, fG, fH, fI, cX, fJ, fK, aO, bC, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, cY, fT, fU, cZ, fV, fW, fX, fY, fZ, f0, f1, c0, f2 int32
	var f3, f4, c1, c2, f5, aP, f6, c3, f7, f8, f9, ga, gb, bD, gc, gd int32
	var ge, aQ, bE, c4, gf, gg, gh, gi, gj, gk, gl, c5, gm, gn, bF, gp int32
	var c6, gq, gr, c7, gs, gt, gu, gv, gw, gx, gy, bG, gz, gA, gB, c8 int32
	var gC, c9, aj, V, c, gD, ak, gE, gF, gG, gH, gI, al, gJ, gK, gL int32
	var gM, gN, x, am, an, da, db, gO, gP, gQ, gR, gS, gT, gU, aR, gV int32
	var gW, dc, W, ao, gX, gY, dd, de, bH, ap, aq, gZ, aS, bI, bJ, g0 int32
	var df, g1, g2, dg, g3, dh, g4, aT, g5, ar, as, at, g6, di, g7, g8 int32
	var dj, dk, dl, g9, ha, hb, bK, hc, hd, he, bL, bM, bN, bO, hf, hg int32
	var hh, hi, hj, hk, au, hl, hm, hn, dm, ho, k, hp, aU, hq, dn, do int32
	var bP, hr, dp, hs, ht, hu, hv, hw, bQ, hx, dq, hy, hz, hA, hB, hC int32
	var hD, hE, dr, hF, ds, hG, aV, hH, dt, du, hI, hJ, y, hK, dv, dw int32
	var dx, hL, dy, hM, hN, hO, hP, hQ, hR, hS, bR, hT, hU, hV, bS, hW int32
	var bT, hX, dz, hY, dA, N, hZ, aW, h0, bU, bV, bW, dB, dC, dD, bX int32
	var h1, bY, h2, h3, h4, h5, h6, aX, h7, h8, h9, ia, p, E, dE, dF int32
	var ib, ic, id, ie, ig, ih, ii, av, ij, ik, bZ, aY, aZ, il, dG, dH int32
	var dI, b0, im, dJ, in, io, b1, ip, r, a0, iq, aw, ir, is, a1, it int32
	var b2, iu, iv, b3, iw, O, ix, iy, iz, b4, iA, iB, iC, dK, b5, iD int32
	var a2, a3, a4, a5, iE, iF, iG, iH, iI, iJ, a6, iK, iL, iM, dL, iN int32
	var dM, dN, q, iO, b6, iP, iQ, dO, iR, iS, l, dP, dQ, iT, dR, dS int32
	var dT, n, b7, iU, b8, iV, iW, iX, iY, iZ, b9, i0, i1, i2, a7, X int32
	var dU, i3, i4, i5, i6, i7, i8, i9, dV, ja, jb, dW, Y, jc, dX, jd int32
	var je, F, jf, dY, dZ, jg, jh, ca, d0, a8, cb, ax, cc, d1, d2, ji int32
	var cd, jj, d3, ce, jk, jl, jm, jn, jo, jp, cf, jq, jr, js, d4, jt int32
	var a9, ju, jv, ba, jw, d5, jx, jy, Z, jz, d6, jA, d7, s, z, jB int32
	var ay, G, jC, bb, jD, d8, d9, cg, jE, ea, jF, jG, jH, jI, jJ, ch int32
	var jK, eb, jL, jM, jN, jO, jP, jQ, jR, ec, jS, ed, jT, bc, jU, ee int32
	var ef, jV, jW, A, jX, eg, eh, ei, jY, ej, jZ, j0, j1, j2, j3, j4 int32
	var j5, ci, j6, j7, j8, cj, j9, ck, ka, ek, kb, el, az, kc, bd, kd int32
	var ke, kf, kg, kh, be, ki, kj, kk, kl, o, aa, em, bf, km, kn, ko int32
	var kp, kq, kr, ks, bg, kt, ku, en, cl, aA, kv, aB, cm, cn, aC, bh int32
	var eo, ep, eq, ab, kw, kx, ky, er, kz, kA, co, kB, aD, kC, kD, cp int32
	var kE, kF, es, bi, aE, kG, et, eu, kH, kI, kJ, cq, cr, cs, kK, kL int32
	var kM, kN, kO, kP, bj, kQ, kR, kS, ev, kT, H, kU, kV, kW, kX, kY int32
	var kZ, ew, k0, k1, bk, ct, k2, k3, k4, k5, k6, k7, k8, k9, ex, la int32
	var lb, ey, lc, ld, le, lf, lg, lh, li, ez, lj, lk, ll, eA, lm, bl int32
	var ln, bm, lo, eB, cu, eC, cv, eD, bn, bo, lp, cw, lq, lr, ls, lt int32
	var lu, cx, lv, lw, lx, aF, eE, eF, ly, lz, lA, lB, lC, lD, lE, eG int32
	var lF, eH, lG, bp, bq, lH, eI, cy, lI, lJ, P, lK, cz, eJ, lL, eK int32
	var eL, lM, lN, lO, lP, lQ, lR, cA, lS, lT, lU, eM, lV, cB, lW, Q int32
	var eN, lX, br, lY, eO, eP, eQ, bs, lZ, l3, l4, cC, l5, ac, aG, l6 int32
	var l7, eR, l8, l9, eS, R, aH, ma, mb, bt, mc, eT, md, me, cD, mf int32
	var bu, cE, cF, cG, mg, eU, mh, mi, mj, mk, ml, cH, mm, mn, mo, bv int32
	var cI, cJ, mp, mq, mr, ms, mt, mu, mv, cK, mw, eV, mx, my, cL, mz int32
	var eW, mA, mB, eX, eY, mC, mD, mE, mF, mG, mH, cM, mI, mJ, mK, mL int32
	var mM, eZ, e0, e1, e2, mN, mO, cN, mP, mQ, mR, e, f, g, h, i int32
	var mS, mT, mU, mV, mW, mX, ad, mY, mZ, m0 int32
	var m1, I, e3, bw, bx, aI, m2, m3, S, e4, e5, J, cO, t, aJ, by int64
	var e6, bz, e7, B, e8, K, bA, aK, m4, m5, T, e9, fa, L, cP, C int64
	var cQ, fb, j int64
	bB = 0
	fc = m.G1
	if fc == 2 {
		goto H
	}
	ae = l0
	af = l1
	u = l2
	I = 0
	cR = bB
	cS = bB
I:
	fm = m.G1
	if fm == 2 {
		goto J
	}
	d = bB
K:
	ft = m.G1
	if ft == 0 {
		goto L
	}
	aL = cR
	D = cS
M:
	fv = m.G1
	if fv == 0 {
		goto N
	}
	aM = ae
	v = aL
O:
	fw = m.G1
	if fw == 0 {
		goto P
	}
	ah = aM
	ai = af
Q:
	fy = m.G1
	if fy|ai == 0 {
		w = ah >> 1
		goto R
	}
	fz = m.G1
	cU = 0
	if base.B2i32(fz == cU)|base.B2i32(d == cU) != 0 {
		goto S
	}
	cV = ah
T:
	w = cV
R:
	fC = m.G1
	if fC == 0 {
		goto U
	}
	aN = ai
V:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(d == 1) != 0 {
		goto W
	}
	aP = w
X:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(d == 2) != 0 {
		goto Y
	}
	c9 = v
Z:
	aj = aP
	V = aN
	c = c9
f:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(d == 3) != 0 {
		goto aa
	}
	k = u
ab:
	hp = m.G1
	if hp == 0 {
		goto ac
	}
	aU = aj
	bw = I
ad:
	hq = m.G1
	if hq == 0 {
		goto ae
	}
	bP = aU
	aI = bw
af:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(d == 4) != 0 {
		goto ag
	}
	bT = bP
ah:
	hX = m.G1
	if hX == 0 {
		N = bT
		t = aI
		goto r
	}
	dz = bT
	cO = aI
ai:
	hY = m.G1
	if hY != 0 {
		goto aj
	}
	dA = base.I32_wrap_i64(cO)
ak:
	N = dA
	t = cO
r:
	hZ = m.G1
	if hZ != 0 {
		goto al
	}
	aW = base.B2i32(N&1 == 0)
am:
	h0 = m.G1
	if h0 == 0 {
		goto an
	}
	bX = aW
ao:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(d == 5) != 0 {
		goto ap
	}
	dM = N
aq:
	dN = bX
	q = dM
ar:
	iO = m.G1
	if iO != 0 {
		goto as
	}
	b6 = base.B2i32(q == 0)
at:
	iP = m.G1
	if iP == 0 {
		goto au
	}
	n = q
	b7 = b6
av:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(d == 6) != 0 {
		goto aw
	}
	a9 = b7
ax:
	ju = m.G1
	if ju == 0 {
		goto ay
	}
	ba = a9
	aJ = t
az:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(d == 7) != 0 {
		goto aA
	}
	Z = ba
aB:
	jz = m.G1
	if jz == 0 {
		goto aC
	}
	s = n
	z = Z
	B = aJ
b:
	jB = m.G1
	if jB != 0 {
		goto aD
	}
	e8 = base.I64_extend_i32_u(s)
aE:
	ay = s
	G = z
	K = e8
c:
	jC = m.G1
	if jC != 0 {
		goto aF
	}
	bb = base.B2i32(K&1 == 0)
aG:
	jD = m.G1
	if jD == 0 {
		goto aH
	}
	cg = bb
	aK = K
aI:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(d == 8) != 0 {
		goto aJ
	}
	ck = cg
aK:
	ka = m.G1
	if ka == 0 {
		az = ck
		C = aK
		goto s
	}
	ek = ck
	cP = aK
aL:
	kb = m.G1
	if kb != 0 {
		goto aM
	}
	el = base.I32_wrap_i64(cP)
aN:
	az = el
	C = cP
s:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(d == 9) != 0 {
		goto aO
	}
	H = az
aP:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(d == 10) != 0 {
		goto aQ
	}
	bl = G
aR:
	ln = m.G1
	if ln == 0 {
		goto aS
	}
	bm = bl
aT:
	lo = m.G1
	if lo == 0 {
		goto aU
	}
	bn = H
	bo = bm
aV:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(d == 11) != 0 {
		goto aW
	}
	cB = bn
aX:
	lW = m.G1
	if lW == 0 {
		R = cB
		aH = bo
		goto d
	}
	Q = cB
	eN = bo
aY:
	lX = m.G1
	if lX != 0 {
		goto aZ
	}
	br = base.B2i32(c == 0)
a0:
	lY = m.G1
	if lY == 0 {
		goto a1
	}
	bs = br
a2:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(d == 12) != 0 {
		goto a3
	}
	cC = Q
a4:
	l5 = m.G1
	if l5 == 0 {
		R = cC
		aH = bs
		goto d
	}
	ac = cC
	aG = bs
g:
	l6 = m.G1
	if l6 == 0 {
		goto a5
	}
a6:
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(d == 13) != 0 {
		goto a7
	}
	eS = ac
a8:
	R = eS
	aH = aG
d:
	ma = m.G1
	if ma == 0 {
		goto a9
	}
	bt = aH
ba:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(d == 14) != 0 {
		goto bb
	}
	cD = R
bc:
	mf = m.G1
	if mf == 0 {
		goto bd
	}
	bu = cD
	cE = bt
	cF = k
	cQ = C
	cG = c
be:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(d == 15) != 0 {
		goto bf
	}
bg:
	mM = m.G1
	if mM == 0 {
		goto bh
	}
	eZ = bu
	e0 = cE
	e1 = cF
	fb = cQ
	e2 = cG
bi:
	mN = m.G1
	if mN == 0 {
		goto bj
	}
	cN = eZ
bk:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(d == 16) != 0 {
		goto bl
	}
bm:
	mR = m.G1
	if mR == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 28
	fg = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(U)))
	fi = *(*int32)(unsafe.Add(a, uint32(U)+8))
	m1 = *(*int64)(unsafe.Add(a, uint32(U)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(U)+20))
	fk = *(*int32)(unsafe.Add(a, uint32(U)+24))
	fl = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ae = fh
	af = fl
	u = fi
	I = m1
	cR = fj
	cS = fk
	goto I
a:
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = i
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW + 4
	mX = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = e
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(ad)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = D
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 + 28
	m.StepsLeft = b
	return 0
J:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	d = fs
	goto K
L:
	fu = m.G0
	cT = fu - 16
	m.G0 = cT
	aL = base.B2i32(2 <= uint32(ae))
	D = cT
	goto M
N:
	if aL != 0 {
		bu = ae
		cE = af
		cF = u
		cQ = I
		cG = aL
		goto be
	}
	aM = base.B2i32(ae == 0)
	v = 3
	goto O
P:
	if aM != 0 {
		aj = aM
		V = af
		c = v
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	fx = base.B2i32(ag == 2)
	if ag == 2 {
		aj = ag
		V = fx
		c = v
		goto f
	}
	ah = ag
	ai = base.B2i32(ag&1 == 0)
	goto Q
S:
	m.StepsLeft = b - 1
	fA = Fn7407(m, ah)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		e = ah
		f = ai
		g = u
		j = I
		h = v
		i = 0
		goto a
	}
	cV = fA
	goto T
U:
	if w < 0 {
		eZ = w
		e0 = ai
		e1 = u
		fb = I
		e2 = v
		goto bi
	}
	cW = base.B2i32(w == 0)
	if w == 0 {
		aj = w
		V = cW
		c = v
		goto f
	}
	aN = cW
	goto V
W:
	fE = m.G1
	if fE == 2 {
		goto bo
	}
	aO = 10
	bC = w
bp:
	fL = m.G1
	fM = m.G1
	if fM == 2 {
		goto bq
	}
	cY = 0
br:
	if base.B2i32(fL == 0)|base.B2i32(cY == 0) != 0 {
		goto bs
	}
	cZ = aO
bt:
	fV = m.G1
	if fV == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	c2 = 1
	f5 = m.G1
	if f5 == c2 {
		e = w
		f = aN
		g = u
		j = I
		h = v
		i = c2
		goto a
	}
	aP = c1
	goto X
bo:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 8
	fI = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(cX)))
	fK = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	aO = fJ
	bC = fK
	goto bp
bv:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = 0
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = aO
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = bC
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 8
	c1 = 0
	goto t
bq:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	cY = fS
	goto br
bs:
	m.StepsLeft = b - 1
	fT = Fn7415(m, aO, bC)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		goto bv
	}
	cZ = fT
	goto bt
bu:
	c1 = cZ
	goto t
Y:
	c3 = 0
	f7 = m.G1
	if f7 == 2 {
		goto bw
	}
	aQ = 3
	bE = aP
	c4 = c3
bx:
	gf = m.G1
	if gf == 2 {
		goto by
	}
	c5 = c3
bz:
	gm = m.G1
	if gm == 0 {
		goto bA
	}
	bF = c4
bB:
	gp = m.G1
	c6 = 0
	if base.B2i32(gp == c6)|base.B2i32(c5 == c6) != 0 {
		goto bC
	}
	c7 = aQ
bD:
	gs = m.G1
	if gs == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	gC = m.G1
	if gC == 1 {
		e = aP
		f = aN
		g = u
		j = I
		h = v
		i = 2
		goto a
	}
	c9 = c8
	goto Z
bw:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 12
	gb = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(bD)))
	gd = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	aQ = gc
	bE = gd
	c4 = ge
	goto bx
bF:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = 0
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aQ
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = bF
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 12
	c8 = 0
	goto u
by:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	c5 = gl
	goto bz
bA:
	gn = *(*int32)(unsafe.Add(a, _consts[101]))
	bF = gn
	goto bB
bC:
	m.StepsLeft = b - 1
	gq = Fn8617(m, bF, aQ, bE)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		goto bF
	}
	c7 = gq
	goto bD
bE:
	c8 = c7
	goto u
aa:
	ak = 0
	gE = m.G1
	if gE == 2 {
		goto bG
	}
	x = u
	am = ak
	an = ak
	da = ak
	db = ak
bH:
	gO = m.G1
	if gO == 2 {
		goto bI
	}
	aR = ak
bJ:
	gV = m.G1
	if gV == 0 {
		goto bK
	}
	W = da
	ao = db
bL:
	gX = m.G1
	if gX == 0 {
		goto bM
	}
	bH = am
	ap = an
	aq = W
bN:
	gZ = m.G1
	if gZ == 0 {
		goto bO
	}
	bJ = bH
bP:
	g0 = m.G1
	df = 0
	if base.B2i32(g0 == df)|base.B2i32(aR == df) != 0 {
		goto bQ
	}
bR:
	g2 = m.G1
	if g2 == 0 {
		goto bS
	}
	dg = bJ
bT:
	g3 = m.G1
	if g3 == 0 {
		goto bU
	}
	ar = dg
	as = ap
	at = aq
h:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(aR == 1) != 0 {
		goto bV
	}
bW:
	g8 = m.G1
	if g8 == 0 {
		goto bX
	}
	dj = ar
	dk = as
	dl = at
bY:
	g9 = m.G1
	if g9 == 0 {
		goto bZ
	}
	bK = dj
b0:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(aR == 2) != 0 {
		goto b1
	}
b2:
	he = m.G1
	if he == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ho = m.G1
	if ho == 1 {
		e = aj
		f = V
		g = u
		j = I
		h = c
		i = 3
		goto a
	}
	k = dm
	goto ab
bG:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 20
	gI = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(al)))
	gK = *(*int32)(unsafe.Add(a, uint32(al)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(al)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(al)+12))
	gN = *(*int32)(unsafe.Add(a, uint32(al)+16))
	x = gJ
	am = gK
	an = gN
	da = gL
	db = gM
	goto bH
i:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = bO
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(au))) = x
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = bM
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 20
	dm = 0
	goto v
bI:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	aR = gU
	goto bJ
bK:
	gW = m.G0
	dc = gW - 16
	m.G0 = dc
	W = base.B2i32(x == 0)
	ao = dc
	goto bL
bM:
	if W != 0 {
		ar = am
		as = an
		at = W
		goto h
	}
	if x&3 != 0 {
		ar = am
		as = an
		at = W
		goto h
	}
	gY = *(*int32)(unsafe.Add(a, uint32(x)))
	if gY&31 != 12 {
		ar = am
		as = an
		at = W
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(x+16)))
	de = dd & -2
	bH = de
	ap = dd
	aq = de
	goto bN
bO:
	aS = bH
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aS == 27866816 {
		dg = aS
		goto bT
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aS+52)))
	if bI != 0 {
		aS = bI
		goto b4
	}
	bJ = bI
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn5076(m, aq, 27866816)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		bL = bJ
		bM = ap
		bN = aq
		bO = 0
		goto i
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	dh = x + 20
	if ap&1 == 0 {
		goto b5
	}
	aT = dh
b6:
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(aT+28))))
	if g5&14336 == 6144 {
		dj = aT
		dk = ap
		dl = aq
		goto bY
	}
	m.G0 = ao + 16
	dm = aT
	goto v
b5:
	g4 = *(*int32)(unsafe.Add(a, uint32(dh)))
	aT = g4
	goto b6
bV:
	m.StepsLeft = b - 1
	Fn5077(m, x, 25267078)
	a = m.M
	b = m.StepsLeft
	di = 1
	g7 = m.G1
	if g7 == di {
		bL = ar
		bM = as
		bN = at
		bO = di
		goto i
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	ha = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	hb = Fn7579(m, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao))) = hb
	bK = ha
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn5036(m, bK, 25386320, ao)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		bL = bK
		bM = dk
		bN = dl
		bO = 2
		goto i
	}
	goto b2
b3:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	e3 = *(*int64)(unsafe.Add(a, uint32(k)))
	aU = base.B2i32(e3&1 == 0)
	bw = e3
	goto ad
ae:
	if aU != 0 {
		dz = aU
		cO = bw
		goto ai
	}
	bx = bw >> 1
	dn = base.B2i32(2147483647 < uint64(bx+1073741824))
	if dn != 0 {
		bP = dn
		aI = bx
		goto af
	}
	do = 1
	N = base.I32_wrap_i64(bx)<<(uint(do)%32) | do
	t = bx
	goto r
ag:
	dp = 0
	hs = m.G1
	if hs == 2 {
		goto b7
	}
	S = aI
	dq = dp
	e4 = 0
b8:
	hy = m.G1
	if hy == 2 {
		goto b9
	}
	dr = dp
ca:
	hF = m.G1
	if hF == 0 {
		goto cb
	}
	aV = dq
	J = e4
cc:
	hH = m.G1
	dt = 0
	if base.B2i32(hH == dt)|base.B2i32(dr == dt) != 0 {
		goto cd
	}
	y = aV
ce:
	hK = m.G1
	if hK == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hW = m.G1
	if hW == 1 {
		e = bP
		f = V
		g = k
		j = aI
		h = c
		i = 4
		goto a
	}
	bT = bS
	goto ah
b7:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 20
	hw = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(hw)))
	m2 = *(*int64)(unsafe.Add(a, uint32(bQ)))
	m3 = *(*int64)(unsafe.Add(a, uint32(bQ)+12))
	hx = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	S = m2
	dq = hx
	e4 = m3
	goto b8
cg:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = 0
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int64)(unsafe.Add(a, uint32(bR))) = S
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(bR)+12)) = J
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 20
	bS = 0
	goto j
b9:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	dr = hE
	goto ca
cb:
	if !(uint64(S+1073741824) <= 2147483647) {
		e5 = S >> 63
		hG = *(*int32)(unsafe.Add(a, _consts[82]))
		aV = hG
		J = e5 ^ S - e5
		goto cc
	}
	ds = 1
	bS = base.I32_wrap_i64(S)<<(uint(ds)%32) | ds
	goto j
cd:
	du = 1
	m.StepsLeft = b - 1
	hI = Fn4174(m, aV, 2, du)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == du {
		goto cg
	}
	y = hI
	goto ce
cf:
	dv = *(*int32)(unsafe.Add(a, uint32(y)))
	if dv&16384 != 0 {
		goto ch
	}
	hL = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int64)(unsafe.Add(a, uint32(hL))) = J
	if 4294967296 <= uint64(J) {
		goto ci
	}
	dy = base.B2i32(base.I32_wrap_i64(J) != 0)
cj:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = dy
ck:
	if S < 0 {
		goto cl
	}
cm:
	bS = y
	goto j
ch:
	*(*int64)(unsafe.Add(a, uint32(y+12))) = J
	if base.I32_wrap_i64(J) != 0 {
		goto cn
	}
	dw = 0
co:
	if 4294967296 <= uint64(J) {
		goto cp
	}
	dx = dw
cq:
	*(*int32)(unsafe.Add(a, uint32(y))) = dv&-16744449 | dx
	goto ck
cn:
	dw = 32768
	goto co
cp:
	dx = 65536
	goto cq
ci:
	dy = 2
	goto cj
cl:
	hM = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = hM & -8193
	goto cm
aj:
	dA = dz
	goto ak
al:
	aW = V
	goto am
an:
	if aW != 0 {
		dD = aW
		goto w
	}
	bU = N >> 1
	bV = 1000000000
	bW = base.I32_div_s(bU, bV)
	dB = base.B2i32(bW*bV != bU)
	if bW*bV != bU {
		dD = dB
		goto w
	}
	dC = 1
	dN = dB
	q = bW<<(uint(dC)%32) | dC
	goto ar
w:
	bX = dD
	goto ao
ap:
	bY = 0
	h2 = m.G1
	if h2 == 2 {
		goto cr
	}
	p = N
	E = 2000000001
	dE = bY
	dF = bY
cs:
	ib = m.G1
	if ib == 2 {
		goto ct
	}
	av = bY
cu:
	ij = m.G1
	if ij == 0 {
		goto cv
	}
	aY = dE
	aZ = dF
cw:
	il = m.G1
	if il == 0 {
		goto cx
	}
	b0 = aY
cy:
	im = m.G1
	dJ = 0
	if base.B2i32(im == dJ)|base.B2i32(av == dJ) != 0 {
		goto cz
	}
	b1 = E
cA:
	ip = m.G1
	if ip == 0 {
		b5 = b1
		goto x
	}
	r = b1
	a0 = b0
k:
	iq = m.G1
	if iq != 0 {
		goto cB
	}
	aw = base.B2i32(r == 0)
cC:
	ir = m.G1
	if ir == 0 {
		goto cD
	}
	a1 = r
cE:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(av == 1) != 0 {
		goto cF
	}
	b3 = a1
cG:
	iw = m.G1
	if iw == 0 {
		b5 = b3
		goto x
	}
	O = b3
l:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(av == 2) != 0 {
		goto cH
	}
	b4 = p
cI:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(av == 3) != 0 {
		goto cJ
	}
	dK = O
cK:
	b5 = dK
x:
	iD = m.G1
	if iD == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	iN = m.G1
	if iN == 1 {
		e = N
		f = bX
		g = k
		j = t
		h = c
		i = 5
		goto a
	}
	dM = dL
	goto aq
cr:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 16
	h6 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	h8 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	p = h7
	E = ia
	dE = h8
	dF = h9
	goto cs
e:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = a5
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a2
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = aZ
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 16
	dL = 0
	goto y
ct:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 4
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	av = ii
	goto cu
cv:
	ik = m.G0
	bZ = ik - 16
	m.G0 = bZ
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = E
	aY = base.B2i32(p == 0)
	aZ = bZ
	goto cw
cx:
	if aY != 0 {
		r = E
		a0 = aY
		goto k
	}
	dG = p & 3
	if dG != 0 {
		r = E
		a0 = dG
		goto k
	}
	dH = *(*int32)(unsafe.Add(a, uint32(p)))
	dI = base.B2i32(dH&31 != 14)
	if dH&31 != 14 {
		r = E
		a0 = dI
		goto k
	}
	b0 = dI
	goto cy
cz:
	m.StepsLeft = b - 1
	in = Fn4484(m, p, E)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		a2 = p
		a3 = E
		a4 = b0
		a5 = 0
		goto e
	}
	b1 = in
	goto cA
cB:
	aw = a0
	goto cC
cD:
	if aw != 0 {
		O = r
		goto l
	}
	if r&3 != 0 {
		O = r
		goto l
	}
	is = *(*int32)(unsafe.Add(a, uint32(r)))
	if is&31 != 4 {
		O = r
		goto l
	}
	a1 = aZ + 12
	goto cE
cF:
	b2 = 1
	m.StepsLeft = b - 1
	iu = Fn10953(m, p, 3729, b2, a1)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == b2 {
		a2 = p
		a3 = a1
		a4 = aw
		a5 = b2
		goto e
	}
	b3 = iu
	goto cG
cH:
	m.StepsLeft = b - 1
	iy = Fn7620(m, p, 15, 25241543, 25220984)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		a2 = p
		a3 = O
		a4 = aw
		a5 = 2
		goto e
	}
	b4 = iy
	goto cI
cJ:
	m.StepsLeft = b - 1
	iB = Fn8627(m, b4, O)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		a2 = b4
		a3 = O
		a4 = aw
		a5 = 3
		goto e
	}
	dK = iB
	goto cK
cL:
	m.G0 = aZ + 16
	dL = b5
	goto y
as:
	b6 = dN
	goto at
au:
	if b6 != 0 {
		l = q
		goto m
	}
	if q&3 != 0 {
		l = q
		goto m
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if iQ&31 != 15 {
		l = q
		goto m
	}
	dO = *(*int32)(unsafe.Add(a, uint32(q+16)))
	iR = base.B2i32(dO != 3)
	if dO != 3 {
		s = q
		z = iR
		B = t
		goto b
	}
	iS = *(*int32)(unsafe.Add(a, uint32(q+12)))
	l = iS
m:
	dP = 0
	dQ = base.B2i32(l&1 == dP)
	if dQ == dP {
		goto cM
	}
	iT = base.B2i32(l == 0)
	if l == 0 {
		s = l
		z = iT
		B = t
		goto b
	}
	dR = l & 2
	if dR != 0 {
		s = l
		z = dR
		B = t
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l)))
	dT = base.B2i32(dS&31 != 10)
	if dS&31 != 10 {
		s = l
		z = dT
		B = t
		goto b
	}
	n = l
	b7 = dT
	goto av
cM:
	ay = l
	G = dQ
	K = base.I64_extend_i32_s(l)
	goto c
aw:
	b8 = 0
	iV = m.G1
	if iV == 2 {
		goto cN
	}
	a7 = n
	X = b8
	dU = b8
cO:
	i3 = m.G1
	if i3 == 2 {
		goto cP
	}
	dV = b8
cQ:
	ja = m.G1
	if ja == 0 {
		goto cR
	}
	Y = dU
cS:
	jc = m.G1
	dX = 0
	if base.B2i32(jc == dX)|base.B2i32(dV == dX) != 0 {
		goto cT
	}
	F = a7
cU:
	jf = m.G1
	if jf == 0 {
		goto cV
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	jt = m.G1
	if jt == 1 {
		e = n
		f = b7
		g = k
		j = t
		h = c
		i = 6
		goto a
	}
	a9 = d4
	goto ax
cN:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 12
	iZ = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i0 = *(*int32)(unsafe.Add(a, uint32(b9)))
	i1 = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	i2 = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	a7 = i0
	X = i2
	dU = i1
	goto cO
cW:
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = 0
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 4
	jp = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = a7
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = Y
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 12
	d4 = 0
	goto z
cP:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 4
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	dV = i9
	goto cQ
cR:
	jb = m.G0
	dW = jb - 16
	m.G0 = dW
	Y = dW
	goto cS
cT:
	m.StepsLeft = b - 1
	jd = Fn7627(m, a7)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		goto cW
	}
	F = jd
	goto cU
cV:
	if F&1 != 0 {
		goto cX
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if dZ&16384 == 0 {
		goto cY
	}
	ca = F + 12
	d0 = int32(uint32(dZ)>>15) & 511
cZ:
	a8 = ca
	cb = d0<<2 + ca
c0:
	ax = cb
	cc = a8 - cb
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ax) <= uint32(a8) {
		goto c2
	}
	d1 = 4
	d2 = ax - d1
	ji = *(*int32)(unsafe.Add(a, uint32(d2)))
	if ji == 0 {
		ax = d2
		cc = cc + d1
		goto c1
	}
c2:
	if ax == a8 {
		goto c3
	}
	jj = *(*int32)(unsafe.Add(a, uint32(ax-4)))
	d3 = base.I32_clz(jj)
	if X != 0 {
		goto c4
	}
c5:
	ce = 0 - (cc + int32(uint32(d3)>>3))
A:
	m.G0 = Y + 16
	d4 = ce
	goto z
cX:
	dY = F >> 31
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = F>>1 ^ dY - dY
	a8 = Y + 12
	cb = Y + 16
	goto c0
cY:
	jg = *(*int32)(unsafe.Add(a, uint32(F+16)))
	jh = *(*int32)(unsafe.Add(a, uint32(F+12)))
	ca = jg
	d0 = jh
	goto cZ
c3:
	cd = 0
	if X == cd {
		ce = cd
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	ce = cd
	goto A
c4:
	*(*int32)(unsafe.Add(a, uint32(X))) = d3 & 7
	goto c5
ay:
	jv = base.B2i32(8 < uint32(a9))
	if 8 < uint32(a9) {
		s = n
		z = jv
		B = t
		goto b
	}
	ba = D + 8
	aJ = 1
	goto az
aA:
	d5 = 1
	m.StepsLeft = b - 1
	jx = Fn4199(m, n, ba, d5, 8, 0, 64)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == d5 {
		e = n
		f = ba
		g = k
		j = aJ
		h = c
		i = 7
		goto a
	}
	Z = jx
	goto aB
aC:
	switch Z + 1 {
	case 0:
		goto c6
	case 1:
		ay = n
		G = Z
		K = aJ
		goto c
	default:
	}
	jA = base.B2i32(Z != 1)
	if Z != 1 {
		s = n
		z = jA
		B = aJ
		goto b
	}
	bz = *(*int64)(unsafe.Add(a, uint32(D)+8))
	d7 = base.B2i32(4611686018427387903 < uint64(bz))
	if 4611686018427387903 < uint64(bz) {
		s = n
		z = d7
		B = bz
		goto b
	}
	e7 = 1
	ay = n
	G = d7
	K = bz<<(uint(e7)%64) | e7
	goto c
c6:
	by = *(*int64)(unsafe.Add(a, uint32(D)+8))
	d6 = base.B2i32(4611686018427387904 < uint64(by))
	if 4611686018427387904 < uint64(by) {
		s = n
		z = d6
		B = by
		goto b
	}
	e6 = 1
	ay = n
	G = d6
	K = e6 - by<<(uint(e6)%64)
	goto c
aD:
	e8 = B
	goto aE
aF:
	bb = ay
	goto aG
aH:
	if bb != 0 {
		ek = bb
		cP = K
		goto aL
	}
	bA = K >> 1
	d8 = base.B2i32(2147483647 < uint64(bA+1073741824))
	if d8 != 0 {
		cg = d8
		aK = bA
		goto aI
	}
	d9 = 1
	az = base.I32_wrap_i64(bA)<<(uint(d9)%32) | d9
	C = bA
	goto s
aJ:
	ea = 0
	jF = m.G1
	if jF == 2 {
		goto c7
	}
	T = aK
	eb = ea
	e9 = 0
c8:
	jL = m.G1
	if jL == 2 {
		goto c9
	}
	ec = ea
da:
	jS = m.G1
	if jS == 0 {
		goto db
	}
	bc = eb
	L = e9
dc:
	jU = m.G1
	ee = 0
	if base.B2i32(jU == ee)|base.B2i32(ec == ee) != 0 {
		goto dd
	}
	A = bc
de:
	jX = m.G1
	if jX == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	j9 = m.G1
	if j9 == 1 {
		e = cg
		f = G
		g = k
		j = aK
		h = c
		i = 8
		goto a
	}
	ck = cj
	goto aK
c7:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 20
	jJ = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(jJ)))
	m4 = *(*int64)(unsafe.Add(a, uint32(ch)))
	m5 = *(*int64)(unsafe.Add(a, uint32(ch)+12))
	jK = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	T = m4
	eb = jK
	e9 = m5
	goto c8
dg:
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = 0
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 4
	j5 = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int64)(unsafe.Add(a, uint32(ci))) = T
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(ci)+12)) = L
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 20
	cj = 0
	goto n
c9:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 4
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	ec = jR
	goto da
db:
	if !(uint64(T+1073741824) <= 2147483647) {
		fa = T >> 63
		jT = *(*int32)(unsafe.Add(a, _consts[82]))
		bc = jT
		L = fa ^ T - fa
		goto dc
	}
	ed = 1
	cj = base.I32_wrap_i64(T)<<(uint(ed)%32) | ed
	goto n
dd:
	ef = 1
	m.StepsLeft = b - 1
	jV = Fn4174(m, bc, 2, ef)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == ef {
		goto dg
	}
	A = jV
	goto de
df:
	eg = *(*int32)(unsafe.Add(a, uint32(A)))
	if eg&16384 != 0 {
		goto dh
	}
	jY = *(*int32)(unsafe.Add(a, uint32(A+16)))
	*(*int64)(unsafe.Add(a, uint32(jY))) = L
	if 4294967296 <= uint64(L) {
		goto di
	}
	ej = base.B2i32(base.I32_wrap_i64(L) != 0)
dj:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = ej
dk:
	if T < 0 {
		goto dl
	}
dm:
	cj = A
	goto n
dh:
	*(*int64)(unsafe.Add(a, uint32(A+12))) = L
	if base.I32_wrap_i64(L) != 0 {
		goto dn
	}
	eh = 0
do:
	if 4294967296 <= uint64(L) {
		goto dp
	}
	ei = eh
dq:
	*(*int32)(unsafe.Add(a, uint32(A))) = eg&-16744449 | ei
	goto dk
dn:
	eh = 32768
	goto do
dp:
	ei = 65536
	goto dq
di:
	ej = 2
	goto dj
dl:
	jZ = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = jZ & -8193
	goto dm
aM:
	el = ek
	goto aN
aO:
	bd = 0
	kd = m.G1
	if kd == 2 {
		goto dr
	}
	o = az
	aa = c
	em = bd
	bf = bd
ds:
	km = m.G1
	if km == 2 {
		goto dt
	}
	bg = bd
du:
	kt = m.G1
	if kt == 0 {
		goto dv
	}
	cl = bd
	aA = em
dw:
	kv = m.G1
	if kv == 0 {
		goto dx
	}
	eq = cl
	ab = bf
dy:
	kw = m.G1
	if kw == 0 {
		goto dz
	}
dA:
	ky = m.G1
	er = 0
	if base.B2i32(ky == er)|base.B2i32(bg == er) != 0 {
		goto dB
	}
	co = ab
dC:
	kB = m.G1
	if kB == 0 {
		bi = o
		aE = co
		goto o
	}
	aD = co
p:
	kC = m.G1
	if kC == 0 {
		goto dD
	}
dE:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(bg == 1) != 0 {
		goto dF
	}
	es = aD
dG:
	bi = o
	aE = es
o:
	kG = m.G1
	if kG == 0 {
		goto dH
	}
	et = bi
	eu = aE
dI:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(bg == 2) != 0 {
		goto dJ
	}
dK:
	kJ = m.G1
	if kJ == 0 {
		goto dL
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	kT = m.G1
	if kT == 1 {
		e = az
		f = G
		g = k
		j = C
		h = c
		i = 9
		goto a
	}
	H = ev
	goto aP
dr:
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg - 16
	kh = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(kh)))
	ki = *(*int32)(unsafe.Add(a, uint32(be)))
	kj = *(*int32)(unsafe.Add(a, uint32(be)+4))
	kk = *(*int32)(unsafe.Add(a, uint32(be)+8))
	kl = *(*int32)(unsafe.Add(a, uint32(be)+12))
	o = ki
	aa = kj
	em = kl
	bf = kk
	goto ds
q:
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = cs
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO + 4
	kP = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = cq
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = aA
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS + 16
	ev = 0
	goto B
dt:
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp - 4
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	bg = ks
	goto du
dv:
	ku = m.G0
	en = ku - 16
	m.G0 = en
	cl = base.B2i32(aa&1 == 0)
	aA = en
	goto dw
dx:
	if cl != 0 {
		ep = bf
		goto C
	}
	aB = aa >> 1
	if aB == 0 {
		et = o
		eu = bf
		goto dI
	}
	cm = 1
	if o&cm == 0 {
		ep = cm
		goto C
	}
	cn = o >> 1
	if base.B2i32(cn == -1073741824)&base.B2i32(aB == -1) != 0 {
		bi = cn
		aE = cm
		goto o
	}
	aC = base.I32_rem_s(cn, aB)
	if 0 < aB {
		goto dM
	}
	if aC <= 0 {
		bh = aC
		goto D
	}
dN:
	bh = aC + aB
D:
	eo = 1
	bi = bh
	aE = bh<<(uint(eo)%32) | eo
	goto o
C:
	eq = base.B2i32(o == 0)
	ab = ep
	goto dy
dM:
	if aC < 0 {
		goto dN
	}
	bh = aC
	goto D
dz:
	if eq != 0 {
		aD = ab
		goto p
	}
	if o&3 != 0 {
		aD = ab
		goto p
	}
	kx = *(*int32)(unsafe.Add(a, uint32(o)))
	if kx&31 != 10 {
		aD = ab
		goto p
	}
	goto dA
dB:
	m.StepsLeft = b - 1
	kz = Fn4261(m, o, aa)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		cq = o
		cr = ab
		cs = 0
		goto q
	}
	co = kz
	goto dC
dD:
	*(*int32)(unsafe.Add(a, uint32(aA))) = aa
	goto dE
dF:
	cp = 1
	m.StepsLeft = b - 1
	kE = Fn10834(m, o, 37, cp, aA)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == cp {
		cq = o
		cr = aD
		cs = cp
		goto q
	}
	es = kE
	goto dG
dH:
	m.G0 = aA + 16
	ev = aE
	goto B
dJ:
	m.StepsLeft = b - 1
	Fn7379(m)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		cq = et
		cr = eu
		cs = 2
		goto q
	}
	goto dK
dL:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	kV = m.G1
	if kV == 2 {
		goto dO
	}
	bk = H
	ct = 1
dP:
	k2 = m.G1
	k3 = m.G1
	if k3 == 2 {
		goto dQ
	}
	ex = 0
dR:
	if base.B2i32(k2 == 0)|base.B2i32(ex == 0) != 0 {
		goto dS
	}
	ey = bk
dT:
	lc = m.G1
	if lc == 0 {
		goto dU
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	lm = m.G1
	if lm == 1 {
		e = H
		f = G
		g = k
		j = C
		h = c
		i = 10
		goto a
	}
	bl = eA
	goto aR
dO:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 8
	kZ = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k0 = *(*int32)(unsafe.Add(a, uint32(ew)))
	k1 = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	bk = k0
	ct = k1
	goto dP
dV:
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(le))) = 0
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 4
	li = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = bk
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = ct
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 8
	eA = 0
	goto E
dQ:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 4
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	ex = k9
	goto dR
dS:
	m.StepsLeft = b - 1
	la = Fn7573(m, bk, ct)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		goto dV
	}
	ey = la
	goto dT
dU:
	eA = ey
	goto E
aS:
	if bl != 0 {
		R = H
		aH = bl
		goto d
	}
	bm = base.B2i32(H&c&1 == 0)
	goto aT
aU:
	if bm != 0 {
		Q = H
		eN = bm
		goto aY
	}
	eB = 1
	cu = c>>(uint(eB)%32) - H>>(uint(eB)%32)
	eC = 0
	cv = base.B2i32(cu+1073741824 < eC)
	if cv != eC {
		bn = cu
		bo = cv
		goto aV
	}
	eD = 1
	R = cu<<(uint(eD)%32) | eD
	aH = cv
	goto d
aW:
	cw = 0
	lq = m.G1
	if lq == 2 {
		goto dW
	}
	aF = bn
	eE = cw
	eF = cw
dX:
	ly = m.G1
	if ly == 2 {
		goto dY
	}
	eG = cw
dZ:
	lF = m.G1
	if lF == 0 {
		goto d0
	}
	bp = eE
	bq = eF
d1:
	lH = m.G1
	eI = 0
	if base.B2i32(lH == eI)|base.B2i32(eG == eI) != 0 {
		goto d2
	}
	P = bp
d3:
	lK = m.G1
	if lK == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	lV = m.G1
	if lV == 1 {
		e = bn
		f = bo
		g = k
		j = C
		h = c
		i = 11
		goto a
	}
	cB = eM
	goto aX
dW:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 12
	lu = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(lu)))
	lv = *(*int32)(unsafe.Add(a, uint32(cx)))
	lw = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	aF = lv
	eE = lw
	eF = lx
	goto dX
d5:
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = 0
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 4
	lR = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aF
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = bq
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 12
	eM = 0
	goto F
dY:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 4
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	eG = lE
	goto dZ
d0:
	eH = aF >> 31
	lG = *(*int32)(unsafe.Add(a, _consts[82]))
	bp = lG
	bq = eH ^ aF - eH
	goto d1
d2:
	cy = 1
	m.StepsLeft = b - 1
	lI = Fn4174(m, bp, cy, cy)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == cy {
		goto d5
	}
	P = lI
	goto d3
d4:
	cz = *(*int32)(unsafe.Add(a, uint32(P)))
	if cz&16384 != 0 {
		goto d6
	}
	lL = *(*int32)(unsafe.Add(a, uint32(P+16)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = bq
	eK = cz
	eL = 1
d7:
	*(*int32)(unsafe.Add(a, uint32(P+12))) = eL
	if aF < 0 {
		goto d8
	}
d9:
	eM = P
	goto F
d6:
	eJ = cz&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(P))) = eJ
	eK = eJ
	eL = bq
	goto d7
d8:
	*(*int32)(unsafe.Add(a, uint32(P))) = eK & -8193
	goto d9
aZ:
	br = eN
	goto a0
a1:
	if br != 0 {
		ac = Q
		aG = br
		goto g
	}
	eO = c & 3
	if eO != 0 {
		ac = Q
		aG = eO
		goto g
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	eQ = base.B2i32(eP&31 != 10)
	if eP&31 != 10 {
		ac = Q
		aG = eQ
		goto g
	}
	bs = eQ
	goto a2
a3:
	m.StepsLeft = b - 1
	l3 = Fn4253(m, c, Q)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == 1 {
		e = Q
		f = bs
		g = k
		j = C
		h = c
		i = 12
		goto a
	}
	cC = l3
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(D))) = ac
	goto a6
a7:
	eR = 1
	m.StepsLeft = b - 1
	l8 = Fn10834(m, c, 45, eR, D)
	a = m.M
	b = m.StepsLeft
	l9 = m.G1
	if l9 == eR {
		e = ac
		f = aG
		g = k
		j = C
		h = c
		i = 13
		goto a
	}
	eS = l8
	goto a8
a9:
	mb = *(*int32)(unsafe.Add(a, _consts[102]))
	bt = mb
	goto ba
bb:
	eT = 1
	m.StepsLeft = b - 1
	md = Fn10407(m, bt, k, R, eT)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == eT {
		e = R
		f = bt
		g = k
		j = C
		h = c
		i = 14
		goto a
	}
	cD = md
	goto bc
bd:
	m.G0 = D + 16
	m.StepsLeft = b
	return cD
bf:
	eU = 0
	mh = m.G1
	if mh == 2 {
		goto ea
	}
	bv = bu
	cI = eU
	cJ = 1
eb:
	mp = m.G1
	if mp == 2 {
		goto ec
	}
	cK = eU
ed:
	mw = m.G1
	eV = 0
	if base.B2i32(mw == eV)|base.B2i32(cK == eV) != 0 {
		goto ee
	}
	cL = bv
ef:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(cK == 1) != 0 {
		goto eg
	}
eh:
	mB = m.G1
	if mB == 0 {
		goto ei
	}
ej:
	mL = m.G1
	if mL == 1 {
		e = bu
		f = cE
		g = cF
		j = cQ
		h = cG
		i = 15
		goto a
	}
	goto bg
ea:
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk - 12
	ml = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(ml)))
	mm = *(*int32)(unsafe.Add(a, uint32(cH)))
	mn = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	mo = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	bv = mm
	cI = mn
	cJ = mo
	goto eb
G:
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = eY
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG + 4
	mH = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = eX
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = cJ
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK + 12
	goto ej
ec:
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms - 4
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	cK = mv
	goto ed
ee:
	m.StepsLeft = b - 1
	mx = Fn10800(m, bv, cI, cJ)
	a = m.M
	b = m.StepsLeft
	my = m.G1
	if my == 1 {
		eX = bv
		eY = 0
		goto G
	}
	cL = mx
	goto ef
eg:
	m.StepsLeft = b - 1
	Fn5210(m, cL)
	a = m.M
	b = m.StepsLeft
	eW = 1
	mA = m.G1
	if mA == eW {
		eX = cL
		eY = eW
		goto G
	}
	goto eh
ei:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	mO = *(*int32)(unsafe.Add(a, _consts[10]))
	cN = mO
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn5036(m, cN, 25234979, 0)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == 1 {
		e = cN
		f = e0
		g = e1
		j = fb
		h = e2
		i = 16
		goto a
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c3, c4, c5, c6, c7, c, c8, c9, da, db, dc, dd, de, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw int32
	var dx, dy, g, p, C, S, T, k, D, bD, bE, bF, ay, bG, bH, az int32
	var bI, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, dz, dA, dB int32
	var dC, dD, dE, dF, ag, dG, dH, ah, bJ, bK, bL, bM, bN, ai, aA, l int32
	var aB, q, E, dI, bO, bP, F, r, bQ, aC, bR, dJ, bS, bT, s, t int32
	var dK, bU, aD, bV, aE, dL, bW, bX, dM, dN, dO, dP, dQ, bY, dR, dS int32
	var aF, aj, dT, dU, dV, dW, dX, dY, dZ, bZ, d0, d1, b0, d2, b1, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, b2, eb, ec, ed, ee, ef, aG, eg, b3 int32
	var ak, b4, b5, b6, b7, b8, G, H, I, J, eh, ei, b9, ca, al, aH int32
	var ej, cb, ek, cc, el, am, em, cd, ce, aI, cf, cg, ch, ci, en, cj int32
	var u, aJ, aK, aL, aM, aN, eo, ck, cl, cm, cn, co, cp, cq, an, ao int32
	var aO, aP, aQ, aR, aS, ap, aT, K, aU, n, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, ep, cr, cs, ct, cu, cv, cw, cx, v, cy, f, a4, j int32
	var L, cz, cA, cB, cC, cD, aq, N, cE, cF, eq, er, h, es, a5, cG int32
	var cH, cI, cJ, a6, cK, ar, a7, et, cL, eu, ev, ew, a8, cM, ex, ey int32
	var ez, eA, a9, eB, cN, O, as, P, o, w, x, y, z, A, B, eC int32
	var eD, eE, i, eF, eG, eH, at, Q, eI, cO, ba, au, bb, cP, av, cQ int32
	var cR, cS, cT, bc, cU, bd, cV, cW, be, cX, eJ, aw, R, eK, cY, cZ int32
	var bf, c0, eL, c1, ax, c2, bg, eM, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, eN, eO int32
	var eP, eQ, eR, eS, d, eT, eU, eV int32
	e = 0
	c3 = m.G1
	if c3 == 2 {
		goto h
	}
	g = l0
	p = l1
	C = l2
	S = l3
	T = l4
	k = l5
	D = l6
	bD = e
	bE = e
	bF = e
	ay = e
	bG = e
	bH = e
	az = e
	bI = e
	U = e
	V = e
	W = e
	X = e
	Y = e
	Z = e
	aa = e
	ab = e
	ac = e
	ad = e
	ae = e
	af = e
i:
	dz = m.G1
	if dz == 2 {
		goto j
	}
	ag = e
k:
	dG = m.G1
	if dG == 0 {
		goto l
	}
	ai = bD
	aA = bE
	l = bF
	aB = bG
	q = bH
	E = bI
m:
	dI = m.G1
	if dI == 0 {
		goto n
	}
	bO = ai
	bP = aA
o:
	F = bO
	r = bP
	bQ = ay
	aC = aB
	bR = az
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = m.G1
	if dJ == 0 {
		goto q
	}
	s = bQ
	t = bR
r:
	dK = m.G1
	if dK == 0 {
		goto s
	}
	aE = aC
t:
	dL = m.G1
	bW = 0
	if base.B2i32(dL == bW)|base.B2i32(ag == bW) != 0 {
		goto u
	}
v:
	ef = m.G1
	if ef == 0 {
		goto w
	}
	aG = aE
x:
	eg = m.G1
	if eg == 0 {
		goto y
	}
	b5 = F
	b6 = r
	b7 = s
z:
	b8 = b5
	G = b6
	H = b7
	I = aG
	J = t
A:
	eh = m.G1
	if eh == 0 {
		goto B
	}
	al = p
	aH = b8
C:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(ag == 1) != 0 {
		goto D
	}
	am = G
E:
	em = m.G1
	if em == 0 {
		goto F
	}
	ce = al
	aI = aH
	cf = am
	cg = H
	ch = I
	ci = J
G:
	en = m.G1
	if en != 0 {
		goto H
	}
	cj = aI
I:
	u = ce
	aJ = aI
	aK = cf
	aL = cg
	aM = cj
	aN = ci
c:
	eo = m.G1
	if eo == 0 {
		goto J
	}
	co = C
	cp = aJ
	cq = aL
	an = X
	ao = Y
	aO = ac
	aP = ad
	aQ = ae
K:
	aR = u
	aS = co
	ap = cp
	aT = aK
	K = l
	aU = cq
	n = aM
	aV = q
	aW = aN
	aX = U
	aY = V
	aZ = W
	a0 = Z
	a1 = aa
	a2 = ab
	a3 = af
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = m.G1
	if ep == 0 {
		goto L
	}
	cs = aR
	ct = aS
	cu = aT
	cv = a0
	cw = a1
M:
	cx = cs
	v = ct
	cy = ap
	f = cu
	a4 = K
	j = aU
	L = n
	cz = aV
	cA = aW
	cB = aX
	cC = aY
	cD = aZ
	aq = cv
	N = cw
	cE = a2
	cF = a3
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = m.G1
	if eq == 0 {
		goto O
	}
	O = cx
	as = cy
	P = a4
	o = cz
	w = cA
	x = cB
	y = cC
	z = cD
	A = cE
	B = cF
P:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(ag == 2) != 0 {
		goto Q
	}
	i = as
R:
	eF = m.G1
	if eF == 0 {
		goto S
	}
	cS = O
	cT = v
	bc = i
	cU = f
	bd = P
	cV = j
	cW = L
	be = aq
	cX = N
T:
	eJ = m.G1
	if be&base.B2i32(eJ == 0) != 0 {
		aR = cS
		aS = cT
		ap = bc
		aT = cU
		K = bd
		aU = cV
		n = cW
		aV = o
		aW = w
		aX = x
		aY = y
		aZ = z
		a0 = be
		a1 = cX
		a2 = A
		a3 = B
		goto d
	}
	aw = bc
	R = bd
a:
	eK = m.G1
	if eK == 0 {
		goto U
	}
	c2 = aw
V:
	bg = c2
e:
	eM = m.G1
	if eM == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 108
	c7 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	da = *(*int32)(unsafe.Add(a, uint32(c)+12))
	db = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	de = *(*int32)(unsafe.Add(a, uint32(c)+28))
	df = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+40))
	di = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+64))
	do = *(*int32)(unsafe.Add(a, uint32(c)+68))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+72))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+76))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+84))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+88))
	du = *(*int32)(unsafe.Add(a, uint32(c)+92))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+96))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+100))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+104))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = c8
	p = dy
	C = c9
	S = da
	T = db
	k = dc
	D = dd
	bD = de
	bE = df
	bF = dg
	ay = dh
	bG = di
	bH = dj
	az = dk
	bI = dl
	U = dm
	V = dn
	W = do
	X = dp
	Y = dq
	Z = dr
	aa = ds
	ab = dt
	ac = du
	ad = dv
	ae = dw
	af = dx
	goto i
b:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = bC
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bj
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bk
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bl
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bm
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bn
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bo
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bp
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = bq
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = br
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = bs
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = bt
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = bu
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bv
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bw
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = bx
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = by
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = bz
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = bA
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = bB
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 108
	m.StepsLeft = b
	return 0
j:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	ag = dF
	goto k
l:
	dH = m.G0
	ah = dH - 16
	m.G0 = ah
	bJ = *(*int32)(unsafe.Add(a, uint32(g+48)))
	bK = bJ + 20
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ah + 15
	if bL == 5 {
		goto X
	}
Y:
	bM = 0
	bN = *(*int32)(unsafe.Add(a, uint32(g+60)))
	ai = base.B2i32(bN-1 < bM)
	aA = bL
	l = bN
	aB = bM
	q = bJ
	E = ah
	goto m
X:
	*(*int32)(unsafe.Add(a, uint32(bK))) = 3
	goto Y
n:
	if ai != 0 {
		b8 = ai
		G = aA
		H = ay
		I = aB
		J = az
		goto A
	}
	bO = l
	bP = q + l*24 - 4
	goto o
q:
	bS = *(*int32)(unsafe.Add(a, uint32(r)))
	bT = 2
	s = bS
	t = base.B2i32(uint32(bS-bT) < uint32(bT))
	goto r
s:
	if t != 0 {
		aG = aC
		goto x
	}
	bU = base.B2i32(6 < uint32(s))
	if bU == 0 {
		goto Z
	}
	bV = bU
aa:
	aE = bV
	goto t
Z:
	aD = int32(1) << (uint(s) % 32) & 115
	if aD != 0 {
		ce = p
		aI = F
		cf = r
		cg = s
		ch = aD
		ci = t
		goto G
	}
	bV = aD
	goto aa
u:
	bX = 0
	dM = m.G1
	if dM == 2 {
		goto ab
	}
	aF = 25182621
	aj = bX
ac:
	dT = m.G1
	if dT == 2 {
		goto ad
	}
	bZ = bX
ae:
	d0 = m.G1
	if d0 == 0 {
		goto af
	}
ag:
	d2 = m.G1
	b1 = 0
	if base.B2i32(d2 == b1)|base.B2i32(bZ == b1) != 0 {
		goto ah
	}
ai:
	d4 = m.G1
	if d4 == 0 {
		goto aj
	}
ak:
	ee = m.G1
	if ee == 1 {
		bh = p
		bi = C
		bj = F
		bk = r
		bl = l
		bm = s
		bn = aE
		bo = q
		bp = t
		bq = U
		br = V
		bs = W
		bt = X
		bu = Y
		bv = Z
		bw = aa
		bx = ab
		by = ac
		bz = ad
		bA = ae
		bB = af
		bC = 0
		goto b
	}
	goto v
ab:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 8
	dQ = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(bY)))
	dS = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	aF = dR
	aj = dS
	goto ac
al:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = 0
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = aF
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = aj
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 8
	goto ak
ad:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bZ = dZ
	goto ae
af:
	d1 = m.G0
	b0 = d1 - 16
	m.G0 = b0
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = aj
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5064(m, aF, aj)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto al
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	b3 = r - 24
	ak = F - 1
	b4 = base.B2i32(0 < ak)
	if 0 < ak {
		F = ak
		r = b3
		bQ = b4
		aC = aG
		bR = t
		goto p
	}
	b5 = ak
	b6 = b3
	b7 = b4
	goto z
B:
	ei = base.B2i32(k&262144 == 0)
	if k&262144 == 0 {
		u = p
		aJ = ei
		aK = G
		aL = H
		aM = I
		aN = J
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(q+l*24-4)))
	ca = base.B2i32(b9 != 2)
	if b9 != 2 {
		u = p
		aJ = ca
		aK = G
		aL = H
		aM = I
		aN = J
		goto c
	}
	al = k&-393217 | 131072
	aH = ca
	goto C
D:
	cb = 0
	m.StepsLeft = b - 1
	ek = Fn10460(m, g, cb, cb, S, T, al, D)
	a = m.M
	b = m.StepsLeft
	cc = 1
	el = m.G1
	if el == cc {
		bh = al
		bi = C
		bj = aH
		bk = G
		bl = l
		bm = H
		bn = I
		bo = q
		bp = J
		bq = U
		br = V
		bs = W
		bt = X
		bu = Y
		bv = Z
		bw = aa
		bx = ab
		by = ac
		bz = ad
		bA = ae
		bB = af
		bC = cc
		goto b
	}
	am = ek
	goto E
F:
	if am == 3 {
		goto am
	}
	cd = am
an:
	bg = cd
	goto e
am:
	cd = 5
	goto an
H:
	cj = ch
	goto I
J:
	ck = E + 15
	if u != 0 {
		goto ao
	}
	cl = ck
ap:
	cm = E + 8
	if u != 0 {
		goto aq
	}
	cn = cm
ar:
	co = cm
	cp = ck
	cq = k
	an = g - -64
	ao = g + 60
	aO = cl
	aP = cn
	aQ = g + 48
	goto K
ao:
	cl = C
	goto ap
aq:
	cn = u
	goto ar
L:
	if K <= n {
		aw = ap
		R = K
		goto a
	}
	cr = n * 24
	cs = cr
	ct = cr - 16
	cu = n + 1
	cv = 0
	cw = n
	goto M
O:
	er = *(*int32)(unsafe.Add(a, uint32(aQ)))
	h = v + er
	if f != 1 {
		goto as
	}
	a5 = aP
	cG = aO
at:
	cH = 1
	cI = f - cH
	if cI != a4-cH {
		goto au
	}
	a8 = S
	cM = T
av:
	ex = *(*int32)(unsafe.Add(a, uint32(a8)))
	ey = *(*int32)(unsafe.Add(a, uint32(a5)))
	ez = *(*int32)(unsafe.Add(a, uint32(h+16)))
	eA = *(*int32)(unsafe.Add(a, uint32(an)))
	if cI == eA {
		goto aw
	}
	a9 = j | 131072
ax:
	eB = base.B2i32(f != 1)
	if f != 1 {
		goto ay
	}
	cN = a9
az:
	O = a5
	as = cN
	P = eB
	o = a8
	w = cM
	x = ey
	y = ex
	z = h + 36
	A = cG
	B = ez
	goto P
as:
	es = *(*int32)(unsafe.Add(a, uint32(h+4)))
	a5 = h
	cG = es
	goto at
au:
	cJ = h + 20
	a6 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = h + 24
	ar = *(*int32)(unsafe.Add(a, uint32(cK)))
	if a6 != ar {
		goto aA
	}
aB:
	ew = *(*int32)(unsafe.Add(a, uint32(h+32)))
	a8 = h + 28
	cM = ew
	goto av
aA:
	a7 = h + 28
	et = *(*int32)(unsafe.Add(a, uint32(a7)))
	cL = et - ar
	if cL != 0 {
		goto aC
	}
aD:
	eu = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ev + (a6 - ar)
	goto aB
aC:
	base.MemoryCopy(m, a6, ar, cL)
	goto aD
aw:
	a9 = j
	goto ax
ay:
	cN = a9 & -262145
	goto az
Q:
	m.StepsLeft = b - 1
	eD = Fn10464(m, O, o, A, w, B, as)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		bh = O
		bi = v
		bj = as
		bk = f
		bl = P
		bm = j
		bn = L
		bo = o
		bp = w
		bq = x
		br = y
		bs = z
		bt = an
		bu = ao
		bv = aq
		bw = N
		bx = A
		by = aO
		bz = aP
		bA = aQ
		bB = B
		bC = 2
		goto b
	}
	i = eD
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	eG = *(*int32)(unsafe.Add(a, uint32(O)))
	if eG == x {
		goto aE
	}
aF:
	at = 1
aG:
	if 6 < uint32(i) {
		goto f
	}
	if i != 4 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = f
f:
	cO = N + 1
	if P != 0 {
		goto aI
	}
	ba = j & -262145
aJ:
	if j&262144 != 0 {
		goto aK
	}
	au = L
aL:
	if P != 0 {
		goto aM
	}
	bb = au
aN:
	cP = v + 24
	av = *(*int32)(unsafe.Add(a, uint32(ao)))
	cQ = base.B2i32(f < av)
	cR = f + 1
	if f < av {
		cx = au
		v = cP
		cy = cQ
		f = cR
		a4 = av
		j = ba
		L = bb
		cz = o
		cA = w
		cB = x
		cC = y
		cD = z
		aq = at
		N = cO
		cE = A
		cF = B
		goto N
	}
	cS = au
	cT = cP
	bc = cQ
	cU = cR
	bd = av
	cV = ba
	cW = bb
	be = at
	cX = cO
	goto T
aE:
	eH = *(*int32)(unsafe.Add(a, uint32(o)))
	if y == eH {
		at = aq
		goto aG
	}
	goto aF
aH:
	if int32(1)<<(uint(i)%32)&99 == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(ao)))
	if f == 0 {
		aw = i
		R = Q
		goto a
	}
	eI = base.B2i32(f != Q)
	if f != Q {
		aR = eI
		aS = v
		ap = i
		aT = f
		K = Q
		aU = k
		n = f
		aV = o
		aW = w
		aX = x
		aY = y
		aZ = z
		a0 = at
		a1 = N
		a2 = A
		a3 = B
		goto d
	}
	aw = i
	R = Q
	goto a
aI:
	ba = j
	goto aJ
aK:
	au = 1
	goto aL
aM:
	bb = L
	goto aN
U:
	cY = R*24 + 20
	cZ = R
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = cZ - 1
	if bf < 0 {
		goto aP
	}
	c0 = cY - 24
	eL = *(*int32)(unsafe.Add(a, uint32(g+48)))
	c1 = c0 + eL
	ax = *(*int32)(unsafe.Add(a, uint32(c1)))
	if ax == 3 {
		cY = c0
		cZ = bf
		goto aO
	}
	if 6 < uint32(ax) {
		goto g
	}
	if int32(1)<<(uint(ax)%32)&99 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = 3
g:
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	bg = ax
	goto e
aP:
	*(*int32)(unsafe.Add(a, uint32(D))) = -1
	c2 = 3
	goto V
W:
	m.G0 = E + 16
	m.StepsLeft = b
	return bg
}
func Fn10706(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, hb, hc, hd, he, hf, B, hg, hh, hi, hj, hk, hl, hm, hn, c int32
	var r, dC, t, s, u, dD, aJ, ho, hp, hq, hr, hs, ht, hu, g, hv int32
	var hw, dE, R, v, hx, aK, w, ad, hy, dF, b4, hz, dG, hA, hB, b5 int32
	var hC, hD, hE, hF, hG, b6, hH, hI, hJ, ae, dH, dI, hK, hL, hM, hN int32
	var hO, hP, hQ, b7, hR, hS, b8, hT, hU, hV, hW, aL, b9, hX, dJ, hY int32
	var hZ, ca, h0, h1, dK, h2, h3, dL, dM, h4, h5, h6, h7, h8, h9, cb int32
	var ia, ib, ic, dN, id, ie, ig, ih, d, ii, dO, ij, aM, ik, il, im int32
	var in, io, af, ip, iq, ir, is, it, L, ag, dP, dQ, dR, iu, iv, iw int32
	var ix, iy, iz, iA, aN, iB, iC, dS, dT, ah, aO, ai, iD, dU, iE, dV int32
	var iF, iG, aP, iH, iI, iJ, aQ, cc, iK, S, iL, iM, dW, iN, cd, iO int32
	var dX, iP, iQ, iR, dY, iS, ce, iT, dZ, aR, iU, cf, cg, ch, iV, iW int32
	var iX, iY, iZ, i0, aj, i1, i2, i3, d0, i4, ak, i5, i6, ci, aS, i7 int32
	var i8, i9, ja, jb, jc, d1, jd, je, cj, ck, jf, jg, jh, ji, jj, jk int32
	var jl, jm, d2, jn, jo, jp, jq, jr, js, jt, ju, d3, jv, jw, jx, jy int32
	var jz, e, f, jA, jB, aT, jC, aU, jD, al, jE, jF, jG, jH, jI, aV int32
	var jJ, jK, jL, jM, aW, d4, d5, d6, jN, jO, jP, jQ, jR, jS, jT, d7 int32
	var jU, jV, cl, d8, d9, ea, eb, ec, jW, aX, jX, ed, aY, ee, aZ, jY int32
	var ef, jZ, eg, eh, ei, ej, ek, j0, cm, cn, j1, el, co, j2, j3, j4 int32
	var j5, j6, j7, j8, j9, a0, ka, kb, kc, kd, em, ke, kf, en, x, T int32
	var am, kg, eo, kh, cp, ki, kj, kk, kl, km, ep, kn, ko, eq, er, kp int32
	var kq, kr, ks, kt, ku, kv, es, kw, kx, et, ky, a1, a2, kz, kA, eu int32
	var a3, kB, ev, kC, kD, ew, cq, kE, kF, kG, kH, kI, kJ, kK, ex, kL int32
	var kM, kN, ey, kO, y, kP, kQ, ez, eA, eB, cr, cs, kR, kS, kT, eC int32
	var a4, U, ct, kU, eD, cu, cv, a5, eE, eF, eG, eH, eI, cw, eJ, eK int32
	var cx, eL, eM, cy, eN, eO, kV, a6, N, a7, kW, kX, an, kY, eP, kZ int32
	var cz, k0, k1, k2, k3, k4, eQ, k5, k6, eR, eS, k7, k8, k9, la, lb int32
	var lc, ld, eT, le, lf, eU, lg, a8, a9, lh, li, eV, ba, lj, eW, lk int32
	var ll, eX, cA, lm, ln, lo, lp, lq, lr, ls, eY, lt, lu, lv, eZ, lw int32
	var z, lx, ly, e0, e1, e2, cB, cC, lz, lA, lB, e3, bb, cD, cE, lC int32
	var bc, cF, cG, bd, e4, e5, cH, e6, e7, cI, cJ, cK, e8, e9, fa, cL int32
	var cM, cN, fb, fc, fd, fe, lD, ff, lE, fg, lF, cO, fh, fi, O, P int32
	var lG, lH, C, lI, fj, lJ, lK, cP, lL, fk, lM, lN, ao, fl, cQ, cR int32
	var be, bf, lO, fm, lP, lQ, lR, lS, lT, bg, lU, lV, lW, lX, cS, D int32
	var bh, fn, lY, lZ, l2, l3, l4, l5, l6, V, l7, l8, fo, l9, cT, E int32
	var ma, mb, mc, ap, md, fp, me, fq, mf, mg, bi, mh, mi, cU, mj, mk int32
	var cV, ml, mm, mn, bj, mo, mp, mq, cW, mr, cX, ms, fr, mt, mu, aq int32
	var ar, as, mv, mw, mx, my, mz, mA, bk, mB, mC, mD, mE, mF, bl, mG int32
	var mH, mI, mJ, mK, at, mL, mM, mN, mO, mP, W, fs, ft, fu, cY, mQ int32
	var mR, mS, mT, mU, mV, mW, cZ, mX, mY, fv, mZ, m0, bm, au, Q, m1 int32
	var bn, m2, fw, m3, fx, m4, fy, m5, fz, m6, c0, bo, m7, c1, m8, m9 int32
	var av, na, nb, fA, nc, nd, ne, nf, ng, nh, ni, fB, fC, fD, nj, nk int32
	var nl, nm, nn, no, aw, np, nq, nr, ns, nt, fE, bp, bq, nu, nv, br int32
	var nw, bs, nx, ny, nz, nA, nB, bt, nC, nD, nE, nF, F, X, ax, fF int32
	var nG, nH, nI, nJ, nK, nL, nM, c2, nN, Y, nO, nP, fG, fH, fI, bu int32
	var bv, nQ, c3, fJ, nR, fK, nS, nT, nU, fL, nV, fM, bw, bx, nW, nX int32
	var c4, nY, fN, nZ, n0, fO, fP, fQ, fR, n1, n2, n3, n4, n5, n6, by int32
	var n7, n8, n9, fS, oa, A, ob, oc, bz, od, bA, oe, of, og, oh, oi int32
	var bB, oj, ok, ol, om, G, Z, ay, fT, on, oo, op, oq, or, os, ot int32
	var c5, ou, aa, ov, ow, fU, fV, fW, bC, bD, ox, c6, fX, oy, fY, oz int32
	var oA, oB, fZ, oC, f0, bE, bF, oD, oE, c7, oF, f1, oG, oH, f2, f3 int32
	var f4, f5, oI, oJ, oK, oL, oM, oN, bG, oO, oP, oQ, f6, oR, H, oS int32
	var f7, oT, f8, f9, c8, ga, gb, bH, oU, oV, oW, bI, c9, da, bJ, oX int32
	var db, oY, oZ, o0, o1, o2, bK, o3, o4, o5, o6, dc, dd, gc, gd, o7 int32
	var o8, o9, pa, pb, pc, pd, ge, pe, pf, az, bL, bM, de, pg, gf, ph int32
	var pi, gg, pj, pk, df, gh, pl, pm, pn, po, pp, pq, bN, pr, ps, pt int32
	var gi, pu, gj, dg, aA, bO, bP, pv, gk, ab, bQ, pw, px, bR, py, bS int32
	var pz, aB, pA, pB, pC, pD, pE, bT, pF, pG, pH, pI, bU, gl, gm, gn int32
	var pJ, pK, pL, pM, pN, pO, pP, gp, pQ, pR, dh, gq, gr, gs, gt, gu int32
	var pS, bV, pT, gv, bW, gw, bX, pU, gx, pV, gy, gz, gA, gB, gC, pW int32
	var di, dj, pX, gD, dk, pY, pZ, p0, p1, p2, p3, p4, p5, bY, p6, p7 int32
	var p8, p9, bZ, qa, dl, dm, b0, gE, gF, gG, gH, gI, dn, gJ, gK, do int32
	var gL, gM, dp, gN, gO, qb, b1, gP, gQ, I, qc, gR, qd, qe, dq, qf int32
	var gS, qg, b2, qh, gT, gU, gV, gW, dr, ds, dt, qi, gX, gY, gZ, qj int32
	var ac, aC, aD, aE, aF, aG, aH, aI, qk, ql, qm, du, dv, g0, g1, g2 int32
	var g3, g4, g5, qn, qo, qp, qq, qr, qs, dw, qt, qu, qv, b3, dx, dy int32
	var qw, qx, qy, qz, qA, qB, qC, dz, qD, g6, qE, qF, dA, qG, g7, qH int32
	var qI, g8, g9, qJ, qK, qL, qM, qN, qO, dB, qP, qQ, qR, qS, qT, h int32
	var i, j, k, l, n, o, p, q, qU, qV, qW, qX, qY, qZ, J, q0 int32
	var q1, q2 int32
	var ha, q3, q4, q5, q6, q7 int64
	_, _, _, _, _ = m8, m9, nb, ne, ng
	K = 0
	hb = m.G1
	if hb == 2 {
		goto X
	}
	c = l0
	r = l1
	dC = K
	t = K
	s = K
	u = K
	dD = K
	aJ = K
Y:
	ho = m.G1
	if ho == 2 {
		goto Z
	}
	g = K
aa:
	hv = m.G1
	if hv == 0 {
		goto ab
	}
	R = dC
	v = dD
ac:
	hx = m.G1
	if hx == 0 {
		goto ad
	}
	w = R
	ad = aJ
ae:
	hy = m.G1
	if w != 0 {
		goto af
	}
	dF = 1
ag:
	b4 = 0
	hz = m.G1
	if base.B2i32(hz == b4)|base.B2i32(g == b4) != 0 {
		goto ah
	}
	dG = b4
ai:
	if dG != 0 {
		goto aj
	}
ak:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(g == 1) != 0 {
		goto al
	}
am:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(g == 2) != 0 {
		goto an
	}
	d = ad
ao:
	ii = m.G1
	if d != 0 {
		goto ap
	}
	dO = 1
aq:
	if dO != 0 {
		goto ar
	}
	e = r
	f = v
as:
	jA = m.G1
	if jA == 0 {
		goto at
	}
	aT = w
au:
	jC = m.G1
	if jC == 0 {
		goto av
	}
	aU = aT
aw:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(g == 5) != 0 {
		goto ax
	}
ay:
	em = aU
az:
	ke = m.G1
	if ke == 0 {
		goto aA
	}
	x = em
	T = t
	am = u
aB:
	kg = m.G1
	if am != 0 {
		goto aC
	}
	eo = 1
aD:
	if eo == 0 {
		a4 = T
		U = s
		ct = am
		goto j
	}
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(g == 6) != 0 {
		goto aE
	}
	y = s
aF:
	kP = m.G1
	if kP == 0 {
		goto aG
	}
	cs = am
aH:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(g == 7) != 0 {
		goto aI
	}
	eC = T
aJ:
	a4 = eC
	U = y
	ct = cs
j:
	kU = m.G1
	if kU == 0 {
		goto aK
	}
	N = a4
	a7 = ct
aL:
	kW = m.G1
	if kW == 0 {
		goto aM
	}
	an = a7
aN:
	kY = m.G1
	if an != 0 {
		goto aO
	}
	eP = 1
aP:
	if eP == 0 {
		bb = x
		cD = U
		cE = an
		goto k
	}
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(g == 8) != 0 {
		goto aQ
	}
	z = U
aR:
	lx = m.G1
	if lx == 0 {
		goto aS
	}
	cC = an
aT:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(g == 9) != 0 {
		goto aU
	}
	e3 = x
aV:
	bb = e3
	cD = z
	cE = cC
k:
	lC = m.G1
	if lC == 0 {
		goto aW
	}
	fh = bb
aX:
	fi = fh
	O = cD
	P = cE
aY:
	lG = m.G1
	if lG == 0 {
		goto aZ
	}
	be = fi
	bf = N
a0:
	lO = m.G1
	if base.B2i32(lO == 0)|base.B2i32(g == 10) != 0 {
		goto a1
	}
a2:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(g == 11) != 0 {
		goto a3
	}
a4:
	nt = m.G1
	if nt == 0 {
		goto a5
	}
	bp = be
	bq = bf
a6:
	nu = m.G1
	if nu == 0 {
		goto a7
	}
	br = bp
a8:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(g == 12) != 0 {
		goto a9
	}
	A = bq
ba:
	ob = m.G1
	if ob == 0 {
		goto bb
	}
	bz = br
bc:
	od = m.G1
	if base.B2i32(od == 0)|base.B2i32(g == 13) != 0 {
		goto bd
	}
	H = bz
be:
	oS = m.G1
	if oS == 0 {
		goto bf
	}
	bI = H
	c9 = A
	da = O
	bJ = P
bg:
	oX = m.G1
	if base.B2i32(oX == 0)|base.B2i32(g == 14) != 0 {
		goto bh
	}
	gj = bI
bi:
	dg = gj
	aA = c9
	bO = da
	bP = bJ
l:
	pv = m.G1
	if pv == 0 {
		goto bj
	}
	ab = c
	bQ = dg
bk:
	pw = m.G1
	if pw == 0 {
		goto bl
	}
	bR = bQ
bm:
	py = m.G1
	if py == 0 {
		goto bn
	}
	bS = bR
bo:
	pz = m.G1
	if base.B2i32(pz == 0)|base.B2i32(g == 15) != 0 {
		goto bp
	}
bq:
	bZ = bS
br:
	qa = m.G1
	if qa == 0 {
		goto bs
	}
	gV = ab
	gW = e
bt:
	dr = gV
	ds = gW
	dt = bZ
m:
	qi = m.G1
	if qi == 0 {
		goto bu
	}
bv:
	gX = dr
	gY = ds
	gZ = dt
bw:
	qj = m.G1
	if qj == 0 {
		goto bx
	}
	ac = gX
	aC = gY
	aD = gZ
	aE = aA
	aF = bO
	aG = bP
	aH = f
	aI = d
e:
	qk = m.G1
	if base.B2i32(qk == 0)|base.B2i32(g == 16) != 0 {
		goto by
	}
bz:
	qm = m.G1
	if qm == 0 {
		goto bA
	}
	du = ac
	dv = aC
	g0 = aD
	g1 = aE
	g2 = aF
	g3 = aG
	g4 = aH
	g5 = aI
bB:
	qn = m.G1
	if base.B2i32(qn == 0)|base.B2i32(g == 17) != 0 {
		goto bC
	}
bD:
	qT = m.G1
	if qT == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 32
	hf = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = *(*int32)(unsafe.Add(a, uint32(B)))
	hh = *(*int32)(unsafe.Add(a, uint32(B)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(B)+12))
	hj = *(*int32)(unsafe.Add(a, uint32(B)+16))
	hk = *(*int32)(unsafe.Add(a, uint32(B)+20))
	hl = *(*int32)(unsafe.Add(a, uint32(B)+24))
	hm = *(*int32)(unsafe.Add(a, uint32(B)+28))
	hn = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c = hg
	r = hn
	dC = hh
	t = hi
	s = hk
	u = hj
	dD = hl
	aJ = hm
	goto Y
a:
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = q
	qW = m.G2
	qX = m.G2
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = qY + 4
	qZ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(qZ)))
	*(*int32)(unsafe.Add(a, uint32(J))) = h
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = p
	q0 = m.G2
	q1 = m.G2
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2 + 32
	m.StepsLeft = b
	return 0
Z:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 4
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	g = hu
	goto aa
ab:
	hw = m.G0
	dE = hw - 16
	m.G0 = dE
	R = base.B2i32(c == 0)
	v = dE
	goto ac
ad:
	if R != 0 {
		ac = c
		aC = r
		aD = R
		aE = t
		aF = s
		aG = u
		aH = v
		aI = aJ
		goto e
	}
	if c&3 != 0 {
		ac = c
		aC = r
		aD = R
		aE = t
		aF = s
		aG = u
		aH = v
		aI = aJ
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if aK&2048 != 0 {
		ac = c
		aC = r
		aD = R
		aE = t
		aF = s
		aG = u
		aH = v
		aI = aK
		goto e
	}
	w = base.B2i32(aK&16415 != 16389)
	ad = aK
	goto ae
af:
	dF = hy
	goto ag
ah:
	dG = dF
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn9517(m, c)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		h = c
		i = r
		j = w
		k = t
		l = s
		n = u
		o = v
		p = ad
		q = 0
		goto a
	}
	goto ak
al:
	b5 = 0
	hC = m.G1
	if hC == 2 {
		goto bF
	}
	ae = c
	dH = b5
	dI = b5
bG:
	hK = m.G1
	if hK == 2 {
		goto bH
	}
	b7 = b5
bI:
	hR = m.G1
	if hR == 0 {
		goto bJ
	}
	aL = dH
	b9 = dI
bK:
	hX = m.G1
	dJ = 0
	if base.B2i32(hX == dJ)|base.B2i32(b7 == dJ) != 0 {
		goto bL
	}
	ca = ae
bM:
	h0 = m.G1
	if h0 == 0 {
		goto bN
	}
bO:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(b7 == 1) != 0 {
		goto bP
	}
bQ:
	h3 = m.G1
	if h3 == 0 {
		goto bR
	}
n:
	dN = 1
	id = m.G1
	if id == dN {
		h = c
		i = r
		j = w
		k = t
		l = s
		n = u
		o = v
		p = ad
		q = dN
		goto a
	}
	goto am
bF:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 12
	hG = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(hG)))
	hH = *(*int32)(unsafe.Add(a, uint32(b6)))
	hI = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	hJ = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	ae = hH
	dH = hJ
	dI = hI
	goto bG
o:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = dM
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = dL
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = b9
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 12
	goto n
bH:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 4
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	b7 = hQ
	goto bI
bJ:
	hS = m.G0
	b8 = hS - 16
	m.G0 = b8
	ha = *(*int64)(unsafe.Add(a, uint32(ae+80)))
	if ha == 0 {
		goto bS
	}
	m.StepsLeft = b - 1
	hV = Fn4361(m, ha)
	a = m.M
	b = m.StepsLeft
	if hV == 0 {
		goto p
	}
q:
	m.G0 = b8 + 16
	goto n
p:
	hW = *(*int32)(unsafe.Add(a, _consts[103]))
	aL = b8
	b9 = hW
	goto bK
bS:
	hT = *(*int32)(unsafe.Add(a, _consts[47]))
	if hT != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	hU = Fn8329(m)
	a = m.M
	b = m.StepsLeft
	if hU != 0 {
		goto q
	}
	goto p
bL:
	m.StepsLeft = b - 1
	hY = Fn4364(m, ae)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		dL = ae
		dM = 0
		goto o
	}
	ca = hY
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(aL))) = ca
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn5036(m, b9, 25209776, aL)
	a = m.M
	b = m.StepsLeft
	dK = 1
	h2 = m.G1
	if h2 == dK {
		dL = ca
		dM = dK
		goto o
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	ig = Fn10693(m, c, r)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		h = c
		i = r
		j = w
		k = t
		l = s
		n = u
		o = v
		p = ad
		q = 2
		goto a
	}
	d = ig
	goto ao
ap:
	dO = ii
	goto aq
ar:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(g == 3) != 0 {
		goto bT
	}
	ak = v
bU:
	i5 = m.G1
	if i5 == 0 {
		goto bV
	}
	aS = r
bW:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(g == 4) != 0 {
		goto bX
	}
bY:
	jz = m.G1
	if jz == 0 {
		goto bZ
	}
	e = aS
	f = ak
	goto as
bT:
	aM = 0
	ik = m.G1
	if ik == 2 {
		goto b0
	}
	L = c
	ag = r
	dP = aM
	dQ = aM
	dR = aM
b1:
	iu = m.G1
	if iu == 2 {
		goto b2
	}
	aN = aM
b3:
	iB = m.G1
	if iB == 0 {
		goto b4
	}
	ah = dP
	aO = dQ
	ai = dR
b5:
	iD = m.G1
	if aO != 0 {
		goto b6
	}
	dU = 1
b7:
	if dU == 0 {
		aR = ah
		goto f
	}
	iE = m.G1
	dV = 0
	if base.B2i32(iE == dV)|base.B2i32(aN == dV) != 0 {
		goto b8
	}
	aP = aO
b9:
	iH = m.G1
	if iH == 0 {
		goto ca
	}
	aQ = ah
	cc = aP
cb:
	iK = m.G1
	if iK == 0 {
		goto cc
	}
	S = aQ
cd:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(aN == 1) != 0 {
		goto ce
	}
	cd = cc
cf:
	iO = m.G1
	if cd != 0 {
		goto cg
	}
	dX = 1
ch:
	if dX == 0 {
		ce = S
		goto r
	}
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(aN == 2) != 0 {
		goto ci
	}
	dY = L
cj:
	iS = m.G1
	if dY|iS == 0 {
		aR = S
		goto f
	}
	ce = S
r:
	iT = m.G1
	if iT != 0 {
		goto ck
	}
	dZ = 6
cl:
	aR = dZ
f:
	iU = m.G1
	if iU == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	i4 = m.G1
	if i4 == 1 {
		h = c
		i = r
		j = w
		k = t
		l = s
		n = u
		o = v
		p = d
		q = 3
		goto a
	}
	ak = d0
	goto bU
b0:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 20
	io = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(io)))
	ip = *(*int32)(unsafe.Add(a, uint32(af)))
	iq = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(af)+12))
	is = *(*int32)(unsafe.Add(a, uint32(af)+16))
	it = *(*int32)(unsafe.Add(a, uint32(af)+4))
	L = ip
	ag = it
	dP = iq
	dQ = ir
	dR = is
	goto b1
g:
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = ch
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 4
	i0 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = L
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = cg
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = ai
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 20
	d0 = 0
	goto s
b2:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	aN = iA
	goto b3
b4:
	iC = m.G0
	dS = iC - 16
	m.G0 = dS
	dT = 0
	ah = dT
	aO = base.B2i32(L == dT)
	ai = dS
	goto b5
b6:
	dU = iD
	goto b7
b8:
	m.StepsLeft = b - 1
	iF = Fn10722(m, L, ag, ai)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		cf = ah
		cg = aO
		ch = 0
		goto g
	}
	aP = iF
	goto b9
ca:
	iI = base.B2i32(aP == 0)
	if aP == 0 {
		aR = ah
		goto f
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aQ = base.B2i32(iJ != 10)
	cc = iI
	goto cb
cc:
	if aQ != 0 {
		ce = aQ
		goto r
	}
	S = 0
	goto cd
ce:
	m.StepsLeft = b - 1
	iM = Fn10702(m, L, ag, 0)
	a = m.M
	b = m.StepsLeft
	dW = 1
	iN = m.G1
	if iN == dW {
		cf = S
		cg = cc
		ch = dW
		goto g
	}
	cd = iM
	goto cf
cg:
	dX = iO
	goto ch
ci:
	m.StepsLeft = b - 1
	iQ = Fn10700(m, L, ag)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		cf = S
		cg = cd
		ch = 2
		goto g
	}
	dY = iQ
	goto cj
ck:
	dZ = ce
	goto cl
cm:
	m.G0 = ai + 16
	d0 = aR
	goto s
bV:
	if r&1 != 0 {
		goto cn
	}
	m.StepsLeft = b - 1
	i6 = Fn9954(m, r)
	a = m.M
	b = m.StepsLeft
	ci = i6
co:
	if ak != 0 {
		du = c
		dv = ci
		g0 = w
		g1 = t
		g2 = s
		g3 = u
		g4 = ak
		g5 = d
		goto bB
	}
	aS = ci
	goto bW
cn:
	ci = r<<8 | 14
	goto co
bX:
	i8 = m.G1
	if i8 == 2 {
		goto cp
	}
	cj = c
	ck = aS
cq:
	jf = m.G1
	jg = m.G1
	if jg == 2 {
		goto cr
	}
	d2 = 0
cs:
	if base.B2i32(jf == 0)|base.B2i32(d2 == 0) != 0 {
		goto ct
	}
cu:
	jo = m.G1
	if jo == 0 {
		goto cv
	}
cw:
	jy = m.G1
	if jy == 1 {
		h = c
		i = aS
		j = w
		k = t
		l = s
		n = u
		o = ak
		p = d
		q = 4
		goto a
	}
	goto bY
cp:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 8
	jc = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(jc)))
	jd = *(*int32)(unsafe.Add(a, uint32(d1)))
	je = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	cj = jd
	ck = je
	goto cq
cx:
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = 0
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 4
	ju = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = cj
	*(*int32)(unsafe.Add(a, uint32(d3)+4)) = ck
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 8
	goto cw
cr:
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj - 4
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	d2 = jm
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn10687(m, 25290477, cj, ck)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		goto cx
	}
	goto cu
cv:
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	jB = *(*int32)(unsafe.Add(a, _consts[47]))
	aT = jB
	goto au
av:
	if aT != 0 {
		em = aT
		goto az
	}
	aU = f + 12
	goto aw
ax:
	al = 0
	jE = m.G1
	if jE == 2 {
		goto cy
	}
	aW = aU
	d4 = al
	d5 = al
	d6 = al
cz:
	jN = m.G1
	if jN == 2 {
		goto cA
	}
	d7 = al
cB:
	jU = m.G1
	if jU == 0 {
		goto cC
	}
	ed = al
	aY = d4
	ee = d5
	aZ = d6
cD:
	jY = m.G1
	if jY == 0 {
		goto cE
	}
	cn = ee
cF:
	j1 = m.G1
	el = 0
	if base.B2i32(j1 == el)|base.B2i32(d7 == el) != 0 {
		goto cG
	}
t:
	j3 = m.G1
	if j3 == 0 {
		goto cH
	}
u:
	kd = m.G1
	if kd == 1 {
		h = c
		i = e
		j = aU
		k = t
		l = s
		n = u
		o = f
		p = d
		q = 5
		goto a
	}
	goto ay
cy:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 16
	jI = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(jI)))
	jJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	jK = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	jL = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	jM = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aW = jJ
	d4 = jM
	d5 = jK
	d6 = jL
	goto cz
cI:
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = co
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 4
	j9 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = aW
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = aY
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 16
	goto u
cA:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 4
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	d7 = jT
	goto cB
cC:
	jV = m.G0
	cl = jV - 16
	m.G0 = cl
	d8 = *(*int32)(unsafe.Add(a, _consts[79]))
	d9 = *(*int32)(unsafe.Add(a, _consts[47]))
	if d9 != 0 {
		aX = d9
		goto v
	}
	m.StepsLeft = b - 1
	ea = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cl)+8)) = ea
	eb = 0
	ec = *(*int32)(unsafe.Add(a, uint32(ea+28)))
	if ec == eb {
		aX = eb
		goto v
	}
	jW = *(*int32)(unsafe.Add(a, uint32(ec+12)))
	aX = jW
v:
	jX = *(*int32)(unsafe.Add(a, uint32(d8+44)))
	ed = base.B2i32(aX != jX)
	aY = cl
	ee = aX
	aZ = d8
	goto cD
cE:
	if ed == 0 {
		goto cJ
	}
	eh = *(*int32)(unsafe.Add(a, _consts[47]))
	if eh != 0 {
		cm = eh
		goto w
	}
	m.StepsLeft = b - 1
	ei = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = ei
	ej = 0
	ek = *(*int32)(unsafe.Add(a, uint32(ei+28)))
	if ek == ej {
		cm = ej
		goto w
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(ek+12)))
	cm = j0
w:
	cn = cm
	goto cF
cJ:
	ef = aZ + 48
	jZ = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = jZ + 1
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg
	*(*int32)(unsafe.Add(a, uint32(aW))) = eg
	goto t
cG:
	co = 0
	m.StepsLeft = b - 1
	Fn11437(m, cn, aZ, co, co, aW)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		goto cI
	}
	goto t
cH:
	m.G0 = aY + 16
	goto u
aA:
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	en = c + 16
	x = en
	T = en
	am = kf & 64
	goto aB
aC:
	eo = kg
	goto aD
aE:
	cp = 0
	ki = m.G1
	if ki == 2 {
		goto cK
	}
	eq = cp
	er = cp
cL:
	kp = m.G1
	if kp == 2 {
		goto cM
	}
	es = cp
cN:
	kw = m.G1
	if kw == 0 {
		goto cO
	}
	a1 = eq
	a2 = er
cP:
	kz = m.G1
	if kz == 0 {
		goto cQ
	}
	a3 = a1
cR:
	kB = m.G1
	ev = 0
	if base.B2i32(kB == ev)|base.B2i32(es == ev) != 0 {
		goto cS
	}
	ew = a3
cT:
	cq = ew
x:
	kE = m.G1
	if kE == 0 {
		goto cU
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	kO = m.G1
	if kO == 1 {
		h = c
		i = e
		j = x
		k = T
		l = s
		n = am
		o = f
		p = d
		q = 6
		goto a
	}
	y = ey
	goto aF
cK:
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - 8
	km = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(km)))
	kn = *(*int32)(unsafe.Add(a, uint32(ep)))
	ko = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	eq = kn
	er = ko
	goto cL
cV:
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = 0
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ + 4
	kK = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = a3
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = a2
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + 8
	ey = 0
	goto y
cM:
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks - 4
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	es = kv
	goto cN
cO:
	kx = m.G0
	et = kx - 16
	m.G0 = et
	ky = *(*int32)(unsafe.Add(a, _consts[104]))
	a1 = ky
	a2 = et
	goto cP
cQ:
	if a1 == 0 {
		goto cW
	}
	kA = *(*int32)(unsafe.Add(a, _consts[105]))
	if kA == 0 {
		cq = a1
		goto x
	}
	m.StepsLeft = b - 1
	eu = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = eu
	a3 = eu
	goto cR
cW:
	cq = 28490368
	goto x
cS:
	m.StepsLeft = b - 1
	kC = Fn11147(m, a3)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		goto cV
	}
	ew = kC
	goto cT
cU:
	m.G0 = a2 + 16
	ey = cq
	goto y
aG:
	kQ = base.B2i32(y == 0)
	if y == 0 {
		cr = kQ
		goto z
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(y+72))))
	if ez != 0 {
		cr = ez
		goto z
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(y+73))))
	eB = base.B2i32(eA != 1)
	if eA != 1 {
		a4 = T
		U = y
		ct = eB
		goto j
	}
	cr = eB
z:
	cs = cr
	goto aH
aI:
	m.StepsLeft = b - 1
	kS = Fn10626(m, c, y)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == 1 {
		h = c
		i = e
		j = x
		k = T
		l = y
		n = cs
		o = f
		p = d
		q = 7
		goto a
	}
	eC = kS
	goto aJ
aK:
	eD = *(*int32)(unsafe.Add(a, uint32(a4+20)))
	cu = 0
	cv = *(*int32)(unsafe.Add(a, uint32(eD)))
	if cv <= cu {
		a6 = cu
		goto A
	}
	if 174 < uint32(e) {
		goto cX
	}
	a5 = e
cY:
	eE = *(*int32)(unsafe.Add(a, uint32(eD+12)))
	eF = 2
	eG = eE + cv<<(uint(eF)%32)
	eH = 1
	eI = cv - eH
	cw = a5 & eI
	eJ = *(*int32)(unsafe.Add(a, uint32(eG+cw<<(uint(eF)%32))))
	if a5 != int32(uint32(eJ)>>(uint(eH)%32)) {
		goto cZ
	}
	eO = cw
c0:
	kV = *(*int32)(unsafe.Add(a, uint32(eE+eO<<2)))
	*(*int32)(unsafe.Add(a, uint32(f+4))) = kV
	a6 = 1
A:
	N = a6
	a7 = base.B2i32(a6 == 0)
	goto aL
cX:
	a5 = int32(uint32(e) >> 4)
	goto cY
cZ:
	eK = cw
	cx = 1
	eL = eJ
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eL&1 == 0 {
		a6 = cu
		goto A
	}
	eM = 1
	cy = (eK + cx) & eI
	eN = *(*int32)(unsafe.Add(a, uint32(eG+cy<<2)))
	if a5 != int32(uint32(eN)>>(uint(eM)%32)) {
		eK = cy
		cx = cx + eM
		eL = eN
		goto c1
	}
	eO = cy
	goto c0
aM:
	if a7 != 0 {
		fi = x
		O = U
		P = a7
		goto aY
	}
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	an = kX & 64
	goto aN
aO:
	eP = kY
	goto aP
aQ:
	cz = 0
	k0 = m.G1
	if k0 == 2 {
		goto c2
	}
	eR = cz
	eS = cz
c3:
	k7 = m.G1
	if k7 == 2 {
		goto c4
	}
	eT = cz
c5:
	le = m.G1
	if le == 0 {
		goto c6
	}
	a8 = eR
	a9 = eS
c7:
	lh = m.G1
	if lh == 0 {
		goto c8
	}
	ba = a8
c9:
	lj = m.G1
	eW = 0
	if base.B2i32(lj == eW)|base.B2i32(eT == eW) != 0 {
		goto da
	}
	eX = ba
db:
	cA = eX
B:
	lm = m.G1
	if lm == 0 {
		goto dc
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	lw = m.G1
	if lw == 1 {
		h = c
		i = e
		j = x
		k = N
		l = U
		n = an
		o = f
		p = d
		q = 8
		goto a
	}
	z = eZ
	goto aR
c2:
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 - 8
	k4 = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(k4)))
	k5 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	k6 = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	eR = k5
	eS = k6
	goto c3
dd:
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = 0
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr + 4
	ls = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = ba
	*(*int32)(unsafe.Add(a, uint32(eY)+4)) = a9
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv + 8
	eZ = 0
	goto C
c4:
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la - 4
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	eT = ld
	goto c5
c6:
	lf = m.G0
	eU = lf - 16
	m.G0 = eU
	lg = *(*int32)(unsafe.Add(a, _consts[104]))
	a8 = lg
	a9 = eU
	goto c7
c8:
	if a8 == 0 {
		goto de
	}
	li = *(*int32)(unsafe.Add(a, _consts[105]))
	if li == 0 {
		cA = a8
		goto B
	}
	m.StepsLeft = b - 1
	eV = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = eV
	ba = eV
	goto c9
de:
	cA = 28490368
	goto B
da:
	m.StepsLeft = b - 1
	lk = Fn11147(m, ba)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		goto dd
	}
	eX = lk
	goto db
dc:
	m.G0 = a9 + 16
	eZ = cA
	goto C
aS:
	ly = base.B2i32(z == 0)
	if z == 0 {
		cB = ly
		goto D
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(z+72))))
	if e0 != 0 {
		cB = e0
		goto D
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(z+73))))
	e2 = base.B2i32(e1 != 1)
	if e1 != 1 {
		bb = x
		cD = z
		cE = e2
		goto k
	}
	cB = e2
D:
	cC = cB
	goto aT
aU:
	m.StepsLeft = b - 1
	lA = Fn10626(m, c, z)
	a = m.M
	b = m.StepsLeft
	lB = m.G1
	if lB == 1 {
		h = c
		i = e
		j = x
		k = N
		l = z
		n = cC
		o = f
		p = d
		q = 9
		goto a
	}
	e3 = lA
	goto aV
aW:
	bc = *(*int32)(unsafe.Add(a, uint32(bb+20)))
	cF = 0
	cG = *(*int32)(unsafe.Add(a, uint32(bc)))
	if cG <= cF {
		cO = cF
		goto E
	}
	if 174 < uint32(e) {
		goto df
	}
	bd = e
dg:
	e4 = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	e5 = 2
	cH = e4 + cG<<(uint(e5)%32)
	e6 = 1
	e7 = cG - e6
	cI = bd & e7
	cJ = *(*int32)(unsafe.Add(a, uint32(cH+cI<<(uint(e5)%32))))
	if bd != int32(uint32(cJ)>>(uint(e6)%32)) {
		goto dh
	}
	cN = cI
	fb = cJ
di:
	fc = cH + cN<<2
	fd = 1
	if fb&fd == 0 {
		goto dj
	}
dk:
	ff = bc + 4
	lE = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = 1
	*(*int32)(unsafe.Add(a, uint32(ff))) = lE - fg
	*(*int32)(unsafe.Add(a, uint32(e4+cN<<2))) = 0
	lF = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = lF & fg
	cO = fd
E:
	fh = cO
	goto aX
df:
	bd = int32(uint32(e) >> 4)
	goto dg
dh:
	cK = 1
	e8 = cI
	e9 = cJ
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e9&1 == 0 {
		cO = cF
		goto E
	}
	fa = 1
	cL = (cK + e8) & e7
	cM = *(*int32)(unsafe.Add(a, uint32(cH+cL<<2)))
	if bd != int32(uint32(cM)>>(uint(fa)%32)) {
		cK = cK + fa
		e8 = cL
		e9 = cM
		goto dl
	}
	cN = cL
	fb = cM
	goto di
dj:
	fe = bc + 8
	lD = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = lD - 1
	goto dk
aZ:
	lH = *(*int32)(unsafe.Add(a, _consts[47]))
	if lH == 0 {
		goto dm
	}
dn:
	lN = base.B2i32(N == 0)
	if N == 0 {
		cQ = lN
		cR = N
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fl = base.B2i32(d == ao)
	if d == ao {
		cQ = fl
		cR = ao
		goto F
	}
	m.StepsLeft = b - 1
	Fn5800(m, ao, 16)
	a = m.M
	b = m.StepsLeft
	cQ = fl
	cR = ao
F:
	be = cQ
	bf = cR
	goto a0
dm:
	C = *(*int32)(unsafe.Add(a, _consts[79]))
	lI = *(*int32)(unsafe.Add(a, uint32(C+184)))
	fj = *(*int32)(unsafe.Add(a, uint32(C+44)))
	if lI != fj {
		goto G
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(C+188)))
	lK = *(*int32)(unsafe.Add(a, uint32(C+48)))
	if lJ != lK {
		goto G
	}
	m.StepsLeft = b - 1
	Fn10052(m, C, fj)
	a = m.M
	b = m.StepsLeft
G:
	cP = C + 48
	lL = *(*int32)(unsafe.Add(a, uint32(cP)))
	fk = lL - 1
	*(*int32)(unsafe.Add(a, uint32(cP))) = fk
	*(*int32)(unsafe.Add(a, uint32(f+12))) = fk
	lM = *(*int32)(unsafe.Add(a, uint32(cP)))
	if lM == 0 {
		goto do
	}
dp:
	goto dn
do:
	*(*int32)(unsafe.Add(a, uint32(C+44))) = 0
	m.StepsLeft = b - 1
	Fn10034(m, C+40)
	a = m.M
	b = m.StepsLeft
	goto dp
a1:
	fm = 0
	lP = m.G1
	if lP == 2 {
		goto dq
	}
	cS = d
	D = c
	bh = e
	fn = fm
dr:
	lY = m.G1
	if lY == 2 {
		goto ds
	}
	V = fm
dt:
	l7 = m.G1
	if l7 == 0 {
		goto du
	}
	cT = cS
	E = fn
dv:
	ma = m.G1
	if ma == 0 {
		goto dw
	}
	ap = cT
dx:
	md = m.G1
	if ap != 0 {
		goto dy
	}
	fp = 1
dz:
	if fp != 0 {
		goto dA
	}
	cV = ap
dB:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(V == 2) != 0 {
		goto dC
	}
	bj = cV
dD:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(V == 3) != 0 {
		goto dE
	}
	cW = D
dF:
	mr = m.G1
	if mr == 0 {
		goto dG
	}
	cX = bj
dH:
	ms = m.G1
	if base.B2i32(ms == 0)|base.B2i32(V == 4) != 0 {
		goto dI
	}
c:
	mu = m.G1
	if mu == 0 {
		goto dJ
	}
H:
	mE = m.G1
	if mE == 1 {
		h = c
		i = e
		j = be
		k = bf
		l = O
		n = P
		o = f
		p = d
		q = 10
		goto a
	}
	goto a2
dq:
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS - 16
	lT = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(lT)))
	lU = *(*int32)(unsafe.Add(a, uint32(bg)))
	lV = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	lW = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	lX = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	cS = lU
	D = lX
	bh = lV
	fn = lW
	goto dr
b:
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = as
	mx = m.G2
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = mz + 4
	mA = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = aq
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = E
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD + 16
	goto H
ds:
	lZ = m.G2
	l2 = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l3 - 4
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	V = l6
	goto dt
du:
	l8 = m.G0
	fo = l8 - 32
	m.G0 = fo
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+1)))
	cT = base.B2i32(l9&1 == 0)
	E = fo
	goto dv
dw:
	if cT != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	mb = Fn5042(m, 1)
	a = m.M
	b = m.StepsLeft
	if mb == 0 {
		goto c
	}
	mc = *(*int32)(unsafe.Add(a, _consts[32]))
	ap = base.B2i32(D != mc)
	goto dx
dy:
	fp = md
	goto dz
dA:
	me = m.G1
	fq = 0
	if base.B2i32(me == fq)|base.B2i32(V == fq) != 0 {
		goto dK
	}
	bi = ap
dL:
	mh = m.G1
	if mh == 0 {
		goto dM
	}
dN:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(V == 1) != 0 {
		goto dO
	}
dP:
	mk = m.G1
	if mk == 0 {
		goto c
	}
	cV = bi
	goto dB
dK:
	m.StepsLeft = b - 1
	mf = Fn9657(m, bh)
	a = m.M
	b = m.StepsLeft
	mg = m.G1
	if mg == 1 {
		aq = ap
		ar = D
		as = 0
		goto b
	}
	bi = mf
	goto dL
dM:
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	goto dN
dO:
	cU = 1
	m.StepsLeft = b - 1
	Fn5052(m, cU, 25288335, E)
	a = m.M
	b = m.StepsLeft
	mj = m.G1
	if mj == cU {
		aq = bi
		ar = D
		as = cU
		goto b
	}
	goto dP
dC:
	m.StepsLeft = b - 1
	mm = Fn10570(m, D)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		aq = cV
		ar = D
		as = 2
		goto b
	}
	bj = mm
	goto dD
dE:
	m.StepsLeft = b - 1
	mp = Fn9657(m, bh)
	a = m.M
	b = m.StepsLeft
	mq = m.G1
	if mq == 1 {
		aq = bj
		ar = D
		as = 3
		goto b
	}
	cW = mp
	goto dF
dG:
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = cW
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = bj
	cX = E + 16
	goto dH
dI:
	fr = 1
	m.StepsLeft = b - 1
	Fn5052(m, fr, 25288365, cX)
	a = m.M
	b = m.StepsLeft
	mt = m.G1
	if mt == fr {
		aq = cX
		ar = cW
		as = 4
		goto b
	}
	goto c
dJ:
	m.G0 = E + 32
	goto H
a3:
	bl = 0
	mG = m.G1
	if mG == 2 {
		goto dQ
	}
	W = e
	fs = c
	ft = bl
	fu = bl
	cY = bl
dR:
	mQ = m.G1
	if mQ == 2 {
		goto dS
	}
	cZ = bl
dT:
	mX = m.G1
	if mX == 0 {
		goto dU
	}
	bm = fs
	au = ft
	Q = fu
dV:
	m1 = m.G1
	if m1 == 0 {
		goto dW
	}
	bn = bm
dX:
	m2 = m.G1
	fw = 0
	if base.B2i32(m2 == fw)|base.B2i32(cZ == fw) != 0 {
		goto dY
	}
dZ:
	fx = bn
d0:
	m4 = m.G1
	if m4 == 0 {
		goto d1
	}
	c0 = fx
	bo = cY
d2:
	m7 = m.G1
	if m7 == 0 {
		goto d3
	}
	av = c0
d4:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(cZ == 1) != 0 {
		goto d5
	}
d6:
	nd = m.G1
	if nd == 0 {
		goto d7
	}
d:
	nh = m.G1
	if nh == 0 {
		goto d8
	}
I:
	ns = m.G1
	if ns == 1 {
		h = c
		i = e
		j = be
		k = bf
		l = O
		n = P
		o = f
		p = d
		q = 11
		goto a
	}
	goto a4
dQ:
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ - 20
	mK = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(mK)))
	mL = *(*int32)(unsafe.Add(a, uint32(at)))
	mM = *(*int32)(unsafe.Add(a, uint32(at)+4))
	mN = *(*int32)(unsafe.Add(a, uint32(at)+8))
	mO = *(*int32)(unsafe.Add(a, uint32(at)+12))
	mP = *(*int32)(unsafe.Add(a, uint32(at)+16))
	W = mL
	fs = mM
	ft = mP
	fu = mN
	cY = mO
	goto dR
J:
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = fD
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn + 4
	no = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = W
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = fB
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = fC
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = au
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 20
	goto I
dS:
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT - 4
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	cZ = mW
	goto dT
dU:
	mY = m.G0
	fv = mY - 16
	m.G0 = fv
	mZ = *(*int32)(unsafe.Add(a, _consts[79]))
	m0 = *(*int32)(unsafe.Add(a, _consts[47]))
	bm = m0
	au = mZ
	Q = fv
	goto dV
dW:
	if bm != 0 {
		fx = bm
		goto d0
	}
	bn = Q + 8
	goto dX
dY:
	m.StepsLeft = b - 1
	Fn11436(m, bn)
	a = m.M
	b = m.StepsLeft
	m3 = m.G1
	if m3 == 1 {
		fB = bn
		fC = cY
		fD = 0
		goto J
	}
	goto dZ
d1:
	fy = au + 740
	m5 = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = m5 + 1
	fz = au + 720
	m.StepsLeft = b - 1
	m6 = Fn9988(m, fz, W, Q+12)
	a = m.M
	b = m.StepsLeft
	c0 = base.B2i32(m6 == 0)
	bo = fz
	goto d2
d3:
	if c0 != 0 {
		goto d
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if c1&1 == 0 {
		av = c1
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(c1&-2))) = 0
	m8 = 28509264
	q3 = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, _consts[106])) = q3 + 1
	m.StepsLeft = b - 1
	m9 = Fn9991(m, bo, W)
	a = m.M
	b = m.StepsLeft
	goto d
d5:
	m.StepsLeft = b - 1
	nb = Fn9439(m, av, 4988, 0)
	a = m.M
	b = m.StepsLeft
	fA = 1
	nc = m.G1
	if nc == fA {
		fB = av
		fC = bo
		fD = fA
		goto J
	}
	goto d6
d7:
	ne = 28509264
	q4 = *(*int64)(unsafe.Add(a, _consts[106]))
	q5 = int64(*(*uint32)(unsafe.Add(a, uint32(av+12))))
	*(*int64)(unsafe.Add(a, _consts[106])) = q4 + q5
	nf = *(*int32)(unsafe.Add(a, uint32(au+736)))
	if nf == W {
		goto d
	}
	m.StepsLeft = b - 1
	ng = Fn9991(m, bo, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9428(m, av)
	a = m.M
	b = m.StepsLeft
	goto d
d8:
	ni = *(*int32)(unsafe.Add(a, _consts[47]))
	if ni == 0 {
		goto d9
	}
ea:
	m.G0 = Q + 16
	goto I
d9:
	m.StepsLeft = b - 1
	Fn11440(m, Q+8)
	a = m.M
	b = m.StepsLeft
	goto ea
a5:
	fE = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bp = base.B2i32(fE != 10)
	bq = fE
	goto a6
a7:
	if bp != 0 {
		dg = bp
		aA = bq
		bO = O
		bP = P
		goto l
	}
	nv = *(*int32)(unsafe.Add(a, uint32(d+12)))
	br = nv
	goto a8
a9:
	bs = 0
	nx = m.G1
	if nx == 2 {
		goto eb
	}
	F = br
	X = 27869688
	ax = bs
	fF = bs
ec:
	nG = m.G1
	if nG == 2 {
		goto ed
	}
	c2 = bs
ee:
	nN = m.G1
	if nN != 0 {
		goto ef
	}
	Y = base.B2i32(F == 0)
eg:
	nO = m.G1
	if nO == 0 {
		goto eh
	}
	fI = bs
	bu = ax
	bv = Y
ei:
	nQ = m.G1
	if nQ == 0 {
		goto ej
	}
ek:
	nR = m.G1
	fK = 0
	if base.B2i32(nR == fK)|base.B2i32(c2 == fK) != 0 {
		goto el
	}
em:
	nT = m.G1
	if nT == 0 {
		goto en
	}
eo:
	nU = m.G1
	if nU == 0 {
		goto ep
	}
	bw = bu
	bx = bv
h:
	nW = m.G1
	if nW == 0 {
		goto eq
	}
	c4 = X
er:
	nY = m.G1
	if base.B2i32(nY == 0)|base.B2i32(c2 == 1) != 0 {
		goto es
	}
et:
	n0 = m.G1
	if n0 == 0 {
		goto eu
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	oa = m.G1
	if oa == 1 {
		h = c
		i = e
		j = br
		k = bq
		l = O
		n = P
		o = f
		p = d
		q = 12
		goto a
	}
	A = fS
	goto ba
eb:
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA - 16
	nB = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(nB)))
	nC = *(*int32)(unsafe.Add(a, uint32(bt)))
	nD = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	nE = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	nF = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	F = nC
	X = nD
	ax = nF
	fF = nE
	goto ec
L:
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = fR
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 + 4
	n6 = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(by))) = F
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = fO
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = fQ
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = fP
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 + 16
	fS = 0
	goto K
ed:
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ - 4
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	c2 = nM
	goto ee
ef:
	Y = fF
	goto eg
eh:
	if Y != 0 {
		bw = ax
		bx = Y
		goto h
	}
	if F&3 != 0 {
		bw = ax
		bx = Y
		goto h
	}
	nP = *(*int32)(unsafe.Add(a, uint32(F)))
	if nP&31 != 12 {
		bw = ax
		bx = Y
		goto h
	}
	fG = *(*int32)(unsafe.Add(a, uint32(F+16)))
	fH = fG & -2
	fI = fH
	bu = fG
	bv = fH
	goto ei
ej:
	c3 = fI
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == c3 {
		goto eo
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(c3+52)))
	if fJ != 0 {
		c3 = fJ
		goto ev
	}
	goto ek
el:
	m.StepsLeft = b - 1
	Fn5076(m, bv, X)
	a = m.M
	b = m.StepsLeft
	nS = m.G1
	if nS == 1 {
		fO = X
		fP = bu
		fQ = bv
		fR = 0
		goto L
	}
	goto em
en:
	base.Wasm_trap_unreachable()
	for {
	}
ep:
	fL = F + 20
	if bu&1 != 0 {
		goto ew
	}
	nV = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = nV
ex:
	fS = fM
	goto K
ew:
	fM = fL
	goto ex
eq:
	nX = *(*int32)(unsafe.Add(a, uint32(X)))
	c4 = nX
	goto er
es:
	m.StepsLeft = b - 1
	Fn5077(m, F, c4)
	a = m.M
	b = m.StepsLeft
	fN = 1
	nZ = m.G1
	if nZ == fN {
		fO = c4
		fP = bw
		fQ = bx
		fR = fN
		goto L
	}
	goto et
eu:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	oc = *(*int32)(unsafe.Add(a, uint32(A+8)))
	bz = oc
	goto bc
bd:
	bA = 0
	oe = m.G1
	if oe == 2 {
		goto ey
	}
	G = bz
	Z = 27869752
	ay = bA
	fT = bA
ez:
	on = m.G1
	if on == 2 {
		goto eA
	}
	c5 = bA
eB:
	ou = m.G1
	if ou != 0 {
		goto eC
	}
	aa = base.B2i32(G == 0)
eD:
	ov = m.G1
	if ov == 0 {
		goto eE
	}
	fW = bA
	bC = ay
	bD = aa
eF:
	ox = m.G1
	if ox == 0 {
		goto eG
	}
eH:
	oy = m.G1
	fY = 0
	if base.B2i32(oy == fY)|base.B2i32(c5 == fY) != 0 {
		goto eI
	}
eJ:
	oA = m.G1
	if oA == 0 {
		goto eK
	}
eL:
	oB = m.G1
	if oB == 0 {
		goto eM
	}
	bE = bC
	bF = bD
i:
	oD = m.G1
	if oD == 0 {
		goto eN
	}
	c7 = Z
eO:
	oF = m.G1
	if base.B2i32(oF == 0)|base.B2i32(c5 == 1) != 0 {
		goto eP
	}
eQ:
	oH = m.G1
	if oH == 0 {
		goto eR
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	oR = m.G1
	if oR == 1 {
		h = c
		i = e
		j = bz
		k = A
		l = O
		n = P
		o = f
		p = d
		q = 13
		goto a
	}
	H = f6
	goto be
ey:
	of = m.G2
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(of))) = oh - 16
	oi = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(oi)))
	oj = *(*int32)(unsafe.Add(a, uint32(bB)))
	ok = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	ol = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	om = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	G = oj
	Z = ok
	ay = om
	fT = ol
	goto ez
N:
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = f5
	oK = m.G2
	oL = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	*(*int32)(unsafe.Add(a, uint32(oK))) = oM + 4
	oN = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = G
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = f2
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = f4
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = f3
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ + 16
	f6 = 0
	goto M
eA:
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq - 4
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	c5 = ot
	goto eB
eC:
	aa = fT
	goto eD
eE:
	if aa != 0 {
		bE = ay
		bF = aa
		goto i
	}
	if G&3 != 0 {
		bE = ay
		bF = aa
		goto i
	}
	ow = *(*int32)(unsafe.Add(a, uint32(G)))
	if ow&31 != 12 {
		bE = ay
		bF = aa
		goto i
	}
	fU = *(*int32)(unsafe.Add(a, uint32(G+16)))
	fV = fU & -2
	fW = fV
	bC = fU
	bD = fV
	goto eF
eG:
	c6 = fW
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == c6 {
		goto eL
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c6+52)))
	if fX != 0 {
		c6 = fX
		goto eS
	}
	goto eH
eI:
	m.StepsLeft = b - 1
	Fn5076(m, bD, Z)
	a = m.M
	b = m.StepsLeft
	oz = m.G1
	if oz == 1 {
		f2 = Z
		f3 = bC
		f4 = bD
		f5 = 0
		goto N
	}
	goto eJ
eK:
	base.Wasm_trap_unreachable()
	for {
	}
eM:
	fZ = G + 20
	if bC&1 != 0 {
		goto eT
	}
	oC = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = oC
eU:
	f6 = f0
	goto M
eT:
	f0 = fZ
	goto eU
eN:
	oE = *(*int32)(unsafe.Add(a, uint32(Z)))
	c7 = oE
	goto eO
eP:
	m.StepsLeft = b - 1
	Fn5077(m, G, c7)
	a = m.M
	b = m.StepsLeft
	f1 = 1
	oG = m.G1
	if oG == f1 {
		f2 = c7
		f3 = bE
		f4 = bF
		f5 = f1
		goto N
	}
	goto eQ
eR:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	if H == 0 {
		goto O
	}
	f7 = H + 8
	q6 = *(*int64)(unsafe.Add(a, uint32(f7)))
	oT = *(*int32)(unsafe.Add(a, _consts[79]))
	q7 = *(*int64)(unsafe.Add(a, uint32(oT+192)))
	if q6 == q7 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(f7))) = 0
	*(*int32)(unsafe.Add(a, uint32(H+4))) = 2
O:
	f8 = *(*int32)(unsafe.Add(a, uint32(A)))
	f9 = 4
	c8 = A + f9
	ga = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(f8+f9))) = ga
	*(*int32)(unsafe.Add(a, uint32(ga))) = f8
	*(*int32)(unsafe.Add(a, uint32(c8))) = A
	*(*int32)(unsafe.Add(a, uint32(A))) = A
	gb = 2
	bH = H + 16
	oU = *(*int32)(unsafe.Add(a, uint32(bH)))
	if oU != bH {
		dg = H
		aA = gb
		bO = bH
		bP = c8
		goto l
	}
	oV = *(*int32)(unsafe.Add(a, _consts[107]))
	oW = *(*int32)(unsafe.Add(a, uint32(H)))
	bI = oW
	c9 = gb
	da = bH
	bJ = oV
	goto bg
bh:
	db = 0
	oY = m.G1
	if oY == 2 {
		goto eV
	}
	dc = bJ
	dd = bI
	gc = db
	gd = db
eW:
	o7 = m.G1
	if o7 == 2 {
		goto eX
	}
	ge = db
eY:
	pe = m.G1
	if pe == 0 {
		goto eZ
	}
	bL = dd
	bM = gc
	de = gd
e0:
	pg = m.G1
	gf = 0
	if base.B2i32(pg == gf)|base.B2i32(ge == gf) != 0 {
		goto e1
	}
	gg = bL
e2:
	pj = m.G1
	if pj == 0 {
		goto e3
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	pu = m.G1
	if pu == 1 {
		h = c
		i = e
		j = bI
		k = c9
		l = da
		n = bJ
		o = f
		p = d
		q = 14
		goto a
	}
	gj = gi
	goto bi
eV:
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 - 16
	o2 = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(o2)))
	o3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	o4 = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	o5 = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	o6 = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	dc = o3
	dd = o4
	gc = o5
	gd = o6
	goto eW
e4:
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = 0
	pn = m.G2
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = pp + 4
	pq = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = dc
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = de
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt + 16
	gi = 0
	goto P
eX:
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa - 4
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	ge = pd
	goto eY
eZ:
	pf = m.G0
	az = pf - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = dd
	bL = az + 12
	bM = az
	de = az + 8
	goto e0
e1:
	m.StepsLeft = b - 1
	ph = Fn5981(m, dc, bL, de)
	a = m.M
	b = m.StepsLeft
	pi = m.G1
	if pi == 1 {
		goto e4
	}
	gg = ph
	goto e2
e3:
	pk = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	m.G0 = bM + 16
	if gg != 0 {
		goto e5
	}
	df = 10
e6:
	if df == 10 {
		goto e7
	}
	gh = df
e8:
	gi = gh
	goto P
e5:
	df = pk
	goto e6
e7:
	gh = 2
	goto e8
bj:
	gk = *(*int32)(unsafe.Add(a, uint32(c+36)))
	ab = gk
	bQ = base.B2i32(gk == 0)
	goto bk
bl:
	if bQ != 0 {
		dr = ab
		ds = e
		dt = bQ
		goto m
	}
	px = *(*int32)(unsafe.Add(a, _consts[47]))
	bR = px
	goto bm
bn:
	if bR != 0 {
		bZ = bR
		goto br
	}
	bS = f + 8
	goto bo
bp:
	aB = 0
	pA = m.G1
	if pA == 2 {
		goto e9
	}
	bU = bS
	gl = aB
	gm = aB
	gn = aB
fa:
	pJ = m.G1
	if pJ == 2 {
		goto fb
	}
	gp = aB
fc:
	pQ = m.G1
	if pQ == 0 {
		goto fd
	}
	gv = aB
	bW = gl
	gw = gm
	bX = gn
fe:
	pU = m.G1
	if pU == 0 {
		goto ff
	}
	dj = gw
fg:
	pX = m.G1
	gD = 0
	if base.B2i32(pX == gD)|base.B2i32(gp == gD) != 0 {
		goto fh
	}
Q:
	pZ = m.G1
	if pZ == 0 {
		goto fi
	}
R:
	p9 = m.G1
	if p9 == 1 {
		h = ab
		i = e
		j = bS
		k = aA
		l = bO
		n = bP
		o = f
		p = d
		q = 15
		goto a
	}
	goto bq
e9:
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD - 16
	pE = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(pE)))
	pF = *(*int32)(unsafe.Add(a, uint32(bT)))
	pG = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	pH = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	pI = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	bU = pF
	gl = pI
	gm = pG
	gn = pH
	goto fa
fj:
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = dk
	p2 = m.G2
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = p4 + 4
	p5 = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bU
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = bW
	p6 = m.G2
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(p6))) = p8 + 16
	goto R
fb:
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM - 4
	pN = m.G2
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	gp = pP
	goto fc
fd:
	pR = m.G0
	dh = pR - 16
	m.G0 = dh
	gq = *(*int32)(unsafe.Add(a, _consts[79]))
	gr = *(*int32)(unsafe.Add(a, _consts[47]))
	if gr != 0 {
		bV = gr
		goto S
	}
	m.StepsLeft = b - 1
	gs = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = gs
	gt = 0
	gu = *(*int32)(unsafe.Add(a, uint32(gs+28)))
	if gu == gt {
		bV = gt
		goto S
	}
	pS = *(*int32)(unsafe.Add(a, uint32(gu+12)))
	bV = pS
S:
	pT = *(*int32)(unsafe.Add(a, uint32(gq+44)))
	gv = base.B2i32(bV != pT)
	bW = dh
	gw = bV
	bX = gq
	goto fe
ff:
	if gv == 0 {
		goto fk
	}
	gz = *(*int32)(unsafe.Add(a, _consts[47]))
	if gz != 0 {
		di = gz
		goto T
	}
	m.StepsLeft = b - 1
	gA = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = gA
	gB = 0
	gC = *(*int32)(unsafe.Add(a, uint32(gA+28)))
	if gC == gB {
		di = gB
		goto T
	}
	pW = *(*int32)(unsafe.Add(a, uint32(gC+12)))
	di = pW
T:
	dj = di
	goto fg
fk:
	gx = bX + 48
	pV = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = pV + 1
	*(*int32)(unsafe.Add(a, uint32(gx))) = gy
	*(*int32)(unsafe.Add(a, uint32(bU))) = gy
	goto Q
fh:
	dk = 0
	m.StepsLeft = b - 1
	Fn11437(m, dj, bX, dk, dk, bU)
	a = m.M
	b = m.StepsLeft
	pY = m.G1
	if pY == 1 {
		goto fj
	}
	goto Q
fi:
	m.G0 = bW + 16
	goto R
bs:
	dl = 0
	dm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if dm <= dl {
		b1 = dl
		goto U
	}
	if 174 < uint32(e) {
		goto fl
	}
	b0 = e
fm:
	gE = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	gF = 2
	gG = gE + dm<<(uint(gF)%32)
	gH = 1
	gI = dm - gH
	dn = b0 & gI
	gJ = *(*int32)(unsafe.Add(a, uint32(gG+dn<<(uint(gF)%32))))
	if b0 != int32(uint32(gJ)>>(uint(gH)%32)) {
		goto fn
	}
	gO = dn
fo:
	qb = *(*int32)(unsafe.Add(a, uint32(gE+gO<<2)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = qb
	b1 = 1
U:
	gP = *(*int32)(unsafe.Add(a, _consts[47]))
	if gP == 0 {
		goto fp
	}
	b2 = gP
fq:
	qh = base.B2i32(b1 == 0)
	if b1 == 0 {
		dr = qh
		ds = b2
		dt = bZ
		goto m
	}
	gT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gU = base.B2i32(d == gT)
	if d == gT {
		gX = gU
		gY = b2
		gZ = bZ
		goto bw
	}
	gV = gU
	gW = b2
	goto bt
fl:
	b0 = int32(uint32(e) >> 4)
	goto fm
fn:
	gK = dn
	do = 1
	gL = gJ
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gL&1 == 0 {
		b1 = dl
		goto U
	}
	gM = 1
	dp = (gK + do) & gI
	gN = *(*int32)(unsafe.Add(a, uint32(gG+dp<<2)))
	if b0 != int32(uint32(gN)>>(uint(gM)%32)) {
		gK = dp
		do = do + gM
		gL = gN
		goto fr
	}
	gO = dp
	goto fo
fp:
	gQ = f + 8
	I = *(*int32)(unsafe.Add(a, _consts[79]))
	qc = *(*int32)(unsafe.Add(a, uint32(I+184)))
	gR = *(*int32)(unsafe.Add(a, uint32(I+44)))
	if qc != gR {
		goto V
	}
	qd = *(*int32)(unsafe.Add(a, uint32(I+188)))
	qe = *(*int32)(unsafe.Add(a, uint32(I+48)))
	if qd != qe {
		goto V
	}
	m.StepsLeft = b - 1
	Fn10052(m, I, gR)
	a = m.M
	b = m.StepsLeft
V:
	dq = I + 48
	qf = *(*int32)(unsafe.Add(a, uint32(dq)))
	gS = qf - 1
	*(*int32)(unsafe.Add(a, uint32(dq))) = gS
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS
	qg = *(*int32)(unsafe.Add(a, uint32(dq)))
	if qg == 0 {
		goto fs
	}
ft:
	b2 = gQ
	goto fq
fs:
	*(*int32)(unsafe.Add(a, uint32(I+44))) = 0
	m.StepsLeft = b - 1
	Fn10034(m, I+40)
	a = m.M
	b = m.StepsLeft
	goto ft
bu:
	m.StepsLeft = b - 1
	Fn5800(m, d, 16)
	a = m.M
	b = m.StepsLeft
	goto bv
bx:
	m.G0 = f + 16
	m.StepsLeft = b
	return aA
by:
	m.StepsLeft = b - 1
	Fn5180(m, ac)
	a = m.M
	b = m.StepsLeft
	ql = m.G1
	if ql == 1 {
		h = ac
		i = aC
		j = aD
		k = aE
		l = aF
		n = aG
		o = aH
		p = aI
		q = 16
		goto a
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	qo = m.G1
	if qo == 2 {
		goto fu
	}
	b3 = 25209124
	dx = du
	dy = dv
fv:
	qw = m.G1
	if qw == 2 {
		goto fw
	}
	dz = 0
fx:
	qD = m.G1
	g6 = 0
	if base.B2i32(qD == g6)|base.B2i32(dz == g6) != 0 {
		goto fy
	}
	dA = b3
fz:
	qG = m.G1
	if base.B2i32(qG == 0)|base.B2i32(dz == 1) != 0 {
		goto fA
	}
fB:
	qI = m.G1
	if qI == 0 {
		goto fC
	}
fD:
	qS = m.G1
	if qS == 1 {
		h = du
		i = dv
		j = g0
		k = g1
		l = g2
		n = g3
		o = g4
		p = g5
		q = 17
		goto a
	}
	goto bD
fu:
	qp = m.G2
	qq = m.G2
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(qp))) = qr - 12
	qs = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(qs)))
	qt = *(*int32)(unsafe.Add(a, uint32(dw)))
	qu = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	qv = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	b3 = qt
	dx = qu
	dy = qv
	goto fv
W:
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = g9
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN + 4
	qO = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = g8
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = dx
	*(*int32)(unsafe.Add(a, uint32(dB)+8)) = dy
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + 12
	goto fD
fw:
	qx = m.G2
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = qz - 4
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	dz = qC
	goto fx
fy:
	m.StepsLeft = b - 1
	qE = Fn9489(m, b3)
	a = m.M
	b = m.StepsLeft
	qF = m.G1
	if qF == 1 {
		g8 = b3
		g9 = 0
		goto W
	}
	dA = qE
	goto fz
fA:
	m.StepsLeft = b - 1
	Fn10688(m, dA, dx, dy)
	a = m.M
	b = m.StepsLeft
	g7 = 1
	qH = m.G1
	if qH == g7 {
		g8 = dA
		g9 = g7
		goto W
	}
	goto fB
fC:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ek, el, em, en, eo, d, ep, eq, er, es, et, eu, ev, ew, ex int32
	var ey, ez, eA, eB, eC, eD, H, bn, aO, aP, aQ, cs, ct, cu, cv, aR int32
	var cw, cx, cy, cz, cA, eE, eF, eG, eH, eI, eJ, eK, l, eL, eM, cB int32
	var bo, bp, cC, cD, cE, cF, aS, I, ax, Y, J, bq, K, s, eN, eO int32
	var cG, eP, br, cH, aT, n, eQ, bs, aU, aV, aW, bt, cI, cJ, cK, cL int32
	var cM, cN, cO, c, aX, L, aY, N, o, p, eR, bu, cP, ay, aZ, eS int32
	var cQ, eT, cR, eU, eV, bv, bw, t, a0, a1, O, eW, cS, eX, cT, a2 int32
	var eY, eZ, e0, e1, e2, bx, e3, e4, e5, P, cU, cV, e6, e7, e8, e9 int32
	var fa, fb, fc, by, fd, cW, cX, fe, ff, bz, fg, bA, az, cY, fh, fi int32
	var fj, a3, fk, cZ, bB, fl, c0, fm, fn, fo, bC, fp, fq, c1, fr, a4 int32
	var fs, ft, fu, c2, fv, c3, c4, fw, c5, c6, fx, fy, fz, fA, fB, fC int32
	var bD, fD, fE, fF, c7, fG, c8, fH, fI, c9, Z, aA, fJ, da, bE, bF int32
	var a5, fK, aa, ab, ac, ad, ae, fL, fM, db, fN, aB, fO, bG, fP, fQ int32
	var fR, fS, fT, af, fU, fV, fW, fX, fY, fZ, bH, aC, aD, bI, bJ, dc int32
	var f0, f1, f2, f3, f4, f5, f6, bK, f7, a6, f8, f9, a7, ga, dd, de int32
	var gb, gc, a8, gd, ge, bL, bM, bN, gf, gg, df, gh, dg, gi, dh, di int32
	var dj, dk, dl, gj, gk, gl, gm, gn, gp, ag, gq, gr, gs, dm, gt, bO int32
	var gu, a9, bP, bQ, dn, do, dp, bR, gv, bS, gw, bT, bU, bV, ah, gx int32
	var dq, dr, gy, bW, ds, gz, dt, du, bX, gA, dv, dw, dx, dy, dz, dA int32
	var Q, bY, aE, aF, aG, ba, R, S, u, gB, dB, gC, gD, aH, v, dC int32
	var dD, bb, aI, ai, dE, dF, dG, dH, dI, dJ, bZ, b0, b1, b2, b3, aj int32
	var b4, b5, b6, gE, gF, b7, bc, gG, dK, gH, dL, gI, b8, gJ, dM, T int32
	var aJ, gK, dN, gL, gM, bd, gN, dO, gO, gP, q, be, dP, ak, al, U int32
	var am, i, V, e, h, j, gQ, b9, gR, gS, f, gT, aK, gU, ca, bf int32
	var bg, gV, cb, gW, gX, gY, gZ, g0, dQ, g1, g2, an, dR, g3, g4, g5 int32
	var g6, g7, g8, g9, cc, ha, dS, bh, dT, hb, bi, hc, dU, hd, he, cd int32
	var hf, aL, dV, hg, hh, ce, hi, hj, dW, hk, dX, hl, dY, dZ, d0, hm int32
	var hn, ho, hp, hq, hr, d1, hs, ht, hu, cf, hv, W, hw, bj, hx, hy int32
	var hz, hA, hB, r, cg, hC, hD, aM, w, aN, d2, hE, ch, d3, bk, X int32
	var ci, bl, cj, ck, hF, d4, hG, hH, d5, d6, cl, d7, d8, d9, ea, eb int32
	var ec, ed, hI, ao, ap, aq, ar, as, at, au, av, aw, hJ, ee, ef, hK int32
	var hL, hM, hN, hO, cm, hP, hQ, hR, bm, cn, co, hS, hT, hU, hV, hW int32
	var hX, hY, cp, hZ, eg, h0, h1, cq, h2, eh, h3, h4, ei, ej, h5, h6 int32
	var h7, h8, h9, ia, cr, ib, ic, id, ie, ig, x, y, z, A, B, C int32
	var D, E, F, G, ih, ii, ij, ik, il, im, g, in, io, ip int32
	var iq int64
	k = 0
	ek = m.G1
	if ek == 2 {
		goto v
	}
	H = l0
	bn = l1
	aO = l2
	aP = l3
	aQ = l4
	cs = k
	ct = k
	cu = k
	cv = k
	aR = k
	cw = k
	cx = k
	cy = k
	cz = k
	cA = k
w:
	eE = m.G1
	if eE == 2 {
		goto x
	}
	l = k
y:
	eL = m.G1
	if eL == 0 {
		goto z
	}
	aS = cs
	I = ct
	ax = cu
	Y = cv
	J = cw
	bq = cx
	K = cy
	s = cA
A:
	eN = m.G1
	if eN == 0 {
		goto B
	}
	cK = aS
	cL = I
	cM = aR
	cN = bq
	cO = cz
C:
	c = cK
	aX = cL
	L = ax
	aY = Y
	N = cM
	o = cN
	p = cO
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = m.G1
	if eR == 0 {
		goto D
	}
	ay = aX
	aZ = aY
E:
	eS = m.G1
	if eS == 0 {
		goto F
	}
	t = ay
	a0 = L
	a1 = aZ
	O = N
G:
	eW = m.G1
	if a1 != 0 {
		goto H
	}
	cS = 1
I:
	if cS != 0 {
		goto J
	}
	Z = a0
	aA = o
K:
	fJ = m.G1
	if fJ == 0 {
		goto L
	}
	aa = t
	ab = Z
	ac = a1
	ad = O
	ae = aA
k:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(l == 1) != 0 {
		goto M
	}
	aB = H
N:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(l == 2) != 0 {
		goto O
	}
	bO = c
P:
	gu = m.G1
	if gu == 0 {
		d6 = aB
		cl = bO
		d7 = aa
		d8 = ab
		d9 = ac
		ea = ad
		eb = ae
		ec = p
		ed = s
		goto Q
	}
	a9 = aB
	bP = bO
	bQ = aa
	dn = ab
	do = ac
	dp = ad
	bR = ae
R:
	gv = m.G1
	if gv == 0 {
		goto S
	}
	dv = bP
	dw = bQ
	dx = dn
	dy = do
	dz = dp
	dA = s
T:
	Q = a9
	bY = dv
	aE = dw
	aF = dx
	aG = dy
	ba = dz
	R = bR
	S = p
	u = dA
l:
	gB = m.G1
	if gB == 0 {
		goto U
	}
	dF = bY
	dG = aE
	dH = aF
	dI = aG
	dJ = ba
V:
	bZ = Q
	b0 = dF
	b1 = dG
	b2 = dH
	b3 = dI
	aj = dJ
	b4 = R
	b5 = S
	b6 = u
m:
	gE = m.G1
	if gE == 0 {
		goto W
	}
	dP = b2
X:
	ak = bZ
	al = b0
	U = b1
	am = dP
	i = b3
	V = aj
	e = b4
	h = b5
	j = b6
e:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(l == 3) != 0 {
		goto Y
	}
	f = am
Z:
	gT = m.G1
	if gT != 0 {
		goto aa
	}
	aK = base.B2i32(e == 0)
ab:
	gU = m.G1
	if gU == 0 {
		goto ac
	}
	bf = aK
	bg = al
ad:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(l == 4) != 0 {
		goto ae
	}
	W = bg
af:
	hw = m.G1
	if hw == 0 {
		goto ag
	}
	bj = bf
ah:
	hx = m.G1
	if hx == 0 {
		goto ai
	}
aj:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(l == 5) != 0 {
		goto ak
	}
f:
	hA = m.G1
	if hA == 0 {
		goto al
	}
am:
	r = bj
	cg = W
n:
	hC = m.G1
	if hC == 0 {
		goto an
	}
	bl = cg
	cj = U
	ck = V
ao:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(l == 6) != 0 {
		goto ap
	}
	d5 = bl
aq:
	d6 = r
	cl = d5
	d7 = cj
	d8 = f
	d9 = i
	ea = ck
	eb = e
	ec = h
	ed = j
Q:
	hI = m.G1
	if hI == 0 {
		goto ar
	}
	ao = d6
	ap = cl
	aq = d7
	ar = d8
	as = d9
	at = ea
	au = eb
	av = ec
	aw = ed
c:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(l == 7) != 0 {
		goto as
	}
at:
	ig = m.G1
	if ig == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 60
	eo = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(d)))
	eq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	er = *(*int32)(unsafe.Add(a, uint32(d)+12))
	es = *(*int32)(unsafe.Add(a, uint32(d)+16))
	et = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ev = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ew = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ex = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ey = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ez = *(*int32)(unsafe.Add(a, uint32(d)+44))
	eA = *(*int32)(unsafe.Add(a, uint32(d)+48))
	eB = *(*int32)(unsafe.Add(a, uint32(d)+52))
	eC = *(*int32)(unsafe.Add(a, uint32(d)+56))
	eD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = ep
	bn = eD
	aO = eq
	aP = er
	aQ = es
	cs = et
	ct = eu
	cu = ev
	cv = ew
	aR = ex
	cw = ey
	cx = ez
	cy = eA
	cz = eB
	cA = eC
	goto w
a:
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = G
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 4
	im = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = F
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 60
	m.StepsLeft = b
	return 0
x:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	l = eK
	goto y
z:
	eM = m.G0
	cB = 16
	bo = eM - cB
	m.G0 = bo
	bp = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	cC = *(*int32)(unsafe.Add(a, uint32(bp+8)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+cB)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = cE & 2147418113
	aS = base.B2i32(cF == 858980353)
	I = cF
	ax = cE
	Y = cD
	J = bo
	bq = 0
	K = bp
	s = cC
	goto A
B:
	if aS != 0 {
		aU = aS
		aV = I
		aW = aR
		goto g
	}
	eO = base.B2i32(I == 1145307137)
	if I == 1145307137 {
		aU = eO
		aV = I
		aW = aR
		goto g
	}
	if ax&2 == 0 {
		goto av
	}
	aT = Y
	n = I
aw:
	eQ = base.B2i32(n == 1145307137)
	if n == 1145307137 {
		aU = aT
		aV = n
		aW = eQ
		goto g
	}
	bs = base.B2i32(n != 858980353)
	if n != 858980353 {
		goto ax
	}
	aU = aT
	aV = n
	aW = bs
g:
	Q = H
	bY = aU
	aE = aV
	aF = ax
	aG = Y
	ba = aW
	R = bq
	S = 0
	u = s
	goto l
ax:
	bt = *(*int32)(unsafe.Add(a, uint32(aT-4)))
	if bt == 0 {
		goto ay
	}
	cJ = 0
	cK = bt
	cL = n
	cM = bs
	cN = cJ
	cO = cJ
	goto C
av:
	cG = Y
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = *(*int32)(unsafe.Add(a, uint32(cG-4)))
	br = eP & -4
	cH = *(*int32)(unsafe.Add(a, uint32(br)))
	if cH&2 == 0 {
		cG = br
		goto az
	}
	aT = br
	n = cH & 2147418113
	goto aw
ay:
	cI = 0
	Q = H
	bY = bt
	aE = n
	aF = ax
	aG = Y
	ba = bs
	R = cI
	S = cI
	u = s
	goto l
D:
	bu = c & 3
	cP = bu - 1
	switch cP {
	case 0, 2:
		a9 = H
		bP = c
		bQ = bu
		dn = L
		do = cP
		dp = N
		bR = o
		goto R
	default:
	}
	ay = bu
	aZ = base.B2i32(c&255 == 14)
	goto E
F:
	if aZ != 0 {
		aa = ay
		ab = L
		ac = aZ
		ad = N
		ae = o
		goto k
	}
	if c == 0 {
		goto o
	}
	if ay != 0 {
		goto o
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	eT = base.B2i32(cQ&31 == 20)
	if cQ&31 == 20 {
		aa = ay
		ab = L
		ac = eT
		ad = N
		ae = o
		goto k
	}
o:
	cR = c + 20
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if eU&1 == 0 {
		goto aA
	}
	bv = cR
aB:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	t = bv
	a0 = bw
	a1 = base.B2i32(bw&2048 == 0)
	O = int32(uint32(bw) >> 9)
	goto G
aA:
	eV = *(*int32)(unsafe.Add(a, uint32(cR)))
	bv = eV
	goto aB
H:
	cS = eW
	goto I
J:
	eX = m.G1
	cT = 0
	if base.B2i32(eX == cT)|base.B2i32(l == cT) != 0 {
		goto aC
	}
	c8 = o
aD:
	fH = m.G1
	if fH != 0 {
		goto aE
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	c9 = fI
aF:
	Z = c9
	aA = c8
	goto K
aC:
	a2 = 0
	eY = m.G1
	if eY == 2 {
		goto aG
	}
	P = c
	cU = a2
	cV = a2
aH:
	e6 = m.G1
	if e6 == 2 {
		goto aI
	}
	by = a2
aJ:
	fd = m.G1
	if fd == 0 {
		goto aK
	}
	bA = cU
	az = cV
	cY = a2
aL:
	fh = m.G1
	if fh == 0 {
		goto aM
	}
	a3 = bA
aN:
	fk = m.G1
	if a3 != 0 {
		goto aO
	}
	cZ = 1
aP:
	bB = 0
	fl = m.G1
	if base.B2i32(fl == bB)|base.B2i32(by == bB) != 0 {
		goto aQ
	}
	c0 = bB
aR:
	if c0 != 0 {
		goto aS
	}
aT:
	fn = m.G1
	if fn == 0 {
		goto aU
	}
	bC = az
aV:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(by == 1) != 0 {
		goto aW
	}
	a4 = P
aX:
	fs = m.G1
	if fs == 0 {
		goto aY
	}
	c3 = a3
aZ:
	c4 = c3
a0:
	fw = m.G1
	if fw == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fG = m.G1
	if fG == 1 {
		x = H
		y = c
		z = t
		A = a0
		B = a1
		C = O
		D = o
		E = p
		F = s
		G = 0
		goto a
	}
	c8 = c7
	goto aD
aG:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 12
	e2 = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(bx)))
	e4 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	P = e3
	cU = e5
	cV = e4
	goto aH
q:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = c6
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = P
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = a3
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 12
	c7 = 0
	goto p
aI:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	by = fc
	goto aJ
aK:
	cW = P + 20
	cX = 0
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(P+16))))
	if fe&1 == cX {
		goto a2
	}
	bz = cW
a3:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+1)))
	bA = cX
	az = bz
	cY = base.B2i32(fg&8 == 0)
	goto aL
a2:
	ff = *(*int32)(unsafe.Add(a, uint32(cW)))
	bz = ff
	goto a3
aM:
	if cY != 0 {
		c4 = bA
		goto a0
	}
	fi = *(*int32)(unsafe.Add(a, uint32(az+12)))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(fi)+2)))
	a3 = fj & 64
	goto aN
aO:
	cZ = fk
	goto aP
aQ:
	c0 = cZ
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn8041(m, P, az)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		c5 = az
		c6 = 0
		goto q
	}
	goto aT
aU:
	fo = *(*int32)(unsafe.Add(a, _consts[108]))
	bC = fo
	goto aV
aW:
	m.StepsLeft = b - 1
	fq = Fn10645(m, P, bC)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	fr = m.G1
	if fr == c1 {
		c5 = bC
		c6 = c1
		goto q
	}
	a4 = fq
	goto aX
aY:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+1)))
	if ft&32 != 0 {
		goto a4
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a4+20)))
	c2 = fu
a5:
	fv = *(*int32)(unsafe.Add(a, uint32(c2+4)))
	c3 = fv
	goto aZ
a4:
	c2 = a4 + 12
	goto a5
a1:
	c7 = c4
	goto p
aE:
	c9 = a0
	goto aF
L:
	da = 1
	bE = O & da
	bF = t + 4
	a5 = Z & 255
	switch a5 - da {
	case 0:
		goto a6
	case 1, 2:
		goto a7
	default:
	}
	c = bF | 1
	aX = t
	L = Z
	aY = a5
	N = O
	o = aA
	p = bE
	goto d
a7:
	fK = *(*int32)(unsafe.Add(a, uint32(bF)))
	c = fK
	aX = t
	L = Z
	aY = a5
	N = O
	o = aA
	p = bE
	goto d
a6:
	c = bF | 3
	aX = t
	L = Z
	aY = a5
	N = O
	o = aA
	p = bE
	goto d
M:
	m.StepsLeft = b - 1
	fM = Fn9936(m, c)
	a = m.M
	b = m.StepsLeft
	db = 1
	fN = m.G1
	if fN == db {
		x = H
		y = c
		z = aa
		A = ab
		B = ac
		C = ad
		D = ae
		E = p
		F = s
		G = db
		goto a
	}
	aB = fM
	goto N
O:
	bG = 0
	fP = m.G1
	if fP == 2 {
		goto a8
	}
	bH = aB
	aC = aO
	aD = aP
	bI = aQ
	bJ = bG
	dc = bG
a9:
	f0 = m.G1
	if f0 == 2 {
		goto ba
	}
	bK = bG
bb:
	f7 = m.G1
	if f7 != 0 {
		goto bc
	}
	a6 = base.B2i32(0 < aC)
bd:
	f8 = m.G1
	if f8 == 0 {
		goto be
	}
	a7 = bH
bf:
	ga = m.G1
	dd = 0
	if base.B2i32(ga == dd)|base.B2i32(bK == dd) != 0 {
		goto bg
	}
bh:
	gc = m.G1
	if gc == 0 {
		goto bi
	}
	a8 = a7
bj:
	gd = m.G1
	if gd == 0 {
		goto bk
	}
	bL = aC
	bM = aD
	bN = a6
bl:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(bK == 1) != 0 {
		goto bm
	}
	dg = a8
bn:
	gi = m.G1
	if gi == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gt = m.G1
	if gt == 1 {
		x = aB
		y = c
		z = aa
		A = ab
		B = ac
		C = ad
		D = ae
		E = p
		F = s
		G = 2
		goto a
	}
	bO = dm
	goto P
a8:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 24
	fT = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(af)))
	fV = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(af)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(af)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(af)+16))
	fZ = *(*int32)(unsafe.Add(a, uint32(af)+20))
	bH = fU
	aC = fV
	aD = fW
	bI = fX
	bJ = fY
	dc = fZ
	goto a9
s:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = dl
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = dh
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = dj
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = bJ
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = dk
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 24
	dm = 0
	goto r
ba:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	bK = f6
	goto bb
bc:
	a6 = dc
	goto bd
be:
	if a6 != 0 {
		a8 = bH
		goto bj
	}
	f9 = *(*int32)(unsafe.Add(a, _consts[10]))
	a7 = f9
	goto bf
bg:
	de = 0
	m.StepsLeft = b - 1
	Fn5036(m, a7, 25235049, de)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		dh = a7
		di = aC
		dj = aD
		dk = a6
		dl = de
		goto s
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	ge = *(*int32)(unsafe.Add(a, uint32(aD)))
	bL = aC - 1
	bM = aD + 4
	bN = ge
	goto bl
bm:
	m.StepsLeft = b - 1
	gg = Fn11029(m, bN, a8, bL, bM, bJ, bI)
	a = m.M
	b = m.StepsLeft
	df = 1
	gh = m.G1
	if gh == df {
		dh = a8
		di = bL
		dj = bM
		dk = bN
		dl = df
		goto s
	}
	dg = gg
	goto bn
bo:
	dm = dg
	goto r
S:
	bS = bP & -4
	iq = *(*int64)(unsafe.Add(a, uint32(bS)))
	*(*int64)(unsafe.Add(a, uint32(J))) = iq
	gw = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = gw
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	bT = *(*int32)(unsafe.Add(a, uint32(bS+4)))
	bU = bQ | J
	bV = *(*int32)(unsafe.Add(a, uint32(K+8)))
	ah = *(*int32)(unsafe.Add(a, uint32(bV+16)))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	dq = gx & 2
	if dq == 0 {
		goto bp
	}
	dt = ah
	du = dq
bq:
	bX = dt - 4
	*(*int32)(unsafe.Add(a, uint32(bX))) = bU
	if bT != 0 {
		bZ = a9
		b0 = bX
		b1 = bU
		b2 = du
		b3 = ah
		aj = bT
		b4 = bR
		b5 = p
		b6 = bV
		goto m
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ah)))
	dv = bX
	dw = bU
	dx = gA
	dy = ah
	dz = bT
	dA = bV
	goto T
bp:
	dr = ah
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gy = *(*int32)(unsafe.Add(a, uint32(dr-4)))
	bW = gy & -4
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	gz = base.B2i32(ds&2 == 0)
	if ds&2 == 0 {
		dr = bW
		goto br
	}
	dt = bW
	du = gz
	goto bq
U:
	dB = aF & 128
	if dB == 0 {
		goto bs
	}
	gC = *(*int32)(unsafe.Add(a, uint32(K)))
	gD = *(*int32)(unsafe.Add(a, uint32(K+4)))
	aH = gC + gD<<2
	v = u + 44
	dC = aE
	dD = ba
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = 0
	if uint32(aH) <= uint32(v-16) {
		ak = Q
		al = v
		U = dC
		am = bb
		i = aH
		V = dD
		e = R
		h = S
		j = u
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	ai = *(*int32)(unsafe.Add(a, uint32(aI)))
	if ai&128 != 0 {
		goto bu
	}
	if v == 16 {
		ak = Q
		al = v
		U = ai
		am = bb
		i = aH
		V = aI
		e = R
		h = S
		j = u
		goto e
	}
	dF = v
	dG = ai
	dH = bb
	dI = aH
	dJ = aI
	goto V
bs:
	bZ = Q
	b0 = dB
	b1 = aE
	b2 = aF
	b3 = aG
	aj = aG
	b4 = R
	b5 = S
	b6 = u
	goto m
bu:
	dE = v + 28
	if ai&2048 != 0 {
		v = dE
		dC = ai
		dD = aI
		goto bt
	}
	ak = Q
	al = dE
	U = ai
	am = bb
	i = aH
	V = aI
	e = R
	h = S
	j = u
	goto e
W:
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if gF&2 == 0 {
		goto bv
	}
	dM = aj
bw:
	T = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(dM-8)))
	if aJ == T {
		q = T
		goto b
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	switch int32(uint32(gK)>>12)&31 - 1 {
	case 0:
		goto bx
	case 1:
		goto by
	default:
		q = T
	case 5:
		goto bz
	}
b:
	be = q
h:
	dP = be
	goto X
bv:
	b7 = aj
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b7-8)))
	if bc == 0 {
		goto i
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bc)))
	switch int32(uint32(gG)>>12)&31 - 1 {
	case 0:
		q = bc
		goto b
	default:
	case 5:
		goto bB
	}
i:
	gI = *(*int32)(unsafe.Add(a, uint32(b7-4)))
	b8 = gI & -4
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if gJ&2 == 0 {
		b7 = b8
		goto bA
	}
	dM = b8
	goto bw
bB:
	dK = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	if gH&15 != 0 {
		goto i
	}
	dL = *(*int32)(unsafe.Add(a, uint32(dK+12)))
	if dL != 0 {
		q = dL
		goto b
	}
	goto i
by:
	bd = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	if bd == 0 {
		q = T
		goto b
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bd)))
	switch int32(uint32(gN)>>12)&31 - 1 {
	case 0:
		goto bC
	default:
		q = T
		goto b
	case 5:
		goto bD
	}
bx:
	be = aJ
	goto h
bz:
	dN = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	if gL&15 != 0 {
		q = T
		goto b
	}
	gM = *(*int32)(unsafe.Add(a, uint32(dN+12)))
	be = gM
	goto h
bC:
	q = bd
	goto b
bD:
	dO = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	if gO&15 != 0 {
		q = T
		goto b
	}
	gP = *(*int32)(unsafe.Add(a, uint32(dO+12)))
	be = gP
	goto h
Y:
	b9 = 1
	m.StepsLeft = b - 1
	gR = Fn10783(m, ak, b9, 0, am, b9, bn)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == b9 {
		x = ak
		y = al
		z = U
		A = am
		B = i
		C = V
		D = e
		E = h
		F = j
		G = 3
		goto a
	}
	f = gR
	goto Z
aa:
	aK = ak
	goto ab
ac:
	if aK != 0 {
		r = aK
		cg = al
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ca == 2 {
		r = aK
		cg = ca
		goto n
	}
	bf = f + 4
	bg = ca
	goto ad
ae:
	cb = 0
	gW = m.G1
	if gW == 2 {
		goto bE
	}
	an = bg
	dR = cb
bF:
	g3 = m.G1
	if g3 == 2 {
		goto bG
	}
	cc = cb
bH:
	ha = m.G1
	if ha == 0 {
		goto bI
	}
	bh = dR
	dT = cb
bJ:
	hb = m.G1
	if hb == 0 {
		goto bK
	}
	bi = bh
bL:
	hc = m.G1
	dU = 0
	if base.B2i32(hc == dU)|base.B2i32(cc == dU) != 0 {
		goto bM
	}
	cd = an
bN:
	hf = m.G1
	if hf == 0 {
		goto bO
	}
	aL = cd
	dV = bi
bP:
	hg = m.G1
	if hg == 0 {
		goto bQ
	}
	ce = dV
bR:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(cc == 1) != 0 {
		goto bS
	}
	dX = aL
bT:
	hl = m.G1
	if hl == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hv = m.G1
	if hv == 1 {
		x = bf
		y = bg
		z = U
		A = f
		B = i
		C = V
		D = e
		E = h
		F = j
		G = 4
		goto a
	}
	W = cf
	goto af
bE:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 8
	g0 = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	g2 = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	an = g1
	dR = g2
	goto bF
t:
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = d0
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 4
	hr = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = dY
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = dZ
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 8
	cf = 0
	goto j
bG:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 4
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	cc = g9
	goto bH
bI:
	dS = *(*int32)(unsafe.Add(a, uint32(an)))
	bh = dS
	dT = dS & 32768
	goto bJ
bK:
	if dT != 0 {
		aL = an
		dV = bh
		goto bP
	}
	bi = int32(uint32(bh)>>16) & 15
	goto bL
bM:
	m.StepsLeft = b - 1
	hd = Fn5956(m, an, bi)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		dY = an
		dZ = bi
		d0 = 0
		goto t
	}
	cd = hd
	goto bN
bO:
	cf = cd
	goto j
bQ:
	hh = *(*int32)(unsafe.Add(a, uint32(aL+28)))
	ce = hh
	goto bR
bS:
	m.StepsLeft = b - 1
	hj = Fn5956(m, aL, ce)
	a = m.M
	b = m.StepsLeft
	dW = 1
	hk = m.G1
	if hk == dW {
		dY = aL
		dZ = ce
		d0 = dW
		goto t
	}
	dX = hj
	goto bT
bU:
	cf = dX
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(bf))) = W
	bj = base.B2i32(W == 0)
	goto ah
ai:
	if bj != 0 {
		goto f
	}
	if W&3 != 0 {
		goto f
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5606(m, f, W)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		x = bj
		y = W
		z = U
		A = f
		B = i
		C = V
		D = e
		E = h
		F = j
		G = 5
		goto a
	}
	goto f
al:
	hB = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = hB | 8388608
	goto am
an:
	hD = *(*int32)(unsafe.Add(a, uint32(K+8)))
	aM = *(*int32)(unsafe.Add(a, uint32(hD+16)))
	w = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = w & 2147418113
	if aN == 858980353 {
		ao = r
		ap = aM
		aq = aN
		ar = f
		as = i
		at = w
		au = e
		av = h
		aw = j
		goto c
	}
	if aN == 1145307137 {
		ao = r
		ap = aM
		aq = aN
		ar = f
		as = i
		at = w
		au = e
		av = h
		aw = j
		goto c
	}
	if w&2 == 0 {
		goto bV
	}
	bk = aM
	X = aN
bW:
	if X == 858980353 {
		ao = r
		ap = bk
		aq = X
		ar = f
		as = i
		at = w
		au = e
		av = h
		aw = j
		goto c
	}
	if X == 1145307137 {
		ao = r
		ap = bk
		aq = X
		ar = f
		as = i
		at = w
		au = e
		av = h
		aw = j
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(bk-4)))
	if ci == 0 {
		ao = r
		ap = ci
		aq = X
		ar = f
		as = i
		at = w
		au = e
		av = h
		aw = j
		goto c
	}
	bl = ci
	cj = X
	ck = w
	goto ao
bV:
	d2 = aM
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hE = *(*int32)(unsafe.Add(a, uint32(d2-4)))
	ch = hE & -4
	d3 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if d3&2 == 0 {
		d2 = ch
		goto bX
	}
	bk = ch
	X = d3 & 2147418113
	goto bW
ap:
	d4 = 0
	m.StepsLeft = b - 1
	hG = Fn11032(m, K, bl, aO, aP, aQ, d4, f, h, d4)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		x = r
		y = bl
		z = cj
		A = f
		B = i
		C = ck
		D = e
		E = h
		F = j
		G = 6
		goto a
	}
	d5 = hG
	goto aq
ar:
	m.G0 = J + 16
	m.StepsLeft = b
	return cl
as:
	ee = 2
	ef = 0
	hK = m.G1
	if hK == ee {
		goto bY
	}
	bm = 25235144
	cn = ee
	co = ef
bZ:
	hS = m.G1
	if hS == 2 {
		goto b0
	}
	cp = ef
b1:
	hZ = m.G1
	eg = 0
	if base.B2i32(hZ == eg)|base.B2i32(cp == eg) != 0 {
		goto b2
	}
	cq = bm
b3:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(cp == 1) != 0 {
		goto b4
	}
b5:
	h4 = m.G1
	if h4 == 0 {
		goto b6
	}
b7:
	ie = m.G1
	if ie == 1 {
		x = ao
		y = ap
		z = aq
		A = ar
		B = as
		C = at
		D = au
		E = av
		F = aw
		G = 7
		goto a
	}
	goto at
bY:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 12
	hO = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(cm)))
	hQ = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	bm = hP
	cn = hQ
	co = hR
	goto bZ
u:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = ej
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ei
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = co
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 12
	goto b7
b0:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 4
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	cp = hY
	goto b1
b2:
	m.StepsLeft = b - 1
	h0 = Fn11132(m, bm, cn, co)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		ei = bm
		ej = 0
		goto u
	}
	cq = h0
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn5210(m, cq)
	a = m.M
	b = m.StepsLeft
	eh = 1
	h3 = m.G1
	if h3 == eh {
		ei = cq
		ej = eh
		goto u
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, cd, ce, cf, cg, ch, e, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, cw, W, b, h, G, bl, bm, aM, aN, aO, aP int32
	var I, aQ, J, A, B, cx, cy, cz, cA, cB, cC, cD, j, cE, cF, bn int32
	var X, d, cG, bo, cH, bp, Y, Z, aa, ab, aR, cI, bq, cJ, br, aS int32
	var bs, ac, ad, cK, cL, bt, cM, aT, f, k, cN, bu, cO, cP, cQ, bv int32
	var cR, aU, bw, cS, ae, bx, cT, af, ag, ah, ai, cU, cV, by, aj, ak int32
	var al, cW, cX, am, cY, bz, cZ, c0, c1, c2, c3, bA, c4, an, ao, ap int32
	var aq, c5, c6, c7, bB, bC, C, bD, bE, bF, c8, bG, c9, aV, da, bH int32
	var ar, H, K, aW, as, L, db, dc, dd, N, de, df, U, dg, bI, dh int32
	var di, dj, dk, dl, at, au, av, aw, dm, dn, do, bJ, bK, bL, bM, aX int32
	var aY, ax, aZ, ay, dp, dq, dr, a0, ds, bN, bO, a1, a2, bP, dt, V int32
	var az, aA, aB, aC, aD, aE, aF, a3, du, aG, dv, dw, dx, dy, dz, E int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, aH, a4, a5, a6, a7, a8, a9 int32
	var ba, bQ, dJ, dK, dL, dM, dN, dO, dP, bR, dQ, bS, O, bT, dR, dS int32
	var bb, bU, bV, aI, dT, bW, dU, dV, bX, D, dW, dX, dY, dZ, d0, d1 int32
	var d2, d3, F, d4, d5, d6, bY, d7, R, d8, bc, d9, ea, bZ, eb, b0 int32
	var bd, be, bf, ec, aJ, ed, ee, ef, eg, eh, S, ei, ej, ek, el, em int32
	var en, aK, bg, bh, bi, bj, b1, eo, ep, eq, er, es, et, eu, b2, ev int32
	var b3, P, b4, ew, ex, bk, b5, b6, aL, ey, b7, ez, eA, b8, Q, eB int32
	var eC, eD, eE, eF, eG, eH, eI, T, eJ, eK, eL, b9, eM, ca, cb, cc int32
	var eN, l, n, o, p, q, r, s, t, u, v, w, x, y, z, eO int32
	var eP, eQ, eR, eS, eT, g, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int64
	i = 0
	cd = m.G1
	if cd == 2 {
		goto f
	}
	W = l0
	b = l1
	h = l2
	G = l3
	bl = i
	bm = i
	aM = i
	aN = i
	aO = i
	aP = i
	I = i
	aQ = i
	J = i
	A = i
	B = i
g:
	cx = m.G1
	if cx == 2 {
		goto h
	}
	j = i
i:
	cE = m.G1
	if cE == 0 {
		goto j
	}
	X = bl
	d = bm
k:
	cG = m.G1
	if cG == 0 {
		goto l
	}
	Y = X
	Z = aM
	aa = aN
	ab = aO
	aR = aP
m:
	cI = m.G1
	bq = 0
	if base.B2i32(cI == bq)|base.B2i32(j == bq) != 0 {
		goto n
	}
o:
	br = Y
	aS = Z
	bs = aa
	ac = ab
	ad = aR
p:
	cK = m.G1
	if cK == 0 {
		goto q
	}
	aT = br
	f = bs
	k = aQ
r:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
t:
	cP = m.G1
	if cP == 0 {
		goto u
	}
	aU = aT
	bw = aS
v:
	cS = m.G1
	if cS == 0 {
		goto w
	}
	af = aU
	ag = bw
	ah = ac
	ai = ad
x:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
z:
	by = af
	aj = ag
	ak = ah
	al = ai
A:
	cW = m.G1
	if cW == 0 {
		goto B
	}
	am = by
C:
	cY = m.G1
	if am != 0 {
		goto D
	}
	bz = 1
E:
	if bz != 0 {
		goto F
	}
G:
	c3 = m.G1
	if c3 == 0 {
		goto H
	}
	an = am
	ao = aj
	ap = ak
	aq = al
I:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(j == 4) != 0 {
		goto J
	}
K:
	c7 = m.G1
	if c7 == 0 {
		goto L
	}
	bC = ao
M:
	C = an
	bD = bC
	bE = ap
	bF = aq
N:
	c8 = m.G1
	if c8 == 0 {
		goto O
	}
	ar = G
	H = bD
	K = bE
	aW = bF
	as = I
	L = J
P:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(j == 5) != 0 {
		goto Q
	}
	N = aW
R:
	de = m.G1
	if de == 0 {
		goto S
	}
	U = ar
T:
	dg = m.G1
	if U != 0 {
		goto U
	}
	bI = 1
V:
	if bI != 0 {
		goto W
	}
X:
	dk = m.G1
	if dk == 0 {
		goto Y
	}
	at = U
	au = as
	av = A
	aw = B
Z:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(j == 7) != 0 {
		goto aa
	}
ab:
	do = m.G1
	if do == 0 {
		goto ac
	}
	bL = at
	bM = H
ad:
	aX = bL
	aY = bM
	ax = au
	aZ = av
	ay = aw
ae:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(j == 8) != 0 {
		goto af
	}
ag:
	dr = m.G1
	if dr == 0 {
		goto ah
	}
	V = aX
	az = C
	aA = aY
	aB = f
	aC = K
	aD = ax
	aE = k
	aF = L
	a3 = aZ
ai:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(j == 9) != 0 {
		goto aj
	}
	R = az
ak:
	d8 = m.G1
	if d8 != 0 {
		goto al
	}
	bc = base.B2i32(h != 2)
am:
	d9 = m.G1
	if d9 == 0 {
		goto an
	}
	bd = b
	be = bc
	bf = V
ao:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(j == 10) != 0 {
		goto ap
	}
	ca = R
aq:
	cb = ca
	cc = aB
ar:
	eN = m.G1
	if eN == 0 {
		goto as
	}
at:
	m.StepsLeft = c
	return
f:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 60
	ch = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	co = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cp = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cr = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+44))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+48))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+52))
	cv = *(*int32)(unsafe.Add(a, uint32(e)+56))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = ci
	b = cw
	h = cj
	G = ck
	bl = cl
	bm = cm
	aM = cn
	aN = co
	aO = cp
	aP = cq
	I = cr
	aQ = cs
	J = ct
	A = cu
	B = cv
	goto g
a:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = z
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = y
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 60
	m.StepsLeft = c
	return
h:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	j = cD
	goto i
j:
	cF = m.G0
	bn = cF - 96
	m.G0 = bn
	X = base.B2i32(h == 2)
	d = bn
	goto k
l:
	if X != 0 {
		br = X
		aS = aM
		bs = aN
		ac = aO
		ad = aP
		goto p
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b+200)))
	cH = *(*int32)(unsafe.Add(a, uint32(b+172)))
	bp = *(*int32)(unsafe.Add(a, uint32(b+204)))
	Y = bp - bo
	Z = b + 276
	aa = b + 4
	ab = bo - cH
	aR = bp
	goto m
n:
	m.StepsLeft = c - 1
	Fn11631(m, aa, Z, ab, Y, 267)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		l = b
		n = h
		o = G
		p = Y
		q = Z
		r = aa
		s = ab
		t = aR
		u = I
		v = aQ
		w = J
		x = A
		y = B
		z = 0
		goto a
	}
	goto o
q:
	cL = *(*int32)(unsafe.Add(a, uint32(b+204)))
	bt = b + 200
	cM = *(*int32)(unsafe.Add(a, uint32(bt)))
	aT = bt
	f = cM
	k = cL
	goto r
s:
	m.StepsLeft = c - 1
	Fn11936(m, b)
	a = m.M
	c = m.StepsLeft
	bu = 1
	cO = m.G1
	if cO == bu {
		l = b
		n = h
		o = G
		p = aT
		q = aS
		r = f
		s = ac
		t = ad
		u = I
		v = k
		w = J
		x = A
		y = B
		z = bu
		goto a
	}
	goto t
u:
	cQ = *(*int32)(unsafe.Add(a, uint32(b+320)))
	bv = cQ << 3
	cR = *(*int32)(unsafe.Add(a, uint32(b+316)))
	aU = bv + cR
	bw = bv
	goto v
w:
	ae = aU
au:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ae)))
	switch bx {
	case 0, 7, 23, 34:
		by = ae
		aj = bx
		ak = ac
		al = ad
		goto A
	default:
	case 8, 9:
		goto av
	}
	ae = ae - 8
	goto au
av:
	cT = *(*int32)(unsafe.Add(a, uint32(b+172)))
	af = b + 4
	ag = b + 264
	ah = f - cT
	ai = k - f
	goto x
y:
	m.StepsLeft = c - 1
	Fn11631(m, af, ag, ah, ai, 312)
	a = m.M
	c = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		l = b
		n = h
		o = G
		p = af
		q = ag
		r = f
		s = ah
		t = ai
		u = I
		v = k
		w = J
		x = A
		y = B
		z = 2
		goto a
	}
	goto z
B:
	cX = *(*int32)(unsafe.Add(a, uint32(b+196)))
	am = base.B2i32(cX != 30)
	goto C
D:
	bz = cY
	goto E
F:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(j == 3) != 0 {
		goto aw
	}
ax:
	c1 = m.G1
	if c1 == 0 {
		goto ay
	}
	goto G
aw:
	m.StepsLeft = c - 1
	Fn11936(m, b)
	a = m.M
	c = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		l = b
		n = h
		o = G
		p = am
		q = aj
		r = f
		s = ak
		t = al
		u = I
		v = k
		w = J
		x = A
		y = B
		z = 3
		goto a
	}
	goto ax
ay:
	c2 = *(*int32)(unsafe.Add(a, uint32(b+188)))
	C = c2
	bD = aj
	bE = ak
	bF = al
	goto N
H:
	bA = *(*int32)(unsafe.Add(a, uint32(b+192)))
	c4 = *(*int32)(unsafe.Add(a, uint32(b+172)))
	an = bA
	ao = b + 4
	ap = b + 276
	aq = bA - c4
	goto I
J:
	m.StepsLeft = c - 1
	Fn11631(m, ao, ap, aq, 0, 76)
	a = m.M
	c = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		l = b
		n = h
		o = G
		p = an
		q = ao
		r = f
		s = ap
		t = aq
		u = I
		v = k
		w = J
		x = A
		y = B
		z = 4
		goto a
	}
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b+184))) = 0
	bB = b + 188
	*(*int32)(unsafe.Add(a, uint32(bB))) = an
	bC = bB
	goto M
O:
	bG = b + 192
	c9 = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	aV = b + 460
	da = *(*int32)(unsafe.Add(a, uint32(aV)))
	bH = d + 48
	*(*int32)(unsafe.Add(a, uint32(aV))) = bH
	ar = (G + 1) & 65535
	H = c9
	K = bG
	aW = aV
	as = bH
	L = da
	goto P
Q:
	m.StepsLeft = c - 1
	dc = Fn11937(m, b, 26, ar)
	a = m.M
	c = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		l = b
		n = h
		o = ar
		p = C
		q = H
		r = f
		s = K
		t = aW
		u = as
		v = k
		w = L
		x = A
		y = B
		z = 5
		goto a
	}
	N = dc
	goto R
S:
	df = *(*int32)(unsafe.Add(a, uint32(b+196)))
	U = base.B2i32(df != 2)
	goto T
U:
	bI = dg
	goto V
W:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(j == 6) != 0 {
		goto az
	}
aA:
	dj = m.G1
	if dj == 0 {
		goto aB
	}
	goto X
az:
	m.StepsLeft = c - 1
	Fn11936(m, b)
	a = m.M
	c = m.StepsLeft
	di = m.G1
	if di == 1 {
		l = b
		n = h
		o = U
		p = C
		q = H
		r = f
		s = K
		t = N
		u = as
		v = k
		w = L
		x = A
		y = B
		z = 6
		goto a
	}
	goto aA
aB:
	aX = U
	aY = H
	ax = H - C
	aZ = A
	ay = B
	goto ae
Y:
	dl = *(*int32)(unsafe.Add(a, uint32(b+172)))
	at = b + 4
	au = H - C
	av = b + 276
	aw = C - dl
	goto Z
aa:
	m.StepsLeft = c - 1
	Fn11631(m, at, av, aw, au, 77)
	a = m.M
	c = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		l = b
		n = h
		o = at
		p = C
		q = H
		r = f
		s = K
		t = N
		u = au
		v = k
		w = L
		x = av
		y = aw
		z = 7
		goto a
	}
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(b+184))) = 0
	bJ = b + 188
	bK = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK
	bL = bJ
	bM = bK
	goto ad
af:
	m.StepsLeft = c - 1
	Fn11940(m, b, L)
	a = m.M
	c = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		l = b
		n = h
		o = aX
		p = C
		q = aY
		r = f
		s = K
		t = N
		u = ax
		v = k
		w = L
		x = aZ
		y = ay
		z = 8
		goto a
	}
	goto ag
ah:
	a0 = b + 28
	ds = *(*int32)(unsafe.Add(a, uint32(a0)))
	bN = ds + 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(b+192)))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = bO - f
	a1 = *(*int32)(unsafe.Add(a, uint32(b+172)))
	a2 = f - a1
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = a2
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = k - f
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = a2
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = C - a1
	bP = *(*int32)(unsafe.Add(a, uint32(b+188)))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = bO - bP
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bP - a1
	dt = *(*int32)(unsafe.Add(a, uint32(b)))
	eX = *(*int64)(unsafe.Add(a, uint32(d)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e0
	V = a0
	az = dt
	aA = d + 40
	aB = 0
	aC = d + 32
	aD = d + 24
	aE = d + 16
	aF = bN
	a3 = a2
	goto ai
aj:
	aG = 0
	dv = m.G1
	if dv == 2 {
		goto aC
	}
	aH = az
	a4 = aF
	a5 = aG
	a6 = aA
	a7 = N
	a8 = aC
	a9 = aD
	ba = aE
	bQ = aG
aD:
	dJ = m.G1
	if dJ == 2 {
		goto aE
	}
	bR = aG
aF:
	dQ = m.G1
	if dQ == 0 {
		goto aG
	}
	O = bQ
	bT = aG
aH:
	dR = m.G1
	if dR == 0 {
		goto aI
	}
aJ:
	dT = m.G1
	bW = 0
	if base.B2i32(dT == bW)|base.B2i32(bR == bW) != 0 {
		goto aK
	}
	bX = O
aL:
	D = bX
aM:
	dW = m.G1
	if dW == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d7 = m.G1
	if d7 == 1 {
		l = b
		n = h
		o = V
		p = az
		q = aA
		r = aB
		s = aC
		t = N
		u = aD
		v = aE
		w = aF
		x = a3
		y = ay
		z = 9
		goto a
	}
	R = bY
	goto ak
aC:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 36
	dz = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(E)))
	dB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(E)+20))
	dF = *(*int32)(unsafe.Add(a, uint32(E)+24))
	dG = *(*int32)(unsafe.Add(a, uint32(E)+28))
	dH = *(*int32)(unsafe.Add(a, uint32(E)+32))
	dI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aH = dA
	a4 = dI
	a5 = dB
	a6 = dC
	a7 = dD
	a8 = dE
	a9 = dF
	ba = dG
	bQ = dH
	goto aD
aO:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 0
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aH
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = a8
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = a9
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = ba
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = O
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 36
	bY = 0
	goto b
aE:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	bR = dP
	goto aF
aG:
	bS = *(*int32)(unsafe.Add(a, uint32(aH)))
	O = bS
	bT = base.B2i32(bS == 0)
	goto aH
aI:
	if bT != 0 {
		goto c
	}
	dS = *(*int32)(unsafe.Add(a, uint32(O+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(O+8)))
	bU = dS - bb
	bV = O + bb
	aI = (-12 - bV) & 3
	if uint32(bU) < uint32(aI) {
		goto c
	}
	if !(uint32(bU-aI) < 44) {
		*(*int32)(unsafe.Add(a, uint32(O+8))) = aI + bb + 44
		D = aI + (bV + 12)
		goto aM
	}
c:
	goto aJ
aK:
	m.StepsLeft = c - 1
	dU = Fn11565(m, aH, 44, 4)
	a = m.M
	c = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		goto aO
	}
	bX = dU
	goto aL
aN:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = a4
	*(*uint16)(unsafe.Add(a, uint32(D)+2)) = uint16(a5)
	dX = 120
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(dX)
	e1 = *(*int64)(unsafe.Add(a, uint32(ba)))
	*(*int64)(unsafe.Add(a, uint32(D)+36)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(D)+28)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(D)+20)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(a6)))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = e4
	bY = D
	goto b
al:
	bc = h
	goto am
an:
	if bc != 0 {
		ea = *(*int32)(unsafe.Add(a, uint32(V)))
		bZ = ea + 1
		*(*int32)(unsafe.Add(a, uint32(V))) = bZ
		eb = *(*int32)(unsafe.Add(a, uint32(b)))
		b0 = 8
		e5 = *(*int64)(unsafe.Add(a, uint32(R+b0)))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = e5
		bd = eb
		be = bZ
		bf = d + b0
		goto ao
	}
	cb = R
	cc = 9
	goto ar
ap:
	aJ = 0
	ed = m.G1
	if ed == 2 {
		goto aP
	}
	aK = bd
	bg = be
	bh = aJ
	bi = bf
	bj = R
	b1 = aJ
aQ:
	eo = m.G1
	if eo == 2 {
		goto aR
	}
	b2 = aJ
aS:
	ev = m.G1
	if ev == 0 {
		goto aT
	}
	P = b1
	b4 = aJ
aU:
	ew = m.G1
	if ew == 0 {
		goto aV
	}
aW:
	ey = m.G1
	b7 = 0
	if base.B2i32(ey == b7)|base.B2i32(b2 == b7) != 0 {
		goto aX
	}
	b8 = P
aY:
	Q = b8
aZ:
	eB = m.G1
	if eB == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eM = m.G1
	if eM == 1 {
		l = bd
		n = be
		o = bf
		p = R
		q = aA
		r = aB
		s = aC
		t = N
		u = aD
		v = aE
		w = aF
		x = a3
		y = ay
		z = 10
		goto a
	}
	ca = b9
	goto aq
aP:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 24
	eh = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(S)))
	ej = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(S)+12))
	el = *(*int32)(unsafe.Add(a, uint32(S)+16))
	em = *(*int32)(unsafe.Add(a, uint32(S)+20))
	en = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aK = ei
	bg = en
	bh = ej
	bi = ek
	bj = el
	b1 = em
	goto aQ
a1:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = 0
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aK
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = bj
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = P
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 24
	b9 = 0
	goto d
aR:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	b2 = eu
	goto aS
aT:
	b3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	P = b3
	b4 = base.B2i32(b3 == 0)
	goto aU
aV:
	if b4 != 0 {
		goto e
	}
	ex = *(*int32)(unsafe.Add(a, uint32(P+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(P+8)))
	b5 = ex - bk
	b6 = P + bk
	aL = (-12 - b6) & 3
	if uint32(b5) < uint32(aL) {
		goto e
	}
	if !(uint32(b5-aL) < 20) {
		*(*int32)(unsafe.Add(a, uint32(P+8))) = aL + bk + 20
		Q = aL + (b6 + 12)
		goto aZ
	}
e:
	goto aW
aX:
	m.StepsLeft = c - 1
	ez = Fn11565(m, aK, 20, 4)
	a = m.M
	c = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		goto a1
	}
	b8 = ez
	goto aY
a0:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = bj
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bg
	*(*uint16)(unsafe.Add(a, uint32(Q)+2)) = uint16(bh)
	eC = 51
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(eC)
	e6 = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = e6
	b9 = Q
	goto d
as:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(W))) = cb
	m.G0 = d + 96
	goto at
}
func Fn12094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var k, bX, bY, bZ, b0, b1, g, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, c, U, l, i, d, a0, a1, a2, O, P int32
	var V, W, X, Y, Z, ch, ci, cj, ck, cl, cm, cn, o, co, a3, a4 int32
	var cp, cq, Q, aa, b, n, cr, a5, cs, a6, a7, ct, cu, p, cv, cw int32
	var cx, cy, ab, ac, ad, ae, cz, a8, cA, aC, aD, aE, aF, cB, cC, a9 int32
	var cD, ba, cE, bb, bc, af, ag, ah, ai, aj, s, t, u, v, cF, ak int32
	var cG, cH, e, cI, bd, al, aG, am, be, cJ, cK, cL, cM, w, cN, bf int32
	var bg, bh, cO, cP, cQ, bi, bj, bk, aH, cR, bl, bm, cS, bn, cT, bo int32
	var bp, cU, an, R, aI, ao, ap, cV, bq, cW, aq, ar, cX, cY, cZ, br int32
	var c0, bs, c1, c2, as, at, au, av, c3, aJ, c4, c5, c6, c7, c8, x int32
	var c9, da, db, dc, dd, de, aw, aK, aL, aM, aN, bt, df, dg, dh, di int32
	var dj, dk, dl, bu, dm, bv, q, bw, dn, do, aO, bx, by, ax, dp, bz int32
	var dq, dr, bA, r, ds, dt, du, dv, dw, dx, dy, dz, y, dA, dB, dC int32
	var bB, dD, bC, bD, bE, bF, aP, dE, bG, bH, dF, dG, bI, dH, dI, aQ int32
	var bJ, bK, bL, dJ, bM, bN, bO, dK, aR, aS, S, bP, T, bQ, dL, dM int32
	var dN, ay, aT, aU, aV, dO, dP, dQ, dR, dS, dT, az, dU, dV, dW, dX int32
	var aA, aW, aX, aY, dY, dZ, d0, d1, d2, d3, d4, d5, bR, bS, d6, d7 int32
	var bT, d8, d9, ea, eb, ec, ed, ee, aB, ef, eg, eh, bU, ei, aZ, ej int32
	var bV, ek, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var el, em, en, eo, ep, eq, h, er, es, et int32
	var j, bW, eu, ev, ew, ex, ey, ez int64
	k = 0
	bX = m.G1
	if bX == 2 {
		goto h
	}
	c = l0
	U = l1
	l = l2
	i = l3
	d = l4
	a0 = k
	a1 = k
	a2 = k
	O = k
	P = k
	V = k
	W = k
	X = k
	Y = k
	Z = k
i:
	ch = m.G1
	if ch == 2 {
		goto j
	}
	o = k
k:
	co = m.G1
	if co == 0 {
		goto l
	}
	Q = U
	aa = a0
	b = a1
	n = a2
m:
	cr = m.G1
	if Q != 0 {
		goto n
	}
	a5 = 1
o:
	if a5 == 0 {
		aC = Q
		aD = aa
		aE = O
		aF = P
		goto c
	}
	cs = m.G1
	a6 = 0
	if base.B2i32(cs == a6)|base.B2i32(o == a6) != 0 {
		goto p
	}
	p = Q
q:
	cv = m.G1
	if cv == 0 {
		goto r
	}
	ab = p
	ac = aa
	ad = O
	ae = P
s:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
u:
	aC = ab
	aD = ac
	aE = ad
	aF = ae
c:
	cB = m.G1
	if cB == 0 {
		goto v
	}
	af = aC
	ag = aD
	ah = aE
	ai = aF
	aj = V
	s = W
	t = X
	u = Y
	v = Z
w:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(o == 2) != 0 {
		goto x
	}
	e = af
y:
	cI = m.G1
	if cI == 0 {
		goto z
	}
	an = ag
	R = n
	aI = ah
	ao = ai
	ap = aj
A:
	cV = m.G1
	if cV == 0 {
		goto B
	}
	aq = an
	ar = aI
C:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(o == 3) != 0 {
		goto D
	}
E:
	cZ = m.G1
	if cZ == 0 {
		goto F
	}
	as = aq
	at = R
	au = ar
	av = ao
G:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(o == 4) != 0 {
		goto H
	}
	bC = at
I:
	bD = as
	bE = au
	bF = av
	aP = bC
J:
	dE = m.G1
	if dE == 0 {
		goto K
	}
	aR = l
	aS = i
	S = d
	bP = bD
	T = aP
	bQ = bE
L:
	dL = m.G1
	if dL == 0 {
		goto M
	}
	ay = aS
	aT = bP
	aU = bQ
	aV = bF
N:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(o == 5) != 0 {
		goto O
	}
	aZ = ay
P:
	ej = m.G1
	if ej == 0 {
		goto Q
	}
R:
	bV = aZ
S:
	ek = m.G1
	if ek == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 60
	b1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+44))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+48))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+52))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+56))
	cg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = b2
	U = cg
	l = b3
	i = b4
	d = b5
	a0 = b6
	a1 = b7
	a2 = b8
	O = b9
	P = ca
	V = cb
	W = cc
	X = cd
	Y = ce
	Z = cf
	goto i
a:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = N
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = L
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 60
	m.StepsLeft = f
	return 0
j:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	o = cn
	goto k
l:
	a3 = m.G0
	a4 = a3 - 112
	m.G0 = a4
	cp = *(*int32)(unsafe.Add(a, uint32(U)))
	cq = *(*int32)(unsafe.Add(a, uint32(U)+4))
	Q = base.B2i32(cq == 4)
	aa = a3
	b = a4
	n = cp
	goto m
n:
	a5 = cr
	goto o
p:
	a7 = 1
	m.StepsLeft = f - 1
	ct = Fn12078(m, c, n, a7)
	a = m.M
	f = m.StepsLeft
	cu = m.G1
	if cu == a7 {
		z = Q
		A = l
		B = i
		C = d
		D = aa
		E = n
		F = O
		G = P
		H = V
		I = W
		J = X
		K = Y
		L = Z
		N = 0
		goto a
	}
	p = ct
	goto q
r:
	cw = base.B2i32(p == 0)
	if p == 0 {
		aC = p
		aD = cw
		aE = O
		aF = P
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p+8)))
	cy = *(*int32)(unsafe.Add(a, uint32(p+12)))
	ab = cy
	ac = c + 4
	ad = c + 276
	ae = cx
	goto s
t:
	m.StepsLeft = f - 1
	Fn11631(m, ac, ad, ae, ab, 295)
	a = m.M
	f = m.StepsLeft
	a8 = 1
	cA = m.G1
	if cA == a8 {
		z = ab
		A = l
		B = i
		C = d
		D = ac
		E = n
		F = ad
		G = ae
		H = V
		I = W
		J = X
		K = Y
		L = Z
		N = a8
		goto a
	}
	goto u
v:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	a9 = c + 28
	cD = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = cD + 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	bb = 32
	if cC == 134 {
		goto U
	}
	bc = 0
V:
	af = bc
	ag = ba
	ah = cE
	ai = b + 56
	aj = b + 48
	s = b + 40
	t = b + bb
	u = b + 24
	v = b + 16
	goto w
U:
	bc = bb
	goto V
x:
	ak = 0
	m.StepsLeft = f - 1
	cG = Fn11697(m, ah, ag, af, ai, ak, aj, ak, s, t, ak, u, v, ak)
	a = m.M
	f = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		z = af
		A = l
		B = i
		C = d
		D = ag
		E = n
		F = ah
		G = ai
		H = aj
		I = s
		J = t
		K = u
		L = v
		N = 2
		goto a
	}
	e = cG
	goto y
z:
	bd = 8
	al = *(*int32)(unsafe.Add(a, uint32(n+bd)))
	*(*int32)(unsafe.Add(a, uint32(e+bd))) = al
	aG = *(*int32)(unsafe.Add(a, uint32(d+32)))
	am = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if am != 0 {
		goto W
	}
	if aG != 0 {
		goto X
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if cM == 0 {
		goto Y
	}
	w = d + 16
b:
	if w == 0 {
		goto d
	}
	cN = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bg = w
	bh = cN
Z:
	cO = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bh + (cO - al)
	cP = *(*int32)(unsafe.Add(a, uint32(c+172)))
	bj = cP
aa:
	bk = e + 20
	aH = 8
	cR = *(*int32)(unsafe.Add(a, uint32(l+aH)))
	bl = 4
	bm = *(*int32)(unsafe.Add(a, uint32(l+bl)))
	bW = 32
	*(*int64)(unsafe.Add(a, uint32(bk))) = base.I64_extend_i32_u(cR-bm)<<(uint(bW)%64) | base.I64_extend_i32_u(bm-bj)
	*(*int32)(unsafe.Add(a, uint32(e+16))) = n
	cS = *(*int32)(unsafe.Add(a, uint32(i+aH)))
	bn = *(*int32)(unsafe.Add(a, uint32(i+bl)))
	cT = *(*int32)(unsafe.Add(a, uint32(c+172)))
	bo = bn - cT
	*(*int64)(unsafe.Add(a, uint32(e+32))) = base.I64_extend_i32_u(cS-bn)<<(uint(bW)%64) | base.I64_extend_i32_u(bo)
	eu = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e+40))) = eu
	bp = d + aH
	cU = *(*int32)(unsafe.Add(a, uint32(bp)))
	an = cU
	R = bp
	aI = bo
	ao = bk
	ap = al
	goto A
d:
	cQ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	bi = *(*int32)(unsafe.Add(a, uint32(c+172)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = cQ - (al + bi)
	bj = bi
	goto aa
Y:
	bf = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bf == 0 {
		goto d
	}
	bg = d
	bh = bf
	goto Z
W:
	if aG != 0 {
		goto ab
	}
ac:
	w = am + 8
	goto b
ab:
	be = d + 28
	cJ = *(*int32)(unsafe.Add(a, uint32(be)))
	cK = *(*int32)(unsafe.Add(a, uint32(am+12)))
	cL = *(*int32)(unsafe.Add(a, uint32(am+8)))
	if uint32(cK+cL) < uint32(cJ+aG) {
		w = be
		goto b
	}
	goto ac
X:
	w = d + 28
	goto b
B:
	bq = 0
	if an == bq {
		bD = an
		bE = aI
		bF = ao
		aP = bq
		goto J
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = c + 156
	ar = cW
	goto C
D:
	m.StepsLeft = f - 1
	Fn11674(m, aq, ar, R)
	a = m.M
	f = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		z = e
		A = l
		B = i
		C = d
		D = aq
		E = R
		F = ar
		G = ao
		H = ap
		I = s
		J = t
		K = u
		L = v
		N = 3
		goto a
	}
	goto E
F:
	br = c + 28
	c0 = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = c0 + 1
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(d+24))))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	ev = *(*int64)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ew
	as = bs
	at = b + 8
	au = c1
	av = c2
	goto G
H:
	aJ = 0
	c4 = m.G1
	if c4 == 2 {
		goto ad
	}
	aw = av
	aK = as
	aL = au
	aM = at
	aN = b
	bt = aJ
ae:
	df = m.G1
	if df == 2 {
		goto af
	}
	bu = aJ
ag:
	dm = m.G1
	if dm == 0 {
		goto ah
	}
	q = bt
	bw = aJ
ai:
	dn = m.G1
	if dn == 0 {
		goto aj
	}
ak:
	dp = m.G1
	bz = 0
	if base.B2i32(dp == bz)|base.B2i32(bu == bz) != 0 {
		goto al
	}
	bA = q
am:
	r = bA
an:
	ds = m.G1
	if ds == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dD = m.G1
	if dD == 1 {
		z = e
		A = l
		B = i
		C = d
		D = as
		E = at
		F = au
		G = av
		H = ap
		I = s
		J = t
		K = u
		L = v
		N = 4
		goto a
	}
	bC = bB
	goto I
ad:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 24
	c8 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(x)))
	da = *(*int32)(unsafe.Add(a, uint32(x)+8))
	db = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(x)+20))
	de = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aw = c9
	aK = de
	aL = da
	aM = db
	aN = dc
	bt = dd
	goto ae
ap:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = q
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 24
	bB = 0
	goto e
af:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bu = dl
	goto ag
ah:
	bv = *(*int32)(unsafe.Add(a, uint32(aw)))
	q = bv
	bw = base.B2i32(bv == 0)
	goto ai
aj:
	if bw != 0 {
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(q+8)))
	bx = do - aO
	by = q + aO
	ax = (-12 - by) & 3
	if uint32(bx) < uint32(ax) {
		goto f
	}
	if !(uint32(bx-ax) < 24) {
		*(*int32)(unsafe.Add(a, uint32(q+8))) = ax + aO + 24
		r = ax + (by + 12)
		goto an
	}
f:
	goto ak
al:
	m.StepsLeft = f - 1
	dq = Fn11565(m, aw, 24, 4)
	a = m.M
	f = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto ap
	}
	bA = dq
	goto am
ao:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aK
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(aL)
	dt = 5
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(dt)
	ex = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = ey
	bB = r
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(e+48))) = aP
	bG = d + 28
	ez = *(*int64)(unsafe.Add(a, uint32(bG)))
	*(*int64)(unsafe.Add(a, uint32(e+52))) = ez
	bH = e + 68
	dF = *(*int32)(unsafe.Add(a, uint32(d+36)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(l)))
	if dG == 23 {
		goto aq
	}
ar:
	aQ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	bJ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.B2i32(bK != 157)&base.B2i32(bK != 27) == 0 {
		goto as
	}
	bN = aQ
at:
	bO = c + 32
	dK = *(*int32)(unsafe.Add(a, uint32(bO)))
	aR = bO
	aS = base.B2i32(bJ != dK)
	S = bN
	bP = bH
	T = bJ
	bQ = bG
	goto L
aq:
	bI = e + 2
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	dI = dH | 4
	*(*uint16)(unsafe.Add(a, uint32(bI))) = uint16(dI)
	goto ar
as:
	bL = aQ - 1
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if dJ == 64 {
		goto au
	}
	bM = aQ
av:
	bN = bM
	goto at
au:
	bM = bL
	goto av
M:
	if aS != 0 {
		goto aw
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if S == dM {
		dN = *(*int32)(unsafe.Add(a, uint32(c+40)))
		bV = dN
		goto S
	}
aw:
	ay = c + 4
	aT = c + 40
	aU = c + 364
	aV = S - T
	goto N
O:
	dP = m.G1
	if dP == 2 {
		goto ax
	}
	aA = ay
	aW = aU
	aX = T
	aY = aV
ay:
	dY = m.G1
	dZ = m.G1
	if dZ == 2 {
		goto az
	}
	bR = 0
aA:
	if base.B2i32(dY == 0)|base.B2i32(bR == 0) != 0 {
		goto aB
	}
	bT = aA
aC:
	d8 = m.G1
	if d8 == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ei = m.G1
	if ei == 1 {
		z = e
		A = aR
		B = ay
		C = S
		D = aT
		E = T
		F = aU
		G = aV
		H = ap
		I = s
		J = t
		K = u
		L = v
		N = 5
		goto a
	}
	aZ = bU
	goto P
ax:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 16
	dT = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(az)))
	dV = *(*int32)(unsafe.Add(a, uint32(az)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(az)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aA = dU
	aW = dV
	aX = dW
	aY = dX
	goto ay
aE:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = bS
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = aY
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 16
	bU = 0
	goto g
az:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bR = d5
	goto aA
aB:
	bS = 0
	m.StepsLeft = f - 1
	d6 = Fn11619(m, aA, aW, aX, aY, bS)
	a = m.M
	f = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		goto aE
	}
	bT = d6
	goto aC
aD:
	bU = bT
	goto g
Q:
	*(*int32)(unsafe.Add(a, uint32(aT))) = aZ
	*(*int32)(unsafe.Add(a, uint32(c+36))) = S
	*(*int32)(unsafe.Add(a, uint32(aR))) = T
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(e+28))) = bV
	m.G0 = b + 112
	m.StepsLeft = f
	return e
}
func Fn12425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bK, bL, bM, bN, bO, d, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, e, j, k, l, az, aA, aB, ag, aC, aD, aE, aF, b1 int32
	var b2, b3, b4, b5, b6, b7, aG, b8, b9, ah, ai, aj, c, aH, ca, B int32
	var n, cb, o, cc, w, x, g, aI, C, D, aJ, aK, aL, aM, E, aN int32
	var aO, aP, F, G, H, ak, aQ, al, aR, p, I, J, aS, K, L, aT int32
	var aU, aV, N, aW, aX, O, P, Q, am, aY, an, q, R, S, aZ, T int32
	var U, a0, a1, a2, V, a3, a4, W, X, Y, Z, a5, a6, aa, ab, a7 int32
	var ao, ac, y, ad, a8, a9, r, s, t, cd, ba, bb, bc, ce, i, bd int32
	var be, cf, bf, bg, bh, z, ae, ap, cg, bi, ch, ci, cj, ck, cl, aq int32
	var cm, cn, co, af, ar, as, cp, cq, cr, cs, ct, cu, cv, cw, bj, cx int32
	var cy, bk, cz, cA, cB, cC, cD, cE, cF, at, cG, cH, cI, bl, cJ, bm int32
	var cK, au, av, bn, bo, bp, u, bq, aw, br, cL, bs, cM, bt, cN, bu int32
	var cO, bv, cP, cQ, cR, bw, ax, bx, cS, cT, cU, cV, cW, cX, cY, f int32
	var cZ, c0, c1 int32
	var A, v, by, c2, bz, c3, c4, bA, bB, ay, bC, bD, bE, bF, bG, bH int64
	var bI, bJ int64
	h = 0
	bK = m.G1
	if bK == 2 {
		goto i
	}
	e = l0
	j = l1
	k = l2
	l = l3
	az = l5
	aA = h
	aB = h
	ag = h
	aC = h
	aD = h
	aE = h
	aF = h
j:
	b1 = m.G1
	if b1 == 2 {
		goto k
	}
	aG = h
l:
	b8 = m.G1
	if b8 == 0 {
		goto m
	}
	ai = az
	aj = aB
	c = aD
	aH = h
n:
	ca = m.G1
	if ca == 0 {
		goto o
	}
	ao = e
	ac = ai
	y = aA
	ad = aj
	a8 = ag
	a9 = h
	r = aC
	s = aE
	t = aF
p:
	cd = m.G1
	if cd == 0 {
		goto q
	}
	ae = ao
	ap = a8
r:
	cg = m.G1
	bi = 0
	if base.B2i32(cg == bi)|base.B2i32(aG == bi) != 0 {
		goto s
	}
	bm = ae
t:
	cK = m.G1
	if cK == 0 {
		goto u
	}
v:
	cR = m.G1
	if cR == 0 {
		goto w
	}
	bw = ad
x:
	ax = bw
e:
	bx = ax
y:
	cS = m.G1
	if cS == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 48
	bO = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	e = bP
	j = bQ
	k = bR
	l = bS
	az = bT
	aA = bU
	aB = bV
	ag = bW
	aC = b0
	aD = bX
	aE = bY
	aF = bZ
	goto j
A:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = r
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 48
	m.StepsLeft = b
	return 0
k:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	aG = b7
	goto l
m:
	b9 = m.G0
	ah = b9 - 4128
	m.G0 = ah
	ai = ah
	aj = -1
	c = ah
	aH = base.B2i32(0 <= e)
	goto n
o:
	if aH == 0 {
		goto B
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	if l != 0 {
		goto C
	}
	n = c + 28
D:
	cb = *(*int32)(unsafe.Add(a, uint32(n)))
	if k != 0 {
		goto E
	}
	o = c + 28
F:
	cc = *(*int32)(unsafe.Add(a, uint32(o)))
	if j != 0 {
		goto G
	}
	w = c + 28
H:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	g = ai - ((cb+(cc+x))<<3+15)&-16
	m.G0 = g
	if x == 0 {
		p = B
		I = ag
		goto b
	}
	aI = 0
	if x != 1 {
		goto I
	}
	H = B
	ak = aI
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(w+4+ak<<2)))
	if e <= aQ {
		p = H
		I = ak
		goto b
	}
	al = H<<3 + g
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(al))) = aQ
	p = H + aR
	I = al
b:
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if J == 0 {
		q = p
		R = I
		goto c
	}
	aS = 0
	if J != 1 {
		goto K
	}
	Q = p
	am = aS
L:
	aY = *(*int32)(unsafe.Add(a, uint32(o+4+am<<2)))
	if e <= aY {
		q = Q
		R = am
		goto c
	}
	an = Q<<3 + g
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(an))) = aY
	q = Q + 1
	R = an
c:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		aa = q
		ab = R
		goto d
	}
	aZ = 0
	if S != 1 {
		goto M
	}
	Y = q
	Z = aZ
N:
	a5 = *(*int32)(unsafe.Add(a, uint32(n+4+Z<<2)))
	if e <= a5 {
		aa = Y
		ab = Z
		goto d
	}
	a6 = g + Y<<3
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = 512
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5
	aa = Y + 1
	ab = Z
d:
	a7 = -1
	ao = a7
	ac = g
	y = aa
	ad = a7
	a8 = ab
	a9 = base.B2i32(l4 == 0)
	r = n
	s = o
	t = w
	goto p
B:
	*(*int32)(unsafe.Add(a, _consts[81])) = 28
	bx = aj
	goto y
C:
	n = l
	goto D
E:
	o = k
	goto F
G:
	w = j
	goto H
I:
	C = B
	D = w + 8
	aJ = aI
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(D-4)))
	if aK < e {
		goto P
	}
	E = C
Q:
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if aN < e {
		goto R
	}
	F = E
S:
	G = aJ + 2
	if x&-2 != G {
		C = F
		D = D + 8
		aJ = G
		goto O
	}
	if x&1 == 0 {
		p = F
		I = G
		goto b
	}
	H = F
	ak = G
	goto J
P:
	aL = C<<3 + g
	aM = 1
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK
	E = C + aM
	goto Q
R:
	aO = E<<3 + g
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN
	F = E + aP
	goto S
K:
	K = p
	L = o + 8
	aT = aS
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(L-4)))
	if aU < e {
		goto U
	}
	N = K
V:
	aW = *(*int32)(unsafe.Add(a, uint32(L)))
	if aW < e {
		goto W
	}
	O = N
X:
	P = aT + 2
	if J&-2 != P {
		K = O
		L = L + 8
		aT = P
		goto T
	}
	if J&1 == 0 {
		q = O
		R = P
		goto c
	}
	Q = O
	am = P
	goto L
U:
	aV = K<<3 + g
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU
	N = K + 1
	goto V
W:
	aX = N<<3 + g
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW
	O = N + 1
	goto X
M:
	T = q
	U = n + 8
	a0 = aZ
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(U-4)))
	if a1 < e {
		goto Z
	}
	V = T
aa:
	a3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if a3 < e {
		goto ab
	}
	W = V
ac:
	X = a0 + 2
	if S&-2 != X {
		T = W
		U = U + 8
		a0 = X
		goto Y
	}
	if S&1 == 0 {
		aa = W
		ab = X
		goto d
	}
	Y = W
	Z = X
	goto N
Z:
	a2 = T<<3 + g
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = 512
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1
	V = T + 1
	goto aa
ab:
	a4 = V<<3 + g
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = 512
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3
	W = V + 1
	goto ac
q:
	if a9 != 0 {
		z = ao
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if 999999999 < uint32(ba) {
		goto v
	}
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	if A < 0 {
		goto ad
	}
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bb
	v = 0
	by = 1000000000
	bc = c + 24
	ce = m.G0
	i = ce - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb
	if A|int64(-9223372036854775807-1) == v {
		goto f
	}
	if uint64(A) < 2 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn12716(m, i+16, -1, 9223372036854775807, by, v)
	a = m.M
	b = m.StepsLeft
	c2 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	bz = *(*int64)(unsafe.Add(a, uint32(i)+24))
	if bz == v {
		goto ae
	}
	bd = base.B2i32(uint64(bz) < uint64(v))
af:
	if bd != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn12714(m, i, by, v, A, v)
	a = m.M
	b = m.StepsLeft
	c3 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c))) = c4
	m.G0 = i + 48
	be = 2147483647
	cf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bA = 0
	bB = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ay = bA - bB&1
	if cf|base.B2i32(ay^bB != bA) != 0 {
		z = be
		goto a
	}
	if ay < 0 {
		z = be
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(c)))
	bD = bC + base.I64_extend_i32_u(ba)
	bE = base.I64_div_u_s(bD, int64(1000000))
	bF = 2147483647
	bf = 2147483647
	if uint64(bE) < uint64(bF) {
		goto ag
	}
	bG = bF
ah:
	bH = 0
	bI = ay + base.I64_extend_i32_u(base.B2i32(uint64(bD) < uint64(bC)))
	bJ = bH - bI&1
	if bJ < bH {
		goto ai
	}
	bg = base.I32_wrap_i64(bG)
aj:
	if bI^bJ != 0 {
		goto ak
	}
	bh = bg
al:
	z = bh
a:
	ae = z
	ap = 0
	goto r
ad:
	z = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(bc))) = 1
	goto g
ae:
	bd = base.B2i32(uint64(c2) < uint64(A))
	goto af
ag:
	bG = bE
	goto ah
ai:
	bg = bf
	goto aj
ak:
	bh = bf
	goto al
s:
	ch = m.G1
	if ch == 2 {
		goto am
	}
	af = ac
	ar = y
	as = ae
an:
	cp = m.G1
	cq = m.G1
	if cq == 2 {
		goto ao
	}
	bj = 0
ap:
	if base.B2i32(cp == 0)|base.B2i32(bj == 0) != 0 {
		goto aq
	}
	bk = af
ar:
	cz = m.G1
	if cz == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cJ = m.G1
	if cJ == 1 {
		goto A
	}
	bm = bl
	goto t
am:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 12
	cl = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(aq)))
	cn = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	co = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	af = cm
	ar = cn
	as = co
	goto an
at:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(at))) = af
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = as
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	bl = 0
	goto h
ao:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	bj = cw
	goto ap
aq:
	m.StepsLeft = b - 1
	cx = Fn12424(m, af, ar, as)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto at
	}
	bk = cx
	goto ar
as:
	bl = bk
	goto h
u:
	if bm < 0 {
		ax = ad
		goto e
	}
	au = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if y != 0 {
		goto au
	}
	bv = ap
av:
	cP = *(*int32)(unsafe.Add(a, uint32(s)))
	cQ = *(*int32)(unsafe.Add(a, uint32(t)))
	ax = bv + (cP + cQ)
	goto e
au:
	av = c + 32
	if l != 0 {
		goto aw
	}
	bn = av
ax:
	if k != 0 {
		goto ay
	}
	bo = av
az:
	if j != 0 {
		goto aA
	}
	bp = av
aB:
	u = ac
	bq = y
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(u+6))))
	if aw&1 != 0 {
		goto aD
	}
aE:
	if aw&2 != 0 {
		goto aF
	}
aG:
	if aw&512 != 0 {
		goto aH
	}
aI:
	bu = bq - 1
	if bu != 0 {
		u = u + 8
		bq = bu
		goto aC
	}
	cO = *(*int32)(unsafe.Add(a, uint32(r)))
	bv = cO
	goto av
aw:
	bn = l + 4
	goto ax
ay:
	bo = k + 4
	goto az
aA:
	bp = j + 4
	goto aB
aD:
	br = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = br + 1
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(bp+br<<2))) = cL
	goto aE
aF:
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bs + 1
	cM = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(bo+bs<<2))) = cM
	goto aG
aH:
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bt + 1
	cN = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(bn+bt<<2))) = cN
	goto aI
w:
	*(*int32)(unsafe.Add(a, _consts[81])) = 28
	bw = -1
	goto x
z:
	m.G0 = c + 4128
	m.StepsLeft = b
	return bx
}
func Fn12651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c4, c5, c6, c7, c8, c, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, d, X, t, u, aD, q, B, al int32
	var bU, bd, aE, bV, Y, C, bW, am, D, dq, dr, ds, dt, du, dv, dw int32
	var z, dx, dy, be, dz, bX, v, bf, j, w, dA, dB, bY, dC, f, E int32
	var dD, bZ, dE, dF, aF, dG, b0, an, r, dH, dI, dJ, ao, A, dK, dL int32
	var b1, dM, aG, dN, b2, aH, aI, dO, dP, dQ, aJ, dR, b3, b4, bg, bh int32
	var bi, dS, Z, b5, aK, b6, b7, bj, aL, bk, bl, bm, bn, dT, b8, aM int32
	var aN, aO, bo, aP, dU, b9, ca, cb, cc, cd, dV, ce, cf, cg, ch, ci int32
	var aQ, aR, F, bp, ap, aq, x, dW, cj, ck, aS, bq, ar, br, bs, dX int32
	var cl, cm, cn, co, cp, bt, k, i, g, aT, bu, n, l, s, G, dY int32
	var cq, dZ, aa, h, d0, d1, d2, aU, d3, aV, d4, d5, as, y, d6, d7 int32
	var d8, bv, d9, cr, bw, aW, at, ea, eb, ec, au, ed, bx, by, av, ee int32
	var aX, cs, ct, cu, bz, aw, bA, bB, H, bC, bD, bE, bF, aY, ax, bG int32
	var cv, cw, cx, cy, cz, cA, cB, cC, ab, ac, ad, ae, af, ag, ah, ai int32
	var I, aj, ef, cD, cE, cF, bH, cG, cH, cI, cJ, cK, cL, eg, cM, cN int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, ak, cO, eh, aZ, cP, a0, cQ, cR int32
	var o, cS, ay, ei, az, bQ, cT, bR, a1, a2, aA, bS, ej, bT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, a3, a4, aB, a5, a6, a7, aC, a8 int32
	var a9, ba, bb, bc, ek, el, em, J, K, L, N, O, P, Q, R, S int32
	var T, U, V, W, en, eo, ep, eq, er, es, e, et, eu, ev int32
	p = 0
	c4 = m.G1
	if c4 == 2 {
		goto m
	}
	d = l0
	X = l1
	t = l2
	u = l3
	aD = l4
	q = l5
	B = l6
	al = l7
	bU = p
	bd = p
	aE = p
	bV = p
	Y = p
	C = p
	bW = p
	am = p
	D = p
n:
	dq = m.G1
	if dq == 2 {
		goto o
	}
	z = p
p:
	dx = m.G1
	if dx == 0 {
		goto q
	}
	v = aD
	bf = bU
	j = bV
	w = bW
r:
	dA = m.G1
	if dA == 0 {
		goto s
	}
	f = bf
	E = bd
t:
	dD = m.G1
	bZ = 0
	if base.B2i32(dD == bZ)|base.B2i32(z == bZ) != 0 {
		goto u
	}
	aF = aE
v:
	dG = m.G1
	if dG == 0 {
		goto w
	}
	an = aF
	r = am
x:
	dH = m.G1
	if dH == 0 {
		goto y
	}
	ao = B
	A = E
z:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(z == 1) != 0 {
		goto A
	}
	aG = an
B:
	dN = m.G1
	if dN == 0 {
		goto C
	}
	aH = ao
	aI = aG
D:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(z == 2) != 0 {
		goto E
	}
	aJ = aH
F:
	dR = m.G1
	if dR == 0 {
		goto G
	}
	b4 = aJ
H:
	bg = b4
	bh = A
	bi = aI
d:
	dS = m.G1
	if dS == 0 {
		goto I
	}
	aL = bg
	bk = f
	bl = bh
	bm = bi
	bn = r
e:
	dT = m.G1
	if aL != 0 {
		goto J
	}
	b8 = 1
K:
	if b8 == 0 {
		goto f
	}
	aM = aL
	aN = bk
	aO = bl
	bo = bm
	aP = bn
g:
	dU = m.G1
	if dU == 0 {
		goto L
	}
	b9 = aM
	ca = aN
	cb = aO
	cc = bo
	cd = aP
M:
	dV = m.G1
	if dV == 0 {
		goto N
	}
	cf = b9
	cg = cb
	ch = j
	ci = Y
O:
	aQ = cf
	aR = ca
	F = cg
	bp = cc
	ap = ch
	aq = ci
	x = cd
h:
	dW = m.G1
	if dW == 0 {
		goto P
	}
	aS = v
	bq = q
	ar = aQ
	br = bp
	bs = aq
Q:
	dX = m.G1
	if dX == 0 {
		goto R
	}
	cn = aS
	co = ap
	cp = C
S:
	bt = cn
	k = bq
	i = ar
	g = aR
	aT = F
	bu = br
	n = co
	l = bs
	s = cp
	G = D
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = m.G1
	if dY == 0 {
		goto T
	}
	aa = bt
	h = bu
U:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(z == 3) != 0 {
		goto V
	}
	aU = aT
W:
	d3 = m.G1
	if d3 == 0 {
		goto X
	}
	aV = aU
Y:
	d4 = m.G1
	if d4 == 0 {
		goto Z
	}
	as = aa
	y = aV
aa:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(z == 4) != 0 {
		goto ab
	}
	bv = G
ac:
	d9 = m.G1
	if d9 == 0 {
		goto ad
	}
	aW = as
	at = bv
ae:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(z == 5) != 0 {
		goto af
	}
	au = aW
ag:
	ed = m.G1
	if ed == 0 {
		goto ah
	}
	bx = au
	by = y
	av = at
j:
	ee = m.G1
	if ee == 0 {
		goto ai
	}
	cv = bx
	cw = k
	cx = i
	cy = g
	cz = by
	cA = n
	cB = l
	cC = s
aj:
	ab = cv
	ac = cw
	ad = cx
	ae = cy
	af = cz
	ag = h
	ah = cA
	ai = cB
	I = cC
	aj = av
b:
	ef = m.G1
	if ef == 0 {
		goto ak
	}
	cD = ab
	cE = ac
	cF = ad
	bH = ae
	cG = af
	cH = ag
	cI = ah
	cJ = ai
	cK = I
	cL = aj
al:
	eg = m.G1
	if eg == 0 {
		goto am
	}
	cM = cH
	cN = cK
an:
	bI = cD
	bJ = cE
	bK = cF
	bL = bH
	bM = cG
	bN = cM
	bO = cI
	bP = cJ
	ak = cN
	cO = cL
ao:
	eh = m.G1
	if eh == 0 {
		goto ap
	}
	cU = d
	cV = bI
	cW = bK
	cX = bL
	cY = bM
	cZ = bO
	c0 = bP
	c1 = ak
	c2 = x
	c3 = cO
aq:
	a3 = cU
	a4 = cV
	aB = bJ
	a5 = cW
	a6 = cX
	a7 = cY
	aC = bN
	a8 = cZ
	a9 = c0
	ba = c1
	bb = c2
	bc = c3
c:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(z == 6) != 0 {
		goto ar
	}
f:
	em = m.G1
	if em == 0 {
		goto as
	}
at:
	m.StepsLeft = b
	return
m:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 68
	c8 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	da = *(*int32)(unsafe.Add(a, uint32(c)+8))
	db = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	de = *(*int32)(unsafe.Add(a, uint32(c)+24))
	df = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	di = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+60))
	do = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = c9
	X = dp
	t = da
	u = db
	aD = dc
	q = dd
	B = de
	al = df
	bU = dg
	bd = dh
	aE = di
	bV = dj
	Y = dk
	C = dl
	bW = dm
	am = dn
	D = do
	goto n
a:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = W
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = V
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 68
	m.StepsLeft = b
	return
o:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	z = dw
	goto p
q:
	dy = m.G0
	be = dy - 496
	m.G0 = be
	*(*int32)(unsafe.Add(a, uint32(be))) = d
	dz = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(aD)))
	v = bX
	bf = base.B2i32(bX != 1)
	j = dz
	w = be
	goto r
s:
	if bf == 0 {
		goto au
	}
av:
	bY = q<<2 + al
	dC = *(*int32)(unsafe.Add(a, uint32(bY)))
	f = d - dC
	E = bY
	goto t
au:
	dB = base.B2i32(j == 0)
	if j == 0 {
		aL = B
		bk = dB
		bl = bd
		bm = aE
		bn = am
		goto e
	}
	goto av
u:
	m.StepsLeft = b - 1
	dE = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, f, d, u)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		J = d
		K = v
		L = q
		N = B
		O = f
		P = E
		Q = aE
		R = j
		S = Y
		T = C
		U = am
		V = D
		W = 0
		goto a
	}
	aF = dE
	goto v
w:
	b0 = base.B2i32(aF <= 0)
	if aF <= 0 {
		aL = B
		bk = f
		bl = E
		bm = b0
		bn = am
		goto e
	}
	an = b0
	r = 0 - X
	goto x
y:
	if B != 0 {
		bg = B
		bh = E
		bi = an
		goto d
	}
	dI = base.B2i32(q < 2)
	if q < 2 {
		bg = dI
		bh = E
		bi = an
		goto d
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(E-8)))
	ao = dJ
	A = d + r
	goto z
A:
	m.StepsLeft = b - 1
	dL = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, A, f, u)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	dM = m.G1
	if dM == b1 {
		J = d
		K = v
		L = q
		N = ao
		O = f
		P = A
		Q = an
		R = j
		S = Y
		T = C
		U = r
		V = D
		W = b1
		goto a
	}
	aG = dL
	goto B
C:
	b2 = base.B2i32(0 <= aG)
	if 0 <= aG {
		aM = ao
		aN = f
		aO = A
		bo = b2
		aP = r
		goto g
	}
	aH = A - ao
	aI = b2
	goto D
E:
	m.StepsLeft = b - 1
	dP = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, aH, f, u)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		J = d
		K = v
		L = q
		N = aH
		O = f
		P = A
		Q = aI
		R = j
		S = Y
		T = C
		U = r
		V = D
		W = 2
		goto a
	}
	aJ = dP
	goto F
G:
	b3 = base.B2i32(0 <= aJ)
	if 0 <= aJ {
		aM = b3
		aN = f
		aO = A
		bo = aI
		aP = r
		goto g
	}
	b4 = b3
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = f
	Z = base.I32_ctz(v - 1)
	if Z != 0 {
		goto aw
	}
	aK = base.I32_ctz(j)
	b6 = base.B2i32(aK == 0)
	if aK == 0 {
		b9 = aK
		ca = f
		cb = Z
		cc = b6
		cd = r
		goto M
	}
	b7 = b6
	bj = aK + 32
ax:
	aQ = bj
	aR = f
	F = bj - 32
	bp = b7
	ap = j
	aq = 0
	x = r
	goto h
aw:
	b5 = base.B2i32(31 < uint32(Z))
	if 31 < uint32(Z) {
		b7 = b5
		bj = 32
		goto ax
	}
	aQ = Z
	aR = f
	F = Z
	bp = b5
	ap = v
	aq = j
	x = r
	goto h
J:
	b8 = dT
	goto K
L:
	a3 = d
	a4 = v
	aB = q
	a5 = aM
	a6 = aN
	a7 = aO
	aC = d
	a8 = j
	a9 = Y
	ba = C
	bb = aP
	bc = D
	goto c
N:
	ce = 0
	cf = ce
	cg = ce
	ch = v
	ci = j
	goto O
P:
	cj = int32(uint32(ap) >> (uint(F) % 32))
	ck = int32(int64(cj) | int64(aq<<(uint(32-F)%32)))
	aS = base.B2i32(ck != 1)
	bq = q + aQ
	ar = int32(uint32(aq) >> (uint(F) % 32))
	br = cj
	bs = ck
	goto Q
R:
	if aS == 0 {
		goto ay
	}
	cm = aS
az:
	cn = cm
	co = w | 8
	cp = 2
	goto S
ay:
	cl = base.B2i32(ar == 0)
	if ar == 0 {
		cD = cl
		cE = bq
		cF = ar
		bH = aR
		cG = F
		cH = br
		cI = ap
		cJ = bs
		cK = C
		cL = D
		goto al
	}
	cm = cl
	goto az
T:
	cq = al + k<<2
	dZ = *(*int32)(unsafe.Add(a, uint32(cq)))
	aa = cq
	h = g - dZ
	goto U
V:
	m.StepsLeft = b - 1
	d1 = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, h, d, u)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		J = d
		K = aa
		L = k
		N = i
		O = g
		P = aT
		Q = h
		R = n
		S = l
		T = s
		U = x
		V = G
		W = 3
		goto a
	}
	aU = d1
	goto W
X:
	if !(aU <= 0) {
		aV = base.B2i32(k < 2)
		goto Y
	}
	ab = aa
	ac = k
	ad = i
	ae = g
	af = aU
	ag = g
	ah = n
	ai = l
	I = s
	aj = G
	goto b
Z:
	if aV != 0 {
		bx = aa
		by = aV
		av = G
		goto j
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aa-8)))
	as = d5
	y = g + x
	goto aa
ab:
	m.StepsLeft = b - 1
	d7 = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, y, h, u)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		J = d
		K = as
		L = k
		N = i
		O = g
		P = y
		Q = h
		R = n
		S = l
		T = s
		U = x
		V = G
		W = 4
		goto a
	}
	bv = d7
	goto ac
ad:
	cr = 0
	bw = base.B2i32(bv < cr)
	if bw != cr {
		aW = y - as
		at = bw
		goto ae
	}
	ab = as
	ac = k
	ad = i
	ae = g
	af = y
	ag = g
	ah = n
	ai = l
	I = s
	aj = bw
	goto b
af:
	m.StepsLeft = b - 1
	eb = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, aW, h, u)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		J = d
		K = aW
		L = k
		N = i
		O = g
		P = y
		Q = h
		R = n
		S = l
		T = s
		U = x
		V = at
		W = 5
		goto a
	}
	au = eb
	goto ag
ah:
	if au < 0 {
		bx = au
		by = y
		av = at
		goto j
	}
	ab = au
	ac = k
	ad = i
	ae = g
	af = y
	ag = g
	ah = n
	ai = l
	I = s
	aj = at
	goto b
ai:
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	aX = base.I32_ctz(l - 1)
	if aX == 0 {
		goto aA
	}
	cu = 32
	if uint32(cu) <= uint32(aX) {
		bz = cu
		goto k
	}
	aw = aX
	bA = l
	bB = aX
	H = i
l:
	bC = 1
	bD = s + bC
	bE = n + 4
	bF = k + bB
	aY = int32(uint32(H) >> (uint(aw) % 32))
	ax = int32(int64(int32(uint32(bA)>>(uint(aw)%32))) | int64(H<<(uint(32-aw)%32)))
	bG = base.B2i32(ax != bC)
	if ax != bC {
		bt = bG
		k = bF
		i = aY
		g = h
		aT = H
		bu = h
		n = bE
		l = ax
		s = bD
		G = av
		goto i
	}
	if aY != 0 {
		bt = bG
		k = bF
		i = aY
		g = h
		aT = H
		bu = h
		n = bE
		l = ax
		s = bD
		G = av
		goto i
	}
	cv = bG
	cw = bF
	cx = aY
	cy = h
	cz = H
	cA = bE
	cB = ax
	cC = bD
	goto aj
k:
	aw = bz - 32
	bA = i
	bB = bz
	H = 0
	goto l
aA:
	cs = base.I32_ctz(i)
	if cs == 0 {
		ct = 0
		aw = ct
		bA = l
		bB = ct
		H = i
		goto l
	}
	bz = cs + 32
	goto k
ak:
	if uint32(I) < 2 {
		a3 = d
		a4 = ab
		aB = ac
		a5 = ad
		a6 = ae
		a7 = af
		aC = ag
		a8 = ah
		a9 = ai
		ba = I
		bb = x
		bc = aj
		goto c
	}
	bI = ab
	bJ = ac
	bK = ad
	bL = ae
	bM = af
	bN = ag
	bO = ah
	bP = ai
	ak = I
	cO = aj
	goto ao
am:
	cM = bH
	cN = 2
	goto an
ap:
	aZ = w + ak<<2
	*(*int32)(unsafe.Add(a, uint32(aZ))) = w + 240
	if X == 0 {
		a3 = d
		a4 = bI
		aB = bJ
		a5 = bK
		a6 = bL
		a7 = bM
		aC = bN
		a8 = bO
		a9 = bP
		ba = ak
		bb = x
		bc = aZ
		goto c
	}
	cP = ak & -2
	a0 = X
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(w)))
	cR = 256
	if uint32(cR) <= uint32(a0) {
		goto aC
	}
	o = a0
aD:
	cS = 0
	ay = base.B2i32(o == cS)
	if ay == cS {
		goto aE
	}
aF:
	az = w
	bQ = cQ
	cT = cP
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = az + 4
	a1 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if ay == 0 {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(az))) = o + bQ
	a2 = az + 8
	aA = *(*int32)(unsafe.Add(a, uint32(a2)))
	if ay == 0 {
		goto aJ
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(bR))) = o + a1
	bS = cT - 2
	if bS != 0 {
		az = a2
		bQ = aA
		cT = bS
		goto aG
	}
	if ak&1 != 0 {
		goto aL
	}
aM:
	bT = a0 - o
	if bT != 0 {
		a0 = bT
		goto aB
	}
	cU = o
	cV = a2
	cW = a1
	cX = aA
	cY = bS
	cZ = ay
	c0 = bR
	c1 = bT
	c2 = cP
	c3 = aZ
	goto aq
aC:
	o = cR
	goto aD
aE:
	ei = *(*int32)(unsafe.Add(a, uint32(aZ)))
	base.MemoryCopy(m, ei, cQ, o)
	goto aF
aH:
	base.MemoryCopy(m, bQ, a1, o)
	goto aI
aJ:
	base.MemoryCopy(m, a1, aA, o)
	goto aK
aL:
	if ay == 0 {
		goto aN
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(a2))) = o + aA
	goto aM
aN:
	ej = *(*int32)(unsafe.Add(a, uint32(az+12)))
	base.MemoryCopy(m, aA, ej, o)
	goto aO
ar:
	m.StepsLeft = b - 1
	Fn12650(m, aC, X, t, u, aB, al)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		J = a3
		K = a4
		L = aB
		N = a5
		O = a6
		P = a7
		Q = aC
		R = a8
		S = a9
		T = ba
		U = bb
		V = bc
		W = 6
		goto a
	}
	goto f
as:
	m.G0 = w + 496
	goto at
}
